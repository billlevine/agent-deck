# Effort: TUI Monolith

This is a living document. Update it as understanding evolves.

---

## Problem Space

### Problem Statement

`internal/ui/home.go` is 10,851 lines containing the entire TUI
application model: 125 struct fields, 183 functions (141 methods
on `*Home`), 28 message types, 26 render methods, and 14 key
handler methods. It is the single highest-churned file in the
project -- every one of the last 100 commits touches it. The
file contains at least 8 distinct logical domains (background
workers, session CRUD, preview rendering, key dispatch, layout,
help bars, dialog wiring, persistence) that are coupled only
through shared struct fields, not through genuine behavioral
dependency. This makes the file untestable in its current form
(15% test-to-code ratio vs. 36-105% for already-decomposed
components), causes frequent merge conflicts when multiple
contributors touch it, and imposes a high cognitive load on
anyone modifying any part of the TUI.

### Why Now?

1. **Merge conflict friction.** Every feature, bugfix, and
   refactor that touches the TUI modifies home.go, creating
   constant serialization pressure on the team. Multiple
   concurrent branches (jump mode, remote sessions, perf
   follow-up, window tracking) all converge on this single file.

2. **Untestable in current form.** The 125-field `Home` struct
   requires extensive setup to instantiate, making unit tests
   impractical. Current home_test.go covers 58 test functions
   across 1,681 lines -- roughly 15% of the implementation.
   Components that have been extracted (analytics_panel,
   settings_panel, newdialog) show 90-105% test ratios,
   demonstrating what decomposition enables.

3. **Cognitive load barrier.** New contributors face an 11K-line
   file with no visible seams between rendering, input handling,
   background concurrency, and persistence. Understanding one
   subsystem requires scrolling past all others.

4. **Feature velocity ceiling.** Adding preview modes, new dialog
   types, notification behaviors, or layout variants requires
   modifying the monolith, even when the change is logically
   isolated. The preview pane alone is ~1,300 lines interleaved
   with the rest of the model.

### Current State

**The monolith.** `home.go` contains everything that makes the
TUI work:

| Domain | Lines | Description |
|--------|-------|-------------|
| Struct, types, constants | ~570 | 125 fields, 28 message types, layout/timing constants |
| Constructor + Init | ~277 | `NewHomeWithProfileAndMode`, pipe manager, hook watcher, pool setup |
| State management | ~540 | Preserve/restore across reloads, flat item rebuild, viewport sync |
| Tick + cache | ~330 | Tick handler, preview cache expiry, analytics cache pruning |
| Preview + analytics fetch | ~295 | Async preview fetching, debouncing, analytics parsing |
| Background workers | ~605 | `statusWorker`, `logWorker`, `backgroundStatusUpdate`, notification sync |
| `Update()` message dispatch | ~1,261 | Giant switch on 28+ message types |
| Key handlers (modal) | ~409 | Search, global search, new dialog, notes editor, jump mode |
| `handleMainKey` | ~874 | All non-modal keyboard bindings |
| Confirm dialog + quit | ~224 | Confirm dialog dispatch, quit flow, shutdown |
| Dialog key handlers | ~281 | MCP, skill, group, fork dialog wiring |
| Persistence | ~224 | Save/load instances, groups, UI state |
| Session CRUD | ~759 | Create, fork, delete, close, restart, attach, remote sessions |
| View() + layout | ~1,030 | Header, filter bar, banners, layout modes, column splits |
| Help bars | ~616 | 5 responsive help bar tiers |
| Session list rendering | ~700 | Item rendering for sessions, groups, windows, remote items |
| Animation states | ~294 | Launch, MCP loading, forking spinners |
| Preview pane rendering | ~1,300 | Session info card, preview pane, notes section, group preview |
| Clipboard + output | ~261 | Copy, send-to-session, worktree finish |

**What has been decomposed already.** 14 components live in
their own files within `internal/ui/`:

- `search.go` (292 lines) - Local session search overlay
- `global_search.go` (687 lines) - Cross-conversation search
- `newdialog.go` (1,369 lines) - Session creation dialog
- `forkdialog.go` (433 lines) - Fork session dialog
- `confirm_dialog.go` (451 lines) - Destructive action confirmation
- `group_dialog.go` (404 lines) - Group management dialog
- `mcp_dialog.go` (980 lines) - MCP server management
- `skill_dialog.go` (548 lines) - Project skills management
- `setup_wizard.go` (509 lines) - First-run setup
- `settings_panel.go` (874 lines) - Settings editor
- `analytics_panel.go` (576 lines) - Analytics display
- `gemini_model_dialog.go` (243 lines) - Gemini model selection
- `session_picker_dialog.go` (193 lines) - Session picker
- `worktree_finish_dialog.go` (411 lines) - Worktree merge/cleanup

