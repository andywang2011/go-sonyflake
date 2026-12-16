# go-sonyflake AI development context

> Single source of truth. `AGENTS.md` is a symlink to this file.
> These files live in the upstream monorepo and are not published with this
> repository: the repository-wide rules (monorepo root `AGENTS.md`), the library
> authoring and release standard (`docs/GO_LIBS.md`), and the module index
> (`GO_MODULES.md`).

## Scope

- Standalone module `github.com/andywang2011/go-sonyflake`: a Sonyflake distributed ID generator.
- No go-* dependencies. Consumers: the demo APIs, for order and transaction numbers.
- `git tag` and the CHANGELOG are authoritative for versions.

## Commands

```bash
go build ./... && go test ./...
go doc .
```

## API overview (see doc.go / README for detail)

| Entry point | Notes |
|---|---|
| `New(cfg Config) (*Generator, error)` | **The caller injects `MachineID` and the epoch**; the library never reads host metadata — the key difference from upstream sonyflake |
| `generator.go` | `NextID()` issues an ID and handles clock rollback |
| `lease` subpackage | `Store` (SetNX/Del) and `NewAllocator` to claim machine IDs 1..65535 through a Redis-like lease; `AllocateLease` returns a `Lease` whose `Err` wraps `ErrLeaseLost` |

## Design constraints (doc.go is the source of truth)

- Never derive a machine id from the hostname, IP or MAC. The deployment injects it from configuration, which avoids the instability of container environments.
- No viper, no environment reads, no Fatal, no singletons; errors are returned as `error`.

## Rules for changing this library

- A change to the ID bit layout or the epoch is breaking, because it invalidates the parsing of historical IDs → CHANGELOG plus a major version.
- A behaviour change goes in the CHANGELOG, then ask the maintainer to tag. Do not touch the application side's `go.mod` and do not add a `replace`.
- Tests: uniqueness, concurrency under `-race`, clock rollback, and that an out-of-range MachineID fails construction.
- The README has exactly four sections (Install / Quick start / Examples / License). The Quick start shows how an application actually calls the library and must contain no test scaffolding (no `httptest`, no fake server, no recorder); `example_test.go` carries the compiled proof, and the two no longer have to match word for word. Every exported identifier carries English godoc.

## Document index

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go · `docs/GO_LIBS.md`
