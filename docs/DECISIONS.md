# Engineering decisions

## Launch the sample dashboard without a database

Dashboard builds with no arguments and the explicit `demo` command serve
the existing embedded UI on an available IPv4 loopback port. This separate
handler has no operator API, database configuration or controller.
LAN sharing starts off. It opens the browser through the same OS helper as the desktop
launcher. There is no launch credential.

The standalone page replaces Connect with Exit demo. Its control
requests require the expected host, same origin and per-run identifier
so an old tab cannot close a newer demo on a reused port. Each active
page checks in every 30 seconds. After three minutes with no check-in,
including an abandoned launch, the server stops. The Vite demo and
database-backed dashboard keep their existing connection controls.

## Stage separate archives for each platform

The build host uses tar with an explicit file list. Each archive has one
executable, its own checksums, synthetic examples and notices. A separate
manifest covers the archives themselves. Packaging verifies extraction
for both targets and runs only the native executable with an isolated
search path. Native clean-machine tests remain a separate release check.

## Reuse Team View for the standalone demo

The local demo accepts only Team View commands alongside ping and exit.
It rejects recorded audit previews and stops its viewer manager on exit.
Use the same projection, guest approval, lease and HTTPS checks as connected
mode. The wizard reads local interface addresses without probing the LAN.
Only an explicit request creates a key. Only the public certificate request
goes to the browser. A trusted issuer and viewer trust remain required.
The browser-only development server has no access to this handler.

## Isolate Team View from operator access

The local API owns an optional, private IPv4 HTTPS service. The viewer
receives a static page and a single stream. It cannot reach operator
routes through that listener. Only the redacted snapshot is serialized
for viewers. The server validates its fixed vocabulary, index bounds,
size and investigation scope. Changes require explicit publication so
that browsing a different report cannot expose it automatically.

Use a one-use invitation in a URL fragment. Bind operator approval to
the waiting stream and require a new invitation after a disconnect.
A 90-second operator lease bounds unattended sharing within the fixed
30-minute lifetime. Pin qrcode.react 4.2.0 for local QR rendering.
Include its ISC notice and the bundled Project Nayuki MIT notice.

## Project Team View from a restricted set of fields

Create a fresh snapshot of the selected audit or project when the
operator opens Team View. Convert endpoint IDs into local ordinal numbers
and map supported rule IDs to fixed labels. Ignore free text and unmapped
GNS3 findings. Render the preview and HTML from the same restricted
object. The operator's full report stays outside the exported element.
This client-side projection is for local review. The viewer service
independently validates snapshots and enforces authorization.

## Keep performance tests repeatable and opt-in

Run history growth checks on disposable loopback databases. Use fresh
processes for Linux high-water memory measurements and synthetic local
responses for desktop interactions. Assert outcomes and counts while
reporting host-dependent timings separately. Cache layout by node list
and wiring comparisons by lab, mapping and audit so inspector selection
can reuse both calculations.

## Index device evidence once per audit

The offline CPU profile showed repeated full inventory scans while
resolving endpoints. Build a per-evaluation index shared by both VLAN
rules. Preserve duplicate IDs in input order and apply the existing
evidence checks to every candidate. Discard the index after each call.
This trades a small allocation increase for faster large audits. Keep
the public rule functions usable independently. See [measurements](PERFORMANCE.md).

## Bundle only wiring from public projects

Use reviewed, MIT-licensed project extracts with source revisions and
license text in THIRD_PARTY_NOTICES.md. Run them through the file parser.
Keep synthetic audits distinct from third-party examples. Offline use
requires no GitHub connection or appliance downloads.

## Separate GNS3 wiring from diagnostic evidence

Project JSON stays in the browser. A fixed server-side adapter reads
only project lists, nodes and links. The dashboard cannot supply a
controller address or credentials. Reuse existing saved reports and
require reciprocal device and port matches before displaying findings.
Keep five previous wiring views in memory and export static reviews on
request. No new database schema or collection permissions are needed.

## Score one observation per case, link and rule

Use an offline Node.js tool with two separate inputs for expected labels
and observations. Accept only aliases and explicit rule outcomes. Count
missing observations and unexpected results, reject duplicate keys and
show unresolved faults alongside conditional recall. Keep the synthetic
regression baseline separate from independently reviewed field evidence.
No dependency, database schema or collection changes are needed.

