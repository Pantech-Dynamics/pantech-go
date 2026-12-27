package pantech

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/url"
	"strconv"
)

// Function runtimes: a language and its version. The handler names what is
// called: "file.export" for Node.js, Bun, Ruby and PHP (index.handler,
// handler.handler for Ruby), "module.function" for Python (main.handler), and
// "main.Name" for Go, an exported func(ctx context.Context, event
// json.RawMessage) (any, error) of package main (main.Handler).
const (
	FunctionRuntimeNodeJS22  = "nodejs22"
	FunctionRuntimeNodeJS24  = "nodejs24"
	FunctionRuntimePython312 = "python3.12"
	FunctionRuntimePython313 = "python3.13"
	FunctionRuntimePython314 = "python3.14"
	FunctionRuntimeBun13     = "bun1.3"
	// Deprecated: go1.25 still deploys and runs, but move to FunctionRuntimeGo127.
	FunctionRuntimeGo125  = "go1.25"
	FunctionRuntimeGo127  = "go1.27"
	FunctionRuntimeRuby33 = "ruby3.3"
	FunctionRuntimePHP84  = "php8.4"
)

// FunctionRuntimes lists every runtime, oldest version of each language first.
var FunctionRuntimes = []string{
	FunctionRuntimeNodeJS22, FunctionRuntimeNodeJS24,
	FunctionRuntimePython312, FunctionRuntimePython313, FunctionRuntimePython314,
	FunctionRuntimeBun13, FunctionRuntimeGo125, FunctionRuntimeGo127, FunctionRuntimeRuby33, FunctionRuntimePHP84,
}

// Who may call a function's URL.
const (
	// FunctionAuthKey: callers send one of the function's keys, as
	// "Authorization: Bearer <key>" or "X-Function-Key: <key>".
	FunctionAuthKey = "key"
	// FunctionAuthPublic: anyone with the URL.
	FunctionAuthPublic = "public"
)

// Function version states.
const (
	FunctionVersionBuilding = "building"
	FunctionVersionReady    = "ready"
	FunctionVersionFailed   = "failed"
)

// FunctionZipMaxBytes is the most a zipped deploy may be (250 MiB unpacked).
const FunctionZipMaxBytes = 25 << 20

// FunctionsService manages serverless functions: code that runs on each
// request to its own URL, on a schedule, or when invoked through the API.
// Create a function, then deploy a version of its code; each deploy is a new
// numbered version, and an earlier one can be served again with
// ActivateVersion.
type FunctionsService struct{ c *Client }

// Function is a function and the URL it answers on.
type Function struct {
	// e.g. `fn_...`.
	ID     string `json:"id"`
	Name   string `json:"name"`
	ZoneID string `json:"zone_id"`
	// Where it answers: `https://<name>-<project code>.fn.pantechdynamics.com`,
	// or DefaultURL when the name is too long for a readable one.
	URL string `json:"url"`
	// The function's other address, `https://<random>.fn.pantechdynamics.com`,
	// which keeps working.
	DefaultURL string `json:"default_url"`
	// FunctionAuthKey or FunctionAuthPublic.
	Auth string `json:"auth"`
	// The most requests it serves at once.
	MaxConcurrency int `json:"max_concurrency"`
	// The newest version's number; 0 before the first deploy.
	LatestVersion int `json:"latest_version"`
	// The version serving; 0 until a build first succeeds.
	ActiveVersion int    `json:"active_version"`
	State         string `json:"state"`
	CreatedAt     string `json:"created_at"`
}

// CreatedFunction is a new function and the operation that created it.
type CreatedFunction struct {
	Function
	OperationID string `json:"operation_id"`
}

// CreateFunctionRequest creates a function. Auth defaults to key.
type CreateFunctionRequest struct {
	Name   string `json:"name"`
	ZoneID string `json:"zone_id"`
	Auth   string `json:"auth,omitempty"`
	// 1 to 50; left out, 10.
	MaxConcurrency int `json:"max_concurrency,omitempty"`
}

// UpdateFunctionRequest changes who may call a function or its concurrency.
// Leave a field empty to keep it.
type UpdateFunctionRequest struct {
	Auth           string `json:"auth,omitempty"`
	MaxConcurrency int    `json:"max_concurrency,omitempty"`
}

