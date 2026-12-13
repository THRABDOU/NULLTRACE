# NetDoctor — Master Implementation Plan
**Version:** 0.1 | **Date:** December 2026 | **Status:** Design proposal, not yet implemented  
**Audience:** Codex, project contributors, project supervisor  
**Purpose:** Build a practical open-source network engineering tool; suitable for a portfolio and potentially a graduation project.

---

## 0. Instructions for Codex (read before writing code)

This document is the implementation contract. Treat its requirements and acceptance criteria as the source of truth unless the project owner explicitly changes them.

1. Inspect the existing repository, Git status, project instructions, and installed toolchains. Do not overwrite existing work. If the repository is empty, initialize the project structure in Phase 0.
2. Implement **one milestone at a time**, in the stated order. Do not build all modules or the UI in one pass.
3. Start by proposing a short implementation checklist for the current milestone, then write the code, tests, and documentation.
4. Use real, runnable implementations; never present fixtures, mock data, placeholder responses, or unimplemented functionality as real results.
5. Keep the Go backend a modular monolith. Prefer standard library features and small, established dependencies over custom infrastructure. Check dependency compatibility, licensing, and official documentation before selecting versions; pin resolved dependencies.
6. Run tests and builds after each meaningful change. If a real device is unavailable, use labeled fixtures or an explicit test double and record what still needs hardware validation.
7. Do not alter the host's network settings or internal production network configurations. Do not scan outside the explicitly authorized target ranges. All device operations are read-only.
8. Never put real credentials, company configurations, internal addresses, access tokens, or sensitive outputs into Git or public issues. Use synthetic or sanitized fixtures.
9. Maintain `docs/PROGRESS.md`: completed work, files changed, exact commands run, results, known limitations, decisions, and next task. Update `docs/DECISIONS.md` when making architectural choices.
10. Stop at milestone boundaries, summarize the evidence of completion, and wait for the owner to authorize the next milestone. Do not claim a test passed unless it ran. Do not silently expand scope.
11. Explain nontrivial networking and architecture decisions so the owner and team can understand, review, and defend the project.
12. Before the first public release, check that the project name and license choice are suitable; do not assume the working name is unique.

**Suggested first Codex prompt** (copy after placing this file in your repository):

> Read NETDOCTOR_BUILD_PLAN.md in full. Inspect the repository and environment. Implement Phase 0 only. Create the minimal project structure, documented setup, and a passing cross-platform Go test/build baseline. Follow the safety, portability, and milestone rules. Update docs/PROGRESS.md and report actual test results. Do not implement discovery, remote access, or the dashboard yet.

After Phase 0, ask Codex to implement the next numbered milestone, using this document and the latest progress log as context.

---

## 1. Product definition

### Mission

NetDoctor is a **portable, read-only network configuration auditing and troubleshooting platform**. It assists network engineers in gathering device data, detecting configuration inconsistencies, investigating incidents, and producing actionable reports backed by evidence.

The first version is a single-engineer application running on a Linux laptop. Windows is a supported development environment, not the initial target for network discovery or production deployment.

### Real-world workflow

1. An engineer connects their laptop to an authorized company network (Ethernet, Wi-Fi, or approved remote management VPN).
2. They start NetDoctor, create a project/site, and specify the authorized management scope.
3. They automatically discover reachable devices, manually add known management IPs, or combine both approaches.
4. They select supported devices and provide approved management credentials.
5. NetDoctor performs bounded read-only collections using the appropriate device adapter.
6. It normalizes the returned data into a consistent network model.
7. It builds the known device/link topology, evaluates audit rules, and identifies potential problems.
8. It gathers targeted evidence for a selected incident and ranks possible causes.
9. It stores snapshots and findings; if earlier snapshots exist, it highlights relevant changes.
10. It displays results in a local dashboard or CLI and exports a report.
11. The engineer independently verifies findings and applies any necessary fixes outside NetDoctor. A subsequent read-only collection can verify the resulting state.

### Core value proposition

- **Explainability:** Every finding references actual evidence and the rule that produced it.
- **Cross-device analysis:** Examine related interfaces and devices, not just isolated configurations.
- **Operational simplicity:** One workflow from discovery to report.
- **Historical context:** Answer what changed, when it was observed, and whether it may explain an incident.
- **Graceful uncertainty:** Missing evidence results in unknown/inconclusive, not a fabricated pass or a confident diagnosis.

### Non-goals (v1)

- Capturing or inspecting packet payloads, deep packet inspection, or replacing Wireshark.
- Vulnerability exploitation, credential guessing, intrusive port scanning, or security penetration testing.
- Automatically pushing configurations, remediating problems, or restarting equipment.
- Full traffic monitoring, NetFlow/sFlow collection, replacement of NMS tools, or 24/7 enterprise monitoring.
- A universal parser for every hardware vendor and firmware.
- Full network simulation, digital twins, AI/LLM-based diagnosis, mobile apps, multi-tenant SaaS, microservices, Kubernetes, or Rust components.
- Claiming complete topology visibility or guaranteed root-cause detection.

---

## 2. Technology stack and engineering choices

