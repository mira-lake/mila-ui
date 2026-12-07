package input_test

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func paintedBounds(img *image.RGBA, area ui.Rect, bg ui.Color) (ui.Rect, bool) {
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

func areaHasTint(img *image.RGBA, area ui.Rect, target, bg ui.Color) bool {
	_, ok := paintedTintBounds(img, area, target, bg)
	return ok
}

func paintedTintBounds(img *image.RGBA, area ui.Rect, target, bg ui.Color) (ui.Rect, bool) {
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

func scaleRect(r ui.Rect, s float32) ui.Rect {
	return ui.Rect{X: r.X * s, Y: r.Y * s, W: r.W * s, H: r.H * s}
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
	value := ""
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(false))
		tok := theme.TokensFor(c.Theme())
		ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(24).Gap(12).Children(func() {
			c.Key("above")
			ui.Button(c, "Above")
			c.Key("row")
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				c.Key("email")
				ui.Box(c).Grow(1).MinWidth(0).Children(func() {
					input.FloatInput(c, &value, input.FloatOptions{
						Label:       "Email",
						Placeholder: "",
					})
				})
				c.Key("peer-input")
				ui.Box(c).Width(100).Children(func() {
					input.Input(c, new(string), input.Options{Label: "Peer"})
				})
				c.Key("action")
				button.Button(c, "Send", button.Options{})
			})
			c.Key("below")
			ui.Button(c, "Below")
		})
	}, 460, 220)

	tok := theme.TokensFor(theme.Theme(false))
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("resting empty FloatNotch scheduled idle frames")
	}

	field, ok := tt.AccessByRole(ui.RoleTextField, "Email")
	if !ok {
		t.Fatal("missing Email field")
	}
	peer, ok := tt.AccessByRole(ui.RoleTextField, "Peer")
	if !ok {
		t.Fatal("missing Peer standard Input")
	}
	aboveBefore, _ := tt.AccessByRole(ui.RoleButton, "Above")
	belowBefore, _ := tt.AccessByRole(ui.RoleButton, "Below")
	actionBefore, _ := tt.AccessByRole(ui.RoleButton, "Send")

	// Default FloatNotch matches standard Input and Button height (36 DIP -> 34 DIP inner editor).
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
	if !inputContainsColor(tt.Image(), notchMidBorder, tok.Border.Control) {
		t.Fatalf("expected closed top border at rest in %v", notchMidBorder)
	}
	restInner := ui.Rect{X: field.Bounds.X + 4, Y: field.Bounds.Y + 2, W: field.Bounds.W - 8, H: field.Bounds.H - 4}
	restInk, ok := paintedBounds(tt.Image(), restInner, tok.Surface.Canvas)
	if !ok {
		t.Fatal("resting FloatNotch label painted no pixels")
	}

	if err := tt.Click("Email"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(320 * time.Millisecond)

	aboveAfter, _ := tt.AccessByRole(ui.RoleButton, "Above")
	belowAfter, _ := tt.AccessByRole(ui.RoleButton, "Below")
	actionAfter, _ := tt.AccessByRole(ui.RoleButton, "Send")
	if aboveAfter.Bounds != aboveBefore.Bounds || belowAfter.Bounds != belowBefore.Bounds || actionAfter.Bounds != actionBefore.Bounds {
		t.Fatalf("FloatNotch shifted sibling bounds: above %v->%v below %v->%v action %v->%v",
			aboveBefore.Bounds, aboveAfter.Bounds, belowBefore.Bounds, belowAfter.Bounds, actionBefore.Bounds, actionAfter.Bounds)
	}

	notchLabelScan := ui.Rect{X: frameLeft + 10, Y: frameTop - 10, W: 70, H: 18}
	floatedInk, ok := paintedTintBounds(tt.Image(), notchLabelScan, tok.Action.InlineText, tok.Surface.Canvas)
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
	if inputContainsColor(tt.Image(), leftNotchGap, tok.Border.Control) || inputContainsColor(tt.Image(), rightNotchGap, tok.Border.Control) {
		t.Fatalf("top border was not cut open around raised label %v", floatedInk)
	}

	rightShoulder := ui.Rect{X: frameLeft + frameW - 32, Y: frameTop, W: 16, H: 2}
	if !inputContainsColor(tt.Image(), rightShoulder, tok.Border.Control) {
		t.Fatalf("missing top border shoulder to the right of notch: %v", rightShoulder)
	}
	rightRing := ui.Rect{X: frameLeft + frameW - 32, Y: frameTop - 6, W: 16, H: 6}
	if !inputContainsColor(tt.Image(), rightRing, tok.Focus.Ring) {
		t.Fatalf("missing focus ring to the right of notch: %v", rightRing)
	}
	notchRingCut := ui.Rect{X: floatedInk.X + 2, Y: frameTop - 5, W: max(float32(4), floatedInk.W-4), H: 3}
	if inputContainsColor(tt.Image(), notchRingCut, tok.Focus.Ring) {
		t.Fatalf("focus ring painted across the notched label window %v", notchRingCut)
	}

	tt.Type("team@example.com")
	if err := tt.Click("Below"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(350 * time.Millisecond)
	populatedInk, ok := paintedTintBounds(tt.Image(), notchLabelScan, tok.Text.Secondary, tok.Surface.Canvas)
	if !ok || absf(populatedInk.Y-floatedInk.Y) > 1 {
		t.Fatalf("populated FloatNotch dropped label on blur: floated=%v populated=%v", floatedInk, populatedInk)
	}
	beforeIdle := builds
	tt.Advance(2 * time.Second)
	if builds != beforeIdle || tt.FramePending() {
		t.Fatalf("settled populated FloatNotch rebuilt %d times (pending=%v)", builds-beforeIdle, tt.FramePending())
	}

	value = ""
	tt.Frame()
	tt.Advance(350 * time.Millisecond)
	if !inputContainsColor(tt.Image(), notchMidBorder, tok.Border.Control) {
		t.Fatalf("top border did not close after clearing value: %v", notchMidBorder)
	}
	returnedInk, ok := paintedBounds(tt.Image(), restInner, tok.Surface.Canvas)
	if !ok || absf(returnedInk.Y-restInk.Y) > 1 {
		t.Fatalf("clearing FloatNotch did not return label to center: rest=%v got=%v", restInk, returnedInk)
	}
}

func TestFloatInputNotchInheritedFontAndTruncatedLabelCutout(t *testing.T) {
	tok := theme.TokensFor(theme.Theme(false))

	t.Run("ancestor-monospace-narrow-glyphs", func(t *testing.T) {
		value := ""
		label := "iiiiiiiiiiiii"
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Background(tok.Surface.Canvas).Font("monospace").Padding(24).Children(func() {
				input.FloatInput(c, &value, input.FloatOptions{
					Label:        label,
					ReduceMotion: true,
				})
			})
		}, 360, 120)

		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		field, _ := tt.AccessByRole(ui.RoleTextField, label)
		frameLeft := field.Bounds.X - 1
		frameTop := field.Bounds.Y - 1
		frameW := field.Bounds.W + 2

		labelInk, ok := paintedTintBounds(tt.Image(), ui.Rect{X: frameLeft + 8, Y: frameTop - 10, W: frameW - 16, H: 18}, tok.Action.InlineText, tok.Surface.Canvas)
		if !ok {
			t.Fatal("missing monospace raised label ink")
		}
		// Border line must be cut open across the full painted span of the monospace label
		// (including right after the last glyph) while preserving left and right shoulders.
		leftNotchGap := ui.Rect{X: labelInk.X - 3, Y: frameTop, W: 2, H: 2}
		rightNotchGap := ui.Rect{X: labelInk.X + labelInk.W + 1, Y: frameTop, W: 2, H: 2}
		if inputContainsColor(tt.Image(), leftNotchGap, tok.Border.Control) || inputContainsColor(tt.Image(), rightNotchGap, tok.Border.Control) {
			t.Fatalf("monospace notch cutout did not clear label span %v (left=%v right=%v)", labelInk, leftNotchGap, rightNotchGap)
		}
		leftShoulder := ui.Rect{X: frameLeft + 4, Y: frameTop, W: 4, H: 2}
		rightShoulder := ui.Rect{X: frameLeft + frameW - 24, Y: frameTop, W: 16, H: 2}
		if !inputContainsColor(tt.Image(), leftShoulder, tok.Border.Control) || !inputContainsColor(tt.Image(), rightShoulder, tok.Border.Control) {
			t.Fatalf("missing border shoulders outside monospace notch: left=%v right=%v", leftShoulder, rightShoulder)
		}
	})

	t.Run("truncated-monospace-label-preserves-shoulders", func(t *testing.T) {
		value := ""
		label := "VeryLongMonospaceWorkspaceEnvironmentIdentifierLabel"
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Width(200).Background(tok.Surface.Canvas).Font("monospace").Padding(16).Children(func() {
				input.FloatInput(c, &value, input.FloatOptions{
					Label:        label,
					ReduceMotion: true,
				})
			})
		}, 240, 120)

		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		field, _ := tt.AccessByRole(ui.RoleTextField, label)
		frameLeft := field.Bounds.X - 1
		frameTop := field.Bounds.Y - 1
		frameW := field.Bounds.W + 2

		labelInk, ok := paintedTintBounds(tt.Image(), ui.Rect{X: frameLeft + 6, Y: frameTop - 10, W: frameW - 12, H: 18}, tok.Action.InlineText, tok.Surface.Canvas)
		if !ok {
			t.Fatal("missing truncated monospace raised label ink")
		}
		rightNotchGap := ui.Rect{X: labelInk.X + labelInk.W + 1, Y: frameTop, W: 2, H: 2}
		if inputContainsColor(tt.Image(), rightNotchGap, tok.Border.Control) {
			t.Fatalf("top border cut into truncated monospace label %v", labelInk)
		}
		leftShoulder := ui.Rect{X: frameLeft + 4, Y: frameTop, W: 4, H: 2}
		rightShoulder := ui.Rect{X: frameLeft + frameW - 12, Y: frameTop, W: 6, H: 2}
		if !inputContainsColor(tt.Image(), leftShoulder, tok.Border.Control) || !inputContainsColor(tt.Image(), rightShoulder, tok.Border.Control) {
			t.Fatalf("truncated notch ate corner shoulders: left=%v right=%v label=%v", leftShoulder, rightShoulder, labelInk)
		}
	})
}

