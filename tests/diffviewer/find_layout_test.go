package diffviewer_test

import (
	"strings"
	"testing"
	"testing/synctest"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func checkFindStrip(t *testing.T, tt *ui.Tester, viewport ui.Rect) ui.Rect {
	t.Helper()
	tt.Frame()
	left, _ := tt.AccessByRole(ui.RoleTextField, "Old text")
	right, _ := tt.AccessByRole(ui.RoleTextField, "New text")
	bar, ok := tt.AccessByRole(ui.RoleToolbar, "Find in code")
	r := bar.Bounds
	if !ok || r.Empty() || r.X != left.Bounds.X || r.X+r.W != right.Bounds.X+right.Bounds.W ||
		r.Y != viewport.Y || r.Y+r.H != left.Bounds.Y || left.Bounds.Y != right.Bounds.Y ||
		r.H+right.Bounds.H != viewport.H {
		t.Log(tt.Texts())
		t.Fatalf("find strip %+v, panes %+v and %+v in original viewport %+v", r, left.Bounds, right.Bounds, viewport)
	}
	return r
}

func TestDiffViewerFindBarResizesAtLastVisibleMatch(t *testing.T) {
	for _, name := range []string{"new", "old", "from left"} {
		t.Run(name, func(t *testing.T) {
			const hit = "needle\n"
			pad := strings.Repeat("row\n", 8)
			middle, tail := strings.Repeat("more\n", 15), strings.Repeat("end\n", 9)
			// At the same relative row after a manual scroll there is
			// another match. It must not take over as the scroll target.
			first := "first needle\n" + pad + "old end\n" + middle + "needle further down\n" + tail
			last := "new head\n" + pad + hit + middle + "other\n" + tail
			d := editor.DiffState{Old: editor.NewBuffer(first), New: editor.NewBuffer(last), Editable: true, ExpandUnchanged: true, NoCaretFind: true, HunkActions: true}
			side, focus, status := editor.DiffNew, "New text", "3 of 3"
			if name == "old" {
				d.Old, d.New = d.New, d.Old
				side, status = editor.DiffOld, "1 of 3"
			}
			if name == "from left" {
				focus = "Old text"
			}
			tt := tester(t, func() {
				diffviewer.DiffViewer(&d, diffviewer.Options{Height: 241})
			}, 634, 420)
			tt.SetLocale("en")
			base, _ := tt.AccessByRole(ui.RoleTextField, focus)
			focusNativeCode(t, tt, focus)
			tt.Key(ui.Cmd, ui.KeyF)
			tt.Type("needle")
			if side == editor.DiffOld {
				tt.Key(ui.Shift, ui.KeyEnter)
			}
			check := func(field string) ui.Rect {
				t.Helper()
				bar := checkFindStrip(t, tt, base.Bounds)
				y, z := d.LineTop(side, 9)-d.ScrollY(), d.LineTop(side, 10)-d.ScrollY()
				if !tt.Focused(field) || !tt.HasText(status) || y < 0 || z > d.ViewportHeight() {
					t.Errorf("match %s at %g..%g in %g, focus %s=%v, labels %v", status, y, z, d.ViewportHeight(), field, tt.Focused(field), tt.Texts())
				}
				return bar
			}
			original := check("Find text")
			toggle := func() {
				t.Helper()
				if err := tt.Click("Find and replace"); err != nil {
					t.Fatal(err)
				}
			}
			toggle()
			check("Replacement text")
			field, _ := tt.AccessByRole(ui.RoleTextField, "Replacement text")
			btn, _ := tt.AccessByRole(ui.RoleButton, "Replace all")
			if btn.Bounds.Empty() || btn.Bounds.Y >= field.Bounds.Y+field.Bounds.H {
				t.Errorf("wide replace row split: %+v and %+v", field.Bounds, btn.Bounds)
			}
			tt.Type("value")
			tt.Resize(278, 420)
			tt.Frame()
			check("Replacement text")
			tt.Resize(634, 420)
			tt.Frame()
			check("Replacement text")
			toggle()
			if closed := check("Find text"); closed != original {
				t.Fatalf("find did not regain its size: %+v vs %+v", closed, original)
			}
			d.SetScrollY(320)
			tt.Frame()
			toggle()
			checkFindStrip(t, tt, base.Bounds)
			if d.ScrollY() != 320 {
				t.Errorf("replacing undid manual scroll: %g", d.ScrollY())
			}
		})
	}
}

func TestDiffViewerFindBarFitRevision(t *testing.T) {
	text := strings.Repeat("word\n", 12)
	d := editor.DiffState{Old: editor.NewBuffer(text), New: editor.NewBuffer(text)}
	rev := ui.NewSignal(uint64(0))
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{Height: 210, Revision: rev.Get})
	}, 804, 510)
	tt.SetLocale("en")
	base, _ := tt.AccessByRole(ui.RoleTextField, "New text")
	open := func() {
		focusNativeCode(t, tt, "New text")
		tt.Key(ui.Cmd, ui.KeyF)
		tt.Type("word")
	}
	fit := func(on bool) {
		d.FitContent = on
		rev.Set(rev.Peek() + 1)
		tt.Frame()
		tt.Frame()
	}
	open()
	checkFindStrip(t, tt, base.Bounds)
	for _, closed := range []bool{false, true} {
		if closed {
			tt.Key(0, ui.KeyEscape)
		}
		fit(true)
		if closed {
			open()
		}
		pane, _ := tt.AccessByRole(ui.RoleTextField, "New text")
		panel, ok := tt.AccessByRole(ui.RoleToolbar, "Find in code")
		field, _ := tt.AccessByRole(ui.RoleTextField, "Find text")
		if !ok || !field.Focused || field.Value != "word" || panel.Bounds.Empty() || panel.Bounds.Intersect(pane.Bounds) != panel.Bounds || pane.Bounds.Y != base.Bounds.Y {
			t.Errorf("fitted pane %+v, panel %+v, field %+v", pane.Bounds, panel.Bounds, field)
		}
		fit(false)
		checkFindStrip(t, tt, base.Bounds)
	}
}

