package pantech

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Error is an error answer from the API: an application/problem+json document
// with a stable Code to branch on (never branch on Detail, which is prose).
type Error struct {
	// Status is the HTTP status code.
	Status int
	// Code is the stable problem code, such as RESOURCE_NOT_FOUND or
	// VALIDATION_FAILED. It is empty when the answer was not a problem
	// document (for example a proxy's error page).
	Code string
	// Title is the short, fixed summary of the problem type.
	Title string
	// Detail says what went wrong and what to do, in plain language. It is
	// safe to show to users.
	Detail string
	// RequestID identifies the request; quote it to support.
	RequestID string
	// Type is the problem type URI.
	Type string
	// Errors names each invalid field of a 422 VALIDATION_FAILED.
	Errors []FieldError
	// RetryAfter is the wait the API asked for (on 429 and some 503s), or 0.
	RetryAfter time.Duration
	// GraceUntil, on 402 PRO_RENEWAL_REQUIRED, is when Pantech Pro lapses
	// unless it is renewed; nil otherwise.
	GraceUntil *time.Time
	// AmountNeededMinor, TotalMinor and CreditBalanceMinor, on 402
	// PRO_RENEWAL_REQUIRED, are how much more credit the month needs, the
	// month's total with VAT and the organization's credit, in minor units of
	// Currency; nil otherwise. They are also nil on PRO_RENEWAL_REQUIRED when
	// the caller may not read Pantech Pro's billing, so check each pointer
	// before using it, even after IsCode(err, CodeProRenewalRequired).
	AmountNeededMinor  *int64
	TotalMinor         *int64
	CreditBalanceMinor *int64
	// Currency is the currency of those amounts (NGN or USD), or empty when
	// they are nil.
	Currency string
}

// FieldError is one invalid field of a validation failure.
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Error reads like "Instance not found (RESOURCE_NOT_FOUND, status 404,
// request req_…)", followed by any field errors.
func (e *Error) Error() string {
	msg := e.Detail
	if msg == "" || (len(e.Errors) > 0 && msg == fieldErrorsDetail(e.Errors)) {
		// A 422's detail repeats its field errors, listed below: show
		// the title instead.
		msg = e.Title
	}
	if msg == "" {
		msg = http.StatusText(e.Status)
	}
	var b strings.Builder
	b.WriteString("pantech: ")
	b.WriteString(msg)
	parts := []string{}
	if e.Code != "" {
		parts = append(parts, e.Code)
	}
	parts = append(parts, fmt.Sprintf("status %d", e.Status))
	if e.RequestID != "" {
		parts = append(parts, "request "+e.RequestID)
	}
	b.WriteString(" (" + strings.Join(parts, ", ") + ")")
	for _, fe := range e.Errors {
		text := fe.Message
		if text == "" {
			text = fe.Code
		}
		if fe.Field != "" {
			fmt.Fprintf(&b, "; %s: %s", fe.Field, text)
		} else {
			fmt.Fprintf(&b, "; %s", text)
		}
	}
	return b.String()
}

// HasField reports whether a validation failure names field with code.
func (e *Error) HasField(field, code string) bool {
	for _, fe := range e.Errors {
		if fe.Field == field && fe.Code == code {
			return true
		}
	}
	return false
}

// IsCode reports whether err is, or wraps, an *Error with this problem code,
// for example IsCode(err, "RESOURCE_NOT_FOUND").
func IsCode(err error, code string) bool {
	var e *Error
	return errors.As(err, &e) && e.Code == code
}

// AsError returns the *Error in err's chain, if there is one.
func AsError(err error) (*Error, bool) {
	var e *Error
	ok := errors.As(err, &e)
	return e, ok
}

// fieldErrorsDetail is the detail the API builds from field errors alone:
// "field: message; field2: message2."
func fieldErrorsDetail(fields []FieldError) string {
	parts := make([]string, 0, len(fields))
	for _, fe := range fields {
		m := strings.TrimSuffix(strings.TrimSpace(fe.Message), ".")
		if fe.Field != "" {
			m = fe.Field + ": " + m
		}
		parts = append(parts, m)
	}
	return strings.Join(parts, "; ") + "."
}

