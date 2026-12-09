# Release readiness

Production means a reliable public installer and engineering reference within its explicitly documented scope, not an autonomous runtime or a certified security product.

| Gate | Required evidence |
| --- | --- |
| Build | Linux, macOS, Windows CI for exact candidate; supported Go toolchain |
| Correctness | Install, dry-run, idempotence, conflict, local file preservation, malformed/forged lock, path traversal, symlink, interrupted install and upgrade tests |
| Security | Independent review of filesystem boundary, lock provenance and supply-chain controls |
| Compatibility | Native tool smoke tests for claimed adapters; disclose unsupported features |
| Distribution | Maintainer-approved license, version, source provenance, checksums, installation and rollback procedure |
| Privacy | No private project data, secrets or telemetry |
| Release | Independent review and maintainer authorization; never self-certify |

Status must be tied to the exact candidate, with links to actual checks. A green CI is necessary but not sufficient. No production release has been authorized at this point.

Candidate distribution gate: Linux/Windows/macOS native test jobs plus six target cross-builds; compare two builds on the same runner, smoke-test the Linux binary and produce SHA256SUMS.txt. Do not equate this with signed releases, independent reproducibility, or native execution on all six architectures. CI must complete on the exact candidate. Current artifact upload is non-release and read-only with respect to repository contents.

Recovery gate: exercise interrupted process exit and intact-file roll-forward, reject modified or corrupt state, and document manual restoration from an exclusive clean branch. Do not claim power-loss durability or arbitrary partial-byte recovery. Static adapter syntax checks supplement, not replace, vendor runtime smoke tests. See RELEASING.md for operator checklist.

Supply chain: govulncheck at a pinned version must complete successfully, with database timestamp and toolchain recorded in CI logs. Main-only artifact provenance must be generated and verified against the exact approved source revision and signer workflow. Apache-2.0 was approved by the maintainer on 2026-12-07 and is recorded in issue #2.

Scoped verification: approve the selected adapter lock diff; test alternate project discovery inputs and metadata exceptions; real vendor resolution and external permissions require separate checks. A review approval with no substantive evidence does not complete the independent security gate.

Before publication, verify the latest supported Go security patch line, with Go 1.26.12 as the minimum for this release and the exact CI qualification toolchain pinned and verified on all build jobs, structured vulnerability scan database timestamp, and independently approved lock selection. The maintainer must enable private vulnerability reporting and Dependabot security updates and verify main protections (GitHub Actions binding for every required check, last-push approval and CODEOWNERS review where configured). Configuration files alone do not enable repository settings.

Namespace gate: verify all canonical and selected vendor skills use identical agentforge- IDs, exact directory/frontmatter agreement and no unprefixed aliases. Validate historical migrations, recovery and abort over the full retired inventory; verify actual client discovery and the vendor built-in skill remains available where applicable.

Strict native worktree compatibility is limited to externally located worker checkouts. Record the in-repository worktree rejection and supported external-worktree control, confirm no mutation on rejection, and require reviewer acceptance of this documented compatibility limitation before merge. See ADAPTERS.md and ORCHESTRATION.md.

Record the linked-worktree configuration inheritance limitation separately from the nested-worktree rejection. Review effective main-checkout and worker configuration sources and use independently controlled read-only review environments. Require explicit reviewer acceptance of the documented boundary and evidence from the applicable tested client versions; external placement alone is not an isolation test.
