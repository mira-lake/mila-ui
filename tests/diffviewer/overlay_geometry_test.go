package diffviewer_test

import (
	"image"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
)

func TestConnectorActionsFollowNewSide(t *testing.T) {
	common := strings.Repeat("unchanged\n", 9)
	d := editor.DiffState{
		Old:    editor.NewBuffer(common + "before"),
		New:    editor.NewBuffer(strings.Repeat("added\n", 10) + common + "after"),
		Layout: editor.DiffSplit, Connectors: true, ExpandUnchanged: true, HunkActions: true,
	}
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 220, HideHeader: true, HideStatus: true}) }, 760, 260)
	tt.SetLocale("en")
	tt.Frame()
	d.SetScrollY(d.LineTop(editor.DiffNew, 19) - 160)
	tt.Frame()
	pane, _ := tt.AccessByRole(ui.RoleTextField, "New text")
	y := pane.Bounds.Y + float32(d.LineTop(editor.DiffNew, 19)-d.ScrollY())
	tt.MoveTo(ui.Point{X: pane.Bounds.X + 95, Y: y + 5})
	tt.Frame()
	tt.Frame()
	bar, ok := tt.AccessByRole(ui.RoleButton, "Revert")
	if !ok || bar.Bounds.Y < y-1 || bar.Bounds.Y > y+3 {
		t.Fatalf("Revert at %+v, want new line at %v", bar.Bounds, y)
	}
}

func TestClassicWordOverlayAlignment(t *testing.T) {
	render := func(prefix string, marks []editor.DiffGutterMark) *image.RGBA {
		d := editor.DiffState{
			Old: editor.NewBuffer(prefix + "before"), New: editor.NewBuffer(prefix + "after"),
			Layout: editor.DiffSplit, Indicators: editor.DiffClassic, Inline: editor.DiffInlineWord,
			NoLineNumbers: true, GutterMarks: marks, Font: editor.Font{Size: 14}, LineHeight: 1.5,
		}
		tt := tester(t, func() {
			diffviewer.DiffViewer(&d, diffviewer.Options{Height: 120, HideHeader: true, HideStatus: true, Frameless: true})
		}, 800, 160)
		tt.Frame()
		return tt.Image()
	}
	base := render("x   = ", nil)
	for _, tc := range []struct {
		name, prefix string
		marks        []editor.DiffGutterMark
		shift        int
	}{
		{"warning", "x   = ", []editor.DiffGutterMark{{Side: editor.DiffNew, GutterMark: editor.GutterMark{Icon: editor.GutterWarning}}}, 37},
		{"invisible", "x\u200b  = ", nil, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.prefix, tc.marks)
			// Only compare the changed word and its surroundings, away from
			// the icon and the boxed character. The other pane sets the same inset.
			for y := 1; y < 20; y++ {
				for x := 65; x < 155; x++ {
					if base.RGBAAt(x, y) != got.RGBAAt(x+tc.shift, y) {
						t.Fatalf("misaligned word at %d,%d (shift %d)", x, y, tc.shift)
					}
				}
			}
		})
	}
}

func TestConnectorActionsAtTrailingDeletion(t *testing.T) {
	// Editable comparisons ignore line endings. Read-only comparisons
	// hide the empty row after a final newline.
	for _, tc := range []struct {
		name, ending string
		editable     bool
	}{
		{"editable without final newline", "", true},
		{"read-only with final newline", "\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			common := strings.Repeat("same\n", 12) + "last"
			d := editor.DiffState{
				Old:      editor.NewBuffer(common + "\nremoved" + tc.ending),
				Editable: tc.editable,
				New:      editor.NewBuffer("added\nextra\n" + common + tc.ending),
				Layout:   editor.DiffSplit, Connectors: true, ExpandUnchanged: true, HunkActions: true,
			}
			tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 200, Controls: true, HideStatus: true}) }, 760, 300)
			tt.SetLocale("en")
			tt.Frame()
			if hs := d.Hunks(); len(hs) != 2 || hs[1] != (editor.DiffHunk{OldStart: 13, OldEnd: 14, NewStart: 15, NewEnd: 15}) {
				t.Fatalf("unexpected deletion: %+v", hs)
			}
			d.SetScrollY(d.LineTop(editor.DiffNew, d.New.LineCount()))
			tt.Frame()
			left, _ := tt.AccessByRole(ui.RoleTextField, "Old text")
			right, _ := tt.AccessByRole(ui.RoleTextField, "New text")
			y := func(side editor.DiffSide, line int) float32 {
				return left.Bounds.Y + float32(d.LineTop(side, line)-d.ScrollY())
			}
			tt.MoveTo(ui.Point{X: left.Bounds.X + 90, Y: y(editor.DiffOld, 13) + 5})
			tt.Frame()
			tt.Frame()
			want := y(editor.DiffNew, 14)
			for _, label := range []string{"Revert", "Keep"} {
				bar, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok || bar.Bounds.Y != want || bar.Bounds.Y+bar.Bounds.H > right.Bounds.Y+right.Bounds.H {
					t.Errorf("%s at %+v, want last new row at %v in %+v", label, bar.Bounds, want, right.Bounds)
				}
			}
		})
	}
}

