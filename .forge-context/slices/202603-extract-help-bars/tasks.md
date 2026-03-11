# Tasks: Extract Help Bar Rendering

> Task statuses below are snapshots. Check linked issues
> for current status.

## Implementation Tasks

| ID | Task | Type | Size | Status | Depends On | Notes |
|----|------|------|------|--------|------------|-------|
| T0 | Set up Flox environment with Go, golangci-lint, and make | Infra | S | pending | None | Reproducible dev env for build/test/lint |
| T1 | Extract help bar to `help_bar.go` with snapshot struct, delegation from Home, and new unit tests | Feature | M | pending | T0 | Single PR: create file, wire delegation, add tests, verify |

## Task Details

### T0: Set Up Flox Environment

**Deliverables:**
1. `.flox/` directory with `manifest.toml` at repo root
2. Packages: `go` (1.24+), `golangci-lint`, `gnumake`

**Verification:**
- `flox activate` then `go version` shows 1.24+
- `make test` runs successfully inside Flox env
- `make lint` runs successfully inside Flox env
- `make build` produces binary

---

### T1: Extract Help Bar

**Deliverables:**
1. `internal/ui/help_bar.go` -- `HelpBarState`,
   `cursorItemInfo`, `HelpBar` structs and 8 converted
   methods
2. `internal/ui/help_bar_test.go` -- 10 new unit tests
3. `internal/ui/home.go` -- add `helpBar` field,
   `buildHelpBarState()`, thin `renderHelpBar()` wrapper,
   delete old methods

**Verification:**
- `make test` -- all tests pass (existing + new)
- `make lint` -- clean
- `make build` -- compiles

## Status Values

| Status | Meaning |
|--------|---------|
| `pending` | Not started |
| `in-progress` | Being worked |
| `in-review` | PR open |
| `done` | Merged |
| `skipped` | Decided not to do |

## Notes

- Single task because the extraction is atomic -- splitting
  "create file" from "wire delegation" creates dead code or
  duplicate methods in the intermediate state.
- Estimated ~200-300 lines of new/changed code (M-sized).
