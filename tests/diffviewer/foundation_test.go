package diffviewer_test

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDiffViewerFramelessOmitsOuterBorder(t *testing.T) {
	render := func(frameless bool) color.RGBA {
		d := editor.DiffState{
			Old:    editor.NewBuffer("alpha\nbeta\n"),
			New:    editor.NewBuffer("alpha\ngamma\n"),
			Layout: editor.DiffUnified,
		}
		tt := tester(t, func() {
			tok := theme.TokensOf().Peek()
			ui.Column().Style(st.Size(st.Fill)).Style(st.Background(tok.Surface.Canvas)).Style(st.Padding(12)).Children(func() {
				diffviewer.DiffViewer(&d, diffviewer.Options{
					HideHeader: true,
					HideStatus: true,
					Height:     120,
					Frameless:  frameless,
				})
			})
		}, 400, 180)
		img := tt.Image()
		// Top border line sits at y=12 across the horizontal midpoint x=200.
		r, g, b, a := img.At(200, 12).RGBA()
		return color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
	}

	framedTop := render(false)
	framelessTop := render(true)
	if framedTop == framelessTop {
		t.Fatalf("expected Frameless top edge to differ from bordered card edge, both were %+v", framedTop)
	}

	// Verify frameless edge pixel matches the adjacent interior top line and has no rounded outer corner cut.
	d := editor.DiffState{
		Old:    editor.NewBuffer("alpha\n"),
		New:    editor.NewBuffer("alpha\n"),
		Layout: editor.DiffUnified,
	}
	tt := tester(t, func() {
		tok := theme.TokensOf().Peek()
		ui.Column().Style(st.Size(st.Fill)).Style(st.Background(tok.Selection.Mark)).Style(st.Padding(12)).Children(func() {
			diffviewer.DiffViewer(&d, diffviewer.Options{
				HideHeader: true,
				HideStatus: true,
				Height:     120,
				Frameless:  true,
			})
		})
	}, 400, 180)
	img := tt.Image()
	outerBg := img.At(4, 4)
	corner := img.At(12, 12)
	if corner == outerBg {
		t.Fatalf("expected sharp Radius(0) corner at (12,12), but matched outer background %v", outerBg)
	}
}

func TestDiffStatsOmitZero(t *testing.T) {
	cases := []struct {
		name        string
		added       uint64
		deleted     uint64
		omitZero    bool
		variant     diffviewer.StatsVariant
		wantAddText bool
		wantDelText bool
		wantValue   string
	}{
		{
			name:        "added only omitted",
			added:       7,
			deleted:     0,
			omitZero:    true,
			variant:     diffviewer.StatsNumbers,
			wantAddText: true,
			wantDelText: false,
			wantValue:   "+7 −0",
		},
		{
			name:        "deleted only omitted",
			added:       0,
			deleted:     4,
			omitZero:    true,
			variant:     diffviewer.StatsNumbers,
			wantAddText: false,
			wantDelText: true,
			wantValue:   "+0 −4",
		},
		{
			name:        "both nonzero retained",
			added:       7,
			deleted:     4,
			omitZero:    true,
			variant:     diffviewer.StatsNumbers,
			wantAddText: true,
			wantDelText: true,
			wantValue:   "+7 −4",
		},
		{
			name:        "both zero retained",
			added:       0,
			deleted:     0,
			omitZero:    true,
			variant:     diffviewer.StatsNumbers,
			wantAddText: true,
			wantDelText: true,
			wantValue:   "+0 −0",
		},
		{
			name:        "compact added only omitted",
			added:       1500,
			deleted:     0,
			omitZero:    true,
			variant:     diffviewer.StatsCompact,
			wantAddText: true,
			wantDelText: false,
			wantValue:   "+1500 −0",
		},
		{
			name:        "default keeps zero",
			added:       7,
			deleted:     0,
			omitZero:    false,
			variant:     diffviewer.StatsNumbers,
			wantAddText: true,
			wantDelText: true,
			wantValue:   "+7 −0",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tt := tester(t, func() {
				diffviewer.DiffStats(diffviewer.DiffCounts{
					Added:   tc.added,
					Deleted: tc.deleted,
					Status:  diffviewer.StatsComplete,
				}, diffviewer.DiffStatsOptions{
					Label:    prop.Str("File delta"),
					Variant:  tc.variant,
					OmitZero: tc.omitZero,
				})
			}, 300, 80)
			tt.SetLocale("en")

			role := ui.RoleGroup
			if tc.variant == diffviewer.StatsCompact {
				role = ui.RoleButton
			}
			acc, ok := tt.AccessByRole(role, "File delta")
			if !ok {
				t.Fatalf("missing accessible stats node (role %v)", role)
			}
			if acc.Value != tc.wantValue {
				t.Fatalf("accessible value = %q, want %q", acc.Value, tc.wantValue)
			}
			if !strings.Contains(acc.Description, fmt.Sprintf("%d", tc.added)) || !strings.Contains(acc.Description, fmt.Sprintf("%d", tc.deleted)) {
				t.Fatalf("accessible description missing exact counts: %q", acc.Description)
			}

			addStr := fmt.Sprintf("+%d", tc.added)
			delStr := fmt.Sprintf("−%d", tc.deleted)
			if tc.variant == diffviewer.StatsCompact && tc.added >= 1000 {
				addStr = "+1k"
			}
			if got := tt.HasText(addStr); got != tc.wantAddText {
				t.Fatalf("HasText(%q) = %v, want %v", addStr, got, tc.wantAddText)
			}
			if got := tt.HasText(delStr); got != tc.wantDelText {
				t.Fatalf("HasText(%q) = %v, want %v", delStr, got, tc.wantDelText)
			}
		})
	}
}