func TestFloatInputNotchIconSlideRTLAndCompactSizes(t *testing.T) {
	tok := theme.TokensFor(theme.Theme(false))

	t.Run("leading-icon-glides-into-start-notch", func(t *testing.T) {
		value := ""
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(24).Children(func() {
				input.FloatInput(c, &value, input.FloatOptions{
					Label:        "Email",
					Icon:         icons.Mail(),
					ReduceMotion: true,
				})
			})
		}, 340, 120)

		field, _ := tt.AccessByRole(ui.RoleTextField, "Email")
		frameLeft := field.Bounds.X - 37 // border(1) + pad(12) + icon(16) + gap(8)
		frameTop := field.Bounds.Y - 1
		restInk, ok := paintedTintBounds(tt.Image(), ui.Rect{X: field.Bounds.X, Y: field.Bounds.Y + 2, W: field.Bounds.W - 4, H: field.Bounds.H - 4}, tok.Text.Muted, tok.Surface.Canvas)
		if !ok {
			t.Fatal("missing resting label with leading icon")
		}
		if err := tt.Click("Email"); err != nil {
			t.Fatal(err)
		}
		raisedInk, ok := paintedTintBounds(tt.Image(), ui.Rect{X: frameLeft + 8, Y: frameTop - 10, W: 80, H: 18}, tok.Action.InlineText, tok.Surface.Canvas)
		if !ok {
			t.Fatal("missing raised notch label with leading icon")
		}
		if !(raisedInk.X < restInk.X-12) {
			t.Fatalf("leading-icon label did not glide back toward start notch: rest=%v raised=%v", restInk, raisedInk)
		}
	})

	t.Run("rtl-opens-right-side-notch", func(t *testing.T) {
		value := "hello"
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Background(tok.Surface.Canvas).Direction(ui.RightToLeft).Padding(24).Children(func() {
				input.FloatInput(c, &value, input.FloatOptions{
					Label:        "Email",
					Icon:         icons.Mail(),
					ReduceMotion: true,
				})
			})
		}, 340, 120)

		if err := tt.Click("Email"); err != nil {
			t.Fatal(err)
		}
		field, _ := tt.AccessByRole(ui.RoleTextField, "Email")
		frameTop := field.Bounds.Y - 1
		frameLeft := float32(24)
		frameW := float32(340 - 48)
		// Isolate the raised label itself using brand ink (excludes borders and icons).
		rtlInk, ok := paintedTintBounds(tt.Image(), ui.Rect{X: frameLeft + 4, Y: frameTop - 10, W: frameW - 8, H: 18}, tok.Action.InlineText, tok.Surface.Canvas)
		if !ok {
			t.Fatal("missing RTL raised notch label ink")
		}
		if !(rtlInk.X > frameLeft+frameW/2) {
			t.Fatalf("RTL notch label not anchored on right edge: ink=%v", rtlInk)
		}
		// Right-side notch opens immediately around the label; left shoulder remains intact.
		leftNotchGap := ui.Rect{X: rtlInk.X - 3, Y: frameTop, W: 2, H: 2}
		rightNotchGap := ui.Rect{X: rtlInk.X + rtlInk.W + 1, Y: frameTop, W: 2, H: 2}
		if inputContainsColor(tt.Image(), leftNotchGap, tok.Border.Control) || inputContainsColor(tt.Image(), rightNotchGap, tok.Border.Control) {
			t.Fatalf("RTL top border not cut open around label %v", rtlInk)
		}
		leftShoulder := ui.Rect{X: frameLeft + 16, Y: frameTop, W: 24, H: 2}
		if !inputContainsColor(tt.Image(), leftShoulder, tok.Border.Control) {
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
			// Independent foreground extraction at 1x: extract label ink from label-only
			// and value ink from value-only without biasing the scan start Y.
			emptyA, emptyB := "", ""
			valOnly := "核心配置"
			ttLabelOnly := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(20).Children(func() {
					input.FloatInput(c, &emptyA, input.FloatOptions{
						Label:        "项目名称",
						Size:         tc.size,
						ReduceMotion: true,
					})
				})
			}, 320, 120)
			if err := ttLabelOnly.Click("项目名称"); err != nil {
				t.Fatal(err)
			}
			field, _ := ttLabelOnly.AccessByRole(ui.RoleTextField, "项目名称")
			frameLeft := field.Bounds.X - 1
			frameTop := field.Bounds.Y - 1
			frameW := field.Bounds.W + 2
			fullBand := ui.Rect{X: frameLeft + 4, Y: frameTop - 12, W: frameW - 8, H: tc.height + 16}

			labelInk, ok := paintedTintBounds(ttLabelOnly.Image(), fullBand, tok.Action.InlineText, tok.Surface.Canvas)
			if !ok {
				t.Fatalf("size=%s missing CJK label ink", tc.name)
			}

			ttEmptyNoLabel := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(20).Children(func() {
					input.FloatInput(c, &emptyB, input.FloatOptions{
						Label:        "",
						Size:         tc.size,
						ReduceMotion: true,
					})
				})
			}, 320, 120)
			ttValOnly := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(20).Children(func() {
					input.FloatInput(c, &valOnly, input.FloatOptions{
						Label:        "",
						Size:         tc.size,
						ReduceMotion: true,
					})
				})
			}, 320, 120)
			valInk, ok := diffBounds(ttValOnly.Image(), ttEmptyNoLabel.Image(), fullBand)
			if !ok {
				t.Fatalf("size=%s missing CJK value ink", tc.name)
			}
			if valInk.Y <= labelInk.Y+labelInk.H {
				t.Fatalf("size=%s CJK value overlapped notch label: label=%v value=%v", tc.name, labelInk, valInk)
			}

			// Verify logical height and physical pixel notch + left/right shoulders at 1x, 1.5x, 2x.
			for _, scale := range []float32{1, 1.5, 2} {
				value := "核心配置"
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(20).Children(func() {
						input.FloatInput(c, &value, input.FloatOptions{
							Label:        "项目名称",
							Size:         tc.size,
							ReduceMotion: true,
						})
					})
				}, 320, 120)
				tt.SetScale(scale)
				info, ok := tt.AccessByRole(ui.RoleTextField, "项目名称")
				if !ok {
					t.Fatalf("scale=%v size=%s missing editor", scale, tc.name)
				}
				if absf(info.Bounds.H-(tc.height-2)) > 1 {
					t.Fatalf("scale=%v size=%s FloatNotch editor height=%v, want %v", scale, tc.name, info.Bounds.H, tc.height-2)
				}
				fLeft := info.Bounds.X - 1
				fTop := info.Bounds.Y - 1
				fW := info.Bounds.W + 2
				physLabel, ok := paintedTintBounds(tt.Image(), scaleRect(ui.Rect{X: fLeft + 6, Y: fTop - 12, W: fW - 12, H: 20}, scale), tok.Text.Secondary, tok.Surface.Canvas)
				if !ok {
					t.Fatalf("scale=%v size=%s missing physical notch label pixels", scale, tc.name)
				}
				physLeftShoulder := scaleRect(ui.Rect{X: fLeft + 4, Y: fTop, W: 4, H: 2}, scale)
				physRightShoulder := scaleRect(ui.Rect{X: fLeft + fW - 24, Y: fTop, W: 16, H: 2}, scale)
				if !inputContainsColor(tt.Image(), physLeftShoulder, tok.Border.Control) || !inputContainsColor(tt.Image(), physRightShoulder, tok.Border.Control) {
					t.Fatalf("scale=%v size=%s missing physical border shoulders: left=%v right=%v", scale, tc.name, physLeftShoulder, physRightShoulder)
				}
				physRightGap := ui.Rect{X: physLabel.X + physLabel.W + scale, Y: fTop * scale, W: max(float32(2), 2*scale), H: max(float32(2), 2*scale)}
				if inputContainsColor(tt.Image(), physRightGap, tok.Border.Control) {
					t.Fatalf("scale=%v size=%s physical border crossed notch gap %v", scale, tc.name, physRightGap)
				}
			}
		}
	})
}

