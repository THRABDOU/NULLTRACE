import { test } from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import {
  closeSync,
  openSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import { join } from "node:path";

function setup(t) {
  const temp = mkdtempSync(join(tmpdir(), "nulltrace test "));
  t.after(() => rmSync(temp, { recursive: true, force: true }));
  const home = join(temp, "home");
  const run = (action, options = {}) => {
    const log = join(temp, "output");
    const fd = openSync(log, "w");
    try {
      const result = spawnSync(
        process.execPath,
        [join(import.meta.dirname, "launcher.mjs"), action],
        {
          stdio: ["ignore", fd, fd],
          timeout: 10000,
          env: {
            ...process.env,
            NULLTRACE_HOME: home,
            NULLTRACE_PORT: "28080",
            NULLTRACE_DB_PORT: "25432",
            NULLTRACE_PG_BIN: join(temp, "missing"),
            ...options,
          },
        },
      );
      if (result.error) throw result.error;
      return { status: result.status, output: readFileSync(log, "utf8") };
    } finally {
      closeSync(fd);
    }
  };
  return { home, run };
}

test("invalid settings and missing PostgreSQL leave no installation", (t) => {
  const { home, run } = setup(t);
  assert.match(run("doctor", { NULLTRACE_PORT: "0" }).output, /1024/);
  assert.match(run("start", { NULLTRACE_PORT: "25432" }).output, /different/);
  assert.match(run("start").output, /NULLTRACE_PG_BIN/);
  assert.equal(existsSync(home), false);
});

test("demo detects an occupied port before touching the web build", async (t) => {
  const { home, run } = setup(t);
  const server = createServer();
  await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
  t.after(() => server.close());
  const result = run("demo", {
    NULLTRACE_DEMO_PORT: String(server.address().port),
  });
  assert.equal(result.status, 1);
  assert.match(result.output, /unavailable/);
  assert.equal(existsSync(home), false);
});

test("uninstall refuses an unrelated directory and retains managed history", (t) => {
  const { home, run } = setup(t);
  mkdirSync(home, { mode: 0o700 });
  const binary = join(
    home,
    process.platform === "win32"
      ? "nulltrace-dashboard.exe"
      : "nulltrace-dashboard",
  );
  writeFileSync(binary, "test");
  assert.match(run("uninstall").output, /Unrecognized/);
  assert.equal(readFileSync(binary, "utf8"), "test");
  writeFileSync(join(home, "launcher-v1"), "NULLTRACE");
  const store = join(home, "store");
  mkdirSync(store);
  const history = join(store, "history");
  writeFileSync(history, "keep");
  assert.match(run("start").output, /Incomplete store/);
  assert.equal(run("uninstall").status, 0);
  assert.equal(existsSync(binary), false);
  assert.equal(readFileSync(history, "utf8"), "keep");
});

test("an incompatible database major blocks startup before migration", (t) => {
  const { home, run } = setup(t);
  const cluster = join(home, "store", "cluster");
  mkdirSync(cluster, { recursive: true, mode: 0o700 });
  writeFileSync(join(home, "launcher-v1"), "NULLTRACE");
  writeFileSync(join(home, "store", "credentials.json"), "{}");
  const file = join(cluster, "PG_VERSION");
  writeFileSync(file, "16");
  assert.match(run("start", { NULLTRACE_PG_BIN: "" }).output, /PostgreSQL 16/);
  assert.equal(readFileSync(file, "utf8"), "16");
});

test("doctor reports independent setup errors together and leaves the profile untouched", (t) => {
  const { home, run } = setup(t);
  const result = run("doctor", {
    NULLTRACE_PORT: "99999",
    NULLTRACE_DB_PORT: "0",
    NULLTRACE_PG_BIN: "relative",
  });
  assert.equal(result.status, 1);
  for (const setting of [
    "NULLTRACE_PORT",
    "NULLTRACE_DB_PORT",
    "NULLTRACE_PG_BIN",
  ])
    assert(result.output.includes(setting), result.output);
  assert.match(result.output, /demo needs only Node.js/);
  assert.equal(existsSync(home), false);
});
test("doctor rejects a missing previously installed store", (t) => {
  const { home, run } = setup(t);
  mkdirSync(home, { mode: 0o700 });
  writeFileSync(join(home, "launcher-v1"), "NULLTRACE");
  writeFileSync(join(home, "installed"), "v1");
  const result = run("doctor");
  assert.match(result.output, /Missing store/);
  assert.equal(existsSync(join(home, "store")), false);
});

test("backup refuses an absent or running store and leaves files intact", (t) => {
  const { home, run } = setup(t);
  assert.match(run("backup").output, /No managed history/);
  assert(!existsSync(home));
  const cluster = join(home, "store", "cluster");
  mkdirSync(cluster, { recursive: true, mode: 0o700 });
  writeFileSync(join(home, "launcher-v1"), "NULLTRACE");
  const marker = join(cluster, "postmaster.pid");
  writeFileSync(marker, "placeholder");
  assert.match(run("backup").output, /Run stop/);
  assert.equal(readFileSync(marker, "utf8"), "placeholder");
});