func TestReadOnlyPreviewDefaultFindBarHost(t *testing.T) {
	text := strings.Repeat("word\n", 20)
	d := &editor.DiffState{Old: editor.NewBuffer(text), New: editor.NewBuffer(text)}
	rev := ui.NewSignal(uint64(0))
	tt := reducedTester(t, func() {
		diffviewer.ReadOnlyPreview(d, diffviewer.PreviewOptions{Revision: rev.Get, Height: 220})
	}, 800, 510)
	tt.SetLocale("en")
	base, _ := tt.AccessByRole(ui.RoleTextField, "New text")
	focusNativeCode(t, tt, "New text")
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("word")
	checkFindStrip(t, tt, base.Bounds)
	d.RenderFindBar = func(slot ui.Element, f *editor.FindBar) {
		slot.Style(s.Width(140))
		f.QueryInput(ui.TextInput(f.Query())).Element.Label("File search").AutoFocus()
	}
	rev.Set(1)
	tt.Frame()
	tt.Frame()
	custom, ok := tt.AccessByRole(ui.RoleTextField, "File search")
	pane, _ := tt.AccessByRole(ui.RoleTextField, "New text")
	if !ok || custom.Value != "word" || !custom.Focused || custom.Bounds.Empty() || custom.Bounds.Intersect(pane.Bounds) != custom.Bounds || pane.Bounds != base.Bounds {
		t.Errorf("custom panel %+v in pane %+v", custom, pane.Bounds)
	}
	d.RenderFindBar = nil
	rev.Set(2)
	tt.Frame()
	checkFindStrip(t, tt, base.Bounds)
	field, _ := tt.AccessByRole(ui.RoleTextField, "Find text")
	if !field.Focused || field.Value != "word" {
		t.Errorf("default query not restored: %+v", field)
	}
	d.New = editor.NewBuffer("word in replacement")
	rev.Set(3)
	tt.Frame()
	tt.Frame()
	pane, _ = tt.AccessByRole(ui.RoleTextField, "New text")
	if pane.Value != d.New.String() {
		t.Fatalf("stale preview source %q", pane.Value)
	}
	if _, ok := tt.AccessByRole(ui.RoleToolbar, "Find in code"); ok {
		checkFindStrip(t, tt, base.Bounds)
	} else if pane.Bounds != base.Bounds {
		t.Fatalf("closed preview left an inset: %+v", pane.Bounds)
	}
}

