# NULLTRACE

**Network Diagnostic Engine** · *Trace the unseen.*

[![License: Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-168ee5)](LICENSE)

NULLTRACE is an experimental, local tool for investigating switch links and
VLAN trunk discrepancies. It connects each finding to the devices, interfaces
and observations behind it. Use the CLI to run an offline case, or open the
dashboard to inspect a topology, compare captures and export a report.

![Synthetic dashboard showing a seven-device topology and two failed checks](docs/examples/dashboard.png)

[Phone layout](docs/examples/phone.png) · [Example finding data](docs/examples/synthetic-mismatch.json) · [Incomplete observations](docs/examples/synthetic-incomplete.json)

## Run a case without network equipment

Use Git and Go 1.27.5. From the repository root, download and verify the pinned
modules once. The offline cases then run locally without credentials or a database.

```sh
go mod download
go mod verify
go run ./cmd/nulltrace audit --offline list
go run ./cmd/nulltrace audit --offline mismatch
go run ./cmd/nulltrace audit --offline incomplete --json
```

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

## Explore the dashboard

The tested build uses Node.js 24.12.0 and npm 11.6.2. On Windows use `npm.cmd`
if PowerShell blocks the npm shim.

```sh
npm --prefix web ci
npm --prefix web run build
npm --prefix web run demo
```

Open the loopback URL printed by Vite with `/?demo=1` if the browser does
not open automatically. Select **Start guided tour** in Arcade Lab or
**Browse labs** for eleven CLI-backed scenarios and an empty inventory.
In **Findings**, open **Allowed VLAN mismatch** and select **Jump to evidence**.
In **Snapshots**, compare the two DIST-01 captures. Demo data is synthetic.
Stop the preview with Ctrl+C.

## Build and operate

| Target | CLI build after downloading modules | Run |
| --- | --- | --- |
| Windows amd64 | `go build -trimpath -o bin/nulltrace.exe ./cmd/nulltrace` | `.\bin\nulltrace.exe version` |
| Linux amd64 | `go build -trimpath -o bin/nulltrace ./cmd/nulltrace` | `./bin/nulltrace version` |

For an embedded dashboard, build the web assets first, then add
`-tags dashboard` after `go build`. The compiled executable needs no Node runtime.
Windows amd64 has local native coverage. Linux amd64 is a cross-build target
pending native release verification. See [release checks](docs/RELEASE.md).

- **History and API** use local PostgreSQL 17. Follow [database setup](docs/SETUP_DATABASE.md),
  [migrations and roles](docs/HISTORY.md), then [authenticated startup](docs/API.md).
  The Vite demo is independent of stored history.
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
