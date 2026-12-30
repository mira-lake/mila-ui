package diffviewer_test

import (
	"fmt"
	"strings"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	examples "github.com/mira-lake/mila-ui/examples/diffviewer"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDiffViewerStatisticsFollowBufferIdentityAndVersion(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("base"), New: editor.NewBuffer("first\nsecond")}
	rev := ui.NewSignal(uint64(0))
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{Revision: rev.Get, Controls: true, CopyNew: true})
	}, 620, 440)
	assertCounts := func(added, deleted int) {
		t.Helper()
		if added == 0 && deleted == 0 {
			if !tt.HasText("没有文本差异") {
				t.Fatal("missing equal-text status")
			}
			return
		}
		a, ok := tt.AccessByRole(ui.RoleGroup, "变更统计")
		if !ok || a.Value != fmt.Sprintf("+%d −%d", added, deleted) {
			t.Fatalf("statistics did not follow current buffers: %+v", a)
		}
	}
	assertCounts(2, 1)
	version := d.New.Version()
	d.New = editor.NewBuffer("base")
	rev.Set(rev.Peek() + 1)
	if d.New.Version() != version {
		t.Fatal("replacement must have the same version")
	}
	tt.Frame()
	assertCounts(0, 0)
	version = d.Old.Version()
	d.Old = editor.NewBuffer("old\nother\nthird")
	rev.Set(rev.Peek() + 1)
	if d.Old.Version() != version {
		t.Fatal("replacement must have the same version")
	}
	tt.Frame()
	assertCounts(1, 3)
	old, new := d.Old, d.New
	d.New.Edit(editor.Edit{Start: 0, End: d.New.Len(), Text: "a\nb\nc\nd"})
	tt.Frame()
	assertCounts(4, 3)
	d.Old.Edit(editor.Edit{Start: 0, End: d.Old.Len(), Text: "a\nb\nc\nd"})
	tt.Frame()
	assertCounts(0, 0)
	for range 3 {
		tt.Frame()
	}
	if d.Old != old || d.New != new || !d.Old.CanUndo() || !d.New.CanUndo() {
		t.Fatal("warm builds replaced buffers or discarded undo")
	}
	if err := tt.Click("复制新版本文本"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "a\nb\nc\nd" {
		t.Fatal("copy did not use the entire edited new document")
	}
	d.Old, d.New = nil, nil
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	assertCounts(0, 0)
	if d.Old == nil || d.New == nil || d.Old.String() != "" || d.New.String() != "" {
		t.Fatal("absent buffers were not initialized to empty editor text")
	}
	old, new = d.Old, d.New
	tt.Frame()
	if d.Old != old || d.New != new {
		t.Fatal("empty buffers were recreated on a warm build")
	}
}

func TestDiffViewerIndependentToolOverlays(t *testing.T) {
	states := [2]editor.DiffState{
		{Old: editor.NewBuffer("first old"), New: editor.NewBuffer("first new")},
		{Old: editor.NewBuffer("second old"), New: editor.NewBuffer("second new")},
	}
	hidden := ui.NewSignal(false)
	order := ui.NewSignalFunc([]int{0, 1}, nil)
	tt := tester(t, func() {
		ui.Column().Style(st.Width(st.Fill)).Children(func() {
			ui.For(order, func(i int) int { return i }, func(i int) {
				ui.Column().Style(st.Width(st.Fill)).Hidden(func() bool { return i == 0 && hidden.Get() }).Children(func() {
					diffviewer.DiffViewer(&states[i], diffviewer.Options{Title: prop.Str(fmt.Sprint(i)), Controls: true, Height: 140})
				})
			})
		})
	}, 700, 680)
	states[0].Find("first")
	states[1].Find("second")
	tt.Frame()
	query := func(want string) ui.Rect {
		t.Helper()
		a, ok := tt.AccessByRole(ui.RoleTextField, "查找内容")
		if !ok || a.Value != want || a.Bounds.H <= 0 {
			t.Fatalf("wrong retained query, want %q: %+v", want, a)
		}
		return a.Bounds
	}
	first := query("first")
	hidden.Set(true)
	tt.Frame()
	query("second")
	hidden.Set(false)
	order.Set([]int{1, 0})
	tt.Frame()
	if query("second").Y != first.Y {
		t.Fatal("reordered overlay did not follow its original owner")
	}
	// The first toolbar now belongs to the second document. Closing its find
	// panel must leave the other document's retained native find state alone.
	if err := tt.Click("查找代码"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if query("first").Y <= first.Y {
		t.Fatal("sibling overlay did not follow its lower native anchor")
	}
	if err := tt.Click("跳转到行"); err != nil {
		t.Fatal(err)
	}
	field, ok := tt.AccessByRole(ui.RoleTextField, "跳转到行")
	if !ok {
		t.Fatal("missing second document's go-to-line input")
	}
	tt.Press(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2}, 0)
	tt.Release(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2})
	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.AccessByRole(ui.RoleTextField, "跳转到行"); ok {
		t.Fatal("Escape did not close only the current go-to-line panel")
	}
	query("first")
}

