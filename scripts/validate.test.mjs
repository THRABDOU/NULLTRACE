import { test } from "node:test";
import assert from "node:assert/strict";
import { score } from "./validate.mjs";
const row = (id, outcome, rule = "VLAN-001") => ({
  case: "case-a",
  link: id,
  rule,
  outcome,
});
test("counts false alarms and missed faults independently per rule", () => {
  const r = score(
    [row("a", "FAIL"), row("b", "PASS"), row("c", "FAIL", "VLAN-002")],
    [row("b", "FAIL"), row("a", "FAIL"), row("c", "PASS", "VLAN-002")],
  );
  assert.equal(r.total.falsePositives, 1);
  assert.equal(r.total.falseNegatives, 1);
  assert.equal(r.total.precision.value, 0.5);
  assert.equal(r.total.recall.value, 0.5);
  assert.equal(r.rules["VLAN-002"].falseNegatives, 1);
  assert.equal(r.differences.length, 2);
});
test("abstentions, exceptions, missing and extra records stay visible", () => {
  const r = score(
    [
      row("a", "FAIL"),
      row("b", "PASS"),
      row("c", "FAIL"),
      row("d", "EXCEPTED"),
    ],
    [
      row("a", "UNKNOWN"),
      row("b", "PASS"),
      row("d", "EXCEPTED"),
      row("extra", "FAIL"),
    ],
  );
  assert.equal(r.total.unknown, 1);
  assert.equal(r.total.excepted, 1);
  assert.equal(r.total.missing, 1);
  assert.equal(r.total.unexpected, 1);
  assert.equal(r.total.unresolvedFaults, 2);
  assert.equal(r.total.coverage.value, 1 / 3);
  assert.equal(r.total.decisionRate.value, 1 / 4);
  assert.equal(r.total.recall.value, null);
  assert.equal(r.differences.length, 3);
});
test("unknown labels never become passes or false alarms", () => {
  const r = score([row("x", "UNKNOWN")], [row("x", "FAIL")]);
  assert.equal(r.total.falsePositives, 0);
  assert.equal(r.total.precision.value, null);
  assert.equal(r.total.coverage.value, null);
  assert.equal(r.differences.length, 1);
});
test("rejects empty labels, duplicates, malformed outcomes and extra fields", () => {
  const x = row("a", "PASS");
  for (const [a, b] of [
    [[], []],
    [[x, x], []],
    [[x], [x, x]],
    [[x], [row("a", "OK")]],
    [[{ ...x, raw: "private" }], []],
  ])
    assert.throws(() => score(a, b));
});

const metadata = {
  case: "case-a",
  model: "family-a",
  firmware: "release-1",
  conditions: "complete",
};
test("groups retain missing and extra rows and separate firmware and conditions", () => {
  const b = { ...row("a", "FAIL"), case: "case-b" },
    c = { ...row("a", "UNKNOWN"), case: "case-c" };
  const labels = [row("a", "PASS"), b, c];
  const results = [row("a", "FAIL"), row("extra", "UNKNOWN"), c];
  const cases = [
    metadata,
    { ...metadata, case: b.case, firmware: "release-2" },
    { ...metadata, case: c.case, conditions: "partial" },
  ];
  const report = score(labels, results, cases);
  assert.equal(report.groups.length, 3);
  const [first, second, third] = report.groups;
  assert.equal(first.total.falsePositives, 1);
  assert.equal(first.total.unexpected, 1);
  assert.equal(second.total.missing, 1);
  assert.equal(second.total.unresolvedFaults, 1);
  assert.equal(third.total.unknown, 1);
  assert.equal(third.total.precision.value, null);
  assert.equal(
    report.groups.reduce((n, g) => n + g.total.comparisons, 0),
    report.total.comparisons,
  );
});
test("rejects missing, duplicate, unlabelled and non-aliased case metadata", () => {
  const a = [row("link", "PASS")];
  for (const cases of [
    null,
    [],
    [metadata, metadata],
    [metadata, { ...metadata, case: "extra" }],
    [{ ...metadata, model: "raw equipment name" }],
    [{ ...metadata, address: "private" }],
  ]) {
    assert.throws(() => score(a, a, cases));
  }
  assert.throws(() => score(a, [{ ...a[0], case: "other" }], [metadata]));
});
