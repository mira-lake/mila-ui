package gallery

import (
	"encoding/json"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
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
	State        shortcut.RecorderState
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

func keybindingGroupOptions(locale string) []picker.SelectOption {
	out := make([]picker.SelectOption, 0, len(keybindingGroupOrder))
	for _, g := range keybindingGroupOrder {
		out = append(out, picker.SelectOption{
			ID:    g,
			Label: keybindingGroupTitle(locale, g),
		})
	}
	return out
}

func keybindingWhenOptions(locale string) []picker.SelectOption {
	out := make([]picker.SelectOption, 0, len(keybindingWhenValues))
	for _, w := range keybindingWhenValues {
		out = append(out, picker.SelectOption{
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
	for _, raw := range parts {
		tok := strings.TrimSpace(raw)
		if tok == "" {
			continue
		}
		neg := false
		if after, ok := strings.CutPrefix(tok, "!"); ok {
			neg = true
			tok = strings.TrimSpace(after)
		}
		var val bool
		switch tok {
		case "terminalFocus":
			val = st.focus == "terminal"
		case "editorFocus":
			val = st.focus == "editor"
		case "previewFocus":
			val = st.focus == "preview"
		case "chatFocus":
			val = st.focus == "chat"
		case "diffFocus":
			val = st.focus == "diff"
		case "rightPanelOpen":
			val = st.rightPanelOpen
		default:
			return false, false
		}
		if neg {
			val = !val
		}
		if !val {
			return false, true
		}
	}
	return true, true
}

// keybindingsScopesOverlap evaluates boolean "When" context expressions across
// mutually exclusive focus targets so disjoint scopes (e.g. editorFocus vs terminalFocus,
// or terminalFocus vs !terminalFocus) coexist cleanly while overlapping scopes collide.
func keybindingsScopesOverlap(scopeA, scopeB string) bool {
	for _, st := range allFocusContextStates {
		okA, knownA := evalWhenClause(scopeA, st)
		okB, knownB := evalWhenClause(scopeB, st)
		if !knownA || !knownB {
			return shortcut.ScopesCollide(scopeA, scopeB)
		}
		if okA && okB {
			return true
		}
	}
	return false
}

func defaultKeybindingItems() []keybindingItem {
	row := func(id, group, titleKey, scope string, mods ui.Modifiers, key ui.Key) keybindingItem {
		ch := shortcut.NewChord(mods, key)
		return keybindingItem{
			ID:           id,
			Group:        group,
			TitleKey:     titleKey,
			DefaultScope: scope,
			Scope:        scope,
			Default:      ch,
			Chord:        ch,
		}
	}
	return []keybindingItem{
		// Navigation (8)
		row("nav.diffPanel", "navigation", "DiffPanelToggle", "!terminalFocus", ui.Ctrl, ui.KeyD),
		row("nav.openFavorite", "navigation", "OpenFavorite", "Always", ui.Ctrl|ui.Shift, ui.KeyO),
		row("nav.filePicker", "navigation", "FilePickerToggle", "Always", ui.Ctrl, ui.KeyP),
		row("nav.projectSearch", "navigation", "ProjectSearchToggle", "!terminalFocus", ui.Ctrl|ui.Shift, ui.KeyF),
		row("nav.rightPanelClose", "navigation", "RightPanelClose", "rightPanelOpen && !terminalFocus", ui.Ctrl, ui.KeyW),
		row("nav.rightPanelNew", "navigation", "RightPanelNew", "rightPanelOpen && !terminalFocus", ui.Ctrl|ui.Shift, ui.KeyR),
		row("nav.rightPanelToggle", "navigation", "RightPanelToggle", "Always", ui.Ctrl|ui.Alt, ui.KeyB),
		row("nav.sidebarToggle", "navigation", "SidebarToggle", "Always", ui.Ctrl, ui.KeyB),

		// Threads (6)
		row("chat.palette", "threads", "CommandPalette", "Always", ui.Ctrl, ui.KeyK),
		row("chat.find", "threads", "ChatFind", "chatFocus", ui.Ctrl, ui.KeyF),
		row("chat.new", "threads", "ChatNew", "Always", ui.Ctrl|ui.Shift, ui.KeyN),
		row("chat.openRecent", "threads", "ChatOpenRecent", "Always", ui.Ctrl|ui.Shift, ui.KeyT),
		row("chat.newLocal", "threads", "ChatNewLocal", "Always", ui.Ctrl|ui.Shift, ui.KeyL),
		row("chat.focusComposer", "threads", "ChatFocusComposer", "!terminalFocus", ui.Ctrl, ui.KeyL),

		// Editor (6)
		row("editor.find", "editor", "EditorFind", "editorFocus", ui.Ctrl, ui.KeyF),
		row("editor.replace", "editor", "EditorReplace", "editorFocus", ui.Ctrl, ui.KeyH),
		row("editor.gotoLine", "editor", "EditorGotoLine", "editorFocus", ui.Ctrl, ui.KeyG),
		row("editor.comment", "editor", "EditorComment", "editorFocus", ui.Ctrl, ui.KeySlash),
		row("editor.format", "editor", "EditorFormat", "editorFocus", ui.Ctrl|ui.Shift, ui.KeyI),
		row("editor.save", "editor", "EditorSave", "editorFocus", ui.Ctrl, ui.KeyS),

		// Terminal (4)
		row("terminal.toggle", "terminal", "TerminalToggle", "Always", ui.Ctrl, ui.KeyJ),
		row("terminal.new", "terminal", "TerminalNew", "terminalFocus", ui.Ctrl|ui.Shift, ui.KeyBackquote),
		row("terminal.find", "terminal", "TerminalFind", "terminalFocus", ui.Ctrl, ui.KeyF),
		row("terminal.clear", "terminal", "TerminalClear", "terminalFocus", ui.Ctrl, ui.KeyL),

		// Panels & Review (4)
		row("diff.next", "panels", "DiffNextChange", "diffFocus", 0, ui.KeyF7),
		row("diff.prev", "panels", "DiffPrevChange", "diffFocus", ui.Shift, ui.KeyF7),
		row("inspector.toggle", "panels", "InspectorToggle", "!terminalFocus", ui.Ctrl|ui.Shift, ui.KeyM),
		row("theme.toggle", "panels", "ThemeToggle", "Always", ui.Ctrl|ui.Shift, ui.KeyD),
	}
}

func matchesKeybindingQuery(it *keybindingItem, locale string, platform shortcut.Platform, rawQuery string) bool {
	q := strings.ToLower(strings.TrimSpace(rawQuery))
	if q == "" {
		return true
	}
	compactQ := strings.NewReplacer(" ", "", "+", "").Replace(q)
	candidates := []string{
		it.ID,
		it.Scope,
		it.title(locale),
		it.title("en"),
		it.title("zh-Hans"),
		keybindingGroupTitle(locale, it.Group),
		keybindingGroupTitle("en", it.Group),
		keybindingGroupTitle("zh-Hans", it.Group),
	}
	if !it.Chord.IsZero() {
		candidates = append(candidates,
			it.Chord.String(),
			it.Chord.Format(platform),
			it.Chord.Format(shortcut.PlatformStandard),
			it.Chord.Format(shortcut.PlatformMac),
			it.Chord.Spoken(platform),
		)
	}
	for _, c := range candidates {
		low := strings.ToLower(c)
		if strings.Contains(low, q) {
			return true
		}
		if compactQ != "" && strings.Contains(strings.NewReplacer(" ", "", "+", "").Replace(low), compactQ) {
			return true
		}
	}
	return false
}

type keybindingJSONEntry struct {
	Command string `json:"command"`
	Key     string `json:"key"`
	When    string `json:"when,omitempty"`
}

func formatKeybindingsJSON(items []keybindingItem) string {
	entries := make([]keybindingJSONEntry, 0, 8)
	for i := range items {
		it := &items[i]
		if !it.isModified() {
			continue
		}
		keyStr := ""
		if !it.Chord.IsZero() {
			keyStr = strings.ToLower(it.Chord.String())
		} else {
			keyStr = "-" + strings.ToLower(it.Default.String())
		}
		whenStr := it.Scope
		if strings.EqualFold(whenStr, "Always") {
			whenStr = ""
		}
		entries = append(entries, keybindingJSONEntry{
			Command: it.ID,
			Key:     keyStr,
			When:    whenStr,
		})
	}
	buf, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return "[]"
	}
	return string(buf)
}
