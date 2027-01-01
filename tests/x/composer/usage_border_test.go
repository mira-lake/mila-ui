package composer_test

import (
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

func sampleMaxEdgeContrast(img *image.RGBA, bg s.Color, x0, y0, x1, y1 int) (float64, color.RGBA) {
	bgLum := theme.RelativeLuminance(bg)
	best := -1.0
	var bestPx color.RGBA
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			px := img.RGBAAt(x, y)
			lum := theme.RelativeLuminance(s.RGB(px.R, px.G, px.B))
			hi, lo := max(lum, bgLum), min(lum, bgLum)
			cr := (hi + 0.05) / (lo + 0.05)
			if cr > best {
				best = cr
				bestPx = px
			}
		}
	}
	return best, bestPx
}

func countVisibleEdgeRows(img *image.RGBA, bg s.Color, x, y0, y1 int, minContrast float64) int {
	bgLum := theme.RelativeLuminance(bg)
	count := 0
	for y := y0; y <= y1; y++ {
		px := img.RGBAAt(x, y)
		lum := theme.RelativeLuminance(s.RGB(px.R, px.G, px.B))
		hi, lo := max(lum, bgLum), min(lum, bgLum)
		if (hi+0.05)/(lo+0.05) >= minContrast {
			count++
		}
	}
	return count
}

