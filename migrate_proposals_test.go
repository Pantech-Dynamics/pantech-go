package pantech

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

const proposalJSON = `{"id":"mpr_1","migration_id":"mig_1","status":"%s","failure_code":%s,"model":"planner-1",
"safety_level":"safe","rounds":3,"input_tokens":1200,"output_tokens":340,"proposal":%s,
"created_at":"2026-12-01T10:00:00Z","completed_at":null,"applied_at":null}`

const proposalPlanJSON = `{"items":[
{"item_key":"instance:us-east-1:i-1","action":"move","pantech_plan_slug":"s-2vcpu-4gb","wave":1,"downtime_note":"A few minutes at cut-over.","monthly_saving_minor":2150},
{"item_key":"instance:us-east-1:i-2","action":"leave_behind","pantech_plan_slug":null,"wave":0,"downtime_note":"","monthly_saving_minor":900}],
"safety_summary":"Two small servers.","risks":["One server has no recent backup."],"customer_questions":["Is i-2 still used?"],
"total_monthly_saving_minor":3050,"currency":"USD"}`

func proposal(status, failure, plan string) string {
	s := strings.Replace(proposalJSON, "%s", status, 1)
	s = strings.Replace(s, "%s", failure, 1)
	return strings.Replace(s, "%s", plan, 1)
}

func TestMigrateCreateProposalPostsWithAnIdempotencyKey(t *testing.T) {
	rec := newRecorder(t, cannedResponse{status: 202, body: proposal("running", "null", "null")})
	c := newTestClientAt(t, rec.srv.URL)
	p, err := c.Migrate.CreateProposal(context.Background(), "mig_1", WithIdempotencyKey("plan-1"))
	if err != nil {
		t.Fatal(err)
	}
	if p.Status != MigrationProposalRunning || p.Proposal != nil || p.ID != "mpr_1" {
		t.Fatalf("proposal %+v", p)
	}
	r := rec.request(0)
	if r.Method != "POST" || r.URL.Path != "/public/v1/migrations/mig_1/proposals" || r.Header.Get("Idempotency-Key") != "plan-1" {
		t.Fatalf("sent %s %s key %q", r.Method, r.URL.Path, r.Header.Get("Idempotency-Key"))
	}
}

func TestMigrateListProposals(t *testing.T) {
	rec := newRecorder(t, ok(`{"data":[`+proposal("proposed", "null", proposalPlanJSON)+`,`+proposal("failed", `"time_limit"`, "null")+`],"next_cursor":null}`))
	c := newTestClientAt(t, rec.srv.URL)
	list, err := c.Migrate.ListProposals(context.Background(), "mig_1")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].Proposal == nil || *list[1].FailureCode != "time_limit" {
		t.Fatalf("list %+v", list)
	}
	if r := rec.request(0); r.Method != "GET" || r.URL.Path != "/public/v1/migrations/mig_1/proposals" {
		t.Fatalf("sent %s %s", r.Method, r.URL.Path)
	}
}

func TestMigrateGetProposalDecodesThePlan(t *testing.T) {
	rec := newRecorder(t, ok(proposal("proposed", "null", proposalPlanJSON)))
	c := newTestClientAt(t, rec.srv.URL)
	p, err := c.Migrate.GetProposal(context.Background(), "mig_1", "mpr_1")
	if err != nil {
		t.Fatal(err)
	}
	if r := rec.request(0); r.URL.Path != "/public/v1/migrations/mig_1/proposals/mpr_1" {
		t.Fatalf("path %s", r.URL.Path)
	}
	plan := p.Proposal
	if plan == nil || len(plan.Items) != 2 || plan.TotalMonthlySavingMinor != 3050 || plan.Currency != "USD" {
		t.Fatalf("plan %+v", plan)
	}
	moved, left := plan.Items[0], plan.Items[1]
	if moved.Action != MigrationProposalMove || *moved.PantechPlanSlug != "s-2vcpu-4gb" || moved.Wave != 1 {
		t.Fatalf("moved %+v", moved)
	}
	if left.Action != MigrationProposalLeaveBehind || left.PantechPlanSlug != nil || left.Wave != 0 {
		t.Fatalf("left %+v", left)
	}
	if p.SafetyLevel != "safe" || p.Rounds != 3 || len(plan.CustomerQuestions) != 1 {
		t.Fatalf("proposal %+v", p)
	}
}

func TestMigrateApplyProposal(t *testing.T) {
	rec := newRecorder(t, ok(proposal("applied", "null", proposalPlanJSON)))
	c := newTestClientAt(t, rec.srv.URL)
	p, err := c.Migrate.ApplyProposal(context.Background(), "mig_1", "mpr_1")
	if err != nil {
		t.Fatal(err)
	}
	if p.Status != MigrationProposalApplied {
		t.Fatalf("status %s", p.Status)
	}
	r := rec.request(0)
	if r.Method != "POST" || r.URL.Path != "/public/v1/migrations/mig_1/proposals/mpr_1/apply" || r.Header.Get("Idempotency-Key") == "" {
		t.Fatalf("sent %s %s key %q", r.Method, r.URL.Path, r.Header.Get("Idempotency-Key"))
	}
}

