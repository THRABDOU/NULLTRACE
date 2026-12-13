# Contributor instructions

- Read `NETDOCTOR_BUILD_PLAN.md` in full and the latest `docs/PROGRESS.md` before implementing changes. The build plan is the master contract.
- Implement only the owner-authorized phase. Propose a short checklist; stop at its boundary and report evidence before starting another phase.
- Keep a modular Go monolith. CLI/API share application services; the domain must not depend on transports, HTTP or storage. Add packages only when needed.
- Prefer the standard library. Check official documentation, compatibility and licenses; pin dependencies when introduced.
- Never alter host/device network configuration. Live operations require explicit target authorization, read-only allowlists, scope enforcement, verified host keys, deadlines and resource bounds.
- Never commit credentials, customer data or real device output. Use labeled synthetic/sanitized fixtures. Report unknown/partial evidence honestly.
- Keep Windows builds and offline tests working. Use portable paths and LF; isolate Linux-only code. Never require a shell or elevated privileges in the core.
- Run formatting, vet, unit tests and builds; run race/fuzz checks where supported. Record actual results and blocked checks, not assumed passes.
- Update `docs/PROGRESS.md` with files, exact commands, results, limitations and next task. Record architectural choices in `docs/DECISIONS.md`.
- Preserve existing work. Keep hosting private initially; owner chooses the license and approves public release.