func TestUsageBorderMonochromeGapHoverAndFocusAcrossAppearances(t *testing.T) {
	for _, tc := range []struct {
		name         string
		mode         theme.AppearanceMode
		highContrast bool
	}{
		{"Light", theme.AppearanceLight, false},
		{"Dark", theme.AppearanceDark, false},
		{"OLED", theme.AppearanceBlack, false},
		{"OLEDHC", theme.AppearanceBlack, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode, HighContrast: tc.highContrast})
			tok := appearance.Tokens()
			state := composer.NewState()
			remaining := ui.NewSignal(float64(75.0))
			var card ui.Rect
			const pad = 16
			const winW, winH = 640, 220

			tt := testkit.NewDeferred(t, func() {
				theme.AdoptAppearance(appearance)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(pad)).Children(func() {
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
			}, winW, winH, testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()
			if card.W <= 0 || card.H <= 0 {
				t.Fatalf("missing composer card bounds: %v", card)
			}

			// Move pointer away from card for clean Rest measurement.
			tt.MoveTo(ui.Point{X: 2, Y: 2})
			tt.Frame()

			gapX0, gapX1 := int(card.X+28), int(card.X+92)
			litX0, litX1 := int(card.X+card.W/2-30), int(card.X+card.W/2+30)
			topY := int(card.Y)
			botY := int(card.Y + card.H - 1)

			checkContrast := func(state string, arc, track color.RGBA) {
				t.Helper()
				ratio := theme.ContrastRatio(s.RGB(arc.R, arc.G, arc.B), s.RGB(track.R, track.G, track.B))
				t.Logf("%s arc %v vs track %v = %.2f:1", state, arc, track, ratio)
				if ratio < theme.ContrastNonText {
					t.Errorf("%s arc %v vs track %v contrast = %.2f:1, want at least %.1f:1", state, arc, track, ratio, theme.ContrastNonText)
				}
			}

			// At 75%, the depleted top-left segment stays quieter than the lit bottom arc.
			restGapCR, restGapPx := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, gapX0, topY-1, gapX1, topY+2)
			restLitCR, restLitPx := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, litX0, botY-2, litX1, botY+1)
			checkContrast("rest", restLitPx, restGapPx)
			if restLitCR <= restGapCR*1.12 {
				t.Fatalf("at 75%% rest, lit bottom edge contrast %.2f (%v) did not exceed depleted top-left gap %.2f (%v)",
					restLitCR, restLitPx, restGapCR, restGapPx)
			}

			// On standard OLED pure black, no bright artifact appears in the depleted top-left gap
			// (resting track matches tok.Border.Hairline #3D3D3D, well below the lit arc).
			if tc.mode == theme.AppearanceBlack && !tc.highContrast && restGapPx.R >= 130 {
				t.Fatalf("OLED depleted top-left gap painted bright corner artifact %v", restGapPx)
			}

			// Pure Hover (pointer inside card without clicking) lifts the lit arc above Rest.
			tt.MoveTo(ui.Point{X: card.X + card.W - 20, Y: card.Y + card.H/2})
			tt.Frame()
			hoverLitCR, hoverLitPx := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, litX0, botY-2, litX1, botY+1)
			_, hoverGapPx := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, gapX0, topY-1, gapX1, topY+2)
			checkContrast("hover", hoverLitPx, hoverGapPx)
			if hoverLitCR <= restLitCR {
				t.Fatalf("hovered lit edge contrast %.2f (%v) did not lift above rest %.2f (%v)",
					hoverLitCR, hoverLitPx, restLitCR, restLitPx)
			}
			hoverRows := countVisibleEdgeRows(tt.Image(), tok.Surface.Canvas, int(card.X+card.W/2), botY-3, botY+1, 1.35)

			// Focus switches the full perimeter to the theme focus color: remaining
			// arc in Focus.Ring and depleted gap in its subdued shade.
			click(t, tt, "Message composer")
			tt.Frame()
			focusGapCR, focusGapPx := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, gapX0, topY-1, gapX1, topY+2)
			focusLitCR, focusLitPx := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, litX0, botY-2, litX1, botY+1)
			if absDiffU8(focusLitPx.R, tok.Focus.Ring.R) > 3 || absDiffU8(focusLitPx.G, tok.Focus.Ring.G) > 3 || absDiffU8(focusLitPx.B, tok.Focus.Ring.B) > 3 {
				t.Fatalf("focused lit edge %v did not match Focus.Ring %v", focusLitPx, tok.Focus.Ring)
			}
			if tc.mode == theme.AppearanceBlack {
				// Pure black uses monochrome bright white and dimmer gray-white,
				// both lifting cleanly above resting monochrome luminance.
				if focusLitCR <= hoverLitCR {
					t.Fatalf("OLED focused lit edge contrast %.2f (%v) did not lift above hover %.2f (%v)",
						focusLitCR, focusLitPx, hoverLitCR, hoverLitPx)
				}
				if focusGapCR <= restGapCR*1.25 {
					t.Fatalf("OLED focused depleted track contrast %.2f (%v) did not brighten above rest %.2f (%v)",
						focusGapCR, focusGapPx, restGapCR, restGapPx)
				}
				if absDiffU8(focusGapPx.R, focusGapPx.B) > 2 || absDiffU8(focusLitPx.R, focusLitPx.B) > 2 {
					t.Fatalf("OLED focused border tinted away from monochrome: lit=%v track=%v", focusLitPx, focusGapPx)
				}
			} else {
				if ratio := theme.ContrastRatio(s.RGB(focusLitPx.R, focusLitPx.G, focusLitPx.B), s.RGB(focusGapPx.R, focusGapPx.G, focusGapPx.B)); ratio < 2.0 {
					t.Errorf("focus arc %v vs track %v contrast = %.2f:1, want at least 2.0:1", focusLitPx, focusGapPx, ratio)
				}
				if int(focusGapPx.B) <= int(focusGapPx.R)+15 {
					t.Fatalf("focused depleted gap %v did not adopt the focus hue", focusGapPx)
				}
			}
			if focusLitCR <= focusGapCR*1.15 {
				t.Fatalf("focus filled depleted gap: focusLitCR=%.2f (%v) vs focusGapCR=%.2f (%v)",
					focusLitCR, focusLitPx, focusGapCR, focusGapPx)
			}
			if tc.mode == theme.AppearanceBlack {
				focusRows := countVisibleEdgeRows(tt.Image(), tok.Surface.Canvas, int(card.X+card.W/2), botY-3, botY+1, 1.35)
				if focusRows < hoverRows {
					t.Fatalf("OLED focused stroke did not retain/grow thickness: focusRows=%d hoverRows=%d", focusRows, hoverRows)
				}
			}

			// At 100%, the full perimeter closes cleanly across the top-left gap in Focus.Ring.
			remaining.Set(100)
			tt.Frame()
			fullTopCR, fullTopPx := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, gapX0, topY-1, gapX1, topY+2)
			if fullTopCR < focusLitCR*0.85 || absDiffU8(fullTopPx.R, tok.Focus.Ring.R) > 3 || absDiffU8(fullTopPx.G, tok.Focus.Ring.G) > 3 || absDiffU8(fullTopPx.B, tok.Focus.Ring.B) > 3 {
				t.Fatalf("at 100%%, top-left segment %.2f (%v) did not close to Focus.Ring %.2f (%v)",
					fullTopCR, fullTopPx, focusLitCR, tok.Focus.Ring)
			}

			// At 0% while focused, the full perimeter renders the subdued focus track without looking full-lit.
			remaining.Set(0)
			tt.Frame()
			emptyFocusCR, emptyFocusPx := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, litX0, botY-2, litX1, botY+1)
			if emptyFocusCR <= 1.05 {
				t.Fatalf("at 0%% focused, track was invisible against canvas: cr=%.2f (%v)", emptyFocusCR, emptyFocusPx)
			}
			if emptyFocusCR < max(theme.ContrastNonText, restGapCR, focusGapCR) || tc.mode == theme.AppearanceBlack && !closeRGBA(emptyFocusPx, focusGapPx, 3) || tc.mode != theme.AppearanceBlack && int(emptyFocusPx.B) <= int(emptyFocusPx.R)+15 {
				t.Fatalf("at 0%% focused, track %v did not match subdued focus track %v", emptyFocusPx, focusGapPx)
			}
			if emptyFocusCR >= focusLitCR*0.92 {
				t.Fatalf("at 0%% focused, track %.2f (%v) stayed as bright as lit arc %.2f (%v)",
					emptyFocusCR, emptyFocusPx, focusLitCR, focusLitPx)
			}
		})
	}
}

