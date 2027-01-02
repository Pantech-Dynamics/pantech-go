package pantech

import (
	"context"
	"strings"
	"testing"
)

const alertRuleJSON = `{"id":"alr_1","type":"vm_burst","title":"Many servers created","enabled":true,
"parameters":{"count":5,"window_minutes":10},"channels":{"email":true,"email_recipients":[],"inbox":true,"webhook":false},
"cooldown_minutes":60,"firing":false,"last_fired_at":null,"last_evaluated_at":"2027-01-02T10:00:00Z",
"created_by_user_id":"usr_1","version":1,"created_at":"2027-01-02T09:00:00Z","updated_at":"2027-01-02T09:00:00Z"}`

const alertJSON = `{"id":"alt_1","rule_id":"alr_1","type":"vm_burst","severity":"warning","test":false,
"title":"Many servers created","summary":"7 servers were created in 10 minutes.","suggested_action":"Check who created them.",
"summary_source":"template","facts":[{"key":"count","label":"Servers created","value":"7"}],
"links":[{"rel":"activity","label":"Activity","path":"/activity"}],
"channels":{"email":true,"email_recipients":["usr_2"],"inbox":true,"webhook":true},
"occurred_at":"2027-01-02T10:00:00Z","delivered_at":null,"delivery_outcome":"pending","acknowledged_at":null,"acknowledged_by_user_id":null}`

