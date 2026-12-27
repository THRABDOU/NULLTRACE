# Changelog

## Unreleased

- Team View can now guide standalone and connected users through private
  address selection and a certificate request before creating QR invitations.
  LAN sharing remains off until explicitly started.

- Opening the dashboard executable starts a standalone synthetic demo.
  Use **Exit demo** to stop it. The demo runs without a database, access
  token, Go or Node.js. The `serve` command still opens saved history.

## [v0.1.0-experimental](https://github.com/THRABDOU/NULLTRACE/releases/tag/v0.1.0-experimental) · 2026-12-27

First public prerelease for Windows and Linux x86-64.

- Team View adds redacted local exports and optional operator-approved,
  read-only LAN sessions with single-use QR invitations.
- Windows and Linux archives include platform-specific checksums,
  notices and synthetic reports. Added package upgrade and rollback tests.
- GNS3 project import, optional read-only controller access and saved audit
  comparisons are available alongside an offline validation scorer.
- Offline CLI cases exercise IOS-style trunk and neighbor parsing, link
  reconciliation and allowed and native VLAN checks.
- Optional PostgreSQL history supports snapshots, baselines, stored audits
  and incident assessments from supplied measurements.
- The local dashboard provides synthetic labs, evidence references, topology
  inspection, snapshot comparisons and downloadable reports.
- Authorized collection and discovery have explicit scope and identity
  requirements. Physical device compatibility is unverified.
- NULLTRACE replaces the former NetDoctor identity. Existing configuration
  fallbacks and the API v1 CSRF header are retained.

### Desktop security and recovery

- Added a [verified backup command](docs/LAUNCHER.md#verified-history-backups)
  for stopped desktop installations. It checks restored rows across nine
  tables before publishing the archive. Archives require separate protection.
- Restricted the application role to the table and column permissions used
  by the current application. Existing desktop profiles receive these grants
  on `update`. Back up the stopped profile first.
- Added local credential file checks and a warning when sign-out cannot be
  confirmed. Successful sign-out also revokes pending launch codes.

### Documentation and validation

- Added a [roadmap](docs/ROADMAP.md) with acceptance criteria for onboarding,
  reliability, security, laboratory evidence and distribution.
- Expanded the README with separate demo, CLI and persistent history paths,
  a synthetic report walkthrough and troubleshooting.
- Corrected incident grants, snapshot comparison guidance and the offline
  case count. Recorded Kali development results separately from hosted CI.

See [release verification](docs/RELEASE.md) for build and validation limits.