| Layer | Selected technology | Responsibility |
|---|---|---|
| Backend and CLI | Go (supported stable release; pin in go.mod) | Collection, concurrency, parsers, topology, rules, diagnostics, orchestration |
| HTTP API | Go + Chi | Local REST API, request routing, validation, middleware |
| SSH | golang.org/x/crypto/ssh | Read-only device connections; vendor CLI session handling |
| SNMP | GoSNMP | Optional discovery/operational collection on approved devices; SNMPv3 authPriv preferred |
| Database | PostgreSQL + pgx | Inventory, snapshots, evidence, findings, incidents, job records |
| Migrations | golang-migrate or Goose (choose one) | Version-controlled SQL migrations |
| Frontend | React + TypeScript + Vite | Local dashboard |
| Styling | CSS modules or a restrained CSS framework (choose one) | Consistent responsive interface |
| Topology | Cytoscape.js, if needed in Phase 7 | Interactive graph of observed links |
| Reports | JSON, Go HTML templates, print-to-PDF initially | Portable, transparent reports |
| Tests | Go testing, httptest; frontend Vitest/Testing Library | Unit, integration, API, UI tests |
| Development | Git, GitHub Actions, Docker Compose | Version control, CI, local database |

Prefer Go's `net`, `net/netip`, `context`, `encoding/json`, `log/slog`, and `testing`. Consider Cobra for the CLI if subcommands warrant it. No microservices, message broker, or Redis for v1. Start with an in-process bounded job runner. Don't introduce a graph library until simple adjacency lists are insufficient.

### Why this stack?

Most collection time is network I/O, not computation. Go offers straightforward concurrency, predictable deployment and fast development. Configuration parsing and audit algorithms should be platform independent. PostgreSQL allows structured SQL queries and JSONB evidence where flexibility is useful. React supports an interactive investigation UI while keeping the backend separately testable.

### Device scope

- **Initial target:** One Cisco IOS/IOS XE device family, with a documented tested version/model list. Restrict features to common supported outputs; do not claim broad support just because SSH connects.
- **Linux host adapter:** Optional second target, using a fixed set of read-only commands and explicit permissions.
- **Later:** Add other vendors and SNMP inventory/statistics through separate adapters after real compatibility tests.
- Cisco device CLI is not automatically identical across versions. Record command capability, pagination handling, missing data, and unsupported commands.

---

## 3. Windows development / Linux execution strategy

### Windows prerequisites

Install Git, a supported Go toolchain, Node.js LTS (with npm), and a code editor or Codex CLI. Install a local PostgreSQL instance or Docker Desktop/Compose with its supported virtualization backend. Choose native PostgreSQL if Docker is too heavy or unavailable.

Run in PowerShell from the intended repository:

```powershell
git --version
go version
node --version
npm --version
docker compose version   # optional; only if using Docker
```

Make a **private Git repository initially**. Work on the Windows filesystem for Windows-native development. Avoid sharing `node_modules`, executables, DB volumes, or OS-specific caches across Windows/Linux; reinstall/build from committed lockfiles.

### Linux prerequisites

Use a supported Debian-family Linux install (Kali is acceptable for a development/test host). Install Go, Git, Node.js if building the dashboard there, PostgreSQL or Docker, and Linux networking tools such as iproute2 and ping. Check distribution packages and toolchain versions rather than blindly upgrading the entire host.

Clone the same private repository on Linux. Use a separate local database, local credentials, and a dedicated unprivileged account. Ideally test network access from the bare-metal Linux host, where physical Ethernet/Wi-Fi and LAN interfaces are visible. WSL2, containers, and virtual machines can be useful for builds, but their network virtualization can change discovery behavior; they are not a substitute for final tests on Linux connected to the intended lab network.

### Portability rules

- Use `filepath.Join`, `os.UserConfigDir`, context deadlines, and platform-neutral data models.
- Keep Linux-only discovery/ICMP implementations behind interfaces and build constraints (e.g., `*_linux.go`). Provide a non-Linux implementation where reasonable or an explicit unsupported result.
- Prefer OS-neutral TCP/SSH/SNMP and IP parsing. Never call Bash/sudo as a hard dependency of the core backend.
- If invoking a local command, use `exec.CommandContext` with controlled arguments; never interpolate user input into shell strings.
- The Windows build must compile and run fixture-based tests even when native discovery is unsupported.
- Use LF for shell files and Git-managed source via .gitattributes. Handle CRLF in imported configuration fixtures.
- Build a Linux binary natively for final testing, or cross-compile where dependencies permit. Do not assume cross-compilation validates networking behavior.

### Deployment model

Run the NetDoctor process natively on the Linux laptop. Initially only PostgreSQL needs containerization (if desired); bind its port to localhost. The backend should serve the built React static files, or use Vite's dev proxy during development. Bind the local API to `127.0.0.1` by default. Do not expose an unauthenticated API to the LAN.

Avoid giving the entire application root privileges. Discovery that needs extra OS permissions must be isolated, documented, and optional. Implement a non-privileged/manual discovery fallback. Docker host networking and Linux capabilities are later deployment considerations, not mandatory first steps.

### Synchronization routine

```bash
# Both OSes: ensure existing changes are committed or safely stashed first.
git status
git pull --ff-only
go mod download
go test ./...
go build ./cmd/netdoctor
# Once frontend exists:
cd web
npm ci
npm run build
```

