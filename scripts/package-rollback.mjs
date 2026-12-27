// For trusted local stages only. Never use a configured database or profile.
import assert from "node:assert/strict";
import { execFileSync, spawn } from "node:child_process";
import { createHash, randomBytes } from "node:crypto";
import { once } from "node:events";
import {
  chmodSync,
  copyFileSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

const tools = process.env.NULLTRACE_PG_BIN;
assert(
  tools && process.argv.length === 4,
  "Set NULLTRACE_PG_BIN and pass previous and candidate staging directories",
);
const [before, after] = process.argv.slice(2).map((p) => resolve(p));
const win = process.platform === "win32";
const platform = win ? "windows" : "linux";
const binary = "nulltrace-" + platform + "-amd64" + (win ? ".exe" : "");
const version = readFileSync(
  join(import.meta.dirname, "package-version.txt"),
  "utf8",
).trim();
const archive = `nulltrace-${version}-${platform}-amd64.tar.gz`;
function verify(stage, name) {
  const hash = createHash("sha256")
    .update(readFileSync(join(stage, name)))
    .digest("hex");
  assert(
    readFileSync(join(stage, "SHA256SUMS"), "utf8")
      .split(/\r?\n/)
      .includes(hash + "  " + name),
    "Invalid checksum for " + name,
  );
  return hash;
}
const oldHash = verify(before, binary);
verify(after, archive);
const newHash = verify(after, binary);
assert.notEqual(oldHash, newHash, "Rollback needs distinct application builds");
const host = "127.0.0.1";
async function port() {
  const server = createServer().listen(0, host);
  await once(server, "listening");
  const value = String(server.address().port);
  await new Promise((done) => server.close(done));
  return value;
}
const dbPort = await port();
const temp = mkdtempSync(join(tmpdir(), "nulltrace packages "));
const prev = join(temp, "previous");
const next = join(temp, "candidate");
const cluster = join(temp, "cluster");
const dump = join(temp, "before.dump");
const secret = () => randomBytes(32).toString("hex");
const admin = secret(),
  owner = secret(),
  app = secret();
const pgEnv = Object.fromEntries(
  Object.entries(process.env).filter(
    ([k]) => !/^(PG|NULLTRACE_|NETDOCTOR_)/i.test(k),
  ),
);
function pg(name, args, input) {
  return execFileSync(join(tools, name + (win ? ".exe" : "")), args, {
    cwd: temp,
    env: {
      ...pgEnv,
      PGHOST: host,
      PGPORT: dbPort,
      PGUSER: "postgres",
      PGPASSWORD: admin,
      PGCONNECT_TIMEOUT: "5",
    },
    input,
    encoding: "utf8",
    timeout: 90000,
    windowsHide: true,
    stdio: name === "pg_ctl" ? "inherit" : "pipe",
  });
}
function sql(db, input) {
  return pg("psql", ["-XAtw", "-v", "ON_ERROR_STOP=1", "-d", db], input).trim();
}
function env(dir, db, role, password) {
  return {
    PATH: dir,
    HOME: dir,
    USERPROFILE: dir,
    ...(win ? { SystemRoot: process.env.SystemRoot } : {}),
    NULLTRACE_DATABASE_URL: `postgres://${role}:${password}@${host}:${dbPort}/${db}?sslmode=disable`,
  };
}
function migrate(dir) {
  execFileSync(join(dir, binary), ["history", "migrate"], {
    cwd: dir,
    timeout: 30000,
    env: env(dir, "candidate", "migrator", owner),
  });
}
async function openBrowser() {
  const { chromium } =
    await import("../web/node_modules/playwright-core/index.mjs");
  const channel =
    process.env.GITHUB_ACTIONS === "true" &&
    !process.env.PLAYWRIGHT_BROWSERS_PATH
      ? win
        ? "msedge"
        : "chrome"
      : undefined;
  return chromium.launch({
    channel,
    executablePath: process.env.CHROME_PATH,
    timeout: 15000,
  });
}
async function standalone() {
  // The only Linux program available on PATH records the browser handoff.
  const opener = join(temp, "desktop");
  mkdirSync(opener);
  if (!win)
    writeFileSync(
      join(opener, "xdg-open"),
      '#!/bin/sh\nprintf "%s" "$1" > "$HOME/opened"\n',
      { mode: 0o700 },
    );
  const child = spawn(join(next, binary), [], {
    cwd: next,
    windowsHide: true,
    timeout: 60000,
    stdio: ["ignore", "pipe", "inherit"],
    env: {
      HOME: temp,
      APPDATA: temp,
      XDG_CONFIG_HOME: temp,
      USERPROFILE: temp,
      PATH: opener,
      ...(win ? { SystemRoot: process.env.SystemRoot } : {}),
      NULLTRACE_DATABASE_URL: "invalid",
      NULLTRACE_TEAM_ADDR: "invalid",
      NULLTRACE_GNS3_URL: "invalid",
    },
  });
  const done = once(child, "exit");
  try {
    const [line] = await Promise.race([once(child.stdout, "data"), done]);
    const match = String(line).match(
      /^NULLTRACE demo: (http:\/\/127\.0\.0\.1:\d+\/\?demo=1&desktop=\w+)/,
    );
    assert(match, "No standalone loopback URL");
    const url = match[1];
    const browser = await openBrowser();
    try {
      if (!win) assert.equal(readFileSync(join(temp, "opened"), "utf8"), url);
      const page = await browser.newPage();
      page.setDefaultTimeout(8000);
      const button = (name) => page.getByRole("button", { name, exact: true });
      await page.goto(url);
      await button("Start guided tour").waitFor();
      assert.equal(await page.getByLabel("API token").count(), 0);
      assert.equal(await page.getByText("Connect", { exact: true }).count(), 0);
      assert.equal(
        (await page.request.get(new URL("/api/v1/sites", url).href)).status(),
        404,
      );
      await page.reload();
      await button("Team View").click();
      await button("Set up QR sharing").click();
      await button("Refresh addresses").waitFor();
      assert.equal(await button("Start LAN sharing").count(), 0);
      await page.keyboard.press("Escape");
      await button("Export report").click();
      const saved = page.waitForEvent("download");
      await button("Download").click();
      const file = await saved;
      assert.match(readFileSync(await file.path(), "utf8"), /DIST-01/);
      await page.keyboard.press("Escape");
      await button("Exit demo").click();
      await page.getByText("Demo stopped", { exact: true }).waitFor();
      assert.equal((await done)[0], 0);
      await assert.rejects(fetch(url, { signal: AbortSignal.timeout(2000) }));
      console.log(
        "Verified no-argument demo, report export and exit before database setup.",
      );
    } finally {
      await browser.close();
    }
  } finally {
    if (child.exitCode === null && child.signalCode === null) child.kill();
    await done;
  }
}
async function dashboard(url, key, expected) {
  const browser = await openBrowser();
  try {
    const page = await browser.newPage();
    page.setDefaultTimeout(8000);
    await page.goto(url + "/?demo=1");
    await page
      .getByText("Allowed VLAN mismatch", { exact: true })
      .first()
      .waitFor();
    await page.goto(url);
    await page.getByLabel("API token").fill(key);
    await page.getByRole("button", { name: "Connect", exact: true }).click();
    const sites = page.getByLabel("Site", { exact: true });
    await sites.waitFor();
    assert.deepEqual(
      (await sites.locator("option").allTextContents()).sort(),
      [...expected].sort(),
    );
    console.log(
      "Verified synthetic demo and saved sites in the packaged dashboard.",
    );
  } finally {
    await browser.close();
  }
}
async function check(dir, db, expected, create, browser = false) {
  const addr = host + ":" + (await port());
  const key = secret();
  const child = spawn(
    join(dir, binary),
    ["serve", "--listen", addr, "--watch-stdin"],
    {
      cwd: dir,
      env: { ...env(dir, db, "nt_app", app), NULLTRACE_API_TOKEN: key },
      stdio: ["pipe", "pipe", "inherit"],
      windowsHide: true,
      timeout: 90000,
    },
  );
  const done = once(child, "exit");
  try {
    const [line] = await Promise.race([once(child.stdout, "data"), done]);
    assert.match(String(line), /Local NULLTRACE API listening/);
    const url = "http://" + addr;
    const get = (path, opts = {}) =>
      fetch(url + path, {
        signal: AbortSignal.timeout(5000),
        redirect: "error",
        ...opts,
      });
    const sites = "/api/v1/sites";
    const headers = {
      Authorization: "Bearer " + key,
      "X-NetDoctor-CSRF": "1",
      "Content-Type": "application/json",
    };
    const denied = await get(sites);
    assert.equal(denied.status, 401);
    await denied.text();
    const demo = await get("/?demo=1");
    assert.equal(demo.status, 200);
    const script = (await demo.text()).match(/src="(\/assets\/[^"]+\.js)"/);
    assert(script);
    const asset = await get(script[1]);
    assert.equal(asset.status, 200);
    assert((await asset.arrayBuffer()).byteLength > 0);
    if (create) {
      const result = await get(sites, {
        method: "POST",
        headers,
        body: JSON.stringify({ name: create, scopes: ["192.0.2.0/29"] }),
      });
      assert.equal(result.status, 201);
      await result.text();
    }
    const response = await get(sites, { headers });
    assert.equal(response.status, 200);
    const body = await response.text();
    for (const name of ["before-upgrade", "after-upgrade"])
      assert.equal(body.includes(name), expected.includes(name));
    // Finish reading all timed responses before starting a browser.
    if (browser) await dashboard(url, key, expected);
  } finally {
    child.stdin.end();
    const [code] = await done;
    assert.equal(code, 0);
  }
}
try {
  mkdirSync(prev);
  mkdirSync(next);
  for (const name of [binary, "SHA256SUMS"])
    copyFileSync(join(before, name), join(prev, name));
  execFileSync("tar", ["-xzf", join(after, archive), "-C", next]);
  assert.equal(verify(next, binary), newHash);
  if (!win) for (const dir of [prev, next]) chmodSync(join(dir, binary), 0o700);
  await standalone();
  const file = join(temp, "password");
  writeFileSync(file, admin + "\n", { mode: 0o600 });
  pg("initdb", [
    "-D",
    cluster,
    "-U",
    "postgres",
    "--pwfile=" + file,
    "-A",
    "scram-sha-256",
    "--locale=C",
    "--encoding=UTF8",
    "--no-sync",
  ]);
  pg("pg_ctl", [
    "-D",
    cluster,
    "-l",
    join(temp, "postgres.log"),
    "-o",
    "-h 127.0.0.1 -p " + dbPort + " -c unix_socket_directories=",
    "-w",
    "start",
  ]);
  sql(
    "postgres",
    `CREATE ROLE migrator LOGIN PASSWORD '${owner}';
 CREATE ROLE nt_app LOGIN PASSWORD '${app}';
 CREATE DATABASE candidate OWNER migrator;
 CREATE DATABASE rollback OWNER migrator;`,
  );
  assert.equal(verify(prev, binary), oldHash);
  migrate(prev);
  sql(
    "candidate",
    "GRANT USAGE ON SCHEMA public TO nt_app; GRANT SELECT ON ALL TABLES IN SCHEMA public TO nt_app; GRANT INSERT, UPDATE(name) ON sites TO nt_app;",
  );
  await check(prev, "candidate", ["before-upgrade"], "before-upgrade");
  pg("pg_dump", ["-Fc", "-f", dump, "candidate"]);
  migrate(next);
  const both = ["before-upgrade", "after-upgrade"];
  await check(next, "candidate", both, "after-upgrade");
  await check(next, "candidate", both, undefined, true);
  pg("pg_restore", [
    "--exit-on-error",
    "--single-transaction",
    "-d",
    "rollback",
    dump,
  ]);
  assert.equal(verify(prev, binary), oldHash);
  await check(prev, "rollback", ["before-upgrade"]);
  await check(next, "candidate", both);
  console.log(
    platform,
    "verified package upgrade, restart, restored rollback and retained candidate writes",
    oldHash,
    newHash,
  );
} finally {
  if (existsSync(join(cluster, "postmaster.pid")))
    pg("pg_ctl", ["-D", cluster, "-m", "fast", "-w", "stop"]);
  rmSync(temp, { recursive: true, force: true });
}