These components follow a consistent pattern: own struct, own
`View()` method, own key handling, `IsVisible()`/`Show()`/`Hide()`
lifecycle. However, the wiring (when to show/hide, how to pass
data back) still lives in home.go's `Update()` and key handlers.

**The coupling pattern.** Decomposed components are instantiated
as fields on `Home` and their `View()` is called from Home's
`View()`. Key events are dispatched through Home's `Update()`
to the appropriate `handle*Key()` method. This pattern works
for modal dialogs (one visible at a time), but non-modal
subsystems like background workers, preview rendering, and the
session list have deeper coupling through shared Home fields
(mutex-protected caches, instance slices, animation maps).

### Success Vision

The TUI is composed of focused modules where each module owns
its state, handles its own messages, and can be tested in
isolation. Adding a new preview mode, notification behavior, or
layout variant does not require modifying a central file.
Background worker orchestration is separated from UI rendering.
The Home model acts as a thin coordinator that wires modules
together rather than implementing all behavior. Merge conflicts
from concurrent feature work are rare because changes land in
different files. Test coverage for TUI logic approaches parity
with the already-decomposed components.

---

## Stakeholders

### Who is affected?

| Stakeholder | Needs | Impact |
|-------------|-------|--------|
| Agent Deck contributors | Ability to modify TUI without understanding entire model; reduced merge conflicts | High - every TUI change requires navigating the monolith |
| AI coding agents (Claude, etc.) | Ability to reason about focused modules within context limits | High - 11K-line file often exceeds context windows |
| End users (indirectly) | Faster feature delivery, fewer regressions | Medium - decomposition enables better testing |

### Who has context?

- **Bill (maintainer)**: Full knowledge of Home model evolution, performance optimization history, and field interdependencies
- **Contributors (AlanRezende, others)**: Experience with concurrent branch conflicts against home.go

---

## Scope Boundaries

_Refine as understanding grows. These are starting points,
not commitments._

### Likely In Scope
- Identifying natural seam lines within home.go for extraction
- Extracting rendering subsystems (preview pane, session list, help bars, layout)
- Extracting background worker orchestration into its own module
- Extracting key dispatch / input handling into focused handlers
- Extracting session CRUD operations
- Defining the coordinator interface that Home becomes after extraction
- Maintaining existing decomposition pattern (own struct, own View, IsVisible lifecycle)

### Likely Out of Scope
- Rewriting the Bubble Tea architecture (stay within tea.Model pattern)
- Changing the external behavior or UX of the TUI
- Refactoring already-decomposed components (dialogs, panels)
- Performance optimization (this effort is about structure, not speed)
- Splitting into separate Go packages (stay in `internal/ui` package initially)

### Unknown / To Investigate
- Which shared Home fields represent genuine cross-cutting state vs. incidental coupling
- Whether the 28 message types should be consolidated or further specialized
- How deep the mutex coupling goes between background workers and render path
- Whether an event bus / message mediator pattern would simplify Update() dispatch
- Optimal extraction order to minimize intermediate breakage

---

## Scope Coverage

_Dashboard view: what's been addressed by slices
vs what's still open._

| Capability | Status | Resolution |
|------------|--------|------------|
| ST-001: Identify decomposition seams | draft | -- |
| ST-002: Extract preview pane rendering | draft | -- |
| ST-003: Extract session list rendering | draft | -- |
| ST-004: Extract help bar rendering | draft | -- |
| ST-005: Extract background worker orchestration | draft | -- |
| ST-006: Extract session CRUD operations | draft | -- |
| ST-007: Extract key dispatch / input routing | draft | -- |
| ST-008: Define coordinator interface for Home | draft | -- |

**Status values:**
- `draft` / `refined` / `ready` -- Still exploring
- `in-slice` -- Slice underway
- `completed` -- Slice shipped
- `deferred` -- Not pursuing now

---

## Item Status Values

**Stories and Requirements:**
- `draft` - Initial capture, needs refinement
- `refined` - Discussed and clarified
- `ready` - Ready for slice or implementation
- `in-slice` - Spawned to a slice
- `completed` - Work finished

**Threads:**
- `Investigating` - Active research
- `Blocked` - Waiting on external input
- `Ready to resolve` - Answer known, needs docs
- `Resolved` - Moved to Resolved Threads section

---

## Stories

_User stories discovered during effort._

### ST-001: Identify decomposition seams

**Status:** `draft`

**As a** contributor,
**I want to** see a clear map of which Home fields and methods belong to which logical domain,
**So that** extraction can proceed along natural boundaries without breaking cross-cutting behavior.

**Acceptance Criteria:**
- [ ] Every Home struct field is classified by domain
- [ ] Method-to-field dependency graph identifies clusters
- [ ] Proposed extraction order documented with rationale

