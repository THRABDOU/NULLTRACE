# NULLTRACE

**Network Diagnostic Engine** · *Trace the unseen.*

[![License: Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-168ee5)](LICENSE)
[![Windows and Ubuntu CI](https://github.com/THRABDOU/NULLTRACE/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/THRABDOU/NULLTRACE/actions/workflows/ci.yml)

NULLTRACE helps network engineers investigate VLAN mismatches across switch
links. Follow a finding from the topology to the two port observations that
triggered it, compare saved captures, and export the evidence for review.

**[v0.1.0-experimental](https://github.com/THRABDOU/NULLTRACE/releases/tag/v0.1.0-experimental) · Windows and Linux x86-64 · Single operator**

The dashboard and CLI share a Go audit engine. The examples use synthetic
evidence. Physical switches, firmware compatibility and live LAN discovery
remain unverified.

[Download](#experimental-packages) · [Build from source](#install-from-source) · [Dashboard](#try-the-dashboard) · [CLI](#run-a-cli-audit) · [Saved history](#connect-to-stored-data) · [Troubleshooting](#troubleshooting) · [Roadmap](docs/ROADMAP.md)

![Synthetic dashboard showing a seven-device topology and two failed checks](docs/examples/dashboard.png)

[Narrow window preview](docs/examples/phone.png) · [Example finding data](docs/examples/synthetic-mismatch.json) · [Incomplete observations](docs/examples/synthetic-incomplete.json)

## Experimental packages

Download the **unsigned prerelease** for your platform to try an offline
audit. The synthetic examples run without Go, Node.js, PostgreSQL or a
network connection.

| Platform | Download | First command after extraction |
| --- | --- | --- |
| Windows x86-64 | [Windows archive · 11.4 MiB](https://github.com/THRABDOU/NULLTRACE/releases/download/v0.1.0-experimental/nulltrace-v0.1.0-experimental-windows-amd64.tar.gz) | `.\nulltrace-windows-amd64.exe audit --offline mismatch` |
| Linux x86-64 | [Linux archive · 11.2 MiB](https://github.com/THRABDOU/NULLTRACE/releases/download/v0.1.0-experimental/nulltrace-v0.1.0-experimental-linux-amd64.tar.gz) | `./nulltrace-linux-amd64 audit --offline mismatch` |

1. Download [SHA256SUMS](https://github.com/THRABDOU/NULLTRACE/releases/download/v0.1.0-experimental/SHA256SUMS) alongside the archive.
2. Follow the [Windows and Linux verification instructions](docs/EXPERIMENTAL.md#choose-an-archive)
   to check the archive, extract it and verify the files inside.
3. From the extracted folder, run the command above. **FAIL is expected.**
   The two synthetic switches disagree about VLAN 30. Replace `mismatch`
   with `matching` to see a passing audit.

**Want the dashboard?** The [standalone demo](#try-the-dashboard) runs from
source with Node.js and npm. The downloaded executable includes the dashboard
for [local PostgreSQL history](#2-prepare-postgresql). Skip the build step
and use the executable name above in the migration and startup commands.
For automatic database setup, use the [source launcher](#desktop-launcher).

## Install from source

Choose a workflow. The first build requires registry access or populated
dependency caches. Both offline workflows run without credentials or devices.

| Workflow | Requirements | Data |
| --- | --- | --- |
| [Interactive demo](#try-the-dashboard) | [Node.js](https://nodejs.org/en/download) 26.15.0 and npm 12.2.3 | Arcade Lab and 11 synthetic cases |
| [Offline CLI](#run-a-cli-audit) | [Go](https://go.dev/dl/) 1.27.5 | Embedded command samples |
| [Connected dashboard](#connect-to-stored-data) | Go, Node.js, npm and PostgreSQL 17–19 server tools for the launcher | Persistent inventory, jobs, findings, snapshots and incidents |

The web application uses React 19, TypeScript 7 and Vite 8. Exact versions
are pinned in [go.mod](go.mod) and [the npm lockfile](web/package-lock.json).
PostgreSQL 19.0 was tested for persistent history on Kali x86-64. Disposable
integration tests also passed on 18.7 and 17.12. CI and Compose use 17.12.

Install [Git](https://git-scm.com/downloads), then open PowerShell on Windows
or a terminal on Linux. Run all examples from the cloned directory.

```sh
git clone https://github.com/THRABDOU/NULLTRACE.git
cd NULLTRACE
```

The first installation downloads dependencies. On Windows, use `npm.cmd`
in place of `npm` if PowerShell blocks the npm script.

### Desktop launcher

| Task | Linux | Windows PowerShell |
| --- | --- | --- |
| Try the synthetic demo with Node.js and npm | `./nulltrace.sh demo` | `.\nulltrace.ps1 demo` |
| Check Go, PostgreSQL tools and ports | `./nulltrace.sh doctor` | `.\nulltrace.ps1 doctor` |
| Start with local history | `./nulltrace.sh start` | `.\nulltrace.ps1 start` |
| Stop the background processes | `./nulltrace.sh stop` | `.\nulltrace.ps1 stop` |
| [Back up and verify stopped history](docs/LAUNCHER.md#verified-history-backups) | `./nulltrace.sh backup` | `.\nulltrace.ps1 backup` |

For automatic browser launch on Linux, install `xdg-open`. For backups,
include `pg_dump` and `pg_restore` from the same PostgreSQL installation.
The first connected launch builds the dashboard, prepares a private database
and opens a signed-in tab. Use `restart` to open another signed-in tab.
See the [launcher guide](docs/LAUNCHER.md) for ports, upgrades, recovery and
uninstall. [Windows and Linux CI](https://github.com/THRABDOU/NULLTRACE/actions/runs/52067335194)
passed the lifecycle tests. Interactive Windows sign-in remains unverified.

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

## Explore GNS3 labs

Open **GNS3 → Compare Arcade Lab** in the demo, or choose **Two-switch lab**
and select **Missing VLAN**. Inspect a node, follow its ports and save the
wiring review as HTML.

The project selector also includes offline GNS3 layouts for VLAN trunking,
router on a stick, wired LAN and redundant OSPF with HSRP.
Use **Import .gns3** to read an uncompressed project locally. The connected
dashboard also supports read-only controller requests and comparison with
saved audits. See [GNS3 setup and evidence matching](docs/GNS3.md).
Live controller and appliance compatibility still needs validation.

## Run a CLI audit

Download and verify the pinned modules, then build a native executable.

```sh
go mod download
go mod verify
```

**Windows · PowerShell**

```powershell
New-Item -ItemType Directory -Force bin | Out-Null
go build -trimpath -o bin/nulltrace.exe ./cmd/nulltrace
.\bin\nulltrace.exe version
.\bin\nulltrace.exe audit --offline list
.\bin\nulltrace.exe audit --offline mismatch
.\bin\nulltrace.exe audit --offline incomplete --json
```

**Linux · terminal**

```sh
mkdir -p bin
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

| Scenario | Assessment | Interpretation |
| --- | --- | --- |
| `matching` | `PASS` | The observed allowed VLAN sets agree. |
| `mismatch` | `FAIL` | Only SW-A allows VLAN 30. Check the intended design. |
| `incomplete` | `UNKNOWN` | Required evidence is missing. |
| `exception` | `EXCEPTED` | A documented exception covers the observed difference. |

Exit code 0 means the audit completed. For automation, inspect `assessment`,
`complete` and each finding's outcome. Reciprocal CDP observations can confirm
a link. A one-sided sighting leaves the other endpoint unconfirmed. See the
[rule catalog](docs/RULE_CATALOG.md) for prerequisites and limitations.

### Investigate recorded symptoms

```sh
go run ./cmd/nulltrace config check config.example.json
go run ./cmd/nulltrace investigate --offline mismatch --input docs/examples/connectivity.json
go run ./cmd/nulltrace investigate --offline matching --input docs/examples/slow.json
```

The first case combines a VLAN discrepancy with an intended-up port observed
down. The second shows five new errors and two drops in ten seconds. These
measurements help prioritize checks. They cannot establish a root cause.
See [incident inputs and saved investigations](docs/INCIDENTS.md).

## Connect to stored data

The following manual steps are for an operator-managed database. The
[desktop launcher](#desktop-launcher) handles setup for a new local store.

Connected mode stores inventory and audit history in PostgreSQL. The Go
server hosts the dashboard and API on the same loopback address. Keep the
server process running while you work.

### 1. Build the embedded dashboard

Build the web assets **before** compiling with the dashboard tag. Repeat both
builds after changing the UI. The resulting executable runs without Node.js.

```sh
npm --prefix web ci
npm --prefix web run build
go mod download
go mod verify
```

| Platform | Build from the repository root |
| --- | --- |
| Linux | `go build -tags dashboard -trimpath -o bin/nulltrace-dashboard ./cmd/nulltrace` |
| Windows | `go build -tags dashboard -trimpath -o bin/nulltrace-dashboard.exe ./cmd/nulltrace` |

### 2. Prepare PostgreSQL

Follow [database setup](docs/SETUP_DATABASE.md) to create a loopback-only
development database with separate migration and application roles. Use
a fresh cluster for a new PostgreSQL major version. Keep test data in a
separate disposable database whose name ends in `_test`.

1. Supply `NULLTRACE_DATABASE_URL` privately for the migration role. Include
   an explicit user, password, numeric loopback IP, port, database and one
   `sslmode` setting. See [connection requirements](docs/HISTORY.md).
2. Run `./bin/nulltrace-dashboard history migrate` on Linux or
   `.\bin\nulltrace-dashboard.exe history migrate` in PowerShell. Repeating
   the command on the same schema is safe.
3. Grant the application role the [documented table privileges](docs/SETUP_DATABASE.md#native-postgresql),
   including access to incidents. Switch the URL to that role before serving.

### 3. Open the dashboard

Set `NULLTRACE_DATABASE_URL` for the application role in the server shell.
Use the signed-in tab opened by the embedded server. No copied API token
is needed. Leave the server running while you work.

| Platform | Start the embedded server |
| --- | --- |
| Linux | `./bin/nulltrace-dashboard serve --open --listen 127.0.0.1:8080` |
| Windows PowerShell | `.\bin\nulltrace-dashboard.exe serve --open --listen 127.0.0.1:8080` |

**Disconnect** pauses access. **Connect** resumes it in that tab. **Sign out**
forgets access. To open another signed-in tab, stop the manually started
process with Ctrl+C and repeat the command. Let running jobs finish first.

[Health](http://127.0.0.1:8080/healthz) checks process liveness. Confirm
database access by loading the site list. A new database starts empty.
For practice, open [Arcade Lab](http://127.0.0.1:8080/?demo=1) separately.
The [standalone demo](#try-the-dashboard) also runs without PostgreSQL.

For a headless service or command client, follow the [manual authentication
guide](docs/API.md#start-locally). The operator token grants access to every
site. Keep credentials out of command arguments and the API on loopback.

### 4. Verify saved history

<details>
<summary>Optional walkthrough · Save two synthetic audits and export an HTML report</summary>


The following Bash example uses the application URL and a fresh synthetic
site. Run it once from the repository root. The addresses belong to a
documentation range. Recording the fixtures opens no device connections.

```bash
(
set -eo pipefail
set -C
umask 077
mkdir -p data reports
cat > data/example.site.json <<'JSON'
{
  "name": "example-lab",
  "scopes": ["192.0.2.0/29"],
  "devices": [
    {"id":"sw-a","address":"192.0.2.1","port":22,"vendor":"cisco-ios"},
    {"id":"sw-b","address":"192.0.2.2","port":22,"vendor":"cisco-ios"}
  ]
}
JSON
cli=./bin/nulltrace-dashboard
site=$("$cli" history import --file data/example.site.json | tr -d '"')
"$cli" history record --site "$site" --offline matching
job=$("$cli" history record --site "$site" --offline mismatch | tr -d '"')
"$cli" snapshot list --site "$site"
"$cli" report export --site "$site" --id "$job" --format html --output reports/example.html
)
```

Refresh the site list and select **example-lab**. In **Findings**, inspect
the VLAN 30 discrepancy. **Run audit** reevaluates saved evidence without
collecting new observations. **Export report** offers a printable HTML
report and the original audit JSON. Existing CLI export files are protected
against overwrite.

**Snapshot timing matters.** The two CLI fixtures have the same fixed
observation time. Recording them minutes apart does not change that time.
The dashboard requires distinct observation times for a chronological
comparison. Use Arcade Lab to try this interactively. See [history](docs/HISTORY.md)
for baselines and [the dashboard guide](docs/DASHBOARD.md) for exports.

</details>

## Troubleshooting

| Symptom | Check |
| --- | --- |
| Dashboard opens Arcade Lab | The standalone demo has no database connection. Run the desktop launcher’s `start` command and use the tab it opens. |
| Browser asks for a token | Use **Connect** in the original signed-in tab. After sign-out or closing that tab, use launcher `restart` or repeat the manual `serve --open` command. |
| No tab opens | Check the [launcher log](docs/LAUNCHER.md#first-session) immediately for the private one-minute launch file. |
| Startup reports a busy port or missing programs | Run `status`, then [doctor](docs/LAUNCHER.md#check-your-installation) while stopped. Check the PostgreSQL bin directory and configured ports. |
| Missing UI or stale assets | Rebuild the web bundle and the tagged executable, then restart the service. |
| Connection rejected after a restart | Use the new tab. For manual API access check the current token, application role and numeric loopback address. |
| Database configuration rejected | Check role, URL and SSL mode. Start a clean shell without ambient `PG*` variables, including empty ones. |
| Compare is disabled | Select two captures of the same device with distinct times, earlier first. |
| PostgreSQL tests show SKIP | Set `NETDOCTOR_TEST_DATABASE_URL` only for a dedicated, disposable test database. |

Explicit configuration paths take priority. The default file is
`nulltrace/config.json` under the OS user configuration directory, with a
legacy `netdoctor/config.json` fallback. The `NULLTRACE_` database and token
variables take precedence over their `NETDOCTOR_` equivalents, even when
empty. See [the API contract](docs/API.md) for authentication and CSRF rules.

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

## Project status and roadmap

The [first public prerelease](https://github.com/THRABDOU/NULLTRACE/releases/tag/v0.1.0-experimental) passed
[Windows, Ubuntu and PostgreSQL checks](https://github.com/THRABDOU/NULLTRACE/actions/runs/52070445092).
See the [release verification record](docs/RELEASE.md) and
[local performance baseline](docs/PERFORMANCE.md).
The [milestone test guide](docs/TESTING.md#milestone-tests) covers setup,
recovery, dashboard behavior, validation and scale. Independent evidence
and live GNS3 appliance checks remain open under [controlled validation](docs/VALIDATION.md).

[Team View](docs/TEAM_VIEW.md) lets you preview a redacted
report from Overview, Topology or GNS3. On an authorized private LAN,
configure a trusted certificate to invite read-only viewers by QR code or
link. Approve each viewer and publish reviewed updates. Sharing starts off
and the operator dashboard stays on loopback.

The launcher can
[create and verify a history backup](docs/LAUNCHER.md#verified-history-backups)
while stopped. The archive is **unencrypted**. Store a protected copy on a
separate device. The automated check restores into a temporary database on
the same host. Recovery on a fresh machine remains unverified.

A new local installation offers **Add site** and a link to open the synthetic demo separately.
After creating a site, choose **Open inventory** to register devices.
An empty or incomplete audit cannot establish that checks passed.

The [roadmap](docs/ROADMAP.md) tracks completed milestones and remaining
validation work. The [changelog](CHANGELOG.md) summarizes the release.

## Test and contribute

```sh
go test ./...
go vet ./...
npm --prefix web ci
npm --prefix web run format:check
npm --prefix web run test:ci
npm --prefix web run build
go test -tags dashboard ./...
```

For PostgreSQL integration, use a separate, disposable database. Confirm
that the integration tests report PASS. A skipped test supplies no database
coverage. See [testing](docs/TESTING.md) for prerequisites.

See [contributing](CONTRIBUTING.md) for browser, lab and formatting checks.

## License

Original NULLTRACE code is licensed under the [Apache License 2.0](LICENSE)
(`Apache-2.0`). See [NOTICE](NOTICE) and [third-party notices](THIRD_PARTY_NOTICES.md)
for separate terms covering dependencies, fonts, icons and rendering references.