func TestRevertFollowsHoveredHunk(t *testing.T) {
	const old = "old1\na\nb\nc\nd\nold2"
	d := editor.DiffState{Old: editor.NewBuffer(old), New: editor.NewBuffer("new1\na\nb\nc\nd\nnew2"), Layout: editor.DiffSplit, HunkActions: true}
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 300}) }, 760, 400)
	tt.SetLocale("en")
	tt.Frame()
	var revert ui.Point
	for _, name := range []string{"new1", "new2"} {
		line, ok := tt.AccessByRole(ui.RoleInsertion, name)
		if !ok {
			t.Fatalf("missing insertion %q", name)
		}
		tt.MoveTo(line.Bounds.Center())
		tt.Frame()
		revert = buttonCenter(t, tt, "Revert")
	}
	tt.ClickAt(revert)
	if d.Old.String() != old || d.New.String() != "new1\na\nb\nc\nd\nold2" {
		t.Fatalf("after second revert: old=%q new=%q", d.Old.String(), d.New.String())
	}
}

func TestDiffViewerDefaultHunkActionsMutateOnlyIntendedBuffer(t *testing.T) {
	for _, layout := range []editor.DiffLayout{editor.DiffSplit, editor.DiffUnified} {
		for _, action := range []string{"还原", "采用"} {
			t.Run(fmt.Sprintf("%d/%s", layout, action), func(t *testing.T) {
				oldText, newText := "a\nold\nz", "a\nnew\nextra\nz"
				d := editor.DiffState{Old: editor.NewBuffer(oldText), New: editor.NewBuffer(newText), Layout: layout, HunkActions: true}
				tt := tester(t, func() {
					diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true})
				}, 700, 480)
				old, new := d.Old, d.New
				wantHunk := editor.DiffHunk{OldStart: 1, OldEnd: 2, NewStart: 1, NewEnd: 3}
				if hunks := d.Hunks(); len(hunks) != 1 || hunks[0] != wantHunk {
					t.Fatalf("fixture does not exercise unequal exclusive ranges: %+v", hunks)
				}
				focusNativeCode(t, tt, "New text")
				d.GoToHunk(0)
				tt.Frame()
				tt.Frame()
				if err := tt.Click(action); err != nil {
					t.Fatal(err)
				}
				want := oldText
				if action == "采用" {
					want = newText
				}
				if d.Old != old || d.New != new || d.Old.String() != want || d.New.String() != want || !tt.HasText("没有文本差异") {
					t.Fatal("default hunk action replaced buffers, crossed its range or left stale statistics")
				}
				if _, ok := tt.Find("复制新版本文本"); ok {
					t.Fatal("copy must remain absent without CopyNew")
				}
			})
		}
	}
}

func TestDiffViewerCustomRenderersSurviveToolbarRebuilds(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("old"), New: editor.NewBuffer("new"), HunkActions: true}
	var calls [3]int
	d.RenderFindBar = func(bar ui.Element, f *editor.FindBar) {
		calls[0]++
		editor.DefaultFindBar(bar, f)
	}
	d.RenderGoToLine = func(bar ui.Element, g *editor.GoToLineBar) {
		calls[1]++
		editor.DefaultGoToLine(bar, g)
	}
	d.RenderHunkActions = func(bar ui.Element, a *editor.DiffHunkActions) {
		calls[2]++
		editor.DefaultHunkActions(bar, a)
	}
	controls := ui.NewSignal(true)
	rev := ui.NewSignal(uint64(0))
	tt := tester(t, func() {
		ui.DynamicOn(controls.Get, func(showControls bool) {
			diffviewer.DiffViewer(&d, diffviewer.Options{Revision: rev.Get, Controls: showControls})
		})
	}, 700, 480)
	for range 2 {
		d.GoToHunk(0)
		tt.Frame()
		tt.Frame()
		for _, label := range []string{"查找代码", "跳转到行"} {
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
		}
		before := calls
		controls.Set(false)
		d.HunkActions = false
		rev.Set(rev.Peek() + 1)
		d.Find("new")
		tt.Frame()
		if calls[0] <= before[0] {
			t.Fatal("host find renderer was lost when toolbar detached")
		}
		d.Run(editor.GoToLine)
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		d.HunkActions = true
		rev.Set(rev.Peek() + 1)
		tt.Frame()
		focusNativeCode(t, tt, "New text")
		d.GoToHunk(0)
		tt.Frame()
		tt.Frame()
		if calls[1] <= before[1] || calls[2] <= before[2] {
			t.Fatalf("host go-to-line or hunk renderer was replaced: %v -> %v", before, calls)
		}
		tt.Key(0, ui.KeyEscape)
		controls.Set(true)
		tt.Frame()
	}
}