## Verify each new logical backup in isolation

Run the managed cluster under the existing launcher lock with the dashboard
stopped. Use the migration role for database objects and a randomly named
temporary database closed to public connections. Stream ordered JSON rows
into per-table digests to detect changes without logging records. Publish
the archive only after comparison and scratch database removal. This
checks the newly created archive on the source host. Recovery on a clean
host remains a separate exercise. Preserve previous backups and require an
explicit retention decision.

## Separate database and launcher upgrade checks

Test historical application schemas in a fresh PostgreSQL single-user
cluster. Run each migration against saved fixtures and check both SQL
diagnostics and persisted records. Exercise the native launcher separately
with the first published launcher commit as a fixed baseline. This keeps
the upgrade test reproducible even when both revisions ship the same SQL.

## Private desktop installation

Share lifecycle logic between shell and PowerShell using Node built-ins.
Keep the production Go binary independent of the launcher. The supervisor
holds a per-directory OS lock, uses an inherited stdin pipe to signal
dashboard shutdown and delegates PostgreSQL lifecycle to pg_ctl. After
interruption, authenticate and verify the server data directory before
requesting a database stop. A process number alone cannot establish ownership.

Build outside the database directory and stage initial database creation
before promoting a stopped cluster. Keep separate administration, migration
and application roles. Disable migration login after use. Keep credentials
in private per-user storage and preserve the full store on uninstall.
Major database upgrades require separate operator-managed migration.

## Reconnect in the same tab

Disconnect revokes the active browser bearer and replaces it with a
single-use credential for reconnecting. Only a new session can access
site data. Sign out revokes the reconnect credential. The synthetic demo
remains independent. A manually supplied token stays in memory until
sign-out or reload and is never written to session storage.

## Desktop sign-in

Use a random, one-use launch code with a one-minute lifetime. Give the OS
opener a private file path only. The browser clears the fragment and exchanges
the code for a separate per-process bearer session. Tab session storage
allows reloads. Manual API credentials remain memory-only in the UI.
A mutex serializes redemption and revocation. The dashboard shell accepts
a top-level navigation from the local file. The API retains loopback, Host,
Origin and CSRF checks. Keep explicit tokens for unattended API clients.
The synthetic demo remains independent. This supersedes mandatory operator
token entry for desktop launches.

## Diagnostic counters

Use self-hosted Oxanium Latin 600 only for overview and comparison totals.
At 44 CSS pixels in Brave, all ten digits measured 25.4375 pixels with
tabular figures enabled. Orbitron 600 ranged from 17.22 to 36.70 pixels in
the same layout. Only Oxanium ships. Keep the true reading as DOM text
throughout the short segment effect. Missing values and reduced motion
remain static. Preserve the OFL in the dashboard and packaged notices.

## Public source preparation

Keep the existing modular monolith and frontend boundaries. Keep the original
plan filename, migration paths and legacy interoperability identifiers.
Use Apache-2.0 for original work per owner direction. Preserve third-party
terms separately. Package the official license with its digest checked,
NOTICE, source credits and the generated runtime notices. Include the
renderer reference and build helper credits in the served notices as well.
The approved public identity is NULLTRACE, Network Diagnostic Engine,
with the tagline “Trace the unseen.” The owner confirmed the 2026 copyright
holder as T.Abdellah. Preserve the official Apache text and place the
attribution in NOTICE. Name clearance and publication remain owner decisions.

## NULLTRACE compatibility

Use NULLTRACE for product identity and nulltrace for the Go module, commands,
packages and filenames. Retain the original build plan and historical records.
Keep existing database identifiers, development secrets configuration,
integration test URL variable and v1 CSRF header stable for existing clients.
Prefer NULLTRACE_DATABASE_URL and NULLTRACE_API_TOKEN. An explicitly empty
variable takes precedence over an old value. Only a missing implicit default
config file permits reading the legacy path. No user files are migrated.

## Dashboard rendering

Keep diagnostics in HTML and accessible SVG. Use electric blue for controls
and illustration and preserve explicit text labels on diagnostic states.
The offline ASCII renderer projects procedural surfaces into a bounded depth
buffer. It caches glyphs on a second canvas and repaints changed cells only.
Canvas 2D keeps the display independent of GPU support and external scripts.
The renderer takes no observations or device identifiers as inputs.
Pause and form choices live in page memory. Suspend the animation loop
when hidden or outside the viewport. The portable report retains its print
styles and includes no animation.

