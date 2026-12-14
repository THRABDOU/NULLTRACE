# NULLTRACE release-readiness review

> **Historical review.** This audit predates public source publication, hosted CI
> and Kali validation. See [current verification](RELEASE.md) and the
> [roadmap](ROADMAP.md) for the remaining binary release criteria.

**2026-12-12 · Local experimental candidate · NOT READY**

The working tree passes local functional checks and can be staged for owner
review. Hold publication pending name review and the remaining validation gates.
There is no commit, tag, public release or remote in the inspected repository.
This report describes a source snapshot, not independently certified software.

**Subsequent typography update** — The original audit below predates the
Oxanium counter change. The lock now contains 95 dependency entries.
See [progress](PROGRESS.md) for the updated build, screenshots, verification
and [font notices](../THIRD_PARTY_NOTICES.md). The release gates still apply.

## Structure and change review

The initial 154 candidates already formed a modular Go monolith with a
separately built React interface. Entry points delegate to shared application
services. Parsers produce typed observations, topology reconciles links and
rules evaluate evidence. PostgreSQL, SSH, HTTP and presentation have distinct
boundaries. See the [source map](ARCHITECTURE.md).

That layout is retained. Moving package-local tests, Go embed targets, SQL
migrations, the synthetic corpus or the renderer would create path changes
without improving isolation. No files were relocated or removed from the
candidate source set. No dependency or framework was added. No diagnostic
logic, API routes, payloads, database schema, renderer behavior or CSS changed.

| Area | Files and treatment |
| --- | --- |
| Added | LICENSE, NOTICE, THIRD_PARTY_NOTICES.md, CHANGELOG.md, CONTRIBUTING.md, SECURITY.md, this report, .github/ISSUE_TEMPLATE/bug_report.md and .github/pull_request_template.md |
| Documentation | README.md, docs/ARCHITECTURE.md, docs/DASHBOARD.md, docs/RELEASE.md, docs/DECISIONS.md, docs/PROGRESS.md and docs/examples/dashboard.png. The regenerated phone screenshot matched its original hash. |
| Identity | cmd/nulltrace/main.go, web/index.html, web/src/main.tsx, web/src/Guide.tsx and web/package{,-lock}.json. Corrected the guide's obsolete link color. |
| Build and attribution | scripts/package.mjs, web/notices.mjs, web/src/ascii.ts (credit comment only), .gitignore |
| Verification | .github/workflows/ci.yml, web/tsconfig.json, web/browser.mjs, internal/api/dashboard_test.go |

Go module verification and tidy checks, strict TypeScript unused-symbol checks
and reference searches found no justified dependency or feature deletions.
Generated training.json is tested against the CLI. The optional web/dist
directory is generated before a tagged Go build. Local tools, caches,
previous experimental stages and generated databases are ignored and excluded.
Keep the original plan and historical logs intact. NetDoctor remains in
historical records, configuration fallbacks, the API v1 CSRF header, local
database and Compose settings, test contracts and ignore rules. These names
are intentional.

## Licensing and provenance

