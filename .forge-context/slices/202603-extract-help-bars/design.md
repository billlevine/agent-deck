# Design: Extract Help Bar Rendering

<!-- agent-enriched: false -->

## Overview

The help bar is the bottom-of-screen keyboard shortcut
display in Agent Deck's TUI. It adapts to terminal width
across four tiers (tiny, minimal, compact, full) and
shows context-sensitive hints based on cursor position,
jump mode state, undo stack depth, and session capabilities.

Today, the 8 methods implementing this (~510 lines) live
on the `*Home` struct in `home.go`. This design extracts
them into a new `help_bar.go` file with a dedicated
`HelpBar` struct that receives a snapshot of all needed
state and renders purely from that snapshot.

**Problem:** `home.go` is ~10,850 lines. Extracting the
help bar is the first step in a larger TUI monolith
decomposition effort. The help bar is the smallest
self-contained rendering domain (~510 lines) and serves
as the pathfinder extraction.

**Approach:** Create a `HelpBarState` struct with all data
the help bar reads from Home. Home populates this snapshot
and calls `HelpBar.View(state)`. The help bar becomes a
pure renderer with zero back-references to Home. Existing
tests continue to call `home.renderHelpBar()`, which
becomes a thin wrapper that builds the snapshot and
delegates.

**Key trade-off:** The snapshot struct adds a small
allocation per render cycle. This is negligible -- the
struct contains only scalars, a map reference, and a
pointer -- compared to the string allocations that
lipgloss styling already performs every frame.

## Requirements Reference

**Requirements document:** [requirements.md](requirements.md)

### Key Constraints

- Must preserve Bubble Tea contract (pure `View()`, no I/O)
- No behavioral regression -- identical render output
- Incremental extraction -- independently mergeable
- Stay in `internal/ui` package (consistent with 14 existing
  decomposed components)

### Design Constraints

**Must NOT:**
- Change help bar UX, appearance, or add/remove tiers
- Modify hotkey configuration or resolution logic
- Move `renderForkHintLine` or `renderSimpleMCPLine`
  (those are preview-pane rendering)
- Export any types or functions (everything stays
  package-private)

**Assumptions:**
- The help bar methods are read-only (no mutation of Home
  state). Verified: all 8 methods only read fields and call
  `actionKey()` which reads `h.hotkeys`.
- The only mutation-adjacent code is `h.reloadMu.Lock()` in
  `renderHelpBarFull()` (line 8237), which reads
  `h.isReloading`. The snapshot approach eliminates this
  lock entirely by reading the value once during snapshot
  construction.

## Architecture Overview

```
Before:
  Home.View() -> Home.renderHelpBar() -> Home.renderHelpBarFull() etc.
  (all methods on *Home, reading Home fields directly)

After:
  Home.View() -> Home.renderHelpBar()
                   |-> builds HelpBarState snapshot
                   |-> calls HelpBar.View(state)
                         |-> HelpBar.viewFull(state) etc.
  (HelpBar is a pure renderer, no Home reference)
```

The `HelpBar` struct itself is stateless -- it holds no
fields. All rendering data comes through `HelpBarState`.
This means `HelpBar` does not need `Init()`, `Update()`,
or any lifecycle methods. It is purely a `View()` provider.

## Detailed Design

### HelpBarState Struct

```go
// HelpBarState holds all data needed to render the help bar.
// Populated by Home from its fields each render cycle.
type HelpBarState struct {
    Width       int
    Hotkeys     map[string]string
    JumpMode    bool
    JumpBuffer  string
    CursorItem  *cursorItemInfo
    UndoDepth   int
    PreviewMode PreviewMode
    IsReloading bool
}

// cursorItemInfo captures the cursor item properties the
// help bar needs, avoiding a dependency on session.Item.
type cursorItemInfo struct {
    IsGroup         bool
    IsSession       bool
    CanFork         bool
    IsClaudeCompat  bool
    IsGemini        bool
    IsSandboxed     bool
    ShowNotes       bool
}
```

**Why `cursorItemInfo` instead of passing `session.Item`
directly:** The help bar checks `item.Type`,
`item.Session.CanFork()`, `session.IsClaudeCompatible()`,
`item.Session.IsSandboxed()`, `item.Session.Tool`, and
`session.LoadUserConfig().GetShowNotes()`. Some of these
involve function calls and I/O (`LoadUserConfig`). By
resolving all of these in the snapshot construction, the
help bar rendering becomes a pure function of data with
no side effects.

**`CursorItem` is nil when:** `flatItems` is empty or
`cursor >= len(flatItems)`. The help bar already handles
these cases (shows "Empty" context or "No actions bound").

### HelpBar Struct