func TestFloatInputInsideFocusValueBlurLifecycleAndIdleZeroFrames(t *testing.T) {
	value := ""
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Gap(12).Children(func() {
			c.Key("email")
			input.FloatInput(c, &value, input.FloatOptions{
				Label:       "Email address",
				Placeholder: "",
				Style:       input.FloatInside,
			})
			c.Key("outside")
			ui.Button(c, "Blur target")
		})
	}, 360, 180)

	tok := theme.TokensFor(theme.Theme(false))
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("resting empty FloatInside scheduled idle frames")
	}
	field, ok := tt.AccessByRole(ui.RoleTextField, "Email address")
	if !ok {
		t.Fatal("missing native text field for FloatInside")
	}
	inner := ui.Rect{X: field.Bounds.X + 4, Y: field.Bounds.Y + 2, W: field.Bounds.W - 8, H: field.Bounds.H - 4}
	restInk, ok := paintedBounds(tt.Image(), inner, tok.Surface.Inset)
	if !ok {
		t.Fatal("resting empty label painted no pixels")
	}
	if !areaHasTint(tt.Image(), restInk, tok.Text.Muted, tok.Surface.Inset) {
		t.Fatal("resting empty label did not use muted text token")
	}

	if err := tt.Click("Email address"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Email address") {
		t.Fatal("clicking FloatInside did not focus native editor")
	}
	upperLabelScan := ui.Rect{X: field.Bounds.X + 10, Y: field.Bounds.Y + 2, W: field.Bounds.W - 20, H: 24}
	tt.Advance(80 * time.Millisecond)
	midInk, ok := paintedBounds(tt.Image(), ui.Rect{X: field.Bounds.X + 14, Y: field.Bounds.Y + 2, W: field.Bounds.W - 28, H: field.Bounds.H - 4}, tok.Surface.Inset)
	if !ok {
		t.Fatal("label missing mid-flight")
	}
	if !(midInk.Y < restInk.Y) {
		t.Fatalf("label did not start rising mid-flight: rest=%v mid=%v", restInk, midInk)
	}

	tt.Advance(260 * time.Millisecond)
	floatedInk, ok := paintedBounds(tt.Image(), upperLabelScan, tok.Surface.Inset)
	if !ok {
		t.Fatal("label missing after float settle")
	}
	if !(floatedInk.Y < midInk.Y) {
		t.Fatalf("label did not finish rising: mid=%v floated=%v", midInk, floatedInk)
	}
	if !(floatedInk.W < restInk.W) {
		t.Fatalf("floated label did not scale down: rest=%v floated=%v", restInk, floatedInk)
	}
	if !areaHasTint(tt.Image(), floatedInk, tok.Action.InlineText, tok.Surface.Inset) {
		t.Fatal("focused floated label did not adopt brand text token")
	}

	if err := tt.Click("Blur target"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(350 * time.Millisecond)
	returnedInk, ok := paintedBounds(tt.Image(), inner, tok.Surface.Inset)
	if !ok || absf(returnedInk.Y-restInk.Y) > 1 || absf(returnedInk.W-restInk.W) > 2 {
		t.Fatalf("empty blur did not return label to rest: rest=%v returned=%v", restInk, returnedInk)
	}
	beforeIdle := builds
	tt.Advance(2 * time.Second)
	if builds != beforeIdle || tt.FramePending() {
		t.Fatalf("settled resting FloatInside rebuilt %d times (pending=%v)", builds-beforeIdle, tt.FramePending())
	}

	if err := tt.Click("Email address"); err != nil {
		t.Fatal(err)
	}
	tt.Type("team@example.com")
	if value != "team@example.com" {
		t.Fatalf("value = %q, want team@example.com", value)
	}
	if err := tt.Click("Blur target"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(350 * time.Millisecond)
	populatedLabelInk, ok := paintedBounds(tt.Image(), ui.Rect{X: field.Bounds.X + 4, Y: field.Bounds.Y + 2, W: field.Bounds.W - 8, H: 18}, tok.Surface.Inset)
	if !ok || absf(populatedLabelInk.Y-floatedInk.Y) > 1 {
		t.Fatalf("populated blur dropped label: floated=%v populated=%v", floatedInk, populatedLabelInk)
	}
	if !areaHasTint(tt.Image(), populatedLabelInk, tok.Text.Secondary, tok.Surface.Inset) {
		t.Fatal("populated unfocused label did not settle to secondary text token")
	}
	beforeIdle = builds
	tt.Advance(2 * time.Second)
	if builds != beforeIdle || tt.FramePending() {
		t.Fatalf("settled populated FloatInside rebuilt %d times (pending=%v)", builds-beforeIdle, tt.FramePending())
	}

	value = ""
	tt.Frame()
	tt.Advance(350 * time.Millisecond)
	clearedInk, ok := paintedBounds(tt.Image(), inner, tok.Surface.Inset)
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
			value := ""
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				tok := theme.TokensFor(c.Theme())
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(20).Gap(12).Children(func() {
					c.Key("ph")
					input.FloatInput(c, &value, input.FloatOptions{
						Label:        "Workspace",
						Placeholder:  "acme-studio",
						Style:        tc.style,
						ReduceMotion: true,
					})
					c.Key("blur")
					ui.Button(c, "Outside")
				})
			}, 360, 160)

			tok := theme.TokensFor(theme.Theme(false))
			field, ok := tt.AccessByRole(ui.RoleTextField, "Workspace")
			if !ok {
				t.Fatal("missing Workspace field")
			}
			noPHValue := ""
			ttNoPH := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				tok := theme.TokensFor(c.Theme())
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(20).Gap(12).Children(func() {
					c.Key("ph")
					input.FloatInput(c, &noPHValue, input.FloatOptions{
						Label:        "Workspace",
						Placeholder:  "",
						Style:        tc.style,
						ReduceMotion: true,
					})
					c.Key("blur")
					ui.Button(c, "Outside")
				})
			}, 360, 160)

			if diffPixels(tt.Image(), ttNoPH.Image(), field.Bounds) != 0 {
				t.Fatal("placeholder rendered while label was still resting centered")
			}

			if err := tt.Click("Workspace"); err != nil {
				t.Fatal(err)
			}
			if err := ttNoPH.Click("Workspace"); err != nil {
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
			if diffPixels(tt.Image(), ttNoPH.Image(), placeholderBand) == 0 {
				t.Fatal("placeholder did not appear after floating")
			}
			if !areaHasTint(tt.Image(), placeholderBand, tok.Text.Muted, bg) {
				t.Fatal("placeholder did not use muted text token")
			}

			if err := tt.Click("Outside"); err != nil {
				t.Fatal(err)
			}
			if err := ttNoPH.Click("Outside"); err != nil {
				t.Fatal(err)
			}
			if diffPixels(tt.Image(), ttNoPH.Image(), field.Bounds) != 0 {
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
			value := ""
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				tok := theme.TokensFor(c.Theme())
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(24).Gap(12).Children(func() {
					c.Key("cjk")
					input.FloatInput(c, &value, input.FloatOptions{
						Label:        "项目名称",
						Placeholder:  "输入中文或英文名称",
						Style:        tc.style,
						ReduceMotion: true,
					})
					c.Key("outside")
					ui.Button(c, "完成")
				})
			}, 360, 180)

			tok := theme.TokensFor(theme.Theme(false))
			bg := tok.Surface.Canvas
			if tc.style == input.FloatInside {
				bg = tok.Surface.Inset
			}
			field, ok := tt.AccessByRole(ui.RoleTextField, "项目名称")
			if !ok {
				t.Fatal("missing CJK field")
			}
			inner := ui.Rect{X: field.Bounds.X + 4, Y: field.Bounds.Y + 2, W: field.Bounds.W - 8, H: field.Bounds.H - 4}
			restInk, ok := paintedBounds(tt.Image(), inner, bg)
			if !ok {
				t.Fatal("missing resting CJK label ink")
			}

			if err := tt.Click("项目名称"); err != nil {
				t.Fatal(err)
			}
			tt.Compose("xiangmu", 7)
			if value != "" {
				t.Fatalf("preedit mutated committed value: %q", value)
			}
			upperBand := ui.Rect{X: field.Bounds.X + 4, Y: field.Bounds.Y + 2, W: field.Bounds.W - 8, H: 18}
			if tc.style == input.FloatNotch {
				upperBand = ui.Rect{X: field.Bounds.X + 4, Y: field.Bounds.Y - 11, W: field.Bounds.W - 8, H: 17}
			}
			composeLabelInk, ok := paintedTintBounds(tt.Image(), upperBand, tok.Action.InlineText, bg)
			if !ok || !(composeLabelInk.Y < restInk.Y) {
				t.Fatalf("label did not float during IME preedit: rest=%v compose=%v", restInk, composeLabelInk)
			}
			lowerBand := ui.Rect{
				X: field.Bounds.X + 8,
				Y: composeLabelInk.Y + composeLabelInk.H + 1,
				W: field.Bounds.W - 16,
				H: (field.Bounds.Y + field.Bounds.H) - (composeLabelInk.Y + composeLabelInk.H + 1),
			}
			if !areaHasTint(tt.Image(), lowerBand, tok.Text.Primary, bg) {
				t.Fatalf("IME preedit text not painted below floated label: label=%v lower=%v", composeLabelInk, lowerBand)
			}

			tt.Compose("", 0)
			if err := tt.Click("完成"); err != nil {
				t.Fatal(err)
			}
			canceledInk, ok := paintedBounds(tt.Image(), inner, bg)
			if !ok || absf(canceledInk.Y-restInk.Y) > 1 {
				t.Fatalf("label did not return after canceling empty IME: rest=%v got=%v", restInk, canceledInk)
			}

			if err := tt.Click("项目名称"); err != nil {
				t.Fatal(err)
			}
			tt.Compose("zhongwen", 8)
			tt.Compose("", 0)
			tt.Type("核心配置")
			if err := tt.Click("完成"); err != nil {
				t.Fatal(err)
			}
			if value != "核心配置" {
				t.Fatalf("value = %q, want 核心配置", value)
			}
			committedLabelInk, ok := paintedTintBounds(tt.Image(), upperBand, tok.Text.Secondary, bg)
			if !ok || absf(committedLabelInk.Y-composeLabelInk.Y) > 1 {
				t.Fatalf("committed CJK value did not keep label floated: floated=%v got=%v", composeLabelInk, committedLabelInk)
			}
			cjkValueInk, ok := paintedTintBounds(tt.Image(), lowerBand, tok.Text.Primary, bg)
			if !ok || cjkValueInk.Y <= committedLabelInk.Y+committedLabelInk.H {
				t.Fatalf("CJK value overlapped floated label: label=%v value=%v", committedLabelInk, cjkValueInk)
			}
		})
	}
}

