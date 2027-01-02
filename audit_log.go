package pantech

import (
	"context"
	"iter"
)

// AuditLogService reads the organization's audit log, part of Pantech Pro:
// members' sign-ins with their address and approximate place, and every
// change made through the console and the API, newest first. History is 13
// months.
//
// Rows are only kept for the time the organization had Pantech Pro (paid or
// granted months and the grace days after them). Kinds: `action` (a change
// made through the console or the API), `sign_in` and `account_security` (a
// member's own security change, such as a password change or a new
// passkey).
//
// Access: the key's member must hold audit_logs:Read (owners and admins do;
// a member needs a policy that names it, as `*:Read` does not), and the
// key's own policy must name audit_logs:Read: a key with no policy, even an
// owner's, cannot read the audit log (403). Then the organization must be on
// Pantech Pro, else 402 PRO_REQUIRED (CodeProRequired), or 402
// PRO_RENEWAL_REQUIRED (CodeProRenewalRequired) while a renewal is unpaid in
// its grace days. After Pro lapses, the log stays readable for the time Pro
// covered.
type AuditLogService struct{ c *Client }

// List gets one page of the audit log: GET /audit-log. Filters combine with
// AND. Pass the page's NextCursor back as params.Cursor, with the same
// filters, for the next page; it is nil on the last.
// Scope: read.
func (s *AuditLogService) List(ctx context.Context, params *AuditLogParams, opts ...RequestOption) (*Page[AuditLogEntry], error) {
	var out Page[AuditLogEntry]
	if err := s.c.Do(ctx, "GET", "/audit-log", params.values(), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// All iterates over every audit log entry matching params, newest first,
// fetching pages as needed. It stops at the first error, which it yields.
func (s *AuditLogService) All(ctx context.Context, params *AuditLogParams, opts ...RequestOption) iter.Seq2[AuditLogEntry, error] {
	var p AuditLogParams
	if params != nil {
		p = *params
	}
	return paginate(p.Cursor, func(cursor string) (*Page[AuditLogEntry], error) {
		p.Cursor = cursor
		return s.List(ctx, &p, opts...)
	})
}

// Export downloads the audit log with the same filters as List, as CSV: GET
// /audit-log/export. params.Limit is up to 5,000 rows per request (5,000
// when left out). When there are more, the returned NextCursor is the cursor
// for the next request (params.Cursor, same filters); it is empty on the
// last. Every request's CSV starts with the header row. Cells a spreadsheet
// would read as a formula are prefixed with `'`.
// Scope: read.
func (s *AuditLogService) Export(ctx context.Context, params *AuditLogParams, opts ...RequestOption) (*AuditLogExport, error) {
	var raw rawResponse
	opts = append([]RequestOption{WithRequestHeader("Accept", "text/csv")}, opts...)
	if err := s.c.Do(ctx, "GET", "/audit-log/export", params.values(), nil, &raw, opts...); err != nil {
		return nil, err
	}
	return &AuditLogExport{CSV: raw.body, NextCursor: raw.header.Get("Pantech-Next-Cursor")}, nil
}
