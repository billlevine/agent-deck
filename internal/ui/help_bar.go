package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// helpBarState holds all data needed to render the help bar.
// Populated by Home from its fields each render cycle.
type helpBarState struct {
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
	IsGroup        bool
	IsSession      bool
	CanFork        bool
	IsClaudeCompat bool
	IsGemini       bool
	IsSandboxed    bool
	ShowNotes      bool
}

// helpBar renders context-aware keyboard shortcuts,
// adapting to terminal width across four tiers.
type helpBar struct{}

// newHelpBar creates a new helpBar renderer.
func newHelpBar() *helpBar {
	return &helpBar{}
}

// View renders context-aware keyboard shortcuts, adapting to terminal width.
func (hb *helpBar) View(state helpBarState) string {
	switch {
	case state.Width < layoutBreakpointSingle:
		return hb.viewTiny(state)
	case state.Width < 70:
		return hb.viewMinimal(state)
	case state.Width < 100:
		return hb.viewCompact(state)
	default:
		return hb.viewFull(state)
	}
}

// viewTiny renders minimal help for very narrow terminals (<50 cols).
func (hb *helpBar) viewTiny(state helpBarState) string {
	borderStyle := lipgloss.NewStyle().Foreground(ColorBorder)
	border := borderStyle.Render(strings.Repeat("─", max(0, state.Width)))

	hintStyle := lipgloss.NewStyle().Foreground(ColorComment)
	helpKey := actionHotkey(state.Hotkeys, hotkeyHelp)
	var hint string
	if state.JumpMode {
		hint = lipgloss.NewStyle().Foreground(ColorYellow).Bold(true).Render("Jump: a-z/esc")
	} else {
		hintText := "Help key unbound"
		if helpKey != "" {
			hintText = helpKey + " for help"
		}
		hint = hintStyle.Render(hintText)
	}

	// Center the hint
	padding := (state.Width - lipgloss.Width(hint)) / 2
	if padding < 0 {
		padding = 0
	}
	content := strings.Repeat(" ", padding) + hint

	raw := lipgloss.JoinVertical(lipgloss.Left, border, content)
	return lipgloss.NewStyle().MaxWidth(state.Width).Render(raw)
}

