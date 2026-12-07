# Native agent adapters

AgentForge renders the canonical roles into:

- Codex: .codex/agents/agentforge-a01-orchestrator.toml through agentforge-a11-auditor.toml; AGENTS.md; .agents/skills.
- Claude Code: .claude/agents/agentforge-a01-orchestrator.md through agentforge-a11-auditor.md; CLAUDE.md; .claude/skills.
- Generic: AGENTS.md and the managed library.
- Manual: managed library only; link it from project-owned instructions yourself.

Role names are namespaced to reduce collisions. Existing unmanaged paths always block writes. No automatic modifications to vendor global settings, model selection, MCP connections or credentials.

Codex definitions use name, description and developer_instructions. Codex custom agents inherit parent permission configuration; setting a sandbox mode in a role file is not a reliable restriction. Use separately sandboxed reviewer sessions for independent A11 assurance.

Claude definitions use name, description and model inheritance. A11 additionally limits its tool list to Read, Grep, Glob and must disclose checks it cannot run. External isolation and reviewer independence remain mandatory for both vendors.

CI validates generated files. Client discovery/delegation is distinct from real-model execution; release qualification must record actual supported client versions, permissions and limitations.

References:
- https://developers.openai.com/codex/subagents
- https://code.claude.com/docs/en/sub-agents

## Discovery and prerequisites

The selected project discovery directories are exclusive managed namespaces: .codex/agents, .agents/skills, .claude/agents and .claude/skills as applicable. Extra entries fail verification rather than being removed. For mixed local configurations use manual integration. This does not verify user-level definitions, plugins, alternate discovery paths, global settings or model behavior. Check actual client discovery before relying on A11. Codex requires a trusted project for project-level custom agents; verify trust only for an inspected repository. Nested delegation can require explicit agents.max_depth=2 (or the appropriate supported configuration); do not change global settings automatically. Use a separate read-only sandbox for A11. Claude's code-review skill name may conflict with a built-in; the initial release retains the legacy name for safe upgrades. Confirm which skill resolves, or use manual integration. Do not claim universal compatibility.