func TestDiffViewerFindBarKeepsHunksBelowStrip(t *testing.T) {
	tail := strings.Repeat("common\n", 24)
	d := editor.DiffState{
		Old: editor.NewBuffer("name := before\n" + tail), New: editor.NewBuffer("name := after\n" + tail),
		Indicators: editor.DiffClassic, HunkActions: true, Editable: true, ExpandUnchanged: true, NoCaretFind: true,
	}
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 230}) }, 710, 380)
	tt.SetLocale("en")
	focusNativeCode(t, tt, "New text")
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Frame()
	text, _ := tt.AccessByRole(ui.RoleTextField, "Old text")
	p := ui.Point{X: text.Bounds.X + 84, Y: text.Bounds.Y + 3}
	tt.MoveTo(p)
	tt.Frame()
	before := tt.Image()
	d.SetScrollY(12)
	tt.Frame()
	tt.MoveTo(p)
	tt.Frame()
	bar, ok := tt.AccessByRole(ui.RoleButton, "Revert")
	if !ok || bar.Bounds.Y < text.Bounds.Y {
		now, _ := tt.AccessByRole(ui.RoleTextField, "Old text")
		t.Fatalf("hunk action %+v overlaps strip above %+v, new pane %v", bar.Bounds, text.Bounds, now.Bounds)
	}
	after := tt.Image()
	field, _ := tt.AccessByRole(ui.RoleTextField, "Find text")
	for y := int(text.Bounds.Y) - 12; y < int(text.Bounds.Y); y++ {
		for x := int(field.Bounds.X + field.Bounds.W/4); x < int(field.Bounds.X+field.Bounds.W); x++ {
			if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
				t.Fatalf("scrolled word changed find strip at %d,%d", x, y)
			}
		}
	}
}

func TestDiffViewerFindBarAboveNoteDivider(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer(""), New: editor.NewBuffer("text"),
		Annotations:      []editor.DiffAnnotation{{Side: editor.DiffOld, Height: 24}},
		RenderAnnotation: func(editor.DiffAnnotation) { ui.Text("note") },
	}
	rev := ui.NewSignal(uint64(0))
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 230, Revision: rev.Get}) }, 720, 380)
	tt.SetLocale("en")
	focusNativeCode(t, tt, "New text")
	tt.Key(ui.Cmd, ui.KeyF)
	toggle, _ := tt.AccessNamed("Match case")
	at := toggle.Bounds.Center()
	close := buttonCenter(t, tt, "Close find")
	if next := buttonCenter(t, tt, "Next match"); next.X >= close.X || next.Y != close.Y {
		t.Fatalf("Close %v must follow Next %v", close, next)
	}
	left, _ := tt.AccessByRole(ui.RoleTextField, "Old text")
	right, _ := tt.AccessByRole(ui.RoleTextField, "New text")
	d.SplitPercent = (at.X - left.Bounds.X - .5) * 100 / (left.Bounds.W + right.Bounds.W)
	rev.Set(1)
	tt.Frame()
	left, _ = tt.AccessByRole(ui.RoleTextField, "Old text")
	if edge := left.Bounds.X + left.Bounds.W; at.X < edge-2 || at.X > edge+2 {
		t.Fatalf("divider %v not behind toggle %v", edge, at)
	}
	tt.ClickAt(at)
	if after, _ := tt.AccessNamed("Match case"); after.Checked == toggle.Checked {
		t.Fatal("divider took press on toggle")
	}
	tt.ClickAt(close)
	if d.BarOpen() {
		t.Fatal("close did not dismiss Find")
	}
}

func TestDiffViewerReplacementAlignsWithQuery(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("old"), New: editor.NewBuffer("new"), Editable: true}
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{}) }, 472, 420)
	tt.SetLocale("en")
	focusNativeCode(t, tt, "New text")
	tt.Key(ui.Cmd, ui.KeyF)
	if err := tt.Click("Find and replace"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ locale, query, repl, current, all string }{
		{"en", "Find text", "Replacement text", "Replace current", "Replace all"},
		{"zh-Hans", "查找内容", "替换内容", "替换当前", "全部替换"},
	} {
		tt.SetLocale(tc.locale)
		for _, width := range []float32{472, 880} {
			tt.Resize(width, 420)
			tt.Frame()
			q, _ := tt.AccessByRole(ui.RoleTextField, tc.query)
			r, _ := tt.AccessByRole(ui.RoleTextField, tc.repl)
			one, _ := tt.AccessByRole(ui.RoleButton, tc.current)
			all, _ := tt.AccessByRole(ui.RoleButton, tc.all)
			adjacent := func(a, b ui.Rect) bool {
				gap := b.X - (a.X + a.W)
				return !b.Empty() && gap >= 0 && gap <= 6 && a.Center().Y == b.Center().Y
			}
			if q.Bounds.Empty() || r.Bounds.X != q.Bounds.X || r.Bounds.W != q.Bounds.W || r.Bounds.Y < q.Bounds.Y+q.Bounds.H ||
				!adjacent(r.Bounds, one.Bounds) || !adjacent(one.Bounds, all.Bounds) {
				t.Errorf("%s at %g: query %v, replacement %v, actions %v %v", tc.locale, width, q.Bounds, r.Bounds, one.Bounds, all.Bounds)
			}
		}
	}
}

