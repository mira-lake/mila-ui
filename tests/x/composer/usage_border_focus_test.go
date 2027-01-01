package composer_test

import (
	"fmt"
	"image"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

func closeRGB(got color.RGBA, want s.Color, tol uint8) bool {
	return absDiffU8(got.R, want.R) <= tol && absDiffU8(got.G, want.G) <= tol && absDiffU8(got.B, want.B) <= tol
}

func closeRGBA(a, b color.RGBA, tol uint8) bool {
	return absDiffU8(a.R, b.R) <= tol && absDiffU8(a.G, b.G) <= tol && absDiffU8(a.B, b.B) <= tol
}

type perimeterSamples struct {
	topLeftCR, topRightCR, rightCR, botCR, leftCR float64
	topLeftPx, topRightPx, rightPx, botPx, leftPx color.RGBA
}

func samplePerimeter(img *image.RGBA, bg s.Color, card ui.Rect) perimeterSamples {
	topY := int(card.Y)
	botY := int(card.Y + card.H - 1)
	leftX := int(card.X)
	rightX := int(card.X + card.W - 1)
	midX := int(card.X + card.W/2)
	midY := int(card.Y + card.H/2)

	var out perimeterSamples
	out.topLeftCR, out.topLeftPx = sampleMaxEdgeContrast(img, bg, int(card.X+28), topY-1, int(card.X+92), topY+3)
	out.topRightCR, out.topRightPx = sampleMaxEdgeContrast(img, bg, int(card.X+card.W-92), topY-1, int(card.X+card.W-28), topY+3)
	out.rightCR, out.rightPx = sampleMaxEdgeContrast(img, bg, rightX-3, midY-12, rightX+1, midY+12)
	out.botCR, out.botPx = sampleMaxEdgeContrast(img, bg, midX-30, botY-3, midX+30, botY+1)
	out.leftCR, out.leftPx = sampleMaxEdgeContrast(img, bg, leftX-1, midY-12, leftX+3, midY+12)
	return out
}

func assertClosedPerimeter(t *testing.T, label string, ps perimeterSamples, minCR float64) {
	t.Helper()
	for _, side := range []struct {
		name string
		cr   float64
		px   color.RGBA
	}{
		{"top-left", ps.topLeftCR, ps.topLeftPx},
		{"top-right", ps.topRightCR, ps.topRightPx},
		{"right", ps.rightCR, ps.rightPx},
		{"bottom", ps.botCR, ps.botPx},
		{"left", ps.leftCR, ps.leftPx},
	} {
		if side.cr < minCR {
			t.Errorf("%s: %s edge contrast %.2f (%v) below %.2f (broken perimeter)", label, side.name, side.cr, side.px, minCR)
		}
	}
}

func TestUsageBorderFocusedMonochromeAndOLEDStates(t *testing.T) {
	for _, tc := range []struct {
		name         string
		mode         theme.AppearanceMode
		highContrast bool
	}{
		{"Light", theme.AppearanceLight, false},
		{"LightHC", theme.AppearanceLight, true},
		{"Dark", theme.AppearanceDark, false},
		{"DarkHC", theme.AppearanceDark, true},
		{"OLED", theme.AppearanceBlack, false},
		{"OLEDHC", theme.AppearanceBlack, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode, HighContrast: tc.highContrast})
			tok := app.Tokens()
			state := composer.NewState()
			t.Cleanup(state.Close)
			remaining := ui.NewSignal(50.0)
			unknown := ui.NewSignal(false)
			var card ui.Rect

			tt := testkit.NewDeferred(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
					el := composer.Composer(state, composer.Options{
						UsageBorder: composer.UsageBorderOptions{
							Enabled:   true,
							Remaining: remaining.Get,
							Unknown:   unknown.Get,
							Style:     composer.UsageBorderMonochrome,
						},
						OnSubmit: func(composer.SubmitEvent) {},
					})
					ui.Watch(el.Size().Get, func(_, _ ui.Size) { card = el.Bounds() })
				})
			}, 640, 220, testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()
			tt.MoveTo(ui.Point{X: 2, Y: 2})
			tt.Frame()

			rest50 := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
			if tc.mode != theme.AppearanceBlack {
				// Resting monochrome stays neutral, without blue focus tinting.
				if int(rest50.botPx.B) > int(rest50.botPx.R)+10 || int(rest50.topLeftPx.B) > int(rest50.topLeftPx.R)+10 {
					t.Fatalf("resting 50%% leaked blue tint: lit=%v track=%v", rest50.botPx, rest50.topLeftPx)
				}
			}

			click(t, tt, "Message composer")
			tt.Frame()

			minCR := 1.4
			minSegCR := 2.0
			if tc.highContrast {
				minCR = theme.ContrastNonText
				minSegCR = 1.5
			}

			// 50% focused: bottom/left lit in Focus.Ring, top-left/top-right in subdued focus shade, closed perimeter.
			foc50 := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
			assertClosedPerimeter(t, "50%-focused", foc50, minCR)
			if !closeRGB(foc50.botPx, tok.Focus.Ring, 3) {
				t.Fatalf("50%% focused lit edge = %v, want Focus.Ring %v", foc50.botPx, tok.Focus.Ring)
			}
			if foc50.botCR <= foc50.topLeftCR*1.15 {
				t.Fatalf("50%% focused lit (%.2f %v) not distinct from used track (%.2f %v)",
					foc50.botCR, foc50.botPx, foc50.topLeftCR, foc50.topLeftPx)
			}
			if segCR := theme.ContrastRatio(s.RGB(foc50.botPx.R, foc50.botPx.G, foc50.botPx.B), s.RGB(foc50.topLeftPx.R, foc50.topLeftPx.G, foc50.topLeftPx.B)); segCR < minSegCR {
				t.Fatalf("50%% focused lit %v vs used %v contrast = %.2f, want >= %.1f", foc50.botPx, foc50.topLeftPx, segCR, minSegCR)
			}
			if tc.mode == theme.AppearanceBlack {
				if foc50.topLeftCR <= rest50.topLeftCR*1.25 {
					t.Fatalf("OLED 50%% focused used track %.2f (%v) did not brighten above rest %.2f (%v)",
						foc50.topLeftCR, foc50.topLeftPx, rest50.topLeftCR, rest50.topLeftPx)
				}
				if absDiffU8(foc50.topLeftPx.R, foc50.topLeftPx.B) > 2 || absDiffU8(foc50.botPx.R, foc50.botPx.B) > 2 {
					t.Fatalf("OLED 50%% focused border left monochrome: lit=%v track=%v", foc50.botPx, foc50.topLeftPx)
				}
			} else {
				if int(foc50.topLeftPx.B) <= int(foc50.topLeftPx.R)+15 {
					t.Fatalf("50%% focused used track %v did not adopt focus blue", foc50.topLeftPx)
				}
			}
			if tc.highContrast {
				// Both halves keep uniform HC stroke width (>= 3 visible rows).
				topRows := countVisibleEdgeRows(tt.Image(), tok.Surface.Canvas, int(card.X+60), int(card.Y)-1, int(card.Y)+4, 2.0)
				botRows := countVisibleEdgeRows(tt.Image(), tok.Surface.Canvas, int(card.X+card.W/2), int(card.Y+card.H)-5, int(card.Y+card.H), 2.0)
				if topRows < 3 || botRows < 3 {
					t.Errorf("HC 50%% focused stroke rows: used=%d lit=%d, want >= 3 on both halves", topRows, botRows)
				}
			}

			// 12% focused: left edge near top-left stays bright Focus.Ring while bottom is subdued focus track.
			remaining.Set(12)
			tt.Frame()
			foc12 := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
			assertClosedPerimeter(t, "12%-focused", foc12, minCR)
			_, leftTopLit := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, int(card.X)-1, int(card.Y+10), int(card.X)+3, int(card.Y+36))
			if !closeRGB(leftTopLit, tok.Focus.Ring, 3) {
				t.Fatalf("12%% focused remaining arc on upper-left = %v, want Focus.Ring %v", leftTopLit, tok.Focus.Ring)
			}
			if foc12.botCR < max(theme.ContrastNonText, rest50.topLeftCR, foc50.topLeftCR) || foc12.botCR >= foc50.botCR {
				t.Fatalf("12%% track %.2f, rest %.2f, normal %.2f, lit %.2f", foc12.botCR, rest50.topLeftCR, foc50.topLeftCR, foc50.botCR)
			}
			if tc.mode == theme.AppearanceBlack && !closeRGBA(foc12.botPx, foc50.topLeftPx, 3) || tc.mode != theme.AppearanceBlack && int(foc12.botPx.B) <= int(foc12.botPx.R)+15 {
				t.Fatalf("low quota focus hue %v", foc12.botPx)
			}

			// 0% focused: full perimeter uses subdued focus track with zero lit gap.
			remaining.Set(0)
			tt.Frame()
			foc0 := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
			assertClosedPerimeter(t, "0%-focused", foc0, minCR)
			dimTrack := s.RGB(foc12.botPx.R, foc12.botPx.G, foc12.botPx.B)
			for _, side := range []struct {
				name string
				px   color.RGBA
			}{
				{"top-left", foc0.topLeftPx},
				{"right", foc0.rightPx},
				{"bottom", foc0.botPx},
				{"left", foc0.leftPx},
			} {
				if !closeRGB(side.px, dimTrack, 3) {
					t.Errorf("0%% focused %s = %v, want subdued focus track %v", side.name, side.px, dimTrack)
				}
			}

			// 100% focused: full perimeter closes in bright Focus.Ring.
			remaining.Set(100)
			tt.Frame()
			foc100 := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
			assertClosedPerimeter(t, "100%-focused", foc100, minCR)
			for _, side := range []struct {
				name string
				px   color.RGBA
			}{
				{"top-left", foc100.topLeftPx},
				{"right", foc100.rightPx},
				{"bottom", foc100.botPx},
				{"left", foc100.leftPx},
			} {
				if !closeRGB(side.px, tok.Focus.Ring, 3) {
					t.Errorf("100%% focused %s = %v, want Focus.Ring %v", side.name, side.px, tok.Focus.Ring)
				}
			}

			// Unknown focused: full perimeter in Focus.Ring, unsegmented.
			unknown.Set(true)
			tt.Frame()
			focUnk := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
			assertClosedPerimeter(t, "unknown-focused", focUnk, minCR)
			for _, side := range []struct {
				name string
				px   color.RGBA
			}{
				{"top-left", focUnk.topLeftPx},
				{"right", focUnk.rightPx},
				{"bottom", focUnk.botPx},
				{"left", focUnk.leftPx},
			} {
				if !closeRGB(side.px, tok.Focus.Ring, 3) {
					t.Errorf("unknown focused %s = %v, want Focus.Ring %v", side.name, side.px, tok.Focus.Ring)
				}
			}
		})
	}
}