// newError builds an *Error from a non-2xx answer. A body that is not a
// problem document still gives a usable error from the status; an HTML page
// or long text from a proxy is never copied into it.
func newError(status int, header http.Header, body []byte) *Error {
	e := &Error{Status: status}
	var doc struct {
		Type      string       `json:"type"`
		Title     string       `json:"title"`
		Code      string       `json:"code"`
		Detail    string       `json:"detail"`
		RequestID string       `json:"request_id"`
		Errors    []FieldError `json:"errors"`
		// Set on PRO_RENEWAL_REQUIRED.
		GraceUntil         *time.Time `json:"grace_until"`
		AmountNeededMinor  *int64     `json:"amount_needed_minor"`
		TotalMinor         *int64     `json:"total_minor"`
		CreditBalanceMinor *int64     `json:"credit_balance_minor"`
		Currency           string     `json:"currency"`
	}
	if err := json.Unmarshal(body, &doc); err == nil {
		e.Type, e.Title, e.Code, e.Detail, e.RequestID, e.Errors = doc.Type, doc.Title, doc.Code, doc.Detail, doc.RequestID, doc.Errors
		e.GraceUntil, e.AmountNeededMinor, e.TotalMinor, e.CreditBalanceMinor, e.Currency = doc.GraceUntil, doc.AmountNeededMinor, doc.TotalMinor, doc.CreditBalanceMinor, doc.Currency
	} else if text := strings.TrimSpace(string(body)); text != "" && len(text) <= 300 && !strings.HasPrefix(text, "<") {
		e.Detail = text
	}
	if e.Title == "" {
		e.Title = http.StatusText(status)
	}
	if e.Detail == "" && e.Code == "" && status >= 500 {
		e.Detail = fmt.Sprintf("The API is temporarily unavailable (%d %s). Try again in a moment.", status, http.StatusText(status))
	}
	if header != nil {
		if e.RequestID == "" {
			e.RequestID = header.Get("X-Request-Id")
		}
		e.RetryAfter = parseRetryAfter(header.Get("Retry-After"), time.Now())
	}
	return e
}

// Problem codes of Pantech DNS and domains, in addition to the platform's
// (VALIDATION_FAILED, FORBIDDEN, NOT_FOUND, IDEMPOTENCY_CONFLICT, ...).
// Branch on them with IsCode.
const (
	// DNS is not enabled on this deployment (503).
	CodeDNSUnavailable = "DNS_UNAVAILABLE"
	// Domains are not sold on this deployment (503).
	CodeDomainsUnavailable = "DOMAINS_UNAVAILABLE"

	// 404s.
	CodeDNSZoneNotFound     = "DNS_ZONE_NOT_FOUND"
	CodeDNSRecordNotFound   = "DNS_RECORD_NOT_FOUND"
	CodeDomainNotFound      = "DOMAIN_NOT_FOUND"
	CodeDomainOrderNotFound = "DOMAIN_ORDER_NOT_FOUND"

	// The organization has 25 zones (403).
	CodeDNSZoneLimitReached = "DNS_ZONE_LIMIT_REACHED"
	// 10 zones were created in the last 24 hours (403).
	CodeDNSZoneCreateLimitReached = "DNS_ZONE_CREATE_LIMIT_REACHED"
	// The zone has 10,000 record sets (403).
	CodeDNSRecordLimitReached = "DNS_RECORD_LIMIT_REACHED"
	// The organization already has this zone (409).
	CodeDNSZoneNameTaken = "DNS_ZONE_NAME_TAKEN"
	// Another organization serves this name (409).
	CodeDNSZoneActiveElsewhere = "DNS_ZONE_ACTIVE_ELSEWHERE"
	// A record set with this name and type exists: change it instead (409).
	CodeDNSRecordExists = "DNS_RECORD_EXISTS"
	// A CNAME must stand alone at its name (409).
	CodeDNSCNAMEConflict = "DNS_CNAME_CONFLICT"
	// The apex SOA and NS cannot be changed (409).
	CodeDNSRecordReadOnly = "DNS_RECORD_READ_ONLY"
	// An operator suspended the zone (409).
	CodeDNSZoneSuspended = "DNS_ZONE_SUSPENDED"
	// The zone is being deleted or failed (409).
	CodeDNSZoneNotWritable = "DNS_ZONE_NOT_WRITABLE"
	// A Pantech domain delegates to this zone: point it elsewhere first (409).
	CodeDNSZoneInUseByDomain = "DNS_ZONE_IN_USE_BY_DOMAIN"
	// If-Match or a batch change's version is not the current version (412).
	CodeVersionConflict = "VERSION_CONFLICT"
	// More than 1000 changes in one batch or import (422).
	CodeTooManyChanges = "TOO_MANY_CHANGES"
	// The zone file does not parse (422).
	CodeInvalidZoneFile = "INVALID_ZONE_FILE"

	// Availability cannot be checked now: try again (503).
	CodeDomainLookupUnavailable = "DOMAIN_LOOKUP_UNAVAILABLE"
	// Pantech does not sell this TLD (422).
	CodeTLDNotSold = "TLD_NOT_SOLD"
	// The name is taken, premium or reserved (409).
	CodeDomainNotAvailable = "DOMAIN_NOT_AVAILABLE"
	// The registrar refuses a transfer now (409).
	CodeDomainNotTransferable = "DOMAIN_NOT_TRANSFERABLE"
	// The domain is already on Pantech (409).
	CodeDomainAlreadyHeld = "DOMAIN_ALREADY_HELD"
	// Another order for this domain is running (409).
	CodeDomainOrderInFlight = "DOMAIN_ORDER_IN_FLIGHT"
	// The order is not waiting for a payment, or its window has ended (409).
	CodeDomainOrderNotAwaitingPayment = "DOMAIN_ORDER_NOT_AWAITING_PAYMENT"
	// 20 domain orders in the last 24 hours (403).
	CodeDomainOrderLimitReached = "DOMAIN_ORDER_LIMIT_REACHED"
	// CodeDomainPrivacyPaymentRequired: turning privacy on for this domain
	// is charged; use Domains.EnablePrivacy, which places the paid order.
	CodeDomainPrivacyPaymentRequired = "DOMAIN_PRIVACY_PAYMENT_REQUIRED"
	// CodeDomainPrivacyNotSold: privacy cannot be added to this domain now.
	CodeDomainPrivacyNotSold = "DOMAIN_PRIVACY_NOT_SOLD"
	// The domain is not active (409).
	CodeDomainNotConfigurable = "DOMAIN_NOT_CONFIGURABLE"
	// Turn the transfer lock off first (409).
	CodeDomainLocked = "DOMAIN_LOCKED"
	// The zone's name is not the domain's (422).
	CodeDomainZoneMismatch = "DOMAIN_ZONE_MISMATCH"
)

