# Optional development database setup

Phases 0-2 do not need PostgreSQL. Phase 3 adds optional history and embedded
migrations; see [history commands and tests](HISTORY.md). Never point integration
tests at a production database.

## Choose an environment

| Purpose | Database | Access |
| --- | --- | --- |
| Synthetic dashboard or offline CLI | None | No database credentials |
| Saved local history | Dedicated development database | Migration owner during setup, restricted role during use |
| Integration tests | Separate disposable database ending in `_test` | Test owner with migration privileges |

Keep test and development URLs separate. After setup, rehearse a backup
and restore into a fresh database. Verify site, job, snapshot and incident
counts before depending on the backup. See [history](HISTORY.md) for
retention and deletion behavior.

## Native PostgreSQL

Use a supported native PostgreSQL release on Windows or Linux if Docker is
unavailable or too heavy. PostgreSQL 19.0 was tested for persistent local development on Kali.
PostgreSQL 18.7 and 17.12 also passed disposable integration tests.
Compose and CI retain the 17.12 baseline. Start a fresh cluster for a new
major version. Keep existing data directories with their original servers.
Use the official [downloads](https://www.postgresql.org/download/) and
[server setup documentation](https://www.postgresql.org/docs/17/runtime.html).
Use a dedicated development cluster listening only on loopback, SCRAM password
authentication, and distinct development/test databases. Do not alter an existing
production cluster. Create a dedicated least-privileged application
role and migration role rather than giving the application administrative access.
Check `psql --version` after installation. Run `history migrate` with the migration
owner's URL, then use an application role for ordinary history commands. The app
role needs CONNECT on the selected database, USAGE on its public schema and
SELECT and INSERT on sites, devices, collection_jobs, collections,
observations, snapshots, findings and incidents. Grant DELETE only on
collection_jobs. Restrict UPDATE to the following columns.

| Table | Columns |
| --- | --- |
| sites | name |
| devices | vendor, topology_name |
| snapshots | baseline |
| collection_jobs | status, started_at, finished_at, cancel_requested, report, discovery |

For existing launcher profiles, back up the stopped profile and run
`update` to replace the old table grants. Manually managed deployments
must review existing grants and inherited role memberships separately.

Apply all four migrations before granting table privileges. The application
role needs no access to schema_migrations and no superuser, role creation,
database creation or schema modification privileges. Set role passwords through
an interactive administrator client, not committed SQL or command arguments.

## Docker Compose

Requires Docker Engine with the Compose plugin on Linux, or Docker Desktop using
Linux containers and a supported virtualization backend on Windows. Installation
and host virtualization changes are outside this scaffold. Check:

```text
docker --version
docker compose version
```

1. Copy `.env.example` to `.env` (`Copy-Item` on PowerShell, `cp` on Linux).
2. Create `secrets/postgres_password.txt` locally using an editor or a password
   manager. Store a unique development-only password as UTF-8 without a BOM.
   Do not put the secret on a command line or in `.env`. Limit access to your
   account with Windows file ACLs, or directory mode `700` and file mode `600`
   on Linux. Compose secrets are mounted files, not an encrypted vault.
3. Validate and optionally start the dedicated database:

```text
docker compose config --quiet
docker compose up -d --wait postgres
docker compose ps
docker compose exec postgres pg_isready -U netdoctor_dev -d netdoctor_dev
```

The image is pinned to `postgres:17.12-bookworm` and its registry manifest digest.
It supports the pre-18 data directory `/var/lib/postgresql/data` used by this
Compose file. The password is supplied through `POSTGRES_PASSWORD_FILE` and a
Compose secret. The host binding is explicitly `127.0.0.1:5432`. No trust-mode
host authentication, application container, host networking or privileged flag
is configured. The initialization account is a database administrator for this
dedicated development cluster; it must not become the future application role.

If port 5432 is occupied, use the native instance or deliberately choose another
loopback port after checking local availability. Do not change host firewalls or
expose this development service to the LAN.

Stop with `docker compose down`. The named volume persists. Removing it destroys
its data; do not use volume-deletion options without separately approving that
loss. Initialization variables only apply to a new volume. Changing the password
file does not rotate the password in an existing database. Use PostgreSQL's
documented rotation procedure for retained data.

Compose runtime validation is pending because Docker is unavailable locally.
Phase 3 passed on a checksum-verified portable native PostgreSQL 17.12 test cluster.
The container manifest digest was resolved, but the image was not pulled or started.
Review updates and image licenses before future use/release.

Sources reviewed: [official image](https://hub.docker.com/_/postgres),
[Compose secrets](https://docs.docker.com/compose/how-tos/use-secrets/),
[PostgreSQL version policy](https://www.postgresql.org/support/versioning/),
[PostgreSQL license](https://www.postgresql.org/about/licence/).