func TestUsageBorderSemanticThresholdsAndNoZeroRedFlash(t *testing.T) {
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := appearance.Tokens()
	state := composer.NewState()
	remaining := ui.NewSignal(float64(80))
	thresholds := ui.NewSignal([2]float64{0, 0})
	var card ui.Rect
	const pad = 16
	const winW, winH = 640, 220

	tt := testkit.NewDeferred(t, func() {
		theme.AdoptAppearance(appearance)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(pad)).Children(func() {
			ui.DynamicOn(thresholds.Get, func(th [2]float64) {
				el := composer.Composer(state, composer.Options{
					UsageBorder: composer.UsageBorderOptions{
						Enabled:   true,
						Remaining: remaining.Get,
						Style:     composer.UsageBorderSemantic,
						WarnAt:    th[0],
						DangerAt:  th[1],
					},
					OnSubmit: func(composer.SubmitEvent) {},
				})
				ui.Watch(el.Size().Get, func(_, _ ui.Size) { card = el.Bounds() })
			})
		})
	}, winW, winH, testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	if card.W <= 0 || card.H <= 0 {
		t.Fatalf("missing composer card bounds: %v", card)
	}

	botY := int(card.Y + card.H - 1)
	leftX := int(card.X)
	midY := int(card.Y + card.H/2)

	// 80% > 25%: green channel dominates on the lit bottom edge.
	_, greenPx := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, int(card.X+card.W/2-20), botY-2, int(card.X+card.W/2+20), botY+1)
	if !(greenPx.G > greenPx.R && greenPx.G > greenPx.B) {
		t.Fatalf("80%% semantic border expected green-dominant pixel, got %v", greenPx)
	}

	// 20% <= 25% (above 10%): left edge (still lit at 20%) switches to amber.
	remaining.Set(20)
	tt.Frame()
	_, amberPx := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, leftX-1, midY-15, leftX+2, midY+15)
	if !(amberPx.R > amberPx.B+25 && amberPx.G > amberPx.B+15) {
		t.Fatalf("20%% semantic border expected amber pixel, got %v", amberPx)
	}

	// 8% <= 10%: remaining arc along left edge into top-left corner is red while bottom track stays neutral.
	remaining.Set(8)
	tt.Frame()
	_, redPx := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, leftX-1, int(card.Y+8), leftX+2, int(card.Y+36))
	if !(redPx.R > redPx.G+25 && redPx.R > redPx.B+25) {
		t.Fatalf("8%% semantic border expected red pixel on left-top remaining arc, got %v", redPx)
	}
	_, lowTrackPx := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, int(card.X+card.W/2-20), botY-2, int(card.X+card.W/2+20), botY+1)
	if int(lowTrackPx.R)-int(lowTrackPx.G) > 15 {
		t.Fatalf("8%% semantic depleted bottom track should stay neutral, got %v", lowTrackPx)
	}

	// Custom thresholds: WarnAt=60, DangerAt=30 -> 45% is amber, 25% is red.
	thresholds.Set([2]float64{60, 30})
	remaining.Set(45)
	tt.Frame()
	_, customAmber := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, leftX-1, midY-15, leftX+2, midY+15)
	if !(customAmber.R > customAmber.B+25 && customAmber.G > customAmber.B+15) {
		t.Fatalf("custom WarnAt=60 at 45%% expected amber pixel, got %v", customAmber)
	}

	remaining.Set(25)
	tt.Frame()
	_, customRed := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, leftX-1, midY-15, leftX+2, midY+15)
	if !(customRed.R > customRed.G+25 && customRed.R > customRed.B+25) {
		t.Fatalf("custom DangerAt=30 at 25%% expected red pixel, got %v", customRed)
	}

	// 0% exhausted while focused never flashes full-perimeter red; it renders
	// the subdued focus track matching monochrome 0%.
	click(t, tt, "Message composer")
	remaining.Set(0)
	tt.Frame()
	emptyCR, emptyPx := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, int(card.X+card.W/2-20), botY-2, int(card.X+card.W/2+20), botY+1)
	if emptyCR <= 1.05 {
		t.Fatalf("0%% focused semantic track should remain visible, got cr=%.2f (%v)", emptyCR, emptyPx)
	}
	if int(emptyPx.R)-int(emptyPx.G) > 15 || int(emptyPx.R)-int(emptyPx.B) > 15 {
		t.Fatalf("0%% focused semantic track unexpectedly flashed full-perimeter red: %v", emptyPx)
	}
	if int(emptyPx.B) <= int(emptyPx.R)+15 {
		t.Fatalf("0%% focused semantic track %v did not adopt the subdued focus hue", emptyPx)
	}
}

