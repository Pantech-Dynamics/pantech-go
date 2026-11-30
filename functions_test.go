package pantech

import (
	"context"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"strings"
	"testing"
)

const functionJSON = `{"id":"fn_1","name":"hello","zone_id":"af-abj-1","url":"https://k3j9.fn.pantechdynamics.com","auth":"key",
"max_concurrency":10,"latest_version":2,"active_version":1,"state":"active","created_at":"2026-11-29T09:00:00Z"}`

const deploymentJSON = `{"operation_id":"op_1","status":"submitting","version":{"id":"fnv_1","function_id":"fn_1","number":3,
"runtime":"nodejs22","handler":"index.handler","memory_mib":256,"timeout_seconds":30,
"environment":[{"name":"TOKEN","value":"","secret":true}],"code_sha256":"ab","state":"building","failure_reason":null,
"active":false,"created_at":"2026-11-29T09:00:00Z","finished_at":null}}`

func TestFunctionsCreateAndList(t *testing.T) {
	rec := newRecorder(t, ok(`{"operation_id":"op_1",`+functionJSON[1:]), ok(`{"data":[`+functionJSON+`]}`))
	c := newTestClientAt(t, rec.srv.URL)
	fn, err := c.Functions.Create(context.Background(), CreateFunctionRequest{Name: "hello", ZoneID: "af-abj-1"})
	if err != nil || fn.ID != "fn_1" || fn.OperationID != "op_1" || fn.URL == "" {
		t.Fatalf("create = %+v %v", fn, err)
	}
	r := rec.request(0)
	if r.Method != "POST" || r.URL.Path != "/public/v1/functions" || r.Header.Get("Idempotency-Key") == "" {
		t.Fatalf("sent %s %s", r.Method, r.URL.Path)
	}
	if rec.bodies[0] != `{"name":"hello","zone_id":"af-abj-1"}` {
		t.Fatalf("body %s", rec.bodies[0])
	}
	list, err := c.Functions.List(context.Background())
	if err != nil || len(list) != 1 || list[0].ActiveVersion != 1 {
		t.Fatalf("list = %+v %v", list, err)
	}
}

func TestFunctionsDeployInlineSendsEnvironment(t *testing.T) {
	rec := newRecorder(t, status(202, deploymentJSON))
	c := newTestClientAt(t, rec.srv.URL)
	d, err := c.Functions.Deploy(context.Background(), "fn_1", DeployFunctionRequest{
		FunctionSettings: FunctionSettings{Runtime: FunctionRuntimeNodeJS22, MemoryMiB: 256,
			Environment: []FunctionEnvironmentVariable{{Name: "TOKEN", Value: "s3cret", Secret: true}}},
		Source: FunctionSourceFile{Filename: "index.mjs", Content: "export function handler() { return 1 }"},
	})
	if err != nil || d.Version.Number != 3 || d.Version.State != FunctionVersionBuilding || !d.Version.Environment[0].Secret {
		t.Fatalf("deploy = %+v %v", d, err)
	}
	r := rec.request(0)
	if r.URL.Path != "/public/v1/functions/fn_1/deploy" || r.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("sent %s %s", r.URL.Path, r.Header.Get("Content-Type"))
	}
	want := `{"runtime":"nodejs22","memory_mib":256,"environment":[{"name":"TOKEN","value":"s3cret","secret":true}],"source":{"filename":"index.mjs","content":"export function handler() { return 1 }"}}`
	if rec.bodies[0] != want {
		t.Fatalf("body\n %s\nwant\n %s", rec.bodies[0], want)
	}
}

// A zip goes as multipart: the spec part first (the API reads it before the
// code), then the zip, which the server sees byte for byte.
func TestFunctionsDeployZipIsMultipartSpecThenCode(t *testing.T) {
	rec := newRecorder(t, status(202, deploymentJSON))
	c := newTestClientAt(t, rec.srv.URL)
	zip := []byte("PK\x03\x04 a zip")
	if _, err := c.Functions.DeployZip(context.Background(), "fn_1", FunctionSettings{Runtime: FunctionRuntimePython313, Handler: "main.handler"}, zip); err != nil {
		t.Fatal(err)
	}
	r := rec.request(0)
	mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/form-data" || r.Header.Get("Idempotency-Key") == "" {
		t.Fatalf("content type %q %v", r.Header.Get("Content-Type"), err)
	}
	mr := multipart.NewReader(strings.NewReader(rec.bodies[0]), params["boundary"])
	var names []string
	for {
		p, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(p)
		names = append(names, p.FormName())
		switch p.FormName() {
		case "spec":
			if string(b) != `{"runtime":"python3.13","handler":"main.handler"}` {
				t.Fatalf("spec %s", b)
			}
		case "code":
			if string(b) != string(zip) {
				t.Fatal("the zip changed on the way")
			}
		}
	}
	if strings.Join(names, ",") != "spec,code" {
		t.Fatalf("parts %v", names)
	}
	if _, err := c.Functions.DeployZip(context.Background(), "fn_1", FunctionSettings{Runtime: FunctionRuntimeNodeJS22}, nil); err == nil {
		t.Fatal("an empty zip was sent")
	}
	if rec.count() != 1 {
		t.Fatal("a refused zip reached the API")
	}
}

