# Orchestration

A01 constructs a dependency DAG of work packages. Check for cycles, satisfied dependencies, explicit acceptance criteria and write-scope conflicts before scheduling. Activate only needed roles; start with two to four independent workers and measure accepted throughput.

Freeze API/data contracts before parallel implementation. Use isolated Git worktrees and runtime databases/ports, but treat worktrees as coordination, not sandboxing. A single integration owner reconciles changes. Do not parallelize overlapping migrations or shared interface changes without a coordination plan.

Lifecycle: BACKLOG -> READY -> IN_PROGRESS -> VERIFYING -> REVIEW -> ACCEPTED -> DONE. BLOCKED and REQUEST_CHANGES are explicit states. Persist a handoff at checkpoints. Bound repair attempts (e.g. three unsuccessful attempts), then escalate with evidence. Optional improvements enter backlog rather than expanding scope.

A11 reviews the frozen exact revision read-only. It must not approve its own work. If independence is unavailable, report NOT_RUN or BLOCKED; do not simulate certification. For changes, review the delta and dependency impact; expand if trust assumptions changed. Owner authorizes releases.

The current CLI does not schedule or spawn agents. Use your agent platform or human coordination to implement these procedures. See library/templates for work and evidence records.
