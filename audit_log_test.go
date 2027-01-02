package pantech

import (
	"context"
	"strings"
	"testing"
	"time"
)

const auditEntryJSON = `{"id":"ae_1","kind":"action","occurred_at":"2027-01-02T10:00:00Z","summary":"Created SSH key deploy-key",
"actor":{"kind":"api_key","user_id":"usr_1","name":"Ada","email":"ada@example.com","api_key_id":"key_1","api_key_name":"ci"},
"action":"ssh-keys.create","target":{"type":"sshk","id":"sshk_1","name":"deploy-key"},"outcome":"allowed","result":"succeeded",
"status":201,"error_code":null,"ip":"198.51.100.7","user_agent":"pantech-go/0.18.0",
"location":{"city":"Lagos","country_code":"NG","country_name":"Nigeria","network":null},"request_id":"req_1","sign_in":null,"detail":null}`

const auditSignInJSON = `{"id":"ae_2","kind":"sign_in","occurred_at":"2027-01-02T09:00:00Z","summary":"Signed in with password from Lagos, Nigeria",
"actor":{"kind":"member","user_id":"usr_1","name":"Ada","email":"ada@example.com","api_key_id":null,"api_key_name":null},
"action":"sign_in.succeeded","target":null,"outcome":"allowed","result":"success","status":null,"error_code":null,"ip":"198.51.100.7",
"user_agent":"Mozilla/5.0","location":null,"request_id":null,
"sign_in":{"method":"password","second_factor":"totp","failure_reason":null,"browser":"Firefox","os":"Linux","new_country":true,"new_device":false,"impossible_travel":false},
"detail":{"source":"legacy"}}`

func TestAuditLogList(t *testing.T) {
	rec := newRecorder(t, ok(`{"items":[`+auditEntryJSON+`],"next_cursor":"c2"}`), ok(`{"items":[`+auditSignInJSON+`],"next_cursor":""}`))
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	from := time.Date(2027, 1, 1, 0, 0, 0, 0, time.FixedZone("WAT", 3600))
	params := &AuditLogParams{MemberID: "usr_1", APIKeyID: "key_1", Action: "ssh-keys.", ResourceType: "sshk", ResourceID: "sshk_1",
		Outcome: "allowed", Kind: "action", From: from, To: from.Add(24 * time.Hour), Limit: 1}
	var got []AuditLogEntry
	for e, err := range c.AuditLog.All(ctx, params) {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, e)
	}
	if len(got) != 2 || rec.count() != 2 {
		t.Fatalf("got %d entries in %d requests", len(got), rec.count())
	}
	q := rec.request(0).URL.Query()
	if rec.request(0).URL.Path != "/public/v1/audit-log" || q.Get("member_id") != "usr_1" || q.Get("api_key_id") != "key_1" ||
		q.Get("action") != "ssh-keys." || q.Get("resource_type") != "sshk" || q.Get("resource_id") != "sshk_1" ||
		q.Get("outcome") != "allowed" || q.Get("kind") != "action" || q.Get("from") != "2026-12-31T23:00:00Z" ||
		q.Get("to") != "2027-01-01T23:00:00Z" || q.Get("limit") != "1" || q.Has("cursor") {
		t.Fatalf("first query %q", rec.request(0).URL.RawQuery)
	}
	if q2 := rec.request(1).URL.Query(); q2.Get("cursor") != "c2" || q2.Get("member_id") != "usr_1" {
		t.Fatalf("second query %q: the cursor goes back with the same filters", rec.request(1).URL.RawQuery)
	}
	if params.Cursor != "" {
		t.Fatal("All changed the caller's params")
	}
	a := got[0]
	if a.Actor.Kind != "api_key" || *a.Actor.APIKeyName != "ci" || a.Target.Type != "sshk" || *a.Status != 201 ||
		*a.Location.CountryCode != "NG" || a.Location.Network != nil || a.SignIn != nil || string(a.Detail) != "null" {
		t.Fatalf("entry %+v", a)
	}
	s := got[1]
	if s.Target != nil || s.Location != nil || !s.SignIn.NewCountry || *s.SignIn.SecondFactor != "totp" || !strings.Contains(string(s.Detail), "legacy") {
		t.Fatalf("sign-in %+v", s)
	}
}

func TestAuditLogPageAndErrors(t *testing.T) {
	rec := newRecorder(t, ok(`{"items":[],"next_cursor":""}`),
		status(402, `{"title":"Pantech Pro required","code":"PRO_REQUIRED"}`),
		status(422, `{"title":"Filter by member","code":"FILTER_BY_MEMBER"}`))
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	page, err := c.AuditLog.List(ctx, nil)
	if err != nil || len(page.Items) != 0 || page.NextCursor != "" || rec.request(0).URL.RawQuery != "" {
		t.Fatalf("page %+v err %v query %q", page, err, rec.request(0).URL.RawQuery)
	}
	if _, err := c.AuditLog.List(ctx, &AuditLogParams{Kind: "sign_in"}); !IsCode(err, CodeProRequired) {
		t.Fatalf("402: %v", err)
	}
	for _, err := range c.AuditLog.All(ctx, nil) {
		if !IsCode(err, CodeFilterByMember) {
			t.Fatalf("422: %v", err)
		}
	}
}

func TestAuditLogExport(t *testing.T) {
	csv := "id,occurred_at,summary\nae_1,2027-01-02T10:00:00Z,'=cmd\n"
	rec := newRecorder(t,
		cannedResponse{status: 200, body: csv, header: map[string]string{"Content-Type": "text/csv; charset=utf-8", "Pantech-Next-Cursor": "c2"}},
		cannedResponse{status: 200, body: "id,occurred_at,summary\n", header: map[string]string{"Content-Type": "text/csv; charset=utf-8", "Pantech-Next-Cursor": ""}},
		status(402, `{"title":"Pantech Pro required","code":"PRO_REQUIRED"}`))
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	out, err := c.AuditLog.Export(ctx, &AuditLogParams{Outcome: "refused", Limit: 5000})
	if err != nil || string(out.CSV) != csv || out.NextCursor != "c2" {
		t.Fatalf("export %+v err %v", out, err)
	}
	r := rec.request(0)
	if r.URL.Path != "/public/v1/audit-log/export" || r.URL.Query().Get("outcome") != "refused" || r.URL.Query().Get("limit") != "5000" ||
		r.Header.Get("Accept") != "text/csv" {
		t.Fatalf("export sent %s?%s Accept %q", r.URL.Path, r.URL.RawQuery, r.Header.Get("Accept"))
	}
	last, err := c.AuditLog.Export(ctx, &AuditLogParams{Cursor: out.NextCursor})
	if err != nil || last.NextCursor != "" || rec.request(1).URL.Query().Get("cursor") != "c2" {
		t.Fatalf("last %+v err %v", last, err)
	}
	if _, err := c.AuditLog.Export(ctx, nil); !IsCode(err, CodeProRequired) {
		t.Fatalf("402: %v", err)
	}
}
