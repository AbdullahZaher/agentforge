# AgentForge contributor instructions

Read README.md, docs/ARCHITECTURE.md and docs/SECURITY_MODEL.md.
Keep this repository vendor-neutral and free of private project data.
Use only synthetic examples. Never copy credentials, customer data, private paths or operational evidence into it.
Keep generated guidance concise; put details in library/core, roles and skills.
Do not claim a control is enforced unless executable code or external policy actually enforces it.
Changes to the installer, lock format, paths or adapters require regression and negative tests.
Run gofmt, go vet ./... and go test -race ./... before requesting review.
Preserve existing user files and fail closed on conflicts.
Never bypass branch protection or self-certify a release.