func TestUsageBorderUnknownAndNonFiniteStayNeutralEvenInPlanMode(t *testing.T) {
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := appearance.Tokens()
	const pad = 16
	const winW, winH = 640, 220

	for _, tc := range []struct {
		name     string
		planMode bool
		opts     composer.UsageBorderOptions
	}{
		{"Unknown", false, composer.UsageBorderOptions{Enabled: true, Unknown: prop.True, Remaining: testkit.Fixed(10.0)}},
		{"UnknownPlanMode", true, composer.UsageBorderOptions{Enabled: true, Unknown: prop.True, Remaining: testkit.Fixed(10.0), Style: composer.UsageBorderSemantic}},
		{"NaNPlanMode", true, composer.UsageBorderOptions{Enabled: true, Remaining: testkit.Fixed(math.NaN())}},
		{"PosInf", false, composer.UsageBorderOptions{Enabled: true, Remaining: testkit.Fixed(math.Inf(1))}},
		{"NegInf", false, composer.UsageBorderOptions{Enabled: true, Remaining: testkit.Fixed(math.Inf(-1))}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := composer.NewState()
			state.PlanMode = tc.planMode
			var card ui.Rect
			tt := testkit.NewDeferred(t, func() {
				theme.AdoptAppearance(appearance)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(pad)).Children(func() {
					el := composer.Composer(state, composer.Options{
						UsageBorder: tc.opts,
						OnSubmit:    func(composer.SubmitEvent) {},
					})
					ui.Watch(el.Size().Get, func(_, _ ui.Size) { card = el.Bounds() })
				})
			}, winW, winH, testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()
			if card.W <= 0 || card.H <= 0 {
				t.Fatalf("missing composer card bounds: %v", card)
			}

			topY := int(card.Y)
			botY := int(card.Y + card.H - 1)
			topCR, topPx := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, int(card.X+28), topY-1, int(card.X+92), topY+2)
			botCR, botPx := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, int(card.X+card.W/2-30), botY-2, int(card.X+card.W/2+30), botY+1)
			if topCR <= 1.2 || botCR <= 1.2 {
				t.Fatalf("unknown fallback border must be visibly painted: top=%.2f (%v) bot=%.2f (%v)", topCR, topPx, botCR, botPx)
			}
			if math.Abs(topCR-botCR) > 0.15 {
				t.Fatalf("unknown fallback should draw uniform full track: top=%.2f (%v) bot=%.2f (%v)",
					topCR, topPx, botCR, botPx)
			}
			if int(topPx.G)-int(topPx.R) > 10 || int(botPx.G)-int(botPx.R) > 10 {
				t.Fatalf("unknown fallback leaked green tint (planMode=%v): top=%v bot=%v", tc.planMode, topPx, botPx)
			}
			// On standard OLED pure black, resting unknown track uses tok.Border.Hairline (#3D3D3D).
			wantTrack := tok.Border.Hairline
			if absDiffU8(topPx.R, wantTrack.R) > 2 || absDiffU8(topPx.G, wantTrack.G) > 2 || absDiffU8(topPx.B, wantTrack.B) > 2 ||
				absDiffU8(botPx.R, wantTrack.R) > 2 || absDiffU8(botPx.G, wantTrack.G) > 2 || absDiffU8(botPx.B, wantTrack.B) > 2 {
				t.Fatalf("OLED unknown-static track pixel = top:%v bot:%v, want %v", topPx, botPx, wantTrack)
			}
		})
	}
}