On Windows, use the executable produced by the documented build command. On Linux use the Linux executable; never copy a Windows .exe and expect native Linux operation. Keep GitHub secrets, local .env files, and real device data out of version control.

---

## 4. Architecture

```text
            Engineer
         /            \
      CLI          React UI
       |               |
       |          Go HTTP API
       +-------+-------+
               |
        Application services
      Investigation / Job manager
               |
     +---------+----------+
     |                    |
     | Discovery &        |  Storage interfaces
     | Collection         |------- PostgreSQL
     | SSH / SNMP adapters|        (via pgx)
     +---------+----------+
               |
       Parsing / normalization
               |
       Network model + topology
               |
      +--------+---------+
      |                  |
   Audit rules       Diagnostics / probes
      |                  |
      +--------+---------+
               |
      Findings + evidence correlation
               |
           Report builder
```

The CLI and API call the same application services. They don't implement networking logic separately. The core domain must not depend on HTTP, React, SSH implementation details, or PostgreSQL. Each external dependency is accessed through a small interface.

### Suggested repository layout

```text
netdoctor/
├── NETDOCTOR_BUILD_PLAN.md
├── AGENTS.md                  # concise contributor/Codex rules
├── README.md
├── LICENSE                    # owner chooses before public release
├── .gitignore
├── .gitattributes
├── .env.example               # non-secret examples only
├── go.mod
├── go.sum
├── compose.yaml               # PostgreSQL for development
├── cmd/
│   └── netdoctor/             # CLI and server entry point
├── internal/
│   ├── domain/                # Device, Interface, Link, Finding, Evidence...
│   ├── app/                   # Use cases and orchestration interfaces
│   ├── config/                # Configuration loading and validation
│   ├── discovery/             # Scope-limited reachability/inventory
│   ├── transport/             # SSH, later SNMP, context-bound sessions
│   ├── adapters/
│   │   ├── ciscoios/           # Vendor commands and parsers
│   │   └── linuxhost/          # Later, separately supported
│   ├── topology/             # Graph and link reconciliation
│   ├── audit/                # Rule registry and deterministic evaluators
│   ├── diagnostics/          # Incident workflows and probe evaluators
│   ├── snapshots/            # Canonicalization and semantic changes
│   ├── jobs/                 # Bounded workers, status, cancellation
│   ├── storage/
│   │   └── postgres/           # Repository implementations
│   ├── api/                  # Local HTTP handlers and DTOs
│   └── reports/              # Serialization + HTML report
├── migrations/
├── testdata/                  # Synthetic/sanitized, labeled outputs
│   ├── ciscoios/
│   └── scenarios/
├── web/                       # React/TypeScript, added in Phase 7
├── scripts/                   # Small, documented tooling
├── docs/
│   ├── ARCHITECTURE.md
│   ├── DECISIONS.md
│   ├── PROGRESS.md
│   ├── SUPPORTED_DEVICES.md
│   ├── RULE_CATALOG.md
│   ├── TESTING.md
│   ├── THREAT_MODEL.md
│   └── API.md
└── .github/workflows/ci.yml
```

This is a target layout, not a requirement to create empty packages immediately. Add a package when a milestone needs it.

---

## 5. How the engine works

### 5.1 Scope and inventory

Before any active collection, require a project/site and an explicitly authorized IP or CIDR list. Validate targets using `net/netip` and reject addresses outside the approved bounds; an observed neighbor is not automatically an authorized target. Enforce maximum scope size, job concurrency, probe rate, timeouts, and cancellation. Show a preview before discovery starts.

- Manual entry is the first reliable inventory mechanism.
- Automatic discovery uses available local interfaces/routes to suggest a scope, not to authorize it. Initial reachability can use limited ICMP where available or known authorized management endpoints. ARP/neighbors may later improve local-layer visibility.
- LLDP/CDP observations from authorized device collections can suggest adjacent devices. The engineer confirms targets before connection.
- SNMP may enrich identification and interface metadata when access is available; default to SNMPv3 authPriv, no credential guessing.
- Never infer that a device is offline solely from a blocked ICMP response or failed SSH authentication.
- Deduplicate by stable per-site identifiers. Hostname and IP can change; identity conflicts should be visible and resolved rather than silently merging devices.

Maintain a status such as `unverified`, `reachable`, `authenticated`, `unsupported`, `unreachable_by_probe`, or `error`. Discovery is partial and does not guarantee a complete inventory.

### 5.2 Collection and adapter model

Define interfaces along these lines (illustrative, not final API):

```go
type Collector interface {
    Collect(ctx context.Context, target DeviceTarget, profile Profile) (Collection, error)
}

type Rule interface {
    ID() string
    Evaluate(ctx context.Context, input AuditContext) ([]Finding, error)
}
```

The collection adapter uses a typed target, capability metadata, and authorized credential provider. Select commands from adapter-owned, fixed read-only profiles; do not expose arbitrary CLI execution as a UI or API feature. Implement SSH host key verification, secure credential handling, cancellation, timeouts, output bounds, pagination/prompt handling, and disconnect on malformed sessions.

Initially collect a narrow basic profile of supported Cisco IOS/IOS XE commands, chosen after validating read-only behavior and supported syntax on the actual device. Examples: `show version`, `show interfaces`, `show vlan brief`, `show interfaces trunk`, and LLDP/CDP neighbor status. Where explicitly authorized and necessary, collect relevant running configuration sections; treat complete configurations as sensitive and do not store raw full configurations by default.

