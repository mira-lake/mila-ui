package diffviewer_test

import (
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
)

func notedDiff() editor.DiffState {
	return editor.DiffState{
		Old: editor.NewBuffer(""), New: editor.NewBuffer(strings.Repeat("line\n", 32)),
		Annotations:      []editor.DiffAnnotation{{Side: editor.DiffOld, Line: 0, Height: 48, Key: "note"}},
		RenderAnnotation: func(editor.DiffAnnotation) { ui.Text("file comment") },
	}
}

func TestEmptySideHasOneAnnotation(t *testing.T) {
	for _, name := range []string{"aligned", "connectors", "editable original"} {
		d := notedDiff()
		d.Connectors = name == "connectors"
		d.EditableOriginal = name == "editable original"
		tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 250}) }, 760, 320)
		tt.Frame()
		n := 0
		for _, text := range tt.Texts() {
			if text == "file comment" {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%s: %d copies of line-zero annotation", name, n)
		}
	}
}

func TestOriginalEditingKeepsNativeCounts(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("a"), New: editor.NewBuffer("a\n"), EditableOriginal: true}
	layout := ui.NewSignal(editor.DiffSplit)
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 180, Layout: layout.Get}) }, 720, 300)
	tt.SetLocale("en")
	for _, mode := range []editor.DiffLayout{editor.DiffSplit, editor.DiffUnified, editor.DiffSplit} {
		layout.Set(mode)
		tt.Frame()
		// Only an editable pane exposes the final empty line as an insertion.
		want := "+1 −1"
		if mode == editor.DiffSplit {
			want = "+1 −0"
		}
		if stat, ok := tt.AccessNamed("Change statistics"); !ok || stat.Value != want {
			t.Errorf("layout %v want %q, status %q, texts=%v", mode, want, stat.Value, tt.Texts())
		}
		if !tt.HasText("Read-only comparison") {
			t.Errorf("layout %v: unexpected edit status %v", mode, tt.Texts())
		}
		focusNativeCode(t, tt, "New text")
		tt.Type("overwrite")
		if got := d.New.String(); got != "a\n" {
			t.Fatalf("layout %v modified new text: %q", mode, got)
		}
	}
}

func TestFocusedDividerTracksMovement(t *testing.T) {
	for _, start := range []float32{50, float32(math.NaN())} {
		d := notedDiff()
		d.SplitPercent = start
		rev := ui.NewSignal(uint64(0))
		tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 200, Revision: rev.Get}) }, 721, 310)
		tt.SetLocale("en")
		tt.Frame()
		left, _ := tt.AccessByRole(ui.RoleTextField, "Old text")
		from := ui.Point{X: left.Bounds.X + left.Bounds.W + .5, Y: left.Bounds.Y + 60}
		tt.Drag(from, ui.Point{X: from.X + 40, Y: from.Y})
		tt.Frame()
		if !(d.SplitPercent > 50) {
			t.Errorf("initial %v, drag left percent %v", start, d.SplitPercent)
			continue
		}
		before := tt.Image()
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		after := tt.Image()
		x, y := int(from.X)+40, int(from.Y)
		if before.RGBAAt(x, y) != after.RGBAAt(x+10, y) || before.RGBAAt(x, y) == after.RGBAAt(x, y) {
			t.Errorf("accent did not follow arrow: before=%v after=%v moved=%v", before.RGBAAt(x, y), after.RGBAAt(x, y), after.RGBAAt(x+10, y))
		}
		d.SideMin = 320
		rev.Set(1)
		tt.Frame()
		beforeKey := d.SplitPercent
		tt.Key(0, ui.KeyRight)
		if d.SplitPercent > beforeKey {
			t.Errorf("divider exceeded new limit: %g", d.SplitPercent)
		}
	}
}

func TestActiveRailWithinCodeViewport(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		d := notedDiff()
		tt := tester(t, func() {
			ui.Column().Style(s.Width(s.Fill)).Direction(dir).Children(func() { diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 220}) })
		}, 760, 360)
		tt.SetLocale("en")
		focusNativeCode(t, tt, "New text")
		d.GoToHunk(0)
		tt.Frame()
		if _, ok := d.CurrentHunk(); !ok {
			t.Fatal("missing active hunk")
		}
		l, _ := tt.AccessByRole(ui.RoleTextField, "Old text")
		r, _ := tt.AccessByRole(ui.RoleTextField, "New text")
		im := tt.Image()
		x, y, offset := int(l.Bounds.X)+1, int(l.Bounds.Y+l.Bounds.H), 5
		if dir == ui.RightToLeft {
			x, offset = int(r.Bounds.X+r.Bounds.W)-2, -5
		}
		mark := im.RGBAAt(x, y-6)
		if mark == im.RGBAAt(x, y+8) {
			t.Errorf("direction %v: active rail extends into notes or missing at x=%d, y=%d", dir, x, y)
		}
		if mark == im.RGBAAt(x, y-25) && mark == im.RGBAAt(x+offset, y-6) {
			t.Errorf("direction %v: no leading mark", dir)
		}
	}
}