// Problem codes of the container registry. Branch on them with IsCode.
const (
	// The registry is not enabled on this deployment (503).
	CodeRegistryUnavailable = "REGISTRY_UNAVAILABLE"
	// The organization has not claimed a namespace yet: SetNamespace first (404).
	CodeRegistryNamespaceNotSet = "REGISTRY_NAMESPACE_NOT_SET"
	// Another organization has this namespace (409).
	CodeRegistryNamespaceTaken = "REGISTRY_NAMESPACE_TAKEN"
	// The namespace cannot change once a repository exists (409).
	CodeRegistryNamespaceLocked = "REGISTRY_NAMESPACE_LOCKED"
	// The namespace name is not valid (422, field name).
	CodeInvalidRegistryNamespace = "INVALID_REGISTRY_NAMESPACE"
	// The repository name is not valid (422, field name).
	CodeInvalidRepositoryName = "INVALID_REPOSITORY_NAME"

	// 404s.
	CodeRepositoryNotFound    = "REPOSITORY_NOT_FOUND"
	CodeTagNotFound           = "TAG_NOT_FOUND"
	CodeRegistryTokenNotFound = "REGISTRY_TOKEN_NOT_FOUND"

	// A repository with this name exists (409).
	CodeRepositoryExists = "REPOSITORY_EXISTS"
	// The organization has 100 repositories (403).
	CodeRepositoryLimitReached = "REPOSITORY_LIMIT_REACHED"
	// The organization uses its 50 GiB; pushes are refused (403).
	CodeRegistryStorageLimitReached = "REGISTRY_STORAGE_LIMIT_REACHED"
	// The organization has 50 registry tokens (403).
	CodeRegistryTokenLimitReached = "REGISTRY_TOKEN_LIMIT_REACHED"
	// The repository has immutable tags (409).
	CodeTagImmutable = "TAG_IMMUTABLE"
	// An operator suspended the repository (409).
	CodeRepositorySuspended = "REPOSITORY_SUSPENDED"
)

// Problem codes of teams and access policies. Branch on them with IsCode.
const (
	// A policy or the member baseline refuses the action; Detail names the action (403).
	CodeAccessDenied = "ACCESS_DENIED"

	// 404s.
	CodeIAMTeamNotFound       = "IAM_TEAM_NOT_FOUND"
	CodeIAMPolicyNotFound     = "IAM_POLICY_NOT_FOUND"
	CodeIAMAttachmentNotFound = "IAM_ATTACHMENT_NOT_FOUND"

	// 409s: the name is taken in the organization.
	CodeIAMTeamNameTaken   = "IAM_TEAM_NAME_TAKEN"
	CodeIAMPolicyNameTaken = "IAM_POLICY_NAME_TAKEN"

	// 403s: 50 teams, 100 policies, 10 attachments per member or team.
	CodeIAMTeamLimitReached       = "IAM_TEAM_LIMIT_REACHED"
	CodeIAMPolicyLimitReached     = "IAM_POLICY_LIMIT_REACHED"
	CodeIAMAttachmentLimitReached = "IAM_ATTACHMENT_LIMIT_REACHED"

	// A Pantech managed policy cannot be changed or deleted (409).
	CodeIAMManagedPolicy = "IAM_MANAGED_POLICY"
	// Only owners act on admins, or on teams containing admins (403).
	CodeIAMAdminTarget = "IAM_ADMIN_TARGET"
	// A statement is not valid; Errors names the field, such as
	// statements[0].actions[1] (422).
	CodeInvalidPolicy = "INVALID_POLICY"
)

// Problem codes of the certificate manager. Branch on them with IsCode.
const (
	// Certificates are not enabled on this deployment (503).
	CodeCertificatesUnavailable = "CERTIFICATES_UNAVAILABLE"
	CodeCertificateNotFound     = "CERTIFICATE_NOT_FOUND"
	// 100 certificates (403).
	CodeCertificateLimitReached = "CERTIFICATE_LIMIT_REACHED"
	// 20 requests and imports in 24 hours (403).
	CodeCertificateRequestLimitReached = "CERTIFICATE_REQUEST_LIMIT_REACHED"
	// The same names were requested 5 times in 7 days; RetryAfter says when (429).
	CodeCertificateRateLimited = "CERTIFICATE_RATE_LIMITED"
	// A Pantech service uses it: detach it first (409).
	CodeCertificateInUse = "CERTIFICATE_IN_USE"
	// Created without Exportable (409).
	CodeCertificateNotExportable = "CERTIFICATE_NOT_EXPORTABLE"
	// There is no issued certificate to export or revoke yet (409).
	CodeCertificateNotIssued = "CERTIFICATE_NOT_ISSUED"
	// Imported, already revoked, or a revocation is pending (409).
	CodeCertificateNotRevocable = "CERTIFICATE_NOT_REVOCABLE"
	// Reimport of a certificate Pantech issues (409).
	CodeCertificateNotImported = "CERTIFICATE_NOT_IMPORTED"
	// Verify of a certificate not waiting for validation (409).
	CodeCertificateNotPending = "CERTIFICATE_NOT_PENDING"
	// A reimport names other names than the certificate (422).
	CodeCertificateNamesMismatch = "CERTIFICATE_NAMES_MISMATCH"
	// Changed at the same time by another request (409).
	CodeConflict = "CONFLICT"
)

