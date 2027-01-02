package pantech

import (
	"context"
	"iter"
	"net/url"
)

// AlertsService manages Monitoring and alerts, part of Pantech Pro: rules
// that tell you when something unusual happens in your organization (many
// servers created or deleted, a spend spike, a sign-in from a new country,
// an API key used from a new address, a team change, SSH or RDP open to the
// internet, high outbound traffic), and the alerts they fired. Alerts only
// tell: nothing is ever blocked or changed.
//
// Every call answers 402 PRO_REQUIRED (CodeProRequired) when the
// organization has no Pantech Pro (after it lapses, reads keep working for
// the time Pro covered), and 402 PRO_RENEWAL_REQUIRED
// (CodeProRenewalRequired) while a renewal is unpaid in its grace days; an
// owner turns Pro on or renews it from the console's billing page. Reading
// needs alerts:Read, changing needs alerts:Manage.
type AlertsService struct{ c *Client }

func alertRulePath(ruleID string) string { return "/alert-rules/" + url.PathEscape(ruleID) }

// ListRules lists the organization's alert rules, the catalogue of alert
// types with their parameters and ranges, and where the database alert rules
// are (they stay on each database): GET /alert-rules. There is at most one
// rule per type, so the list is never paged.
// Scope: read.
func (s *AlertsService) ListRules(ctx context.Context, opts ...RequestOption) (*AlertRuleList, error) {
	var out AlertRuleList
	if err := s.c.Do(ctx, "GET", "/alert-rules", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetRule gets one alert rule: GET /alert-rules/{alert_rule_id}.
// Scope: read.
func (s *AlertsService) GetRule(ctx context.Context, ruleID string, opts ...RequestOption) (*AlertRule, error) {
	var out AlertRule
	if err := s.c.Do(ctx, "GET", alertRulePath(ruleID), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateRule adds a rule: POST /alert-rules. One rule per type: a second
// answers 409 ALERT_RULE_EXISTS (CodeAlertRuleExists). A retry with the same
// Idempotency-Key returns the rule the first attempt created. Fields left out: enabled, email and inbox to
// the owners and admins, a 60-minute cooldown. Only events after the rule is
// created count.
// Scope: write.
func (s *AlertsService) CreateRule(ctx context.Context, req CreateAlertRuleRequest, opts ...RequestOption) (*AlertRule, error) {
	var out AlertRule
	if err := s.c.Do(ctx, "POST", "/alert-rules", nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateRule changes a rule: PATCH /alert-rules/{alert_rule_id}. Fields left
// nil keep their value and Parameters is merged onto the rule's, but
// Channels replaces the rule's channels as a whole: to change one channel,
// send the rule's current channels with that one changed. Any change starts
// the rule over: it is no longer firing and only events from now on count.
// The API does not replay it, so it is never retried after a lost answer.
// Scope: write.
func (s *AlertsService) UpdateRule(ctx context.Context, ruleID string, req UpdateAlertRuleRequest, opts ...RequestOption) (*AlertRule, error) {
	var out AlertRule
	if err := s.c.Do(ctx, "PATCH", alertRulePath(ruleID), nil, &req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteRule deletes a rule: DELETE /alert-rules/{alert_rule_id}. Its past
// alerts stay in the history. Deleting only stops notices, so it needs the
// write scope, not delete. It is never retried after a lost answer: a
// repeat would answer 404 ALERT_RULE_NOT_FOUND.
// Scope: write.
func (s *AlertsService) DeleteRule(ctx context.Context, ruleID string, opts ...RequestOption) error {
	return s.c.Do(ctx, "DELETE", alertRulePath(ruleID), nil, nil, nil, opts...)
}

// TestRule sends a test alert through the rule's channels (email, inbox, and
// `alert.fired` with `test: true` to subscribed webhooks), with example
// facts: POST /alert-rules/{alert_rule_id}/test. The answer is the queued
// alert (202); it is sent within seconds. At most one test a minute per
// rule: sooner answers 429 ALERT_TEST_TOO_SOON (CodeAlertTestTooSoon), which
// is returned at once rather than waited out. The API does not replay this
// route, so it is never retried after a lost answer.
// Scope: write.
func (s *AlertsService) TestRule(ctx context.Context, ruleID string, opts ...RequestOption) (*Alert, error) {
	var out Alert
	if err := s.c.Do(ctx, "POST", alertRulePath(ruleID)+"/test", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// List lists one page of the alerts the rules fired and the tests sent,
// newest first: GET /alerts. Each has a plain-English Summary and
// SuggestedAction, and Links to console pages.
// Scope: read.
func (s *AlertsService) List(ctx context.Context, params *PageParams, opts ...RequestOption) (*Page[Alert], error) {
	var out Page[Alert]
	if err := s.c.Do(ctx, "GET", "/alerts", params.values(), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// All iterates over every alert, newest first, fetching pages as needed. It
// stops at the first error, which it yields.
func (s *AlertsService) All(ctx context.Context, params *PageParams, opts ...RequestOption) iter.Seq2[Alert, error] {
	var p PageParams
	if params != nil {
		p = *params
	}
	return paginate(p.Cursor, func(cursor string) (*Page[Alert], error) {
		p.Cursor = cursor
		return s.List(ctx, &p, opts...)
	})
}

// Acknowledge marks an alert seen: POST /alerts/{alert_id}/acknowledge.
// Acknowledging again keeps the first time and person. It is never retried
// after a lost answer.
// Scope: write.
func (s *AlertsService) Acknowledge(ctx context.Context, alertID string, opts ...RequestOption) (*Alert, error) {
	var out Alert
	if err := s.c.Do(ctx, "POST", "/alerts/"+url.PathEscape(alertID)+"/acknowledge", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
