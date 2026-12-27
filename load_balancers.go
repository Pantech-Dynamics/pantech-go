package pantech

import (
	"context"
	"iter"
	"net/url"
)

// LoadBalancersService manages load balancers.
type LoadBalancersService struct{ c *Client }

// List lists load balancers: GET /load-balancers.
// Scope: read.
// It follows next_cursor until the list ends, so the slice holds every item.
func (s *LoadBalancersService) List(ctx context.Context, params *ListLoadBalancersParams, opts ...RequestOption) ([]LoadBalancer, error) {
	return listAll[LoadBalancer](ctx, s.c, "/load-balancers", params.values(), opts...)
}

// Create creates a load balancer: POST /load-balancers.
// Scope: write.
func (s *LoadBalancersService) Create(ctx context.Context, req CreateLoadBalancerRequest, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "POST", "/load-balancers", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get gets a load balancer: GET /load-balancers/{load_balancer_id}.
// Scope: read.
func (s *LoadBalancersService) Get(ctx context.Context, loadBalancerID string, opts ...RequestOption) (*LoadBalancer, error) {
	var out LoadBalancer
	if err := s.c.Do(ctx, "GET", "/load-balancers/"+url.PathEscape(loadBalancerID), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update changes a load balancer: PATCH /load-balancers/{load_balancer_id}.
// Scope: write.
func (s *LoadBalancersService) Update(ctx context.Context, loadBalancerID string, req UpdateLoadBalancerRequest, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "PATCH", "/load-balancers/"+url.PathEscape(loadBalancerID), nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete deletes a load balancer: DELETE /load-balancers/{load_balancer_id}.
// Scope: write.
func (s *LoadBalancersService) Delete(ctx context.Context, loadBalancerID string, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "DELETE", "/load-balancers/"+url.PathEscape(loadBalancerID), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetSecurity replaces an `https` appliance load balancer's security
// settings with the ones sent: PUT /load-balancers/{load_balancer_id}/security.
// Send the whole configuration; anything left out is switched off. The load
// balancer reloads without dropping connections. Settings that change
// nothing return an empty OperationID.
//
// The WAF (Mode `detect` or `block`) and country rules are a paid add-on,
// billed per load balancer per hour while the WAF is on, and need a load
// balancer built for the WAF (Appliance.WAFCapable). Rate limits, IP lists,
// trusted proxies and CIDR presets are free. Available once load balancer
// security is enabled for the organization (403
// LOAD_BALANCER_SECURITY_NOT_ENABLED otherwise).
// Scope: write. Permission: load_balancers:UpdateSecurity.
func (s *LoadBalancersService) SetSecurity(ctx context.Context, loadBalancerID string, req LoadBalancerSecurity, opts ...RequestOption) (*Accepted, error) {
	var out Accepted
	if err := s.c.Do(ctx, "PUT", "/load-balancers/"+url.PathEscape(loadBalancerID)+"/security", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListWAFEvents lists one page of requests the WAF matched, newest first:
// GET /load-balancers/{load_balancer_id}/waf-events. Events hold visitors'
// addresses and request paths, so this read needs the write scope.
// Scope: write. Permission: load_balancers:ReadWafEvents.
func (s *LoadBalancersService) ListWAFEvents(ctx context.Context, loadBalancerID string, params *ListWAFEventsParams, opts ...RequestOption) (*Page[WAFEvent], error) {
	var out Page[WAFEvent]
	if err := s.c.Do(ctx, "GET", "/load-balancers/"+url.PathEscape(loadBalancerID)+"/waf-events", params.values(), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// AllWAFEvents iterates over every WAF event matching params, fetching pages
// as needed. It stops at the first error, which it yields.
func (s *LoadBalancersService) AllWAFEvents(ctx context.Context, loadBalancerID string, params *ListWAFEventsParams, opts ...RequestOption) iter.Seq2[WAFEvent, error] {
	var p ListWAFEventsParams
	if params != nil {
		p = *params
	}
	return paginate(p.Cursor, func(cursor string) (*Page[WAFEvent], error) {
		p.Cursor = cursor
		return s.ListWAFEvents(ctx, loadBalancerID, &p, opts...)
	})
}

// GetIPPreset gets a managed set of address ranges, such as `cloudflare`:
// GET /ip-presets/{preset}. Use it to see what LoadBalancerSecurity's
// CIDRPresets, TrustedProxies.Preset and SecurityGroupRule.SourcePreset
// admit.
// Scope: read.
func (s *LoadBalancersService) GetIPPreset(ctx context.Context, preset string, opts ...RequestOption) (*IPPreset, error) {
	var out IPPreset
	if err := s.c.Do(ctx, "GET", "/ip-presets/"+url.PathEscape(preset), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
