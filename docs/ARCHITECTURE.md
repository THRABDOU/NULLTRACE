# NULLTRACE architecture

## Source map

| Location | Responsibility |
| --- | --- |
| cmd/nulltrace | CLI dispatch, interactive input and process lifetime |
| internal/app, internal/domain | Shared use cases, service contracts, data types and validation |
| internal/adapters/ciscoios, internal/topology, internal/audit | Parsing, neighbor reconciliation, rule evaluation and evidence |
| internal/transport, internal/discovery, internal/jobs | Verified SSH, bounded checks and worker coordination |
| internal/storage, internal/api | Embedded SQL migrations, persistence and local HTTP boundary |
| internal/config, internal/inventory | Non-secret settings, inventory validation and scope |
| internal/app/testdata | Embedded synthetic scenarios and command text |
| web | Build-tagged Go asset handler, npm manifests and browser tests |
| web/src | React views, typed API client, diagnostic explanations and renderer |
| scripts | Fixture verification, staging and source scanning |

Go tests sit alongside their packages. The dashboard uses the same convention
for TypeScript tests. The [dashboard guide](DASHBOARD.md) explains the UI.
The [rule catalog](RULE_CATALOG.md) describes required inputs and uncertainty.

## Runtime boundaries

The dashboard build tag enables web.Serve after the API origin and Host checks.
Only the embedded shell, production assets and license notices are public on
loopback. All operator data stays behind API authentication. React consumes
the shared server workflows through same-origin requests. UI state is scoped
to a selected site and catalog requests are aborted on site changes. The
optional synthetic demo is loaded only by explicit URL selection.

The serve command binds a loopback HTTP server, owns the database pool and
manages any interactive SSH credentials. Chi routes in internal/api enforce
authentication, origin checks, CSRF protection, JSON bounds and site selection.
The app.Repository interface combines catalog, history and job operations.
app.Operations owns the background contexts and joins workers on shutdown.
Saved audits share the CLI evaluator. Migration 4 links derived audit records
to the original job without duplicating snapshots. See [API.md](API.md).

Phase 5 adds a native VLAN check to the link registry. A separate typed interface
evaluator takes operator intent and timed measurements. The shared investigation
service combines these findings with the selected collection and optional stored
discovery evidence. PostgreSQL stores the assessment under its source job and
site. Current local host membership is summarized only for live-format cases.
See [incident investigations](INCIDENTS.md) for evidence limits and retention.

Phase 2 adds `internal/inventory` (validated local site files), `internal/transport`
(bounded verified SSH), and `app.CollectDevice` -> `ciscoios.Collect`. The adapter
uses a small `CommandSession` interface and invokes the same parsers as offline
auditing. Domain types remain independent of SSH. The CLI supplies an ephemeral
terminal-entered credential; no secret is stored in inventory. See `COLLECTION.md`.

The master plan defines a modular Go monolith. The implemented offline path is:

```text
cmd/nulltrace (arguments, text/JSON)
    -> internal/app (embedded scenario -> observations -> graph -> rules)
        -> internal/adapters/ciscoios (bounded, strict command parsers)
        -> internal/topology (reciprocal evidence reconciliation)
        -> internal/audit (compiled link registry, VLAN-001 and VLAN-002)
All of these use internal/domain types.
```

`internal/domain` holds devices, interfaces, observations, evidence references,
neighbors, links, exceptions, findings and snapshots. It imports only standard-library
packages; it knows nothing about Cisco, HTTP, storage or transport. Topology
and audit operate exclusively on normalized domain values. External implementations
must remain behind small interfaces when future milestones actually need them.

`internal/app.RunOffline` selects only a named embedded fixture, invokes real
parsers and then the shared `AuditOffline` use case. The CLI contains no networking
or evaluation logic. Any future API must reuse application services. The compiled
registry uses fixed evaluators. Policies cannot execute arbitrary commands or code.

`internal/config` retains the Phase 0 loader and validator. Only `config check`
reads local settings. `version` and offline auditing are independent of user files.
The binary embeds the scenario catalog and raw **synthetic** command inputs under
`internal/app/testdata`. Runtime does not read test expectations. Phase 2 pins
`x/crypto`, `x/term` and transitive `x/sys` in `go.mod`/`go.sum`.

Evidence records command, fixture identity, synthetic timestamp, completeness and
parser version. Normalized interface/neighbor values and findings reference source
observation IDs and one-based line numbers. Unsupported/truncated command data
does not produce a plausible partial set. Unknown values remain nil/null. Only
explicit `none` yields a known empty allowed set.

The graph stores supplied nodes and observed candidate links only. Confirmation
requires reciprocal, unambiguous endpoint evidence. Unknown neighbors are unresolved
endpoints, not newly authorized nodes. Competing claims and self-links cannot pass.
An empty graph does not mean a successful audit. The report retains known warnings
alongside a separate coverage flag when other evidence is missing.

Only serve starts an HTTP listener. Explicit authorized collection opens a
bounded outbound SSH connection. Host keys, scope, command allowlists,
cancellation and response limits are enforced before evidence is returned.

Phase 3 adds `internal/storage`, implementing the application `History` interface
with pgx through database/sql. Embedded golang-migrate SQL owns schema changes.
Parameterized, site-scoped queries and composite foreign keys preserve isolation;
one transaction saves the job, collections, normalized observations, findings and
snapshots. JSON report payloads preserve the existing graph and provenance alongside
relational UUID identity. Storage errors never include database credentials or SQL.
Finalized collections remain atomic. Phase 4 adds persistent queued/running job
metadata and an in-process worker pool, described below.

`internal/domain/snapshot.go` owns canonical trunk snapshots and semantic comparison
without importing storage or transport. `internal/app/history.go` owns the repository
contract, validation and safe JSON/HTML export. CLI handlers use these shared
boundaries. Explicit job deletion cascades dependent history, with baseline protection.

Phase 4 adds `internal/discovery` for bounded approved TCP checks and Linux-only
interface suggestions, `internal/jobs` for the generic bounded worker pool, and
`app.CollectionService` for multi-device collection and topology. The domain still
does not import transport or storage. Discovery never assigns a supported vendor;
inventory candidates remain unverified until explicitly reviewed. Owner-supplied
topology names resolve CDP identities; unresolved neighbors cannot authorize work.

`app.Executions`/`ExecutionLease` define lifecycle persistence and cancellation.
The PostgreSQL implementation holds one session advisory lock per site execution,
records requested scope/targets, and reconciles abandoned jobs only while owning
that lock. It commits collection completion on the held connection. CLI commands
call shared discovery/collection services and supply terminal credentials; no
credential is stored in requests. No daemon, external queue or automatic retry is used.
