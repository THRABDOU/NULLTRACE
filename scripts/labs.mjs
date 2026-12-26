// Regenerate the reviewed, offline-only training dataset from the local CLI.
import { execFileSync } from "node:child_process";
import { readFileSync, writeFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import assert from "node:assert/strict";

process.chdir(fileURLToPath(new URL("../", import.meta.url)));
const binary =
  process.platform === "win32" ? "bin/nulltrace.exe" : "bin/nulltrace";
const files = new Set([
  "neighbors-a.txt",
  "neighbors-b.txt",
  "neighbors-conflict.txt",
  "neighbors-empty.txt",
  "neighbors-unknown.txt",
  "trunk-a.txt",
  "trunk-b-mismatch.txt",
  "trunk-equivalent.txt",
  "trunk-native.txt",
  "trunk-ranges.txt",
  "trunk-truncated.txt",
  "trunk-unsupported.txt",
]);
const data = { reports: {}, outputs: {} };
for (const scenario of [
  "matching",
  "mismatch",
  "native-mismatch",
  "equivalent",
  "exception",
  "one-sided",
  "conflict",
  "unknown-link",
  "missing-neighbors",
  "incomplete",
  "unsupported",
]) {
  const report = JSON.parse(
    execFileSync(binary, ["audit", "--offline", scenario, "--json"], {
      encoding: "utf8",
      windowsHide: true,
      timeout: 10000,
    }),
  );
  assert.equal(report.mode, "OFFLINE");
  assert.equal(report.source_kind, "synthetic_fixture");
  assert.equal(report.scenario, scenario);
  data.reports[scenario] = report;
  for (const device of report.devices) {
    for (const o of [device.trunks, device.neighbor_observation]) {
      if (!o.source) {
        assert.equal(o.completeness, "missing");
        continue;
      }
      assert(files.has(o.source), "Unexpected source file");
      data.outputs[o.source] = readFileSync(
        "internal/app/testdata/ciscoios/" + o.source,
        "utf8",
      )
        .replaceAll("\r\n", "\n")
        .replace(/\n$/, "")
        .split("\n");
    }
  }
}
const path = "web/src/training.json";
const json = JSON.stringify(data, null, 2) + "\n";
if (process.argv.includes("--check"))
  assert(
    readFileSync(path, "utf8") === json,
    "Regenerate lab fixtures with node scripts/labs.mjs",
  );
else writeFileSync(path, json);
console.log(
  "Verified",
  Object.keys(data.reports).length,
  "offline scenarios and",
  Object.keys(data.outputs).length,
  "synthetic captures",
);

// Verify the independent scorer alongside the embedded training dataset.
if (process.argv.includes("--check")) {
  for (const args of [
    ["--test", "scripts/validate.test.mjs"],
    ["scripts/validate.mjs", "--synthetic"],
  ])
    execFileSync(process.execPath, args, { stdio: "inherit" });
}
