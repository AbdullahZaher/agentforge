# Local context and dependency planning

Run agentforge context --role A03 to get verified core, profile and role paths. Read the relevant project facts and task separately; no project data is transmitted.

Run agentforge plan --tasks work/tasks.json after installation. The registry is project-owned JSON:

    {"schema":1,"max_parallel":3,"tasks":[{"id":"WP-001","role":"A04","status":"READY","risk":"high","depends_on":[],"write":["src/api"],"acceptance":["API regression passes"]}]}

Supported states: READY, IN_PROGRESS, BLOCKED, DONE. DONE is a human/orchestrator assertion, not proof. Review actual acceptance evidence before setting DONE.

The planner validates task IDs, roles, risk, dependency cycles, missing dependencies, inconsistent active state, duplicate keys, path syntax, auditor write scopes and overlapping active write scopes. It chooses an ID-ordered batch that fits remaining slots and excludes overlapping path prefixes (case-insensitive). Waiting and deferred conflicts are reported separately.

Use explicit literal directory/file scopes, not globs. Protected instruction paths are excluded from this planner; perform reviewed framework changes separately. This is a conservative advisory planner: filesystem aliases, shared resources, API contracts, read/write conflicts and migration dependencies must be represented by explicit task dependencies and external isolation. No scheduling daemon, locks, agent execution, credential access or approval is implied.

The planner is deterministic and local. Run it again after updating accepted task state. Never send the project task registry to the public upstream.
