# Testing NULLTRACE

## Milestone tests

Use this table to select checks for a change. Each row lists the behavior
to verify and the remaining limits. The [progress journal](PROGRESS.md)
records which checks ran on each revision.

| Milestone | Run | What a passing result establishes |
| --- | --- | --- |
| 1 · Installation and startup | `node --test scripts/launcher.test.mjs` and [desktop upgrades](#desktop-upgrade-checks) | Bad settings, occupied ports and incompatible databases leave history intact. A disposable installation survives an upgrade and restart. |
| 2 · Usability | `npm --prefix web run test:ci` and `npm --prefix web run test:browser` | Demo navigation, keyboard focus, narrow windows, partial results, retry, cancellation and HTML downloads work in the tested browser. |
| 3 · Security and recovery | `go test -race -tags dashboard ./internal/api ./cmd/nulltrace`, [connected browser](#connected-dashboard-integration) and desktop upgrades | Authentication, disconnect, grant checks and same-host backup verification work on the tested setup. Fresh-machine recovery needs its own rehearsal. |
| 4 · Validation | `node scripts/labs.mjs --check` after the native build | Eleven synthetic scenarios match the embedded training reports. The scorer checks 22 outcomes, including unknowns. See [independent scoring](VALIDATION.md). |
| 4A · GNS3 workspace | `go test ./internal/gns3 ./internal/api` and both web test commands | Mock controllers, local import, refresh, malformed input and evidence matching work. |
| 4B · Virtual labs | Browser checks, the connected test and [GNS3 lab walkthrough](GNS3.md) | The four offline layouts, synthetic comparisons and saved audit export work. Live appliance compatibility is unverified. |
| 5 · Performance and scale | [Benchmark commands and results](PERFORMANCE.md) | Inventory, parser, worker, browser, memory and PostgreSQL measurements include correctness checks. Timings depend on the host. |
| 6 · Team View | [Preview and LAN tests](#milestone-6--team-view) | Redaction, approval, revocation and disconnect work with synthetic data. |
| 7 · Packaging | [Private archive checks](RELEASE.md#private-archive-checks) | Both archives match the staged files. Native offline commands run from the extracted directory with a restricted PATH. |

### Milestone 6 · Team View

Run the local regression suite below and the [connected dashboard test](#connected-dashboard-integration).
The projection tests cover untrusted strings, unidentified peers, missing
audits and confirmed matches. Chromium checks redacted HTML on desktop
and narrow screens. The connected check verifies the VLAN failure remains
visible while identifiers and command output are excluded.

```sh
go test -race -count=1 ./internal/team ./internal/api
```

The default tests use isolated fixtures and loopback TLS. They cover
authorization, duplicate and malformed data, invalid bindings, scope
changes, concurrent invitation claims, stale sessions, expiry, missing
heartbeats, stream updates and revocation.

**Opt-in LAN integration on Linux.** Use an authorized private IPv4 address
on this machine. Build the dashboard and provide a disposable
`NETDOCTOR_TEST_DATABASE_URL` and Chromium as described below. With
Python 3, OpenSSL, Bash and the race toolchain available, substitute the
approved address for this example.

```sh
npm --prefix web run build
bash scripts/team-test.sh 192.168.1.20
```

This test briefly opens a real LAN port for synthetic data. It creates
a disposable certificate and scopes trust to the test process and the
specific public key in an isolated viewer browser. It leaves system trust
and firewall settings alone. The test verifies QR rendering, link pairing,
replay rejection, two viewers, a published update after an idle interval,
individual revocation, stop, operator disconnect and listener shutdown.
Temporary key material is removed on exit. Confirm that
`TestConnectedDashboard` passes and the script exits successfully.

For a physical-device check, use an approved certificate trusted on both
devices. Follow [Team View setup](TEAM_VIEW.md) and scan the invitation
with a phone. Verify no data before approval, code matching, progress
updates, revocation and a refused connection after stopping. Record browser
and OS versions without saving active invitations.

### Local regression suite

Install dependencies as in the [README](../README.md#install-from-source).
Use a Chromium installation via `CHROME_PATH` or the Playwright browser
cache. Run from the repository root. On Windows use `bin/nulltrace.exe`
for the CLI output and run the race suite with a supported toolchain.

```sh
go build -trimpath -o bin/nulltrace ./cmd/nulltrace
node --test scripts/launcher.test.mjs
node scripts/labs.mjs --check
npm --prefix web run format:check
npm --prefix web run test:ci
npm --prefix web run build
npm --prefix web run test:browser
go vet -tags dashboard ./...
go test -race -count=1 -tags dashboard ./...
```

Opt in to the PostgreSQL and scale runs separately. A skipped integration
test means the corresponding behavior still needs verification.

See [release verification](RELEASE.md) for packaging and scans. Both matrix
jobs now exercise the host binary from the same staging script. Compare
generated manifests only for equivalent source, tools and inputs. Keep
the native Linux run, hosted Windows CI and hardware results separate.

## Package verification

Run [private staging](RELEASE.md#private-archive-checks) from both a trusted
previous checkout and the candidate. Use the two printed staging paths in
the commands below. The earlier revision may have only loose binaries and
a manifest. Use distinct builds for the rehearsal.

On Linux with Bubblewrap and unprivileged user namespaces available, run
`bash scripts/package-isolation.sh <candidate-stage>`. The extracted package
runs read-only with no host programs, host libraries or network. The script
checks the version and compares four offline reports byte for byte.

On Windows or Linux, set `NULLTRACE_PG_BIN` to the PostgreSQL 17–19 server
bin directory including pg_dump and pg_restore. Set `CHROME_PATH` to a
Chromium executable or install the Playwright Chromium browser used by the
web tests. Run as a regular user.

```sh
node scripts/package-rollback.mjs <previous-stage> <candidate-stage>
```

The test checks trusted manifests, starts a temporary loopback database
and saves a synthetic site using the previous executable. It backs up the
database, migrates with the extracted candidate, saves a second site and
restarts. A browser opens the demo and then signs in to verify both sites.
The previous executable must read only the first site from a separate
restored database. The candidate must still read both from its own database.
The test removes the temporary cluster and uses no operator credentials.

The hosted desktop lifecycle job uses the single candidate staged earlier
in each clean workspace and builds the previous package from `b0dafc9`.
It runs the browser check in Edge on Windows and Chrome on Linux. Only the
extracted directory is on the application's search path. The test harness
itself uses Node and PostgreSQL tools. For a separate manual check see the
[clean-machine rehearsal](RELEASE.md#clean-machine-and-rollback-rehearsal).

## Standalone demo

For Milestone 10, build the web assets and run
`go test -race -tags dashboard ./cmd/nulltrace -run TestDemo`.
The tests exercise the loopback server, origin and instance checks,
unavailable operator routes, shutdown, interruption and idle expiry.

The [package rehearsal](#package-verification) now launches the extracted
candidate without arguments before initializing PostgreSQL. On Linux,
a temporary xdg-open helper records the URL. The harness checks the demo
in a browser, reloads, verifies QR setup starts inactive, exports HTML, clicks **Exit demo** and confirms
the process and listener stop. The test runner needs development tools.
The launched demo gets no database or runtime dependencies on its PATH.

For optional LAN acceptance, follow [the wizard](TEAM_VIEW.md#invite-a-teammate)
using a synthetic preview. Check that the selected port remains closed
through certificate verification. Start sharing and scan the QR with a
trusted phone on the same subnet. Confirm the phone gets no preview until
approved, then check the redacted results. Exit the demo and verify the
viewer disconnects and the port closes. Record the OS and browser only.
Never attach the invitation, key or live network details to test reports.

For desktop acceptance, extract a verified development archive to a new
folder. With no development tools installed, open the executable in File
Explorer or a Linux file manager. Confirm Arcade Lab opens in the default
browser, no API token is requested and the guided tour works. Export a
report and try importing a synthetic GNS3 project. Exit, then open the
executable again. Close the browser tab and check that the process stops
within about three minutes. Record OS, browser and any file manager
permission prompts. A simulated browser handoff does not verify this step.

## Desktop upgrade checks

Use an isolated checkout with Node.js 24 or newer. Set `NULLTRACE_PG_BIN`
to the absolute path of a PostgreSQL 17–19 server bin directory.

- Run `node --test scripts/launcher.test.mjs` for launcher safeguards.
- On Linux, run `node scripts/upgrade-history.mjs` as a regular user. It runs
  the shipped SQL in a disposable single-user cluster, seeds a site and job
  at schema 1 and an incident at schema 3, then verifies all three at schema 4.
- On Windows or Linux, run `node scripts/launcher-lifecycle.mjs ../previous`
  with a trusted checkout of `b0dafc9` at `../previous`. This builds both
  revisions, replaces web dependencies in both, opens browser tabs and uses
  private temporary storage and loopback ports. Windows needs PowerShell 7.
  The test checks duplicate startup, update, restart, database recovery,
  migration role login restrictions, uninstall and reinstall. Include matching
  `pg_dump` and `pg_restore` binaries. The backup step verifies saved synthetic
  jobs, snapshots and incidents, checks restricted application grants and
  confirms removal of the temporary database. Linux also checks file modes.

On Windows, copy the current `scripts/launcher.mjs` into the disposable
previous checkout before testing. The original supervisor timed out during
initial database startup in CI. This checks an upgrade from the earlier
application with the fixed supervisor. Linux uses the unchanged baseline.

The two checkouts share schema 4. The SQL test covers changes between schemas.
The native test covers launcher upgrades. Desktop browser handoff and Windows
profile access controls still require interactive verification.

## Windows race suite

For the Windows amd64 race suite here, use the verified portable Zig 0.17.1
compiler and Go 1.27.5 on the process PATH after building the web bundle.
Use a project path without spaces for these test linker arguments. The first
build may spend several minutes compiling the Windows C runtime.

```powershell
$env:PATH=(Join-Path $PWD '.tools/zig-x86_64-windows-0.17.1')+';'+$env:PATH
$env:ZIG_GLOBAL_CACHE_DIR=Join-Path $PWD '.cache/zig-global'
$env:ZIG_LOCAL_CACHE_DIR=Join-Path $PWD '.cache/zig-local'
$env:CC='zig cc'
$env:CGO_ENABLED='1'
zig dlltool -m i386:x86-64 -d .tools/zig-x86_64-windows-0.17.1/lib/libc/mingw/lib-common/api-ms-win-core-synch-l1-2-0.def -D api-ms-win-core-synch-l1-2-0.dll -l .cache/synch.lib
go test -race -tags dashboard "-ldflags=-extldflags '$PWD/.cache/synch.lib -Wl,--image-base,0x400000'" -count=1 ./...
```

The import library supplies the Windows synchronization symbols needed by
the race runtime. The explicit image base addresses a shadow memory allocation
failure in this test environment. These flags apply only to test executables.
Use a separate shell for the ordinary build. See the
[Go race detector requirements](https://go.dev/doc/articles/race_detector)
and [vulnerability scanner documentation](https://go.dev/doc/security/vuln/).

See [dashboard verification](DASHBOARD.md) for the production build, browser
component suite and tagged Go loopback checks. The CI matrix builds the web
assets on Linux and Windows and exercises the embedded handler on both.

Run `go test -count=1 ./internal/api` for loopback HTTP and request-boundary
checks. With the dedicated test URL set, run
`go test -count=1 -v ./internal/storage -run TestAPIIntegration` to exercise
the full Chi router and PostgreSQL with synthetic data and a cancelable probe
double. Linux CI also runs the API body fuzzer. See [API.md](API.md) for
the server contract and [PROGRESS.md](PROGRESS.md) for executed checks.

Phase 5 tests cover deterministic interface and native VLAN outcomes, missing
evidence, resets, rate units, segment relevance, stale data, destination vantage,
CLI examples, PostgreSQL isolation and retention. The synthetic cases live under
`docs/examples`. Run from the repository root with the source tree intact.
See [incident validation](INCIDENTS.md) for the outstanding isolated lab check.

Phase 2 adds loopback SSH integration tests in `internal/transport`: actual client
handshake/host-key checks, authentication, prompt framing, pagination, output limits,
disconnect, timeout, cancellation, unsupported commands and secret suppression.
Test keys/passwords are generated or explicitly synthetic; no lab target is used.
`go test ./...` runs these together with inventory, CLI and scope tests. A fresh
checkout first needs `go mod download`; cached builds can use `GOPROXY=off`.
See `COLLECTION.md` for command behavior and hardware-validation limitations.

Run from the repository root with Go 1.27.5 on PATH:

```text
go fmt ./...
go vet ./...
go test -count=1 ./...
go build ./cmd/nulltrace
```

`go fmt` may modify source; CI instead fails on `gofmt -l` output. A fresh checkout
downloads the pinned Go modules once. Tests use synthetic data and temporary files,
isolate user config directories, and need no database or external network target.
SSH integration tests bind only loopback. No test contacts real equipment, requires
root/admin privileges or changes host settings.

The CLI tests cover version/help, defaults/example configuration, invalid commands,
extra arguments, missing/invalid files, exit codes, output failure and suppression
of synthetic secret values. Configuration tests cover portable path resolution,
optional versus explicit files, read errors, CRLF, partial/default settings,
loopback validation, malformed/null/duplicate/unknown fields, trailing input and
the 64 KiB boundary. `FuzzDecode` checks rejection safety and validation invariants.

Run the built command on Windows as `.\nulltrace.exe version` or on Linux as
`./nulltrace version`. The expected output is `nulltrace dev`. Check the example
with `config check config.example.json`; it must exit zero. An unknown command
must exit 2. This verifies real CLI behavior, not a mocked network result.

On platforms with a supported race detector and C compiler:

```text
go test -race ./...
```

Fuzz smoke (PowerShell or Linux):

```text
go test ./internal/config -run=^$ -fuzz=FuzzDecode -fuzztime=10s -parallel=2
```

CI repeats tests, native builds and executable smoke checks on Windows/Linux;
Linux additionally runs race and fuzz checks. See [progress](PROGRESS.md) for revision-specific hosted results.

To check Linux compilation from Windows PowerShell, temporarily set `GOOS=linux`,
`GOARCH=amd64`, `CGO_ENABLED=0` in that shell and run:

```text
go build -trimpath -o bin/nulltrace-linux-amd64 ./cmd/nulltrace
go test -c -o bin/config-linux-amd64.test ./internal/config
go test -c -o bin/cli-linux-amd64.test ./cmd/nulltrace
```

Restore previous environment values afterwards (or close that shell). Do not run
`go test ./...` with Linux targets on a Windows host: it cannot execute ELF tests.
Cross-compiled binaries are not evidence of Linux runtime or networking behavior.

## Phase 1 acceptance and parser checks

The table-driven application scenarios exercise the complete fixture -> parser ->
normalized model -> graph -> compiled rule registry path. They cover all Phase 1
gate cases: matching/mismatched sets, equivalent ranges/order, incomplete or
unsupported output, unknown/conflicting links and an intentional exception. Tests
verify exact VLAN differences, evidence source IDs/line numbers, stable result IDs,
deterministic JSON, no invented edges, unknown coverage and no warning on a matching
pair. The exception tests also reject wrong links/rules/directions/sets/reasons.

Parser tests cover LF/CRLF, explicit none/all, duplicate/ranged VLAN normalization,
unsupported grammar, truncation, counts, pagination, controls, size/row bounds and
no raw input in safe error reasons. Topology tests cover reciprocal/one-sided links,
unresolved/ambiguous names, third-party conflicting claims, self-links, missing
provenance and input ordering. Rule tests check missing/unsorted/invalid values,
provenance prerequisites, empty versus unknown sets, exact differences and cancellation.

```text
go test -count=1 ./...
go test ./internal/adapters/ciscoios -run=^$ -fuzz=FuzzParsers -fuzztime=10s -parallel=2
go test ./internal/adapters/ciscoios -run=^$ -fuzz=FuzzVLANs -fuzztime=10s -parallel=2
```

The command-parser fuzzer starts with valid trunk and CDP fixtures as well as malformed
seeds. Both fuzzers assert normalization and size/rejection invariants without any
network activity. These are short robustness checks, not hardware or performance
claims. CI runs them on Linux alongside the existing configuration fuzzer and race check.

CLI smoke checks use the built executable for matching, mismatch, incomplete and
exception scenarios, including JSON provenance and assessment. A successful report
returns 0; unknown command/scenario syntax returns 2; output failures return 1.
Run `audit --offline list` to see all eleven scenarios. The demo uses embedded fixtures
and works independently of the current working directory. No real-device fixtures,
credentials, database or shell utilities are needed at runtime. Builds require the
pinned SSH/terminal Go modules, which may be downloaded before offline testing.

## Phase 3

See [history testing](HISTORY.md#integration-tests). The PostgreSQL integration test skips explicitly without NETDOCTOR_TEST_DATABASE_URL; offline unit tests never require a database. CI has a dedicated PostgreSQL service job. Actual local results are recorded in PROGRESS.md.


## Phase 4

See [controlled validation](PHASE4_VALIDATION.md) for the original phase results and [release verification](RELEASE.md) for subsequent Linux and race checks. Discovery and worker tests use synthetic inputs and owned loopback endpoints only.


## Connected dashboard integration

This opt-in test runs the embedded Go server on a temporary loopback port
with a fresh token and a one-time launch code. It verifies automatic login,
reload, replay rejection, an independent signed-out tab, demo access,
repeated disconnect and reconnect, sign-out and manual sign-in. It requires Node, the web dependencies, Chromium, a Go
race build toolchain and an isolated PostgreSQL database. Use a fresh database
ending in `_test` on numeric loopback with a migration-capable owner.
Set `NETDOCTOR_TEST_DATABASE_URL` privately using the [history connection
requirements](HISTORY.md). Never point the test at a development database.
It runs migrations and creates and removes a synthetic site.

Build the web bundle first. Use a Playwright-managed Chromium or set
`CHROME_PATH` to the installed browser executable. From the repository
root on Linux, run the following in Bash.

```bash
npm --prefix web ci
npm --prefix web run build
NULLTRACE_BROWSER_TEST=1 go test -race -tags dashboard -count=1 -v ./internal/storage -run '^TestConnectedDashboard$'
unset NETDOCTOR_TEST_DATABASE_URL
```

Confirm that `TestConnectedDashboard` reports PASS. Without the opt-in flag
it skips. With the flag set, a missing or unsafe database URL fails the
test. Add `SHOTS=1` to the test environment to retain the synthetic
`audit.html`, `audit.json` and `comparison.html` in a new ignored
`.cache/connected-<site UUID>/` directory.

The test moves the matching observations one hour earlier in memory and
leaves the original fixtures intact. The browser selects SW-B and verifies
that VLAN 30 disappeared. The test also saves and retrieves the two incident
examples through the storage service. It checks IF-001, IF-002 and the
ten-second counter deltas. The browser follows the finding to its evidence,
downloads both report formats and starts a stored audit. That audit must
retain the failing assessment without adding a fifth snapshot.