func TestFloatInputNativeEditingUndoHandleAndOwnerSwap(t *testing.T) {
	first, second := "old-draft", "preset-owner"
	bound := &first
	style := input.FloatNotch
	withIcon := true
	invalid := false
	changes, submits := 0, 0
	var handle ui.Handle
	var handleFocused bool

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Gap(12).Children(func() {
			c.Key("token")
			o := input.FloatOptions{
				Label:   "API Token",
				Style:   style,
				Invalid: invalid,
			}
			if withIcon {
				o.Icon = icons.KeyRound()
			}
			input.FloatInput(c, bound, o).
				Bind(&handle).
				OnChange(func() { changes++ }).
				OnSubmit(func() { submits++ })
			handleFocused = handle.Focused(c)
			c.Key("focus-btn")
			ui.Button(c, "Focus via Handle").OnClick(func() { handle.Focus(c) })
		})
	}, 360, 180)

	if err := tt.Click("Focus via Handle"); err != nil {
		t.Fatal(err)
	}
	if !handleFocused || !tt.Focused("API Token") {
		t.Fatal("ui.Handle did not bind to native editor")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("new-draft")
	if first != "new-draft" || changes == 0 {
		t.Fatalf("typing failed: value=%q changes=%d", first, changes)
	}
	tt.Key(0, ui.KeyEnter)
	if submits != 1 {
		t.Fatalf("OnSubmit count = %d, want 1", submits)
	}
	// Changing Style, decorations, or validation state preserves native focus and undo history.
	style = input.FloatInside
	withIcon = false
	invalid = true
	tt.Frame()
	if !tt.Focused("API Token") {
		t.Fatal("style/decoration change lost native focus")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if first == "new-draft" {
		t.Fatal("style/decoration change replaced native undo state")
	}

	// Re-apply an edit to first, then swap to second: Ctrl+Z on second must NOT restore first's draft.
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("first-final")
	if first != "first-final" {
		t.Fatalf("first = %q, want first-final", first)
	}
	bound = &second
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("swapping owner pointer scheduled cross-binding animation frames")
	}
	if err := tt.Click("API Token"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if second != "preset-owner" {
		t.Fatalf("owner swap leaked prior owner's undo history into new owner: second=%q", second)
	}
}

func TestFloatInputSameValueOwnerSwapIsolatesUndoAndIMEPreedit(t *testing.T) {
	ownerA := "shared"
	ownerB := "shared"
	bound := &ownerA
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() {
			c.Key("field")
			input.FloatInput(c, bound, input.FloatOptions{
				Label:        "Name",
				ReduceMotion: true,
			})
		})
	}, 320, 120)

	if err := tt.Click("Name"); err != nil {
		t.Fatal(err)
	}
	// Mutate ownerA then restore text equal to ownerB so *ownerA == *ownerB while ownerA has undo + live IME preedit.
	tt.Type("x")
	tt.Key(0, ui.KeyBackspace)
	if ownerA != "shared" {
		t.Fatalf("ownerA = %q, want shared", ownerA)
	}
	tt.Compose("ni", 2)

	// Swap to ownerB with the exact same string value: fresh editor must discard ownerA's preedit & undo.
	bound = &ownerB
	tt.Frame()
	if err := tt.Click("Name"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	tt.Type("!")
	if ownerB != "shared!" {
		t.Fatalf("same-value owner swap leaked undo or IME preedit: ownerB=%q", ownerB)
	}
	if ownerA != "shared" {
		t.Fatalf("editing ownerB mutated ownerA: ownerA=%q", ownerA)
	}
}