The owner confirmed the copyright line in [NOTICE](../NOTICE) as
`Copyright 2026 T.Abdellah`. The original project uses [Apache-2.0](../LICENSE).
The root file matches
the [official text](https://www.apache.org/licenses/LICENSE-2.0.txt) byte for byte
with SHA-256 `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30`.
[Third-party notices](../THIRD_PARTY_NOTICES.md) list all 12 linked Go modules,
the runtime, JS libraries, generated helpers, fonts, icons and reference
sources. Build output includes license texts and relevant Go patent grants.
All 94 dependency entries in the npm lock had registry sources, integrity
fields and declared licenses. Development-only platform packages are excluded
from the release. The lockfile is the version inventory for these tools.

The installed Taste reference matched the pinned upstream ascii-shade source
after line-ending normalization. Its MIT text is included. A whitespace-normalized
comparison found no matching lines of 24 or more characters with the custom
renderer. The two implementations share techniques. WebdesignSkills and
Impeccable were reviewed as development references. No shipped skill folder,
GSAP runtime, third-party shader, external photograph, proprietary illustration
or vendored dependency tree was identified. The signal paths and instrument
graphics live in the application source. This is a source and package audit.
An empty Git history cannot establish original authorship of every snippet.
No incompatible runtime license was identified. This is not legal clearance.

## Publication safety

Git reported zero tracked files, zero commits across all refs and no
unreachable objects. Because the branch is unborn, an empty Git diff cannot
demonstrate a clean change set. We compared nonignored paths and SHA-256
hashes before and after work. No original candidate disappeared.

Gitleaks checked prospective source text with standard go.sum digests
excluded. Reviewed example PNGs visually. Searches for personal paths, keys,
credentials, addresses and device data found test strings, documented
loopback endpoints, reserved example addresses and the disposable CI
PostgreSQL credential. No real secrets or customer captures were identified
in publication candidates. There are no historical commits to remediate.
The local ignored cache contains a generated PostgreSQL password file,
cluster data, smoke-test records and logs. Never upload that directory,
the tools directory, local environments or a zip of this workspace.
Rotate any exposed credentials and investigate access before publication.

No public API listener or collection scope was added. The CI workflow has
read-only contents permission, pinned actions and no publication step.
The SSH path still requires verified keys. A bearer token covers the entire
local database. Reports, logs and backups require operator protection.

## Verification matrix

| Check | Local result |
| --- | --- |
| Baseline | Both Go test variants passed, 16 frontend tests passed, browser checks and lab consistency passed before source changes |
| Clean source copy | npm ci, strict TypeScript, Vite production build, 16 Vitest cases, browser suite, tagged Go tests, build and lab comparison passed without existing node_modules or dist |
| Static checks | gofmt, go vet with and without dashboard, go mod verify, go mod tidy -diff and Prettier passed |
| Backend | 13 Go packages with tests passed on Windows amd64. Dashboard race suite passed using local Zig. All six fuzz targets passed five-second smoke runs. |
| Database and process | PostgreSQL 17.12 on numeric loopback. API, execution and history integration passed. The Windows binary served health, denied unauthenticated catalog access, accepted authenticated requests and loaded the embedded dashboard through browser login. The temporary instance was stopped. |
| Synthetic cases | 11 scenarios and 12 captures matched. The mismatch case reported VLAN 30 on one side. Incomplete evidence returned UNKNOWN. Both incident examples ran offline. |
| Visual checks | Brave/Chromium production preview, seven widths from 320 to 1440, desktop and phone screenshots, keyboard tracing, all three forms, pause/resume, cursor appearance and fade, reduced motion, dialogs and exports passed. The phone image was byte-identical. The desktop tagline changed. No CSS or animation code change. |
| Security | npm audit and govulncheck for source and both staged binaries reported no known vulnerabilities. No Gitleaks findings in candidate text. Scanner coverage is limited to scanned inputs and current databases. |
| Packaging | Windows and Linux amd64 cross-target stage with embedded UI, four synthetic results, notices and SHA256SUMS verified. Native Windows CLI smoke passed. No Linux execution or hosted CI result claimed. |

Initial cursor checks counted transparent RGB data and then attempted to
hover beneath a neighboring readout. The final check samples visible alpha in
an unobstructed region before, during and after pointer activity. Vite still
emits two Lucide module directive warnings. Windows initdb logged restricted
token errors before completing successfully. PostgreSQL readiness and tests
were verified separately. No physical phone, real network gear or other
browser engine was tested. No field accuracy or timing claim is supported.

## Remaining decisions

**Release blockers**

- Resolve public identity review. An [unrelated security tool](https://github.com/olekgolus11/nulltrace)
  already uses NullTrace. This is a discoverability and clearance question,
  not a finding of infringement. Owner review is outstanding.
- Complete the master plan's native Linux and hosted verification and
  authorized equipment validation before claiming completion of its
  release gates. No real-device operation was authorized for this audit.

**Important improvements**

Enable a monitored private security reporting channel, protect the default
branch and verify runner tool versions. Keep unsupported hardware explicitly
unverified. Review the warning output on the next compatible Lucide update.

**Optional improvements**

Add independently verifiable artifact signatures and a machine-readable
software bill of materials. Test additional browser engines and physical
small-screen devices.

## Manual publication sequence

1. Resolve the blockers. Review [security guidance](../SECURITY.md), the
   license scope and all examples. Never upload ignored workspace contents.
2. Review `git status --short --untracked-files=all`. Stage only reviewed
   files. Inspect `git diff --cached --stat`, `git diff --cached --check`
   and the full staged diff. Run the source scan again.
3. Create the initial commit yourself. Use a private remote first, enable
   private reporting and run the Windows, Linux and PostgreSQL workflow.
   Review logs and scan the resulting history before making it public.
4. Complete [release verification](RELEASE.md) on the chosen revision.
   Agree on the version, create a matching tag manually and rebuild from a
   clean checkout. Verify the manifest and keep every notice with the binaries.
5. Publish only after owner approval. Document exactly which platforms,
   firmware and checks were verified. No automated publishing is configured.

**Verdict — NOT READY**
