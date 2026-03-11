# Components

| Component | Path | Description |
|-----------|------|-------------|
| CLI entrypoint | `cmd/agent-deck/` | Main binary, argument parsing |
| TUI | `internal/ui/` | Bubble Tea interface, views, keybindings |
| Session | `internal/session/` | Session lifecycle, state management |
| Tmux | `internal/tmux/` | tmux integration layer |
| MCP Pool | `internal/mcppool/` | MCP server pooling and sharing |
| Conductor | `internal/conductor/` | Automated session orchestration |
| Git | `internal/git/` | Git operations, worktree management |
| State DB | `internal/statedb/` | Persistent state storage |
| Profile | `internal/profile/` | Profile management |
| Send | `internal/send/` | Messaging bridges (Slack, Telegram) |
| Web | `internal/web/` | Web push notifications |
| Clipboard | `internal/clipboard/` | Clipboard integration |
| Docker | `internal/docker/` | Container support |
| Logging | `internal/logging/` | Structured logging |
| Platform | `internal/platform/` | OS-specific abstractions |
| Update | `internal/update/` | Self-update mechanism |
| Skills | `skills/` | Claude Code skill definitions |
| Tests | `tests/` | Integration tests |
| Sandbox | `sandbox/` | Sandbox/testing environment |
