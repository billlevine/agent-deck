# Tasks: Extract Help Bar Rendering

> Task statuses below are snapshots. Check linked issues
> for current status.

## Implementation Tasks

| ID | Task | Type | Size | Status | Depends On | Notes |
|----|------|------|------|--------|------------|-------|
| T1 | Extract help bar to `help_bar.go` with snapshot struct, delegation from Home, and new unit tests | Feature | M | pending | None | Single PR: create file, wire delegation, add tests, verify |

## Task Details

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
