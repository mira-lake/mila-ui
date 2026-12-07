package taskcard_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/taskcard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSentTaskCardNonFiniteMaxWidthFallback(t *testing.T) {
	badVals := []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), 0, -40}
	for _, bad := range badVals {
		var bounds ui.Rect
		state := taskcard.State{Expanded: true}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Padding(16).Children(func() {
				bounds = taskcard.Card(c, &state, taskcard.Options{
					Side:         taskcard.Sent,
					Style:        card.ToolCallOutlined,
					ToolName:     "Dispatch",
					MaxWidth:     bad,
					ReduceMotion: true,
					Attempt:      taskcard.Attempt{Title: "Implement fix", Instruction: "Run tests"},
					Observation:  taskcard.Observation{Phase: taskcard.Dispatched},
				}).Bounds()
			})
		}, 480, 320)
		tt.Frame()
		_ = tt.Image()
		if math.IsNaN(float64(bounds.W)) || math.IsInf(float64(bounds.W), 0) || bounds.W < 200 ||
			math.IsNaN(float64(bounds.H)) || math.IsInf(float64(bounds.H), 0) || bounds.H <= 0 {
			t.Fatalf("sent TaskCard MaxWidth=%v produced invalid bounds %+v", bad, bounds)
		}
	}
}

func cropRGBA(img *image.RGBA, x0, y0, w, h int) []byte {
	out := make([]byte, 0, w*h*4)
	for y := y0; y < y0+h; y++ {
		off := img.PixOffset(x0, y)
		out = append(out, img.Pix[off:off+w*4]...)
	}
	return out
}

func TestTaskCardConcentricInnerCorners(t *testing.T) {
	t.Run("sent card lower body corner", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		tok := app.Tokens()
		state := taskcard.State{Expanded: true}
		var cardBounds ui.Rect
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(app.Theme)
			ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(20).Children(func() {
				cardBounds = taskcard.Card(c, &state, taskcard.Options{
					Side:         taskcard.Sent,
					Style:        card.ToolCallOutlined,
					ToolName:     "Dispatch",
					ReduceMotion: true,
					Attempt:      taskcard.Attempt{Title: "Concentric check", Instruction: "Body text"},
					Observation:  taskcard.Observation{Phase: taskcard.Returned},
				}).Bounds()
			})
		}, 420, 320)
		tt.Frame()
		img := tt.Image()

		// For outer RadiusCard=8 with 1 DIP border, inner body starts at (X+1, Y+H-1)
		// with concentric innerRadius=7. At pixel (X+3, Y+H-2), distance to the 7-DIP
		// arc center (X+8, Y+H-8) is sqrt(4.5^2+5.5^2)=7.11 > 7 (outside curve, so
		// blended rather than solid Surface.Inset; old literal 6-DIP radius gave dist 5.70 < 6).
		inset := color.RGBA{R: tok.Surface.Inset.R, G: tok.Surface.Inset.G, B: tok.Surface.Inset.B, A: tok.Surface.Inset.A}
		arcPixel := img.RGBAAt(int(cardBounds.X)+3, int(cardBounds.Y+cardBounds.H)-2)
		if arcPixel == inset {
			t.Fatalf("sent card lower-left corner used a non-concentric smaller radius: pixel=%v == solid Surface.Inset", arcPixel)
		}
		interior := img.RGBAAt(int(cardBounds.X)+12, int(cardBounds.Y+cardBounds.H)-4)
		if interior != inset {
			t.Fatalf("sent card lower body interior pixel = %v, want Surface.Inset %v", interior, inset)
		}
	})

	t.Run("ordinary card header trigger matches NestedRadius focus geometry", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		tok := app.Tokens()
		state := taskcard.State{Expanded: false}
		var cardBounds ui.Rect
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(app.Theme)
			ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(20).Children(func() {
				cardBounds = taskcard.Card(c, &state, taskcard.Options{
					Side:         taskcard.Sent,
					ReduceMotion: true,
					Attempt:      taskcard.Attempt{Title: "Received task", Instruction: "Details"},
					Observation:  taskcard.Observation{Phase: taskcard.Dispatched},
				}).Bounds()
			})
		}, 420, 200)
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("Received task") {
			t.Fatal("Tab did not focus ordinary TaskCard trigger")
		}
		actualCorner := cropRGBA(tt.Image(), int(cardBounds.X)-2, int(cardBounds.Y)-2, 16, 16)

		renderRef := func(radius float32) []byte {
			var b ui.Rect
			refTT := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(20).Children(func() {
					panel := ui.Column(c).Width(cardBounds.W).Height(cardBounds.H)
					tok.ApplyPanel(panel)
					panel.Children(func() {
						trig := ui.ButtonBase(c).FillWidth().MinHeight(40).Radius(radius).Label("Ref")
						tok.ConfigureFocusRing(trig, false)
					})
					b = panel.Bounds()
				})
			}, 420, 200)
			refTT.Frame()
			refTT.Key(0, ui.KeyTab)
			return cropRGBA(refTT.Image(), int(b.X)-2, int(b.Y)-2, 16, 16)
		}

		wantCorner := renderRef(theme.NestedRadius(tok.Radius.Card, theme.BorderWidthBase))
		wrongCorner := renderRef(tok.Radius.Panel)
		if !bytes.Equal(actualCorner, wantCorner) {
			t.Fatal("ordinary TaskCard header trigger corner did not match the card radius inset by its border width")
		}
		if bytes.Equal(actualCorner, wrongCorner) {
			t.Fatal("reference radii were indistinguishable")
		}
	})
}

