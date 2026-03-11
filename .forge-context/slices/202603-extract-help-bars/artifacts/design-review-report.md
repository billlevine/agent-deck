DESIGN REVIEW: Extract Help Bar Rendering
==========================================

**Slice:** /home/bill/github/billlevine/agent-deck/_worktrees/extract-help-bars/.forge-context/slices/202603-extract-help-bars
**Effort:** /home/bill/github/billlevine/agent-deck/_worktrees/tui-monolith/.forge-context/efforts/202603-tui-monolith
**Date:** 2026-03-10

---

## Requirements Coverage

| ID | Status | Notes |
|----|--------|-------|
| Help bar rendering methods extracted to own file with focused struct | Covered | `help_bar.go` with `HelpBar` struct and `HelpBarState` snapshot |
| All 5 tiers co-located in new module | Partial | Design correctly identifies 4 tiers (tiny, minimal, compact, full) matching the actual code. Requirements mention "5 tiers (tiny, minimal, compact, full, base)" but no "base" tier exists in `home.go`. Design is accurate; requirements have a stale reference. |
| Home delegates to help bar module for rendering | Covered | `renderHelpBar()` becomes thin wrapper calling `h.helpBar.View(h.buildHelpBarState())` |
| Existing tests pass without modification | Covered | 9 existing tests call `home.renderHelpBar()` which delegates unchanged |
| New unit tests cover help bar rendering in isolation | Covered | 10 unit tests planned in `help_bar_test.go` using struct literals |

**Coverage:** 4/5 requirements fully covered (1 partial due to requirements/code mismatch on tier count -- not a design issue)

---

## Specificity Check

No unresolved hedging found. The design is unusually
specific for a refactoring design:

- Line counts verified against actual source (510 lines,
  lines 7784-8293)
- Field dependencies enumerated concretely
- `actionHotkey` verified as package-level function in
  `hotkeys.go` (line 300)
- `LoadUserConfig` call frequency analyzed
- Lock elimination mechanism specified

All statements of fact checked against the codebase. No
"if exists" or "may need" patterns detected.

---

## User Story Coverage

| ID | Status | Notes |
|----|--------|-------|
| ST-004: Extract help bar rendering | Covered | Design fully addresses the story: extraction to own file, own struct, pure rendering, isolation-testable |

**Coverage:** 1/1 stories fully covered

---

## Effort Alignment

| Item | Status | Notes |
|------|--------|-------|
| REQ-001: Preserve Bubble Tea contract | Followed | HelpBar is not a tea.Model; it is a View-only provider. Home remains the single tea.Model. |
| REQ-002: No behavioral regression | Followed with caveat | See Internal Consistency finding below about `ShowNotes` in compact tier |
| REQ-003: Incremental extraction | Followed | Single PR, independently mergeable, no broken intermediate state |
| TH-001: Shared state coupling depth | N/A | Help bar is read-only; no shared mutable state concerns |
| TH-002: Extraction order | Aligned | Help bar is first (smallest, lowest risk rendering domain) |
| TH-003: Sub-model vs function | Resolved for this slice | HelpBar is a focused struct with View() -- pure renderer, not a full sub-model. Appropriate for a read-only rendering domain. |

---

## Approach Alignment

| Decision | Status | Notes |
|----------|--------|-------|
| D1: Data passing via snapshot struct | Aligned | `HelpBarState` design matches approach exactly |
| D2: File naming `help_bar.go` | Aligned | Consistent with `confirm_dialog.go`, `mcp_dialog.go` convention |
| D3: Scope boundary (exclude `renderForkHintLine`, `renderSimpleMCPLine`) | Aligned | Design correctly identifies these as preview-pane rendering (lines 7680-7782), starting extraction at line 7784 |
| D4: Package placement in `internal/ui` | Aligned | Consistent with 14 existing components |

---

## Internal Consistency

### ShowNotes Behavior Discrepancy Across Tiers

The design creates a `cursorItemInfo.ShowNotes` field
resolved once during snapshot construction (lines 211-214
of design.md). However, the current code has inconsistent
`ShowNotes` behavior across tiers:

- **Minimal tier** (line 7861 of `home.go`): Checks
  `session.LoadUserConfig()` and hides notes key if
  `!cfg.GetShowNotes()`
- **Full tier** (line 8098 of `home.go`): Same check,
  hides notes key
- **Compact tier** (line 7999 of `home.go`): Does NOT
  check `LoadUserConfig` -- always shows notes key if
  hotkey is bound

If the implementer applies `state.CursorItem.ShowNotes`
uniformly across all tiers, the compact tier behavior
changes (notes key would be hidden when `ShowNotes` is
false). This contradicts the "no behavioral regression"
constraint.

**Recommendation:** The design should explicitly note
that `viewCompact` must NOT check `ShowNotes` for the
notes key, preserving the current behavior. Or, document
this as an intentional bug fix with a justification.

### Missing Fields in cursorItemInfo for Compact Tier Rendering

The compact tier checks `hotkeyCopyOutput`, `hotkeySendOutput`,
and `hotkeyTogglePreview` which are hotkey lookups, not
cursor-item-dependent. These are handled via
`state.Hotkeys` and do not need fields in `cursorItemInfo`.
This is correct -- not an issue.

### All Other Cross-References Consistent

- `HelpBarState` fields map 1:1 to Home fields used by
  help bar methods