func TestDiffViewerFindCountFits(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("old"), New: editor.NewBuffer("needle needle"), Editable: true, NoCaretFind: true}
	const count = "第 2 项，共 2 项"
	var width float32
	tt := tester(t, func() {
		typ := theme.TokensOf().Peek().Typography
		width = ui.Current().ShapeText(count, s.Of(s.Font(typ.UIFont), s.FontSize(typ.Caption), s.FontFeatures("tnum")), 0).Width
		diffviewer.DiffViewer(&d, diffviewer.Options{})
	}, 472, 420)
	tt.SetLocale("en")
	focusNativeCode(t, tt, "New text")
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("needle")
	tt.SetLocale("zh-Hans")
	tt.Frame()
	status, ok := tt.AccessByRole(ui.RoleStatus, count)
	if !ok || status.Bounds.W-8 < width {
		t.Fatalf("count %q has %g available, needs %g: %v", count, status.Bounds.W-8, width, tt.Texts())
	}
}

func TestDiffViewerFindBarNarrowOpen(t *testing.T) {
	for _, replace := range []bool{false, true} {
		body := strings.Repeat("line\n", 9) + "needle\n" + strings.Repeat("more\n", 10)
		d := editor.DiffState{Old: editor.NewBuffer(body), New: editor.NewBuffer(body), Editable: true}
		tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 241}) }, 318, 430)
		tt.SetLocale("en")
		pane, _ := tt.AccessByRole(ui.RoleTextField, "New text")
		if err := tt.Focus("New text"); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Ctrl, ui.KeyG)
		tt.Type("10")
		tt.Key(0, ui.KeyEnter)
		switch {
		case !replace:
			tt.Key(ui.Cmd, ui.KeyF)
		case ui.Cmd == ui.Super:
			tt.Key(ui.Cmd|ui.Alt, ui.KeyF)
		default:
			tt.Key(ui.Ctrl, ui.KeyH)
		}
		tt.Frame()
		checkFindStrip(t, tt, pane.Bounds)
		field, _ := tt.AccessByRole(ui.RoleTextField, "Find text")
		_, opened := tt.AccessByRole(ui.RoleTextField, "Replacement text")
		if !field.Focused || field.Value != "needle" || opened != replace || d.LineTop(editor.DiffNew, 10)-d.ScrollY() > d.ViewportHeight() || d.LineTop(editor.DiffNew, 9) < d.ScrollY() {
			t.Fatalf("replace %v got %v, query %q focus %v, row %g in %g", replace, opened, field.Value, field.Focused, d.LineTop(editor.DiffNew, 9)-d.ScrollY(), d.ViewportHeight())
		}
	}
}

func TestFloatingDiffPanelOwnsClicks(t *testing.T) {
	for _, tc := range []struct {
		close string
		cmd   editor.Command
	}{{"Close find", editor.Find}, {"Close go to line", editor.GoToLine}} {
		t.Run(tc.close, func(t *testing.T) {
			d := editor.DiffState{Old: editor.NewBuffer("common\nold\ncommon"), New: editor.NewBuffer("common\nnew\ncommon"), HunkActions: true, FitContent: tc.cmd == editor.Find}
			tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 210}) }, 580, 340)
			tt.SetLocale("en")
			focusNativeCode(t, tt, "New text")
			d.Run(tc.cmd)
			tt.Frame()
			tt.Frame()
			old, _ := tt.AccessByRole(ui.RoleTextField, "Old text")
			tt.MoveTo(ui.Point{X: old.Bounds.X + 90, Y: old.Bounds.Y + 30})
			tt.Frame()
			tt.Frame()
			pt := buttonCenter(t, tt, tc.close)
			tt.ClickAt(pt)
			if d.BarOpen() || d.Old.String() != "common\nold\ncommon" || d.New.String() != "common\nnew\ncommon" {
				t.Fatalf("panel open %v after click at %v, buffers %q / %q", d.BarOpen(), pt, d.Old.String(), d.New.String())
			}
		})
	}
}