// Field codes of VALIDATION_FAILED for HTTPS load balancers and .ng domains.
// Check one with HasField, for example
// e.HasField("protocol", pantech.CodeLoadBalancerTLSNotSupported).
const (
	// `protocol`: `https` is offered on `appliance` load balancers only.
	CodeLoadBalancerTLSNotSupported = "LOAD_BALANCER_TLS_NOT_SUPPORTED"
	// `protocol`: the protocol must be `tcp` or `https`.
	CodeLoadBalancerProtocolNotSupported = "LOAD_BALANCER_PROTOCOL_NOT_SUPPORTED"
	// `certificate_id`: an `https` listener needs an issued certificate.
	CodeCertificateRequired = "CERTIFICATE_REQUIRED"
	// `certificate_id`: the certificate is not issued or renewing, or is being revoked.
	CodeCertificateNotUsable = "CERTIFICATE_NOT_USABLE"
	// `certificate_id`: certificate_id, tls_policy and redirect_http apply to `https` only.
	CodeLoadBalancerTLSFieldsNotAllowed = "LOAD_BALANCER_TLS_FIELDS_NOT_ALLOWED"
	// `tls_policy`: use `modern` or `tls13`.
	CodeInvalidTLSPolicy = "INVALID_TLS_POLICY"
	// `privacy`: the TLD's registry always hides contacts (.ng), so privacy cannot be off.
	CodePrivacyAlwaysOn = "PRIVACY_ALWAYS_ON"
)

// Problem codes of Migrate's review gate and AI migration proposals. Branch
// on them with IsCode.
const (
	// Pantech Migrate is not available on this deployment yet (503).
	CodeMigrateUnavailable = "MIGRATE_UNAVAILABLE"
	// The migration planner is not configured on this deployment: plan by
	// hand, or try again later (503).
	CodeMigratePlannerUnavailable = "MIGRATE_PLANNER_UNAVAILABLE"
	// Pantech is reviewing the plan before moves start; its creator is
	// emailed when it is approved (409, on every move).
	CodeMigrationReviewRequired = "MIGRATION_REVIEW_REQUIRED"
	// Pantech did not approve moves from this plan (409, on every move).
	CodeMigrationReviewRejected = "MIGRATION_REVIEW_REJECTED"
	// 404s.
	CodeMigrationNotFound         = "MIGRATION_NOT_FOUND"
	CodeMigrationProposalNotFound = "MIGRATION_PROPOSAL_NOT_FOUND"
	// A proposal for this migration is still being made (409).
	CodeMigrationProposalRunning = "MIGRATION_PROPOSAL_RUNNING"
	// The migration needs a review by Pantech first, so the proposal cannot
	// be applied (409).
	CodeMigrationProposalHeld = "MIGRATION_PROPOSAL_HELD"
	// The proposal is still running or failed (409).
	CodeMigrationProposalNotApplicable = "MIGRATION_PROPOSAL_NOT_APPLICABLE"
	// The migration changed since the proposal was made: ask for a new one (409).
	CodeMigrationProposalStale = "MIGRATION_PROPOSAL_STALE"
)

// Problem codes of the FOCUS billing export. Branch on them with IsCode.
const (
	// month is missing, not YYYY-MM, or in the future (400).
	CodeInvalidMonth = "INVALID_MONTH"
	// format is not csv or json (400).
	CodeInvalidFormat = "INVALID_FORMAT"
	// Billing is not answering right now: wait a few seconds, then retry (503).
	CodeBillingUnavailable = "BILLING_UNAVAILABLE"
)

