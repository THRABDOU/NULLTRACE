import { fork, spawn, spawnSync } from "node:child_process";
import { createHash, randomBytes } from "node:crypto";
import {
  closeSync,
  openSync,
  existsSync,
  lstatSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  readdirSync,
  renameSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { createServer } from "node:net";
import { homedir, tmpdir } from "node:os";
import { delimiter, isAbsolute, join, resolve } from "node:path";
import { setTimeout as wait } from "node:timers/promises";

const windows = process.platform === "win32";
const root = resolve(import.meta.dirname, "..");
const env = Object.fromEntries(
  Object.entries(process.env).filter(
    ([name]) => !/^(PG|NULLTRACE_|NETDOCTOR_)/i.test(name),
  ),
);
const host = "127.0.0.1";
const home =
  process.env.NULLTRACE_HOME ??
  join(
    windows
      ? process.env.LOCALAPPDATA
      : process.env.XDG_DATA_HOME || join(homedir(), ".local", "share"),
    "nulltrace",
  );
const store = join(home, "store");
const executable = (name) => (windows ? name + ".exe" : name);
const binary = join(home, executable("nulltrace-dashboard"));
const running = join(home, "running");
const stopFile = join(home, "stop");
const secret = () => randomBytes(32).toString("hex");
const read = (file) => readFileSync(file, "utf8").trim();
const save = (file, value) =>
  writeFileSync(file, value, { mode: 0o600, flag: "wx" });
function fail(message) {
  throw new Error(message);
}

function port(name, fallback) {
  const value = process.env[name] ?? String(fallback);
  if (!/^\d+$/.test(value) || Number(value) < 1024 || Number(value) > 65535)
    fail("Set " + name + " to a port between 1024 and 65535.");
  return Number(value);
}
function bind(options) {
  return new Promise((resolve, reject) => {
    const server = createServer((socket) => socket.destroy());
    server.once("error", reject);
    server.listen(options, () => resolve(server));
  });
}
async function checkPort(name, value) {
  try {
    (await bind({ host, port: value })).close();
  } catch (error) {
    if (["EPERM", "EACCES"].includes(error.code))
      fail(
        "Permission denied on " +
          host +
          ":" +
          value +
          ". Run in a desktop session that allows local listeners.",
      );
    fail(
      host +
        ":" +
        value +
        " is unavailable. Stop the conflicting service or change " +
        name +
        ".",
    );
  }
}
function run(program, args, options = {}) {
  const result = spawnSync(program, args, {
    cwd: root,
    env,
    encoding: "utf8",
    ...options,
  });
  if (["EACCES", "EPERM"].includes(result.error?.code))
    fail(
      "Permission denied while running " +
        program +
        ". Check executable permissions and local process restrictions.",
    );
  if (result.error?.code === "ENOENT")
    fail(
      "Install " + program + " and add it to PATH, then reopen the terminal.",
    );
  if (result.status !== 0)
    fail(
      program +
        " " +
        args[0] +
        " failed. " +
        (result.error?.message ??
          result.stderr?.trim() ??
          "Check the build output and dependency access."),
    );
  return result.stdout?.trim();
}
function npm(args) {
  // Only fixed commands and validated numeric port values reach cmd.exe.
  run(windows ? "npm.cmd" : "npm", ["--prefix", "web", ...args], {
    shell: windows,
    stdio: "inherit",
  });
}
function buildWeb() {
  npm(["ci", "--no-audit", "--no-fund"]);
  npm(["run", "build"]);
}
// Keep version probes independent of socket-backed child process pipes.
// Only public tool version output may be written here.
function versionOf(program, args = ["--version"], options = {}) {
  const dir = mkdtempSync(join(tmpdir(), "nulltrace-version-"));
  const output = join(dir, "version");
  try {
    const fd = openSync(output, "wx", 0o600);
    try {
      run(program, args, {
        ...options,
        timeout: 15000,
        stdio: ["ignore", fd, "inherit"],
      });
    } finally {
      closeSync(fd);
    }
    return read(output);
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
}
function requireGo() {
  const required = read(join(root, "go.mod")).match(/^go (\S+)/m)[1];
  const installed = versionOf("go", ["env", "GOVERSION"], {
    env: { ...env, GOTOOLCHAIN: "local" },
  }).match(/^go(\d+)\.(\d+)\.(\d+)/);
  if (
    !installed ||
    installed
      .slice(1)
      .map(Number)
      .join(".")
      .localeCompare(required, "en", { numeric: true }) < 0
  )
    fail("Install Go " + required + " or newer from https://go.dev/dl/.");
  return installed[0];
}
function requireNpm() {
  const version = versionOf(windows ? "npm.cmd" : "npm", ["--version"], {
    shell: windows,
  });
  if (!/^\d+\.\d+\.\d+/.test(version))
    fail("Install npm with Node.js from https://nodejs.org/en/download.");
  return version;
}
function checkStore() {
  if (!existsSync(store) && existsSync(join(home, "installed")))
    fail(
      "Missing store. Restore the entire store from backup before starting.",
    );
  const tool = postgres();
  if (existsSync(store)) credentials(store);
  return tool;
}
async function doctor() {
  const problems = [];
  async function check(name, inspect) {
    try {
      console.log("[OK] " + name + "  " + (await inspect()));
    } catch (error) {
      problems.push(name + "  " + error.message);
    }
  }
  await check("Node.js", () => process.version);
  await check("npm", requireNpm);
  await check("Go", requireGo);
  await check("PostgreSQL", () => checkStore()("postgres"));
  const ports = new Set();
  for (const [key, fallback] of [
    ["NULLTRACE_PORT", 8080],
    ["NULLTRACE_DB_PORT", 55432],
  ]) {
    await check(key, async () => {
      const value = port(key, fallback);
      if (ports.has(value))
        fail("Choose different NULLTRACE_PORT and NULLTRACE_DB_PORT values.");
      ports.add(value);
      await checkPort(key, value);
      return host + ":" + value;
    });
  }
  console.log("Data directory " + home);
  if (problems.length)
    fail(
      problems.map((p) => "[Check] " + p).join("\n") +
        "\nRun doctor again after fixes. The demo needs only Node.js, npm and a free local port.",
    );
  console.log("Ready. Run start to open the dashboard.");
}
function build() {
  buildWeb();
  const candidate = binary + ".new";
  run(
    "go",
    [
      "build",
      "-trimpath",
      "-tags",
      "dashboard",
      "-o",
      candidate,
      "./cmd/nulltrace",
    ],
    { stdio: "inherit" },
  );
  if (existsSync(store) && !existsSync(join(home, "needs-migration")))
    save(join(home, "needs-migration"), "pending");
  renameSync(candidate, binary);
}

function checkHome() {
  if (!isAbsolute(home))
    fail("NULLTRACE_HOME must be an absolute private directory.");
  if (!existsSync(home)) return;
  const info = lstatSync(home);
  if (
    !info.isDirectory() ||
    (!windows && (info.uid !== process.getuid() || info.mode & 0o077))
  )
    fail(
      "Use a private NULLTRACE_HOME owned by your account (Linux mode 700).",
    );
  const marker = join(home, "launcher-v1");
  if (!existsSync(marker) || read(marker) !== "NULLTRACE")
    fail(
      "Unrecognized directory. Choose a new NULLTRACE_HOME. Existing files were left alone.",
    );
}
function initializeHome() {
  if (!existsSync(home)) {
    mkdirSync(home, { recursive: true, mode: 0o700 });
    save(join(home, "launcher-v1"), "NULLTRACE");
  }
}

function postgres(dir = store) {
  const versionFile = join(dir, "cluster", "PG_VERSION");
  if (
    existsSync(dir) &&
    (!existsSync(versionFile) || !existsSync(join(dir, "credentials.json")))
  )
    fail(
      "Incomplete store. Restore the entire store from backup before starting.",
    );
  const major = existsSync(dir) ? read(versionFile) : null;
  if (major !== null && !["17", "18", "19"].includes(major))
    fail(
      "Unsupported PostgreSQL " +
        major +
        " store. Restore into a supported version using a logical backup.",
    );
  if (process.env.NULLTRACE_PG_BIN && !isAbsolute(process.env.NULLTRACE_PG_BIN))
    fail(
      "Set NULLTRACE_PG_BIN to the absolute path of your PostgreSQL bin directory.",
    );
  const paths = process.env.NULLTRACE_PG_BIN
    ? [process.env.NULLTRACE_PG_BIN]
    : [
        ...process.env.PATH.split(delimiter),
        ...[19, 18, 17].map((v) =>
          windows
            ? join(process.env.ProgramFiles, "PostgreSQL", String(v), "bin")
            : "/usr/lib/postgresql/" + v + "/bin",
        ),
      ];
  const programs = ["postgres", "initdb", "pg_ctl", "psql"];
  for (const path of new Set(paths)) {
    if (!isAbsolute(path)) continue;
    const tool = (name) => join(path, executable(name));
    if (!programs.every((name) => existsSync(tool(name)))) continue;
    const versions = programs.map(
      (name) => versionOf(tool(name)).match(/PostgreSQL\) (\d+)\./)?.[1],
    );
    const version = versions[0];
    if (!versions.every((value) => value === version)) {
      if (process.env.NULLTRACE_PG_BIN)
        fail(
          "Mixed PostgreSQL versions. Set NULLTRACE_PG_BIN to a single matching server installation.",
        );
      continue;
    }
    if (["17", "18", "19"].includes(version) && (!major || version === major))
      return tool;
  }
  fail(
    "Install PostgreSQL " +
      (major ?? "17, 18 or 19") +
      " server tools (postgres, initdb, pg_ctl, psql) from https://www.postgresql.org/download/ and set NULLTRACE_PG_BIN to the matching bin directory. Never edit PG_VERSION.",
  );
}
function ctl(tool, dir, ...args) {
  // A Windows server can inherit pg_ctl's output pipes and prevent EOF
  // long after pg_ctl exits. Route startup diagnostics to a regular file.
  const log = join(dir, "control.log");
  const fd = openSync(log, "a", 0o600);
  try {
    run(
      tool("pg_ctl"),
      ["-D", join(dir, "cluster"), "-w", "-t", "60", ...args],
      { stdio: ["ignore", fd, fd], timeout: 75000 },
    );
  } catch (error) {
    fail(
      error.message +
        " Check " +
        log +
        " and postgres.log in the same directory.",
    );
  } finally {
    closeSync(fd);
  }
}
function startDB(tool, dir, dbPort) {
  ctl(
    tool,
    dir,
    "-l",
    join(dir, "postgres.log"),
    "-o",
    "-h 127.0.0.1 -p " + dbPort + " -c unix_socket_directories=",
    "start",
  );
}
function stopDB(tool, dir) {
  ctl(tool, dir, "-m", "fast", "stop");
}
function database(user, password, dbPort) {
  return {
    ...env,
    NULLTRACE_DATABASE_URL:
      "postgres://" +
      user +
      ":" +
      password +
      "@" +
      host +
      ":" +
      dbPort +
      "/nulltrace_dev?sslmode=disable",
  };
}
function credentials(dir) {
  let keys;
  const file = join(dir, "credentials.json");
  if (!lstatSync(dir).isDirectory())
    fail("Refusing a linked store. Restore a private store directory.");
  const info = lstatSync(file);
  if (
    !info.isFile() ||
    info.nlink !== 1 ||
    (!windows && (info.uid !== process.getuid() || info.mode & 0o077))
  )
    fail(
      "Keep credentials.json in a private, unlinked file owned by your account (Linux mode 600).",
    );
  try {
    keys = JSON.parse(read(file));
  } catch {
    fail("Cannot read database credentials. Restore the store from backup.");
  }
  for (const name of ["admin", "owner", "app"])
    if (typeof keys?.[name] !== "string" || !/^[a-f0-9]{64}$/.test(keys[name]))
      fail(
        "Invalid database credentials file. Restore your store from backup.",
      );
  return keys;
}

// After a hard interruption the dashboard loses its stdin pipe, but PostgreSQL
// can survive. Authenticate and match the data directory before requesting stop.
function recover(dir) {
  const cluster = join(dir, "cluster");
  const pid = join(cluster, "postmaster.pid");
  if (!existsSync(pid)) return;
  const tool = postgres(dir);
  const status = spawnSync(tool("pg_ctl"), ["-D", cluster, "status"], { env });
  if (status.status === 3) return;
  const dbPort = read(pid).split(/\r?\n/)[3];
  if (status.status !== 0 || !/^\d+$/.test(dbPort))
    fail("Cannot verify the local server. Check store/postgres.log.");
  const directory = run(
    tool("psql"),
    [
      "-XAtw",
      "-h",
      host,
      "-p",
      dbPort,
      "-U",
      "nt_admin",
      "-d",
      "postgres",
      "-c",
      "SHOW data_directory",
    ],
    {
      env: {
        ...env,
        PGPASSWORD: credentials(dir).admin,
        PGREQUIREAUTH: "scram-sha-256",
        PGCONNECT_TIMEOUT: "3",
        PGSSLMODE: "disable",
      },
    },
  );
  if (resolve(directory) !== resolve(cluster))
    fail("Server directory mismatch. No stop requested.");
  stopDB(tool, dir);
}
function migrate(tool, dir, dbPort, first) {
  const keys = credentials(dir);
  function sql(db, input) {
    run(
      tool("psql"),
      [
        "-X",
        "-w",
        "-h",
        host,
        "-p",
        String(dbPort),
        "-U",
        "nt_admin",
        "-d",
        db,
        "-v",
        "ON_ERROR_STOP=1",
      ],
      {
        env: {
          ...env,
          PGPASSWORD: keys.admin,
          PGREQUIREAUTH: "scram-sha-256",
          PGSSLMODE: "disable",
        },
        input,
      },
    );
  }
  if (first)
    sql(
      "postgres",
      `
 CREATE ROLE migrator LOGIN PASSWORD '${keys.owner}';
 CREATE ROLE nt_app LOGIN PASSWORD '${keys.app}';
 CREATE DATABASE nulltrace_dev OWNER migrator;
 REVOKE ALL ON DATABASE nulltrace_dev FROM PUBLIC;
 GRANT CONNECT ON DATABASE nulltrace_dev TO nt_app;
 REVOKE CONNECT ON DATABASE postgres,template1 FROM PUBLIC;`,
    );
  else sql("postgres", `ALTER ROLE migrator LOGIN;`);
  try {
    run(binary, ["history", "migrate"], {
      env: database("migrator", keys.owner, dbPort),
    });
  } finally {
    sql("postgres", "ALTER ROLE migrator NOLOGIN;");
  }
  sql(
    "nulltrace_dev",
    `
 BEGIN;
 REVOKE ALL ON SCHEMA public FROM PUBLIC;
 GRANT USAGE ON SCHEMA public TO nt_app;
 REVOKE ALL ON sites,devices,collection_jobs,collections,observations,snapshots,findings,incidents FROM nt_app;
 GRANT SELECT,INSERT ON sites,devices,collection_jobs,collections,observations,snapshots,findings,incidents TO nt_app;
 GRANT UPDATE(name) ON sites TO nt_app;
 GRANT UPDATE(vendor,topology_name) ON devices TO nt_app;
 GRANT UPDATE(baseline) ON snapshots TO nt_app;
 GRANT UPDATE(status,started_at,finished_at,cancel_requested,report,discovery),DELETE ON collection_jobs TO nt_app;
 COMMIT;`,
  );
}
function installDB(tool, dbPort) {
  const dir = mkdtempSync(join(home, "setup-"));
  const keys = { admin: secret(), owner: secret(), app: secret() };
  save(join(dir, "credentials.json"), JSON.stringify(keys));
  const password = join(dir, "init-password");
  save(password, keys.admin + "\n");
  try {
    run(tool("initdb"), [
      "-D",
      join(dir, "cluster"),
      "-U",
      "nt_admin",
      "-A",
      "scram-sha-256",
      "--pwfile=" + password,
      "--locale=C",
      "--encoding=UTF8",
    ]);
  } finally {
    rmSync(password);
  }
  startDB(tool, dir, dbPort);
  try {
    migrate(tool, dir, dbPort, true);
  } finally {
    stopDB(tool, dir);
  }
  renameSync(dir, store);
}

async function serve(port, dbPort) {
  const address = host + ":" + port;
  const keys = credentials(store);
  const child = spawn(
    binary,
    ["serve", "--open", "--watch-stdin", "--listen", address],
    {
      env: {
        ...database("nt_app", keys.app, dbPort),
        NULLTRACE_TEAM_ADDR: process.env.NULLTRACE_TEAM_ADDR,
        NULLTRACE_TEAM_CERT: process.env.NULLTRACE_TEAM_CERT,
        NULLTRACE_TEAM_KEY: process.env.NULLTRACE_TEAM_KEY,
        NULLTRACE_GNS3_URL: process.env.NULLTRACE_GNS3_URL,
        NULLTRACE_GNS3_AUTH: process.env.NULLTRACE_GNS3_AUTH,
      },
      stdio: ["pipe", "pipe", "pipe"],
      cwd: home,
    },
  );
  let exited = false;
  let error = "";
  child.stderr.on("data", (data) => {
    error += data;
  });
  const done = new Promise((resolve) => {
    child.on("error", (e) => {
      error = e.message;
    });
    child.once("close", () => {
      exited = true;
      resolve();
    });
  });
  let listening = false;
  child.stdout.on("data", (data) => {
    if (data.toString().includes("listening on " + address)) listening = true;
  });
  let stopping = false;
  for (const signal of ["SIGTERM", "SIGINT"])
    process.on(signal, () => {
      stopping = true;
    });
  try {
    for (let i = 0; i < 150 && !exited && !stopping; i++) {
      if (listening) {
        const response = await fetch("http://" + address + "/healthz", {
          signal: AbortSignal.timeout(2000),
          redirect: "error",
        });
        if (response.ok && (await response.json()).status === "ok") {
          save(running, address);
          process.send(
            "NULLTRACE running at http://" +
              address +
              "/. Use restart to open a new signed-in tab.",
          );
          process.disconnect();
          while (!exited && !stopping && !existsSync(stopFile)) {
            if (error) {
              writeFileSync(join(home, "launcher.log"), error, { mode: 0o600 });
              error = "";
            }
            await wait(250);
          }
          return;
        }
      }
      await wait(100);
    }
    fail(
      error.trim() ||
        "Dashboard startup timed out. Check the database log and run doctor.",
    );
  } finally {
    child.stdin.end();
    const timeout = setTimeout(() => child.kill(), 12000);
    await done;
    clearTimeout(timeout);
    rmSync(running, { force: true });
  }
}

async function background() {
  const child = fork(import.meta.filename, ["worker"], {
    detached: true,
    stdio: ["ignore", "ignore", "ignore", "ipc"],
    env: process.env,
  });
  await new Promise((resolve, reject) => {
    child.once("error", reject);
    child.once("exit", () =>
      reject(
        new Error(
          "Startup interrupted. Run doctor and check the private PostgreSQL log.",
        ),
      ),
    );
    child.once("message", (message) => {
      child.unref();
      if (message.error) reject(new Error(message.error));
      else {
        console.log(message);
        resolve();
      }
    });
  });
}

async function lock() {
  const hash = createHash("sha256")
    .update(windows ? resolve(home).toLowerCase() : resolve(home))
    .digest("hex");
  const path = windows
    ? "\\\\.\\pipe\\nulltrace-" + hash
    : "\0nulltrace-" + hash;
  try {
    return await bind({ path });
  } catch (error) {
    if (error.code === "EADDRINUSE") return null;
    if (["EPERM", "EACCES"].includes(error.code))
      fail(
        "Cannot acquire the launcher lock. Run in a desktop session that allows local sockets, or run doctor for details.",
      );
    throw error;
  }
}
async function main() {
  const action = process.argv[2] ?? "start";
  if (action === "help" || action === "--help") {
    console.log(
      "NULLTRACE   demo | doctor | start | status | stop | restart | update | backup | uninstall",
    );
    return;
  }
  if (Number(process.versions.node.split(".")[0]) < 24)
    fail(
      "Install Node.js 24 or newer with npm from https://nodejs.org/en/download.",
    );
  if (action === "demo") {
    const demo = port("NULLTRACE_DEMO_PORT", 4173);
    await checkPort("NULLTRACE_DEMO_PORT", demo);
    requireNpm();
    buildWeb();
    npm(["run", "demo", "--", "--strictPort", "--port", String(demo)]);
    return;
  }
  if (
    ![
      "doctor",
      "start",
      "status",
      "stop",
      "restart",
      "update",
      "backup",
      "uninstall",
      "worker",
    ].includes(action) ||
    (action === "worker" && !process.send)
  )
    fail("Unknown command. Run help for options.");
  checkHome();
  if (action === "doctor") return doctor();
  let guard = await lock();
  if (!guard) {
    if (!existsSync(running))
      fail("Another operation is in progress. Retry after it finishes.");
    if (["start", "status"].includes(action)) {
      console.log(
        "Already running at http://" +
          read(running) +
          "/. Use restart to open a new signed-in tab.",
      );
      return;
    }
    if (!["stop", "restart"].includes(action))
      fail("Stop NULLTRACE before running " + action + ".");
    if (!existsSync(stopFile)) save(stopFile, "stop");
    for (let i = 0; i < 200 && !guard; i++) {
      await wait(100);
      guard = await lock();
    }
    if (!guard) fail("Still stopping. Retry status in a minute.");
  }
  try {
    if (action === "status") {
      console.log(
        existsSync(join(store, "cluster", "postmaster.pid"))
          ? "Launcher stopped. Run restart to check the interrupted database."
          : "Launcher stopped. Run doctor to check ports.",
      );
      return;
    }
    if (["stop", "restart"].includes(action) && existsSync(home)) {
      recover(store);
      for (const entry of readdirSync(home, { withFileTypes: true })) {
        if (entry.isDirectory() && /^setup-[a-zA-Z0-9]{6}$/.test(entry.name))
          recover(join(home, entry.name));
      }
    }
    if (action === "stop") {
      console.log("Launcher stopped. History preserved.");
      return;
    }
    if (action === "backup") {
      if (!existsSync(store))
        fail(
          "No managed history to back up. Start the launcher once to create a store.",
        );
      if (existsSync(join(store, "cluster", "postmaster.pid")))
        fail("Run stop before making a backup.");
      const tool = checkStore();
      const major = read(join(store, "cluster", "PG_VERSION"));
      for (const name of ["pg_dump", "pg_restore"]) {
        if (
          !existsSync(tool(name)) ||
          !versionOf(tool(name)).includes("PostgreSQL) " + major + ".")
        )
          fail(
            "Install " +
              name +
              " for PostgreSQL " +
              major +
              " in the server bin directory.",
          );
      }
      const dbPort = port("NULLTRACE_DB_PORT", 55432);
      await checkPort("NULLTRACE_DB_PORT", dbPort);
      startDB(tool, store, dbPort);
      try {
        const { verifiedBackup } = await import("./backup.mjs");
        await verifiedBackup({
          tool,
          run,
          home,
          dbPort,
          admin: credentials(store).admin,
          env,
        });
      } finally {
        stopDB(tool, store);
      }
      return;
    }
    if (action === "uninstall") {
      if (existsSync(join(store, "cluster", "postmaster.pid")))
        fail("Run stop before uninstalling.");
      rmSync(binary, { force: true });
      console.log(
        "Removed the installed dashboard. History and credentials retained in " +
          store,
      );
      return;
    }
    const webPort = port("NULLTRACE_PORT", 8080);
    const dbPort = port("NULLTRACE_DB_PORT", 55432);
    if (webPort === dbPort)
      fail("Choose different NULLTRACE_PORT and NULLTRACE_DB_PORT values.");
    const tool = checkStore();
    await checkPort("NULLTRACE_PORT", webPort);
    await checkPort("NULLTRACE_DB_PORT", dbPort);
    const buildNeeded = !existsSync(binary) || action === "update";
    if (buildNeeded) {
      requireGo();
      requireNpm();
    }
    initializeHome();
    if (buildNeeded) {
      console.log("Building the dashboard from this checkout…");
      build();
    }
    if (action !== "worker") {
      guard.close();
      guard = null;
      return await background();
    }
    rmSync(join(home, "launcher.log"), { force: true });
    rmSync(stopFile, { force: true });
    rmSync(running, { force: true });
    if (!existsSync(store)) installDB(tool, dbPort);
    if (!existsSync(join(home, "installed")))
      save(join(home, "installed"), "v1");
    startDB(tool, store, dbPort);
    try {
      if (existsSync(join(home, "needs-migration"))) {
        migrate(tool, store, dbPort, false);
        rmSync(join(home, "needs-migration"));
      }
      await serve(webPort, dbPort);
    } finally {
      stopDB(tool, store);
    }
  } finally {
    guard?.close();
  }
}
main().catch((error) => {
  if (process.connected)
    process.send({
      error: error.message.replace(/[a-f0-9]{64}/gi, "[redacted]"),
    });
  else console.error(error.message);
  process.exitCode = 1;
});