func TestFloatingDiffPanelCancelsHunkPress(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("old"), New: editor.NewBuffer("new"), HunkActions: true, RenderHunkActions: editor.DefaultHunkActions}
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 210}) }, 720, 340)
	focusNativeCode(t, tt, "New text")
	pt := buttonCenter(t, tt, "Revert change")
	tt.Press(pt, 0)
	d.Run(editor.GoToLine)
	tt.Frame()
	if !d.BarOpen() {
		t.Fatal("go to line did not open")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if d.BarOpen() {
		t.Fatal("go to line did not close")
	}
	tt.Release(pt)
	if d.New.String() != "new" {
		t.Fatalf("press survived the panel: %q", d.New.String())
	}
}

func TestFindLargePeerRegexReturnsAfterResize(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { checkPeerResize(t, "resize") })
}

func TestFindLargePeerRegexHonorsManualScroll(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { checkPeerResize(t, "scroll") })
}

func TestPeerRevealAcrossFlagRefresh(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { checkPeerResize(t, "flags") })
}

func TestPeerRevealAfterGeometryChange(t *testing.T) {
	for _, action := range []string{"wrap", "fit"} {
		t.Run(action, func(t *testing.T) { synctest.Test(t, func(t *testing.T) { checkPeerResize(t, action) }) })
	}
}

func checkPeerResize(t *testing.T, action string) {
	rev := ui.NewSignal(uint64(0))
	d := editor.DiffState{
		Old:    editor.NewBuffer(strings.Repeat("old\n", 9) + "needle\n" + strings.Repeat("old\n", 500)),
		New:    editor.NewBuffer(strings.Repeat("new\n", 510)),
		Layout: editor.DiffSplit, Editable: true, ExpandUnchanged: true, NoCaretFind: true,
	}
	var ctx *ui.Context
	tt := tester(t, func() {
		ctx = ui.Current()
		diffviewer.DiffViewer(&d, diffviewer.Options{Height: 241, Revision: rev.Get})
	}, 640, 420)
	tt.SetLocale("en")
	tt.Frame()
	focusNativeCode(t, tt, "New text")
	tt.Key(ui.Cmd, ui.KeyF)
	d.SetFindQuery(editor.FindQuery{Text: "need.e", Regexp: true})
	tt.Frame()
	if err := tt.Focus("Find text"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Frame()
	before, height := d.ScrollY(), d.ViewportHeight()
	if !tt.HasText("1 of 1") || d.LineTop(editor.DiffOld, 10) > before+height {
		t.Fatal("peer match not initially visible")
	}
	if err := tt.Click("Find and replace"); err != nil {
		t.Fatal(err)
	}
	if d.ViewportHeight() == height {
		tt.Frame()
	}
	if d.ViewportHeight() >= height || d.ScrollY() != before {
		t.Fatalf("resize did not yield before peer search: height %g, scroll %g", d.ViewportHeight(), d.ScrollY())
	}
	if action == "scroll" {
		d.SetScrollY(80)
	} else if action == "wrap" || action == "fit" {
		d.Wrap = action == "wrap"
		d.FitContent = action == "fit"
		rev.Set(1)
		ui.Flush()
	} else if action == "flags" {
		d.Flagged = []editor.DiffFlag{{Side: editor.DiffNew, First: 40, Last: 40}}
		rev.Set(1)
		ui.Flush()
	}
	synctest.Wait()
	var pending float64
	ctx.Post(func() { pending = d.ScrollY() })
	tt.Frame()
	if action == "wrap" || action == "fit" {
		if pending != before || d.ScrollY() != before {
			t.Fatalf("reveal used old geometry: scroll %g before layout, %g after", pending, d.ScrollY())
		}
		return
	}
	if action == "scroll" {
		if d.ScrollY() != 80 {
			t.Fatalf("late match moved manual scroll to %g", d.ScrollY())
		}
		return
	}
	if bottom := d.LineTop(editor.DiffOld, 10); bottom > d.ScrollY()+d.ViewportHeight() {
		t.Fatalf("peer match remains hidden at %g", bottom)
	}
}

func TestUnifiedFindShowsTruncatedCount(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("before"), New: editor.NewBuffer(strings.Repeat(strings.Repeat("cat ", 100)+"\n", 1001)), Layout: editor.DiffUnified}
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 260, Controls: true}) }, 920, 440)
	tt.SetLocale("en")
	clickEditingTool(t, tt, "Find in code")
	tt.Type("cat")
	tt.Frame()
	if !tt.HasText("1 of 100,000+") {
		t.Fatal(tt.Texts())
	}
}
