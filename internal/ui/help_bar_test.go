package ui

import (
	"strings"
	"testing"
)

// defaultTestHotkeys returns a hotkey map matching the default bindings,
// so tests produce consistent output without depending on NewHome().
func defaultTestHotkeys() map[string]string {
	return map[string]string{
		hotkeyQuit:            "q",
		hotkeyNewSession:      "n",
		hotkeyQuickCreate:     "N",
		hotkeyRename:          "r",
		hotkeyRestart:         "R",
		hotkeyDelete:          "d",
		hotkeyCloseSession:    "x",
		hotkeyUndoDelete:      "^Z",
		hotkeyMoveToGroup:     "m",
		hotkeyMCPManager:      "M",
		hotkeySkillsManager:   "K",
		hotkeyTogglePreview:   "v",
		hotkeyQuickFork:       "F",
		hotkeyForkWithOptions: "^F",
		hotkeyCopyOutput:      "c",
		hotkeySendOutput:      "s",
		hotkeyExecShell:       "!",
		hotkeyEditNotes:       "e",
		hotkeyCreateGroup:     "g",
		hotkeySearch:          "/",
		hotkeyHelp:            "?",
		hotkeySettings:        "S",
		hotkeyImport:          "I",
	}
}

func TestHelpBarViewTiny(t *testing.T) {
	hb := newHelpBar()
	state := helpBarState{
		Width:   45,
		Hotkeys: defaultTestHotkeys(),
	}

	result := hb.View(state)

	// Tiny mode should contain the help key hint
	if !strings.Contains(result, "?") {
		t.Error("Tiny help bar should contain ? for help")
	}
	if !strings.Contains(result, "for help") {
		t.Error("Tiny help bar should contain 'for help'")
	}
	// Should NOT contain full shortcuts
	if strings.Contains(result, "Attach") {
		t.Error("Tiny help bar should not contain 'Attach'")
	}
}

func TestHelpBarViewMinimal(t *testing.T) {
	hb := newHelpBar()
	state := helpBarState{
		Width:   55,
		Hotkeys: defaultTestHotkeys(),
	}

	result := hb.View(state)

	// Should contain key-only hints
	if !strings.Contains(result, "?") {
		t.Error("Minimal help bar should contain ?")
	}
	if !strings.Contains(result, "q") {
		t.Error("Minimal help bar should contain q")
	}
	// Should NOT contain full descriptions
	if strings.Contains(result, "Attach") {
		t.Error("Minimal help bar should not contain full descriptions")
	}
}

func TestHelpBarViewCompact(t *testing.T) {
	hb := newHelpBar()
	state := helpBarState{
		Width:   85,
		Hotkeys: defaultTestHotkeys(),
	}

	result := hb.View(state)

	// Should contain abbreviated hints
	if !strings.Contains(result, "?") {
		t.Error("Compact help bar should contain ?")
	}
	// Should not contain verbose labels
	if strings.Contains(result, "Global") {
		t.Error("Compact help bar should not contain 'Global'")
	}
}

func TestHelpBarViewFull(t *testing.T) {
	hb := newHelpBar()
	state := helpBarState{
		Width:   200,
		Hotkeys: defaultTestHotkeys(),
	}

	result := hb.View(state)

	// Full mode shows context title "Empty:" when no cursor item
	if !strings.Contains(result, "Empty") {
		t.Error("Full help bar with no items should contain 'Empty'")
	}
	// Should contain global section labels
	if !strings.Contains(result, "Help") {
		t.Error("Full help bar should contain 'Help'")
	}
	if !strings.Contains(result, "Quit") {
		t.Error("Full help bar should contain 'Quit'")
	}
}

func TestHelpBarJumpMode(t *testing.T) {
	hb := newHelpBar()

	// Test across multiple tiers to verify jump mode override
	tiers := []struct {
		name  string
		width int
	}{
		{"tiny", 45},
		{"compact", 85},
		{"full", 200},
	}

	for _, tier := range tiers {
		t.Run(tier.name, func(t *testing.T) {
			state := helpBarState{
				Width:    tier.width,
				Hotkeys:  defaultTestHotkeys(),
				JumpMode: true,
			}

			result := hb.View(state)

			// All tiers in jump mode should mention jump-related keys
			if tier.name == "tiny" {
				if !strings.Contains(result, "Jump") {
					t.Errorf("Tiny jump mode should contain 'Jump', got %q", result)
				}
			} else {
				if !strings.Contains(result, "esc") {
					t.Errorf("%s jump mode should contain 'esc', got %q", tier.name, result)
				}
			}
		})
	}

	// Test jump buffer display in compact tier
	t.Run("jump_buffer", func(t *testing.T) {
		state := helpBarState{
			Width:      85,
			Hotkeys:    defaultTestHotkeys(),
			JumpMode:   true,
			JumpBuffer: "ab",
		}
		result := hb.View(state)
		// The buffer with ellipsis marker should be shown
		if !strings.Contains(result, "ab") {
			t.Errorf("Compact jump mode should show buffer 'ab', got %q", result)
		}
	})
}