## Offline training sources

Generate training.json from the native CLI and named, reviewed synthetic
fixtures only. After rebuilding bin/netdoctor or bin/netdoctor.exe, run
`node scripts/labs.mjs` to regenerate and `node scripts/labs.mjs --check`
to verify. Keep the data in the dynamically imported demo module. Look up
training output by observation ID and time inside the selected demo site.
Missing captures stay missing. No live transcript retention was introduced.

## Evidence in handoff reports

Keep ICMP measurements, management TCP attempts and captured configuration
as separate evidence. Dashboard operators can attach bounded, manually
recorded counts or select a same-site discovery job. Never run a new probe,
overwrite immutable findings or infer a common path from timing alone.
Use React-rendered, escaped report content for offline dashboard downloads.
Remove controls, prohibit script and network loads, and include provenance.
The CLI and API generate the saved audit independently through an embedded
Go html/template. No schema changes or new dependencies.

Group snapshots by device ID. Use the server diff for stored data. Show
additional peer context only for a unique confirmed link with matching
local identity, time, source, parser, observation and port configuration.
Keep incomplete or incompatible comparisons inconclusive.

## Dashboard guidance

Keep guidance inside the current tab so operators can inspect the actual
controls while reading each step. Restrict the worked exercise to Arcade
Lab in explicit demo mode. Interpret VLAN-001 and VLAN-002 using the saved
endpoint order, reported differences and normalized interface values.
Preserve the original verdict and recommendation. Group repeated line
references by observation and expose the command, time and parser without
inventing raw output. No API, rule engine or storage changes.

## Phase 8 private staging

Build experimental Windows and Linux amd64 binaries with the dashboard
embedded and cgo disabled. Keep the runtime independent of Node, Zig and a
system C compiler. Use Node built-ins only in the packaging and source scan
helpers. Invoke programs with fixed argument arrays. Stage each run in a
new ignored directory so a failed build cannot replace a reviewed package.
Do not infer publication approval from a version string. Require separate
owner decisions for licensing, real targets and public distribution.

Use an explicit output list with synthetic reports, runtime notices and a
warning. Verify the native binary against expected outcomes and reviewed
examples. SHA-256 manifests allow comparison across rebuilds but provide no
signer identity. A release requires rebuilding from reviewed tagged source.

## Phase 7 dashboard

Keep one local executable with optional go:embed assets. Untagged CLI builds
still work with no frontend tools. Use the same exact origin as the API,
memory-only bearer authorization, CSRF headers on writes, no CDN, no live
fallback to fixtures and no server-side filesystem path from the browser.
Restrict dashboard actions to local inventory and stored evidence workflows.
Device authorization and credentials remain in existing operator workflows.

Use pinned React, TypeScript, Vite and CSS modules. Small observed graphs use
SVG and keyboard-selectable nodes. A list preserves full endpoints when
labels or unresolved links prevent a readable graph. The animated canvas
uses a separate bounded ASCII grid independent of observations. Vitest
checks client logic and Playwright Core exercises rendered components in
local Chromium including dialog focus, reduced motion and mobile layout.
This avoids adding a simulated browser environment. Bundled dependencies
include React and Scheduler (MIT), Lucide (ISC plus included notices) and
Space Grotesk and IBM Plex Mono (OFL 1.1). Package versions are locked in
web/package-lock.json. The build copies upstream runtime license texts.

## Phase 6 local API