The adapter should record each command's outcome independently. Do not treat an unavailable command, privilege error, or truncated output as an empty valid result. Store timestamps, device ID, command/profile version, completeness, and a redacted excerpt or safe structured evidence. Redact passwords, tokens, community strings, keys, and other sensitive material before persistence/logging; provide a documented retention policy.

### 5.3 Parsing and normalization

Convert raw device output into typed, vendor-neutral structs. Preserve source provenance. Normalize interface names, IP prefixes, VLAN sets, admin and operational state, and counter units. Represent unknown values explicitly (optional fields or status), never as default zero/false.

Example input:

```text
interface GigabitEthernet0/1
 switchport mode trunk
 switchport trunk allowed vlan 10,20,30
```

Example normalized representation:

```json
{
  "device_id": "sw-01",
  "interface": "GigabitEthernet0/1",
  "mode": "trunk",
  "allowed_vlans": [10, 20, 30],
  "source": "authorized configuration collection",
  "completeness": "observed"
}
```

Cisco syntax may express VLAN ranges, defaults, additions/removals, or entire sets. Define and test the semantics that are actually supported. Distinguish configured allowed VLANs from active/forwarding VLANs, and admin status from operational status. Prefer small explicit parsers with table-driven fixtures over a single giant regex. Fail closed to unknown for unexpected output.

### 5.4 Topology

Build a graph with device nodes, observed interface endpoints and links. Derive links from validated neighbor observations; retain timestamps and direction. Reconcile reciprocal observations, identify conflicting reports, and mark one-sided or ambiguous links with lower confidence. Do not assume that all LLDP/CDP neighbors are in the management scope or that a device's L2 adjacency proves end-to-end reachability.

Example:

```text
SW-A Gi0/1 <---- confirmed observed link ----> SW-B Gi0/1
```

Only use the graph's sufficiently supported links for cross-device rules. Show incomplete areas in the dashboard. A disconnected graph can mean missing telemetry rather than a disconnected physical network.

### 5.5 Rule-based audit engine (the product's core)

Start with a compiled Go rule registry, not a generic scripting language. Each rule requires:
- stable ID and version;
- scope (device, interface, or link);
- prerequisites (minimum required observations and capabilities);
- evaluation logic with positive, negative and unknown outcomes;
- severity and evidence references;
- potential impact and human-readable recommendations;
- limitations, examples, and tests.

**Initial rule catalog (implement in order):**

| ID | Rule | Evidence needed | Expected output |
|---|---|---|---|
| IF-001 | Intended-up interface is operationally down | Admin/oper state plus intended-use metadata | Warning; distinguish unused ports and missing intent |
| VLAN-001 | Trunk allowed-VLAN set differs at connected endpoints | Confirmed link; trunk mode and fully parsed allowed sets | List symmetric difference, impact hypothesis |
| VLAN-002 | Native VLAN mismatch | Confirmed link; both trunk native VLAN values known | Highlight differing values and verify design |
| IF-002 | Interface error rate is increasing | Two valid counter samples and timestamps; reset/rollover handling | Show measured delta/rate, not an automatic hardware diagnosis |
| ROUTE-001 (later) | Missing required route | Explicit expected prefix, correct routing context/VRF and complete route observations | Report policy deviation; never assume a route should exist |

For IF-001, require an engineer-defined expected-use policy; otherwise show an observation, not a misconfiguration. For VLAN rules, a mismatch may be intentional. For error rates, evaluate the observed time window and units; do not compare unrelated uptime totals or arbitrary thresholds. No supported rule should report PASS if prerequisites are missing.

**Example incident finding:**

```text
Rule: VLAN-001
Affected link: SW-A Gi0/1 <-> SW-B Gi0/1
Evidence: SW-A allows 10,20,30; SW-B allows 10,20
Observed difference: VLAN 30
Severity: Warning
Assessment: Potential trunk inconsistency (not proven root cause)
Next check: Confirm intended VLAN membership and affected endpoints.
```

Allow a project/site policy for expected settings and documented exceptions. Keep v1 policies small, validated, and declarative; no arbitrary user code or config changes. Deduplicate findings by rule/version and stable affected object within a collection; preserve history across collections.

### 5.6 Incident investigator

A workflow is a bounded sequence of tests with branching based on evidence. Implement a `connectivity-failure` workflow first. Start from the user-provided affected segment and destination. Confirm what management access and endpoint probes are possible.

1. Inspect the laptop's relevant interface and connectivity; label probe vantage point.
2. Check authorized destination/gateway reachability, if meaningful and reachable from that vantage.
3. Evaluate available device state, expected routes and topology link audits.
4. Correlate relevant findings with the reported segment/destination.
5. Rank plausible hypotheses by supporting and contradictory evidence.
6. Explain missing telemetry, next tests to discriminate hypotheses, and recommend verification.

A failed ping is not sufficient to conclude that a host is unavailable; a successful ping from the engineer's laptop does not prove connectivity for employee endpoints. If the tool cannot test from the affected network, explicitly state this limitation. Avoid invented probability percentages. Use confidence labels such as strong supporting evidence, partial evidence, inconclusive — separate from severity.