func TestAlertRules(t *testing.T) {
	rec := newRecorder(t,
		ok(`{"data":[`+alertRuleJSON+`],"next_cursor":null,"alert_types":[{"type":"vm_burst","title":"Many servers created","description":"d",
"cadence":"minute","severity":"warning","parameters":[{"name":"count","description":"Servers","default":5,"min":2,"max":1000}]}],"database_alert_rules":{"managed_on":"database","path":"/public/v1/databases/{database_id}/alert-rules","description":"On each database."}}`),
		status(201, alertRuleJSON), ok(alertRuleJSON), status(204, ``), status(202, strings.Replace(alertJSON, `"test":false`, `"test":true`, 1)))
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()

	list, err := c.Alerts.ListRules(ctx)
	if err != nil || len(list.Data) != 1 || list.NextCursor != nil || list.DatabaseAlertRules.ManagedOn != "database" ||
		list.AlertTypes[0].Cadence != "minute" || list.AlertTypes[0].Parameters[0].Max != 1000 {
		t.Fatalf("list %+v err %v", list, err)
	}
	r := list.Data[0]
	if r.Type != AlertTypeVMBurst || r.Parameters[AlertParamCount] != 5 || !r.Channels.Email || r.Channels.Webhook ||
		r.LastFiredAt != nil || r.LastEvaluatedAt == nil || r.CooldownMinutes != 60 {
		t.Fatalf("rule %+v", r)
	}
	if got := rec.request(0); got.Method != "GET" || got.URL.Path != "/public/v1/alert-rules" || got.URL.RawQuery != "" {
		t.Fatalf("list sent %s %s?%s", got.Method, got.URL.Path, got.URL.RawQuery)
	}

	_, err = c.Alerts.CreateRule(ctx, CreateAlertRuleRequest{
		Type: AlertTypeVMBurst, Parameters: map[string]int64{AlertParamCount: 8},
		Channels: &AlertChannels{Inbox: true}, CooldownMinutes: Ptr(30),
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"type":"vm_burst","parameters":{"count":8},"channels":{"email":false,"inbox":true,"webhook":false},"cooldown_minutes":30}`; rec.bodies[1] != want {
		t.Fatalf("create body %s, want %s", rec.bodies[1], want)
	}
	if rec.request(1).Header.Get("Idempotency-Key") == "" {
		t.Fatal("create sent no Idempotency-Key")
	}

	// Only what is set is sent; channels, when set, are sent whole.
	_, err = c.Alerts.UpdateRule(ctx, "alr_1", UpdateAlertRuleRequest{Enabled: Ptr(false),
		Channels: &AlertChannels{Email: true, EmailRecipients: []string{"usr_2"}}})
	if err != nil {
		t.Fatal(err)
	}
	if got := rec.request(2); got.Method != "PATCH" || got.URL.Path != "/public/v1/alert-rules/alr_1" ||
		rec.bodies[2] != `{"enabled":false,"channels":{"email":true,"email_recipients":["usr_2"],"inbox":false,"webhook":false}}` {
		t.Fatalf("update sent %s %s %s", got.Method, got.URL.Path, rec.bodies[2])
	}

	if err := c.Alerts.DeleteRule(ctx, "alr_1"); err != nil {
		t.Fatal(err)
	}
	if got := rec.request(3); got.Method != "DELETE" || got.URL.Path != "/public/v1/alert-rules/alr_1" {
		t.Fatalf("delete sent %s %s", got.Method, got.URL.Path)
	}

	a, err := c.Alerts.TestRule(ctx, "alr_1")
	if err != nil || !a.Test || a.ID != "alt_1" {
		t.Fatalf("test %+v err %v", a, err)
	}
	if got := rec.request(4); got.Method != "POST" || got.URL.Path != "/public/v1/alert-rules/alr_1/test" || rec.bodies[4] != "" {
		t.Fatalf("test sent %s %s %q", got.Method, got.URL.Path, rec.bodies[4])
	}
}

func TestAlertsListAndAcknowledge(t *testing.T) {
	acked := strings.NewReplacer(`"acknowledged_at":null`, `"acknowledged_at":"2027-01-02T11:00:00Z"`,
		`"acknowledged_by_user_id":null`, `"acknowledged_by_user_id":"usr_1"`).Replace(alertJSON)
	rec := newRecorder(t, ok(`{"data":[`+alertJSON+`],"next_cursor":"c2"}`), ok(`{"data":[`+alertJSON+`],"next_cursor":null}`), ok(acked))
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	n := 0
	for a, err := range c.Alerts.All(ctx, &PageParams{Limit: 1}) {
		if err != nil {
			t.Fatal(err)
		}
		if a.Severity != AlertSeverityWarning || a.SummarySource != "template" || a.Facts[0].Value != "7" ||
			a.Links[0].Path != "/activity" || a.Channels.EmailRecipients[0] != "usr_2" || a.DeliveredAt != nil || a.AcknowledgedAt != nil {
			t.Fatalf("alert %+v", a)
		}
		n++
	}
	if n != 2 || rec.request(0).URL.Path != "/public/v1/alerts" || rec.request(0).URL.Query().Get("limit") != "1" ||
		rec.request(1).URL.Query().Get("cursor") != "c2" {
		t.Fatalf("all yielded %d; queries %q %q", n, rec.request(0).URL.RawQuery, rec.request(1).URL.RawQuery)
	}
	a, err := c.Alerts.Acknowledge(ctx, "alt_1")
	if err != nil || a.AcknowledgedAt == nil || *a.AcknowledgedByUserID != "usr_1" {
		t.Fatalf("ack %+v err %v", a, err)
	}
	if got := rec.request(2); got.Method != "POST" || got.URL.Path != "/public/v1/alerts/alt_1/acknowledge" || got.Header.Get("Idempotency-Key") == "" {
		t.Fatalf("ack sent %s %s", got.Method, got.URL.Path)
	}
}

func TestAlertErrors(t *testing.T) {
	rec := newRecorder(t,
		status(402, `{"title":"Pantech Pro required","code":"PRO_REQUIRED","detail":"Monitoring and alerts are part of Pantech Pro."}`),
		status(409, `{"title":"Alert rule already exists","code":"ALERT_RULE_EXISTS"}`),
		status(422, `{"title":"Validation failed","code":"VALIDATION_FAILED","errors":[{"field":"parameters.count","code":"OUT_OF_RANGE","message":"2 to 1000"}]}`),
		status(404, `{"title":"Alert not found","code":"ALERT_NOT_FOUND"}`))
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	if _, err := c.Alerts.ListRules(ctx); !IsCode(err, CodeProRequired) {
		t.Fatalf("list: %v", err)
	}
	if _, err := c.Alerts.CreateRule(ctx, CreateAlertRuleRequest{Type: AlertTypeTeamChange}); !IsCode(err, CodeAlertRuleExists) || rec.count() != 2 {
		t.Fatalf("create: %v after %d requests", err, rec.count())
	}
	_, err := c.Alerts.UpdateRule(ctx, "alr_1", UpdateAlertRuleRequest{Parameters: map[string]int64{AlertParamCount: 1}})
	if e, ok := AsError(err); !ok || !e.HasField("parameters.count", CodeOutOfRange) {
		t.Fatalf("update: %v", err)
	}
	if _, err := c.Alerts.Acknowledge(ctx, "alt_9"); !IsCode(err, CodeAlertNotFound) {
		t.Fatalf("ack: %v", err)
	}
	// A path id of ".." is refused before anything is sent.
	if err := c.Alerts.DeleteRule(ctx, ".."); err == nil || rec.count() != 4 {
		t.Fatalf("delete ..: %v after %d requests", err, rec.count())
	}
}

func TestGetAlertRule(t *testing.T) {
	rec := newRecorder(t, ok(alertRuleJSON), status(404, `{"title":"Alert rule not found","code":"ALERT_RULE_NOT_FOUND"}`))
	c := newTestClientAt(t, rec.srv.URL)
	r, err := c.Alerts.GetRule(context.Background(), "alr_1")
	if err != nil || r.ID != "alr_1" || rec.request(0).Method != "GET" || rec.request(0).URL.Path != "/public/v1/alert-rules/alr_1" {
		t.Fatalf("get %+v err %v", r, err)
	}
	if _, err := c.Alerts.GetRule(context.Background(), "alr_9"); !IsCode(err, CodeAlertRuleNotFound) {
		t.Fatalf("404: %v", err)
	}
}

// Creating a rule replays on its Idempotency-Key, so a lost answer is
// retried with the same key; changing, deleting, testing and acknowledging do
// not replay and are sent once.
func TestAlertWritesRetryOnlyWhereReplayed(t *testing.T) {
	rec := newRecorder(t, status(503, `{}`), status(201, alertRuleJSON))
	c := newTestClientAt(t, rec.srv.URL)
	if _, err := c.Alerts.CreateRule(context.Background(), CreateAlertRuleRequest{Type: AlertTypeVMBurst}); err != nil || rec.count() != 2 {
		t.Fatalf("create: %v after %d requests", err, rec.count())
	}
	if k0, k1 := rec.request(0).Header.Get("Idempotency-Key"), rec.request(1).Header.Get("Idempotency-Key"); k0 == "" || k0 != k1 {
		t.Fatalf("retry keys %q %q", k0, k1)
	}
}
