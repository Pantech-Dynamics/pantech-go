package pantech

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

const tunnelJSON = `{"id":"tun_1","name":"myapp","hostname":"myapp.pfargotunnel.com","url":"https://myapp.pfargotunnel.com",
"description":"","status":"online","takedown_reason":null,"connections":[{"edge":"edge-1","client_version":"1.0.0","os":"linux",
"arch":"amd64","client_address":"198.51.100.7","connected_at":"2026-12-27T10:00:00Z"}],"last_seen_at":"2026-12-27T10:05:00Z",
"traffic_this_month":{"bytes_in":10,"bytes_out":20,"requests":3},"custom_domains":[{"id":"tud_1","hostname":"app.example.com",
"status":"verified","serving":true}],"run_command":"pantech-tunnel http 3000 --name myapp","created_at":"2026-12-27T09:00:00Z"}`

const tunnelDomainJSON = `{"id":"tud_1","tunnel_id":"tun_1","hostname":"app.example.com","status":"pending_verification","serving":false,
"records":[{"type":"CNAME","name":"app.example.com","value":"myapp.pfargotunnel.com","found":false},
{"type":"TXT","name":"_pantech.app.example.com","value":"v=1","found":true}],"certificate_id":null,"verified_at":null,
"verification_deadline_at":"2026-12-30T09:00:00Z","created_at":"2026-12-27T09:00:00Z"}`

func TestTunnelsCRUD(t *testing.T) {
	rec := newRecorder(t, status(201, tunnelJSON), ok(`{"data":[`+tunnelJSON+`],"next_cursor":"c2"}`),
		ok(`{"data":[`+tunnelJSON+`],"next_cursor":null}`), ok(tunnelJSON), ok(tunnelJSON), status(204, ``))
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	tun, err := c.Tunnels.Create(ctx, CreateTunnelRequest{Name: Ptr("myapp")})
	if err != nil || tun.Status != TunnelStatusOnline || tun.TrafficThisMonth.BytesOut != 20 || tun.Connections[0].Edge != "edge-1" ||
		!tun.CustomDomains[0].Serving || tun.RunCommand == "" {
		t.Fatalf("tunnel %+v err %v", tun, err)
	}
	if rec.bodies[0] != `{"name":"myapp"}` || rec.request(0).Header.Get("Idempotency-Key") == "" {
		t.Fatalf("create body %s", rec.bodies[0])
	}
	n := 0
	for tun, err := range c.Tunnels.All(ctx, &PageParams{Limit: 1}) {
		if err != nil || tun.ID != "tun_1" {
			t.Fatalf("all: %v", err)
		}
		n++
	}
	if n != 2 || rec.request(2).URL.Query().Get("cursor") != "c2" || rec.request(1).URL.Query().Get("limit") != "1" {
		t.Fatalf("all yielded %d; second query %q", n, rec.request(2).URL.RawQuery)
	}
	if _, err := c.Tunnels.Get(ctx, "tun_1"); err != nil || rec.request(3).URL.Path != "/public/v1/tunnels/tun_1" {
		t.Fatalf("get: %v", err)
	}
	if _, err := c.Tunnels.Update(ctx, "tun_1", UpdateTunnelRequest{}); err != nil || rec.bodies[4] != `{"description":""}` {
		t.Fatalf("update: %v body %s", err, rec.bodies[4])
	}
	if err := c.Tunnels.Delete(ctx, "tun_1"); err != nil {
		t.Fatal(err)
	}
	if r := rec.request(5); r.Method != "DELETE" || r.URL.Path != "/public/v1/tunnels/tun_1" {
		t.Fatalf("delete sent %s %s", r.Method, r.URL.Path)
	}
}

