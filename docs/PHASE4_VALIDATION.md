# Phase 4 controlled validation

Implementation covers the Phase 4 milestone. The authorized native Linux LAN
acceptance check remains pending; no live LAN scope or device access was supplied.
All executed network checks used owned loopback test servers or the disposable
loopback PostgreSQL cluster. Documentation addresses were used only in fixtures,
scope previews, and test doubles; they were not contacted.

## Executed checks

With the existing verified Go 1.27.5 toolchain and workspace-local caches:

```text
go fmt ./...
go vet ./...
go test -count=1 ./...
go test -count=1 -v ./internal/storage
go test ./internal/discovery -run=^$ -fuzz=FuzzPreview -fuzztime=10s -parallel=2
go build -trimpath -o bin/netdoctor.exe ./cmd/netdoctor
```

All twelve native Windows packages passed. The discovery fuzzer passed 154,823
executions with two workers (11.039 seconds package elapsed). It checks malformed
and adversarial scope previews, bound preservation and non-expansion, without any
active probes. Worker tests measured an actual peak within the configured cap and
minimum elapsed start spacing for eight synthetic tasks, and exercised cancellation,
deadlines, duplicate-target rejection and busy-pool rejection. These are regression
checks, not a device throughput benchmark or hardware performance claim.

Application tests use explicit fixture collectors to verify confirmed/one-sided/
unknown topology, preservation of partial results, canceled missing evidence,
unverified profile rejection and tampered-plan rejection before collector calls.
Existing graph tests retain coverage of conflicting and unknown observations.
The controlled transport suite continues to cover SSH allowlists, host keys,
authentication failure, output bounds, timeouts and cancellation.

Database suites passed on the existing test database upgraded from Phase 3 and on
a freshly created `netdoctor_phase4_test` database, both in the dedicated portable
PostgreSQL 17.12 cluster bound to `127.0.0.1:55439`. Both migrations ran successfully;
repeated migrate-up was idempotent. The new suite tests queued/running/canceled
transitions, site isolation, active-site exclusion, cancellation polling, active
job deletion rejection, atomic rollback of terminal status and child records,
retry after rollback, typed discovery persistence and interrupted-job recovery.
Recovery is tested by releasing an owning session without finalization to simulate
process loss; no real device is involved. Phase 3's actual server restart/persistence
test remains recorded in the previous progress entry.

The CLI smoke run used a new synthetic loopback site, previewed the already-owned
PostgreSQL listener as a TCP test endpoint, explicitly approved that exact plan,
ran one TCP connection attempt, checked persisted job state, wrote a new unverified
candidate inventory, rejected collection of that unverified candidate (expected
exit 2), then deleted its terminal discovery job. No vendor was inferred from the
database listener. The following command forms were exercised:

```text
netdoctor history migrate
netdoctor site create --out <new-file> --name <synthetic-name> --scope 127.0.0.1
netdoctor history import --file <new-file>
netdoctor discover preview --file <new-file> --scope 127.0.0.1 --port 55439
netdoctor discover run --file <new-file> --scope 127.0.0.1 --port 55439 --site <UUID> --approval <preview-hash> --authorized --inventory-out <new-candidate-file>
netdoctor jobs show --site <UUID> --id <job-UUID>
netdoctor collect-site preview --file <candidate-file> --devices <candidate-id>
netdoctor history delete --site <UUID> --id <job-UUID> --confirm
```

Linux amd64 application and all twelve package test executables, including the
Linux-only interface-suggestion tests, cross-compiled with GOOS=linux,
GOARCH=amd64 and CGO_ENABLED=0 using:

```text
go build -trimpath -o bin/netdoctor-linux-amd64 ./cmd/netdoctor
go list ./...
go test -c -o bin/<package>-linux.test <each-package>
```

No Linux test executable was run locally. `wsl --status` returned exit 50 and
`wsl --list --quiet` returned usage/exit 1. No distribution or host configuration
was installed or changed. `go test -race ./...` returned exit 1 because CGO is
required; gcc/clang were not found. Race and native Linux checks remain CI tasks.
The repository still has no remote, so hosted CI has not executed. CI includes the
new discovery fuzzer and Linux-specific unit tests through its existing matrix.

## Corrections during validation

The first end-to-end discovery smoke exposed cancellation of the database watcher
query at the same moment work completed. pgx discarded that connection, causing
safe finalization failure. The watcher now joins a separately bounded query on
normal shutdown; a regression test exercises that boundary. The subsequent
database and CLI runs passed. Finalization also uses the locked connection itself,
so it cannot outlive loss of that session lock or require an extra pooled connection.

PostgreSQL logs showed older test cleanup silently failing when deleting a site
with retained collection/device references. Cleanup now deletes that test site's
jobs first, then the site, transactionally, and reports failures. No existing
non-test data was deleted. Initial failed experiments remain disposable ignored
test artifacts; current suites clean up their own random test sites correctly.

No new dependencies were added. Tooling, generated credentials, the test cluster,
smoke inventories and reports remain under ignored `.tools` and `.cache`. The
master build plan remains unchanged. See PROGRESS.md for the phase boundary and
shutdown confirmation.