func TestUsageBorderFocusedSemanticAndPlanKeepHueAndQuietZero(t *testing.T) {
	for _, tc := range []struct {
		name         string
		mode         theme.AppearanceMode
		highContrast bool
	}{
		{"Light", theme.AppearanceLight, false},
		{"LightHC", theme.AppearanceLight, true},
		{"Dark", theme.AppearanceDark, false},
		{"DarkHC", theme.AppearanceDark, true},
		{"OLED", theme.AppearanceBlack, false},
		{"OLEDHC", theme.AppearanceBlack, true},
	} {
		t.Run(tc.name+"/Semantic", func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode, HighContrast: tc.highContrast})
			tok := app.Tokens()
			state := composer.NewState()
			t.Cleanup(state.Close)
			remaining := ui.NewSignal(50.0)
			unknown := ui.NewSignal(false)
			var card ui.Rect

			tt := testkit.NewDeferred(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
					el := composer.Composer(state, composer.Options{
						UsageBorder: composer.UsageBorderOptions{
							Enabled:   true,
							Remaining: remaining.Get,
							Unknown:   unknown.Get,
							Style:     composer.UsageBorderSemantic,
						},
						OnSubmit: func(composer.SubmitEvent) {},
					})
					ui.Watch(el.Size().Get, func(_, _ ui.Size) { card = el.Bounds() })
				})
			}, 640, 220, testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			click(t, tt, "Message composer")
			tt.Frame()

			minCR := 1.4
			minSegCR := 2.0
			if tc.highContrast {
				minCR = theme.ContrastNonText
				minSegCR = 1.5
			}

			// 50% semantic focused: green remaining arc + dimmed green used track (not blue).
			foc50 := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
			assertClosedPerimeter(t, "semantic-50-focused", foc50, minCR)
			if !(foc50.botPx.G > foc50.botPx.R && foc50.botPx.G > foc50.botPx.B) {
				t.Fatalf("semantic 50%% focused lit edge %v lost green dominance", foc50.botPx)
			}
			if !(foc50.topLeftPx.G > foc50.topLeftPx.R && foc50.topLeftPx.G >= foc50.topLeftPx.B) {
				t.Fatalf("semantic 50%% focused used track %v did not keep green hue", foc50.topLeftPx)
			}
			if foc50.botCR <= foc50.topLeftCR*1.15 {
				t.Fatalf("semantic 50%% focused lit %.2f (%v) not distinct from used %.2f (%v)",
					foc50.botCR, foc50.botPx, foc50.topLeftCR, foc50.topLeftPx)
			}
			if segCR := theme.ContrastRatio(s.RGB(foc50.botPx.R, foc50.botPx.G, foc50.botPx.B), s.RGB(foc50.topLeftPx.R, foc50.topLeftPx.G, foc50.topLeftPx.B)); segCR < minSegCR {
				t.Fatalf("semantic 50%% focused lit %v vs used %v contrast = %.2f, want >= %.1f", foc50.botPx, foc50.topLeftPx, segCR, minSegCR)
			}

			// 20% semantic focused: amber remaining arc + dimmed amber used track.
			remaining.Set(20)
			tt.Frame()
			foc20 := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
			assertClosedPerimeter(t, "semantic-20-focused", foc20, minCR)
			if !(foc20.leftPx.R > foc20.leftPx.B+20 && foc20.leftPx.G > foc20.leftPx.B+10) {
				t.Fatalf("semantic 20%% focused lit left edge %v lost amber hue", foc20.leftPx)
			}
			if !(foc20.topLeftPx.R > foc20.topLeftPx.B+10 && foc20.topLeftPx.G > foc20.topLeftPx.B+5) {
				t.Fatalf("semantic 20%% focused used track %v did not keep amber hue", foc20.topLeftPx)
			}
			if segCR := theme.ContrastRatio(s.RGB(foc20.leftPx.R, foc20.leftPx.G, foc20.leftPx.B), s.RGB(foc20.topLeftPx.R, foc20.topLeftPx.G, foc20.topLeftPx.B)); segCR < minSegCR {
				t.Fatalf("semantic 20%% focused lit %v vs used %v contrast = %.2f, want >= %.1f", foc20.leftPx, foc20.topLeftPx, segCR, minSegCR)
			}

			// 8% semantic focused: red remaining arc + dimmed red used track.
			remaining.Set(8)
			tt.Frame()
			foc8 := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
			assertClosedPerimeter(t, "semantic-8-focused", foc8, minCR)
			_, redLit := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, int(card.X)-1, int(card.Y+8), int(card.X)+3, int(card.Y+36))
			if !(redLit.R > redLit.G+20 && redLit.R > redLit.B+20) {
				t.Fatalf("semantic 8%% focused lit edge %v lost red hue", redLit)
			}
			if !(foc8.botPx.R > foc8.botPx.G+10 && foc8.botPx.R > foc8.botPx.B+10) {
				t.Fatalf("semantic 8%% focused used bottom track %v did not keep red hue", foc8.botPx)
			}
			if segCR := theme.ContrastRatio(s.RGB(redLit.R, redLit.G, redLit.B), s.RGB(foc8.botPx.R, foc8.botPx.G, foc8.botPx.B)); segCR < minSegCR {
				t.Fatalf("semantic 8%% focused lit %v vs used %v contrast = %.2f, want >= %.1f", redLit, foc8.botPx, segCR, minSegCR)
			}

			// 0% semantic focused: never flashes red; uses the subdued focus track.
			remaining.Set(0)
			tt.Frame()
			foc0 := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
			assertClosedPerimeter(t, "semantic-0-focused", foc0, minCR)
			if int(foc0.botPx.R)-int(foc0.botPx.G) > 15 || int(foc0.botPx.R)-int(foc0.botPx.B) > 15 {
				t.Fatalf("semantic 0%% focused flashed red: %v", foc0.botPx)
			}
			if tc.mode == theme.AppearanceBlack {
				if absDiffU8(foc0.botPx.R, foc0.botPx.B) > 2 {
					t.Fatalf("OLED semantic 0%% focused not monochrome: %v", foc0.botPx)
				}
			} else if int(foc0.botPx.B) <= int(foc0.botPx.R)+15 {
				t.Fatalf("semantic 0%% focused %v did not use subdued focus blue", foc0.botPx)
			}

			// Unknown semantic focused: full perimeter Focus.Ring.
			unknown.Set(true)
			tt.Frame()
			focUnk := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
			if !closeRGB(focUnk.botPx, tok.Focus.Ring, 3) || !closeRGB(focUnk.topLeftPx, tok.Focus.Ring, 3) {
				t.Fatalf("semantic unknown focused = (bot:%v top:%v), want Focus.Ring %v", focUnk.botPx, focUnk.topLeftPx, tok.Focus.Ring)
			}
		})

		t.Run(tc.name+"/Plan", func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode, HighContrast: tc.highContrast})
			tok := app.Tokens()
			state := composer.NewState()
			t.Cleanup(state.Close)
			state.PlanMode = true
			remaining := ui.NewSignal(50.0)
			var card ui.Rect

			tt := testkit.NewDeferred(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
					el := composer.Composer(state, composer.Options{
						PlanTint: tintVal(theme.TintPercent(100)),
						UsageBorder: composer.UsageBorderOptions{
							Enabled:   true,
							Remaining: remaining.Get,
							Style:     composer.UsageBorderMonochrome,
						},
						OnSubmit: func(composer.SubmitEvent) {},
					})
					ui.Watch(el.Size().Get, func(_, _ ui.Size) { card = el.Bounds() })
				})
			}, 640, 220, testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			if tc.highContrast {
				rest := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
				if !closeRGB(rest.botPx, tok.Accent.Green.Text, 2) {
					t.Errorf("resting plan arc = %v, want %v", rest.botPx, tok.Accent.Green.Text)
				}
				if rest.botCR < rest.topLeftCR*1.4 {
					t.Errorf("plan arc %v and track %v too close", rest.botPx, rest.topLeftPx)
				}
				tt.MoveTo(card.Center())
				tt.Frame()
				hover := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
				if hover.topLeftPx != rest.topLeftPx || hover.botCR < rest.botCR {
					t.Errorf("hover lost separation: track %v to %v, arc %v to %v", rest.topLeftPx, hover.topLeftPx, rest.botPx, hover.botPx)
				}
				if tc.mode != theme.AppearanceLight && hover.botPx == rest.botPx {
					t.Error("bright plan arc did not lift on hover")
				}
				tt.MoveTo(ui.Point{})
				tt.Frame()
				if leave := samplePerimeter(tt.Image(), tok.Surface.Canvas, card); leave != rest {
					t.Errorf("pointer leave changed the resting perimeter: %v to %v", rest, leave)
				}
			}

			click(t, tt, "Message composer")
			tt.Frame()

			minCR := 1.4
			minSegCR := 2.0
			if tc.highContrast {
				minCR = theme.ContrastNonText
				minSegCR = 1.5
			}

			// 50% Plan focused: green remaining arc + dimmed green used track (not blue).
			foc50 := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
			assertClosedPerimeter(t, "plan-50-focused", foc50, minCR)
			if !(foc50.botPx.G > foc50.botPx.R && foc50.botPx.G > foc50.botPx.B) {
				t.Fatalf("plan 50%% focused lit edge %v lost green dominance", foc50.botPx)
			}
			if !(foc50.topLeftPx.G > foc50.topLeftPx.R && foc50.topLeftPx.G >= foc50.topLeftPx.B) {
				t.Fatalf("plan 50%% focused used track %v did not keep green hue", foc50.topLeftPx)
			}
			if foc50.botCR <= foc50.topLeftCR*1.15 {
				t.Fatalf("plan 50%% focused lit %.2f (%v) not distinct from used %.2f (%v)",
					foc50.botCR, foc50.botPx, foc50.topLeftCR, foc50.topLeftPx)
			}
			if segCR := theme.ContrastRatio(s.RGB(foc50.botPx.R, foc50.botPx.G, foc50.botPx.B), s.RGB(foc50.topLeftPx.R, foc50.topLeftPx.G, foc50.topLeftPx.B)); segCR < minSegCR {
				t.Fatalf("plan 50%% focused lit %v vs used %v contrast = %.2f, want >= %.1f", foc50.botPx, foc50.topLeftPx, segCR, minSegCR)
			}

			// 0% Plan focused: uses subdued focus track (not Plan green).
			remaining.Set(0)
			tt.Frame()
			foc0 := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
			assertClosedPerimeter(t, "plan-0-focused", foc0, minCR)
			if int(foc0.botPx.G) > int(foc0.botPx.B)+10 {
				t.Fatalf("plan 0%% focused retained green instead of subdued focus track: %v", foc0.botPx)
			}
			if tc.mode == theme.AppearanceBlack {
				if absDiffU8(foc0.botPx.R, foc0.botPx.B) > 2 {
					t.Fatalf("OLED plan 0%% focused not monochrome: %v", foc0.botPx)
				}
			} else if int(foc0.botPx.B) <= int(foc0.botPx.R)+15 {
				t.Fatalf("plan 0%% focused %v did not use subdued focus blue", foc0.botPx)
			}
		})
	}
}

