# TUI Monolith Decomposition

Decompose `internal/ui/home.go` (10,851 lines) into focused,
testable modules while preserving all existing behavior.

## State

**Active** -- Problem framing complete, discovery in progress.

## Quick Links

- [Effort Details](effort.md) -- Problem space, stories,
  requirements
- [Checklist](checklist.md) -- Progress tracking
- [Decisions](decisions.md) -- Architectural decisions
- [Slices](slices.md) -- Delivery slices

## Stakeholders

- **Bill** -- Maintainer, primary context holder
- **Contributors** -- Affected by merge conflicts and
  cognitive load

## Summary

`home.go` contains the entire TUI model: 125 struct fields,
183 functions, 28 message types. It is touched by every commit
and is acknowledged as untestable in its current form. This
effort explores how to decompose it into focused modules that
follow the pattern already established by the 14 extracted
dialog/panel components in `internal/ui/`.