func TestFloatInputNilValueUsesStableFallback(t *testing.T) {
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Gap(12).Children(func() {
			c.Key("opt")
			input.FloatInput(c, nil, input.FloatOptions{Label: "Optional"})
			c.Key("outside")
			ui.Button(c, "Blur")
		})
	}, 300, 140)
	if !tt.HasText("Optional") {
		t.Fatal("nil value FloatInput failed to render")
	}
	if err := tt.Click("Optional"); err != nil {
		t.Fatal(err)
	}
	tt.Type("local")
	field, ok := tt.AccessByRole(ui.RoleTextField, "Optional")
	if !ok || field.Value != "local" {
		t.Fatalf("nil value fallback did not retain typed draft across builds: %+v", field)
	}
	// Blur so native caret blink stops, then verify zero idle frames.
	if err := tt.Click("Blur"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(350 * time.Millisecond)
	before := builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatalf("settled nil-value FloatInput kept rebuilding: delta=%d pending=%v", builds-before, tt.FramePending())
	}
}

func TestFloatInputPasswordRevealFocusOrderAndLeadingIcon(t *testing.T) {
	secret := "local-pass"
	visible := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() {
			c.Key("secret")
			input.FloatInput(c, &secret, input.FloatOptions{
				Label:    "Passphrase",
				Icon:     icons.Lock(),
				Password: true,
				Reveal:   &visible,
			})
		})
	}, 360, 140)
	tt.SetLocale("en")

	before, ok := tt.AccessByRole(ui.RoleTextField, "Passphrase")
	if !ok || !before.Password {
		t.Fatalf("password field not masked initially: %+v", before)
	}
	// Keyboard focus order: editor -> reveal button -> back to editor via Shift+Tab.
	if err := tt.Click("Passphrase"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Passphrase") {
		t.Fatal("clicking Passphrase did not focus editor")
	}
	tt.Type("1")
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Show password") {
		t.Fatal("Tab from Passphrase editor did not focus Show password button")
	}
	if err := tt.Click("Show password"); err != nil {
		t.Fatal(err)
	}
	after, _ := tt.AccessByRole(ui.RoleTextField, "Passphrase")
	if !visible || after.Password || secret != "local-pass1" || before.Bounds.W != after.Bounds.W {
		t.Fatalf("reveal altered value or geometry: visible=%v password=%v value=%q before=%v after=%v", visible, after.Password, secret, before.Bounds, after.Bounds)
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Passphrase") {
		t.Fatal("Shift+Tab from Hide password did not return focus to editor")
	}
	// Native undo history survives visibility toggle.
	tt.Key(ui.Ctrl, ui.KeyZ)
	if secret != "local-pass" {
		t.Fatalf("visibility toggle broke native undo: secret=%q", secret)
	}
	if err := tt.Click("Hide password"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Passphrase"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(ui.Ctrl, ui.KeyC)
	if tt.Clipboard() == secret {
		t.Fatal("masked password leaked through clipboard copy")
	}
}

