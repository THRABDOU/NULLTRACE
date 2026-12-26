// Local scoring only. A row represents one rule on one link in one case.
import { readFileSync } from "node:fs";
import { execFileSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import { resolve } from "node:path";

const rules = ["VLAN-001", "VLAN-002"];
const outcomes = ["FAIL", "PASS", "UNKNOWN", "EXCEPTED"];
const alias = (x) => typeof x === "string" && /^[a-z0-9_-]{1,48}$/.test(x);
function index(rows, kind) {
  if (!Array.isArray(rows)) throw Error(kind + " must be an array.");
  const map = new Map();
  for (const [i, row] of rows.entries()) {
    if (
      !row ||
      Object.keys(row).sort().join(",") !== "case,link,outcome,rule" ||
      ![row.case, row.link].every(alias) ||
      !rules.includes(row.rule) ||
      !outcomes.includes(row.outcome)
    )
      throw Error(
        "Invalid " +
          kind +
          " row " +
          (i + 1) +
          ". Use aliases, rule and outcome only.",
      );
    const id = [row.case, row.link, row.rule].join("/");
    if (map.has(id)) throw Error("Duplicate " + kind + " row " + (i + 1) + ".");
    map.set(id, row);
  }
  return map;
}
function tally(rows) {
  const count = (expected, observed) =>
    rows.filter((r) => r.expected === expected && r.observed === observed)
      .length;
  const tp = count("FAIL", "FAIL"),
    fp = count("PASS", "FAIL"),
    fn = count("FAIL", "PASS"),
    tn = count("PASS", "PASS");
  const ratio = (numerator, denominator) => ({
    numerator,
    denominator,
    value: denominator ? numerator / denominator : null,
  });
  const known = rows.filter((r) => ["FAIL", "PASS"].includes(r.expected));
  return {
    comparisons: rows.length,
    truePositives: tp,
    falsePositives: fp,
    falseNegatives: fn,
    trueNegatives: tn,
    unknown: rows.filter((r) => r.observed === "UNKNOWN").length,
    excepted: rows.filter((r) => r.observed === "EXCEPTED").length,
    missing: rows.filter((r) => r.observed === "MISSING").length,
    unexpected: rows.filter((r) => r.expected === "UNLABELED").length,
    unresolvedFaults: known.filter(
      (r) => r.expected === "FAIL" && !["PASS", "FAIL"].includes(r.observed),
    ).length,
    coverage: ratio(tp + tn + fp + fn, known.length),
    decisionRate: ratio(
      rows.filter(
        (r) =>
          r.expected !== "UNLABELED" && ["FAIL", "PASS"].includes(r.observed),
      ).length,
      rows.filter((r) => r.expected !== "UNLABELED").length,
    ),
    precision: ratio(tp, tp + fp),
    recall: ratio(tp, tp + fn),
  };
}
// Partition only after matching the union of labels and results, so results
// without a corresponding label cannot disappear from the group totals.
function groupsFor(cases, rows) {
  if (!Array.isArray(cases)) throw Error("Cases must be an array.");
  const byCase = new Map();
  const groups = new Map();
  for (const [i, c] of cases.entries()) {
    if (
      !c ||
      Object.keys(c).sort().join(",") !== "case,conditions,firmware,model" ||
      !Object.values(c).every(alias) ||
      byCase.has(c.case)
    )
      throw Error("Invalid or duplicate case row " + (i + 1) + ".");
    const { model, firmware, conditions } = c;
    const id = [model, firmware, conditions].join("/");
    if (!groups.has(id))
      groups.set(id, { model, firmware, conditions, rows: [], cases: 0 });
    const group = groups.get(id);
    group.cases++;
    byCase.set(c.case, group);
  }
  const labeled = new Set();
  for (const row of rows) {
    const name = row.id.split("/")[0];
    const group = byCase.get(name);
    if (!group) throw Error("Missing case metadata for a label or result.");
    group.rows.push(row);
    if (row.expected !== "UNLABELED") labeled.add(name);
  }
  if (labeled.size !== byCase.size)
    throw Error("Each listed case needs at least one independent label.");
  return [...groups.values()].map(({ rows, ...info }) => ({
    ...info,
    total: tally(rows),
  }));
}
export function score(labels, results, cases) {
  const expected = index(labels, "label"),
    actual = index(results, "result");
  if (!expected.size)
    throw Error("At least one labeled comparison is required.");
  const rows = [...new Set([...expected.keys(), ...actual.keys()])]
    .sort()
    .map((id) => ({
      id,
      rule: (expected.get(id) ?? actual.get(id)).rule,
      expected: expected.get(id)?.outcome ?? "UNLABELED",
      observed: actual.get(id)?.outcome ?? "MISSING",
    }));
  return {
    cases: new Set(rows.map((r) => r.id.split("/")[0])).size,
    total: tally(rows),
    ...(cases === undefined ? {} : { groups: groupsFor(cases, rows) }),
    rules: Object.fromEntries(
      rules.map((rule) => [rule, tally(rows.filter((r) => r.rule === rule))]),
    ),
    differences: rows.filter((r) => r.observed !== r.expected),
  };
}

function synthetic() {
  // Expectations from fixture intent, kept separate from generated reports.
  const unknown = ["UNKNOWN", "UNKNOWN"];
  const cases = {
    matching: { primary: ["PASS", "PASS"] },
    mismatch: { primary: ["FAIL", "PASS"] },
    "native-mismatch": { primary: ["PASS", "FAIL"] },
    equivalent: { primary: ["PASS", "PASS"] },
    exception: { primary: ["EXCEPTED", "PASS"] },
    "one-sided": { primary: unknown },
    conflict: { primary: unknown, secondary: unknown },
    "unknown-link": { unlisted: unknown },
    incomplete: { primary: unknown },
    unsupported: { primary: unknown },
    "missing-neighbors": {},
  };
  const aliases = new Map([
    ["sw-a:GigabitEthernet1/0/1--sw-b:GigabitEthernet1/0/1", "primary"],
    ["sw-a:GigabitEthernet1/0/2--sw-b:GigabitEthernet1/0/1", "secondary"],
    [
      "?SW-UNLISTED:GigabitEthernet1/0/1--sw-a:GigabitEthernet1/0/1",
      "unlisted",
    ],
  ]);
  const binary = fileURLToPath(
    new URL(
      process.platform === "win32"
        ? "../bin/nulltrace.exe"
        : "../bin/nulltrace",
      import.meta.url,
    ),
  );
  const labels = [],
    results = [];
  for (const [name, links] of Object.entries(cases)) {
    for (const [link, values] of Object.entries(links))
      rules.forEach((rule, i) =>
        labels.push({ case: name, link, rule, outcome: values[i] }),
      );
    const report = JSON.parse(
      execFileSync(binary, ["audit", "--offline", name, "--json"], {
        encoding: "utf8",
        timeout: 10000,
        windowsHide: true,
      }),
    );
    if (
      report.mode !== "OFFLINE" ||
      report.source_kind !== "synthetic_fixture" ||
      report.scenario !== name
    )
      throw Error("Unexpected fixture origin.");
    if (
      name === "missing-neighbors" &&
      (report.assessment !== "UNKNOWN" ||
        report.graph.links.length ||
        report.findings.length)
    )
      throw Error(
        "Missing neighbors must remain unresolved with no link verdict.",
      );
    for (const f of report.findings)
      results.push({
        case: name,
        link: aliases.get(f.link_id),
        rule: f.rule_id,
        outcome: f.outcome,
      });
  }
  return {
    source: "synthetic regression only",
    scenarios: Object.keys(cases).length,
    noLinkCases: 1,
    ...score(labels, results),
  };
}
if (
  process.argv[1] &&
  resolve(process.argv[1]) === fileURLToPath(import.meta.url)
) {
  try {
    const args = process.argv.slice(2);
    const grouped = args[0] === "--cases";
    const manifest = grouped ? args[1] : undefined;
    const [a, b, ...rest] = grouped ? args.slice(2) : args;
    let result;
    if (!grouped && a === "--synthetic" && args.length === 1)
      result = synthetic();
    else if (a && b && !rest.length && !a.startsWith("--")) {
      const read = (path) => {
        try {
          return JSON.parse(readFileSync(path, "utf8"));
        } catch {
          throw Error("Cannot read JSON input. Check both files.");
        }
      };
      result = {
        source: "operator supplied, provenance unverified",
        ...score(read(a), read(b), grouped ? read(manifest) : undefined),
      };
    } else
      throw Error(
        "Use --synthetic or [--cases cases.json] labels.json results.json.",
      );
    console.log(JSON.stringify(result, null, 2));
    if (result.differences.length) process.exitCode = 1;
  } catch (e) {
    console.error(e.message);
    process.exitCode = 2;
  }
}
