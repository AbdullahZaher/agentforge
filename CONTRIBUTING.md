# Contributing

Open an issue with a reproducible problem and expected behavior. Submit focused pull requests from a separate branch. Include tests, scope, compatibility implications and actual results.
Use gofmt, go vet ./..., go test -race ./... and go build ./cmd/agentforge.
For new profiles explain applicability, constraints and verification; do not prescribe unverified project commands.
For new skills use a lowercase hyphenated name and concise description in SKILL.md frontmatter.
For security fixes add negative regression tests. Do not weaken acceptance criteria.
A separate reviewer should assess sensitive changes. Keep examples synthetic and public-safe.

Follow docs/NAMESPACE.md when adding skills or native roles. A new skill must have an agentforge- directory and identical frontmatter name; no generic vendor-specific aliases. Historical migration mappings are frozen and must not be broadened without review.