Add a slow-network workflow later using authorized interface utilization/error/drops data from timed counter samples, known link speed, direction, counter reset checks and an explicit sampling interval. Do not invent throughput based on a single cumulative counter. No packet capture is necessary.

### 5.7 Snapshots and change analysis

A collection captures the device state at an observed timestamp. A baseline is an engineer-approved successful collection, not simply the first one (which may be faulty or incomplete).

- Store a versioned, canonical normalized state plus collection metadata.
- Compare equivalent device identities, capabilities and schema versions. Separate configuration changes from volatile counters, timestamps, and dynamic route changes.
- Canonicalize set order so VLAN ordering/formatting alone doesn't create fake changes.
- Generate semantic differences (e.g., added/removed VLANs, changed administrative state); report unknown comparability when data is incomplete instead of guessing deletions.
- Link to previous/current evidence and observation times. These are times of detection, not necessarily when a change occurred.
- Correlate changes with reported incident start, but don't assert causation just because a change preceded a problem.
- Add site-scoped filtering and deletion/retention management. Store redacted structured data by default.

### 5.8 Job execution and resource control

A request creates a job with a type, authorized scope, target list, start time and cancellation context. The worker pool performs per-device jobs in parallel with configurable caps. Use conservative defaults (e.g., 4 concurrent device sessions and a modest bounded queue, tune with measured behavior). Keep at most one active collection per device. Apply deadlines and limited retries only to safe transient errors; never retry authentication endlessly. Record partial results and do not abort an entire audit because one device failed.

Lifecycle: queued -> running -> completed / partial / failed / canceled. Reconcile jobs interrupted by application restart as interrupted; do not pretend they completed. Persist job status separately from findings. Avoid goroutine leaks and unbounded memory/output.

---

## 6. Database model

Keep migrations explicit and reversible where practical. Use UUID identifiers, UTC timestamps, foreign keys, constraints and indexes justified by queries. Keep project scope enforced at the application and repository layers; don't rely on UI filtering.

| Table | Main fields / relationships |
|---|---|
| sites | id, name, allowed scopes, policy metadata, timestamps |
| devices | id, site_id, management address, hostname, vendor/model, capabilities, status; unique site/address |
| collection_jobs | id, site_id, type, status, requested scope, timestamps, error summary |
| collections | id, job_id, device_id, adapter version, timestamp, completeness |
| observations | id, collection_id, observation type, structured JSONB, safe source metadata, status |
| snapshots | id, collection_id, device_id, schema version, canonical JSONB, fingerprint, baseline label |
| topology_links | id, site_id, job/collection references, endpoint A/B, observed time, confidence/status |
| findings | id, site_id, job_id, rule ID/version, object key, severity, outcome, evidence provenance, summary, recommendation |
| incidents | id, site_id, description/type, reported start, linked job, assessment status |
| incident_findings | incident_id, finding_id (many-to-many) |
| audit_events | site/project identifier, operation, target, outcome, timestamp; no secrets |

These are conceptual entities; refine normalized SQL schema as each phase needs it. JSONB is useful for typed observations/snapshot payloads, not a substitute for relational identity. Validate payload schemas at the application boundary. Do not persist SSH passwords or SNMP secrets in this database by default. A session-scoped credential provider or OS-supported secret store supplies credentials only when needed; store only non-secret credential references if required.

Use parameterized SQL, connection pooling, transactions for consistent collection persistence, and context timeouts. Verify constraints and indexes through integration tests. Do not commit database data directories, backups, or report exports.

## 7. CLI and REST contract

### CLI target workflow (planned commands)

```text
netdoctor version
netdoctor site create --name lab --scope 192.0.2.0/29
netdoctor device add --site lab --address 192.0.2.2 --vendor cisco-ios
netdoctor discover --site lab --scope 192.0.2.0/29
netdoctor collect --site lab --device <device-id>
netdoctor audit --site lab
netdoctor snapshot list --site lab
netdoctor snapshot baseline --id <snapshot-id>
netdoctor snapshot compare --from <id> --to <id>
netdoctor investigate --site lab --type connectivity-failure --destination <approved-address>
netdoctor report export --job <job-id> --format html --output <file>
netdoctor serve --listen 127.0.0.1:8080
```

Addresses here are documentation examples, not instructions to scan that range. Substitute your explicitly approved test targets. For device credentials prefer interactive input or a documented secret provider; do not pass secrets on the command line. Give useful nonzero exit codes for invalid inputs/failed jobs, structured JSON output where appropriate, and clear unknown/partial results.

### API (add after core is working)

Use `/api/v1`, JSON DTOs, pagination for collection/finding listings, validated payloads, consistent errors, and bounded request size.

- GET /healthz
- GET, POST /api/v1/sites
- GET, POST /api/v1/sites/{siteId}/devices
- POST /api/v1/sites/{siteId}/discover
- POST /api/v1/sites/{siteId}/collect
- POST /api/v1/sites/{siteId}/audit
- POST /api/v1/sites/{siteId}/incidents
- GET /api/v1/jobs/{jobId}
- POST /api/v1/jobs/{jobId}/cancel
- GET /api/v1/sites/{siteId}/topology
- GET /api/v1/sites/{siteId}/findings
- GET /api/v1/sites/{siteId}/snapshots
- POST /api/v1/sites/{siteId}/snapshots/compare
- GET /api/v1/jobs/{jobId}/report?format=json|html