func TestUsageBorderDisabledReadOnlyAndDisabledFeatureParity(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()

			// 1. Disabled composer never shows focus border even if clicked.
			t.Run("Disabled", func(t *testing.T) {
				state := composer.NewState()
				t.Cleanup(state.Close)
				var card ui.Rect
				tt := testkit.NewDeferred(t, func() {
					theme.AdoptAppearance(app)
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
						el := composer.Composer(state, composer.Options{
							UsageBorder: composer.UsageBorderOptions{
								Enabled:   true,
								Remaining: testkit.Fixed(50.0),
								Style:     composer.UsageBorderMonochrome,
							},
						}).Disabled(true)
						ui.Watch(el.Size().Get, func(_, _ ui.Size) { card = el.Bounds() })
					})
				}, 640, 220, testkit.WithReduceMotion(true))
				tt.SetLocale("en")
				tt.Frame()
				tt.Frame()
				tt.MoveTo(ui.Point{X: 2, Y: 2})
				tt.Frame()
				before := tt.Image()
				beforePS := samplePerimeter(before, tok.Surface.Canvas, card)
				tt.ClickAt(card.Center())
				tt.Key(0, ui.KeyTab)
				tt.Frame()
				after := tt.Image()
				afterPS := samplePerimeter(after, tok.Surface.Canvas, card)
				if beforePS != afterPS {
					t.Fatalf("disabled composer perimeter changed on click/tab: before=%+v after=%+v", beforePS, afterPS)
				}
				// Verify every pixel along the outer 3px perimeter band stayed identical.
				x0, y0 := int(card.X), int(card.Y)
				x1, y1 := int(card.X+card.W)-1, int(card.Y+card.H)-1
				for x := x0; x <= x1; x++ {
					for _, y := range []int{y0, y0 + 1, y0 + 2, y1 - 2, y1 - 1, y1} {
						if p0, p1 := before.RGBAAt(x, y), after.RGBAAt(x, y); p0 != p1 {
							t.Fatalf("disabled composer horizontal edge pixel (%d,%d) changed: %v -> %v", x, y, p0, p1)
						}
					}
				}
				for y := y0; y <= y1; y++ {
					for _, x := range []int{x0, x0 + 1, x0 + 2, x1 - 2, x1 - 1, x1} {
						if p0, p1 := before.RGBAAt(x, y), after.RGBAAt(x, y); p0 != p1 {
							t.Fatalf("disabled composer vertical edge pixel (%d,%d) changed: %v -> %v", x, y, p0, p1)
						}
					}
				}
			})

			// 2. ReadOnly composer remains focusable and displays the focused usage border.
			t.Run("ReadOnly", func(t *testing.T) {
				state := composer.NewState()
				t.Cleanup(state.Close)
				state.Text = "Read-only draft"
				var card ui.Rect
				tt := testkit.NewDeferred(t, func() {
					theme.AdoptAppearance(app)
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
						el := composer.Composer(state, composer.Options{
							ReadOnly: prop.True,
							UsageBorder: composer.UsageBorderOptions{
								Enabled:   true,
								Remaining: testkit.Fixed(50.0),
								Style:     composer.UsageBorderMonochrome,
							},
						})
						ui.Watch(el.Size().Get, func(_, _ ui.Size) { card = el.Bounds() })
					})
				}, 640, 220, testkit.WithReduceMotion(true))
				tt.SetLocale("en")
				tt.Frame()
				tt.Frame()
				click(t, tt, "Message composer")
				tt.Frame()
				ps := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
				if !closeRGB(ps.botPx, tok.Focus.Ring, 3) {
					t.Fatalf("read-only focused lit edge = %v, want Focus.Ring %v", ps.botPx, tok.Focus.Ring)
				}
				if mode != theme.AppearanceBlack && int(ps.topLeftPx.B) <= int(ps.topLeftPx.R)+15 {
					t.Fatalf("read-only focused used track %v did not adopt focus hue", ps.topLeftPx)
				}
			})

			// 3. UsageBorder disabled preserves ordinary composer card border pixel-for-pixel.
			t.Run("UsageBorderOff", func(t *testing.T) {
				state := composer.NewState()
				t.Cleanup(state.Close)
				var card ui.Rect
				tt := testkit.NewDeferred(t, func() {
					theme.AdoptAppearance(app)
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
						el := composer.Composer(state, composer.Options{
							UsageBorder: composer.UsageBorderOptions{Enabled: false},
						})
						ui.Watch(el.Size().Get, func(_, _ ui.Size) { card = el.Bounds() })
					})
				}, 640, 220, testkit.WithReduceMotion(true))
				tt.SetLocale("en")
				tt.Frame()
				tt.Frame()
				tt.MoveTo(ui.Point{X: 2, Y: 2})
				tt.Frame()

				wantRest := tok.Border.Control
				if mode == theme.AppearanceBlack {
					wantRest = tok.OLEDFrameBorder(theme.OLEDFrameRest)
				}
				gotRest := tt.Image().RGBAAt(int(card.X+card.W/2), int(card.Y))
				if !closeRGB(gotRest, wantRest, 0) {
					t.Fatalf("UsageBorder off rest top edge = %v, want exact %v", gotRest, wantRest)
				}

				click(t, tt, "Message composer")
				tt.Frame()
				wantFocus := tok.Focus.Ring
				if mode == theme.AppearanceBlack {
					wantFocus = tok.OLEDFrameBorder(theme.OLEDFrameFocus)
				}
				gotFocus := tt.Image().RGBAAt(int(card.X+card.W/2), int(card.Y))
				if !closeRGB(gotFocus, wantFocus, 0) {
					t.Fatalf("UsageBorder off focus top edge = %v, want exact %v", gotFocus, wantFocus)
				}
			})
		})
	}
}

