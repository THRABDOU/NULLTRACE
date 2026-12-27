# Manual release verification

[v0.1.0-experimental](https://github.com/THRABDOU/NULLTRACE/releases/tag/v0.1.0-experimental) is an unsigned public prerelease for Windows
and Linux x86-64. The [tagged revision](https://github.com/THRABDOU/NULLTRACE/commit/b6f93200c60e6ad3b1dca08968fad127f077b9fd)
passed [Windows, Ubuntu and PostgreSQL CI](https://github.com/THRABDOU/NULLTRACE/actions/runs/52070445092).
See [installation instructions](EXPERIMENTAL.md) and the
[historical release audit](RELEASE_READINESS.md).

Use the synthetic scenarios first. Do not install on a production management
host or connect to real equipment on the basis of these results.

## What has been exercised

The [source revision `c3477b3`](https://github.com/THRABDOU/NULLTRACE/commit/c3477b35c8e8b6b8d9d86252172c30a2df10dcd9)
passed [Windows, Ubuntu and PostgreSQL CI](https://github.com/THRABDOU/NULLTRACE/actions/runs/52067335194).
The [rehearsal record](#source-installation-rehearsal) covers that revision.
Check every new candidate separately before distribution.

| Area | Evidence | Remaining limit |
| --- | --- | --- |
| Windows amd64 | Native Go tests, packaged CLI, Edge demo, saved sites, upgrade and rollback | Interactive desktop sign-in and an installation without developer tools remain unverified |
| Linux amd64 | Kali source rehearsal, isolated offline package, hosted race and fuzz tests, browser and rollback checks | Clean desktop installation and physical network validation pending |
| Cisco IOS-style VLAN and CDP | Offline fixtures and controlled SSH test doubles | Zero physical devices, models or firmware versions verified |
| Discovery and cancellation | Synthetic scope, blocked-probe cancellation, storage and authorization tests | No real network campaign |
| History and dashboard | Snapshot comparisons, stored audits, JSON and HTML, missing evidence and keyboard tests | Single local operator. Team View offers separately approved read-only access |
| Incident ranking | Supplied synthetic case evidence | No measured diagnostic accuracy or field timing |

The [mismatch example](examples/synthetic-mismatch.json) reports a VLAN
difference on an observed synthetic pair. [Incomplete evidence](examples/synthetic-incomplete.json)
shows why a missing observation cannot support a pass. These are regression
examples, not independent field measurements.

### Source installation rehearsal

On 27 December 2026 a fresh GitHub clone on Kali Linux x86-64 used Go
1.27.5, Node.js 26.15.0, npm 12.2.3 and disposable PostgreSQL 19.0.
Local toolchains and dependency caches were available.

| Check | Observed result |
| --- | --- |
| Offline CLI | Module verification and build passed. The mismatch failed as expected. Incomplete JSON matched the checked-in example. Both incident examples ran. |
| Synthetic UI | 34 web tests and the Chromium suite passed. Reviewed the [desktop](examples/dashboard.png) and [narrow](examples/phone.png) views with synthetic data. |
| Connected launcher | Doctor, first build, sign-in, disconnect, reconnect, stop and verified backup passed. A test file handler passed the temporary launch page to headless Chromium. |
| Manual history | The README walkthrough imported a site, recorded two synthetic audits, listed snapshots and exported HTML with the application role. |
| Dependency checks | npm and govulncheck reported no known vulnerabilities in the tested inputs. Gitleaks reported no findings in the scanned history. Repeat scans on release day. |

The browser checks used a temporary profile. Native desktop file handling,
independent phone trust, live GNS3 appliances and physical switch compatibility
remain unverified. Do not infer device support from synthetic results.

## Build and install locally

From a trusted checkout use Go 1.27.5. See the [README](../README.md#install-from-source)
for tested Node.js and npm versions. The first dependency download needs registry access. Use npm.cmd
on Windows where appropriate. Run from the repository root.

```text
go mod download
go mod verify
npm --prefix web ci --no-audit --no-fund
npm --prefix web run test:ci
npm --prefix web run build
go vet -tags dashboard ./...
go test -tags dashboard -count=1 ./...
node scripts/package.mjs
```

## Private archive checks

Build only from reviewed source and a fresh web build. The staging script
requires Windows or Linux amd64. It creates a unique ignored directory under
bin, cross-compiles both platforms with the dashboard enabled and cgo disabled,
checks the host version and four offline outcomes, collects dependency
licenses, then writes and rereads SHA256SUMS. Discard incomplete stages on
failure. It does not sign, publish, tag or copy operator configuration.
Checksums detect changes only when compared with a trusted manifest.

The build host needs tar with gzip support. Each
`nulltrace-<version>-<platform>-amd64.tar.gz` contains a single binary,
four synthetic JSON examples, the experimental warning, license, notices
and an internal SHA256SUMS. The script extracts both archives, compares
the complete file lists and bytes, then runs the native version and four
audits with only the extracted directory on PATH.

First verify the outer manifest from a trusted build. Extract the matching
archive into a new private directory using `tar -xzf <archive> -C <directory>`.
Repeat the checksum check inside that directory before execution. Both
manifests use the same format. In each directory verify with `sha256sum -c SHA256SUMS` on Linux. On Windows
use PowerShell.

```powershell
Get-Content -LiteralPath SHA256SUMS | ForEach-Object {
    $hash, $file = $_ -split '  ', 2
    if ((Get-FileHash -Algorithm SHA256 -LiteralPath $file).Hash -ne $hash) {
        throw "Checksum mismatch for $file"
    }
}
```

Keep the matching binary, notices and experimental warning in an owner-only
directory. On Linux set the executable mode to 700 after transfer. On Windows
restrict access through the directory ACL. Run without elevation. Try
`./nulltrace-linux-amd64 audit --offline matching` or
`.\nulltrace-windows-amd64.exe audit --offline mismatch`. Expect PASS and
FAIL respectively. Use [dashboard setup](DASHBOARD.md) with that same binary
for authenticated local history. The packaged binary requires no Node runtime.
Use a separately provisioned local PostgreSQL database for persistence.

### Clean-machine and rollback rehearsal

1. On a standard user account without Go, Node or a source checkout,
   verify the archive and run the native version and four offline audits.
   Compare JSON with the bundled examples. Record the OS and build hash.
2. For the embedded dashboard, use a disposable [history database](HISTORY.md).
   Migrate as the database owner, switch to the application role and start
   `serve --open --listen 127.0.0.1:8080`. Open
   `http://127.0.0.1:8080/?demo=1` separately to verify the synthetic demo.
   In the connected tab save a synthetic site. Restart and verify it remains.
3. Before upgrading, retain the previous verified directory and test a
   backup restore into a separate database. Stop the old process and use
   a fresh directory for the candidate. Repeat the checks.
4. To roll back, stop the candidate and verify the previous checksums.
   Where schema compatibility is unknown, point the previous binary at
   the restored pre-upgrade database. Keep the upgraded database intact
   for reconciliation of later writes. Verify saved history before resuming.

## Review before distribution

- Check the actual dependency closure and licenses in THIRD-PARTY.txt.
  Retain LICENSE, NOTICE and THIRD_PARTY_NOTICES.md with both executables.
  The Go modules use MIT or BSD-style notices. The web runtime includes MIT,
  ISC and OFL notices. Dev and platform-specific npm dependencies also list
  Apache-2.0, BSD-3-Clause and MPL-2.0. Review obligations again if shipping
  tools or dependencies separately. See the [license](../LICENSE) for original code.
- Run `npm --prefix web audit`, `govulncheck -tags dashboard ./...` and
  `govulncheck -mode binary <binary>` on both outputs. Also run
  `node scripts/scan.mjs` with Gitleaks on PATH or GITLEAKS_PATH set to the
  executable. It checks current tracked and nonignored untracked text, skipping
  standard go.sum digests. Review the two screenshots visually. Scan commit
  history separately before publication. Ignored operator files are outside
  the working-tree check. Scanners do not prove absence of sensitive data.
- Review the exact SSH profile in internal/transport/ssh.go. Only
  `show interfaces trunk` and `show cdp neighbors` are admitted. Verify
  known_hosts independently, use a dedicated read-only identity and stop on
  any key mismatch. Keep secrets out of arguments, reports and screenshots.
  API tokens cover the entire local database. Use a fresh token each session
  and stop the process afterwards. Restrict database privileges, logs,
  backups, browser downloads and the user's configuration directory.
- History is retained until explicitly deleted. Agree on a retention period,
  encrypted backup location, recovery test and authorized custodian before
  capture. Review baseline protection and cascading deletion in
  [history](HISTORY.md). Expire exports and backup copies separately.
- Review Windows, Linux and PostgreSQL CI logs for the candidate and execute
  the packaged app on Linux against a disposable migrated database. Verify
  login, embedded assets and an offline report. Test race detection and the
  PostgreSQL suite. No workflow here deploys or publishes anything.

## Authorized lab record

Before any live test record the owner's written approval, precise targets,
protocol, time window, approved read-only role, verified keys, stop conditions
and retention decision privately. Keep credentials and real device output
outside the repository. Use the [controlled workflow](DISCOVERY.md) only
within that scope. Stop on expiry, unexpected identity, extra targets, or
device distress. Never change network configuration to create a test case.

For each independently labeled existing pair record anonymized model/firmware,
evidence completeness, expected versus observed VLAN findings, duration,
resource use and reviewer disposition. Cover an aligned trunk and an asymmetric
trunk, plus missing evidence. Validate scope rejection, cancellation and
snapshot comparison. Record unknowns separately from passes. Include sample
size and denominators for any accuracy claims. Recheck sanitized examples
with the owner. No such field data has been collected.

## Troubleshooting and release decision

| Symptom | Action |
| --- | --- |
| Missing embedded dist assets | Run the web build before compiling with the dashboard tag |
| Connection refused or invalid token | Check launcher status and use the latest signed-in tab. For manual access verify the numeric loopback URL, token and application role. |
| HTTP 403 | Check exact origin and approved operation scope. Keep protections enabled |
| Incomplete or unknown finding | Inspect source lines, parser capability and reciprocal evidence |
| Host key mismatch | Stop and reverify identity independently |
| Snapshot comparison unavailable | Check site, device, schema, source, parser version and completeness |

Keep staged binaries local until the owner approves the name, license,
source revision, evidence and distribution. After approval and the required
checks, tag the reviewed commit with the agreed version, rebuild from that
clean tag, recheck both native artifacts and publish only the approved files
and their matching manifest. Never publish the working directory. A stronger
support claim requires measured hardware evidence.
