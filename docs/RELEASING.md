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