func TestHelpBarUndoHint(t *testing.T) {
	hb := newHelpBar()

	// With UndoDepth == 0, should NOT show Undo
	state := helpBarState{
		Width:   200,
		Hotkeys: defaultTestHotkeys(),
		CursorItem: &cursorItemInfo{
			IsSession: true,
			ShowNotes: true,
		},
		UndoDepth: 0,
	}
	result := hb.View(state)
	if strings.Contains(result, "Undo") {
		t.Error("Help bar should NOT show Undo when undo depth is 0")
	}

	// With UndoDepth > 0, should show Undo
	state.UndoDepth = 3
	result = hb.View(state)
	if !strings.Contains(result, "Undo") {
		t.Errorf("Help bar should show Undo when undo depth is 3, got %q", result)
	}
}

func TestHelpBarEmptyList(t *testing.T) {
	hb := newHelpBar()

	// CursorItem is nil when flatItems is empty
	state := helpBarState{
		Width:   200,
		Hotkeys: defaultTestHotkeys(),
	}
	result := hb.View(state)

	// Full tier should show "Empty" context
	if !strings.Contains(result, "Empty") {
		t.Error("Help bar with nil CursorItem should show 'Empty' context")
	}
	// Should show New/Quick hint
	if !strings.Contains(result, "New/Quick") {
		t.Error("Empty state should show 'New/Quick'")
	}
}

func TestHelpBarGroupContext(t *testing.T) {
	hb := newHelpBar()

	state := helpBarState{
		Width:   200,
		Hotkeys: defaultTestHotkeys(),
		CursorItem: &cursorItemInfo{
			IsGroup:   true,
			ShowNotes: true,
		},
	}
	result := hb.View(state)

	// Full tier should show "Group" context
	if !strings.Contains(result, "Group:") {
		t.Error("Help bar with group cursor should show 'Group:' context")
	}
	if !strings.Contains(result, "Toggle") {
		t.Error("Group context should show 'Toggle'")
	}
	// Group should NOT show session-specific actions
	if strings.Contains(result, "Attach") {
		t.Error("Group context should not show 'Attach'")
	}
	if strings.Contains(result, "Fork") {
		t.Error("Group context should not show 'Fork'")
	}
}

func TestHelpBarSessionContext(t *testing.T) {
	hb := newHelpBar()

	state := helpBarState{
		Width:   200,
		Hotkeys: defaultTestHotkeys(),
		CursorItem: &cursorItemInfo{
			IsSession:      true,
			CanFork:        true,
			IsClaudeCompat: true,
			ShowNotes:      true,
		},
	}
	result := hb.View(state)

	// Full tier should show "Session" context
	if !strings.Contains(result, "Session:") {
		t.Error("Help bar with session cursor should show 'Session:' context")
	}
	if !strings.Contains(result, "Attach") {
		t.Error("Session context should show 'Attach'")
	}
	if !strings.Contains(result, "Fork") {
		t.Error("Forkable session should show 'Fork'")
	}
	if !strings.Contains(result, "MCP") {
		t.Error("Claude-compatible session should show 'MCP'")
	}
	if !strings.Contains(result, "Skills") {
		t.Error("Claude-compatible session should show 'Skills'")
	}
	if !strings.Contains(result, "Notes") {
		t.Error("Session with ShowNotes=true should show 'Notes'")
	}
}

func TestHelpBarReloading(t *testing.T) {
	hb := newHelpBar()

	// Only visible in full tier (100+ cols)
	state := helpBarState{
		Width:       200,
		Hotkeys:     defaultTestHotkeys(),
		IsReloading: true,
	}
	result := hb.View(state)

	if !strings.Contains(result, "Reloading") {
		t.Error("Help bar should show 'Reloading' indicator when IsReloading is true")
	}

	// Verify it disappears when not reloading
	state.IsReloading = false
	result = hb.View(state)
	if strings.Contains(result, "Reloading") {
		t.Error("Help bar should NOT show 'Reloading' indicator when IsReloading is false")
	}
}

