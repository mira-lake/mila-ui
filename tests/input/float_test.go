package input_test

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func paintedBounds(img *image.RGBA, area ui.Rect, bg s.Color) (ui.Rect, bool) {
	back := inputColor(bg)
	minX, minY := 1<<30, 1<<30
	maxX, maxY := -1, -1
	x0, y0 := max(0, int(area.X)), max(0, int(area.Y))
	x1, y1 := min(img.Bounds().Max.X, int(area.X+area.W)), min(img.Bounds().Max.Y, int(area.Y+area.H))
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if colorDist(img.RGBAAt(x, y), back) > 12 {
				minX = min(minX, x)
				minY = min(minY, y)
				maxX = max(maxX, x)
				maxY = max(maxY, y)
			}
		}
	}
	if maxX < minX || maxY < minY {
		return ui.Rect{}, false
	}
	return ui.Rect{
		X: float32(minX),
		Y: float32(minY),
		W: float32(maxX - minX + 1),
		H: float32(maxY - minY + 1),
	}, true
}

func areaHasTint(img *image.RGBA, area ui.Rect, target, bg s.Color) bool {
	_, ok := paintedTintBounds(img, area, target, bg)
	return ok
}

// settleRasterScale drains MyGo's post-transform glyph raster-scale and
// baseline settle frames while verifying ReduceMotion never starts animating.
func settleRasterScale(t testing.TB, h *testkit.Harness) {
	t.Helper()
	for range 8 {
		if !h.FrameRequested() {
			return
		}
		if h.Animating() {
			t.Fatal("ReduceMotion FloatInput started animation while settling raster scale")
		}
		h.Frame()
	}
	if h.FrameRequested() {
		t.Fatal("FloatInput raster scale did not settle within 8 frames")
	}
}

func paintedTintBounds(img *image.RGBA, area ui.Rect, target, bg s.Color) (ui.Rect, bool) {
	want, back := inputColor(target), inputColor(bg)
	minX, minY := 1<<30, 1<<30
	maxX, maxY := -1, -1
	x0, y0 := max(0, int(area.X)), max(0, int(area.Y))
	x1, y1 := min(img.Bounds().Max.X, int(area.X+area.W)), min(img.Bounds().Max.Y, int(area.Y+area.H))
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			px := img.RGBAAt(x, y)
			if colorDist(px, back) <= 12 {
				continue
			}
			if colorDist(px, want) <= 28 {
				minX = min(minX, x)
				minY = min(minY, y)
				maxX = max(maxX, x)
				maxY = max(maxY, y)
			}
		}
	}
	if maxX < minX || maxY < minY {
		return ui.Rect{}, false
	}
	return ui.Rect{
		X: float32(minX),
		Y: float32(minY),
		W: float32(maxX - minX + 1),
		H: float32(maxY - minY + 1),
	}, true
}

func diffBounds(a, b *image.RGBA, area ui.Rect) (ui.Rect, bool) {
	minX, minY := 1<<30, 1<<30
	maxX, maxY := -1, -1
	x0, y0 := max(0, int(area.X)), max(0, int(area.Y))
	x1, y1 := min(a.Bounds().Max.X, int(area.X+area.W)), min(a.Bounds().Max.Y, int(area.Y+area.H))
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				minX = min(minX, x)
				minY = min(minY, y)
				maxX = max(maxX, x)
				maxY = max(maxY, y)
			}
		}
	}
	if maxX < minX || maxY < minY {
		return ui.Rect{}, false
	}
	return ui.Rect{
		X: float32(minX),
		Y: float32(minY),
		W: float32(maxX - minX + 1),
		H: float32(maxY - minY + 1),
	}, true
}

func scaleRect(r ui.Rect, sc float32) ui.Rect {
	return ui.Rect{X: r.X * sc, Y: r.Y * sc, W: r.W * sc, H: r.H * sc}
}

func colorDist(a, b color.RGBA) int {
	dr := int(a.R) - int(b.R)
	dg := int(a.G) - int(b.G)
	db := int(a.B) - int(b.B)
	if dr < 0 {
		dr = -dr
	}
	if dg < 0 {
		dg = -dg
	}
	if db < 0 {
		db = -db
	}
	return dr + dg + db
}

func TestFloatInputNotchLifecycleZeroReflowAndCutout(t *testing.T) {
	value := ui.NewSignal("")
	peerVal := ui.NewSignal("")
	h := testkit.New(t, func() {
		toks := theme.TokensOf()
		ui.Column().Style(
			s.Size(s.Fill),
			s.Padding(24),
			s.Gap(12),
			s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
		).Children(func() {
			ui.Button("Above")
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					input.FloatInput(value, input.FloatOptions{
						Label: prop.Str("Email"),
					})
				})
				ui.Box().Style(s.Width(100)).Children(func() {
					input.Input(peerVal, input.Options{Label: prop.Str("Peer")})
				})
				button.Button("Send", button.Options{})
			})
			ui.Button("Below")
		})
	}, testkit.WithSize(460, 220), testkit.WithMode(theme.AppearanceLight))

	tok := h.Tokens().Peek()
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatal("resting empty FloatNotch scheduled idle frames")
	}

	field, ok := h.AccessByRole(ui.RoleTextField, "Email")
	if !ok {
		t.Fatal("missing Email field")
	}
	peer, ok := h.AccessByRole(ui.RoleTextField, "Peer")
	if !ok {
		t.Fatal("missing Peer standard Input")
	}
	aboveBefore, _ := h.AccessByRole(ui.RoleButton, "Above")
	belowBefore, _ := h.AccessByRole(ui.RoleButton, "Below")
	actionBefore, _ := h.AccessByRole(ui.RoleButton, "Send")

	if absf(field.Bounds.H-peer.Bounds.H) > 0.5 {
		t.Fatalf("FloatNotch editor height=%v differs from Input=%v", field.Bounds.H, peer.Bounds.H)
	}
	if absf((field.Bounds.H+2)-actionBefore.Bounds.H) > 0.5 {
		t.Fatalf("FloatNotch frame height=%v differs from Button=%v", field.Bounds.H+2, actionBefore.Bounds.H)
	}

	frameTop := field.Bounds.Y - 1
	frameLeft := field.Bounds.X - 1
	frameW := field.Bounds.W + 2

	notchMidBorder := ui.Rect{X: frameLeft + 24, Y: frameTop, W: 8, H: 2}
	if !inputContainsColor(h.Image(), notchMidBorder, tok.Border.Control) {
		t.Fatalf("expected closed top border at rest in %v", notchMidBorder)
	}
	restInner := ui.Rect{X: field.Bounds.X + 4, Y: field.Bounds.Y + 2, W: field.Bounds.W - 8, H: field.Bounds.H - 4}
	restInk, ok := paintedBounds(h.Image(), restInner, tok.Surface.Canvas)
	if !ok {
		t.Fatal("resting FloatNotch label painted no pixels")
	}

	if err := h.Click("Email"); err != nil {
		t.Fatal(err)
	}
	h.Advance(320 * time.Millisecond)

	aboveAfter, _ := h.AccessByRole(ui.RoleButton, "Above")
	belowAfter, _ := h.AccessByRole(ui.RoleButton, "Below")
	actionAfter, _ := h.AccessByRole(ui.RoleButton, "Send")
	if aboveAfter.Bounds != aboveBefore.Bounds || belowAfter.Bounds != belowBefore.Bounds || actionAfter.Bounds != actionBefore.Bounds {
		t.Fatalf("FloatNotch shifted sibling bounds: above %v->%v below %v->%v action %v->%v",
			aboveBefore.Bounds, aboveAfter.Bounds, belowBefore.Bounds, belowAfter.Bounds, actionBefore.Bounds, actionAfter.Bounds)
	}

	notchLabelScan := ui.Rect{X: frameLeft + 10, Y: frameTop - 10, W: 70, H: 18}
	floatedInk, ok := paintedTintBounds(h.Image(), notchLabelScan, tok.Action.InlineText, tok.Surface.Canvas)
	if !ok {
		t.Fatal("focused raised FloatNotch label painted no brand-ink pixels")
	}
	if !(floatedInk.Y < frameTop) {
		t.Fatalf("raised FloatNotch label did not rise onto top border: frameTop=%v floated=%v", frameTop, floatedInk)
	}
	if !(floatedInk.W < restInk.W) {
		t.Fatalf("raised FloatNotch label did not scale down: rest=%v floated=%v", restInk, floatedInk)
	}
	leftNotchGap := ui.Rect{X: floatedInk.X - 3, Y: frameTop, W: 2, H: 2}
	rightNotchGap := ui.Rect{X: floatedInk.X + floatedInk.W + 1, Y: frameTop, W: 2, H: 2}
	if inputContainsColor(h.Image(), leftNotchGap, tok.Border.Control) || inputContainsColor(h.Image(), rightNotchGap, tok.Border.Control) {
		t.Fatalf("top border was not cut open around raised label %v", floatedInk)
	}

	rightShoulder := ui.Rect{X: frameLeft + frameW - 32, Y: frameTop, W: 16, H: 2}
	if !inputContainsColor(h.Image(), rightShoulder, tok.Border.Control) {
		t.Fatalf("missing top border shoulder to the right of notch: %v", rightShoulder)
	}
	rightRing := ui.Rect{X: frameLeft + frameW - 32, Y: frameTop - 6, W: 16, H: 6}
	if !inputContainsColor(h.Image(), rightRing, tok.Focus.Ring) {
		t.Fatalf("missing focus ring to the right of notch: %v", rightRing)
	}
	notchRingCut := ui.Rect{X: floatedInk.X + 2, Y: frameTop - 5, W: max(float32(4), floatedInk.W-4), H: 3}
	if inputContainsColor(h.Image(), notchRingCut, tok.Focus.Ring) {
		t.Fatalf("focus ring painted across the notched label window %v", notchRingCut)
	}

	h.Type("team@example.com")
	if err := h.Click("Below"); err != nil {
		t.Fatal(err)
	}
	h.SettleMotion(2 * time.Second)
	populatedInk, ok := paintedTintBounds(h.Image(), notchLabelScan, tok.Text.Secondary, tok.Surface.Canvas)
	if !ok || absf(populatedInk.Y-floatedInk.Y) > 1 {
		t.Fatalf("populated FloatNotch dropped label on blur: floated=%v populated=%v", floatedInk, populatedInk)
	}
	h.AssertBudget("settled populated FloatNotch idle", testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero, Painted: testkit.Zero,
	}, func() {
		h.Advance(2 * time.Second)
	})
	if h.Animating() || h.FrameRequested() {
		t.Fatal("settled populated FloatNotch scheduled idle frames")
	}

	value.Set("")
	h.SettleMotion(2 * time.Second)
	if !inputContainsColor(h.Image(), notchMidBorder, tok.Border.Control) {
		t.Fatalf("top border did not close after clearing value: %v", notchMidBorder)
	}
	returnedInk, ok := paintedBounds(h.Image(), restInner, tok.Surface.Canvas)
	if !ok || absf(returnedInk.Y-restInk.Y) > 1 {
		t.Fatalf("clearing FloatNotch did not return label to center: rest=%v got=%v", restInk, returnedInk)
	}
}