func TestUsageBorderCornerContinuity99vs100AndSharpRadius(t *testing.T) {
	for _, tc := range []struct {
		name   string
		radius theme.RadiusStyle
	}{
		{"Compact", theme.RadiusCompact},
		{"Sharp", theme.RadiusSharp},
	} {
		t.Run(tc.name, func(t *testing.T) {
			appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, Radius: tc.radius})
			tok := appearance.Tokens()
			state := composer.NewState()
			remaining := ui.NewSignal(float64(99.0))
			var card ui.Rect
			const pad = 16
			const winW, winH = 640, 220

			tt := testkit.NewDeferred(t, func() {
				theme.AdoptAppearance(appearance)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(pad)).Children(func() {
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
			}, winW, winH, testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			// Sample bottom-right corner at 99% and 100%: identical corner trajectory.
			cx, cy := int(card.X+card.W-1), int(card.Y+card.H-1)
			px99 := tt.Image().RGBAAt(cx, cy)
			if tc.radius == theme.RadiusSharp && px99.R < 100 {
				t.Fatalf("RadiusSharp 99%% corner pixel (%d,%d) not sharp-lit: %v", cx, cy, px99)
			}
			remaining.Set(100)
			tt.Frame()
			px100 := tt.Image().RGBAAt(cx, cy)
			if absDiffU8(px99.R, px100.R) > 4 || absDiffU8(px99.G, px100.G) > 4 || absDiffU8(px99.B, px100.B) > 4 {
				t.Fatalf("%s corner jumped between 99%% (%v) and 100%% (%v)", tc.name, px99, px100)
			}
		})
	}
}

