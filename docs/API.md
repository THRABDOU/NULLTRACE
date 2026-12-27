# Local REST API

Phase 6 provides a single-operator API. It defaults to `127.0.0.1:8080`. The operator API accepts only canonical numeric loopback listeners with a nonzero port. Optional [Team View](TEAM_VIEW.md) uses a separate HTTPS server with no operator routes. The operator has access to every site in this local database. Site UUIDs scope requests and database queries. They do not establish separate user permissions.

## Start locally

For normal desktop use, follow [automatic sign-in](#desktop-sign-in).
The manual token workflow below is for operator-managed clients.

Configure the local PostgreSQL URL as described in [history setup](HISTORY.md). Run `nulltrace history migrate` with the migration role before serving. Switch to the application role. Provide a fresh 32-byte random secret encoded as 64 hex characters in the process environment variable `NULLTRACE_API_TOKEN`. Keep it out of URLs, command arguments, source control and logs. Use a password manager to generate the value. Paste it into the hidden
prompt and the dashboard in the same desktop session. The executable
name below matches the [README build](../README.md#connect-to-stored-data).

**Linux · Bash**

```bash
(
  read -rsp 'Local API token: ' NULLTRACE_API_TOKEN
  echo
  export NULLTRACE_API_TOKEN
  ./bin/nulltrace-dashboard serve --listen 127.0.0.1:8080
)
```

**Windows · PowerShell**

```powershell
$secret = Read-Host 'Local API token' -AsSecureString
try {
    $env:NULLTRACE_API_TOKEN = [System.Net.NetworkCredential]::new('', $secret).Password
    .\bin\nulltrace-dashboard.exe serve --listen 127.0.0.1:8080
} finally {
    Remove-Item Env:NULLTRACE_API_TOKEN -ErrorAction SilentlyContinue
    $secret.Dispose()
}
```

Omitting `--listen` uses the normal user configuration and defaults. Use Ctrl+C for orderly shutdown. Remove the environment variable after stopping. Rotate the token by restarting with a new value. For a command client in a child process of the same configured shell, use an Authorization header with the Bearer scheme. Manual connections use a bearer token. Sign out or reload to clear a manually entered token.

## Desktop sign-in

The [desktop launcher](LAUNCHER.md) handles local setup and automatic sign-in.
The steps below apply when managing PostgreSQL yourself.

After [database setup](SETUP_DATABASE.md), set `NULLTRACE_DATABASE_URL`
for the application role. Run the embedded build with
`serve --open --listen 127.0.0.1:8080`. The dashboard build also opens
automatically when no API token is configured. A CLI-only build requires
manual authentication and rejects `--open`.

The launcher opens a temporary HTML file through the desktop file handler
(`xdg-open` on Linux). It forwards a single-use code in the URL fragment
to the public dashboard shell at `/launch`. The page removes the fragment
before sending the code as a bearer credential to `POST /api/v1/session`.
The code expires in 60 seconds. Keep the temporary file private. If no
desktop handler is available, open the file indicated by the launcher
before it expires, or use the manual option above.

The exchange returns a separate session credential for the tab. It is kept
in session storage when available, never in a cookie or local storage.
Disconnect calls `POST /api/v1/session/disconnect` to revoke the active
session and return a single-use reconnect credential. That credential
cannot read site data. Connect exchanges it at `POST /api/v1/session`
for a fresh session. Sign out calls `POST /api/v1/session/end` to revoke
the reconnect credential and any pending launch code. The tab clears
its local credentials even if the request fails. If confirmation fails,
restart the server before sharing the computer. Manual API tokens remain
valid on the server until rotated.
These requests require the exact loopback Origin, JSON body `{}` and
the same CSRF header as other writes. An unrelated tab cannot request a
new session without a valid launch code. Server shutdown invalidates all
automatic sessions. The demo does not redeem a code or use saved history.

## Requests

GET `/healthz` checks process liveness without authentication. Every route below starts with `/api/v1` and requires `Authorization: Bearer <token>`. Always use the exact listener address in Host. Browser Origin, if present, must be its exact HTTP origin. The API rejects other origins and cross-site fetches. POST also requires `X-NetDoctor-CSRF: 1` and `Content-Type: application/json`. Use an empty object for cancellation. No cross-origin permissions are granted.

Bodies are UTF-8 JSON objects up to 64 KiB. Unknown fields, duplicate keys, nulls and trailing values are rejected. Lists accept `limit` from 1 to 100 (default 25) and `offset` from 0 to 100000. Advance offset by the page size until fewer items are returned. Query parameters must be unique. Errors use a JSON object such as `{"error":"Bad Request"}`. Responses disable caching.

| Method and path | Purpose |
| --- | --- |
| GET /sites | List site UUIDs, names and authorized scopes |
| POST /sites | Create a unique site with name and scopes. Returns 201 |
| GET /sites/{site}/devices | List inventory devices |
| POST /sites/{site}/devices | Add a unique in-scope device. Returns 201 |
| GET /sites/{site}/jobs | List recent job IDs, source, type, status and creation time |
| POST /sites/{site}/discover/preview | Preview a scope array and one numeric management port (default 22) |
| POST /sites/{site}/collect/preview | Preview an explicit devices array of reviewed inventory keys |
| POST /sites/{site}/discover | Submit the approved discovery plan |
| POST /sites/{site}/collect | Submit the approved collection plan |
| POST /sites/{site}/audit | Reevaluate saved evidence using a source_job UUID |
| GET /jobs/{job}?site={site} | Read job state, request metadata and any discovery results |
| POST /jobs/{job}/cancel?site={site} | Request cancellation of a queued or running job |
| GET /sites/{site}/topology?job={job} | Read the observed graph for a collection or audit |
| GET /sites/{site}/findings?job={job} | List findings from that job with pagination |
| GET /sites/{site}/snapshots | List snapshots with pagination |
| POST /sites/{site}/snapshots/compare | Compare snapshot UUIDs in from and to using the Phase 3 evidence rules |
| GET /jobs/{job}/report?site={site}&format=json | Export a collection or audit. Format may also be html |

Example request bodies use synthetic documentation addresses. Creating an inventory record never initiates network activity.

```json
{"name":"synthetic","scopes":["192.0.2.0/29"]}
```

```json
{"id":"sw-a","vendor":"unverified","address":"192.0.2.1","port":22}
```

Use the existing CLI inventory workflow to review profiles and assign verified topology names. Device creation accepts the same fields as inventory files. A new site never silently overwrites another site. The API does not expose SQL, shell commands, SSH command strings, filesystem paths or credential input.

## Asynchronous jobs

An audit accepts `{"source_job":"<job-UUID>"}` for an existing original history record or collection at that site. It reevaluates link rules from the captured devices, retains matching documented exceptions, and stores a separate report and findings. It creates no new observations or snapshots. A completed audit may contain FAIL findings. Deleting a source job also deletes its derived audits. Active jobs and their sources are protected. Use the incident CLI for IF-001 and IF-002, which require additional operator evidence.

Submissions return 202 with job_id and site_id. Poll job status until completed, partial, failed, canceled or interrupted. A cancellation response indicates that the request was recorded. It does not guarantee that already completed work was stopped. The service admits two background jobs, one per site, independently of HTTP request lifetimes. Ctrl+C cancels background work. PostgreSQL session locks, recovery and task limits are described in [discovery](DISCOVERY.md). An unfinished job after process loss is reconciled by the next job at that site or the CLI recovery command.

## Live authorization

Normal startup permits previews and stored evidence analysis. For a live operation, obtain explicit owner authorization for the site, exact targets, protocol, read-only access and time window. Review the API preview from the imported inventory. Discovery takes `{"scope":["<approved-IP>"],"port":22}`. Collection takes `{"devices":["<verified-key>"]}`.

Restart the server with `--live-site <site-UUID> --approval <preview-hash>` to enable that exact discovery plan. For collection, additionally supply `--user <user> --known-hosts <verified-file>` and enter the SSH password interactively in the server terminal. The run request must repeat the preview fields with `"authorized":true` and the matching `"approval"` value. One successfully admitted live job consumes the approval. Stop the server at the end of the approved window. No automatic reauthorization or time-window inference occurs. The password stays in server memory until shutdown. Use the existing SSH host-key enrollment procedure.

Invalid input returns 400, missing authentication 401, rejected origin or live authorization 403, unavailable scoped evidence 404, job admission or state conflicts 409, oversized bodies 413, unsupported media 415 and HTTP saturation 429. Error responses omit request data and underlying driver errors. The server bounds concurrent handlers at eight and sets read, write and idle timeouts. Keep the service local. Build with the dashboard tag for the [local browser UI](DASHBOARD.md).

## Optional GNS3 reads

Both routes use the existing authenticated local session. See [controller setup](GNS3.md).

| GET route | Result |
| --- | --- |
| `/api/v1/gns3/projects` | Up to 512 project IDs, names and states |
| `/api/v1/gns3/projects/{uuid}` | A JSON object containing filtered `nodes` and `links` arrays |

No query parameters are accepted. The server uses a fixed controller origin,
a six-second deadline and a 4 MiB response limit per upstream request.
A disabled integration returns 503, upstream access denial returns 403,
and an inaccessible or malformed upstream response returns 502. Controller
errors and authentication headers stay out of the response.

## Team View control

Standalone builds use loopback `POST /demo/team` with same-origin and
per-instance checks, including `X-Nulltrace-Demo`. Use action `status` to
read state. Recorded audit snapshots and operator API routes are unavailable.
Setup commands require an inactive session and leave the LAN port closed.
Files live in `nulltrace/team` under the OS user configuration directory.
See [Team View](TEAM_VIEW.md) for certificate requirements.

The authenticated loopback endpoint `GET /api/v1/team` returns configuration
availability and the current session, viewer codes, approval flags, deadlines,
scope, review progress and revision. It never returns an outstanding invitation
link. The operator dashboard uses `POST /api/v1/team` with the same JSON,
authentication and CSRF checks as other operator actions.

| Action | Fields and effect |
| --- | --- |
| `setup` | Lists local private IPv4 addresses and the fixed user configuration directory. |
| `request-certificate` | Assigned private `ip`. Creates or reuses a local key and returns a PEM certificate signing request. |
| `check-certificate` | Assigned private `ip` and numeric `port` (1024–65535). Checks the chain and key, then sets the in-memory address. |
| `start` | Empty session, scope and restricted snapshot. Verifies certificate and opens the configured listener. |
| `heartbeat` | Current session. Keeps the operator lease alive up to the fixed session deadline. |
| `invite` / `cancel-invite` | Current session. Only the invite response includes a one-use link. |
| `approve` / `revoke` | Current session and viewer code. Revoking a waiting request denies it. |
| `publish` | Current session, matching scope and restricted snapshot. Sends the update to all approved streams. |
| `stop` | Current session. Invalidates invitations, ends streams and closes the listener. |

The separate TLS viewer server has two routes. `GET /` returns a static
read-only page. The page removes the URL fragment from browser history
and submits it in the body of a same-origin `POST /join` on explicit request.
The response is a server-sent event stream. A pending event contains only
a pairing code. Snapshot events begin after approval. Reloading requires
a new invitation. Never direct operator credentials to this listener.