// viewMinimal renders keys-only help for narrow terminals (50-69 cols).
func (hb *helpBar) viewMinimal(state helpBarState) string {
	borderStyle := lipgloss.NewStyle().Foreground(ColorBorder)
	border := borderStyle.Render(strings.Repeat("─", max(0, state.Width)))

	keyStyle := lipgloss.NewStyle().
		Foreground(ColorBg).
		Background(ColorAccent).
		Bold(true)
	sepStyle := lipgloss.NewStyle().Foreground(ColorBorder)
	sep := sepStyle.Render(" │ ")
	renderKeys := func(keys ...string) string {
		parts := make([]string, 0, len(keys))
		for _, key := range keys {
			if strings.TrimSpace(key) == "" {
				continue
			}
			parts = append(parts, keyStyle.Render(key))
		}
		return strings.Join(parts, " ")
	}

	// Context-specific keys (left side)
	var contextKeys string
	newKey := actionHotkey(state.Hotkeys, hotkeyNewSession)
	quickKey := actionHotkey(state.Hotkeys, hotkeyQuickCreate)
	importKey := actionHotkey(state.Hotkeys, hotkeyImport)
	groupKey := actionHotkey(state.Hotkeys, hotkeyCreateGroup)
	restartKey := actionHotkey(state.Hotkeys, hotkeyRestart)
	forkKey := actionHotkey(state.Hotkeys, hotkeyQuickFork)
	mcpKey := actionHotkey(state.Hotkeys, hotkeyMCPManager)
	skillsKey := actionHotkey(state.Hotkeys, hotkeySkillsManager)
	notesKey := actionHotkey(state.Hotkeys, hotkeyEditNotes)
	if state.CursorItem != nil && !state.CursorItem.ShowNotes {
		notesKey = ""
	}
	if state.JumpMode {
		contextKeys = keyStyle.Render("a-z") + " " + keyStyle.Render("esc")
		if state.JumpBuffer != "" {
			bufStyle := lipgloss.NewStyle().Foreground(ColorYellow).Bold(true)
			contextKeys = bufStyle.Render(state.JumpBuffer+"…") + " " + contextKeys
		}
	} else if state.CursorItem == nil {
		contextKeys = renderKeys(newKey, quickKey, importKey, groupKey)
	} else if state.CursorItem.IsGroup {
		contextKeys = renderKeys("⏎", newKey, quickKey, groupKey)
	} else {
		contextKeys = renderKeys("⏎", newKey, quickKey, restartKey)
		if state.CursorItem.CanFork {
			forkRendered := renderKeys(forkKey)
			if forkRendered != "" {
				contextKeys += " " + forkRendered
			}
		}
		if state.CursorItem.IsClaudeCompat || state.CursorItem.IsGemini {
			mcpRendered := renderKeys(mcpKey)
			if mcpRendered != "" {
				contextKeys += " " + mcpRendered
			}
		}
		if state.CursorItem.IsClaudeCompat {
			skillsRendered := renderKeys(skillsKey)
			if skillsRendered != "" {
				contextKeys += " " + skillsRendered
			}
		}
		notesRendered := renderKeys(notesKey)
		if notesRendered != "" {
			contextKeys += " " + notesRendered
		}
	}

	// Global keys (right side)
	globalStyle := lipgloss.NewStyle().Foreground(ColorComment)
	globalParts := []string{globalStyle.Render("↑↓")}
	if key := actionHotkey(state.Hotkeys, hotkeySearch); key != "" {
		globalParts = append(globalParts, globalStyle.Render(key))
	}
	if key := actionHotkey(state.Hotkeys, hotkeySettings); key != "" {
		globalParts = append(globalParts, globalStyle.Render(key))
	}
	if key := actionHotkey(state.Hotkeys, hotkeyHelp); key != "" {
		globalParts = append(globalParts, globalStyle.Render(key))
	}
	if key := actionHotkey(state.Hotkeys, hotkeyQuit); key != "" {
		globalParts = append(globalParts, globalStyle.Render(key))
	}
	globalKeys := strings.Join(globalParts, " ")
	if contextKeys == "" {
		contextKeys = globalStyle.Render("No actions bound")
	}

	// Calculate padding
	leftPart := contextKeys
	rightPart := globalKeys
	padding := state.Width - lipgloss.Width(leftPart) - lipgloss.Width(rightPart) - 4
	if padding < 2 {
		// Content too wide for one line -- drop right part to avoid overflow
		padding = 2
		rightPart = ""
	}

	content := leftPart + sep + strings.Repeat(" ", padding) + rightPart
	if rightPart == "" {
		content = leftPart
	}

	raw := lipgloss.JoinVertical(lipgloss.Left, border, content)
	return lipgloss.NewStyle().MaxWidth(state.Width).Render(raw)
}

