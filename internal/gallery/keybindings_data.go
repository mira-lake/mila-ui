package gallery

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/keybindings"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

const keybindingsSettingsID = "keybindings-settings"

var keybindingGroupOrder = []string{
	"navigation",
	"threads",
	"editor",
	"terminal",
	"panels",
}

var keybindingWhenValues = []string{
	"Always",
	"!terminalFocus",
	"editorFocus",
	"terminalFocus",
	"chatFocus",
	"rightPanelOpen && !terminalFocus",
	"!terminalFocus && !previewFocus",
	"diffFocus",
}

type keybindingItem struct {
	ID           string
	Group        string
	TitleKey     string
	CustomTitle  string
	DefaultScope string
	Scope        string
	Default      shortcut.Chord
	Chord        shortcut.Chord
	Custom       bool
}

func (it *keybindingItem) title(locale string) string {
	if it.CustomTitle != "" {
		return it.CustomTitle
	}
	return keybindingsCopy(locale, "Cmd_"+it.TitleKey)
}

func (it *keybindingItem) isModified() bool {
	if it.Custom {
		return true
	}
	return !it.Chord.Equal(it.Default) || it.Scope != it.DefaultScope
}

func (it *keybindingItem) conflictsWith(id, scope string, chord shortcut.Chord) bool {
	return it.ID != id && !chord.IsZero() && it.Chord.Equal(chord) && keybindingsScopesOverlap(scope, it.Scope)
}

func (it *keybindingItem) toPublic(locale string) keybindings.Item {
	var terms []string
	if it.CustomTitle == "" {
		terms = []string{it.title("en"), it.title("zh-Hans")}
	}
	return keybindings.Item{
		ID:           it.ID,
		Group:        it.Group,
		Title:        it.title(locale),
		DefaultScope: it.DefaultScope,
		Scope:        it.Scope,
		Default:      it.Default,
		Chord:        it.Chord,
		Custom:       it.Custom,
		SearchTerms:  terms,
	}
}

func keybindingGroupTitle(locale, group string) string {
	switch group {
	case "navigation":
		return keybindingsCopy(locale, "GroupNavigation")
	case "threads":
		return keybindingsCopy(locale, "GroupThreads")
	case "editor":
		return keybindingsCopy(locale, "GroupEditor")
	case "terminal":
		return keybindingsCopy(locale, "GroupTerminal")
	case "panels":
		return keybindingsCopy(locale, "GroupPanels")
	default:
		return group
	}
}

func keybindingsGroups(locale string) []keybindings.Group {
	out := make([]keybindings.Group, 0, len(keybindingGroupOrder))
	for _, g := range keybindingGroupOrder {
		out = append(out, keybindings.Group{
			ID:          g,
			Title:       keybindingGroupTitle(locale, g),
			SearchTerms: []string{keybindingGroupTitle("en", g), keybindingGroupTitle("zh-Hans", g)},
		})
	}
	return out
}

func keybindingsScopes(locale string) []keybindings.ScopeOption {
	out := make([]keybindings.ScopeOption, 0, len(keybindingWhenValues))
	for _, w := range keybindingWhenValues {
		out = append(out, keybindings.ScopeOption{
			ID:          w,
			Label:       w,
			Description: keybindingsCopy(locale, "WhenDesc_"+whenDescKey(w)),
		})
	}
	return out
}

func whenDescKey(w string) string {
	switch w {
	case "Always":
		return "Always"
	case "!terminalFocus":
		return "NotTerminal"
	case "editorFocus":
		return "Editor"
	case "terminalFocus":
		return "Terminal"
	case "chatFocus":
		return "Chat"
	case "rightPanelOpen && !terminalFocus":
		return "RightPanel"
	case "!terminalFocus && !previewFocus":
		return "NotTerminalOrPreview"
	case "diffFocus":
		return "Diff"
	default:
		return "Always"
	}
}

type focusContextState struct {
	focus          string // "", "chat", "terminal", "editor", "preview", "diff"
	rightPanelOpen bool
}

var allFocusContextStates = func() []focusContextState {
	targets := []string{"", "chat", "terminal", "editor", "preview", "diff"}
	out := make([]focusContextState, 0, len(targets)*2)
	for _, f := range targets {
		out = append(out,
			focusContextState{focus: f, rightPanelOpen: false},
			focusContextState{focus: f, rightPanelOpen: true},
		)
	}
	return out
}()

func evalWhenClause(expr string, st focusContextState) (bool, bool) {
	expr = strings.TrimSpace(expr)
	if expr == "" || expr == "*" || strings.EqualFold(expr, "always") || strings.EqualFold(expr, "global") {
		return true, true
	}
	parts := strings.Split(expr, "&&")
	result := true
	for _, raw := range parts {
		tok := strings.TrimSpace(raw)
		if tok == "" {
			return false, false
		}
		neg := false
		if after, ok := strings.CutPrefix(tok, "!"); ok {
			neg = true
			tok = strings.TrimSpace(after)
			if tok == "" {
				return false, false
			}
		}
		var val bool
		switch {
		case tok == "*" || strings.EqualFold(tok, "always") || strings.EqualFold(tok, "global"):
			val = true
		case tok == "terminalFocus":
			val = st.focus == "terminal"
		case tok == "editorFocus":
			val = st.focus == "editor"
		case tok == "previewFocus":
			val = st.focus == "preview"
		case tok == "chatFocus":
			val = st.focus == "chat"
		case tok == "diffFocus":
			val = st.focus == "diff"
		case tok == "rightPanelOpen":
			val = st.rightPanelOpen
		default:
			return false, false
		}
		if neg {
			val = !val
		}
		if !val {
			result = false
		}
	}
	return result, true
}

