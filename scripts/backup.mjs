// Only restore the archive just produced by the stopped desktop installation.
import { spawn } from "node:child_process";
import { createHash, randomBytes } from "node:crypto";
import { mkdtempSync, renameSync, writeFileSync } from "node:fs";
import { join } from "node:path";

const tables = [
  "sites",
  "devices",
  "collection_jobs",
  "collections",
  "observations",
  "snapshots",
  "findings",
  "incidents",
  "schema_migrations",
];

// Stream deterministic rows into a digest. Never write raw records to a log.
async function fingerprint(psql, args, env, table) {
  const key = table === "schema_migrations" ? "version" : "id";
  const query =
    "SELECT to_jsonb(t)::text FROM public." + table + " t ORDER BY " + key;
  const hash = createHash("sha256");
  let count = 0;
  await new Promise((resolve, reject) => {
    const child = spawn(psql, [...args, "-c", query], {
      env,
      stdio: ["ignore", "pipe", "ignore"],
      windowsHide: true,
    });
    child.stdout.on("data", (chunk) => {
      hash.update(chunk);
      for (const byte of chunk) if (byte === 10) count++;
    });
    child.once("error", reject);
    child.once("close", (code) =>
      code === 0
        ? resolve()
        : reject(
            new Error("Could not read " + table + " for backup verification."),
          ),
    );
  });
  return { count, digest: hash.digest("hex") };
}

export async function verifiedBackup({ tool, run, home, dbPort, admin, env }) {
  const source = "nulltrace_dev";
  const scratch = "nt_check_" + randomBytes(12).toString("hex");
  const dir = mkdtempSync(
    join(home, "backup-" + new Date().toISOString().replaceAll(":", "-") + "-"),
  );
  const archive = join(dir, "history.partial");
  const connection = [
    "-w",
    "-h",
    "127.0.0.1",
    "-p",
    String(dbPort),
    "-U",
    "nt_admin",
  ];
  const clientEnv = {
    ...env,
    PGPASSWORD: admin,
    PGCONNECT_TIMEOUT: "5",
    PGREQUIREAUTH: "scram-sha-256",
    PGSSLMODE: "disable",
    PGTZ: "UTC",
    PGCLIENTENCODING: "UTF8",
  };
  const sqlArgs = (db) => [
    ...connection,
    "-XAtq",
    "-v",
    "ON_ERROR_STOP=1",
    "-d",
    db,
  ];
  const sql = (db, input) =>
    run(tool("psql"), sqlArgs(db), { env: clientEnv, input });
  const counts = {};
  try {
    if (
      sql(
        source,
        "SELECT version FROM public.schema_migrations WHERE NOT dirty;",
      ) !== "4"
    )
      throw Error(
        "Expected clean schema 4. Keep a stopped copy of the whole profile before migration.",
      );
    writeFileSync(archive, "", { flag: "wx", mode: 0o600 });
    run(
      tool("pg_dump"),
      [
        ...connection,
        "--format=custom",
        "--no-privileges",
        "--role=migrator",
        "--file",
        archive,
        "-d",
        source,
      ],
      { env: clientEnv },
    );
    sql(
      "postgres",
      "CREATE DATABASE " +
        scratch +
        " OWNER migrator TEMPLATE template0 ALLOW_CONNECTIONS false;",
    );
    try {
      sql(
        "postgres",
        "REVOKE ALL ON DATABASE " +
          scratch +
          " FROM PUBLIC; ALTER DATABASE " +
          scratch +
          " ALLOW_CONNECTIONS true;",
      );
      run(
        tool("pg_restore"),
        [
          ...connection,
          "--role=migrator",
          "--no-owner",
          "--no-privileges",
          "--single-transaction",
          "--exit-on-error",
          "-d",
          scratch,
          archive,
        ],
        { env: clientEnv, stdio: "ignore" },
      );
      for (const table of tables) {
        const original = await fingerprint(
          tool("psql"),
          sqlArgs(source),
          clientEnv,
          table,
        );
        const restored = await fingerprint(
          tool("psql"),
          sqlArgs(scratch),
          clientEnv,
          table,
        );
        if (
          original.count !== restored.count ||
          original.digest !== restored.digest
        )
          throw Error("Restored rows differ in " + table + ".");
        counts[table] = original.count;
      }
    } finally {
      sql("postgres", "DROP DATABASE " + scratch + ";");
    }
    writeFileSync(
      join(dir, "counts.json"),
      JSON.stringify(counts, null, 2) + "\n",
      { flag: "wx", mode: 0o600 },
    );
    const final = join(dir, "history.dump");
    renameSync(archive, final);
    console.log("Verified backup saved to " + final);
  } catch (error) {
    throw Error(
      "Backup incomplete in " +
        dir +
        ". Keep your previous backup. Check disk space, server logs and matching PostgreSQL tools. " +
        error.message,
    );
  }
}