func TestDiffViewerShowScopeContext(t *testing.T) {
	t.Run("unique go function scope shown and toggled cleanly", func(t *testing.T) {
		var oldLines, newLines []string
		oldLines = append(oldLines,
			"package demo",
			"",
			"func firstHandler() int {",
			"\treturn 1",
			"}",
			"",
			"func secondHandler(id int) int {",
		)
		newLines = append(newLines,
			"package demo",
			"",
			"func firstHandler() int {",
			"\treturn 2",
			"}",
			"",
			"func secondHandler(id int) int {",
		)
		for i := range 20 {
			line := fmt.Sprintf("\tid += %d", i+1)
			oldLines = append(oldLines, line)
			newLines = append(newLines, line)
		}
		oldLines = append(oldLines, "\treturn id", "}")
		newLines = append(newLines, "\treturn id * 2", "}")

		d := editor.DiffState{
			Old:        editor.NewBuffer(strings.Join(oldLines, "\n") + "\n"),
			New:        editor.NewBuffer(strings.Join(newLines, "\n") + "\n"),
			Layout:     editor.DiffUnified,
			FitContent: true,
		}
		showScope := ui.NewSignal(true)
		rev := ui.NewSignal(uint64(0))
		tt := tester(t, func() {
			ui.DynamicOn(showScope.Get, func(show bool) {
				diffviewer.DiffViewer(&d, diffviewer.Options{
					Revision:         rev.Get,
					HideHeader:       true,
					HideStatus:       true,
					ShowScopeContext: show,
				})
			})
		}, 680, 600)
		tt.SetLocale("en")

		const wantScope = "func secondHandler(id int) int {"
		if !tt.HasText(wantScope) {
			t.Fatalf("expected separator scope hint %q when ShowScopeContext is true", wantScope)
		}
		// Toggling off on the same retained DiffState must hide the hint.
		showScope.Set(false)
		tt.Frame()
		if tt.HasText(wantScope) {
			t.Fatalf("unexpected scope hint %q after ShowScopeContext turned false", wantScope)
		}
		// Toggling back on restores it cleanly.
		showScope.Set(true)
		tt.Frame()
		if !tt.HasText(wantScope) {
			t.Fatalf("expected separator scope hint %q after toggling back on", wantScope)
		}
		// Partial expansion shrinks the gap so it no longer matches the
		// unexpanded length and must omit the hint honestly.
		d.ExpansionLines = 5
		rev.Set(rev.Peek() + 1)
		tt.Frame()
		if err := tt.Click("Expand down"); err != nil {
			t.Fatalf("could not partially expand gap: %v", err)
		}
		if tt.HasText(wantScope) {
			t.Fatalf("expected partially expanded separator to omit scope hint %q", wantScope)
		}
	})

	t.Run("ambiguous equal-length gaps omit scope hint", func(t *testing.T) {
		var oldLines, newLines []string
		appendSection := func(fnName, oldVal, newVal string, pad int) {
			oldLines = append(oldLines, fmt.Sprintf("func %s() int {", fnName))
			newLines = append(newLines, fmt.Sprintf("func %s() int {", fnName))
			for i := range pad {
				line := fmt.Sprintf("\tv := %d", i)
				oldLines = append(oldLines, line)
				newLines = append(newLines, line)
			}
			oldLines = append(oldLines, "\treturn "+oldVal, "}")
			newLines = append(newLines, "\treturn "+newVal, "}")
		}
		appendSection("fnOne", "1", "10", 2)
		appendSection("fnTwo", "2", "20", 16)
		appendSection("fnThree", "3", "30", 16)

		d := editor.DiffState{
			Old:        editor.NewBuffer(strings.Join(oldLines, "\n") + "\n"),
			New:        editor.NewBuffer(strings.Join(newLines, "\n") + "\n"),
			Layout:     editor.DiffUnified,
			FitContent: true,
		}
		tt := tester(t, func() {
			diffviewer.DiffViewer(&d, diffviewer.Options{
				HideHeader:       true,
				HideStatus:       true,
				ShowScopeContext: true,
			})
		}, 680, 800)
		tt.SetLocale("en")

		if tt.HasText("func fnTwo() int {") || tt.HasText("func fnThree() int {") {
			t.Fatal("expected ambiguous equal-length gaps to omit scope hints")
		}
	})

	t.Run("no enclosing scope returns no hint", func(t *testing.T) {
		var oldLines, newLines []string
		oldLines = append(oldLines, "package demo", "var first = 1")
		newLines = append(newLines, "package demo", "var first = 2")
		for i := range 18 {
			line := fmt.Sprintf("var item%d = %d", i, i)
			oldLines = append(oldLines, line)
			newLines = append(newLines, line)
		}
		oldLines = append(oldLines, "var last = 1")
		newLines = append(newLines, "var last = 2")

		d := editor.DiffState{
			Old:        editor.NewBuffer(strings.Join(oldLines, "\n") + "\n"),
			New:        editor.NewBuffer(strings.Join(newLines, "\n") + "\n"),
			Layout:     editor.DiffUnified,
			FitContent: true,
		}
		tt := tester(t, func() {
			diffviewer.DiffViewer(&d, diffviewer.Options{
				HideHeader:       true,
				HideStatus:       true,
				ShowScopeContext: true,
			})
		}, 680, 600)
		tt.SetLocale("en")

		if tt.HasText("package demo") || tt.HasText("var item") {
			t.Fatal("expected plain top-level declarations not to show as scope hints")
		}
	})

	t.Run("custom RenderSeparator is preserved", func(t *testing.T) {
		var oldLines, newLines []string
		oldLines = append(oldLines, "func a() {", "\tx := 1")
		newLines = append(newLines, "func a() {", "\tx := 2")
		for i := range 18 {
			line := fmt.Sprintf("\ty := %d", i)
			oldLines = append(oldLines, line)
			newLines = append(newLines, line)
		}
		oldLines = append(oldLines, "\tz := 1", "}")
		newLines = append(newLines, "\tz := 2", "}")

		customCalled := false
		d := editor.DiffState{
			Old:        editor.NewBuffer(strings.Join(oldLines, "\n") + "\n"),
			New:        editor.NewBuffer(strings.Join(newLines, "\n") + "\n"),
			Layout:     editor.DiffUnified,
			FitContent: true,
			RenderSeparator: func(sep ui.Element, _ *editor.DiffSeparator) {
				customCalled = true
				sep.Children(func() { ui.Text("CUSTOM_SEP") })
			},
		}
		tt := tester(t, func() {
			diffviewer.DiffViewer(&d, diffviewer.Options{
				HideHeader:       true,
				HideStatus:       true,
				ShowScopeContext: true,
			})
		}, 680, 600)
		if !customCalled || !tt.HasText("CUSTOM_SEP") {
			t.Fatal("expected caller-owned RenderSeparator to remain active")
		}
	})

	t.Run("partial expansion never steals another gap's scope hint", func(t *testing.T) {
		var oldLines, newLines []string
		// Hunk 1 at line 1.
		oldLines = append(oldLines, "package demo", "var start = 1")
		newLines = append(newLines, "package demo", "var start = 2")
		// Gap A: 26 unchanged lines (with default ctx=3 -> 20 hidden lines) inside func Alpha.
		oldLines = append(oldLines, "", "func Alpha(x int) int {")
		newLines = append(newLines, "", "func Alpha(x int) int {")
		for i := range 24 {
			line := fmt.Sprintf("\tx += %d", i+1)
			oldLines = append(oldLines, line)
			newLines = append(newLines, line)
		}
		// Hunk 2.
		oldLines = append(oldLines, "\treturn x")
		newLines = append(newLines, "\treturn x * 2")
		// Gap B: 16 unchanged lines (with default ctx=3 -> 10 hidden lines) inside func Beta.
		oldLines = append(oldLines, "}", "", "func Beta(y int) int {")
		newLines = append(newLines, "}", "", "func Beta(y int) int {")
		for i := range 13 {
			line := fmt.Sprintf("\ty += %d", i+1)
			oldLines = append(oldLines, line)
			newLines = append(newLines, line)
		}
		// Hunk 3.
		oldLines = append(oldLines, "\treturn y", "}")
		newLines = append(newLines, "\treturn y * 3", "}")

		const alphaScope = "func Alpha(x int) int {"
		const betaScope = "func Beta(y int) int {"

		// First check both visible simultaneously under FitContent: expanding gap A (20 -> 10)
		// collides with gap B's 10-line length and must NOT display Beta's scope hint.
		d := editor.DiffState{
			Old:            editor.NewBuffer(strings.Join(oldLines, "\n") + "\n"),
			New:            editor.NewBuffer(strings.Join(newLines, "\n") + "\n"),
			Layout:         editor.DiffUnified,
			FitContent:     true,
			ExpansionLines: 10,
		}
		tt := tester(t, func() {
			diffviewer.DiffViewer(&d, diffviewer.Options{
				HideHeader:       true,
				HideStatus:       true,
				ShowScopeContext: true,
			})
		}, 720, 900)
		tt.SetLocale("en")

		if !tt.HasText(alphaScope) || !tt.HasText(betaScope) {
			t.Fatalf("expected initial hints for Alpha (%v) and Beta (%v)", tt.HasText(alphaScope), tt.HasText(betaScope))
		}
		// Click Expand down on the first (topmost) separator (Gap A: 20 -> 10 unmodified lines).
		var expandBtns []ui.AccessInfo
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleButton && n.Name == "Expand down" {
				expandBtns = append(expandBtns, n)
			}
		}
		if len(expandBtns) < 1 {
			t.Fatalf("expected Expand down button on 20-line gap A, got %d", len(expandBtns))
		}
		topBtn := expandBtns[0]
		for _, b := range expandBtns[1:] {
			if b.Bounds.Y < topBtn.Bounds.Y {
				topBtn = b
			}
		}
		tt.ClickAt(ui.Point{X: topBtn.Bounds.X + topBtn.Bounds.W/2, Y: topBtn.Bounds.Y + topBtn.Bounds.H/2})
		tt.Frame()

		// Both separators now collapse 10 unmodified lines; Gap A must NEVER show Beta's scope hint.
		if tt.HasText(alphaScope) {
			t.Fatalf("partially expanded gap A still displayed %q", alphaScope)
		}
		if tt.HasText(betaScope) {
			t.Fatalf("partially expanded gap A collided with 10-line gap B and showed %q", betaScope)
		}

		// Also verify scrolling a partially expanded gap offscreen and remounting it never steals Beta's hint.
		dScroll := editor.DiffState{
			Old:            editor.NewBuffer(strings.Join(oldLines, "\n") + "\n"),
			New:            editor.NewBuffer(strings.Join(newLines, "\n") + "\n"),
			Layout:         editor.DiffUnified,
			FitContent:     false,
			ExpansionLines: 10,
		}
		ttScroll := tester(t, func() {
			diffviewer.DiffViewer(&dScroll, diffviewer.Options{
				HideHeader:       true,
				HideStatus:       true,
				Height:           160,
				ShowScopeContext: true,
			})
		}, 720, 200)
		ttScroll.SetLocale("en")

		if err := ttScroll.Click("Expand down"); err != nil {
			t.Fatalf("click Expand down on scrollable gap A: %v", err)
		}
		ttScroll.Frame()
		// Scroll past gap A so its separator element unmounts, then scroll back to top to remount.
		dScroll.SetScrollY(600)
		ttScroll.Frame()
		dScroll.SetScrollY(0)
		ttScroll.Frame()
		if ttScroll.HasText(betaScope) {
			t.Fatalf("remounted partially expanded gap A stole gap B's scope hint %q", betaScope)
		}
	})
}