```go
// HelpBar renders context-aware keyboard shortcuts,
// adapting to terminal width across four tiers.
type HelpBar struct{}

// newHelpBar creates a new HelpBar renderer.
func newHelpBar() *HelpBar {
    return &HelpBar{}
}
```

### Method Mapping

| Old (on Home)            | New (on HelpBar)         |
|--------------------------|--------------------------|
| `renderHelpBar()`        | `View(state)`            |
| `renderHelpBarTiny()`    | `viewTiny(state)`        |
| `renderHelpBarMinimal()` | `viewMinimal(state)`     |
| `renderHelpBarCompact()` | `viewCompact(state)`     |
| `renderHelpBarFull()`    | `viewFull(state)`        |
| `helpKey(key, desc)`     | `helpKey(key, desc)`     |
| `helpKeyShort(key, desc)`| `helpKeyShort(key, desc)`|
| `previewModeShort()`     | `previewModeShort(state)`|

All methods become receivers on `*HelpBar` instead of
`*Home`. Methods that previously read `h.width`,
`h.jumpMode`, etc. now read `state.Width`,
`state.JumpMode`, etc.

The `actionKey(action)` calls that previously went
through `Home.actionKey()` -> `actionHotkey(h.hotkeys, action)`
become direct `actionHotkey(state.Hotkeys, action)` calls,
since `actionHotkey` is already a package-level function
in `hotkeys.go`.

### Home Integration

```go
// In home.go -- renderHelpBar becomes a thin wrapper:
func (h *Home) renderHelpBar() string {
    return h.helpBar.View(h.buildHelpBarState())
}

func (h *Home) buildHelpBarState() HelpBarState {
    state := HelpBarState{
        Width:       h.width,
        Hotkeys:     h.hotkeys,
        JumpMode:    h.jumpMode,
        JumpBuffer:  h.jumpBuffer,
        UndoDepth:   len(h.undoStack),
        PreviewMode: h.previewMode,
    }

    // Read isReloading under lock (eliminates lock in
    // help bar rendering itself)
    h.reloadMu.Lock()
    state.IsReloading = h.isReloading
    h.reloadMu.Unlock()

    // Build cursor item info
    if h.cursor < len(h.flatItems) {
        item := h.flatItems[h.cursor]
        info := &cursorItemInfo{}
        info.IsGroup = item.Type == session.ItemTypeGroup
        info.IsSession = item.Type == session.ItemTypeSession
        if item.Session != nil {
            info.CanFork = item.Session.CanFork()
            info.IsClaudeCompat =
                session.IsClaudeCompatible(item.Session.Tool)
            info.IsGemini = item.Session.Tool == "gemini"
            info.IsSandboxed = item.Session.IsSandboxed()
        }
        // Resolve ShowNotes once here, not in render
        info.ShowNotes = true
        if cfg, _ := session.LoadUserConfig(); cfg != nil {
            info.ShowNotes = cfg.GetShowNotes()
        }
        state.CursorItem = info
    }

    return state
}
```

**Note:** `LoadUserConfig()` is already called per-render
in the current code (lines 7861 and 8098 in
`renderHelpBarMinimal` and `renderHelpBarFull`). Moving it
to snapshot construction does not change the call frequency.

### Home Struct Change

Add `helpBar *HelpBar` field to the `Home` struct.
Initialize in `NewHome()` with `newHelpBar()`.

### File Layout: `help_bar.go`

```
package ui

imports

HelpBarState struct
cursorItemInfo struct
HelpBar struct
newHelpBar()
View(state)         -- tier dispatcher
viewTiny(state)     -- <50 cols
viewMinimal(state)  -- 50-69 cols
viewCompact(state)  -- 70-99 cols
viewFull(state)     -- 100+ cols
helpKey(key, desc)
helpKeyShort(key, desc)
previewModeShort(state)
```

## Key Decisions

### ADR-001: Snapshot Struct over Interface

**Context:** The help bar methods read ~10 Home fields.
We need to decouple the help bar from Home.

**Options:**
1. **Snapshot struct** -- flat data struct populated by Home
2. **Read-only interface** -- interface with getters that
   Home implements
3. **Pass Home directly** -- help bar takes `*Home`

**Decision:** Snapshot struct (option 1).

**Consequences:**
- Positive: Zero coupling to Home. Pure rendering function.
  Easy to test (construct a struct literal). Eliminates
  `reloadMu` lock inside rendering.
- Positive: No interface to maintain or mock.
- Negative: Small per-frame allocation (~120 bytes). This
  is negligible given lipgloss already allocates heavily.
- Negative: If Home adds new state the help bar needs, the
  snapshot struct must be updated too. This is acceptable
  since it makes the dependency explicit.

### ADR-002: CursorItemInfo Abstraction

**Context:** The help bar checks several properties of the
cursor item: type, tool compatibility, fork capability,
sandbox status, and user config for notes visibility. Some
checks involve function calls with side effects
(`LoadUserConfig` does file I/O).

