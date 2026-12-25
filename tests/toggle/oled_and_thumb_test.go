package toggle_test

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestSwitchColoredTracksPreferWhiteThumbAndOLEDDefaultIsPureWhite(t *testing.T) {
	coloredTracks := []s.Color{
		s.RGB(0x39, 0x87, 0xbe),
		s.RGB(0x95, 0x62, 0xb9),
		s.RGB(0x3e, 0x92, 0x66),
		s.RGB(0xc5, 0x80, 0x21),
		s.RGB(0xbe, 0x47, 0x74),
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			white := color.RGBA{R: tok.Status.Neutral.OnFill.R, G: tok.Status.Neutral.OnFill.G, B: tok.Status.Neutral.OnFill.B, A: 255}

			for _, trackColor := range coloredTracks {
				on := ui.NewSignal(true)
				col := trackColor
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
						toggle.Switch(on, toggle.SwitchOptions{
							Label:   prop.Str("Accent"),
							OnColor: func() s.Color { return col },
						})
					})
				}, testkit.WithSize(220, 80), testkit.WithMode(mode), testkit.WithReduceMotion(true))
				sw := h.MustAccessByRole(ui.RoleSwitch, "Accent")
				img := h.Image()
				// Sample thumb center on the right half of the 44x24 track.
				px := img.RGBAAt(int(sw.Bounds.X+32), int(sw.Bounds.Y+sw.Bounds.H/2))
				if px != white {
					t.Fatalf("colored switch track=%v rendered thumb=%v, want white %v", trackColor, px, white)
				}
			}

			// Very bright track must still invert thumb to dark ink for visibility.
			brightOn := ui.NewSignal(true)
			hBright := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					toggle.Switch(brightOn, toggle.SwitchOptions{
						Label:   prop.Str("Bright"),
						OnColor: func() s.Color { return s.RGB(0xf2, 0xf2, 0xf2) },
					})
				})
			}, testkit.WithSize(220, 80), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			swBright := hBright.MustAccessByRole(ui.RoleSwitch, "Bright")
			pxBright := hBright.Image().RGBAAt(int(swBright.Bounds.X+32), int(swBright.Bounds.Y+swBright.Bounds.H/2))
			if pxBright == white {
				t.Fatalf("bright track kept white thumb %v", pxBright)
			}
		})
	}

	// Default OLED switch without OnColor uses a luminous white ON track with a dark
	// charcoal thumb separated from both track and pure-black canvas, plus a recessed
	// bordered OFF track and dimmer disabled state.
	for _, highContrast := range []bool{false, true} {
		t.Run(fmt.Sprintf("oled/hc=%t", highContrast), func(t *testing.T) {
			on := ui.NewSignal(true)
			off := ui.NewSignal(false)
			disOn := ui.NewSignal(true)
			h := testkit.New(t, func() {
				tokens := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Padding(16),
					s.Gap(12),
					s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
				).Children(func() {
					toggle.Switch(on, toggle.SwitchOptions{Label: prop.Str("Enabled")})
					toggle.Switch(off, toggle.SwitchOptions{Label: prop.Str("OffState")})
					toggle.Switch(disOn, toggle.SwitchOptions{Label: prop.Str("DisabledOn")}).Disabled(true)
				})
			}, testkit.WithSize(240, 200), testkit.WithAppearanceOptions(theme.AppearanceOptions{
				Mode:         theme.AppearanceBlack,
				HighContrast: highContrast,
			}), testkit.WithHighContrast(highContrast), testkit.WithReduceMotion(true))
			tok := h.Tokens().Peek()
			img := h.Image()

			swOn := h.MustAccessByRole(ui.RoleSwitch, "Enabled")
			swOff := h.MustAccessByRole(ui.RoleSwitch, "OffState")
			swDis := h.MustAccessByRole(ui.RoleSwitch, "DisabledOn")

			rgba := func(c s.Color) color.RGBA { return color.RGBA{R: c.R, G: c.G, B: c.B, A: 255} }
			toStyle := func(c color.RGBA) s.Color { return s.RGB(c.R, c.G, c.B) }

			onTrackPx := img.RGBAAt(int(swOn.Bounds.X+10), int(swOn.Bounds.Y+swOn.Bounds.H/2))
			onThumbPx := img.RGBAAt(int(swOn.Bounds.X+32), int(swOn.Bounds.Y+swOn.Bounds.H/2))
			onThumbEdgePx := img.RGBAAt(int(swOn.Bounds.X+22), int(swOn.Bounds.Y+swOn.Bounds.H/2))
			offTrackPx := img.RGBAAt(int(swOff.Bounds.X+32), int(swOff.Bounds.Y+swOff.Bounds.H/2))
			offBorderPx := img.RGBAAt(int(swOff.Bounds.X+24), int(swOff.Bounds.Y+(swOff.Bounds.H-24)/2))
			offThumbPx := img.RGBAAt(int(swOff.Bounds.X+12), int(swOff.Bounds.Y+swOff.Bounds.H/2))
			disTrackPx := img.RGBAAt(int(swDis.Bounds.X+10), int(swDis.Bounds.Y+swDis.Bounds.H/2))
			disBorderPx := img.RGBAAt(int(swDis.Bounds.X+24), int(swDis.Bounds.Y+(swDis.Bounds.H-24)/2))
			disThumbPx := img.RGBAAt(int(swDis.Bounds.X+32), int(swDis.Bounds.Y+swDis.Bounds.H/2))

			if onTrackPx != rgba(tok.Selection.ControlFill) {
				t.Fatalf("OLED ON track = %v, want %v", onTrackPx, rgba(tok.Selection.ControlFill))
			}
			if onThumbPx != rgba(tok.Border.Hairline) {
				t.Fatalf("OLED ON thumb = %v, want %v", onThumbPx, rgba(tok.Border.Hairline))
			}
			wantEdge := rgba(tok.Selection.Surface)
			edgeDelta := max(int(onThumbEdgePx.R)-int(wantEdge.R), int(wantEdge.R)-int(onThumbEdgePx.R)) +
				max(int(onThumbEdgePx.G)-int(wantEdge.G), int(wantEdge.G)-int(onThumbEdgePx.G)) +
				max(int(onThumbEdgePx.B)-int(wantEdge.B), int(wantEdge.B)-int(onThumbEdgePx.B))
			if edgeDelta > 6 {
				t.Fatalf("OLED ON thumb edge = %v, want within 2/channel of %v", onThumbEdgePx, wantEdge)
			}
			if offTrackPx != rgba(tok.Selection.Surface) {
				t.Fatalf("OLED OFF track = %v, want %v", offTrackPx, rgba(tok.Selection.Surface))
			}
			if offBorderPx != rgba(tok.Border.Control) {
				t.Fatalf("OLED OFF border = %v, want %v", offBorderPx, rgba(tok.Border.Control))
			}
			if offThumbPx != rgba(tok.Text.Muted) {
				t.Fatalf("OLED OFF thumb = %v, want %v", offThumbPx, rgba(tok.Text.Muted))
			}

			// ON thumb must stay distinct from both pure-black canvas and white track.
			bg := tok.Surface.Canvas
			onThumbCol := toStyle(onThumbPx)
			onTrackCol := toStyle(onTrackPx)
			offTrackCol := toStyle(offTrackPx)
			offBorderCol := toStyle(offBorderPx)
			offThumbCol := toStyle(offThumbPx)

			if onThumbCol == bg {
				t.Fatalf("OLED ON thumb merged into pure-black canvas %v", bg)
			}
			if cr := theme.ContrastRatio(onThumbCol, bg); cr < 1.8 {
				t.Fatalf("OLED ON thumb vs canvas contrast = %.2f, want >= 1.80", cr)
			}
			if cr := theme.ContrastRatio(onThumbCol, onTrackCol); cr < theme.ContrastNonText {
				t.Fatalf("OLED ON thumb vs track contrast = %.2f, want >= %.2f", cr, theme.ContrastNonText)
			}
			// Track luminance block separation makes ON vs OFF scannable at a glance.
			if cr := theme.ContrastRatio(onTrackCol, offTrackCol); cr < 12.0 {
				t.Fatalf("OLED ON vs OFF track contrast = %.2f, want >= 12.0", cr)
			}
			// OFF outline and thumb remain clearly readable on pure black.
			if cr := theme.ContrastRatio(offBorderCol, bg); cr < theme.ContrastNonText {
				t.Fatalf("OLED OFF track outline vs canvas contrast = %.2f, want >= %.2f", cr, theme.ContrastNonText)
			}
			if cr := theme.ContrastRatio(offThumbCol, offTrackCol); cr < theme.ContrastNonText {
				t.Fatalf("OLED OFF thumb vs track contrast = %.2f, want >= %.2f", cr, theme.ContrastNonText)
			}
			// Disabled track, border, and thumb stay strictly dimmer than active OFF.
			if theme.RelativeLuminance(toStyle(disTrackPx)) >= theme.RelativeLuminance(offTrackCol) {
				t.Fatalf("OLED disabled track %v not dimmer than OFF track %v", disTrackPx, offTrackPx)
			}
			if theme.RelativeLuminance(toStyle(disBorderPx)) >= theme.RelativeLuminance(offBorderCol) {
				t.Fatalf("OLED disabled border %v not dimmer than OFF border %v", disBorderPx, offBorderPx)
			}
			if theme.RelativeLuminance(toStyle(disThumbPx)) >= theme.RelativeLuminance(offThumbCol) {
				t.Fatalf("OLED disabled thumb %v not dimmer than OFF thumb %v", disThumbPx, offThumbPx)
			}
		})
	}
}

