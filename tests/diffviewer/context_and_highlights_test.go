package diffviewer_test

import (
	"fmt"
	"strings"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	tt := tester(t, func() {
		diffviewer.DiffViewer(d, diffviewer.Options{Title: prop.Str("config.go"), Controls: true, Height: 320})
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
	tt.ClickAt(ui.Point{X: expandBtn.Bounds.X + expandBtn.Bounds.W/2, Y: expandBtn.Bounds.Y + expandBtn.Bounds.H/2})

	// Immediately after clicking, the old separator must be cleared from the
	// accessibility tree (no stale collapsed-hunk node).
	if _, stale := findSepGroup("5 unmodified lines"); stale {
		t.Fatal("stale collapsed separator remained in accessibility tree on expansion click frame")
	}
	tt.Frame()
	if _, stale := findSepGroup("5 unmodified lines"); stale {
		t.Fatal("collapsed separator survived after expansion settled")
	}
	if tt.FrameRequested() {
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
	rev := ui.NewSignal(uint64(0))
	tt := tester(t, func() {
		diffviewer.DiffViewer(d, diffviewer.Options{Revision: rev.Get, Height: 120, HideHeader: true, HideStatus: true})
	}, 480, 140)
	if d.Theme.MatchingBracket.A != 0 || d.Theme.MatchingBracket == (st.Color{}) {
		t.Fatalf("read-only diff MatchingBracket = %v, want transparent non-zero sentinel", d.Theme.MatchingBracket)
	}
	d.Editable = true
	rev.Set(rev.Peek() + 1)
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
			tester(t, func() {
				theme.AdoptAppearance(app)
				diffviewer.DiffViewer(d, diffviewer.Options{Height: 120, HideHeader: true, HideStatus: true})
			}, 480, 140)
			occ := d.Theme.Occurrence
			if occ.A == 0 || occ.G <= occ.R || occ.G <= occ.B {
				t.Fatalf("%s classic unified word highlight is not green-tinted: %v", mode, occ)
			}
		})
	}
}

func TestDiffViewerClassicSplitWordHighlightAlignsAfterCJKAndEmojiTabs(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tabOld := "中\talpha\n🚀\tgamma\n"
	tabNew := "中\tbeta\n🚀\tdelta\n"
	// With TabSize=4, one CJK rune or one emoji rune occupies 1 rune column,
	// so the following tab expands to 3 spaces in the native editor.
	spaceOld4 := "中   alpha\n🚀   gamma\n"
	spaceNew4 := "中   beta\n🚀   delta\n"

	dTab := &editor.DiffState{
		Old:        editor.NewBuffer(tabOld),
		New:        editor.NewBuffer(tabNew),
		Layout:     editor.DiffSplit,
		Indicators: editor.DiffClassic,
		TabSize:    4,
	}
	dSpace := &editor.DiffState{
		Old:        editor.NewBuffer(spaceOld4),
		New:        editor.NewBuffer(spaceNew4),
		Layout:     editor.DiffSplit,
		Indicators: editor.DiffClassic,
		TabSize:    4,
	}
	rev := ui.NewSignal(uint64(0))
	ttTab := tester(t, func() {
		theme.AdoptAppearance(app)
		diffviewer.DiffViewer(dTab, diffviewer.Options{Revision: rev.Get, Height: 140, HideHeader: true, HideStatus: true})
	}, 760, 160)
	ttSpace := tester(t, func() {
		theme.AdoptAppearance(app)
		diffviewer.DiffViewer(dSpace, diffviewer.Options{Revision: rev.Get, Height: 140, HideHeader: true, HideStatus: true})
	}, 760, 160)

	assertImagesMatch := func(label string) {
		t.Helper()
		imgTab := ttTab.Image()
		imgSpace := ttSpace.Image()
		b := imgTab.Bounds()
		if b != imgSpace.Bounds() {
			t.Fatalf("%s: image bounds mismatch %v vs %v", label, b, imgSpace.Bounds())
		}
		diffs := 0
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				if imgTab.RGBAAt(x, y) != imgSpace.RGBAAt(x, y) {
					diffs++
					if diffs <= 3 {
						t.Errorf("%s: pixel mismatch at (%d,%d): tab=%v space=%v", label, x, y, imgTab.RGBAAt(x, y), imgSpace.RGBAAt(x, y))
					}
				}
			}
		}
		if diffs > 0 {
			t.Fatalf("%s: %d pixels differed between tab-expanded and space-expanded split classic diffs", label, diffs)
		}
	}

	// Verify both the initial render and a cached repaint frame match the space-expanded control.
	assertImagesMatch("tabSize=4 initial")
	ttTab.Frame()
	assertImagesMatch("tabSize=4 cached repaint")

	// Changing TabSize to 8 must invalidate the split word cache and expand to 7 spaces.
	dTab.TabSize = 8
	dSpace.TabSize = 8
	rev.Set(rev.Peek() + 1)
	dSpace.Old.Reset("中       alpha\n🚀       gamma\n")
	dSpace.New.Reset("中       beta\n🚀       delta\n")
	ttTab.Frame()
	ttSpace.Frame()
	assertImagesMatch("tabSize=8 cache invalidation")

	// Editing the new buffer must invalidate the split word cache and repaint the new changed word.
	dTab.New.Reset("中\tomega\n🚀\tdelta\n")
	dSpace.New.Reset("中       omega\n🚀       delta\n")
	ttTab.Frame()
	ttSpace.Frame()
	assertImagesMatch("buffer edit cache invalidation")

	// Prove the word-level tint is actually painted on both panes on both lines
	// by comparing against DiffInlineNone.
	tinted := ttTab.Image()
	dTab.Inline = editor.DiffInlineNone
	rev.Set(rev.Peek() + 1)
	ttTab.Frame()
	plain := ttTab.Image()
	midX := tinted.Bounds().Dx() / 2
	for _, line := range []int{0, 1} {
		y := int(dTab.LineTop(editor.DiffOld, line)) + 6
		oldDiff, newDiff := 0, 0
		for x := 0; x < midX; x++ {
			if tinted.RGBAAt(x, y) != plain.RGBAAt(x, y) {
				oldDiff++
			}
		}
		for x := midX; x < tinted.Bounds().Dx(); x++ {
			if tinted.RGBAAt(x, y) != plain.RGBAAt(x, y) {
				newDiff++
			}
		}
		if oldDiff == 0 || newDiff == 0 {
			t.Fatalf("line %d did not paint word highlight tints on both panes (oldDiff=%d newDiff=%d)", line, oldDiff, newDiff)
		}
	}
}
