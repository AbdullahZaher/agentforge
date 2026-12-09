# Architecture

The canonical library is independent of any model vendor. The CLI embeds it at build time and renders a selected subset into a target directory. It does not load or execute target code, fetch remote content or launch agents.

Layers: core minimum controls; technology and project profiles; assurance overlays; project-owned facts; work-package context. Conflicts require explicit resolution, never silent weakening of controls.

Managed output is recorded in agentforge.lock.json with SHA-256 per path. Verification compares the complete selected inventory and hashes to the embedded canonical bundle, then checks installed bytes. This detects drift and forged noncanonical hashes, not provenance or unauthorized selection changes. Unknown bundle versions fail closed. A trusted, reviewed source commit is the trust anchor. Project facts are outside managed ownership. Generated entry points are short maps to the relevant policy and role files. Adapters are translators, not security boundaries.

Installation first computes all desired paths, verifies any prior lock and preflights conflicts. New and replacement files are staged and synced at an exclusive root temporary path; new paths are published by an exclusive hard link, replacements by rename. Lock is written last. Ordinary write failures trigger best-effort rollback of completed writes in reverse order. This is not a crash-safe transaction; directories can remain and rollback itself can fail. Inspect the diff and restore the clean branch before retrying. Do not use concurrently or in a hostile writable directory.

The CLI intentionally does not execute commands from project configuration, modify CI settings, create agents or access production. Future orchestration must use a capability-aware adapter, dependency graph, one accountable writer per scope, external permission enforcement and auditable evidence.

Native role adapters produce namespaced Codex TOML and Claude Markdown files from the canonical roles. They do not set parent permissions or models except Claude model inheritance and the A11 read-only tool list. Vendor runtime compatibility must be separately qualified.

Context and planning commands read the verified installed bundle, then output role-specific context paths or an advisory ready-task batch. Planning does not execute tasks. dev.2 and dev.3 share a frozen historical snapshot and native-role renderer. The 1.0.0 source candidate verifies dev.2/dev.3/dev.4 against historical content, not the current library. Future changes must preserve this verifier and the supported historical profile semantics or add a new version-specific verifier.

Before mutation the CLI records old and new locks in an exclusive pending marker. Explicit roll-forward recovery verifies both against embedded canonical bundles, accepts only intact old/new bytes or absent newly added paths, and clears the marker after verification. See RECOVERY.md for limits.

The 1.0.0 source candidate adds a frozen dev.4 historical template to the existing dev.2/dev.3 snapshot and renderer. Selected discovery roots are closed inventories checked before mutation and at verification. Additional entries block instead of being removed or adopted.

For selected native adapters, discovery verification walks real project directories (excluding Git metadata, without following ordinary symlinks) and rejects unsupported alternate discovery inputs. Bounded scan exhaustion fails closed. It does not parse vendor configs or assert actual runtime resolution. See ADAPTERS.md.

A single namespace policy drives canonical skill identity, native skill copies and native role naming. The historical skill namespace migration is a journaled transition: create namespaced skills, retire only allowlisted verified old bytes and empty directories, commit lock last. Explicit abort can restore intact previous state; no arbitrary removal or power-loss durability claimed.
