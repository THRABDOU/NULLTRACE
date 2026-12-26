# Controlled validation

Use the offline scorer to compare expected and observed outcomes for
[VLAN-001 and VLAN-002](RULE_CATALOG.md). Run it from the repository root.
The scorer has no device access. Results from synthetic data support
regression testing only. No hardware or firmware has been validated.

## Reproduce the synthetic baseline

```sh
go build -trimpath -o bin/nulltrace ./cmd/nulltrace
node --test scripts/validate.test.mjs
node scripts/validate.mjs --synthetic
```

On Windows use `bin/nulltrace.exe` for the build output. The scorer calls
the offline CLI once per scenario. Its regression expectations are visible
in the script and were checked against existing fixtures and outputs.
They are unsuitable for independent accuracy estimates.

| Baseline observation | Count |
| --- | ---: |
| Synthetic scenarios | 11 |
| Scenarios with links | 10 |
| Rule and link comparisons | 22 |
| Expected failures detected | 2 |
| Expected passes confirmed | 7 |
| Unknown outcomes | 12 |
| Documented exceptions | 1 |
| Differences | 0 |

The conflicting-neighbor fixture has two candidate links. Missing neighbors
produce no link and must yield an unknown assessment. This last case is
checked separately and adds no rows to the confusion matrix.

## Prepare independently labeled cases

Use only existing evidence authorized for review. Keep the approval, original
captures, mapping to private identifiers and completed records outside Git.
Follow the [authorized lab record](RELEASE.md#authorized-lab-record) before
any live work. This workflow requires no new collection.

1. Assign a reviewer who has not seen the engine output. Record a case
   alias, model, firmware, capture conditions, completeness, applicable
   rule versions, intent, expected outcome and supporting rationale.
   Include aligned trunks, asymmetric allowed sets, native VLAN mismatches
   and incomplete evidence. Freeze labels before comparing results.
2. Give each link a stable alias shared across both files. Use the optional
   case file below to separate models, firmware and collection conditions.
   Record cases with no observable link in the private case log, including
   the expected and actual assessment. Never invent a link for scoring.
3. Independently transcribe actual results into a second file, preserving
   missing or extra rows. Record the tested revision, elapsed time, resource
   use and reviewer disposition in the case log. Record adjudications
   separately from the original labels.

Both files contain JSON arrays with exactly four fields per row. This
illustrative array uses synthetic aliases.

```json
[
  {"case":"case-01","link":"pair-a","rule":"VLAN-001","outcome":"FAIL"},
  {"case":"case-01","link":"pair-a","rule":"VLAN-002","outcome":"PASS"}
]
```

Use aliases of 1–48 lowercase ASCII letters, digits, underscores or hyphens.
Outcomes are `FAIL`, `PASS`, `UNKNOWN` and `EXCEPTED`. Use each case, link
and rule combination once per file. The scorer does not certify provenance.
Keep its output private because differences include aliases.

```sh
node scripts/validate.mjs ../private/labels.json ../private/results.json
```

Exit code 0 means all rows matched, 1 indicates differences and 2 indicates
invalid inputs or a failed run. Inspect the differences even when there
are no false alarms. Missing results and unlabeled extras require review.

## Compare equipment groups

For a mixed set, keep a private `cases.json` with one row per labeled case.
Use the same case aliases as the two scoring files. The example below
matches `case-01` above.

```json
[
  {"case":"case-01","model":"model-a","firmware":"release-1","conditions":"aligned"}
]
```

Use the same alias rules for all four fields. For a mixed pair, assign aliases
to the model and firmware combinations and retain their mapping privately.
Keep authorization records, device identifiers, raw evidence and reviewer
notes outside these files. Log no-link cases separately.

```sh
node scripts/validate.mjs --cases ../private/cases.json ../private/labels.json ../private/results.json
```

Each distinct combination of model, firmware and conditions gets its own
entry in `groups`, with a case count and the same metrics as the overall
summary. Missing and extra link results remain visible in the corresponding
group. Missing metadata, duplicate cases or cases without labels stop the
run with exit code 2. Omit `--cases` to keep the original two-file workflow.

The Windows and Ubuntu workflow runs only the synthetic checks. Keep private
validation files off hosted runners.

## Interpret the denominators

A fault is positive. A false positive is an observed FAIL against PASS.
A false negative is an observed PASS against FAIL. Binary precision and
recall cover only decided cases with binary labels. Unknowns, exceptions,
missing results and extra rows are counted separately. Categories can overlap.
An unresolved labeled fault is reported under `unresolvedFaults`.

- `coverage` counts binary decisions among binary labels.
- `decisionRate` counts binary decisions among all labeled rows.
- Precision divides true positives by all scored positive decisions.
- Recall divides true positives by true positives plus false negatives.
- A zero denominator yields `null`.

Read the ratios alongside sample size and unresolved faults. The synthetic
baseline has 9/9 binary coverage and 9/22 overall decisions.
