# Requirements: Extract Help Bar Rendering

## Summary

Extract the 5-tier responsive help bar rendering (~616 lines) from
`internal/ui/home.go` into a self-contained module, establishing the
extraction pattern for subsequent rendering slices in the TUI Monolith
initiative.

## Success Criteria

- [ ] Help bar rendering methods extracted to own file with focused struct
- [ ] All 5 tiers (tiny, minimal, compact, full, base) co-located in new module
- [ ] Home delegates to help bar module for rendering
- [ ] Existing tests pass without modification
- [ ] New unit tests cover help bar rendering in isolation

## Scope

### In Scope

- Move help bar rendering methods (lines ~7680-8296) to a new `help_bar.go`
- Create a dedicated struct for help bar state/config
- Home delegates to the help bar module's View/Render method
- Unit tests for the extracted module

### Out of Scope

- Changing help bar UX or adding new tiers
- Modifying hotkey configuration system
- Extracting other rendering domains (preview pane, session list)
- Refactoring the help bar content itself

## Affected Components

| Component | Impact | Reviewer |
|-----------|--------|----------|
| `internal/ui/home.go` | ~616 lines removed | Bill |
| `internal/ui/help_bar.go` | New file | Bill |
| `internal/ui/home_test.go` | May need import updates | Bill |

## Approach

### High-Level Strategy

Move the help bar rendering methods from home.go to a new `help_bar.go`
file with a dedicated struct. The help bar reads hotkey configuration and
layout dimensions but does not modify state, making this a pure extraction
with no mutation risk. Follow the established decomposition pattern used by
the 14 already-extracted components (own struct, own View method).

This is the smallest rendering domain (~616 lines) and serves as the
pathfinder extraction that validates the approach for subsequent slices
(session list, preview pane).

### Key Technical Decisions

#### Decision: Same package vs new package
- **Options:** Keep in `internal/ui` package, create `internal/ui/helpbar` sub-package
- **Chosen:** Keep in `internal/ui` package
- **Rationale:** Consistent with existing decomposed components (search.go,
  newdialog.go, etc.) which all stay in the `ui` package. Avoids export
  ceremony and circular dependency risk.

### Risks and Mitigations

- **Risk:** Help bar methods reference Home fields that aren't obvious from method signatures
  **Mitigation:** Map all field dependencies before extracting; pass needed data via parameters or a read-only interface

## Open Questions

_(None — this is a well-understood, low-risk extraction.)_

---

## Source

**Effort:** TUI Monolith (`efforts/202603-tui-monolith`)
**Stories:** ST-004
**Candidate:** SL-001
