# NULLTRACE

**Network Diagnostic Engine** · *Trace the unseen.*

[![License: Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-168ee5)](LICENSE)
[![Windows and Ubuntu CI](https://github.com/THRABDOU/NULLTRACE/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/THRABDOU/NULLTRACE/actions/workflows/ci.yml)

NULLTRACE helps network engineers investigate VLAN mismatches across switch
links. Follow a finding from the topology to the two port observations that
triggered it, compare saved captures, and export the evidence for review.

**[v0.1.0-experimental](https://github.com/THRABDOU/NULLTRACE/releases/tag/v0.1.0-experimental) · Windows and Linux x86-64 · Single operator**

## Start here

**First time? Follow steps 1–4 to open the dashboard and save your first
report.** This walkthrough uses sample switches. You only need Node.js
with npm, a browser and internet access for setup. No Git, Go, PostgreSQL,
API key or real switches are needed.

> **Already extracted `nulltrace-lab`?** Keep it for [terminal tests](#experimental-packages).
> The downloaded executable prints usage instructions when opened by itself.
> To see the dashboard below, get the **ZIP in step 1**. You can leave
> `nulltrace-lab` alone.

<details>
<summary>Testing the new standalone demo in a development build</summary>

If your package is labeled **v0.1.1-dev**, extract it and open
`nulltrace-linux-amd64` or `nulltrace-windows-amd64.exe`. On Linux,
choose **Run** if prompted. The browser opens Arcade Lab. No setup or
sign-in is needed. If the browser doesn't open, use the address printed
by the program. Choose **Exit demo** to stop. Open the file again to restart.

**Want to invite a teammate?** Open **Team View → Set up QR sharing**.
“Sharing off” means the preview is private. Choose your shared network
and follow the [certificate steps](docs/TEAM_VIEW.md#invite-a-teammate).
After verification, choose **Start LAN sharing → Create invitation**.
Approve the viewer after checking their code. Without a trusted certificate,
choose **Save redacted HTML** to share a copy offline.

This feature is still under test. The public v0.1.0-experimental release
uses the instructions below.

</details>

## Install from source

### 1. Download the dashboard

[**Download NULLTRACE v0.1.0-experimental as a ZIP**](https://github.com/THRABDOU/NULLTRACE/archive/refs/tags/v0.1.0-experimental.zip)

Extract the ZIP once. Open the folder named `NULLTRACE-0.1.0-experimental`.
You should see **scripts**, **web** and **go.mod** together. Keep this
folder so you can start NULLTRACE again.

If you already have a copy of the repository containing those three items,
use that folder instead. You can skip the download.

### 2. Check Node.js and npm

Open a terminal **inside that folder**.

- **Linux** — Right-click an empty area in the folder and choose **Open in Terminal**.
- **Windows** — Open the folder in File Explorer, type `powershell` into the address bar and press Enter.

Run these two commands.

```sh
node --version
npm --version
```

You should see a Node.js version starting with **v24 or higher** and an npm
version number. If either command is missing or Node.js is older, install
[Node.js with npm](https://nodejs.org/en/download) for your operating system.
Reopen the terminal in the same folder and repeat both checks. If PowerShell
blocks `npm`, try `npm.cmd --version`.

## Try the dashboard

### 3. Start NULLTRACE

Run this one command on Linux or Windows.

```sh
node scripts/launcher.mjs demo
```

The launcher downloads dependencies and builds the dashboard. The first
run may take several minutes. Wait until you see a local address and
**leave this terminal open**. If a browser tab doesn't open automatically,
open [the dashboard on this computer](http://127.0.0.1:4173/?demo=1).

**Check that the page shows** **Arcade Lab**, **DEMO MODE**
and **7 devices**. You can start exploring immediately. Leave **Connect**
alone while using the sample data.

![Synthetic dashboard showing a seven-device topology and two failed checks](docs/examples/dashboard.png)

[Narrow window preview](docs/examples/phone.png) · [Example finding data](docs/examples/synthetic-mismatch.json) · [Incomplete observations](docs/examples/synthetic-incomplete.json)

### 4. Find a problem and save a report

1. On **Overview**, select **Start guided tour**. Follow **Next** through
   Inventory and Topology to **Findings**.
2. Open **Allowed VLAN mismatch**. Compare the two sides. **SW-01** allows
   VLAN 10, while **DIST-01** also allows 20 and 30. The red **FAIL**
   describes this sample configuration. The installation worked.
3. Close the finding with **Esc**. Continue through Snapshots and Jobs,
   then select **Finish tour**.
4. On **Overview**, select **Export report**, keep **Engineering report · HTML**
   selected and choose **Download**. Open the saved HTML file from your
   browser's downloads. You can read it after stopping NULLTRACE.

**You're done.** You can stop here. To explore a virtual lab, open
[GNS3](#explore-gns3-labs). To save your own sites and audit history,
use the [desktop launcher](#desktop-launcher) after stopping the demo.

### Stop and reopen the demo

- **Stop** — Press **Ctrl+C** in the terminal running the demo. Closing the
  browser tab alone leaves the demo running.
- **Reopen the tab** — If the terminal is still running, visit
  [Arcade Lab](http://127.0.0.1:4173/?demo=1).
- **Start another day** — Open a terminal in the same extracted folder
  and repeat **step 3**. You don't need to download or extract the ZIP again.

[Installation help](#troubleshooting) · [Command-line download](#experimental-packages) · [Roadmap](docs/ROADMAP.md)

## Desktop launcher

**Use this option to save your work.** First [get the dashboard files](#install-from-source).
If the demo is running, stop it with **Ctrl+C** before starting this setup.

1. Install [Go 1.27.5](https://go.dev/dl/) and the [PostgreSQL server tools](https://www.postgresql.org/download/)
   for version 17, 18 or 19. The launcher creates its own local database.
   You don't need to create a database, user or API token yourself.
2. On Linux, make sure `xdg-open` is installed. Open a new terminal in the
   folder containing `scripts` and check the installation.

```sh
node scripts/launcher.mjs doctor
```

When you see **Ready**, start the dashboard.

```sh
node scripts/launcher.mjs start
```

The first launch builds the app, starts a private database and opens a
signed-in browser tab. **An empty inventory is normal.** The example
switches stay in the demo.

1. Choose **Add site**. Give it a name and enter only the network range
   you are authorized to manage.
2. Choose **Open inventory** to add devices. Adding a device records its
   details. It does not run an audit.
3. Before contacting any device, read the [collection guide](docs/COLLECTION.md).
   For practice without device access, return to the demo.

The dashboard keeps running after you close the tab.

| Task | Command from the folder containing `scripts` |
| --- | --- |
| Start again after stopping | `node scripts/launcher.mjs start` |
| Check whether it is running | `node scripts/launcher.mjs status` |
| Reopen a signed-in tab after closing it | `node scripts/launcher.mjs restart` |
| Stop the dashboard and its database | `node scripts/launcher.mjs stop` |
| Back up saved history while stopped | `node scripts/launcher.mjs backup` |

Let active jobs finish before restarting. If you clicked **Disconnect**,
click **Connect** in the same tab. See [troubleshooting](#troubleshooting)
or the [launcher guide](docs/LAUNCHER.md) if setup stops.

## Experimental packages

**Terminal only for this quick test.** No Go, Node.js or PostgreSQL is
required. Download the unsigned archive for your platform and follow its
instructions to verify and extract it.

| Platform | Download | Instructions |
| --- | --- | --- |
| Linux x86-64 | [Linux archive](https://github.com/THRABDOU/NULLTRACE/releases/download/v0.1.0-experimental/nulltrace-v0.1.0-experimental-linux-amd64.tar.gz) | [Linux setup](docs/EXPERIMENTAL.md#linux) |
| Windows x86-64 | [Windows archive](https://github.com/THRABDOU/NULLTRACE/releases/download/v0.1.0-experimental/nulltrace-v0.1.0-experimental-windows-amd64.tar.gz) | [PowerShell setup](docs/EXPERIMENTAL.md#windows-powershell) |

**Already extracted and verified the files?** Open a terminal inside
`nulltrace-lab` and run the command for your system.

**Linux**

```sh
./nulltrace-linux-amd64 audit --offline matching
```

**Windows PowerShell**

```powershell
.\nulltrace-windows-amd64.exe audit --offline matching
```

Look for **Assessment: PASS**. The test ends at the command prompt.
If you previously ran `mismatch` and saw **FAIL**, the check detected
the deliberate VLAN 30 difference. Both results mean the audit ran.

For the browser, use the [demo](#install-from-source) or the
[launcher with saved history](#desktop-launcher). The downloaded program
also includes a server for [manually managed databases](#connect-to-stored-data).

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

If you downloaded an archive, use the [extracted executable](#experimental-packages).
You can skip the build instructions.

<details>
<summary>Developer option · Build the command-line program from source</summary>

From the source folder with Go 1.27.5 installed, run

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

</details>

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

**Advanced setup only.** Skip this section if you used the
[desktop launcher](#desktop-launcher). Follow these instructions only if
you manage your own PostgreSQL database.

<details>
<summary>Advanced option · Configure the embedded server and database roles</summary>

If you have the extracted release, start at step 2.
Run commands from the extracted folder and replace the program path
`./bin/nulltrace-dashboard` with `./nulltrace-linux-amd64` on Linux or
`.\bin\nulltrace-dashboard.exe` with `.\nulltrace-windows-amd64.exe` on Windows.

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

</details>

## Troubleshooting

| Symptom | Check |
| --- | --- |
| Running the downloaded file shows `error: expected version` | Run the [offline test](#experimental-packages) with the full command. For a browser window use [the demo](#install-from-source). |
| `npm: command not found` | For a terminal audit, skip npm entirely. For the demo, install [Node.js with npm](https://nodejs.org/en/download), reopen the terminal in the source folder and check `node --version` and `npm --version`. |
| `tar` cannot find the archive | If you already see the executable, skip extraction. Otherwise open a terminal in the folder containing the `.tar.gz` file. [Check your folder](docs/EXPERIMENTAL.md#linux). |
| Cannot find `scripts/launcher.mjs` | Open the source folder containing `scripts` and `web`. The downloaded platform archive has no launcher. |
| `node` is missing or too old | Install Node.js 24 or newer, reopen your terminal and check `node --version`. |
| Dashboard opens Arcade Lab | The standalone demo has no database connection. Run the desktop launcher’s `start` command and use the tab it opens. |
| Browser asks for a token | Use **Connect** in the original signed-in tab. If you closed it, finish any active jobs and run `node scripts/launcher.mjs restart` from the source folder. |
| No tab opens | Check the [launcher log](docs/LAUNCHER.md#first-session) immediately for the private one-minute launch file. |
| Startup reports a busy port or missing programs | Run `node scripts/launcher.mjs status`, then [doctor](docs/LAUNCHER.md#check-your-installation) while stopped. Check the PostgreSQL bin directory and configured ports. |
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

For a Git checkout instead of the release ZIP, install [Git](https://git-scm.com/downloads)
and run

```sh
git clone https://github.com/THRABDOU/NULLTRACE.git
cd NULLTRACE
```

The tested source build used Go 1.27.5, Node.js 26.15.0 and npm 12.2.3.
The web app uses React 19, TypeScript 7 and Vite 8. Versions are recorded
in [go.mod](go.mod) and [the npm lockfile](web/package-lock.json).
[Database setup](docs/SETUP_DATABASE.md) lists the tested PostgreSQL versions.
Use `npm.cmd` in PowerShell if script execution is disabled.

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
