# Namespace contract

The public identity is AgentForge: repository and CLI agentforge, project state .agentforge/, lock agentforge.lock.json, and native agent/skill identifiers beginning with agentforge-. Internal role IDs A01–A11 and profile selections stay unchanged; they are not vendor skill names.

## Stable skill identifiers

| Historical identifier | Canonical and native identifier |
| --- | --- |
| bug-fixing | agentforge-bug-fixing |
| ci-remediation | agentforge-ci-remediation |
| code-review | agentforge-code-review |
| database-migration | agentforge-database-migration |
| handoff | agentforge-handoff |
| performance-analysis | agentforge-performance-analysis |
| release-certification | agentforge-release-certification |
| repository-analysis | agentforge-repository-analysis |
| security-audit | agentforge-security-audit |
| test-generation | agentforge-test-generation |

Each directory name must equal the SKILL.md frontmatter name, using lowercase ASCII letters, digits and single hyphen separators, at most 64 characters. All new skills must use this namespace. The canonical file is copied byte-for-byte to the selected vendor discovery root. No unprefixed compatibility alias is generated. Native role identifiers use the same prefix, with A01–A11 retained as internal role IDs.

## Installation and migration

The canonical skill directory is library/skills/agentforge-<skill>/SKILL.md; installed copies use .agentforge/managed/skills, .agents/skills (Codex), and .claude/skills (Claude Code). Generic and manual install only the canonical skill library.

The historical dev.2/dev.3/dev.4 renderer remains frozen. Migration only permits exact allowlisted old paths whose bytes match their canonical historical content and whose namespaced successor differs only in the declared name. Every retired directory must contain no other entries; move reviewed local metadata to an external backup first. The installer refuses unrelated managed removals and unmanaged destination conflicts. It journals the transition, writes new bytes, retires old files and empty directories, then commits the lock. Preview update --dry-run before applying; recover or abort intact interrupted states with the same installer. See INSTALLATION.md and RECOVERY.md.

Previous unmerged 1.0.0 development builds are not a supported historical release identity. For disposable installations created with those builds, retain the original binary, verify and finish any pending operation, then use the explicit backup/move/reinstall procedure. Do not edit lock versions or hashes to force compatibility.

Project-owned prompts, workflow references and local configuration are not rewritten automatically. Review them and replace old skill references explicitly. Use agentforge-code-review for both clients.

## Boundaries

Namespacing reduces accidental collisions; it does not reserve names globally or prove actual runtime discovery. The installer checks the selected supported project-local layout, not global settings, plugins or unselected adapters. Use verified root launch, approved lock digest and external permissions. Runtime qualification is required; no universal collision-freedom claim.