func TestSentToolCallColumnAlignment(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			t.Run(fmt.Sprintf("%s/%v", mode, dir), func(t *testing.T) { checkSentColumns(t, mode, dir) })
		}
	}
}

func checkSentColumns(t *testing.T, mode theme.AppearanceMode, dir ui.Direction) {
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
	for _, observation := range []taskcard.Observation{
		{Phase: taskcard.Returned},
		{Phase: taskcard.Returned, Unread: true},
		{Phase: taskcard.Returned, Unread: true, Attention: true},
		{Phase: taskcard.Dispatched, Unread: true, Attention: true},
	} {
		var state taskcard.State
		var open bool
		var got taskcard.Intent
		var rows [2]ui.Rect
		width := 580
		if observation.Phase == taskcard.Dispatched {
			width = 344
		}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(appearance.Theme)
			ui.Column(c).Fill().Padding(12).Gap(8).Children(func() {
				ref := card.ToolCallOptions{Name: "Read", Status: "Done", Succeeded: true, Style: card.ToolCallOutlined, ReduceMotion: true, Detail: func() { ui.Text(c, "File") }}
				if observation.Phase == taskcard.Dispatched {
					ref.Succeeded = false
					ref.StatusIcon = icons.Circle()
				}
				rows[0] = card.ToolCall(c.Key("read"), &open, ref).Bounds()
				rows[1] = taskcard.Card(c.Key("dispatch"), &state, taskcard.Options{ToolName: "Dispatch task", Style: card.ToolCallOutlined, ReduceMotion: true, Attempt: taskcard.Attempt{ID: "attempt", TaskID: "task", TargetID: "target", Title: "Review"}, Observation: observation, Actions: taskcard.Actions{Session: "Open session", OnIntent: func(intent taskcard.Intent) { got = intent }}}).Bounds()
			})
		}, width, 170)
		tt.SetLocale("en")
		tt.SetDirection(dir)
		tt.Frame()
		jump, ok := tt.AccessByRole(ui.RoleButton, "Open session")
		if !ok || rows[0].W == 0 || rows[0].X != rows[1].X || rows[0].W != rows[1].W {
			t.Fatalf("row bounds %v, action %v", rows, jump)
		}
		// Decorative glyphs are hidden from accessibility. Measure their painted
		// bounds in the final two columns against the unpainted row background.
		img := tt.Image()
		inkBounds := func(r ui.Rect, left, right int) image.Rectangle {
			var bounds image.Rectangle
			cy := int(r.Y + r.H/2)
			for x := left; x < right; x++ {
				for y := cy - 7; y <= cy+7; y++ {
					if img.RGBAAt(x, y) != img.RGBAAt(x, cy-9) {
						bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
					}
				}
			}
			return bounds
		}
		left := int(jump.Bounds.X)
		split := int(jump.Bounds.X + jump.Bounds.W)
		chevron := [2]int{split, int(rows[0].X+rows[0].W) - 5}
		if dir == ui.RightToLeft {
			chevron = [2]int{int(rows[0].X) + 5, left}
		}
		for _, col := range [][2]int{{left, split}, chevron} {
			a, b := inkBounds(rows[0], col[0], col[1]), inkBounds(rows[1], col[0], col[1])
			if a.Empty() || b.Empty() || math.Abs(float64(a.Min.X+a.Max.X-b.Min.X-b.Max.X))/2 > .5 {
				t.Fatalf("observation %+v: glyph bounds %v and %v", observation, a, b)
			}
		}
		y := int(jump.Bounds.Y + 3)
		// Compare glyph silhouettes so a background-only hover cannot pass.
		silhouette := func(img *image.RGBA) [256]bool {
			var mask [256]bool
			for dy := range 16 {
				for dx := range 16 {
					mask[dy*16+dx] = img.RGBAAt(left+3+dx, y+dy) != img.RGBAAt(left+3+dx, y-2)
				}
			}
			return mask
		}
		before := silhouette(img)
		tt.Move(rows[1].X+60, rows[1].Y+12)
		if before == silhouette(tt.Image()) {
			t.Fatal("hover did not reveal the session action")
		}
		tt.ClickAt(jump.Bounds.X+jump.Bounds.W/2, jump.Bounds.Y+jump.Bounds.H/2)
		if got != (taskcard.Intent{TaskID: "task", AttemptID: "attempt", Kind: taskcard.OpenSession}) || state.Expanded {
			t.Fatalf("action emitted %+v, expanded %v", got, state.Expanded)
		}
	}
}