func TestUsageBorderWithOrchestrationInsideCardTop(t *testing.T) {
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := appearance.Tokens()
	state := composer.NewState()
	state.EnqueueBlock("Queued follow-up", nil, nil)
	var card ui.Rect
	const pad = 16
	const winW, winH = 640, 260

	tt := testkit.NewDeferred(t, func() {
		theme.AdoptAppearance(appearance)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(pad)).Children(func() {
			el := composer.Composer(state, composer.Options{
				UsageBorder: composer.UsageBorderOptions{
					Enabled:   true,
					Remaining: testkit.Fixed(70.0),
					Style:     composer.UsageBorderMonochrome,
				},
				Orchestration: composer.OrchestrationOptions{
					Enabled:   true,
					Placement: composer.OrchestrationInsideCardTop,
				},
				OnSubmit: func(composer.SubmitEvent) {},
			})
			ui.Watch(el.Size().Get, func(_, _ ui.Size) { card = el.Bounds() })
		})
	}, winW, winH, testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	if card.W <= 0 || card.H <= 0 {
		t.Fatalf("missing card bounds: %v", card)
	}
	gapCR, _ := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, int(card.X+28), int(card.Y)-1, int(card.X+92), int(card.Y)+2)
	litCR, _ := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, int(card.X+card.W/2-30), int(card.Y+card.H)-3, int(card.X+card.W/2+30), int(card.Y+card.H))
	if litCR <= gapCR*1.12 {
		t.Fatalf("OrchestrationInsideCardTop did not preserve usage border contrast: lit=%.2f gap=%.2f", litCR, gapCR)
	}
}

func TestPlanTintZeroKeepsPillWithoutCardGreenWash(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"Light", theme.AppearanceLight},
		{"Dark", theme.AppearanceDark},
		{"OLED", theme.AppearanceBlack},
	} {
		t.Run(tc.name, func(t *testing.T) {
			appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode})
			tok := appearance.Tokens()
			state := composer.NewState()
			state.PlanMode = true
			var card ui.Rect
			const pad = 16
			const winW, winH = 640, 220

			tt := testkit.NewDeferred(t, func() {
				theme.AdoptAppearance(appearance)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(pad)).Children(func() {
					el := composer.Composer(state, composer.Options{
						PlanTint: tintVal(theme.TintPercent(0)),
						UsageBorder: composer.UsageBorderOptions{
							Enabled:   true,
							Remaining: testkit.Fixed(80.0),
							Style:     composer.UsageBorderMonochrome,
						},
						OnSubmit: func(composer.SubmitEvent) {},
					})
					ui.Watch(el.Size().Get, func(_, _ ui.Size) { card = el.Bounds() })
				})
			}, winW, winH, testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			if _, ok := tt.AccessByRole(ui.RoleButton, "Plan mode active"); !ok {
				t.Fatal("toolbar Plan pill must remain visible when PlanTint is 0%")
			}
			if card.W <= 0 || card.H <= 0 {
				t.Fatalf("missing composer card bounds: %v", card)
			}
			wantFace := tok.Surface.Raised
			if tc.mode == theme.AppearanceBlack {
				wantFace = tok.Surface.Canvas
			}
			// Sample clean interior area above the toolbar on the trailing side.
			facePx := tt.Image().RGBAAt(int(card.X+card.W-24), int(card.Y+18))
			if absDiffU8(facePx.R, wantFace.R) > 2 || absDiffU8(facePx.G, wantFace.G) > 2 || absDiffU8(facePx.B, wantFace.B) > 2 {
				t.Fatalf("PlanTint 0%% card face = %v, want neutral %v", facePx, wantFace)
			}
			// Monochrome lit edge must remain neutral (no green dominance).
			botY := int(card.Y + card.H - 1)
			_, botPx := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, int(card.X+card.W/2-20), botY-2, int(card.X+card.W/2+20), botY+1)
			if int(botPx.G)-int(botPx.R) > 12 {
				t.Fatalf("PlanTint 0%% monochrome border retained green tint: %v", botPx)
			}
		})
	}
}