func TestFunctionsInvokeSendsTheEventAsTheBody(t *testing.T) {
	rec := newRecorder(t, ok(`{"request_id":"req_1","version":3,"outcome":"ok","duration_ms":12.5,"response":{"status":200,"body":"hi"}}`))
	c := newTestClientAt(t, rec.srv.URL)
	res, err := c.Functions.Invoke(context.Background(), "fn_1", map[string]any{"name": "Ada"})
	if err != nil || res.Outcome != "ok" || res.Version != 3 {
		t.Fatalf("invoke = %+v %v", res, err)
	}
	var resp struct{ Status int }
	if json.Unmarshal(res.Response, &resp) != nil || resp.Status != 200 {
		t.Fatalf("response %s", res.Response)
	}
	if rec.bodies[0] != `{"name":"Ada"}` || rec.request(0).URL.Path != "/public/v1/functions/fn_1/invocations" {
		t.Fatalf("sent %s to %s", rec.bodies[0], rec.request(0).URL.Path)
	}
}

func TestFunctionsInvocationsFiltersAndSchedules(t *testing.T) {
	rec := newRecorder(t,
		ok(`{"data":[{"request_id":"req_1","version":3,"started_at":"2026-11-29T09:00:00Z","duration_ms":4,"outcome":"error","status":502,"line_count":2,"dropped_bytes":0}],"next_cursor":"c2"}`),
		ok(`{"id":"fns_1","function_id":"fn_1","expression":"rate(5 minutes)","time_zone":"UTC","description":"","input":{"a":1},"state":"paused","next_run_at":null,"last_run_at":null,"last_outcome":null,"last_request_id":null,"created_at":"2026-11-29T09:00:00Z"}`),
		status(204, ``),
		ok(`{"period":"1h","since":"a","until":"b","step_seconds":60,"points":[{"start":"a","requests":3,"errors":1,"timeouts":0,"crashes":0,"throttled":0,"busy":0,"cold_starts":1,"avg_duration_ms":5,"p50_ms":4,"p95_ms":9,"p99_ms":9,"avg_startup_ms":120}],"total":{"requests":3,"errors":1,"timeouts":0,"crashes":0,"throttled":0,"busy":0,"cold_starts":1,"avg_duration_ms":5,"p50_ms":4,"p95_ms":9,"p99_ms":9,"avg_startup_ms":120},"month":{"requests":100,"gib_seconds":1.5}}`),
	)
	c := newTestClientAt(t, rec.srv.URL)
	page, err := c.Functions.ListInvocations(context.Background(), "fn_1", &ListFunctionInvocationsParams{Outcome: "error", Q: "boom", Limit: 20})
	if err != nil || !page.HasMore() || page.Data[0].Status != 502 {
		t.Fatalf("invocations = %+v %v", page, err)
	}
	q := rec.request(0).URL.Query()
	if q.Get("outcome") != "error" || q.Get("q") != "boom" || q.Get("limit") != "20" {
		t.Fatalf("query %v", q)
	}
	sc, err := c.Functions.UpdateSchedule(context.Background(), "fn_1", "fns_1", UpdateFunctionScheduleRequest{State: "paused"})
	if err != nil || sc.State != "paused" || rec.request(1).Method != "PATCH" || rec.bodies[1] != `{"state":"paused"}` {
		t.Fatalf("pause = %+v %v %s", sc, err, rec.bodies[1])
	}
	if err := c.Functions.DeleteSchedule(context.Background(), "fn_1", "fns_1"); err != nil || rec.request(2).Method != "DELETE" {
		t.Fatalf("delete schedule %v", err)
	}
	m, err := c.Functions.GetMetrics(context.Background(), "fn_1", FunctionMetrics1h)
	if err != nil || m.Total.Requests != 3 || *m.Points[0].P95MS != 9 || m.Month.GiBSeconds != 1.5 || rec.request(3).URL.Query().Get("period") != "1h" {
		t.Fatalf("metrics = %+v %v", m, err)
	}
}

func TestFunctionsVersionsKeysAndUpdate(t *testing.T) {
	rec := newRecorder(t,
		ok(functionJSON),
		ok(`{"id":"fnk_1","function_id":"fn_1","name":"ci","hint":"x9","created_at":"2026-11-29T09:00:00Z","revoked_at":null,"key":"pfk_secret"}`),
		ok(functionJSON),
	)
	c := newTestClientAt(t, rec.srv.URL)
	if _, err := c.Functions.ActivateVersion(context.Background(), "fn_1", 1); err != nil || rec.request(0).URL.Path != "/public/v1/functions/fn_1/versions/1/activate" {
		t.Fatalf("activate %v %s", err, rec.request(0).URL.Path)
	}
	k, err := c.Functions.CreateKey(context.Background(), "fn_1", CreateFunctionKeyRequest{Name: "ci"})
	if err != nil || k.Key != "pfk_secret" || k.ID != "fnk_1" {
		t.Fatalf("key = %+v %v", k, err)
	}
	if _, err := c.Functions.Update(context.Background(), "fn_1", UpdateFunctionRequest{MaxConcurrency: 25}); err != nil || rec.bodies[2] != `{"max_concurrency":25}` {
		t.Fatalf("update %v %s", err, rec.bodies[2])
	}
}

