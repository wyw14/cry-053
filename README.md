# Data Source Package Governance

An offline Go service for validating, approving, publishing, versioning, and auditing JSON data-source configuration packages. The service uses an in-memory repository for the demo build and exposes HTTP endpoints plus a small static web console.

## Run

```bash
go run ./cmd/server
go test ./...
```

The service does not contact external data sources. Health adapters are deterministic local adapters.
