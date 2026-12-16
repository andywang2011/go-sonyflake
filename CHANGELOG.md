# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.4.1] - 2026-12-16

### Documentation

- `README.md` carries the standard badge row (pkg.go.dev, the `test` workflow, the licence), so the published repository states its build and licence status up front.
- The `Examples` section now states where runnable examples are, rather than asking the reader to go looking in the test files.
- The AI agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) are now in English, so a consumer's coding agent can read the architecture rules it is expected to follow. `scripts/check_no_han.py` no longer exempts them, and now also covers `.mdc` and `.sql`, so this cannot regress.
- Documented the `lease` subpackage in the agent context.
- Agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) no longer link to monorepo files that are not published with this repository; those references are now plain text. The `.cursor/rules` glob matches this repository's own files instead of a path that only exists in the monorepo.
- The stale `0.2.1` entry no longer sits above `[Unreleased]`; it is back in release order. The preamble that sat mid-file, between `0.2.0` and `0.1.0`, is now at the top.

## [0.4.0] - 2026-12-14

### Fixed

- `Config.Validate` rejects a `StartTime` in the future with a clear message; before, only the underlying library refused it, later and with an opaque error. **Behaviour change** (earlier failure).

## [0.3.2] - 2026-12-12

## [0.3.1] - 2026-12-12

### Removed

- `CODE_OF_CONDUCT.md`, `CONTRIBUTING.md` and the nested `examples/` modules (they used `replace => ../..` and a placeholder `v0.0.0`); the scenarios now live in compile-checked `Example*` functions.

### Changed

- `go` directive raised to 1.27.5.
- Added `ExampleGenerator_NextID`.

## [0.3.0] - 2026-12-11

### Security

- Minimum Go version is now 1.27.4 (GO-2026-6859, `net/http` `MaxBytesReader` crash).

### Fixed

- `lease` now renews and owner-checks the lease (S-107). **Breaking (0.x):** `Store` is `SetNX` + `CompareAndExpire` + `CompareAndDelete` (the unconditional `Del` is gone). Both compare-and-* calls must be atomic; Lua scripts are exported as `CompareAndExpireScript` / `CompareAndDeleteScript`. Previously the key was never renewed, so after the TTL a second process could receive the same machine id, and the first process's `release` deleted the new owner's key.
- `Allocator.Allocate` starts a background renewal every ttl/3; `release` stops it and deletes the key only if this process still owns it. New `Allocator.AllocateLease` returns a `Lease` (`ID`, `Err`, `Release`); `Err` wraps `ErrLeaseLost` once the key was taken over or renewal failed for 2/3 of the TTL.
- New `Config.Healthy func() error`: `Generator.NextID` returns that error instead of an ID. Use `Healthy: lease.Err`.

## [0.2.2] - 2026-11-30


### Added

- `lease` subpackage: `Store` (SetNX/Del) and `NewAllocator` to claim machine IDs 1..65535
  via a Redis-like lease (inspired by demo-app-api machine_id_lease).

### Changed

- Migrated to `github.com/sony/sonyflake/v2` (`sonyflake.New`, `int` machine IDs, `int64` IDs internally). Public `NextID() (uint64, error)` unchanged; `New` errors now wrap the underlying v2 error.


## [0.2.1] - 2026-11-29

### Added

- AI agent scaffolding (CLAUDE.md, AGENTS.md, .claude skill, .agents, .cursor rule).

## [0.2.0] - 2026-11-07

### Breaking

- See repository diff for API changes in this release (secure defaults, renamed packages where applicable, context-aware constructors).

### Security

- Hardened defaults: TLS, timeouts, body limits, PII redaction where logging applies.

### Fixed

- Bug fixes from the v0.2.0 hardening pass.

### Changed

- CI uses go-version-file; added race, staticcheck, govulncheck, golangci-lint (gosec).

## [0.1.0] - 2026-11-07

### Added

- Config-driven Sonyflake wrapper with validated machine IDs.