- Method mapping (8 methods) matches actual method count
  in source
- `actionHotkey` is confirmed as a package-level function
  in `hotkeys.go` (line 300)
- `joinHotkeyLabels` is confirmed as a package-level
  function in `hotkeys.go` (line 307)
- `PreviewMode` type and constants are in `home.go`
  (lines 118-124) and accessible within the `ui` package

---

## Scope Check

### vs Effort Boundaries

All items within scope:
- Extracting a rendering subsystem (help bars) -- listed
  under "Likely In Scope"
- Staying in `internal/ui` package -- consistent with
  "Likely Out of Scope: Splitting into separate Go packages"
- No Bubble Tea architecture rewrite
- No UX changes
- No performance optimization focus

### vs Slice Candidate (SL-001)

| Criterion | Status | Notes |
|-----------|--------|-------|
| Help bar rendering methods extracted to own file | Preserved | |
| All tier renderers co-located | Preserved | |
| Snapshot data passed via clear interface | Preserved | `HelpBarState` struct |
| Home delegates to help bar module | Preserved | |
| Existing tests pass without modification | Preserved | |
| New unit tests cover isolation | Preserved | |

Core criteria preserved. No scope additions or removals
vs the SL-001 candidate.

---

## Adversarial Analysis

### Failure Modes Identified

| Component | Failure Scenario | Impact | Mitigated? |
|-----------|-----------------|--------|------------|
| `HelpBarState` snapshot | Snapshot is stale if Home fields change between build and render | None -- both happen synchronously in `View()`, single goroutine | Yes (by design) |
| `buildHelpBarState` | `LoadUserConfig()` fails (file I/O error) | Graceful -- already handles `cfg == nil` case, defaults `ShowNotes` to true | Yes |
| `cursorItemInfo` | Future Home field added that help bar needs but snapshot omits | Compile-time failure if accessing missing field; runtime omission if using wrong default | Partial -- documented trade-off in ADR-001 |
| `reloadMu` lock removal | Race between `isReloading` write (reload goroutine) and snapshot read | Mitigated -- snapshot reads under lock in `buildHelpBarState()` | Yes |

### Assumption Audit

| Assumption | Validated? | Risk if Wrong |
|-----------|------------|---------------|
| Help bar methods are read-only (no Home state mutation) | Yes -- verified all 8 methods in source | High if wrong; but verified |
| `actionHotkey` is a package-level function | Yes -- `hotkeys.go` line 300 | Would require different approach if it were a Home method |
| `joinHotkeyLabels` is package-level | Yes -- `hotkeys.go` line 307 | Same as above |
| `renderForkHintLine` and `renderSimpleMCPLine` are preview-pane, not help-bar | Yes -- called from preview rendering (lines 9699, 9745) | Scope boundary would be wrong |
| Struct allocation (~120 bytes) is negligible | Yes -- lipgloss allocates far more per frame | Minor performance impact if wrong |
| All Color* constants and spacing* constants are package-level | Yes -- defined at package level in `home.go` | Would need exporting if in sub-package |
| 9 existing help bar tests in `home_test.go` | Yes -- verified 9 test functions | Test count claim would be wrong |

### Simpler Alternatives

Could the extraction pass `*Home` directly instead of
a snapshot struct? Yes, but this defeats the purpose --
the goal is decoupling for testability. The snapshot
approach is the simplest design that achieves the stated
goals. The struct is flat and obvious. No simpler
alternative meets the same requirements.

### Unmitigated Risks

- None identified

---

## Significant Differences

| Item | Change | Notes |
|------|--------|-------|
| Tier count | Corrected | Requirements say "5 tiers"; design correctly identifies 4 tiers matching source code. No "base" tier exists. |
| Line count | Corrected | Requirements say "~616 lines (lines 7680-8296)"; design correctly scopes to ~510 lines (7784-8293), excluding `renderForkHintLine` and `renderSimpleMCPLine` which are preview-pane methods. |

Both corrections are accurate improvements over the
requirements document. The requirements should be updated
to match (4 tiers, ~510 lines, lines 7784-8293).

---

## External References

- `requirements.md` link in design -- relative path,
  valid within slice directory
- No external URLs referenced

---

## RESULT

**Status:** PASS with suggestions

**Summary:**
The design is thorough, well-verified against the actual
source code, and correctly refines inaccurate details from
the requirements (tier count, line count, scope boundary).
One minor behavioral consistency issue with `ShowNotes`
handling across tiers needs documentation but does not
block the design.

**Action Items:**
1. Update requirements.md to say "4 tiers (tiny, minimal,
   compact, full)" instead of "5 tiers (tiny, minimal,
   compact, full, base)" -- there is no "base" tier in
   the codebase.
2. Update requirements.md line range to "lines ~7784-8293"
   and line count to "~510 lines" to match the design's
   corrected scope boundary.

**Suggestions (optional):**
- Document in the design (near the `cursorItemInfo` struct
  or in the implementation details for T1) that `viewCompact`
  must NOT gate the notes key on `ShowNotes`, preserving
  the current behavior where the compact tier always shows
  notes. This prevents an accidental behavioral change
  during implementation.
- Consider adding a `TestHelpBarCompactNotesAlwaysShown`
  test to the planned test list that verifies the compact
  tier shows the notes key regardless of `ShowNotes` state,
  documenting and preserving this existing behavior.