**Notes:**
- The 125 fields fall into roughly 10 categories: dimensions, components, hotkeys, analytics cache, state flags, preview cache, background workers, notifications, animations, and remote sessions
- Mutex-protected fields indicate cross-goroutine boundaries that must be preserved

### ST-002: Extract preview pane rendering

**Status:** `draft`

**As a** contributor,
**I want** the preview pane (session info card, preview content, notes, group preview) to be a self-contained module,
**So that** adding preview modes or modifying preview layout doesn't require editing the central Home model.

**Acceptance Criteria:**
- [ ] ~1,300 lines of preview rendering extracted to own file/struct
- [ ] Preview cache and debouncing logic co-located with rendering
- [ ] Existing tests pass without modification
- [ ] New unit tests cover preview rendering in isolation

**Notes:**
- Lines 9290-10590 are the primary target
- Preview cache fields (previewCache, previewCacheTime, previewCacheMu, previewFetchingID, pendingPreviewKey, previewDebounceMu) form a natural cluster
- Also includes renderSessionInfoCard, renderNotesSection, renderGroupPreview

### ST-003: Extract session list rendering

**Status:** `draft`

**As a** contributor,
**I want** the session list (items, groups, windows, remote items) to be a self-contained rendering module,
**So that** adding new item types or modifying list appearance is localized.

**Acceptance Criteria:**
- [ ] ~700 lines of session list rendering extracted
- [ ] renderItem, renderGroupItem, renderSessionItem, renderWindowItem, renderRemoteGroupItem, renderRemoteSessionItem co-located
- [ ] Existing tests pass

**Notes:**
- Lines 8296-8996 are the primary target
- These methods depend on snapshot data (sessionRenderSnapshot) and animation state

### ST-004: Extract help bar rendering

**Status:** `draft`

**As a** contributor,
**I want** the help bar (5 responsive tiers) to be a self-contained rendering module,
**So that** modifying help text or adding tiers is isolated.

**Acceptance Criteria:**
- [ ] ~616 lines of help bar rendering extracted
- [ ] All 5 tiers (tiny, minimal, compact, full, base) co-located
- [ ] Existing tests pass

**Notes:**
- Lines 7680-8296 are the primary target
- These methods read hotkey configuration but don't modify state

### ST-005: Extract background worker orchestration

**Status:** `draft`

**As a** contributor,
**I want** background workers (statusWorker, logWorker, backgroundStatusUpdate, notification sync) to be a self-contained module,
**So that** concurrency behavior can be tested and modified independently of the UI.

**Acceptance Criteria:**
- [ ] ~605 lines of background worker logic extracted
- [ ] Clear interface for workers to read instance state and write status updates
- [ ] Mutex boundaries preserved correctly
- [ ] Notification sync included

**Notes:**
- Lines 2015-2620 are the primary target
- This is the most complex extraction due to mutex-protected shared state
- Workers access: instances (RLock), hookWatcher, clearOnCompactSent, analyticsCache, lastPersistedStatus, notificationManager, boundKeys
- May require an interface or shared-state struct to decouple

### ST-006: Extract session CRUD operations

**Status:** `draft`

**As a** contributor,
**I want** session lifecycle operations (create, fork, delete, close, restart, attach, remote ops) to be grouped in a focused module,
**So that** adding new session operations doesn't require navigating the entire model.

**Acceptance Criteria:**
- [ ] ~759 lines of session CRUD logic extracted
- [ ] Create, fork, delete, close, restart, attach operations co-located
- [ ] Remote session operations included

**Notes:**
- Lines 5891-6650 are the primary target
- These methods produce tea.Cmd values and modify Home state (animation maps, instances)

### ST-007: Extract key dispatch / input routing

**Status:** `draft`

**As a** contributor,
**I want** key handling logic separated from the central Update() method,
**So that** adding or modifying keybindings is localized.

**Acceptance Criteria:**
- [ ] handleMainKey (~874 lines) factored into focused sub-handlers
- [ ] Dialog key handler wiring simplified
- [ ] Key normalization and hotkey logic co-located with dispatch

**Notes:**
- handleMainKey alone is 874 lines with a massive switch statement
- Dialog handlers (confirm, MCP, skill, group, fork, session picker, worktree finish) add ~500 more lines
- Already partially factored (handleSearchKey, handleJumpKey exist) but handleMainKey remains monolithic

### ST-008: Define coordinator interface for Home

**Status:** `draft`

**As a** contributor,
**I want** the Home struct to act as a thin coordinator that wires modules together,
**So that** the central model is small enough to understand at a glance.

**Acceptance Criteria:**
- [ ] Home struct fields reduced to module references and cross-cutting state only
- [ ] Update() primarily dispatches to module handlers
- [ ] View() primarily composes module views
- [ ] New features can be added by implementing a module interface

