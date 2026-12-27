# Progress

## 2026-12-27 Milestone 10 · Optional QR invitations

The standalone demo now uses the existing viewer service with explicit
opt-in. Added internal/team/setup.go and setup_test.go for private interface
selection and certificate requests. Updated internal/team/session.go and
view.go, internal/api/team.go, cmd/nulltrace/demo.go and demo_test.go,
web/src/Sharing.tsx, main.tsx and style.module.css. Added a setup smoke
check in scripts/package-rollback.mjs. Updated README, CHANGELOG and the
API, DECISIONS, ROADMAP, TEAM_VIEW, TESTING and PROGRESS documents.

Passed locally on Linux:

- Web build, format:check, test:ci (34 tests), test:browser and
  `node --test scripts/launcher.test.mjs` (7 tests).
- `go vet ./...`, `go test -count=1 ./...`, `go vet -tags dashboard ./...`,
  `go test -race -tags dashboard -count=1 ./...` and three seconds of
  FuzzDecode. The interrupted suite resumed at dashboard vet.
- `node scripts/package.mjs`, scripts/package-isolation.sh and
  scripts/package-rollback.mjs with the previous and candidate stages.
  The connected scripts/team-test.sh browser run passed on PostgreSQL 19.
- A local Playwright rehearsal with an ephemeral issuer and a pinned test
  viewer exercised the extracted Linux package. Requested a certificate,
  checked the port was closed, started sharing, decoded the QR image and
  matched the invitation. Verified approval gating, results and port
  closure on exit. No persistent trust or firewall changes.

Next, check native desktop launches and an actual trusted phone. No new
public release was created.

## 2026-12-27 Milestone 10 · Standalone browser demo

Dashboard-enabled executables open a synthetic local demo with no arguments
or with `demo`. The CLI-only build keeps its command requirement. Added
cmd/nulltrace/demo.go and demo_test.go, updated main.go, main_test.go and
launch.go, and added the standalone lifecycle and exit control to
web/src/main.tsx and style.module.css. See DECISIONS for the shutdown and
isolation model. Updated CHANGELOG, README, ROADMAP, TESTING and LAUNCHER.

Updated scripts/package.mjs, launcher-lifecycle.mjs, package-isolation.sh
and package-rollback.mjs. scripts/package-version.txt gives private stages
the development label `v0.1.1-dev`. The published archive was left intact.

```sh
source .tools/env.sh
export PLAYWRIGHT_BROWSERS_PATH="$PWD/.cache/browsers"
gofmt -l cmd/nulltrace
npm --prefix web run format:check
npm --prefix web run build
npm --prefix web run test:ci
npm --prefix web run test:browser
node --test scripts/launcher.test.mjs
go vet ./...
go test -count=1 ./...
go vet -tags dashboard ./...
go test -race -tags dashboard -count=1 ./...
go test ./internal/config -run='^$' -fuzz=FuzzDecode -fuzztime=3s -parallel=1
go build -trimpath -tags dashboard -o .cache/nulltrace-demo ./cmd/nulltrace
GOOS=windows GOARCH=amd64 go build -trimpath -tags dashboard -o .cache/nulltrace-demo.exe ./cmd/nulltrace
node scripts/package.mjs >.cache/m10-pack.log 2>&1
source .tools/pg-env.sh
export NULLTRACE_PG_BIN="$PGBIN"
unset PGBIN
stage=$(sed -n 's/^Verified private staging directory //p' .cache/m10-pack.log)
previous=$(sed -n 's/^Verified private staging directory //p' .cache/m7-old.log)
bash scripts/package-isolation.sh "$stage"
node scripts/package-rollback.mjs "$previous" "$stage"
git diff --check
GITLEAKS_PATH="$PWD/.tools/bin/gitleaks" node scripts/scan.mjs
```

Linux checks passed including 34 web tests, seven launcher tests, Go race
and fuzz smoke, browser regression, both archive builds, no-argument launch,
report export, listener shutdown, PostgreSQL 19 restart and rollback against
the previously staged b0dafc9 build. Checked demo handler origin, host and
instance rejection and tested idle expiry with a shortened timeout.

Extracted and verified the Linux development package separately in
`~/Documents/NULLTRACE-demo`. The local `node .cache/m10-open.mjs` harness
exercised both launch forms via the system xdg-open with a temporary browser
handler, followed the URL in headless Chromium, imported synthetic GNS3
wiring and exited. Next verify actual file manager launch on Linux and
Windows. Windows was cross-compiled only. No public release was made.
## 2026-12-27 First use from the public ZIP

Updated README.md, docs/EXPERIMENTAL.md, docs/LAUNCHER.md and
docs/DASHBOARD.md to give first-time users one path to the sample
dashboard, a guided investigation, an offline HTML report and steps
for stopping and reopening the demo. Moved Git setup to the contributor
section. Saved inventory remains a separate optional workflow.

Downloaded the public v0.1.0-experimental source ZIP and extracted it
with `unzip -q source.zip`. Used a fresh Linux home and npm cache with
the verified Node.js 26.15.0 Linux x64 distribution and bundled npm
11.21.3. No private toolchain setup script was sourced for this test.
In NULLTRACE-0.1.0-experimental ran `node --version`, `npm --version` and
`BROWSER=none NULLTRACE_DEMO_PORT=4174 node scripts/launcher.mjs demo`.
The port override kept the existing demo on 4173 available.

Headless Chromium opened Arcade Lab, stepped through the tour, opened
Allowed VLAN mismatch and downloaded nulltrace-demo-audit.html. After
Ctrl+C, offline Chromium opened the report and displayed DIST-01 and
SW-01. Checked local Markdown links, ran `git diff --check` and
`GITLEAKS_PATH="$PWD/.tools/bin/gitleaks" node scripts/scan.mjs`.
Windows shell instructions still need a manual walkthrough.

## 2026-12-27 Installation guide review

Updated README.md, docs/EXPERIMENTAL.md, docs/DASHBOARD.md and
docs/LAUNCHER.md. The guides separate the source launcher from the
downloaded executable, start with a passing offline example and explain
what happens when the executable is run without a command.

From a fresh GitHub clone on Linux with Node.js 26.15.0, ran
`BROWSER=none node scripts/launcher.mjs demo` and opened
`http://127.0.0.1:4173/?demo=1` in headless Chromium. Confirmed Arcade Lab
and the guided tour control, then stopped the preview. With PostgreSQL 19,
a disposable NULLTRACE_HOME and a test xdg-open handler, ran
`node scripts/launcher.mjs doctor`, `node scripts/launcher.mjs start`,
`node scripts/launcher.mjs status`, `node scripts/launcher.mjs stop` and
`node scripts/launcher.mjs backup`. Automatic login, same-tab reconnect
and backup verification passed.

Executed the Linux blocks in docs/EXPERIMENTAL.md with the public archive
and checksum file in a fresh folder. All hashes matched. The matching
audit reported PASS. The mismatch audit reported FAIL for VLAN 30.
Checked relative Markdown references and `git diff --check`. The revised
PowerShell commands were reviewed but not executed on Windows.

## 2026-12-27 Milestone 9 · Public prerelease