func TestHelpBarShowNotesGating(t *testing.T) {
	hb := newHelpBar()

	// Full tier: ShowNotes=false should hide Notes key
	t.Run("full_tier_notes_hidden", func(t *testing.T) {
		state := helpBarState{
			Width:   200,
			Hotkeys: defaultTestHotkeys(),
			CursorItem: &cursorItemInfo{
				IsSession: true,
				ShowNotes: false,
			},
		}
		result := hb.View(state)
		if strings.Contains(result, "Notes") {
			t.Error("Full tier with ShowNotes=false should NOT show 'Notes'")
		}
	})

	// Minimal tier: ShowNotes=false should hide notes key
	t.Run("minimal_tier_notes_hidden", func(t *testing.T) {
		state := helpBarState{
			Width:   55,
			Hotkeys: defaultTestHotkeys(),
			CursorItem: &cursorItemInfo{
				IsSession: true,
				ShowNotes: false,
			},
		}
		result := hb.View(state)
		// The notes key "e" alone is too short to check meaningfully,
		// but we can verify the state flows correctly by checking that
		// the rendered output with ShowNotes=true does include the key
		stateWithNotes := state
		stateWithNotes.CursorItem = &cursorItemInfo{
			IsSession: true,
			ShowNotes: true,
		}
		resultWithNotes := hb.View(stateWithNotes)
		// Both outputs should differ since notes key is shown/hidden
		if result == resultWithNotes {
			t.Error("Minimal tier output should differ between ShowNotes=true and ShowNotes=false")
		}
	})

	// Compact tier: Notes key shown regardless of ShowNotes
	t.Run("compact_tier_notes_always_shown", func(t *testing.T) {
		state := helpBarState{
			Width:   85,
			Hotkeys: defaultTestHotkeys(),
			CursorItem: &cursorItemInfo{
				IsSession: true,
				ShowNotes: false, // Even with false, compact always shows Notes
			},
		}
		result := hb.View(state)
		if !strings.Contains(result, "Notes") {
			t.Error("Compact tier should ALWAYS show 'Notes' regardless of ShowNotes")
		}
	})
}

func TestHelpBarPreviewMode(t *testing.T) {
	hb := newHelpBar()

	tests := []struct {
		mode     PreviewMode
		expected string
	}{
		{PreviewModeBoth, "Both"},
		{PreviewModeOutput, "Out"},
		{PreviewModeAnalytics, "Stats"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			state := helpBarState{
				Width:       85,
				Hotkeys:     defaultTestHotkeys(),
				PreviewMode: tt.mode,
				CursorItem: &cursorItemInfo{
					IsSession:      true,
					IsClaudeCompat: true,
					ShowNotes:      true,
				},
			}
			result := hb.View(state)
			if !strings.Contains(result, tt.expected) {
				t.Errorf("Compact tier with PreviewMode=%d should show '%s', got %q", tt.mode, tt.expected, result)
			}
		})
	}
}

func TestHelpBarSandboxedSession(t *testing.T) {
	hb := newHelpBar()

	// Full tier should show Exec for sandboxed sessions
	state := helpBarState{
		Width:   200,
		Hotkeys: defaultTestHotkeys(),
		CursorItem: &cursorItemInfo{
			IsSession:   true,
			IsSandboxed: true,
			ShowNotes:   true,
		},
	}
	result := hb.View(state)
	if !strings.Contains(result, "Exec") {
		t.Error("Sandboxed session should show 'Exec' in full tier")
	}

	// Non-sandboxed should NOT show Exec
	state.CursorItem.IsSandboxed = false
	result = hb.View(state)
	if strings.Contains(result, "Exec") {
		t.Error("Non-sandboxed session should NOT show 'Exec'")
	}
}

func TestHelpBarGeminiSession(t *testing.T) {
	hb := newHelpBar()

	// Gemini session should show MCP but NOT Skills
	state := helpBarState{
		Width:   200,
		Hotkeys: defaultTestHotkeys(),
		CursorItem: &cursorItemInfo{
			IsSession: true,
			IsGemini:  true,
			ShowNotes: true,
		},
	}
	result := hb.View(state)
	if !strings.Contains(result, "MCP") {
		t.Error("Gemini session should show 'MCP'")
	}
	if strings.Contains(result, "Skills") {
		t.Error("Gemini session should NOT show 'Skills' (Claude-only)")
	}
}