// Problem codes of goals and their proposals. Branch on them with IsCode.
const (
	// Too many requests, or (goal drafts) the organization drafted 5 goals
	// in the last minute or 100 in the last day: wait Error.RetryAfter (429).
	CodeRateLimited = "RATE_LIMITED"
	// The key lacks the scope this needs, such as an AI app's key without
	// delete approving a delete (403).
	CodeInsufficientScope = "INSUFFICIENT_SCOPE"
	// Goals are not available right now: try again later (503).
	CodeGoalsUnavailable = "GOALS_UNAVAILABLE"
	// Drafting a goal from a sentence is not available right now; everything
	// else about goals works: choose a kind and fill in its fields (503).
	CodeGoalPlannerUnavailable = "GOAL_PLANNER_UNAVAILABLE"
	// The sentence could not be turned into a goal: say it another way, or
	// choose a kind and fill in its fields (422).
	CodeGoalDraftInvalid = "GOAL_DRAFT_INVALID"
	// The organization already has 20 goals: delete one first (403).
	CodeGoalLimitReached = "GOAL_LIMIT_REACHED"
	// Only the goal's creator can let it run changes without asking (403).
	CodeGoalModeCreatorOnly = "GOAL_MODE_CREATOR_ONLY"
	// Pantech paused this goal, and only Pantech support resumes it; its
	// proposals cannot be approved, though they can still be rejected (409).
	CodeGoalPausedByPantech = "GOAL_PAUSED_BY_PANTECH"
	// The resource changed since the change was proposed, or the version is
	// not the proposal's current one: read the goal's proposals again (409).
	CodeProposalStale = "PROPOSAL_STALE"
	// The proposal is more than 24 hours old (409).
	CodeProposalExpired = "PROPOSAL_EXPIRED"
	// The proposal was already approved, rejected or closed (409).
	CodeProposalAlreadyDecided = "PROPOSAL_ALREADY_DECIDED"
	// The proposal is advice (new_instance) and cannot be approved; reject it
	// to dismiss it (409).
	CodeProposalNotApprovable = "PROPOSAL_NOT_APPROVABLE"
)

// Problem codes of custom images and user data. Branch on them with IsCode;
// those of a create or rebuild request's fields (user_data, image_id,
// plan_slug) come as the code of a 422 VALIDATION_FAILED field error: check
// them with Error.HasField, e.g. e.HasField("user_data",
// CodeUserDataTooLarge).
const (
	// Custom images are not enabled for the organization: contact support to
	// request access (403).
	CodeCustomImagesNotEnabled = "CUSTOM_IMAGES_NOT_ENABLED"
	// The organization holds its limit of custom images: delete one (403).
	CodeImageLimitReached = "IMAGE_LIMIT_REACHED"
	// No image with this id or slug in the organization, or it is deleted
	// (404, or a 422 field code on image_slug).
	CodeImageNotFound = "IMAGE_NOT_FOUND"
	// `visibility` must be all, public or private (422).
	CodeInvalidVisibility = "INVALID_VISIBILITY"
	// A name is empty, too long, or has leading or trailing spaces (422).
	CodeInvalidName = "INVALID_NAME"
	// A description is longer than allowed (422).
	CodeInvalidDescription = "INVALID_DESCRIPTION"
	// The image source must name exactly one of instance_id or snapshot_id
	// (422).
	CodeImageSourceRequired = "IMAGE_SOURCE_REQUIRED"
	// The source instance is running: stop it first (422).
	CodeImageSourceNotStopped = "IMAGE_SOURCE_NOT_STOPPED"
	// The snapshot is of a volume or database, not an instance's main disk
	// (422).
	CodeImageSourceNotBootable = "IMAGE_SOURCE_NOT_BOOTABLE"
	// The source disk is encrypted and cannot be made into an image (422).
	CodeImageSourceEncrypted = "IMAGE_SOURCE_ENCRYPTED"
	// Windows servers and copied servers cannot be imaged yet (422).
	CodeImageSourceNotSupported = "IMAGE_SOURCE_NOT_SUPPORTED"
	// The source is not ready to be imaged yet: wait, then retry (409).
	CodeImageSourceNotReady = "IMAGE_SOURCE_NOT_READY"
	// The image is still being made and cannot be deleted yet (409).
	CodeImageStillCreating = "IMAGE_STILL_CREATING"
	// The custom image named by image_id is still being made, or it failed:
	// launch from it once its Status is `available` (409).
	CodeImageNotAvailable = "IMAGE_NOT_AVAILABLE"
	// Send image_slug or image_id, not both (422).
	CodeImageReferenceConflict = "IMAGE_REFERENCE_CONFLICT"
	// The custom image was made in another region (422).
	CodeImageNotInRegion = "IMAGE_NOT_IN_REGION"
	// The plan's disk is smaller than the image's min_disk_gb (422).
	CodePlanTooSmallForImage = "PLAN_TOO_SMALL_FOR_IMAGE"
	// user_data is larger than 10 KiB (422).
	CodeUserDataTooLarge = "USER_DATA_TOO_LARGE"
	// user_data is of a kind that is not taken, such as base64, gzip or
	// `#include`: send the text itself, starting with `#cloud-config` or
	// `#!` (422).
	CodeUserDataUnrecognised = "USER_DATA_UNRECOGNISED"
	// user_data's `#cloud-config` YAML does not parse; the detail says why,
	// never what it held (422).
	CodeUserDataInvalid = "USER_DATA_INVALID"
	// The image does not run cloud-init, such as a Windows image (422).
	CodeUserDataNotSupportedForImage = "USER_DATA_NOT_SUPPORTED_FOR_IMAGE"
	// User data is not available for the organization or zone yet (422).
	CodeUserDataUnavailable = "USER_DATA_UNAVAILABLE"
)

