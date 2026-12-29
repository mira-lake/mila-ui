package floatinput_test

import (
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/floatinput"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func inputContainsColor(img *image.RGBA, r ui.Rect, c s.Color) bool {
	want := testkit.ColorFromStyle(c)
	x0 := max(img.Bounds().Min.X, int(r.X))
	y0 := max(img.Bounds().Min.Y, int(r.Y))
	x1 := min(img.Bounds().Max.X, int(r.X+r.W))
	y1 := min(img.Bounds().Max.Y, int(r.Y+r.H))
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if img.RGBAAt(x, y) == want {
				return true
			}
		}
	}
	return false
}

func floatClipRect(bounds image.Rectangle, area ui.Rect) image.Rectangle {
	return image.Rectangle{
		Min: image.Pt(int(area.X), int(area.Y)),
		Max: image.Pt(int(area.X+area.W), int(area.Y+area.H)),
	}.Intersect(bounds)
}

func floatInkBounds(img *image.RGBA, area ui.Rect, bg s.Color) (ui.Rect, bool) {
	clip := floatClipRect(img.Bounds(), area)
	if clip.Empty() {
		return ui.Rect{}, false
	}
	b, ok := testkit.PaintedBounds(img.SubImage(clip), testkit.ColorFromStyle(bg), 12)
	if !ok {
		return ui.Rect{}, false
	}
	return ui.Rect{
		X: float32(b.Min.X),
		Y: float32(b.Min.Y),
		W: float32(b.Dx()),
		H: float32(b.Dy()),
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
	want, back := testkit.ColorFromStyle(target), testkit.ColorFromStyle(bg)
	minX, minY := 1<<30, 1<<30
	maxX, maxY := -1, -1
	x0, y0 := max(0, int(area.X)), max(0, int(area.Y))
	x1, y1 := min(img.Bounds().Max.X, int(area.X+area.W)), min(img.Bounds().Max.Y, int(area.Y+area.H))
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			px := img.RGBAAt(x, y)
			if testkit.ColorDist(px, back) <= 12 {
				continue
			}
			if testkit.ColorDist(px, want) <= 28 {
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

func floatDiffBounds(a, b *image.RGBA, area ui.Rect) (ui.Rect, bool) {
	clip := floatClipRect(a.Bounds(), area).Intersect(b.Bounds())
	if clip.Empty() {
		return ui.Rect{}, false
	}
	r, n := testkit.DiffBounds(a.SubImage(clip), b.SubImage(clip))
	if n == 0 {
		return ui.Rect{}, false
	}
	return ui.Rect{
		X: float32(r.Min.X),
		Y: float32(r.Min.Y),
		W: float32(r.Dx()),
		H: float32(r.Dy()),
	}, true
}

func floatDiffPixels(a, b *image.RGBA, area ui.Rect) int {
	clip := floatClipRect(a.Bounds(), area).Intersect(b.Bounds())
	if clip.Empty() {
		return 0
	}
	return testkit.DiffPixels(a.SubImage(clip), b.SubImage(clip))
}

func scaleRect(r ui.Rect, sc float32) ui.Rect {
	return ui.Rect{X: r.X * sc, Y: r.Y * sc, W: r.W * sc, H: r.H * sc}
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
					floatinput.Input(value, floatinput.Options{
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
	restInk, ok := floatInkBounds(h.Image(), restInner, tok.Surface.Canvas)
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
	if inputContainsColor(h.Image(), leftNotchGap, tok.Focus.Ring) || inputContainsColor(h.Image(), rightNotchGap, tok.Focus.Ring) {
		t.Fatalf("focused notched border was not cut open around raised label %v", floatedInk)
	}

	rightShoulder := ui.Rect{X: frameLeft + frameW - 32, Y: frameTop, W: 16, H: 2}
	if !inputContainsColor(h.Image(), rightShoulder, tok.Focus.Ring) {
		t.Fatalf("missing single-ring focus shoulder to the right of notch: %v", rightShoulder)
	}
	aboveShoulder := ui.Rect{X: frameLeft + frameW - 32, Y: frameTop - 6, W: 16, H: 5}
	if inputContainsColor(h.Image(), aboveShoulder, tok.Focus.Ring) {
		t.Fatalf("unexpected outer gap focus ring above single-ring notch: %v", aboveShoulder)
	}
	notchRingCut := ui.Rect{X: floatedInk.X + 2, Y: frameTop, W: max(float32(4), floatedInk.W-4), H: 2}
	if inputContainsColor(h.Image(), notchRingCut, tok.Focus.Ring) {
		t.Fatalf("focus border painted across the notched label window %v", notchRingCut)
	}

	h.Type("team@example.com")
	if err := h.Click("Below"); err != nil {
		t.Fatal(err)
	}
	h.SettleMotion(2 * time.Second)
	if !areaHasTint(h.Image(), notchLabelScan, tok.Text.Secondary, tok.Surface.Canvas) {
		t.Fatal("populated label lost its secondary ink")
	}
	// Compare the glyph silhouette independently of the focus tint.
	labelBand := ui.Rect{X: floatedInk.X, W: floatedInk.W, Y: notchLabelScan.Y, H: notchLabelScan.H}
	populatedInk, ok := floatInkBounds(h.Image(), labelBand, tok.Surface.Canvas)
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
	returnedInk, ok := floatInkBounds(h.Image(), restInner, tok.Surface.Canvas)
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
				floatinput.Input(value, floatinput.Options{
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
		if inputContainsColor(h.Image(), leftNotchGap, tok.Focus.Ring) || inputContainsColor(h.Image(), rightNotchGap, tok.Focus.Ring) {
			t.Fatalf("monospace notch cutout did not clear label span %v (left=%v right=%v)", labelInk, leftNotchGap, rightNotchGap)
		}
		leftShoulder := ui.Rect{X: frameLeft + 4, Y: frameTop, W: 4, H: 2}
		rightShoulder := ui.Rect{X: frameLeft + frameW - 24, Y: frameTop, W: 16, H: 2}
		if !inputContainsColor(h.Image(), leftShoulder, tok.Focus.Ring) || !inputContainsColor(h.Image(), rightShoulder, tok.Focus.Ring) {
			t.Fatalf("missing single-ring focus shoulders outside monospace notch: left=%v right=%v", leftShoulder, rightShoulder)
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
				floatinput.Input(value, floatinput.Options{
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
		if inputContainsColor(h.Image(), rightNotchGap, tok.Focus.Ring) {
			t.Fatalf("top border cut into truncated monospace label %v", labelInk)
		}
		leftShoulder := ui.Rect{X: frameLeft + 4, Y: frameTop, W: 4, H: 2}
		rightShoulder := ui.Rect{X: frameLeft + frameW - 12, Y: frameTop, W: 6, H: 2}
		if !inputContainsColor(h.Image(), leftShoulder, tok.Focus.Ring) || !inputContainsColor(h.Image(), rightShoulder, tok.Focus.Ring) {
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
				floatinput.Input(value, floatinput.Options{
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
				floatinput.Input(value, floatinput.Options{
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
		if inputContainsColor(h.Image(), leftNotchGap, tok.Focus.Ring) || inputContainsColor(h.Image(), rightNotchGap, tok.Focus.Ring) {
			t.Fatalf("RTL top border not cut open around label %v", rtlInk)
		}
		leftShoulder := ui.Rect{X: frameLeft + 16, Y: frameTop, W: 24, H: 2}
		if !inputContainsColor(h.Image(), leftShoulder, tok.Focus.Ring) {
			t.Fatalf("missing intact left top border in RTL notch: %v", leftShoulder)
		}
	})

	t.Run("sizes-dpi-physical-notch-and-independent-cjk-non-overlap", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			size   button.Size
			height float32
		}{
			{"mini", theme.ControlMini, 28},
			{"compact", theme.ControlCompact, 28},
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
					floatinput.Input(emptyA, floatinput.Options{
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
					floatinput.Input(emptyB, floatinput.Options{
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
					floatinput.Input(valOnly, floatinput.Options{
						Size: tc.size,
					})
				})
			}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

			valInk, ok := floatDiffBounds(hValOnly.Image(), hEmptyNoLabel.Image(), fullBand)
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
						floatinput.Input(value, floatinput.Options{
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
			floatinput.Input(value, floatinput.Options{
				Label: prop.Str("Email address"),
				Style: floatinput.Inside,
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
	restInk, ok := floatInkBounds(h.Image(), inner, tok.FieldSurface())
	if !ok {
		t.Fatal("resting empty label painted no pixels")
	}
	if !areaHasTint(h.Image(), restInk, tok.Text.Muted, tok.FieldSurface()) {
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
	midInk, ok := floatInkBounds(h.Image(), ui.Rect{X: field.Bounds.X + 14, Y: field.Bounds.Y + 2, W: field.Bounds.W - 28, H: field.Bounds.H - 4}, tok.FieldSurface())
	if !ok {
		t.Fatal("label missing mid-flight")
	}
	if !(midInk.Y < restInk.Y) {
		t.Fatalf("label did not start rising mid-flight: rest=%v mid=%v", restInk, midInk)
	}

	h.Advance(260 * time.Millisecond)
	floatedInk, ok := floatInkBounds(h.Image(), upperLabelScan, tok.FieldSurface())
	if !ok {
		t.Fatal("label missing after float settle")
	}
	if !(floatedInk.Y < midInk.Y) {
		t.Fatalf("label did not finish rising: mid=%v floated=%v", midInk, floatedInk)
	}
	if !(floatedInk.W < restInk.W) {
		t.Fatalf("floated label did not scale down: rest=%v floated=%v", restInk, floatedInk)
	}
	if !areaHasTint(h.Image(), floatedInk, tok.Action.InlineText, tok.FieldSurface()) {
		t.Fatal("focused floated label did not adopt brand text token")
	}

	if err := h.Click("Blur target"); err != nil {
		t.Fatal(err)
	}
	h.SettleMotion(2 * time.Second)
	returnedInk, ok := floatInkBounds(h.Image(), inner, tok.FieldSurface())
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
	populatedLabelInk, ok := floatInkBounds(h.Image(), ui.Rect{X: field.Bounds.X + 4, Y: field.Bounds.Y + 2, W: field.Bounds.W - 8, H: 18}, tok.FieldSurface())
	if !ok || absf(populatedLabelInk.Y-floatedInk.Y) > 1 {
		t.Fatalf("populated blur dropped label: floated=%v populated=%v", floatedInk, populatedLabelInk)
	}
	if !areaHasTint(h.Image(), populatedLabelInk, tok.Text.Secondary, tok.FieldSurface()) {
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
	clearedInk, ok := floatInkBounds(h.Image(), inner, tok.FieldSurface())
	if !ok || absf(clearedInk.Y-restInk.Y) > 1 {
		t.Fatalf("clearing value did not return label to center: rest=%v cleared=%v", restInk, clearedInk)
	}
}

func TestFloatInputPlaceholderAppearsOnlyWhenFloated(t *testing.T) {
	for _, tc := range []struct {
		name  string
		style floatinput.Style
	}{
		{"notch", floatinput.Notch},
		{"inside", floatinput.Inside},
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
					floatinput.Input(value, floatinput.Options{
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
					floatinput.Input(noPHValue, floatinput.Options{
						Label: prop.Str("Workspace"),
						Style: tc.style,
					})
					ui.Button("Outside")
				})
			}, testkit.WithSize(360, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

			if floatDiffPixels(h.Image(), hNoPH.Image(), field.Bounds) != 0 {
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
			if tc.style == floatinput.Inside {
				placeholderBand.Y = field.Bounds.Y + 24
				placeholderBand.H = 22
			}
			bg := tok.Surface.Canvas
			if tc.style == floatinput.Inside {
				bg = tok.FieldSurface()
			}
			if floatDiffPixels(h.Image(), hNoPH.Image(), placeholderBand) == 0 {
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
			if floatDiffPixels(h.Image(), hNoPH.Image(), field.Bounds) != 0 {
				t.Fatal("placeholder remained visible after empty blur")
			}
		})
	}
}

func TestFloatInputLiveIMEPreeditAndCJKNonOverlap(t *testing.T) {
	for _, tc := range []struct {
		name  string
		style floatinput.Style
	}{
		{"notch", floatinput.Notch},
		{"inside", floatinput.Inside},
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
					floatinput.Input(value, floatinput.Options{
						Label:       prop.Str("项目名称"),
						Placeholder: prop.Str("输入中文或英文名称"),
						Style:       tc.style,
					})
					ui.Button("完成")
				})
			}, testkit.WithSize(360, 180), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

			tok := h.Tokens().Peek()
			bg := tok.Surface.Canvas
			if tc.style == floatinput.Inside {
				bg = tok.FieldSurface()
			}
			field, ok := h.AccessByRole(ui.RoleTextField, "项目名称")
			if !ok {
				t.Fatal("missing CJK field")
			}
			inner := ui.Rect{X: field.Bounds.X + 4, Y: field.Bounds.Y + 2, W: field.Bounds.W - 8, H: field.Bounds.H - 4}
			restInk, ok := floatInkBounds(h.Image(), inner, bg)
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
			if tc.style == floatinput.Notch {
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
			canceledInk, ok := floatInkBounds(h.Image(), inner, bg)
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