// FunctionEnvironmentVariable is one variable of a version. A Secret one is
// stored encrypted and its Value is never returned (empty when read).
type FunctionEnvironmentVariable struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Secret bool   `json:"secret"`
	// Keep, on a deploy, keeps this secret's value from the serving version
	// instead of sending it again: set Secret and leave Value empty. Never
	// returned.
	Keep bool `json:"keep,omitempty"`
}

// FunctionSettings is a deploy's runtime and settings.
type FunctionSettings struct {
	// FunctionRuntimeNodeJS22 or FunctionRuntimePython313.
	Runtime string `json:"runtime"`
	// `file.export` for Node.js (default `index.handler`) or
	// `module.function` for Python (default `main.handler`).
	Handler string `json:"handler,omitempty"`
	// 128, 256, 512, 1024 or 2048; left out, 128.
	MemoryMiB int `json:"memory_mib,omitempty"`
	// 1 to 900; left out, 30.
	TimeoutSeconds int `json:"timeout_seconds,omitempty"`
	// At most 4 KiB in all.
	Environment []FunctionEnvironmentVariable `json:"environment,omitempty"`
}

// FunctionSourceFile is one inline source file, at most 256 KiB.
type FunctionSourceFile struct {
	// Such as `index.mjs` or `main.py`, with no folders.
	Filename string `json:"filename"`
	Content  string `json:"content"`
}

// DeployFunctionRequest deploys one inline file.
type DeployFunctionRequest struct {
	FunctionSettings
	Source FunctionSourceFile `json:"source"`
}

// FunctionVersion is one deploy: its code, runtime and settings.
type FunctionVersion struct {
	ID             string                        `json:"id"`
	FunctionID     string                        `json:"function_id"`
	Number         int                           `json:"number"`
	Runtime        string                        `json:"runtime"`
	Handler        string                        `json:"handler"`
	MemoryMiB      int                           `json:"memory_mib"`
	TimeoutSeconds int                           `json:"timeout_seconds"`
	Environment    []FunctionEnvironmentVariable `json:"environment"`
	CodeSHA256     string                        `json:"code_sha256"`
	// FunctionVersionBuilding, FunctionVersionReady or FunctionVersionFailed.
	State string `json:"state"`
	// Why the build failed; nil unless failed.
	FailureReason *string `json:"failure_reason"`
	// Whether it is the version serving.
	Active     bool    `json:"active"`
	CreatedAt  string  `json:"created_at"`
	FinishedAt *string `json:"finished_at"`
	// RuntimeNotice is set when the version's runtime is deprecated: it still
	// builds and runs, and this says which runtime to move to.
	RuntimeNotice *string `json:"runtime_notice"`
}

// FunctionDeployment is an accepted deploy: the new version, and the
// operation building it.
type FunctionDeployment struct {
	OperationID string          `json:"operation_id"`
	Status      string          `json:"status"`
	Version     FunctionVersion `json:"version"`
}

// FunctionKey is a key callers send to a function that requires one.
type FunctionKey struct {
	ID         string `json:"id"`
	FunctionID string `json:"function_id"`
	Name       string `json:"name"`
	// The key's last characters, to tell keys apart.
	Hint      string  `json:"hint"`
	CreatedAt string  `json:"created_at"`
	RevokedAt *string `json:"revoked_at"`
}

// CreatedFunctionKey is a new key with its secret, shown only here.
type CreatedFunctionKey struct {
	FunctionKey
	// The key itself, starting `pfk_`. Store it now.
	Key string `json:"key"`
}

// String describes the key without the key itself.
func (k CreatedFunctionKey) String() string {
	return "pantech.CreatedFunctionKey{ID: " + k.ID + ", Name: " + k.Name + ", Key: " + redactedIfSet(&k.Key) + "}"
}

// GoString hides the key from %#v too.
func (k CreatedFunctionKey) GoString() string { return k.String() }

// CreateFunctionKeyRequest names a new key.
type CreateFunctionKeyRequest struct {
	Name string `json:"name"`
}

// FunctionInvocationSummary is one call, without the lines it printed.
type FunctionInvocationSummary struct {
	RequestID  string  `json:"request_id"`
	Version    int     `json:"version"`
	StartedAt  string  `json:"started_at"`
	DurationMS float64 `json:"duration_ms"`
	// ok, error, timeout or crashed.
	Outcome      string `json:"outcome"`
	Status       int    `json:"status"`
	LineCount    int    `json:"line_count"`
	DroppedBytes int    `json:"dropped_bytes"`
}