func TestDiffViewerReplacementResetsScrollAndLineSelection(t *testing.T) {
	for _, layout := range []editor.DiffLayout{editor.DiffSplit, editor.DiffUnified} {
		source := strings.Repeat("unchanged line\n", 100)
		d := editor.DiffState{Old: editor.NewBuffer(source), New: editor.NewBuffer(source + "first"),
			Layout: layout, ExpandUnchanged: true, LineSelection: true}
		rev := ui.NewSignal(uint64(0))
		tt := tester(t, func() {
			diffviewer.DiffViewer(&d, diffviewer.Options{Revision: rev.Get, Height: 180, Controls: true})
		}, 500, 320)
		d.SetScrollY(800)
		d.SetSelectedLines(editor.DiffLineRange{Side: editor.DiffOld, Start: 41, End: 42}, true)
		tt.Frame()
		if d.ScrollY() < 700 {
			t.Fatalf("layout %v: scroll setup failed: %g", layout, d.ScrollY())
		}
		d.New = editor.NewBuffer(source + "replacement")
		rev.Set(rev.Peek() + 1)
		tt.Frame()
		if sel, ok := d.SelectedLines(); ok {
			t.Errorf("layout %v: selection survived source replacement: %+v", layout, sel)
		}
		if d.ScrollY() != 0 {
			t.Errorf("layout %v: replacement inherited scroll %g", layout, d.ScrollY())
		}
	}
}

func TestDiffViewerReplacementWhileUnmounted(t *testing.T) {
	source := strings.Repeat("unchanged line\n", 100)
	d := editor.DiffState{Old: editor.NewBuffer(source), New: editor.NewBuffer(source + "first"), ExpandUnchanged: true, LineSelection: true}
	rev := ui.NewSignal(uint64(0))
	show := ui.NewSignal(true)
	var ctx *ui.Context
	tt := tester(t, func() {
		ctx = ui.Current()
		ctx.SetTheme(theme.Theme(false))
		ui.Show(show.Get, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Revision: rev.Get, Height: 180}) })
	}, 500, 320)
	d.SetScrollY(450)
	d.SetSelectedLines(editor.DiffLineRange{Side: editor.DiffNew, Start: 24, End: 24}, true)
	tt.Frame()
	check := func(step string, y float64) {
		t.Helper()
		rev.Set(rev.Peek() + 1)
		tt.Frame()
		if sel, ok := d.SelectedLines(); !ok || sel.Start != 24 || d.ScrollY() != y {
			t.Errorf("%s: selection %+v scroll %g, want %g", step, sel, d.ScrollY(), y)
		}
	}
	ctx.SetTheme(theme.Theme(true))
	check("theme", 450)
	d.Wrap = true
	check("wrap", 450)
	d.Layout = editor.DiffUnified
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	d.SetScrollY(260)
	check("unified", 260)
	d.Layout = editor.DiffSplit
	check("split", 450)
	d.Layout = editor.DiffUnified
	check("unified again", 260)
	d.Layout = editor.DiffSplit
	check("split again", 450)
	for _, replace := range []bool{false, true} {
		show.Set(false)
		tt.Frame()
		if replace {
			d.New = editor.NewBuffer(source + "second")
			rev.Set(rev.Peek() + 1)
		}
		show.Set(true)
		tt.Frame()
		sel, ok := d.SelectedLines()
		if replace && (ok || d.ScrollY() != 0) {
			t.Errorf("replacement retained selection %+v and scroll %g", sel, d.ScrollY())
		}
		if !replace && (!ok || sel.Start != 24 || d.ScrollY() != 450) {
			t.Fatalf("unchanged remount selection %+v, scroll %g", sel, d.ScrollY())
		}
	}
}