// Problem codes of managed Valkey.
const (
	// eviction_policy is not one of the offered policies (422).
	CodeInvalidDatabaseEvictionPolicy = "INVALID_DATABASE_EVICTION_POLICY"
	// The engine does not have this option, such as eviction_policy for a
	// SQL engine, or SQL features, replicas, standby, pooling or
	// point-in-time recovery for Valkey (422).
	CodeEngineFeatureUnsupported = "ENGINE_FEATURE_UNSUPPORTED"
)

// Problem codes of one-click apps. Those about app_slug and app_settings in
// a create request come as the code of a 422 VALIDATION_FAILED field error
// (Error.HasField), such as HasField("app_settings.admin_email",
// CodeAppAdminEmailRequired).
const (
	// One-click apps are not enabled for the organization: contact support
	// to request access (403).
	CodeAppsNotEnabled = "APPS_NOT_ENABLED"
	// One-click apps are not available right now: try again shortly (503).
	CodeAppsUnavailable = "APPS_UNAVAILABLE"
	// app_slug is not an app from Apps.List (404 or 422).
	CodeAppNotFound = "APP_NOT_FOUND"
	// The instance has no one-click app (404).
	CodeInstanceAppNotFound = "INSTANCE_APP_NOT_FOUND"
	// user_data cannot be sent with app_slug (422).
	CodeAppUserDataConflict = "APP_USER_DATA_CONFLICT"
	// The app installs only on its own image: leave out image_slug, image_id
	// and encrypted (422).
	CodeAppImageMismatch = "APP_IMAGE_MISMATCH"
	// The plan is below the app's minimums: pick its min_plan_slug or bigger
	// (422).
	CodeAppPlanTooSmall = "APP_PLAN_TOO_SMALL"
	// app_settings.public_ip applies only in a VPC subnet (422).
	CodeAppPublicIPNotInVPC = "APP_PUBLIC_IP_NOT_IN_VPC"
	// The app needs app_settings.admin_email (422).
	CodeAppAdminEmailRequired = "APP_ADMIN_EMAIL_REQUIRED"
	// app_settings.admin_email is not a valid address (422).
	CodeInvalidAppAdminEmail = "INVALID_APP_ADMIN_EMAIL"
	// app_settings.domain is not a valid host name (422).
	CodeInvalidAppDomain = "INVALID_APP_DOMAIN"
	// The app does not take app_settings.domain (422).
	CodeAppDomainNotSupported = "APP_DOMAIN_NOT_SUPPORTED"
	// app_settings.admin_access_cidr must be a public IPv4 address or a /16
	// to /32 range (422).
	CodeInvalidAppAdminAccessCIDR = "INVALID_APP_ADMIN_ACCESS_CIDR"
	// The app's admin page is claimed by its first visitor and the caller's
	// public address could not be determined: send
	// app_settings.admin_access_cidr (422).
	CodeAppAdminAccessRequired = "APP_ADMIN_ACCESS_REQUIRED"
	// The generated password was already shown, or expired after 7 days:
	// reset it inside the app (410).
	CodeAppCredentialsAlreadyShown = "APP_CREDENTIALS_ALREADY_SHOWN"
	// An AI app's key cannot reveal an app's password: a person signs in to
	// the console or uses a standard key (403).
	CodeAppCredentialsNotForAIApps = "APP_CREDENTIALS_NOT_FOR_AI_APPS"
	// The admin page is already open to everyone (409).
	CodeAppAdminAlreadyOpen = "APP_ADMIN_ALREADY_OPEN"
	// The instance uses a firewall you chose: open the port there (409).
	CodeAppFirewallNotManaged = "APP_FIREWALL_NOT_MANAGED"
	// Instances.AddAppSubnetRules was called without AcknowledgeSubnetWide
	// true: review InstanceApp.RequiredSubnetRules, then confirm (422, field
	// acknowledge_subnet_wide).
	CodeSubnetWideAcknowledgementRequired = "SUBNET_WIDE_ACKNOWLEDGEMENT_REQUIRED"
	// The instance is not in a VPC subnet; its own firewall already carries
	// the app's ports (409).
	CodeAppNotInVPC = "APP_NOT_IN_VPC"
	// The instance is being deleted, failed or no longer exists (409).
	CodeAppServerNotActive = "APP_SERVER_NOT_ACTIVE"
	// The subnet does not take firewall rules (409). Also returned by
	// FirewallRules on a subnet outside a VPC.
	CodeFirewallRulesNotSupported = "FIREWALL_RULES_NOT_SUPPORTED"
	// Another rule took the rule number. From Instances.AddAppSubnetRules
	// (422, field number) it means other rules took the suggested numbers at
	// the same moment twice in a row: call again.
	CodeRuleNumberTaken = "RULE_NUMBER_TAKEN"
	// AI app access is turned off for the organization (403).
	CodeAIAppsDisabled = "AI_APPS_DISABLED"
)