Long-running requests return job identifiers (HTTP 202); UI polls initially. Adding SSE is optional. Auth/session, origin and CSRF protection for browser-triggered operations are required before any live-management dashboard. Keep local-first; if remote access is needed later, design authenticating authorization, TLS, and access controls separately. Never expose remote shell commands through the API.

---

## 8. Milestone roadmap (strict implementation sequence)

### Phase 0 — Repository and toolchain foundation

**Tasks:** Establish directories, README, minimal `AGENTS.md`, `docs/PROGRESS.md`, `docs/DECISIONS.md`, Go module, config loading/validation skeleton, CLI version command, example config, ignore rules, LF handling and CI matrix for Windows/Linux. Document native setup and optional PostgreSQL Compose setup.

**Gate:** Fresh checkout builds on Windows and Linux CI; `go test ./...` passes; CLI version command works; no secrets or unnecessary packages. Do not set up real device access yet.

### Phase 1 — Offline normalized model and auditing prototype

**Tasks:** Implement typed devices/interfaces/observations/findings; parse synthetic Cisco IOS trunk and neighbor outputs; build small known graph; implement VLAN-001 using table-driven fixtures; create fixture-based CLI output clearly labeled OFFLINE.

**Gate:** Tests cover matching sets, mismatch, equivalent range/order representations, incomplete data, unsupported format, conflicting/unknown links, and intentional exception. A two-switch example returns correct evidence and does not label a compatible pair as faulty. Demo is reproducible on Windows without network access.

**Why first:** Validate the core value before building costly integrations.

### Phase 2 — Authorized manual inventory and live collection

**Tasks:** Add site scopes, manual device entry, typed target validation, read-only SSH transport, Cisco adapter, secure host key verification, output/prompt handling, contexts, redaction. Use a controlled test server/doubles for integration and the same parser path for live data.

**Gate:** On authorized real equipment, collect supported observations without any config changes. Wrong credentials, wrong host key, disconnect, timeout, unsupported command, and cancellation produce meaningful results. If no real equipment exists, mark this real-device gate pending; continue only with labeled fixtures and do not claim live compatibility.

### Phase 3 — PostgreSQL, snapshot history, reports

**Tasks:** Add migrations and storage interfaces/repositories; persist site, device, jobs, observations, findings, snapshot data; canonicalization and semantic diff; baseline selection; JSON and HTML export with source provenance and redacted content.

**Gate:** Fresh database migrates; restart preserves data; integration tests cover isolation, transaction failures, baseline/diff behavior and incomplete snapshots; reports render and distinguish real, fixture, and inconclusive evidence. Unit tests run without a database; integration tests use a separate DB.

### Phase 4 — Discovery, topology, and concurrent collection

**Tasks:** Implement scope preview, bounded automatic discovery, hybrid inventory, supported Linux host discovery implementation, approved management checks, observed LLDP/CDP links, and cancelable job worker pool. Add SNMP only after read-only profile and approved credentials are validated.

**Gate:** Scope tests prove out-of-scope targets cannot be contacted, including inferred neighbors and unexpected input; rate/concurrency limit and cancel path tested; authorized Linux LAN test results recorded; graph clearly shows one-sided, unknown and confirmed links; no unsupported device claims.

### Phase 5 — Expand auditing and incident reasoning

**Tasks:** Implement VLAN-002 and IF-001; support explicitly intended settings and exceptions. Add IF-002 with time-bounded samples; define rule catalog, connectivity incident workflow, evidence links and recommendations. Add route rule only after routing/VRF parsing is validated. Expand slow-network diagnosis as evidence permits.

**Gate:** Each rule has deterministic positive/negative/unknown fixtures and source provenance; incident scenarios show supporting and contradictory data; no reachability-only proof of root cause. At least one real, authorized misconfiguration or controlled incident is validated on a physically separate lab network, with before/after results. Never deliberately break a production network.

### Phase 6 — REST API

**Tasks:** Add Chi server, handlers, API DTOs and docs, validation, local-only bind, request limits, job creation/cancel status, site-scoped access, safe browser access strategy and report endpoints. Keep CLI using the same application services.

**Gate:** httptest verifies good/bad input, unauthorized scope or site access, error shape, job state transitions, cancellation, sensitive output redaction, API origin/session behavior. API binds locally, not on all interfaces by default.

### Phase 7 — Dashboard

**Tasks:** Build React + TypeScript + Vite with an API client, site selector, device inventory (manual and discovery), investigations, findings with evidence panel, snapshot compare, topology and report export. Implement clear loading/empty/error/partial states, keyboard accessibility, responsive layout and test fixtures only behind explicit demo/test mode.

**Gate:** UI invokes real backend APIs for live mode; no hardcoded live-looking metrics; error and missing evidence states are visible. Run frontend typecheck, tests and production build. Display only observed/known topology, with legends. Confirm Linux backend can serve the built UI locally.

### Phase 8 — Real-world validation and first public release