func TestTunnelDomains(t *testing.T) {
	verified := strings.NewReplacer(`"status":"pending_verification"`, `"status":"verified"`, `"certificate_id":null`, `"certificate_id":"cert_1"`).Replace(tunnelDomainJSON)
	rec := newRecorder(t, status(201, tunnelDomainJSON), ok(`{"data":[`+tunnelDomainJSON+`],"next_cursor":null}`),
		status(409, `{"title":"Conflict","code":"TUNNEL_DOMAIN_NOT_VERIFIED","detail":"The CNAME record was not found yet."}`),
		ok(verified), ok(tunnelDomainJSON), status(204, ``))
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	d, err := c.Tunnels.AddDomain(ctx, "tun_1", AddTunnelDomainRequest{Hostname: "app.example.com"})
	if err != nil || d.Records[0].Type != "CNAME" || d.Records[0].Found || !d.Records[1].Found || d.VerificationDeadlineAt == nil {
		t.Fatalf("domain %+v err %v", d, err)
	}
	if rec.bodies[0] != `{"hostname":"app.example.com"}` || rec.request(0).URL.Path != "/public/v1/tunnels/tun_1/domains" {
		t.Fatalf("add body %s", rec.bodies[0])
	}
	if ds, err := c.Tunnels.ListDomains(ctx, "tun_1"); err != nil || len(ds) != 1 {
		t.Fatalf("list %v", err)
	}
	if _, err := c.Tunnels.VerifyDomain(ctx, "tun_1", "tud_1"); !IsCode(err, CodeTunnelDomainNotVerified) {
		t.Fatalf("verify: %v", err)
	}
	if r := rec.request(2); r.Method != "POST" || r.URL.Path != "/public/v1/tunnels/tun_1/domains/tud_1/verify" {
		t.Fatalf("verify sent %s %s", r.Method, r.URL.Path)
	}
	d, err = c.Tunnels.UpdateDomain(ctx, "tun_1", "tud_1", UpdateTunnelDomainRequest{CertificateID: Ptr("cert_1")})
	if err != nil || *d.CertificateID != "cert_1" || rec.bodies[3] != `{"certificate_id":"cert_1"}` {
		t.Fatalf("set cert %+v err %v body %s", d, err, rec.bodies[3])
	}
	// nil removes the certificate: it must be sent as null.
	if _, err := c.Tunnels.UpdateDomain(ctx, "tun_1", "tud_1", UpdateTunnelDomainRequest{}); err != nil || rec.bodies[4] != `{"certificate_id":null}` {
		t.Fatalf("clear cert err %v body %s", err, rec.bodies[4])
	}
	if err := c.Tunnels.RemoveDomain(ctx, "tun_1", "tud_1"); err != nil {
		t.Fatal(err)
	}
	if r := rec.request(5); r.Method != "DELETE" || r.URL.Path != "/public/v1/tunnels/tun_1/domains/tud_1" {
		t.Fatalf("remove sent %s %s", r.Method, r.URL.Path)
	}
}

func TestTunnelCredentialsNeverPrintSecrets(t *testing.T) {
	created := `{"id":"tuc_1","name":"laptop","status":"pending_enrollment","enrollment_expires_at":"2026-12-27T10:15:00Z",
"last_used_at":null,"created_at":"2026-12-27T10:00:00Z","revoked_at":null,"secret":null,"enrollment_code":"ABCDE-SECRT",
"login_command":"pantech-tunnel login --code ABCDE-SECRT"}`
	withSecret := `{"id":"tuc_2","name":"ci","status":"active","enrollment_expires_at":null,"last_used_at":null,
"created_at":"2026-12-27T10:00:00Z","revoked_at":null,"secret":"ptc_SECRETVALUE","enrollment_code":null,
"login_command":"pantech-tunnel login --secret ptc_SECRETVALUE"}`
	rec := newRecorder(t, status(201, created), status(201, withSecret),
		ok(`{"data":[{"id":"tuc_1","name":"laptop","status":"active","enrollment_expires_at":null,"last_used_at":null,"created_at":"2026-12-27T10:00:00Z","revoked_at":null}],"next_cursor":null}`),
		status(204, ``), status(409, `{"title":"Conflict","code":"TUNNEL_CREDENTIAL_REPLAYED","detail":"List your credentials and revoke one that was never received."}`))
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	cred, err := c.Tunnels.CreateCredential(ctx, CreateTunnelCredentialRequest{Name: "laptop", Enrollment: Ptr(true)})
	if err != nil || *cred.EnrollmentCode != "ABCDE-SECRT" || cred.Secret != nil || cred.Status != TunnelCredentialStatusPendingEnrollment {
		t.Fatalf("cred err %v", err)
	}
	if rec.bodies[0] != `{"name":"laptop","enrollment":true}` {
		t.Fatalf("body %s", rec.bodies[0])
	}
	cred2, err := c.Tunnels.CreateCredential(ctx, CreateTunnelCredentialRequest{Name: "ci"})
	if err != nil || *cred2.Secret != "ptc_SECRETVALUE" {
		t.Fatalf("cred2 err %v", err)
	}
	holder := struct{ A, B *CreatedTunnelCredential }{cred, cred2}
	for _, s := range []string{fmt.Sprint(cred, cred2), fmt.Sprintf("%v %+v %#v %v %+v %#v", *cred, cred, *cred, *cred2, cred2, *cred2), fmt.Sprintf("%+v", holder)} {
		if strings.Contains(s, "SECR") {
			t.Fatalf("printed a secret: %s", s)
		}
	}
	page, err := c.Tunnels.ListCredentials(ctx, nil)
	if err != nil || len(page.Data) != 1 || page.HasMore() {
		t.Fatalf("list %+v err %v", page, err)
	}
	if err := c.Tunnels.RevokeCredential(ctx, "tuc_1"); err != nil || rec.request(3).URL.Path != "/public/v1/tunnel-credentials/tuc_1" || rec.request(3).Method != "DELETE" {
		t.Fatalf("revoke: %v", err)
	}
	if _, err := c.Tunnels.CreateCredential(ctx, CreateTunnelCredentialRequest{Name: "x"}); !IsCode(err, CodeTunnelCredentialReplayed) {
		t.Fatalf("replayed: %v", err)
	}
}

