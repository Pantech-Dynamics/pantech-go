# pantech-go

[![CI](https://github.com/Pantech-Dynamics/pantech-go/actions/workflows/ci.yml/badge.svg)](https://github.com/Pantech-Dynamics/pantech-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/Pantech-Dynamics/pantech-go.svg)](https://pkg.go.dev/github.com/Pantech-Dynamics/pantech-go)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

The official Go SDK for the [Pantech Dynamics public API](https://docs.pantechdynamics.com/api):
instances (including Dynamic IP), VPC networks, firewalls, public IPs, load balancers, volumes,
snapshots, managed databases, managed Kubernetes, S3-compatible object storage, DNS, domains, a
private container registry, teams and access policies, TLS certificates, SSH keys, webhooks,
billing, usage, and moving from another cloud.

- Every operation in the public API has a typed method, except agent sessions, which answer only
  AI apps connected through Pantech's MCP server.
- Writes carry an `Idempotency-Key` that is reused when a request is retried, so a retry never
  makes a change twice.
- Errors are typed (`*pantech.Error`) with the API's stable problem code.
- Lists are Go iterators (`iter.Seq2`); asynchronous changes have waiting helpers.
- No dependencies outside the standard library.

## Install

```sh
go get github.com/Pantech-Dynamics/pantech-go
```

Go 1.26 or newer (the SDK supports the two most recent Go releases).

## Quickstart

```go
package main

import (
	"context"
	"fmt"
	"log"

	pantech "github.com/Pantech-Dynamics/pantech-go"
)

func main() {
	c, err := pantech.NewClient() // reads PANTECH_API_KEY
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	for vm, err := range c.Instances.All(ctx, nil) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(vm.ID, vm.Name, vm.ObservedState)
	}
}
```

More in [`examples/`](examples): creating an instance, listing everything, following an
operation, a webhook receiver, moving from AWS, and DNS records.

## Authentication

Create an API key in the console under **Organization › API keys**. A `read` key can call every
GET; a `write` key can also create, change and delete.

```go
c, err := pantech.NewClient(
	pantech.WithAPIKey(os.Getenv("PANTECH_API_KEY")), // the default source
	pantech.WithBaseURL("https://api.pantechdynamics.com/public/v1"), // or PANTECH_API_URL
)
```

| Option | What it does |
|---|---|
| `WithAPIKey(key)` | The `PAN_…` key. Default: `$PANTECH_API_KEY`. |
| `WithBaseURL(url)` | Base URL including `/public/v1`. Default: `$PANTECH_API_URL`, then production. |
| `WithHTTPClient(h)` | Your `*http.Client`. Its `Timeout` bounds each attempt (default 90 s). Redirects are never followed, whatever its `CheckRedirect` says (the SDK uses a copy): a `3xx` returns an error wrapping `ErrRedirect`, so the API key never reaches another address. |
| `WithUserAgent(ua)` | Replaces the `pantech-go/<version>` User-Agent. |
| `WithMaxRetries(n)` | Retries after the first try. Default 3; 0 turns them off. |
| `WithHeader(k, v)` | A header on every request. |

The key is sent only in the `Authorization: Bearer` header. The SDK never logs it, and printing
a `Client` does not show it. `c.Me.Get(ctx)` describes the key; `c.Me.Revoke(ctx)` revokes it.

## Services

`c.Instances`, `c.Networks`, `c.Subnets`, `c.FirewallRules`, `c.PublicIPs`,
`c.PortForwardingRules`, `c.SecurityGroups`, `c.LoadBalancers`, `c.Volumes`, `c.Snapshots`,
`c.Databases`, `c.Kubernetes`, `c.ObjectStorage`, `c.Buckets`, `c.SSHKeys`, `c.Webhooks`,
`c.Migrate`, `c.DNS`, `c.Domains`, `c.Registry`, `c.Functions`, `c.IAM`, `c.Certificates`,
`c.ResourceMap`, `c.Goals`, `c.Operations`, `c.Images` (catalogue and custom images), `c.Apps`
(one-click apps), `c.Tunnels` (Pantech Tunnel), `c.Alerts` (Monitoring and alerts), `c.AuditLog`,
`c.Catalog` (regions, plans, disk offerings, database engines, Kubernetes versions, the rate card
and price estimates), `c.Billing` (credit, receipts, usage, FOCUS cost export) and `c.Me`.

Request types follow the API's field names. Optional fields are pointers, and a nil field is not
sent; `pantech.Ptr` sets one inline:

```go
_, err := c.Volumes.Create(ctx, pantech.CreateVolumeRequest{
	Name:             "data",
	DiskOfferingSlug: "custom",
	SizeGB:           pantech.Ptr(50),
})
```

For anything the typed methods do not cover, `Do` sends a raw call with the same auth, retries
and error handling:

```go
var out map[string]any
err := c.Do(ctx, "GET", "/instances", url.Values{"q": {"web"}}, nil, &out)
```

## Errors

Every API error is a `*pantech.Error` with `Status`, `Code`, `Title`, `Detail`, `RequestID`,
`Errors` (the invalid fields of a `422`) and `RetryAfter`. Branch on `Code`, never on `Detail`:

```go
vm, err := c.Instances.Get(ctx, id)
switch {
case pantech.IsCode(err, "RESOURCE_NOT_FOUND"):
	// gone
case err != nil:
	if e, ok := pantech.AsError(err); ok {
		log.Printf("%s (quote request %s to support)", e.Detail, e.RequestID)
	}
	return err
}
```

`Detail` is plain language and safe to show to your users. The codes of newer features have
constants, such as `pantech.CodeDNSRecordExists` and `pantech.CodeDomainNotAvailable`.

## Pagination

Lists return `{data, next_cursor}`. Paginated lists have two methods: `List` returns one
`*Page[T]`, and `All` iterates over every item, fetching pages as needed:

```go
page, err := c.Volumes.List(ctx, &pantech.ListParams{Limit: 100, Q: "db"})
// page.Data, page.NextCursor, page.HasMore()

for vol, err := range c.Volumes.All(ctx, &pantech.ListParams{ObservedState: "active"}) {
	if err != nil {
		return err
	}
	fmt.Println(vol.Name)
}
```

Lists the API returns in one page (regions, plans, images, SSH keys, webhooks, clusters…) return
a plain slice, and still follow `next_cursor` should the API ever add pages.

## Operations

Writes return `202 Accepted` with an operation. Wait for it:

```go
accepted, err := c.Instances.Stop(ctx, id)
if err != nil {
	return err
}
op, err := c.Operations.Wait(ctx, accepted.OperationID, &pantech.WaitOptions{Timeout: 10 * time.Minute})
var failed *pantech.OperationError
if errors.As(err, &failed) {
	fmt.Println(failed.Operation.Failure.Code, failed.Operation.Failure.Reason)
}
```

or follow it over Server-Sent Events with `c.Operations.Stream(ctx, id)`.

A new instance or database is an order, paid first: `c.Instances.WaitForOrder` and
`c.Databases.WaitForOrder` wait until it is `provisioned` and return an `*pantech.OrderError` when
it ends `payment_failed` or `failed`.

## Dynamic IP

Instances can enable **Dynamic IP** to rotate their outbound public IP address on a schedule
(`every_12_hours`, `daily`, `weekly`, `monthly`) or on demand:

```go
// Enable at instance creation:
order, err := c.Instances.Create(ctx, pantech.CreateInstanceRequest{
	Name:      "scraper-1",
	PlanSlug:  "standard-1",
	ImageSlug: "ubuntu-24-04",
	SSHKeyID:  "sshk_…",
	DynamicIP: &pantech.CreateInstanceDynamicIP{
		Schedule:    "daily",
		Connections: pantech.Ptr("keep"),
	},
})

// Or manage Dynamic IP on an existing instance:
dip, err := c.Instances.SetDynamicIP(ctx, "vm_…", pantech.PutDynamicIPRequest{
	Schedule: "every_12_hours",
	OnDemand: pantech.Ptr(true),
})
dip, err = c.Instances.GetDynamicIP(ctx, "vm_…")
dip, err = c.Instances.RotateDynamicIP(ctx, "vm_…")
dip, err = c.Instances.DisableDynamicIP(ctx, "vm_…")
```

The image decides where an instance can have one: `DynamicIPZones` of `c.Catalog.ListImages` lists the
zones, and `AgentZones` those where it can have the Pantech agent (`AgentEnabled` at creation). Some
images take the agent but no Dynamic IP.

## SSH and RDP access

`c.Instances.GetAccess` says who connected to an instance's SSH (22) and RDP (3389) ports over
the last seven days: one row per source address and port, the most frequent first, with a count,
when it was first and last seen, and its country and network once location data is available.
It is recorded from connection metadata on the host: addresses, ports and counts, never what a
connection carried.

```go
acc, err := c.Instances.GetAccess(ctx, "vm_…")
if acc.Available {
	for _, src := range acc.Sources {
		fmt.Println(src.Service, src.IP, src.Count, src.LastSeen)
	}
}
```

## Cost, size and activity

`c.Instances.GetSizing` says what an instance costs a month and so far this billing period (before
VAT), how much of its plan it uses, and whether the plan is the right size (`Verdict`). `Suggestion`
is a plan that fits better, or nil; nothing changes until you act on it yourself. `not_enough_data`
means it cannot be judged yet, for example in its first day; `Reason` says why. `idle`
(`pantech.InstanceSizeIdle`) means it has done almost nothing for a week: no plan is suggested, and
nothing is ever stopped for you. `PartnerRecommendation` is true when our sizing partner's
recommendation produced or agreed with the advice; the advice only ever names Pantech plans.

```go
s, err := c.Instances.GetSizing(ctx, "vm_…")
fmt.Println(s.Verdict, s.Reason)
if p := s.MonthlyPrice; p != nil { // minor units, before VAT
	fmt.Println(p.AmountMinor, p.Currency, "a month")
}
if g := s.Suggestion; g != nil && g.How == pantech.InstanceSizeByResize {
	fmt.Println("resize to", g.Plan.Name, "for", g.MonthlyDifference.AmountMinor, "more a month")
}
if s.Verdict == pantech.InstanceSizeIdle {
	fmt.Println("idle for a week: consider stopping it")
}
```

`c.Instances.GetActivity` says what uses it right now: CPU, memory, disk, network and the busiest
programs of the last half hour by name. A program's name is chosen by whoever started it: show it as text, never act on
it. [`examples/right-size`](examples/right-size) goes through every instance.

```go
act, err := c.Instances.GetActivity(ctx, "vm_…")
for _, p := range act.Programs {
	fmt.Println(p.Name, p.CPUPercent, p.MemoryMB)
}
```

## Resource map

`c.ResourceMap.Get` returns everything the organization runs in one call: instances, volumes, VPC
networks, subnets, public IPs, load balancers, managed databases, buckets, Kubernetes clusters and
functions (`Nodes`), what each has cost this calendar month so far before VAT (`MonthlyCost`, nil
when billing could not answer in time or the key's member may not read billing), and how they
connect (`Edges`). An edge is `configured` from the resources' own settings (a volume attached to an
instance, something in a subnet, a public IP on an instance, a load balancer's targets) or
`measured`: traffic between two of your own instances over the last 24 hours, with the bytes sent
each way. Each kind is on the map only where the key's member may read it. A kind that could not
be read in time is named in `Partial`; the rest of the map is still there, so call again later.

```go
m, err := c.ResourceMap.Get(ctx)
for _, n := range m.Nodes {
	if n.MonthlyCost != nil {
		fmt.Println(n.Kind, n.Name, n.MonthlyCost.AmountMinor, n.MonthlyCost.Currency)
	}
}
for _, e := range m.Edges {
	if e.Kind == pantech.ResourceMapTraffic {
		fmt.Println(e.From, "->", e.To, *e.BytesFromTo, "bytes")
	}
}
if len(m.Partial) > 0 {
	fmt.Println("not read in time:", m.Partial)
}
```

## Goals

`c.Goals` says what you want and lets Pantech propose the changes: stop instances on a schedule
(`stop_on_schedule`), right-size (`rightsize`), stop idle instances (`stop_idle`) or remove old
storage (`cleanup_storage`). Pantech evaluates each goal every 15 minutes and proposes one change at
a time, shown as `Current → Proposed` with its monthly effect and a risk. **Nothing changes until a
person approves a proposal**, unless the goal's `ApprovalMode` lets its creator's low-risk changes
(`allow_low_risk`) or all but deletes (`allow_all`) run without asking. A delete always needs a
person.

```go
g, err := c.Goals.Create(ctx, pantech.CreateGoalRequest{
	Name: "Dev VMs at night",
	Kind: pantech.GoalStopOnSchedule,
	Template: pantech.GoalTemplateInput{
		Instances: &pantech.GoalInstancesInput{TagKey: pantech.Ptr("env"), TagValue: pantech.Ptr("dev")},
		Schedule:  &pantech.GoalScheduleInput{StopAt: "19:00", StartAt: "07:00"},
	},
})
```

`c.Goals.Draft` turns one sentence into a goal for you to check; it creates nothing (and sends no
`Idempotency-Key`). An organization may draft 5 goals a minute and 100 a day: past that it is
`429 RATE_LIMITED` with `RetryAfter` (a wait of up to a minute is retried for you; a longer one is
returned at once). `503 GOAL_PLANNER_UNAVAILABLE` means drafting is not available right now, while
everything else about goals works:

```go
d, err := c.Goals.Draft(ctx, pantech.DraftGoalRequest{Sentence: "stop my dev VMs at 7pm on weekdays"})
fmt.Println(d.Kind, d.Template.Schedule.StopAt) // check it, then:
g, err = c.Goals.Create(ctx, d.CreateRequest())
```

Approve or reject each proposal yourself, naming the `Version` you read. Approving runs the change
at once through the resource's own operation (follow `OperationID` with `c.Operations.Get`); the key's
member needs `goals:Approve` and the change's own permission, such as `instances:Stop`; a delete
approved with an AI app's key also needs its delete scope (`403 INSUFFICIENT_SCOPE`). A proposal is
decided once: `pantech.CodeProposalStale`, `CodeProposalExpired`, `CodeProposalAlreadyDecided` and
`CodeProposalNotApprovable` (advice, `new_instance`, which you dismiss with `RejectProposal`) say why
an approval was refused; `pantech.CodeGoalPausedByPantech` means Pantech paused the goal, and
`CodeConflict` that the proposal changed while its operation was asked for (read it again).
`MonthlyEffect` is nil when it cannot be priced or when the key's member may not read billing
(`billing:Read`): show it as hidden, never as zero.

```go
for p, err := range c.Goals.AllProposals(ctx, g.ID, nil) {
	if err != nil {
		return err
	}
	if p.State != pantech.GoalProposalOpen || !p.Approvable {
		continue
	}
	fmt.Println(p.Resource.Name, p.Current, "→", p.Proposed, p.Risk)
	if _, err := c.Goals.ApproveProposal(ctx, p.ID, p.Version); pantech.IsCode(err, pantech.CodeProposalStale) {
		continue // the resource changed: read the proposals again
	}
}
```

`c.Goals.Update` pauses or resumes a goal or changes its approval mode (only its creator can let it
run without asking). A goal whose `PausedReason` is `pantech.GoalPausedByPantech` is resumed only by
Pantech support (`409 GOAL_PAUSED_BY_PANTECH`); you can still reject its proposals or delete it. And `c.Goals.Delete` withdraws its open proposals. Access policies use
`goals:Read`, `goals:Create`, `goals:Update`, `goals:Delete` and `goals:Approve`.

## FOCUS cost export

`c.Billing.GetFocusExport` returns a calendar month's billed charges as
[FinOps FOCUS 1.2](https://focus.finops.org) rows, and `GetFocusExportCSV` the same month as the
CSV file any FOCUS-aware cost tool loads. Amounts are exactly what was billed, in your billing
currency, as decimal strings in the major unit (`"12.50"`).

```go
exp, err := c.Billing.GetFocusExport(ctx, "2026-11")
for _, row := range exp.Rows {
	fmt.Println(row["ChargeCategory"], row["BilledCost"], row["BillingCurrency"])
}
csv, err := c.Billing.GetFocusExportCSV(ctx, "2026-11")
err = os.WriteFile("pantech-focus-2026-11.csv", csv, 0o644)
```

## Move from another cloud

`c.Migrate` connects an account in another cloud read-only, scans what runs there, and plans the
move with a price comparison and a Terraform export. Nothing is created on Pantech until you apply
the Terraform or start a move. `c.Migrate.ListProviders` lists the clouds it can read:

- AWS, Google Cloud, Azure and Huawei Cloud are read with short-lived tokens Pantech signs and your
  cloud trusts (no access keys are shared). The connection's `Setup` holds what to run there: an
  AWS CloudFormation template, a gcloud or Azure CLI script, or Huawei Cloud's steps.
- DigitalOcean, Hetzner, Linode, Vultr, Contabo and OpenStack are read by the Pantech Migrate agent,
  which you run on your own machine with a read-only token that never leaves it.

Any connection, AWS, Google Cloud, Azure and Huawei Cloud included, can have one agent for the copy
steps that read from inside your network: server copies, database imports and Kubernetes moves.

```go
conn, err := c.Migrate.CreateConnection(ctx, pantech.CreateCloudConnectionRequest{Name: "Production AWS"})
// Create the stack from *conn.Setup.QuickCreateURL (or conn.Setup.Template) in AWS, then:
_, err = c.Migrate.UpdateConnection(ctx, conn.ID, pantech.UpdateCloudConnectionRequest{RoleARN: &roleARN})
// Google Cloud, Azure and Huawei Cloud send what their setup printed instead:
//   pantech.UpdateCloudConnectionRequest{GCP: &pantech.CloudGCPFederation{...}}
conn, err = c.Migrate.WaitForConnection(ctx, conn.ID, nil)

scan, err := c.Migrate.StartScan(ctx, conn.ID)
scan, err = c.Migrate.WaitForScan(ctx, scan.ID, nil)

plan, err := c.Migrate.CreateMigration(ctx, pantech.CreateMigrationRequest{ScanID: scan.ID, Name: "Move"})
fmt.Println(plan.Estimate.PantechMonthlyMinor, plan.Estimate.SourceMonthlyMinor)
tf, err := c.Migrate.ExportTerraform(ctx, plan.ID) // tf.Files: main.tf, variables.tf
```

To enroll a connection's agent, issue a code and run the enroll command where the agent will run;
the code is shown once and works for an hour:

```go
conn, err := c.Migrate.CreateConnection(ctx, pantech.CreateCloudConnectionRequest{
	Provider: pantech.Ptr(pantech.CloudProviderHetzner), Name: "Hetzner",
})
enr, err := c.Migrate.CreateAgentEnrollment(ctx, conn.ID)
fmt.Println(enr.EnrollCommand) // run it on your machine, then conn.Setup.Agent.RunCommand
_, err = c.Migrate.RevokeAgent(ctx, conn.ID) // ends the agent's access at once
```

A failed connection or scan returns a `*pantech.CloudFailureError` whose `Failure.Message` says
what to do. A scan also reads each server's CPU, network and disk use from the source cloud's own
monitoring (`CloudInstance.Usage`, nil where the source did not report it) and, on AWS, the
account's crypto-mining, backdoor and trojan findings (`CloudScan.SecurityFindings`). The plan's
`Estimate.SourceListMonthlyMinor` prices the planned servers at their provider's public list
price, useful where the source's own bill cannot be read. It is given only where Pantech is cheaper:
otherwise `Estimate.SourceListHiddenReason` is `pantech_not_cheaper`. The same holds for the source's
own bill: `Estimate.SourceMonthlyMinor` is nil and `Estimate.SourceBillHiddenReason` is
`pantech_not_cheaper` when Pantech is not cheaper in the bill's currency, while `SourceKnown`,
`SourceCurrency` and `SourceMonths` stay. `c.Migrate.UpdateItem` excludes an item or changes its plan, size, range or role before
you export. The whole flow is in [`examples/migrate-from-aws`](examples/migrate-from-aws).

### Review and AI proposals

Pantech reviews every plan's scanned resources automatically. A plan whose `RiskLevel` is
`review` or `high` has `ReviewStatus` `pending` until Pantech has looked at it (`RiskReasons` say
why, in words safe to show); until then every move answers `409 MIGRATION_REVIEW_REQUIRED`, and
`409 MIGRATION_REVIEW_REJECTED` if it was not approved. The plan's creator is emailed the decision.

```go
_, err := c.Migrate.StartServerCopy(ctx, plan.ID, req)
if pantech.IsCode(err, pantech.CodeMigrationReviewRequired) {
	// Try again once the plan is approved.
}
```

Pantech's AI planner proposes, item by item, which servers, databases and volumes to move, onto
which Pantech plan, in which wave, and which to leave behind, with a safety summary, risks,
questions to answer and the monthly saving. It reads only sizes, instance types, regions and
prices, and changes nothing until you apply the proposal:

```go
p, err := c.Migrate.CreateProposal(ctx, plan.ID)
p, err = c.Migrate.WaitForProposal(ctx, plan.ID, p.ID, nil) // usually under 90 seconds
switch p.Status {
case pantech.MigrationProposalProposed:
	p, err = c.Migrate.ApplyProposal(ctx, plan.ID, p.ID) // sets each item's plan, excludes the rest
case pantech.MigrationProposalHeld:
	// The plan needs Pantech's review first.
}
```

A failed proposal returns a `*pantech.MigrationProposalError`; `ListProposals` and `GetProposal`
read earlier ones. `CodeMigratePlannerUnavailable` (503) means the planner is not offered on this
deployment: plan by hand with `UpdateItem`.

### Moving what the plan lists

Each move is free; what it creates on Pantech bills as usual.

| What | Methods |
| --- | --- |
| People (`user` items) | `SendInvites` sends Pantech invites with each item's role; nobody is invited twice |
| Buckets | `SetCopyAccess` / `GetCopyAccess` grant a copy role for the chosen buckets; `StartBucketImport`, `ListBucketImports`, `GetBucketImport`, `ResyncBucketImport` (copies only what changed; `MirrorDeletes` needs the delete scope), `CancelBucketImport` |
| Servers | `StartServerCopy` (through the agent, or AWS snapshots with `GetServerCopyTemplate`), `ListServerCopies`, `GetServerCopy`, `SyncServerCopy`, `CutOverServerCopy` (builds the instance), `CancelServerCopy` |
| Databases | `StartDatabaseImport` (`dump` or `replicate`, through the agent), `ListDatabaseImports`, `GetDatabaseImport`, `CheckDatabaseImportReadiness`, `CutOverDatabaseImport`, `CancelDatabaseImport`, `RevokeDatabaseImportAccess` |
| Kubernetes | `GetKubernetesMoveSourceAccess` (manifests for the source cluster), `StartKubernetesMove`, `ListKubernetesMoves`, `GetKubernetesMove`, `PreviewKubernetesMove`, `ApplyKubernetesMove`, `SyncKubernetesMoveVolumes`, `CutOverKubernetesMove`, `CancelKubernetesMove`, `DownloadKubernetesMoveManifests` |

```go
cp, err := c.Migrate.StartServerCopy(ctx, plan.ID, pantech.StartServerCopyRequest{
	ItemKey: "instance:us-east-1:i-0abc", SecurityGroupID: pantech.Ptr("sg_…"),
})
// Poll c.Migrate.GetServerCopy until cp.Status is "synced", stop the application, then:
cp, err = c.Migrate.CutOverServerCopy(ctx, cp.ID, pantech.ServerCopyActRequest{})
```

## DNS and domains

`c.DNS` hosts zones on Pantech DNS, on Pantech's own name servers, and manages their record
sets. A new zone answers once the domain's registrar delegates to its two `NameServers`; records
added before that stay `pending` until the zone is active. In an active zone a write answers at
once with the record `pending`, it is served within about a minute, and `c.DNS.WaitForRecord`
waits for that. Five zones are free; `c.DNS.QuoteZones` says what the rest cost a month.

```go
zone, err := c.DNS.CreateZone(ctx, pantech.CreateDNSZoneRequest{Name: "example.com"})
rec, err := c.DNS.CreateRecord(ctx, zone.ID, pantech.CreateDNSRecordRequest{
	Name: "www", Type: pantech.DNSRecordA, Values: []string{"203.0.113.10"},
})
rec, err = c.DNS.WaitForRecord(ctx, zone.ID, rec.ID, nil)

// Change it only if nobody else has since you read it (412 VERSION_CONFLICT otherwise).
_, err = c.DNS.UpdateRecord(ctx, zone.ID, rec.ID, pantech.UpdateDNSRecordRequest{TTL: pantech.Ptr(60)},
	pantech.WithIfMatch(rec.Version))
```

`c.DNS.BatchRecords` applies up to 1000 changes all or nothing, and `ImportZone` and `ExportZone`
read and write BIND zone files.

`c.Domains` searches for, registers, transfers in, renews and configures domains. A registration
is paid from your credit before the registrar is asked, so `Register` returns the order to wait
for; a failed order returns a `*pantech.DomainOrderError` and its amount goes back to your credit.
When credit falls short the order waits in `awaiting_payment` for an hour: in US dollars your
saved card is charged the difference, and in naira you add credit. `WaitForOrder` then returns a
`*pantech.DomainPaymentRequiredError`, whose `PaymentURL` is set only when the bank asks the user
to confirm the payment; `WaitForPayment` follows the order until it completes (or fails
`insufficient_credit`, with nothing charged, when the payment window ends), and
`RetryOrderPayment` tries the payment again at once and waits another hour. It never charges twice. Prices are before VAT; `TLDOffer.PrivacyAlwaysOn`
marks TLDs (.ng) whose registry always hides the contact.

Privacy (ID protection) is on by default (`Privacy` left nil). Where a TLD's `PrivacyMinor` is
above 0 it is priced on its own: it adds `TLDOffer.PrivacyPrice(years)` to the order and to each
renewal while it is on (`DomainOrder.PrivacyMinor` is that part); send `Privacy: pantech.Ptr(false)`
to leave it out. Turn it off later with `Update` (free, not charged at the next renewal) and back on
with `EnablePrivacy`, which places a privacy order for one year, paid from credit before privacy is
turned on. `PrivacyMinor` 0 means privacy adds nothing: free, always on, or included in the price.
Set `AcceptTerms` only once the registrant has read and accepted the
[Domain Registration Agreement](https://pantechdynamics.com/legal/domain-registration).

```go
results, err := c.Domains.Search(ctx, "example")
// results[i].Status is available, unavailable or unknown; results[i].Price.RegisterPrice(years)
// is what registering costs, in minor units.
out, err := c.Domains.Register(ctx, pantech.RegisterDomainRequest{
	Name: "example.com", Years: pantech.Ptr(1), Contact: contact, AcceptTerms: true,
}, pantech.WithIdempotencyKey("register-example-com"))
order, err := c.Domains.WaitForOrder(ctx, out.Order.ID, nil)
var pay *pantech.DomainPaymentRequiredError
if errors.As(err, &pay) {
	if pay.PaymentURL != "" {
		fmt.Println("Confirm the payment here:", pay.PaymentURL)
	}
	order, err = c.Domains.WaitForPayment(ctx, out.Order.ID, nil)
}
```

The registrant contact is personal data: `pantech.DomainContact` prints as `{…}` so it does not
end up in logs. `c.Domains.RequestAuthCode` and `WaitForAuthCode` get the code that moves a domain
to another registrar (the transfer lock must be off); anyone holding it can take the domain.

## Container registry

`c.Registry` manages the organization's private registry: one namespace, its repositories, their
tags, and registry tokens for CI and clusters. Images themselves are pushed and pulled with
`docker` or any OCI client at `registry.pantechdynamics.com/<namespace>/<repository>:<tag>`.

```go
ns, err := c.Registry.SetNamespace(ctx, pantech.SetRegistryNamespaceRequest{Name: "acme"})
repo, err := c.Registry.CreateRepository(ctx, pantech.CreateRegistryRepositoryRequest{
	Name:      "api/server",
	Retention: &pantech.RegistryRetention{KeepLast: pantech.Ptr(50), KeepPattern: pantech.Ptr("v*")},
})
for tag, err := range c.Registry.AllTags(ctx, repo.ID, nil) {
	// tag.Name, tag.Digest, tag.Platforms ...
}

tok, err := c.Registry.CreateToken(ctx, pantech.CreateRegistryTokenRequest{
	Name: "github-actions", Permission: pantech.RegistryPush, Repositories: []string{"api/server"},
})
// tok.Secret is in this answer only: store it in your CI's secrets, then
//   echo "$TOKEN" | docker login registry.pantechdynamics.com -u pantech --password-stdin
```

`RegistryToken` prints without its `Secret`. `GetNamespace` answers `REGISTRY_NAMESPACE_NOT_SET`
until a namespace is claimed (`pantech.CodeRegistryNamespaceNotSet`).

## Serverless functions

`c.Functions` runs your code on each request to its own URL, on a schedule, or when invoked. Create
a function, deploy its code (one file, or a zip with its dependencies), and call it:

```go
fn, err := c.Functions.Create(ctx, pantech.CreateFunctionRequest{Name: "hello", ZoneID: "af-abj-1", Auth: pantech.FunctionAuthPublic})
_, err = c.Functions.Deploy(ctx, fn.ID, pantech.DeployFunctionRequest{
	FunctionSettings: pantech.FunctionSettings{
		Runtime:     pantech.FunctionRuntimeNodeJS22,
		Environment: []pantech.FunctionEnvironmentVariable{{Name: "TOKEN", Value: os.Getenv("TOKEN"), Secret: true}},
	},
	Source: pantech.FunctionSourceFile{Filename: "index.mjs", Content: `export async function handler(event) {
  return { status: 200, body: "hello " + (event.query.name ?? "world") };
}`},
})
// Once ListVersions shows the version ready, fn.URL answers. Or run it from here:
res, err := c.Functions.Invoke(ctx, fn.ID, map[string]any{"query": map[string]string{"name": "Ada"}})
```

`DeployZip` sends a zip of a folder (up to 25 MiB); `ListInvocations` and `GetInvocation` read its
logs, `GetMetrics` its calls and durations, and `CreateSchedule` calls it on a cron or rate
expression. See the [guide](https://docs.pantechdynamics.com/compute/serverless-functions).

## Teams and access policies

`c.IAM` decides who in the organization may do what. Owners are always allowed everything; a
matching deny wins over any allow, for admins too; members get what their policies (directly or
through their teams) allow, plus reads while the member baseline is `read`. `pantech.Allow` and
`pantech.Deny` build statements:

```go
pol, err := c.IAM.CreatePolicy(ctx, pantech.CreateIAMPolicyRequest{
	Name: "staging-operators",
	Statements: []pantech.PolicyStatement{
		pantech.Allow([]string{"instances:Read", "instances:Reboot", "instances:Resize"}, []string{"name:staging-*"}).
			WithSourceIP("102.89.0.0/16"),
		pantech.Deny([]string{"instances:Delete"}, []string{"name:prod-*"}).WithSid("NoProdDeletes"),
	},
})
team, err := c.IAM.CreateTeam(ctx, pantech.CreateIAMTeamRequest{Name: "Platform"})
_, err = c.IAM.AddTeamMember(ctx, team.ID, "usr_…")
_, err = c.IAM.Attach(ctx, pol.ID, pantech.AttachIAMPolicyRequest{PrincipalType: pantech.PrincipalTeam, PrincipalID: team.ID})

sim, err := c.IAM.Simulate(ctx, pantech.SimulateIAMAccessRequest{
	UserID: "usr_…", Action: "instances:Delete", ResourceName: pantech.Ptr("prod-api"),
})
fmt.Println(sim.Allowed, sim.Decision) // false explicit_deny
```

`UpdatePolicy` replaces the whole policy; pass `pantech.WithIfMatch(pol.Version)` so a change
made since you read it is not overwritten. A refused call answers `ACCESS_DENIED`
(`pantech.CodeAccessDenied`), naming the action.

## Certificates

`c.Certificates` issues TLS certificates free from a publicly trusted CA and renews them
automatically. A name in one of your active Pantech DNS zones is validated with no work on your
side; for any other name, add the CNAME its validation shows at your DNS host, once.

```go
cert, err := c.Certificates.Request(ctx, pantech.RequestCertificateRequest{
	Names: []string{"example.com", "*.example.com"}, Exportable: pantech.Ptr(true),
})
for _, v := range cert.Validations {
	if v.Method == pantech.ValidationCNAME {
		fmt.Printf("add %s CNAME %s\n", *v.CNAMEName, *v.CNAMETarget)
	}
}
cert, err = c.Certificates.WaitForCertificate(ctx, cert.ID, &pantech.WaitOptions{Timeout: time.Hour})

exp, err := c.Certificates.Export(ctx, cert.ID) // only when created Exportable
os.WriteFile("fullchain.pem", []byte(exp.FullChainPEM()), 0o600)
os.WriteFile("privkey.pem", []byte(exp.PrivateKeyPEM), 0o600)
```

`ExportedCertificate`, `ImportCertificateRequest` and `ReimportCertificateRequest` never print
their private key with `fmt`. `Import` and `Reimport` bring a certificate bought elsewhere.

## Object storage

`c.ObjectStorage` checks enablement, hourly transfer/request usage, and S3 access keys; `c.Buckets`
manages buckets, bucket rules (CORS, lifecycle, tags, object lock), object uploads/downloads,
presigned URLs and multipart uploads.

```go
st, err := c.ObjectStorage.GetStatus(ctx)
key, err := c.ObjectStorage.CreateKey(ctx, pantech.CreateObjectStorageKeyRequest{
	Name:    "backups",
	Buckets: pantech.Ptr([]string{"assets"}),
})
// key.SecretAccessKey is returned once and never prints with fmt.

bkt, err := c.Buckets.Create(ctx, pantech.CreateBucketRequest{
	Name:       "assets",
	Versioning: pantech.Ptr(true),
})
_, err = c.Operations.Wait(ctx, bkt.OperationID, nil)

_, err = c.Buckets.UploadObject(ctx, bkt.ID, &pantech.UploadBucketObjectParams{
	Key:         "hello.txt",
	ContentType: "text/plain",
}, []byte("hello world"))

data, err := c.Buckets.DownloadObject(ctx, bkt.ID, &pantech.DownloadBucketObjectParams{
	Key: "hello.txt",
})
```

## Webhooks

Verify every delivery against the raw body before acting on it:

```go
body, _ := io.ReadAll(r.Body)
event, err := pantech.ParseWebhook(secret, r.Header.Get("Pantech-Signature"), body, 0)
if err != nil {
	http.Error(w, "invalid signature", http.StatusBadRequest)
	return
}
```

`pantech.VerifyWebhook(secret, header, body, tolerance)` only checks the signature. The header is
`t=<unix>,v1=<hex HMAC-SHA256(secret, t + "." + body)>`; the comparison is constant time, the
default tolerance is 5 minutes, and during the 24 hours after a secret rotation either `v1` value
verifies. `pantech.SignWebhook` signs a body the same way, for testing your receiver.

## Custom images and user data

A custom image is a private image made from one of your servers, so new servers start with your
software already installed instead of being set up from scratch each time. User data is a
cloud-init script run on a new server's first boot, for the setup that differs per server. Both
are available to organizations they are enabled for (403 `CUSTOM_IMAGES_NOT_ENABLED` or 422
`USER_DATA_UNAVAILABLE` otherwise).

Before you image a server, remove secrets and machine-specific files from it (SSH host keys, API
tokens, shell history, cloud-init state): everything on the disk is copied into every server
launched from the image. Then stop it, or image a snapshot of its main disk:

```go
acc, err := c.Images.Create(ctx, pantech.CreateImageRequest{
	Name:        "web-golden-2026-12",
	Description: pantech.Ptr("nginx + app runtime"),
	Source:      pantech.ImageSource{InstanceID: pantech.Ptr("vm_123")}, // a stopped instance
})
if err != nil { ... }
op, err := c.Operations.Wait(ctx, acc.OperationID, nil) // acc.ResourceID is the image's cimg_… id
```

Launch from it with `ImageID` (instead of `ImageSlug`), with first-boot user data. Send the script
text itself, not base64; at most 10 KiB:

```go
order, err := c.Instances.Create(ctx, pantech.CreateInstanceRequest{
	Name:     "web-2",
	PlanSlug: "individual",
	ImageID:  pantech.Ptr("cimg_123"),
	SSHKeyID: "sshk_123",
	UserData: pantech.Ptr("#cloud-config\nruncmd:\n  - systemctl enable --now myapp\n"),
})
```

User data may hold secrets. The API keeps it encrypted only until the server is set up, never logs
it and never returns it (`Instance.UserDataPresent` only says one was sent), and the SDK never
prints it: `CreateInstanceRequest` and `RebuildRequest` hide it from `fmt` and logs. Prefer
fetching secrets at boot from a secret store over writing them into user data. `Images.List(ctx,
&pantech.ListImagesParams{Visibility: pantech.ImageVisibilityPrivate})` lists only your custom
images. A stored image is billed per GiB-month at the snapshot rate until you delete it with
`Images.Delete` (servers already launched from it keep running).

Refusals about a request's fields (`user_data`, `image_id`, `plan_slug`) are 422
`VALIDATION_FAILED` with the field and its code; check them with
`e.HasField("user_data", pantech.CodeUserDataTooLarge)` after `e, ok := pantech.AsError(err)`.

| Code | What to do |
|---|---|
| `IMAGE_SOURCE_NOT_STOPPED` | Stop the instance, or image a snapshot of its main disk. |
| `IMAGE_REFERENCE_CONFLICT` | Send `ImageSlug` or `ImageID`, not both. |
| `IMAGE_NOT_IN_REGION` | Launch in the region the image was made in. |
| `PLAN_TOO_SMALL_FOR_IMAGE` | Pick a plan whose disk is at least the image's `MinDiskGB`. |
| `IMAGE_NOT_AVAILABLE` | The image is still being made (or failed): wait until `Images.Get` shows `available`. |
| `USER_DATA_TOO_LARGE` / `USER_DATA_UNRECOGNISED` / `USER_DATA_INVALID` | Send at most 10 KiB of plain text starting with `#cloud-config` or `#!`; check the YAML parses. |

## One-click apps

`c.Apps.List` is a catalogue of apps Pantech installs, pinned and tested, on a new server's first
boot. Create the server with `AppSlug` and its `AppSettings`; the app's own image is used when
`ImageSlug` is left out:

```go
app, _ := c.Apps.Get(ctx, "wordpress")
order, err := c.Instances.Create(ctx, pantech.CreateInstanceRequest{
	Name:     "blog",
	PlanSlug: app.MinPlanSlug,
	SSHKeyID: "sshk_123",
	AppSlug:  pantech.Ptr(app.Slug),
	AppSettings: &pantech.AppSettings{
		AdminEmail: pantech.Ptr("you@example.com"), // required when app.AdminEmailRequired
	},
})
```

Apps come in two admin modes (`App.AdminMode`):

- `preseeded`: installed with an administrator and a generated password. Read it **once** with
  `Instances.RevealAppCredentials`; the API deletes it as it returns it (a second call is 410
  `APP_CREDENTIALS_ALREADY_SHOWN`, and an unread password is deleted after 7 days). Store it in a
  password manager and change it inside the app. The call is never retried and the returned value
  never prints the password. AI app keys cannot call it (`APP_CREDENTIALS_NOT_FOR_AI_APPS`).
- `first_visitor`: whoever opens the admin page first becomes its administrator. To make sure that
  is you, the page answers only `AdminAccessCIDR` (your own public address; when left out, the
  address the request comes from, so set it explicitly when calling from a server or CI) until you
  have made your account; then call `Instances.OpenAppAdmin` to open it to
  everyone. SSH stays limited to your address.

`Instances.GetApp` shows the app's URL, admin state and the firewall rules Pantech made for it.

### Apps in a VPC subnet

Outside a VPC, Pantech gives the server a firewall of its own that opens only the app's ports.
In a VPC subnet it cannot do that safely: the subnet's firewall rules are yours, and **a subnet
rule admits traffic to every server in the subnet, not only the app's**. So Pantech never
changes subnet rules by itself (`InstanceApp.FirewallManaged` is false). Until the rules are in
place the app is unreachable from the internet, even with `AppSettings.PublicIP`.

`Instances.GetApp` lists what the app needs in `RequiredSubnetRules`; each rule says whether
the subnet already admits it (`Present`) and suggests a free rule `Number`. `SubnetAccess` is
`configured_by_customer` once every rule is in place, `not_configured` otherwise.

Choose one of these, safest first:

1. Put the app in a subnet of its own, so subnet-wide rules reach only it.
2. Add narrower rules yourself with `c.FirewallRules.Create` (for example the web port only).
3. Let Pantech add exactly the missing rules, once you have reviewed them and accept that they
   also apply to the other servers in the subnet:

```go
app, err := c.Instances.GetApp(ctx, "vm_123")
for _, r := range app.RequiredSubnetRules {
	if !r.Present {
		fmt.Printf("will add: %s %d-%d from %s (%s)\n", r.Protocol, r.PortStart, r.PortEnd, r.Source, r.Purpose)
	}
}
// AcknowledgeSubnetWide must be true; false is refused with 422 SUBNET_WIDE_ACKNOWLEDGEMENT_REQUIRED.
app, err = c.Instances.AddAppSubnetRules(ctx, "vm_123", pantech.AddAppSubnetRulesRequest{AcknowledgeSubnetWide: true})
fmt.Println(*app.SubnetAccess, app.AddedSubnetRuleIDs) // configured_by_customer [fwr_...]
```

Calling it again adds nothing. Your own rules are never changed, and a deny rule of yours with a
lower number still takes precedence. The rules it added are removed when the server is deleted.

| Code | What to do |
|---|---|
| `SUBNET_WIDE_ACKNOWLEDGEMENT_REQUIRED` | Review `RequiredSubnetRules`, then send `AcknowledgeSubnetWide: true`. |
| `APP_NOT_IN_VPC` | Nothing: outside a VPC the server's own firewall already opens the app's ports. |
| `APP_SERVER_NOT_ACTIVE` | The server is being deleted or failed; there is nothing to open. |
| `FIREWALL_RULES_NOT_SUPPORTED` | The subnet does not take firewall rules. |
| `RULE_NUMBER_TAKEN` | Other rules took the suggested numbers at the same moment: call again. |

Deleting such a server with `AppSettings.PublicIP` takes two steps: `Instances.Delete` returns
the operation that releases the static IP (its `ResourceID` is the server), and the server itself
is deleted automatically about a minute later.

## Managed Valkey

Valkey is an in-memory key-value store, compatible with Redis clients, for caches, sessions and
queues. Create one with `Engine: pantech.DatabaseEngineValkey` and choose what happens when it is
full:

```go
order, err := c.Databases.Create(ctx, pantech.CreateDatabaseRequest{
	Name: "cache", Engine: pantech.DatabaseEngineValkey, Version: "8",
	PlanSlug: "db-small", ZoneID: "af-abj-1",
	// noeviction (the default) refuses writes when full: safest for queues and sessions.
	// allkeys-lru evicts the least recently used keys: right for a pure cache.
	EvictionPolicy: pantech.Ptr(pantech.EvictionPolicyAllKeysLRU),
})
```

`Database.ConnectionURI` is `rediss://<user>@<host>:6379/0` (TLS only), without the password:
add it after the user name in your application's secret configuration. Change the policy later
with `Databases.Update` (`EvictionPolicy`), applied within about 10 minutes with no restart. SQL
features (logical databases, extensions, replicas, standby, pooling, point-in-time recovery)
answer 422 `ENGINE_FEATURE_UNSUPPORTED` for Valkey.

## Pantech Tunnel

A tunnel gives a service on your own machine (a laptop, an office server, a device behind NAT) a
public HTTPS address, `<name>.pfargotunnel.com` or your own domain, without opening an inbound
port. The `pantech-tunnel` client on the machine connects out to Pantech's edges.

```go
tun, err := c.Tunnels.Create(ctx, pantech.CreateTunnelRequest{Name: pantech.Ptr("myapp")})
// Sign the client in with a one-time code (recommended): the long-lived secret is created on
// the machine itself and never passes through your scripts, logs or chat history.
cred, err := c.Tunnels.CreateCredential(ctx, pantech.CreateTunnelCredentialRequest{
	Name: "office-server", Enrollment: pantech.Ptr(true),
})
fmt.Println("On the machine, within 15 minutes:", cred.LoginCommand) // printing cred itself hides it
fmt.Println("Then:", tun.RunCommand) // pantech-tunnel http 3000 --name myapp
```

The code and the secret are shown only in that answer, and the call is never retried (a repeat is
409 `TUNNEL_CREDENTIAL_REPLAYED`): if the answer was lost, list the credentials and revoke the one
that was never received. A credential made without `Enrollment` returns a `ptc_…` `Secret` instead:
store it in your secret manager. Its `LoginCommand` never contains the secret; it reads it from
the `PANTECH_TUNNEL_CREDENTIAL` environment variable and passes it on standard input, so set that
variable from your secret store on the machine first. Revoke a credential with `Tunnels.RevokeCredential` when a machine is
retired; its clients are disconnected within 15 seconds.

To serve your own domain, add it, create the CNAME and TXT records it returns at your DNS host,
verify, and attach an issued certificate:

```go
d, err := c.Tunnels.AddDomain(ctx, tun.ID, pantech.AddTunnelDomainRequest{Hostname: "app.example.com"})
for _, r := range d.Records {
	fmt.Println(r.Type, r.Name, r.Value) // create these records
}
d, err = c.Tunnels.VerifyDomain(ctx, tun.ID, d.ID) // 409 TUNNEL_DOMAIN_NOT_VERIFIED until DNS has them,
// 409 TUNNEL_DOMAIN_TAKEN if the name is verified on another tunnel
d, err = c.Tunnels.UpdateDomain(ctx, tun.ID, d.ID, pantech.UpdateTunnelDomainRequest{CertificateID: pantech.Ptr("cert_123")})
```

`Tunnels.Summary` shows this period's usage, the free allowance and prices. Tunnels are available
to organizations they are enabled for (403 `TUNNELS_NOT_ENABLED` otherwise). Names that look like
impersonation or phishing are refused (`TUNNEL_NAME_BLOCKED`), and tunnels used for abuse are taken
down (`Tunnel.TakedownReason`).

## Load balancer security

`https` appliance load balancers can filter traffic before it reaches your servers. Settings are
sent whole with `LoadBalancers.SetSecurity`: anything left out is switched off.

```go
_, err := c.LoadBalancers.SetSecurity(ctx, "lb_123", pantech.LoadBalancerSecurity{
	// Start in detect mode: requests are matched and recorded, never refused.
	WAF: &pantech.LoadBalancerWAF{Mode: pantech.WAFModeDetect},
	// Slow down password guessing on the login page.
	RateLimits: []pantech.LoadBalancerRateLimit{{PathPrefix: pantech.Ptr("/login"), Requests: 10, WindowSeconds: 60}},
	IPDeny:     []string{"203.0.113.0/24"},
	// Behind Cloudflare: trust its ranges and read the visitor's address from its header.
	TrustedProxies: &pantech.LoadBalancerTrustedProxies{Preset: "cloudflare"},
})
```

Read what the WAF matched with `LoadBalancers.AllWAFEvents` (it needs the write scope, since
events hold visitors' addresses), add `Exclusions` for false positives on specific paths, then
switch `Mode` to `WAFModeBlock`. The WAF and country rules are a paid add-on billed per hour while
the WAF is on, and need a load balancer built for it (`Appliance.WAFCapable`; create it with
`Security.WAF` set). Rate limits, IP lists, trusted proxies and `CIDRPresets` are free.
`LoadBalancers.GetIPPreset(ctx, "cloudflare")` lists the ranges a preset admits, and
`SecurityGroupRule.SourcePreset` admits them on a security group. Validation failures are 422
`VALIDATION_FAILED` with the field and a code:

```go
if e, ok := pantech.AsError(err); ok && e.HasField("security.waf.mode", pantech.CodeInvalidWAFMode) {
	// use off, detect or block
}
```

## Pantech Pro: monitoring, alerts and the audit log

Monitoring and alerts and the audit log are part of Pantech Pro. On an organization without it,
their calls answer 402 `PRO_REQUIRED`; an owner turns Pro on from the console's billing page. While
a renewal is unpaid in its grace days they answer 402 `PRO_RENEWAL_REQUIRED` (alerting and recording
go on), with when Pro lapses and what the renewal needs:

```go
if e, ok := pantech.AsError(err); ok {
	switch e.Code {
	case pantech.CodeProRequired:
		// Part of Pantech Pro: an owner can turn it on in the console, under Billing.
	case pantech.CodeProRenewalRequired:
		// Renew by *e.GraceUntil. The amounts are nil when this key may not read Pro's billing.
		if e.AmountNeededMinor != nil {
			// *e.AmountNeededMinor more credit (in e.Currency) covers the month.
		} else {
			// Ask an owner to renew Pro from the console's billing page.
		}
	}
}
```

`AmountNeededMinor`, `TotalMinor` and `CreditBalanceMinor` are nil, and `Currency` empty, when the
caller may not read Pantech Pro's billing, even on `PRO_RENEWAL_REQUIRED`: check each pointer before
using it.

### Alerts

Alert rules tell you when something unusual happens: many servers created or deleted, a spend
spike, a sign-in from a new country, repeated failed sign-ins, an API key used from a new address,
a team change, SSH or RDP open to the internet, or high outbound traffic. They only tell; nothing
is blocked. There is one rule per type (`pantech.AlertType*`), each with its own parameters.

```go
rule, err := c.Alerts.CreateRule(ctx, pantech.CreateAlertRuleRequest{
	Type:       pantech.AlertTypeVMBurst,
	Parameters: map[string]int64{pantech.AlertParamCount: 10, pantech.AlertParamWindowMinutes: 15},
	Channels:   &pantech.AlertChannels{Email: true, Inbox: true, Webhook: true},
})
// 409 ALERT_RULE_EXISTS: there is already a vm_burst rule; change it instead.

_, err = c.Alerts.TestRule(ctx, rule.ID) // one test a minute per rule (429 ALERT_TEST_TOO_SOON)

for a, err := range c.Alerts.All(ctx, nil) {
	if err != nil {
		return err
	}
	fmt.Println(a.OccurredAt, a.Severity, a.Title, a.Summary, a.SuggestedAction)
}
_, err = c.Alerts.Acknowledge(ctx, "alt_123")
```

`UpdateRule` keeps what you leave out and merges `Parameters`, but `Channels` replaces the rule's
channels as a whole: send the rule's current channels with your change (`GetRule` reads it).
`CreateRule` is replayed on its Idempotency-Key, so it is retried safely; changing, deleting,
testing and acknowledging are not replayed by the API and are never retried after a lost answer.

### Audit log

The audit log lists members' sign-ins, their own security changes (password, two-factor, passkeys,
sessions) and every change made through the console and the API, for 13 months and only for the
time the organization had Pro. The key needs a policy that names `audit_logs:Read` (a key with no policy cannot read
it, even an owner's).

```go
for e, err := range c.AuditLog.All(ctx, &pantech.AuditLogParams{Kind: "action", Outcome: "refused"}) {
	if err != nil {
		return err
	}
	fmt.Println(e.OccurredAt, e.Summary, e.Outcome)
}

// The same filters as CSV, up to 5,000 rows per request.
params := &pantech.AuditLogParams{From: time.Now().AddDate(0, -1, 0)}
for first := true; ; first = false {
	out, err := c.AuditLog.Export(ctx, params)
	if err != nil {
		return err
	}
	rows := out.CSV // each request's CSV starts with the header row: keep only the first one
	if !first {
		if i := bytes.IndexByte(rows, '\n'); i >= 0 {
			rows = rows[i+1:]
		} else {
			rows = nil
		}
	}
	os.Stdout.Write(rows)
	if out.NextCursor == "" {
		break
	}
	params.Cursor = out.NextCursor
}
```

## Kubernetes cost insights

What a cluster's nodes cost, split between your workloads, capacity nobody used and what runs the
cluster itself, from a read-only cost add-on in the cluster. Amounts are in minor units, before
VAT, and nil while the nodes cannot be priced (`Priced` is false).

```go
costs, err := c.Kubernetes.GetCosts(ctx, "k8s_123", &pantech.KubernetesCostsParams{GroupBy: "workload"})
name := func(s *string, unknown string) string {
	if s == nil {
		return unknown // a namespace whose name is no longer known
	}
	return *s
}
for _, it := range costs.Items {
	if it.CostMinor != nil {
		fmt.Println(name(it.Namespace, "(unknown)"), name(it.Workload, "-"), *it.CostMinor)
	}
}
advice, err := c.Kubernetes.GetCostRecommendations(ctx, "k8s_123") // request changes, node pool verdicts
_, err = c.Kubernetes.SetCostInsights(ctx, "k8s_123", pantech.SetKubernetesCostInsightsRequest{Enabled: false})
```

Collection is on for every cluster until you turn it off; `GetCostInsights` says how it is going
(`Status.State`). Turning it off removes the add-on; figures already collected are kept for 90 days.

## Prices

`c.Catalog.GetRateCard` returns every public price (meters, plans, fixed amounts) in each currency,
before VAT. `c.Catalog.EstimatePrice` totals a planned set of resources (instances, storage, object
storage, databases, load balancers, public IPs, DNS zones, Kubernetes clusters and functions) and,
with `IncludeVAT`, the VAT and total; it creates nothing:

```go
est, err := c.Catalog.EstimatePrice(ctx, pantech.PricingEstimateRequest{
	Currency:  "NGN",
	Machines:  &[]pantech.PricingEstimateMachineRequest{{PlanSlug: "individual", Quantity: 2, RunningHours: 730}},
	Databases: &[]pantech.PricingDatabaseRequest{{PlanSlug: "db-small", Quantity: 1, RunningHours: 730}},
	IncludeVAT: pantech.Ptr(true),
})
if !est.PricingComplete {
	for _, l := range est.UnpricedLines {
		fmt.Println("not priced:", l.Line, l.Reason)
	}
}
```

`ListDiskOfferingsWithParams` and `QuoteDiskOffering` take an optional `Currency`; `ListDiskOfferings` lists
the offerings in the organization's currency.

## Idempotency

Every POST, PUT, PATCH and DELETE gets a random `Idempotency-Key` (a UUIDv4), and the same key is
sent on every retry of that call, so the API returns the original result instead of acting twice.
`Goals.Draft`, which makes nothing, and `Instances.RevealAppCredentials`, whose answer is never
replayed, are sent without one. The API does not require a key on DELETE, but the SDK still sends
one, so a retried delete is answered from the API's record instead of acting twice.
To make a change safe to repeat across runs or processes, choose the key yourself:

```go
order, err := c.Instances.Create(ctx, req, pantech.WithIdempotencyKey("deploy-42-web-1"))
```

Every typed method, and `Do`, takes these per-call options: `WithIdempotencyKey(k)`,
`WithRequestHeader(k, v)`, `WithIfMatch(version)` and `WithNoRetry()`.

## Retries

Network errors, `429`, `500`, `502`, `503` and `504` are retried up to 3 times with jittered
exponential backoff (0.5 s, 1 s, 2 s… up to 8 s), and a `Retry-After` is honoured (up to 60 s).
Routes the API does not replay are retried only on `429`, which the API refuses before acting:
creating or deleting an SSH key, opening an instance console, rotating an instance's Dynamic IP,
testing, deleting, rotating the secret of or redelivering a webhook, and non-replaying object
storage writes (creating or revoking an access key, emptying a bucket, copying or deleting objects,
and starting or completing a multipart upload), revealing a one-click app's password, creating a
tunnel credential, and changing, deleting, testing an alert rule or acknowledging an alert. A `429 ALERT_TEST_TOO_SOON` is returned at once with
its `RetryAfter`. `WithNoRetry()` sends a call once. Cancelling the
context stops a call and its retries at once.

## Development

```sh
go vet ./... && go test -race ./...
scripts/sync-spec.sh   # refresh testdata/public-api.yaml from the published spec
```

The SDK follows the published [OpenAPI spec](https://docs.pantechdynamics.com/openapi/public-api.yaml).
See [CONTRIBUTING.md](CONTRIBUTING.md) for the workflow and how releases are made. Report security
issues as described in [SECURITY.md](SECURITY.md).

## License

MIT. See [LICENSE](LICENSE).
