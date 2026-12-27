// Private staging only. Never tag, publish, copy operator files or modify Git.
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import {
  chmodSync,
  existsSync,
  readdirSync,
  rmSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  writeFileSync,
} from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import assert from "node:assert/strict";

const root = fileURLToPath(new URL("../", import.meta.url));
const projectLicense = readFileSync(join(root, "LICENSE"));
assert.equal(
  createHash("sha256").update(projectLicense).digest("hex"),
  "cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30",
  "Expected the official Apache License 2.0 text",
);
const version = readFileSync(
  join(import.meta.dirname, "package-version.txt"),
  "utf8",
).trim();
assert.match(version, /^v[0-9]+\.[0-9]+\.[0-9]+(?:-[a-zA-Z0-9.-]+)?$/);
const targets = {
  windows: "nulltrace-windows-amd64.exe",
  linux: "nulltrace-linux-amd64",
};
const host = process.platform === "win32" ? "windows" : process.platform;
assert(
  host in targets && process.arch === "x64",
  "Run on Windows or Linux amd64",
);
const licenses = readFileSync(
  join(root, "web/dist/assets/licenses.txt"),
  "utf8",
);
assert.match(licenses, /qrcode\.react 4\.2\.0/);
const base = join(root, "bin");
mkdirSync(base, { recursive: true });
const output = mkdtempSync(join(base, version + "-"));
const file = (name) => join(output, name);
const run = (program, args, env = {}) =>
  execFileSync(program, args, {
    cwd: root,
    encoding: "utf8",
    windowsHide: true,
    env: { ...process.env, ...env },
    timeout: 300000,
  });
const modules = new Map();
for (const [os, name] of Object.entries(targets)) {
  const env = {
    GOOS: os,
    GOARCH: "amd64",
    GOAMD64: "v1",
    CGO_ENABLED: "0",
    GOFLAGS: "",
    GOWORK: "off",
    GOTOOLCHAIN: "local",
  };
  const flags = [
    "-mod=readonly",
    "-tags=dashboard",
    "-trimpath",
    "-buildvcs=false",
  ];
  const deps = run(
    "go",
    [
      "list",
      "-deps",
      "-mod=readonly",
      "-tags=dashboard",
      "-f",
      "{{with .Module}}{{if not .Main}}{{.Path}}@{{.Version}}\t{{.Dir}}{{end}}{{end}}",
      "./cmd/nulltrace",
    ],
    env,
  );
  for (const row of deps.split(/\r?\n/).filter(Boolean)) {
    const [id, dir] = row.split("\t");
    modules.set(id, dir);
  }
  run(
    "go",
    [
      "build",
      ...flags,
      "-ldflags=-X main.version=" + version,
      "-o",
      file(name),
      "./cmd/nulltrace",
    ],
    env,
  );
}
assert.equal(
  run(file(targets[host]), ["version"]).trim(),
  "nulltrace " + version,
);
const files = Object.values(targets);
function add(name, content) {
  writeFileSync(file(name), content, { flag: "wx" });
  files.push(name);
}
for (const [scenario, expected] of Object.entries({
  matching: "PASS",
  mismatch: "FAIL",
  incomplete: "UNKNOWN",
  exception: "EXCEPTED",
})) {
  const json = run(file(targets[host]), [
    "audit",
    "--offline",
    scenario,
    "--json",
  ]);
  const report = JSON.parse(json);
  assert.equal(report.mode, "OFFLINE");
  assert.equal(report.source_kind, "synthetic_fixture");
  assert.equal(report.assessment, expected);
  if (scenario === "mismatch" || scenario === "incomplete") {
    const example = join(root, "docs/examples/synthetic-" + scenario + ".json");
    assert.deepEqual(
      report,
      JSON.parse(readFileSync(example, "utf8")),
      "Reviewed example differs from the offline command: " + scenario,
    );
  }
  add("synthetic-" + scenario + ".json", json);
}
const goroot = run("go", ["env", "GOROOT"], { GOTOOLCHAIN: "local" }).trim();
modules.set(
  run("go", ["env", "GOVERSION"]).trim() + " runtime and standard library",
  goroot,
);
const notices = [...modules.keys()].sort().map((id) => {
  const dir = modules.get(id);
  const texts = ["LICENSE", "NOTICE", "PATENTS"]
    .filter((name) => name === "LICENSE" || existsSync(join(dir, name)))
    .map((name) => readFileSync(join(dir, name), "utf8"));
  return id + "\n\n" + texts.join("\n\n");
});
add("THIRD-PARTY.txt", notices.join("\n\n") + "\n\n" + licenses);
add("LICENSE", projectLicense);
for (const name of ["NOTICE", "THIRD_PARTY_NOTICES.md"])
  add(name, readFileSync(join(root, name)));
