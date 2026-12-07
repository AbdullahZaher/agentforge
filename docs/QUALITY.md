# Quality gates

G0: define scope, risk, dependencies, acceptance criteria and invariants.
G1: quick formatting, lint, type and unit tests during edits.
G2: targeted regression, contract and security checks.
G3: integration, compatibility, E2E and mandatory CI on the integrated candidate.
G4: independent review where risk requires it.
G5: staging/runtime qualification and owner release authorization.

Never replace required checks with affected-only tests. Do not shrink mandatory soak duration. Preserve test evidence and candidate identity; distinguish PASS, FAIL, NOT_RUN, BLOCKED and NOT_APPLICABLE (with justification). Capture exit status, environment, commands and artifact hashes; redact sensitive material. No self-certification.

Use risk tiers low/medium/high/critical; assess data exposure, privilege, integrity, availability and blast radius. High and critical work requires stronger security and independent review under the project policy. Block known critical/high findings unless an authorized risk process explicitly permits a documented exception.

Measure lead time to accepted change, first-pass success, rework, CI queue time, escaped defects, security regressions and cost. Optimize actual bottlenecks, not lines of code or agent count.