func TestDiffViewerLayoutAfterReplacement(t *testing.T) {
	for _, initial := range []editor.DiffLayout{editor.DiffSplit, editor.DiffUnified} {
		for _, remount := range []bool{false, true} {
			t.Run(fmt.Sprintf("%v/remount=%t", initial, remount), func(t *testing.T) {
				source := strings.Repeat("line\n", 100)
				d := editor.DiffState{Old: editor.NewBuffer(source), New: editor.NewBuffer(source + "one"), ExpandUnchanged: true}
				layout := ui.NewSignal(initial)
				rev := ui.NewSignal(uint64(0))
				show := ui.NewSignal(true)
				tt := tester(t, func() {
					ui.Show(show.Get, func() {
						diffviewer.DiffViewer(&d, diffviewer.Options{Layout: layout.Get, Revision: rev.Get, Height: 180})
					})
				}, 500, 320)
				d.SetScrollY(450)
				tt.Frame()
				if d.ScrollY() != 450 {
					t.Fatal("setup failed")
				}
				other := editor.DiffUnified
				if initial == editor.DiffUnified {
					other = editor.DiffSplit
				}
				layout.Set(other)
				tt.Frame()
				if remount {
					show.Set(false)
					tt.Frame()
				}
				d.Old = editor.NewBuffer(source + "two")
				rev.Set(1)
				show.Set(true)
				tt.Frame()
				layout.Set(initial)
				tt.Frame()
				if y := d.ScrollY(); y != 0 {
					t.Errorf("replacement inherited scroll %g", y)
				}
			})
		}
	}
}

func TestDiffViewerIndependentWindows(t *testing.T) {
	mount := func(d *editor.DiffState, show *ui.Signal[bool]) *ui.Tester {
		return tester(t, func() {
			ui.Show(show.Get, func() { diffviewer.DiffViewer(d, diffviewer.Options{Height: 160, Controls: true}) })
		}, 710, 360)
	}
	makeState := func() *editor.DiffState {
		source := strings.Repeat("line\n", 100)
		return &editor.DiffState{Old: editor.NewBuffer(source), New: editor.NewBuffer(source + "B"), LineSelection: true, ExpandUnchanged: true}
	}
	a, b := makeState(), makeState()
	showA, showB := ui.NewSignal(true), ui.NewSignal(true)
	wa, wb := mount(a, showA), mount(b, showB)
	sel := editor.DiffLineRange{Side: editor.DiffNew, Start: 1, End: 1}
	a.SetSelectedLines(sel, true)
	b.SetSelectedLines(sel, true)
	a.SetScrollY(450)
	b.SetScrollY(250)
	wa.Frame()
	wb.Frame()
	if a.ScrollY() != 450 || b.ScrollY() != 250 {
		t.Fatal("failed to scroll both windows")
	}
	showA.Set(false)
	wa.Frame()
	a.Old = editor.NewBuffer(strings.Repeat("line\n", 100) + "C")
	showA.Set(true)
	wa.Frame()
	wb.Frame()
	if _, ok := a.SelectedLines(); ok || a.ScrollY() != 0 {
		t.Error("first window retained the old comparison position")
	}
	if got, ok := b.SelectedLines(); !ok || got != sel || b.ScrollY() != 250 {
		t.Error("second window lost its comparison position")
	}
}

func TestDiffViewerMountBeforePreviousCleanup(t *testing.T) {
	d := &editor.DiffState{Old: editor.NewBuffer("A"), New: editor.NewBuffer("B"), LineSelection: true}
	first, second := ui.NewSignal(true), ui.NewSignal(false)
	tt := tester(t, func() {
		ui.Column().Children(func() {
			mount := func() { diffviewer.DiffViewer(d, diffviewer.Options{Height: 160, Controls: true}) }
			ui.Show(first.Get, mount)
			ui.Show(second.Get, mount)
		})
	}, 710, 620)
	d.SetSelectedLines(editor.DiffLineRange{Side: editor.DiffNew, Start: 1, End: 1}, true)
	d.New = editor.NewBuffer("D")
	second.Set(true)
	tt.Frame()
	if _, ok := d.SelectedLines(); ok {
		t.Error("stale selection")
	}
	first.Set(false)
	tt.Frame()
	if d.RenderFindBar == nil {
		t.Fatal("late cleanup removed replacement")
	}
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Find in code"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !d.BarOpen() {
		t.Error("replacement find bar not functional")
	}
}

