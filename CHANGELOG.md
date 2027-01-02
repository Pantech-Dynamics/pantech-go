# Changelog

What changed in each version of pantech-go. Every pull request that changes what the SDK does
adds a line under **Unreleased**. Releasing renames that heading to the version and its date
(`## v0.2.0 — 2026-11-02`); a push to main whose newest heading is an untagged version tags it and
publishes a GitHub release with that section as its notes.

## Unreleased

## v0.18.1 — 2027-01-02

### Fixed

- `AuditLogParams.From` and `To` keep their fractional seconds (`time.RFC3339Nano`) on `c.AuditLog.List`, `All`
  and `Export`. They were cut to the whole second, so an exclusive `To` left out the last part of a second and an
  inclusive `From` let in entries from just before it.

### Changed

- `Error.AmountNeededMinor`, `TotalMinor` and `CreditBalanceMinor` say that they are nil, and `Currency` empty,
  on `PRO_RENEWAL_REQUIRED` too when the caller may not read Pantech Pro's billing; the README checks the pointer.
- The vendored spec is the one now published: retrying a successful `CreateRule` with the same Idempotency-Key
  returns the rule (only a second create with another key answers `409 ALERT_RULE_EXISTS`), an `ai_app` key
  without `delete` may delete an alert rule, `UpdateRule`, `TestRule` and `Acknowledge` document that their
  Idempotency-Key is not replayed, and `channels` on an update is replaced as a whole.
- README: the Kubernetes cost example handles a nil `Namespace`, and the audit log CSV example keeps only the
  first request's header row.

## v0.18.0 — 2027-01-02

### Added

- Monitoring and alerts (Pantech Pro) on the new `c.Alerts`: `ListRules` (with the catalogue of alert types,
  `AlertTypeSpec`, and where the database alert rules are), `GetRule`, `CreateRule`, `UpdateRule`, `DeleteRule`,
  `TestRule`, `List` / `All` (alerts, newest first, each with a plain-English summary, suggested action, facts and
  console links) and `Acknowledge`. Constants `AlertType*`, `AlertParam*` and `AlertSeverity*`.
  `UpdateAlertRuleRequest.Channels` replaces a rule's channels as a whole, as the API does. `CreateRule` is
  retried with the same Idempotency-Key (the API replays it); `UpdateRule`, `DeleteRule`, `TestRule` and
  `Acknowledge` are not replayed by the API and are never retried after a lost answer, and a 429
  `ALERT_TEST_TOO_SOON` is returned at once with its `RetryAfter` instead of being waited out.
- The organization audit log (Pantech Pro) on the new `c.AuditLog`: `List` (a `Page[AuditLogEntry]`) / `All`
  with `AuditLogParams` filters (member, API key, action or prefix, resource type and id, outcome, kind, `From`
  inclusive and `To` exclusive), and `Export`, which returns one request's CSV and the next cursor from the
  `Pantech-Next-Cursor` header. Rows are sign-ins, actions and members' own security changes
  (`AuditLogEntry.AccountSecurity`, constants `AuditLogKind*`). Reading it needs a key whose own policy names
  `audit_logs:Read`.
- `Error.GraceUntil`, `AmountNeededMinor`, `TotalMinor` (with VAT), `CreditBalanceMinor` and `Currency`, set on
  402 `PRO_RENEWAL_REQUIRED` (`CodeProRenewalRequired`): Pantech Pro's renewal is unpaid and in its grace days.
