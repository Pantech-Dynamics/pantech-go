package pantech

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

const appJSON = `{"slug":"wordpress","name":"WordPress","version":"6.9","summary":"s","description":"d","category":"cms",
"licence":{"name":"GPL-2.0-or-later","url":"https://example.com/licence"},"min_plan_slug":"individual",
"minimums":{"vcpu":1,"memory_mb":1024,"disk_gb":25},"image_slug":"ubuntu-24-04",
"ports":[{"port":443,"protocol":"tcp","purpose":"HTTPS","admin_page":false}],"admin_mode":"preseeded",
"admin_email_required":true,"domain_supported":true,"install_minutes":5,"docs_url":"https://example.com/docs","project_url":"https://example.com"}`

func TestAppsListAndGet(t *testing.T) {
	rec := newRecorder(t, ok(`{"data":[`+appJSON+`],"next_cursor":null}`), ok(appJSON),
		status(404, `{"title":"Not found","code":"APP_NOT_FOUND","detail":"No app with this slug."}`),
		status(403, `{"title":"Forbidden","code":"APPS_NOT_ENABLED","detail":"One-click apps are not enabled for your organization yet."}`))
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	apps, err := c.Apps.List(ctx)
	if err != nil || len(apps) != 1 || apps[0].AdminMode != AppAdminModePreseeded || apps[0].Minimums.MemoryMB != 1024 ||
		apps[0].Licence.Name != "GPL-2.0-or-later" || !apps[0].AdminEmailRequired || apps[0].Ports[0].Port != 443 {
		t.Fatalf("apps %+v err %v", apps, err)
	}
	app, err := c.Apps.Get(ctx, "wordpress")
	if err != nil || app.Slug != "wordpress" || rec.request(1).URL.Path != "/public/v1/apps/wordpress" {
		t.Fatalf("app %+v err %v", app, err)
	}
	if _, err := c.Apps.Get(ctx, "nope"); !IsCode(err, CodeAppNotFound) {
		t.Fatalf("get: %v", err)
	}
	if _, err := c.Apps.List(ctx); !IsCode(err, CodeAppsNotEnabled) {
		t.Fatalf("list: %v", err)
	}
}