func TestMigrateApplyHeldProposalIsATypedCode(t *testing.T) {
	rec := newRecorder(t, cannedResponse{status: 409, header: map[string]string{"Content-Type": "application/problem+json"},
		body: `{"type":"about:blank","title":"Conflict","status":409,"code":"MIGRATION_PROPOSAL_HELD","detail":"The migration needs a review by Pantech first."}`})
	c := newTestClientAt(t, rec.srv.URL)
	_, err := c.Migrate.ApplyProposal(context.Background(), "mig_1", "mpr_1")
	if !IsCode(err, CodeMigrationProposalHeld) {
		t.Fatalf("err %v", err)
	}
}

func TestMigrateWaitForProposalReturnsOnceItIsProposed(t *testing.T) {
	rec := newRecorder(t,
		ok(proposal("running", "null", "null")),
		ok(proposal("running", "null", "null")),
		ok(proposal("proposed", "null", proposalPlanJSON)),
	)
	c := newTestClientAt(t, rec.srv.URL)
	p, err := c.Migrate.WaitForProposal(context.Background(), "mig_1", "mpr_1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if p.Status != MigrationProposalProposed || rec.count() != 3 {
		t.Fatalf("status %s after %d polls", p.Status, rec.count())
	}
}

func TestMigrateWaitForProposalReturnsHeldWithoutAnError(t *testing.T) {
	rec := newRecorder(t, ok(proposal("held", "null", proposalPlanJSON)))
	c := newTestClientAt(t, rec.srv.URL)
	p, err := c.Migrate.WaitForProposal(context.Background(), "mig_1", "mpr_1", nil)
	if err != nil || p.Status != MigrationProposalHeld {
		t.Fatalf("proposal %+v err %v", p, err)
	}
}

func TestMigrateWaitForProposalFailure(t *testing.T) {
	rec := newRecorder(t, ok(proposal("running", "null", "null")), ok(proposal("failed", `"round_limit"`, "null")))
	c := newTestClientAt(t, rec.srv.URL)
	p, err := c.Migrate.WaitForProposal(context.Background(), "mig_1", "mpr_1", nil)
	var pe *MigrationProposalError
	if !errors.As(err, &pe) || pe.FailureCode != "round_limit" || pe.ProposalID != "mpr_1" {
		t.Fatalf("err %v", err)
	}
	if p == nil || p.Status != MigrationProposalFailed {
		t.Fatalf("proposal %+v", p)
	}
	if !strings.Contains(err.Error(), "round_limit") {
		t.Fatalf("message %q", err.Error())
	}
}

func TestMigrateCreateProposalPlannerUnavailable(t *testing.T) {
	rec := newRecorder(t, cannedResponse{status: 503, header: map[string]string{"Content-Type": "application/problem+json"},
		body: `{"title":"Service Unavailable","status":503,"code":"MIGRATE_PLANNER_UNAVAILABLE","detail":"Plan by hand, or try again later."}`})
	c := newTestClientAt(t, rec.srv.URL, WithMaxRetries(0))
	_, err := c.Migrate.CreateProposal(context.Background(), "mig_1")
	if !IsCode(err, CodeMigratePlannerUnavailable) {
		t.Fatalf("err %v", err)
	}
}

func TestMigrationReviewFieldsAndReviewErrors(t *testing.T) {
	rec := newRecorder(t,
		ok(`{"id":"mig_1","name":"Move","region":"lagos-1","connection_id":"cc_1","scan_id":"cs_1","stage":"planning","version":1,
"summary":{"planned":1,"excluded":0,"unsupported":0,"by_kind":{"instance":1}},
"estimate":{"currency":"USD","pantech_priced":true,"pantech_monthly_minor":2000,"covers":["servers"],"not_covered":[],
"source_known":false,"source_monthly_minor":null,"source_currency":null,"source_months":0,"source_scope":"whole_account",
"source_list_priced":true,"source_list_monthly_minor":6074,"source_list_servers":1,"source_list_unpriced":0,"source_list_hidden_reason":null,"source_bill_hidden_reason":null},
"items":[],"created_at":"2026-12-01T10:00:00Z","updated_at":"2026-12-01T10:00:00Z",
"risk_level":"review","risk_reasons":[{"code":"gpu_instances","message":"The plan includes GPU or accelerator servers.","count":2}],
"review_status":"pending"}`),
		cannedResponse{status: 409, header: map[string]string{"Content-Type": "application/problem+json"},
			body: `{"title":"Conflict","status":409,"code":"MIGRATION_REVIEW_REQUIRED","detail":"Pantech is reviewing the plan."}`},
	)
	c := newTestClientAt(t, rec.srv.URL)
	m, err := c.Migrate.GetMigration(context.Background(), "mig_1")
	if err != nil {
		t.Fatal(err)
	}
	if m.RiskLevel == nil || *m.RiskLevel != MigrationRiskReview || m.ReviewStatus != MigrationReviewPending {
		t.Fatalf("risk %v review %s", m.RiskLevel, m.ReviewStatus)
	}
	if len(m.RiskReasons) != 1 || m.RiskReasons[0].Code != "gpu_instances" || m.RiskReasons[0].Count != 2 {
		t.Fatalf("reasons %+v", m.RiskReasons)
	}
	e := m.Estimate
	if !e.SourceListPriced || e.SourceListMonthlyMinor == nil || *e.SourceListMonthlyMinor != 6074 || e.SourceListServers != 1 || e.SourceListUnpriced != 0 || e.SourceListHiddenReason != nil || e.SourceBillHiddenReason != nil {
		t.Fatalf("estimate %+v", e)
	}
	_, err = c.Migrate.StartServerCopy(context.Background(), "mig_1", StartServerCopyRequest{ItemKey: "instance:us-east-1:i-1"})
	if !IsCode(err, CodeMigrationReviewRequired) || IsCode(err, CodeMigrationReviewRejected) {
		t.Fatalf("err %v", err)
	}
}