func TestLayoutCallbackRevealsHunk(t *testing.T) {
	for _, mode := range []string{"controlled", "uncontrolled", "programmatic", "offline", "offline-scrolled", "offline-layout", "offline-scroll", "reverse", "reverse-scroll"} {
		t.Run(mode, func(t *testing.T) { checkLayoutNavigation(t, mode) })
	}
}

func checkLayoutNavigation(t *testing.T, mode string) {
	src := strings.Repeat("same\n", 70)
	d := editor.DiffState{
		Old:             editor.NewBuffer(src + "old"),
		New:             editor.NewBuffer(src + "new"),
		ExpandUnchanged: true,
		Editable:        true,
	}
	rev := ui.NewSignal(uint64(0))
	calls := 0
	show := ui.NewSignal(true)
	layout := ui.NewSignal(editor.DiffSplit)
	var getLayout func() editor.DiffLayout
	if mode == "controlled" {
		getLayout = layout.Get
	}
	tt := tester(t, func() {
		ui.Show(show.Get, func() {
			diffviewer.DiffViewer(&d, diffviewer.Options{
				Layout:   getLayout,
				Height:   180,
				Controls: true,
				Revision: rev.Get,
				OnLayoutChange: func(l editor.DiffLayout) {
					calls++
					if mode == "controlled" {
						layout.Set(l)
						d.Layout = l
					}
					if l != editor.DiffUnified || d.Layout != l {
						t.Fatal("layout not committed")
					}

					d.GoToHunk(0)
				},
			})
		})
	}, 700, 360)
	tt.SetLocale("en")
	tt.Frame()
	if mode == "offline-scrolled" || strings.HasPrefix(mode, "reverse") {
		d.SetScrollY(300)
		tt.Frame()
	}
	if strings.HasPrefix(mode, "reverse") {
		d.Layout = editor.DiffUnified
		rev.Set(1)
		tt.Frame()
	}
	if strings.HasPrefix(mode, "offline") {
		show.Set(false)
		tt.Frame()
	}
	d.Old = editor.NewBuffer(src + "other")
	rev.Set(2)
	tt.Frame()
	switch mode {
	case "controlled", "uncontrolled":
		if err := tt.Click("Unified view"); err != nil {
			t.Fatal(err)
		}
		if calls != 1 {
			t.Fatal("missing layout callback")
		}
	case "programmatic":
		d.Layout = editor.DiffUnified
		d.GoToHunk(0)
		rev.Set(3)
	case "reverse", "reverse-scroll":
		d.Layout = editor.DiffSplit
		if mode == "reverse" {
			d.GoToHunk(0)
		} else {
			d.SetScrollY(500)
		}
		rev.Set(3)
	default:
		if mode == "offline-layout" || mode == "offline-scroll" {
			d.Layout = editor.DiffUnified
		}
		if mode == "offline-scroll" {
			d.SetScrollY(500)
		} else {
			d.GoToHunk(0)
		}
		show.Set(true)
	}
	tt.Frame()
	if strings.HasSuffix(mode, "-scroll") {
		if d.ScrollY() != 500 {
			t.Fatalf("lost scroll: %g", d.ScrollY())
		}
		return
	}
	line := d.CursorPos().Line
	y, h := d.ScrollY(), d.ViewportHeight()
	top := d.LineTop(editor.DiffNew, 70)
	t.Logf("calls=%d line=%d top=%g viewport=[%g,%g)",
		calls, line, top, y, y+h)
	if line != 70 || top < y || top >= y+h {
		t.Fatal("layout jump lost")
	}
}

