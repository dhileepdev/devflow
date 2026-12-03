# Coding agent instructions

Read PRD, DESIGN, ARCHITECTURE, API, DATABASE, SECURITY and IMPLEMENTATION before modifying code. Treat proposed features as unimplemented until tests prove otherwise.

- Use idiomatic Go, small packages, explicit errors and context for I/O.
- Keep deterministic rules pure; never let AI change pass/fail.
- No cluster mutations, secret reads, external AI calls or new dependencies without explicit scope and justification.
- Do not invent test results, benchmark numbers or implemented features.
- Add table-driven tests for new rules, malformed input and regressions.
- Preserve CLI exit codes and schema compatibility; document changes.
- Run gofmt, go vet ./..., go test -race ./... and go build ./cmd/shipguard before completion.
- Update relevant docs and implementation status; record material decisions in docs/adr.
- Never commit credentials, generated binaries or local kubeconfigs.
