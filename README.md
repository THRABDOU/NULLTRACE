# NULLTRACE

**Network Diagnostic Engine** · *Trace the unseen.*

[![License: Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-168ee5)](LICENSE)
[![Windows and Ubuntu CI](https://github.com/THRABDOU/NULLTRACE/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/THRABDOU/NULLTRACE/actions/workflows/ci.yml)

NULLTRACE is a cross-platform network diagnostic engine for **Windows and Linux**.
It compares what switches report at both ends of a link and shows which
interfaces, VLANs and command records support each finding. Explore a synthetic
network in the dashboard, run a repeatable audit from the CLI, or compare
saved captures in a local PostgreSQL database.

**Experimental** · CI targets Windows and Ubuntu on x86-64. Offline cases
use synthetic evidence. Physical switch models, firmware and live LAN
discovery remain unverified.

[Install](#install-from-source) · [Try the dashboard](#try-the-dashboard) · [Run a CLI audit](#run-a-cli-audit) · [Connect to stored data](#connect-to-stored-data)

![Synthetic dashboard showing a seven-device topology and two failed checks](docs/examples/dashboard.png)

[Phone layout](docs/examples/phone.png) · [Example finding data](docs/examples/synthetic-mismatch.json) · [Incomplete observations](docs/examples/synthetic-incomplete.json)

## Install from source

Choose what you want to run. Both demos work without a switch, database or API token.

| Goal | Tools to install |
| --- | --- |
| Explore the dashboard demo | [Node.js](https://nodejs.org/en/download) 24.12.0 with npm 11.6.2 (tested versions) |
| Run offline CLI audits | [Go](https://go.dev/dl/) 1.27.5 |
| Serve the dashboard with saved history | Both toolchains and local [PostgreSQL 17](docs/SETUP_DATABASE.md) |

Install [Git](https://git-scm.com/downloads), then open PowerShell on Windows
or a terminal on Linux. Run all examples from the cloned directory.

```sh
git clone https://github.com/THRABDOU/NULLTRACE.git
cd NULLTRACE
```

The first installation downloads dependencies. On Windows, use `npm.cmd`
in place of `npm` if PowerShell blocks the npm script.

## Try the dashboard

```sh
npm --prefix web ci
npm --prefix web run build
npm --prefix web run demo
```

If the browser does not open, append `/?demo=1` to the local address Vite
prints, for example `http://127.0.0.1:4173/?demo=1`. Leave the terminal open.

1. In **Arcade Lab**, select **Start guided tour** to explore the topology.
2. Open **Findings → Allowed VLAN mismatch → Jump to evidence**. Compare the
   VLANs on DIST-01 Gi0/2 and SW-01 Gi0/1. Line numbers count from the start
   of each command's output, including headers and blank rows.
3. In **Snapshots**, compare the two DIST-01 captures. Use **Export report**
   to preview the findings and download HTML for offline review.
4. Choose **Browse labs → Missing VLAN** to inspect the two-switch case
   used in the CLI example below.

Stop the preview with Ctrl+C. To return later, run `npm --prefix web run demo` again.

## Run a CLI audit

Download and verify the pinned modules, then build a native executable.

```sh
go mod download
go mod verify
```

**Windows · PowerShell**

```powershell
go build -trimpath -o bin/nulltrace.exe ./cmd/nulltrace
.\bin\nulltrace.exe version
.\bin\nulltrace.exe audit --offline list
.\bin\nulltrace.exe audit --offline mismatch
.\bin\nulltrace.exe audit --offline incomplete --json
```

**Linux · terminal**

```sh
go build -trimpath -o bin/nulltrace ./cmd/nulltrace
./bin/nulltrace version
./bin/nulltrace audit --offline list
./bin/nulltrace audit --offline mismatch
./bin/nulltrace audit --offline incomplete --json
```

Expect **FAIL** for `mismatch` and **UNKNOWN** for `incomplete`.
In `mismatch`, SW-A allows VLANs 10, 20 and 30. SW-B allows 10 and 20.
The paired trunk observations establish a difference on VLAN 30. They cannot
tell you which configuration was intended, or whether a user lost connectivity.

| Layer | What the evidence supports |
| --- | --- |
| Observation | A parsed command row records what one interface reported. Source and line references identify the record. |
| Relationship | Reciprocal CDP records can confirm the reported port pair. One-sided, conflicting and unresolved records remain distinct. |
| Finding | A rule can confirm a specific inconsistency when its evidence requirements are met. Missing or partial inputs can leave it unknown. |
| Interpretation | A difference may explain symptoms. Forwarding state, alternate paths and operator intent still matter. |

The audit uses `PASS`, `FAIL`, `UNKNOWN` and `EXCEPTED`. A successful evaluation
can return exit code 0 with a failing finding. For automation, inspect
`assessment`, `complete` and the individual outcomes. See the [rule catalog](docs/RULE_CATALOG.md).

## Connect to stored data

**Connect** authenticates the dashboard to your own NULLTRACE backend.
It does not log in to a switch. The API token is generated locally.

1. Complete the dashboard build and Go module setup above. Rebuild with the
   dashboard embedded. The resulting binary runs without Node.js.

   | Platform | Build command |
   | --- | --- |
   | Windows | `go build -tags dashboard -trimpath -o bin/nulltrace.exe ./cmd/nulltrace` |
   | Linux | `go build -tags dashboard -trimpath -o bin/nulltrace ./cmd/nulltrace` |

2. [Set up PostgreSQL](docs/SETUP_DATABASE.md), then follow the [role and migration guide](docs/HISTORY.md).
   Run `history migrate` with the migration role and switch to the application role.
3. Follow [authenticated startup](docs/API.md#start-locally) to set
   `NULLTRACE_API_TOKEN` and run `serve --listen 127.0.0.1:8080` with the
   embedded binary. Open `http://127.0.0.1:8080/` and use **Connect** with
   that token. Keep credentials out of URLs and shell history.

See the [dashboard guide](docs/DASHBOARD.md) for connected workflows and
[release checks](docs/RELEASE.md) for platform validation.

## More CLI examples
- **Incident analysis** accepts recorded measurements. Try
  `go run ./cmd/nulltrace investigate --offline mismatch --input docs/examples/connectivity.json`.
  [Incident inputs](docs/INCIDENTS.md) explain timing and evidence limits.
- **Configuration** can be validated with
  `go run ./cmd/nulltrace config check config.example.json`. Without a path,
  the CLI checks the OS user configuration directory under `nulltrace/config.json`,
  then the legacy `netdoctor/config.json` if missing. Both absent means built-in defaults.
  `NULLTRACE_DATABASE_URL` and `NULLTRACE_API_TOKEN` take precedence over the
  corresponding `NETDOCTOR_` names. The v1 CSRF header is unchanged.

## Architecture

The Go CLI and loopback HTTP API call the same application services.
The rules operate on typed observations. Storage, device communication
and presentation stay outside the domain.

```mermaid
flowchart LR
  CLI[Go CLI] --> App[Application services]
  UI[React and TypeScript] --> API[Local API · chi]
  API --> App
  App --> Input[Embedded fixtures or authorized SSH]
  Input --> Parser[IOS-style parsers]
  Parser --> Graph[Topology reconciliation]
  Graph --> Audit[Audit rules]
  App --> History[(Optional PostgreSQL history)]
  UI --> Demo[Synthetic demo]
```

See [architecture](docs/ARCHITECTURE.md), [dashboard guide](docs/DASHBOARD.md)
and [fixture provenance](internal/app/testdata/README.md).

## Limits and security

No physical switch model or firmware has been validated. The parsers accept
a [narrow IOS-style profile](docs/SUPPORTED_DEVICES.md). A matching VLAN list
does not prove packet delivery. Ping counts are supplied observations.
NULLTRACE does not send ICMP probes.

Use only explicitly authorized targets and independently verified SSH host
keys. Never expose the single-operator API remotely. Protect local tokens,
exports, backups and inventory. Review [security guidance](SECURITY.md),
[collection](docs/COLLECTION.md) and [discovery boundaries](docs/DISCOVERY.md)
before any authorized live work.

## Test and contribute

```sh
go test ./...
go vet ./...
npm --prefix web run test:ci
npm --prefix web run build
go test -tags dashboard ./...
```

See [contributing](CONTRIBUTING.md) for browser, lab and formatting checks,
[testing](docs/TESTING.md) for integration requirements and
[the changelog](CHANGELOG.md) for unreleased work.

## License

Original NULLTRACE code is licensed under the [Apache License 2.0](LICENSE)
(`Apache-2.0`). See [NOTICE](NOTICE) and [third-party notices](THIRD_PARTY_NOTICES.md)
for separate terms covering dependencies, fonts, icons and rendering references.
