# Roadmap

Current source candidate: 1.0.0, unreleased. Apache-2.0 is approved. The initial scope is the offline installer and engineering reference, not an autonomous runtime.

Implemented: embedded instructions, native adapter generation, canonical lock and scoped discovery checks, historical dev.2/dev.3/dev.4 upgrades, explicit intact-state recovery, context and advisory task planning, six-target builds, vulnerability scans and main-only provenance. No stable publication yet.

Remaining release gates: exact-candidate CI and substantive independent review, real-model vendor tests, independently verified artifacts and provenance, patched toolchain, owner publication authorization. See RELEASING.md.

Post-release only: optional broader adapter configuration support, additional adapters, capability-aware execution, evidence validators and benchmark-based routing. No unsupported future capability is claimed.

The initial candidate includes a unified skill namespace, a narrowly allowlisted historical namespace migration and explicit intact-state abort. Both require fresh independent qualification.