func TestFloatInputNotchInheritedFontAndTruncatedLabelCutout(t *testing.T) {
	t.Run("ancestor-monospace-narrow-glyphs", func(t *testing.T) {
		value := ui.NewSignal("")
		label := "iiiiiiiiiiiii"
		h := testkit.New(t, func() {
			toks := theme.TokensOf()
			ui.Column().Style(
				s.Size(s.Fill),
				s.Font("monospace"),
				s.Padding(24),
				s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
			).Children(func() {
				input.FloatInput(value, input.FloatOptions{
					Label: prop.Str(label),
				})
			})
		}, testkit.WithSize(360, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tok := h.Tokens().Peek()

		if err := h.Click(label); err != nil {
			t.Fatal(err)
		}
		if h.Animating() {
			t.Fatal("ReduceMotion FloatInput animated instead of snapping")
		}
		// Allow MyGo's scaleWatch baseline settle to sharpen scaled glyphs.
		settleRasterScale(t, h)
		field, _ := h.AccessByRole(ui.RoleTextField, label)
		frameLeft := field.Bounds.X - 1
		frameTop := field.Bounds.Y - 1
		frameW := field.Bounds.W + 2

		labelInk, ok := paintedTintBounds(h.Image(), ui.Rect{X: frameLeft + 8, Y: frameTop - 10, W: frameW - 16, H: 18}, tok.Action.InlineText, tok.Surface.Canvas)
		if !ok {
			t.Fatal("missing monospace raised label ink")
		}
		leftNotchGap := ui.Rect{X: labelInk.X - 3, Y: frameTop, W: 2, H: 2}
		rightNotchGap := ui.Rect{X: labelInk.X + labelInk.W + 1, Y: frameTop, W: 2, H: 2}
		if inputContainsColor(h.Image(), leftNotchGap, tok.Border.Control) || inputContainsColor(h.Image(), rightNotchGap, tok.Border.Control) {
			t.Fatalf("monospace notch cutout did not clear label span %v (left=%v right=%v)", labelInk, leftNotchGap, rightNotchGap)
		}
		leftShoulder := ui.Rect{X: frameLeft + 4, Y: frameTop, W: 4, H: 2}
		rightShoulder := ui.Rect{X: frameLeft + frameW - 24, Y: frameTop, W: 16, H: 2}
		if !inputContainsColor(h.Image(), leftShoulder, tok.Border.Control) || !inputContainsColor(h.Image(), rightShoulder, tok.Border.Control) {
			t.Fatalf("missing border shoulders outside monospace notch: left=%v right=%v", leftShoulder, rightShoulder)
		}
	})

	t.Run("truncated-monospace-label-preserves-shoulders", func(t *testing.T) {
		value := ui.NewSignal("")
		label := "VeryLongMonospaceWorkspaceEnvironmentIdentifierLabel"
		h := testkit.New(t, func() {
			toks := theme.TokensOf()
			ui.Column().Style(
				s.Width(200),
				s.Font("monospace"),
				s.Padding(16),
				s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
			).Children(func() {
				input.FloatInput(value, input.FloatOptions{
					Label: prop.Str(label),
				})
			})
		}, testkit.WithSize(240, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tok := h.Tokens().Peek()

		if err := h.Click(label); err != nil {
			t.Fatal(err)
		}
		if h.Animating() {
			t.Fatal("ReduceMotion FloatInput animated instead of snapping")
		}
		// Allow MyGo's scaleWatch baseline settle to sharpen scaled glyphs.
		settleRasterScale(t, h)
		field, _ := h.AccessByRole(ui.RoleTextField, label)
		frameLeft := field.Bounds.X - 1
		frameTop := field.Bounds.Y - 1
		frameW := field.Bounds.W + 2

		labelInk, ok := paintedTintBounds(h.Image(), ui.Rect{X: frameLeft + 6, Y: frameTop - 10, W: frameW - 12, H: 18}, tok.Action.InlineText, tok.Surface.Canvas)
		if !ok {
			t.Fatal("missing truncated monospace raised label ink")
		}
		rightNotchGap := ui.Rect{X: labelInk.X + labelInk.W + 1, Y: frameTop, W: 2, H: 2}
		if inputContainsColor(h.Image(), rightNotchGap, tok.Border.Control) {
			t.Fatalf("top border cut into truncated monospace label %v", labelInk)
		}
		leftShoulder := ui.Rect{X: frameLeft + 4, Y: frameTop, W: 4, H: 2}
		rightShoulder := ui.Rect{X: frameLeft + frameW - 12, Y: frameTop, W: 6, H: 2}
		if !inputContainsColor(h.Image(), leftShoulder, tok.Border.Control) || !inputContainsColor(h.Image(), rightShoulder, tok.Border.Control) {
			t.Fatalf("truncated notch ate corner shoulders: left=%v right=%v label=%v", leftShoulder, rightShoulder, labelInk)
		}
	})
}

func TestFloatInputNotchIconSlideRTLAndCompactSizes(t *testing.T) {
	t.Run("leading-icon-glides-into-start-notch", func(t *testing.T) {
		value := ui.NewSignal("")
		h := testkit.New(t, func() {
			toks := theme.TokensOf()
			ui.Column().Style(
				s.Size(s.Fill),
				s.Padding(24),
				s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
			).Children(func() {
				input.FloatInput(value, input.FloatOptions{
					Label: prop.Str("Email"),
					Icon:  icons.Mail,
				})
			})
		}, testkit.WithSize(340, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tok := h.Tokens().Peek()

		field, _ := h.AccessByRole(ui.RoleTextField, "Email")
		frameLeft := field.Bounds.X - 37
		frameTop := field.Bounds.Y - 1
		restInk, ok := paintedTintBounds(h.Image(), ui.Rect{X: field.Bounds.X, Y: field.Bounds.Y + 2, W: field.Bounds.W - 4, H: field.Bounds.H - 4}, tok.Text.Muted, tok.Surface.Canvas)
		if !ok {
			t.Fatal("missing resting label with leading icon")
		}
		if err := h.Click("Email"); err != nil {
			t.Fatal(err)
		}
		raisedInk, ok := paintedTintBounds(h.Image(), ui.Rect{X: frameLeft + 8, Y: frameTop - 10, W: 80, H: 18}, tok.Action.InlineText, tok.Surface.Canvas)
		if !ok {
			t.Fatal("missing raised notch label with leading icon")
		}
		if !(raisedInk.X < restInk.X-12) {
			t.Fatalf("leading-icon label did not glide back toward start notch: rest=%v raised=%v", restInk, raisedInk)
		}
	})

	t.Run("rtl-opens-right-side-notch", func(t *testing.T) {
		value := ui.NewSignal("hello")
		h := testkit.New(t, func() {
			toks := theme.TokensOf()
			ui.Column().Style(
				s.Size(s.Fill),
				s.Padding(24),
				s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
			).Direction(ui.RightToLeft).Children(func() {
				input.FloatInput(value, input.FloatOptions{
					Label: prop.Str("Email"),
					Icon:  icons.Mail,
				})
			})
		}, testkit.WithSize(340, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tok := h.Tokens().Peek()

		if err := h.Click("Email"); err != nil {
			t.Fatal(err)
		}
		field, _ := h.AccessByRole(ui.RoleTextField, "Email")
		frameTop := field.Bounds.Y - 1
		frameLeft := float32(24)
		frameW := float32(340 - 48)
		rtlInk, ok := paintedTintBounds(h.Image(), ui.Rect{X: frameLeft + 4, Y: frameTop - 10, W: frameW - 8, H: 18}, tok.Action.InlineText, tok.Surface.Canvas)
		if !ok {
			t.Fatal("missing RTL raised notch label ink")
		}
		if !(rtlInk.X > frameLeft+frameW/2) {
			t.Fatalf("RTL notch label not anchored on right edge: ink=%v", rtlInk)
		}
		leftNotchGap := ui.Rect{X: rtlInk.X - 3, Y: frameTop, W: 2, H: 2}
		rightNotchGap := ui.Rect{X: rtlInk.X + rtlInk.W + 1, Y: frameTop, W: 2, H: 2}
		if inputContainsColor(h.Image(), leftNotchGap, tok.Border.Control) || inputContainsColor(h.Image(), rightNotchGap, tok.Border.Control) {
			t.Fatalf("RTL top border not cut open around label %v", rtlInk)
		}
		leftShoulder := ui.Rect{X: frameLeft + 16, Y: frameTop, W: 24, H: 2}
		if !inputContainsColor(h.Image(), leftShoulder, tok.Border.Control) {
			t.Fatalf("missing intact left top border in RTL notch: %v", leftShoulder)
		}
	})

	t.Run("sizes-dpi-physical-notch-and-independent-cjk-non-overlap", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			size   button.Size
			height float32
		}{
			{"small", button.Small, 28},
			{"medium", button.Medium, 36},
			{"large", button.Large, 44},
		} {
			emptyA, emptyB := ui.NewSignal(""), ui.NewSignal("")
			valOnly := ui.NewSignal("核心配置")

			hLabelOnly := testkit.New(t, func() {
				toks := theme.TokensOf()
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(20),
					s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
				).Children(func() {
					input.FloatInput(emptyA, input.FloatOptions{
						Label: prop.Str("项目名称"),
						Size:  tc.size,
					})
				})
			}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tok := hLabelOnly.Tokens().Peek()
			if err := hLabelOnly.Click("项目名称"); err != nil {
				t.Fatal(err)
			}
			settleRasterScale(t, hLabelOnly)
			field, _ := hLabelOnly.AccessByRole(ui.RoleTextField, "项目名称")
			frameLeft := field.Bounds.X - 1
			frameTop := field.Bounds.Y - 1
			frameW := field.Bounds.W + 2
			fullBand := ui.Rect{X: frameLeft + 4, Y: frameTop - 12, W: frameW - 8, H: tc.height + 16}

			labelInk, ok := paintedTintBounds(hLabelOnly.Image(), fullBand, tok.Action.InlineText, tok.Surface.Canvas)
			if !ok {
				t.Fatalf("size=%s missing CJK label ink", tc.name)
			}

			hEmptyNoLabel := testkit.New(t, func() {
				toks := theme.TokensOf()
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(20),
					s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
				).Children(func() {
					input.FloatInput(emptyB, input.FloatOptions{
						Size: tc.size,
					})
				})
			}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

			hValOnly := testkit.New(t, func() {
				toks := theme.TokensOf()
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(20),
					s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
				).Children(func() {
					input.FloatInput(valOnly, input.FloatOptions{
						Size: tc.size,
					})
				})
			}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

			valInk, ok := diffBounds(hValOnly.Image(), hEmptyNoLabel.Image(), fullBand)
			if !ok {
				t.Fatalf("size=%s missing CJK value ink", tc.name)
			}
			if valInk.Y <= labelInk.Y+labelInk.H {
				t.Fatalf("size=%s CJK value overlapped notch label: label=%v value=%v", tc.name, labelInk, valInk)
			}

			for _, scale := range []float32{1, 1.5, 2} {
				value := ui.NewSignal("核心配置")
				h := testkit.New(t, func() {
					toks := theme.TokensOf()
					ui.Column().Style(
						s.Size(s.Fill),
						s.Padding(20),
						s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
					).Children(func() {
						input.FloatInput(value, input.FloatOptions{
							Label: prop.Str("项目名称"),
							Size:  tc.size,
						})
					})
				}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
				h.SetScale(scale)
				info, ok := h.AccessByRole(ui.RoleTextField, "项目名称")
				if !ok {
					t.Fatalf("scale=%v size=%s missing editor", scale, tc.name)
				}
				if absf(info.Bounds.H-(tc.height-2)) > 1 {
					t.Fatalf("scale=%v size=%s FloatNotch editor height=%v, want %v", scale, tc.name, info.Bounds.H, tc.height-2)
				}
				fLeft := info.Bounds.X - 1
				fTop := info.Bounds.Y - 1
				fW := info.Bounds.W + 2
				physLabel, ok := paintedTintBounds(h.Image(), scaleRect(ui.Rect{X: fLeft + 6, Y: fTop - 12, W: fW - 12, H: 20}, scale), tok.Text.Secondary, tok.Surface.Canvas)
				if !ok {
					t.Fatalf("scale=%v size=%s missing physical notch label pixels", scale, tc.name)
				}
				physLeftShoulder := scaleRect(ui.Rect{X: fLeft + 4, Y: fTop, W: 4, H: 2}, scale)
				physRightShoulder := scaleRect(ui.Rect{X: fLeft + fW - 24, Y: fTop, W: 16, H: 2}, scale)
				if !inputContainsColor(h.Image(), physLeftShoulder, tok.Border.Control) || !inputContainsColor(h.Image(), physRightShoulder, tok.Border.Control) {
					t.Fatalf("scale=%v size=%s missing physical border shoulders: left=%v right=%v", scale, tc.name, physLeftShoulder, physRightShoulder)
				}
				physRightGap := ui.Rect{X: physLabel.X + physLabel.W + scale, Y: fTop * scale, W: max(float32(2), 2*scale), H: max(float32(2), 2*scale)}
				if inputContainsColor(h.Image(), physRightGap, tok.Border.Control) {
					t.Fatalf("scale=%v size=%s physical border crossed notch gap %v", scale, tc.name, physRightGap)
				}
			}
		}
	})
}

func TestFloatInputInsideFocusValueBlurLifecycleAndIdleZeroFrames(t *testing.T) {
	value := ui.NewSignal("")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Gap(12)).Children(func() {
			input.FloatInput(value, input.FloatOptions{
				Label: prop.Str("Email address"),
				Style: input.FloatInside,
			})
			ui.Button("Blur target")
		})
	}, testkit.WithSize(360, 180), testkit.WithMode(theme.AppearanceLight))

	tok := h.Tokens().Peek()
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatal("resting empty FloatInside scheduled idle frames")
	}
	field, ok := h.AccessByRole(ui.RoleTextField, "Email address")
	if !ok {
		t.Fatal("missing native text field for FloatInside")
	}
	inner := ui.Rect{X: field.Bounds.X + 4, Y: field.Bounds.Y + 2, W: field.Bounds.W - 8, H: field.Bounds.H - 4}
	restInk, ok := paintedBounds(h.Image(), inner, tok.Surface.Inset)
	if !ok {
		t.Fatal("resting empty label painted no pixels")
	}
	if !areaHasTint(h.Image(), restInk, tok.Text.Muted, tok.Surface.Inset) {
		t.Fatal("resting empty label did not use muted text token")
	}

	if err := h.Click("Email address"); err != nil {
		t.Fatal(err)
	}
	if !h.Focused("Email address") {
		t.Fatal("clicking FloatInside did not focus native editor")
	}
	upperLabelScan := ui.Rect{X: field.Bounds.X + 10, Y: field.Bounds.Y + 2, W: field.Bounds.W - 20, H: 24}
	h.Advance(80 * time.Millisecond)
	midInk, ok := paintedBounds(h.Image(), ui.Rect{X: field.Bounds.X + 14, Y: field.Bounds.Y + 2, W: field.Bounds.W - 28, H: field.Bounds.H - 4}, tok.Surface.Inset)
	if !ok {
		t.Fatal("label missing mid-flight")
	}
	if !(midInk.Y < restInk.Y) {
		t.Fatalf("label did not start rising mid-flight: rest=%v mid=%v", restInk, midInk)
	}

	h.Advance(260 * time.Millisecond)
	floatedInk, ok := paintedBounds(h.Image(), upperLabelScan, tok.Surface.Inset)
	if !ok {
		t.Fatal("label missing after float settle")
	}
	if !(floatedInk.Y < midInk.Y) {
		t.Fatalf("label did not finish rising: mid=%v floated=%v", midInk, floatedInk)
	}
	if !(floatedInk.W < restInk.W) {
		t.Fatalf("floated label did not scale down: rest=%v floated=%v", restInk, floatedInk)
	}
	if !areaHasTint(h.Image(), floatedInk, tok.Action.InlineText, tok.Surface.Inset) {
		t.Fatal("focused floated label did not adopt brand text token")
	}

	if err := h.Click("Blur target"); err != nil {
		t.Fatal(err)
	}
	h.SettleMotion(2 * time.Second)
	returnedInk, ok := paintedBounds(h.Image(), inner, tok.Surface.Inset)
	if !ok || absf(returnedInk.Y-restInk.Y) > 1 || absf(returnedInk.W-restInk.W) > 2 {
		t.Fatalf("empty blur did not return label to rest: rest=%v returned=%v", restInk, returnedInk)
	}
	h.AssertBudget("settled resting FloatInside idle", testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero, Painted: testkit.Zero,
	}, func() {
		h.Advance(2 * time.Second)
	})
	if h.Animating() || h.FrameRequested() {
		t.Fatal("settled resting FloatInside scheduled idle frames")
	}

	if err := h.Click("Email address"); err != nil {
		t.Fatal(err)
	}
	h.Type("team@example.com")
	if value.Peek() != "team@example.com" {
		t.Fatalf("value = %q, want team@example.com", value.Peek())
	}
	if err := h.Click("Blur target"); err != nil {
		t.Fatal(err)
	}
	h.SettleMotion(2 * time.Second)
	populatedLabelInk, ok := paintedBounds(h.Image(), ui.Rect{X: field.Bounds.X + 4, Y: field.Bounds.Y + 2, W: field.Bounds.W - 8, H: 18}, tok.Surface.Inset)
	if !ok || absf(populatedLabelInk.Y-floatedInk.Y) > 1 {
		t.Fatalf("populated blur dropped label: floated=%v populated=%v", floatedInk, populatedLabelInk)
	}
	if !areaHasTint(h.Image(), populatedLabelInk, tok.Text.Secondary, tok.Surface.Inset) {
		t.Fatal("populated unfocused label did not settle to secondary text token")
	}
	h.AssertBudget("settled populated FloatInside idle", testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero, Painted: testkit.Zero,
	}, func() {
		h.Advance(2 * time.Second)
	})
	if h.Animating() || h.FrameRequested() {
		t.Fatal("settled populated FloatInside scheduled idle frames")
	}

	value.Set("")
	h.SettleMotion(2 * time.Second)
	clearedInk, ok := paintedBounds(h.Image(), inner, tok.Surface.Inset)
	if !ok || absf(clearedInk.Y-restInk.Y) > 1 {
		t.Fatalf("clearing value did not return label to center: rest=%v cleared=%v", restInk, clearedInk)
	}
}

func TestFloatInputPlaceholderAppearsOnlyWhenFloated(t *testing.T) {
	for _, tc := range []struct {
		name  string
		style input.FloatStyle
	}{
		{"notch", input.FloatNotch},
		{"inside", input.FloatInside},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal("")
			h := testkit.New(t, func() {
				toks := theme.TokensOf()
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(20),
					s.Gap(12),
					s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
				).Children(func() {
					input.FloatInput(value, input.FloatOptions{
						Label:       prop.Str("Workspace"),
						Placeholder: prop.Str("acme-studio"),
						Style:       tc.style,
					})
					ui.Button("Outside")
				})
			}, testkit.WithSize(360, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

			tok := h.Tokens().Peek()
			field, ok := h.AccessByRole(ui.RoleTextField, "Workspace")
			if !ok {
				t.Fatal("missing Workspace field")
			}

			noPHValue := ui.NewSignal("")
			hNoPH := testkit.New(t, func() {
				toks := theme.TokensOf()
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(20),
					s.Gap(12),
					s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
				).Children(func() {
					input.FloatInput(noPHValue, input.FloatOptions{
						Label: prop.Str("Workspace"),
						Style: tc.style,
					})
					ui.Button("Outside")
				})
			}, testkit.WithSize(360, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

			if diffPixels(h.Image(), hNoPH.Image(), field.Bounds) != 0 {
				t.Fatal("placeholder rendered while label was still resting centered")
			}

			if err := h.Click("Workspace"); err != nil {
				t.Fatal(err)
			}
			if err := hNoPH.Click("Workspace"); err != nil {
				t.Fatal(err)
			}
			placeholderBand := ui.Rect{
				X: field.Bounds.X + 20,
				Y: field.Bounds.Y + 8,
				W: field.Bounds.W - 30,
				H: field.Bounds.H - 10,
			}
			if tc.style == input.FloatInside {
				placeholderBand.Y = field.Bounds.Y + 24
				placeholderBand.H = 22
			}
			bg := tok.Surface.Canvas
			if tc.style == input.FloatInside {
				bg = tok.Surface.Inset
			}
			if diffPixels(h.Image(), hNoPH.Image(), placeholderBand) == 0 {
				t.Fatal("placeholder did not appear after floating")
			}
			if !areaHasTint(h.Image(), placeholderBand, tok.Text.Muted, bg) {
				t.Fatal("placeholder did not use muted text token")
			}

			if err := h.Click("Outside"); err != nil {
				t.Fatal(err)
			}
			if err := hNoPH.Click("Outside"); err != nil {
				t.Fatal(err)
			}
			if diffPixels(h.Image(), hNoPH.Image(), field.Bounds) != 0 {
				t.Fatal("placeholder remained visible after empty blur")
			}
		})
	}
}

func TestFloatInputLiveIMEPreeditAndCJKNonOverlap(t *testing.T) {
	for _, tc := range []struct {
		name  string
		style input.FloatStyle
	}{
		{"notch", input.FloatNotch},
		{"inside", input.FloatInside},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal("")
			h := testkit.New(t, func() {
				toks := theme.TokensOf()
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(24),
					s.Gap(12),
					s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
				).Children(func() {
					input.FloatInput(value, input.FloatOptions{
						Label:       prop.Str("项目名称"),
						Placeholder: prop.Str("输入中文或英文名称"),
						Style:       tc.style,
					})
					ui.Button("完成")
				})
			}, testkit.WithSize(360, 180), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

			tok := h.Tokens().Peek()
			bg := tok.Surface.Canvas
			if tc.style == input.FloatInside {
				bg = tok.Surface.Inset
			}
			field, ok := h.AccessByRole(ui.RoleTextField, "项目名称")
			if !ok {
				t.Fatal("missing CJK field")
			}
			inner := ui.Rect{X: field.Bounds.X + 4, Y: field.Bounds.Y + 2, W: field.Bounds.W - 8, H: field.Bounds.H - 4}
			restInk, ok := paintedBounds(h.Image(), inner, bg)
			if !ok {
				t.Fatal("missing resting CJK label ink")
			}

			if err := h.Click("项目名称"); err != nil {
				t.Fatal(err)
			}
			h.Compose("xiangmu", 7)
			settleRasterScale(t, h)
			if value.Peek() != "" {
				t.Fatalf("preedit mutated committed value: %q", value.Peek())
			}
			upperBand := ui.Rect{X: field.Bounds.X + 4, Y: field.Bounds.Y + 2, W: field.Bounds.W - 8, H: 18}
			if tc.style == input.FloatNotch {
				upperBand = ui.Rect{X: field.Bounds.X + 4, Y: field.Bounds.Y - 11, W: field.Bounds.W - 8, H: 17}
			}
			composeLabelInk, ok := paintedTintBounds(h.Image(), upperBand, tok.Action.InlineText, bg)
			if !ok || !(composeLabelInk.Y < restInk.Y) {
				t.Fatalf("label did not float during IME preedit: rest=%v compose=%v", restInk, composeLabelInk)
			}
			lowerBand := ui.Rect{
				X: field.Bounds.X + 8,
				Y: composeLabelInk.Y + composeLabelInk.H + 1,
				W: field.Bounds.W - 16,
				H: (field.Bounds.Y + field.Bounds.H) - (composeLabelInk.Y + composeLabelInk.H + 1),
			}
			if !areaHasTint(h.Image(), lowerBand, tok.Text.Primary, bg) {
				t.Fatalf("IME preedit text not painted below floated label: label=%v lower=%v", composeLabelInk, lowerBand)
			}

			h.Compose("", 0)
			if err := h.Click("完成"); err != nil {
				t.Fatal(err)
			}
			canceledInk, ok := paintedBounds(h.Image(), inner, bg)
			if !ok || absf(canceledInk.Y-restInk.Y) > 1 {
				t.Fatalf("label did not return after canceling empty IME: rest=%v got=%v", restInk, canceledInk)
			}

			if err := h.Click("项目名称"); err != nil {
				t.Fatal(err)
			}
			h.Compose("zhongwen", 8)
			h.Compose("", 0)
			h.Type("核心配置")
			if err := h.Click("完成"); err != nil {
				t.Fatal(err)
			}
			settleRasterScale(t, h)
			if value.Peek() != "核心配置" {
				t.Fatalf("value = %q, want 核心配置", value.Peek())
			}
			committedLabelInk, ok := paintedTintBounds(h.Image(), upperBand, tok.Text.Secondary, bg)
			if !ok || absf(committedLabelInk.Y-composeLabelInk.Y) > 1 {
				t.Fatalf("committed CJK value did not keep label floated: floated=%v got=%v", composeLabelInk, committedLabelInk)
			}
			cjkValueInk, ok := paintedTintBounds(h.Image(), lowerBand, tok.Text.Primary, bg)
			if !ok || cjkValueInk.Y <= committedLabelInk.Y+committedLabelInk.H {
				t.Fatalf("CJK value overlapped floated label: label=%v value=%v", committedLabelInk, cjkValueInk)
			}
		})
	}
}

