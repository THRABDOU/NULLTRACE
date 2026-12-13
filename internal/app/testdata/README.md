# Synthetic audit fixtures

Phase 5 adds `trunk-native.txt` and `native-mismatch`. These isolate a
native VLAN discrepancy while keeping the allowed sets equal.

Every file in this directory was authored for automated tests and the OFFLINE
demo. None is a recording from a real device, network or customer. `SW-A`, `SW-B`,
`SW-UNLISTED`, `LAB-SW`, VLAN values and the fixed 2026-12-01 timestamp are synthetic.
There are no management addresses or credentials. Do not replace these fixtures
with production captures.

`scenarios.json` selects inputs and, for the exception example, a declarative
policy. It contains no expected outcomes. The application embeds these inputs and
runs actual parsers, topology reconciliation and VLAN-001. Expected results live
only in tests and documentation.

`ciscoios/*.txt` uses a deliberately narrow header-first command-output profile.
These are synthetic representations, not claims that a particular model/firmware
produces exactly this layout. See `docs/SUPPORTED_DEVICES.md` for grammar and limits.
The parser's line references are one-based lines in these files. Tests also
convert the same fixtures to CRLF in memory.

Active VLANs and forwarding VLANs intentionally differ from the allowed set in
the trunk fixtures. VLAN-001 must compare only the allowed set. The truncated and
unsupported files intentionally lack usable complete trunk evidence. Missing
observations are explicit manifest metadata, not fabricated empty command results.
