package taskcard_test

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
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
	innerRadius := theme.NestedRadius(theme.RadiusCard, theme.BorderWidthBase)

	t.Run("sent card lower body corner", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		tok := theme.TokensForAppearance(app)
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
		tok := theme.TokensForAppearance(app)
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

		wantCorner := renderRef(innerRadius)
		wrongCorner := renderRef(theme.RadiusPanel)
		if !bytes.Equal(actualCorner, wantCorner) {
			t.Fatal("ordinary TaskCard header trigger corner did not match NestedRadius(RadiusCard, BorderWidthBase)")
		}
		if bytes.Equal(actualCorner, wrongCorner) {
			t.Fatal("reference radii were indistinguishable")
		}
	})
}
