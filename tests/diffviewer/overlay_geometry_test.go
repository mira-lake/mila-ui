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
