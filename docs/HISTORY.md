# Phase 3 history and reports

Phase 4 extends this foundation with queued/running jobs, cancellation, recovery
and unverified candidate promotion. See [the current workflow](DISCOVERY.md).
The synchronous terminal-job description below refers to the original Phase 3
commands; Phase 4 run commands use durable lifecycle records.

History is optional. Offline audit and file inventory commands still need no DB.
Use a native PostgreSQL instance or the PostgreSQL 17 Compose setup. Set
`NULLTRACE_DATABASE_URL` through your local secret mechanism: a `postgres://` URL
with an explicit user, password, numeric loopback host and database path, and
`sslmode=disable` for a local test instance or `sslmode=verify-full` with verified
TLS. Do not put the URL in command arguments, reports or source control. Ambient
`PG*` environment settings are rejected because service files can override URLs.
Remote database hosts and additional URL parameters are not supported in Phase 3.

```text
nulltrace history migrate
nulltrace history import --file lab.site.json
nulltrace history record --site <returned-site-UUID> --offline matching
nulltrace snapshot list --site <site-UUID> --limit 50 --offset 0
nulltrace snapshot baseline --site <site-UUID> --id <snapshot-UUID> --label approved-lab --approved
nulltrace snapshot compare --site <site-UUID> --from <snapshot-UUID> --to <snapshot-UUID>
nulltrace report export --site <site-UUID> --id <job-UUID> --format html --output reports/new.html
nulltrace report export --site <site-UUID> --id <job-UUID> --format json --output reports/new.json
nulltrace history delete --site <site-UUID> --id <job-UUID> --confirm
```

Create output directories yourself. Reports use exclusive creation: existing
files are never overwritten. Keep exports in the ignored `reports/` directory.
They contain management metadata and require appropriate local file permissions.
Unix creation mode is 0600; on Windows access follows the parent directory ACL.

For fixture history, import a separate synthetic inventory with keys `sw-a` and
`sw-b`, documentation addresses `192.0.2.1` and `192.0.2.2`, port 22, vendor
`cisco-ios` and scope `192.0.2.0/29`. Recording a fixture never connects to those
addresses. The matching and mismatch fixtures share a fixed observation time.
The CLI can compare their VLAN sets in the order you specify. That comparison
shows a difference between fixtures and cannot establish when a change
occurred. The dashboard requires distinct observation times, earlier first.
Other scenarios require matching inventory keys. Sites and device addresses are
immutable on reimport; additional devices can be imported. Changed identity or
authorization requires a separately named inventory/site.

For authorized live collection, append `--persist-site <site-UUID>` to the
existing `collect` command. Its inventory must match that database site. Password
input remains interactive, host key verification remains required, and the same
scope/command restrictions apply. No raw output, password or connection string
enters history. The storage boundary rejects sensitive markers in structured
content rather than exporting a potentially revealing field. A rejected save is
an error; it is never reported as successful persistence. Missing observations
have a zero observation timestamp, meaning no measurement occurred.

Baseline selection requires explicit approval and complete device observations.
It does not assert the baseline is a correct network design. There is one baseline
per device; selecting another replaces the label atomically. A job containing a
baseline cannot be deleted; select a newer baseline first. Explicit site-scoped
job deletion cascades through observations, findings and snapshots. No automatic
retention policy runs. Listings are bounded to 100 snapshots per page.

Snapshots cover trunk configuration. New snapshots use `trunks-v2` when
native VLANs are known and fall back to `trunks-v1` if any interface lacks
a native VLAN. VLAN sets and interfaces are sorted; observation
times and line references are excluded from fingerprints but retained as evidence.
Diffs report interface, mode, native VLAN and allowed VLAN changes only when device UUID,
schema, source kind and parser version match and both snapshots are complete.
Incomplete snapshots yield UNKNOWN, never inferred deletions. Detection times do
not prove the time or cause of a change. Live collection-only reports remain
UNKNOWN even when the collection job completed successfully.

The repository saves finalized synchronous jobs in a single transaction. A process
interrupted before commit leaves no partial history. Persistent queued/running
jobs and restart reconciliation belong to Phase 4's worker lifecycle, not this CLI.
Migration SQL is embedded, versioned and has a destructive down counterpart for
disposable development databases; the CLI exposes only migrate-up. Never apply
the down script to valuable history. Dirty migration state fails closed.

## Integration tests

Use an independently created database whose name ends in `_test`. Set
`NETDOCTOR_TEST_DATABASE_URL` (same URL restrictions) only for that database.
Tests migrate it and create randomly named synthetic sites, then remove only
their own sites. Do not point tests at a database containing valuable data.

```text
go test -count=1 ./...
go test -count=1 -v ./internal/storage -run TestPostgresIntegration
```

Without the test URL, the integration test explicitly skips; a unit-test pass
alone is not a database gate pass. CI has a separate PostgreSQL service job.

## Choosing a retention period

Record who owns the history, which incident reviews require it and the
shortest period that covers those reviews and applicable obligations.
Set a review date for saved jobs, exports and [backups](LAUNCHER.md#verified-history-backups).
At review, retain required baselines and any records under a hold.
Remove expired copies separately from the primary database. Keep a
verified recovery copy for the history you still need. NULLTRACE does
not schedule retention or delete old backups automatically.