// keybindingsScopesOverlap evaluates boolean "When" context expressions across
// mutually exclusive focus targets so disjoint scopes (e.g. editorFocus vs terminalFocus,
// or terminalFocus vs !terminalFocus) coexist cleanly while overlapping scopes collide.
// Unknown or malformed expressions conservatively return true so potential conflicts are never missed.
func keybindingsScopesOverlap(scopeA, scopeB string) bool {
	for _, st := range allFocusContextStates {
		okA, knownA := evalWhenClause(scopeA, st)
		okB, knownB := evalWhenClause(scopeB, st)
		if !knownA || !knownB {
			return true
		}
		if okA && okB {
			return true
		}
	}
	return false
}

func defaultKeybindingItems() []*keybindingItem {
	row := func(id, group, titleKey, scope string, mods ui.Modifiers, key ui.Key) *keybindingItem {
		ch := shortcut.NewChord(mods, key)
		return &keybindingItem{
			ID:           id,
			Group:        group,
			TitleKey:     titleKey,
			DefaultScope: scope,
			Scope:        scope,
			Default:      ch,
			Chord:        ch,
		}
	}
	return []*keybindingItem{
		// Navigation (8)
		row("nav.diffPanel", "navigation", "DiffPanelToggle", "!terminalFocus", ui.Cmd, ui.KeyD),
		row("nav.openFavorite", "navigation", "OpenFavorite", "Always", ui.Cmd|ui.Shift, ui.KeyO),
		row("nav.filePicker", "navigation", "FilePickerToggle", "Always", ui.Cmd, ui.KeyP),
		row("nav.projectSearch", "navigation", "ProjectSearchToggle", "!terminalFocus", ui.Cmd|ui.Shift, ui.KeyF),
		row("nav.rightPanelClose", "navigation", "RightPanelClose", "rightPanelOpen && !terminalFocus", ui.Cmd, ui.KeyW),
		row("nav.rightPanelNew", "navigation", "RightPanelNew", "rightPanelOpen && !terminalFocus", ui.Cmd|ui.Shift, ui.KeyR),
		row("nav.rightPanelToggle", "navigation", "RightPanelToggle", "Always", ui.Cmd|ui.Alt, ui.KeyB),
		row("nav.sidebarToggle", "navigation", "SidebarToggle", "Always", ui.Cmd, ui.KeyB),

		// Threads (6)
		row("chat.palette", "threads", "CommandPalette", "Always", ui.Cmd, ui.KeyK),
		row("chat.find", "threads", "ChatFind", "chatFocus", ui.Cmd, ui.KeyF),
		row("chat.new", "threads", "ChatNew", "Always", ui.Cmd|ui.Shift, ui.KeyN),
		row("chat.openRecent", "threads", "ChatOpenRecent", "Always", ui.Cmd|ui.Shift, ui.KeyT),
		row("chat.newLocal", "threads", "ChatNewLocal", "Always", ui.Cmd|ui.Shift, ui.KeyL),
		row("chat.focusComposer", "threads", "ChatFocusComposer", "!terminalFocus", ui.Cmd, ui.KeyL),

		// Editor (6)
		row("editor.find", "editor", "EditorFind", "editorFocus", ui.Cmd, ui.KeyF),
		row("editor.replace", "editor", "EditorReplace", "editorFocus", ui.Cmd, ui.KeyH),
		row("editor.gotoLine", "editor", "EditorGotoLine", "editorFocus", ui.Cmd, ui.KeyG),
		row("editor.comment", "editor", "EditorComment", "editorFocus", ui.Cmd, ui.KeySlash),
		row("editor.format", "editor", "EditorFormat", "editorFocus", ui.Cmd|ui.Shift, ui.KeyI),
		row("editor.save", "editor", "EditorSave", "editorFocus", ui.Cmd, ui.KeyS),

		// Terminal (4)
		row("terminal.toggle", "terminal", "TerminalToggle", "Always", ui.Cmd, ui.KeyJ),
		row("terminal.new", "terminal", "TerminalNew", "terminalFocus", ui.Cmd|ui.Shift, ui.KeyBackquote),
		row("terminal.find", "terminal", "TerminalFind", "terminalFocus", ui.Cmd, ui.KeyF),
		row("terminal.clear", "terminal", "TerminalClear", "terminalFocus", ui.Cmd, ui.KeyL),

		// Panels & Review (4)
		row("diff.next", "panels", "DiffNextChange", "diffFocus", 0, ui.KeyF7),
		row("diff.prev", "panels", "DiffPrevChange", "diffFocus", ui.Shift, ui.KeyF7),
		row("inspector.toggle", "panels", "InspectorToggle", "!terminalFocus", ui.Cmd|ui.Shift, ui.KeyM),
		row("theme.toggle", "panels", "ThemeToggle", "Always", ui.Cmd|ui.Shift, ui.KeyD),
	}
}
