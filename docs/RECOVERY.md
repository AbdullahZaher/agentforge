# Recovering an interrupted installation

Use a clean, exclusive worktree. Stop all other writers before recovery. A pending marker (.agentforge-pending.json) records the exact old and target lock bytes before file mutation. It contains only canonical lock metadata, not project code or secrets. Normal project commands fail closed while it exists.

Run:

    agentforge recover --dry-run
    agentforge recover
    agentforge verify
    git status --short
    git diff

Use the same reviewed installer that began the operation. Review the recorded target selection and proposed changes first. The CLI validates both canonical inventories, refuses removals or unexpected bytes, and only completes the recorded transition. It does not delete project files. If an existing file contains partial bytes or the marker is malformed, stop and recover manually from the clean starting branch. Review untracked paths individually; never run blanket git clean or reset commands. Remove the marker manually only after restoring a known verified state (or a confirmed untouched pre-install state).

File writes are synced; recovery supports interrupted sequences with intact old/new bytes. This is not a guarantee of durability after power loss, filesystem corruption, concurrent hostile writes or non-atomic rename behavior. Empty directories and temporary files may remain. No automatic arbitrary-data recovery or journal authentication is provided. The project and CLI must be trusted; the pending marker is not an authorization token.

See Go os.Rename documentation for platform-dependent atomicity: https://pkg.go.dev/os#Rename

An interrupted write can leave an installer .agentforge-tmp- file. Strict inventory checks reject it inside managed/discovery roots. Do not blindly remove it: stop writers, review its path and contents against the pending operation, move only the confirmed orphan to an external backup, then retry recover --dry-run. Unknown/partial canonical bytes still require manual restoration. No automatic abort or cleanup is claimed.
