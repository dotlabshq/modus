<!-- modus 0.1 -->

- @fact Backups are encrypted.
  - because: The storage module sets it.
  - source: ./audit.md
  - by: Platform team
  - watch: `infra/**`, terraform/storage.tf
  - pin: 0123456789ab
  - check: Read the encryption block.
  - as_of: 2026-11-24
  - recheck: 30d
  - until: The storage provider changes.
