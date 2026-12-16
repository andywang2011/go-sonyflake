---
name: go-sonyflake-dev
description: >-
  Modify, extend, or fix the go-sonyflake library (ID generator with injected
  MachineID, clock-rollback handling, lease-based machine-id allocation). Use
  when the user asks to change go-sonyflake itself or a defect is found. Not
  for app-side ID usage.
---

# Working on the go-sonyflake library

[CLAUDE.md](../../../CLAUDE.md) is the single source of truth; the
contributor rules are in [CONTRIBUTING.md](../../../CONTRIBUTING.md).

## Hard rules

- A change to the ID bit layout or the epoch is breaking, because the parsing of historical IDs stops working → CHANGELOG plus a major version.
- Never read host metadata (hostname, IP, MAC). The caller injects `MachineID`.
- Ask the maintainer to tag; do not touch the application side's `go.mod`.

## Procedure

1. Read [doc.go](../../../doc.go).
2. Implement, with tests: uniqueness, concurrency under `-race`, clock rollback, and an out-of-range MachineID.
3. Keep `doc.go`, `example_test.go` and `CHANGELOG.md` in step.
4. Run `go build ./... && go test ./...`.
5. Ask the maintainer to tag.

## Done checklist

- [ ] The bit layout is unchanged, or the change is marked as major
- [ ] Rollback and concurrency are covered by tests, and `-race` passes
- [ ] CHANGELOG and examples are in step, and a tag has been requested
