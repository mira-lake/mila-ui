package composer

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestResolveUsageBorderSpecExactPaletteEquivalence(t *testing.T) {
	// Pin standard OLED unknown-static border to #3D3D3D (tok.Border.Hairline).
	oledTok := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Tokens()
	oledPal := resolveComposerPalette(oledTok, false, theme.Tint{}, theme.Tint{})
	oledUnknown := resolveUsageBorderSpec(&oledTok, oledPal, UsageBorderMonochrome, usageUnknown, false, 0, false, false, false)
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
							pal := resolveComposerPalette(tok, planAmt > 0, theme.TintPercent(planAmt*100), theme.Tint{})
							got := resolveUsageBorderSpec(&tok, pal, st.style, tc.tier, tc.depleted, planAmt, inter.hovered, inter.focused, inter.disabled)

							if isFocus {
								if tc.tier == usageUnknown {
									want := usageSpec{TrackColor: tok.Focus.Ring, TrackWidth: focusW}
									if got != want {
										t.Fatalf("%s/%s/%s/plan=%.1f: got %+v, want %+v", inter.name, tc.name, st.name, planAmt, got, want)
									}
									if app.highContrast {
										if cr := theme.ContrastRatio(got.TrackColor, tok.Surface.Canvas); cr < theme.ContrastNonText {
											t.Fatalf("%s/%s: HC unknown focus track contrast %.2f < 3.0", inter.name, tc.name, cr)
										}
									}
									continue
								}
								if tc.depleted {
									wantTrack := themerecipe.FocusedPerimeterTrack(&tok, tok.Focus.Ring, pal.surface)
									want := usageSpec{
										TrackColor:  wantTrack,
										TrackWidth:  focusW,
										ActiveColor: tok.Focus.Ring,
										ActiveWidth: focusW,
									}
									if got != want {
										t.Fatalf("%s/%s/%s/plan=%.1f: got %+v, want %+v", inter.name, tc.name, st.name, planAmt, got, want)
									}
									if app.stroked && !app.highContrast && got.TrackColor != s.Hex("#9F9F9F") {
										t.Fatalf("OLED depleted focus track = %v, want #9F9F9F", got.TrackColor)
									}
									if app.highContrast {
										if cr := theme.ContrastRatio(got.TrackColor, tok.Surface.Canvas); cr < theme.ContrastNonText {
											t.Fatalf("%s/%s: HC depleted track contrast vs canvas %.2f < 3.0", inter.name, tc.name, cr)
										}
										if cr := theme.ContrastRatio(got.TrackColor, pal.surface); cr < theme.ContrastNonText {
											t.Fatalf("%s/%s: HC depleted track contrast vs surface %.2f < 3.0", inter.name, tc.name, cr)
										}
									}
									continue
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
									if app.stroked || app.highContrast {
										wantActive = tone.Text
									} else {
										wantActive = tone.Mark
									}
								} else {
									wantActive = tok.Focus.Ring
								}
								if planAmt > 0 {
									planArc := pal.plan.Mark
									if app.stroked || app.highContrast {
										planArc = pal.plan.Text
									}
									if planAmt < 1 {
										wantActive = wantActive.MixOklab(planArc, planAmt)
									} else {
										wantActive = planArc
									}
								}
								wantTrack := themerecipe.FocusedPerimeterTrack(&tok, wantActive, pal.surface)
								want := usageSpec{
									TrackColor:  wantTrack,
									TrackWidth:  focusW,
									ActiveColor: wantActive,
									ActiveWidth: focusW,
								}
								if got != want {
									t.Fatalf("%s/%s/%s/plan=%.1f: got %+v, want %+v", inter.name, tc.name, st.name, planAmt, got, want)
								}
								minSegCR := 2.0
								if app.highContrast {
									minSegCR = 1.5
								}
								if segCR := theme.ContrastRatio(got.ActiveColor, got.TrackColor); segCR < minSegCR {
									t.Fatalf("%s/%s/%s/plan=%.1f: active %v vs used %v contrast %.2f < %.1f",
										inter.name, tc.name, st.name, planAmt, got.ActiveColor, got.TrackColor, segCR, minSegCR)
								}
								if theme.ContrastRatio(got.TrackColor, tok.Surface.Canvas) >= theme.ContrastRatio(got.ActiveColor, tok.Surface.Canvas) {
									t.Fatalf("%s/%s/%s/plan=%.1f: used track %v not dimmer than active %v",
										inter.name, tc.name, st.name, planAmt, got.TrackColor, got.ActiveColor)
								}
								if app.highContrast {
									for label, col := range map[string]s.Color{"track": got.TrackColor, "active": got.ActiveColor} {
										if cr := theme.ContrastRatio(col, tok.Surface.Canvas); cr < theme.ContrastNonText {
											t.Fatalf("%s/%s/%s/plan=%.1f: HC %s contrast vs canvas %.2f < 3.0", inter.name, tc.name, st.name, planAmt, label, cr)
										}
										if cr := theme.ContrastRatio(col, pal.surface); cr < theme.ContrastNonText {
											t.Fatalf("%s/%s/%s/plan=%.1f: HC %s contrast vs surface %.2f < 3.0", inter.name, tc.name, st.name, planAmt, label, cr)
										}
									}
								}
								continue
							}

							var wantTrack s.Color
							wantTrackW := theme.BorderWidthBase
							if tc.tier == usageUnknown {
								switch {
								case app.stroked && isHover:
									wantTrack = tok.Border.Subtle
								case app.stroked:
									wantTrack = tok.Border.Hairline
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

							darkElevated := (!app.stroked || app.highContrast) && app.darkCanvas
							baseHover := isHover && (tc.depleted || !app.highContrast || planAmt == 0)
							switch {
							case darkElevated && baseHover:
								wantTrack = tok.Border.Strong
							case darkElevated:
								wantTrack = tok.Border.Control
							case baseHover:
								wantTrack = tok.Border.Subtle
							default:
								wantTrack = tok.Border.Hairline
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
								case app.stroked && baseHover:
									wantActive = tone.Mark.Mix(tok.Text.Primary, 0.14)
								case app.stroked:
									wantActive = tone.Mark
								case baseHover:
									wantActive = tone.Border.Mix(tone.Mark, 0.85)
								default:
									wantActive = tone.Border.Mix(tone.Mark, 0.68)
								}
							} else {
								if darkElevated && !tc.depleted && planAmt == 0 {
									wantTrack = tok.Border.Control
								}
								switch {
								case darkElevated && baseHover:
									wantActive = tok.Border.Strong.Mix(tok.Text.Primary, 0.92)
								case darkElevated:
									wantActive = tok.Border.Strong.Mix(tok.Text.Primary, 0.84)
								case baseHover && app.stroked:
									wantActive = tok.Text.Tertiary
								case baseHover:
									wantActive = tok.Text.Secondary
								default:
									wantActive = tok.Text.Muted
								}
							}

							if planAmt > 0 {
								planArc := pal.plan.Border
								if app.highContrast {
									planArc = pal.plan.Text
									// The depleted OLED hover track is brighter than the plan ink.
									if isHover && app.darkCanvas && planAmt >= 1 && !(app.stroked && tc.depleted) {
										planArc = planArc.MixOklab(tok.Text.Primary, 0.10)
									}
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
								ActiveWidth: theme.BorderWidthBase,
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