add(
  "EXPERIMENTAL.txt",
  `NULLTRACE ${version} — Experimental build
Trace the unseen.

1. Extract the archive and verify SHA256SUMS before running anything.
2. Open nulltrace-windows-amd64.exe on Windows or run nulltrace-linux-amd64
   on Linux. If your Linux file manager prompts you, choose Run.
   Terminal fallback on Linux: ./nulltrace-linux-amd64
3. Your browser opens Arcade Lab. If it does not, open the local address
   printed in the program window. Keep that window open during the demo.
4. Choose Start guided tour. To keep a copy of the sample findings,
   choose Export report, then Download.
5. Choose Exit demo to stop. Reopen the program to start again.

No database or sign-in is required. This demo uses synthetic data.
Saved history requires separate PostgreSQL setup. Hardware support
is unverified. See LICENSE, NOTICE, THIRD_PARTY_NOTICES.md and THIRD-PARTY.txt.
`,
);
function digest(name) {
  return createHash("sha256")
    .update(readFileSync(file(name)))
    .digest("hex");
}
function checksums(names) {
  return (
    names
      .slice()
      .sort()
      .map((name) => digest(name) + "  " + name)
      .join("\n") + "\n"
  );
}

// Pack only explicit files. Exercise each archive outside the checkout layout.
const common = files.filter((name) => !Object.values(targets).includes(name));
for (const [os, binary] of Object.entries(targets)) {
  const archive = `nulltrace-${version}-${os}-amd64.tar.gz`;
  const members = [...common, binary].sort();
  const sums = checksums(members);
  const staging = mkdtempSync(file("manifest-"));
  const extracted = mkdtempSync(file("clean install-"));
  try {
    writeFileSync(join(staging, "SHA256SUMS"), sums);
    run("tar", [
      "-czf",
      file(archive),
      "-C",
      output,
      ...members,
      "-C",
      staging,
      "SHA256SUMS",
    ]);
    run("tar", ["-xzf", file(archive), "-C", extracted]);
    assert.deepEqual(
      readdirSync(extracted).sort(),
      [...members, "SHA256SUMS"].sort(),
    );
    assert.equal(readFileSync(join(extracted, "SHA256SUMS"), "utf8"), sums);
    for (const name of members) {
      assert.deepEqual(
        readFileSync(join(extracted, name)),
        readFileSync(file(name)),
      );
    }
    if (os === host) {
      const exe = join(extracted, binary);
      if (host === "linux") chmodSync(exe, 0o700);
      const env = { PATH: extracted, HOME: extracted, USERPROFILE: extracted };
      if (host === "windows") env.SystemRoot = process.env.SystemRoot;
      const invoke = (...args) =>
        execFileSync(exe, args, {
          cwd: extracted,
          env,
          encoding: "utf8",
          windowsHide: true,
          timeout: 15000,
        });
      assert.equal(invoke("version").trim(), "nulltrace " + version);
      for (const fixture of common.filter((name) => name.endsWith(".json"))) {
        const scenario = fixture.slice("synthetic-".length, -".json".length);
        assert.deepEqual(
          JSON.parse(invoke("audit", "--offline", scenario, "--json")),
          JSON.parse(readFileSync(join(extracted, fixture), "utf8")),
        );
      }
      console.log("Verified isolated offline commands on", host);
    }
    files.push(archive);
  } finally {
    rmSync(staging, { recursive: true, force: true });
    rmSync(extracted, { recursive: true, force: true });
  }
}
const manifest = checksums(files);
writeFileSync(file("SHA256SUMS"), manifest, { flag: "wx" });
for (const row of readFileSync(file("SHA256SUMS"), "utf8")
  .trimEnd()
  .split("\n")) {
  const [hash, name] = row.split("  ");
  assert.equal(digest(name), hash);
}
console.log("Verified private staging directory", output);
console.log(manifest);
