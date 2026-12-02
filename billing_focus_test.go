package pantech

import (
	"context"
	"testing"
)

func TestBillingGetFocusExportAsksForJSON(t *testing.T) {
	rec := newRecorder(t, ok(`{"month":"2026-11","focus_version":"1.2","columns":["BilledCost","BillingCurrency","ChargeCategory","ProviderName"],
"rows":[{"BilledCost":"12.50","BillingCurrency":"USD","ChargeCategory":"Usage","ProviderName":"Pantech"},
{"BilledCost":"-2.00","BillingCurrency":"USD","ChargeCategory":"Credit","ProviderName":"Pantech"}]}`))
	c := newTestClientAt(t, rec.srv.URL)
	exp, err := c.Billing.GetFocusExport(context.Background(), "2026-11")
	if err != nil {
		t.Fatal(err)
	}
	r := rec.request(0)
	if r.Method != "GET" || r.URL.Path != "/public/v1/billing/focus" {
		t.Fatalf("sent %s %s", r.Method, r.URL.Path)
	}
	if q := r.URL.Query(); q.Get("month") != "2026-11" || q.Get("format") != "json" {
		t.Fatalf("query %s", r.URL.RawQuery)
	}
	if exp.Month != "2026-11" || exp.FocusVersion != "1.2" || len(exp.Columns) != 4 || len(exp.Rows) != 2 {
		t.Fatalf("export %+v", exp)
	}
	if exp.Rows[0]["BilledCost"] != "12.50" || exp.Rows[1]["ChargeCategory"] != "Credit" {
		t.Fatalf("rows %+v", exp.Rows)
	}
}

func TestBillingGetFocusExportCSVReturnsTheRawFile(t *testing.T) {
	const csv = "BilledCost,BillingCurrency,ChargeCategory,ProviderName\n12.50,USD,Usage,Pantech\n"
	rec := newRecorder(t, cannedResponse{status: 200, body: csv, header: map[string]string{
		"Content-Type":        "text/csv; charset=utf-8",
		"Content-Disposition": `attachment; filename="pantech-focus-2026-11.csv"`,
	}})
	c := newTestClientAt(t, rec.srv.URL)
	out, err := c.Billing.GetFocusExportCSV(context.Background(), "2026-11")
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != csv {
		t.Fatalf("csv %q", out)
	}
	r := rec.request(0)
	if r.Header.Get("Accept") != "text/csv" || r.URL.Query().Get("format") != "csv" || r.URL.Query().Get("month") != "2026-11" {
		t.Fatalf("accept %q query %s", r.Header.Get("Accept"), r.URL.RawQuery)
	}
}

func TestBillingGetFocusExportInvalidMonth(t *testing.T) {
	rec := newRecorder(t, cannedResponse{status: 400, header: map[string]string{"Content-Type": "application/problem+json"},
		body: `{"title":"Bad Request","status":400,"code":"INVALID_MONTH","detail":"month must be YYYY-MM and not in the future."}`})
	c := newTestClientAt(t, rec.srv.URL)
	if _, err := c.Billing.GetFocusExport(context.Background(), "2099-01"); !IsCode(err, CodeInvalidMonth) {
		t.Fatalf("err %v", err)
	}
}

func TestInstancesGetAccess(t *testing.T) {
	rec := newRecorder(t, ok(`{"window_days":7,"available":true,"since":"2026-11-24T10:00:00Z","until":"2026-12-01T10:00:00Z",
"sources":[{"ip":"203.0.113.7","port":22,"service":"ssh","count":41,"first_seen":"2026-11-25T08:00:00Z","last_seen":"2026-12-01T09:00:00Z","country":"NG","network":"Example Net"},
{"ip":"198.51.100.4","port":3389,"service":"rdp","count":3,"first_seen":"2026-11-30T01:00:00Z","last_seen":"2026-11-30T02:00:00Z","country":null,"network":null}]}`))
	c := newTestClientAt(t, rec.srv.URL)
	acc, err := c.Instances.GetAccess(context.Background(), "vm_1")
	if err != nil {
		t.Fatal(err)
	}
	if r := rec.request(0); r.Method != "GET" || r.URL.Path != "/public/v1/instances/vm_1/access" {
		t.Fatalf("sent %s %s", r.Method, r.URL.Path)
	}
	if !acc.Available || acc.WindowDays != 7 || acc.Since == nil || len(acc.Sources) != 2 {
		t.Fatalf("access %+v", acc)
	}
	ssh, rdp := acc.Sources[0], acc.Sources[1]
	if ssh.Service != "ssh" || ssh.Port != 22 || ssh.Count != 41 || *ssh.Country != "NG" || ssh.LastSeen.Day() != 1 {
		t.Fatalf("ssh %+v", ssh)
	}
	if rdp.Service != "rdp" || rdp.Country != nil || rdp.Network != nil {
		t.Fatalf("rdp %+v", rdp)
	}
}

func TestInstancesGetAccessNotCollected(t *testing.T) {
	rec := newRecorder(t, ok(`{"window_days":7,"available":false,"since":null,"until":null,"sources":[]}`))
	c := newTestClientAt(t, rec.srv.URL)
	acc, err := c.Instances.GetAccess(context.Background(), "vm_1")
	if err != nil {
		t.Fatal(err)
	}
	if acc.Available || acc.Since != nil || acc.Until != nil || len(acc.Sources) != 0 {
		t.Fatalf("access %+v", acc)
	}
}