// Problem codes of Pantech Tunnel.
const (
	// Tunnels are not enabled for the organization: contact support to
	// request access (403).
	CodeTunnelsNotEnabled = "TUNNELS_NOT_ENABLED"
	CodeTunnelNotFound    = "TUNNEL_NOT_FOUND"
	// The organization holds its limit of tunnels (403).
	CodeTunnelLimitReached = "TUNNEL_LIMIT_REACHED"
	// The name is taken, or reserved to another organization for 7 days
	// after a delete (409).
	CodeTunnelNameTaken = "TUNNEL_NAME_TAKEN"
	// Names are 3 to 40 lowercase letters, digits and dashes, starting with
	// a letter and not ending with a dash (422).
	CodeTunnelNameInvalid = "TUNNEL_NAME_INVALID"
	// The name is reserved or looks like impersonation or phishing (422).
	CodeTunnelNameBlocked = "TUNNEL_NAME_BLOCKED"
	// Pantech took the tunnel down; see its takedown_reason (409).
	CodeTunnelTakenDown          = "TUNNEL_TAKEN_DOWN"
	CodeTunnelDomainNotFound     = "TUNNEL_DOMAIN_NOT_FOUND"
	CodeTunnelDomainLimitReached = "TUNNEL_DOMAIN_LIMIT_REACHED"
	// Another tunnel holds this host name verified: refused when adding the
	// domain, or when verifying it (409).
	CodeTunnelDomainTaken = "TUNNEL_DOMAIN_TAKEN"
	// The host name is not a valid public domain name (422).
	CodeTunnelDomainInvalid = "TUNNEL_DOMAIN_INVALID"
	// The certificate is not issued or does not cover the host name (422).
	CodeTunnelDomainCertificateInvalid = "TUNNEL_DOMAIN_CERTIFICATE_INVALID"
	// The DNS records were not found yet: check them and retry in a few
	// minutes (409).
	CodeTunnelDomainNotVerified      = "TUNNEL_DOMAIN_NOT_VERIFIED"
	CodeTunnelCredentialNotFound     = "TUNNEL_CREDENTIAL_NOT_FOUND"
	CodeTunnelCredentialLimitReached = "TUNNEL_CREDENTIAL_LIMIT_REACHED"
	// A retry of a credential create: the secret is never shown again. List
	// the credentials and revoke one that was never received (409).
	CodeTunnelCredentialReplayed = "TUNNEL_CREDENTIAL_REPLAYED"
)

// Problem codes of Pantech Pro and its features: Monitoring and alerts, and
// the audit log.
const (
	// The feature is part of Pantech Pro and the organization does not have
	// it, or Pro is paused by a suspension (402). Only answered after the
	// permission check passes. An owner turns Pro on from the console's
	// billing page.
	CodeProRequired = "PRO_REQUIRED"
	// Pantech Pro's renewal is unpaid and in its grace days: the alerts and
	// audit log pages wait for the renewal, while coverage, streaming and
	// alerting go on (402). Error.GraceUntil says when Pro lapses, and
	// Error.AmountNeededMinor, TotalMinor, CreditBalanceMinor and Currency
	// what the renewal needs.
	CodeProRenewalRequired = "PRO_RENEWAL_REQUIRED"
	// Monitoring and alerts are not available on this deployment yet (503).
	CodeAlertsUnavailable = "ALERTS_UNAVAILABLE"
	// The organization already has a rule of this type: change it instead
	// (409).
	CodeAlertRuleExists   = "ALERT_RULE_EXISTS"
	CodeAlertRuleNotFound = "ALERT_RULE_NOT_FOUND"
	CodeAlertNotFound     = "ALERT_NOT_FOUND"
	// The rule sent a test less than a minute ago (429, Retry-After).
	CodeAlertTestTooSoon = "ALERT_TEST_TOO_SOON"
	// The audit log cannot be read right now (503).
	CodeAuditLogUnavailable = "AUDIT_LOG_UNAVAILABLE"
	// A filter or the cursor of an audit log request is not valid (400).
	CodeInvalidQuery = "INVALID_QUERY"
	// A time filter of an audit log request is not valid (400).
	CodeInvalidFilter = "INVALID_FILTER"
	// The organization has more than 1,000 members: filter by member_id or
	// by kind=action (422).
	CodeFilterByMember = "FILTER_BY_MEMBER"
)

// Field codes in a 422 VALIDATION_FAILED answer to creating or changing an
// alert rule: check them with Error.HasField.
const (
	CodeUnknownAlertType   = "UNKNOWN_ALERT_TYPE"
	CodeUnknownParameter   = "UNKNOWN_PARAMETER"
	CodeOutOfRange         = "OUT_OF_RANGE"
	CodeNothingToWatch     = "NOTHING_TO_WATCH"
	CodeNoChannel          = "NO_CHANNEL"
	CodeTooManyRecipients  = "TOO_MANY_RECIPIENTS"
	CodeInvalidRecipient   = "INVALID_RECIPIENT"
	CodeRecipientNotMember = "NOT_A_MEMBER"
)

// Problem codes of Kubernetes cost insights.
const (
	CodeKubernetesClusterNotFound = "KUBERNETES_CLUSTER_NOT_FOUND"
	// From or To is not a day, From is not before To, or they are more than
	// 92 days apart (400).
	CodeInvalidCostWindow = "INVALID_COST_WINDOW"
	// GroupBy is not `namespace` or `workload` (400).
	CodeInvalidCostGroupBy = "INVALID_COST_GROUP_BY"
	// The cluster's usage over the window is too large to answer at once: ask
	// for a shorter window (422).
	CodeKubernetesCostWindowTooLarge = "KUBERNETES_COST_WINDOW_TOO_LARGE"
	// The breakdown, the recommendations or the setting cannot be read or
	// changed right now: try again in a minute (503).
	CodeKubernetesCostsUnavailable = "KUBERNETES_COSTS_UNAVAILABLE"
)

