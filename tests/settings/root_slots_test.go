package settings_test

import (
	"image"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func hasColorNear(img *image.RGBA, r ui.Rect, want s.Color, tol int) bool {
	minX := max(img.Bounds().Min.X, int(r.X))
	maxX := min(img.Bounds().Max.X, int(r.X+r.W)+1)
	minY := max(img.Bounds().Min.Y, int(r.Y))
	maxY := min(img.Bounds().Max.Y, int(r.Y+r.H)+1)
	for y := minY; y < maxY; y++ {
		for x := minX; x < maxX; x++ {
			got := img.RGBAAt(x, y)
			if absDiffU8(got.R, want.R) <= tol &&
				absDiffU8(got.G, want.G) <= tol &&
				absDiffU8(got.B, want.B) <= tol {
				return true
			}
		}
	}
	return false
}

func absDiffU8(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

func TestRowAndStackedRowPreserveSlotsWithCallerDrawOverAndOnHover(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceLight, false)
	callerMark := s.RGB(220, 40, 180)

	cases := []struct {
		name  string
		build func(onHover func(bool), onDrawOver func(*ui.Painter, ui.Rect), onReset func()) ui.Element
	}{
		{
			name: "Row",
			build: func(onHover func(bool), onDrawOver func(*ui.Painter, ui.Rect), onReset func()) ui.Element {
				return settings.Row(settings.RowOptions{
					Title:       prop.Str("Auto save"),
					Description: prop.Str("Persist edits automatically"),
					Modified:    prop.True,
					ResetLabel:  prop.Str("Reset"),
					OnReset:     onReset,
				}, func() {
					ui.Text("Enabled")
				}).OnHover(onHover).DrawOver(onDrawOver)
			},
		},
		{
			name: "StackedRow",
			build: func(onHover func(bool), onDrawOver func(*ui.Painter, ui.Rect), onReset func()) ui.Element {
				return settings.StackedRow(settings.StackedRowOptions{
					Title:       prop.Str("Auto save"),
					Description: prop.Str("Persist edits automatically"),
					Modified:    prop.True,
					ResetLabel:  prop.Str("Reset"),
					OnReset:     onReset,
				}, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(24))
				}).OnHover(onHover).DrawOver(onDrawOver)
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var (
				rowEl      ui.Element
				hoverLog   []bool
				drawCalls  int
				resetCalls int
			)
			h := testkit.New(t, func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Padding(24),
					s.Background(tok.Surface.Canvas),
				).Children(func() {
					rowEl = tc.build(
						func(in bool) { hoverLog = append(hoverLog, in) },
						func(p *ui.Painter, r ui.Rect) {
							drawCalls++
							p.Fill(ui.Rect{X: r.X + r.W - 6, Y: r.Y + 4, W: 4, H: 4}, callerMark, 0)
						},
						func() { resetCalls++ },
					)
				})
			}, testkit.WithSize(480, 220), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SettleFrames(2)

			rowBounds := rowEl.Bounds()
			if rowBounds.W <= 0 || rowBounds.H <= 0 {
				t.Fatal("missing row bounds")
			}
			resetBtn, ok := h.AccessByRole(ui.RoleButton, "Auto save · Reset")
			if !ok {
				t.Fatal("missing inline Reset button")
			}

			restImg := testkit.CloneRGBA(h.Image())
			if drawCalls == 0 {
				t.Fatal("caller DrawOver never ran")
			}
			// Caller DrawOver painted its trailing marker AND the modified gutter still painted on the leading edge.
			callerStrip := ui.Rect{X: rowBounds.X + rowBounds.W - 8, Y: rowBounds.Y, W: 8, H: 12}
			if !hasColorNear(restImg, callerStrip, callerMark, 4) {
				t.Fatal("caller DrawOver paint missing from rendered image")
			}
			gutterStrip := ui.Rect{X: rowBounds.X, Y: rowBounds.Y, W: 8, H: rowBounds.H}
			if !hasColorNear(restImg, gutterStrip, tok.Selection.Mark, 12) {
				t.Fatal("modified gutter accent bar clobbered by caller DrawOver")
			}

			// Sample a quiet corner inside the Reset button to observe rest vs row-active fill.
			btnSampleX := int(resetBtn.Bounds.X + resetBtn.Bounds.W - 3)
			btnSampleY := int(resetBtn.Bounds.Y + resetBtn.Bounds.H/2)
			restBtnPx := restImg.RGBAAt(btnSampleX, btnSampleY)
			if restBtnPx == (color.RGBA{}) {
				t.Fatal("unexpected empty pixel inside reset button")
			}

			// Hover the row away from the Reset button so row hover (not direct button hover) activates it.
			hoverPt := ui.Point{X: rowBounds.X + rowBounds.W - 24, Y: rowBounds.Y + rowBounds.H - 8}
			h.MoveTo(hoverPt)
			h.SettleFrames(3)

			if len(hoverLog) == 0 || !hoverLog[len(hoverLog)-1] {
				t.Fatalf("caller OnHover did not receive enter: log=%v", hoverLog)
			}
			hoverImg := testkit.CloneRGBA(h.Image())
			hoverBtnPx := hoverImg.RGBAAt(btnSampleX, btnSampleY)
			if hoverBtnPx == restBtnPx {
				t.Fatalf("inline reset button did not brighten on row hover when caller chained OnHover: rest=%v hover=%v", restBtnPx, hoverBtnPx)
			}

			// Move pointer off the row and verify both caller leave and resting reset fill restore.
			h.MoveTo(ui.Point{X: 2, Y: 2})
			h.SettleFrames(3)
			if len(hoverLog) < 2 || hoverLog[len(hoverLog)-1] {
				t.Fatalf("caller OnHover did not receive leave: log=%v", hoverLog)
			}
			leaveBtnPx := h.Image().RGBAAt(btnSampleX, btnSampleY)
			if leaveBtnPx != restBtnPx {
				t.Fatalf("inline reset button did not return to resting fill after row leave: rest=%v leave=%v", restBtnPx, leaveBtnPx)
			}
		})
	}
}