func TestFloatInputNativeEditingUndoHandleAndOwnerSwap(t *testing.T) {
	first, second := ui.NewSignal("old-draft"), ui.NewSignal("preset-owner")
	bound := ui.NewSignal(first)
	withIcon := ui.NewSignal(true)
	invalid := ui.NewSignal(false)
	changes, submits := 0, 0
	var editor *ui.TextInputElement

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Gap(12)).Children(func() {
			ui.DynamicOn(bound.Get, func(sig *ui.Signal[string]) {
				editor = input.FloatInput(sig, input.FloatOptions{
					Label: prop.Str("API Token"),
					Icon: func() *ui.SVG {
						if withIcon.Get() {
							return icons.KeyRound()
						}
						return nil
					},
					Invalid: invalid.Get,
				})
				editor.OnChange(func() { changes++ }).OnSubmit(func() { submits++ })
			})
			ui.Button("Focus via Editor").OnClick(func() {
				if editor != nil && editor.Valid() {
					editor.Element.Focus()
				}
			})
		})
	}, testkit.WithSize(360, 180))

	if err := h.Click("Focus via Editor"); err != nil {
		t.Fatal(err)
	}
	if !h.Focused("API Token") {
		t.Fatal("returned editor did not focus native text input")
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("new-draft")
	if first.Peek() != "new-draft" || changes == 0 {
		t.Fatalf("typing failed: value=%q changes=%d", first.Peek(), changes)
	}
	h.Key(0, ui.KeyEnter)
	if submits != 1 {
		t.Fatalf("OnSubmit count = %d, want 1", submits)
	}
	// Changing decorations or validation state preserves native focus and undo history.
	withIcon.Set(false)
	invalid.Set(true)
	h.Frame()
	if !h.Focused("API Token") {
		t.Fatal("decoration change lost native focus")
	}
	h.Key(ui.Ctrl, ui.KeyZ)
	if first.Peek() == "new-draft" {
		t.Fatal("decoration change replaced native undo state")
	}

	// Re-apply an edit to first, then remount to second: Ctrl+Z on second must NOT restore first's draft.
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("first-final")
	if first.Peek() != "first-final" {
		t.Fatalf("first = %q, want first-final", first.Peek())
	}
	bound.Set(second)
	h.Frame()
	if h.Animating() {
		t.Fatal("remounting owner pointer scheduled cross-binding animation frames")
	}
	if err := h.Click("API Token"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Ctrl, ui.KeyZ)
	if second.Peek() != "preset-owner" {
		t.Fatalf("owner remount leaked prior owner's undo history into new owner: second=%q", second.Peek())
	}
}