func TestMigrationEstimateListPriceHidden(t *testing.T) {
	var e MigrationEstimate
	err := json.Unmarshal([]byte(`{"currency":"USD","pantech_priced":true,"pantech_monthly_minor":9000,"covers":["servers"],"not_covered":[],
"source_known":false,"source_monthly_minor":null,"source_currency":null,"source_months":0,"source_scope":"whole_account",
"source_list_priced":false,"source_list_monthly_minor":null,"source_list_servers":2,"source_list_unpriced":0,"source_list_hidden_reason":"pantech_not_cheaper"}`), &e)
	if err != nil {
		t.Fatal(err)
	}
	if e.SourceListPriced || e.SourceListMonthlyMinor != nil || e.SourceListServers != 2 || e.SourceListHiddenReason == nil || *e.SourceListHiddenReason != MigrationSourceListPantechNotCheaper {
		t.Fatalf("estimate %+v", e)
	}
}

func TestMigrationEstimateSourceBillHidden(t *testing.T) {
	var e MigrationEstimate
	err := json.Unmarshal([]byte(`{"currency":"USD","pantech_priced":true,"pantech_monthly_minor":9000,"covers":["servers"],"not_covered":[],
"source_known":true,"source_monthly_minor":null,"source_currency":"USD","source_months":3,"source_scope":"whole_account",
"source_list_priced":false,"source_list_monthly_minor":null,"source_list_servers":0,"source_list_unpriced":0,"source_list_hidden_reason":null,
"source_bill_hidden_reason":"pantech_not_cheaper"}`), &e)
	if err != nil {
		t.Fatal(err)
	}
	if !e.SourceKnown || e.SourceMonthlyMinor != nil || e.SourceCurrency == nil || *e.SourceCurrency != "USD" || e.SourceMonths != 3 ||
		e.SourceBillHiddenReason == nil || *e.SourceBillHiddenReason != MigrationSourceBillPantechNotCheaper {
		t.Fatalf("estimate %+v", e)
	}
}

func TestCloudScanUsageAndSecurityFindings(t *testing.T) {
	rec := newRecorder(t, ok(`{"id":"cs_1","connection_id":"cc_1","status":"succeeded","failure":null,"created_at":"2026-12-01T10:00:00Z",
"regions":["us-east-1"],"warnings":["usage_unavailable:rate_limited"],"truncated":[],
"security_findings":{"source":"guardduty","findings":[{"type":"CryptoCurrency:EC2/BitcoinTool.B!DNS","count":4,"instances":1}]},
"inventory":{"instances":[
{"id":"i-1","region":"us-east-1","instance_type":"t3.small","state":"running","usage":{"window_days":14,"samples":336,
"cpu_average_percent":12.5,"cpu_p95_percent":41.25,"network_out_bytes_per_day":1073741824,"network_in_bytes_per_day":null,
"disk_read_bytes_per_day":2048,"disk_write_bytes_per_day":4096,"source":"cloudwatch"}},
{"id":"i-2","region":"us-east-1","instance_type":"t3.small","state":"running","usage":null}]}}`))
	c := newTestClientAt(t, rec.srv.URL)
	scan, err := c.Migrate.GetScan(context.Background(), "cs_1", &GetCloudScanParams{Include: "inventory"})
	if err != nil {
		t.Fatal(err)
	}
	f := scan.SecurityFindings
	if f == nil || f.Source != "guardduty" || len(f.Findings) != 1 || f.Findings[0].Count != 4 || f.Findings[0].Instances != 1 {
		t.Fatalf("findings %+v", f)
	}
	u := scan.Inventory.Instances[0].Usage
	if u == nil || u.WindowDays != 14 || *u.CPUAveragePercent != 12.5 || *u.CPUP95Percent != 41.25 ||
		*u.NetworkOutBytesPerDay != 1073741824 || u.NetworkInBytesPerDay != nil || u.Source != "cloudwatch" {
		t.Fatalf("usage %+v", u)
	}
	if scan.Inventory.Instances[1].Usage != nil {
		t.Fatalf("usage should be nil when not reported")
	}
}
