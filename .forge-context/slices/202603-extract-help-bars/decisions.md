# Decision Log: Extract Help Bar Rendering

Decisions recorded in ADR format. These are
slice-level decisions made during requirements and
design phases.

---

## Decisions

## ADR-001: Snapshot Struct for Data Passing

**Date:** 2026-03-10
**Status:** Accepted
**Deciders:** Bill

### Context
The help bar methods read ~10 Home fields. We need a
mechanism to pass this data to the extracted HelpBar
without coupling it to Home.

### Decision
Create a `HelpBarState` snapshot struct populated by Home
each render cycle. HelpBar.View() receives this struct and
renders purely from it.

### Consequences

**Positive:**
- Zero coupling to Home -- pure rendering function
- Easy to test (construct struct literals, no Home needed)
- Eliminates reloadMu lock inside rendering

**Negative:**
- Small per-frame allocation (~120 bytes, negligible)
- New Home state used by help bar must update snapshot too

---

## ADR-002: CursorItemInfo Abstraction

**Date:** 2026-03-10
**Status:** Accepted
**Deciders:** Bill

### Context
The help bar checks session type, tool compatibility, fork
capability, sandbox status, and notes visibility config.
Some involve side effects (LoadUserConfig does file I/O).

### Decision
Create a `cursorItemInfo` struct that pre-resolves all
checks. Help bar never touches session.Item or
session.Instance directly.

### Consequences

**Positive:**
- Rendering is pure -- no I/O, no method calls on session
- LoadUserConfig called once per render instead of twice

**Negative:**
- New session capability checks require updating both
  cursorItemInfo and buildHelpBarState

---

<!--
ADR TEMPLATE - Copy below when adding a decision:

## ADR-NNN: [Title]

**Date:** YYYY-MM-DD
**Status:** Proposed | Accepted | Deprecated | Superseded by ADR-NNN
**Deciders:** person1, person2

### Context
What is the issue motivating this decision?

### Decision
What are we proposing and/or doing?

### Consequences

**Positive:**
- [Benefit]

**Negative:**
- [Trade-off or risk]

**Neutral:**
- [Other effects]

---
-->