**Decision:** Create a `cursorItemInfo` struct that
pre-resolves all these checks. The help bar never touches
`session.Item` or `session.Instance` directly.

**Consequences:**
- Positive: Rendering is pure -- no I/O, no method calls
  on session types.
- Positive: `LoadUserConfig()` called once per render
  instead of twice (was called in both minimal and full
  tiers, though only one tier runs per render).
- Negative: Adding a new session capability check requires
  updating both `cursorItemInfo` and `buildHelpBarState`.
  This is the same explicit-dependency trade-off as ADR-001.

## Testing Strategy

### Unit Tests

**New file: `help_bar_test.go`**

Test the `HelpBar` in isolation by constructing
`HelpBarState` structs directly. This is the primary
benefit of the snapshot approach.

Tests to write:
- `TestHelpBarViewTiny` -- width < 50, verify minimal hint
- `TestHelpBarViewMinimal` -- width 50-69, verify key-only
- `TestHelpBarViewCompact` -- width 70-99, verify abbreviated
- `TestHelpBarViewFull` -- width 100+, verify full hints
- `TestHelpBarJumpMode` -- jumpMode=true overrides context
- `TestHelpBarUndoHint` -- undoDepth > 0 shows undo key
- `TestHelpBarEmptyList` -- CursorItem=nil shows empty state
- `TestHelpBarGroupContext` -- group item shows group actions
- `TestHelpBarSessionContext` -- session item shows session
  actions
- `TestHelpBarReloading` -- isReloading=true shows indicator

**Existing tests in `home_test.go`:** The 9 existing tests
call `home.renderHelpBar()` which will delegate to
`HelpBar.View()`. These tests continue to pass without
modification because the output is identical.

### Integration Tests

Not needed. The help bar is a pure renderer with no external
dependencies. The delegation from Home is a single method
call.

### Manual Testing

- `make dev` and verify all 4 help bar tiers render correctly
  by resizing the terminal
- Verify jump mode rendering (press jump key, type characters)
- Verify undo hint appears after deleting a session

### Decision Verification

| Decision | Test | Expected Outcome |
|----------|------|------------------|
| ADR-001: Snapshot struct | Construct `HelpBarState` in test, call `View()` | Renders without any Home instance |
| ADR-002: CursorItemInfo | Set `CursorItem` fields, verify correct hints shown | No `session.Item` needed in test |

## Implementation Plan

### Task Breakdown

| ID | Task | Type | Size | Depends On |
|----|------|------|------|------------|
| T1 | Create `help_bar.go` with structs, methods, and `help_bar_test.go` with new unit tests. Update `home.go` to delegate via snapshot. | Feature | M | None |

### Implementation Details for T1

**Step 1: Create `help_bar.go`**

1. Create `internal/ui/help_bar.go`
2. Define `HelpBarState`, `cursorItemInfo`, and `HelpBar`
   structs
3. Move the 8 methods from `home.go` (lines 7784-8293),
   converting them from `*Home` receivers to `*HelpBar`
   receivers
4. Replace `h.width` with `state.Width`, `h.jumpMode` with
   `state.JumpMode`, etc.
5. Replace `h.actionKey(action)` with
   `actionHotkey(state.Hotkeys, action)`
6. Replace `h.flatItems` / `h.cursor` checks with
   `state.CursorItem` nil checks and field reads
7. Replace `len(h.undoStack) > 0` with
   `state.UndoDepth > 0`
8. Remove the `h.reloadMu.Lock()/Unlock()` block from
   `viewFull` -- use `state.IsReloading` directly
9. Replace `h.previewMode` with `state.PreviewMode`

**Step 2: Update `home.go`**

1. Add `helpBar *HelpBar` field to `Home` struct
2. Initialize `helpBar: newHelpBar()` in `NewHome()`
3. Add `buildHelpBarState()` method
4. Replace `renderHelpBar()` body with delegation:
   `return h.helpBar.View(h.buildHelpBarState())`
5. Delete the 8 old method definitions (lines 7784-8293)

**Step 3: Create `help_bar_test.go`**

Write the 10 unit tests listed in the testing strategy,
constructing `HelpBarState` directly.

**Step 4: Verify**

1. `make test` -- all existing tests pass
2. `make lint` -- no lint errors
3. `make build` -- compiles clean

### Suggested Order

Single task -- do it all in one PR. The extraction is
mechanical and the pieces are not independently useful.
Splitting into "create file" and "wire up" would create
an intermediate state where either the new file is dead
code or both old and new methods exist.

## Rollout Plan

- **Feature flags:** None needed. This is a pure refactor
  with identical output.
- **Migrations:** None.
- **Backward compatibility:** N/A -- internal code only.
- **Rollback:** Revert the single commit.