- Kubernetes cost insights on `c.Kubernetes`: `GetCosts` (a cluster's cost split between workloads, idle capacity
  and the cluster itself, per namespace or workload, per day, with this month's forecast; amounts before VAT),
  `GetCostRecommendations` (container request changes and node pool advice) and `GetCostInsights` /
  `SetCostInsights` (collection on or off). Constants `KubernetesCostState*` and `KubernetesNodePool*`.
- `IAMAction.NamedOnly`: an allow grants the action only by naming it exactly (`audit_logs:Read`,
  `audit_logs:ManageStreaming`). New permissions include `alerts:Read`, `alerts:Manage`, `kubernetes:ReadCosts`,
  `kubernetes:ManageInsights`, `audit_logs:Read` and `audit_logs:ManageStreaming`.
- Problem codes `CodeProRequired` (402, the feature is part of Pantech Pro), `CodeProRenewalRequired`, `CodeAlertsUnavailable`,
  `CodeAlertRuleExists`, `CodeAlertRuleNotFound`, `CodeAlertNotFound`, `CodeAlertTestTooSoon`,
  `CodeAuditLogUnavailable`, `CodeInvalidQuery`, `CodeInvalidFilter`, `CodeFilterByMember`,
  `CodeKubernetesClusterNotFound`, `CodeInvalidCostWindow`, `CodeInvalidCostGroupBy`,
  `CodeKubernetesCostWindowTooLarge` and `CodeKubernetesCostsUnavailable`, and the alert rule field codes
  (`CodeUnknownAlertType`, `CodeUnknownParameter`, `CodeOutOfRange`, `CodeNothingToWatch`, `CodeNoChannel`,
  `CodeTooManyRecipients`, `CodeInvalidRecipient`, `CodeRecipientNotMember`).
- `FunctionRuntimeGo127` (`go1.27`, Go 1.27). `FunctionRuntimeGo125` is deprecated: it still deploys and runs. `FunctionVersion.RuntimeNotice` carries the API's notice on a version whose runtime is deprecated.

## v0.17.0 — 2026-12-27

### Security

- Security: redirects are never followed, even with a client from `WithHTTPClient` that would (a copy is used, so
  the caller's client is unchanged): a `3xx` answer returns an error wrapping the new `ErrRedirect`, so the API key
  is never sent to another address. Responses stay capped at 32 MiB, as before.

### Added

- Custom images on the new `c.Images`: `List` (with `ListImagesParams.Visibility`: `all`, `public` or
  `private`), `Get`, `Create` (from a stopped instance or a snapshot of its main disk), `Update` and `Delete`.
  `Image` gains `Visibility`, `Owner`, `Description`, `Status`, `SizeBytes`, `MinDiskGB`, `SourceInstanceID`,
  `SourceSnapshotID`, `SourceImageID`, `CreatedAt`, `OSFamily`, `MinVCPU` and `MinMemoryMB`; constants
  `ImageVisibility*` and `ImageStatus*`.
- First-boot user data and custom images on new and rebuilt instances: `CreateInstanceRequest.ImageID`,
  `CreateInstanceRequest.UserData`, `RebuildRequest.ImageID`, `RebuildRequest.UserData`;
  `Instance.UserDataPresent` and `Instance.CustomImageID`. `CreateInstanceRequest` and `RebuildRequest` never
  print the user data (`String`/`GoString`).
- One-click apps: the new `c.Apps` (`List`, `Get`), `CreateInstanceRequest.AppSlug` and `AppSettings`, and
  `Instances.GetApp`, `Instances.OpenAppAdmin` and `Instances.RevealAppCredentials` (the generated admin
  password, shown once: sent without an Idempotency-Key and never retried; `AppCredentials` never prints the
  password).
- Managed Valkey: `DatabaseEngineValkey`, `EvictionPolicy` on `CreateDatabaseRequest`, `UpdateDatabaseRequest`
  and `Database`, `Database.ConnectionURI`, `DatabaseEngine.EvictionPolicies` and
  `DatabaseEngine.DefaultEvictionPolicy`; constants `EvictionPolicy*`.
- Pantech Tunnel on the new `c.Tunnels`: tunnels (`List`, `All`, `Create`, `Get`, `Update`, `Delete`), custom
  domains (`ListDomains`, `AddDomain`, `UpdateDomain` to set or remove the certificate, `VerifyDomain`,
  `RemoveDomain`), credentials (`ListCredentials`, `AllCredentials`, `CreateCredential` with an enrollment code
  or a secret, `RevokeCredential`) and `Summary`. `CreateCredential` is never retried after a lost answer, and
  `CreatedTunnelCredential` never prints the secret, the enrollment code or the login command.
- Load balancer security: `LoadBalancers.SetSecurity` (WAF, rate limits, IP allow and deny lists, country
  rules, trusted proxies, CIDR presets), `LoadBalancers.ListWAFEvents` / `AllWAFEvents`,
  `LoadBalancers.GetIPPreset`, `CreateLoadBalancerRequest.Security`, and `LoadBalancer.Appliance`,
  `LoadBalancer.Security` and `LoadBalancer.WAFStatus`. `SecurityGroupRule.SourcePreset` admits a managed
  range set (`cloudflare`) on a security group.
- `Catalog.ListDiskOfferingsWithParams` lists disk offerings with `*ListDiskOfferingsParams` (set `Currency` to
  price them in `NGN` or `USD`). `Catalog.ListDiskOfferings` keeps its signature and lists them in the
  organization's currency.
- Prices: `Catalog.GetRateCard`; `PricingEstimateRequest` prices object storage, databases, load balancers,
  public IPs, DNS zones, Kubernetes clusters and functions, with optional VAT, and `PricingEstimate` returns
  each of them plus `UnpricedLines`, `VAT` and `TotalMinor`. `DiskOffering.MonthlyPriceMinor` and
  `PricePerGBHourMicros`; `DiskOfferingQuoteParams.Currency`.
- `IAMAction.Destructive` (an AI app's key also needs the `delete` scope for it) and `IAMAction.ManagersOnly`.
  New permissions include `images:*`, `tunnels:*`, `load_balancers:UpdateSecurity`,
  `load_balancers:ReadWafEvents` and `instances:AppCredentials`, with the managed policies
  `pol_pantech_tunnel_manager`, `pol_pantech_registry_admin` and `pol_pantech_webhook_manager`.
- Problem codes for each of these features (`CodeCustomImagesNotEnabled`, `CodeUserDataTooLarge`,
  `CodeAppsNotEnabled`, `CodeAppCredentialsAlreadyShown`, `CodeTunnelsNotEnabled`,
  `CodeTunnelCredentialReplayed`, `CodeLoadBalancerSecurityNotEnabled`, `CodeEngineFeatureUnsupported`,
  `CodeNothingToPrice` and the rest; see errors.go), including the load balancer field codes `INVALID_NAME`,
  `INVALID_ALGORITHM`, `INVALID_PORT`, `INVALID_CIDR`, `TOO_MANY_CIDRS` and `IPV6_NOT_SUPPORTED`.
- One-click apps in a VPC subnet: `Instances.AddAppSubnetRules` (`AddAppSubnetRulesRequest.AcknowledgeSubnetWide`,
  always sent, must be true) adds the subnet rules an app still needs, after you confirm that a subnet rule admits
  traffic to every server in the subnet. Pantech never changes subnet rules by itself. `InstanceApp` gains
  `SubnetID`, `SubnetAccess` (constants `AppSubnetAccess*`), `RequiredSubnetRules` (`InstanceAppSubnetRule`) and
  `AddedSubnetRuleIDs`; problem codes `CodeSubnetWideAcknowledgementRequired`, `CodeAppNotInVPC`,
  `CodeAppServerNotActive`, `CodeFirewallRulesNotSupported` and `CodeRuleNumberTaken`. `Instances.Delete` documents
  that a VPC app server with a static IP returns the address release first and is deleted about a minute later.
- `Tunnels.VerifyDomain` documents 409 `TUNNEL_DOMAIN_TAKEN` (the name is verified on another tunnel), and
  `CreatedTunnelCredential.LoginCommand` never carries a credential secret: it reads it from
  `PANTECH_TUNNEL_CREDENTIAL` on standard input (it is still hidden when printed).

### Changed

- Generated and caller-chosen database secrets never print: `String`/`GoString` on `DatabaseOrderAccepted`,
  `DatabasePasswordAccepted`, `DatabaseReplicaAccepted` (the generated admin password), `DatabaseTemporaryLogin`
  (its token), `CreatedFunctionKey` (the key), and `CreateDatabaseRequest`, `ChangeDatabasePasswordRequest` and
  `CreateDatabaseUserRequest` (the password). The fields still read as before.

- `CreateInstanceRequest.ImageSlug` is left out of the request when empty, so `ImageID` or `AppSlug` can be sent
  instead.
- The API no longer requires an Idempotency-Key on DELETE. The SDK still sends one, reused on every retry, so a
  retried delete is answered from the API's record instead of acting twice.
- Go 1.26 or newer is required (Go supports the two most recent releases); CI tests Go 1.26 and 1.27 and runs
  govulncheck.

### Deprecated

- `Catalog.ListImages`: use `Images.List`, which can filter by visibility.

### Removed

- `CreateDatabaseRequest.StorageTier`, `CreateDatabaseRequest.ProvisionedIOPS`, `Database.StorageTier` and
  `Database.ProvisionedIOPS`: the provisioned-IOPS storage tier is no longer offered.

## v0.16.0 — 2026-12-21

### Added

- Managed database settings and features on `c.Databases`: `Update` (deletion protection, tags, maintenance and
  backup windows, point-in-time restore, pooling, parameter group and the other settings), `Reboot`, `Resize`,
  `Metrics`, `Logs`, `Insights`, `Recommendations`, `ListMaintenance` / `ApplyMaintenance`, alert rules
  (`ListAlerts`, `PutAlert`, `DeleteAlert`), logins and logical databases (`CreateUser`, `DeleteUser`,
  `CreateLogicalDatabase`, `DeleteLogicalDatabase`), `SetExtensions`, read replicas and standby (`ListReplicas`,
  `CreateReplica`, `Promote`, `Failover`), `SetPooling`, version upgrades and blue-green deployments
  (`Upgrade`, `ListBlueGreen`, `CreateBlueGreen`, `SwitchoverBlueGreen`, `CancelBlueGreen`), 15-minute logins
  (`CreateTemporaryLogin`, never retried), exports (`Export`, `ListExports`), private endpoints
  (`ListPrivateEndpoints`, `CreatePrivateEndpoint`, `DeletePrivateEndpoint`), parameter groups
  (`ListParameterGroups`, `CreateParameterGroup`, `UpdateParameterGroup`, `DeleteParameterGroup`) and your own
  disk encryption keys (`ListEncryptionKeys`, `CreateEncryptionKey`, `EnableEncryptionKey`,
  `DisableEncryptionKey`, `DeleteEncryptionKey`).
- `Database` and `CreateDatabaseRequest` carry every database setting in the API.

## v0.15.0 — 2026-12-16

### Added

- Domain privacy priced on its own: `TLDOffer.PrivacyMinor` (privacy per year, 0 when it adds nothing) and
  `TLDOffer.PrivacyPrice(years)`; `DomainOrder.Privacy` and `DomainOrder.PrivacyMinor` (the part of the amount
  that pays for privacy); the order kind `DomainOrderPrivacy`.
- `Domains.EnablePrivacy` (`POST /domains/{domain_id}/privacy`): turns privacy on, placing a paid privacy order
  for one year where it costs money (`DomainPrivacyChange.Order`, nil where it is free). Problem codes
  `CodeDomainPrivacyPaymentRequired` (turning privacy on through `Update` where it is charged) and
  `CodeDomainPrivacyNotSold`.
- Dynamic IP kill switch and schedule pause: `FallbackPolicy` (`"static"` or
  `"block"`) and `Paused` on `DynamicIP` and `PutDynamicIPRequest`.

## v0.14.0 — 2026-12-06

### Added

- Resource map: `ResourceMap.Get` (`GET /resource-map`) returns every resource of the organization as `ResourceMap`:
  `Nodes` with their kind, status, zone and cost this month (`Money`), `Edges` that are configured or measured
  (traffic between your own instances, with the bytes each way), and `Partial`, the kinds that could not be read in
  time. Constants `ResourceMap*` for node kinds, edge kinds and how an edge is known.
- Goals: `Goals.List`, `Create`, `Draft`, `Get`, `Update`, `Delete` (`/goals`), `Goals.ListProposals` and
  `AllProposals` (`/goals/{goal_id}/proposals`), `Goals.ApproveProposal` (with the proposal's version) and
  `RejectProposal` (`/goal-proposals/{proposal_id}`). Types `Goal`, `GoalTemplate`, `GoalTemplateInput`,
  `GoalDraft`, `GoalProposal`, the request types and the `Goal*` constants. `GoalDraft.CreateRequest` turns a draft
  into the request that creates it. `Goals.Draft` makes nothing and sends no Idempotency-Key; every other write does.
- Problem codes `CodeRateLimited`, `CodeInsufficientScope`, `CodeGoalsUnavailable`, `CodeGoalPlannerUnavailable`, `CodeGoalDraftInvalid`, `CodeGoalLimitReached`,
  `CodeGoalModeCreatorOnly`, `CodeGoalPausedByPantech`, `CodeProposalStale`, `CodeProposalExpired`, `CodeProposalAlreadyDecided`,
  `CodeProposalNotApprovable`. A delete approved with an AI app's key that lacks the delete scope is 403
  `INSUFFICIENT_SCOPE` (`CodeInsufficientScope`).
- `InstanceSizing.PartnerRecommendation`: true when our sizing partner's recommendation produced or agreed with the
  advice, and the `InstanceSizeIdle` verdict: an instance that did almost nothing for a week, with no suggestion.
- `MigrationEstimate.SourceListHiddenReason` (`MigrationSourceListPantechNotCheaper`): the other cloud's list price
  is given only where Pantech is cheaper.
- `MigrationEstimate.SourceBillHiddenReason` (`MigrationSourceBillPantechNotCheaper`): the source's own bill is
  given only where Pantech is cheaper in that bill's currency; otherwise `SourceMonthlyMinor` is nil.
- `GoalPausedByPantech`, the paused reason of a goal Pantech paused: only Pantech support resumes it, and
  approving its proposals is 409 `GOAL_PAUSED_BY_PANTECH`. Approving a proposal that changed while its operation was
  asked for is 409 `CONFLICT` (`CodeConflict`).
- `GoalProposal.MonthlyEffect` is nil when the key's member may not read billing (`billing:Read`).

### Changed

- `testdata/public-api.yaml` follows the current public API spec.
- `examples/right-size` marks idle instances and partner recommendations.
- `Goals.Draft` is bounded per organization (5 a minute, 100 a day): 429 `RATE_LIMITED` with `RetryAfter`.
- A 429 or 503 whose Retry-After is longer than a minute is no longer retried after a capped wait, which would only be
  refused again: the error, with `RetryAfter`, is returned at once.
- `Client.Do` (and so every method) refuses an id of `.` or `..` before sending: `url.PathEscape` leaves dots alone, and a
  URL parser on the way could resolve such a segment to another route.

## v0.13.0 — 2026-12-04

### Added

- `Instances.GetSizing` (`GET /instances/{instance_id}/sizing`): what an instance costs a month and so far this month,
  how much of its plan it uses, whether the plan fits, and a better-fitting plan when there is one, as
  `InstanceSizing`, with the `InstanceSize*` verdicts.
- `Instances.GetActivity` (`GET /instances/{instance_id}/activity`): what uses an instance now: CPU, memory, disk,
  network and the busiest programs by name, as `InstanceActivity`.
- `examples/right-size` prints every running instance's cost and whether its plan fits.
- `Image.AgentSupported`, `AgentZones` and `DynamicIPZones`: where an instance from the image can have the Pantech agent
  and where it can have a Dynamic IP, which fewer images offer: Ubuntu 24.04 and 26.04, Debian 12, Rocky Linux 9 and, in
  some zones, Windows Server.
- `CreateInstanceRequest.AgentEnabled` installs the Pantech agent when the instance first boots.

### Changed

- `testdata/public-api.yaml` follows the current public API spec.

## v0.12.0 — 2026-12-01

### Added

- AI migration proposals: `Migrate.CreateProposal`, `ListProposals`, `GetProposal`, `ApplyProposal`
  (`/migrations/{migration_id}/proposals`) and `Migrate.WaitForProposal`, which polls until the proposal is no longer
  running and returns a `*MigrationProposalError` when it failed. Types `MigrationProposal`, `MigrationProposalPlan`,
  `MigrationProposalItem` and the `MigrationProposal*` statuses and actions.
- Migration review: `Migration.RiskLevel`, `RiskReasons` (`MigrationRiskReason`) and `ReviewStatus`, with the
  `MigrationRisk*` and `MigrationReview*` constants.
- `MigrationEstimate.SourceListPriced`, `SourceListMonthlyMinor`, `SourceListServers` and `SourceListUnpriced`: the
  planned servers at their provider's public list price.
- `CloudInstance.Usage` (`CloudInstanceUsage`: CPU average and p95, network and disk bytes per day, window, source)
  and `CloudScan.SecurityFindings` (`CloudSecurityFindings`).
- `Instances.GetAccess` (`GET /instances/{instance_id}/access`): SSH and RDP sources of the last seven days, as
  `InstanceAccess`.
- FOCUS billing export: `Billing.GetFocusExport` (parsed rows, `FocusExport`) and `Billing.GetFocusExportCSV` (the raw
  CSV) for `GET /billing/focus`.
- Problem codes `CodeMigrationReviewRequired`, `CodeMigrationReviewRejected`, `CodeMigratePlannerUnavailable`,
  `CodeMigrationProposalHeld`, `CodeMigrationProposalRunning`, `CodeMigrationProposalNotApplicable`,
  `CodeMigrationProposalStale`, `CodeMigrationProposalNotFound`, `CodeMigrationNotFound`, `CodeMigrateUnavailable`,
  `CodeInvalidMonth`, `CodeInvalidFormat` and `CodeBillingUnavailable`.
- `examples/migrate-from-aws` prints the list price and review status, and `-propose` prints an AI proposal.

### Changed

- `testdata/public-api.yaml` follows the current public API spec.

## v0.11.0 — 2026-11-30

### Added

- Function secrets shared by every function of the organization: `Functions.ListSecrets`, `Functions.SetSecrets` and
  `Functions.DeleteSecret` (`/function-secrets`), with `FunctionSecret` and `FunctionSecretValue`. Values are never
  returned; functions get changes within about a minute, without a deploy.
- `Functions.DeploySettings`: a new version that runs the serving code with new settings (`reuse_code`).
- `FunctionEnvironmentVariable.Keep`: keep a secret's value from the serving version on a deploy.
- `Function.DefaultURL`. `Function.URL` is now the readable `https://<name>-<project code>.fn.pantechdynamics.com`.

## v0.10.0 — 2026-11-29

### Added

- Serverless functions, async invoke: `Functions.InvokeAsync` (`POST /functions/{function_id}/async-invocations`,
  with `InvokeAsyncParams` for retries and maximum age), `Functions.GetAsyncInvocation` and
  `Functions.ListAsyncInvocations`, with `FunctionAsyncInvocation` and the `FunctionAsync*` statuses.

## v0.9.0 — 2026-11-29

### Added

- Serverless function runtimes: `FunctionRuntimeNodeJS24`, `FunctionRuntimePython312`,
  `FunctionRuntimePython314`, `FunctionRuntimeBun13` (TypeScript and JavaScript),
  `FunctionRuntimeGo125`, `FunctionRuntimeRuby33` and `FunctionRuntimePHP84`, and
  `FunctionRuntimes` listing all nine. Go handlers are `main.Name`, an exported
  `func(ctx context.Context, event json.RawMessage) (any, error)`.

## v0.8.0 — 2026-11-29

### Added

- Serverless functions: `Client.Functions` (`FunctionsService`) wraps every functions operation of
  the public API. `List`, `Create`, `Get`, `Update` (who may call it, `MaxConcurrency`) and
  `Delete`; `Deploy` for one inline file and `DeployZip` for a zip of a folder (sent as multipart,
  dependencies installed at build), both with `Environment` variables and secrets;
  `ListVersions` and `ActivateVersion` to roll back; `ListKeys`, `CreateKey` and `RevokeKey`;
  `Invoke` to run a function with an event; `ListInvocations` and `GetInvocation` for its logs;
  `GetMetrics`; and `ListSchedules`, `CreateSchedule`, `UpdateSchedule` (pause and resume) and
  `DeleteSchedule`.

## v0.7.0 — 2026-11-28

### Added

- Object Storage settings and scoped S3 keys: `ObjectStorageStatus.BlockPublicAccess`,
  `ObjectStorage.UpdateSettings` (`PATCH /object-storage/settings`, `ObjectStorageSettings`,
  `UpdateObjectStorageSettingsRequest`), and scoped/expiring keys via `Permissions`, `Prefixes`
  and `ExpiresAt` on `ObjectStorageKey` and `CreateObjectStorageKeyRequest`.
- Bucket server-side encryption: `Encryption` on `Bucket`, `CreateBucketRequest` and
  `UpdateBucketRequest`, plus `ServerSideEncryption` on `BucketObjectMeta`.
- Direct browser uploads, version restore and multipart helpers: `Buckets.CreateUploadForm`
  (`CreateBucketUploadFormRequest`, `BucketUploadForm`), `Buckets.RestoreObjectVersion`
  (`RestoreBucketObjectVersionRequest`, `RestoredBucketObjectVersion`; treated as non-replaying
  and retried only on `429`), `Buckets.ListMultipartUploads` (`MultipartUpload`), and
  `Buckets.SignMultipartParts` (`SignMultipartPartsRequest`, `SignedMultipartParts`,
  `SignedMultipartPart`).
- Cross-organization bucket sharing: `Buckets.ListShared` (`SharedBucket`), `Buckets.ListShares`,
  `Buckets.CreateShare` (`CreateBucketShareRequest`, `BucketShare`), and `Buckets.RevokeShare`.
- Bucket event notifications: `Buckets.ListNotifications`, `Buckets.CreateNotification`
  (`CreateBucketNotificationRequest`, `BucketNotification`), `Buckets.UpdateNotification`
  (`UpdateBucketNotificationRequest`), and `Buckets.DeleteNotification`.
- Bucket custom domains and static website routing: `Buckets.ListDomains`, `Buckets.CreateDomain`
  (`CreateBucketDomainRequest`, `BucketDomain`), `Buckets.UpdateDomain`
  (`UpdateBucketDomainRequest`), and `Buckets.DeleteDomain`.

### Changed

- Synced the vendored OpenAPI spec with the latest public API, mapping `putObjectLock` and
  `putBucketObjectLock` directly without `aheadOfSpec` overrides.

## v0.6.1 — 2026-11-25

### Changed

- The vendored spec is the one now published. `CreateAgentEnrollment` and `RevokeAgent` work on
  every connection: AWS, Google Cloud, Azure and Huawei Cloud connections can have an agent too,
  for server copies, database imports and Kubernetes moves (Pantech still scans those clouds
  itself), and enrollment no longer answers `409 CLOUD_CONNECTION_NOT_AGENT`. The doc comments say
  so, and that a connection has one agent, so enrolling one on a server to copy it replaces the
  connection's agent until it is enrolled again. `RevokeAgent` also ends the agent's server copy
  uploads in progress.
- `CloudConnectionSetup.Agent` is set for any connection while the agent is available, and
  `CloudAgentSetup.DownloadURL` is nil when no binaries are published: use `Image`.
- Operations in the published spec that the SDK does not wrap yet (functions, email, instance
  password reset and the database CA certificate) are listed as such in the coverage test; call
  them with `Client.Do`.

## v0.6.0 — 2026-11-25

### Added

- `Databases.GetSnapshotSchedule` and `Databases.PutSnapshotSchedule`: automatic snapshots of a
  database's data disk, as for instances and volumes.
- Migrate connects every cloud it supports: `Migrate.ListProviders` (`CloudProvider`) lists them.
  Google Cloud, Azure and Huawei Cloud are federated like AWS: send what their setup printed with
  `UpdateCloudConnectionRequest.GCP`, `Azure` or `Huawei` (`CloudGCPFederation`,
  `CloudAzureFederation`, `CloudHuaweiFederation`). DigitalOcean, Hetzner, Linode, Vultr, Contabo
  and OpenStack are read by the Pantech Migrate agent: `Migrate.CreateAgentEnrollment`
  (`CloudAgentEnrollment`, a one-time code; not retried, since each call issues a new code) and
  `Migrate.RevokeAgent`. `CloudConnection` gains `ExternalAccountID`, `GCP`, `Azure`, `Huawei` and
  `Agent` (`CloudAgentStatus`); `CloudConnectionSetup` gains `Access`, `TemplateFormat`, `Files`,
  `Permissions` and `Agent` (`CloudAgentSetup`); `CloudScan` gains `Runner`, `Provider` and
  `ExternalAccountID`. New constants `CloudProvider…`, `CloudAccessFederated`/`CloudAccessAgent` and
  `CloudConnectionAwaitingAgent`.
- People: `CloudUser` gains `ID`, `Source`, `AccessLevel` and `Roles`, and
  `Migrate.SendInvites` invites a plan's `user` items (`MigrationInvites`,
  `MigrationInviteResult`); `MigrationItemTarget` gains `InviteID` and `InvitedAt`.
- Windows servers: `CloudInstance.OSName` and `MigrationItemTarget.ImageSlug`.
- Bucket imports: `Migrate.GetCopyAccess` and `Migrate.SetCopyAccess` (`CopyAccess`,
  `CopyAccessRequest`), `ListBucketImports`, `StartBucketImport`, `GetBucketImport`,
  `CancelBucketImport` and `ResyncBucketImport` (`BucketImport`, `StartBucketImportRequest`,
  `ResyncBucketImportRequest`), and `MigrationItemTarget.Bucket` (`MigrationBucketTarget`).
- Server copies: `Migrate.StartServerCopy`, `GetServerCopyTemplate`
  (`GetServerCopyTemplateParams`), `ListServerCopies`, `GetServerCopy`, `SyncServerCopy`,
  `CutOverServerCopy` and `CancelServerCopy` (`ServerCopy`, `StartServerCopyRequest`,
  `ServerCopyActRequest`, `ServerCopyTemplate`).
- Database imports: `Migrate.StartDatabaseImport`, `ListDatabaseImports`, `GetDatabaseImport`,
  `CheckDatabaseImportReadiness`, `CutOverDatabaseImport`, `CancelDatabaseImport` and
  `RevokeDatabaseImportAccess` (`DatabaseImport`, `StartDatabaseImportRequest`).
- Kubernetes moves: `Migrate.GetKubernetesMoveSourceAccess`, `StartKubernetesMove`,
  `ListKubernetesMoves`, `GetKubernetesMove` (`KubernetesMoveDetail`), `PreviewKubernetesMove`,
  `ApplyKubernetesMove`, `SyncKubernetesMoveVolumes`, `CutOverKubernetesMove`,
  `CancelKubernetesMove` and `DownloadKubernetesMoveManifests`; scans find Kubernetes clusters
  (`CloudInventory.KubernetesClusters`, `CloudScanCounts.KubernetesClusters`) and plans carry them
  (`MigrationItemTarget.Kubernetes`, `UpdateMigrationItemRequest.AllowVersionDowngrade`).

### Changed

- The new Migrate operations are listed in `aheadOfSpec` until the published spec has them; the
  vendored spec is unchanged.
- `CloudConnectionSetup.IssuerURL` and `Audience` are now `*string`: they are null for agent
  providers.

## v0.5.0 — 2026-11-24

### Added

- Dynamic IP on instances: `Instances.GetDynamicIP`, `SetDynamicIP`, `DisableDynamicIP` and
  `RotateDynamicIP`, plus `CreateInstanceRequest.DynamicIP` (`CreateInstanceDynamicIP`) to enable
  Dynamic IP at creation time, with `DynamicIP`, `DynamicIPEvent` and `PutDynamicIPRequest`.
  `RotateDynamicIP` is treated as non-replaying and is retried only on `429`.
- Object Storage (`c.ObjectStorage` and `c.Buckets`): status (`GetStatus`), hourly transfer and
  request usage (`GetUsage`), S3 access keys (`ListKeys`, `CreateKey`, `RevokeKey`;
  `CreatedObjectStorageKey` hides `SecretAccessKey` from `fmt`), buckets (`List`, `Create`, `Get`,
  `Update`, `Delete` with `DeleteBucketParams{Force}`, `GetStats`, `Empty`), bucket rules
  (`GetCORS`/`PutCORS`, `GetLifecycle`/`PutLifecycle`, `GetTags`/`PutTags`,
  `GetObjectLock`/`PutObjectLockConfig`), object operations (`ListObjects`, `GetObjectMeta`,
  `DownloadObject`, `PresignDownload`, `UploadObject`, `PresignUpload`, `CreateFolder`,
  `CopyObject`, `DeleteObjects`, `PutObjectTags`, `PutObjectLock`, `PutObjectVisibility`), and
  multipart uploads (`StartMultipartUpload`, `SignMultipartPart`, `UploadMultipartPart`,
  `CompleteMultipartUpload`, `AbortMultipartUpload`).
- `Client.Do` supports raw `[]byte` request bodies (sending `Content-Type: application/octet-stream`
  unless overridden via `WithRequestHeader`).

## v0.4.0 — 2026-11-10

### Changed

- The vendored spec is the current public API, with DNS, domains, the container registry, IAM and
  certificates; every new operation has a method.

### Added

- `DNS`, for Pantech DNS: `ListZones`/`AllZones`, `CreateZone`, `GetZone`, `UpdateZone`,
  `DeleteZone` and `VerifyZone` for hosted zones; `ListRecords`/`AllRecords`, `CreateRecord`,
  `GetRecord`, `UpdateRecord`, `DeleteRecord` and `BatchRecords` (up to 1000 changes, all or
  nothing) for record sets; `ImportZone` and `ExportZone` for BIND zone files.
  `DNS.WaitForZone` and `DNS.WaitForRecord` return a `*DNSFailureError` when the zone or record
  fails.
- `Domains`: `ListTLDs`, `Search`, `CheckTransfer`, `List`/`All`, `Get`, `Register`, `Transfer`,
  `Renew`, `Update` (auto-renew, transfer lock, privacy), `SetNameServers`, `GetContact`,
  `UpdateContact`, `RequestAuthCode`, `GetAuthCode`, `ListOrders` and `GetOrder`.
  `Domains.WaitForOrder` returns a `*DomainOrderError` (with `Refunded`) when an order fails, and
  `Domains.WaitForAuthCode` waits for a requested auth code. `TLDOffer.RegisterPrice`,
  `TransferPrice` and `RenewPrice` compute an order's amount.
- `Domains.RetryOrderPayment` (`POST /domain-orders/{order_id}/retry-payment`): an order waiting
  in `awaiting_payment` tries its payment again at once and waits another hour; it never charges
  twice. `409 CodeDomainOrderNotAwaitingPayment` when the order is not waiting for a payment.
  `DomainOrder.PaymentURL` is now set only when the bank asks the customer to confirm a saved-card
  payment, and `DomainPaymentRequiredError` reads well without one.
- `WithIfMatch(version)`, which sends `If-Match` so a change applies only to the version you read
  (`412 VERSION_CONFLICT` otherwise).
- Constants for the problem codes of DNS and domains, such as `CodeDNSRecordExists`,
  `CodeVersionConflict` and `CodeDomainNotAvailable`.
- `DomainContact`, `TransferDomainRequest` and `DomainAuthCode` do not print their contents with
  `fmt`, so the registrant contact and auth codes stay out of logs.
- `examples/dns-records`.
- `Certificates`, for the certificate manager: `List`/`All`, `Request`, `Import`, `Get`,
  `Update`, `Verify`, `Reimport`, `Export`, `Revoke` and `Delete`, and `WaitForCertificate`,
  which returns a `*CertificateFailureError` when the certificate fails, expires or is revoked.
  `ExportedCertificate.FullChainPEM`. The private key in `ExportedCertificate`,
  `ImportCertificateRequest` and `ReimportCertificateRequest` never prints with `fmt`. Constants
  for the certificate problem codes, such as `CodeCertificateNotExportable`.
- `DNSZone.DelegationDeadlineAt`, and `DNS.QuoteZones` (`DNSZoneQuote`): five zones are free,
  each further one is billed by the hour.
- Card payment for domain orders: `DomainOrder.PaymentURL` and `PaymentExpiresAt`, the
  `awaiting_payment` status (`DomainOrderAwaitingPayment`). `Domains.WaitForOrder` returns a
  `*DomainPaymentRequiredError` (matching `pantech.ErrPaymentRequired`) carrying the payment link
  instead of waiting on the user, and `Domains.WaitForPayment` waits through the payment until
  the order succeeds or fails.
- `TLDOffer.PrivacyAlwaysOn` for TLDs whose registry always hides contacts (.ng), and
  `CodePrivacyAlwaysOn`.
- HTTPS on appliance load balancers: `CertificateID`, `TLSPolicy` and `RedirectHTTP` on
  `CreateLoadBalancerRequest` and `UpdateLoadBalancerRequest`; `CertificateID`,
  `CertificateFingerprintSHA256`, `TLSPolicy` and `RedirectHTTP` on `LoadBalancer`; field codes such
  as `CodeLoadBalancerTLSNotSupported` and `CodeCertificateNotUsable`.
- `Registry`, for the private container registry: `GetNamespace` and `SetNamespace`;
  `ListRepositories`/`AllRepositories`, `CreateRepository`, `GetRepository`,
  `UpdateRepository` (description, visibility, immutable tags, retention) and
  `DeleteRepository`; `ListTags`/`AllTags`, `GetTag` and `DeleteTag`; `ListTokens`,
  `CreateToken` and `DeleteToken` for registry tokens. A created token's `Secret` is not printed
  by `fmt`. Constants for the registry's problem codes, such as `CodeRegistryNamespaceNotSet` and
  `CodeTagImmutable`, and `DefaultRegistryHost`.
- `IAM`, for teams and access policies: `ListActions`; `GetSettings` and `UpdateSettings` (the
  member baseline); `ListTeams`/`AllTeams`, `CreateTeam`, `GetTeam`, `UpdateTeam`, `DeleteTeam`,
  `ListTeamMembers`/`AllTeamMembers`, `AddTeamMember` and `RemoveTeamMember`;
  `ListPolicies`/`AllPolicies` (`Managed` filter), `CreatePolicy`, `GetPolicy`, `UpdatePolicy`
  (with `WithIfMatch`) and `DeletePolicy`; `ListAttachments`, `Attach` and `Detach`;
  `ListMembers`/`AllMembers` (`Q` matches email or name), `GetEffectiveAccess` and `Simulate`. Typed `PolicyStatement` and `PolicyConditions`, built with
  `pantech.Allow` and `pantech.Deny` and `WithSid`, `WithSourceIP` and `WithMFA`. Constants for
  the IAM problem codes, such as `CodeAccessDenied` and `CodeInvalidPolicy`.

## v0.3.0 — 2026-11-06

### Added

- `KubernetesVersionList.FixedNodeSizes` (`KubernetesFixedNodeSize`): the zones that build
  Kubernetes nodes only at fixed sizes, one entry per size. There, a cluster, a node plan resize
  and a node pool take only a plan of one of those sizes.

- `KubernetesNodePool.FailureCode` and `FailureReason`: why a pool's workers last failed to build
  (for example `PROVISIONING_CAPACITY_UNAVAILABLE`), while the pool stays `provisioning` or
  `updating` and is retried. Nil while nothing has failed, and on API versions that do not return
  them yet.

## v0.2.0 — 2026-10-28

### Added

- `Migrate`, for moving from another cloud: `CreateConnection`, `ListConnections`,
  `GetConnection`, `UpdateConnection` (name, role ARN, retry) and `DeleteConnection` for AWS
  connections through a read-only role; `StartScan`, `ListScans` and `GetScan` (with
  `GetCloudScanParams{Include: "inventory"}`); `CreateMigration`, `ListMigrations`,
  `GetMigration`, `RenameMigration`, `DeleteMigration`, `UpdateItem` and `ExportTerraform` for
  migration plans, their price comparison and their Terraform.
- `Migrate.WaitForConnection` and `Migrate.WaitForScan`, which return a `*CloudFailureError` when
  the connection or scan fails.
- `KubernetesCluster.NodeHealth`, `NodeHealthReason`, `ReadyNodes` and `NodesCheckedAt`, and
  `CreateLoadBalancerRequest.Protocol`.
- `examples/migrate-from-aws`.

### Changed

- The vendored spec is the current public API. Agent sessions, which answer only AI apps connected
  through Pantech's MCP server, have no methods yet.

## v0.1.0 — 2026-10-24

### Added

- First release: a typed method for every operation in the public API (instances and their
  orders, VPC networks, subnets, firewall rules, public IPs, port forwarding, security groups,
  load balancers, volumes, snapshots, databases and their orders, Kubernetes clusters, node pools
  and add-ons, SSH keys, webhooks, operations, catalogue, billing, usage, and `Me`, including
  `Me.Revoke` for `DELETE /me`).
- `Client.Do` for raw calls with the same auth, retries and errors, and per-call options
  `WithIdempotencyKey`, `WithRequestHeader` and `WithNoRetry`.
- An `Idempotency-Key` (UUIDv4) on every write, reused across retries; retries with jittered
  backoff on network errors, 429 (honouring `Retry-After`), 500, 502, 503 and 504, except on the
  routes the API does not replay.
- `*pantech.Error` with the problem's status, code, title, detail, request id, field errors and
  `Retry-After`, and `pantech.IsCode`.
- `iter.Seq2` iterators over paginated lists, `Operations.Wait`, `Operations.Stream`,
  `Instances.WaitForOrder` and `Databases.WaitForOrder`.
- `VerifyWebhook`, `ParseWebhook` and `SignWebhook` for `Pantech-Signature`.