func TestDiffViewerFitContentInsideOuterScroll(t *testing.T) {
	var oldLines, newLines []string
	for hunk := range 60 {
		for i := range 4 {
			line := fmt.Sprintf("line_%02d_%02d := %q", hunk, i, "shared context line")
			oldLines = append(oldLines, line)
			newLines = append(newLines, line)
		}
		oldLines = append(oldLines, fmt.Sprintf("old_value_%02d := %d // long comment to exercise wrapped FitContent gutter clipping safely", hunk, hunk))
		newLines = append(newLines, fmt.Sprintf("new_value_%02d := %d // long comment to exercise wrapped FitContent gutter clipping safely", hunk, hunk+100))
	}

	for _, layout := range []struct {
		name string
		mode editor.DiffLayout
	}{
		{name: "unified", mode: editor.DiffUnified},
		{name: "split", mode: editor.DiffSplit},
	} {
		t.Run(layout.name, func(t *testing.T) {
			d := editor.DiffState{
				Old:             editor.NewBuffer(strings.Join(oldLines, "\n") + "\n"),
				New:             editor.NewBuffer(strings.Join(newLines, "\n") + "\n"),
				Layout:          layout.mode,
				FitContent:      true,
				Wrap:            true,
				ExpandUnchanged: true,
			}
			scroll := ui.NewScrollState()
			tt := tester(t, func() {
				ui.ScrollView().Style(st.Size(st.Fill)).TrackScroll(scroll).Children(func() {
					ui.Column().Style(st.Width(st.Fill)).Children(func() {
						// Spacer above tests completely off-screen early exit, then scrolled into view.
						ui.Box().Style(st.Width(st.Fill)).Style(st.Height(400))
						diffviewer.DiffViewer(&d, diffviewer.Options{
							HideHeader: true,
							HideStatus: true,
							Frameless:  true,
						})
					})
				})
			}, 560, 260)

			// Frame 1: viewer is completely below the 260 DIP viewport clip (400 DIP spacer).
			_ = tt.Image()

			// Scroll into middle and lower regions across multiple frames.
			for _, dy := range []float32{600, 1200, 1800} {
				tt.Scroll(ui.Point{X: 280, Y: 130}, 0, dy)
				img := tt.Image()
				if img.Bounds().Dx() != 560 || img.Bounds().Dy() != 260 {
					t.Fatalf("unexpected image bounds after scroll %v: %v", dy, img.Bounds())
				}
			}
			if scroll.Y() <= 0 {
				t.Fatalf("expected outer scroll offset to advance, got %.1f", scroll.Y())
			}

			// Verify visible left gutter edge (x=2, inside continuous gutter tint and clear of digits)
			// distinguishes changed hunks from unchanged context rows when scrolled far down.
			img := tt.Image()
			first := img.At(2, 10)
			varied := false
			for y := 10; y < 250; y += 2 {
				if img.At(2, y) != first {
					varied = true
					break
				}
			}
			if !varied {
				t.Fatal("expected scrolled FitContent gutter column to paint visible hunk tint variation")
			}
		})
	}
}