func TestUsageBorderOLEDMonochromeRestHoverFocusLift(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()

	for _, pct := range []float64{1, 50, 100, 0} {
		t.Run(fmt.Sprintf("%gpct", pct), func(t *testing.T) {
			state := composer.NewState()
			t.Cleanup(state.Close)
			remaining := ui.NewSignal(pct)
			var card ui.Rect

			tt := testkit.NewDeferred(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
					el := composer.Composer(state, composer.Options{
						UsageBorder: composer.UsageBorderOptions{
							Enabled:   true,
							Remaining: remaining.Get,
							Style:     composer.UsageBorderMonochrome,
						},
						OnSubmit: func(composer.SubmitEvent) {},
					})
					ui.Watch(el.Size().Get, func(_, _ ui.Size) { card = el.Bounds() })
				})
			}, 640, 220, testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			sampleLit := func(img *image.RGBA) (float64, color.RGBA) {
				if pct == 1 {
					// 1% remaining sits at the trailing clockwise top-left corner arc.
					return sampleMaxEdgeContrast(img, tok.Surface.Canvas, int(card.X)-1, int(card.Y)-1, int(card.X+24), int(card.Y+24))
				}
				ps := samplePerimeter(img, tok.Surface.Canvas, card)
				return ps.botCR, ps.botPx
			}

			// 1. Rest (pointer outside card, unfocused).
			tt.MoveTo(ui.Point{X: 2, Y: 2})
			tt.Frame()
			restImg := tt.Image()
			restPS := samplePerimeter(restImg, tok.Surface.Canvas, card)
			restLitCR, restLitPx := sampleLit(restImg)

			// 2. Hover (pointer inside card, unfocused).
			tt.MoveTo(ui.Point{X: card.X + card.W - 20, Y: card.Y + card.H/2})
			tt.Frame()
			hoverImg := tt.Image()
			hoverPS := samplePerimeter(hoverImg, tok.Surface.Canvas, card)
			hoverLitCR, hoverLitPx := sampleLit(hoverImg)

			// 3. Focus (click editor).
			click(t, tt, "Message composer")
			tt.Frame()
			focusImg := tt.Image()
			focusPS := samplePerimeter(focusImg, tok.Surface.Canvas, card)
			focusLitCR, focusLitPx := sampleLit(focusImg)

			if pct == 0 {
				// 0% renders a uniform full perimeter that lifts dramatically on focus.
				for _, side := range []struct {
					name                string
					restCR, hovCR, foCR float64
					restPx, hovPx       color.RGBA
				}{
					{"top-left", restPS.topLeftCR, hoverPS.topLeftCR, focusPS.topLeftCR, restPS.topLeftPx, hoverPS.topLeftPx},
					{"right", restPS.rightCR, hoverPS.rightCR, focusPS.rightCR, restPS.rightPx, hoverPS.rightPx},
					{"bottom", restPS.botCR, hoverPS.botCR, focusPS.botCR, restPS.botPx, hoverPS.botPx},
					{"left", restPS.leftCR, hoverPS.leftCR, focusPS.leftCR, restPS.leftPx, hoverPS.leftPx},
				} {
					if !closeRGB(side.restPx, tok.Border.Hairline, 3) {
						t.Errorf("0%% rest %s = %v, want Border.Hairline %v", side.name, side.restPx, tok.Border.Hairline)
					}
					if !closeRGB(side.hovPx, tok.Border.Subtle, 3) {
						t.Errorf("0%% hover %s = %v, want Border.Subtle %v", side.name, side.hovPx, tok.Border.Subtle)
					}
					if side.hovCR <= side.restCR {
						t.Errorf("0%% hover %s CR %.2f did not rise above rest %.2f", side.name, side.hovCR, side.restCR)
					}
					if ratio := side.foCR / side.restCR; ratio < 2.0 {
						t.Errorf("0%% focus/rest %s CR ratio = %.2f (%.2f/%.2f), want >= 2.0", side.name, ratio, side.foCR, side.restCR)
					}
					if ratio := side.foCR / side.hovCR; ratio < 1.4 {
						t.Errorf("0%% focus/hover %s CR ratio = %.2f (%.2f/%.2f), want >= 1.4", side.name, ratio, side.foCR, side.hovCR)
					}
				}
				return
			}

			// Remaining arc colors: Text.Muted at rest -> Text.Tertiary on hover -> Focus.Ring on focus.
			if !closeRGB(restLitPx, tok.Text.Muted, 3) {
				t.Errorf("%g%% rest remaining arc = %v, want Text.Muted %v", pct, restLitPx, tok.Text.Muted)
			}
			if !closeRGB(hoverLitPx, tok.Text.Tertiary, 3) {
				t.Errorf("%g%% hover remaining arc = %v, want Text.Tertiary %v", pct, hoverLitPx, tok.Text.Tertiary)
			}
			if !closeRGB(focusLitPx, tok.Focus.Ring, 3) {
				t.Errorf("%g%% focus remaining arc = %v, want Focus.Ring %v", pct, focusLitPx, tok.Focus.Ring)
			}
			if hoverLitCR <= restLitCR {
				t.Errorf("%g%% hover remaining CR %.2f did not rise above rest %.2f", pct, hoverLitCR, restLitCR)
			}
			if ratio := focusLitCR / restLitCR; ratio < 2.0 {
				t.Errorf("%g%% focus/rest remaining CR ratio = %.2f (%.2f/%.2f), want >= 2.0", pct, ratio, focusLitCR, restLitCR)
			}
			if ratio := focusLitCR / hoverLitCR; ratio < 1.4 {
				t.Errorf("%g%% focus/hover remaining CR ratio = %.2f (%.2f/%.2f), want >= 1.4", pct, ratio, focusLitCR, hoverLitCR)
			}

			// Partial quotas keep the used track quiet at rest and subtle on hover before lifting on focus.
			if pct < 100 {
				usedRestPx, usedRestCR := restPS.topRightPx, restPS.topRightCR
				usedHoverPx, usedHoverCR := hoverPS.topRightPx, hoverPS.topRightCR
				usedFocusCR := focusPS.topRightCR
				if !closeRGB(usedRestPx, tok.Border.Hairline, 3) {
					t.Errorf("%g%% rest used track = %v, want Border.Hairline %v", pct, usedRestPx, tok.Border.Hairline)
				}
				if !closeRGB(usedHoverPx, tok.Border.Subtle, 3) {
					t.Errorf("%g%% hover used track = %v, want Border.Subtle %v", pct, usedHoverPx, tok.Border.Subtle)
				}
				if usedHoverCR <= usedRestCR {
					t.Errorf("%g%% hover used track CR %.2f did not rise above rest %.2f", pct, usedHoverCR, usedRestCR)
				}
				if ratio := usedFocusCR / usedRestCR; ratio < 2.0 {
					t.Errorf("%g%% focus/rest used track CR ratio = %.2f (%.2f/%.2f), want >= 2.0", pct, ratio, usedFocusCR, usedRestCR)
				}
				if ratio := usedFocusCR / usedHoverCR; ratio < 1.4 {
					t.Errorf("%g%% focus/hover used track CR ratio = %.2f (%.2f/%.2f), want >= 1.4", pct, ratio, usedFocusCR, usedHoverCR)
				}
			}
		})
	}
}

