# Agent coordination

A01 assigns bounded work packages with a single owner, read/write scopes, dependencies, acceptance tests and risk tier. Activate only relevant roles. Parallelize disjoint ready tasks, not dependent or overlapping writes. Use isolated worktrees and test environments. Record handoffs and exact candidate identity. Bound retries; escalate blockers. A11 is independent and read-only; owner retains release authority. If the platform cannot delegate, execute sequentially and state the limitation.
