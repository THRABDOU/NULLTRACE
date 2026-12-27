# NULLTRACE roadmap

[v0.1.0-experimental](https://github.com/THRABDOU/NULLTRACE/releases/tag/v0.1.0-experimental) is available for Windows and Linux x86-64.
See the [installation and verification guide](EXPERIMENTAL.md) before use.

[Start from source](../README.md#install-from-source) · [Test guide](TESTING.md) · [Release checklist](RELEASE.md)

## Current evidence

| Area | Verified scope | Open question |
| --- | --- | --- |
| Offline diagnostics | Eleven synthetic cases cover trunk settings, neighbor evidence and uncertainty. | How accurately do the rules perform on independently labeled captures? |
| Local history | Disposable PostgreSQL 17.12, 18.7 and 19.0 tests covered migrations, persistence and recovery. | Can an operator recover a backup on a clean machine without developer assistance? |
| Dashboard | Chromium checks covered the demo, connected history, comparison and exports on Kali x86-64. | How do desktop launch and recovery behave across operating systems and browsers? |
| Distribution | The first prerelease includes two unsigned archives and SHA256 checksums. | How does installation behave on a clean Windows desktop without development tools? |

These are development results. The [progress journal](PROGRESS.md) records
the environment and limitations of each run. Physical switch models and
firmware remain [unverified](SUPPORTED_DEVICES.md).

## Milestones and completion criteria

### 1. Installation, startup and recovery

The [source launcher](LAUNCHER.md) passed the automated lifecycle checks on
[Windows and Linux](https://github.com/THRABDOU/NULLTRACE/actions/runs/51961383875).
Windows used the fixed supervisor for both application versions.
Interactive Windows sign-in and profile permissions still need review. Detect missing prerequisites, occupied ports and incompatible
database versions before touching existing data. Let the operator try
the demo without setting up PostgreSQL.

Verify a clean install, a second launch, a restart after interruption and
an upgrade with existing history. Confirm that uninstall preserves user
data unless the owner deliberately requests removal. Every failed step
should explain what happened and how to recover.

### 2. Usability and reliability

**Further validation deferred.** Walk through an empty inventory, a partial audit, a canceled job and a
comparison with missing evidence. Check keyboard navigation, reduced
motion, narrow screens and offline report printing. Record reproducible
failures and add a regression test for each fix.

### 3. Security and data recovery

The launcher now [verifies a logical backup](LAUNCHER.md#verified-history-backups)
by restoring into a separate database and comparing row counts and content.
Local checks covered PostgreSQL 18 and 19 on Linux. Desktop grants and
session revocation were tightened. See [retention guidance](HISTORY.md#choosing-a-retention-period).

**Open work** includes archive encryption, automated recovery on a new host,
interruption cleanup, Windows permissions, export privacy and scheduled
dependency checks. Keep these items open during controlled validation.

### 4. Controlled validation

**In progress.** The [offline scoring guide](VALIDATION.md) covers the synthetic
baseline and private label files. Independent field cases remain outstanding.

Use independently labeled, authorized evidence. Document the device model,
firmware, collection conditions and expected result for each case. Report
false positives, false negatives and unknowns separately. Restrict support
claims to the combinations actually verified. See the [validation record](RELEASE.md#authorized-lab-record).

### 4A. GNS3 workspace

[Project import, controller reads and audit comparison](GNS3.md) are
implemented. Verify authentication, refresh and interface labels on
authorized controller versions before declaring support.

### 4B. Reproducible virtual labs

The synthetic two-switch layout covers eleven audits. Repeat the cases
with authorized appliance images and independently recorded expectations.
Document versions, evidence completeness and discrepancies. Keep physical
hardware claims separate.

### 5. Performance and scale

**Local synthetic baseline complete.** [Measurements and reproduction](PERFORMANCE.md)
cover parsing, paired switches, rings with partial evidence, peak memory,
worker throughput, cancellation, PostgreSQL growth and desktop browser
interactions. See [milestone tests](TESTING.md#milestone-tests).

Benchmark increasing synthetic inventories and history sizes. Record the
hardware, dataset, concurrency, elapsed time, memory use and database growth.
Measure dashboard responsiveness and cancellation latency. Publish operating
limits only after repeatable measurements.

### 6. Team View and QR sharing

**Implemented.** [Team View](TEAM_VIEW.md) includes redacted
exports, HTTPS invitations, approval and streamed updates. Same-host LAN
tests covered two Chromium viewers. A physical phone, independent trust
stores and native Windows sharing remain unverified.

1. Define the read-only data available for a single selected investigation.
   Show a preview of redacted topology, GNS3 wiring, VLAN findings and
   progress. Exclude credentials, device addresses, raw captures and controls.
2. Generate short-lived, single-use invitations locally. Offer both a QR
   code and a copyable link. Require operator approval for each viewer.
3. Stream updates to approved viewers. Show a persistent sharing indicator,
   active viewer count, expiry, individual revocation and a stop action.
4. Verify expiry, replay rejection, session isolation, disconnect and
   revocation during live updates. Test desktop and narrow browsers on
   an authorized LAN. Confirm no listener remains after stopping.

### 7. Packaging and distribution

**[Windows and Linux package tests passed](https://github.com/THRABDOU/NULLTRACE/actions/runs/52067335194).** [Private staging](RELEASE.md#private-archive-checks)
builds separate Windows and Linux archives. The [package tests](TESTING.md#package-verification)
cover isolated execution, demo and connected dashboards, restart and rollback.
Linux passed the empty-filesystem check and PostgreSQL 19 rehearsal. Hosted
runners have development tools installed. Record clean desktop evidence
separately before distributing a candidate.

Test Windows and Linux packages on clean machines without development
toolchains. Check the executable, licenses, notices, checksums and rollback
procedure. Verify the local demo and persistent dashboard independently.

### 8. Release documentation and CI

**[Source rehearsal completed for `c3477b3`](RELEASE.md#source-installation-rehearsal).**
The fresh Linux checkout covered demo, CLI, launcher and manual history.
Documentation and synthetic screenshots were reviewed against this build.
Windows, Ubuntu and PostgreSQL CI passed for that revision. Repeat all
three jobs on the revision selected for publication.

### 9. Experimental release

**Published 27 December 2026.** [v0.1.0-experimental](https://github.com/THRABDOU/NULLTRACE/releases/tag/v0.1.0-experimental) points to
`b6f9320`. [Windows, Ubuntu and PostgreSQL CI](https://github.com/THRABDOU/NULLTRACE/actions/runs/52070445092) passed for that commit.
The two archive hashes matched the locally verified builds. See the
[release notes](EXPERIMENTAL.md) for known limitations.

### 10. Open the demo from the executable

**In development.** Make the first run work without a terminal command,
Node.js, Go, PostgreSQL, sign-in or network access beyond loopback.

1. Open the extracted executable to launch Arcade Lab in the default
   browser. Keep a local URL available if automatic launch fails.
2. Provide the guided tour, offline GNS3 import and report download.
   Keep saved history and operator actions separate.
3. Stop with **Exit demo** and shut down after the last tab stops checking
   in. Confirm that reopening the executable starts a fresh demo.
4. [Verify the extracted package](TESTING.md#standalone-demo) on Linux and
   Windows, including a manual launch from each desktop file manager.

5. Offer optional [QR invitations](TEAM_VIEW.md#invite-a-teammate) in the
   standalone demo. List private addresses, guide certificate setup and
   verify viewer approval, redaction and shutdown. Validate with a physical
   phone on a trusted LAN before marking desktop acceptance complete.

The published v0.1.0-experimental packages still require a command.
The new behavior is confined to development builds pending validation.

## Longer-term ideas

Additional vendor adapters, LLDP, new rules, historical trends, topology
views, report templates and localization remain proposals. Each needs a
specific use case, representative evidence and a validation plan.
