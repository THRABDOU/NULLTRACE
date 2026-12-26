# NULLTRACE roadmap

The next goal is a reliable first run on a clean Windows or Linux machine.
A new operator should be able to explore a synthetic case, start local
history, close the application and return to the same records.

[Start from source](../README.md#install-from-source) · [Test guide](TESTING.md) · [Release checklist](RELEASE.md)

## Current evidence

| Area | Verified scope | Open question |
| --- | --- | --- |
| Offline diagnostics | Eleven synthetic cases cover trunk settings, neighbor evidence and uncertainty. | How accurately do the rules perform on independently labeled captures? |
| Local history | Disposable PostgreSQL 17.12, 18.7 and 19.0 tests covered migrations, persistence and recovery. | Can an operator recover a backup on a clean machine without developer assistance? |
| Dashboard | Chromium checks covered the demo, connected history, comparison and exports on Kali x86-64. | How do desktop launch and recovery behave across operating systems and browsers? |
| Distribution | Public source and experimental packaging scripts are available. | Which native artifacts are ready for a versioned release? |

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

Benchmark increasing synthetic inventories and history sizes. Record the
hardware, dataset, concurrency, elapsed time, memory use and database growth.
Measure dashboard responsiveness and cancellation latency. Publish operating
limits only after repeatable measurements.

### 6. Packaging and distribution

Test Windows and Linux packages on clean machines without development
toolchains. Check the executable, licenses, notices, checksums and rollback
procedure. Verify the local demo and persistent dashboard independently.

### 7. Release documentation and CI

Rehearse the installation instructions from a fresh checkout. Review
troubleshooting, screenshots, compatibility and known limitations. Verify
Windows, Linux and PostgreSQL jobs against the exact release candidate.

### 8. Experimental release

Review the [release checklist](RELEASE.md), unresolved risks and test
evidence with the owner. Obtain explicit approval for the revision,
version and artifacts before tagging or distributing binaries.
`v0.1.0-experimental` is a candidate label.

## Longer-term ideas

Additional vendor adapters, LLDP, new rules, historical trends, topology
views, report templates and localization remain proposals. Each needs a
specific use case, representative evidence and a validation plan.