// viewCompact renders abbreviated help for medium terminals (70-99 cols).
func (hb *helpBar) viewCompact(state helpBarState) string {
	borderStyle := lipgloss.NewStyle().Foreground(ColorBorder)
	border := borderStyle.Render(strings.Repeat("─", max(0, state.Width)))

	sepStyle := lipgloss.NewStyle().Foreground(ColorBorder)
	sep := sepStyle.Render(" │ ")
	newQuickKey := joinHotkeyLabels(actionHotkey(state.Hotkeys, hotkeyNewSession), actionHotkey(state.Hotkeys, hotkeyQuickCreate))

	// Abbreviated key+short desc
	var contextHints []string
	if state.CursorItem == nil {
		if newQuickKey != "" {
			contextHints = append(contextHints, hb.helpKeyShort(newQuickKey, "New"))
		}
		if key := actionHotkey(state.Hotkeys, hotkeyImport); key != "" {
			contextHints = append(contextHints, hb.helpKeyShort(key, "Import"))
		}
	} else if state.CursorItem.IsGroup {
		contextHints = append(contextHints, hb.helpKeyShort("⏎", "Toggle"))
		if newQuickKey != "" {
			contextHints = append(contextHints, hb.helpKeyShort(newQuickKey, "New"))
		}
	} else {
		contextHints = append(contextHints, hb.helpKeyShort("⏎", "Attach"))
		if newQuickKey != "" {
			contextHints = append(contextHints, hb.helpKeyShort(newQuickKey, "New"))
		}
		if key := actionHotkey(state.Hotkeys, hotkeyRestart); key != "" {
			contextHints = append(contextHints, hb.helpKeyShort(key, "Restart"))
		}
		if state.CursorItem.CanFork {
			if key := actionHotkey(state.Hotkeys, hotkeyQuickFork); key != "" {
				contextHints = append(contextHints, hb.helpKeyShort(key, "Fork"))
			}
		}
		if state.CursorItem.IsClaudeCompat || state.CursorItem.IsGemini {
			if key := actionHotkey(state.Hotkeys, hotkeyMCPManager); key != "" {
				contextHints = append(contextHints, hb.helpKeyShort(key, "MCP"))
			}
			if key := actionHotkey(state.Hotkeys, hotkeyTogglePreview); key != "" {
				contextHints = append(contextHints, hb.helpKeyShort(key, hb.previewModeShort(state)))
			}
		}
		if state.CursorItem.IsClaudeCompat {
			if key := actionHotkey(state.Hotkeys, hotkeySkillsManager); key != "" {
				contextHints = append(contextHints, hb.helpKeyShort(key, "Skills"))
			}
		}
		if key := actionHotkey(state.Hotkeys, hotkeyCopyOutput); key != "" {
			contextHints = append(contextHints, hb.helpKeyShort(key, "Copy"))
		}
		if key := actionHotkey(state.Hotkeys, hotkeySendOutput); key != "" {
			contextHints = append(contextHints, hb.helpKeyShort(key, "Send"))
		}
		// Compact tier always shows Notes key (no ShowNotes gating)
		if key := actionHotkey(state.Hotkeys, hotkeyEditNotes); key != "" {
			contextHints = append(contextHints, hb.helpKeyShort(key, "Notes"))
		}
	}

	// Show undo hint when undo stack is non-empty
	if state.UndoDepth > 0 {
		if key := actionHotkey(state.Hotkeys, hotkeyUndoDelete); key != "" {
			contextHints = append(contextHints, hb.helpKeyShort(key, "Undo"))
		}
	}

	// Jump mode overrides all context hints
	if state.JumpMode {
		contextHints = []string{
			hb.helpKeyShort("a-z", "Hint"),
			hb.helpKeyShort("esc", "Cancel"),
		}
		if state.JumpBuffer != "" {
			bufStyle := lipgloss.NewStyle().Foreground(ColorYellow).Bold(true)
			contextHints = append([]string{bufStyle.Render(state.JumpBuffer + "…")}, contextHints...)
		}
	}

	// Global hints (abbreviated)
	globalStyle := lipgloss.NewStyle().Foreground(ColorComment)
	globalParts := []string{globalStyle.Render("↑↓ Nav")}
	if key := actionHotkey(state.Hotkeys, hotkeySearch); key != "" {
		globalParts = append(globalParts, globalStyle.Render(key))
	}
	if key := actionHotkey(state.Hotkeys, hotkeySettings); key != "" {
		globalParts = append(globalParts, globalStyle.Render(key))
	}
	if key := actionHotkey(state.Hotkeys, hotkeyHelp); key != "" {
		globalParts = append(globalParts, globalStyle.Render(key))
	}
	if key := actionHotkey(state.Hotkeys, hotkeyQuit); key != "" {
		globalParts = append(globalParts, globalStyle.Render(key))
	}
	globalHints := strings.Join(globalParts, " ")

	leftPart := strings.Join(contextHints, " ")
	rightPart := globalHints
	padding := state.Width - lipgloss.Width(leftPart) - lipgloss.Width(rightPart) - 4
	if padding < 2 {
		// Content too wide for one line -- drop right part to avoid overflow
		padding = 2
		rightPart = ""
	}

	content := leftPart + sep + strings.Repeat(" ", padding) + rightPart

	raw := lipgloss.JoinVertical(lipgloss.Left, border, content)
	return lipgloss.NewStyle().MaxWidth(state.Width).Render(raw)
}

