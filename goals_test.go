package pantech

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

const goalBody = `{"id":"goal_1","name":"Dev VMs at night","kind":"stop_on_schedule",
"template":{"instances":{"all":false,"instance_ids":[],"tag_key":"env","tag_value":"dev"},
"schedule":{"stop_at":"19:00","start_at":"07:00","time_zone":"Africa/Lagos","days":["mon","tue","wed","thu","fri"]},"volumes":false,"snapshots":false},
"approval_mode":"ask_every_change","status":"active","paused_reason":null,"paused_action":null,"created_by":"usr_1",
"created_at":"2026-12-06T10:00:00Z","updated_at":"2026-12-06T10:00:00Z","version":1}`

const proposalBody = `{"id":"gprop_1","goal_id":"goal_1","change":"stop_instance","resource":{"type":"instance","id":"vm_1","name":"dev-1"},
"current":"running","proposed":"stopped","target_plan":null,"monthly_effect":{"amount_minor":-850000,"currency":"NGN"},"risk":"low","state":"open",
"approvable":true,"expires_at":"2026-12-07T19:00:00Z","decided_by":null,"decided_at":null,"auto_approved":false,"operation_id":null,"failure_code":null,
"created_at":"2026-12-06T19:00:00Z","updated_at":"2026-12-06T19:00:00Z","version":3}`

func TestGoalsList(t *testing.T) {
	rec := newRecorder(t, ok(`{"data":[`+goalBody+`],"next_cursor":null}`))
	goals, err := newTestClientAt(t, rec.srv.URL).Goals.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if r := rec.request(0); r.Method != "GET" || r.URL.Path != "/public/v1/goals" {
		t.Fatalf("sent %s %s", r.Method, r.URL.Path)
	}
	if len(goals) != 1 {
		t.Fatalf("goals %+v", goals)
	}
	g := goals[0]
	if g.ID != "goal_1" || g.Kind != GoalStopOnSchedule || g.ApprovalMode != GoalAskEveryChange || g.Status != GoalActive || g.PausedReason != nil || g.Version != 1 || g.CreatedAt.Hour() != 10 {
		t.Fatalf("goal %+v", g)
	}
	tp := g.Template
	if tp.Instances == nil || *tp.Instances.TagKey != "env" || *tp.Instances.TagValue != "dev" || tp.Schedule == nil || tp.Schedule.StopAt != "19:00" || len(tp.Schedule.Days) != 5 || tp.Volumes {
		t.Fatalf("template %+v", tp)
	}
}

