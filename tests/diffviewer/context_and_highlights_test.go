package diffviewer_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDiffViewerUnifiedContextExpansionClearsStaleSeparator(t *testing.T) {
	var b strings.Builder
	for j := 1; j <= 100; j++ {
		fmt.Fprintf(&b, "var item%05d = %d\n", j, j)
	}
	oldSrc := b.String()
	newSrc := strings.ReplaceAll(strings.ReplaceAll(oldSrc, "item00008 = 8", "item00008 = 80"), "item00050 = 50", "item00050 = 500")
	d := &editor.DiffState{
		Old:            editor.NewBuffer(oldSrc),
		New:            editor.NewBuffer(newSrc),
		Layout:         editor.DiffUnified,
		ContextLines:   2,
		ExpansionLines: 10,
	}
	tt := ui.NewTester(func(c *ui.Context) {
		diffviewer.DiffViewer(c, d, diffviewer.Options{Title: "config.go", Controls: true, Height: 320})
	}, 720, 420)
	tt.SetLocale("en")
	tt.Frame()

	// Find the top separator ("5 unmodified lines") before hunk 1.
	findSepGroup := func(substr string) (ui.AccessInfo, bool) {
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleGroup && strings.Contains(n.Name, substr) {
				return n, true
			}
		}
		return ui.AccessInfo{}, false
	}
	if _, ok := findSepGroup("5 unmodified lines"); !ok {
		t.Fatal("missing initial top collapsed separator group")
	}
	expandBtn, ok := tt.AccessByRole(ui.RoleButton, "Expand 5 unmodified lines")
	if !ok {
		t.Fatal("missing Expand 5 unmodified lines button")
	}
	tt.ClickAt(expandBtn.Bounds.X+expandBtn.Bounds.W/2, expandBtn.Bounds.Y+expandBtn.Bounds.H/2)

	// Immediately after clicking, the old separator must be cleared from the
	// accessibility tree (no stale collapsed-hunk node).
	if _, stale := findSepGroup("5 unmodified lines"); stale {
		t.Fatal("stale collapsed separator remained in accessibility tree on expansion click frame")
	}
	tt.Frame()
	if _, stale := findSepGroup("5 unmodified lines"); stale {
		t.Fatal("collapsed separator survived after expansion settled")
	}
	if tt.FramePending() {
		t.Fatal("settled unified expansion left an animation frame pending")
	}
	// Verify the revealed first line is painted cleanly without an overpainted separator bar.
	img := tt.Image()
	bg := d.Theme.Background
	topBg := img.RGBAAt(420, int(expandBtn.Bounds.Y+expandBtn.Bounds.H/2))
	if topBg.R != bg.R || topBg.G != bg.G || topBg.B != bg.B {
		t.Fatalf("expanded top region still has overpainted separator fill %v (want editor bg %v)", topBg, bg)
	}

	// Expanding all context via toolbar button must also hide stale separators immediately.
	if _, ok := findSepGroup("unmodified lines"); !ok {
		t.Fatal("expected remaining collapsed separator before Expand all context")
	}
	if err := tt.Click("Expand all context"); err != nil {
		t.Fatal(err)
	}
	if _, stale := findSepGroup("unmodified lines"); stale {
		t.Fatal("toolbar Expand all context left stale separator accessibility node on transition frame")
	}
	tt.Frame()
	if _, stale := findSepGroup("unmodified lines"); stale {
		t.Fatal("toolbar Expand all context left separator after settling")
	}
}

func TestDiffViewerReadOnlySuppressesMatchingBracket(t *testing.T) {
	d := &editor.DiffState{
		Old:      editor.NewBuffer("func f() { return }\n"),
		New:      editor.NewBuffer("func f() { return }\n"),
		Editable: false,
	}
	tt := ui.NewTester(func(c *ui.Context) {
		diffviewer.DiffViewer(c, d, diffviewer.Options{Height: 120, HideHeader: true, HideStatus: true})
	}, 480, 140)
	if d.Theme.MatchingBracket.A != 0 || d.Theme.MatchingBracket == (ui.Color{}) {
		t.Fatalf("read-only diff MatchingBracket = %v, want transparent non-zero sentinel", d.Theme.MatchingBracket)
	}
	d.Editable = true
	tt.Frame()
	if d.Theme.MatchingBracket.A == 0 {
		t.Fatalf("editable diff MatchingBracket remained transparent: %v", d.Theme.MatchingBracket)
	}
}

func TestDiffViewerClassicUnifiedWordHighlightUsesGreenTint(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			d := &editor.DiffState{
				Old:        editor.NewBuffer("var timeout = 10\n"),
				New:        editor.NewBuffer("var timeout = 30\n"),
				Layout:     editor.DiffUnified,
				Indicators: editor.DiffClassic,
			}
			ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				diffviewer.DiffViewer(c, d, diffviewer.Options{Height: 120, HideHeader: true, HideStatus: true})
			}, 480, 140)
			occ := d.Theme.Occurrence
			if occ.A == 0 || occ.G <= occ.R || occ.G <= occ.B {
				t.Fatalf("%s classic unified word highlight is not green-tinted: %v", mode, occ)
			}
		})
	}
}
