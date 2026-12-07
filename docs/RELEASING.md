# Release operator checklist

Initial production scope: offline installer, reusable engineering guidance, supported historical upgrades, explicit recovery, static adapter generation and advisory planning. No autonomous agent runner, enforced task isolation, external service or production access.

1. Freeze an exact candidate revision and tree. Record PR, base and candidate SHA, CI run and toolchain version. Verify full test logs and artifact SHA256SUMS.txt. Candidate binaries are not releases.
2. Review security, privacy and recovery boundaries. Record a genuinely independent reviewer and their verdict. Do not use the implementing identity to certify its own changes.
3. Test native discovery/invocation in supported vendor clients with an isolated synthetic repository, approved credentials and explicit read-only reviewer permissions. Record client versions, commands, observed results and untested cases. Never attach credentials or proprietary output.
4. Maintainer selects and approves an open-source license. Public visibility alone is not an open-source license.
5. Approve semantic release version and immutable source tag. Build release binaries from the reviewed revision using a supported patched Go toolchain, include source revision, exact toolchain and checksums. Obtain signed provenance through a trusted release workflow or independently controlled signing process. Verify signature/provenance before publishing. No signing keys or production secrets in repository.
6. Publish through authorized GitHub release mechanisms only after all required gates pass. Verify downloads against published checksums and provenance, test the installed version, and record rollback instructions. A release is not authorized by a green PR alone.

## Status

No release credentials or external reviewer identity are configured by this PR. Signed release workflow, real vendor runtime smoke results, license decision and maintainer authorization remain prerequisites. The candidate workflow intentionally has read-only repository permissions. Do not publish its artifacts as an official stable release.

## Automated supply-chain gates

CI now includes a source-level Go vulnerability scan using a version-pinned govulncheck tool and a check that the application module has no third-party runtime module dependencies. The vulnerability database is external and current at scan time; a successful scan is not proof of absence of vulnerabilities.

On a push to main only, after native tests, distribution and security jobs succeed, the attest-main job downloads the same workflow's binaries, independently recomputes and compares their checksum file, and requests GitHub/Sigstore build provenance for all seven subjects (six binaries and the checksum file). Pull requests do not receive OIDC or attestation write permissions. No job creates a tag or publishes a GitHub Release.

After an approved merge, verify the resulting main run and each downloaded binary, for example:

    gh attestation verify ./agentforge-linux-amd64 --repo AbdullahZaher/agentforge --signer-workflow AbdullahZaher/agentforge/.github/workflows/ci.yml --source-ref refs/heads/main

Also check the exact reviewed source revision in the attestation and check the independently recomputed SHA-256 against SHA256SUMS.txt. Use a compatible GitHub CLI. Reject wrong repository, workflow, ref or source commit. The workflow produces candidate provenance, not release approval. The main attestation job is not executable on a pull request and remains NOT RUN until an approved main push.

The LICENSE file is a proposal in the unmerged PR; see LICENSING.md. Maintainer approval remains a release gate.