func TestFloatInputSameValueOwnerSwapIsolatesUndoAndIMEPreedit(t *testing.T) {
	ownerA := ui.NewSignal("shared")
	ownerB := ui.NewSignal("shared")
	bound := ui.NewSignal(ownerA)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			ui.DynamicOn(bound.Get, func(sig *ui.Signal[string]) {
				input.FloatInput(sig, input.FloatOptions{
					Label: prop.Str("Name"),
				})
			})
		})
	}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))

	if err := h.Click("Name"); err != nil {
		t.Fatal(err)
	}
	h.Type("x")
	h.Key(0, ui.KeyBackspace)
	if ownerA.Peek() != "shared" {
		t.Fatalf("ownerA = %q, want shared", ownerA.Peek())
	}
	h.Compose("ni", 2)

	bound.Set(ownerB)
	h.Frame()
	if err := h.Click("Name"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Ctrl, ui.KeyZ)
	h.Type("!")
	if ownerB.Peek() != "shared!" {
		t.Fatalf("same-value owner swap leaked undo or IME preedit: ownerB=%q", ownerB.Peek())
	}
	if ownerA.Peek() != "shared" {
		t.Fatalf("editing ownerB mutated ownerA: ownerA=%q", ownerA.Peek())
	}
}

func TestFloatInputNilValueUsesStableFallback(t *testing.T) {
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Gap(12)).Children(func() {
			input.FloatInput(nil, input.FloatOptions{Label: prop.Str("Optional")})
			ui.Button("Blur")
		})
	}, testkit.WithSize(300, 140))
	if !h.HasText("Optional") {
		t.Fatal("nil value FloatInput failed to render")
	}
	if err := h.Click("Optional"); err != nil {
		t.Fatal(err)
	}
	h.Type("local")
	field, ok := h.AccessByRole(ui.RoleTextField, "Optional")
	if !ok || field.Value != "local" {
		t.Fatalf("nil value fallback did not retain typed draft: %+v", field)
	}
	if err := h.Click("Blur"); err != nil {
		t.Fatal(err)
	}
	h.SettleMotion(2 * time.Second)
	h.AssertBudget("settled nil-value FloatInput idle", testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero, Painted: testkit.Zero,
	}, func() {
		h.Advance(time.Second)
	})
	if h.Animating() || h.FrameRequested() {
		t.Fatal("settled nil-value FloatInput scheduled idle frames")
	}
}