func TestSwitchOLEDTrackTransitionsMonotonicallyWithoutFlicker(t *testing.T) {
	on := ui.NewSignal(false)
	h := testkit.New(t, func() {
		tokens := theme.TokensOf()
		ui.Box().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
		).Children(func() {
			toggle.Switch(on, toggle.SwitchOptions{Label: prop.Str("Smooth")})
		})
	}, testkit.WithSize(140, 80), testkit.WithMode(theme.AppearanceBlack))
	tok := h.Tokens().Peek()
	r := h.MustAccessByRole(ui.RoleSwitch, "Smooth").Bounds
	y := int(r.Y + r.H/2)

	on.Set(true)
	h.Frame()

	prevLuma := -1.0
	midSeen := false
	for _, step := range []time.Duration{
		25 * time.Millisecond,
		25 * time.Millisecond,
		25 * time.Millisecond,
		25 * time.Millisecond,
		25 * time.Millisecond,
		35 * time.Millisecond,
		40 * time.Millisecond,
		60 * time.Millisecond,
		80 * time.Millisecond,
		160 * time.Millisecond,
	} {
		h.Advance(step)
		img := h.Image()
		// Sample the exposed track side away from the moving thumb.
		pxLeft := img.RGBAAt(int(r.X+4), y)
		pxRight := img.RGBAAt(int(r.X+r.W-5), y)
		// Once thumb passes midpoint, left is exposed track; before midpoint, right is exposed track.
		lLeft := theme.RelativeLuminance(s.RGB(pxLeft.R, pxLeft.G, pxLeft.B))
		lRight := theme.RelativeLuminance(s.RGB(pxRight.R, pxRight.G, pxRight.B))
		trackLuma := lLeft
		if prevLuma >= 0 && lRight > lLeft && lRight < theme.RelativeLuminance(tok.Selection.ControlFill) {
			// Early frames: thumb starts on left, so right is track.
			if prevLuma < 0.25 {
				trackLuma = lRight
			}
		} else if prevLuma < 0 {
			trackLuma = lRight
		}
		if trackLuma > 0.05 && trackLuma < 0.70 {
			midSeen = true
		}
		if prevLuma >= 0 && trackLuma+0.01 < prevLuma {
			t.Fatalf("OLED track luminance regressed during OFF->ON transition: %.4f -> %.4f", prevLuma, trackLuma)
		}
		prevLuma = trackLuma
	}
	if !midSeen {
		t.Fatal("OLED track jumped immediately to full white without smooth intermediate frames")
	}
	h.Advance(time.Second)
	if testkit.MotionPending(h) {
		t.Fatal("OLED switch kept requesting frames after transition settle")
	}
}