func TestUsageBorderFocusedDepletionAnimationNoRedOrGreenFlash(t *testing.T) {
	for _, tc := range []struct {
		name     string
		mode     theme.AppearanceMode
		style    composer.UsageBorderStyle
		planMode bool
	}{
		{"Dark/Semantic", theme.AppearanceDark, composer.UsageBorderSemantic, false},
		{"Light/Semantic", theme.AppearanceLight, composer.UsageBorderSemantic, false},
		{"Dark/Plan", theme.AppearanceDark, composer.UsageBorderMonochrome, true},
		{"Light/Plan", theme.AppearanceLight, composer.UsageBorderMonochrome, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode})
			tok := app.Tokens()
			state := composer.NewState()
			t.Cleanup(state.Close)
			state.PlanMode = tc.planMode
			var planTint func() theme.Tint
			if tc.planMode {
				planTint = tintVal(theme.TintPercent(100))
			}
			remaining := ui.NewSignal(100.0)
			var card ui.Rect

			// Animations enabled (no WithReduceMotion).
			tt := testkit.NewDeferred(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
					el := composer.Composer(state, composer.Options{
						PlanTint: planTint,
						UsageBorder: composer.UsageBorderOptions{
							Enabled:   true,
							Remaining: remaining.Get,
							Style:     tc.style,
						},
						OnSubmit: func(composer.SubmitEvent) {},
					})
					ui.Watch(el.Size().Get, func(_, _ ui.Size) { card = el.Bounds() })
				})
			}, 640, 220)
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			click(t, tt, "Message composer")
			tt.Frame()

			assertQuietFocusColor := func(stage string, px color.RGBA) {
				t.Helper()
				if int(px.R)-int(px.G) > 15 && int(px.R)-int(px.B) > 15 {
					t.Errorf("%s: flashed red pixel %v during depletion to 0%%", stage, px)
				}
				if int(px.G) > int(px.B)+10 {
					t.Errorf("%s: flashed green pixel %v during depletion to 0%%", stage, px)
				}
				if int(px.B) <= int(px.R)+15 {
					t.Errorf("%s: expected focus blue hue, got %v", stage, px)
				}
			}

			// Drop from 100% -> 0% with animation running: check first, mid (90ms), and settled frames.
			remaining.Set(0)
			tt.Frame()
			firstPS := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
			assertQuietFocusColor("first-frame-bot", firstPS.botPx)
			assertQuietFocusColor("first-frame-top", firstPS.topLeftPx)

			tt.Advance(90 * time.Millisecond)
			tt.Frame()
			midImg := tt.Image()
			midPS := samplePerimeter(midImg, tok.Surface.Canvas, card)
			assertQuietFocusColor("mid-frame-bot", midPS.botPx)
			assertQuietFocusColor("mid-frame-top", midPS.topLeftPx)
			// Mid-animation still draws a shrinking remaining arc along upper-left while bottom is subdued focus track.
			_, midArcPx := sampleMaxEdgeContrast(midImg, tok.Surface.Canvas, int(card.X)-1, int(card.Y+8), int(card.X)+3, int(card.Y+36))
			if !closeRGB(midArcPx, tok.Focus.Ring, 4) {
				t.Errorf("mid-frame shrinking arc = %v, want Focus.Ring %v", midArcPx, tok.Focus.Ring)
			}

			tt.Advance(250 * time.Millisecond)
			tt.Frame()
			endPS := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
			assertQuietFocusColor("end-frame-bot", endPS.botPx)
			assertQuietFocusColor("end-frame-top", endPS.topLeftPx)
			if !closeRGBA(endPS.botPx, endPS.topLeftPx, 3) {
				t.Errorf("end-frame 0%% not uniform subdued focus track: bot=%v top=%v", endPS.botPx, endPS.topLeftPx)
			}

			// Re-credit mid-depletion: 100% -> 0% (advance 90ms) -> 50% restores semantic/Plan green cleanly.
			remaining.Set(100)
			tt.Frame()
			tt.Advance(250 * time.Millisecond)
			tt.Frame()

			remaining.Set(0)
			tt.Frame()
			tt.Advance(90 * time.Millisecond)
			tt.Frame()
			midDepletePS := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
			assertQuietFocusColor("recredit-mid-deplete", midDepletePS.botPx)

			remaining.Set(50)
			tt.Frame()
			tt.Advance(250 * time.Millisecond)
			tt.Frame()
			recredPS := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
			if !(recredPS.botPx.G > recredPS.botPx.R && recredPS.botPx.G > recredPS.botPx.B) {
				t.Errorf("after mid-depletion re-credit to 50%%, lit bottom %v did not restore green", recredPS.botPx)
			}
			if !(recredPS.topLeftPx.G > recredPS.topLeftPx.R && recredPS.topLeftPx.G >= recredPS.topLeftPx.B) {
				t.Errorf("after mid-depletion re-credit to 50%%, used top-left %v did not restore dimmed green", recredPS.topLeftPx)
			}
		})
	}
}

