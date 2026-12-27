# Desktop launcher

**First time?** Follow [the dashboard setup](../README.md#install-from-source).
The launcher is in the source folder containing `scripts` and `web`.
If you downloaded only the Windows or Linux executable, use the
[terminal guide](EXPERIMENTAL.md) or get the source folder for the launcher.

Run the launcher from the folder containing `scripts` under your own desktop account.
Use Node.js 24 or newer with npm. For saved history, install Go as specified in
[go.mod](../go.mod) and the PostgreSQL 17, 18 or 19 **server tools**.
Include `postgres`, `initdb`, `pg_ctl` and `psql` from the same installation.
Run as a regular user. The launcher never installs system packages or registers
a system service. On Linux, install `xdg-open` for automatic browser launch.

| Task | Linux | Windows PowerShell |
| --- | --- | --- |
| Explore synthetic cases | `./nulltrace.sh demo` | `.\nulltrace.ps1 demo` |
| Check connected prerequisites | `./nulltrace.sh doctor` | `.\nulltrace.ps1 doctor` |
| Build on first use and start | `./nulltrace.sh start` | `.\nulltrace.ps1 start` |
| Check launcher state | `./nulltrace.sh status` | `.\nulltrace.ps1 status` |
| Open a fresh authenticated tab | `./nulltrace.sh restart` | `.\nulltrace.ps1 restart` |
| Stop the dashboard and database | `./nulltrace.sh stop` | `.\nulltrace.ps1 stop` |
| Rebuild and start from this checkout | `./nulltrace.sh update` | `.\nulltrace.ps1 update` |
| Verify a history backup while stopped | `./nulltrace.sh backup` | `.\nulltrace.ps1 backup` |
| Remove the installed executable | `./nulltrace.sh uninstall` | `.\nulltrace.ps1 uninstall` |

Both wrappers use the same launcher as `node scripts/launcher.mjs`.
For example, `node scripts/launcher.mjs start` works on both systems.
Only the launcher defaults to `start`. The public v0.1.0-experimental executable requires
a command such as `audit --offline matching`.

## Check your installation

Run `doctor` while NULLTRACE is stopped. It checks Node.js, npm, the local Go
toolchain, all four PostgreSQL programs, the stored database major version
and both connected ports. Each failed check includes a suggested fix.
An occupied port may belong to an existing instance. Run `status` first.
A permission error means the session restricts local listeners. Try a normal
desktop terminal before changing port numbers.

For missing dependencies, install [Node.js with npm](https://nodejs.org/en/download/),
[Go](https://go.dev/dl/) or [PostgreSQL](https://www.postgresql.org/download/).
For mixed PostgreSQL versions, set `NULLTRACE_PG_BIN` to a single matching
installation. For example, use `export NULLTRACE_PG_BIN=/usr/lib/postgresql/18/bin`
on Linux or `$env:NULLTRACE_PG_BIN = 'C:\Program Files\PostgreSQL\18\bin'`
in PowerShell for a version 18 store. Run `doctor` again after any changes.

## First session

**Demo** builds the UI and opens [Arcade Lab](http://127.0.0.1:4173/?demo=1).
Stop it with Ctrl+C. It needs neither Go nor PostgreSQL.

**Connected mode** starts a private cluster on numeric loopback, applies the
schema and launches the dashboard in the background. The first build needs
registry access or populated caches. Avoid concurrent builds in the same
checkout because `npm ci` replaces `web/node_modules`. The new inventory is
empty. Existing manual databases remain separate. Use the
[manual setup](../README.md#connect-to-stored-data) to keep using one.

Use the tab opened by the launcher. **Disconnect** pauses access. **Connect**
resumes it in that tab. **Sign out** forgets access. A second `start` reports
the running address. Use `restart` after closing the original tab or signing
out. This ends existing sessions, so let active jobs finish first. If the
browser fails to open, check the private `launcher.log` immediately for a
temporary file path. It expires within one minute. Never share that file.

## Storage and recovery

The default data directory is `$XDG_DATA_HOME/nulltrace` on Linux, falling
back to `~/.local/share/nulltrace`. Windows uses `%LOCALAPPDATA%\nulltrace`.
Keep it private. The `store` directory contains history, database logs and
plaintext database credentials. Restrict access to your account and protect
backups. Keep this directory outside the source tree.

| Setting | Default or use |
| --- | --- |
| `NULLTRACE_HOME` | Absolute path to a new private directory. Keep the same value for every command. |
| `NULLTRACE_PG_BIN` | Absolute directory containing matching PostgreSQL programs. Overrides discovery. |
| `NULLTRACE_PORT` | Dashboard port 8080 |
| `NULLTRACE_DB_PORT` | Private PostgreSQL port 55432 |
| `NULLTRACE_DEMO_PORT` | Foreground demo port 4173 |

If 8080 is occupied, use `export NULLTRACE_PORT=8081` in Bash or
`$env:NULLTRACE_PORT = '8081'` in PowerShell, then rerun `doctor` and `start`.
Keep unrelated services running. All ports must be between 1024 and 65535.

After an interruption, run `restart`. If recovery fails, inspect
`store/postgres.log` and any `setup-*` directories left by interrupted first
installs. Keep these private. Never edit `PG_VERSION` or delete a lock file
to force startup. Reinstall the matching major version if needed.

Before upgrading, run `stop`, verify shutdown and back up the entire private
directory while stopped. Use a trusted updated checkout and run `update`.
This rebuilds locally and applies pending application migrations. It never
fetches Git changes or upgrades PostgreSQL. If migration fails, keep the
backup intact and restore a complete compatible copy before rolling back.

For removal, run `stop` then `uninstall`. The source, build caches, credentials
and history remain. Run `start` to rebuild against the same store. There is
no automatic purge.

## Verified history backups

Finish active jobs, run `stop`, then run `./nulltrace.sh backup` on Linux or
`.\nulltrace.ps1 backup` in PowerShell. Install matching `pg_dump` and
`pg_restore` alongside the server tools. Allow space for a dump and a
second database. The command briefly starts the managed database on its
configured loopback port and stops it again. Run `start` to resume work.

The command supports clean application schema 4. It restores the newly
generated archive into a temporary database in the same cluster, compares
ordered row counts and SHA-256 digests across the eight application tables
and migration ledger, then removes that temporary database. Only a successful
comparison produces `history.dump` and `counts.json` in a new private
`backup-*` directory. Treat `history.partial` as incomplete. On interruption,
run `stop` and inspect the logs. Have an administrator check for a leftover
`nt_check_*` database before reclaiming space.

**The archive is unencrypted.** It contains inventory and evidence. It
excludes cluster roles, role passwords, grants and launcher configuration.
Keep a separate protected copy on another device and preserve your stopped
profile as well. Keep the previous known-good backup until a replacement
has been verified. Uninstall preserves backups.

For recovery, use only a trusted archive and an isolated, empty database
owned by the migration role. An administrator can use
[pg_restore](https://www.postgresql.org/docs/current/app-pgrestore.html)
with `--no-owner --no-privileges --single-transaction` while connected as
that owner. Reapply [application permissions](SETUP_DATABASE.md#native-postgresql)
and compare each table count against `counts.json`. Inspect representative
jobs, snapshots and incidents before switching over. The launcher never
imports arbitrary archives into the active store.
