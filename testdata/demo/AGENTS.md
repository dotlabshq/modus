<!-- modus 0.1 -->

# Payment Gateway (demo)

A small made-up repository for trying Modus. Run the commands in
`docs/TESTING.md` section 2 against a copy of this directory.

## Architecture

- @decided PostgreSQL is the primary database.
  SQLite may be used for local development.
  - because: Strong transactional consistency.
  - by: Architecture team
  - until: Multi-region writes are required.

- @fact Backups are encrypted at rest.
  - source: ./audits/2026-q2-security.md
  - watch: `infra/backup/**`, `terraform/storage.tf`
  - pin: eee4e5d2aee1
  - check: Read the encryption block in the storage module.

- @fact All transactions are processed synchronously.
  - source: ./internal/payment/worker.go
  - watch: `internal/payment/**`
  - pin: 5c02f0510b3e

- @fact Our payment provider settles in two business days.
  - source: https://provider.example/docs/settlement
  - as_of: 2026-10-01
  - recheck: 90d

- @fact The provider interface is implemented.

## Performance

- @guess The system sustains 10,000 TPS.
  - because: Extrapolated from a 2,000 TPS load test.
- @unknown Maximum sustainable connection count.

## Rules

- @must Every transaction is idempotent.
  - because: Providers retry webhooks.
- @never Commit API credentials.
- @never Store raw card numbers.
  - source: PCI DSS requirement 3
- @want Keep external dependencies to a minimum.

## Handoff

The retry mechanism is half done; continue with provider-specific backoff.