**Notes:**
- This is the end-state story, likely the last to be completed
- Depends on all other extractions

---

## Requirements

_Technical requirements discovered during effort._

### REQ-001: Preserve Bubble Tea contract

**Status:** `draft`
**Category:** Functional

**Requirement:**
All extracted modules must work within the standard Bubble Tea
`Init() / Update() / View()` lifecycle. The Home model must
remain the single `tea.Model` that the program runs.

**Acceptance Criteria:**
- [ ] `Home` implements `tea.Model`
- [ ] No extracted module independently runs as a `tea.Model` (they are sub-models)
- [ ] Message routing through `Update()` is preserved

### REQ-002: No behavioral regression

**Status:** `draft`
**Category:** Functional

**Requirement:**
Decomposition must not change any user-visible behavior. Every
keybinding, layout mode, animation, preview mode, and
notification must work identically after extraction.

**Acceptance Criteria:**
- [ ] All existing tests pass without modification (beyond import paths)
- [ ] Manual smoke test passes for core workflows

### REQ-003: Incremental extraction

**Status:** `draft`
**Category:** Process

**Requirement:**
Extraction must be incremental -- each slice ships a working
state. No big-bang rewrite where the monolith is replaced in
a single commit.

**Acceptance Criteria:**
- [ ] Each extraction slice is independently mergeable
- [ ] No slice leaves home.go in a broken intermediate state

---

## Open Threads

Active areas of investigation.

### TH-001: Shared state coupling depth

**Question:** How many Home fields are genuinely cross-cutting
(accessed by 3+ logical domains) vs. incidentally shared
(accessed by 1-2 domains)?

**Type:** Research

**Status:** Investigating

**Context:**
- The 125 fields likely cluster into domain-specific groups
- Mutex-protected fields (instancesMu, previewCacheMu,
  analyticsCacheMu, logActivityMu, etc.) indicate concurrent
  access boundaries
- Answering this determines whether extraction can use simple
  method-level moves or requires a shared-state interface

### TH-002: Extraction order

**Question:** What is the optimal order to extract domains so
that each step is independently shippable and maximizes
immediate value?

**Type:** Decision

**Status:** Investigating

**Context:**
- Rendering-only extractions (preview, session list, help bars)
  are lowest risk because they don't modify state
- Background workers are highest value but highest risk due
  to concurrency
- Key handlers are medium -- they produce tea.Cmd values that
  the coordinator must still return
- Suggestion: start with read-only rendering, then persistence,
  then CRUD, then workers, then key handlers, then coordinator

### TH-003: Sub-model vs. function extraction

**Question:** Should extracted domains become full Bubble Tea
sub-models (with their own Update/View) or simply become
methods on focused structs that Home orchestrates?

**Type:** Decision

**Status:** Investigating

**Context:**
- Existing decomposed dialogs use the sub-model pattern (own
  struct, own View, IsVisible lifecycle)
- Non-modal subsystems (session list, preview pane) don't
  have their own Update loop -- they're pure rendering
- Background workers don't fit the sub-model pattern at all
- May need a mixed approach: sub-models for interactive
  components, method groups for rendering, separate types
  for worker orchestration

---

## Resolved Threads

_(None yet.)_

---

## Current Understanding

### 2026-03-10 Initial Framing

**Key findings from codebase analysis:**

1. **The file is genuinely monolithic.** 10,851 lines, 125
   struct fields, 183 functions. Every commit in the last 100
   touches this file.

2. **Natural seams exist.** The code is organized into roughly
   18 logical domains (see Current State table) with clear line
   boundaries. These are not interleaved -- they're sequential
   blocks, which makes extraction mechanically straightforward.

3. **Decomposition pattern is proven.** The 14 already-extracted
   components demonstrate a working pattern. Components that
   were extracted show dramatically better test ratios (36-105%)
   compared to home.go (15%).

4. **Rendering is the safest extraction target.** The preview
   pane (~1,300 lines), session list (~700 lines), and help
   bars (~616 lines) are read-only -- they consume state but
   don't modify it. Extracting these 2,616 lines would cut the
   file by ~24% with minimal risk.

5. **Background workers are the highest-value target.** The
   ~605 lines of worker logic (statusWorker, logWorker,
   backgroundStatusUpdate) contain the most complex concurrency
   code. Extracting this would make the concurrent behavior
   independently testable.

6. **The Update() method is 1,261 lines.** It handles 28+
   message types in a single switch statement. Even after
   extracting rendering, this remains the largest single method
   and the primary source of merge conflicts.

---

## References

- `internal/ui/home.go` (10,851 lines) -- the monolith
- `internal/ui/home_test.go` (1,681 lines, 58 tests) -- current test coverage
- Already-decomposed components in `internal/ui/*.go` -- the target pattern