func TestSelectionMadeBetweenViewerMounts(t *testing.T) {
	mode := ui.NewSignal(0)
	d := editor.DiffState{
		Old:             editor.NewBuffer("a\nb\nc"),
		New:             editor.NewBuffer("a\nx\nc"),
		LineSelection:   true,
		ExpandUnchanged: true,
	}

	var events []editor.DiffLineRange
	d.OnLineSelection = func(r editor.DiffLineRange) {
		events = append(events, r)
	}
	escaped := 0
	tt := tester(t, func() {
		ui.Column().Style(st.Width(st.Fill)).OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEscape {
				escaped++
				return true
			}
			return false
		}).Children(func() {
			ui.DynamicOn(mode.Get, func(m int) {
				switch m {
				case 0:
					diffviewer.DiffViewer(&d, diffviewer.Options{Height: 180})
				case 2:
					editor.DiffView(&d).Style(
						st.Width(st.Fill),
						st.Height(180),
					)
				}
			})
		})
	}, 720, 320)
	tt.SetLocale("en")
	tt.Frame()
	mode.Set(1)
	tt.Frame()
	d.New = editor.NewBuffer("a\nnew\nc")
	mode.Set(2)
	tt.Frame()
	p, ok := tt.AccessByRole(ui.RoleTextField, "New text")
	if !ok {
		t.Fatal("no pane")
	}
	tt.ClickAt(ui.Point{
		X: p.Bounds.X + 18,
		Y: p.Bounds.Y + float32(d.LineTop(editor.DiffNew, 1)) + 8,
	})
	want := editor.DiffLineRange{
		Side: editor.DiffNew, Start: 1, End: 1,
	}
	if r, ok := d.SelectedLines(); !ok || r != want ||
		len(events) != 1 || events[0] != want {
		t.Fatalf("setup %v %v %v", r, ok, events)
	}

	mode.Set(1)
	tt.Frame()
	mode.Set(0)
	tt.Frame()
	if r, ok := d.SelectedLines(); !ok || r != want {
		t.Errorf("selection=%v %v events=%v", r, ok, events)
	}

	if err := tt.Focus("New text"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	t.Logf("events=%v outer=%d", events, escaped)
	if len(events) != 2 ||
		events[1] != (editor.DiffLineRange{}) ||
		escaped != 0 {
		t.Error("first Escape did not clear the selected line")
	}
}

func TestExamplesRebindReviewAndSelectionOnRemount(t *testing.T) {
	for _, which := range []string{"08", "10"} {
		t.Run(which, func(t *testing.T) {
			d := editor.DiffState{
				Old: editor.NewBuffer("A0\nend"),
				New: editor.NewBuffer("A1\nend"),
			}

			show := ui.NewSignal(true)
			doc, owner, sent := "A", "", ""
			var sel editor.DiffLineRange
			var h editor.DiffHunk
			var ov, nv uint64
			calls := 0

			tt := tester(t, func() {
				ui.Show(show, func() {
					id := doc

					if which == "08" {
						examples.DiffViewer08(&d, func(r editor.DiffLineRange) {
							calls++
							owner, sel = id, r
						})
					} else {
						examples.DiffViewer10(&d, id, func(s string, k editor.DiffHunk, x, y uint64) {
							calls++
							owner, sent, h, ov, nv = id, s, k, x, y
						})
					}
				})
			}, 960, 560)

			tt.SetLocale("en")

			if _, ok := tt.AccessByRole(ui.RoleInsertion, "A1"); !ok {
				t.Fatal("missing A")
			}

			show.Set(false)
			tt.Frame()

			if _, ok := tt.AccessByRole(ui.RoleTextField, "New text"); ok {
				t.Fatal("still mounted")
			}

			doc = "B"
			d.Old = editor.NewBuffer("head\nB0\nend")
			d.New = editor.NewBuffer("head\nB1\nend")

			show.Set(true)
			tt.Frame()

			row, ok := tt.AccessByRole(ui.RoleInsertion, "B1")
			if !ok || calls != 0 {
				t.Fatal("bad B setup")
			}

			if which == "08" {
				p, ok := tt.AccessByRole(ui.RoleTextField, "Old text")
				if !ok {
					t.Fatal("missing Old")
				}

				tt.ClickAt(ui.Point{
					X: p.Bounds.X + 18,
					Y: p.Bounds.Y +
						float32(d.LineTop(editor.DiffOld, 1)-d.ScrollY()) + 8,
				})

				want := editor.DiffLineRange{Side: editor.DiffOld, Start: 1, End: 1}
				if calls != 1 || owner != "B" || sel != want {
					t.Fatalf("calls=%d owner=%q selection=%+v", calls, owner, sel)
				}
			} else {
				tt.MoveTo(row.Bounds.Center())
				tt.Frame()

				if err := tt.Click("Request review"); err != nil {
					t.Fatal(err)
				}

				want := editor.DiffHunk{OldStart: 1, OldEnd: 2, NewStart: 1, NewEnd: 2}
				if calls != 1 || owner != "B" || sent != "B" || h != want || ov != d.Old.Version() || nv != d.New.Version() {
					t.Fatalf("calls=%d owner=%q doc=%q hunk=%+v versions=%d/%d", calls, owner, sent, h, ov, nv)
				}
			}
		})
	}
}
