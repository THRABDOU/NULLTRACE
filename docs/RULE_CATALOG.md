# Rule catalog

## VLAN-002 v1

For each candidate link, require reciprocal confirmed neighbor evidence, complete
parsed trunks and native VLANs in 1 through 4094. Equal values pass. A mismatch
warns about potential untagged traffic separation and lists both values. Missing
or ambiguous evidence yields UNKNOWN. Verify intended tagging at both ends.
The synthetic native-mismatch scenario isolates this rule with identical allowed sets.

## IF-001 v1

Evaluate a single interface with timestamped administrative and operational state.
An explicitly intended-up interface passes when both are up. Down state warns
about possible service loss. Missing intent, unused ports or missing state yield
UNKNOWN without a fault claim. Verify intended use and compare both peer states.

## IF-002 v1

Compare two timed cumulative ingress error counts for one interface in the same
verified epoch. Zero delta passes. A positive delta warns that errors accumulated.
Report the delta, interval and events per second. Two readings support one rate,
so rate acceleration remains unknown. Missing counts, decreases, epoch changes,
reversed times and intervals outside 1 second through 1 hour yield UNKNOWN.
Repeat observations and inspect the peer and physical path before diagnosing loss.
See [incident examples](INCIDENTS.md) for drop and utilization calculations.

## VLAN-001, version 1 — Allowed VLAN consistency

Scope: one observed link. Implementation: `internal/audit/vlan.go`.
This is the only rule implemented in Phase 1. No other master-plan rule is implied.

Prerequisites:

- Both endpoint devices resolve to the supplied inventory.
- Reciprocal neighbor observations confirm the same interfaces, with no competing
  peer claims at either endpoint. Self-links and ambiguous identities do not pass.
- Complete supported trunk observations exist at both interfaces. Both must be
  observed trunking, with explicitly parsed, sorted unique allowed VLAN sets.
- References to complete source observations and source lines must be present.

Evaluation uses set difference: `only_a = allowed_a - allowed_b` and
`only_b = allowed_b - allowed_a`. Their union is the symmetric difference.
The graph sorts endpoint keys to give A and B stable meanings and each result
uses a stable rule/version/link ID. VLAN order, duplicate members and equivalent
ranges do not cause differences. `none` is a known empty set; missing data is null
and never treated as an empty set. Only allowed sets are compared, not active or
forwarding sets, native VLANs, administrative intent or traffic connectivity.

| Outcome | Meaning | Severity |
| --- | --- | --- |
| `PASS` | Prerequisites complete and allowed sets equal | info |
| `FAIL` | Prerequisites complete and sets differ | warning |
| `UNKNOWN` | Unconfirmed/conflicting/unresolved link, missing/unsupported/truncated evidence, or invalid prerequisites | info |
| `EXCEPTED` | A difference exactly matches a documented intentional exception | info |

The explicit exception must match the rule ID, canonical link ID, exact directional
`only_a` and `only_b` sets, and contain a nonblank reason. It cannot turn UNKNOWN
into a pass, approve a different VLAN, cover another link or approve the reverse
direction. Phase 1 supplies only embedded synthetic policy; it does not import
arbitrary policy files or run user code.

For UNKNOWN, JSON difference fields are null and text says not evaluated. With
no observed links, there are no link findings and the report assessment is UNKNOWN;
no edge is manufactured. An unpaired observed trunk also makes report coverage
incomplete even if a separate confirmed link passes. A FAIL can coexist with
`complete: false`; the known warning is preserved alongside the incomplete coverage.
EXCEPTED is distinct from PASS. Report completeness refers to supplied observations,
never complete visibility of a physical network.

Example: synthetic SW-A allows 10,20,30 and SW-B allows 10,20. VLAN 30 is reported
only at A with references to both trunk observations and reciprocal CDP rows.
This is a potential inconsistency, not a proven cause of an incident. Verify design
and affected endpoints before independently applying any change outside NULLTRACE.

Current validation: table-driven synthetic scenarios, unit tests, CLI checks and
parser fuzzing. No real equipment or firmware has been validated.
