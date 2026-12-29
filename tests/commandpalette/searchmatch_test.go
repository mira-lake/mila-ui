package commandpalette_test

import (
	"bytes"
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

func TestPaletteHanGapRanking(t *testing.T) {
	state := commandpalette.NewState()
	state.Open.Set(true)
	state.Query.Set("发布清单")
	items := []commandpalette.Item{
		{ID: "a", Label: "发布检查清单"},
		{ID: "b", Label: "发布清单"},
		{ID: "c", Label: "发布前清单"},
		{ID: "d", Label: "发布项目检查清单"},
		{ID: "e", Label: "清单发布"},
		{ID: "f", Label: "发布", Detail: "清单"},
		{ID: "g", Label: "新建文件夹"},
		{ID: "h", Label: "新建"},
	}
	tt := tester(t, func() { commandpalette.Palette(state, items, commandpalette.Options{}) }, 720, 600, true)
	tt.Frame()
	for i, want := range []string{"发布清单", "发布检查清单", "发布前清单"} {
		if i > 0 {
			tt.Key(0, ui.KeyDown)
		}
		if row, ok := tt.AccessByRole(ui.RoleListItem, want); !ok || !row.Selected {
			t.Fatalf("expected %s at rank %d", want, i+1)
		}
	}
	for _, item := range items[3:6] {
		if _, ok := tt.AccessByRole(ui.RoleListItem, item.Label); ok {
			t.Errorf("unexpected match %q", item.Label)
		}
	}
	state.Query.Set("新文件夹")
	tt.Frame()
	if !tt.HasText("新建文件夹") {
		t.Fatal("missing single-character omission")
	}
	state.Query.Set("新夹")
	tt.Frame()
	if tt.HasText("新建文件夹") {
		t.Fatal("short query should stay literal")
	}
}

func TestPaletteHanGapHighlights(t *testing.T) {
	const label = "新建文件夹"
	state := commandpalette.NewState()
	state.Open.Set(true)
	tt := tester(t, func() {
		commandpalette.Palette(state, []commandpalette.Item{{ID: "create", Label: label}}, commandpalette.Options{})
	}, 720, 600, true)
	rendered := func(query string) []byte {
		t.Helper()
		state.Query.Set(query)
		tt.Frame()
		box, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing label for %q", query)
		}
		img := tt.Image()
		var pixels []byte
		for y := int(box.Y); y < int(box.Y+box.H); y++ {
			pixels = append(pixels, img.Pix[img.PixOffset(int(box.X), y):img.PixOffset(int(box.X+box.W), y)]...)
		}
		return pixels
	}
	plain := rendered("")
	split := rendered("新 文件夹")
	if bytes.Equal(plain, split) || !bytes.Equal(split, rendered("新文件夹")) {
		t.Fatal("expected the same two highlighted spans with or without a space")
	}
}
