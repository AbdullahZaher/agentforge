# Installation and updates

Build from a reviewed commit with Go 1.25 or newer. Run the CLI from a clean, dedicated branch in the target directory. The optional --root flag selects an existing directory. All commands are local. detect is heuristic and does not assert architecture or risk.

1. Run detect and profiles; select explicit profiles and adapters.
2. Run init with --dry-run; inspect planned paths. Run the same command without dry-run.
3. Fill project-specific docs outside managed output (e.g. docs/agentforge/PROJECT.md). The installer does not guess facts or create that file.
4. Run verify, inspect git diff, review and commit.

Flags: --root, --profiles (comma separated), --adapters (generic,codex,claude), --dry-run. For an existing installation, omitted profile/adapter flags reuse the recorded selections. init, sync and update use the same conservative reconciliation; they never fetch a release. To update, build a new CLI from an approved revision and run update --dry-run then update. Removing previously managed paths is intentionally blocked; handle removal through reviewed Git changes and a clean reinstall. Existing unmanaged files are never adopted unless byte-identical (then recorded). Modified managed files block all changes. Use status to inspect the recorded lock and verify to compare recorded hashes.

If a write fails midway, stop; inspect the diff and restore from the clean starting branch. Do not delete unrelated untracked files. The installer is not safe against concurrent hostile writers, mount manipulation or untrusted operating systems.

When AGENTS.md or CLAUDE.md already exists and differs, use manual integration or a nonconflicting adapter selection. No automatic merge is attempted. Do not delete existing instructions just to make installation pass.

No release tags or signed binaries are assumed in the development preview.