func TestFloatInputErrorHelpReadOnlyAndDisabled(t *testing.T) {
	tok := theme.TokensFor(theme.Theme(false))
	value := "immutable"
	readOnly := true
	disabled := false
	ancestorDisabled := false
	errMsg := "Must include a domain"
	helpMsg := "Visible to team members"

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(24).Disabled(ancestorDisabled).Children(func() {
			c.Key("account")
			input.FloatInput(c, &value, input.FloatOptions{
				Label:        "Account",
				Error:        errMsg,
				Help:         helpMsg,
				ReadOnly:     readOnly,
				Disabled:     disabled,
				ReduceMotion: true,
			})
		})
	}, 360, 160)

	info, ok := tt.AccessByRole(ui.RoleTextField, "Account")
	if !ok || !info.Invalid || !info.ReadOnly {
		t.Fatalf("expected invalid read-only field: %+v", info)
	}
	if !tt.HasText(errMsg) || !tt.HasText(helpMsg) {
		t.Fatal("missing error or help text below FloatInput")
	}
	if !strings.Contains(info.Description, errMsg) && !strings.Contains(info.Description, helpMsg) {
		t.Fatalf("accessibility Description missing linked error/help text: %q", info.Description)
	}
	if err := tt.Click("Account"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(ui.Ctrl, ui.KeyC)
	tt.Type("overwrite")
	if value != "immutable" || tt.Clipboard() != "immutable" {
		t.Fatalf("read-only broke copy or allowed edit: value=%q clip=%q", value, tt.Clipboard())
	}

	readOnly = false
	disabled = true
	tt.Frame()
	info, _ = tt.AccessByRole(ui.RoleTextField, "Account")
	if !info.Disabled {
		t.Fatal("expected self-disabled field")
	}
	tt.Type("nope")
	if value != "immutable" {
		t.Fatal("disabled field accepted input")
	}

	disabled = false
	ancestorDisabled = true
	tt.Frame()
	info, _ = tt.AccessByRole(ui.RoleTextField, "Account")
	if !info.Disabled {
		t.Fatal("ancestor Disabled(true) did not disable FloatInput")
	}
}

func TestFloatInputPostChildrenDisabledVisualsAndRecovery(t *testing.T) {
	tok := theme.TokensFor(theme.Theme(false))
	value := "immutable"
	postDisabled := false
	errMsg := "Must include a domain"
	builds := 0

	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(24).DimDisabled(false).Children(func() {
			c.Key("account")
			input.FloatInput(c, &value, input.FloatOptions{
				Label:        "Account",
				Error:        errMsg,
				ReduceMotion: true,
			})
		}).Disabled(postDisabled)
	}, 360, 160)

	// Enable post-Children Disabled(true): visuals, input lock, and zero idle frames.
	postDisabled = true
	tt.Frame()
	tt.Advance(20 * time.Millisecond) // deliver DisabledWatch paint-sample invalidation
	info, ok := tt.AccessByRole(ui.RoleTextField, "Account")
	if !ok || !info.Disabled {
		t.Fatalf("post-Children ancestor Disabled(true) did not disable FloatInput: %+v", info)
	}
	frameTop := info.Bounds.Y - 1
	frameLeft := info.Bounds.X - 1
	frameW := info.Bounds.W + 2
	rightBorder := ui.Rect{X: frameLeft + frameW - 32, Y: frameTop, W: 16, H: 2}
	if inputContainsColor(tt.Image(), rightBorder, tok.Status.Danger.Mark) {
		t.Fatalf("post-Children Disabled(true) kept enabled invalid border in %v", rightBorder)
	}
	interiorFill := ui.Rect{X: frameLeft + frameW - 40, Y: frameTop + 10, W: 20, H: 16}
	if !inputContainsColor(tt.Image(), interiorFill, tok.Disabled.Surface) {
		t.Fatalf("post-Children Disabled(true) did not apply disabled surface token in %v", interiorFill)
	}
	labelBand := ui.Rect{X: frameLeft + 8, Y: frameTop - 10, W: 80, H: 18}
	if !areaHasTint(tt.Image(), labelBand, tok.Disabled.Text, tok.Surface.Canvas) {
		t.Fatalf("post-Children Disabled(true) did not apply disabled text token in %v", labelBand)
	}
	beforeIdle := builds
	tt.Advance(time.Second)
	if builds != beforeIdle || tt.FramePending() {
		t.Fatalf("post-Children disabled FloatInput kept scheduling frames: delta=%d pending=%v", builds-beforeIdle, tt.FramePending())
	}

	// Clearing post-Children ancestor Disabled(false) recovers enabled visuals and editing.
	postDisabled = false
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	info, _ = tt.AccessByRole(ui.RoleTextField, "Account")
	if info.Disabled {
		t.Fatal("clearing post-Children Disabled(false) left FloatInput disabled")
	}
	if !inputContainsColor(tt.Image(), rightBorder, tok.Status.Danger.Mark) {
		t.Fatalf("clearing post-Children Disabled(false) did not restore invalid border token in %v", rightBorder)
	}
	if err := tt.Click("Account"); err != nil {
		t.Fatal(err)
	}
	tt.Type("!")
	if value != "immutable!" {
		t.Fatalf("re-enabled FloatInput rejected input: value=%q", value)
	}

	// Post-Children Disabled(true) also disables and recovers the inline Reveal button.
	passVal := "secret"
	reveal := false
	passPostDis := true
	ttPass := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() {
			input.FloatInput(c, &passVal, input.FloatOptions{
				Label:        "Secret",
				Password:     true,
				Reveal:       &reveal,
				ReduceMotion: true,
			})
		}).Disabled(passPostDis)
	}, 360, 120)
	ttPass.SetLocale("en")
	ttPass.Frame()
	ttPass.Advance(20 * time.Millisecond)
	revInfo, ok := ttPass.AccessByRole(ui.RoleButton, "Show password")
	if !ok || !revInfo.Disabled {
		t.Fatalf("post-Children Disabled(true) did not disable Reveal button: %+v", revInfo)
	}
	passPostDis = false
	ttPass.Frame()
	ttPass.Advance(20 * time.Millisecond)
	revInfo, _ = ttPass.AccessByRole(ui.RoleButton, "Show password")
	if revInfo.Disabled {
		t.Fatal("clearing post-Children Disabled(false) did not re-enable Reveal button")
	}
}

