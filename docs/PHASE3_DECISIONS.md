# Phase 3 decisions

Use pgx v5.13.0 through database/sql for a bounded pool and golang-migrate v4.20.1
with its pgx/v5 and iofs drivers. Both are MIT licensed, reviewed in downloaded
LICENSE files and official documentation:
[pgx](https://pkg.go.dev/github.com/jackc/pgx/v5),
[migrate iofs](https://pkg.go.dev/github.com/golang-migrate/migrate/v4/source/iofs).
Their Go requirements (1.25.0 and 1.25.11) fit the pinned Go 1.27.5 toolchain.
Go module checksums remain enabled. Runtime transitive versions are pinned in
go.mod/go.sum; larger downloads during tidy belong to dependencies' test graphs,
not a Docker dependency in the NetDoctor executable.

Migrations run explicitly, not implicitly on ordinary reads or offline commands.
Use numeric loopback DB endpoints only in this phase. A validated explicit URL is
required; ambient PG settings are rejected to prevent pgx service overrides.
Errors crossing the repository boundary are safe and static. Pool/connect/query/
statement/lock limits bound resource use. Remote DB policies are deferred.

Keep file inventory available without a DB. Import validates authorization scope
again and gives relational UUIDs to site and device identities. Retain inventory
keys as per-site aliases so existing normalized evidence remains interpretable.
Scope/address/vendor changes cannot silently rebind an established device history.
Use separate synthetic sites for fixture history. Fixture/live sources cannot be
compared as equivalent evidence.

Store normalized typed payloads only. Reports duplicate the typed graph and evidence
inside the job JSON for faithful export; foreign-keyed relational rows own lifecycle
and isolation. Reject suspicious sensitive markers before persistence/export.
Do not accept arbitrary JSON report imports. HTML uses html/template autoescaping;
exports never overwrite files. Report filenames/contents are local sensitive data.

Baseline approval means explicit owner selection of a complete device snapshot,
not a claim that the observed configuration is correct. Partial/missing snapshots
remain stored, but cannot become baselines or imply deletion in a comparison.
Fingerprint only supported canonical trunk configuration, retaining source times
and line references separately. The schema identifier and parser version constrain
comparability; dynamic CDP neighbors are evidence, not configuration changes.

Save synchronous terminal jobs atomically. Failed live connection attempts have
missing evidence and failed job status. Collection success is independent from an
audit PASS; collection-only reports remain UNKNOWN. A crash before persistence
commit leaves no job. Durable worker lifecycle/reconciliation is Phase 4 work.

Retention is explicit site-scoped deletion by job UUID. Protect baseline jobs;
there is no scheduled purge. Down migrations are supplied for disposable databases
but not exposed as a user-facing command. API, discovery and worker pools remain
outside this phase.