const asyncJSON = `{"id":"fna_1","function_id":"fn_1","status":"queued","attempts":0,"max_retries":0,"max_event_age_seconds":600,
"last_outcome":null,"last_request_id":null,"created_at":"2026-11-29T09:00:00Z","next_attempt_at":"2026-11-29T09:00:00Z","finished_at":null}`

// An async invoke sends the event as the body, the options as the query and
// an Idempotency-Key; reading and listing follow.
func TestFunctionsInvokeAsync(t *testing.T) {
	rec := newRecorder(t, status(202, asyncJSON), ok(asyncJSON), ok(`{"data":[`+asyncJSON+`],"next_cursor":null}`))
	c := newTestClientAt(t, rec.srv.URL)
	zero := 0
	a, err := c.Functions.InvokeAsync(context.Background(), "fn_1", map[string]int{"order": 42}, &InvokeAsyncParams{MaxRetries: &zero, MaxEventAgeSeconds: 600})
	if err != nil || a.ID != "fna_1" || a.Status != FunctionAsyncQueued || a.MaxEventAgeSeconds != 600 {
		t.Fatalf("invoke = %+v %v", a, err)
	}
	r := rec.request(0)
	if r.Method != "POST" || r.URL.Path != "/public/v1/functions/fn_1/async-invocations" || r.URL.Query().Get("max_retries") != "0" ||
		r.URL.Query().Get("max_event_age_seconds") != "600" || r.Header.Get("Idempotency-Key") == "" || rec.bodies[0] != `{"order":42}` {
		t.Fatalf("sent %s %s?%s body %s", r.Method, r.URL.Path, r.URL.RawQuery, rec.bodies[0])
	}
	if got, err := c.Functions.GetAsyncInvocation(context.Background(), "fn_1", "fna_1"); err != nil || got.ID != "fna_1" {
		t.Fatalf("get = %+v %v", got, err)
	}
	if rec.request(1).URL.Path != "/public/v1/functions/fn_1/async-invocations/fna_1" {
		t.Fatalf("get path %s", rec.request(1).URL.Path)
	}
	page, err := c.Functions.ListAsyncInvocations(context.Background(), "fn_1", &ListFunctionAsyncInvocationsParams{Status: FunctionAsyncFailed})
	if err != nil || len(page.Data) != 1 || page.HasMore() || rec.request(2).URL.Query().Get("status") != "failed" {
		t.Fatalf("list = %+v %v", page, err)
	}
}

func TestFunctionsDeploySettingsReusesTheCode(t *testing.T) {
	rec := newRecorder(t, status(202, deploymentJSON))
	c := newTestClientAt(t, rec.srv.URL)
	_, err := c.Functions.DeploySettings(context.Background(), "fn_1", FunctionSettings{Runtime: FunctionRuntimeNodeJS22, MemoryMiB: 512,
		Environment: []FunctionEnvironmentVariable{{Name: "TOKEN", Secret: true, Keep: true}, {Name: "MODE", Value: "live"}}})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"runtime":"nodejs22","memory_mib":512,"environment":[{"name":"TOKEN","value":"","secret":true,"keep":true},{"name":"MODE","value":"live","secret":false}],"reuse_code":true}`
	if rec.request(0).URL.Path != "/public/v1/functions/fn_1/deploy" || rec.bodies[0] != want {
		t.Fatalf("body\n %s\nwant\n %s", rec.bodies[0], want)
	}
}

func TestFunctionsSecrets(t *testing.T) {
	list := `{"data":[{"name":"STRIPE_KEY","digest":"ab","updated_at":"2026-11-30T09:00:00Z"}]}`
	rec := newRecorder(t, ok(list), ok(list), status(204, ""))
	c := newTestClientAt(t, rec.srv.URL)
	got, err := c.Functions.ListSecrets(context.Background())
	if err != nil || len(got) != 1 || got[0].Name != "STRIPE_KEY" || got[0].Digest != "ab" {
		t.Fatalf("list = %+v %v", got, err)
	}
	if _, err := c.Functions.SetSecrets(context.Background(), []FunctionSecretValue{{Name: "STRIPE_KEY", Value: "sk_live"}}); err != nil {
		t.Fatal(err)
	}
	r := rec.request(1)
	if r.Method != "PUT" || r.URL.Path != "/public/v1/function-secrets" || r.Header.Get("Idempotency-Key") == "" ||
		rec.bodies[1] != `{"secrets":[{"name":"STRIPE_KEY","value":"sk_live"}]}` {
		t.Fatalf("set sent %s %s %s", r.Method, r.URL.Path, rec.bodies[1])
	}
	if err := c.Functions.DeleteSecret(context.Background(), "STRIPE_KEY"); err != nil || rec.request(2).Method != "DELETE" ||
		rec.request(2).URL.Path != "/public/v1/function-secrets/STRIPE_KEY" {
		t.Fatalf("delete %v", err)
	}
}