func TestFloatInputAppearancesModesHighContrastAndFocusRing(t *testing.T) {
	for _, style := range []input.FloatStyle{input.FloatNotch, input.FloatInside} {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			for _, highContrast := range []bool{false, true} {
				for _, face := range []input.InputAppearance{input.InputOutlined, input.InputFilled, input.InputUnderlined} {
					t.Run(fmt.Sprintf("style=%d/%s/hc=%t/face=%d", style, mode, highContrast, face), func(t *testing.T) {
						a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast})
						tok := a.Tokens()
						value, invalid := "", false
						tt := ui.NewTester(func(c *ui.Context) {
							theme.Adopt(c, a)
							ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(20).Children(func() {
								input.FloatInput(c, &value, input.FloatOptions{
									Label:        "Endpoint",
									Appearance:   face,
									Style:        style,
									Invalid:      invalid,
									ReduceMotion: true,
								})
							})
						}, 320, 120)

						backdrop := tok.Surface.Canvas
						if style == input.FloatInside && face == input.InputOutlined {
							backdrop = tok.Surface.Inset
						}
						if face == input.InputFilled {
							backdrop = tok.Surface.Base
						}
						if ratio := theme.ContrastRatio(tok.Action.InlineText, backdrop); ratio < theme.ContrastNormalText {
							t.Fatalf("focused action label contrast = %.2f < %.1f", ratio, theme.ContrastNormalText)
						}
						if ratio := theme.ContrastRatio(tok.Status.Danger.Text, backdrop); ratio < theme.ContrastNormalText {
							t.Fatalf("error label contrast = %.2f < %.1f", ratio, theme.ContrastNormalText)
						}

						tt.Key(0, ui.KeyTab)
						if !tt.Focused("Endpoint") {
							t.Fatal("Tab did not focus FloatInput")
						}
						info, _ := tt.AccessByRole(ui.RoleTextField, "Endpoint")
						r := info.Bounds
						ringArea := ui.Rect{X: r.X + r.W - 24, Y: r.Y - 9, W: 10, H: 8}
						if face == input.InputUnderlined {
							if inputContainsColor(tt.Image(), ringArea, tok.Focus.Ring) {
								t.Fatalf("underlined FloatInput must not draw outer focus ring above %v", r)
							}
							underlineArea := ui.Rect{X: r.X + r.W - 24, Y: r.Y + r.H - 2, W: 10, H: 8}
							if !inputContainsColor(tt.Image(), underlineArea, tok.Focus.Ring) {
								t.Fatalf("underlined FloatInput missing bottom focus highlight near %v", r)
							}
							invalid = true
							tt.Frame()
							if inputContainsColor(tt.Image(), ringArea, tok.Focus.InvalidRing) {
								t.Fatalf("invalid underlined FloatInput must not draw outer focus ring above %v", r)
							}
							if !inputContainsColor(tt.Image(), underlineArea, tok.Focus.InvalidRing) {
								t.Fatalf("invalid underlined FloatInput missing bottom focus highlight near %v", r)
							}
							return
						}
						if !inputContainsColor(tt.Image(), ringArea, tok.Focus.Ring) {
							t.Fatalf("missing focus ring above %v", r)
						}
						invalid = true
						tt.Frame()
						if !inputContainsColor(tt.Image(), ringArea, tok.Focus.InvalidRing) {
							t.Fatalf("missing invalid focus ring above %v", r)
						}
					})
				}
			}
		}
	}
}

func TestFloatInputReduceMotionSystemPreferenceAndHiddenRoute(t *testing.T) {
	tok := theme.TokensFor(theme.Theme(false))

	t.Run("instance-reduce-motion", func(t *testing.T) {
		value := ""
		reduce := false
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(24).Gap(12).Children(func() {
				input.FloatInput(c, &value, input.FloatOptions{Label: "Title", ReduceMotion: reduce})
				ui.Button(c, "Other")
			})
		}, 320, 140)
		field, _ := tt.AccessByRole(ui.RoleTextField, "Title")
		inner := ui.Rect{X: field.Bounds.X + 14, Y: field.Bounds.Y + 2, W: field.Bounds.W - 28, H: field.Bounds.H - 4}
		restInk, _ := paintedBounds(tt.Image(), inner, tok.Surface.Canvas)

		if err := tt.Click("Title"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(60 * time.Millisecond)
		midInk, _ := paintedBounds(tt.Image(), ui.Rect{X: field.Bounds.X + 10, Y: field.Bounds.Y - 12, W: field.Bounds.W - 20, H: field.Bounds.H + 10}, tok.Surface.Canvas)
		reduce = true
		tt.Frame()
		snappedInk, _ := paintedTintBounds(tt.Image(), ui.Rect{X: field.Bounds.X + 10, Y: field.Bounds.Y - 12, W: field.Bounds.W - 20, H: 18}, tok.Action.InlineText, tok.Surface.Canvas)
		if !(snappedInk.Y < midInk.Y && snappedInk.Y < restInk.Y) {
			t.Fatalf("mid-flight ReduceMotion did not converge immediately: rest=%v mid=%v snap=%v", restInk, midInk, snappedInk)
		}
	})

	t.Run("system-reduce-motion", func(t *testing.T) {
		value := ""
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(24).Children(func() {
				input.FloatInput(c, &value, input.FloatOptions{Label: "Host"})
			})
		}, 320, 120)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		field, _ := tt.AccessByRole(ui.RoleTextField, "Host")
		inner := ui.Rect{X: field.Bounds.X + 10, Y: field.Bounds.Y + 2, W: field.Bounds.W - 20, H: field.Bounds.H - 4}
		restInk, _ := paintedBounds(tt.Image(), inner, tok.Surface.Canvas)
		if err := tt.Click("Host"); err != nil {
			t.Fatal(err)
		}
		immediateInk, ok := paintedTintBounds(tt.Image(), ui.Rect{X: field.Bounds.X + 10, Y: field.Bounds.Y - 12, W: field.Bounds.W - 20, H: 18}, tok.Action.InlineText, tok.Surface.Canvas)
		if !ok || !(immediateInk.Y < restInk.Y-6) {
			t.Fatalf("system ReduceMotion did not snap immediately: rest=%v immediate=%v", restInk, immediateInk)
		}
	})

	t.Run("hidden-route-stops-frames", func(t *testing.T) {
		value := ""
		hidden := false
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Padding(20).Hidden(hidden).Children(func() {
				input.FloatInput(c, &value, input.FloatOptions{Label: "HiddenField"})
			})
		}, 320, 120)
		if err := tt.Click("HiddenField"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(50 * time.Millisecond)
		hidden = true
		tt.Frame()
		before := builds
		tt.Advance(time.Second)
		if builds != before || tt.FramePending() {
			t.Fatalf("hidden FloatInput kept rebuilding: delta=%d pending=%v", builds-before, tt.FramePending())
		}
	})
}

