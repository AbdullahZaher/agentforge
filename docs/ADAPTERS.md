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

The selected project discovery directories are exclusive managed namespaces: .codex/agents, .agents/skills, .claude/agents and .claude/skills as applicable. Extra entries fail verification rather than being removed. For mixed local configurations use manual integration. This does not verify user-level definitions, plugins, alternate discovery paths, global settings or model behavior. Check actual client discovery before relying on A11. Codex requires a trusted project for project-level custom agents; verify trust only for an inspected repository. Nested delegation can require explicit agents.max_depth=2 (or the appropriate supported configuration); do not change global settings automatically. Use a separate read-only sandbox for A11. The historical unprefixed skill names could collide with vendor built-ins. All ten canonical skills now use the same agentforge- prefix in the library and every native adapter. The embedded historical verifier recognizes legacy bytes; a journaled upgrade retires only exact allowlisted historical skills and their empty directories after preflight. If local metadata is present, move it to a reviewed backup first. Verify actual resolution using the vendor runtime; static naming tests are not proof. Do not claim universal compatibility.

## Supported project discovery boundary

Start the vendor client at the actual verified repository root, not a nested or symlinked directory. For selected Codex native output, project .codex/config.toml and .codex/skills are unsupported in the strict adapter layout (even benign configs); use explicit client launch settings or manual integration. Nested .codex and .agents entries are rejected. For selected Claude native output, nested .claude entries are rejected. For generic/Codex entry output, AGENTS.override.md at any depth is rejected. A selected native discovery directory is exclusive; ordinary regular files named exactly .DS_Store and Thumbs.db are the only metadata exceptions. Editor backups, swap files and other extras block until reviewed and moved outside the discovery tree. The scan excludes .git metadata, does not follow ordinary symlinks, and fails closed beyond 250,000 entries or 128 path separators. This conservative policy may reject otherwise benign projects; manual integration is supported. It does not scan global/user settings, plugins, alternate client configuration sources, symlinked subtrees or unselected adapters. Review actual client discovery and enforce external permissions; verify is not runtime certification. The lock selection is not authenticated; review selection changes against the approved project configuration.

Use agentforge-code-review in both Codex and Claude Code. Update historical runtime qualification scripts and prompts for all ten new skill names. See NAMESPACE.md for the naming contract. No aliases using the old unprefixed names are installed.

## Linked worktrees and parallel workers

With the Codex or Claude native adapter, linked worktrees nested anywhere inside the verified project root are outside the supported strict layout. This includes Claude Code's `--worktree` / `-w` and subagent `isolation: worktree` when they create or retain worktrees under `.claude/worktrees/`, and manually created nested Git worktrees. A nested checkout with its own native definitions can make root verification, installation, synchronization, context, planning, recovery and abort fail closed. The scanner intentionally does not exempt directories merely because they contain a Git marker. Unreadable directories and dependency trees containing unsupported discovery inputs can also block strict verification.

Use separate sibling or external worktrees, not descendants of the verified root. Launch each worker at its own actual worktree root, verify that worktree's own installation and approved lock digest, and use external permission controls. Do not enable vendor features that create in-repository worktrees for this strict native layout. An existing nested worktree may be used as its own verified root only if its installation and discovery layout pass; that does not make verification at its enclosing root succeed. Preserve uncommitted work and inspect Git worktree status before moving or removing a nested checkout; do not force-remove it to bypass verification. Do not hide directories, suppress scan errors or weaken discovery checks. See ORCHESTRATION.md for the supported external layout.

### Shared configuration across linked worktrees

External placement avoids the nested-discovery rejection, but does not make a linked worktree an independent client configuration boundary. Claude Code can inherit project-scoped plugins and local permission approvals from the main checkout, read main-checkout skills, agents or commands when the corresponding worktree directory is absent, and use main-checkout project settings, hooks and MCP configuration in desktop worktree sessions. Command-line linked-worktree sessions can also execute hooks from the main checkout's `.claude/settings.local.json` (observed with Claude Code 2.1.337 using a scripted server). Git administrative metadata is also shared. Actual sources depend on client version and launch mode; do not infer equivalent behavior for Codex without inspecting that client. AgentForge verifies the selected files within the supplied root, not the shared checkout or every inherited configuration source. Before launching a linked worker, review both checkouts, effective settings and permissions, hooks, MCP servers, plugins and actual discovered identities. Verify the worker's approved lock digest. If the effective sources cannot be established or trusted, do not run the worker. For independent A11 review, prefer a separate clean clone with independently controlled client configuration and externally enforced read-only access; a separate linked worktree alone is insufficient. See the vendor documentation: https://code.claude.com/docs/en/worktrees and https://code.claude.com/docs/en/settings.
