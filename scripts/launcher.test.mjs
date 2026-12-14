import { test } from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import {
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
  const run = (action, options = {}) =>
    spawnSync(
      process.execPath,
      [join(import.meta.dirname, "launcher.mjs"), action],
      {
        encoding: "utf8",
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
  return { home, run };
}

test("invalid settings and missing PostgreSQL leave no installation", (t) => {
  const { home, run } = setup(t);
  assert.match(run("doctor", { NULLTRACE_PORT: "0" }).stderr, /1024/);
  assert.match(run("start", { NULLTRACE_PORT: "25432" }).stderr, /different/);
  assert.match(run("start").stderr, /NULLTRACE_PG_BIN/);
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
  assert.match(result.stderr, /unavailable/);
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
  assert.match(run("uninstall").stderr, /Unrecognized/);
  assert.equal(readFileSync(binary, "utf8"), "test");
  writeFileSync(join(home, "launcher-v1"), "NULLTRACE");
  const store = join(home, "store");
  mkdirSync(store);
  const history = join(store, "history");
  writeFileSync(history, "keep");
  assert.match(run("start").stderr, /Incomplete store/);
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
  assert.match(run("start", { NULLTRACE_PG_BIN: "" }).stderr, /PostgreSQL 16/);
  assert.equal(readFileSync(file, "utf8"), "16");
});