func TestUsageBorderAnimatesAndSettlesWithZeroIdleFrames(t *testing.T) {
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := appearance.Tokens()
	state := ui.NewSignal(composer.NewState())
	remaining := ui.NewSignal(float64(90.0))
	const pad = 16
	const winW, winH = 640, 220

	tt := testkit.NewDeferred(t, func() {
		theme.AdoptAppearance(appearance)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(pad)).Children(func() {
			ui.DynamicOn(state.Get, func(st *composer.State) {
				composer.Composer(st, composer.Options{
					UsageBorder: composer.UsageBorderOptions{
						Enabled:   true,
						Remaining: remaining.Get,
						Style:     composer.UsageBorderMonochrome,
					},
					OnSubmit: func(composer.SubmitEvent) {},
				})
			})
		})
	}, winW, winH)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Initial mount jumps cleanly without animating from 0.
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("initial mount of UsageBorder should settle without pending animation frames")
	}

	remaining.Set(25)
	ui.Flush()
	remaining.Set(90)
	ui.Flush()
	tt.Frame()
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("returning to the current quota before paint started an animation")
	}

	// Changing remaining quota animates smoothly and stops once settled.
	remaining.Set(25)
	tt.Frame()
	if !(tt.FrameRequested() || tt.Animating()) {
		t.Fatal("changing Remaining should schedule transition frames")
	}
	tt.Advance(90 * time.Millisecond)
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("UsageBorder kept scheduling frames after transition settled")
	}

	// Swapping to a fresh State jumps directly to the new quota without animating.
	remaining.Set(85)
	state.Set(composer.NewState())
	tt.Frame()
	if tt.Animating() {
		t.Fatal("swapping composer.State should jump immediately to new quota")
	}
	tt.Frame()
	if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
		t.Fatal("rebinding a composer left pending frame work")
	}
}

func absDiffU8(a, b uint8) uint8 {
	if a > b {
		return a - b
	}
	return b - a
}

func TestUsageBorderMonochromeDarkAndOLEDMatchControlBorderVisibility(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"Dark", theme.AppearanceDark},
		{"OLED", theme.AppearanceBlack},
	} {
		t.Run(tc.name, func(t *testing.T) {
			appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode})
			tok := appearance.Tokens()
			state := composer.NewState()
			var card ui.Rect
			tt := testkit.NewDeferred(t, func() {
				theme.AdoptAppearance(appearance)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
					el := composer.Composer(state, composer.Options{
						UsageBorder: composer.UsageBorderOptions{
							Enabled:   true,
							Remaining: testkit.Fixed(58.0),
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

			wantTrack := tok.Border.Control
			if tc.mode == theme.AppearanceBlack {
				// Standard pure black stays quiet at rest so focusing stands out clearly.
				wantTrack = tok.Border.Hairline
			}
			wantTrackCR := theme.ContrastRatio(wantTrack, tok.Surface.Canvas)
			gapCR, gapPx := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, int(card.X+28), int(card.Y)-1, int(card.X+92), int(card.Y)+2)
			litCR, litPx := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, int(card.X+card.W/2-30), int(card.Y+card.H)-3, int(card.X+card.W/2+30), int(card.Y+card.H))
			if gapCR < wantTrackCR*0.92 {
				t.Fatalf("%s depleted outer track contrast %.2f (%v) below expected track %.2f", tc.name, gapCR, gapPx, wantTrackCR)
			}
			if litCR <= gapCR*1.12 {
				t.Fatalf("%s lit arc contrast %.2f (%v) did not stand above outer track %.2f (%v)", tc.name, litCR, litPx, gapCR, gapPx)
			}
		})
	}
}

