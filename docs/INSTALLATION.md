# Installation and updates

Build from a reviewed commit with Go 1.26.12 or newer on a supported, patched release line. Run the CLI from a clean, dedicated branch in the target directory. The optional --root flag selects an existing directory. All commands are local. detect is heuristic and does not assert architecture or risk.

1. Run detect and profiles; select explicit profiles and adapters.
2. Run init with --dry-run; inspect planned paths. Run the same command without dry-run.
3. Fill project-specific docs outside managed output (e.g. docs/agentforge/PROJECT.md). The installer does not guess facts or create that file.
4. Run verify, inspect git diff, review and commit.

Flags: --root, --profiles (comma separated), --adapters (generic,codex,claude,manual), --dry-run. For an existing installation, omitted profile/adapter flags reuse the recorded selections. init, sync and update use the same conservative reconciliation; they never fetch a release. Upgrade from dev.2/dev.3/dev.4 to 1.0.0 verifies the complete prior bundle against a frozen historical snapshot and renderer; preview with update --dry-run, then update. Other cross-version upgrades are intentionally rejected until a trusted migration is available. For an unsupported migration, verify the old bundle using its original CLI, review removal/replacement of exactly its managed paths on a dedicated Git branch, then install the new bundle. Never remove project-owned files. Other than the explicitly supported historical skill namespace migration described below, managed removals are blocked; handle removal through reviewed Git changes and a clean reinstall. Existing unmanaged files are never adopted, even if byte-identical. Modified managed files block all changes. Use status to inspect the recorded lock and verify to compare the complete inventory and digests against the current embedded bundle and installed bytes.

If a write fails midway, the installer attempts to roll back completed writes. Empty directories can remain. A crash, power loss or rollback failure can still leave partial state; stop, inspect the diff and restore from the clean starting branch. Do not delete unrelated untracked files. The installer is not safe against concurrent hostile writers, mount manipulation or untrusted operating systems.

When AGENTS.md or CLAUDE.md already exists and differs, use --adapters manual (no vendor entry points or skill copies), then explicitly add links to the existing project-owned instructions, or choose a nonconflicting adapter. No automatic merge is attempted. Do not delete existing instructions just to make installation pass.

The source version is 1.0.0 for release preparation; no stable tag or published artifact is assumed until release authorization.

Preserve LF bytes in installed managed files when configuring Git line endings. If checkout transforms bytes, verification fails rather than ignoring drift.

The codex and claude adapters also generate eleven namespaced native role definitions. Review them before loading the project into a vendor client. A native role definition does not create an independent reviewer or a sandbox. See docs/ADAPTERS.md.

If interrupted, use recover --dry-run then recover only after stopping all other writers and reviewing the recorded selection. See docs/RECOVERY.md. Corrupt or partial bytes require manual recovery.

Before installing a native adapter, its discovery directories must contain only the exact generated inventory (or be absent). Unexpected entries block even dry-run. Existing mixed configurations should use the manual adapter; do not delete project-owned files. To upgrade, first verify and resolve any unexpected entries manually in an isolated branch. Finish any dev.4 pending recovery with the original reviewed installer before upgrading.

## Migrating an existing mixed dev.4 installation to manual

Use a clean disposable worktree/branch and a backup directory outside the repository, on the same filesystem. Stop clients and other writers. Resolve any pending operation with the original dev.4 CLI first. Run the original reviewed dev.4 binary's verify and status; stop if they fail. Record the old selected profiles, lock bytes and exact lock files map. Review every listed path against the original canonical hashes and check that no listed path or ancestor is a symlink. Back up the whole worktree if needed. Explicitly move each listed file (and only those files), preserving relative paths, into the external backup; move agentforge.lock.json last. Never move or delete an entire .claude, .codex, .agents or .agentforge directory. Leave unrelated project-owned files untouched. Review the diff and stop on unexpected paths; restore from the backup or discard the disposable worktree on failure. Empty old directories may remain; keep the same profile selection. If an unexpected empty directory inside the canonical managed tree blocks preflight, review it individually and remove only if confirmed empty and no longer needed.

Run the new CLI init --profiles <old-profiles> --adapters manual --dry-run, then init with the same selections without dry-run, then verify. Review the diff and add links from project-owned entry instructions to the managed library. If the previous entry instruction was generated, use its reviewed backup as a reference to create a project-owned entry point. Do not restore obsolete native managed files blindly. Retain the backup until independent review. This is an explicit operator migration, not an automatic removal feature; it preserves unrelated local agent/skill files. A synthetic regression exercises this move-and-reinstall sequence. For an empty original profile selection omit --profiles. Do not perform this procedure in the active production worktree.

Strict native discovery may reject benign project configuration. See ADAPTERS.md; use manual integration rather than removing project-owned settings. Exact regular .DS_Store and Thumbs.db are permitted within managed inventories; move other incidental files outside after inspection.

The only supported automatic managed retirements are the ten explicitly allowlisted historical skill renames, in the canonical managed library and selected Codex/Claude skill directories. Original canonical bytes must match, each old directory must contain no unrelated entries (including OS metadata), and each new path must be unoccupied. Preview, then update; use recover or abort for intact interrupted transitions. Other removals remain prohibited. The new installer stages and syncs bytes outside discovery roots and publishes fresh files via exclusive hard links; use a supported local filesystem with hard-link support, not a cross-mount or unsupported filesystem.

To prevent CRLF conversion, add reviewed target .gitattributes entries before committing managed files:

    /.agentforge/managed/** text eol=lf
    /.agents/skills/** text eol=lf
    /.codex/agents/** text eol=lf
    /.claude/agents/** text eol=lf
    /.claude/skills/** text eol=lf
    /AGENTS.md text eol=lf
    /CLAUDE.md text eol=lf
    /agentforge.lock.json text eol=lf

Never normalize a drifted file blindly; compare against the trusted canonical bundle first. The CLI does not edit project .gitattributes.

For a release-sensitive review, independently approve the exact lock file hash and store it outside the target project, then run verify --expect-lock-sha256 <approved-hash>. The same option applies to context and plan. Obtain a new approval after a legitimate upgrade; never derive the expected hash from an untrusted lock at verification time.

Earlier unmerged 1.0.0 development builds were not released or assigned a stable bundle identity. Their lock is not accepted as a historical released version; if used in a disposable worktree, finish pending operations with that exact original build, then use the reviewed backup/move/reinstall procedure rather than relabeling its lock. Supported automatic upgrade sources are dev.2, dev.3 and dev.4 only. Update project-owned skill references explicitly after migration.

### Strict discovery and worktrees

For Codex and Claude native adapters, keep linked worktrees outside the verified project directory. In-repository worktrees (including Claude Code's native worktree creation) with nested native definitions are unsupported and can block root commands, including recovery and abort. Unreadable directories can also block scanning. Verify each external worktree independently. See ADAPTERS.md and ORCHESTRATION.md. Preserve all work before using normal Git worktree cleanup; do not force-remove local changes.
