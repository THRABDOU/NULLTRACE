// Native integration check. Use only trusted checkouts and an isolated test runner.
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import {
  readdirSync,
  statSync,
  chmodSync,
  existsSync,
  mkdtempSync,
  readFileSync,
  rmSync,
} from "node:fs";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

const root = resolve(import.meta.dirname, "..");
const previous = resolve(process.argv[2] ?? root);
const win = process.platform === "win32";
const bin = process.env.NULLTRACE_PG_BIN;
assert(bin, "Set NULLTRACE_PG_BIN to the PostgreSQL server bin directory.");
const tool = (name) => join(bin, win ? name + ".exe" : name);
const wrapper = win ? "nulltrace.ps1" : "nulltrace.sh";
assert(
  existsSync(join(previous, wrapper)),
  "Missing previous launcher checkout.",
);
async function freePort() {
  const server = createServer();
  await new Promise((resolve, reject) =>
    server.once("error", reject).listen(0, "127.0.0.1", resolve),
  );
  const port = String(server.address().port);
  await new Promise((resolve) => server.close(resolve));
  return port;
}
const web = await freePort();
let db = await freePort();
while (db === web) db = await freePort();
const temp = mkdtempSync(join(tmpdir(), "nulltrace lifecycle "));
const home = join(temp, "private profile");
const store = join(home, "store");
const cluster = join(store, "cluster");
const env = {
  ...Object.fromEntries(
    Object.entries(process.env).filter(
      ([key]) => !/^(PG|NULLTRACE_|NETDOCTOR_)/i.test(key),
    ),
  ),
  NULLTRACE_HOME: home,
  NULLTRACE_PG_BIN: bin,
  NULLTRACE_PORT: web,
  NULLTRACE_DB_PORT: db,
};
function run(command, args, cwd = root, extra = {}) {
  const result = spawnSync(command, args, {
    cwd,
    env: { ...env, ...extra },
    encoding: "utf8",
    timeout: 300000,
    ...(command === tool("pg_ctl") ? { stdio: "inherit" } : {}),
  });
  if (result.error) throw result.error;
  assert.equal(
    result.status,
    0,
    ((result.stdout ?? "") + (result.stderr ?? "")).replace(
      /[a-f0-9]{64}/gi,
      "[redacted]",
    ),
  );
  return result.stdout?.trim();
}
function launch(action, cwd = root) {
  console.log("Checking", action, cwd === root ? "current" : "previous");
  return win
    ? run("pwsh", ["-NoProfile", "-File", join(cwd, wrapper), action], cwd)
    : run(join(cwd, wrapper), [action], cwd);
}
function sql(statement) {
  const keys = JSON.parse(
    readFileSync(join(store, "credentials.json"), "utf8"),
  );
  return run(
    tool("psql"),
    [
      "-XAtw",
      "-h",
      "127.0.0.1",
      "-p",
      db,
      "-U",
      "nt_app",
      "-d",
      "nulltrace_dev",
      "-v",
      "ON_ERROR_STOP=1",
      "-c",
      statement,
    ],
    root,
    { PGPASSWORD: keys.app, PGCONNECT_TIMEOUT: "5" },
  );
}
async function verify() {
  const response = await fetch("http://127.0.0.1:" + web + "/healthz", {
    signal: AbortSignal.timeout(5000),
    redirect: "error",
  });
  assert.equal((await response.json()).status, "ok");
  assert.equal(
    sql(
      "SELECT s.name FROM sites s JOIN collection_jobs j ON s.id=j.site_id WHERE j.report->>'label'='saved'",
    ),
    "Synthetic history",
  );
  assert.equal(
    sql("SELECT rolcanlogin FROM pg_roles WHERE rolname='migrator'"),
    "f",
  );
}
try {
  launch("doctor", previous);
  launch("start", previous);
  assert.match(launch("start", previous), /Already running/);
  sql(`INSERT INTO sites(id,name,scopes) VALUES ('00000000-0000-4000-8000-000000000001','Synthetic history','[]');
 INSERT INTO collection_jobs(id,site_id,status,created_at,source_kind,report)
 SELECT '00000000-0000-4000-8000-000000000002',id,'completed',now(),'synthetic_fixture','{"label":"saved"}' FROM sites;`);
  await verify();
  launch("stop", previous);
  // The native CI job stages one candidate before this test. The previous
  // launcher just built its own dashboard, so package that revision too.
  if (process.env.GITHUB_ACTIONS === "true" && previous !== root) {
    const version = readFileSync(
      join(import.meta.dirname, "package-version.txt"),
      "utf8",
    ).trim();
    const stages = readdirSync(join(root, "bin")).filter((name) =>
      name.startsWith(version + "-"),
    );
    assert.equal(stages.length, 1, "Expected one clean CI package stage");
    const output = run(process.execPath, ["scripts/package.mjs"], previous);
    const match = output.match(/^Verified private staging directory (.+)$/m);
    assert(match, "Previous package build did not report a stage");
    console.log(
      run(
        process.execPath,
        [
          "scripts/package-rollback.mjs",
          match[1],
          join(root, "bin", stages[0]),
        ],
        root,
        { NULLTRACE_PG_BIN: bin },
      ),
    );
  }
  launch("update");
  await verify();
  assert.equal(
    sql(
      "SELECT has_table_privilege('nt_app','sites','DELETE') OR has_table_privilege('nt_app','findings','UPDATE') OR has_table_privilege('nt_app','incidents','DELETE') OR has_column_privilege('nt_app','snapshots','payload','UPDATE')",
    ),
    "f",
  );
  sql(`INSERT INTO devices(id,site_id,inventory_key,address,port,vendor) SELECT gen_random_uuid(),id,'fixture','192.0.2.1',22,'unverified' FROM sites;
  INSERT INTO collections(id,site_id,job_id,device_id) SELECT gen_random_uuid(),d.site_id,j.id,d.id FROM devices d JOIN collection_jobs j ON j.site_id=d.site_id;
  INSERT INTO snapshots(id,site_id,collection_id,device_id,observed_at,complete,payload) SELECT gen_random_uuid(),site_id,id,device_id,now(),true,'{"fixture":true}' FROM collections;
  UPDATE snapshots SET baseline='fixture';
  INSERT INTO incidents(id,site_id,job_id,kind,reported_start,assessment) SELECT gen_random_uuid(),site_id,id,'slow-network',now(),'{"fixture":true}' FROM collection_jobs;`);
  launch("restart");
  await verify();
  launch("stop");
  assert.match(launch("backup"), /Verified backup saved/);
  const backup = join(
    home,
    readdirSync(home).find((name) => name.startsWith("backup-")),
  );
  const counts = JSON.parse(readFileSync(join(backup, "counts.json"), "utf8"));
  for (const table of ["sites", "collection_jobs", "snapshots", "incidents"])
    assert.equal(counts[table], 1);
  assert(existsSync(join(backup, "history.dump")));
  if (!win) {
    assert.equal(statSync(join(backup, "history.dump")).mode & 0o077, 0);
    const file = join(store, "credentials.json");
    chmodSync(file, 0o640);
    try {
      assert.throws(() => launch("backup"), /Linux mode 600/);
    } finally {
      chmodSync(file, 0o600);
    }
  }
  assert(!existsSync(join(cluster, "postmaster.pid")));
  // Reproduce an interrupted supervisor by leaving only the disposable database running.
  run(tool("pg_ctl"), [
    "-D",
    cluster,
    "-w",
    "-l",
    join(store, "postgres.log"),
    "-o",
    "-h 127.0.0.1 -p " + db + " -c unix_socket_directories=",
    "start",
  ]);
  launch("restart");
  await verify();
  assert.equal(
    sql("SELECT count(*) FROM pg_database WHERE datname LIKE 'nt_check_%'"),
    "0",
  );
  launch("stop");
  launch("uninstall");
  assert(existsSync(join(backup, "history.dump")));
  assert(
    !existsSync(
      join(home, win ? "nulltrace-dashboard.exe" : "nulltrace-dashboard"),
    ),
  );
  assert(existsSync(join(cluster, "PG_VERSION")));
  launch("start");
  await verify();
  console.log(
    "Saved history survived update, restart, interruption and reinstall.",
  );
} finally {
  try {
    launch("stop");
  } catch (error) {
    console.error("Cleanup failed. Temporary store retained.", error.message);
    process.exitCode = 1;
  }
  assert(
    !existsSync(join(cluster, "postmaster.pid")),
    "Database still running. Temporary store retained.",
  );
  if (!process.exitCode) rmSync(temp, { recursive: true, force: true });
}