// FunctionLogLine is one line a call printed.
type FunctionLogLine struct {
	At string `json:"at"`
	// stdout or stderr.
	Stream string `json:"stream"`
	Text   string `json:"text"`
}

// FunctionInvocation is one call with every line it printed.
type FunctionInvocation struct {
	FunctionInvocationSummary
	Lines []FunctionLogLine `json:"lines"`
}

// ListFunctionInvocationsParams filters a function's calls, newest first.
type ListFunctionInvocationsParams struct {
	Limit  int
	Cursor string
	// ok, error, timeout or crashed.
	Outcome string
	// Text the call printed (case-sensitive).
	Q         string
	RequestID string
	// RFC 3339 bounds on when the call started.
	Since, Until string
}

func (p *ListFunctionInvocationsParams) values() url.Values {
	if p == nil {
		return nil
	}
	v := url.Values{}
	if p.Limit > 0 {
		v.Set("limit", strconv.Itoa(p.Limit))
	}
	for k, s := range map[string]string{"cursor": p.Cursor, "outcome": p.Outcome, "q": p.Q,
		"request_id": p.RequestID, "since": p.Since, "until": p.Until} {
		if s != "" {
			v.Set(k, s)
		}
	}
	return v
}

// FunctionInvokeResult is what a direct invoke returned.
type FunctionInvokeResult struct {
	RequestID  string  `json:"request_id"`
	Version    int     `json:"version"`
	Outcome    string  `json:"outcome"`
	DurationMS float64 `json:"duration_ms"`
	// The handler's return value, as JSON.
	Response json.RawMessage `json:"response"`
}

// FunctionMetricsCounts are a span's calls and durations. Durations are nil
// when there were no calls.
type FunctionMetricsCounts struct {
	Requests      int      `json:"requests"`
	Errors        int      `json:"errors"`
	Timeouts      int      `json:"timeouts"`
	Crashes       int      `json:"crashes"`
	Throttled     int      `json:"throttled"`
	Busy          int      `json:"busy"`
	ColdStarts    int      `json:"cold_starts"`
	AvgDurationMS *float64 `json:"avg_duration_ms"`
	P50MS         *float64 `json:"p50_ms"`
	P95MS         *float64 `json:"p95_ms"`
	P99MS         *float64 `json:"p99_ms"`
	AvgStartupMS  *float64 `json:"avg_startup_ms"`
}

// FunctionMetricsPoint is one step of a period.
type FunctionMetricsPoint struct {
	Start string `json:"start"`
	FunctionMetricsCounts
}

// FunctionMetrics are a function's calls over a period, in steps, with this
// month's metered usage.
type FunctionMetrics struct {
	Period      string                 `json:"period"`
	Since       string                 `json:"since"`
	Until       string                 `json:"until"`
	StepSeconds int                    `json:"step_seconds"`
	Points      []FunctionMetricsPoint `json:"points"`
	Total       FunctionMetricsCounts  `json:"total"`
	Month       struct {
		Requests   int     `json:"requests"`
		GiBSeconds float64 `json:"gib_seconds"`
	} `json:"month"`
}

// Function metrics periods.
const (
	FunctionMetrics1h  = "1h"
	FunctionMetrics6h  = "6h"
	FunctionMetrics24h = "24h"
	FunctionMetrics7d  = "7d"
	FunctionMetrics14d = "14d"
)

// FunctionSchedule calls a function on a cron or rate expression.
type FunctionSchedule struct {
	ID         string `json:"id"`
	FunctionID string `json:"function_id"`
	// Five-field cron, an @daily-style shortcut, or rate(N minutes|hours|days).
	Expression string `json:"expression"`
	// IANA time zone the expression is read in.
	TimeZone    string          `json:"time_zone"`
	Description string          `json:"description"`
	Input       json.RawMessage `json:"input"`
	// active or paused.
	State         string  `json:"state"`
	NextRunAt     *string `json:"next_run_at"`
	LastRunAt     *string `json:"last_run_at"`
	LastOutcome   *string `json:"last_outcome"`
	LastRequestID *string `json:"last_request_id"`
	CreatedAt     string  `json:"created_at"`
}

