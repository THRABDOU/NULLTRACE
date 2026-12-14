# Contributing to NULLTRACE

Start with a focused change and an offline reproduction. Explain the observed
behavior, expected result and evidence needed to distinguish the two.
Discuss schema, API and diagnostic rule changes before implementation.

## Local checks

Install Go 1.27.5, Node.js 26 LTS and npm 12. Run from the repository root.
Use `npm.cmd` in Windows PowerShell if necessary.

```sh
go mod download
go mod verify
go vet ./...
go test -count=1 ./...
npm --prefix web ci
npm --prefix web run format:check
npm --prefix web run test:ci
npm --prefix web run build
go vet -tags dashboard ./...
go test -tags dashboard -count=1 ./...
go build -trimpath -o bin/nulltrace ./cmd/nulltrace
node scripts/labs.mjs --check
npm --prefix web run test:browser
```

On Windows use `-o bin/nulltrace.exe` for the lab verifier. For browser tests
install Chromium or Chrome and set `CHROME_PATH` to its executable. The test
uses its own loopback preview. Rebuild after source edits. See
[testing](docs/TESTING.md) for race, fuzz and dedicated PostgreSQL checks.

## Review expectations

- Format Go with gofmt and web sources with the locked Prettier. Preserve LF,
  go.sum and package-lock.json. Review dependency sources, licenses and
  compatibility before updating manifests or notice generation.
- Keep CLI and API entry points thin. Share workflows in internal/app.
  Domain types must remain independent of HTTP, storage and transports.
- Include tests for inconclusive evidence and failures. Never interpret
  missing data as a pass. Use synthetic fixtures and document new profiles.
  Run `node scripts/labs.mjs` only when intentionally regenerating the demo
  after rebuilding the CLI. Review the JSON diff.
- Keep animation separate from evidence. Check keyboard access, reduced
  motion, mobile layouts and the print report for relevant changes.
- Do not submit real device captures, credentials, incident exports, internal
  names or customer screenshots. Follow [SECURITY.md](SECURITY.md) for sensitive reports.

Submit the smallest reviewable change with test commands, actual results,
limitations and documentation updates. Contributions should be yours to
submit under Apache-2.0. Identify third-party material and retain its terms.
