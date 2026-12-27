package pantech

import (
	"context"
	"net/url"
)

// AppsService is the one-click app catalogue: apps Pantech installs, pinned
// and tested, on a new instance's first boot (CreateInstanceRequest.AppSlug).
// Available to organizations one-click apps are enabled for; elsewhere 403
// APPS_NOT_ENABLED.
type AppsService struct{ c *Client }

// List lists the one-click apps: GET /apps. The list is returned whole.
// Scope: read.
func (s *AppsService) List(ctx context.Context, opts ...RequestOption) ([]App, error) {
	return listAll[App](ctx, s.c, "/apps", nil, opts...)
}

// Get gets one app: GET /apps/{slug}. An unknown slug is 404 APP_NOT_FOUND.
// Scope: read.
func (s *AppsService) Get(ctx context.Context, slug string, opts ...RequestOption) (*App, error) {
	var out App
	if err := s.c.Do(ctx, "GET", "/apps/"+url.PathEscape(slug), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

func instanceAppPath(instanceID string) string {
	return "/instances/" + url.PathEscape(instanceID) + "/app"
}

// GetApp gets the one-click app installed on an instance:
// GET /instances/{instance_id}/app. An instance without one is 404
// INSTANCE_APP_NOT_FOUND.
// Scope: read.
func (s *InstancesService) GetApp(ctx context.Context, instanceID string, opts ...RequestOption) (*InstanceApp, error) {
	var out InstanceApp
	if err := s.c.Do(ctx, "GET", instanceAppPath(instanceID), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// RevealAppCredentials returns the administrator password Pantech generated
// for a `preseeded` app, once: POST /instances/{instance_id}/app/credentials.
// The API deletes the password as it returns it, so store it at once (and
// change it inside the app); a second call is 410
// APP_CREDENTIALS_ALREADY_SHOWN, and a password never shown is deleted after
// 7 days. Every call is recorded in the organization's activity.
//
// The call takes no Idempotency-Key and is never retried, because a retry
// after a lost answer would find the password gone. An AI app's key is
// refused (403 APP_CREDENTIALS_NOT_FOR_AI_APPS). The returned value never
// prints the password with fmt.
// Scope: write. Permission: instances:AppCredentials.
func (s *InstancesService) RevealAppCredentials(ctx context.Context, instanceID string, opts ...RequestOption) (*AppCredentials, error) {
	var out AppCredentials
	opts = append([]RequestOption{withoutIdempotencyKey()}, opts...)
	if err := s.c.Do(ctx, "POST", instanceAppPath(instanceID)+"/credentials", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// OpenAppAdmin opens a `first_visitor` app's admin page to everyone, once you
// have made your own account in it: POST /instances/{instance_id}/app/open-admin.
// Until then the page answers only AppSettings.AdminAccessCIDR, so nobody
// else can claim the administrator account. Pantech changes the instance's
// own firewall (or, in a VPC, adds a rule to its subnet); SSH stays limited
// to your address. An instance using a firewall you chose is 409
// APP_FIREWALL_NOT_MANAGED: open the port there yourself.
// Scope: write. Permission: instances:Update.
func (s *InstancesService) OpenAppAdmin(ctx context.Context, instanceID string, opts ...RequestOption) (*InstanceApp, error) {
	var out InstanceApp
	if err := s.c.Do(ctx, "POST", instanceAppPath(instanceID)+"/open-admin", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
