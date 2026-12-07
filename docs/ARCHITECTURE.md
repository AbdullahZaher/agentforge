# Architecture

The canonical library is independent of any model vendor. The CLI embeds it at build time and renders a selected subset into a target directory. It does not load or execute target code, fetch remote content or launch agents.

Layers: core minimum controls; technology and project profiles; assurance overlays; project-owned facts; work-package context. Conflicts require explicit resolution, never silent weakening of controls.

Managed output is recorded in agentforge.lock.json with SHA-256 per path. The lock detects drift against recorded bytes, not authenticity. A trusted, reviewed source commit is the trust anchor. Project facts are outside managed ownership. Generated entry points are short maps to the relevant policy and role files. Adapters are translators, not security boundaries.

Installation first computes all desired paths, verifies any prior lock and preflights conflicts. New files are created exclusively; managed changes use temporary files and rename. Lock is written last. A failed multi-file operation is not a transaction; inspect the diff and restore the clean branch before retrying. Do not use concurrently or in a hostile writable directory.

The CLI intentionally does not execute commands from project configuration, modify CI settings, create agents or access production. Future orchestration must use a capability-aware adapter, dependency graph, one accountable writer per scope, external permission enforcement and auditable evidence.
