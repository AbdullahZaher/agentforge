# Roadmap

Current development preview: portable content, local CLI, deterministic rendering, lock verification and three entry-point adapters.

Next: independent security review, trusted cross-version upgrade migrations and crash-recovery strategy, vendor runtime smoke tests and additional native adapters, machine-readable work-package validation and DAG planning, more technology profiles, signed releases and verified reproducible builds.

Later: capability-aware execution adapters, reusable CI workflows, evidence validators, external policy integration and benchmark-based performance routing. None of these later items is advertised as implemented.

Implemented in dev.3: strict JSON, advisory dependency-aware task planning and context path output, and a compatible dev.2 lock migration. Full historical bundle migrations and execution orchestration remain future work.

Implemented in dev.4: frozen historical verifier for dev.2/dev.3 upgrades, a managed task registry example, and six-platform candidate cross-builds with repeat-build checksums. Crash-safe recovery, independent review and real vendor smoke tests remain open.

Release hardening: explicit pending marker and recover command for intact interrupted operations. Power-loss durability and arbitrary partial-byte recovery are not claimed. No new execution features in the initial installer release scope.

Initial release scope frozen to the local engineering reference and installer. Broader execution orchestration, additional adapters and infrastructure integrations are post-release work, subject to explicit approval. Release operator checklist is in RELEASING.md.

Supply-chain hardening: version-pinned Go vulnerability scanning, no-third-party-runtime-modules check, and main-only artifact attestation after successful qualification. Proposed Apache-2.0 license awaits maintainer approval; no stable release yet.
