package pantech

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func TestLoadBalancerSetSecurity(t *testing.T) {
	rec := newRecorder(t, status(202, `{"operation_id":"op_1","resource_id":"lb_1","status":"submitting"}`),
		status(202, `{"operation_id":"","resource_id":"lb_1","status":"succeeded"}`))
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	sec := LoadBalancerSecurity{
		WAF:            &LoadBalancerWAF{Mode: WAFModeDetect, Exclusions: []LoadBalancerWAFExclusion{{PathPrefix: "/api/upload", RuleIDs: []int{942100}}}},
		RateLimits:     []LoadBalancerRateLimit{{PathPrefix: Ptr("/login"), Requests: 10, WindowSeconds: 60, Action: "429"}},
		IPDeny:         []string{"203.0.113.0/24"},
		Geo:            &LoadBalancerGeoRules{BlockCountries: []string{"XX"}},
		TrustedProxies: &LoadBalancerTrustedProxies{Preset: "cloudflare"},
		CIDRPresets:    []string{"cloudflare"},
	}
	acc, err := c.LoadBalancers.SetSecurity(ctx, "lb_1", sec)
	if err != nil || acc.OperationID != "op_1" {
		t.Fatalf("accepted %+v err %v", acc, err)
	}
	if r := rec.request(0); r.Method != "PUT" || r.URL.Path != "/public/v1/load-balancers/lb_1/security" || r.Header.Get("Idempotency-Key") == "" {
		t.Fatalf("sent %s %s", r.Method, r.URL.Path)
	}
	want := `{"waf":{"mode":"detect","exclusions":[{"path_prefix":"/api/upload","rule_ids":[942100]}]},` +
		`"rate_limits":[{"path_prefix":"/login","requests":10,"window_seconds":60,"action":"429"}],"ip_deny":["203.0.113.0/24"],` +
		`"geo":{"block_countries":["XX"]},"trusted_proxies":{"preset":"cloudflare"},"cidr_presets":["cloudflare"]}`
	if rec.bodies[0] != want {
		t.Fatalf("body %s", rec.bodies[0])
	}
	// An empty configuration switches everything off.
	acc, err = c.LoadBalancers.SetSecurity(ctx, "lb_1", LoadBalancerSecurity{})
	if err != nil || rec.bodies[1] != `{}` || acc.OperationID != "" {
		t.Fatalf("off: %v body %s", err, rec.bodies[1])
	}
}

func TestLoadBalancerSecurityFieldsAndErrors(t *testing.T) {
	lb := `{"id":"lb_1","kind":"appliance","protocol":"https","appliance":{"vcpu":2,"memory_mb":2048,"waf_capable":true},
"security":{"waf":{"mode":"block","paranoia":1,"fail_closed":false,"body_inspect_limit_kb":16,"disabled_rule_ids":[],"exclusions":[]},
"rate_limits":[],"ip_allow":[],"ip_deny":[],"geo":{"block_countries":[],"allow_countries":[]},
"trusted_proxies":{"preset":"none","cidrs":[],"header":null},"cidr_presets":[]},
"waf_status":{"state":"active","reported_at":"2026-12-27T10:00:00Z","engine_down_since":null}}`
	rec := newRecorder(t, ok(lb),
		status(422, `{"title":"Invalid","code":"VALIDATION_FAILED","detail":"security.waf.mode: use off, detect or block.","errors":[{"field":"security.waf.mode","code":"INVALID_WAF_MODE","message":"use off, detect or block"}]}`),
		status(403, `{"title":"Forbidden","code":"LOAD_BALANCER_SECURITY_NOT_ENABLED","detail":"Load balancer security is not enabled for your organization yet."}`),
		status(422, `{"title":"Invalid","code":"INVALID_CIDR","detail":"cidr_list[0] is not an IPv4 CIDR."}`))
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	got, err := c.LoadBalancers.Get(ctx, "lb_1")
	if err != nil || !got.Appliance.WAFCapable || got.Security.WAF.Mode != WAFModeBlock || got.Security.WAF.BodyInspectLimitKB != 16 ||
		got.WAFStatus.State != "active" || got.WAFStatus.EngineDownSince != nil || got.Security.TrustedProxies.Preset != "none" {
		t.Fatalf("lb %+v err %v", got, err)
	}
	_, err = c.LoadBalancers.SetSecurity(ctx, "lb_1", LoadBalancerSecurity{WAF: &LoadBalancerWAF{Mode: "on"}})
	if e, ok := AsError(err); !ok || !e.HasField("security.waf.mode", CodeInvalidWAFMode) {
		t.Fatalf("err %v", err)
	}
	if _, err := c.LoadBalancers.SetSecurity(ctx, "lb_1", LoadBalancerSecurity{}); !IsCode(err, CodeLoadBalancerSecurityNotEnabled) {
		t.Fatalf("err %v", err)
	}
	if _, err := c.LoadBalancers.Create(ctx, CreateLoadBalancerRequest{Name: "x", PublicPort: 443, CIDRList: &[]string{"bad"}}); !IsCode(err, CodeInvalidCIDR) {
		t.Fatalf("err %v", err)
	}
}