func TestInstanceCreateWithApp(t *testing.T) {
	rec := newRecorder(t, status(202, `{"id":"ord_1"}`),
		status(422, `{"title":"Invalid","code":"VALIDATION_FAILED","detail":"app_settings.admin_access_cidr: send your public IPv4 address.","errors":[{"field":"app_settings.admin_access_cidr","code":"APP_ADMIN_ACCESS_REQUIRED","message":"send your public IPv4 address"}]}`))
	c := newTestClientAt(t, rec.srv.URL)
	req := CreateInstanceRequest{Name: "blog", PlanSlug: "individual", SSHKeyID: "sshk_1", AppSlug: Ptr("wordpress"),
		AppSettings: &AppSettings{AdminEmail: Ptr("me@example.com"), Domain: Ptr("blog.example.com")}}
	if _, err := c.Instances.Create(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	var sent map[string]any
	_ = json.Unmarshal([]byte(rec.bodies[0]), &sent)
	settings, _ := sent["app_settings"].(map[string]any)
	if _, has := sent["image_slug"]; has || sent["app_slug"] != "wordpress" || settings["admin_email"] != "me@example.com" ||
		settings["domain"] != "blog.example.com" || len(settings) != 2 {
		t.Fatalf("body %s", rec.bodies[0])
	}
	_, err := c.Instances.Create(context.Background(), req)
	if e, ok := AsError(err); !ok || !e.HasField("app_settings.admin_access_cidr", CodeAppAdminAccessRequired) {
		t.Fatalf("err %v", err)
	}
}

const instanceAppJSON = `{"instance_id":"vm_1","app_slug":"ghost","app_name":"Ghost","app_version":"6","admin_mode":"first_visitor",
"admin_username":null,"admin_email":null,"domain":null,"url":"https://203.0.113.9","password_available":false,"password_shown":false,
"admin_access_cidr":"198.51.100.7/32","admin_open":false,"firewall_managed":true,"public_ip_state":"none",
"ports":[{"port":443,"purpose":"HTTPS","source":"198.51.100.7/32"}],"install_minutes":4,"docs_url":null,"instance_state":"running"}`

func TestInstanceAppGetAndOpenAdmin(t *testing.T) {
	rec := newRecorder(t, ok(instanceAppJSON), ok(strings.Replace(instanceAppJSON, `"admin_open":false`, `"admin_open":true`, 1)),
		status(409, `{"title":"Conflict","code":"APP_FIREWALL_NOT_MANAGED","detail":"Open the port in your own firewall."}`),
		status(404, `{"title":"Not found","code":"INSTANCE_APP_NOT_FOUND","detail":"This instance has no app."}`))
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	app, err := c.Instances.GetApp(ctx, "vm_1")
	if err != nil || app.AdminMode != AppAdminModeFirstVisitor || app.AdminOpen || *app.AdminAccessCIDR != "198.51.100.7/32" ||
		app.Ports[0].Source != "198.51.100.7/32" || rec.request(0).URL.Path != "/public/v1/instances/vm_1/app" {
		t.Fatalf("app %+v err %v", app, err)
	}
	app, err = c.Instances.OpenAppAdmin(ctx, "vm_1")
	if err != nil || !app.AdminOpen {
		t.Fatalf("open %+v err %v", app, err)
	}
	if r := rec.request(1); r.Method != "POST" || r.URL.Path != "/public/v1/instances/vm_1/app/open-admin" || r.Header.Get("Idempotency-Key") == "" {
		t.Fatalf("open sent %s %s", r.Method, r.URL.Path)
	}
	if _, err := c.Instances.OpenAppAdmin(ctx, "vm_1"); !IsCode(err, CodeAppFirewallNotManaged) {
		t.Fatalf("open: %v", err)
	}
	if _, err := c.Instances.GetApp(ctx, "vm_2"); !IsCode(err, CodeInstanceAppNotFound) {
		t.Fatalf("get: %v", err)
	}
}

func TestRevealAppCredentialsOnceWithoutKeyOrRetry(t *testing.T) {
	rec := newRecorder(t, ok(`{"username":"admin","password":"Sup3r-SECRET-pw","url":"https://203.0.113.9/wp-admin"}`),
		status(410, `{"title":"Gone","code":"APP_CREDENTIALS_ALREADY_SHOWN","detail":"The password was already shown."}`),
		status(403, `{"title":"Forbidden","code":"APP_CREDENTIALS_NOT_FOR_AI_APPS","detail":"An AI app cannot read app passwords."}`))
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()
	cred, err := c.Instances.RevealAppCredentials(ctx, "vm_1")
	if err != nil || cred.Password != "Sup3r-SECRET-pw" || *cred.Username != "admin" {
		t.Fatalf("cred err %v", err)
	}
	if r := rec.request(0); r.Method != "POST" || r.URL.Path != "/public/v1/instances/vm_1/app/credentials" || r.Header.Get("Idempotency-Key") != "" {
		t.Fatalf("sent %s %s key %q", r.Method, r.URL.Path, r.Header.Get("Idempotency-Key"))
	}
	holder := struct{ C *AppCredentials }{cred}
	for _, s := range []string{fmt.Sprint(cred), fmt.Sprintf("%v %+v %#v", *cred, cred, *cred), fmt.Sprintf("%+v", holder)} {
		if strings.Contains(s, "SECRET") {
			t.Fatalf("printed the password: %s", s)
		}
	}
	if _, err := c.Instances.RevealAppCredentials(ctx, "vm_1"); !IsCode(err, CodeAppCredentialsAlreadyShown) {
		t.Fatalf("second: %v", err)
	}
	if _, err := c.Instances.RevealAppCredentials(ctx, "vm_1"); !IsCode(err, CodeAppCredentialsNotForAIApps) {
		t.Fatalf("ai app: %v", err)
	}
	// An explicit key is still dropped: the answer is never replayed.
	rec = newRecorder(t, ok(`{"username":null,"password":"x","url":null}`))
	c = newTestClientAt(t, rec.srv.URL)
	if _, err := c.Instances.RevealAppCredentials(ctx, "vm_1", WithIdempotencyKey("k1")); err != nil {
		t.Fatal(err)
	}
	if k := rec.request(0).Header.Get("Idempotency-Key"); k != "" {
		t.Fatalf("sent key %q", k)
	}
}
