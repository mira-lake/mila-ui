package composer

import (
	"runtime"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

// EscapeStopMode controls whether pressing Escape inside an empty editor while
// StatusStreaming is active invokes Options.OnStop.
type EscapeStopMode uint8

const (
	// EscapeStopOff leaves Escape unbound from stopping active generation.
	EscapeStopOff EscapeStopMode = iota
	// EscapeStopDouble requires pressing Escape twice within 700 ms inside an
	// empty editor while StatusStreaming is active, protecting long turns from
	// accidental single-press cancellation.
	EscapeStopDouble
	// EscapeStopSingle stops active generation on a single Escape press inside
	// an empty editor while StatusStreaming is active.
	EscapeStopSingle
)

// ShortcutRow describes one resolved keyboard binding for host settings UIs,
// tooltips, or shortcut-guide popovers.
type ShortcutRow struct {
	Keys   string
	Action string
}

// ShortcutGuide returns the active localized keyboard bindings for the given
// SubmitShortcut, default SendMode, orchestration flag, and EscapeStopMode.
// Hosts can render these rows directly inside a "Keyboard shortcuts" info
// popover so the displayed keys always stay in sync with Composer's live
// behavior.
func ShortcutGuide(
	c *ui.Context,
	shortcut SubmitShortcut,
	defaultMode SendMode,
	orchestration bool,
	escapeStop EscapeStopMode,
) []ShortcutRow {
	modKey := "Ctrl"
	if runtime.GOOS == "darwin" {
		modKey = "⌘"
	}
	mode := normalizeSendMode(defaultMode)
	rows := make([]ShortcutRow, 0, 6)

	sendAction := i18n.Text(c, "composerShortcutSend", nil)
	if orchestration {
		if mode == SendModeSteer || mode == SendModeInterrupt {
			sendAction = i18n.Text(c, "composerShortcutSendOrSteer", nil)
		} else {
			sendAction = i18n.Text(c, "composerShortcutSendOrQueue", nil)
		}
	}

	if shortcut == SubmitEnter {
		rows = append(rows,
			ShortcutRow{Keys: "Enter", Action: sendAction},
			ShortcutRow{Keys: "Shift+Enter", Action: i18n.Text(c, "composerShortcutNewline", nil)},
		)
		if orchestration {
			overrideAction := i18n.Text(c, "composerShortcutOverrideSteer", nil)
			if mode == SendModeSteer || mode == SendModeInterrupt {
				overrideAction = i18n.Text(c, "composerShortcutOverrideQueue", nil)
			}
			rows = append(rows, ShortcutRow{Keys: modKey + "+Enter", Action: overrideAction})
		}
	} else {
		rows = append(rows,
			ShortcutRow{Keys: modKey + "+Enter", Action: sendAction},
			ShortcutRow{Keys: "Enter", Action: i18n.Text(c, "composerShortcutNewline", nil)},
		)
		if orchestration {
			overrideAction := i18n.Text(c, "composerShortcutOverrideSteer", nil)
			if mode == SendModeSteer || mode == SendModeInterrupt {
				overrideAction = i18n.Text(c, "composerShortcutOverrideQueue", nil)
			}
			rows = append(rows, ShortcutRow{Keys: "Alt+Enter", Action: overrideAction})
		}
	}

	rows = append(rows,
		ShortcutRow{Keys: "Shift+Tab", Action: i18n.Text(c, "composerShortcutPlanMode", nil)},
		ShortcutRow{Keys: "Esc", Action: i18n.Text(c, "composerShortcutCollapse", nil)},
	)
	switch escapeStop {
	case EscapeStopDouble:
		rows = append(rows, ShortcutRow{Keys: "Esc × 2", Action: i18n.Text(c, "composerShortcutStopDouble", nil)})
	case EscapeStopSingle:
		rows = append(rows, ShortcutRow{Keys: "Esc", Action: i18n.Text(c, "composerShortcutStopSingle", nil)})
	}
	return rows
}

func oppositeSendMode(current SendMode) SendMode {
	switch normalizeSendMode(current) {
	case SendModeSteer, SendModeInterrupt:
		return SendModeQueue
	default:
		return SendModeSteer
	}
}

func oppositeSendModeShortcut(k ui.TextKey, state *State, o Options) (SendMode, bool) {
	if !o.Orchestration.Enabled || k.Key != ui.KeyEnter {
		return SendModeQueue, false
	}
	switch o.SubmitShortcut {
	case SubmitEnter:
		hasMod := k.Mods&(ui.Ctrl|ui.Super) != 0
		noOther := k.Mods&(ui.Shift|ui.Alt) == 0
		if hasMod && noOther {
			return oppositeSendMode(state.SendMode), true
		}
	default:
		// In SubmitModEnter mode, Ctrl/Cmd+Enter is the primary submit key and
		// Alt+Enter symmetrically toggles between Queue and Steer follow-ups.
		if k.Mods == ui.Alt {
			return oppositeSendMode(state.SendMode), true
		}
	}
	return SendModeQueue, false
}