func TestFloatInputPasswordRevealFocusOrderAndLeadingIcon(t *testing.T) {
	secret := ui.NewSignal("local-pass")
	visible := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			input.FloatInput(secret, input.FloatOptions{
				Label:    prop.Str("Passphrase"),
				Icon:     icons.Lock,
				Password: true,
				Reveal:   visible,
			})
		})
	}, testkit.WithSize(360, 140))
	h.SetLocale("en")

	before, ok := h.AccessByRole(ui.RoleTextField, "Passphrase")
	if !ok || !before.Password {
		t.Fatalf("password field not masked initially: %+v", before)
	}
	if err := h.Click("Passphrase"); err != nil {
		t.Fatal(err)
	}
	if !h.Focused("Passphrase") {
		t.Fatal("clicking Passphrase did not focus editor")
	}
	h.Type("1")
	h.Key(0, ui.KeyTab)
	if !h.Focused("Show password") {
		t.Fatal("Tab from Passphrase editor did not focus Show password button")
	}
	if err := h.Click("Show password"); err != nil {
		t.Fatal(err)
	}
	after, _ := h.AccessByRole(ui.RoleTextField, "Passphrase")
	if !visible.Peek() || after.Password || secret.Peek() != "local-pass1" || before.Bounds.W != after.Bounds.W {
		t.Fatalf("reveal altered value or geometry: visible=%v password=%v value=%q before=%v after=%v", visible.Peek(), after.Password, secret.Peek(), before.Bounds, after.Bounds)
	}
	h.Key(ui.Shift, ui.KeyTab)
	if !h.Focused("Passphrase") {
		t.Fatal("Shift+Tab from Hide password did not return focus to editor")
	}
	h.Key(ui.Ctrl, ui.KeyZ)
	if secret.Peek() != "local-pass" {
		t.Fatalf("visibility toggle broke native undo: secret=%q", secret.Peek())
	}
	if err := h.Click("Hide password"); err != nil {
		t.Fatal(err)
	}
	if err := h.Click("Passphrase"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Key(ui.Ctrl, ui.KeyC)
	if h.Clipboard() == secret.Peek() {
		t.Fatal("masked password leaked through clipboard copy")
	}
}

