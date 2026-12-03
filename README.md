# DevFlow / ShipGuard

Proposed developer productivity suite. Current bootstrap validates resource request/limit pairs from normalized JSON, not Kubernetes YAML or live quotas. No AI, cluster access or database required.

```sh
go test ./...
go build -o bin/shipguard ./cmd/shipguard
./bin/shipguard check --file examples/payments-api/pass.json
./bin/shipguard check --file examples/payments-api/fail.json
```

Expected exits: 0 and 1 respectively. See PRD.md and IMPLEMENTATION.md for roadmap. Module path is a placeholder until a repository is selected. Apache 2.0 is proposed, not yet adopted.
