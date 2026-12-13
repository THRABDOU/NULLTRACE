# Phase 4 discovery and collection jobs

These features are experimental. No physical Cisco model/firmware or authorized
Linux LAN has been validated. Controlled tests use synthetic data and loopback.
Discovery does not prove device identity, vendor compatibility or full inventory.

## Preview, authorize, execute

Create a site file with your explicitly approved numeric IP/CIDR scope. Scope
membership alone is not permission to execute: obtain network owner approval for
the targets, management port/profile and current time window. The following are
command templates, not authorization to scan their placeholder targets.

```text
nulltrace discover suggest
nulltrace discover preview --file lab.site.json --scope <approved-IP-or-CIDR> --port 22
nulltrace history migrate
nulltrace history import --file lab.site.json
nulltrace discover run --file lab.site.json --scope <same-scope> --port 22 --site <returned-site-UUID> --approval <preview-approval> --authorized --inventory-out candidates.site.json
```

`suggest` reads Linux interface prefixes without probes or privileges. Suggestions
have `authorized: false`; large prefixes must be narrowed to the bounded approved
scope. Down, loopback and link-local interfaces/addresses are omitted. It returns
an explicit unsupported error on Windows. Explicit-scope TCP discovery works on
Windows and Linux without raw sockets, shell commands, ICMP privileges or routing
changes. ICMP, ARP tables and route-derived suggestions are not implemented.

Preview prints the exact targets, port, rate, worker limits and approval fingerprint.
Run recomputes that fingerprint from the current inventory and request; changes
require a new preview. Approval is not a credential and never authorizes future
network access by itself. `--authorized` confirms current owner approval. No DNS
resolution, redirects, neighbor expansion or address-range expansion occurs.

Only one specified TCP port is attempted per address, once, with a two-second
deadline. The default is 22; select another port only when explicitly approved as
a management endpoint. No login, banner identification, port-range scan or SNMP
request occurs. A successful connection is `reachable`; failure is
`unreachable_by_probe`, which does not mean offline. Canceled/unattempted targets
remain `unverified`. Every result records probe time and vantage limitations.

Scopes allow at most 64 entries and 4096 addresses (overlaps counted conservatively).
Targets are deduplicated; IPv4 network/broadcast endpoints are omitted for prefixes
wider than /31. Explicit single hosts and /31 point-to-point prefixes remain valid.
Mapped/zoned addresses, multicast, unspecified addresses and hostnames are rejected.
Both requested scope and each actual endpoint are checked against site authorization.

`--workers`, `--queue` and `--rate` are preview/run parameters. Defaults are 4
workers, 16 queued tasks and 4 starts/second; hard caps are 8, 32 and 20. Use the
same values for preview and run. Jobs have a ten-minute overall deadline. No retry
loop exists. Some of the largest scopes will remain partial/canceled at low rates.

## Hybrid inventory and explicit identity

An optional `--inventory-out` writes a new inventory file, never overwriting one.
Existing identities are retained. Reachable new addresses receive deterministic
candidate IDs and vendor `unverified`; reachability cannot assign a Cisco profile.
Inventory is capped at 256 devices. If merging would exceed that cap, persistence
of the discovery result still succeeds but the inventory write fails explicitly.

After independently checking a candidate, explicitly assign its supported profile:

```text
nulltrace device set --file candidates.site.json --out reviewed.site.json --device <candidate-id> --vendor cisco-ios --topology-name <verified-CDP-name>
nulltrace history import --file reviewed.site.json
```

Assigning a topology name alone does not approve a vendor. Existing addresses and
ports cannot silently rebind persisted identities; create a separately reviewed
site/inventory for address changes. An unverified candidate can be promoted to
cisco-ios on reimport. Other vendor changes are rejected. SNMP is intentionally
absent until a read-only profile and approved credentials are validated.

Topology names are explicit owner-supplied mappings to observed CDP device IDs.
They are not learned from DNS, TCP reachability or an SSH prompt. Missing mappings
remain unresolved. Duplicate/competing claims cannot become confirmed links.
CDP is the only implemented neighbor source; LLDP is not yet collected or parsed.

## Bounded site collection

```text
nulltrace collect-site preview --file reviewed.site.json --devices <id-a,id-b>
nulltrace collect-site run --file reviewed.site.json --devices <id-a,id-b> --site <site-UUID> --approval <preview-approval> --authorized --user <approved-user> --known-hosts <verified-file>
```

The selected IDs must be explicitly listed and use the supported profile. A single
interactive password is held only for the batch, then cleared; use separate batches
where devices require different credentials. No password arguments or environment
credential fallback are accepted. Each SSH task has a 30-second deadline and uses
the existing verified-host-key transport and two fixed read-only show commands.
Failures do not abort other devices. Cancellation preserves earlier normalized
results and records missing evidence for unattempted devices.

The result includes observed CDP topology with confirmed, one-sided, conflicting
and unknown endpoint statuses and evidence references back to timestamped device
observations. It does not automatically connect to neighbors or run additional
audit rules. Collection completion is separate from the audit assessment; this
collection-only report stays UNKNOWN. JSON/HTML history export works for these
collection job IDs through the Phase 3 report commands.

The earlier `collect` command remains a synchronous single-device diagnostic path;
use `collect-site` for persisted scheduling/cancellation and do not run the legacy
path concurrently against the same devices. No API or background daemon is added.

## Job lifecycle, cancellation and recovery

Phase 4 run commands require the local database and a matching imported site.
Configure its URL as described in [history setup](HISTORY.md); migrate first.
The CLI prints a job UUID before executing work. Another process can inspect or
request cancellation using the same site and job IDs:

```text
nulltrace jobs show --site <site-UUID> --id <job-UUID>
nulltrace jobs cancel --site <site-UUID> --id <job-UUID>
nulltrace jobs recover --site <site-UUID>
```

Ctrl+C cancels the active batch too. Persisted cancellation is checked every 250ms;
database checks have a two-second deadline. Normal watcher shutdown joins its
bounded query so finalization retains the database session lock. Credentials and
raw output never enter job requests, state or errors.

Transitions are queued -> running -> completed / partial / failed / canceled.
A dedicated PostgreSQL session lock serializes Phase 4 runs for a site, including
across CLI processes. Duplicate target keys are rejected by the worker pool.
An unfinished job after process loss is marked interrupted when the next site job
starts or `jobs recover` runs. Recovery refuses an active locked site. No interrupted
job is resumed or relabeled completed automatically. Active jobs cannot be deleted.

Collection terminal status, observations, findings and snapshots commit together
using the locked connection. Interrupted jobs may have no final collection report;
inspect them with `jobs show`. Discovery jobs retain typed probe results in job
state; use `jobs show` to read them rather than the collection report exporter.
Completed jobs cannot be canceled. Non-complete run results exit 1; invalid or
unapproved arguments exit 2. Site/job IDs are required for every state operation.

## Validation boundary

Windows unit/integration tests and controlled loopback checks are recorded in
[PROGRESS.md](PROGRESS.md). Linux-only interface parsing has synthetic tests for
Linux CI; cross-compiling those tests does not execute them. Before claiming LAN
support, an owner must run the preview/authorization workflow on native Linux in
an isolated approved network and record target scope, profile, limits, observation
outcomes, cancel behavior and incomplete topology. A reachable endpoint alone is
not Cisco support evidence. No actual LAN scope is authorized by this guide.