func TestFloatInputErrorHelpReadOnlyAndDisabled(t *testing.T) {
	value := ui.NewSignal("immutable")
	readOnly := ui.NewSignal(true)
	disabled := ui.NewSignal(false)
	ancestorDisabled := ui.NewSignal(false)
	errMsg := "Must include a domain"
	helpMsg := "Visible to team members"

	h := testkit.New(t, func() {
		toks := theme.TokensOf()
		ui.Column().Style(
			s.Size(s.Fill),
			s.Padding(24),
			s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
		).Disabled(ancestorDisabled).Children(func() {
			input.FloatInput(value, input.FloatOptions{
				Label:    prop.Str("Account"),
				Error:    prop.Str(errMsg),
				Help:     prop.Str(helpMsg),
				ReadOnly: readOnly.Get,
			}).Disabled(disabled)
		})
	}, testkit.WithSize(360, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	info, ok := h.AccessByRole(ui.RoleTextField, "Account")
	if !ok || !info.Invalid || !info.ReadOnly {
		t.Fatalf("expected invalid read-only field: %+v", info)
	}
	if !h.HasText(errMsg) || !h.HasText(helpMsg) {
		t.Fatal("missing error or help text below FloatInput")
	}
	if !strings.Contains(info.Description, errMsg) && !strings.Contains(info.Description, helpMsg) {
		t.Fatalf("accessibility Description missing linked error/help text: %q", info.Description)
	}
	if err := h.Click("Account"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Key(ui.Ctrl, ui.KeyC)
	h.Type("overwrite")
	if value.Peek() != "immutable" || h.Clipboard() != "immutable" {
		t.Fatalf("read-only broke copy or allowed edit: value=%q clip=%q", value.Peek(), h.Clipboard())
	}

	readOnly.Set(false)
	disabled.Set(true)
	h.Frame()
	info, _ = h.AccessByRole(ui.RoleTextField, "Account")
	if !info.Disabled {
		t.Fatal("expected self-disabled field")
	}
	h.Type("nope")
	if value.Peek() != "immutable" {
		t.Fatal("disabled field accepted input")
	}

	disabled.Set(false)
	ancestorDisabled.Set(true)
	h.Frame()
	info, _ = h.AccessByRole(ui.RoleTextField, "Account")
	if !info.Disabled {
		t.Fatal("ancestor Disabled(true) did not disable FloatInput")
	}
}

func TestFloatInputPostChildrenDisabledVisualsAndRecovery(t *testing.T) {
	value := ui.NewSignal("immutable")
	postDisabled := ui.NewSignal(false)
	errMsg := "Must include a domain"

	h := testkit.New(t, func() {
		toks := theme.TokensOf()
		ui.Column().Style(
			s.Size(s.Fill),
			s.Padding(24),
			s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
		).DimDisabled(false).Children(func() {
			input.FloatInput(value, input.FloatOptions{
				Label: prop.Str("Account"),
				Error: prop.Str(errMsg),
			})
		}).Disabled(postDisabled)
	}, testkit.WithSize(360, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tok := h.Tokens().Peek()

	postDisabled.Set(true)
	h.Frame()
	h.Frame()
	info, ok := h.AccessByRole(ui.RoleTextField, "Account")
	if !ok || !info.Disabled {
		t.Fatalf("post-Children ancestor Disabled(true) did not disable FloatInput: %+v", info)
	}
	frameTop := info.Bounds.Y - 1
	frameLeft := info.Bounds.X - 1
	frameW := info.Bounds.W + 2
	rightBorder := ui.Rect{X: frameLeft + frameW - 32, Y: frameTop, W: 16, H: 2}
	if inputContainsColor(h.Image(), rightBorder, tok.Status.Danger.Mark) {
		t.Fatalf("post-Children Disabled(true) kept enabled invalid border in %v", rightBorder)
	}
	interiorFill := ui.Rect{X: frameLeft + frameW - 40, Y: frameTop + 10, W: 20, H: 16}
	if !inputContainsColor(h.Image(), interiorFill, tok.Disabled.Surface) {
		t.Fatalf("post-Children Disabled(true) did not apply disabled surface token in %v", interiorFill)
	}
	labelBand := ui.Rect{X: frameLeft + 8, Y: frameTop - 10, W: 80, H: 18}
	if !areaHasTint(h.Image(), labelBand, tok.Disabled.Text, tok.Surface.Canvas) {
		t.Fatalf("post-Children Disabled(true) did not apply disabled text token in %v", labelBand)
	}
	h.AssertBudget("post-Children disabled FloatInput idle", testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero, Painted: testkit.Zero,
	}, func() {
		h.Advance(time.Second)
	})
	if h.Animating() || h.FrameRequested() {
		t.Fatal("post-Children disabled FloatInput scheduled idle frames")
	}

	postDisabled.Set(false)
	h.Frame()
	h.Frame()
	info, _ = h.AccessByRole(ui.RoleTextField, "Account")
	if info.Disabled {
		t.Fatal("clearing post-Children Disabled(false) left FloatInput disabled")
	}
	if !inputContainsColor(h.Image(), rightBorder, tok.Status.Danger.Mark) {
		t.Fatalf("clearing post-Children Disabled(false) did not restore invalid border token in %v", rightBorder)
	}
	if err := h.Click("Account"); err != nil {
		t.Fatal(err)
	}
	h.Type("!")
	if value.Peek() != "immutable!" {
		t.Fatalf("re-enabled FloatInput rejected input: value=%q", value.Peek())
	}

	passVal := ui.NewSignal("secret")
	reveal := ui.NewSignal(false)
	passPostDis := ui.NewSignal(true)
	hPass := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			input.FloatInput(passVal, input.FloatOptions{
				Label:    prop.Str("Secret"),
				Password: true,
				Reveal:   reveal,
			})
		}).Disabled(passPostDis)
	}, testkit.WithSize(360, 120), testkit.WithReduceMotion(true))
	hPass.SetLocale("en")
	hPass.Frame()
	hPass.Frame()
	revInfo, ok := hPass.AccessByRole(ui.RoleButton, "Show password")
	if !ok || !revInfo.Disabled {
		t.Fatalf("post-Children Disabled(true) did not disable Reveal button: %+v", revInfo)
	}
	passPostDis.Set(false)
	hPass.Frame()
	hPass.Frame()
	revInfo, _ = hPass.AccessByRole(ui.RoleButton, "Show password")
	if revInfo.Disabled {
		t.Fatal("clearing post-Children Disabled(false) did not re-enable Reveal button")
	}
}

func TestFloatInputAppearancesModesHighContrastAndFocusRing(t *testing.T) {
	for _, style := range []input.FloatStyle{input.FloatNotch, input.FloatInside} {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			for _, highContrast := range []bool{false, true} {
				for _, face := range []input.Appearance{input.Outlined, input.Filled, input.Underlined} {
					t.Run(fmt.Sprintf("style=%d/%s/hc=%t/face=%d", style, mode, highContrast, face), func(t *testing.T) {
						value := ui.NewSignal("")
						invalid := ui.NewSignal(false)
						h := testkit.New(t, func() {
							toks := theme.TokensOf()
							ui.Column().Style(
								s.Size(s.Fill),
								s.Padding(20),
								s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
							).Children(func() {
								input.FloatInput(value, input.FloatOptions{
									Label:      prop.Str("Endpoint"),
									Appearance: face,
									Style:      style,
									Invalid:    invalid.Get,
								})
							})
						}, testkit.WithSize(320, 120), testkit.WithMode(mode), testkit.WithHighContrast(highContrast), testkit.WithReduceMotion(true))

						tok := h.Tokens().Peek()
						backdrop := tok.Surface.Canvas
						if style == input.FloatInside && face == input.Outlined {
							backdrop = tok.Surface.Inset
						}
						if face == input.Filled {
							backdrop = tok.Surface.Base
						}
						if ratio := theme.ContrastRatio(tok.Action.InlineText, backdrop); ratio < theme.ContrastNormalText {
							t.Fatalf("focused action label contrast = %.2f < %.1f", ratio, theme.ContrastNormalText)
						}
						if ratio := theme.ContrastRatio(tok.Status.Danger.Text, backdrop); ratio < theme.ContrastNormalText {
							t.Fatalf("error label contrast = %.2f < %.1f", ratio, theme.ContrastNormalText)
						}

						h.Key(0, ui.KeyTab)
						if !h.Focused("Endpoint") {
							t.Fatal("Tab did not focus FloatInput")
						}
						info, _ := h.AccessByRole(ui.RoleTextField, "Endpoint")
						r := info.Bounds
						ringArea := ui.Rect{X: r.X + r.W - 24, Y: r.Y - 9, W: 10, H: 8}
						if face == input.Underlined {
							if inputContainsColor(h.Image(), ringArea, tok.Focus.Ring) {
								t.Fatalf("underlined FloatInput must not draw outer focus ring above %v", r)
							}
							underlineArea := ui.Rect{X: r.X + r.W - 24, Y: r.Y + r.H - 2, W: 10, H: 8}
							if !inputContainsColor(h.Image(), underlineArea, tok.Focus.Ring) {
								t.Fatalf("underlined FloatInput missing bottom focus highlight near %v", r)
							}
							invalid.Set(true)
							h.Frame()
							if inputContainsColor(h.Image(), ringArea, tok.Focus.InvalidRing) {
								t.Fatalf("invalid underlined FloatInput must not draw outer focus ring above %v", r)
							}
							if !inputContainsColor(h.Image(), underlineArea, tok.Focus.InvalidRing) {
								t.Fatalf("invalid underlined FloatInput missing bottom focus highlight near %v", r)
							}
							return
						}
						if !inputContainsColor(h.Image(), ringArea, tok.Focus.Ring) {
							t.Fatalf("missing focus ring above %v", r)
						}
						invalid.Set(true)
						h.Frame()
						if !inputContainsColor(h.Image(), ringArea, tok.Focus.InvalidRing) {
							t.Fatalf("missing invalid focus ring above %v", r)
						}
					})
				}
			}
		}
	}
}

