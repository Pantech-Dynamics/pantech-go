package pantech

import (
	"context"
	"iter"
	"net/url"
)

// TunnelsService manages Pantech Tunnel: public HTTPS addresses
// (`<name>.pfargotunnel.com`, or your own domain) that forward to a service
// on your own machine through the `pantech-tunnel` client, with no open
// inbound port. Tunnels are available to organizations they are enabled
// for; elsewhere creating one answers 403 TUNNELS_NOT_ENABLED.
//
// The client signs in with a tunnel credential. Prefer
// CreateCredential with Enrollment: true, which returns a one-time code to
// run on the machine itself, so the long-lived secret never passes through
// your scripts, logs or chat history.
type TunnelsService struct{ c *Client }

func tunnelPath(tunnelID string) string { return "/tunnels/" + url.PathEscape(tunnelID) }

func tunnelDomainPath(tunnelID, domainID string) string {
	return tunnelPath(tunnelID) + "/domains/" + url.PathEscape(domainID)
}

// List lists one page of tunnels: GET /tunnels.
// Scope: read.
func (s *TunnelsService) List(ctx context.Context, params *PageParams, opts ...RequestOption) (*Page[Tunnel], error) {
	var out Page[Tunnel]
	if err := s.c.Do(ctx, "GET", "/tunnels", params.values(), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// All iterates over every tunnel, fetching pages as needed. It stops at the
// first error, which it yields.
func (s *TunnelsService) All(ctx context.Context, params *PageParams, opts ...RequestOption) iter.Seq2[Tunnel, error] {
	var p PageParams
	if params != nil {
		p = *params
	}
	return paginate(p.Cursor, func(cursor string) (*Page[Tunnel], error) {
		p.Cursor = cursor
		return s.List(ctx, &p, opts...)
	})
}

// Create reserves a tunnel name: POST /tunnels. Names are 3 to 40 lowercase
// letters, digits and dashes, start with a letter and do not end with a
// dash; names used for impersonation or phishing are refused (422
// TUNNEL_NAME_BLOCKED). Then run the tunnel's RunCommand on your machine.
// The first tunnel is free; another needs billing set up and is billed per
// hour while it exists. A retry with the same Idempotency-Key returns the
// tunnel the first attempt reserved.
// Scope: write.
func (s *TunnelsService) Create(ctx context.Context, req CreateTunnelRequest, opts ...RequestOption) (*Tunnel, error) {
	var out Tunnel
	if err := s.c.Do(ctx, "POST", "/tunnels", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get gets one tunnel: GET /tunnels/{tunnel_id}.
// Scope: read.
func (s *TunnelsService) Get(ctx context.Context, tunnelID string, opts ...RequestOption) (*Tunnel, error) {
	var out Tunnel
	if err := s.c.Do(ctx, "GET", tunnelPath(tunnelID), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update changes a tunnel's description: PATCH /tunnels/{tunnel_id}.
// Scope: write.
func (s *TunnelsService) Update(ctx context.Context, tunnelID string, req UpdateTunnelRequest, opts ...RequestOption) (*Tunnel, error) {
	var out Tunnel
	if err := s.c.Do(ctx, "PATCH", tunnelPath(tunnelID), nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete deletes a tunnel and its custom domains: DELETE /tunnels/{tunnel_id}.
// Connected clients are disconnected within 15 seconds. The name stays reserved to the
// organization for 7 days. Destructive: an AI app's key needs the delete
// scope.
// Scope: write.
func (s *TunnelsService) Delete(ctx context.Context, tunnelID string, opts ...RequestOption) error {
	return s.c.Do(ctx, "DELETE", tunnelPath(tunnelID), nil, nil, nil, opts...)
}

// ListDomains lists a tunnel's custom domains: GET /tunnels/{tunnel_id}/domains.
// Scope: read.
func (s *TunnelsService) ListDomains(ctx context.Context, tunnelID string, opts ...RequestOption) ([]TunnelCustomDomain, error) {
	return listAll[TunnelCustomDomain](ctx, s.c, tunnelPath(tunnelID)+"/domains", nil, opts...)
}

// AddDomain adds one of your own host names to a tunnel:
// POST /tunnels/{tunnel_id}/domains. Create the returned Records at your DNS
// host, then call VerifyDomain. The edges serve the host name once it is
// verified and has a certificate (Serving).
// Scope: write.
func (s *TunnelsService) AddDomain(ctx context.Context, tunnelID string, req AddTunnelDomainRequest, opts ...RequestOption) (*TunnelCustomDomain, error) {
	var out TunnelCustomDomain
	if err := s.c.Do(ctx, "POST", tunnelPath(tunnelID)+"/domains", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateDomain sets or removes a custom domain's certificate:
// PATCH /tunnels/{tunnel_id}/domains/{tunnel_domain_id}. A certificate that
// is not issued or does not cover the host name is 422
// TUNNEL_DOMAIN_CERTIFICATE_INVALID.
// Scope: write.
func (s *TunnelsService) UpdateDomain(ctx context.Context, tunnelID, domainID string, req UpdateTunnelDomainRequest, opts ...RequestOption) (*TunnelCustomDomain, error) {
	var out TunnelCustomDomain
	if err := s.c.Do(ctx, "PATCH", tunnelDomainPath(tunnelID, domainID), nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// RemoveDomain removes a custom domain from a tunnel:
// DELETE /tunnels/{tunnel_id}/domains/{tunnel_domain_id}. The edges stop
// serving it within 15 seconds and its certificate is released. Destructive: an AI
// app's key needs the delete scope.
// Scope: write.
func (s *TunnelsService) RemoveDomain(ctx context.Context, tunnelID, domainID string, opts ...RequestOption) error {
	return s.c.Do(ctx, "DELETE", tunnelDomainPath(tunnelID, domainID), nil, nil, nil, opts...)
}

// VerifyDomain checks a custom domain's DNS records now:
// POST /tunnels/{tunnel_id}/domains/{tunnel_domain_id}/verify, instead of
// waiting for the next automatic check (every 5 minutes, for up to 72
// hours). Records not
// found yet are 409 TUNNEL_DOMAIN_NOT_VERIFIED, with Found false on each
// missing record when you get the domain again; DNS changes can take a few
// minutes to be seen. 409 TUNNEL_DOMAIN_TAKEN means the host name is
// verified on another tunnel, so this domain cannot serve it: remove this
// domain, or remove the name from the other tunnel first.
// Scope: write.
func (s *TunnelsService) VerifyDomain(ctx context.Context, tunnelID, domainID string, opts ...RequestOption) (*TunnelCustomDomain, error) {
	var out TunnelCustomDomain
	if err := s.c.Do(ctx, "POST", tunnelDomainPath(tunnelID, domainID)+"/verify", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListCredentials lists one page of tunnel credentials, without their
// secrets: GET /tunnel-credentials.
// Scope: read.
func (s *TunnelsService) ListCredentials(ctx context.Context, params *PageParams, opts ...RequestOption) (*Page[TunnelCredential], error) {
	var out Page[TunnelCredential]
	if err := s.c.Do(ctx, "GET", "/tunnel-credentials", params.values(), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// AllCredentials iterates over every tunnel credential, fetching pages as
// needed. It stops at the first error, which it yields.
func (s *TunnelsService) AllCredentials(ctx context.Context, params *PageParams, opts ...RequestOption) iter.Seq2[TunnelCredential, error] {
	var p PageParams
	if params != nil {
		p = *params
	}
	return paginate(p.Cursor, func(cursor string) (*Page[TunnelCredential], error) {
		p.Cursor = cursor
		return s.ListCredentials(ctx, &p, opts...)
	})
}

// CreateCredential creates a tunnel credential: POST /tunnel-credentials.
// With Enrollment: true (recommended) the answer carries a one-time login
// code, valid 15 minutes, for `pantech-tunnel login --code …` on the machine
// that runs the client; otherwise the secret (`ptc_…`). Either is shown only
// in this answer.
//
// The API never answers a repeated Idempotency-Key with the secret again
// (409 TUNNEL_CREDENTIAL_REPLAYED), so this call is not retried after a lost
// answer: list the credentials and revoke one that was never received. The
// returned value never prints the secret, the code or the login command
// with fmt.
// Scope: write.
func (s *TunnelsService) CreateCredential(ctx context.Context, req CreateTunnelCredentialRequest, opts ...RequestOption) (*CreatedTunnelCredential, error) {
	var out CreatedTunnelCredential
	if err := s.c.Do(ctx, "POST", "/tunnel-credentials", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// RevokeCredential revokes a tunnel credential at once:
// DELETE /tunnel-credentials/{tunnel_credential_id}. Clients signed in with
// it are disconnected within 15 seconds and cannot sign in again. Destructive: an AI app's key
// needs the delete scope.
// Scope: write.
func (s *TunnelsService) RevokeCredential(ctx context.Context, credentialID string, opts ...RequestOption) error {
	return s.c.Do(ctx, "DELETE", "/tunnel-credentials/"+url.PathEscape(credentialID), nil, nil, nil, opts...)
}

// Summary gets the organization's tunnel usage this billing period, the
// edges, where to download the client and the prices: GET /tunnel-summary.
// Scope: read.
func (s *TunnelsService) Summary(ctx context.Context, opts ...RequestOption) (*TunnelSummary, error) {
	var out TunnelSummary
	if err := s.c.Do(ctx, "GET", "/tunnel-summary", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