func TestNativeGutterColorsPreserved(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("old\nsame\nbefore"), New: editor.NewBuffer("new\nsame\nafter"), Connectors: true, ExpandUnchanged: true}
	for _, side := range []editor.DiffSide{editor.DiffOld, editor.DiffNew} {
		d.Flagged = append(d.Flagged, editor.DiffFlag{Side: side, First: 1, Last: 2})
	}
	rev := ui.NewSignal(uint64(0))
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 200, Revision: rev.Get}) }, 800, 300)
	tt.SetLocale("en")
	tt.Frame()
	l, _ := tt.AccessByRole(ui.RoleTextField, "Old text")
	r, _ := tt.AccessByRole(ui.RoleTextField, "New text")
	im := tt.Image()
	x1, x2 := int(l.Bounds.X)+8, int(r.Bounds.X)+8
	y := int(l.Bounds.Y) + 4
	if im.RGBAAt(x1, y) != im.RGBAAt(x2, y) {
		t.Errorf("modified row gutters differ: %v vs %v", im.RGBAAt(x1, y), im.RGBAAt(x2, y))
	}
	d.Connectors = false
	rev.Set(1)
	tt.Frame()
	im = tt.Image()
	r, _ = tt.AccessByRole(ui.RoleTextField, "New text")
	for _, x := range []int{x1, int(r.Bounds.X) + 8} {
		a, b := im.RGBAAt(x, y+int(d.LineTop(editor.DiffNew, 1))), im.RGBAAt(x, y+int(d.LineTop(editor.DiffNew, 2)))
		if a != b {
			t.Errorf("changed warning gutter %v differs from unchanged warning %v", b, a)
		}
	}
}

func TestPreviewUnchangedNaNRevision(t *testing.T) {
	work := func(val float32) int {
		d := editor.DiffState{Old: editor.NewBuffer("old"), New: editor.NewBuffer("new"), SplitPercent: val, LineHeight: val}
		rev := ui.NewSignal(uint64(0))
		tt := tester(t, func() { diffviewer.ReadOnlyPreview(&d, diffviewer.PreviewOptions{Revision: rev.Get}) }, 700, 300)
		tt.Frame()
		rev.Set(1)
		tt.Frame()
		before := tt.Stats()
		rev.Set(2)
		tt.Frame()
		return tt.Stats().Painted - before.Painted
	}
	if normal, nan := work(0), work(float32(math.NaN())); nan > normal {
		t.Errorf("unchanged NaN revision repainted %d nodes vs %d", nan, normal)
	}
}

func TestFocusedDividerFollowsFileNotesWithoutRevision(t *testing.T) {
	d := notedDiff()
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 200}) }, 721, 310)
	tt.SetLocale("en")
	tt.Frame()
	left, _ := tt.AccessByRole(ui.RoleTextField, "Old text")
	from := ui.Point{X: left.Bounds.X + left.Bounds.W + .5, Y: left.Bounds.Y + 60}
	tt.Drag(from, ui.Point{X: from.X + 40, Y: from.Y})
	tt.Frame()
	left, _ = tt.AccessByRole(ui.RoleTextField, "Old text")
	x := int(left.Bounds.X + left.Bounds.W + .5)
	y := int(left.Bounds.Y+left.Bounds.H) + 20
	accent := tt.Image().RGBAAt(x, int(from.Y))
	if tt.Image().RGBAAt(x, y) == accent {
		t.Fatal("divider initially covers file note")
	}
	// Changing the same buffer transfers the note between the editor and
	// the footer, without a host revision or a new splitter.
	d.Old.Reset("line")
	tt.Frame()
	if d.ViewportHeight() != 200 {
		t.Fatalf("note did not leave footer: viewport=%g", d.ViewportHeight())
	}
	if got := tt.Image().RGBAAt(x, y); got != accent {
		t.Errorf("divider stopped above expanded viewport: %v, want %v", got, accent)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	x += 10
	if tt.Image().RGBAAt(x, y) != accent {
		t.Fatal("focused divider did not move")
	}
	d.Old.Reset("")
	tt.Frame()
	if d.ViewportHeight() != 152 {
		t.Fatalf("note did not return to footer: viewport=%g", d.ViewportHeight())
	}
	if tt.Image().RGBAAt(x, y) == accent {
		t.Error("divider extended into restored file note")
	}
}
