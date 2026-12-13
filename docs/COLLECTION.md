# Phase 2 manual inventory and experimental collection

For current bounded multi-device collection, explicit topology identity and
persisted cancellation/recovery, use the [Phase 4 workflow](DISCOVERY.md).
The single-device command below remains a serial diagnostic path.

Implementation is verified with an ephemeral SSH server on loopback only. No
physical Cisco model or firmware is verified. The real-device acceptance gate is
pending. Do not interpret local test success as compatibility with your equipment.

## Inventory without network access

These examples use documentation addresses and do not authorize contact with them:

```powershell
.\bin\nulltrace.exe site create --out lab.site.json --name lab --scope 192.0.2.0/29
.\bin\nulltrace.exe device add --file lab.site.json --out lab-devices.site.json --device sw-a --address 192.0.2.1
```

On Linux, use `./bin/nulltrace`. Each mutation writes a new file; existing files
are never overwritten. This deliberately small file inventory precedes Phase 3's
database. Use a new output name for each edit, review it, and retain/delete old
copies according to your organization's policy. File mode is 0600 on Unix;
use an account-private directory and appropriate ACLs on Windows. Inventory contains
potentially sensitive site/address metadata, never device passwords. `*.site.json`
is ignored by Git. Custom filenames still need appropriate exclusion and review.

Only numeric IPs and canonical CIDRs are accepted. Maximum scope: 64 entries and
4096 addresses, conservatively counting overlap. Maximum manual inventory: 256
devices and 64 KiB. Device IDs and site names are limited to simple ASCII IDs.
Every load, addition, selection and SSH connection revalidates scope. No DNS,
automatic neighbor expansion, probing or credential guessing occurs.

## Before an actual collection

Obtain the network owner's approved target, time window, SSH protocol/account and
read-only command profile. Confirm the target model/software supports the two show
commands below. Use a least-privileged account; NULLTRACE never requests enable or
configuration mode. The `--authorized` flag is the operator's confirmation of this
approval, not a substitute for obtaining it.

Prepare an OpenSSH `known_hosts` file from host keys verified out of band with the
device owner or console. For non-default ports use OpenSSH's `[address]:port` form.
NULLTRACE does not learn, update or bypass keys. Unknown, changed or revoked keys
fail closed. An unauthenticated key scan alone is not identity verification.

When authorized, replace the documentation inventory with approved addresses and run:

```text
nulltrace collect --file approved.site.json --device sw-a --user approved-user --known-hosts verified-known_hosts --authorized
```

The password is requested interactively without echo. Password arguments,
environment variables, redirected stdin and committed credential files are not
accepted. The byte buffer is cleared after collection, but Go/SSH may retain string
copies until garbage collection; no comprehensive memory-erasure claim is made.
Public-key/agent authentication and keyboard-interactive authentication are not
implemented in this initial profile. There is no plaintext fallback.

## Session and evidence behavior

The fixed profile requests exactly `show interfaces trunk` and `show cdp neighbors`
over one SSH shell/PTY. It never exposes arbitrary command execution. No terminal
configuration commands are issued. Only modern supported SSH algorithms are enabled;
legacy devices may therefore be incompatible.

A collection has a 30-second total deadline, including dialing, authentication,
channel setup and both commands. Ctrl+C cancels collection by closing the connection.
Each response is capped at 64 KiB including terminal-control bytes and at 32 pager
continuations. Only `--More--` is recognized and answered with a space. Simple
hostname prompts ending `>` or `#`, command echo and CRLF are handled. Unrecognized
terminal escapes, login dialogs, configuration-mode prompts, alternate pagination
and changing prompts fail or time out safely. No automatic retries occur.

Raw output is transient and is never logged, persisted or returned in JSON. Obvious
credential markers conservatively invalidate an observation before parsing. Errors
are fixed messages without server text, passwords, paths or returned configuration.
Only normalized values from the existing strict parsers leave the adapter. Cisco
CDP capability preambles are replaced with blank lines, preserving source offsets.
Secret suppression may cause false UNKNOWN/partial results, which is preferable to
claiming complete evidence after filtering.

JSON is labeled `LIVE`/`live_ssh`, includes actual UTC observation timestamps and
command/parser provenance, and explicitly states unverified hardware support.
Unsupported commands produce partial results; transport failures stop the session,
preserve prior normalized observations and mark missing subsequent evidence.
Exit 0 means complete supported collection, 1 partial/failure or I/O error, 2 invalid
usage. No raw source excerpt is retained: line references identify transient command
response locations, not a stored recording. Inventory IDs are not automatically
matched to CDP device names, and this command does not claim live cross-device audit.

## Validation and pending work

Tests create synthetic keys/passwords at runtime, bind only `127.0.0.1`, and use
labeled `controlled_ssh_test` evidence. They exercise the actual SSH client and the
same parsers as offline scenarios. No external equipment is contacted by tests.
Native Linux and hosted CI/race checks remain pending in the current Windows
environment. Run the configured CI matrix before merging. Hardware testing must
record exact models/software, approval, commands and outcomes before support claims.