func TestLoadBalancerCreateWithSecurity(t *testing.T) {
	rec := newRecorder(t, status(202, `{"operation_id":"op_1","resource_id":"lb_1","status":"submitting"}`))
	c := newTestClientAt(t, rec.srv.URL)
	_, err := c.LoadBalancers.Create(context.Background(), CreateLoadBalancerRequest{Name: "web", PublicPort: 443, Protocol: Ptr("https"),
		CertificateID: Ptr("cert_1"), Security: &LoadBalancerSecurity{WAF: &LoadBalancerWAF{Mode: WAFModeDetect}}})
	if err != nil {
		t.Fatal(err)
	}
	var sent map[string]json.RawMessage
	_ = json.Unmarshal([]byte(rec.bodies[0]), &sent)
	if string(sent["security"]) != `{"waf":{"mode":"detect"}}` {
		t.Fatalf("body %s", rec.bodies[0])
	}
}

func TestLoadBalancerWAFEventsAndIPPreset(t *testing.T) {
	ev := `{"id":"wev_1","occurred_at":"2026-12-27T10:00:00Z","rule_id":942100,"severity":"CRITICAL","message":"SQL injection",
"uri":"/search?q=1","client_ip":"198.51.100.7","action":"blocked","request_id":"req_1"}`
	rec := newRecorder(t, ok(`{"data":[`+ev+`],"next_cursor":"n2"}`), ok(`{"data":[`+ev+`],"next_cursor":null}`),
		ok(`{"name":"cloudflare","cidrs":["173.245.48.0/20"],"updated_at":null,"source":"https://example.com/ips"}`),
		status(404, `{"title":"Not found","code":"IP_PRESET_NOT_FOUND","detail":"No such preset."}`))
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	since := time.Date(2026, 12, 27, 9, 0, 0, 0, time.FixedZone("WAT", 3600))
	n := 0
	for e, err := range c.LoadBalancers.AllWAFEvents(ctx, "lb_1", &ListWAFEventsParams{Action: "blocked", RuleID: 942100, Since: since, Limit: 1}) {
		if err != nil || e.RuleID != 942100 || *e.ClientIP != "198.51.100.7" {
			t.Fatalf("event %+v err %v", e, err)
		}
		n++
	}
	q := rec.request(0).URL.Query()
	if n != 2 || q.Get("action") != "blocked" || q.Get("rule_id") != "942100" || q.Get("since") != "2026-12-27T08:00:00Z" ||
		q.Get("limit") != "1" || q.Has("until") || rec.request(1).URL.Query().Get("cursor") != "n2" {
		t.Fatalf("n %d query %q", n, rec.request(0).URL.RawQuery)
	}
	if rec.request(0).URL.Path != "/public/v1/load-balancers/lb_1/waf-events" {
		t.Fatalf("path %s", rec.request(0).URL.Path)
	}
	p, err := c.LoadBalancers.GetIPPreset(ctx, "cloudflare")
	if err != nil || p.CIDRs[0] != "173.245.48.0/20" || rec.request(2).URL.Path != "/public/v1/ip-presets/cloudflare" {
		t.Fatalf("preset %+v err %v", p, err)
	}
	if _, err := c.LoadBalancers.GetIPPreset(ctx, "nope"); !IsCode(err, CodeIPPresetNotFound) {
		t.Fatalf("err %v", err)
	}
}

func TestSecurityGroupRuleSourcePreset(t *testing.T) {
	rec := newRecorder(t, status(202, `{"operation_id":"op_1","resource_id":"sg_1","status":"submitting"}`))
	c := newTestClientAt(t, rec.srv.URL)
	_, err := c.SecurityGroups.ReplaceRules(context.Background(), "sg_1", ReplaceSecurityGroupRulesRequest{Rules: []SecurityGroupRule{
		{Direction: "ingress", Protocol: "tcp", PortRange: "443", SourcePreset: Ptr("cloudflare")},
		{Direction: "ingress", Protocol: "tcp", PortRange: "22", CIDR: "198.51.100.7/32"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"rules":[{"direction":"ingress","protocol":"tcp","port_range":"443","cidr":"","source_preset":"cloudflare"},` +
		`{"direction":"ingress","protocol":"tcp","port_range":"22","cidr":"198.51.100.7/32"}]}`
	if rec.bodies[0] != want {
		t.Fatalf("body %s", rec.bodies[0])
	}
}