Use [Chi v5.5.0](https://pkg.go.dev/github.com/go-chi/chi/v5@v5.5.0)
with standard net/http handlers. Its MIT license and Go 1.24 minimum were
checked against the pinned Go 1.27.5 toolchain. No external auth service is
needed for the single local operator.

Use a per-process bearer secret supplied through the environment. Require
exact Host, same-origin browser requests, a custom CSRF header for writes,
bounded JSON and generic errors. Never log credentials or request bodies.
The token grants access to the whole local database. Multi-user permissions
and remote deployment are outside the scope of this design.

Require server-side approval of the exact preview and site for one live job
per process. Acquire SSH credentials only in the terminal. This limits what a
client can initiate even if the client has the API token. The owner controls
the approved time window by running the process for that session.

Keep asynchronous operations separate from HTTP request lifetimes. Use two
admission slots and existing site locks. Retain audit reports under their
source job and delete them with it. An audit does not generate a new measurement.
Discovery output remains available in job state. Job routes require the site
query parameter and topology and finding routes require an explicit job.

## Phase 2: manual inventory and bounded SSH

The owner explicitly authorized completing implementation and controlled tests;
lab availability blocks only physical-device validation. Use new-file local JSON
inventory until PostgreSQL Phase 3. Revalidate numeric scope at every selection and
transport boundary. Never resolve hostnames or infer authorization from neighbors.

Use official Go SSH/knownhosts and terminal packages: `golang.org/x/crypto v0.61.0`,
`golang.org/x/term v0.49.0`, transitive `golang.org/x/sys v0.51.0`. All use BSD-style
licenses; local module manifests require Go 1.26, compatible with pinned 1.27.5.
Resolved versions were checked through Go module metadata, verified by Go's checksum
database, and pinned with `go.sum`. Reviewed official documentation:
[SSH](https://pkg.go.dev/golang.org/x/crypto/ssh),
[knownhosts](https://pkg.go.dev/golang.org/x/crypto/ssh/knownhosts),
[terminal input](https://pkg.go.dev/golang.org/x/term).

Keep password authentication session-scoped and interactive, never in arguments or
files. Use only modern supported algorithms. Require preverified known_hosts with
no bypass or automatic enrollment. Use one bounded shell, fixed show commands,
limited pager responses and a total deadline. Reject unfamiliar terminal behavior
instead of guessing. Raw replies do not cross the adapter boundary. Output is
normalized or explicitly partial/unknown; no hardware support is implied.

## 2026-12-11: Phase 1 authorization and offline boundary

The owner said "continue" after the Phase 0 report. Proceed with Phase 1 only;
carry forward the explicitly reported native Linux/hosted CI/race/Compose gaps.
This authorization does not imply that those checks ran or that Phase 2 is approved.

Add only the domain, Cisco parser, graph, compiled rule registry and application
packages needed for the offline audit path. Keep Go 1.27.5 and the standard library;
no dependency upgrade or additional runtime package is necessary.

Embed a small, explicitly synthetic scenario catalog and command files under
`internal/app/testdata`. This makes the demo self-contained on Windows/Linux and
avoids introducing file import, path traversal, arbitrary commands or live target
selection before their milestones. Tests store expected outcomes separately; CLI
results are computed through actual parsing and evaluation. Fixed timestamps are
fixture metadata and remain visibly labeled as such.

Use a narrow, versioned header-first `show interfaces trunk` / CDP-summary grammar,
documented in `SUPPORTED_DEVICES.md`. Require complete tables/footer, strict row
identity and bounded input. Unsupported output becomes unknown rather than a
best-effort guess. No claim of model/firmware support follows from the documented
Cisco command concepts or synthetic examples. LF/CRLF are tested in memory.

Normalize VLAN sets and a documented subset of interface aliases. Allowed, active
and forwarding VLAN tables have different meanings: validate their syntax, compare
only the allowed table. No running-config defaults, incremental add/remove commands,
subinterface names or port-channel member mapping are inferred.

Confirm only reciprocal unique endpoint observations. Preserve unresolved, one-sided
and conflicting candidates and their provenance. Device names resolve only through
the supplied fixture inventory, without DNS or heuristic merging. A third competing
claim invalidates an otherwise reciprocal link. Missing neighbors yield no edges.

VLAN-001 has stable ID/version/link identity and explicit PASS/FAIL/UNKNOWN/EXCEPTED
outcomes. Intentional exceptions must match exact directional differences on an
exact link and include a reason; they cannot waive prerequisites. Unknown differences
are null, not empty sets. Report completeness is separate from known findings and
does not assert full network visibility. A successful CLI evaluation exits 0 even
when the finding is FAIL or UNKNOWN; JSON consumers must inspect outcome/coverage.
This separates audit findings from invocation/I/O failures without hiding uncertainty.

## 2026-12-11: Phase 0 scope and boundaries

Follow `NETDOCTOR_BUILD_PLAN.md` as the master contract. Establish the executable,
configuration, documentation and CI only. No domain model, parser, auditing,
discovery, SSH/SNMP, storage, HTTP or frontend packages are needed yet. Add shared
application services when Phase 1 has a real use case. No device support is claimed.

## Go, module identity and dependency policy

Pin `go 1.27.5` in `go.mod` and have CI install that exact version. The official
[download metadata](https://go.dev/dl/?mode=json) and
[release history](https://go.dev/doc/devel/release) reported it as supported stable
at inspection. Local validation uses the verified Windows AMD64 archive. Normal
builds require no CGO, third-party Go modules or `go.sum`; no empty lockfile is added.
CI sets `GOTOOLCHAIN=local` to prevent an unnoticed toolchain substitution.

Use local module name `netdoctor` because no owner/remote namespace was supplied.
Do not invent a GitHub owner. Rename the module/import prefix when the actual
hosting path is chosen, before external Go consumers rely on it.

Go uses a [BSD-style license](https://go.dev/LICENSE). GitHub's
[checkout](https://github.com/actions/checkout) and
[setup-go](https://github.com/actions/setup-go) actions are MIT-licensed. Their
resolved versions are v7.0.1 and v7.1.0, pinned to commit SHAs in CI. The runner
images remain GitHub-hosted `ubuntu-latest`/`windows-latest`; changes to those images
can expose compatibility regressions. No broader dependency/license compatibility
claim is made until the owner chooses the project's license.

## Configuration contract

Use standard-library JSON for a small non-secret configuration surface. This
avoids YAML/TOML dependencies. `config check [path]` makes the loader directly
reviewable without implementing a server. Omitted fields use defaults; a missing
default file is optional, but explicit paths and malformed default files fail.
Use `os.UserConfigDir` and `filepath.Join`; do not create local files on a read.

Reject duplicate/unknown/case-mismatched fields, null values, trailing content and
inputs above 64 KiB. Fail with safe structural messages rather than echoing paths
or raw JSON. The reserved listen address must be a numeric loopback address with
a nonzero port; DNS resolution and remote bindings are not available. Future API
authentication/origin/session controls remain Phase 6 work. Log level is validated
but logging and listeners are not activated by this skeleton.

## Optional PostgreSQL tooling

Provide a separate Compose development service, unused by the application.
Choose supported PostgreSQL 17.12/bookworm, pinned by resolved multi-platform
manifest digest, to retain a well-documented pre-18 volume layout. The official
[version table](https://www.postgresql.org/support/versioning/) and
[image documentation](https://hub.docker.com/_/postgres) were reviewed.
PostgreSQL uses the [PostgreSQL License](https://www.postgresql.org/about/licence/);
the container also carries operating-system packages requiring release-time review.

Use loopback port binding and a required Compose file secret; no credential is
committed or passed as a command argument. Never start infrastructure for tests
that do not need it. Native setup remains an alternative. pgx and migrations are
deferred to Phase 3, so application/database compatibility is not claimed yet.

## Repository and release status

Initialize local Git on `main`; do not invent author identity or a remote. Changes
remain uncommitted for owner review. Any remote must initially be private. The
project license and working-name review remain owner decisions before public release.
Preserve the supplied master plan byte-for-byte; `.gitattributes` defines LF for
future Git-managed source without rewriting the owner's input during scaffolding.

## Phase 3

See [Phase 3 decisions](PHASE3_DECISIONS.md) for storage, dependency, snapshot and report choices. Earlier phase deferrals above are historical.


## Phase 4

See [Phase 4 decisions](PHASE4_DECISIONS.md) for bounded discovery, explicit identity, job lifecycle and cancellation design. No dependencies were added.

## Phase 5 investigation choices

Retain native VLANs from the already validated trunk table. Version the canonical
snapshot as trunks-v2 to prevent comparisons against older payloads that omitted
native VLANs. Reuse the reciprocal-link checks and explicitly scoped exceptions.

Accept timestamped operator evidence for the selected interface through a bounded
case file. This keeps the device command profile unchanged pending lab validation.
Two samples support one average rate. Unknown continuity suppresses the rate.
The first hour after reported onset is the default correlation window. Keep
outside-window results visible without counting them in the ranking.

Store each investigation as a site-scoped assessment with a composite foreign key
to the source job. Preserve evidence and finding identities inside the immutable
assessment so subsequent rule changes cannot rewrite the historical interpretation.
No new dependency was required.