func TestFloatInputLongLabelRTLSizesAndDPIScaling(t *testing.T) {
	tok := theme.TokensFor(theme.Theme(false))

	for _, tc := range []struct {
		name  string
		style input.FloatStyle
	}{
		{"notch", input.FloatNotch},
		{"inside", input.FloatInside},
	} {
		t.Run("long-label-with-endicon-and-reveal-"+tc.name, func(t *testing.T) {
			valueA, valueB := "", ""
			revealA, revealB := false, false
			longLabel := "Very long organization workspace identifier label that must truncate cleanly"
			render := func(val *string, rev *bool, label string) *ui.Tester {
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					ui.Column(c).Width(220).Background(tok.Surface.Canvas).Padding(16).Children(func() {
						input.FloatInput(c, val, input.FloatOptions{
							Label:        label,
							Icon:         icons.Search(),
							EndIcon:      icons.Globe(),
							Style:        tc.style,
							Password:     true,
							Reveal:       rev,
							ReduceMotion: true,
						})
					})
				}, 260, 120)
				tt.SetLocale("en")
				return tt
			}
			ttWithLabel := render(&valueA, &revealA, longLabel)
			ttNoLabel := render(&valueB, &revealB, "")

			field, ok := ttWithLabel.AccessByRole(ui.RoleTextField, longLabel)
			if !ok {
				t.Fatal("missing long label field")
			}
			revealBtn, ok := ttWithLabel.AccessByRole(ui.RoleButton, "Show password")
			if !ok {
				t.Fatal("missing reveal button")
			}
			// Scan the ENTIRE frame width (including EndIcon + Reveal button region) via with-label vs no-label diff.
			fullFrame := ui.Rect{X: 16, Y: field.Bounds.Y, W: 220 - 32, H: field.Bounds.H}
			labelDiff, ok := diffBounds(ttWithLabel.Image(), ttNoLabel.Image(), fullFrame)
			if !ok {
				t.Fatal("long label painted no pixels in full frame diff")
			}
			if labelDiff.X+labelDiff.W > field.Bounds.X+field.Bounds.W+1 {
				t.Fatalf("long label spilled past editor slot into EndIcon/Reveal: labelDiff=%v field=%v reveal=%v", labelDiff, field.Bounds, revealBtn.Bounds)
			}
		})
	}

	t.Run("rtl-inside-mirrors-icon-and-origin", func(t *testing.T) {
		value := ""
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Direction(ui.RightToLeft).Padding(20).Children(func() {
				input.FloatInput(c, &value, input.FloatOptions{
					Label:        "Email",
					Icon:         icons.Mail(),
					Style:        input.FloatInside,
					ReduceMotion: true,
				})
			})
		}, 340, 120)
		field, ok := tt.AccessByRole(ui.RoleTextField, "Email")
		if !ok {
			t.Fatal("missing RTL field")
		}
		inner := ui.Rect{X: field.Bounds.X + 4, Y: field.Bounds.Y + 2, W: field.Bounds.W - 8, H: field.Bounds.H - 4}
		restInk, ok := paintedBounds(tt.Image(), inner, tok.Surface.Inset)
		if !ok {
			t.Fatal("missing RTL resting label ink")
		}
		if err := tt.Click("Email"); err != nil {
			t.Fatal(err)
		}
		floatedInk, ok := paintedTintBounds(tt.Image(), ui.Rect{X: field.Bounds.X + 4, Y: field.Bounds.Y + 2, W: field.Bounds.W - 8, H: 20}, tok.Action.InlineText, tok.Surface.Inset)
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
				value := "hello"
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					ui.Column(c).Width(280).Padding(16).Children(func() {
						input.FloatInput(c, &value, input.FloatOptions{
							Label:        "Field",
							Size:         tc.size,
							Style:        input.FloatInside,
							ReduceMotion: true,
						})
					})
				}, 320, 120)
				tt.SetScale(scale)
				info, ok := tt.AccessByRole(ui.RoleTextField, "Field")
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
			app := theme.NewAppearance(opts)
			tok := app.Tokens()
			if tok.Focus.Halo.A == 0 {
				t.Fatalf("expected non-zero focus halo for %+v", opts)
			}

			valA, valB := "one", "two"
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(24).Gap(28).Children(func() {
					c.Key("first")
					input.FloatInput(c, &valA, input.FloatOptions{
						Label:        "Code",
						ReduceMotion: true,
					})
					c.Key("second")
					input.FloatInput(c, &valB, input.FloatOptions{
						Label:        "Workspace Identifier",
						ReduceMotion: true,
					})
				})
			}, 420, 220)

			unfocused := tt.Image()
			if err := tt.Click("Code"); err != nil {
				t.Fatal(err)
			}
			imgA := tt.Image()

			fieldA, ok := tt.AccessByRole(ui.RoleTextField, "Code")
			if !ok {
				t.Fatal("missing Code field")
			}
			fieldB, ok := tt.AccessByRole(ui.RoleTextField, "Workspace Identifier")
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
				// Border shoulders remain intact while border gap clears the label.
				rightShoulder := ui.Rect{X: frameLeft + frameW - 36, Y: frameTop, W: 20, H: 2}
				if !inputContainsColor(img, rightShoulder, tok.Border.Control) {
					t.Fatalf("%s: missing top border shoulder %v", label, rightShoulder)
				}
				borderGap := ui.Rect{X: labelInk.X + 2, Y: frameTop, W: max(float32(4), labelInk.W-4), H: 2}
				if inputContainsColor(img, borderGap, tok.Border.Control) {
					t.Fatalf("%s: border crossed notch gap %v", label, borderGap)
				}
				// Focus ring and outer focus halo both render outside the notch and leave the notch open.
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
				// Sample the opening outside the label glyphs, whose focused ink
				// may share the ring color.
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

			// Same frame: A paints border + halo + ring; B paints its own wider notched border.
			checkFocusedNotch(imgA, fieldA, "Code")
			checkUnfocusedNotch(imgA, fieldB, "Workspace Identifier")

			// Repeated frame with reused paths paints identical pixels.
			tt.Frame()
			imgA2 := tt.Image()
			full := ui.Rect{W: 420, H: 220}
			if n := diffPixels(imgA, imgA2, full); n != 0 {
				t.Fatalf("steady-state reused path frame differed by %d pixels", n)
			}

			// Move focus to the wider-label field and verify both instances switch cleanly.
			if err := tt.Click("Workspace Identifier"); err != nil {
				t.Fatal(err)
			}
			imgB := tt.Image()
			checkUnfocusedNotch(imgB, fieldA, "Code")
			checkFocusedNotch(imgB, fieldB, "Workspace Identifier")
		})
	}
}
