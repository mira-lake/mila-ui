package composer

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestResolveUsageBorderSpecExactPaletteEquivalence(t *testing.T) {
	// Pin standard OLED unknown-static border to #3D3D3D (tok.Border.Hairline).
	oledTok := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Tokens()
	oledPal := resolveComposerPalette(oledTok, false, theme.Tint{}, theme.Tint{})
	oledUnknown := resolveUsageBorderSpec(oledTok, oledPal, UsageBorderMonochrome, usageUnknown, false, 0, false, false, false)
	if want := s.Hex("#3D3D3D"); oledUnknown.TrackColor != want || oledUnknown.TrackColor != oledTok.Border.Hairline {
		t.Fatalf("OLED unknown-static track = %v, want #3D3D3D (%v)", oledUnknown.TrackColor, want)
	}
	if oledUnknown.TrackWidth != theme.BorderWidthBase || oledUnknown.ActiveColor.A != 0 || oledUnknown.ActiveWidth != 0 {
		t.Fatalf("OLED unknown-static spec = %+v, want width 1 and transparent active arc", oledUnknown)
	}

	type appearanceCase struct {
		name         string
		mode         theme.AppearanceMode
		highContrast bool
		stroked      bool
		darkCanvas   bool
	}
	appearances := []appearanceCase{
		{"Light", theme.AppearanceLight, false, false, false},
		{"LightHC", theme.AppearanceLight, true, false, false},
		{"Dark", theme.AppearanceDark, false, false, true},
		{"DarkHC", theme.AppearanceDark, true, false, true},
		{"OLED", theme.AppearanceBlack, false, true, true},
		{"OLEDHC", theme.AppearanceBlack, true, true, true},
	}

	type interactionCase struct {
		name     string
		hovered  bool
		focused  bool
		disabled bool
	}
	interactions := []interactionCase{
		{"rest", false, false, false},
		{"hover", true, false, false},
		{"focus", false, true, false},
		{"disabled", true, true, true},
	}

	tiers := []struct {
		name     string
		tier     usageTier
		depleted bool
	}{
		{"unknown", usageUnknown, false},
		{"normal", usageNormal, false},
		{"warn", usageWarn, false},
		{"danger", usageDanger, false},
		{"depleted", usageDanger, true},
	}

	styles := []struct {
		name  string
		style UsageBorderStyle
	}{
		{"monochrome", UsageBorderMonochrome},
		{"semantic", UsageBorderSemantic},
	}

	planAmounts := []float32{0, 0.5, 1}

	for _, app := range appearances {
		t.Run(app.name, func(t *testing.T) {
			tok := theme.NewAppearance(theme.AppearanceOptions{Mode: app.mode, HighContrast: app.highContrast}).Tokens()
			if tok.Traits.StrokeElevation != app.stroked {
				t.Fatalf("StrokeElevation = %v, want %v", tok.Traits.StrokeElevation, app.stroked)
			}
			if (theme.RelativeLuminance(tok.Surface.Canvas) < 0.5) != app.darkCanvas {
				t.Fatalf("canvas luminance polarity mismatch on %s", app.name)
			}
			pal := resolveComposerPalette(tok, true, theme.TintPercent(100), theme.Tint{})
			focusW := usageBorderFocusedStroke
			if app.highContrast {
				focusW = max(focusW, compactFocusWidth(tok))
			}

			for _, inter := range interactions {
				isHover := !inter.disabled && inter.hovered
				isFocus := !inter.disabled && inter.focused

				for _, tc := range tiers {
					for _, st := range styles {
						for _, planAmt := range planAmounts {
							got := resolveUsageBorderSpec(tok, pal, st.style, tc.tier, tc.depleted, planAmt, inter.hovered, inter.focused, inter.disabled)

							var wantTrack s.Color
							wantTrackW := theme.BorderWidthBase
							if tc.tier == usageUnknown {
								switch {
								case app.stroked && isFocus && app.highContrast:
									wantTrack, wantTrackW = tok.Text.Primary, focusW
								case app.stroked && isFocus:
									wantTrack, wantTrackW = tok.Border.Strong, focusW
								case app.stroked && isHover:
									wantTrack = tok.Border.Subtle
								case app.stroked:
									wantTrack = tok.Border.Hairline
								case isFocus:
									wantTrack, wantTrackW = tok.Border.Control, focusW
								case isHover:
									wantTrack = tok.Border.Control
								default:
									wantTrack = tok.Border.Base
								}
								want := usageSpec{TrackColor: wantTrack, TrackWidth: wantTrackW}
								if got != want {
									t.Fatalf("%s/%s/%s/plan=%.1f: got %+v, want %+v", inter.name, tc.name, st.name, planAmt, got, want)
								}
								continue
							}

							switch {
							case app.stroked && isFocus && tc.depleted && app.highContrast:
								wantTrack, wantTrackW = tok.Text.Primary, focusW
							case app.stroked && isFocus && tc.depleted:
								wantTrack, wantTrackW = tok.Border.Strong, focusW
							case app.stroked && isFocus && app.highContrast:
								wantTrack = tok.Border.Strong
							case app.stroked && isFocus:
								wantTrack = tok.Border.Control
							case app.stroked && isHover && app.highContrast:
								wantTrack = tok.Border.Strong
							case app.stroked && isHover:
								wantTrack = tok.Border.Control
							case app.stroked:
								wantTrack = tok.Border.Control
							case app.darkCanvas && isFocus && tc.depleted:
								wantTrack, wantTrackW = tok.Border.Control, focusW
							case app.darkCanvas && isFocus:
								wantTrack = tok.Border.Strong
							case app.darkCanvas && isHover:
								wantTrack = tok.Border.Strong
							case app.darkCanvas:
								wantTrack = tok.Border.Control
							case isFocus && tc.depleted:
								wantTrack, wantTrackW = tok.Border.Control, focusW
							case isFocus:
								wantTrack = tok.Border.Base
							case isHover:
								wantTrack = tok.Border.Subtle
							default:
								wantTrack = tok.Border.Hairline
							}

							wantActiveW := theme.BorderWidthBase
							if isFocus {
								wantActiveW = focusW
							}

							var wantActive s.Color
							if st.style == UsageBorderSemantic {
								tone := tok.Status.Success
								switch tc.tier {
								case usageWarn:
									tone = tok.Status.Warning
								case usageDanger:
									tone = tok.Status.Danger
								}
								switch {
								case app.stroked && isFocus:
									wantActive = tone.Text
								case app.stroked && isHover:
									wantActive = tone.Mark.Mix(tok.Text.Primary, 0.14)
								case app.stroked:
									wantActive = tone.Mark
								case isFocus:
									wantActive = tone.Mark
								case isHover:
									wantActive = tone.Border.Mix(tone.Mark, 0.85)
								default:
									wantActive = tone.Border.Mix(tone.Mark, 0.68)
								}
							} else {
								switch {
								case app.stroked && isFocus:
									wantActive = tok.Text.Primary
								case app.stroked && isHover:
									wantActive = tok.Border.Strong.Mix(tok.Text.Primary, 0.58)
								case app.stroked:
									wantActive = tok.Border.Strong.Mix(tok.Text.Primary, 0.20)
								case app.darkCanvas && isFocus:
									wantActive = tok.Text.Primary
								case app.darkCanvas && isHover:
									wantActive = tok.Border.Strong.Mix(tok.Text.Primary, 0.52)
								case app.darkCanvas:
									wantActive = tok.Border.Strong.Mix(tok.Text.Primary, 0.25)
								case isFocus:
									wantActive = tok.Border.Strong.Mix(tok.Text.Primary, 0.36)
								case isHover:
									wantActive = tok.Border.Strong
								default:
									wantActive = tok.Border.Control.Mix(tok.Border.Strong, 0.42)
								}
							}

							if planAmt > 0 {
								planArc := pal.plan.Border
								if isFocus {
									planArc = pal.plan.Mark
								} else if isHover {
									planArc = pal.plan.Border.Mix(pal.plan.Mark, 0.65)
								}
								if planAmt < 1 {
									wantActive = wantActive.MixOklab(planArc, planAmt)
								} else {
									wantActive = planArc
								}
							}

							want := usageSpec{
								TrackColor:  wantTrack,
								TrackWidth:  wantTrackW,
								ActiveColor: wantActive,
								ActiveWidth: wantActiveW,
							}
							if got != want {
								t.Fatalf("%s/%s/%s/plan=%.1f: got %+v, want %+v", inter.name, tc.name, st.name, planAmt, got, want)
							}
						}
					}
				}
			}
		})
	}
}
