package changespanel_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func TestChangesPassThroughUnhandledShortcuts(t *testing.T) {
	state := &changespanel.State{}
	data := changespanel.Data{Scope: changespanel.ScopeUncommitted}
	dataSig := ui.NewSignal(&data)
	var parentCmdP int

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		host := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
		host.OnKey(func(ev ui.KeyEvent) bool {
			if (ev.Mods == ui.Cmd || ev.Mods == ui.Ctrl) && ev.Key == ui.KeyP {
				parentCmdP++
				return true
			}
			return false
		})
		host.Children(func() {
			changespanel.Panel(state, dataSig, changespanel.Options{Width: 760})
		})
	}, 760, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	btn, ok := tt.AccessByRole(ui.RoleButton, "Options")
	if !ok {
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleButton && !n.Disabled {
				btn, ok = n, true
				break
			}
		}
	}
	if !ok {
		t.Fatal("missing focusable button in empty Panel")
	}
	tt.Focus(btn.Name)
	tt.Frame()

	tt.Key(ui.Cmd, ui.KeyP)
	tt.Frame()
	if parentCmdP != 1 {
		t.Fatalf("empty Panel swallowed Cmd+P: parentCmdP=%d", parentCmdP)
	}
}

func TestChangesViewedDiscRespectsScopedTokens(t *testing.T) {
	base := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Tokens()
	custom := base
	custom.Text.Primary = s.Hex("#E020B0")
	tokensSig := ui.NewSignal(&custom)
	data := changespanel.Data{
		Scope: changespanel.ScopeUncommitted,
		Files: []changespanel.File{{
			Path: "pkg/a.go", Revision: "r1", Added: 1, Deleted: 0,
			OldText: "a\n", NewText: "a\nb\n",
		}},
	}
	state := &changespanel.State{}
	state.SetViewed("pkg/a.go", "r1", true)
	dataSig := ui.NewSignal(&data)
	tt := panelTester(t, func() {
		theme.WithTokens(tokensSig, func() {
			changespanel.Panel(state, dataSig, changespanel.Options{Width: 640})
		}).Style(s.Size(s.Fill))
	}, 640, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	hdr, ok := tt.Find("a.go")
	if !ok {
		t.Fatal("missing file header text")
	}
	img := tt.Image()
	found := false
	for y := max(0, int(hdr.Y)-8); y < min(320, int(hdr.Y+hdr.H)+8) && !found; y++ {
		for x := int(hdr.X + hdr.W); x < 638; x++ {
			px := img.RGBAAt(x, y)
			if px.R > 160 && px.B > 110 && px.G < 80 {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("Panel viewed disc ignored scoped Text.Primary token")
	}
}

func TestDiffViewSurvivesResize(t *testing.T) {
	var state changespanel.DiffViewState
	var oldB, newB strings.Builder
	for i := range 80 {
		oldB.WriteString("line old " + string(rune('a'+(i%26))) + "\n")
		newB.WriteString("line new " + string(rune('a'+(i%26))) + "\n")
	}
	doc := &changespanel.File{
		Path:    "pkg/big.go",
		OldText: oldB.String(),
		NewText: newB.String(),
	}
	docSig := ui.NewSignal(doc)
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		changespanel.DiffView(&state, docSig, changespanel.DiffViewOptions{})
	}, 920, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	beforeH := state.Diff.ViewportHeight()
	if beforeH <= 0 {
		t.Fatalf("precondition failed: initial ViewportHeight=%.1f", beforeH)
	}
	tt.Resize(920, 620)
	tt.Frame()
	tt.Frame()
	afterH := state.Diff.ViewportHeight()
	if afterH < beforeH+150 {
		t.Fatalf("DiffView ViewportHeight did not follow taller window: before=%.1f after=%.1f", beforeH, afterH)
	}
}

func TestChangesOptionsDirectToggleAfterExternalPrefEdit(t *testing.T) {
	state := &changespanel.State{}
	prefs := &changespanel.Prefs{}
	data := changespanel.Data{
		Scope: changespanel.ScopeUncommitted,
		Files: []changespanel.File{{
			Path: "pkg/a.go", Revision: "r1", Added: 1, OldText: "a\n", NewText: "a\nb\n",
		}},
	}
	opts := changespanel.Options{Width: 760, Prefs: prefs}
	tt := newChangesTester(t, state, &data, &opts, 760, 760, theme.AppearanceDark, "en")

	if err := tt.Click("Panel options"); err != nil {
		t.Fatalf("open panel options menu: %v", err)
	}
	tt.Frame()
	itemRect, ok := tt.Find("Group by folder")
	if !ok {
		t.Fatalf("missing Group by folder item: texts=%v", tt.Texts())
	}
	// Simulate an external preference change while the menu stays open;
	// clicking Group by folder must toggle live prefs.ListMode rather than
	// writing back a stale cached flag from menu build time.
	prefs.ListMode = true
	tt.ClickAt(ui.Point{X: itemRect.X + itemRect.W/2, Y: itemRect.Y + itemRect.H/2})
	tt.Frame()
	if prefs.ListMode {
		t.Fatal("Group by folder overwrote prefs.ListMode with stale cached flag instead of toggling")
	}
}
