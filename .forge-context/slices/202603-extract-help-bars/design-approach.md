# Design Approach: Extract Help Bar Rendering

## Summary

Extract the help bar rendering methods from `home.go` into
a new `help_bar.go` file with a `HelpBar` struct that acts
as a pure renderer. Home populates a `HelpBarState` snapshot
and calls `HelpBar.View(state)`. This follows the existing
decomposition pattern (own struct, own file, same package)
and keeps the help bar free of back-references to Home.

## Decisions

### D1: Data Passing via Snapshot Struct

**Chosen:** Create a `HelpBarState` struct containing all
data the help bar needs (width, hotkeys map, jumpMode,
jumpBuffer, cursor item info, undoDepth, previewMode,
isReloading). Home populates this and passes to
`helpBar.View(state)`.

**Why:** Makes HelpBar a pure renderer with zero
back-references to Home. The struct is cheap to construct
(all values are already computed or are simple field reads).
The alternative -- passing Home or a read-only interface --
would create coupling that undermines the extraction goal.

### D2: File Naming

**Chosen:** `help_bar.go` (and `help_bar_test.go`)

**Why:** Consistent with existing convention:
`confirm_dialog.go`, `mcp_dialog.go`, `session_picker_dialog.go`.
Matches the method names (`renderHelpBar*`).

### D3: Scope Boundary

**Chosen:** Extract only the help bar methods (lines
7784-8293 of home.go). The adjacent `renderForkHintLine`
and `renderSimpleMCPLine` are preview-pane rendering and
stay in home.go.

**Why:** Clean domain boundary. The help bar is a
self-contained responsive rendering domain. Fork hint and
MCP lines are part of the preview detail pane, not the
help bar.

### D4: Package Placement

**Chosen:** Stay in `internal/ui` package.

**Why:** Consistent with all 14 existing decomposed
components. Avoids export ceremony and circular dependency
risk. The help bar uses package-private constants
(`layoutBreakpointSingle`, `spacingNormal`, Color constants,
hotkey action constants) that would need exporting otherwise.

## Risks

- **Low risk:** Field dependency mapping is straightforward.
  All accessed Home fields are documented and the help bar
  methods are read-only.
- **Low risk:** Existing tests call `home.renderHelpBar()`
  which will become a thin delegation wrapper, so tests
  pass without modification.