// CreateFunctionScheduleRequest adds a schedule. TimeZone defaults to UTC;
// Input is handed to the function as the event's input.
type CreateFunctionScheduleRequest struct {
	Expression  string          `json:"expression"`
	TimeZone    string          `json:"time_zone,omitempty"`
	Description string          `json:"description,omitempty"`
	Input       json.RawMessage `json:"input,omitempty"`
}

// UpdateFunctionScheduleRequest changes a schedule; empty fields are kept.
// State "paused" stops it firing, "active" resumes it.
type UpdateFunctionScheduleRequest struct {
	Expression  string          `json:"expression,omitempty"`
	TimeZone    string          `json:"time_zone,omitempty"`
	Description string          `json:"description,omitempty"`
	Input       json.RawMessage `json:"input,omitempty"`
	State       string          `json:"state,omitempty"`
}

func functionPath(functionID string) string { return "/functions/" + url.PathEscape(functionID) }

// List lists the organization's functions: GET /functions. Scope: read.
func (s *FunctionsService) List(ctx context.Context, opts ...RequestOption) ([]Function, error) {
	var out Page[Function]
	if err := s.c.Do(ctx, "GET", "/functions", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// Create creates a function and gives it its URL: POST /functions. It
// serves nothing until its first deploy succeeds. Scope: write.
func (s *FunctionsService) Create(ctx context.Context, req CreateFunctionRequest, opts ...RequestOption) (*CreatedFunction, error) {
	var out CreatedFunction
	if err := s.c.Do(ctx, "POST", "/functions", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get gets a function: GET /functions/{function_id}. Scope: read.
func (s *FunctionsService) Get(ctx context.Context, functionID string, opts ...RequestOption) (*Function, error) {
	var out Function
	if err := s.c.Do(ctx, "GET", functionPath(functionID), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update changes who may call a function or how many calls run at once:
// PATCH /functions/{function_id}. Scope: write.
func (s *FunctionsService) Update(ctx context.Context, functionID string, req UpdateFunctionRequest, opts ...RequestOption) (*Function, error) {
	var out Function
	if err := s.c.Do(ctx, "PATCH", functionPath(functionID), nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete deletes a function and every version of it:
// DELETE /functions/{function_id}. Its URL stops answering. Scope: delete.
func (s *FunctionsService) Delete(ctx context.Context, functionID string, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "DELETE", functionPath(functionID), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Deploy builds a new version from one inline file (at most 256 KiB):
// POST /functions/{function_id}/deploy. The version starts building and
// serves once its build succeeds; follow OperationID, or ListVersions.
// Scope: write.
func (s *FunctionsService) Deploy(ctx context.Context, functionID string, req DeployFunctionRequest, opts ...RequestOption) (*FunctionDeployment, error) {
	var out FunctionDeployment
	if err := s.c.Do(ctx, "POST", functionPath(functionID)+"/deploy", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeploySettings builds a new version that runs the serving version's code
// with new settings, such as environment variables or memory:
// POST /functions/{function_id}/deploy with reuse_code. Keep a secret
// without sending it again with Keep. Scope: write.
func (s *FunctionsService) DeploySettings(ctx context.Context, functionID string, settings FunctionSettings, opts ...RequestOption) (*FunctionDeployment, error) {
	body := struct {
		FunctionSettings
		ReuseCode bool `json:"reuse_code"`
	}{settings, true}
	var out FunctionDeployment
	if err := s.c.Do(ctx, "POST", functionPath(functionID)+"/deploy", nil, &body, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeployZip builds a new version from a zip of a folder (at most 25 MiB,
// 250 MiB unpacked): POST /functions/{function_id}/deploy as multipart.
// With a package.json or requirements.txt the dependencies are installed at
// build. Scope: write.
func (s *FunctionsService) DeployZip(ctx context.Context, functionID string, settings FunctionSettings, zip []byte, opts ...RequestOption) (*FunctionDeployment, error) {
	if len(zip) == 0 || len(zip) > FunctionZipMaxBytes {
		return nil, fmt.Errorf("pantech: a function zip must be 1 byte to 25 MiB, not %d bytes", len(zip))
	}
	spec, err := json.Marshal(settings)
	if err != nil {
		return nil, fmt.Errorf("pantech: encoding the deploy settings: %w", err)
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	// The API reads the spec part first, then the code.
	if err := w.WriteField("spec", string(spec)); err != nil {
		return nil, err
	}
	part, err := w.CreateFormFile("code", "code.zip")
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(zip); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	var out FunctionDeployment
	body := multipartBody{data: buf.Bytes(), contentType: w.FormDataContentType()}
	if err := s.c.Do(ctx, "POST", functionPath(functionID)+"/deploy", nil, body, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListVersions lists a function's versions, newest first:
// GET /functions/{function_id}/versions. Scope: read.
func (s *FunctionsService) ListVersions(ctx context.Context, functionID string, opts ...RequestOption) ([]FunctionVersion, error) {
	var out Page[FunctionVersion]
	if err := s.c.Do(ctx, "GET", functionPath(functionID)+"/versions", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// ActivateVersion serves an earlier ready version at once, rebuilding
// nothing: POST /functions/{function_id}/versions/{number}/activate.
// Scope: write.
func (s *FunctionsService) ActivateVersion(ctx context.Context, functionID string, number int, opts ...RequestOption) (*Function, error) {
	var out Function
	if err := s.c.Do(ctx, "POST", functionPath(functionID)+"/versions/"+strconv.Itoa(number)+"/activate", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListKeys lists a function's keys: GET /functions/{function_id}/keys.
// Scope: read.
func (s *FunctionsService) ListKeys(ctx context.Context, functionID string, opts ...RequestOption) ([]FunctionKey, error) {
	var out Page[FunctionKey]
	if err := s.c.Do(ctx, "GET", functionPath(functionID)+"/keys", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// CreateKey creates a key: POST /functions/{function_id}/keys. The key's
// secret is in this response only. Scope: write.
func (s *FunctionsService) CreateKey(ctx context.Context, functionID string, req CreateFunctionKeyRequest, opts ...RequestOption) (*CreatedFunctionKey, error) {
	var out CreatedFunctionKey
	if err := s.c.Do(ctx, "POST", functionPath(functionID)+"/keys", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// RevokeKey revokes a key; callers using it are refused at once:
// DELETE /functions/{function_id}/keys/{key_id}. Scope: delete.
func (s *FunctionsService) RevokeKey(ctx context.Context, functionID, keyID string, opts ...RequestOption) (*FunctionKey, error) {
	var out FunctionKey
	if err := s.c.Do(ctx, "DELETE", functionPath(functionID)+"/keys/"+url.PathEscape(keyID), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Invoke runs the function once with event (any JSON value) and waits for
// its handler, up to 60 s: POST /functions/{function_id}/invocations. The
// call is billed and logged like a call to the URL. Scope: write.
func (s *FunctionsService) Invoke(ctx context.Context, functionID string, event any, opts ...RequestOption) (*FunctionInvokeResult, error) {
	raw, err := json.Marshal(event)
	if err != nil {
		return nil, fmt.Errorf("pantech: encoding the event: %w", err)
	}
	var out FunctionInvokeResult
	if err := s.c.Do(ctx, "POST", functionPath(functionID)+"/invocations", nil, json.RawMessage(raw), &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListInvocations lists a function's calls of the last 7 days, newest
// first: GET /functions/{function_id}/invocations. Scope: write (logs hold
// whatever the code printed).
func (s *FunctionsService) ListInvocations(ctx context.Context, functionID string, params *ListFunctionInvocationsParams, opts ...RequestOption) (*Page[FunctionInvocationSummary], error) {
	var out Page[FunctionInvocationSummary]
	if err := s.c.Do(ctx, "GET", functionPath(functionID)+"/invocations", params.values(), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetInvocation gets one call with every line it printed:
// GET /functions/{function_id}/invocations/{request_id}. Scope: write.
func (s *FunctionsService) GetInvocation(ctx context.Context, functionID, requestID string, opts ...RequestOption) (*FunctionInvocation, error) {
	var out FunctionInvocation
	if err := s.c.Do(ctx, "GET", functionPath(functionID)+"/invocations/"+url.PathEscape(requestID), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetMetrics gets a function's calls over a period (FunctionMetrics1h to
// FunctionMetrics14d; empty is 24h): GET /functions/{function_id}/metrics.
// Scope: read.
func (s *FunctionsService) GetMetrics(ctx context.Context, functionID, period string, opts ...RequestOption) (*FunctionMetrics, error) {
	var q url.Values
	if period != "" {
		q = url.Values{"period": {period}}
	}
	var out FunctionMetrics
	if err := s.c.Do(ctx, "GET", functionPath(functionID)+"/metrics", q, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListSchedules lists a function's schedules:
// GET /functions/{function_id}/schedules. Scope: read.
func (s *FunctionsService) ListSchedules(ctx context.Context, functionID string, opts ...RequestOption) ([]FunctionSchedule, error) {
	var out Page[FunctionSchedule]
	if err := s.c.Do(ctx, "GET", functionPath(functionID)+"/schedules", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// CreateSchedule adds a schedule (at most 10 per function):
// POST /functions/{function_id}/schedules. Scope: write.
func (s *FunctionsService) CreateSchedule(ctx context.Context, functionID string, req CreateFunctionScheduleRequest, opts ...RequestOption) (*FunctionSchedule, error) {
	var out FunctionSchedule
	if err := s.c.Do(ctx, "POST", functionPath(functionID)+"/schedules", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateSchedule changes, pauses or resumes a schedule:
// PATCH /functions/{function_id}/schedules/{schedule_id}. Scope: write.
func (s *FunctionsService) UpdateSchedule(ctx context.Context, functionID, scheduleID string, req UpdateFunctionScheduleRequest, opts ...RequestOption) (*FunctionSchedule, error) {
	var out FunctionSchedule
	if err := s.c.Do(ctx, "PATCH", functionPath(functionID)+"/schedules/"+url.PathEscape(scheduleID), nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteSchedule deletes a schedule; it stops calling the function:
// DELETE /functions/{function_id}/schedules/{schedule_id}. Scope: delete.
func (s *FunctionsService) DeleteSchedule(ctx context.Context, functionID, scheduleID string, opts ...RequestOption) error {
	return s.c.Do(ctx, "DELETE", functionPath(functionID)+"/schedules/"+url.PathEscape(scheduleID), nil, nil, nil, opts...)
}

// Async invocation statuses.
const (
	FunctionAsyncQueued    = "queued"
	FunctionAsyncSucceeded = "succeeded"
	FunctionAsyncFailed    = "failed"
	FunctionAsyncExpired   = "expired"
)

// FunctionAsyncInvocation is an event accepted for a later run of a
// function: queued until it succeeds, fails on every attempt it was allowed,
// or reaches its maximum age (expired).
type FunctionAsyncInvocation struct {
	ID                 string  `json:"id"`
	FunctionID         string  `json:"function_id"`
	Status             string  `json:"status"`
	Attempts           int     `json:"attempts"`
	MaxRetries         int     `json:"max_retries"`
	MaxEventAgeSeconds int     `json:"max_event_age_seconds"`
	LastOutcome        *string `json:"last_outcome"`
	LastRequestID      *string `json:"last_request_id"`
	// RFC 3339.
	CreatedAt     string  `json:"created_at"`
	NextAttemptAt *string `json:"next_attempt_at"`
	FinishedAt    *string `json:"finished_at"`
}

// InvokeAsyncParams are an async invoke's options; nil fields take the
// defaults (2 retries, 6 hours).
type InvokeAsyncParams struct {
	// MaxRetries is how often a failed handler is tried again, 0 to 2.
	MaxRetries *int
	// MaxEventAgeSeconds is how long it may wait for a successful run, 60 to 21600.
	MaxEventAgeSeconds int
}

func (p *InvokeAsyncParams) values() url.Values {
	if p == nil {
		return nil
	}
	v := url.Values{}
	if p.MaxRetries != nil {
		v.Set("max_retries", strconv.Itoa(*p.MaxRetries))
	}
	if p.MaxEventAgeSeconds > 0 {
		v.Set("max_event_age_seconds", strconv.Itoa(p.MaxEventAgeSeconds))
	}
	return v
}

// InvokeAsync hands a function an event (any JSON value, at most 256 KiB)
// and returns at once; the function runs it shortly, retrying a failed
// handler, and a failure is the function.async_invocation_failed webhook
// event: POST /functions/{function_id}/async-invocations. Scope: write. The
// client's Idempotency-Key makes a retried call return the same invocation.
func (s *FunctionsService) InvokeAsync(ctx context.Context, functionID string, event any, params *InvokeAsyncParams, opts ...RequestOption) (*FunctionAsyncInvocation, error) {
	raw, err := json.Marshal(event)
	if err != nil {
		return nil, fmt.Errorf("pantech: encoding the event: %w", err)
	}
	var out FunctionAsyncInvocation
	if err := s.c.Do(ctx, "POST", functionPath(functionID)+"/async-invocations", params.values(), json.RawMessage(raw), &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetAsyncInvocation reads one async invocation:
// GET /functions/{function_id}/async-invocations/{invocation_id}. Scope: read.
func (s *FunctionsService) GetAsyncInvocation(ctx context.Context, functionID, invocationID string, opts ...RequestOption) (*FunctionAsyncInvocation, error) {
	var out FunctionAsyncInvocation
	if err := s.c.Do(ctx, "GET", functionPath(functionID)+"/async-invocations/"+url.PathEscape(invocationID), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListFunctionAsyncInvocationsParams filters and pages async invocations.
type ListFunctionAsyncInvocationsParams struct {
	Limit  int
	Cursor string
	// Status is FunctionAsyncQueued, FunctionAsyncSucceeded, FunctionAsyncFailed or FunctionAsyncExpired.
	Status string
}

func (p *ListFunctionAsyncInvocationsParams) values() url.Values {
	if p == nil {
		return nil
	}
	v := url.Values{}
	if p.Limit > 0 {
		v.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Cursor != "" {
		v.Set("cursor", p.Cursor)
	}
	if p.Status != "" {
		v.Set("status", p.Status)
	}
	return v
}

// ListAsyncInvocations lists a function's async invocations, newest first
// (finished ones are kept 7 days): GET /functions/{function_id}/async-invocations.
// Scope: read.
func (s *FunctionsService) ListAsyncInvocations(ctx context.Context, functionID string, params *ListFunctionAsyncInvocationsParams, opts ...RequestOption) (*Page[FunctionAsyncInvocation], error) {
	var out Page[FunctionAsyncInvocation]
	if err := s.c.Do(ctx, "GET", functionPath(functionID)+"/async-invocations", params.values(), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// FunctionSecret is a project secret, shown by name with a digest of its
// value: the value itself is never returned.
type FunctionSecret struct {
	Name string `json:"name"`
	// The value's SHA-256 in hex; it changes when the value does.
	Digest    string `json:"digest"`
	UpdatedAt string `json:"updated_at"`
}

// FunctionSecretValue is a secret to set.
type FunctionSecretValue struct {
	// Letters, digits and underscores, not starting with a digit or PANTECH_.
	Name string `json:"name"`
	// At most 4 KiB.
	Value string `json:"value"`
}

// ListSecrets lists the organization's function secrets, by name:
// GET /function-secrets. Every function gets them as environment variables.
// Scope: read.
func (s *FunctionsService) ListSecrets(ctx context.Context, opts ...RequestOption) ([]FunctionSecret, error) {
	var out struct {
		Data []FunctionSecret `json:"data"`
	}
	if err := s.c.Do(ctx, "GET", "/function-secrets", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// SetSecrets adds or replaces the secrets sent, all or none:
// PUT /function-secrets. Every function gets them within about a minute,
// without a deploy; a function's own variable of the same name wins. At most
// 100 secrets, 4 KiB each and 32 KiB in all. It returns every secret.
// Scope: write.
func (s *FunctionsService) SetSecrets(ctx context.Context, secrets []FunctionSecretValue, opts ...RequestOption) ([]FunctionSecret, error) {
	body := struct {
		Secrets []FunctionSecretValue `json:"secrets"`
	}{secrets}
	var out struct {
		Data []FunctionSecret `json:"data"`
	}
	if err := s.c.Do(ctx, "PUT", "/function-secrets", nil, &body, &out, opts...); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// DeleteSecret removes one secret; functions stop getting it within about a
// minute: DELETE /function-secrets/{name}. Scope: write (destructive).
func (s *FunctionsService) DeleteSecret(ctx context.Context, name string, opts ...RequestOption) error {
	return s.c.Do(ctx, "DELETE", "/function-secrets/"+url.PathEscape(name), nil, nil, nil, opts...)
}
