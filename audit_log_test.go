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
"location":{"city":"Lagos","country_code":"NG","country_name":"Nigeria","network":null},"request_id":"req_1","sign_in":null,"account_security":null,"detail":null}`

const auditSignInJSON = `{"id":"ae_2","kind":"sign_in","occurred_at":"2027-01-02T09:00:00Z","summary":"Signed in with password from Lagos, Nigeria",
"actor":{"kind":"member","user_id":"usr_1","name":"Ada","email":"ada@example.com","api_key_id":null,"api_key_name":null},
"action":"sign_in.succeeded","target":null,"outcome":"allowed","result":"success","status":null,"error_code":null,"ip":"198.51.100.7",
"user_agent":"Mozilla/5.0","location":null,"request_id":null,
"sign_in":{"method":"password","second_factor":"totp","failure_reason":null,"browser":"Firefox","os":"Linux","new_country":true,"new_device":false,"impossible_travel":false},
"account_security":null,"detail":{"source":"legacy"}}`

const auditSecurityJSON = `{"id":"ae_3","kind":"account_security","occurred_at":"2027-01-02T08:00:00Z","summary":"Added a passkey",
"actor":{"kind":"member","user_id":"usr_1","name":"Ada","email":"ada@example.com","api_key_id":null,"api_key_name":null},
"action":"account_security.passkey_added","target":null,"outcome":"allowed","result":"succeeded","status":null,"error_code":null,
"ip":"198.51.100.7","user_agent":"Mozilla/5.0","location":null,"request_id":null,"sign_in":null,
"account_security":{"factor_type":"webauthn","mfa_enabled":null,"sessions_revoked":false,"browser":"Firefox","os":"Linux"},"detail":null}`

func TestAuditLogList(t *testing.T) {
	rec := newRecorder(t, ok(`{"data":[`+auditEntryJSON+`],"next_cursor":"c2"}`), ok(`{"data":[`+auditSignInJSON+`,`+auditSecurityJSON+`],"next_cursor":null}`))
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
	if len(got) != 3 || rec.count() != 2 {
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
	sec := got[2]
	if sec.Kind != AuditLogKindAccountSecurity || *sec.AccountSecurity.FactorType != "webauthn" || sec.AccountSecurity.MFAEnabled != nil ||
		sec.AccountSecurity.SessionsRevoked || *sec.AccountSecurity.OS != "Linux" || string(sec.Detail) != "null" {
		t.Fatalf("account security %+v", sec)
	}
	if got[0].AccountSecurity != nil {
		t.Fatal("an action row has account_security")
	}
}

func TestAuditLogPageAndErrors(t *testing.T) {
	rec := newRecorder(t, ok(`{"data":[],"next_cursor":null}`),
		status(402, `{"title":"Pantech Pro required","code":"PRO_REQUIRED"}`),
		status(422, `{"title":"Filter by member","code":"FILTER_BY_MEMBER"}`))
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	page, err := c.AuditLog.List(ctx, nil)
	if err != nil || len(page.Data) != 0 || page.HasMore() || rec.request(0).URL.RawQuery != "" {
		t.Fatalf("page %+v err %v query %q", page, err, rec.request(0).URL.RawQuery)
	}
	if _, err := c.AuditLog.List(ctx, &AuditLogParams{Kind: AuditLogKindAccountSecurity}); !IsCode(err, CodeProRequired) || rec.request(1).URL.Query().Get("kind") != "account_security" {
		t.Fatalf("402: %v", err)
	}
	var yielded int
	for _, err := range c.AuditLog.All(ctx, nil) {
		yielded++
		if !IsCode(err, CodeFilterByMember) {
			t.Fatalf("422: %v", err)
		}
	}
	if yielded != 1 {
		t.Fatalf("All yielded %d values, want exactly one FILTER_BY_MEMBER error", yielded)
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

func TestProRenewalRequired(t *testing.T) {
	rec := newRecorder(t, status(402, `{"title":"Pantech Pro renewal required","code":"PRO_RENEWAL_REQUIRED","detail":"Renew Pantech Pro to open this page.",
"grace_until":"2027-01-09T00:00:00Z","amount_needed_minor":612500,"total_minor":1612500,"credit_balance_minor":1000000,"currency":"NGN"}`),
		status(402, `{"title":"Pantech Pro required","code":"PRO_REQUIRED"}`))
	c := newTestClientAt(t, rec.srv.URL)
	_, err := c.AuditLog.List(context.Background(), nil)
	e, ok := AsError(err)
	if !ok || e.Code != CodeProRenewalRequired || e.GraceUntil == nil || !e.GraceUntil.Equal(time.Date(2027, 1, 9, 0, 0, 0, 0, time.UTC)) ||
		*e.AmountNeededMinor != 612500 || *e.TotalMinor != 1612500 || *e.CreditBalanceMinor != 1000000 || e.Currency != "NGN" || rec.count() != 1 {
		t.Fatalf("renewal error %+v after %d requests", e, rec.count())
	}
	_, err = c.Alerts.ListRules(context.Background())
	if e, _ := AsError(err); e.Code != CodeProRequired || e.GraceUntil != nil || e.AmountNeededMinor != nil || e.Currency != "" {
		t.Fatalf("pro required %+v", e)
	}
}

// From and To keep their fractional seconds: To is exclusive and From
// inclusive, so truncating either would move the window.
func TestAuditLogBoundsKeepFractionalSeconds(t *testing.T) {
	empty := `{"data":[],"next_cursor":null}`
	rec := newRecorder(t, ok(empty), ok(empty),
		cannedResponse{status: 200, body: "id\n", header: map[string]string{"Content-Type": "text/csv; charset=utf-8"}})
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	from := time.Date(2027, 1, 2, 11, 0, 0, 900_000_000, time.FixedZone("WAT", 3600))
	params := &AuditLogParams{From: from, To: from.Add(time.Hour + 123_456_789)}
	if _, err := c.AuditLog.List(ctx, params); err != nil {
		t.Fatal(err)
	}
	for _, err := range c.AuditLog.All(ctx, params) {
		t.Fatal(err)
	}
	if _, err := c.AuditLog.Export(ctx, params); err != nil {
		t.Fatal(err)
	}
	for i := range 3 {
		q := rec.request(i).URL.Query()
		if q.Get("from") != "2027-01-02T10:00:00.9Z" || q.Get("to") != "2027-01-02T11:00:01.023456789Z" {
			t.Fatalf("request %d sent from=%q to=%q", i, q.Get("from"), q.Get("to"))
		}
	}
}
