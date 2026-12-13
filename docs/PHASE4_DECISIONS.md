# Phase 4 decisions

Use standard-library numeric TCP connects for one approved management port per
target, with no raw sockets, subprocesses, shell dependency or elevation. Read
Linux interface prefixes using [net.Interfaces](https://pkg.go.dev/net#Interfaces)
behind build constraints, and expose a clear unsupported result elsewhere. Interface
metadata only suggests scope. This supplies a useful unprivileged Linux path while
leaving ICMP/ARP and platform-specific privilege decisions out of the core.

Approval binds a displayed target plan, port/profile and resource limits. The
application recomputes it on execution and additionally requires current explicit
authorization. No automatic neighbor expansion or DNS is permitted. TCP reachability
never determines vendor or offline status. Hybrid inventory adds unverified candidates;
an explicit profile assignment is necessary before collection.

Reuse the existing CDP parser and graph reconciliation. Owner-supplied topology
names map observed names to stable inventory IDs; empty, duplicate or competing
identities remain unresolved/conflicting. Do not infer mappings from prompts or IPs.
LLDP and SNMP are not implemented or claimed. Adding a second neighbor protocol
without validated command output/profile would introduce unsupported claims.

Use a small generic in-process worker pool with a bounded channel, fixed workers,
shared start-rate ticker, per-task deadlines and context cancellation. One batch is
admitted per pool and task keys are unique. Task failures do not fail fast; final
reports retain completed evidence. No retries or credential guessing are performed.

Extend the existing job table with lifecycle, request, cancellation, timing and
discovery result fields; no external queue is needed. A dedicated PostgreSQL session
holds a [site advisory lock](https://www.postgresql.org/docs/17/explicit-locking.html#ADVISORY-LOCKS)
for each Phase 4 run. This conservatively serializes batches per site across CLI
processes. The legacy standalone diagnostic command is not a scheduler; documented
parallel operation uses collect-site. API admission control remains Phase 6 work.

Cancel/recover/status queries are site-scoped. A cancellation watcher cancels active
transport contexts; its own short database query is joined on shutdown, preventing
pgx cancellation from discarding the lock connection before results are saved.
Failed lock/unlock connections are discarded instead of returning potentially
locked sessions to the pool. Collection finalization uses the same held connection
and one transaction, avoiding extra pool demand and partially committed job results.
Abandoned queued/running records are reconciled as interrupted only while owning
the site lock, never by indiscriminately resetting other active processes.

Inventory scope/address/port identity remains immutable on reimport. Explicit
unverified-to-Cisco promotion and topology-name corrections are permitted; saved
historical reports retain their original mappings. No new dependencies were added;
existing pinned Go/pgx/migration dependencies and licenses remain unchanged.
