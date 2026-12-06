package pantech

import (
	"context"
	"iter"
	"net/url"
)

// GoalsService sets goals and decides on the changes they propose. A goal
// says what you want (stop dev instances at night, right-size, stop idle
// instances, remove old storage); Pantech evaluates it every 15 minutes and
// proposes changes, each with its monthly effect and risk. Nothing changes
// until a person approves a proposal, unless the goal's approval mode lets it
// run without asking, and a delete always needs a person.
type GoalsService struct{ c *Client }

func goalPath(goalID string) string { return "/goals/" + url.PathEscape(goalID) }

func goalProposalPath(proposalID string) string {
	return "/goal-proposals/" + url.PathEscape(proposalID)
}

// List lists the organization's goals, newest first: GET /goals. The list is
// returned whole (at most 20), holding only goals the key's member may read
// (goals:Read).
// Scope: read.
func (s *GoalsService) List(ctx context.Context, opts ...RequestOption) ([]Goal, error) {
	return listAll[Goal](ctx, s.c, "/goals", nil, opts...)
}

// Create sets a goal: POST /goals. Kinds and their template:
//
//   - stop_on_schedule: Instances by InstanceIDs or TagKey (never All) and
//     Schedule. Risk low.
//   - rightsize: Instances. Resizes instances that really struggle (risk
//     medium); advises a smaller plan for those that are too big, which is
//     never done for you.
//   - stop_idle: Instances. Stops instances that did almost nothing for a
//     week (risk medium).
//   - cleanup_storage: Volumes and/or Snapshots. Deletes, risk high.
//
// The key's member needs goals:Create and every permission the kind can use.
// At most 20 goals per organization (403 GOAL_LIMIT_REACHED). A repeated
// Idempotency-Key returns the original goal.
// Scope: write.
func (s *GoalsService) Create(ctx context.Context, req CreateGoalRequest, opts ...RequestOption) (*Goal, error) {
	var out Goal
	if err := s.c.Do(ctx, "POST", "/goals", nil, req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Draft turns one sentence ("stop my dev VMs at 7pm on weekdays") into a goal
// for you to confirm: POST /goals/draft. It creates nothing, so it sends no
// Idempotency-Key; pass the draft's CreateRequest to Create once it is right.
// The draft's approval mode is always ask_every_change. An answer that does
// not fit a kind is 422 GOAL_DRAFT_INVALID; 503 GOAL_PLANNER_UNAVAILABLE
// means drafting is not available right now, while everything else about
// goals works. Each organization may draft at most 5 goals a minute and 100
// a day: past that it is 429 RATE_LIMITED with RetryAfter. A wait of up to a
// minute is honoured and retried; a longer one is returned at once (check it
// with IsCode(err, CodeRateLimited) and the Error's RetryAfter). The key's member
// needs goals:Create.
// Scope: write.
func (s *GoalsService) Draft(ctx context.Context, req DraftGoalRequest, opts ...RequestOption) (*GoalDraft, error) {
	var out GoalDraft
	opts = append([]RequestOption{withoutIdempotencyKey()}, opts...)
	if err := s.c.Do(ctx, "POST", "/goals/draft", nil, req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get gets one goal: GET /goals/{goal_id}. A paused goal says why in
// PausedReason.
// Scope: read.
func (s *GoalsService) Get(ctx context.Context, goalID string, opts ...RequestOption) (*Goal, error) {
	var out Goal
	if err := s.c.Do(ctx, "GET", goalPath(goalID), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update pauses (Status paused) or resumes (Status active) a goal, or changes
// its approval mode: PATCH /goals/{goal_id}. Only the goal's creator can let
// it run changes without asking (403 GOAL_MODE_CREATOR_ONLY); anyone who may
// update it can set it back to ask_every_change. A goal Pantech paused
// (PausedReason GoalPausedByPantech) is resumed only by Pantech support:
// resuming it is 409 GOAL_PAUSED_BY_PANTECH. The key's member needs
// goals:Update.
// Scope: write.
func (s *GoalsService) Update(ctx context.Context, goalID string, req UpdateGoalRequest, opts ...RequestOption) (*Goal, error) {
	var out Goal
	if err := s.c.Do(ctx, "PATCH", goalPath(goalID), nil, req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete deletes a goal: DELETE /goals/{goal_id}. Its open proposals are
// withdrawn; proposals already approved run to their end. The key's member
// needs goals:Delete.
// Scope: write.
func (s *GoalsService) Delete(ctx context.Context, goalID string, opts ...RequestOption) error {
	return s.c.Do(ctx, "DELETE", goalPath(goalID), nil, nil, nil, opts...)
}

// ListProposals lists the changes a goal proposed, newest first, in every
// state: GET /goals/{goal_id}/proposals. Approvable is true for an open
// proposal that can be approved; new_instance proposals are advice and never
// are.
// Scope: read.
func (s *GoalsService) ListProposals(ctx context.Context, goalID string, params *PageParams, opts ...RequestOption) (*Page[GoalProposal], error) {
	var out Page[GoalProposal]
	if err := s.c.Do(ctx, "GET", goalPath(goalID)+"/proposals", params.values(), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// AllProposals iterates over every item of ListProposals, fetching pages as
// needed. It stops at the first error, which it yields.
func (s *GoalsService) AllProposals(ctx context.Context, goalID string, params *PageParams, opts ...RequestOption) iter.Seq2[GoalProposal, error] {
	var p PageParams
	if params != nil {
		p = *params
	}
	return paginate(p.Cursor, func(cursor string) (*Page[GoalProposal], error) {
		p.Cursor = cursor
		return s.ListProposals(ctx, goalID, &p, opts...)
	})
}

// ApproveProposal approves one change a goal proposed, at the version you
// read, and runs it at once through the resource's own operation (stop,
// start, resize or delete) as the key's member:
// POST /goal-proposals/{proposal_id}/approve. The answer is the proposal:
// running with its OperationID, failed with a FailureCode, or still approved
// when the operation could not be asked for yet.
//
// The key's member needs goals:Approve and the change's own permission on the
// resource; a delete approved with an AI app's key also needs its delete
// scope (403 INSUFFICIENT_SCOPE). A proposal is approved once: another version, or a resource that
// changed, is 409 PROPOSAL_STALE; one past its 24 hours 409
// PROPOSAL_EXPIRED; one already decided 409 PROPOSAL_ALREADY_DECIDED; advice
// 409 PROPOSAL_NOT_APPROVABLE. A goal Pantech paused is 409
// GOAL_PAUSED_BY_PANTECH: nothing of it runs, though its proposals can still
// be rejected. 409 CONFLICT means the proposal changed while its operation
// was asked for: read it again.
// Scope: write.
func (s *GoalsService) ApproveProposal(ctx context.Context, proposalID string, version int, opts ...RequestOption) (*GoalProposal, error) {
	var out GoalProposal
	body := struct {
		Version int `json:"version"`
	}{version}
	if err := s.c.Do(ctx, "POST", goalProposalPath(proposalID)+"/approve", nil, body, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// RejectProposal closes an open proposal without running it; advice is
// dismissed this way: POST /goal-proposals/{proposal_id}/reject. It needs what
// approving it would. A rejected change for the same resource is not proposed
// again that week; a stop or a resize is proposed at most once a week for an
// instance, whatever it does meanwhile, and other changes come back sooner
// only when the resource itself changed.
// Scope: write.
func (s *GoalsService) RejectProposal(ctx context.Context, proposalID string, opts ...RequestOption) (*GoalProposal, error) {
	var out GoalProposal
	if err := s.c.Do(ctx, "POST", goalProposalPath(proposalID)+"/reject", nil, struct{}{}, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
