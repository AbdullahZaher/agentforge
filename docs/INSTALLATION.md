# Installation and updates

Build from a reviewed commit with Go 1.26.11 or newer on a supported, patched release line. Run the CLI from a clean, dedicated branch in the target directory. The optional --root flag selects an existing directory. All commands are local. detect is heuristic and does not assert architecture or risk.

1. Run detect and profiles; select explicit profiles and adapters.
2. Run init with --dry-run; inspect planned paths. Run the same command without dry-run.
3. Fill project-specific docs outside managed output (e.g. docs/agentforge/PROJECT.md). The installer does not guess facts or create that file.
4. Run verify, inspect git diff, review and commit.

Flags: --root, --profiles (comma separated), --adapters (generic,codex,claude,manual), --dry-run. For an existing installation, omitted profile/adapter flags reuse the recorded selections. init, sync and update use the same conservative reconciliation; they never fetch a release. Upgrade from dev.2/dev.3/dev.4 to 1.0.0 verifies the complete prior bundle against a frozen historical snapshot and renderer; preview with update --dry-run, then update. Other cross-version upgrades are intentionally rejected until a trusted migration is available. For an unsupported migration, verify the old bundle using its original CLI, review removal/replacement of exactly its managed paths on a dedicated Git branch, then install the new bundle. Never remove project-owned files. Removing previously managed paths is intentionally blocked; handle removal through reviewed Git changes and a clean reinstall. Existing unmanaged files are never adopted, even if byte-identical. Modified managed files block all changes. Use status to inspect the recorded lock and verify to compare the complete inventory and digests against the current embedded bundle and installed bytes.

If a write fails midway, the installer attempts to roll back completed writes. Empty directories can remain. A crash, power loss or rollback failure can still leave partial state; stop, inspect the diff and restore from the clean starting branch. Do not delete unrelated untracked files. The installer is not safe against concurrent hostile writers, mount manipulation or untrusted operating systems.

When AGENTS.md or CLAUDE.md already exists and differs, use --adapters manual (no vendor entry points or skill copies), then explicitly add links to the existing project-owned instructions, or choose a nonconflicting adapter. No automatic merge is attempted. Do not delete existing instructions just to make installation pass.

The source version is 1.0.0 for release preparation; no stable tag or published artifact is assumed until release authorization.

Preserve LF bytes in installed managed files when configuring Git line endings. If checkout transforms bytes, verification fails rather than ignoring drift.

The codex and claude adapters also generate eleven namespaced native role definitions. Review them before loading the project into a vendor client. A native role definition does not create an independent reviewer or a sandbox. See docs/ADAPTERS.md.

If interrupted, use recover --dry-run then recover only after stopping all other writers and reviewing the recorded selection. See docs/RECOVERY.md. Corrupt or partial bytes require manual recovery.

Before installing a native adapter, its discovery directories must contain only the exact generated inventory (or be absent). Unexpected entries block even dry-run. Existing mixed configurations should use the manual adapter; do not delete project-owned files. To upgrade, first verify and resolve any unexpected entries manually in an isolated branch. Finish any dev.4 pending recovery with the original reviewed installer before upgrading.
