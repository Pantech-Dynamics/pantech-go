package pantech

import (
	"context"
	"fmt"
	"net/url"
)

// Migration proposal statuses. Proposed, held, failed and applied are final
// for the proposal; only a proposed one can be applied.
const (
	MigrationProposalRunning  = "running"
	MigrationProposalProposed = "proposed"
	// Held: the migration needs a review by Pantech first; it cannot be applied.
	MigrationProposalHeld    = "held"
	MigrationProposalFailed  = "failed"
	MigrationProposalApplied = "applied"
)

// Migration proposal item actions.
const (
	MigrationProposalMove        = "move"
	MigrationProposalLeaveBehind = "leave_behind"
)

// Migration risk levels: what Pantech's automatic review of the scanned
// resources found. Review and high hold the plan for a short review by
// Pantech before any move starts.
const (
	MigrationRiskSafe   = "safe"
	MigrationRiskReview = "review"
	MigrationRiskHigh   = "high"
)

// Migration review statuses. While pending, moves answer 409
// MIGRATION_REVIEW_REQUIRED; once rejected, 409 MIGRATION_REVIEW_REJECTED.
const (
	MigrationReviewNotRequired = "not_required"
	MigrationReviewPending     = "pending"
	MigrationReviewApproved    = "approved"
	MigrationReviewRejected    = "rejected"
)

// CreateProposal asks Pantech's migration planner to propose, item by item,
// which servers, databases and volumes to move, onto which Pantech plan, in
// which wave, and which to leave behind: POST /migrations/{migration_id}/proposals.
// The planner reads only sizes, instance types, regions, prices and
// Pantech's safety verdict; nothing changes until ApplyProposal. It answers
// 202 with the proposal running; follow it with WaitForProposal. One
// proposal runs at a time per migration (409 MIGRATION_PROPOSAL_RUNNING).
// Owners and admins only. A repeated Idempotency-Key returns the proposal it
// started.
// Scope: write.
func (s *MigrateService) CreateProposal(ctx context.Context, migrationID string, opts ...RequestOption) (*MigrationProposal, error) {
	var out MigrationProposal
	if err := s.c.Do(ctx, "POST", "/migrations/"+url.PathEscape(migrationID)+"/proposals", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListProposals lists a migration's proposals, newest first: GET /migrations/{migration_id}/proposals.
// Scope: read.
// It follows next_cursor until the list ends, so the slice holds every item.
func (s *MigrateService) ListProposals(ctx context.Context, migrationID string, opts ...RequestOption) ([]MigrationProposal, error) {
	return listAll[MigrationProposal](ctx, s.c, "/migrations/"+url.PathEscape(migrationID)+"/proposals", nil, opts...)
}

// GetProposal gets one proposal: GET /migrations/{migration_id}/proposals/{proposal_id}.
// Scope: read.
func (s *MigrateService) GetProposal(ctx context.Context, migrationID, proposalID string, opts ...RequestOption) (*MigrationProposal, error) {
	var out MigrationProposal
	if err := s.c.Do(ctx, "GET", "/migrations/"+url.PathEscape(migrationID)+"/proposals/"+url.PathEscape(proposalID), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ApplyProposal writes a proposed proposal's choices to its migration: each
// item it moves gets its proposed plan (and is included again if it was
// excluded), each item it leaves behind is excluded:
// POST /migrations/{migration_id}/proposals/{proposal_id}/apply. Nothing is
// created or moved. A held proposal answers 409 MIGRATION_PROPOSAL_HELD, and
// one made before the migration changed 409 MIGRATION_PROPOSAL_STALE. Safe to
// repeat. Owners and admins only.
// Scope: write.
func (s *MigrateService) ApplyProposal(ctx context.Context, migrationID, proposalID string, opts ...RequestOption) (*MigrationProposal, error) {
	var out MigrationProposal
	if err := s.c.Do(ctx, "POST", "/migrations/"+url.PathEscape(migrationID)+"/proposals/"+url.PathEscape(proposalID)+"/apply", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// MigrationProposalError is returned by WaitForProposal when the proposal
// failed. FailureCode is round_limit, time_limit, model_unavailable,
// invalid_proposal or interrupted; ask for a new proposal, or plan by hand.
type MigrationProposalError struct {
	MigrationID string
	ProposalID  string
	FailureCode string
}

func (e *MigrationProposalError) Error() string {
	msg := fmt.Sprintf("pantech: migration proposal %s failed", e.ProposalID)
	if e.FailureCode != "" {
		msg += " (" + e.FailureCode + ")"
	}
	return msg
}

// WaitForProposal polls GET /migrations/{migration_id}/proposals/{proposal_id}
// until the proposal is no longer running (at most about 90 seconds), and
// returns it. Check its Status: proposed can be applied with ApplyProposal;
// held means the migration needs a review by Pantech first. A failed
// proposal returns it with a *MigrationProposalError. opts may be nil.
func (s *MigrateService) WaitForProposal(ctx context.Context, migrationID, proposalID string, opts *WaitOptions) (*MigrationProposal, error) {
	var last *MigrationProposal
	err := s.c.poll(ctx, opts, func(ctx context.Context) (bool, error) {
		p, err := s.GetProposal(ctx, migrationID, proposalID)
		if err != nil {
			return false, err
		}
		last = p
		switch p.Status {
		case MigrationProposalRunning:
			return false, nil
		case MigrationProposalFailed:
			code := ""
			if p.FailureCode != nil {
				code = *p.FailureCode
			}
			return true, &MigrationProposalError{MigrationID: migrationID, ProposalID: p.ID, FailureCode: code}
		}
		return true, nil
	})
	return last, err
}