func TestConnectorActiveOutlines(t *testing.T) {
	d := editor.DiffState{
		Old:    editor.NewBuffer("start\na\nb\nbefore\nc\nd\nremoved\nend"),
		New:    editor.NewBuffer("start\ninsert\nextra\na\nb\nafter\nc\nd\nend"),
		Layout: editor.DiffSplit, Connectors: true, ExpandUnchanged: true,
	}
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 260}) }, 760, 360)
	tt.SetLocale("en")
	tt.Frame()
	left, _ := tt.AccessByRole(ui.RoleTextField, "Old text")
	right, _ := tt.AccessByRole(ui.RoleTextField, "New text")
	firstY := int(left.Bounds.Y) + int(d.LineTop(editor.DiffOld, 1))
	lastY := int(left.Bounds.Y + left.Bounds.H)
	hs := d.Hunks()
	if len(hs) != 3 {
		t.Fatalf("hunks: %+v", hs)
	}
	for i, h := range hs {
		side := "New text"
		if h.NewStart == h.NewEnd {
			side = "Old text"
		}
		focusNativeCode(t, tt, side)
		tt.Frame()
		before := tt.Image()
		d.GoToHunk(i)
		tt.Frame()
		if idx, inside := d.CurrentHunk(); !inside || idx != i {
			t.Fatalf("active hunk=(%d,%t), want %d", idx, inside, i)
		}
		after := tt.Image()
		// Probe the far end of each row, away from the text and caret.
		// Only the changed rows should acquire horizontal edges.
		for _, p := range []struct {
			side       editor.DiffSide
			bounds     ui.Rect
			start, end int
		}{
			{editor.DiffOld, left.Bounds, h.OldStart, h.OldEnd},
			{editor.DiffNew, right.Bounds, h.NewStart, h.NewEnd},
		} {
			x := int(p.bounds.X+p.bounds.W) - 40
			top := int(p.bounds.Y) + int(d.LineTop(p.side, p.start))
			bottom := int(p.bounds.Y) + int(d.LineTop(p.side, p.end))
			for y := firstY; y < lastY; y++ {
				changed := before.RGBAAt(x, y) != after.RGBAAt(x, y)
				want := bottom > top && (y == top || y == bottom-1)
				if changed != want {
					t.Errorf("hunk %d side %v at y=%d: changed=%t, band=[%d,%d)", i, p.side, y, changed, top, bottom)
					break
				}
			}
		}
		bridgeX := int(left.Bounds.X+left.Bounds.W) + 10
		for y := firstY; y < lastY; y++ {
			if before.RGBAAt(bridgeX, y) != after.RGBAAt(bridgeX, y) {
				t.Errorf("hunk %d painted bridge at y=%d", i, y)
				break
			}
		}
	}
}

func TestHunkActionsClearNarrowEditableLine(t *testing.T) {
	for _, drag := range []bool{false, true} {
		percent := float32(72)
		if drag {
			percent = 50
		}

		common := strings.Repeat("context\n", 4)
		d := editor.DiffState{Old: editor.NewBuffer(common + "    Timeout: 10,"), New: editor.NewBuffer(common + "    Timeout: 30,"), Editable: true, HunkActions: true, ExpandUnchanged: true, SplitPercent: percent}
		tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 220, HideHeader: true, HideStatus: true}) }, 760, 260)
		tt.SetLocale("en")
		tt.Frame()
		pane, _ := tt.AccessByRole(ui.RoleTextField, "New text")
		y := pane.Bounds.Y + float32(d.LineTop(editor.DiffNew, 4))
		p := ui.Point{X: pane.Bounds.X + 150, Y: y + 10}
		tt.MoveTo(p)
		tt.Frame()
		if drag {
			tt.ClickAt(p)
			from := ui.Point{X: pane.Bounds.X - .5, Y: p.Y}
			tt.Drag(from, ui.Point{X: from.X + 170, Y: p.Y})
			tt.Frame()
			if d.SplitPercent < 70 {
				t.Fatalf("split stayed at %v", d.SplitPercent)
			}
			pane, _ = tt.AccessByRole(ui.RoleTextField, "New text")
		}
		for _, label := range []string{"Revert", "Keep"} {
			b, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok || !b.Bounds.Intersect(ui.Rect{X: pane.Bounds.X + 65, Y: y, W: 110, H: 20}).Empty() {
				t.Errorf("drag=%t %s at %v over editable line at %v", drag, label, b.Bounds, y)
			}
		}
	}
}
