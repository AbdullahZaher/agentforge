# Recovering or aborting an interrupted installation

Stop all other writers. Use an exclusive trusted worktree and the same reviewed installer version. The pending marker records exact prior and target canonical locks, not an authenticated authorization token. Inspect the selection and Git diff before proceeding.

    agentforge recover --dry-run
    agentforge recover
    agentforge verify

To abandon an intact pending transition instead:

    agentforge abort --dry-run
    agentforge abort

Abort validates both canonical inventories and actual bytes, restores intact previous files and lock, and removes only exact canonical newly created files and empty newly introduced managed directories. Unexpected local bytes, metadata in directories that must be removed, missing previous files other than the supported historical skill rename, malformed journals and unknown versions are refused. It does not restore arbitrary data. Re-run abort after interruption rather than switching direction without reviewing state. Verify the original installation (or untouched pre-install state) afterward. Never use blanket reset or clean commands; restore from an external reviewed backup when automatic recovery/abort refuses.

New writes stage synced bytes at a random root .agentforge-tmp- path before exclusive hard-link publication; replacements use rename. This keeps interrupted staging out of discovery directories. An orphan may remain at the root; inspect and move only confirmed orphan files to a backup. Older installers may leave a staging file inside a managed directory; move it outside after review before retrying. Supported historical namespace migration writes all new skills, retires only the verified allowlisted old skills and empty old directories, then commits the lock. A transition may contain up to thirty skill retirements across the canonical and two native trees. Other removals are refused.

This is not power-loss durability or a guarantee on unsupported filesystems, non-atomic rename implementations, concurrent hostile writers, mount manipulation or partial/corrupt canonical bytes. Hard-link support within the same filesystem is required; no unsafe fallback. See https://pkg.go.dev/os#Root.Link and https://pkg.go.dev/os#Rename.

The abort operation may remove empty directories belonging only to the target inventory; it cannot distinguish a preexisting empty directory from an installer-created empty directory. If directory presence matters, use a clean reviewed backup and restore manually.