// Problem codes of load balancer security and validation. Most security
// validation failures are 422 VALIDATION_FAILED whose errors[] carry the
// field and one of these codes: check them with Error.HasField.
const (
	// Load balancer security is not enabled for the organization (403).
	CodeLoadBalancerSecurityNotEnabled = "LOAD_BALANCER_SECURITY_NOT_ENABLED"
	// Security settings are for `https` appliance load balancers only.
	CodeLoadBalancerSecurityNotSupported = "LOAD_BALANCER_SECURITY_NOT_SUPPORTED"
	// The WAF needs a load balancer built for it (at least 2 vCPUs): create
	// one with the WAF on.
	CodeLoadBalancerWAFApplianceTooSmall = "LOAD_BALANCER_WAF_APPLIANCE_TOO_SMALL"
	// The selected countries have more than 150,000 address ranges: choose
	// fewer countries.
	CodeLoadBalancerGeoTooLarge = "LOAD_BALANCER_GEO_TOO_LARGE"
	// The load balancer is changing or not ready yet: retry shortly (409).
	CodeLoadBalancerNotChangeable = "LOAD_BALANCER_NOT_CHANGEABLE"
	CodeLoadBalancerNotReady      = "LOAD_BALANCER_NOT_READY"
	// Security data cannot be read right now: retry shortly (503).
	CodeSecurityDataUnavailable = "SECURITY_DATA_UNAVAILABLE"
	CodeIPPresetNotFound        = "IP_PRESET_NOT_FOUND"
	CodeInvalidWAFMode          = "INVALID_WAF_MODE"
	CodeInvalidParanoiaLevel    = "INVALID_PARANOIA_LEVEL"
	CodeInvalidBodyInspectLimit = "INVALID_BODY_INSPECT_LIMIT"
	CodeInvalidRuleID           = "INVALID_RULE_ID"
	CodeInvalidRuleIDs          = "INVALID_RULE_IDS"
	CodeTooManyRuleIDs          = "TOO_MANY_RULE_IDS"
	CodeTooManyExclusions       = "TOO_MANY_EXCLUSIONS"
	CodeInvalidPathPrefix       = "INVALID_PATH_PREFIX"
	CodeInvalidRateLimit        = "INVALID_RATE_LIMIT"
	CodeInvalidRateLimitWindow  = "INVALID_RATE_LIMIT_WINDOW"
	CodeInvalidRateLimitKey     = "INVALID_RATE_LIMIT_KEY"
	CodeInvalidRateLimitAction  = "INVALID_RATE_LIMIT_ACTION"
	CodeTooManyRateLimits       = "TOO_MANY_RATE_LIMITS"
	CodeInvalidIP               = "INVALID_IP"
	CodeInvalidCountry          = "INVALID_COUNTRY"
	CodeTooManyCountries        = "TOO_MANY_COUNTRIES"
	// Set block_countries or allow_countries, not both.
	CodeGeoBothLists = "GEO_BOTH_LISTS"
	// Country rules are part of the WAF add-on: turn the WAF on.
	CodeGeoNeedsWAF               = "GEO_NEEDS_WAF"
	CodeInvalidTrustedProxyPreset = "INVALID_TRUSTED_PROXY_PRESET"
	CodeInvalidTrustedProxyHeader = "INVALID_TRUSTED_PROXY_HEADER"
	CodeInvalidCIDRPreset         = "INVALID_CIDR_PRESET"
	CodeInvalidTime               = "INVALID_TIME"
	CodeInvalidAlgorithm          = "INVALID_ALGORITHM"
	CodeInvalidPort               = "INVALID_PORT"
	CodeInvalidCIDR               = "INVALID_CIDR"
	CodeTooManyCIDRs              = "TOO_MANY_CIDRS"
	CodeIPv6NotSupported          = "IPV6_NOT_SUPPORTED"
)

// Problem codes of price estimates.
const (
	// The request names nothing to price (422).
	CodeNothingToPrice = "NOTHING_TO_PRICE"
	// Too many lines: at most 50 lines in all, and at most 20 databases, 10
	// load balancers and 10 Kubernetes clusters (422).
	CodeTooManyLines = "TOO_MANY_LINES"
	// A quantity or count is out of range (422).
	CodeInvalidQuantity = "INVALID_QUANTITY"
	// A database line is invalid (422).
	CodeInvalidDatabase = "INVALID_DATABASE"
	// A load balancer line is invalid (422).
	CodeInvalidLoadBalancer = "INVALID_LOAD_BALANCER"
	// A Kubernetes cluster line is invalid (422).
	CodeInvalidCluster = "INVALID_CLUSTER"
	// currency must be NGN or USD (422).
	CodeUnsupportedCurrency = "UNSUPPORTED_CURRENCY"
)
