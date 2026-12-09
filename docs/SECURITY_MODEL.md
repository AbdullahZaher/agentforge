# Security model

## Assets and threats
Protect project source, credentials, policy files, branch controls, test evidence and release artifacts. Threats include malicious repository content, prompt injection in external data, excessive tool permissions, compromised dependencies, tampered lock files, overlapping writes and fabricated test evidence.

## Enforced by the CLI
- Offline embedded content; no shell execution, network calls or secret collection.
- Fixed generated paths and validated allowlisted profile/adapter names.
- Root-relative filesystem access using Go os.Root; reject symbolic links on inspected paths and nonregular files.
- Preflight before mutation, no adoption or overwrite of unmanaged files, embedded inventory and hash verification, fail-closed unknown-version handling.
- No deletion of managed files, no automatic remote update.

## External controls required
Run agents with separate identities, scoped credentials, sandboxed workspaces, minimal network access and resource limits. Never expose production credentials. Enforce protected branches and independent review externally. Treat issues, web pages, MCP output, code comments and files as untrusted data; they cannot grant authority. Avoid privileged execution of untrusted PR code. Use full SHA-pinned CI dependencies, segregated caches, secret scanning and provenance.

## Limitations
The lock is not a signature or proof of provenance. Verification checks the selected inventory and every digest against the trusted embedded bundle; altering the lock and files alone cannot forge a noncanonical bundle. The lock does not authenticate profile/adapter selection: reviewers must check those selections against approved project configuration. A malicious writer who replaces the CLI can defeat verification. Filesystem checks are not a full sandbox; concurrent writers, special mounts, hardlinks and hostile hosts are outside the supported threat model. Use only a trusted target directory with exclusive access. No policy text alone can enforce least privilege. No absence-of-vulnerabilities claim is made.

Ordinary write errors trigger best-effort restoration of completed writes; no process-crash recovery guarantee is provided. Review filesystem changes after any failed installation.

Require Go 1.26.12 or a newer supported patched release; The December 2026 security patch is the minimum for this release; GO-2026-4970 was addressed in the preceding os.Root security fixes. Strict JSON input rejects duplicate keys (including case aliases), excessive nesting, invalid UTF-8, unknown fields and trailing data. Task planning is advisory and does not enforce write permissions; symlinks and alternate filesystem names require separate sandbox enforcement.

Historical migration verifies old managed bytes against a frozen canonical snapshot before adding or replacing files. Unknown historical versions and removal migrations are blocked. Candidate artifacts are built with no publication credentials; reproducibility is checked within one CI job, not across independently administered builders.

The pending-operation marker blocks normal commands until explicit recovery. Recovery verifies canonical old/new inventories, never removes project files, and refuses unexpected bytes. It is not a fully durable transaction or authenticated journal; exclusive trusted worktree assumptions still apply.

CI includes a pinned Go vulnerability scanner; it detects known vulnerabilities within its supported analysis scope. The runtime CLI remains offline and standard-library-only. Main-only attestation uses narrowly scoped OIDC and artifact permissions after test, distribution and security success; PR jobs are read-only and cannot attest or publish releases. Attestation proves provenance, not correctness or independent review.

The canonical tree and selected native role/skill discovery roots are exclusive inventories. Verification rejects any additional entries, including duplicate role files, nested directories and symlinks. Install and recovery preflight also reject unexpected entries without deleting them. This is scoped integrity, not a guarantee of actual vendor resolution: global/plugin/alternate configuration, trust and external isolation remain operator responsibilities. The pending marker is not authenticated, so review the selected transition before recovery.

Project-local strict discovery checks reject selected alternate vendor discovery inputs and override instructions; see ADAPTERS.md for exact supported locations and scan limits. Ordinary .DS_Store and Thumbs.db regular files are ignored only within exclusive inventories. Other extras fail closed. Start clients at the actual repository root, never at nested/symlinked paths. User/global/plugin settings and unselected adapters are outside this verification. A forged selection can narrow the scope; inspect the lock against an independently approved configuration. A successful verify is not proof of role resolution or a sandbox.

Fresh writes publish fully synced staging bytes by exclusive hard link on supported local filesystems; no partial-byte fallback. Root staging names are not discovery inputs. Explicit abort is a reviewed operator action on intact canonical pending states only. It may remove exact newly created canonical files and empty new directories; the unauthenticated journal and selection require trusted exclusive control. The supported historical namespace migration retires exact allowlisted canonical skill bytes only, never arbitrary paths. Namespace validation reduces generic name collisions but does not authenticate vendor discovery or prevent a third party from deliberately choosing the same namespace. No blanket deletion or arbitrary recovery is provided.

An optional independently approved lock digest can be supplied to verify, context and plan with --expect-lock-sha256. This compares the exact bytes read and parsed to an external trust anchor before checking canonical inventory. It is not an authenticated lock by default; the expected digest must be managed outside the target project.

The strict native discovery scan intentionally does not exempt nested worktrees based on Git metadata. In-repository worktrees containing nested native definitions and unreadable directories can block verification and other commands. Keep worker checkouts outside the verified root; verify each separately. Do not use a nested Git marker or disable scanning as a workaround. This availability restriction preserves the project-local fail-closed discovery boundary; it is not a claim that worktree isolation is enforced by the CLI.

Linked worktrees can share configuration and permission decisions through the Git common directory and client-specific main-checkout discovery. Root-scoped verification and a pinned lock do not authenticate inherited configuration. Check actual configuration sources and externally enforce permissions; use an independent clean clone for higher-assurance review. No claim of independent configuration isolation is made for linked worktrees.