// viewFull renders context-aware keyboard shortcuts with visual grouping (100+ cols).
func (hb *helpBar) viewFull(state helpBarState) string {
	// Separator style for grouping related actions
	sepStyle := lipgloss.NewStyle().Foreground(ColorBorder)
	sep := sepStyle.Render(" │ ")
	newQuickKey := joinHotkeyLabels(actionHotkey(state.Hotkeys, hotkeyNewSession), actionHotkey(state.Hotkeys, hotkeyQuickCreate))
	renameKey := actionHotkey(state.Hotkeys, hotkeyRename)
	restartKey := actionHotkey(state.Hotkeys, hotkeyRestart)
	deleteKey := actionHotkey(state.Hotkeys, hotkeyDelete)
	closeKey := actionHotkey(state.Hotkeys, hotkeyCloseSession)
	groupKey := actionHotkey(state.Hotkeys, hotkeyCreateGroup)
	moveKey := actionHotkey(state.Hotkeys, hotkeyMoveToGroup)
	mcpKey := actionHotkey(state.Hotkeys, hotkeyMCPManager)
	skillsKey := actionHotkey(state.Hotkeys, hotkeySkillsManager)
	previewKey := actionHotkey(state.Hotkeys, hotkeyTogglePreview)
	forkKeys := joinHotkeyLabels(actionHotkey(state.Hotkeys, hotkeyQuickFork), actionHotkey(state.Hotkeys, hotkeyForkWithOptions))
	copyKey := actionHotkey(state.Hotkeys, hotkeyCopyOutput)
	sendKey := actionHotkey(state.Hotkeys, hotkeySendOutput)
	execShellKey := actionHotkey(state.Hotkeys, hotkeyExecShell)
	notesKey := actionHotkey(state.Hotkeys, hotkeyEditNotes)
	if state.CursorItem != nil && !state.CursorItem.ShowNotes {
		notesKey = ""
	}
	undoKey := actionHotkey(state.Hotkeys, hotkeyUndoDelete)

	// Determine context-specific hints grouped by action type
	var primaryHints []string   // Main actions (attach, toggle, etc.)
	var secondaryHints []string // Edit actions (rename, move, delete)
	var contextTitle string

	if state.CursorItem == nil {
		contextTitle = "Empty"
		if newQuickKey != "" {
			primaryHints = append(primaryHints, hb.helpKey(newQuickKey, "New/Quick"))
		}
		if key := actionHotkey(state.Hotkeys, hotkeyImport); key != "" {
			primaryHints = append(primaryHints, hb.helpKey(key, "Import"))
		}
		if groupKey != "" {
			primaryHints = append(primaryHints, hb.helpKey(groupKey, "Group"))
		}
	} else if state.CursorItem.IsGroup {
		contextTitle = "Group"
		primaryHints = append(primaryHints, hb.helpKey("Tab", "Toggle"))
		if newQuickKey != "" {
			primaryHints = append(primaryHints, hb.helpKey(newQuickKey, "New/Quick"))
		}
		if groupKey != "" {
			primaryHints = append(primaryHints, hb.helpKey(groupKey, "Group"))
		}
		if renameKey != "" {
			secondaryHints = append(secondaryHints, hb.helpKey(renameKey, "Rename"))
		}
		if deleteKey != "" {
			secondaryHints = append(secondaryHints, hb.helpKey(deleteKey, "Delete"))
		}
	} else {
		contextTitle = "Session"
		primaryHints = append(primaryHints, hb.helpKey("Enter", "Attach"))
		if newQuickKey != "" {
			primaryHints = append(primaryHints, hb.helpKey(newQuickKey, "New/Quick"))
		}
		if groupKey != "" {
			primaryHints = append(primaryHints, hb.helpKey(groupKey, "Group"))
		}
		if restartKey != "" {
			primaryHints = append(primaryHints, hb.helpKey(restartKey, "Restart"))
		}
		// Only show fork hints if session has a valid Claude session ID
		if state.CursorItem.CanFork {
			if forkKeys != "" {
				primaryHints = append(primaryHints, hb.helpKey(forkKeys, "Fork"))
			}
		}
		// Show MCP Manager and preview mode toggle for Claude and Gemini sessions
		if state.CursorItem.IsClaudeCompat || state.CursorItem.IsGemini {
			if mcpKey != "" {
				primaryHints = append(primaryHints, hb.helpKey(mcpKey, "MCP"))
			}
			if previewKey != "" {
				primaryHints = append(primaryHints, hb.helpKey(previewKey, hb.previewModeShort(state)))
			}
		}
		if state.CursorItem.IsClaudeCompat {
			if skillsKey != "" {
				primaryHints = append(primaryHints, hb.helpKey(skillsKey, "Skills"))
			}
		}
		if state.CursorItem.IsSandboxed {
			if execShellKey != "" {
				primaryHints = append(primaryHints, hb.helpKey(execShellKey, "Exec"))
			}
		}
		if copyKey != "" {
			primaryHints = append(primaryHints, hb.helpKey(copyKey, "Copy"))
		}
		if sendKey != "" {
			primaryHints = append(primaryHints, hb.helpKey(sendKey, "Send"))
		}
		if notesKey != "" {
			primaryHints = append(primaryHints, hb.helpKey(notesKey, "Notes"))
		}
		if renameKey != "" {
			secondaryHints = append(secondaryHints, hb.helpKey(renameKey, "Rename"))
		}
		if moveKey != "" {
			secondaryHints = append(secondaryHints, hb.helpKey(moveKey, "Move"))
		}
		if deleteKey != "" {
			secondaryHints = append(secondaryHints, hb.helpKey(deleteKey, "Delete"))
		}
		if closeKey != "" {
			secondaryHints = append(secondaryHints, hb.helpKey(closeKey, "Close"))
		}
	}

	// Show undo hint when undo stack is non-empty
	if state.UndoDepth > 0 {
		if undoKey != "" {
			secondaryHints = append(secondaryHints, hb.helpKey(undoKey, "Undo"))
		}
	}

	// Jump mode overrides all context hints
	if state.JumpMode {
		contextTitle = "Jump"
		primaryHints = []string{
			hb.helpKey("a-z", "Type hint"),
			hb.helpKey("esc", "Cancel"),
		}
		if state.JumpBuffer != "" {
			bufStyle := lipgloss.NewStyle().Foreground(ColorYellow).Bold(true)
			primaryHints = append([]string{bufStyle.Render(state.JumpBuffer + "…")}, primaryHints...)
		}
		secondaryHints = nil
	}

	// Top border
	borderStyle := lipgloss.NewStyle().Foreground(ColorBorder)
	border := borderStyle.Render(strings.Repeat("─", max(0, state.Width)))

	// Context indicator with subtle styling
	ctxStyle := lipgloss.NewStyle().
		Foreground(ColorPurple).
		Bold(true)
	contextLabel := ctxStyle.Render(contextTitle + ":")

	// Build shortcuts line with visual grouping
	var shortcutsLine string
	shortcutsLine = strings.Join(primaryHints, " ")
	if len(secondaryHints) > 0 {
		shortcutsLine += sep + strings.Join(secondaryHints, " ")
	}

	// Reload indicator
	var reloadIndicator string
	if state.IsReloading {
		reloadStyle := lipgloss.NewStyle().
			Foreground(ColorYellow).
			Bold(true)
		reloadIndicator = reloadStyle.Render("⟳ Reloading...")
	}

	// Global shortcuts (right side) - more compact with separators
	globalStyle := lipgloss.NewStyle().Foreground(ColorComment)
	globalParts := []string{globalStyle.Render("↑↓ Nav")}
	if key := actionHotkey(state.Hotkeys, hotkeySearch); key != "" {
		globalParts = append(globalParts, globalStyle.Render(key+" Search"))
	}
	globalParts = append(globalParts, globalStyle.Render("G Global"))
	if key := actionHotkey(state.Hotkeys, hotkeySettings); key != "" {
		globalParts = append(globalParts, globalStyle.Render(key+" Settings"))
	}
	if key := actionHotkey(state.Hotkeys, hotkeyHelp); key != "" {
		globalParts = append(globalParts, globalStyle.Render(key+" Help"))
	}
	if key := actionHotkey(state.Hotkeys, hotkeyQuit); key != "" {
		globalParts = append(globalParts, globalStyle.Render(key+" Quit"))
	}
	globalHints := strings.Join(globalParts, sep)

	// Calculate spacing between left (context) and right (global) portions
	leftPart := contextLabel + " " + shortcutsLine
	if reloadIndicator != "" {
		leftPart = reloadIndicator + sep + leftPart
	}
	rightPart := globalHints
	padding := state.Width - lipgloss.Width(leftPart) - lipgloss.Width(rightPart) - spacingNormal
	if padding < spacingNormal {
		// Content too wide for one line -- drop right part to avoid overflow
		padding = spacingNormal
		rightPart = ""
	}

	helpContent := leftPart + strings.Repeat(" ", padding) + rightPart

	raw := lipgloss.JoinVertical(lipgloss.Left, border, helpContent)
	return lipgloss.NewStyle().MaxWidth(state.Width).Render(raw)
}

// helpKey formats a keyboard shortcut for the help bar.
func (hb *helpBar) helpKey(key, desc string) string {
	keyStyle := lipgloss.NewStyle().
		Foreground(ColorBg).
		Background(ColorAccent).
		Bold(true).
		Padding(0, 1)
	descStyle := lipgloss.NewStyle().Foreground(ColorText)
	return keyStyle.Render(key) + " " + descStyle.Render(desc)
}

// helpKeyShort formats a compact keyboard shortcut (no padding).
func (hb *helpBar) helpKeyShort(key, desc string) string {
	keyStyle := lipgloss.NewStyle().
		Foreground(ColorBg).
		Background(ColorAccent).
		Bold(true)
	descStyle := lipgloss.NewStyle().Foreground(ColorText)
	return keyStyle.Render(key) + descStyle.Render(desc)
}

// previewModeShort returns a short description of current preview mode for help bar.
func (hb *helpBar) previewModeShort(state helpBarState) string {
	switch state.PreviewMode {
	case PreviewModeOutput:
		return "Out"
	case PreviewModeAnalytics:
		return "Stats"
	default:
		return "Both"
	}
}