func TestFloatInputReduceMotionSystemPreferenceAndHiddenRoute(t *testing.T) {
	t.Run("mid-flight-reduce-motion", func(t *testing.T) {
		value := ui.NewSignal("")
		h := testkit.New(t, func() {
			toks := theme.TokensOf()
			ui.Column().Style(
				s.Size(s.Fill),
				s.Padding(24),
				s.Gap(12),
				s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
			).Children(func() {
				input.FloatInput(value, input.FloatOptions{Label: prop.Str("Title")})
				ui.Button("Other")
			})
		}, testkit.WithSize(320, 140), testkit.WithMode(theme.AppearanceLight))
		tok := h.Tokens().Peek()

		field, _ := h.AccessByRole(ui.RoleTextField, "Title")
		inner := ui.Rect{X: field.Bounds.X + 14, Y: field.Bounds.Y + 2, W: field.Bounds.W - 28, H: field.Bounds.H - 4}
		restInk, _ := paintedBounds(h.Image(), inner, tok.Surface.Canvas)

		if err := h.Click("Title"); err != nil {
			t.Fatal(err)
		}
		h.Advance(60 * time.Millisecond)
		midInk, _ := paintedBounds(h.Image(), ui.Rect{X: field.Bounds.X + 10, Y: field.Bounds.Y - 12, W: field.Bounds.W - 20, H: field.Bounds.H + 10}, tok.Surface.Canvas)
		h.SetReduceMotion(true)
		h.Frame()
		snappedInk, _ := paintedTintBounds(h.Image(), ui.Rect{X: field.Bounds.X + 10, Y: field.Bounds.Y - 12, W: field.Bounds.W - 20, H: 18}, tok.Action.InlineText, tok.Surface.Canvas)
		if !(snappedInk.Y < midInk.Y && snappedInk.Y < restInk.Y) {
			t.Fatalf("mid-flight ReduceMotion did not converge immediately: rest=%v mid=%v snap=%v", restInk, midInk, snappedInk)
		}
		if h.Animating() {
			t.Fatal("mid-flight ReduceMotion did not stop animation")
		}
	})

	t.Run("system-reduce-motion", func(t *testing.T) {
		value := ui.NewSignal("")
		h := testkit.New(t, func() {
			toks := theme.TokensOf()
			ui.Column().Style(
				s.Size(s.Fill),
				s.Padding(24),
				s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
			).Children(func() {
				input.FloatInput(value, input.FloatOptions{Label: prop.Str("Host")})
			})
		}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight))
		tok := h.Tokens().Peek()
		h.SetReduceMotion(true)
		field, _ := h.AccessByRole(ui.RoleTextField, "Host")
		inner := ui.Rect{X: field.Bounds.X + 10, Y: field.Bounds.Y + 2, W: field.Bounds.W - 20, H: field.Bounds.H - 4}
		restInk, _ := paintedBounds(h.Image(), inner, tok.Surface.Canvas)
		if err := h.Click("Host"); err != nil {
			t.Fatal(err)
		}
		if h.Animating() {
			t.Fatal("system ReduceMotion started animation frames")
		}
		topScan := ui.Rect{X: field.Bounds.X + 10, Y: field.Bounds.Y - 12, W: field.Bounds.W - 20, H: 18}
		if snappedBounds, ok := paintedBounds(h.Image(), topScan, tok.Surface.Canvas); !ok || !(snappedBounds.Y < restInk.Y-6) {
			t.Fatalf("system ReduceMotion did not snap label immediately on click frame: rest=%v snapped=%v", restInk, snappedBounds)
		}
		// Allow MyGo's scaleWatch baseline settle to sharpen scaled glyphs.
		settleRasterScale(t, h)
		immediateInk, ok := paintedTintBounds(h.Image(), topScan, tok.Action.InlineText, tok.Surface.Canvas)
		if !ok || !(immediateInk.Y < restInk.Y-6) {
			t.Fatalf("system ReduceMotion did not snap immediately: rest=%v immediate=%v", restInk, immediateInk)
		}
	})

	t.Run("hidden-route-stops-frames", func(t *testing.T) {
		value := ui.NewSignal("")
		hidden := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Hidden(hidden).Children(func() {
				input.FloatInput(value, input.FloatOptions{Label: prop.Str("HiddenField")})
			})
		}, testkit.WithSize(320, 120))
		if err := h.Click("HiddenField"); err != nil {
			t.Fatal(err)
		}
		h.Advance(50 * time.Millisecond)
		hidden.Set(true)
		h.Frame()
		h.AssertBudget("hidden FloatInput idle", testkit.Budget{
			Made: testkit.Zero, Measured: testkit.Zero, Painted: testkit.Zero,
		}, func() {
			h.Advance(time.Second)
		})
		if h.Animating() || h.FrameRequested() {
			t.Fatal("hidden FloatInput kept scheduling frames")
		}
	})
}

func TestFloatInputLongLabelRTLSizesAndDPIScaling(t *testing.T) {
	for _, tc := range []struct {
		name  string
		style input.FloatStyle
	}{
		{"notch", input.FloatNotch},
		{"inside", input.FloatInside},
	} {
		t.Run("long-label-with-endicon-and-reveal-"+tc.name, func(t *testing.T) {
			valueA, valueB := ui.NewSignal(""), ui.NewSignal("")
			revealA, revealB := ui.NewSignal(false), ui.NewSignal(false)
			longLabel := "Very long organization workspace identifier label that must truncate cleanly"
			render := func(val *ui.Signal[string], rev *ui.Signal[bool], label string) *testkit.Harness {
				h := testkit.New(t, func() {
					toks := theme.TokensOf()
					ui.Column().Style(
						s.Width(220),
						s.Padding(16),
						s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
					).Children(func() {
						input.FloatInput(val, input.FloatOptions{
							Label:    prop.Str(label),
							Icon:     icons.Search,
							EndIcon:  icons.Globe,
							Style:    tc.style,
							Password: true,
							Reveal:   rev,
						})
					})
				}, testkit.WithSize(260, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				return h
			}
			hWithLabel := render(valueA, revealA, longLabel)
			hNoLabel := render(valueB, revealB, "")

			field, ok := hWithLabel.AccessByRole(ui.RoleTextField, longLabel)
			if !ok {
				t.Fatal("missing long label field")
			}
			revealBtn, ok := hWithLabel.AccessByRole(ui.RoleButton, "Show password")
			if !ok {
				t.Fatal("missing reveal button")
			}
			fullFrame := ui.Rect{X: 16, Y: field.Bounds.Y, W: 220 - 32, H: field.Bounds.H}
			labelDiff, ok := diffBounds(hWithLabel.Image(), hNoLabel.Image(), fullFrame)
			if !ok {
				t.Fatal("long label painted no pixels in full frame diff")
			}
			if labelDiff.X+labelDiff.W > field.Bounds.X+field.Bounds.W+1 {
				t.Fatalf("long label spilled past editor slot into EndIcon/Reveal: labelDiff=%v field=%v reveal=%v", labelDiff, field.Bounds, revealBtn.Bounds)
			}
		})
	}

	t.Run("rtl-inside-mirrors-icon-and-origin", func(t *testing.T) {
		value := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Direction(ui.RightToLeft).Children(func() {
				input.FloatInput(value, input.FloatOptions{
					Label: prop.Str("Email"),
					Icon:  icons.Mail,
					Style: input.FloatInside,
				})
			})
		}, testkit.WithSize(340, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tok := h.Tokens().Peek()
		field, ok := h.AccessByRole(ui.RoleTextField, "Email")
		if !ok {
			t.Fatal("missing RTL field")
		}
		inner := ui.Rect{X: field.Bounds.X + 4, Y: field.Bounds.Y + 2, W: field.Bounds.W - 8, H: field.Bounds.H - 4}
		restInk, ok := paintedBounds(h.Image(), inner, tok.Surface.Inset)
		if !ok {
			t.Fatal("missing RTL resting label ink")
		}
		if err := h.Click("Email"); err != nil {
			t.Fatal(err)
		}
		if h.Animating() {
			t.Fatal("RTL ReduceMotion FloatInput animated instead of snapping")
		}
		// Allow MyGo's scaleWatch baseline settle to sharpen scaled glyphs.
		settleRasterScale(t, h)
		floatedInk, ok := paintedTintBounds(h.Image(), ui.Rect{X: field.Bounds.X + 4, Y: field.Bounds.Y + 2, W: field.Bounds.W - 8, H: 20}, tok.Action.InlineText, tok.Surface.Inset)
		if !ok {
			t.Fatal("missing floated RTL label ink")
		}
		restRight := restInk.X + restInk.W
		floatedRight := floatedInk.X + floatedInk.W
		if absf(restRight-floatedRight) > 3 {
			t.Fatalf("RTL floated label drifted from right start edge: rest=%v floated=%v", restInk, floatedInk)
		}
		if !(floatedInk.Y < restInk.Y-6) {
			t.Fatalf("RTL label did not float upward: rest=%v floated=%v", restInk, floatedInk)
		}
	})

	t.Run("inside-sizes-and-dpi-scales", func(t *testing.T) {
		for _, scale := range []float32{1, 1.5, 2} {
			for _, tc := range []struct {
				name   string
				size   button.Size
				height float32
			}{
				{"small", button.Small, 46},
				{"medium", button.Medium, 52},
				{"large", button.Large, 58},
			} {
				value := ui.NewSignal("hello")
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(280), s.Padding(16)).Children(func() {
						input.FloatInput(value, input.FloatOptions{
							Label: prop.Str("Field"),
							Size:  tc.size,
							Style: input.FloatInside,
						})
					})
				}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
				h.SetScale(scale)
				info, ok := h.AccessByRole(ui.RoleTextField, "Field")
				if !ok {
					t.Fatalf("scale=%v size=%s missing editor", scale, tc.name)
				}
				if absf(info.Bounds.H-(tc.height-2)) > 1 {
					t.Fatalf("scale=%v size=%s editor height=%v, want %v", scale, tc.name, info.Bounds.H, tc.height-2)
				}
			}
		}
	})
}