func TestUsageBorderFractionalCoordsDarkAlignedAndLightUnmodified(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"Dark", theme.AppearanceDark},
		{"OLED", theme.AppearanceBlack},
	} {
		t.Run(tc.name, func(t *testing.T) {
			appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode})
			tok := appearance.Tokens()
			state := composer.NewState()
			var card ui.Rect
			tt := testkit.NewDeferred(t, func() {
				theme.AdoptAppearance(appearance)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16.5)).Children(func() {
					el := composer.Composer(state, composer.Options{
						UsageBorder: composer.UsageBorderOptions{
							Enabled:   true,
							Remaining: testkit.Fixed(58.0),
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

			wantTrack := tok.Border.Control
			if tc.mode == theme.AppearanceBlack {
				wantTrack = tok.Border.Hairline
			}
			wantTrackCR := theme.ContrastRatio(wantTrack, tok.Surface.Canvas)
			gapCR, gapPx := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, int(card.X+28), int(card.Y)-1, int(card.X+92), int(card.Y)+2)
			if gapCR < wantTrackCR*0.92 {
				t.Fatalf("%s fractional-coord depleted track contrast %.2f (%v) below expected track %.2f", tc.name, gapCR, gapPx, wantTrackCR)
			}
			// Focus the editor so the 1.5-DIP focus arc paints on the exact same snapped outer rect.
			ed, ok := tt.AccessByRole(ui.RoleTextField, "")
			if !ok {
				t.Fatal("missing editor")
			}
			tt.ClickAt(ed.Bounds.Center())
			tt.Frame()
			focusCR, focusPx := sampleMaxEdgeContrast(tt.Image(), tok.Surface.Canvas, int(card.X+card.W/2-30), int(card.Y+card.H)-3, int(card.X+card.W/2+30), int(card.Y+card.H)+1)
			if focusCR <= gapCR*1.15 {
				t.Fatalf("%s fractional-coord focused arc contrast %.2f (%v) did not rise cleanly above track %.2f", tc.name, focusCR, focusPx, gapCR)
			}
		})
	}

	t.Run("Light keeps fractional geometry unmodified", func(t *testing.T) {
		appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		tok := appearance.Tokens()
		state := composer.NewState()
		var card ui.Rect
		tt := testkit.NewDeferred(t, func() {
			theme.AdoptAppearance(appearance)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16.5)).Children(func() {
				el := composer.Composer(state, composer.Options{
					UsageBorder: composer.UsageBorderOptions{
						Enabled:   true,
						Remaining: testkit.Fixed(58.0),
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

		// At fractional top y=16.5, an unsnapped 1-DIP stroke straddles y=16 and y=17
		// rather than snapping solely onto y=17.
		img := tt.Image()
		x0, x1 := int(card.X+40), int(card.X+64)
		row16, _ := sampleMaxEdgeContrast(img, tok.Surface.Canvas, x0, 16, x1, 16)
		row17, _ := sampleMaxEdgeContrast(img, tok.Surface.Canvas, x0, 17, x1, 17)
		if row16 <= 1.02 || row17 <= 1.02 {
			t.Fatalf("Light fractional border appears snapped instead of preserving fractional geometry: row16=%.3f row17=%.3f", row16, row17)
		}
	})
}

func TestInlineTooltipCoversUsageBorder(t *testing.T) {
	state := composer.NewState()
	t.Cleanup(state.Close)
	state.ReplaceDraftWithReferences("@file.go", []composer.Reference{{ID: "file", Trigger: composer.TriggerMention, Category: "file", Label: "file.go", Token: "@file.go", FullToken: "@src/file.go", RuneEnd: 8}})
	remaining := ui.NewSignal(float64(100))
	var card ui.Element
	h := testkit.NewDeferred(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(16)).Children(func() {
			card = composer.Composer(state, composer.Options{UsageBorder: composer.UsageBorderOptions{Enabled: true, Remaining: remaining.Get}})
		})
	}, 640, 300, testkit.WithReduceMotion(true))
	h.Frame()
	h.MustFocus("Message composer")
	ed, _ := h.Find("Message composer")
	h.MoveTo(ui.Point{X: ed.X + 20, Y: ed.Y + 10})
	h.Frame()
	tip, ok := h.AccessByRole(ui.RoleTooltip, "src/file.go")
	y := int(card.Bounds().Y + 1)
	if !ok || tip.Bounds.Y >= float32(y) || tip.Bounds.Y+tip.Bounds.H <= float32(y) {
		t.Fatalf("tooltip %v does not cross border at %d", tip.Bounds, y)
	}
	x := int(tip.Bounds.X + 5)
	full := h.Image().RGBAAt(x, y)
	remaining.Set(0)
	h.Frame()
	if empty := h.Image().RGBAAt(x, y); empty != full {
		t.Fatalf("usage border visible through tooltip at %d,%d: %v vs %v", x, y, full, empty)
	}
}
