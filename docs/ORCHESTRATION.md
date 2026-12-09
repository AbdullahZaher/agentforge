# Orchestration

A01 constructs a dependency DAG of work packages. Check for cycles, satisfied dependencies, explicit acceptance criteria and write-scope conflicts before scheduling. Activate only needed roles; start with two to four independent workers and measure accepted throughput.

Freeze API/data contracts before parallel implementation. Use isolated Git worktrees outside the verified repository root and separate runtime databases/ports, but treat worktrees as coordination, not sandboxing. This is the supported interpretation of the canonical orchestration guidance for strict native adapters. A single integration owner reconciles changes. Do not parallelize overlapping migrations or shared interface changes without a coordination plan.

Lifecycle: BACKLOG -> READY -> IN_PROGRESS -> VERIFYING -> REVIEW -> ACCEPTED -> DONE. BLOCKED and REQUEST_CHANGES are explicit states. Persist a handoff at checkpoints. Bound repair attempts (e.g. three unsuccessful attempts), then escalate with evidence. Optional improvements enter backlog rather than expanding scope.

A11 reviews the frozen exact revision read-only. It must not approve its own work. If independence is unavailable, report NOT_RUN or BLOCKED; do not simulate certification. For changes, review the delta and dependency impact; expand if trust assumptions changed. Owner authorizes releases.

The current CLI does not schedule or spawn agents. Use your agent platform or human coordination to implement these procedures. See library/templates for work and evidence records.

## Supported worktree layout

Create worktrees as siblings or in a separate directory outside the verified project root. For example, from the actual repository root, with a clean and reviewed starting revision and an unused branch/path:

    git worktree add -b af/wp-001 ../project-af-wp-001 HEAD
    agentforge verify --root ../project-af-wp-001

If the target revision does not yet contain an AgentForge installation, initialize it with the approved profiles/adapters before verification; do not overwrite existing project instructions. Verify the approved lock digest where required and launch the worker in that worktree. Keep the integration checkout and worker worktrees separate. Do not use Claude Code's in-repository worktree creation or subagent worktree isolation when it creates descendants of a strict native installation. See ADAPTERS.md. Never force-remove a checkout with outstanding changes; preserve and review its work before cleanup.

External linked worktrees coordinate edits, but Git and some vendor client configuration remain shared with the main checkout. Review effective configuration in both locations before launching a worker; do not rely on root verification alone to authorize inherited instructions, hooks, plugins, MCP servers or permissions. Independent A11 should use a separately controlled clean clone and read-only enforcement, not merely a separate linked worktree. See ADAPTERS.md.
