package commandpalette_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCommandPaletteMultiTokenFilteringAndNoIconAlignment(t *testing.T) {
	state := commandpalette.State{Open: true, Query: "dark theme"}
	items := []commandpalette.Item{
		{ID: "theme-dark", Group: "Appearance", Label: "Switch Theme", Detail: "Enable dark workspace mode"},
		{ID: "theme-light", Group: "Appearance", Label: "Switch Theme", Detail: "Enable light workspace mode"},
		{ID: "open-file", Group: "Files", Label: "Open File", Detail: "Browse local workspace"},
	}

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		ui.Box(c).Fill().Background(theme.TokensOf(c).Surface.Canvas).Children(func() {
			commandpalette.Palette(c, &state, items, commandpalette.Options{
				Title: "Commands",
			})
		})
	}, 720, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()

	darkOpt, okDark := tt.AccessByRole(ui.RoleOption, "Switch Theme")
	if !okDark {
		t.Fatal("multi-token query failed to match Switch Theme (dark)")
	}
	if _, okOpen := tt.AccessByRole(ui.RoleOption, "Open File"); okOpen {
		t.Fatal("multi-token query unexpectedly kept Open File")
	}
	// Without leading icons on any visible item, text should start near the row's left padding rather than reserving a blank icon slot.
	lbl, okLbl := tt.Find("Switch Theme")
	if !okLbl {
		t.Fatal("missing Switch Theme text bounds")
	}
	if offset := lbl.X - darkOpt.Bounds.X; offset > 20 {
		t.Fatalf("iconless row kept unexpected leading offset %.1f DIP (label=%+v row=%+v)", offset, lbl, darkOpt.Bounds)
	}
}
