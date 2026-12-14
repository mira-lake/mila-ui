package taskcard_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/taskcard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSentTaskCardNonFiniteMaxWidthFallback(t *testing.T) {
	badVals := []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), 0, -40}
	for _, bad := range badVals {
		var cardEl ui.Element
		state := taskcard.NewState()
		state.SetExpanded(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				cardEl = taskcard.Card(state, taskcard.Options{
					Side:        taskcard.Sent,
					Style:       card.ToolCallOutlined,
					ToolName:    prop.Str("Dispatch"),
					MaxWidth:    bad,
					Attempt:     taskcard.Attempt{Title: "Implement fix", Instruction: "Run tests"},
					Observation: func() taskcard.Observation { return taskcard.Observation{Phase: taskcard.Dispatched} },
				})
			})
		}, testkit.WithSize(480, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.Frame()
		_ = h.Image()
		bounds := cardEl.Bounds()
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
		state := taskcard.NewState()
		state.SetExpanded(true)
		var cardEl ui.Element
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(20)).Children(func() {
				cardEl = taskcard.Card(state, taskcard.Options{
					Side:        taskcard.Sent,
					Style:       card.ToolCallOutlined,
					ToolName:    prop.Str("Dispatch"),
					Attempt:     taskcard.Attempt{Title: "Concentric check", Instruction: "Body text"},
					Observation: func() taskcard.Observation { return taskcard.Observation{Phase: taskcard.Returned} },
				})
			})
		}, testkit.WithSize(420, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.Frame()
		cardBounds := cardEl.Bounds()
		img := h.Image()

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
		state := taskcard.NewState()
		var cardEl ui.Element
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(20)).Children(func() {
				cardEl = taskcard.Card(state, taskcard.Options{
					Side:        taskcard.Sent,
					Attempt:     taskcard.Attempt{Title: "Received task", Instruction: "Details"},
					Observation: func() taskcard.Observation { return taskcard.Observation{Phase: taskcard.Dispatched} },
				})
			})
		}, testkit.WithSize(420, 200), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.Frame()
		cardBounds := cardEl.Bounds()
		h.Key(0, ui.KeyTab)
		if !h.Focused("Received task") {
			t.Fatal("Tab did not focus ordinary TaskCard trigger")
		}
		actualCorner := cropRGBA(h.Image(), int(cardBounds.X)-2, int(cardBounds.Y)-2, 16, 16)

		renderRef := func(radius float32) []byte {
			var panelEl ui.Element
			refH := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(20)).Children(func() {
					panel := ui.Column().Style(s.Width(cardBounds.W), s.Height(cardBounds.H), tok.PanelStyle())
					panel.Children(func() {
						trig := ui.ButtonBase().Label("Ref").Style(s.Width(s.Fill), s.MinHeight(40), s.Radius(radius))
						tok.ConfigureFocusRing(trig, false)
					})
					panelEl = panel
				})
			}, testkit.WithSize(420, 200), testkit.WithMode(theme.AppearanceLight))
			refH.Frame()
			b := panelEl.Bounds()
			refH.Key(0, ui.KeyTab)
			return cropRGBA(refH.Image(), int(b.X)-2, int(b.Y)-2, 16, 16)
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
	for _, observation := range []taskcard.Observation{
		{Phase: taskcard.Returned},
		{Phase: taskcard.Returned, Unread: true},
		{Phase: taskcard.Returned, Unread: true, Attention: true},
		{Phase: taskcard.Dispatched, Unread: true, Attention: true},
	} {
		state := taskcard.NewState()
		openSig := ui.NewSignal(false)
		var got taskcard.Intent
		var rowEls [2]ui.Element
		width := float32(580)
		if observation.Phase == taskcard.Dispatched {
			width = 344
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				ref := card.ToolCallOptions{Name: prop.Str("Read"), Status: prop.Str("Done"), Succeeded: prop.True, Style: card.ToolCallOutlined, Detail: func() { ui.Text("File") }}
				if observation.Phase == taskcard.Dispatched {
					ref.Succeeded = prop.False
					ref.StatusIcon = icons.Circle
				}
				rowEls[0] = card.ToolCall(openSig, ref)
				rowEls[1] = taskcard.Card(state, taskcard.Options{
					ToolName:    prop.Str("Dispatch task"),
					Style:       card.ToolCallOutlined,
					Attempt:     taskcard.Attempt{ID: "attempt", TaskID: "task", TargetID: "target", Title: "Review"},
					Observation: func() taskcard.Observation { return observation },
					Actions:     taskcard.Actions{Session: prop.Str("Open session"), OnIntent: func(intent taskcard.Intent) { got = intent }},
				})
			})
		}, testkit.WithSize(width, 170), testkit.WithMode(mode), testkit.WithReduceMotion(true))
		tt := h.Tester
		tt.SetLocale("en")
		tt.SetDirection(dir)
		tt.Frame()
		rows := [2]ui.Rect{rowEls[0].Bounds(), rowEls[1].Bounds()}
		jump, ok := tt.AccessByRole(ui.RoleButton, "Open session")
		if !ok || rows[0].W == 0 || rows[0].X != rows[1].X || rows[0].W != rows[1].W {
			t.Fatalf("row bounds %v, action %v", rows, jump)
		}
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
		tt.MoveTo(ui.Point{X: rows[1].X + 60, Y: rows[1].Y + 12})
		if before == silhouette(tt.Image()) {
			t.Fatal("hover did not reveal the session action")
		}
		tt.ClickAt(ui.Point{X: jump.Bounds.X + jump.Bounds.W/2, Y: jump.Bounds.Y + jump.Bounds.H/2})
		if got != (taskcard.Intent{TaskID: "task", AttemptID: "attempt", Kind: taskcard.OpenSession}) || state.IsExpanded() {
			t.Fatalf("action emitted %+v, expanded %v", got, state.IsExpanded())
		}
	}
}
