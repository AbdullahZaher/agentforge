# AgentForge

**A portable engineering harness for agent-assisted software development.**

AgentForge provides reusable engineering instructions, eleven specialist roles, on-demand skills, composable technology profiles, work-package templates and a local installer. It is a reference toolkit, not an AI model or autonomous agent runtime.

## Quick start (release candidate from reviewed source)

Requires Git and Go 1.26.11+ (use a supported, patched Go release). Review the source and choose an approved full commit before installing. No API keys, remote shell scripts, telemetry or external runtime dependencies are required by the CLI.

    git clone https://github.com/AbdullahZaher/agentforge.git
    cd agentforge
    git checkout --detach <reviewed-full-commit-sha>
    go test ./...
    go build -o bin/agentforge ./cmd/agentforge

From the target repository, run the built binary (use its absolute path if not on PATH):

    agentforge detect
    agentforge profiles
    agentforge init --profiles go,postgresql,api,high --adapters generic,codex,claude --dry-run
    agentforge init --profiles go,postgresql,api,high --adapters generic,codex,claude
    agentforge verify
    agentforge status

Use a clean dedicated Git branch and review git diff before committing. Existing instructions are never silently overwritten: a conflicting unmanaged file blocks the whole preflight. In that case, manually retain the existing entry point and install with an adapter selection that does not collide, or use the manual adapter and integrate the canonical guidance by hand.

## Start an agent

Ask your agent to read AGENTS.md (or the generated vendor entry point), the installed core, the assigned role, applicable profiles and the local project facts. Give it a bounded work package. See [agent prompts](docs/PROMPTS.md).

## Layout

- [Core engineering policies](library/core/)
- [Agent roles A01–A11](library/roles/)
- [Reusable skills](library/skills/)
- [Composable profiles](library/profiles/)
- [Work templates](library/templates/)
- [Architecture and design](docs/ARCHITECTURE.md)
- [Installation and upgrades](docs/INSTALLATION.md)
- [Security model](docs/SECURITY_MODEL.md)
- [Orchestration guide](docs/ORCHESTRATION.md)
- [Quality and release gates](docs/QUALITY.md)
- [Adoption examples](docs/EXAMPLES.md)
- [Reference sources](docs/REFERENCES.md)
- [Roadmap and limits](docs/ROADMAP.md)

## Status

1.0.0 release candidate: local installation, deterministic embedded bundles, dry-run, digest lock, drift detection, conservative sync/update, stack hints, generic instructions and Codex/Claude instruction, skill and native role adapters. Roles and task scheduling are guidance, not an executing orchestrator. Upgrade from dev.2/dev.3/dev.4 is verified against an embedded historical snapshot; other versions fail closed. CI cross-builds six target binaries and compares repeat builds before uploading candidate artifacts. The context and plan commands provide verified context paths and advisory dependency-aware task batches. This source candidate is not an authorized stable release until the release gates pass; no hosted agent execution or production readiness is claimed.

Review the installed files and enforce permissions in the actual runtime. A Markdown policy is not a security boundary. No project-specific information belongs in this public reference.

See SECURITY.md and CONTRIBUTING.md.

See [task planning](docs/PLANNING.md). The CLI never launches agents or enforces task write permissions.

Interrupted installation: see [recovery](docs/RECOVERY.md). The CLI supports explicit verified roll-forward for intact old/new file states; corrupt files require manual restoration.

## Supply chain and license

CI includes a known-vulnerability scan and a standard-library-only module check. After an approved merge, the main-only attestation job is designed to establish provenance for the verified build artifacts; see [release procedures](docs/RELEASING.md). No stable distribution is published yet. Apache-2.0 is maintainer-approved; see [licensing decision](docs/LICENSING.md).

Selected native adapter discovery directories and the managed library are exclusive inventories. Unexpected files or directories block verification, installation and recovery; no local files are removed. Use the manual adapter for existing mixed configurations. Verification does not inspect user-global, plugin, other project or vendor-specific override sources. See [adapter limitations](docs/ADAPTERS.md).

Strict native layout: review [discovery restrictions](docs/ADAPTERS.md) and [mixed-install migration](docs/INSTALLATION.md). Start clients at the verified repository root; no runtime resolution or authorization of lock selection is guaranteed by verify.

All ten skills use the agentforge- namespace in the canonical library, Codex and Claude Code. For example, invoke agentforge-code-review in either client. Recovery supports an explicit abort of intact pending states. See [recovery](docs/RECOVERY.md) for filesystem requirements and limitations.

See the [namespace contract](docs/NAMESPACE.md) for the stable skill IDs, historical migration and collision limitations.
