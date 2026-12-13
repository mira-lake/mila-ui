package workbench

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/keybindings"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

type shortcutScope struct {
	settings, editing bool
}

func keybindingRecording(state *keybindings.State, items []keybindings.Item) bool {
	if state.AddRecorder.Recording() {
		return true
	}
	for _, it := range items {
		if rec := state.Recorder(it.ID); rec != nil && rec.Recording() {
			return true
		}
	}
	return false
}

// Release the active bindings for as long as a recorder owns the keyboard.
// Only registrations change here, never the panel holding the focused recorder.
func bindWorkbenchShortcuts(state *keybindings.State, items func() []keybindings.Item, scope func() shortcutScope, dispatch func(string)) {
	active := ui.NewMemoFunc(func() *shortcutScope { return new(scope()) }, func(a, b *shortcutScope) bool { return *a == *b })
	recording := ui.NewMemo(func() bool {
		return active.Get().editing && keybindingRecording(state, items())
	})
	ui.Dynamic(func() {
		if recording.Get() {
			return
		}
		inSettings := active.Get().settings
		for _, it := range items() {
			if it.Chord.IsZero() || !workbenchScopeActive(it.Scope, inSettings) {
				continue
			}
			registerShortcutChord(it.Chord, func() {
				if recording.Peek() || !workbenchScopeActive(it.Scope, active.Peek().settings) {
					return
				}
				dispatch(it.ID)
			})
		}
	})
}

func workbenchScopeActive(scope string, inSettings bool) bool {
	switch scope {
	case "", "global":
		return true
	case "workspace":
		return !inSettings
	case "settings":
		return inSettings
	default:
		return false
	}
}

func registerShortcutChord(chord shortcut.Chord, fn func()) {
	norm := chord.Normalized()
	if norm.IsZero() {
		return
	}
	ui.Shortcut(norm.Modifiers, norm.Key, fn)
	// Preserve Ctrl/Cmd fallback parity for primary-modifier chords.
	if ui.Ctrl != ui.Cmd {
		if norm.Modifiers&ui.Cmd != 0 && norm.Modifiers&ui.Ctrl == 0 {
			ui.Shortcut((norm.Modifiers&^ui.Cmd)|ui.Ctrl, norm.Key, fn)
		} else if norm.Modifiers&ui.Ctrl != 0 && norm.Modifiers&ui.Cmd == 0 {
			ui.Shortcut((norm.Modifiers&^ui.Ctrl)|ui.Cmd, norm.Key, fn)
		}
	}
}
