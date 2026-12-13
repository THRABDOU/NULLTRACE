# Phase 5 incident investigations

Run either synthetic case from the repository root. The CLI prints JSON.

```text
nulltrace audit --offline native-mismatch
nulltrace investigate --offline mismatch --input docs/examples/connectivity.json
nulltrace investigate --offline matching --input docs/examples/slow.json
```

The connectivity example combines an intended-up port observed down with an adjacent VLAN 30 discrepancy. Those observations warrant separate checks. The slow example measures 5 new errors and 2 drops in 10 seconds with 60% average ingress utilization. Averages alone cannot establish congestion. Both examples use synthetic measurements. They perform no active network checks.

## Investigate an existing collection

Use [history setup](HISTORY.md) and run `nulltrace history migrate` with the migration role. Give the application role SELECT and INSERT on incidents. Keep private input under an ignored path such as `data/case.incident.json`. A case file must be a regular file of at most 64 KiB. Duplicate keys, unknown fields and trailing values are rejected.

```text
nulltrace investigate --site <site-UUID> --input data/case.incident.json
nulltrace investigate --site <site-UUID> --show <incident-UUID>
```

Use the example JSON as a field guide. Supply the collection UUID in `job`. Use `source` equal to `operator` for an SSH collection or `synthetic_fixture` for a saved synthetic audit. The selected device must exist in that job. Use the actual affected port and separately verified intent. This workflow accepts manually recorded measurements. The SSH profile still gathers only trunks and CDP. Never paste raw command output, credential material or arbitrary notes into a case.

- Choose `connectivity-failure` or `slow-network`. Supply the canonical affected segment CIDR, numeric destination and reported start as an RFC 3339 timestamp. A destination can be outside the segment. It is used only to match existing evidence.
- Supply an affected VLAN from 1 to 4094 when known. Without that association, a mismatch remains visible but cannot support the segment hypothesis.
- The selected interface is the operator's mapping for the affected segment. Use a supported IOS interface name. Provide `intended_up` only when known. Optional `admin` and `oper` use up/down and require `state_at` for a decision.
- Supply at most two ingress samples from the same device, interface and counter set. Each includes `at` and a positive numeric `epoch` identifying a verified continuous counter period. Change epoch after any reset or wrap. Omit epoch if continuity is uncertain. A hidden reset cannot be detected reliably from two totals alone.
- Counts are cumulative unsigned integers for `errors`, `drops` and `octets`. Supply stable `speed_bps` at both samples for utilization. Omit unavailable fields. The interval must be 1 second through 1 hour. Error and drop rates use events per second. Ingress utilization is 800 times the octet delta divided by elapsed seconds and nominal bits per second. Impossible percentages are omitted.
- Optionally include `probe_job` for a prior same-site discovery job that checked the exact destination. A TCP result covers one management port from the discovery host. The current host check reads local interface membership only and stores no interface names or local address list. Neither check reproduces the employee's path. Gateway and route evidence are unavailable in this profile.

## Interpret and retain the result

The output retains collection provenance, policy, sample times, findings and ranked hypotheses. Interface references point to the state record or the one-based sample positions in the input. VLAN references point to the original observation lines. The nested collection is historical and retains its original assessment. The investigation findings are evaluated separately.

Only evidence within the first hour starting at the reported incident time contributes to ranking. The one-hour window is an implementation choice. Earlier or later measurements remain visible. Hypotheses sort by supporting evidence count with stable workflow order for ties. Review contradictory evidence and recommended verification before acting. Confidence is limited to partial evidence or inconclusive. No probability or root cause is inferred.

A database investigation prints its new incident UUID on stderr and JSON on stdout. The site-scoped record stores a point-in-time JSON assessment including linked finding IDs and selected probe evidence. Deleting the source collection job also removes its incidents. Deleting a separate discovery job leaves the copied probe summary in the incident until the source collection is deleted. Keep exports private. The offline command writes no database rows.

## Lab validation still required

In a physically separate approved lab, record a known condition and a verified healthy comparison using the same identities and sample units. Review observations, expected results, timing, contradictory evidence and the effect of missing evidence. Keep all data private and summarize only sanitized results. No real incident or hardware compatibility has been verified.
