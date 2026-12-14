package commandpalette_test

import (
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCommandPaletteMultiTokenFilteringAndNoIconAlignment(t *testing.T) {
	state := commandpalette.State{Open: ui.NewSignal(true), Query: ui.NewSignal("dark theme")}
	items := []commandpalette.Item{
		{ID: "theme-dark", Group: "Appearance", Label: "Switch Theme", Detail: "Enable dark workspace mode"},
		{ID: "theme-light", Group: "Appearance", Label: "Switch Theme", Detail: "Enable light workspace mode"},
		{ID: "open-file", Group: "Files", Label: "Open File", Detail: "Browse local workspace"},
	}

	tt := tester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		ui.Box().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Background((*theme.TokensOf().Peek()).Surface.Canvas)).Children(func() {
			commandpalette.Palette(&state, items, commandpalette.Options{
				Title: prop.Str("Commands"),
			})
		})
	}, 720, 480, true)
	tt.Frame()
	tt.Frame()

	darkOpt, okDark := tt.AccessByRole(ui.RoleListItem, "Switch Theme")
	if !okDark {
		t.Fatal("multi-token query failed to match Switch Theme (dark)")
	}
	if _, okOpen := tt.AccessByRole(ui.RoleListItem, "Open File"); okOpen {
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

func TestCommandPaletteNarrowWrappedDetailsNoHalfClippedBottomRow(t *testing.T) {
	state := commandpalette.State{Open: ui.NewSignal(true)}
	items := []commandpalette.Item{
		{ID: "a", Group: "Workspace Actions", Label: "Synchronize Workspace Configuration", Detail: "Applies pending workspace settings, refreshes cached token palettes, and validates local overrides across active views."},
		{ID: "b", Group: "Workspace Actions", Label: "Inspect Active Keybindings", Detail: "Displays resolved keyboard chords, conflict status, and active scope filters for the current window."},
		{ID: "c", Group: "Workspace Actions", Label: "Export Diagnostic Bundle", Detail: "Packages current state snapshots, layout measurements, and appearance diagnostics into a single archive."},
		{ID: "d", Group: "Navigation", Label: "Jump to Appearance Controls", Detail: "Opens polarity, preset palette, primary accent, and typography settings in the current workspace."},
		{ID: "e", Group: "Navigation", Label: "Reveal Command History", Detail: "Lists recently invoked commands in chronological order so you can re-run or inspect them immediately."},
		{ID: "f", Group: "Navigation", Label: "Reset Layout Dimensions", Detail: "Restores sidebar, tool panel, and reading column widths back to their default desktop proportions."},
	}

	tt := tester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Box().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Background((*theme.TokensOf().Peek()).Surface.Canvas)).Children(func() {
			commandpalette.Palette(&state, items, commandpalette.Options{
				Title:     prop.Str("Commands"),
				Width:     360,
				MaxHeight: 340,
			})
		})
	}, 420, 460, true)
	tt.Frame()
	tt.Frame()
	tt.Frame()

	list, ok := tt.AccessByRole(ui.RoleList, "Commands")
	if !ok {
		t.Fatal("missing Commands listbox")
	}
	visibleCount := 0
	for _, it := range items {
		opt, ok := tt.AccessByRole(ui.RoleListItem, it.Label)
		if !ok || opt.Offscreen {
			continue
		}
		// Any option that starts inside the list viewport must fit completely
		// inside the list's inner bottom boundary (never sliced in half).
		if opt.Bounds.Y < list.Bounds.Y+list.Bounds.H-6 {
			visibleCount++
			if opt.Bounds.Y+opt.Bounds.H > list.Bounds.Y+list.Bounds.H-5.5 {
				t.Fatalf("option %q is clipped at bottom of narrow wrapped list: opt=%+v list=%+v", it.Label, opt.Bounds, list.Bounds)
			}
		}
	}
	if visibleCount == 0 {
		t.Fatal("no visible options found in narrow wrapped command palette")
	}
}
