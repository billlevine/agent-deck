# Slices: TUI Monolith

Slices of work identified from this effort. Candidates
are reviewed, then spawned as slices in
`.forge-context/slices/YYYYMM-{slug}/`.

---

## Summary

| Status | Count |
|--------|-------|
| Pending Review | 6 |
| Accepted | 0 |
| Spawned | 0 |
| Completed | 0 |
| **Total** | **6** |

---

## Pending Review

_Candidates under review. Once approved, move to
Accepted. From there, spawn via `/forge-work`._

### SL-001: Extract help bar rendering

**Status:** `draft`

**Summary:** Extract the 5-tier responsive help bar rendering (~616 lines) into a self-contained module, establishing the extraction pattern for subsequent rendering slices.

**Stories:** ST-004

**Acceptance Criteria:**
- [ ] Help bar rendering methods extracted to own file with focused struct
- [ ] All 5 tiers (tiny, minimal, compact, full, base) co-located in new module
- [ ] Home delegates to help bar module for rendering
- [ ] Existing tests pass without modification
- [ ] New unit tests cover help bar rendering in isolation

**Approach:** Move the help bar rendering methods (lines ~7680-8296) to a new `help_bar.go` file with a dedicated struct. The help bar reads hotkey configuration but does not modify state, making this a pure extraction with no mutation risk. Follow the established decomposition pattern (own struct, own View method). This is the smallest rendering domain and serves as the pathfinder extraction that validates the approach for ST-003 and ST-002.

**Blockers:** None

**Estimated Scope:** `Small`
**Priority:** `High`
**Depends on:** None

---

### SL-002: Extract session list rendering

**Status:** `draft`

**Summary:** Extract session list item rendering (~700 lines) into a self-contained module covering all item types (sessions, groups, windows, remote items).

**Stories:** ST-003

**Acceptance Criteria:**
- [ ] Session list rendering methods extracted to own file with focused struct
- [ ] renderItem, renderGroupItem, renderSessionItem, renderWindowItem, renderRemoteGroupItem, renderRemoteSessionItem co-located
- [ ] Snapshot data (sessionRenderSnapshot) and animation state passed via clear interface
- [ ] Home delegates to session list module for rendering
- [ ] Existing tests pass without modification
- [ ] New unit tests cover session list rendering in isolation

**Approach:** Move session list rendering methods (lines ~8296-8996) to a new `session_list_renderer.go` with a dedicated struct. These methods consume snapshot data and animation state -- define a clear read-only interface for the data they need. Follows the pattern established by SL-001.

**Blockers:** None

**Estimated Scope:** `Small`
**Priority:** `High`
**Depends on:** None (but benefits from SL-001 establishing the pattern)

---

### SL-003: Extract preview pane rendering

**Status:** `draft`

**Summary:** Extract the preview pane (~1,300 lines) including session info card, preview content, notes section, group preview, and the co-located preview cache/debounce logic into a self-contained module.

**Stories:** ST-002

**Acceptance Criteria:**
- [ ] Preview pane rendering extracted to own file with focused struct
- [ ] Preview cache and debouncing logic (previewCache, previewCacheTime, previewCacheMu, previewFetchingID, pendingPreviewKey, previewDebounceMu) co-located with rendering
- [ ] renderSessionInfoCard, renderNotesSection, renderGroupPreview co-located
- [ ] Home delegates to preview pane module for rendering and cache management
- [ ] Existing tests pass without modification
- [ ] New unit tests cover preview rendering in isolation

**Approach:** Move preview rendering methods (lines ~9290-10590) and the preview cache cluster of fields to a new `preview_pane.go` with a dedicated struct. Unlike the pure rendering extractions in SL-001 and SL-002, this module owns mutable state (preview cache with mutex). The cache fields form a tight, self-contained cluster that moves cleanly. Preview fetch/debounce logic (lines ~1920-2015) should also move into this module to keep the cache lifecycle co-located.

**Blockers:** None

**Estimated Scope:** `Medium`
**Priority:** `High`
**Depends on:** None (but benefits from SL-001 and SL-002 establishing the pattern)

---

### SL-004: Extract background worker orchestration

**Status:** `draft`

**Summary:** Extract background workers (statusWorker, logWorker, backgroundStatusUpdate, notification sync) into a self-contained module with clear concurrency boundaries.

**Stories:** ST-005

**Acceptance Criteria:**
- [ ] Background worker logic (~605 lines) extracted to own file with focused struct
- [ ] Clear interface defined for workers to read instance state and write status updates
- [ ] Mutex boundaries preserved and documented
- [ ] Notification sync included in extraction
- [ ] Existing tests pass without modification
- [ ] New unit tests cover worker orchestration in isolation, including concurrency behavior

**Approach:** Move worker methods (lines ~2015-2620) to a new `background_workers.go` with a dedicated struct that owns its concurrency state. Define an interface for the data workers need to read (instances, hook watcher state) and the updates they produce (status changes, log activity, notifications). This decouples the workers from direct Home field access. The shared-state coupling analysis from TH-001 will inform the interface design -- if the spike has not resolved TH-001 by the time this slice starts, the design phase should include that analysis scoped to worker fields.

**Blockers:** TH-001 (shared state coupling depth) partially blocks confident interface design; TH-003 (sub-model vs function) affects structural approach. Both can be resolved during this slice's design phase if not resolved earlier.

**Estimated Scope:** `Medium`
**Priority:** `Medium`
**Depends on:** None strictly, but recommend completing at least one rendering slice (SL-001, SL-002, or SL-003) first to establish extraction patterns and reduce Home file size before tackling the most complex extraction.

---

### SL-005: Extract session CRUD operations

**Status:** `draft`