func TestScopeAcrossEditable(t *testing.T) {
	const header = "func work() {"
	body := "\n" + header + "\n" + strings.Repeat("  work()\n", 20) + "  return"
	d := editor.DiffState{Old: editor.NewBuffer("a" + body + "\n"), New: editor.NewBuffer("b" + body), Layout: editor.DiffUnified, FitContent: true}
	rev := ui.NewSignal(uint64(0))
	edit := ui.NewSignal(false)
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{Revision: rev.Get, Editable: edit.Get, ShowScopeContext: true})
	}, 720, 600)
	for i, on := range []bool{false, true, false} {
		edit.Set(on)
		rev.Set(uint64(i))
		tt.Frame()
		tt.Frame()
		if !tt.HasText(header) {
			t.Errorf("editable %t: %v", on, tt.Texts())
		}
	}
}

func TestScopeAfterNativeCollapse(t *testing.T) {
	const header = "func previous() {"
	body := "\n" + header + "\n" + strings.Repeat("  work()\n", 20)
	d := editor.DiffState{Old: editor.NewBuffer("a" + body + "old"), New: editor.NewBuffer("b" + body + "new"), Layout: editor.DiffUnified, FitContent: true}
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{ShowScopeContext: true}) }, 720, 600)
	if !tt.HasText(header) {
		t.Fatal("initial scope missing")
	}
	d.ExpandAll()
	tt.Frame()
	d.CollapseAll()
	tt.Frame()
	tt.Frame()
	if !tt.HasText(header) {
		t.Fatal("collapsed scope missing")
	}
}
