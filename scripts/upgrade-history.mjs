// Exercise the shipped SQL in an isolated, socket-free PostgreSQL backend.
import { openSync, closeSync } from "node:fs";
import assert from "node:assert/strict";
import { randomBytes } from "node:crypto";
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

const bin = process.env.NULLTRACE_PG_BIN;
assert(bin, "Set NULLTRACE_PG_BIN to the PostgreSQL server bin directory.");
const dir = mkdtempSync(join(tmpdir(), "nulltrace-schema-"));
const cluster = join(dir, "cluster");
const password = join(dir, "password");
const env = Object.fromEntries(
  Object.entries(process.env).filter(([name]) => !/^PG/i.test(name)),
);
function invoke(name, args, input) {
  const files = ["input", "stdout", "stderr"].map((file) => join(dir, file));
  writeFileSync(files[0], input ?? "");
  const stdio = files.map((file, i) => openSync(file, i ? "w" : "r"));
  try {
    const result = spawnSync(join(bin, name), args, {
      stdio,
      env: { ...env, LC_ALL: "C" },
      timeout: 90000,
    });
    if (result.error) throw result.error;
    const stderr = readFileSync(files[2], "utf8");
    assert.equal(result.status, 0, stderr);
    // A single-user backend can continue after SQL errors and exit successfully.
    assert.doesNotMatch(stderr, /\b(ERROR|FATAL|PANIC):/);
    return readFileSync(files[1], "utf8");
  } finally {
    stdio.forEach((fd) => closeSync(fd));
  }
}
function execute(sql) {
  return invoke(
    "postgres",
    ["--single", "-D", cluster, "-j", "postgres"],
    sql.trim() + "\n\n",
  );
}
function apply(name) {
  execute(
    readFileSync(
      join(
        import.meta.dirname,
        "../internal/storage/migrations",
        name + ".up.sql",
      ),
      "utf8",
    ),
  );
}
try {
  writeFileSync(password, randomBytes(32).toString("hex") + "\n", {
    mode: 0o600,
  });
  invoke("initdb", [
    "-D",
    cluster,
    "-A",
    "scram-sha-256",
    "--pwfile=" + password,
    "--locale=C",
    "--encoding=UTF8",
    "--no-sync",
  ]);
  apply("000001_history");
  execute(`INSERT INTO sites(id,name,scopes) VALUES ('00000000-0000-4000-8000-000000000001','Upgrade fixture','[]');
 INSERT INTO collection_jobs(id,site_id,status,created_at,source_kind,report)
 SELECT '00000000-0000-4000-8000-000000000002',id,'completed','2026-01-01 UTC','synthetic_fixture','{"saved":true}' FROM sites;`);
  apply("000002_execution");
  apply("000003_incidents");
  execute(`INSERT INTO incidents(id,site_id,job_id,kind,reported_start,assessment)
 SELECT '00000000-0000-4000-8000-000000000003',site_id,id,'slow-network',created_at,'{"saved":true}' FROM collection_jobs;`);
  apply("000004_audit");
  const output =
    execute(`SELECT count(*) AS preserved FROM sites s JOIN collection_jobs j ON j.site_id=s.id JOIN incidents i ON i.job_id=j.id AND i.site_id=s.id
 WHERE s.name='Upgrade fixture' AND j.job_type='legacy' AND j.source_job IS NULL
 AND j.status='completed' AND j.report='{"saved":true}'::jsonb AND i.assessment=j.report;`);
  assert.match(output, /preserved = "1"/);
  console.log(
    invoke("postgres", ["--version"]).trim(),
    "preserved the site, job report and incident through schema 4.",
  );
} finally {
  rmSync(dir, { recursive: true, force: true });
}