func TestUsageBorderFocusedAdoptedHighContrastAndTokens(t *testing.T) {
	t.Run("AdoptedHighContrastAppearance", func(t *testing.T) {
		base := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
		base.Theme.Focus = s.Hex("#3875b8")
		hc := *base
		hc.Options.HighContrast = true
		hcTok := hc.Tokens()

		state := composer.NewState()
		t.Cleanup(state.Close)
		var card ui.Rect
		tt := testkit.NewDeferred(t, func() {
			theme.AdoptAppearance(&hc)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(hcTok.Surface.Canvas), s.Padding(16)).Children(func() {
				el := composer.Composer(state, composer.Options{
					UsageBorder: composer.UsageBorderOptions{
						Enabled:   true,
						Remaining: testkit.Fixed(50.0),
						Style:     composer.UsageBorderMonochrome,
					},
					OnSubmit: func(composer.SubmitEvent) {},
				})
				ui.Watch(el.Size().Get, func(_, _ ui.Size) { card = el.Bounds() })
			})
		}, 640, 220, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		click(t, tt, "Message composer")
		tt.Frame()

		ps := samplePerimeter(tt.Image(), hcTok.Surface.Canvas, card)
		assertClosedPerimeter(t, "adopted-oled-hc", ps, theme.ContrastNonText)
		if !closeRGB(ps.botPx, hcTok.Focus.Ring, 3) {
			t.Fatalf("adopted OLED HC focused lit = %v, want Focus.Ring %v", ps.botPx, hcTok.Focus.Ring)
		}
		if absDiffU8(ps.topLeftPx.R, ps.topLeftPx.B) > 2 {
			t.Fatalf("adopted OLED HC focused used track %v fell back to blue native theme", ps.topLeftPx)
		}
		if ps.botCR <= ps.topLeftCR*1.15 {
			t.Fatalf("adopted OLED HC lit %.2f (%v) not distinct from used track %.2f (%v)", ps.botCR, ps.botPx, ps.topLeftCR, ps.topLeftPx)
		}
	})

	t.Run("AdoptedTokensCustomFocusRing", func(t *testing.T) {
		tok := *theme.Resolve(theme.AppearanceDark, false)
		tok.Focus.Ring = s.Hex("#F0A830")
		state := composer.NewState()
		t.Cleanup(state.Close)
		var card ui.Rect
		tt := testkit.NewDeferred(t, func() {
			theme.AdoptTokens(ui.NewSignal(&tok))
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
				el := composer.Composer(state, composer.Options{
					UsageBorder: composer.UsageBorderOptions{
						Enabled:   true,
						Remaining: testkit.Fixed(50.0),
						Style:     composer.UsageBorderMonochrome,
					},
					OnSubmit: func(composer.SubmitEvent) {},
				})
				ui.Watch(el.Size().Get, func(_, _ ui.Size) { card = el.Bounds() })
			})
		}, 640, 220, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		click(t, tt, "Message composer")
		tt.Frame()

		ps := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
		if !closeRGB(ps.botPx, tok.Focus.Ring, 3) {
			t.Fatalf("adopted tokens focused lit = %v, want custom Focus.Ring %v", ps.botPx, tok.Focus.Ring)
		}
		if ps.topLeftPx.R <= ps.topLeftPx.B+10 {
			t.Fatalf("adopted tokens focused used track %v did not follow custom amber Focus.Ring", ps.topLeftPx)
		}
	})
}