func absf(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func diffPixels(a, b *image.RGBA, area ui.Rect) int {
	x0, y0 := max(0, int(area.X)), max(0, int(area.Y))
	x1, y1 := min(a.Bounds().Max.X, int(area.X+area.W)), min(a.Bounds().Max.Y, int(area.Y+area.H))
	count := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				count++
			}
		}
	}
	return count
}

func TestFloatNotchPathReuseDualInstancesAndHaloRingSameFrame(t *testing.T) {
	for _, opts := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight, HighContrast: true},
		{Mode: theme.AppearanceDark, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%v/hc=%t", opts.Mode, opts.HighContrast), func(t *testing.T) {
			valA, valB := ui.NewSignal("one"), ui.NewSignal("two")
			h := testkit.New(t, func() {
				toks := theme.TokensOf()
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(24),
					s.Gap(28),
					s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
				).Children(func() {
					input.FloatInput(valA, input.FloatOptions{
						Label: prop.Str("Code"),
					})
					input.FloatInput(valB, input.FloatOptions{
						Label: prop.Str("Workspace Identifier"),
					})
				})
			}, testkit.WithSize(420, 220), testkit.WithAppearanceOptions(opts), testkit.WithHighContrast(opts.HighContrast), testkit.WithReduceMotion(true))

			tok := h.Tokens().Peek()
			if tok.Focus.Halo.A == 0 {
				t.Fatalf("expected non-zero focus halo for %+v", opts)
			}

			unfocused := h.Image()
			if err := h.Click("Code"); err != nil {
				t.Fatal(err)
			}
			imgA := h.Image()

			fieldA, ok := h.AccessByRole(ui.RoleTextField, "Code")
			if !ok {
				t.Fatal("missing Code field")
			}
			fieldB, ok := h.AccessByRole(ui.RoleTextField, "Workspace Identifier")
			if !ok {
				t.Fatal("missing Workspace Identifier field")
			}

			checkFocusedNotch := func(img *image.RGBA, field ui.AccessInfo, label string) {
				t.Helper()
				frameLeft := field.Bounds.X - 1
				frameTop := field.Bounds.Y - 1
				frameW := field.Bounds.W + 2

				labelBand := ui.Rect{X: frameLeft + 8, Y: frameTop - 10, W: frameW - 16, H: 18}
				labelInk, ok := paintedTintBounds(unfocused, labelBand, tok.Text.Secondary, tok.Surface.Canvas)
				if !ok {
					t.Fatalf("%s: missing raised label ink in the unfocused reference", label)
				}
				rightShoulder := ui.Rect{X: frameLeft + frameW - 36, Y: frameTop, W: 20, H: 2}
				if !inputContainsColor(img, rightShoulder, tok.Border.Control) {
					t.Fatalf("%s: missing top border shoulder %v", label, rightShoulder)
				}
				borderGap := ui.Rect{X: labelInk.X + 2, Y: frameTop, W: max(float32(4), labelInk.W-4), H: 2}
				if inputContainsColor(img, borderGap, tok.Border.Control) {
					t.Fatalf("%s: border crossed notch gap %v", label, borderGap)
				}
				ringExpand := tok.Focus.Offset + tok.Focus.Width
				rightRing := ui.Rect{X: frameLeft + frameW - 36, Y: frameTop - ringExpand - 1, W: 20, H: tok.Focus.Width + 2}
				if !inputContainsColor(img, rightRing, tok.Focus.Ring) {
					t.Fatalf("%s: missing focus ring shoulder %v", label, rightRing)
				}
				haloTint := theme.Composite(tok.Focus.Halo, tok.Surface.Canvas)
				rightHalo := ui.Rect{X: frameLeft + frameW - 36, Y: frameTop - ringExpand - 2, W: 20, H: 2}
				if !areaHasTint(img, rightHalo, haloTint, tok.Surface.Canvas) {
					t.Fatalf("%s: missing outer focus halo shoulder %v (want ~%v)", label, rightHalo, haloTint)
				}
				notchRingCut := ui.Rect{X: labelInk.X + 2, Y: frameTop - ringExpand - 3, W: max(float32(4), labelInk.W-4), H: ringExpand + 2}
				bg := inputColor(tok.Surface.Canvas)
				for y := int(notchRingCut.Y); y < int(notchRingCut.Y+notchRingCut.H); y++ {
					for x := int(notchRingCut.X); x < int(notchRingCut.X+notchRingCut.W); x++ {
						if unfocused.RGBAAt(x, y) == bg && img.RGBAAt(x, y) != bg {
							t.Fatalf("%s: focus paint crossed the opening at (%d,%d)", label, x, y)
						}
					}
				}
			}

			checkUnfocusedNotch := func(img *image.RGBA, field ui.AccessInfo, label string) {
				t.Helper()
				frameLeft := field.Bounds.X - 1
				frameTop := field.Bounds.Y - 1
				frameW := field.Bounds.W + 2

				labelBand := ui.Rect{X: frameLeft + 8, Y: frameTop - 10, W: frameW - 16, H: 18}
				labelInk, ok := paintedTintBounds(img, labelBand, tok.Text.Secondary, tok.Surface.Canvas)
				if !ok {
					t.Fatalf("%s: missing unfocused secondary label ink", label)
				}
				rightShoulder := ui.Rect{X: frameLeft + frameW - 36, Y: frameTop, W: 20, H: 2}
				if !inputContainsColor(img, rightShoulder, tok.Border.Control) {
					t.Fatalf("%s: missing unfocused top border shoulder %v", label, rightShoulder)
				}
				borderGap := ui.Rect{X: labelInk.X + 2, Y: frameTop, W: max(float32(4), labelInk.W-4), H: 2}
				if inputContainsColor(img, borderGap, tok.Border.Control) {
					t.Fatalf("%s: unfocused border crossed notch gap %v", label, borderGap)
				}
				ringExpand := tok.Focus.Offset + tok.Focus.Width
				aboveShoulder := ui.Rect{X: frameLeft + frameW - 36, Y: frameTop - ringExpand - 3, W: 20, H: ringExpand + 2}
				if inputContainsColor(img, aboveShoulder, tok.Focus.Ring) {
					t.Fatalf("%s: unfocused field painted stray focus ring %v", label, aboveShoulder)
				}
			}

			checkFocusedNotch(imgA, fieldA, "Code")
			checkUnfocusedNotch(imgA, fieldB, "Workspace Identifier")

			h.Frame()
			imgA2 := h.Image()
			full := ui.Rect{W: 420, H: 220}
			if n := diffPixels(imgA, imgA2, full); n != 0 {
				t.Fatalf("steady-state reused path frame differed by %d pixels", n)
			}

			if err := h.Click("Workspace Identifier"); err != nil {
				t.Fatal(err)
			}
			imgB := h.Image()
			checkUnfocusedNotch(imgB, fieldA, "Code")
			checkFocusedNotch(imgB, fieldB, "Workspace Identifier")
		})
	}
}
