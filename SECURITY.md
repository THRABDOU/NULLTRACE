# Security policy

NULLTRACE is experimental. No stable version or long-term support branch
exists. Fixes are evaluated against the current source. Do not rely on a
release identifier as evidence of hardware or security certification.

## Private reports

Use **Security → Report a vulnerability** on the project's GitHub repository
when private vulnerability reporting is enabled. If unavailable, request a
private reporting channel from the maintainer without disclosing the issue.
Do not post vulnerability details in public issues, discussions or pull requests.

Include the revision, OS, affected component, impact and a minimal synthetic
reproduction. Remove credentials, internal addresses, customer names, raw
terminal output and sensitive logs. Do not test on third-party systems.

## Operator boundaries

- The API binds to numeric loopback. Do not proxy it to a network. The bearer
  token grants access across the local database. The desktop launcher generates its own credentials. Protect the temporary
  launch file and choose Disconnect then Sign out before sharing a browser. For manual API
  use, generate a fresh token for each session. Keep tokens and database URLs out of command arguments,
  logs and screenshots. Site IDs do not segregate users.
- [Team View](docs/TEAM_VIEW.md) uses a separate optional LAN listener.
  Use an approved subnet and a trusted server certificate. Protect the
  private key and invitation links. Match each pairing code privately,
  publish only reviewed snapshots and stop sharing before switching networks.
  Redacted topology can still disclose infrastructure.
- Keep live actions explicitly scoped and authorized. Use read-only accounts,
  independently verified host keys and the documented command allowlist.
  Stop on unexpected identity, scope or device behavior. No hardware platform
  has been verified for production use.
- Keep the database local with least-privilege roles. Separate migration
  privileges. Protect inventory, history, backups, CLI output and browser
  downloads. Deleting local records does not revoke exported copies.
- Treat exports as sensitive even if they contain no password. Topology,
  identifiers and timing may expose infrastructure.
- If a secret is exposed, revoke or rotate it promptly and assess access.
  Removing the current file alone leaves historical copies. Coordinate
  remediation with the repository owner before any history changes.

## Backup and sign-out precautions

[Verified backups](docs/LAUNCHER.md#verified-history-backups) contain
sensitive network evidence in an unencrypted archive. Keep both the archive
and its counts private. Verification checks data at creation time. Restrict
access to the stored copy, record its origin and restore only trusted files.
Uninstall leaves the data directory and backups intact.

If the dashboard cannot confirm disconnection or sign-out, restart the
local server before sharing the machine. Rotate any exposed manual API
token separately.

See [API protections](docs/API.md), [history retention](docs/HISTORY.md)
and [release checks](docs/RELEASE.md).
