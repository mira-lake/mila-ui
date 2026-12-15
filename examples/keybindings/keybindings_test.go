package keybindingsexamples_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	keybindingsexamples "github.com/mira-lake/mila-ui/examples/keybindings"
	"github.com/mira-lake/mila-ui/ui/keybindings"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestKeybindings01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	defaultK := shortcut.NewChord(ui.Cmd, ui.KeyK)
	defaultF := shortcut.NewChord(ui.Cmd, ui.KeyF)
	initial := []keybindings.Item{
		{ID: "nav.palette", Group: "nav", Title: "Command Palette", DefaultScope: "Always", Scope: "Always", Default: defaultK, Chord: defaultK},
		{ID: "editor.find", Group: "editor", Title: "Find in File", DefaultScope: "editorFocus", Scope: "editorFocus", Default: defaultF, Chord: defaultF},
	}
	items := ui.NewSignalFunc(slices.Clone(initial), nil)
	host := &keybindingsexamples.Host{
		Groups: []keybindings.Group{
			{ID: "nav", Title: "Navigation"},
			{ID: "editor", Title: "Editor"},
		},
		Scopes: []keybindings.ScopeOption{
			{ID: "Always", Label: "Always"},
			{ID: "editorFocus", Label: "Editor"},
		},
		Items:         items,
		ScopesOverlap: shortcut.ScopesCollide,
		ApplyChordChange: func(id string, detail shortcut.ChangeDetail) {
			next := slices.Clone(items.Peek())
			for i := range next {
				if next[i].ID == id {
					next[i].Chord = detail.Current
				}
			}
			items.Set(next)
		},
		ApplyScopeChange: func(id, scope string) {
			next := slices.Clone(items.Peek())
			for i := range next {
				if next[i].ID == id {
					next[i].Scope = scope
				}
			}
			items.Set(next)
		},
		AddCustomBinding: func(req keybindings.AddRequest) error {
			next := append(slices.Clone(items.Peek()), keybindings.Item{
				ID: "custom.1", Group: req.Group, Title: req.Title,
				DefaultScope: req.Scope, Scope: req.Scope, Chord: req.Chord, Custom: true,
			})
			items.Set(next)
			return nil
		},
		ResetAll: func() { items.Set(slices.Clone(initial)) },
	}
	defer host.Close()

	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
			keybindingsexamples.Keybindings01(host)
		})
	}, 960, 640)
	defer tt.Close()
	tt.SetLocale("en")

	if !tt.HasText("Command Palette") || !tt.HasText("Find in File") {
		t.Fatal("Keybindings-01 did not render initial rows")
	}
	if err := tt.Click("Add keybinding"); err != nil {
		t.Fatalf("click Add keybinding: %v", err)
	}
	if !host.Panel.AddOpen() {
		t.Fatal("Add keybinding dialog did not open")
	}
	tt.Key(0, ui.KeyEscape)
	if host.Panel.AddOpen() {
		t.Fatal("Escape did not dismiss Add keybinding dialog")
	}
}
