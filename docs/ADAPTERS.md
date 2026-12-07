# Native agent adapters

AgentForge renders the canonical roles into:

- Codex: .codex/agents/agentforge-a01-orchestrator.toml through agentforge-a11-auditor.toml; AGENTS.md; .agents/skills.
- Claude Code: .claude/agents/agentforge-a01-orchestrator.md through agentforge-a11-auditor.md; CLAUDE.md; .claude/skills.
- Generic: AGENTS.md and the managed library.
- Manual: managed library only; link it from project-owned instructions yourself.

Role names are namespaced to reduce collisions. Existing unmanaged paths always block writes. No automatic modifications to vendor global settings, model selection, MCP connections or credentials.

Codex definitions use name, description and developer_instructions. Codex custom agents inherit parent permission configuration; setting a sandbox mode in a role file is not a reliable restriction. Use separately sandboxed reviewer sessions for independent A11 assurance.

Claude definitions use name, description and model inheritance. A11 additionally limits its tool list to Read, Grep, Glob and must disclose checks it cannot run. External isolation and reviewer independence remain mandatory for both vendors.

Current validation: generated file tests are in CI; actual vendor runtime discovery/invocation must be tested separately before claiming compatibility.

References:
- https://developers.openai.com/codex/subagents
- https://code.claude.com/docs/en/sub-agents