func TestUsageBorderUnfocusedStatesAndOffParity(t *testing.T) {
	for _, tc := range []struct {
		name         string
		mode         theme.AppearanceMode
		highContrast bool
	}{
		{"Light", theme.AppearanceLight, false},
		{"LightHC", theme.AppearanceLight, true},
		{"Dark", theme.AppearanceDark, false},
		{"DarkHC", theme.AppearanceDark, true},
		{"OLED", theme.AppearanceBlack, false},
		{"OLEDHC", theme.AppearanceBlack, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode, HighContrast: tc.highContrast})
			tok := app.Tokens()
			remaining := ui.NewSignal(50.0)
			unknown := ui.NewSignal(false)
			state := composer.NewState()
			t.Cleanup(state.Close)
			var card ui.Rect

			tt := testkit.NewDeferred(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
					el := composer.Composer(state, composer.Options{
						UsageBorder: composer.UsageBorderOptions{
							Enabled:   true,
							Remaining: remaining.Get,
							Unknown:   unknown.Get,
							Style:     composer.UsageBorderMonochrome,
						},
						OnSubmit: func(composer.SubmitEvent) {},
					})
					ui.Watch(el.Size().Get, func(_, _ ui.Size) { card = el.Bounds() })
				})
			}, 640, 220, testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()
			tt.MoveTo(ui.Point{X: 2, Y: 2})
			tt.Frame()

			// 50% unfocused: bottom arc is stronger than top-left used track, no focus blue tint.
			rest50 := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
			if rest50.botCR <= rest50.topLeftCR*1.12 {
				t.Fatalf("50%% rest lit %.2f (%v) did not exceed used track %.2f (%v)",
					rest50.botCR, rest50.botPx, rest50.topLeftCR, rest50.topLeftPx)
			}
			if int(rest50.botPx.B) > int(rest50.botPx.R)+10 {
				t.Fatalf("50%% rest lit %v leaked focus blue", rest50.botPx)
			}

			// 0% unfocused: uniform quiet track around the perimeter.
			remaining.Set(0)
			tt.Frame()
			rest0 := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
			if !closeRGBA(rest0.botPx, rest50.topLeftPx, 3) || !closeRGBA(rest0.topLeftPx, rest50.topLeftPx, 3) {
				t.Fatalf("0%% rest perimeter (bot:%v top:%v) did not match resting track %v", rest0.botPx, rest0.topLeftPx, rest50.topLeftPx)
			}

			// 100% unfocused: perimeter closes across top-left at lit arc luminance.
			remaining.Set(100)
			tt.Frame()
			rest100 := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
			if !closeRGBA(rest100.topLeftPx, rest50.botPx, 3) || !closeRGBA(rest100.botPx, rest50.botPx, 3) {
				t.Fatalf("100%% rest perimeter (bot:%v top:%v) did not close to lit arc %v", rest100.botPx, rest100.topLeftPx, rest50.botPx)
			}

			// Unknown unfocused: uniform resting unknown border.
			unknown.Set(true)
			tt.Frame()
			restUnk := samplePerimeter(tt.Image(), tok.Surface.Canvas, card)
			if !closeRGBA(restUnk.topLeftPx, restUnk.botPx, 3) || restUnk.botCR <= 1.1 {
				t.Fatalf("unknown rest border not uniform/visible: top=%v bot=%v (cr=%.2f)", restUnk.topLeftPx, restUnk.botPx, restUnk.botCR)
			}
		})
	}
}

