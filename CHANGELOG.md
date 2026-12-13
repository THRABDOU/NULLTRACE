# Changelog

## Unreleased

The initial experimental candidate uses the local build identifier
`v0.1.0-experimental`. No tag or publication is implied.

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

See [release verification](docs/RELEASE.md) for build and validation limits.