Published [v0.1.0-experimental](https://github.com/THRABDOU/NULLTRACE/releases/tag/v0.1.0-experimental)
after owner approval. The tag resolves to `b6f93200c60e6ad3b1dca08968fad127f077b9fd`.
[Windows, Ubuntu and PostgreSQL](https://github.com/THRABDOU/NULLTRACE/actions/runs/52070445092)
passed on that revision. A clean checkout of the tag passed the browser,
Go race, isolation and rollback checks. Both executables matched the
reviewed builds. GitHub reported matching digests for all three assets.

Updated README.md, CHANGELOG.md, docs/ROADMAP.md and docs/RELEASE.md
to point to the public downloads, installation steps and known limits.
Downloaded both public tarballs and SHA256SUMS, compared the manifest
with the local copy and ran `sha256sum -c SHA256SUMS` in the download
folder and each extracted folder. All passed. The Linux commands
`./nulltrace-linux-amd64 version` and
`./nulltrace-linux-amd64 audit --offline mismatch` returned the release
version and expected synthetic VLAN failure. Windows execution was
covered by the tagged revision's CI, not repeated on the Linux host.

Checked local Markdown references, ran `git diff --check` and
`GITLEAKS_PATH="$PWD/.tools/bin/gitleaks" node scripts/scan.mjs`.
The archives remain unsigned. Clean Windows desktop installation and
physical equipment validation remain outstanding.

## 2026-12-27 Milestone 9 · Experimental release preparation

Reviewed the release gates and outstanding limits. Added draft Windows and
Linux instructions in docs/EXPERIMENTAL.md, linked them from docs/ROADMAP.md
and included Team View in CHANGELOG.md. The proposed publication contains
two platform tarballs and a separate SHA256SUMS covering only those archives.

`git ls-remote origin refs/heads/main 'refs/tags/*'` showed main at
`c3477b35c8e8b6b8d9d86252172c30a2df10dcd9` and no tags.
`gh release list -R THRABDOU/NULLTRACE --limit 5` returned no releases.
The candidate changes since that revision are documentation and screenshots.
Recheck the exact revision in CI and obtain explicit approval before tagging
or publishing. Rebuild from the approved tag and regenerate archive hashes
from those exact files. Keep the full private staging manifest separate.

## 2026-12-27 Milestone 8 · Source rehearsal and documentation

Verified the [hosted run](https://github.com/THRABDOU/NULLTRACE/actions/runs/52067335194)
for `c3477b35c8e8b6b8d9d86252172c30a2df10dcd9`. All three jobs passed.
The corrected Windows package test completed the rollback rehearsal.
The following documentation changes are local and outside that run.

Updated README, docs/API.md and docs/DASHBOARD.md to lead with automatic
sign-in and distinguish manual API credentials. Updated docs/RELEASE.md
and docs/ROADMAP.md with tested configurations, evidence and outstanding
checks. Regenerated docs/examples/dashboard.png and phone.png from the
browser suite and inspected both for layout and synthetic content.

### Fresh clone on Kali Linux amd64

Sourced the local development toolchain before cloning. Used a new working
directory with the existing dependency caches and no generated assets.

```sh
git clone https://github.com/THRABDOU/NULLTRACE.git
cd NULLTRACE
git rev-parse HEAD
go mod download
go mod verify
mkdir -p bin
go build -trimpath -o bin/nulltrace ./cmd/nulltrace
./bin/nulltrace version
./bin/nulltrace audit --offline list
./bin/nulltrace audit --offline mismatch
./bin/nulltrace audit --offline incomplete --json >../incomplete.json
diff -q docs/examples/synthetic-incomplete.json ../incomplete.json
go run ./cmd/nulltrace config check config.example.json
go run ./cmd/nulltrace investigate --offline mismatch --input docs/examples/connectivity.json
go run ./cmd/nulltrace investigate --offline matching --input docs/examples/slow.json
npm --prefix web ci
npm --prefix web run build
npm --prefix web run test:ci
mkdir -p .cache
SHOTS=1 npm --prefix web run test:browser
go build -tags dashboard -trimpath -o bin/nulltrace-dashboard ./cmd/nulltrace
node scripts/package.mjs
BROWSER=none npm --prefix web run demo
```

The CLI returned the expected mismatch failure and identical incomplete
JSON. The incident commands, all 34 web tests, browser suite and staging
passed. Confirmed the standalone demo at 127.0.0.1:4173 and stopped it.
Vite reported module directive warnings during the successful build.

### Launcher and manual data tests

The local rehearsal wrapper used a disposable NULLTRACE_HOME, PostgreSQL
19 via NULLTRACE_PG_BIN and a temporary xdg-open handler to open the
one-time launch file in headless Chromium. Ran `./nulltrace.sh doctor`,
`./nulltrace.sh start`, `./nulltrace.sh status`, `./nulltrace.sh stop`
and `./nulltrace.sh backup`. The first test selected Disconnect as a button.
Correcting the selector to match the link and repeating with a new profile
confirmed sign-in, disconnect, same-tab reconnection and verified backup.

Separately ran `./bin/nulltrace-dashboard history migrate` on a disposable
cluster. Applied application grants and executed the Bash block in
[Verify saved history](../README.md#4-verify-saved-history) with the application
role. Confirmed a nonempty HTML export. Stopped both test setups. The
fresh clone had a clean Git status.

### Review

Ran `npm --prefix web audit`, `govulncheck -tags dashboard ./...` and
`gitleaks git --redact --no-banner` in the clone. No findings were reported.
The history scan covered 16 commits. Direct Go DNS resolution failed during
the binary checks. Retried `govulncheck -mode binary` on each staged binary
using a temporary loopback relay fetching the same vulnerability database
from vuln.go.dev over HTTPS with curl. Both reported no known vulnerabilities.

In the primary checkout ran `git diff --check`,
`GITLEAKS_PATH="$PWD/.tools/bin/gitleaks" node scripts/scan.mjs` and a
local Markdown file and heading reference check. Reviewed the updated
screenshots separately. No application or CI code changed.

Next, verify CI on the selected final revision and review the distribution
decision with the owner. No version, tag, upload or publication was authorized
by this rehearsal. Interactive desktop file handling, a toolchain-free
Windows machine and live device compatibility remain unverified.

## 2026-12-27 Milestone 7 · Browser timing

The first Windows run verified the dashboard and then timed out reading
a pending API response. Updated scripts/package-rollback.mjs to consume
each response within its five-second deadline before launching the browser.
Kept both timeout and content checks. Prettier passed. Repeated the
b0dafc9 rehearsal on Linux with a six-second delay before Chromium startup
using `CHROME_PATH="$PWD/.cache/m7-slow-browser" bash .cache/m7-native.sh`.
The delayed launch, dashboard check, restore and second database check
passed. Separate negative checks rejected a modified archive and identical
builds. Rerun both hosted platforms on the corrected revision.

## 2026-12-27 Milestone 7 · Isolation and rollback

Added scripts/package-isolation.sh and scripts/package-rollback.mjs.
Integrated rollback with scripts/launcher-lifecycle.mjs on GitHub Actions.
Updated README, CHANGELOG, ROADMAP, RELEASE and TESTING. Package design
is recorded in DECISIONS. No release tags or artifacts were published.

For each previous revision (`a81e4b5` and the CI baseline `b0dafc9`),
extracted trusted source using `git archive "$rev" | tar -x -C "$previous"`
in a fresh directory, then ran `npm --prefix web ci --prefer-offline --no-audit --no-fund`,
`npm --prefix web run build` and `node scripts/package.mjs` there.
Used the staging paths printed by both builds for the checks below.

```sh
source .tools/env.sh
source .tools/pg-env.sh
export NULLTRACE_PG_BIN="$PGBIN" PLAYWRIGHT_BROWSERS_PATH="$PWD/.cache/browsers"
bash -n scripts/package-isolation.sh
bash scripts/package-isolation.sh "$candidateStage"
node scripts/package-rollback.mjs "$previousStage" "$candidateStage"
GITHUB_ACTIONS=true node scripts/launcher-lifecycle.mjs "$previous"
web/node_modules/.bin/prettier --check scripts/{package,package-rollback,launcher-lifecycle}.mjs
node --test scripts/launcher.test.mjs
go vet -tags dashboard ./...
go test -race -tags dashboard -count=1 ./...
go test ./internal/config -run='^$' -fuzz=FuzzDecode -fuzztime=3s -parallel=1
git diff --check
GITLEAKS_PATH="$PWD/.tools/bin/gitleaks" node scripts/scan.mjs
```

Linux passed the empty-filesystem version and four offline checks.
PostgreSQL 19 rollback passed against both previous binaries. The first
fixture used invalid names containing spaces. After switching to hyphens,
the restored backup retained the first site and the upgraded database
retained both sites. The lifecycle run with b0dafc9 passed through reinstall.
The additional Chromium assertion then passed separately against b0dafc9,
including the demo and both saved site names. Formatting, launcher tests,
vet, race and fuzz checks passed.

Next check the pushed revision on hosted Windows and Linux. A hosted runner
with a restricted application search path does not verify every condition
on a clean desktop with no development tools installed.

## 2026-12-27 Milestone 7 · Private package staging

Pushed Milestone 6 to THRABDOU/NULLTRACE and verified
`refs/heads/main` at `d7fd0e42a16343bdac8539b193e2094adb59786c`
with `git ls-remote origin refs/heads/main`. The
[workflow](https://github.com/THRABDOU/NULLTRACE/actions/runs/52066125191)
covers that revision. The archive changes below are local.

Updated `scripts/package.mjs`, RELEASE, TESTING, DECISIONS and ROADMAP.
Built private Windows and Linux amd64 archives. Verified both extracted
file sets, contents and manifests. The Linux binary returned the expected
version and all four synthetic reports with only the extraction folder
on PATH. No binaries were published.

```sh
source .tools/env.sh
npm --prefix web run build
web/node_modules/.bin/prettier --check scripts/package.mjs
node scripts/package.mjs >.cache/m7-package.log 2>&1
source .tools/pg-env.sh
bash .cache/m7.sh
git diff --check
GITLEAKS_PATH="$PWD/.tools/bin/gitleaks" node scripts/scan.mjs
```

The local disposable test harness in `.cache/m7.sh` and
`.cache/m7-smoke.mjs` checked both Linux checksum manifests with
`sha256sum -c SHA256SUMS`, migrated a temporary PostgreSQL 19 database
and started the extracted executable under a separate application role.
Chromium loaded the embedded synthetic demo. An unauthenticated sites
request returned 401. The authenticated session created a synthetic site
and retrieved it after restarting the executable. PostgreSQL shut down
and the temporary cluster was removed. See the [manual rehearsal](RELEASE.md#clean-machine-and-rollback-rehearsal)
for equivalent steps without the local harness.

Next, repeat on clean Windows and Linux hosts and rehearse rollback
with a previous verified package and a restored database. Restricted
PATH testing on a development host covers only part of that work.

## 2026-12-27 Milestone 6 · Read-only LAN sharing

Implemented locally. The operator reviews the redacted preview, starts
HTTPS sharing, approves individual viewers and explicitly publishes
updates. Sharing is off by default. The demo stays local.

- Added `internal/team/{listener.go,session.go,session_test.go,view.go,viewer.html}`
  and `internal/api/team.go`. Updated `internal/api/{api.go,api_test.go,launch.go}`,
  `cmd/nulltrace/serve.go` and `scripts/launcher.mjs`.
- Added `web/src/Sharing.tsx`. Updated `web/src/{TeamPreview.tsx,LabWorkspace.tsx,main.tsx,model.ts,style.module.css}`,
  web package manifests, `web/notices.mjs` and THIRD_PARTY_NOTICES.md.
- Updated `web/{browser.mjs,connected.mjs}` and `internal/storage/dashboard_test.go`.
  Added `scripts/team-test.sh`. Updated README, SECURITY and the API,
  DECISIONS, ROADMAP, TEAM_VIEW and TESTING documents.

Local checks from the repository root

```sh
source .tools/env.sh
export PLAYWRIGHT_BROWSERS_PATH="$PWD/.cache/browsers"
npm --prefix web run format:check
npm --prefix web run test:ci
npm --prefix web run build
npm --prefix web run test:browser
node --test scripts/launcher.test.mjs
bash -n scripts/team-test.sh
gofmt -l internal/{api,team,storage} cmd/nulltrace
go vet -tags dashboard ./...
go test -race -tags dashboard -count=1 ./...
go test ./internal/config -run='^$' -fuzz=FuzzDecode -fuzztime=3s -parallel=1
go build -trimpath -tags dashboard -o .cache/sharing ./cmd/nulltrace
GOOS=windows GOARCH=amd64 go build -trimpath -tags dashboard -o .cache/sharing.exe ./cmd/nulltrace
git diff --check
GITLEAKS_PATH="$PWD/.tools/bin/gitleaks" node scripts/scan.mjs
```

The frontend suite passed 34 tests and the launcher passed seven.
Browser checks, Go vet, race tests, configuration fuzzing and both
builds passed.

For the authorized LAN run, `source .tools/pg-env.sh` and
`bash .cache/lan-run.sh` provisioned disposable PostgreSQL 19 and ran
`bash scripts/team-test.sh 192.168.1.40`. See [testing](TESTING.md#milestone-6--team-view)
for the reusable procedure. Two isolated browser contexts on the host
verified invitation reuse rejection, approval, published changes after
idle time, individual revocation, stop and operator disconnect. The
listener closed and zero test sites remained. A separate local QR
decode matched the copied invitation. Trust was limited to the test.

Next, validate a physical phone scan with a trusted IP certificate on
the intended subnet. Native Windows LAN operation remains unverified.

## 2026-12-26 Milestone 6 · Local Team View preview

Pushed the roadmap and completed Milestone 5 baseline to
`THRABDOU/NULLTRACE` on `main` and verified remote revision
`a81e4b5f0176faee458ef71ec06986be42bcb207`. Team View work follows that
revision locally. The private handoff stays untracked.

Added `web/src/team.ts`, `TeamPreview.tsx` and `team.test.ts` with entry
points in `main.tsx` and `LabWorkspace.tsx`. Updated `style.module.css`,
`web/browser.mjs`, `web/connected.mjs`, README, ROADMAP, TESTING,
DECISIONS and [Team View instructions](TEAM_VIEW.md).

```sh
source .tools/env.sh
export PLAYWRIGHT_BROWSERS_PATH="$PWD/.cache/browsers"
npm --prefix web run format:check
npm --prefix web run test:ci
npm --prefix web run build
npm --prefix web run test:browser
go vet -tags dashboard ./...
go test -race -count=1 -tags dashboard ./...
go build -trimpath -tags dashboard -o .cache/team-dashboard ./cmd/nulltrace
GOOS=windows GOARCH=amd64 go build -trimpath -tags dashboard -o .cache/team.exe ./cmd/nulltrace
go test ./internal/config -run='^$' -fuzz=FuzzDecode -fuzztime=3s -parallel=1
source .tools/pg-env.sh
bash .cache/timeline.sh
GITLEAKS_PATH="$PWD/.tools/bin/gitleaks" node scripts/scan.mjs
git diff --check
```

Local checks passed including 34 web tests, desktop and narrow Chromium
exports, and connected saved evidence on disposable PostgreSQL 19.
Windows was cross-built only. The preview and HTML expose topology shape
and check outcomes. No LAN access, session pairing or automatic updates
were enabled. Next, implement invitation expiry, replay protection and
per-viewer approval before enabling network access.

## 2026-12-26 Milestone 5 · Local performance baseline complete

Extended `internal/app/scale_test.go` with parser and ring workloads.
Added `internal/app/peak_linux_test.go`, `internal/storage/scale_test.go`,
`scripts/history-scale.sh`, `web/scale.mjs` and the web package scale
command. Cached layout and wiring calculations in `web/src/LabWorkspace.tsx`.
Updated README, TESTING, ROADMAP, PERFORMANCE and DECISIONS.

```sh
source .tools/env.sh
export PLAYWRIGHT_BROWSERS_PATH="$PWD/.cache/browsers"
go test ./internal/app -run TestScale
go test -c -o .cache/m5-peak ./internal/app
for n in 16 64 256 1024; do
  for run in 1 2 3; do NULLTRACE_PEAK_DEVICES=$n .cache/m5-peak -test.run='^TestAuditPeakRSS$' -test.v; done
done
go test ./internal/app -run='^$' -bench='Benchmark(ParseSwitch|RingAudit)$' -benchmem -benchtime=500ms -count=3
npm --prefix web run format:check
npm --prefix web run build
for i in 1 2 3; do npm --prefix web run test:scale; done
go build -trimpath -o bin/nulltrace ./cmd/nulltrace
node --test scripts/launcher.test.mjs
node scripts/labs.mjs --check
npm --prefix web run test:ci
npm --prefix web run test:browser
go vet -tags dashboard ./...
go test -race -count=1 -tags dashboard ./...
go build -trimpath -tags dashboard -o .cache/m5-dashboard ./cmd/nulltrace
GOOS=windows GOARCH=amd64 go build -trimpath -tags dashboard -o .cache/m5-dashboard.exe ./cmd/nulltrace
go test ./internal/config -run='^$' -fuzz=FuzzDecode -fuzztime=3s -parallel=1
source .tools/pg-env.sh
bash .cache/timeline.sh
export NULLTRACE_PG_BIN="$PGBIN"
unset PGBIN
for i in 1 2 3; do bash scripts/history-scale.sh; done
GITLEAKS_PATH="$PWD/.tools/bin/gitleaks" node scripts/scan.mjs
git diff --check
```

Local checks passed. The connected Chromium run used PostgreSQL 19 and
left zero sites. The separately enabled scale test passed on three fresh
clusters, each reaching 1,000 jobs and 2,000 snapshots. The partial ring
returned 512 unknown results. Windows was cross-built only. See
[performance results](PERFORMANCE.md) for medians, units, inputs and
limitations. No live network, hardware or appliance tests were performed.

The owner selected Team View and QR sharing for Milestone 6. Updated
the README and roadmap. Packaging, release verification and experimental
release now follow as Milestones 7–9. No release artifacts are included.

## 2026-12-26 Milestone 5 · Offline audit and worker baseline

Added benchmarks in `internal/app/scale_test.go` and
`internal/jobs/scale_test.go`. Updated `internal/audit/engine.go`,
`vlan.go`, `phase5.go` and `vlan_test.go` to index evidence once per
evaluation and test duplicate ordering. Updated ROADMAP, DECISIONS and
[PERFORMANCE](PERFORMANCE.md) with the environment and measurements.

```sh
source .tools/env.sh
go test ./internal/app ./internal/jobs -run='^$' -bench='Benchmark(OfflineAudit|SyntheticBatch|CancelBatch)$' -benchmem -benchtime=500ms -count=3
go test ./internal/app -run='^$' -bench='BenchmarkOfflineAudit/devices=1024$' -benchtime=3s -cpuprofile=.cache/m5.prof -o .cache/m5.test
go tool pprof -top -nodecount=8 .cache/m5.test .cache/m5.prof
go test ./internal/app -run='^$' -bench=BenchmarkOfflineAudit -benchmem -benchtime=500ms -count=3
go test -race ./internal/app ./internal/jobs -run=TestScaleInventory -bench='Benchmark(CancelBatch|SyntheticBatch)$' -benchtime=1x
go build -trimpath -o bin/nulltrace ./cmd/nulltrace
node scripts/labs.mjs --check
go vet -tags dashboard ./...
go test -race -count=1 -tags dashboard ./...
go build -trimpath -tags dashboard -o .cache/m5-dashboard ./cmd/nulltrace
go test ./internal/config -run='^$' -fuzz=FuzzDecode -fuzztime=3s -parallel=1
git diff --check
GOOS=windows GOARCH=amd64 go build -trimpath -tags dashboard -o .cache/m5-dashboard.exe ./cmd/nulltrace
source .tools/pg-env.sh
bash .cache/timeline.sh
```

The first benchmark and profile preceded the index. The 1,024-device
median dropped from 64.726 to 7.442 ms. Allocations rose by 3.4% in
bytes per audit. The local checks passed, including exact comparisons
against eleven training reports, a Windows cross-build and the connected
Chromium run with disposable PostgreSQL 19. The worker measurements simulate
delay without network access. No device limits have been established.

Milestone 4 was published through 03180e0. Its browser follow-up passed
twice locally. One additional repeat was interrupted with exit 143.
Next, measure disposable PostgreSQL history growth and dashboard latency.

## 2026-12-26 Milestone 4 · Browser retry timing

The hosted Linux browser check for 7c34e21 lost the retry button when
an active job refreshed during the click. In `web/browser.mjs` the mock
now starts polling on report retry. Returning from GNS3 already reloads
the workspace. Exercise manual refresh after the retry succeeds.
Local `npm --prefix web run format:check` and
`npm --prefix web run test:browser` passed with cached Chromium.
The [hosted rerun](https://github.com/THRABDOU/NULLTRACE/actions/runs/52011385791)
passed on Linux, Windows and PostgreSQL. No production behavior changed.

## 2026-12-26 GNS3 layouts and compact controls

Updated web/src/LabWorkspace.tsx, style.module.css, projectLabs.json,
web/browser.mjs, README, THIRD_PARTY_NOTICES.md, GNS3 and DECISIONS.
Verified four original project files against their Git blob IDs.
Imported the originals in Chromium and compared 20 endpoint pairs with
the bundled layouts. All matched. Checked 1366, 1024, 390 and 360 pixel
widths without page overflow. Chromium, 31 web tests, formatting, vet,
race tests and the embedded build passed.

```sh
source .tools/env.sh
export PLAYWRIGHT_BROWSERS_PATH="$PWD/.cache/browsers"
npm --prefix web run build
npm --prefix web run test:browser
npm --prefix web run test:ci
npm --prefix web run format:check
(cd web && node --input-type=module <../.cache/ui-check.txt)
go vet -tags dashboard ./...
go test -race -tags dashboard ./...
go build -trimpath -tags dashboard -o .cache/gns-dashboard ./cmd/nulltrace
```

The one-off import check used local cached files. The browser suite covers
all four packaged examples. These layouts have no corresponding capture
data. Live controller and appliance validation remains the next step.

## 2026-12-26 Milestone 4 · GNS3 lab review

Added the fixed read-only adapter and tests in `internal/gns3` and
`internal/api`, configured through `cmd/nulltrace/serve.go` and
`scripts/launcher.mjs`. Added `web/src/LabWorkspace.tsx`, `gns3.ts` and
`gns3.test.ts`, plus navigation, API errors and styles in `main.tsx`,
`model.ts` and `style.module.css`. Extended `web/browser.mjs` and
`web/connected.mjs`. Updated README, changelog, API, decisions, roadmap
and [GNS3 instructions](GNS3.md).

```sh
source .tools/env.sh
export PLAYWRIGHT_BROWSERS_PATH="$PWD/.cache/browsers"
gofmt -w internal/gns3/*.go internal/api/{api,api_test,gns3}.go cmd/nulltrace/serve.go
npm --prefix web run format:check
npm --prefix web run test:ci
npm --prefix web run build
npm --prefix web run test:browser
go build -trimpath -o bin/nulltrace ./cmd/nulltrace
node scripts/labs.mjs --check
node --test scripts/{launcher,validate}.test.mjs
node scripts/validate.mjs --synthetic
go vet -tags dashboard ./...
go test -race -count=1 -tags dashboard ./...
go test ./internal/config -run='^$' -fuzz=FuzzDecode -fuzztime=3s -parallel=1
go build -trimpath -tags dashboard -o .cache/gns-dashboard ./cmd/nulltrace
GOOS=windows GOARCH=amd64 go build -trimpath -tags dashboard -o .cache/gns.exe ./cmd/nulltrace
GITLEAKS_PATH="$PWD/.tools/bin/gitleaks" node scripts/scan.mjs
git diff --check
source .tools/pg-env.sh
bash .cache/timeline.sh
```

Checks passed locally. 31 web tests, 13 launcher and scoring tests, 11
synthetic scenarios and 22 scored outcomes including 12 unknowns.
Chromium covered keyboard navigation, mobile width, imports, failed import
recovery, history, mocked controller refresh and HTML export. The local
disposable PostgreSQL 19.0 harness ran the storage tests with
`NULLTRACE_BROWSER_TEST=1` and a temporary test database. The connected
test matched an imported pair to a saved VLAN mismatch and exported it.
The harness shut down with zero remaining sites. Windows was cross-built
only. Gitleaks reported no matches in text files. Existing screenshots
are outside the text scan.

Next, validate authorized GNS3 versions and images against independent
labels. Controller tests used loopback mocks. No live controller,
appliance or physical switch was verified. Wiring history is tab-local.

## 2026-12-26 Milestone 4 · Grouped offline results

Updated `scripts/validate.mjs`, `scripts/validate.test.mjs`,
`docs/VALIDATION.md` and `scripts/labs.mjs`. The existing CI command runs both the scorer tests and synthetic baseline through `--check`. Optional case aliases
separate results by model, firmware and conditions. Cases are grouped after
matching all rows so a missing result cannot improve a group's coverage.
Only synthetic checks are configured for hosted CI.

```sh
source .tools/env.sh
go build -trimpath -o bin/nulltrace ./cmd/nulltrace
node scripts/labs.mjs --check
node --test scripts/validate.test.mjs
node scripts/validate.mjs --synthetic
npm --prefix web run format:check
go vet -tags dashboard ./...
go test -race -count=1 -tags dashboard ./...
go test ./internal/config -run='^$' -fuzz=FuzzDecode -fuzztime=3s -parallel=1
git diff --check
```

Six scorer tests passed. The synthetic baseline still matched all 22
comparisons. A temporary three-file run using `--cases` returned 0 for a
match, 1 for a missing result and 2 for a missing case record. No independent
evidence was available. Next score independently reviewed aliases from an
authorized case set. Hosted workflow changes await publication.

## 2026-12-26 Milestone 4 · Controlled validation started

Following the Milestone 3 push at `ac1c5bf`, added `scripts/validate.mjs`,
`scripts/validate.test.mjs` and [the controlled validation guide](VALIDATION.md).
Updated the roadmap and decisions. Further Milestone 2 and 3 validation is
deferred at the owner's request.

```sh
source .tools/env.sh
go build -trimpath -o bin/nulltrace ./cmd/nulltrace
node scripts/labs.mjs --check
node --test scripts/validate.test.mjs
node scripts/validate.mjs --synthetic
npm --prefix web run format:check
go vet -tags dashboard ./...
go test -count=1 -race -tags dashboard ./...
go test ./internal/config -run='^$' -fuzz=FuzzDecode -fuzztime=3s -parallel=1
git diff --check
```

Eleven synthetic scenarios yielded 22 comparisons, including 12 unknowns,
one exception and nine binary decisions. A no-link scenario was checked
separately. All expected outcomes matched. Four scorer tests passed.
Temporary paired JSON files produced exit codes 0, 1 and 2 for matching,
mismatched and duplicate records respectively. The fixture outputs were
visible during development. These checks provide no independent evidence
of hardware accuracy. Next obtain authorized, independently labeled pairs
and record the model, firmware and evidence conditions privately. No live
devices were contacted.

## 2026-12-26 Milestone 3 · Session revocation and verified backups

Deferred remaining Milestone 2 validation at the owner's request. Changed
`internal/api/launch.go` and its test, `web/src/main.tsx`, `web/connected.mjs`,
the launcher, launcher tests and lifecycle script. Added `scripts/backup.mjs`.
Updated README, API, decisions, history, launcher, roadmap and database setup
guides. No operator profile was changed.

```sh
source .tools/env.sh
npm --prefix web audit --json --fetch-retries=1
.tools/bin/govulncheck -tags dashboard ./...
go test -race -count=1 ./internal/api
npm --prefix web run build
npm --prefix web run format:check
npm --prefix web run test:ci
node --test scripts/launcher.test.mjs
(source .tools/pg-env.sh && bash .cache/timeline.sh)
go vet -tags dashboard ./...
go test -race -tags dashboard -count=1 ./...
go test ./internal/config -run='^$' -fuzz=FuzzDecode -fuzztime=3s -parallel=1
go build -trimpath -tags dashboard -o .cache/m3-dashboard ./cmd/nulltrace
# Clean working-tree export alongside b0dafc9, with matching server tools
node scripts/launcher-lifecycle.mjs ../previous
git diff --check
```

The npm and Go scans reported no known vulnerabilities. Linux checks passed
including seven launcher tests, 16 web tests, the connected Chromium test
with both confirmed and interrupted sign-out, and disposable PostgreSQL
18.7 and 19.0 upgrade and backup rehearsals. Both verified saved site,
job, snapshot and incident rows and reduced role permissions. The 19 run
also checked archive permissions, refusal of group-readable credentials,
scratch database removal and backup survival after uninstall.

Next review exported fields and Windows file ACLs, exercise clean-host
recovery and decide how to handle interrupted backup cleanup. Existing
profiles require an explicit update to receive narrower grants.

## 2026-12-26 Milestone 2 · Dashboard usability

[Milestone 1 CI](https://github.com/THRABDOU/NULLTRACE/actions/runs/51961383875)
passed on Windows, Ubuntu and PostgreSQL at ee93a47. Windows used the fixed
supervisor for the previous application build.

Changed `web/src/main.tsx`, `Work.tsx`, `Evidence.tsx`, `Snapshots.tsx` and
`style.module.css`, plus `web/browser.mjs`, README and the roadmap.
An empty site now leads to inventory setup. Empty lists and partial results
previously looked like unsuccessful searches. Job details retained an old
running state after cancellation. The snapshot form selected equal times
when the two newest captures tied, even with an earlier capture available.
Closing Add site with Escape lost keyboard focus. Browser checks now cover
each path, including a delayed cancellation and missing source observations.

```sh
source .tools/env.sh
export PLAYWRIGHT_BROWSERS_PATH="$PWD/.cache/browsers"
npm --prefix web run build
npm --prefix web run format:check
npm --prefix web run test:ci
npm --prefix web run test:browser
go vet -tags dashboard ./...
go test -tags dashboard -race -count=1 ./...
go build -trimpath -tags dashboard -o .cache/m2-dashboard ./cmd/nulltrace
go test ./internal/config -run='^$' -fuzz=FuzzDecode -fuzztime=3s -parallel=1
(source .tools/pg-env.sh && bash .cache/timeline.sh)
git diff --check
```

Passed locally on Linux, including 16 web unit tests, Chromium at 390px
with reduced motion, offline A4 PDF generation for both HTML exports,
and a separate connected Chromium run against disposable PostgreSQL 19.
The browser suite used mocked responses for cancellation and missing
evidence. The local timeline harness runs the storage integration tests
with NULLTRACE_BROWSER_TEST enabled. Next verify cancellation with a real
worker and review printed page breaks. No live devices were contacted.

## 2026-12-26 Milestone 1 · Windows PostgreSQL startup

[Run 51960255254](https://github.com/THRABDOU/NULLTRACE/actions/runs/51960255254)
passed Ubuntu and PostgreSQL. The Node pin fixed the Windows prerequisite
failure. The baseline launcher then timed out during first startup with
PostgreSQL still running. Changed `scripts/launcher.mjs` to use a regular
control log and bounded pg_ctl waits. Updated the lifecycle harness to
preserve startup errors. The workflow and testing guide use the fixed
supervisor for both Windows application versions. Ubuntu retains the
original baseline. All six checks passed with `node --test scripts/launcher.test.mjs`.
The local Linux lifecycle rerun exposed a missing output check for inherited
streams in the test harness. After correcting that check,
`node scripts/launcher-lifecycle.mjs ../previous` passed on PostgreSQL 18.7.

## 2026-12-26 Milestone 1 · Network-enabled verification

After restoring network access, all six launcher tests, the uncached Go
race suite, 16 web tests, formatting and the source secret scan passed.
The [previous workflow](https://github.com/THRABDOU/NULLTRACE/actions/runs/49368723300)
passed on Ubuntu and PostgreSQL. Windows stopped at the PowerShell Node.js 24 minimum before running
the launcher tests. Pinned Node.js 26.15.0 in both baseline jobs using
actions/setup-node v6.5.0. Native validation is pending.

From clean source exports, the Linux lifecycle test upgraded the launcher
from `b0dafc9` to the working tree on PostgreSQL 18.7 and 19.0 separately.
Both retained a saved job and site through update, restart, recovery with
only the database running, uninstall and reinstall. The browser opener
was a test stub. Each run used a fresh temporary store and cached packages.

```sh
source .tools/env.sh
node --test scripts/launcher.test.mjs
go test -race -count=1 -tags dashboard ./...
npm --prefix web run format:check
npm --prefix web run test:ci
GITLEAKS_PATH="$PWD/.tools/bin/gitleaks" node scripts/scan.mjs
# From the current export with NULLTRACE_PG_BIN set for each installation
node scripts/launcher-lifecycle.mjs ../previous
```

## 2026-12-26 Milestone 1 · Diagnostics and upgrade tests

Updated both launcher wrappers, `scripts/launcher.mjs` and
`scripts/launcher.test.mjs` for grouped diagnostics, version checks and
permission errors. Added `scripts/upgrade-history.mjs` and
`scripts/launcher-lifecycle.mjs`, extended `.github/workflows/ci.yml`
and updated the launcher, testing and decision guides.

The three SQL runs preserved a synthetic site, job report and incident on
PostgreSQL 17.12, 18.7 and 19.0. A mixed 18/19 tools directory was rejected.
Both new diagnostic tests, formatting, vet, cross-compilation, configuration
fuzzing and the restricted race run passed.

```sh
source .tools/env.sh
NULLTRACE_PG_BIN="$PWD/.tools/pg17sid/usr/lib/postgresql/17/bin" node scripts/upgrade-history.mjs
NULLTRACE_PG_BIN=/usr/lib/postgresql/18/bin node scripts/upgrade-history.mjs
(source .tools/pg-env.sh && NULLTRACE_PG_BIN="$PGBIN" node scripts/upgrade-history.mjs)
node --test --test-isolation=none --test-name-pattern=doctor scripts/launcher.test.mjs
node web/node_modules/prettier/bin/prettier.cjs --check scripts/*.mjs
go vet -tags dashboard ./...
GOOS=windows GOARCH=amd64 go build -trimpath -tags dashboard -o .cache/m1test/dec26.exe ./cmd/nulltrace
go test -count=1 -race -tags dashboard -skip '^(TestLoopbackHTTP|TestEmbeddedDashboard|TestLoopbackTCPAndHybridInventory|TestSSHCollection|TestSSHFailures)$' ./...
go test ./internal/config -run='^$' -fuzz=FuzzDecode -fuzztime=3s -parallel=1
git diff --check
```

The session denied local sockets. `./nulltrace.sh doctor` reported both
listener restrictions. The full `node --test scripts/launcher.test.mjs`
and `go test -count=1 -tags dashboard ./...` could not pass here.
GitHub access was unavailable. Next verify the native Linux and Windows
workflow results and check browser handoff and profile permissions on a
Windows desktop. Milestone 1 remains open.

## 2026-12-14 Milestone 1 · Desktop launcher in progress

Added `nulltrace.sh`, `nulltrace.ps1`, `scripts/launcher.mjs` and
`scripts/launcher.test.mjs`. Updated `cmd/nulltrace/serve.go` for supervised
shutdown, the CI workflow for launcher checks, README and the API, launcher,
roadmap and decisions guides. See [desktop setup](LAUNCHER.md).

On Kali x86-64, exported the working source without developer tools,
dependencies or build output. Used populated dependency caches, Node 26.15.0,
npm 12.2.3 and Go 1.27.5. Local disposable harnesses used ports 28945–28947
and a test opener that passed the private file to headless Chromium.

```sh
source .tools/env.sh
gofmt -l cmd/nulltrace/serve.go
go test ./...
go vet ./...
go test -race -tags dashboard ./...
go vet -tags dashboard ./...
GOOS=windows GOARCH=amd64 go build -trimpath -tags dashboard -o .cache/m1test/windows.exe ./cmd/nulltrace
node --test scripts/launcher.test.mjs
npm --prefix web run format:check
npm --prefix web run test:ci
git diff --check
```

These passed, including four launcher checks and 16 web tests. The local
harness commands below depend on ignored machine-specific fixtures.

```sh
bash .cache/m1demo.sh
bash .cache/m1life.sh
(source .tools/pg-env.sh && export NULLTRACE_PG_BIN="$PGBIN" && unset PGBIN && bash .cache/m1life19.sh)
```

The demo rendered the VLAN mismatch with PostgreSQL discovery disabled.
The first browser assertion targeted a hidden select option and was corrected
to check the visible finding. On PostgreSQL 18.7 and 19.0, ran
`./nulltrace.sh start` twice, tested sign-in and reconnect, ran
`./nulltrace.sh restart` before and after forcibly interrupting the disposable
supervisor, then ran `stop`, `update`, `stop`, `uninstall`, `start` and `stop`.
A synthetic site persisted throughout. Update reused the current schema.
Explicitly selecting 19 tools for the 18 store failed safely. An occupied
8080 blocked startup without disturbing the existing service.

Next verify the PowerShell wrapper, private storage permissions, browser
handoff and full lifecycle on native Windows. PowerShell was unavailable
here. Cross-compilation passed. A real older-release upgrade, fresh network
downloads and interactive desktop browser handling remain unverified.

## 2026-12-14 Documentation and validation update

Added the roadmap, documented installation and saved history, corrected
database privileges and fixture timing, and distinguished historical
release gates from current source availability. See [release status](RELEASE.md).

Kali x86-64 container checks covered the synthetic CLI, web build, browser
demo, race tests, disposable PostgreSQL and backup restoration. These
checks do not establish physical device compatibility. A separate local
development build exercised automatic sign-in, one-click reconnect and
chronological comparison in Chromium. Those implementation changes are
outside this documentation update.

Reviewed the destination with `git remote get-url --push origin` and
`git ls-remote --symref origin HEAD`. Checked Markdown references, staged
paths, whitespace and secrets. Next milestone is a clean-machine install
and recovery rehearsal on Windows and Linux.

## 2026-12-14 One-click reconnect

Updated internal/api/{api,launch,launch_test}.go, web/src/main.tsx,
web/src/style.module.css and web/connected.mjs. Documented Disconnect
and Sign out in README.md, SECURITY.md and docs/{API,DASHBOARD,TESTING,
DECISIONS}.md. The API now rotates an automatic session on disconnect
and rejects reuse of both the previous bearer and the reconnect grant.
Manual sign-in supports reconnect in memory. No schema changes.

```bash
source .tools/env.sh
npm --prefix web run build
go build -tags dashboard -trimpath -o bin/nulltrace-dashboard ./cmd/nulltrace
go test -race -tags dashboard -count=1 ./internal/api
(source .tools/pg-env.sh && bash .cache/timeline.sh)
npm --prefix web run format:check
npm --prefix web run test:ci
PLAYWRIGHT_BROWSERS_PATH="$PWD/.cache/browsers" npm --prefix web run test:browser
go vet -tags dashboard ./...
go test -tags dashboard ./...
git diff --check
```

The API race tests and four disposable PostgreSQL 19 integrations passed.
Headless Chromium verified two reconnect cycles, refresh while disconnected,
Sign out, manual reconnect and the synthetic demo. No test sites remained.
The rebuilt binary needs a desktop restart to replace the running process.

## 2026-12-14 Automatic desktop sign-in

Updated cmd/nulltrace (main, serve and launch), internal/api (api and
launch), web build-tag files, web/src/main.tsx and model.ts. The tagged
server opens the desktop dashboard automatically without a configured
operator token. Explicit --open also works with a supplied token. A launch
file carries a random code that expires after one minute and can be used
once. Separate browser credentials survive tab reload and are revoked on
Disconnect. Manual API clients and synthetic demo mode remain available.
See README.md, SECURITY.md, docs/API.md, docs/DASHBOARD.md, docs/TESTING.md
and docs/DECISIONS.md. Updated the ignored Kali launcher and local guide.

Added internal/api/launch_test.go and extended internal/storage/dashboard_test.go
and web/connected.mjs. The first browser test needed an explicit Playwright
context for the second tab. Corrected the harness and reran successfully.
Commands from the project root with local disposable helpers:

```bash
source .tools/env.sh
npm --prefix web run build
go build -tags dashboard -trimpath -o bin/nulltrace-dashboard ./cmd/nulltrace
go vet ./...
go vet -tags dashboard ./...
go test -count=1 ./...
go test -race -tags dashboard -count=1 ./...
go build -trimpath -o bin/nulltrace ./cmd/nulltrace
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -tags dashboard -o .cache/auto-test/windows.exe ./cmd/nulltrace
npm --prefix web run format:check
npm --prefix web run test:ci
PLAYWRIGHT_BROWSERS_PATH="$PWD/.cache/browsers" npm --prefix web run test:browser
node scripts/labs.mjs --check
(source .tools/pg-env.sh && bash .cache/auto-test/run.sh)
(source .tools/pg-env.sh && bash .cache/timeline.sh)
bash .cache/auto-test/launcher.sh
git diff --check
```

Go checks, 16 Vitest tests, 11 labs, demo browser and all four PostgreSQL
integration tests passed. Verified a start and restart with a disposable
cluster and a test desktop opener that passed the actual private HTML file
to headless Chromium. Confirmed token-free sign-in, refresh, replay rejection,
independent tab, demo, logout and file removal. No live devices. Windows was
cross-compiled only. Native desktop file associations remain unverified.
The existing workstation process was left running pending a desktop restart.

## 2026-12-14 Connected synthetic workflow and README

Revised README.md for fresh installations, local Kali operation, evidence
interpretation, examples, backup limits and troubleshooting. Updated
CONTRIBUTING.md and docs/TESTING.md. Checked local README paths and anchors.
Ran the exact Bash site, capture and export example on a fresh local
PostgreSQL 19 development database with the restricted role and verified
VLAN-001 in the HTML. The example uses a subshell and prevents overwrites.

Added internal/storage/dashboard_test.go and web/connected.mjs. The opt-in
test uses a disposable database, no live access, a random token on stdin,
and matching observations shifted back an hour in memory. No changes to
production code, migrations or original synthetic fixtures. The initial
browser selectors assumed the demo title and a plain device label. Updated
the test to use the connected finding summary and actual device option.

Commands from the repository root on Kali x86-64 with the local toolchain:

```bash
source .tools/env.sh
gofmt -l internal/storage/dashboard_test.go
go vet ./...
go vet -tags dashboard ./...
go test -count=1 ./...
go test -count=1 -tags dashboard ./...
npm --prefix web run format:check
npm --prefix web run test:ci
npm --prefix web run build
node scripts/labs.mjs --check
go build -trimpath -tags dashboard -o bin/nulltrace-dashboard ./cmd/nulltrace
export PLAYWRIGHT_BROWSERS_PATH="$PWD/.cache/browsers"
npm --prefix web run test:browser
(source .tools/pg-env.sh && bash .cache/readme-check.sh)
(source .tools/pg-env.sh && SHOTS=1 bash .cache/timeline.sh)
node .cache/print-check.mjs .cache/connected-*/*.html
git diff --check
```

The ignored timeline helper created an isolated PostgreSQL 19.0 cluster
and set NETDOCTOR_TEST_DATABASE_URL, NULLTRACE_BROWSER_TEST=1 and the local
browser path for `go test -race -tags dashboard -count=1 -v ./internal/storage`.
All four integration tests passed. Zero sites remained after cleanup.
SW-B lost VLAN 30 in the comparison. The saved connectivity and slow cases
returned IF-001 and IF-002 respectively, with five new ingress errors,
two drops and 60% average utilization over ten seconds in the slow case.
The stored re-audit reproduced FAIL and left four snapshots. Both downloaded
HTML files opened offline and printed to PDF. Original JSON preserved the
source job and synthetic assessment.

Go suites, vet, formatting, 16 Vitest tests, 11 lab cases, browser checks
and the tagged build passed. Two known Lucide directive warnings remain.
The persistent services were restarted separately with the rebuilt binary.
No live equipment, Windows or Compose verification. Next candidate is
repeating this connected test under Windows or hosted CI.

## 2026-12-14 Persistent Kali development database

Verified Go 1.27.5 against go.dev and the 12 go.mod entries against
proxy.golang.org. Installed checksum-verified Node 26.15.0 LTS and npm
12.2.3 locally. Updated pgerrcode and puddle in go.mod/go.sum, Vite,
Prettier and React types in web/package.json and its lockfile. Updated
THIRD_PARTY_NOTICES.md, README.md, docs/HISTORY.md and docs/SETUP_DATABASE.md.
No application logic or schema changes. Local tools, helpers, logs, credentials,
cluster and backup are ignored and specific to this workspace.

Commands from this workspace (IPv4 helpers forwarded HTTPS downloads to
the official Go proxy, checksum and vulnerability services after network
errors, preserving module verification):

```bash
source .tools/env.sh
python3 .cache/goipv4.py go get github.com/jackc/puddle/v2@v2.2.4 github.com/jackc/pgerrcode@v0.0.0-20250907135507-afb5586c32a6
go mod verify
npm --prefix web install --prefer-offline --save-dev --save-exact --no-fund --no-audit vite@8.4.3 prettier@3.10.3
npm --prefix web install -D -E @types/react@19.3.4 --prefer-offline --no-fund --no-audit --fetch-retries=1
npm --prefix web ci --offline --no-fund --no-audit
npm --prefix web run format:check
npm --prefix web run test:ci
npm --prefix web run build
npm --prefix web audit
npm --prefix web outdated --fetch-retries=1
go vet ./...
go vet -tags dashboard ./...
GOPROXY=off go test -count=1 ./...
go build -trimpath -o bin/nulltrace ./cmd/nulltrace
node scripts/labs.mjs --check
go build -trimpath -tags dashboard -o bin/nulltrace-dashboard ./cmd/nulltrace
go test -race -count=1 -tags dashboard ./...
python3 .cache/vuln4.py
PLAYWRIGHT_BROWSERS_PATH="$PWD/.cache/browsers" npm --prefix web run test:browser
(source .tools/pg-env.sh && bash .cache/pgcheck.sh)
```

All 13 tested Go packages, 16 dashboard tests, 11 labs, browser and three
PostgreSQL integration tests passed. npm outdated returned no direct updates.
npm audit and govulncheck 1.11.0 found no vulnerabilities. Two known Lucide
directive warnings remain. No Windows, Compose or live network testing.

Verified PGDG sid metadata signature and SHA-256 for PostgreSQL 19.0 server,
client and libpq. Extracted locally with dpkg-deb. Ran .tools/dev init once,
then .tools/dev start. The launcher uses a private cluster on loopback port
55439 and dashboard port 8080. Migration role login disabled after schema
version 4. Runtime credentials and rotating token are mode 0600. No autostart.
The first CLI import rejected an ambient PGBIN variable. Unset it for CLI
commands and retained the guard. Imported a synthetic site, recorded matching
and mismatch and compared snapshot list JSON with cmp after service restarts.

```bash
d="$PWD/data/local19"
source .tools/pg-env.sh
"$PGBIN/pg_dump" -h "$d" -p 55439 -Fc -f backups/initial19.dump nulltrace_dev
"$PGBIN/createdb" -h "$d" -p 55439 -O migrator restore_check
"$PGBIN/pg_restore" -h "$d" -p 55439 --exit-on-error -d restore_check backups/initial19.dump
```

Verified one site, two jobs and four snapshots in restore_check, then removed
that temporary DB. The first interrupted session required crash recovery.
Changed the local stop command to work across process namespaces. Verified
.tools/dev stop, .tools/dev start and .tools/dev status, a clean shutdown,
identical snapshots, token rotation and authenticated browser access.
The initial dump is a point-in-time copy. No scheduled backups configured.
Next check is a synthetic comparison with distinct observation times.

## 2026-12-14 PostgreSQL validation on Kali x86_64

Used isolated, unprivileged loopback clusters with SCRAM, separate
nulltrace_test and nulltrace_dev databases, and distinct migration and
application roles. PostgreSQL 18.7 was installed. For the 17.12 baseline,
the trixie build required unavailable ICU and XML libraries. Verified the
PGDG sid InRelease signature with gpgv, checked the package index and deb
SHA-256 hashes, then extracted 17.12-1.pgdg+3 locally using dpkg-deb -x.
No system packages or existing clusters changed.

Commands from the repository root with local, ignored validation helpers
(.cache/pgcheck.sh and .cache/connected.mjs, not part of a fresh checkout):

```bash
PGBIN="$PWD/.tools/pg17sid/usr/lib/postgresql/17/bin" bash .cache/pgcheck.sh > .cache/pg17.log 2>&1
bash .cache/pgcheck.sh > .cache/pg18-final.log 2>&1
# Inside each isolated run with the dedicated test URL set
CGO_ENABLED=1 go test -race -count=1 -v ./internal/storage
# After both runs
for log in .cache/pg17.log .cache/pg18-final.log; do
  d=$(grep '^\.cache' "$log")
  cmp "$d/incident.json" "$d/read.json"
done
git diff --check
```

Both versions passed TestAPIIntegration, TestExecutionIntegration and
TestPostgresIntegration without skips, including cancellation, recovery,
site isolation and derived audits. Two migration runs per development DB
left version 4 clean. The restricted application role imported a synthetic
site and recorded matching and mismatch. Four snapshots persisted through
restart. The CLI showed VLAN 30 removed in the specified comparison order.
HTML and JSON report exports succeeded. Saved incident readback matched
byte for byte. The embedded dashboard passed health, login, catalog and
snapshot checks in headless Chromium. Initial browser assertions missed
the heading cursor and expected a visible native option. Updated the local
harness to select sw-b and verify the equal-time comparison guard.

Corrected incident grants in docs/SETUP_DATABASE.md, schema and fixture
timing in docs/HISTORY.md and the scenario count in docs/TESTING.md.
No application changes. Stopped and removed the temporary clusters.
Next optional check is a connected dashboard comparison using synthetic
captures with distinct observation times. Compose and live targets untested.

## 2026-12-14 Kali container validation

Network access restored for dependency downloads. Verified GitHub HEAD with
`git ls-remote https://github.com/THRABDOU/NULLTRACE.git HEAD`. Cloned into
a temporary directory, verified 61fa385656d0f4ef47fa603a00b1cd29435f6936
and compared the extracted tree before moving the clone's Git metadata
into it. Only the progress log differed among tracked files. Local HANDOFF.md
remains untracked. No application or dependency manifest edits.

Ran `bash nulltrace-check.sh` from Documents. The script and ignored
`.cache/validation.uK8IFy` trace contain the command sequence. Used
project-local Go 1.27.5 and Node 24.12.0 with npm 11.6.2, verified both
archives against upstream checksums. Reproduce from the repository root
after `source .tools/env.sh` with the following commands.

```bash
go mod download
go mod verify
git ls-files -z '*.go' | xargs -0 -r gofmt -l
go vet ./...
GOPROXY=off go test -count=1 ./...
go build -trimpath -o bin/nulltrace ./cmd/nulltrace
./bin/nulltrace version
./bin/nulltrace config check config.example.json
./bin/nulltrace audit --offline list
for s in matching mismatch incomplete exception; do
  ./bin/nulltrace audit --offline "$s" --json > ".cache/$s.json"
done
./bin/nulltrace investigate --offline mismatch --input docs/examples/connectivity.json
./bin/nulltrace investigate --offline matching --input docs/examples/slow.json
npm --prefix web ci --no-audit --no-fund
npm --prefix web run format:check
npm --prefix web run test:ci
npm --prefix web run build
node scripts/labs.mjs --check
go vet -tags dashboard ./...
go test -tags dashboard -count=1 ./...
go build -tags dashboard -trimpath -o bin/nulltrace-dashboard ./cmd/nulltrace
./bin/nulltrace-dashboard version
CGO_ENABLED=1 go test -race -tags dashboard ./...
unset NETDOCTOR_TEST_DATABASE_URL
go test -v -count=1 ./internal/storage -run 'Integration'
export PLAYWRIGHT_BROWSERS_PATH="$PWD/.cache/browsers"
PLAYWRIGHT_DOWNLOAD_CONNECTION_TIMEOUT=120000 node web/node_modules/playwright-core/cli.js install --only-shell chromium
SHOTS=1 npm --prefix web run test:browser
```

Go formatting, vet, untagged, dashboard and race suites passed across 13
tested packages. Both binaries reported nulltrace dev. Four CLI assessments
matched PASS, FAIL (VLAN 30 only on A), UNKNOWN (incomplete) and EXCEPTED.
Both synthetic investigations completed. Verified 11 labs and 12 captures.
All 16 Vitest tests passed. Formatting and production build passed with two
known Lucide directive warnings. Browser checks passed with Playwright's
Ubuntu fallback headless Chromium 160 on Kali. Reviewed desktop and phone
overviews among 13 screenshots. The phone page was 15 px shorter than the
reference with the same main sections visible.

All six fuzz checks passed. Browser checks ran separately from the script.

```bash
go test ./internal/config '-run=^$' '-fuzz=^FuzzDecode$' -fuzztime=10s -parallel=2
go test ./internal/adapters/ciscoios '-run=^$' '-fuzz=^FuzzParsers$' -fuzztime=10s -parallel=2
go test ./internal/adapters/ciscoios '-run=^$' '-fuzz=^FuzzVLANs$' -fuzztime=10s -parallel=2
go test ./internal/domain '-run=^$' '-fuzz=^FuzzSnapshotSetOrder$' -fuzztime=10s -parallel=2
go test ./internal/discovery '-run=^$' '-fuzz=^FuzzPreview$' -fuzztime=10s -parallel=2
go test ./internal/api '-run=^$' '-fuzz=^FuzzSiteBody$' -fuzztime=10s -parallel=2
(cd web && node node_modules/vite/bin/vite.js preview --host 127.0.0.1 --port 4173 --strictPort)
# In a separate terminal
curl -fsS 'http://127.0.0.1:4173/?demo=1' | grep title
```

Local demo served successfully. TestAPIIntegration, TestExecutionIntegration
and TestPostgresIntegration skipped with the test URL unset. Next milestone
requires a separate disposable PostgreSQL database ending in _test and a
migration-capable role. Host PostgreSQL 18.7 differs from the 17.12 baseline.
No live device, database, physical hardware or release validation performed.

## 2026-12-14 Kali container preflight

Kali 2026.4 x86_64, unprivileged. Extracted NULLTRACE-main.zip using
Python zipfile after testzip and path checks. Archive comment matches
61fa385656d0f4ef47fa603a00b1cd29435f6936. No Git metadata.
Added local HANDOFF.md and this entry only. No application edits.

```bash
cp -n ../HANDOFF.md .
git status -sb
GOTOOLCHAIN=local go mod download
npm --prefix web ci --offline
getent hosts proxy.golang.org registry.npmjs.org
python3 ../verify_nulltrace_zip.py
```

Git status unavailable. Go and npm commands failed because tools were
absent. Node and standalone Chromium absent too. Registry names did
not resolve. Before this journal entry the local helper outside the
source tree verified 164 files against the ZIP, 11 stored scenario
mappings, 12 captures and selected expected outcomes. No CLI execution.
Next supply Go 1.27.5, Node 24/npm, Chromium and dependency access or
Linux caches. Resume HANDOFF A then B. Build, unit, browser, race,
fuzz and disposable PostgreSQL checks remain pending.


## Public source documentation

Updated README.md with installation paths, CLI examples, a guided dashboard
case and the distinction between the demo and authenticated local history.
[GitHub Actions run 2](https://github.com/THRABDOU/NULLTRACE/actions/runs/49114397784)
passed on commit 6199ef6 for Windows, Ubuntu and PostgreSQL.

Windows amd64 checks in the GitHub checkout with the local Go and npm caches:

```powershell
go mod verify
go build -trimpath -o bin/nulltrace.exe ./cmd/nulltrace
.\bin\nulltrace.exe version
.\bin\nulltrace.exe audit --offline list
.\bin\nulltrace.exe audit --offline mismatch
.\bin\nulltrace.exe audit --offline incomplete --json
npm.cmd --prefix web ci --offline --cache ../../npm --no-audit --no-fund
npm.cmd --prefix web run build
go build -tags dashboard -trimpath -o bin/nulltrace.exe ./cmd/nulltrace
npm.cmd --prefix web run test:ci
go vet ./...
go test -tags dashboard ./...
gitleaks git --redact=100 --no-banner --log-opts="--all" .
```

Passed with eleven synthetic cases, expected FAIL and UNKNOWN outcomes,
16 frontend tests, existing Lucide build warnings and no detected leaks in
the two prior commits. No new hardware tests or release tag. Next, check CI
on the documentation commit. Field validation and name review remain open.

## Windows CI connection guard

Reproduced the reported failure in internal/storage/postgres_test.go on
Windows amd64 with Go 1.27.5. The original test passed in a clean environment
and failed with the following commands. The hosted variable is unconfirmed.

```powershell
$env:PGROOT='synthetic'
go test -count=1 -run TestConnectionGuard ./internal/storage
```

Isolated PG-prefixed variables for the two offline guard tests only. Go
restores the variables after each test. Production and integration guards
are unchanged. The following passed after the fix in the same environment.

```powershell
gofmt -w internal/storage/postgres_test.go
$env:PGSERVICE='unexpected'
go test -count=1 -v ./internal/storage
go test -count=1 ./...
go test -tags dashboard -count=1 ./...
go vet ./...
go build ./...
```

In a fresh shell, `go test -count=1 -shuffle=on ./internal/storage` and
`go test ./internal/config '-run=^$' -fuzz=FuzzDecode -fuzztime=2s -parallel=2`
passed. `go test -race ./internal/storage` was blocked by disabled cgo.
Three database integration tests skipped because the test URL was unset.
Next, confirm the Windows, Linux and PostgreSQL jobs on GitHub Actions.

## Numerical typography

Added web/src/Counter.tsx and updated main.tsx, Snapshots.tsx, style.module.css,
web/package.json and lock, notices.mjs, browser.mjs, internal/api/dashboard_test.go,
THIRD_PARTY_NOTICES.md, DASHBOARD, DECISIONS, RELEASE_READINESS and both
example screenshots. Compared Oxanium and Orbitron 600 from Fontsource 5.3.1
in a temporary browser proof. Inspected the actual production render at
desktop and phone widths, a paused transition and test counts up to five
digits. Added clearance for long readings. Kept headings and body type.

From web with Brave and SHOTS=1 ran

```text
npm.cmd install --save-exact --ignore-scripts --no-fund --no-audit --cache ../.cache/npm @fontsource/oxanium@5.3.1
.\node_modules\.bin\prettier.cmd --write src/Counter.tsx src/main.tsx src/Snapshots.tsx src/style.module.css browser.mjs
npm.cmd run format:check
npm.cmd run build
npm.cmd run test:ci
npm.cmd run test:browser
```

From the root ran

```text
.tools/go/bin/gofmt.exe -l internal/api/dashboard_test.go
go vet -tags dashboard ./...
go test -tags dashboard -count=1 ./...
go build -trimpath -tags dashboard -o bin/nulltrace.exe ./cmd/nulltrace
node scripts/labs.mjs --check
node scripts/package.mjs
.tools/govulncheck.exe -mode binary bin/v0.1.0-experimental-J6PXyz/nulltrace-windows-amd64.exe
.tools/govulncheck.exe -mode binary bin/v0.1.0-experimental-J6PXyz/nulltrace-linux-amd64
.tools/govulncheck.exe -tags dashboard ./...
npm.cmd --prefix web audit --fetch-retries=0 --fetch-timeout=15000 --cache .cache/npm
node scripts/scan.mjs
```

Formatting, type checking, 16 Vitest tests, browser checks, 13 Go test
packages, vet, 11 labs, 12 captures and both platform builds passed. Existing
Lucide warnings remain. No known vulnerabilities reported. Verified exact
font file bytes and full OFL text in both notice outputs. No native Linux,
database, race or fuzz rerun for this UI change. Next is owner review.

## Copyright confirmation

The owner confirmed `Copyright 2026 T.Abdellah`. Updated NOTICE,
docs/DECISIONS.md and docs/RELEASE_READINESS.md. Ran `node scripts/package.mjs`
and verified the staged NOTICE against the source. All 11 SHA-256 entries
passed in bin/v0.1.0-experimental-MLhcIk. Comparing SHA256SUMS with the
previous candidate showed only NOTICE changed. No runtime changes or
publication. Name review and platform and equipment validation remain.

## Public source preparation · 2026-12-12

See [release readiness](RELEASE_READINESS.md) for the inventory, changed
paths, evidence, limitations and manual next steps. The initial inventory
contained 154 untracked candidates and no Git history. Used SHA-256 file
hashes for the before/after review. The plan hash was unchanged. No pushes,
commits, tags, repository creation or live device operations.

Windows amd64 with local Go 1.27.5, Node 24.12.0 and npm 11.6.2. Baseline
ran both Go suites, lab verification, Vitest and browser checks before edits.
Final checks included the following from the repository root, with the
compiler environment from TESTING.md, Brave selected via CHROME_PATH and
Gitleaks via GITLEAKS_PATH.

```text
git status --short
git ls-files --cached --others --exclude-standard
git rev-list --all --count
git fsck --no-reflogs --unreachable
go mod verify
go mod tidy -diff
gofmt -l cmd internal web/dashboard.go web/disabled.go
go vet ./...
go test -count=1 ./...
go vet -tags dashboard ./...
go test -tags dashboard -count=1 ./...
go test -race -tags dashboard "-ldflags=-extldflags '$PWD/.cache/synch.lib -Wl,--image-base,0x400000'" -count=1 ./...
go test ./internal/config -run=^$ -fuzz=FuzzDecode -fuzztime=5s -parallel=2
go test ./internal/adapters/ciscoios -run=^$ -fuzz=FuzzParsers -fuzztime=5s -parallel=2
go test ./internal/adapters/ciscoios -run=^$ -fuzz=FuzzVLANs -fuzztime=5s -parallel=2
go test ./internal/domain -run=^$ -fuzz=FuzzSnapshotSetOrder -fuzztime=5s -parallel=2
go test ./internal/discovery -run=^$ -fuzz=FuzzPreview -fuzztime=5s -parallel=2
go test ./internal/api -run=^$ -fuzz=FuzzSiteBody -fuzztime=5s -parallel=2
go test -count=1 -v ./internal/storage
go build -trimpath -o bin/nulltrace-cli.exe ./cmd/nulltrace
go build -trimpath -tags dashboard -o bin/nulltrace.exe ./cmd/nulltrace
go run ./cmd/nulltrace audit --offline list
go run ./cmd/nulltrace audit --offline mismatch
go run ./cmd/nulltrace audit --offline incomplete --json
go run ./cmd/nulltrace investigate --offline mismatch --input docs/examples/connectivity.json
go run ./cmd/nulltrace investigate --offline matching --input docs/examples/slow.json
go run ./cmd/nulltrace config check config.example.json
node scripts/labs.mjs --check
node scripts/package.mjs
npm.cmd --prefix web audit --fetch-retries=0 --fetch-timeout=15000 --cache .cache/npm
.tools/govulncheck.exe -tags dashboard ./...
.tools/govulncheck.exe -mode binary bin/v0.1.0-experimental-ETp2r6/nulltrace-windows-amd64.exe
.tools/govulncheck.exe -mode binary bin/v0.1.0-experimental-ETp2r6/nulltrace-linux-amd64
node scripts/scan.mjs
git diff --check
git diff --cached --check
```

From web ran

```text
.\node_modules\.bin\tsc.cmd --noEmit --noUnusedLocals --noUnusedParameters
.\node_modules\.bin\prettier.cmd --write notices.mjs browser.mjs ../scripts/package.mjs
npm.cmd run format:check
npm.cmd run build
npm.cmd run test:ci
npm.cmd run test:browser
```

The isolated source copy ran `npm.cmd --prefix web ci --no-audit --no-fund --fetch-retries=1`
and repeated production, browser, tagged Go, lab and unit checks. The local
integration run used a fresh SCRAM cluster and dedicated test database,
started the embedded binary on loopback and checked health, auth, catalog
and login. Both temporary trees were removed. Original caches were preserved.

All final local checks passed. Two initial cursor test assumptions were
corrected. A PowerShell inspection requested a nonexistent top-level
incident source field. Reran both incident commands and verified OFFLINE
mode. Windows curl failed to acquire a TLS credential. Node HTTPS retrieved
the official Apache text, verified by digest. See the report for the Vite
warnings and initdb output. Next is owner confirmation of the copyright
line and public name, then outstanding verification before distribution.

## NULLTRACE rename

Renamed cmd/nulltrace, Go module and imports, CLI, reports, dashboard,
package manifests, CI, scripts, ignore rules and active operator docs.
Updated compose.yaml commentary, README, DECISIONS and both example images.
Added runtime setting and config fallback tests and browser identity checks.
Original workspace path, historical evidence and plan remain unchanged.

Ran from web with Brave and SHOTS=1

```text
.\node_modules\.bin\prettier.cmd --write src/style.module.css src/document.ts src/Snapshots.tsx src/main.tsx src/model.ts src/Guide.tsx src/Report.tsx src/labs.test.ts browser.mjs
npm.cmd run build
npm.cmd run test:ci
npm.cmd run test:browser
```

Ran from the root using the existing local caches and TESTING.md race setup

```text
go fmt ./...
go vet -tags dashboard ./...
go test -tags dashboard ./...
go test -count=1 ./...
go test ./internal/config -run=^$ -fuzz=FuzzDecode -fuzztime=5s -parallel=2
go test -race -tags dashboard "-ldflags=-extldflags '$PWD/.cache/synch.lib -Wl,--image-base,0x400000'" -count=1 ./...
go build -trimpath -tags dashboard -o bin/nulltrace.exe ./cmd/nulltrace
node scripts/labs.mjs --check
.\bin\nulltrace.exe version
.\bin\nulltrace.exe help | Select-Object -First 3
node scripts/package.mjs
Copy-Item -LiteralPath .cache/overview.png -Destination docs/examples/dashboard.png
Copy-Item -LiteralPath .cache/phone.png -Destination docs/examples/phone.png
node scripts/scan.mjs
```

Passed typecheck, build, 16 Vitest cases, browser workflows, vet, 13 Go
packages with and without race, 8,201 config fuzz executions, 11 scenarios,
12 captures and private Windows/Linux amd64 staging in
bin/v0.1.0-experimental-xMFX5q. Reviewed both screenshots, CLI version and help.
Two existing Lucide directive warnings remain. Native Linux and PostgreSQL
integration were not run. Next is owner review of the local build.

## Remove lab challenges

Removed quiz data, challenge panels, hints and answer reveals. Kept the
sample networks, numbered output and guided walkthrough. Updated
docs/DASHBOARD.md and the files in the formatting command below.
Fixed an initial TypeScript declaration order error in main.tsx.
From web with Brave and SHOTS=1 ran

```text
.\node_modules\.bin\prettier.cmd --write src/style.module.css src/demo.ts src/main.tsx src/model.ts src/Guide.tsx src/Report.tsx src/labs.test.ts browser.mjs
npm.cmd run build
npm.cmd run test:ci
npm.cmd run test:browser
```

From the root ran

```text
go vet -tags dashboard ./...
go test -tags dashboard ./...
go build -trimpath -tags dashboard -o bin/netdoctor.exe ./cmd/netdoctor
node scripts/labs.mjs --check
```

All final checks passed including 16 Vitest tests, browser workflows, 13 Go
packages, 11 scenarios and 12 captures. The existing Lucide build warnings
remain. No Go logic changed. Race and fuzz checks were not repeated.
Next is review of the simplified demo.

## Dashboard scrollbars

Updated web/src/style.module.css with blue native scrollbar grips and tick
marks. Hid the background scrollbar during modal use after screenshot
review showed two competing grips. Verified wheel scrolling, drawer scrolling
and narrow command output in Brave with --hide-scrollbars removed from
Playwright defaults. Other browsers and OS overlay scrollbars remain untested.

Passed from web with Brave and SHOTS=1

```text
.\node_modules\.bin\prettier.cmd --check src/style.module.css
npm.cmd run build
npm.cmd run test:ci
npm.cmd run test:browser
```

All 16 cases passed. The two existing Lucide build warnings remain.
Passed from the root with local caches

```text
go vet -tags dashboard ./...
go test -tags dashboard ./...
go build -trimpath -tags dashboard -o bin/netdoctor.exe ./cmd/netdoctor
```

No Go source changes. Race and fuzz checks were not repeated for CSS.
Next is owner review in the local preview.

## Electric-blue diagnostic interface

Owner-authorized dashboard refinement within the existing private build.
Added web/src/ascii.ts and updated Scene.tsx, main.tsx, Evidence.tsx,
style.module.css, web/browser.mjs, README, DASHBOARD, DECISIONS and both
docs/examples dashboard and phone screenshots. No added dependencies,
API changes, live device requests or changes to diagnostic rules.

Reviewed desktop and mobile renders across three iterations. Separated
gyroscope axes, refined trefoil lighting, adjusted the mobile site selector,
reserved space for playback controls and added keyboard link highlighting.
An initial static frame test compared residual moving light against a clean
frame. Reset the display before comparison and separately verify pause and
resume. Used local Windows toolchains and caches per TESTING.md.

From web with CHROME_PATH pointing at Brave and SHOTS=1 ran

```text
.\node_modules\.bin\prettier.cmd --write src/ascii.ts src/main.tsx src/Scene.tsx src/Evidence.tsx src/style.module.css browser.mjs
npm.cmd run build
npm.cmd run test:ci
npm.cmd run test:browser
```

From the repository root ran

```text
go fmt ./...
go vet -tags dashboard ./...
go test -count=1 ./...
go test ./internal/api -run=^$ -fuzz=FuzzSiteBody -fuzztime=5s -parallel=2
go test -race -tags dashboard "-ldflags=-extldflags '$PWD/.cache/synch.lib -Wl,--image-base,0x400000'" -count=1 ./...
go build -trimpath -tags dashboard -o bin/netdoctor.exe ./cmd/netdoctor
node scripts/labs.mjs --check
node scripts/package.mjs
Copy-Item -LiteralPath .cache/overview.png -Destination docs/examples/dashboard.png
Copy-Item -LiteralPath .cache/phone.png -Destination docs/examples/phone.png
node scripts/scan.mjs
```

Type checking, production build, 16 Vitest cases, Chromium workflows and
overview overflow checks at seven widths from 320 to 1440 passed. Vite
retained two Lucide directive warnings. Formatting, vet, 13 Go test packages
with and without race, 2,248 API fuzz executions, 11 offline scenarios,
12 synthetic captures and Windows/Linux amd64 staging passed. Final private
staging directory is bin/v0.1.0-experimental-Zmow9S. Verified the loopback
preview serves the final bundle. Gitleaks found no leaks in 152 text files.
Visually reviewed both synthetic screenshot files. No native Linux, physical phone or database
integration run in this pass. Next is owner review of the local demo.

## Training labs and line references

Reviewed current progress and confirmed the unchanged plan hash. Added
scripts/labs.mjs, web/src/training.json, Capture.tsx and labs.test.ts.
Updated demo.ts, main.tsx, Guide.tsx, Evidence.tsx, Report.tsx, Snapshots.tsx,
model.ts, document.ts, style.module.css, browser.mjs, CI, internal/app/report.html,
DASHBOARD and DECISIONS. Added eleven offline exercises, a lab picker, hints,
answers and numbered output. Arcade tables are simulated. Live device text is
never saved. No devices contacted or additional dependencies introduced.

Ran with the existing Windows toolchain, local caches and TESTING.md race
settings. From web ran the following with Brave and SHOTS=1.

```text
.\node_modules\.bin\prettier.cmd --write src/*.tsx src/*.ts src/*.css browser.mjs ../scripts/labs.mjs
npm.cmd run typecheck
npm.cmd run build
npm.cmd run test:ci
npm.cmd run test:browser
node node_modules/vite/bin/vite.js preview --host 127.0.0.1 --port 4173 --strictPort
```

From the repository root ran the following.

```text
go build -trimpath -o bin/netdoctor.exe ./cmd/netdoctor
node scripts/labs.mjs
node scripts/labs.mjs --check
go fmt ./...
go vet -tags dashboard ./...
go test -count=1 ./...
go test -race -tags dashboard "-ldflags=-extldflags '$PWD/.cache/synch.lib -Wl,--image-base,0x400000'" -count=1 ./...
go test ./internal/api -run=^$ -fuzz=FuzzSiteBody -fuzztime=5s -parallel=2
go build -trimpath -tags dashboard -o bin/netdoctor.exe ./cmd/netdoctor
node scripts/package.mjs
node scripts/scan.mjs
```

Verified 11 reports and 12 synthetic capture files. Typecheck, build, 16
Vitest cases and browser checks passed. Vite retained the Lucide warnings.
Reviewed the highlighted CDP row and picker screenshots. Restarted the
preview and verified Missing VLAN via its dialog button after an initial
text selector also matched the site option. Go formatting, vet, 13 test
packages with and without race, 4,875 API fuzzer executions and Windows/Linux
packaging passed. The new private build is bin/v0.1.0-experimental-MegHNc.
Database integration was not rerun. Next is owner review of the exercises.
Native Linux, CI and hardware verification remain outstanding.

## Engineering report and snapshot comparison follow-up

Reviewed the latest progress and unchanged master plan. Owner requested
specific test results behind connectivity claims and clearer snapshot diffs.
Added web/src/Report.tsx, Snapshots.tsx, measurements.ts, document.ts and
report.test.ts. Updated main.tsx, Evidence.tsx, Work.tsx, model.ts, demo.ts,
style.module.css and web/browser.mjs. Updated internal/app/history.go and
history_test.go and added report.go and report.html. Updated DASHBOARD,
DECISIONS and this log.

Implemented printable engineering and comparison downloads. Operator ping
data is an optional preview attachment, never an active test. Saved TCP
checks and VLAN findings remain separate. Synthetic data is labeled.
The saved audit HTML includes findings, coverage, observations and source
lines with escaped structured data. The snapshot UI groups captures by
device, checks chronological order and explains comparability and changes.

Used the prior local toolchain, caches and test environment. From web ran
the following with CHROME_PATH set to installed Brave and SHOTS=1.

```text
.\node_modules\.bin\prettier.cmd --write src browser.mjs
npm.cmd run typecheck
npm.cmd run build
npm.cmd run test:ci
npm.cmd run test:browser
```

Typecheck, production build, 13 Vitest tests and browser suite passed.
Existing Lucide directive warnings remain. Checked report and diff layouts
at desktop and mobile widths. Verified 100% synthetic loss and a 75% loss
case using mock API responses, escaped untrusted text and TCP results.
The browser reopened both demo downloads offline. Samples are in ignored
.cache/synthetic-engineering-report.html and .cache/synthetic-comparison.html.

Ran from the root with the previously documented Go and race environment.
Used the isolated test database for the race run and a separate disposable
database for the packaged app smoke check.

```text
gofmt -w internal/app/history.go internal/app/history_test.go internal/app/report.go
go test ./internal/app -run TestExports -count=1
go fmt ./...
go vet -tags dashboard ./...
go test -count=1 ./...
postgres -D .cache/phase3-pgdata -h 127.0.0.1 -p 55439
go test -race -tags dashboard "-ldflags=-extldflags '$PWD/.cache/synch.lib -Wl,--image-base,0x400000'" -count=1 ./...
go test ./internal/api -run=^$ -fuzz=FuzzSiteBody -fuzztime=5s -parallel=2
node scripts/package.mjs
node .tools/report-smoke.mjs
pg_ctl -D .cache/phase3-pgdata -m fast -w -t 15 stop
node .tools/report-examples.mjs
node scripts/scan.mjs
```

Formatting, vet, all 13 Go packages with and without race detection,
2,254 fuzzer executions and packaging passed. The new private Windows and
Linux builds are in bin/v0.1.0-experimental-fSDhBP. Windows smoke covered
authenticated evidence, HTML download and stored audit completion. Stopped
PostgreSQL and left the existing demo available. No device access or new
network tests against equipment. Native Linux and hardware gates remain
open. Next is owner review of the handoff reports.

## Dashboard usability follow-up

Owner requested onboarding and clearer findings, evidence and recommendations.
Rechecked the master plan hash and latest progress. Added web/src/Guide.tsx,
diagnosis.ts and diagnosis.test.ts. Updated main.tsx, Evidence.tsx, demo.ts,
model.ts, style.module.css, web/browser.mjs, DASHBOARD and DECISIONS.
Added a six-step guided investigation, port comparisons, possible effects,
numbered verification steps and grouped sources. The Arcade Lab exercise uses
synthetic interface records consistent with the snapshot example. No new
dependencies, live operations or changes to audit verdicts.

Ran from web using the same workspace tools and Brave settings as above.

```text
.\node_modules\.bin\prettier.cmd --write src browser.mjs
npm.cmd run typecheck
npm.cmd run test:ci
npm.cmd run build
npm.cmd run test:browser
```

Initial tests exposed nullable VLAN differences in real Go JSON and an
ambiguous browser selector. Corrected both. Final typecheck, eight Vitest
tests including exported Go examples, production build and browser checks
passed. The two Lucide directive warnings remain. Reviewed desktop and
mobile drawers. Verified that the running 127.0.0.1:4173 demo opened the
tour in Brave. The preview stays available for the owner to explore.

From the root ran the following with the prior workspace caches and race
settings in TESTING.md.

```text
go fmt ./...
go vet -tags dashboard ./...
go test -tags dashboard -count=1 ./...
go test -race -tags dashboard "-ldflags=-extldflags '$PWD/.cache/synch.lib -Wl,--image-base,0x400000'" -count=1 ./...
go test ./internal/api -run=^$ -fuzz=FuzzSiteBody -fuzztime=5s -parallel=2
node scripts/package.mjs
```

Formatting, vet, 13 Windows test packages with and without race detection,
5,295 fuzz executions and Windows/Linux staging passed. Updated private
builds are under bin/v0.1.0-experimental-zQ7gFj. Database integrations were
not rerun for this UI-only change. The prior native Linux, hosted CI,
hardware and owner release gates remain open. Next is owner walkthrough
and feedback on the guided diagnosis.

## Phase 8 private release preparation

Owner requested the next milestone after the dashboard. Reviewed the latest
log, verified the unchanged master plan hash and checked the release gates.
The working tree has no commits or remote. No owner license decision,
approved real targets or deployment authorization was supplied. Kept the
candidate private and experimental. No hardware claims, public tag or push.

Added scripts/package.mjs, scripts/scan.mjs, docs/RELEASE.md, synthetic
desktop and phone PNGs and two offline example reports in docs/examples.
Updated README, docs/DECISIONS.md, docs/TESTING.md, this log, CLI help
and the private CI workflow. Reviewed the SSH command pair, verified host
key callback, credential handling, session bounds, local API controls,
storage lifecycle, dependency notices and OS access requirements. Recorded
operational limitations and a lab evidence checklist in the release guide.

Used the workspace Go 1.27.5 toolchain, Node 24.12.0, npm 11.6.2 and the
previously documented local caches. Standalone review tools were installed
in ignored .tools only. Verified the Zig 0.17.1 Windows archive against the
SHA-256 from the official Zig download index and Gitleaks 8.30.1 against
the published release asset SHA-256. No application dependencies changed.
Ran the following from the root unless a directory is specified.

```text
Get-FileHash NETDOCTOR_BUILD_PLAN.md
git status -sb
git remote -v
go list -m golang.org/x/vuln@latest
go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
go fmt ./...
go mod verify
go vet ./...
go test -count=1 ./...
go test -tags dashboard -count=1 ./internal/api
go test ./internal/api -run=^$ -fuzz=FuzzSiteBody -fuzztime=10s -parallel=2
npm.cmd --prefix web audit --audit-level=moderate
web/node_modules/.bin/prettier.cmd --write scripts/package.mjs
web/node_modules/.bin/prettier.cmd --write scripts/scan.mjs
node scripts/package.mjs
Get-FileHash bin/v0.1.0-experimental-*/SHA256SUMS
.tools/govulncheck.exe -tags dashboard ./...
.tools/govulncheck.exe -mode binary bin/v0.1.0-experimental-Q8wQdl/netdoctor-linux-amd64
.tools/govulncheck.exe -mode binary bin/v0.1.0-experimental-Q8wQdl/netdoctor-windows-amd64.exe
node scripts/scan.mjs
```

From web ran npm.cmd run test:ci, npm.cmd run build and npm.cmd run
test:browser with CHROME_PATH pointing to Brave and SHOTS=1. Copied only
synthetic screenshots and the two generated example reports into docs.
All four Vitest checks, typecheck, Vite build and browser suite passed.
The two existing Lucide directive warnings remain. Go formatting, module
verification, vet, 13 Windows packages, embedded API tests and 5,317 API
fuzzer executions passed. No vulnerabilities reported by npm or govulncheck
in these scans. Gitleaks stdin initially flagged the public moby/api go.sum
digest. Verified it was a module checksum. Omitted standard go.sum digest
fields while retaining module names and versions. The repeat working-tree
scan with GITLEAKS_PATH pointing at .tools/gitleaks.exe found no leaks.

Ran the packaging script twice. Both private staging directories Q8wQdl
and KeYZjh produced identical SHA256SUMS for all eight files. The final
directory is bin/v0.1.0-experimental-KeYZjh. Both packaged Windows runs
verified the injected version and all four offline outcomes. The second
also compared the reviewed JSON examples to current CLI output. The
manifest SHA-256 is bb8d20b2e51d8400042eabbde8e3d36162b0e297ca772c12c614af039859c4a9.

Used the existing isolated PostgreSQL 17.12 cluster on loopback. The five
storage checks passed with NETDOCTOR_TEST_DATABASE_URL set to the dedicated
netdoctor_phase4_test database. The ignored local smoke helper tested the
second packaged Windows binary against an independent disposable database.
It verified authenticated synthetic evidence, HTML download and a completed
stored audit, then removed that database and stopped the child.

```text
postgres -D .cache/phase3-pgdata -h 127.0.0.1 -p 55439
go test -tags dashboard -count=1 -v ./internal/storage
node .tools/phase8-smoke.mjs
go test -race -tags dashboard -count=1 ./...
zig dlltool -m i386:x86-64 -d .tools/zig-x86_64-windows-0.17.1/lib/libc/mingw/lib-common/api-ms-win-core-synch-l1-2-0.def -D api-ms-win-core-synch-l1-2-0.dll -l .cache/synch.lib
go test -race -tags dashboard "-ldflags=-extldflags '$PWD/.cache/synch.lib -Wl,--image-base,0x400000'" -count=1 ./...
go test -race -tags dashboard "-ldflags=-extldflags '$PWD/.cache/synch.lib -Wl,--image-base,0x400000'" -count=1 -v ./internal/storage
pg_ctl -D .cache/phase3-pgdata -m fast -w -t 15 stop
```

Windows race testing is now verified. The first external link lacked
WaitOnAddress and WakeByAddress symbols. Zig did not supply a library named
synchronization and Go requires external linking for this race runtime.
Generated a local import library from the shipped definition. Linking it
alone yielded a ThreadSanitizer allocation error. Setting the test executable
image base as shown in TESTING.md fixed the error. All 13 Go test packages
passed under race detection with the dedicated PostgreSQL test URL. A second
verbose storage race run passed all five checks. PostgreSQL shutdown succeeded.
The staged binaries remain independent of cgo and these test flags.

Outstanding gates include native Linux serving and testing, hosted Windows
and Linux CI, authorized physical pair and discovery validation, final owner
review of scope, name and license, and release authorization. Keep physical
support unverified. No changes to host or device network settings.

## Phase 7 local dashboard

Continued after Phase 6 with the owner's neon retro design request. Reviewed
the current progress and confirmed the previously read master plan was
unchanged. Stopped before Phase 8. The native Linux serving gate remains open.

Added web/package.json and lockfile, tsconfig.json, index.html, src/main.tsx,
model.ts, model.test.ts, demo.ts, Scene.tsx, Evidence.tsx, Work.tsx,
style.module.css, browser.mjs, notices.mjs and the dashboard.go and disabled.go
build variants. Updated internal/api/api.go and added dashboard_test.go.
Updated CI, README, API, ARCHITECTURE, DECISIONS, TESTING and this log.
See [DASHBOARD.md](DASHBOARD.md) for setup, limitations and user flows.

Windows PowerShell with Node 24.12.0, npm 11.6.2, workspace Go 1.27.5,
local module/build caches, GOPROXY off for Go checks and a workspace npm
cache. Ran the frontend commands from web. CHROME_PATH pointed to installed
Brave and SHOTS=1 wrote synthetic screenshots under ignored .cache.

```text
npm.cmd install --no-audit --no-fund
npm.cmd ci --offline --no-audit --no-fund
.\node_modules\.bin\prettier.cmd --write src index.html browser.mjs package.json tsconfig.json
.\node_modules\.bin\prettier.cmd --write src index.html notices.mjs
npm.cmd run typecheck
npm.cmd run test:ci
npm.cmd run build
npm.cmd run test:browser
```

Corrected a read-only fixture type mismatch caught by initial typecheck.
Final typecheck, four Vitest cases, production build with license notices and
headless browser checks passed. Vite reported two Lucide use-client directive
warnings. Verified icons, ASCII controls, reduced motion, keyboard dialogs,
site switching, comparison, mobile overflow across six views, loading, empty
results, rejected authentication/permissions, missing evidence and manual
inventory submission. Reviewed desktop and phone screenshots.

Ran these Go checks from the root. The Linux builds used GOOS=linux,
GOARCH=amd64 and CGO_ENABLED=0 for the final two commands.

```text
go fmt ./...
gofmt -w web/dashboard.go internal/api/dashboard_test.go
go vet ./...
go vet -tags dashboard ./...
go test -count=1 ./...
go test -tags dashboard -count=1 ./...
go test ./internal/api -run=^$ -fuzz=FuzzSiteBody -fuzztime=10s -parallel=2
go test -race ./...
go build -trimpath -tags dashboard -o bin/netdoctor.exe ./cmd/netdoctor
go build -trimpath -tags dashboard -o bin/netdoctor-linux-amd64 ./cmd/netdoctor
go test -tags dashboard -c -o bin/ ./...
```

Formatting, vet, 13 test packages with and without embedded UI, tagged
Windows build, Linux amd64 cross-build and test compilation passed. The
API fuzzer passed 11,813 executions. Race requires cgo and a C compiler,
unavailable here. WSL returned usage and Docker was unavailable. Added
native loopback asset tests for Linux and Windows CI. No remote CI was run.

Ran the following against the isolated local PostgreSQL 17 cluster. Storage
tests used NETDOCTOR_TEST_DATABASE_URL for netdoctor_phase4_test.

```text
postgres -D .cache/phase3-pgdata -h 127.0.0.1 -p 55439
go test -tags dashboard -count=1 -v ./internal/storage
node .tools/phase7-smoke.mjs
pg_ctl -D .cache/phase3-pgdata -m fast -w -t 15 stop
```

All five storage checks passed. The ignored smoke helper created a temporary
database, migrated it, imported synthetic sw-a/sw-b inventory, recorded the
offline mismatch and started the tagged executable on 127.0.0.1:55479 with
an ephemeral token. Brave authenticated, opened a FAIL finding, downloaded
HTML and submitted an audit that reached completed. The helper removed its
database and stopped the child. PostgreSQL shutdown succeeded. Final styling,
favicon and notice changes were rechecked through browser and tagged Go tests.
No external devices were contacted or network settings changed.

Next task is native Linux execution of TestEmbeddedDashboard and race checks
on a suitable runner. Phase 8 and equipment testing require separate owner
authorization.

## Phase 6 local REST API

The owner requested continuation after Phase 5. Stopped at the Phase 6
boundary within the requested time limit. Verified the full previously read
master plan against its unchanged SHA256 and reviewed current progress,
repository status and the Go toolchain.

Added cmd/netdoctor/serve.go, internal/api handlers and tests,
internal/app/operations.go, internal/storage/catalog.go and api_test.go,
000004_audit up/down SQL and docs/API.md. Updated CLI routing and tests,
shared audit evaluation, execution metadata, job persistence, dependencies,
CI fuzz checks, README, architecture, decisions and testing notes.

Implemented loopback-only serving, bearer authentication, Host and browser
origin enforcement, CSRF header checks, safe errors and request bounds.
Added site/device creation and listing, previews, asynchronous job submission,
job polling and cancellation, topology, findings, snapshot comparison and
JSON/HTML reports. Active access needs a matching server-approved single-use
plan. Saved evidence audits reuse the original job and create no new snapshots.
The operator token covers every site in this local database. No dashboard or
multi-user access was added.

Used the existing workspace Go 1.27.5 environment, local caches and GOPROXY
off for final verification. Reviewed Chi documentation, module compatibility
and the downloaded MIT license. Executed these commands.

```text
Get-FileHash NETDOCTOR_BUILD_PLAN.md
git status --short
go list -m -json github.com/go-chi/chi/v5@latest
go get github.com/go-chi/chi/v5@v5.5.0
go mod tidy
go fmt ./...
go vet ./...
go mod verify
go test -count=1 ./...
go test -count=1 -v ./internal/storage
go test ./internal/api -run=^$ -fuzz=FuzzSiteBody -fuzztime=10s -parallel=2
go test -race ./...
go build -trimpath -o bin/netdoctor.exe ./cmd/netdoctor
go build -trimpath -o bin/netdoctor-linux-amd64 ./cmd/netdoctor
go test -c -o bin/ ./...
node .tools/phase6-smoke.mjs
```

Formatting, vet, module verification, 13 Windows test packages, native build
and Linux amd64 cross-builds of the CLI and tests passed. Linux compilation
used GOOS=linux, GOARCH=amd64 and CGO_ENABLED=0. The API fuzzer passed
14,115 executions. The original CLI test expected serve to be unimplemented.
Replaced it with a check rejecting a password argument before opening a DB.

Ran PostgreSQL 17.12 against the dedicated netdoctor_phase4_test database
on 127.0.0.1 port 55439 using NETDOCTOR_TEST_DATABASE_URL. Migration 4
and all storage integrations passed including TestAPIIntegration, which
covered scoped device admission, asynchronous audit polling, HTML escaping,
pagination, snapshot retention, discovery cancellation and approval replay.
The discovery probe was a blocking double. No device connections were made.
The ignored Windows smoke helper launched bin/netdoctor.exe serve --listen
127.0.0.1:55479 with an ephemeral local token. It verified health 200,
unauthenticated request 401, cross-origin rejection 403 and authenticated
site listing 200, then terminated the test child. PostgreSQL was started with
`postgres -D .cache/phase3-pgdata -h 127.0.0.1 -p 55439` and stopped with
`pg_ctl -D .cache/phase3-pgdata -m fast -w -t 15 stop`. Shutdown confirmed.

Local race testing returned exit 1 because CGO is unavailable. Linux runtime,
hosted CI, real-equipment SSH, LAN and controlled incident validation remain
pending. The smoke helper did not exercise Windows Ctrl+C shutdown. No live
equipment or external deployment was authorized. Next step is owner review
before Phase 7.

## Phase 5 controlled implementation and verification

The owner requested the next phase with a five-hour ceiling. Stopped at Phase 5.
The previously read master plan matched its recorded SHA256. Reviewed Phase 4
progress, Git status and the local Go toolchain before editing.

Added VLAN-002 native VLAN comparison, IF-001 explicit intent and state checks,
and IF-002 timed ingress error deltas. Added JSON connectivity-failure and
slow-network investigations, a native mismatch scenario and two synthetic
case files. Rank supporting evidence from the selected interface and adjacent
links alongside contradictory evidence, missing observations and next checks.
The initial correlation window is one hour after reported onset. Live-format
cases inspect local interface membership and can reuse a matching saved destination
probe. No new network requests or SSH commands are issued by investigation.
Interface measurements are supplied by the operator. Two samples measure one
rate and cannot demonstrate acceleration. No route inference or root cause claim.

Changed domain model/snapshots, Cisco trunk parser, audit engine and tests,
offline tests and embedded fixtures, inventory JSON validation, CLI routing/help,
storage integration tests and .gitignore. Added internal/audit/phase5.go,
internal/app/incident.go, cmd/netdoctor/phase5.go and their tests, plus
internal/storage/incident.go and 000003_incidents up/down SQL. Updated README,
architecture, rule catalog, supported devices, decisions and testing docs.
See [incident usage](INCIDENTS.md) and docs/examples for the field contract.
No new Go dependencies. Assessment JSON preserves source-job provenance and
linked finding IDs. Deleting the source job cascades to its incidents.

Used workspace Go 1.27.5 windows/amd64, local PATH .tools/go/bin,
GOCACHE .cache/go-build, GOMODCACHE .cache/go-mod, GOPATH .cache/gopath,
GOTOOLCHAIN=local and GOPROXY=off. Commands executed from the repository root
included the following.

```text
Get-FileHash NETDOCTOR_BUILD_PLAN.md
git status --short
.tools/go/bin/go.exe version
go fmt ./...
.tools/go/bin/gofmt.exe -l internal cmd
go vet ./...
go test ./internal/audit ./internal/app ./cmd/netdoctor
go test -count=1 ./...
go test -count=1 -v ./internal/storage
go mod verify
go test ./internal/adapters/ciscoios -run=^$ -fuzz=FuzzParsers -fuzztime=10s -parallel=2
go test -race ./...
go build -trimpath -o bin/netdoctor.exe ./cmd/netdoctor
bin/netdoctor.exe audit --offline native-mismatch --json
bin/netdoctor.exe investigate --offline matching --input docs/examples/slow.json
bin/netdoctor.exe investigate --offline mismatch --input docs/examples/connectivity.json
```

All twelve packages passed on Windows with and without the dedicated test URL.
The existing portable PostgreSQL 17.12 cluster ran only on 127.0.0.1 port 55439
using netdoctor_phase4_test, upgraded through migration 3. Both database integration
suites passed including incident retrieval, cross-site rejection and cascade deletion.
Started with `postgres -D .cache/phase3-pgdata -h 127.0.0.1 -p 55439` and stopped
with `pg_ctl -D .cache/phase3-pgdata -m fast -w -t 15 stop`. Shutdown confirmed.
The first vet run flagged a redundant append. Replaced it with a slice literal
and final vet passed. Formatting, module verification and Windows build passed.
Parser fuzzing passed 62,997 executions. Native mismatch showed allowed VLANs
PASS and native VLANs FAIL (1 versus 30). Ten synthetic seconds yielded 5 errors,
0.5 errors/s, 0.2 drops/s and 60% ingress utilization. Connectivity output
ranked port state and adjacent trunk discrepancy with partial evidence.

With GOOS=linux, GOARCH=amd64, CGO_ENABLED=0, both
`go build -trimpath -o bin/netdoctor-linux-amd64 ./cmd/netdoctor` and
`go test -c -o bin/ ./...` passed. Linux binaries were only cross-compiled.
Local race detection failed to start because CGO is required. Native Linux,
hosted CI, earlier LAN validation and isolated authorized equipment before/after
incident validation remain pending. No real target was authorized or contacted.
Next task is owner review and isolated lab validation. Phase 6 has not started.

## Phase 4 implemented; controlled checks passed, Linux LAN gate pending

The owner authorized this phase with `continue`. Read the entire master plan and
latest progress before implementation. Implemented Phase 4 only; Phase 5 has not
started. No actual LAN scope or physical-device credentials were authorized or used.

Added scope enumeration/preview fingerprints, one-port bounded TCP discovery,
Linux interface suggestions with an explicit non-Linux fallback, unverified
candidate merging and explicit profile/topology-name assignment. Added a bounded
cancelable worker pool and shared multi-device collection service. CDP graph
reconciliation now uses explicit owner-supplied inventory names for live collection;
unresolved/one-sided/conflicting observations never become invented confirmed links.
LLDP and SNMP are not implemented or claimed. No new audit rules were added.

Persisted queued/running/terminal job states, scope/target requests, cancellation,
timing and discovery results. Site session locks prevent overlapping Phase 4 runs;
duplicate target keys are rejected. Collection results and terminal status commit
atomically on the held connection. Lost-process jobs are recovered as interrupted,
and active jobs cannot be deleted. The existing serial single-device diagnostic
path remains available; scheduled/concurrent work uses the new collect-site path.

Files added: `internal/jobs/pool.go` and tests; `internal/discovery/discovery.go`,
Linux/non-Linux suggestion implementations and tests; `internal/app/batch.go`,
`batch_test.go`, `execution.go`; `internal/storage/execution.go`, its integration
tests and migration `000002_execution.{up,down}.sql`; `cmd/netdoctor/phase4.go` and
tests; `internal/domain/scope_targets_test.go`; docs `DISCOVERY.md`,
`PHASE4_DECISIONS.md`, `PHASE4_VALIDATION.md`. Updated scope/inventory types,
collection naming, report validation, PostgreSQL save/import/delete paths, CLI
routing/help/profile assignment, existing integration cleanup, README, architecture,
history/collection/supported-device notes, decisions/testing and CI discovery fuzzing.
No new dependencies, external services, frontend or API were added.

Exact commands, outcomes and corrections are detailed in
[Phase 4 validation](PHASE4_VALIDATION.md). Highlights:

```text
go fmt ./...
go vet ./...
go test -count=1 ./...
go test -count=1 -v ./internal/storage
go test ./internal/discovery -run=^$ -fuzz=FuzzPreview -fuzztime=10s -parallel=2
go build -trimpath -o bin/netdoctor.exe ./cmd/netdoctor
go build -trimpath -o bin/netdoctor-linux-amd64 ./cmd/netdoctor
go test -c -o bin/<package>-linux.test <each-package>
```

Used the existing workspace Go 1.27.5 toolchain, GOCACHE/GOMODCACHE/GOPATH under
`.cache`, GOTOOLCHAIN=local and GOPROXY=off. All twelve native packages passed.
Actual PostgreSQL tests passed on both the upgraded Phase 3 test DB and a freshly
created `netdoctor_phase4_test` DB. The CLI preview/run/merge/state/deletion workflow
passed against the owned loopback PostgreSQL listener, and rejected the resulting
unverified inventory candidate for collection as expected. Scope fuzzing passed
154,823 executions. Linux application and all twelve package test executables,
including Linux-only suggestion tests, cross-compiled successfully.

One initial CLI smoke failed safely during finalization because stopping the
cancellation watcher discarded its pgx session. Fixed the query shutdown lifecycle
and added a regression check; subsequent DB and CLI checks passed. Also fixed
older test cleanup to delete only its own job rows before the site and report
cleanup errors, rather than ignoring FK failures. Details are in the validation log.

Remaining gates: native Linux execution and the explicitly authorized Linux LAN
campaign have not run. WSL status returned 50 and distribution listing returned
usage/exit 1. `go test -race ./...` was attempted and blocked by missing CGO/C
compiler (exit 1); gcc/clang and Docker are absent. Hosted CI has no configured Git
remote and has not run. Physical-device/model/firmware compatibility remains
unverified. Cross-compilation and controlled fixtures are not substitutes for those
checks. No host network settings, production data or real device configurations
were changed. All temporary DB/tooling artifacts remain in ignored workspace paths.

Final shutdown/verification: `pg_ctl -D .cache/phase3-pgdata -m fast -w -t 15 stop`
reported server stopped. With the test URL unset and database stopped, formatting,
vet, all twelve packages, module verification and the native Windows build passed
again; DB integration tests skipped as intended in that offline run. Linux build
and the updated discovery test executable were recompiled after the last regression
test. No background test database remains running.

The master plan SHA256 remains
`5922ce1791c7f0bf1166b527aa8c439cc72fcb3d903327355d7c4a21fba16153`.
Next: owner review and an explicitly authorized native Linux lab validation;
wait for authorization before Phase 5.

## Phase 3 implemented and locally validated

Implemented only Phase 3 after the owner's `next` instruction. No Phase 4 work
has begun. The master plan remains byte-for-byte unchanged (SHA256
`5922ce1791c7f0bf1166b527aa8c439cc72fcb3d903327355d7c4a21fba16153`).

Added `internal/storage/postgres.go`, integration/connection tests and embedded
versioned up/down migrations; `internal/domain/snapshot.go` and unit/fuzz tests;
`internal/app/history.go` and report-validation/export tests; CLI `phase3.go` and
tests; `docs/HISTORY.md` and `docs/PHASE3_DECISIONS.md`. Updated collection handling
to retain failed attempts as explicitly missing evidence and support optional
`--persist-site`; updated report DTO, CLI help, dependencies, README, architecture,
database setup, testing notes and CI (dedicated PostgreSQL job and snapshot fuzzing).

History stores sites/devices, terminal jobs, collections, observations, findings
and snapshots transactionally. UUID relational identity, UTC times, parameterized
queries, composite site foreign keys, bounded queries/pools and safe errors are
implemented. Reports retain typed topology and evidence. Raw command replies and
credentials are not persisted. Sensitive structured markers fail closed at the
storage/export boundary. HTML is escaped and report files are created exclusively.

Explicit complete-device baselines, site-scoped pagination/deletion and baseline
protection are implemented. Semantic trunk comparisons ignore ordering and volatile
evidence metadata, retain source evidence, and return UNKNOWN for incomplete or
incompatible snapshots. Collection status is separate from audit assessment.
The synchronous save is atomic; durable queued/running workers are Phase 4 work.

Dependencies were checked against official documentation, Go compatibility and
MIT license files: pgx v5.13.0 and golang-migrate v4.20.1. Commands:

```text
go list -m -json github.com/jackc/pgx/v5@latest github.com/golang-migrate/migrate/v4@latest
go get github.com/jackc/pgx/v5@v5.13.0 github.com/golang-migrate/migrate/v4@v4.20.1
go mod tidy
go mod verify
```

Used process-local PATH `.tools/go/bin`, GOCACHE `.cache/go-build`, GOMODCACHE
`.cache/go-mod`, GOPATH `.cache/gopath`, GOTOOLCHAIN `local`; GOPROXY `off` after
downloads. Native Windows verification passed:

```text
go fmt ./...
go vet ./...
go test -count=1 ./...
go test -count=1 -v ./internal/storage
go test ./internal/domain -run=^$ -fuzz=FuzzSnapshotSetOrder -fuzztime=10s -parallel=2
go build -trimpath -o bin/netdoctor.exe ./cmd/netdoctor
```

All ten packages passed with NETDOCTOR_TEST_DATABASE_URL configured, including
the actual PostgreSQL integration test (not skipped). Snapshot fuzzing passed
158,162 executions in ten seconds with two workers. Earlier runs with no database
also passed; the integration test explicitly skipped in those runs. Module checksum
verification passed. The integration suite verifies migration idempotence, reopen
persistence, cross-site rejection, transaction rollback, complete baseline approval
and replacement, partial baseline rejection, stored semantic diff, and protected/
cascading deletion. Export tests cover all ten scenarios, mixed provenance rejection,
inconclusive live/missing evidence, secret markers, valid JSON and HTML escaping.

No PostgreSQL or Docker was installed initially. Downloaded EDB's official portable
PostgreSQL 17.12 Windows archive into ignored `.tools`; verified published SHA256
`a8cc32b7b87f849fe02f53a07a08f5f3fea1941bd607d347f1454e0502806a08`
before execution. Sources: [EDB binaries](https://www.enterprisedb.com/download-postgresql-binaries)
and [checksum](https://get.enterprisedb.com/postgresql/postgresql-17.12-4-windows-x64-binaries.zip.sha256).
Extracted core bin/lib/share; canceled an unnecessary full extraction containing
pgAdmin. Initialized `.cache/phase3-pgdata` with SCRAM, a generated local password
file and database `netdoctor_test`. Bound only `127.0.0.1:55439`. No system service,
global environment or host network configuration was changed.

Native setup commands (paths abbreviated, generated credentials never printed):

```text
initdb -D .cache/phase3-pgdata -U netdoctor_test -A scram-sha-256 --pwfile <ignored-local-file> --encoding=UTF8 --locale=C
postgres -D .cache/phase3-pgdata -h 127.0.0.1 -p 55439
createdb -h 127.0.0.1 -p 55439 -U netdoctor_test netdoctor_test
pg_ctl -D .cache/phase3-pgdata -m fast -w -t 15 stop
```

Windows pg_ctl startup failed while creating a restricted token in the managed
sandbox. Starting postgres directly as the existing sandbox account in a hidden
process worked; no escalation was used. Helpers used a process-local PowerShell
execution-policy option because script files are disabled by default; global policy
was unchanged. The generated URL was supplied only through process environment.

CLI smoke validation created a synthetic two-device inventory, imported it, recorded
matching/mismatch fixtures, listed snapshots, selected a baseline, compared snapshots,
exported JSON/HTML, fully stopped/restarted PostgreSQL, exported the same saved job
again and deleted the non-baseline job. All passed. A first smoke-helper attempt
incorrectly nested a PowerShell JSON array; correcting the helper fixed it without
application changes. The temporary PostgreSQL server was stopped after validation.
Ignored `.tools`/`.cache` retain portable tooling and disposable test artifacts.

Linux amd64 binary and all ten package test executables cross-compiled with
GOOS=linux, GOARCH=amd64, CGO_ENABLED=0. Native Linux execution, race detection and
hosted CI remain pending: no usable native Linux runner or C compiler is configured
locally, and no Git remote exists. CI includes Windows/Linux tests, Linux race/fuzz
checks and a separate PostgreSQL service. Compose itself remains untested locally.
Physical-device compatibility remains pending from Phase 2; no real equipment was
contacted. These limitations do not claim passes from cross-compilation.

Next boundary: owner review of Phase 3 results before any Phase 4 implementation.

## Phase 2 implementation and controlled validation completed

The owner explicitly requested completion after the premature scope-only stop.
Implemented manual site/device inventory, scope revalidation, verified SSH,
interactive credentials, bounded Cisco command sessions, shared-parser collection,
safe error/output handling and controlled integration tests. Physical-device
validation remains pending; no real equipment was contacted. Phase 3 has not begun.

Files added: `internal/inventory/site.go`, `site_test.go`;
`internal/transport/ssh.go`, `ssh_test.go`;
`internal/adapters/ciscoios/collect.go`, `collect_test.go`;
`internal/app/collect.go`, `collect_test.go`;
`cmd/netdoctor/phase2.go`, `phase2_test.go`; `docs/COLLECTION.md`; `go.sum`.
Updated CLI routing/help, `.gitignore`, `go.mod`, CI dependency caching, README,
architecture, testing, supported-device notes and decisions. The master plan is unchanged.

Inventory writes new files rather than overwriting old ones. Numeric scope is
revalidated before dialing; no DNS or neighbor expansion occurs. SSH uses verified
OpenSSH known_hosts and modern supported algorithms with no bypass or enrollment.
Only two fixed show commands are allowed. A total deadline and context cancellation
close the connection; response bytes/pagination are bounded. Raw replies never leave
the adapter. Secret-marker suppression invalidates evidence instead of producing a
fake complete result. Inventory IDs are not inferred CDP identities, so live
cross-device topology/audit is deliberately not claimed by the collection command.

Dependency commands: `go list -m -json golang.org/x/crypto@latest golang.org/x/term@latest`,
`go get golang.org/x/crypto@v0.61.0 golang.org/x/term@v0.49.0`, `go mod tidy`,
`go mod verify`. Selected versions and BSD-style licenses were reviewed against
official documentation and downloaded module metadata. Initial download verification
failed because the default GOPATH checksum cache was not writable; setting
`GOPATH` to `.cache/gopath` fixed that without disabling checksum verification.
`go mod verify` passed. Transitive `x/sys v0.51.0` is pinned as well.

Checks used process-local PATH `.tools/go/bin`, GOCACHE `.cache/go-build`,
GOMODCACHE `.cache/go-mod`, GOPATH `.cache/gopath`, GOTOOLCHAIN `local`.
After dependency download, checks used GOPROXY `off`.

Commands run after meaningful changes:

```text
go fmt ./...
go vet ./...
go test -count=1 ./...
go build -trimpath -o bin/netdoctor.exe ./cmd/netdoctor
```

All nine packages passed, including controlled loopback SSH tests. The tests cover
valid collection, pagination, unsupported output, secret suppression, wrong password,
unknown/changed host key, disconnect, malformed prompt, output limit, timeout,
cancellation and command allowlist rejection. Inventory tests cover save/load,
non-overwrite, duplicates, out-of-scope targets, stale scope, malformed/oversized JSON
and duplicate authorization keys. CLI tests verify inventory commands, authorization
requirements and no password argument/echo. The existing offline scenarios still pass.

Native binary smoke commands created a synthetic site and added a documentation
address in a fresh `.cache/phase2-smoke-<random>` directory, then verified the offline
mismatch JSON assessment. Commands:

```text
netdoctor.exe site create --out <temporary>/lab.site.json --name lab --scope 192.0.2.0/29
netdoctor.exe device add --file <temporary>/lab.site.json --out <temporary>/devices.site.json --device sw-a --address 192.0.2.1
netdoctor.exe audit --offline mismatch --json
```

Linux cross-compilation: set GOOS=linux, GOARCH=amd64, CGO_ENABLED=0 in a separate
process; run `go build -trimpath -o bin/netdoctor-linux-amd64 ./cmd/netdoctor`, then
`go list -f '{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{end}}' ./...` and
`go test -c -o bin/linux-tests/<package>.test <package>` for each package.
Application and all nine test binaries compiled successfully.

Final checks after JSON duplicate-key hardening passed again: all nine native test
packages, vet, Windows/Linux builds and the changed inventory Linux test binary.
`git status --short` shows source/docs only; generated tools/cache/binaries and
`*.site.json` remain ignored. The original plan's SHA-256 still matches
`5922ce1791c7f0bf1166b527aa8c439cc72fcb3d903327355d7c4a21fba16153`.

Limits: local tests are synthetic and not hardware compatibility evidence. Native
Linux execution, hosted CI and race detection remain pending in this environment.
Terminal password input uses x/term but an interactive hardware login was not run.
Legacy SSH algorithms, keyboard-interactive/agent/key authentication and unfamiliar
CLI/pager formats are unsupported; see `COLLECTION.md`. Any hardware validation
requires approved targets, account, host keys and time window. Stop for review before
Phase 3; no external publishing, database setup or host network changes occurred.

## Earlier Phase 2 partial checkpoint — scope boundary

The owner's next "continue" authorizes Phase 2 implementation. Added
`internal/domain/scope.go` and `scope_test.go`: immutable numeric IP/CIDR scope,
deny-by-default authorization, canonical prefixes, 64-entry/4096-address caps,
no DNS resolution, and rejection of ambiguous mapped/zoned addresses. Tests use
documentation addresses and perform no network operations. Scope membership does
not itself authorize running a collection; operational owner approval is still required.

Ran `go fmt ./...`, `go vet ./...`, `go test -count=1 ./...` and
`go build -trimpath -o bin/netdoctor.exe ./cmd/netdoctor` with the existing local
Go toolchain, workspace caches, `GOTOOLCHAIN=local` and `GOPROXY=off`. All passed.

Phase 2 is not complete. Manual inventory, SSH transport, verified host keys,
credential handling, bounded command sessions, adapter integration and failure-path
tests remain. A question about authorized lab availability is pending; no real
target has been authorized or contacted. Prior Linux/CI/race limitations persist.

## 2026-12-11 — Phase 1 offline prototype

Status: Phase 1 implemented and its offline acceptance scenarios verified on Windows.
Linux application/test cross-compilation passed. Native Linux execution, hosted
Windows/Linux CI, race detection and optional Compose runtime validation remain
unverified as recorded at Phase 0. No Phase 2 implementation or live access started.

Authorization: the owner said "continue" after the Phase 0 completion report.
Subsequent "continue" messages during this work kept the current milestone moving;
they were not treated as permission for live device access. The complete master
plan, repository instructions and prior progress/decisions were reviewed again.
Existing Phase 0 work was retained; the original plan's SHA-256 remains unchanged.

### Implemented files and decisions

- `internal/domain/model.go`: vendor-neutral devices, interfaces, observations,
  evidence references, neighbors, graph links, findings, outcomes and exact exceptions.
- `internal/adapters/ciscoios/{values.go,parse.go,parse_test.go}`: bounded strict
  trunk/CDP parsers, interface aliases, canonical VLAN sets, LF/CRLF, safe failures,
  malformed/unsupported/truncated/boundary tests and two fuzz targets.
- `internal/topology/{graph.go,graph_test.go}`: deterministic reciprocal link
  reconciliation; unresolved/one-sided/conflicting status; no invented links or
  authorization of observed neighbors. Competing claims, ambiguous names, self-links,
  incomplete observations and missing source references cannot confirm a link.
- `internal/audit/{engine.go,vlan.go,vlan_test.go}`: compiled rule registry with
  VLAN-001 v1; source prerequisites, deterministic differences and stable IDs;
  PASS/FAIL/UNKNOWN/EXCEPTED; exact scoped exceptions; cancellation and duplicate-ID checks.
- `internal/app/{offline.go,offline_test.go}`: shared application orchestration,
  coverage/assessment semantics, fixture loading and end-to-end acceptance tests.
- `internal/app/testdata/scenarios.json`, `testdata/ciscoios/*.txt` and
  `testdata/README.md`: ten explicitly synthetic scenarios, eleven command files,
  fixed synthetic timestamps and provenance. No real capture or expected outcome
  is used as runtime data. Unknown results have null differences, not empty sets.
- `cmd/netdoctor/main.go`, `main_test.go`: `audit --offline list` and
  `audit --offline <scenario> [--json]`, clear labels, source lines and CLI tests.
- `.github/workflows/ci.yml`: added native binary audit smoke checks and Linux
  command-parser/VLAN fuzz runs alongside the Phase 0 checks.
- `README.md`, `docs/ARCHITECTURE.md`, `docs/DECISIONS.md`, `docs/TESTING.md`,
  `docs/RULE_CATALOG.md`, `docs/SUPPORTED_DEVICES.md`, this log: current setup,
  architecture, rationale, grammar limits, rule semantics and actual results.

No dependencies were added; Go remains pinned to 1.27.5 and only uses the standard
library. `go.mod`, config behavior, Compose and the owner-supplied master plan were
not modified. Git remains local/uncommitted with no remote configured.

### Commands and actual verification

All Go checks used the workspace-local verified toolchain with process-local
environment variables; downloads were disabled:

```powershell
$env:PATH = (Join-Path $PWD '.tools/go/bin') + ';' + $env:PATH
$env:GOCACHE = Join-Path $PWD '.cache/go-build'
$env:GOMODCACHE = Join-Path $PWD '.cache/go-mod'
$env:GOTOOLCHAIN = 'local'
$env:GOPROXY = 'off'
```

| Check | Actual result |
| --- | --- |
| Pre-change `go test -count=1 ./...` and Windows build | Passed the Phase 0 baseline before editing |
| `go fmt ./...` | Passed; new/changed Go files formatted |
| `go vet ./...` | Passed, exit 0 |
| Final `go test -count=1 ./...` | All six test packages passed: CLI 0.038s, Cisco parser 0.043s, app 0.039s, audit 0.024s, config 0.034s, topology 0.020s. Domain contains types only, with no standalone tests. |
| `go build -trimpath -o bin/netdoctor.exe ./cmd/netdoctor` | Passed, Windows native binary built |
| `.\bin\netdoctor.exe audit --offline mismatch` | Correct computed VLAN 30 warning, reciprocal link and six source-line references; explicitly OFFLINE |
| `go test ./internal/adapters/ciscoios -run=^$ -fuzz=FuzzParsers -fuzztime=10s -parallel=2` | Passed, 95,933 executions, 7 initial seeds, 11.051s package elapsed |
| `go test ./internal/adapters/ciscoios -run=^$ -fuzz=FuzzVLANs -fuzztime=10s -parallel=2` | Passed, 276,343 executions, 6 initial seeds, 10.200s package elapsed |
| All ten built-executable scenarios from an empty directory, JSON mode | Passed the table below; no working-directory fixture/config dependency |
| Linux AMD64 cross-build and six test binaries | Passed; compiled only, not executed on Windows |
| Clean-source verification | Passed all six packages, Windows build and JSON smoke check for computed VLAN 30, with `GOPROXY=off` |
| Native Linux, hosted CI, race detector | Not run in Phase 1; Phase 0 environment limitations persist. No passing result claimed. |

These were repeated after meaningful code/test changes. One intermediate topology
test failed because its duplicate-name case expected unresolved status despite a
competing port claim. Inspection confirmed that the conservative conflicting status
was correct; the expectation was corrected and a separate unresolved-only case added.
The subsequent test/build batches passed. An attempted documentation patch was
rejected for targeting one file twice; no files changed in that rejected patch, and
the corrected patch was applied successfully. No failing check was suppressed.

The fuzz counts are smoke-test evidence only, not performance or hardware claims.
The final parser source is the same source exercised by these fuzz runs; subsequent
changes added tests, the compiled rule registry, CI and documentation.

Built-binary scenario results, with `--json`:

| Scenario | Assessment | Complete supplied evidence | Candidate links |
| --- | --- | --- | --- |
| matching | PASS | true | 1 confirmed |
| mismatch | FAIL | true | 1 confirmed |
| equivalent | PASS | true | 1 confirmed |
| incomplete | UNKNOWN | false | 1 confirmed, trunk evidence missing |
| unsupported | UNKNOWN | false | 1 confirmed, trunk evidence unsupported |
| conflict | UNKNOWN | false | 2 conflicting |
| unknown-link | UNKNOWN | false | 1 unresolved |
| one-sided | UNKNOWN | false | 1 one-sided |
| missing-neighbors | UNKNOWN | false | 0; no manufactured edge |
| exception | EXCEPTED | true | 1 confirmed |

For the executable checks, `.cache/phase1-empty-demo` was created and selected with
`Push-Location`; the absolute path from `(Resolve-Path bin/netdoctor.exe).Path` was
used. For each scenario above, `& $phase1Binary audit --offline $case.Name --json`
was piped to `ConvertFrom-Json` and the exit code, `mode`, `source_kind` and
`assessment` were asserted. `Pop-Location` restored the root in a `finally` block.

Linux cross-compilation ran in its own PowerShell process, with these exact commands:

```powershell
$env:GOOS = 'linux'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
go build -trimpath -o bin/netdoctor-linux-amd64 ./cmd/netdoctor
$testPackages = @(go list -f '{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{end}}' ./...)
foreach ($testPackage in $testPackages) {
    if (-not $testPackage.Trim()) { continue }
    $testName = $testPackage.Split('/')[-1]
    go test -c -o ('bin/linux-tests/' + $testName + '.test') $testPackage
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}
```

Source review commands included `git status --short`, `git remote -v`,
`rg --files`, `rg --files internal`,
`git diff --no-index --stat .cache/clean-source/cmd/netdoctor cmd/netdoctor`,
and `Get-FileHash NETDOCTOR_BUILD_PLAN.md -Algorithm SHA256`. The Phase 0 clean
source copy was retained as a comparison point; its CLI diff was reviewed.
Official Cisco command references were read for parser semantics; links and exact
support limitations are in `docs/SUPPORTED_DEVICES.md`. No equipment was contacted.

For source completeness, files from
`git ls-files --cached --others --exclude-standard` were copied with
`Copy-Item -LiteralPath` into `.cache/phase1-clean-source`, preserving relative
paths and excluding tools/caches/binaries. In that directory the exact commands
were `go test -count=1 ./...`,
`go build -trimpath -o bin/netdoctor.exe ./cmd/netdoctor`, and
`.\bin\netdoctor.exe audit --offline mismatch --json`. Assertions checked OFFLINE,
FAIL and `only_a: [30]`. All passed; the root directory was restored afterward.
This is a source-copy check, not a claim of a hosted CI checkout.

Final hygiene review passed: `gofmt -l` reported no Go files, direct text checks
found LF and no trailing whitespace in all 44 project files other than the
preserved input plan, and `Get-FileHash` matched the original plan hash.
`git check-ignore .tools/go/bin/go.exe .cache/phase1-clean-source bin/netdoctor.exe .env secrets/postgres_password.txt`
confirmed generated/local paths remain excluded. A targeted implementation search
(`rg -n --glob '*.go' --glob '!**/*_test.go' 'net\.Dial|net\.Listen|exec\.Command|InsecureIgnoreHostKey|http\.Get' cmd internal`)
found no live network/subprocess call patterns. This complements source review;
it is not a claim of exhaustive static security analysis.

### Remaining limitations and next task

- Parser profile is intentionally narrow; no physical device/model/firmware claim.
- No real SSH/SNMP access, discovery, file import, database, API or dashboard.
- Real collection freshness, identity resolution beyond exact fixture names and
  physical/port-channel mapping are unverified and not inferred.
- Native Linux tests, race detection and hosted CI still need the appropriate
  runtime/remote; cross-compilation is not a substitute. Compose is unchanged and
  still optional/unexecuted.

Stop after this Phase 1 report for owner review. The next implementation milestone
is Phase 2, only after authorization: manual scoped inventory and bounded read-only
collection with controlled transport tests. Any real target access still needs an
explicit approved lab scope and credentials/host keys through a secure process.

## 2026-12-11 — Phase 0 only

Status: Phase 0 implementation written, Windows verification passed, and Linux
cross-compilation passed. Hosted Windows/Linux CI and native Linux
execution remain pending, so the full phase gate is not yet demonstrated.
At that boundary, Phase 1 was not authorized or started. The full supplied master plan was read
before implementation.

### Environment inspected

- Windows 10 build 19045, x64; Windows PowerShell 5.1.
- Git 2.48.1.windows.1; Node.js v24.12.0; npm 11.6.2 through `npm.cmd`.
- Initially only `NETDOCTOR_BUILD_PLAN.md` existed, with no Git repository or
  applicable ancestor `AGENTS.md`. `git init -b main` succeeded. No remote, commit
  or author identity has been added.
- Go, Docker, PostgreSQL (`psql`), GCC and Clang were absent from PATH; common Go
  install locations were also absent. `wsl --list --quiet` printed installation
  usage, not a usable Linux distribution. Native Linux execution is unavailable.
- `Get-CimInstance Win32_OperatingSystem` was denied; OS information was obtained
  with `[System.Environment]::OSVersion.VersionString` and
  `[System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture`.
- `npm --version` was blocked by PowerShell's script policy; `npm.cmd --version`
  worked. No execution-policy or host-network settings were changed.

### Completed implementation and files

- `go.mod`: Go 1.27.5, local `netdoctor` module, standard library only.
- `cmd/netdoctor/main.go`, `main_test.go`: version/help/config-check commands,
  deliberate exit codes and output/error tests. Development version is `dev`.
- `internal/config/config.go`, `config_test.go`: portable config path, optional
  defaults, bounded strict JSON, loopback validation, safe errors, unit/fuzz tests.
- `config.example.json`, `.env.example`: non-secret examples; the latter is only
  for optional Compose tooling and is not read by Go.
- `.gitignore`, `.gitattributes`: local data/secret/build/cache exclusions and LF.
- `.github/workflows/ci.yml`: Windows/Linux native checks; Linux race/fuzz checks;
  pinned action commits and read-only repository permission.
- `compose.yaml`: optional pinned PostgreSQL, loopback port, required file secret,
  named volume and health check; no application database integration.
- `AGENTS.md`, `README.md`, `docs/ARCHITECTURE.md`, `docs/DECISIONS.md`,
  `docs/SETUP_DATABASE.md`, `docs/TESTING.md`, this log: contributor rules, setup,
  scope, rationale, security boundaries, commands and known limitations.
- The owner-supplied plan was not edited. Its SHA-256 is
  `5922ce1791c7f0bf1166b527aa8c439cc72fcb3d903327355d7c4a21fba16153`.

### Toolchain preparation and inspection commands

The following inspection commands were run in PowerShell from the project root:

```powershell
Get-Content -Raw NETDOCTOR_BUILD_PLAN.md
# Re-read in UTF-8 line chunks after initial output truncation/encoding issues:
$planLines = Get-Content -Encoding UTF8 NETDOCTOR_BUILD_PLAN.md
# All lines were read; overlapping chunks covered 0..299, 300..479, 480..599, 600..end.
Get-Location
rg --files -g AGENTS.md -g '!node_modules' -g '!vendor' -g '!dist' -g '!build'
git status --short
Get-ChildItem -Force
$PSVersionTable
Get-CimInstance Win32_OperatingSystem
[System.Environment]::OSVersion.VersionString
[System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture
git --version
go version
node --version
npm --version
npm.cmd --version
wsl --list --quiet
Get-FileHash NETDOCTOR_BUILD_PLAN.md -Algorithm SHA256
git init -b main
```

Also checked `Get-Command` for `git`, `go`, `node`, `npm`, `docker`, `psql`, `wsl`,
`gcc`, `clang`, ancestor instruction files, and common Go install paths. Only
specific tool locations and versions were inspected; no general environment dump
or network interface scan was performed.

PowerShell `Invoke-RestMethod -Uri 'https://go.dev/dl/?mode=json'` failed with an
unexpected TLS receive error, including a retry with process-local TLS 1.2.
`git ls-remote https://github.com/actions/checkout.git refs/tags/v4.2.2` and
`git ls-remote https://github.com/actions/setup-go.git refs/tags/v5.5.0` failed with
Schannel `SEC_E_NO_CREDENTIALS`. An initial inline `node -e` metadata attempt had
PowerShell quoting errors. None of those attempts downloaded/executed a tool.

Node's HTTPS client subsequently worked with certificate verification enabled:

```powershell
node .tools/download-go.mjs
$goArchive = Get-Content -Raw .tools/go-download.json | ConvertFrom-Json
Expand-Archive -LiteralPath (Join-Path '.tools' $goArchive.filename) -DestinationPath .tools
& .\.tools\go\bin\go.exe version
node .tools/action-versions.mjs
node .tools/postgres-image.mjs
```

The ignored session helpers fetched official Go JSON/archive, GitHub release/tag
metadata and Docker Registry manifest metadata. They are local tooling, not runtime
dependencies or required fresh-checkout files. Go archive:
`https://go.dev/dl/go1.27.5.windows-amd64.zip`, SHA-256
`d32fac0b088b92c35df5c230fd5e8a71f3b68c5196c5c53dd349cbcb989e1847`, verified before
extraction. The downloaded Go executable reports `go1.27.5 windows/amd64`.
Resolved action SHAs and image digest are recorded directly in CI/Compose.
Official documentation/license links are recorded in `DECISIONS.md`.

An early `go fmt ./...` succeeded while archive extraction was still running;
`go vet ./...` then failed because the standard library had not finished extracting.
The command batch stopped there; unit tests/build were not run in that attempt.
This is recorded as a toolchain preparation failure, not a passing check.

### Verification results

Extraction completed successfully before the final checks. All Go command batches
used these process-local settings (no system-wide installation or `go env -w`):

```powershell
$env:PATH = (Join-Path $PWD '.tools/go/bin') + ';' + $env:PATH
$env:GOCACHE = Join-Path $PWD '.cache/go-build'
$env:GOMODCACHE = Join-Path $PWD '.cache/go-mod'
$env:GOTOOLCHAIN = 'local'
```

| Command/check | Actual result |
| --- | --- |
| `go version` | `go version go1.27.5 windows/amd64` |
| `go fmt ./...` | Passed; final run made no formatting changes |
| `go vet ./...` | Passed, exit 0 |
| `go test -count=1 ./...` | Passed both packages: CLI 0.032s, config 0.036s |
| `go build -trimpath -o bin/netdoctor.exe ./cmd/netdoctor` | Passed, native Windows AMD64 executable produced |
| `.\bin\netdoctor.exe version` | Passed, output `netdoctor dev`, exit 0 |
| `.\bin\netdoctor.exe config check config.example.json` | Passed, reported valid local settings, exit 0 |
| `.\bin\netdoctor.exe unknown-command` | Passed negative smoke check, safe usage message and expected exit 2 |
| `go test ./internal/config -run=^$ -fuzz=FuzzDecode -fuzztime=10s -parallel=2` | Passed, 7,992 fuzz executions, five seeds, package elapsed 11.342s; this is a robustness smoke check, not a performance benchmark |
| `go test -race ./...` | Blocked, exit 1: `-race requires cgo`; no supported C compiler installed. Not claimed as passed. Linux CI includes the check. |
| Clean-source Windows tests/build/smoke with `GOPROXY=off` | Passed; CLI tests 0.802s, config tests 0.390s; executable version and example validation passed |
| Linux AMD64 cross-compilation | Passed: application and both package test binaries compiled with CGO disabled. These ELF files were not executed on Windows. |
| Hosted Windows/Linux CI, native Linux runtime | Not run; no remote or usable Linux runtime available |
| Compose service/config execution | Not run; Docker/Compose unavailable. Image manifest resolved, YAML reviewed, no database started |

Linux compilation commands ran in a separate PowerShell process so their target
environment cannot affect subsequent native commands:

```powershell
$env:GOOS = 'linux'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
go build -trimpath -o bin/netdoctor-linux-amd64 ./cmd/netdoctor
go test -c -o bin/config-linux-amd64.test ./internal/config
go test -c -o bin/cli-linux-amd64.test ./cmd/netdoctor
```

For the clean-source check, the candidate source list came from
`git ls-files --cached --others --exclude-standard`. These files were copied with
`Copy-Item -LiteralPath` into `.cache/clean-source`, preserving relative paths.
Ignored tools, caches, local config and existing binaries were excluded. With
the original toolchain/cache paths retained and `$env:GOPROXY = 'off'`, these exact
commands ran from that source directory:

```powershell
go test -count=1 ./...
go build -trimpath -o bin/netdoctor.exe ./cmd/netdoctor
& .\bin\netdoctor.exe version
& .\bin\netdoctor.exe config check config.example.json
```

This validates source completeness on Windows but is not a hosted Git checkout
or a native Linux execution. The root repository remains uncommitted.

Repository hygiene checks also ran:

```powershell
git status --short
git remote -v
git diff --check
git ls-files --others --exclude-standard
git check-ignore .tools/go/bin/go.exe .cache/go-build bin/netdoctor.exe config.json .env secrets/postgres_password.txt reports/site.html data/db backups/site.dump
git check-attr text eol -- cmd/netdoctor/main.go README.md compose.yaml .github/workflows/ci.yml
Get-FileHash NETDOCTOR_BUILD_PLAN.md -Algorithm SHA256
rg -n --glob '!NETDOCTOR_BUILD_PLAN.md' --glob '!PROGRESS.md' 'BEGIN .*PRIVATE KEY|gh[pousr]_[A-Za-z0-9]{20,}|AKIA[0-9A-Z]{16}|password\s*[:=]\s*[^\s]' .
```

All listed private/generated paths were ignored; examples and source remain
visible to Git. Attributes resolve to LF. Direct byte checks confirmed Go source
contains no CR bytes; new project text files have no trailing whitespace. The
credential-pattern search found no matches, and a manual review found only
explicit synthetic secret strings in tests. This is a limited source review, not
a claim that ignore rules or a regex can detect every possible secret. Since files
are untracked, `git diff --check` alone does not validate their whitespace; the
direct text checks covered them. No remote is configured.

### Known limitations and next task

No network/device access, host changes, production data, real credentials or
database service were used. Docker/Compose runtime validation, native Linux tests,
Linux race checks and hosted Windows/Linux CI remain pending. No hosted repository
was supplied; creating/publishing one is not part of this implementation.

Next: Phase 0 owner review and remaining environment verification. Run the matrix on a private
remote to close the hosted CI gate. Only after owner authorization should Phase 1
start with the offline normalized model and synthetic VLAN-001 scenarios. Name
and license approval remain required before public release.