func TestComposerLowUsage(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
		tok := app.Tokens()
		st := composer.NewState()
		t.Cleanup(st.Close)
		rem := ui.NewSignal(15.0)
		var card ui.Rect
		h := testkit.NewDeferred(t, func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
				el := composer.Composer(st, composer.Options{UsageBorder: composer.UsageBorderOptions{Enabled: true, Remaining: rem.Get}})
				ui.Watch(el.Size().Get, func(_, _ ui.Size) { card = el.Bounds() })
			})
		}, 640, 220, testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)
		rest := samplePerimeter(h.Image(), tok.Surface.Canvas, card)
		click(t, h, "Message composer")
		for _, quota := range []float64{15, 3, 0} {
			rem.Set(quota)
			h.Frame()
			focused := samplePerimeter(h.Image(), tok.Surface.Canvas, card)
			t.Logf("%v %.0f%% track contrast %.2f rest %.2f", mode, quota, focused.botCR, rest.botCR)
			if focused.botCR < max(theme.ContrastNonText, rest.botCR) {
				t.Errorf("%v %.0f%% track contrast %.2f rest %.2f", mode, quota, focused.botCR, rest.botCR)
			}
			if h.HasText("0%") != (quota == 0) {
				t.Errorf("quota %v exhaustion label mismatch", quota)
			}
		}
	}
}

func TestComposerPlanFocusAndPin(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := app.Tokens()
	st := composer.NewState()
	t.Cleanup(st.Close)
	st.PlanMode = true
	st.PinAction("plan")
	h := testkit.NewDeferred(t, func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
			composer.Composer(st, composer.Options{
				PlanTint: tintVal(theme.TintPercent(100)),
				Toolbar: composer.ToolbarOptions{Actions: actionsVal([]composer.ToolbarAction{
					{ID: "plan", Label: "Plan mode", Pinnable: true, IsPlanMode: true},
				})},
			})
		})
	}, 640, 220, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)
	click(t, h, "Message composer")
	r := h.MustFind("Plan mode")
	for name, p := range map[string]color.RGBA{"focus": h.Image().RGBAAt(320, 16), "pin": h.Image().RGBAAt(int(r.X+6), int(r.Center().Y))} {
		if p.G <= p.B || p.G <= p.R {
			t.Errorf("%s expected green, got %v", name, p)
		}
	}
}

func TestComposerPlanLowQuota(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
		tok := app.Tokens()
		sample := func(style composer.UsageBorderStyle) (color.RGBA, color.RGBA) {
			st := composer.NewState()
			t.Cleanup(st.Close)
			st.PlanMode = true
			var card ui.Element
			h := testkit.NewDeferred(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
					card = composer.Composer(st, composer.Options{PlanTint: tintVal(theme.TintPercent(100)), UsageBorder: composer.UsageBorderOptions{Enabled: true, Remaining: func() float64 { return 8 }, Style: style}})
				})
			}, 640, 220, testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(2)
			click(t, h, "Message composer")
			ps := samplePerimeter(h.Image(), tok.Surface.Canvas, card.Bounds())
			return ps.leftPx, ps.botPx
		}
		a, b := sample(composer.UsageBorderMonochrome)
		c, d := sample(composer.UsageBorderSemantic)
		if a != c || b != d || a == b {
			t.Errorf("mode %v arcs %v/%v vs %v/%v", mode, a, b, c, d)
		}
	}
}
