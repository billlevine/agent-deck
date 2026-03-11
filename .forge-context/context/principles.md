# Engineering Principles

> Starter principles supplemented with project-specific conventions from CONTRIBUTING.md.
> Run `/forge-retro-note` to capture refinements as you work.

## KISS: Keep it simple

Prefer the simplest solution that works. Refactor toward simplicity. Small, focused components over large, complex ones.

## Do one thing and do it well

Components with limited scope are easier to design, test, and maintain. Modular designs lead to cleaner systems.

## Less is more

Do the least you can to get the job done. You can always do more later. Avoid unnecessary work that may be thrown away.

## Consistency is key

Reuse well-established idioms. Reduce the learning curve for others. When approaches differ, converge on one.

## Good enough is not good enough

Small inefficiencies multiply. Don't poll when you can subscribe. Cache efficiently. Minimize duplication. Take pride in optimal solutions.

## Inform intrinsically

Users learn best in context. Surface knowledge when users are primed with what they are trying to do, not in docs they won't read.

## Project-Specific Conventions

- **Build:** `make build`, `make test`, `make lint`, `make fmt`
- **Dev:** `make dev` (auto-reload with air) or `make run`
- **Commits:** Conventional commit format — `feat:`, `fix:`, `docs:`, `perf:`, `refactor:`, `chore:`, `test:`
- **Branches:** `feature/`, `fix/`, `perf/`, `docs/`, `refactor/` prefixes
- **Go version:** 1.24+
- **Dependencies:** tmux, Make