**Summary:** Extract session lifecycle operations (create, fork, delete, close, restart, attach, remote ops) into a focused module that produces tea.Cmd values for the coordinator.

**Stories:** ST-006

**Acceptance Criteria:**
- [ ] Session CRUD logic (~759 lines) extracted to own file with focused struct
- [ ] Create, fork, delete, close, restart, attach operations co-located
- [ ] Remote session operations included
- [ ] Operations produce tea.Cmd values that Home returns to the Bubble Tea runtime
- [ ] Animation state transitions (launch, fork spinners) triggered via clear interface
- [ ] Existing tests pass without modification

**Approach:** Move session CRUD methods (lines ~5891-6650) to a new `session_ops.go` with a dedicated struct. These methods produce tea.Cmd values and modify Home state (animation maps, instances). Define an interface for the state mutations these operations need (add/remove instances, trigger animations) so the coordinator mediates state changes rather than the CRUD module reaching into Home fields directly.

**Blockers:** None

**Estimated Scope:** `Medium`
**Priority:** `Medium`
**Depends on:** None strictly, but benefits from rendering extractions reducing Home complexity first.

---

### SL-006: Extract key dispatch and input routing

**Status:** `draft`

**Summary:** Factor the monolithic handleMainKey (~874 lines) into focused sub-handlers and simplify dialog key handler wiring, so that adding or modifying keybindings is localized.

**Stories:** ST-007

**Acceptance Criteria:**
- [ ] handleMainKey factored into focused sub-handlers by domain (navigation, session actions, view modes, etc.)
- [ ] Dialog key handler wiring (confirm, MCP, skill, group, fork, session picker, worktree finish) simplified
- [ ] Key normalization and hotkey configuration co-located with dispatch logic
- [ ] Existing tests pass without modification

**Approach:** Factor handleMainKey's ~874-line switch statement into domain-specific handler methods. Group related keybindings by function: navigation keys, session action keys, view/layout keys, dialog trigger keys. The dialog wiring (~500 lines across confirm, MCP, skill, group, fork handlers) can be simplified by having each dialog own its key dispatch (extending the existing pattern where some dialogs already handle their own keys). This may not require a new file -- it could be a focused refactor within the existing key handling code, or it could extract to a `key_dispatch.go` depending on how cleanly the handlers separate.

**Blockers:** TH-003 (sub-model vs function approach) influences whether key handlers become methods on a dispatch struct or remain as functions. Can be resolved during this slice's design phase.

**Estimated Scope:** `Medium`
**Priority:** `Low`
**Depends on:** Recommend completing SL-004 (background workers) and SL-005 (session CRUD) first, as the key handlers dispatch to both worker commands and CRUD operations. Extracting those first gives the key handlers clear targets to delegate to.

---

## Accepted (Ready to Spawn)

_(None.)_

---

## Direct Issues

_Items addressed directly without formal slices._

| Issue | Items | Status | Notes |
|-------|-------|--------|-------|
| -- | ST-001 | Pending | Seam analysis spike (see below) |

**ST-001 as direct issue:** The seam identification work (classify
all 125 Home fields by domain, map method-to-field dependencies,
document extraction order) is a focused research deliverable that
produces a reference document rather than shipping code changes.
It partially resolves TH-001 and TH-002. Recommend handling as a
time-boxed spike (1-2 days) via direct GitHub issue rather than
formal slice overhead. The output feeds into all extraction slices.

**ST-008 deferred:** The coordinator interface story (ST-008)
depends on all other extractions completing. It will be revisited
as a slice candidate once SL-001 through SL-006 are underway and
the shape of the remaining Home struct is clearer. Creating a
candidate now would be over-detailing future work.

**When to use direct issues:**
- Bug fixes, patches, quick enhancements
- Small, well-understood work (< 2 days)
- No requirements/design phase needed

---

## Spawned

_Slices created from this effort._

| ID | Slice | Spawned | Status | Items | Link |
|----|-------|---------|--------|-------|------|

---

## Dependency Map

```
ST-001 (spike) -----> informs all slices
                      (not blocking, but beneficial)

SL-001 (help bars) --------\
SL-002 (session list) ------+-- establish extraction pattern
SL-003 (preview pane) -----/
         |
         v  (pattern established, Home smaller)
SL-004 (background workers) --- resolves TH-001, TH-003
SL-005 (session CRUD)
         |
         v  (stateful modules extracted)
SL-006 (key dispatch)
         |
         v  (all extractions done)
ST-008 (coordinator) --- future slice candidate
```

**Recommended execution order:**
1. ST-001 spike (direct issue, time-boxed)
2. SL-001, SL-002, SL-003 (rendering, parallelizable)
3. SL-004, SL-005 (stateful, after rendering proves pattern)
4. SL-006 (key dispatch, after targets extracted)
5. ST-008 (coordinator, after all extractions)

---

## Slice Lifecycle

| Status | What Happens |
|--------|--------------|
| **Draft** | Candidate identified, preparing for review |
| **Under Review** | Being reviewed |
| **Accepted** | Approved, ready to spawn |
| **Spawned** | Slice directory created, work begins |
| **In Progress** | Design/implementation underway |
| **Completed** | Slice shipped |

---

<!--
SLICE TEMPLATE - Copy to Pending Review section:

### SL-NNN: [Slice Name]

**Status:** `draft`

**Summary:** [One-line description]

**Stories:** ST-NNN, ST-NNN

**Acceptance Criteria:**
- [ ] [Criterion]
- [ ] [Criterion]

**Approach:** [How this will be solved]

**Blockers:** None

**Estimated Scope:** `Medium`
**Priority:** `Medium`
**Depends on:** None

---
-->