**Tasks:** Test on native Linux and Windows CI. Run a controlled real equipment campaign with permission. Review command allowlists, credentials, data retention, dependency licenses/vulnerabilities, and OS permissions. Document tested devices, limitations, installation, troubleshooting, screenshots with sanitized data, and example reports. Produce a tagged release and checksums for usable target binaries; add build/release instructions.

**Gate:** Follow the release checklist below. Stronger claims require measured evidence. If a gate lacks real hardware verification, explicitly label the release experimental and list unverified features.

### Later / graduation expansion (not v1)

- Device-specific adapter coverage beyond the first tested family.
- Richer incident workflows and optional scheduled baseline collection.
- Configuration change **proposal** validation using explicit intended policy and offline data, without applying configurations or promising safe deployment.
- Historical dashboards and broader policy libraries.
- Research evaluation of rule precision/recall, time to diagnose, and comparison with manual workflows. Multi-user server deployment only after authentication, RBAC, isolation, observability, and secret-management design.

---

## 9. Test and evaluation plan

### Test layers

1. **Unit:** IP/scope validation, parser fixtures (normal, truncated, unsupported, CRLF), rule evaluation, diff canonicalization, counter wrap/reset, graph reconciliation.
2. **Property/robustness:** Fuzz parsers and scope parsing for malformed/large inputs; reject unexpected formats safely without panics or unbounded resource usage.
3. **Integration:** SSH test server/doubles, PostgreSQL migrations and repositories, job concurrency and cancellation, HTTP endpoints. Confirm actual network transport against authorized equipment separately.
4. **End-to-end:** Native Linux connected to an isolated authorized test environment; manual/discovery workflow to exported report. Vary access rights, disconnects, and incomplete topology.
5. **Frontend:** Component tests, API error/loading/partial states, keyboard use, build.
6. **Performance:** Record hardware, network, device count, timeouts and concurrency. Measure job elapsed time, memory usage, success/partial outcomes, parser/audit throughput. Compare sequential and bounded concurrent collection rather than inventing benchmark results.

### Test scenarios

| Scenario | Expected result |
|---|---|
| Two switches, compatible trunk config | PASS for VLAN-001 only if prerequisites complete |
| VLAN 30 allowed at one endpoint | Evidence-backed warning for VLAN 30 |
| Confirmed native VLAN mismatch | Warning with actual values |
| Missing neighbor output | UNKNOWN; no manufactured link |
| Truncated or unsupported command | UNKNOWN / partial collection |
| Wrong SSH credentials or changed host key | Stop target collection, safe error, no bypass |
| Target outside site scope | Reject before any active probe |
| Counter reset between samples | No false increase/rate; mark invalid sample |
| Equivalent configuration with different ordering | No semantic diff |
| Later valid configuration change | Report real difference and observation timestamps |
| Engineer's laptop reachable, remote user failure | Explicit vantage limitation; no false assurance |
| Job cancellation or one device down | Bounded shutdown; preserve other completed results |
| Credential-like fixture content | No leakage in logs, API, stored evidence, reports |

### Graduation/portfolio measurements

- Ground truth: engineer-labeled intentional configuration scenarios, normal configurations and incomplete observations. Keep the labeled test set separate from rule development when feasible.
- Precision = true positives / (true positives + false positives). Recall = true positives / (true positives + false negatives). Report not-applicable/unknown separately; report sample size, coverage, and denominators; do not silently drop unresolved cases.
- Measure time-to-report and time-to-diagnose versus a documented manual baseline on the same scenarios. Distinguish actual verified cause from a ranked hypothesis.
- Measure resource use and success/failure per adapter/model. Include environment and versions.
- Document what the tool cannot see, how false positives are handled, and limitations of controlled lab findings.

Targets should be set after the baseline measurements, not chosen as fake achieved statistics.

### Routine verification commands (adapt as packages appear)

```bash
go fmt ./...
go vet ./...
go test ./...
go build ./cmd/netdoctor
```

Run `go test -race ./...` where the race detector and required toolchain are supported. Use a Linux CI job for fuzz smoke tests and PostgreSQL integration. Track frontend scripts in package.json (`npm run typecheck`, `npm run test:ci`, `npm run build`) before relying on them. Use a separate test database, never production credentials. No test may touch non-authorized real targets.

---

## 10. Security, privacy, reliability

These requirements are part of the definition of done, not optional polish:

- Obtain explicit network owner approval, intended targets, management protocol, time window, and access level before collection.
- Enforce read-only command allowlists and least-privileged accounts on devices; do not require enable/configuration access if not needed.
- Pin/verify SSH device host keys through an approved process. Never use an insecure ignore-host-key callback in live mode.
- Enforce scope on every target selection, job, neighbor expansion, and API path. Do not let user-supplied DNS results or redirects bypass scope.
- Prefer encrypted management protocols; no plaintext credential fallback. Treat SNMP v1/v2c access as excluded from v1 unless explicitly scoped in a separate documented compatibility decision.
- Use secure local credential input and redact sensitive information from errors/logs/exports. Do not capture unnecessary raw configurations. Do not load secrets from a committed file or allow them in fixture recordings.
- Bound resource use: session limits, scope limits, timeouts, output limits, safe parsing and cancelable jobs.
- Sanitize untrusted device output and HTML/UI rendering. Use escaping templates; no unsafe HTML injection or arbitrary user shell execution.
- Use parameterized DB queries, validate IDs and site access, log safe operation metadata, and test failure paths.
- Protect stored data, document backups and retention, avoid syncing real customer data into a personal dev machine or GitHub.
- Bind localhost by default. Require deliberate design review before network-accessible deployment.
- Treat results as decision support. Findings are not authorization to change equipment. Engineers remain responsible for validation and remediation.

