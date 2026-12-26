# Performance and scale

Milestone 5 measured offline audits, parsing, worker scheduling, process
memory, PostgreSQL history and browser interactions. These synthetic
measurements describe one development machine. Supported device limits
and live collection timings remain unverified.

## Reproduce

Run from the repository root with the project Go toolchain.

```sh
go test ./internal/app ./internal/jobs -run='^$' -bench='Benchmark(OfflineAudit|SyntheticBatch|CancelBatch)$' -benchmem -benchtime=500ms -count=3
```

Record the Go version, CPU, operating system, effective processor count
and any competing workload. Compare medians under similar conditions.
Run race checks separately because instrumentation changes the timing.

## Offline audits

Local measurements on 2026-12-26 used Go 1.27.5 on Linux amd64, an Intel
Core i5-6300U and four logical processors. Each device has one trunk and
one reciprocal peer. Each pair produces two passing rule results. The
benchmark checks these outcomes. It measures graph construction, rule
evaluation and report assembly after parsing. All rows show medians of
three benchmark runs.

| Devices | Original time | Indexed time | Original bytes/op | Indexed bytes/op |
| ---: | ---: | ---: | ---: | ---: |
| 16 | 0.077 ms | 0.066 ms | 40,512 | 42,136 |
| 64 | 0.440 ms | 0.284 ms | 172,936 | 178,912 |
| 256 | 4.439 ms | 1.155 ms | 702,536 | 726,432 |
| 1,024 | 64.726 ms | 7.442 ms | 3,148,104 | 3,254,740 |

The original CPU profile showed repeated inventory scans in trunk and
neighbor evidence checks. Both rules now share a device lookup table
for each evaluation. At 1,024 devices the run was about 8.7 times faster
and allocated about 3.4% more bytes per operation. Bytes allocated over
one audit differ from peak process memory. Dense graphs, high port
counts, incomplete evidence and live devices require separate measurements.

## Worker scheduling

The pool allowed 20 starts per second, eight queued tasks and a one-second
task deadline. Each of eight synthetic tasks waited 150 ms without network
traffic. Median batch time was 1.255 seconds with one worker and 0.551
seconds with four. All tasks completed.

For cancellation, 256 tasks shared a context. The last worker to start
triggered cancellation after every worker was active. The median of the
reported mean cancellation times was 22 µs with one worker and 31 µs
with four. Use the custom `cancel-ns/op` metric for this interval.
The standard elapsed time also includes rate-limited task admission.
Real device operations may respond differently to cancellation.

## Parser and ring workloads

```sh
go test ./internal/app -run='^$' -bench='Benchmark(ParseSwitch|RingAudit)$' -benchmem -benchtime=500ms -count=3
```

The IOS-style parser processed a median **43,105 synthetic switch records
per second** (22.59 MB/s). Each record contains one trunk command and
one CDP neighbor command. Fixture reads happen before timing starts.

A ring of 1,024 switches has 1,024 links and 2,048 rule results.
With complete evidence the median audit took 13.94 ms and all checks
passed. Removing the trunk evidence from every eighth switch took
14.18 ms to audit. The test required 512 unknown and 1,536 passing
results, with the overall assessment remaining unknown.

## Peak process memory on Linux

Run each size in a fresh process. The high-water mark includes the Go
runtime, test harness, parsed inputs and one paired audit. It excludes
the compiler, browser and database. Values below are medians of three
processes per size.

```sh
mkdir -p .cache
go test -c -o .cache/m5-peak ./internal/app
for n in 16 64 256 1024; do
  for run in 1 2 3; do
    NULLTRACE_PEAK_DEVICES=$n .cache/m5-peak -test.run='^TestAuditPeakRSS$' -test.v
  done
done
```

| Devices | Peak resident memory (KiB) |
| ---: | ---: |
| 16 | 13,024 |
| 64 | 15,200 |
| 256 | 15,316 |
| 1,024 | 18,712 |

## PostgreSQL history

On Linux, run as a regular user with Bash, Python 3, OpenSSL, Go and
matching PostgreSQL server tools on PATH. Alternatively set
`NULLTRACE_PG_BIN` to the directory containing the PostgreSQL tools.
Start with a clean environment without `PG*` connection overrides.

```sh
for run in 1 2 3; do bash scripts/history-scale.sh || break; done
```

Each invocation initializes an isolated loopback cluster, migrates a
dedicated test database, stores the two-switch VLAN mismatch repeatedly,
verifies counts and report readback, checks site cleanup, then stops and
removes that cluster. With an existing disposable test database use
[the integration setup](HISTORY.md#integration-tests) and run
`NULLTRACE_SCALE_TEST=1 go test -count=1 -v ./internal/storage -run '^TestHistoryScale$'`.
Use a fresh database for comparable size measurements.

| Jobs | Snapshots | Growth (bytes) | Cumulative save time | Jobs page | Snapshots page | Report |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 10 | 20 | 327,680 | 0.063 s | 0.479 ms | 0.746 ms | 0.544 ms |
| 100 | 200 | 1,327,104 | 0.612 s | 0.485 ms | 0.940 ms | 0.529 ms |
| 1,000 | 2,000 | 10,887,168 | 6.193 s | 1.228 ms | 2.858 ms | 0.681 ms |

PostgreSQL 19.0 ran locally with one sequential writer. Growth measures
public tables, indexes and TOAST storage above the post-import baseline.
It excludes WAL, logs and backups. Each read used one warm-up followed by
11 timed reads. Pages contain the first ten records. The report query
reads the most recently saved job. Each table entry is the median across
three fresh clusters. Production history varies with report contents.

## Desktop dashboard

Build the web bundle and provide Chromium through the Playwright cache
or `CHROME_PATH`. No controller or database connection is required.

```sh
npm --prefix web run build
npm --prefix web run test:scale
```

Headless Chromium 160.0.8195.19 ran at 1,366 × 658 CSS pixels. The script
uses paginated synthetic inventory responses and generated GNS3 chains.
It checks the rendered item counts, selected device and inspector state.
The clock runs from the browser input or change event until the expected
DOM state and a subsequent animation frame. This approximates visible
feedback and excludes browser startup, file selection and network time.
Values are medians of three runs, each reporting five interactions.

| Inventory size | Filter to one device | Restore all rows |
| ---: | ---: | ---: |
| 16 | 22.7 ms | 21.3 ms |
| 256 | 18.7 ms | 21.5 ms |
| 1,024 | 17.0 ms | 78.2 ms |

| GNS3 nodes | Cables | Import project | Select last node |
| ---: | ---: | ---: | ---: |
| 16 | 15 | 23.6 ms | 17.8 ms |
| 64 | 63 | 49.5 ms | 21.6 ms |
| 256 | 255 | 87.5 ms | 27.5 ms |

Frame timing and competing work affect short interactions. Rerun on the
target machine before making capacity decisions. The existing narrow
window checks exercise responsive layout. The local API still listens
only on the same machine.