func TestGoalsCreate(t *testing.T) {
	rec := newRecorder(t, cannedResponse{status: 201, body: goalBody})
	c := newTestClientAt(t, rec.srv.URL)
	g, err := c.Goals.Create(context.Background(), CreateGoalRequest{
		Name: "Dev VMs at night",
		Kind: GoalStopOnSchedule,
		Template: GoalTemplateInput{
			Instances: &GoalInstancesInput{TagKey: Ptr("env"), TagValue: Ptr("dev")},
			Schedule:  &GoalScheduleInput{StopAt: "19:00", StartAt: "07:00", Days: []string{GoalMonday, GoalFriday}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	r := rec.request(0)
	if r.Method != "POST" || r.URL.Path != "/public/v1/goals" || r.Header.Get("Idempotency-Key") == "" {
		t.Fatalf("sent %s %s key %q", r.Method, r.URL.Path, r.Header.Get("Idempotency-Key"))
	}
	want := `{"name":"Dev VMs at night","kind":"stop_on_schedule","template":{"instances":{"tag_key":"env","tag_value":"dev"},"schedule":{"stop_at":"19:00","start_at":"07:00","days":["mon","fri"]}}}`
	if rec.bodies[0] != want {
		t.Fatalf("body %s\nwant %s", rec.bodies[0], want)
	}
	if g.ID != "goal_1" {
		t.Fatalf("goal %+v", g)
	}
}

func TestGoalsCreateValidation(t *testing.T) {
	rec := newRecorder(t, status(422, `{"title":"Validation failed","status":422,"code":"VALIDATION_FAILED","detail":"A field is invalid.",
"errors":[{"field":"template.schedule.stop_at","code":"INVALID","message":"Use HH:MM."}]}`))
	_, err := newTestClientAt(t, rec.srv.URL).Goals.Create(context.Background(), CreateGoalRequest{Name: "x", Kind: GoalStopOnSchedule})
	e, ok := AsError(err)
	if !ok || e.Code != "VALIDATION_FAILED" || !e.HasField("template.schedule.stop_at", "INVALID") {
		t.Fatalf("err %v", err)
	}
}

func TestGoalsCreateLimitReached(t *testing.T) {
	rec := newRecorder(t, status(403, `{"status":403,"code":"GOAL_LIMIT_REACHED","detail":"Your organization already has 20 goals."}`))
	_, err := newTestClientAt(t, rec.srv.URL).Goals.Create(context.Background(), CreateGoalRequest{Name: "x", Kind: GoalStopIdle})
	if !IsCode(err, CodeGoalLimitReached) {
		t.Fatalf("err %v", err)
	}
}

func TestGoalsDraft(t *testing.T) {
	rec := newRecorder(t, ok(`{"name":"Dev VMs at night","kind":"stop_on_schedule",
"template":{"instances":{"all":false,"instance_ids":["vm_1","vm_2"],"tag_key":null,"tag_value":null},
"schedule":{"stop_at":"19:00","start_at":"07:30","time_zone":"Africa/Lagos","days":["mon","tue","wed","thu","fri"]},"volumes":false,"snapshots":false},
"approval_mode":"ask_every_change"}`))
	c := newTestClientAt(t, rec.srv.URL)
	d, err := c.Goals.Draft(context.Background(), DraftGoalRequest{Sentence: "Stop my dev VMs at 7pm on weekdays and start them at 7:30"})
	if err != nil {
		t.Fatal(err)
	}
	r := rec.request(0)
	if r.Method != "POST" || r.URL.Path != "/public/v1/goals/draft" {
		t.Fatalf("sent %s %s", r.Method, r.URL.Path)
	}
	if k := r.Header.Get("Idempotency-Key"); k != "" {
		t.Fatalf("draft sent Idempotency-Key %q, want none", k)
	}
	if rec.bodies[0] != `{"sentence":"Stop my dev VMs at 7pm on weekdays and start them at 7:30"}` {
		t.Fatalf("body %s", rec.bodies[0])
	}
	if d.Kind != GoalStopOnSchedule || d.ApprovalMode != GoalAskEveryChange || len(d.Template.Instances.InstanceIDs) != 2 {
		t.Fatalf("draft %+v", d)
	}

	// The draft becomes a create request with only the fields its kind takes.
	req := d.CreateRequest()
	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"name":"Dev VMs at night","kind":"stop_on_schedule","template":{"instances":{"instance_ids":["vm_1","vm_2"]},"schedule":{"stop_at":"19:00","start_at":"07:30","time_zone":"Africa/Lagos","days":["mon","tue","wed","thu","fri"]}},"approval_mode":"ask_every_change"}`
	if string(raw) != want {
		t.Fatalf("create request %s\nwant %s", raw, want)
	}
}

func TestGoalsDraftKeepsNoKeyWithOption(t *testing.T) {
	rec := newRecorder(t, ok(`{}`))
	_, err := newTestClientAt(t, rec.srv.URL).Goals.Draft(context.Background(), DraftGoalRequest{Sentence: "x"}, WithIdempotencyKey("k"))
	if err != nil {
		t.Fatal(err)
	}
	if k := rec.request(0).Header.Get("Idempotency-Key"); k != "" {
		t.Fatalf("draft sent Idempotency-Key %q", k)
	}
}

func TestGoalsDraftPlannerUnavailable(t *testing.T) {
	rec := newRecorder(t, status(422, `{"status":422,"code":"GOAL_DRAFT_INVALID","detail":"Say it another way."}`))
	_, err := newTestClientAt(t, rec.srv.URL).Goals.Draft(context.Background(), DraftGoalRequest{Sentence: "x"})
	if !IsCode(err, CodeGoalDraftInvalid) {
		t.Fatalf("err %v", err)
	}
}

func TestGoalTemplateInputCleanup(t *testing.T) {
	in := GoalTemplate{Volumes: true}.Input()
	if !reflect.DeepEqual(in, GoalTemplateInput{Volumes: Ptr(true)}) {
		t.Fatalf("input %+v", in)
	}
	all := GoalTemplate{Instances: &GoalInstances{All: true, TagKey: Ptr(""), TagValue: Ptr("")}}.Input()
	raw, _ := json.Marshal(all)
	if string(raw) != `{"instances":{"all":true}}` {
		t.Fatalf("input %s", raw)
	}
}

func TestGoalsGetUpdateDelete(t *testing.T) {
	rec := newRecorder(t, ok(goalBody), ok(goalBody), cannedResponse{status: 204})
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	if _, err := c.Goals.Get(ctx, "goal_1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Goals.Update(ctx, "goal_1", UpdateGoalRequest{Status: Ptr(GoalPaused)}); err != nil {
		t.Fatal(err)
	}
	if err := c.Goals.Delete(ctx, "goal_1"); err != nil {
		t.Fatal(err)
	}
	want := []struct{ method, path string }{
		{"GET", "/public/v1/goals/goal_1"},
		{"PATCH", "/public/v1/goals/goal_1"},
		{"DELETE", "/public/v1/goals/goal_1"},
	}
	for i, w := range want {
		r := rec.request(i)
		if r.Method != w.method || r.URL.Path != w.path {
			t.Fatalf("request %d: %s %s, want %s %s", i, r.Method, r.URL.Path, w.method, w.path)
		}
		if i > 0 && r.Header.Get("Idempotency-Key") == "" {
			t.Fatalf("request %d sent no Idempotency-Key", i)
		}
	}
	if rec.bodies[1] != `{"status":"paused"}` {
		t.Fatalf("update body %s", rec.bodies[1])
	}
}

func TestGoalsUpdateCreatorOnly(t *testing.T) {
	rec := newRecorder(t, status(403, `{"status":403,"code":"GOAL_MODE_CREATOR_ONLY","detail":"Only the goal's creator can let it run changes without asking."}`))
	_, err := newTestClientAt(t, rec.srv.URL).Goals.Update(context.Background(), "goal_1", UpdateGoalRequest{ApprovalMode: Ptr(GoalAllowAll)})
	if !IsCode(err, CodeGoalModeCreatorOnly) {
		t.Fatalf("err %v", err)
	}
}

func TestGoalsProposals(t *testing.T) {
	rec := newRecorder(t,
		ok(`{"data":[`+proposalBody+`],"next_cursor":"c2"}`),
		ok(`{"data":[`+proposalBody+`],"next_cursor":null}`),
	)
	c := newTestClientAt(t, rec.srv.URL)
	var n int
	for p, err := range c.Goals.AllProposals(context.Background(), "goal_1", &PageParams{Limit: 1}) {
		if err != nil {
			t.Fatal(err)
		}
		n++
		if p.ID != "gprop_1" || p.Change != GoalChangeStopInstance || p.Resource.Name != "dev-1" || p.State != GoalProposalOpen || p.Risk != GoalRiskLow || !p.Approvable || p.Version != 3 {
			t.Fatalf("proposal %+v", p)
		}
		if p.MonthlyEffect == nil || *p.MonthlyEffect != (Money{-850000, "NGN"}) || p.TargetPlan != nil || p.OperationID != nil || p.DecidedAt != nil {
			t.Fatalf("proposal %+v", p)
		}
	}
	if n != 2 {
		t.Fatalf("got %d proposals", n)
	}
	if r := rec.request(0); r.URL.Path != "/public/v1/goals/goal_1/proposals" || r.URL.Query().Get("limit") != "1" || r.URL.Query().Get("cursor") != "" {
		t.Fatalf("first page %s?%s", r.URL.Path, r.URL.RawQuery)
	}
	if r := rec.request(1); r.URL.Query().Get("cursor") != "c2" {
		t.Fatalf("second page %s?%s", r.URL.Path, r.URL.RawQuery)
	}
}

func TestGoalsApproveProposal(t *testing.T) {
	running := `{"id":"gprop_1","goal_id":"goal_1","change":"stop_instance","resource":{"type":"instance","id":"vm_1","name":"dev-1"},
"current":"running","proposed":"stopped","target_plan":null,"monthly_effect":null,"risk":"low","state":"running","approvable":false,
"expires_at":"2026-12-07T19:00:00Z","decided_by":"usr_1","decided_at":"2026-12-06T19:05:00Z","auto_approved":false,"operation_id":"op_9","failure_code":null,
"created_at":"2026-12-06T19:00:00Z","updated_at":"2026-12-06T19:05:00Z","version":4}`
	rec := newRecorder(t, ok(running))
	p, err := newTestClientAt(t, rec.srv.URL).Goals.ApproveProposal(context.Background(), "gprop_1", 3)
	if err != nil {
		t.Fatal(err)
	}
	r := rec.request(0)
	if r.Method != "POST" || r.URL.Path != "/public/v1/goal-proposals/gprop_1/approve" || r.Header.Get("Idempotency-Key") == "" {
		t.Fatalf("sent %s %s", r.Method, r.URL.Path)
	}
	if rec.bodies[0] != `{"version":3}` {
		t.Fatalf("body %s", rec.bodies[0])
	}
	if p.State != GoalProposalRunning || p.OperationID == nil || *p.OperationID != "op_9" || p.DecidedBy == nil || p.DecidedAt == nil {
		t.Fatalf("proposal %+v", p)
	}
}

func TestGoalsApproveProposalConflicts(t *testing.T) {
	for _, code := range []string{CodeProposalStale, CodeProposalExpired, CodeProposalAlreadyDecided, CodeProposalNotApprovable} {
		rec := newRecorder(t, status(409, `{"status":409,"code":"`+code+`","detail":"No."}`))
		_, err := newTestClientAt(t, rec.srv.URL).Goals.ApproveProposal(context.Background(), "gprop_1", 1)
		if !IsCode(err, code) {
			t.Fatalf("%s: err %v", code, err)
		}
		if rec.count() != 1 {
			t.Fatalf("%s: retried a 409 (%d requests)", code, rec.count())
		}
	}
}

func TestGoalsRejectProposal(t *testing.T) {
	rec := newRecorder(t, ok(proposalBody))
	if _, err := newTestClientAt(t, rec.srv.URL).Goals.RejectProposal(context.Background(), "gprop_1"); err != nil {
		t.Fatal(err)
	}
	r := rec.request(0)
	if r.Method != "POST" || r.URL.Path != "/public/v1/goal-proposals/gprop_1/reject" || r.Header.Get("Idempotency-Key") == "" {
		t.Fatalf("sent %s %s", r.Method, r.URL.Path)
	}
	if rec.bodies[0] != `{}` {
		t.Fatalf("body %s", rec.bodies[0])
	}
}

func TestGoalsPausedByPantech(t *testing.T) {
	paused := strings.Replace(goalBody, `"status":"active","paused_reason":null`, `"status":"paused","paused_reason":"paused_by_pantech"`, 1)
	rec := newRecorder(t, ok(paused), status(409, `{"status":409,"code":"GOAL_PAUSED_BY_PANTECH","detail":"Only Pantech support resumes it."}`))
	c := newTestClientAt(t, rec.srv.URL)
	g, err := c.Goals.Get(context.Background(), "goal_1")
	if err != nil || g.PausedReason == nil || *g.PausedReason != GoalPausedByPantech {
		t.Fatalf("goal %+v, err %v", g, err)
	}
	_, err = c.Goals.Update(context.Background(), "goal_1", UpdateGoalRequest{Status: Ptr(GoalActive)})
	if !IsCode(err, CodeGoalPausedByPantech) {
		t.Fatalf("err %v", err)
	}
}

func TestGoalsApproveProposalPausedByPantechAndConflict(t *testing.T) {
	rec := newRecorder(t,
		status(409, `{"status":409,"code":"GOAL_PAUSED_BY_PANTECH","detail":"Pantech paused this proposal's goal."}`),
		status(409, `{"status":409,"code":"CONFLICT","detail":"The proposal changed. Read it again."}`),
	)
	c := newTestClientAt(t, rec.srv.URL)
	_, err := c.Goals.ApproveProposal(context.Background(), "gprop_1", 3)
	if !IsCode(err, CodeGoalPausedByPantech) {
		t.Fatalf("err %v", err)
	}
	_, err = c.Goals.ApproveProposal(context.Background(), "gprop_1", 3)
	if !IsCode(err, CodeConflict) {
		t.Fatalf("err %v", err)
	}
	if k0, k1 := rec.request(0).Header.Get("Idempotency-Key"), rec.request(1).Header.Get("Idempotency-Key"); k0 == "" || k0 == k1 {
		t.Fatalf("keys %q %q: want a new key per approval", k0, k1)
	}
}

func TestGoalProposalMonthlyEffectHidden(t *testing.T) {
	body := strings.Replace(proposalBody, `"monthly_effect":{"amount_minor":-850000,"currency":"NGN"}`, `"monthly_effect":null`, 1)
	var p GoalProposal
	if err := json.Unmarshal([]byte(body), &p); err != nil {
		t.Fatal(err)
	}
	if p.MonthlyEffect != nil {
		t.Fatalf("monthly effect %+v, want nil", p.MonthlyEffect)
	}
}

func TestGoalsRefuseDotSegmentIDs(t *testing.T) {
	rec := newRecorder(t)
	c := newTestClientAt(t, rec.srv.URL)
	for _, id := range []string{".", ".."} {
		if _, err := c.Goals.Get(context.Background(), id); err == nil || !strings.Contains(err.Error(), "not a valid id") {
			t.Fatalf("Get(%q): err %v", id, err)
		}
		if err := c.Goals.Delete(context.Background(), id); err == nil {
			t.Fatalf("Delete(%q) sent", id)
		}
		if _, err := c.Goals.ApproveProposal(context.Background(), id, 1); err == nil {
			t.Fatalf("ApproveProposal(%q) sent", id)
		}
	}
	if n := rec.count(); n != 0 {
		t.Fatalf("%d requests sent for dot-segment ids", n)
	}
}

func TestGoalsDraftRateLimited(t *testing.T) {
	limited := func(after string) cannedResponse {
		return cannedResponse{status: 429, header: map[string]string{"Content-Type": "application/problem+json", "Retry-After": after},
			body: `{"status":429,"code":"RATE_LIMITED","detail":"The organization drafted 5 goals in the last minute."}`}
	}
	draft := `{"name":"n","kind":"stop_idle","template":{"instances":{"all":true,"instance_ids":[],"tag_key":null,"tag_value":null},"schedule":null,"volumes":false,"snapshots":false},"approval_mode":"ask_every_change"}`

	// A short wait is honoured, then the draft is sent again.
	rec := newRecorder(t, limited("2"), ok(draft))
	c := newTestClientAt(t, rec.srv.URL)
	var slept []time.Duration
	c.sleep = func(_ context.Context, d time.Duration) error { slept = append(slept, d); return nil }
	if _, err := c.Goals.Draft(context.Background(), DraftGoalRequest{Sentence: "stop idle VMs"}); err != nil {
		t.Fatal(err)
	}
	if rec.count() != 2 || len(slept) != 1 || slept[0] != 2*time.Second {
		t.Fatalf("%d requests, slept %v", rec.count(), slept)
	}

	// The daily bound is not retried: the error carries the wait.
	rec = newRecorder(t, limited("3600"), ok(draft))
	c = newTestClientAt(t, rec.srv.URL)
	slept = nil
	c.sleep = func(_ context.Context, d time.Duration) error { slept = append(slept, d); return nil }
	_, err := c.Goals.Draft(context.Background(), DraftGoalRequest{Sentence: "stop idle VMs"})
	e, isAPI := AsError(err)
	if !isAPI || !IsCode(err, CodeRateLimited) || e.RetryAfter != time.Hour || rec.count() != 1 || len(slept) != 0 {
		t.Fatalf("err %v, %d requests, slept %v", err, rec.count(), slept)
	}
}