---

## 11. Developer workflow and advice

### What to do today

1. Create a dedicated Windows project directory with enough space for Node dependencies, Go caches, database data, and builds.
2. Initialize a **private** repository and put this plan in its root. Make an initial commit.
3. Start Codex in that directory, not in your entire drive.
4. Give it the Phase 0 prompt from section 0.
5. Review the diff and test results. Run the project once yourself.
6. Push only source code, docs, migrations and safe fixtures. Clone on Linux once the first checkpoint is ready.
7. Keep a short engineering journal and collect real test evidence after each milestone.

### Git strategy

- `main`: tested baseline; no broken experiments.
- Short-lived feature branches such as `feat/vlan-audit` or `feat/ssh-collector`.
- One meaningful PR per milestone/subfeature. Small commits (e.g., `feat(audit): detect asymmetric allowed VLAN sets`).
- CI must pass before merging. Review diffs, never commit generated secrets or real device outputs.
- Use tags such as `v0.1.0` only when the release has a clear supported scope.
- Don't use `git reset --hard`, forced pushes, or broad cleanup commands without understanding and protecting existing work.

### How to work effectively with Codex

- Use this plan as context, then specify one concrete deliverable. Ask for tests and actual commands run.
- Ask: "What does this module do? What data enters and leaves? What can cause an unknown result?"
- Avoid prompts such as "build the entire application" or "make it production ready" without measurable criteria.
- When changing behavior, supply a failing synthetic fixture, desired output and acceptance criteria first.
- Make Codex explain decisions and limitations. Review diffs line by line for networking assumptions, error handling, credentials and tests.
- Keep dependency upgrades, sweeping refactors, and new features in separate tasks. Don't allow unnecessary architectural rewrites.
- Never paste real credentials/configs into Codex. Use sanitized examples and authorized local test data. Don't ask it to bypass authentication or automatically modify the network.
- If Codex cannot run a live test from Windows, record that as pending and perform a real Linux validation later rather than faking it.

### Recommended team split

For a three-person team:
- **Engineer A:** Core Go model, parsers, rule engine and test fixtures.
- **Engineer B:** SSH/SNMP adapters, discovery, topology, authorized Linux testing.
- **Engineer C:** PostgreSQL, API, reports, dashboard and release documentation.

For two people, combine A with B partially, and split C's backend/frontend work according to availability. Everyone contributes unit tests and reviews. One owner maintains the architecture and prevents incompatible simultaneous changes. Small scopes matter more than number of contributors.

### Learn and build at the same time

Understand LLDP/CDP, VLAN trunk semantics, routing/VRFs, interface counters, SSH host keys, SNMP telemetry, Go concurrency, HTTP APIs and database schema design. When Codex implements a rule, read the data source and verify a matching and nonmatching configuration by hand. Keep a technical log of commands, parser formats, mistakes, and corrections. This helps in interviews or a graduation defense even if AI assisted with the coding.

### Practical resource constraints

Keep PostgreSQL development lightweight, avoid multiple parallel VMs on a modest laptop, use synthetic fixtures for most tests, store real evidence only as necessary, and periodically check disk/cache usage. If you don't have company-grade equipment, first validate the parser and audit core offline, then arrange a permitted lab session with a university, local engineer, or equipment you own. A Linux host test validates the host adapter only; it does not prove Cisco switch support.

---

## 12. Definition of done and release checklist

For every milestone:
- [ ] Acceptance criteria implemented and demonstrated.
- [ ] Cross-platform build/unit tests passed or failures explicitly documented.
- [ ] New rules include PASS/FAIL/UNKNOWN (or not-applicable) cases and limitations.
- [ ] Live interactions, if attempted, authorized, read-only, bounded and recorded.
- [ ] No sensitive data committed or exposed.
- [ ] Updated docs, supported feature list and progress log.
- [ ] Owner understands the implementation and approves the next milestone.

Before public v0.1:
- [ ] Successful Linux native run and documented Windows development workflow.
- [ ] Real-device support verified on at least one authorized supported device (or clearly labeled unverified experimental support).
- [ ] Manual and scope-limited discovery validated; unsupported platform behavior explicit.
- [ ] At least two connected-device VLAN audit scenarios verified with reproducible evidence.
- [ ] Snapshot, semantic diff, report and cancellation flows validated.
- [ ] Security review, dependency/version review, secret scan and retention documentation complete.
- [ ] README has quick start, screenshots with synthetic data, architecture, real limitations and contribution instructions.
- [ ] License approved by owner, release assets and checksums prepared, no private configs or reports published.

## Final recommendation

Build **the configuration audit brain before the dashboard**. A small, trustworthy Go application with a tested cross-device VLAN rule, clear evidence, and a real authorized device demonstration is a more valuable portfolio milestone than a beautiful dashboard with unreliable diagnoses.

Do not measure success by how many features NetDoctor has. Measure it by how reliably it helps a network engineer make the next correct troubleshooting decision.