func TestTunnelSummaryAndErrors(t *testing.T) {
	rec := newRecorder(t, ok(`{"domain":"pfargotunnel.com","edges":[{"id":"e1","address":"edge-1.pfargotunnel.com:7000"}],
"client_download_url":null,"period_start":"2026-12-01T00:00:00Z","period_end":"2027-01-01T00:00:00Z","tunnels":2,"free_tunnels":1,
"billable_tunnels":1,"max_tunnels":10,"data_bytes":5,"free_data_bytes":10737418240,"billable_data_bytes":0,"data_capped":false,
"interstitial":true,"prices":{"currency":"NGN","extra_tunnel_monthly_minor":150000,"data_per_gb_micros":5000000}}`),
		status(403, `{"title":"Forbidden","code":"TUNNELS_NOT_ENABLED","detail":"Pantech Tunnel is not enabled for your organization yet."}`),
		status(422, `{"title":"Invalid","code":"TUNNEL_NAME_BLOCKED","detail":"Choose another name."}`),
		status(404, `{"title":"Not found","code":"TUNNEL_NOT_FOUND","detail":"No tunnel with this id."}`))
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	sum, err := c.Tunnels.Summary(ctx)
	if err != nil || sum.Prices == nil || sum.Prices.ExtraTunnelMonthlyMinor != 150000 || sum.FreeDataBytes != 10737418240 ||
		sum.Edges[0].Address == "" || !sum.Interstitial || sum.ClientDownloadURL != nil {
		t.Fatalf("summary %+v err %v", sum, err)
	}
	if _, err := c.Tunnels.Create(ctx, CreateTunnelRequest{}); !IsCode(err, CodeTunnelsNotEnabled) {
		t.Fatalf("not enabled: %v", err)
	}
	if rec.bodies[1] != `{}` {
		t.Fatalf("empty create body %s", rec.bodies[1])
	}
	if _, err := c.Tunnels.Create(ctx, CreateTunnelRequest{Name: Ptr("secure-bank-login")}); !IsCode(err, CodeTunnelNameBlocked) {
		t.Fatalf("blocked: %v", err)
	}
	if _, err := c.Tunnels.Get(ctx, "tun_other_org"); !IsCode(err, CodeTunnelNotFound) {
		t.Fatalf("not found: %v", err)
	}
}

func TestTunnelVerifyDomainTakenElsewhere(t *testing.T) {
	rec := newRecorder(t, status(409, `{"title":"Conflict","code":"TUNNEL_DOMAIN_TAKEN","detail":"The host name is verified on another tunnel."}`))
	c := newTestClientAt(t, rec.srv.URL)
	if _, err := c.Tunnels.VerifyDomain(context.Background(), "tun_1", "tud_1"); !IsCode(err, CodeTunnelDomainTaken) {
		t.Fatalf("verify: %v", err)
	}
}
