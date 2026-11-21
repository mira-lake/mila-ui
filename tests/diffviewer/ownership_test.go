package diffviewer_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
)

func TestDiffViewerStatisticsFollowBufferIdentityAndVersion(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("base"), New: editor.NewBuffer("first\nsecond")}
	tt := ui.NewTester(func(c *ui.Context) {
		diffviewer.DiffViewer(c, &d, diffviewer.DiffViewerOptions{Controls: true, CopyNew: true})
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
	if d.New.Version() != version {
		t.Fatal("replacement must have the same version")
	}
	tt.Frame()
	assertCounts(0, 0)
	version = d.Old.Version()
	d.Old = editor.NewBuffer("old\nother\nthird")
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
	hidden, reversed := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Children(func() {
			order := []int{0, 1}
			if reversed {
				order = []int{1, 0}
			}
			for _, i := range order {
				ui.Column(c.Key(i)).FillWidth().Hidden(i == 0 && hidden).Children(func() {
					diffviewer.DiffViewer(c, &states[i], diffviewer.DiffViewerOptions{Title: fmt.Sprint(i), Controls: true, Height: 140})
				})
			}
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
	hidden = true
	tt.Frame()
	query("second")
	hidden, reversed = false, true
	tt.Frame()
	if query("second").Y != first.Y {
		t.Fatal("reordered overlay did not follow its original owner")
	}
	// The first toolbar now belongs to the second document. Closing its find
	// panel must leave the other document's retained native find state alone.
	if err := tt.Click("查找代码"); err != nil {
		t.Fatal(err)
	}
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
	tt.Press(field.Bounds.X+field.Bounds.W/2, field.Bounds.Y+field.Bounds.H/2)
	tt.Release(field.Bounds.X+field.Bounds.W/2, field.Bounds.Y+field.Bounds.H/2)
	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.AccessByRole(ui.RoleTextField, "跳转到行"); ok {
		t.Fatal("Escape did not close only the current go-to-line panel")
	}
	query("first")
}

func TestDiffViewerDefaultHunkActionsMutateOnlyIntendedBuffer(t *testing.T) {
	for _, layout := range []editor.DiffLayout{editor.DiffSplit, editor.DiffUnified} {
		for _, action := range []string{"还原", "采用"} {
			t.Run(fmt.Sprintf("%d/%s", layout, action), func(t *testing.T) {
				oldText, newText := "a\nold\nz", "a\nnew\nextra\nz"
				d := editor.DiffState{Old: editor.NewBuffer(oldText), New: editor.NewBuffer(newText), Layout: layout, HunkActions: true}
				tt := ui.NewTester(func(c *ui.Context) {
					diffviewer.DiffViewer(c, &d, diffviewer.DiffViewerOptions{Controls: true})
				}, 700, 480)
				old, new := d.Old, d.New
				wantHunk := editor.DiffHunk{OldStart: 1, OldEnd: 2, NewStart: 1, NewEnd: 3}
				if hunks := d.Hunks(); len(hunks) != 1 || hunks[0] != wantHunk {
					t.Fatalf("fixture does not exercise unequal exclusive ranges: %+v", hunks)
				}
				focusNativeCode(t, tt, "New text")
				d.GoToHunk(0)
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
	d.RenderFindBar = func(c *ui.Context, bar ui.Element, f *editor.FindBar) {
		calls[0]++
		editor.DefaultFindBar(c, bar, f)
	}
	d.RenderGoToLine = func(c *ui.Context, bar ui.Element, g *editor.GoToLineBar) {
		calls[1]++
		editor.DefaultGoToLine(c, bar, g)
	}
	d.RenderHunkActions = func(c *ui.Context, bar ui.Element, a *editor.DiffHunkActions) {
		calls[2]++
		editor.DefaultHunkActions(c, bar, a)
	}
	controls := true
	tt := ui.NewTester(func(c *ui.Context) {
		diffviewer.DiffViewer(c, &d, diffviewer.DiffViewerOptions{Controls: controls})
	}, 700, 480)
	for range 2 {
		d.GoToHunk(0)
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
		controls = false
		d.Find("new")
		tt.Frame()
		if calls[0] <= before[0] {
			t.Fatal("host find renderer was lost when toolbar detached")
		}
		d.Run(editor.GoToLine)
		tt.Frame()
		if calls[1] <= before[1] || calls[2] <= before[2] {
			t.Fatal("host go-to-line or hunk renderer was replaced")
		}
		tt.Key(0, ui.KeyEscape)
		controls = true
		tt.Frame()
	}
}

func TestDiffViewerReplacementResetsScrollAndLineSelection(t *testing.T) {
	for _, layout := range []editor.DiffLayout{editor.DiffSplit, editor.DiffUnified} {
		source := strings.Repeat("unchanged line\n", 100)
		d := editor.DiffState{Old: editor.NewBuffer(source), New: editor.NewBuffer(source + "first"),
			Layout: layout, ExpandUnchanged: true, LineSelection: true}
		tt := ui.NewTester(func(c *ui.Context) {
			diffviewer.DiffViewer(c, &d, diffviewer.DiffViewerOptions{Height: 180, Controls: true})
		}, 500, 320)
		d.SetScrollY(800)
		d.SetSelectedLines(editor.DiffLineRange{Side: editor.DiffOld, Start: 41, End: 42}, true)
		tt.Frame()
		if d.ScrollY() < 700 {
			t.Fatalf("layout %v: scroll setup failed: %g", layout, d.ScrollY())
		}
		d.New = editor.NewBuffer(source + "replacement")
		tt.Frame()
		if sel, ok := d.SelectedLines(); ok {
			t.Errorf("layout %v: selection survived source replacement: %+v", layout, sel)
		}
		if d.ScrollY() != 0 {
			t.Errorf("layout %v: replacement inherited scroll %g", layout, d.ScrollY())
		}
	}
}
