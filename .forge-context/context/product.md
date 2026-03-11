# Product

Agent Deck is a terminal-based command center for managing multiple AI coding agent sessions. Built in Go 1.24+, it provides a TUI (Bubble Tea / Lip Gloss) for monitoring, switching between, and organizing sessions for Claude Code, OpenCode, and other AI agents.

Key capabilities:
- Session lifecycle management (create, fork, stop, restart, delete)
- MCP server pooling and attachment
- Git worktree-based isolation
- Group and profile organization
- Conductor for automated session orchestration
- Messaging bridges (Slack, Telegram)
- Web push notifications

Runs on macOS, Linux, and WSL. Distributed as a single binary via GitHub releases and an install script.
