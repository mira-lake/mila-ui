package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

// --- DesignFoundation-03: Typography, Geometry & Control Alignment ---

func (s *State) foundationScalesSections() []documentReadingSection {
	return []documentReadingSection{
		{ID: "type-ramp", OutlineKey: "foundationNavType", Title: foundationCopy(s.locale, "TypeRampTitle"), Body: func(width float32) {
			ui.Text(liveFoundation("TypeRampMeaning")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
			s.documentExample(documentExampleOptions{
				ID:      "foundation-type-ramp",
				Label:   foundationCopy(s.locale, "TypeRampTitle"),
				Code:    compiledExample("DesignFoundation-03#type-ramp"),
				Preview: func() { foundationTypeRamp() },
			})
		}},
		{ID: "space-radius", OutlineKey: "foundationNavSpacing", Title: foundationCopy(s.locale, "SpaceRadiusTitle"), Body: func(width float32) {
			ui.Text(liveFoundation("SpaceRadiusMeaning")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
			s.documentExample(documentExampleOptions{
				ID:    "foundation-space-radius",
				Label: foundationCopy(s.locale, "SpaceRadiusTitle"),
				Code:  compiledExample("DesignFoundation-03#space-radius"),
				Preview: func() {
					tokens := uitheme.TokensOf()
					spaces := []struct {
						name string
						val  float32
					}{
						{"SpaceHairline", uitheme.SpaceHairline},
						{"SpaceMicro", uitheme.SpaceMicro},
						{"SpaceInline", uitheme.SpaceInline},
						{"SpaceTight", uitheme.SpaceTight},
						{"SpaceControl", uitheme.SpaceControl},
						{"SpaceGroup", uitheme.SpaceGroup},
						{"SpacePanel", uitheme.SpacePanel},
						{"SpaceSection", uitheme.SpaceSection},
						{"SpacePage", uitheme.SpacePage},
					}
					radii := []struct {
						name  string
						value func(uitheme.RadiusTokens) float32
					}{
						{"tok.Radius.Micro", func(r uitheme.RadiusTokens) float32 { return r.Micro }},
						{"tok.Radius.Small", func(r uitheme.RadiusTokens) float32 { return r.Small }},
						{"tok.Radius.Control", func(r uitheme.RadiusTokens) float32 { return r.Control }},
						{"tok.Radius.Card", func(r uitheme.RadiusTokens) float32 { return r.Card }},
						{"tok.Radius.Panel", func(r uitheme.RadiusTokens) float32 { return r.Panel }},
						{"RadiusPill", func(uitheme.RadiusTokens) float32 { return uitheme.RadiusPill }},
					}
					ui.Column().Style(style.Width(style.Fill), style.Gap(uitheme.SpacePanel)).Children(func() {
						ui.Column().Style(style.Width(style.Fill), style.Gap(uitheme.SpaceInline)).Children(func() {
							foundationLiveText(liveFoundation("FullSpacingScaleTitle"), uitheme.TextCaption, foundationTertiary).Style(style.FontWeight(600))
							for _, sp := range spaces {
								ui.Row().Key(sp.name).Style(style.Width(style.Fill), style.Gap(uitheme.SpaceControl), style.Align(style.Center)).Children(func() {
									foundationText(fmt.Sprintf("%s · %g", sp.name, sp.val), uitheme.TextMono, foundationSecondary).Style(style.Width(148))

									ui.Box().Style(style.Width(sp.val*4), style.Height(10), uitheme.Style(func(tok *uitheme.Tokens) style.Attr {
										bar := tok.Action.Primary
										if tok.Mode == uitheme.AppearanceBlack {
											bar = tok.Text.Primary
										}
										return style.Of(style.Radius(tok.Radius.Micro), style.Background(bar))
									}))
								})
							}
						})
						ui.Column().Style(style.Width(style.Fill), style.Gap(uitheme.SpaceTight)).Children(func() {
							foundationLiveText(liveFoundation("RadiiTitle"), uitheme.TextCaption, foundationTertiary).Style(style.FontWeight(600))
							ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(uitheme.SpaceControl)).Children(func() {
								for _, rad := range radii {
									ui.Column().Key(rad.name).Style(style.Gap(uitheme.SpaceMicro), style.Align(style.Start)).Children(func() {
										ui.Box().Style(style.Width(52), style.Height(32), uitheme.Style(func(tok *uitheme.Tokens) style.Attr {
											return style.Of(style.Radius(rad.value(tok.Radius)), style.Background(tok.Surface.Base), style.BorderWidth(uitheme.BorderWidthBase), style.BorderColor(tok.Border.Base))
										}))
										foundationLiveText(func() string { return fmt.Sprintf("%s · %g", rad.name, rad.value(tokens.Get().Radius)) }, uitheme.TextMono, foundationSecondary)
									})
								}
							})
						})
						// Concentric nested radius specimen accounting for outer 1 DIP border.
						ui.Column().Style(style.Width(style.Fill), style.Gap(uitheme.SpaceTight)).Children(func() {
							foundationLiveText(liveFoundation("ConcentricRadiusTitle"), uitheme.TextCaption, foundationTertiary).Style(style.FontWeight(600))
							ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(uitheme.SpaceControl)).Children(func() {
								const pad = uitheme.SpaceHairline
								for _, label := range []string{"Panel", "Card"} {
									outer := func(tok *uitheme.Tokens) float32 {
										if label == "Panel" {
											return tok.Radius.Panel
										}
										return tok.Radius.Card
									}
									inner := func(tok *uitheme.Tokens) float32 {
										return uitheme.NestedRadius(outer(tok), pad+uitheme.BorderWidthBase)
									}
									formula := func() string {
										tok := tokens.Get()
										return fmt.Sprintf("%s %g - (pad %g + border %g) -> %g", label, outer(tok), pad, uitheme.BorderWidthBase, inner(tok))
									}
									ui.Box().Key(label).Style(style.Padding(pad), uitheme.Style(func(tok *uitheme.Tokens) style.Attr {
										return style.Of(style.Radius(outer(tok)), style.Background(tok.Surface.Base), style.BorderWidth(uitheme.BorderWidthBase), style.BorderColor(tok.Border.Base))
									})).Children(func() {
										ui.Box().Style(style.Padding(uitheme.SpaceTight, uitheme.SpaceControl), uitheme.Style(func(tok *uitheme.Tokens) style.Attr {
											return style.Of(style.Radius(inner(tok)), style.Background(tok.Surface.Inset), style.BorderWidth(uitheme.BorderWidthBase), style.BorderColor(tok.Border.Subtle))
										})).Children(func() {
											foundationLiveText(formula, uitheme.TextMono, foundationSecondary)
										})
									})
								}
							})
						})
					})
				},
			})
		}},
		{ID: "elevation-shadows", OutlineKey: "foundationNavShadows", Title: foundationCopy(s.locale, "ElevationShadowsTitle"), Body: func(width float32) {
			ui.Text(liveFoundation("ElevationShadowsMeaning")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
			s.documentExample(documentExampleOptions{
				ID:    "foundation-elevation-shadows",
				Label: foundationCopy(s.locale, "ElevationShadowsTitle"),
				Code:  compiledExample("DesignFoundation-03#elevation-shadows"),
				Preview: func() {
					tokens := uitheme.TokensOf()
					levels := []struct {
						name    string
						resolve func(*uitheme.Tokens) (style.Color, style.Color, uitheme.ShadowSpec)
					}{
						{"Shadow.None", func(t *uitheme.Tokens) (style.Color, style.Color, uitheme.ShadowSpec) {
							return t.Surface.Base, t.Border.Subtle, t.Shadow.None
						}},
						{"Shadow.Subtle", func(t *uitheme.Tokens) (style.Color, style.Color, uitheme.ShadowSpec) {
							return t.Surface.Raised, t.Border.Subtle, t.Shadow.Subtle
						}},
						{"Shadow.Card", func(t *uitheme.Tokens) (style.Color, style.Color, uitheme.ShadowSpec) {
							return t.Surface.Raised, t.Border.Base, t.Shadow.Card
						}},
						{"Shadow.Floating", func(t *uitheme.Tokens) (style.Color, style.Color, uitheme.ShadowSpec) {
							return t.Surface.Overlay, t.Border.Floating, t.Shadow.Floating
						}},
						{"Shadow.Modal", func(t *uitheme.Tokens) (style.Color, style.Color, uitheme.ShadowSpec) {
							return t.Surface.Overlay, t.Border.Floating, t.Shadow.Modal
						}},
					}
					ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(uitheme.SpaceTight)).Children(func() {
						for _, lv := range levels {
							ui.Column().Key(lv.name).Style(style.MinWidth(156), style.Grow(1), style.Padding(uitheme.SpaceControl, uitheme.SpaceTight), style.Gap(uitheme.SpaceMicro),
								uitheme.Style(func(tok *uitheme.Tokens) style.Attr {
									surface, border, shadow := lv.resolve(tok)
									return style.Of(style.Radius(tok.Radius.Card), style.Background(surface), style.BorderWidth(uitheme.BorderWidthBase), style.BorderColor(border), shadow.Attr())
								})).Children(func() {
								foundationText(lv.name, uitheme.TextMono, foundationPrimary)
								foundationLiveText(func() string {
									_, _, shadow := lv.resolve(tokens.Get())
									if shadow.Color.A > 0 {
										return fmt.Sprintf("y:%g blur:%g a:%.2f", shadow.Y, shadow.Blur, float32(shadow.Color.A)/255)
									}
									if lv.name == "Shadow.None" {
										return "y:0 blur:0"
									}
									return "0 (OLED line)"
								}, uitheme.TextMono, foundationTertiary).Style(style.SingleLine(true))
							})
						}
					})
				},
			})
		}},
		{ID: "control-alignment", OutlineKey: "foundationNavControls", Title: foundationCopy(s.locale, "ControlAlignmentTitle"), Body: func(width float32) {
			ui.Text(liveFoundation("ControlAlignmentMeaning")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
			owner := ui.Column().Style(style.Width(style.Fill))
			bench := s.designFoundationDemo().ensureAlignBench()
			owner.Children(func() {
				s.documentExample(documentExampleOptions{
					ID:      "foundation-control-alignment",
					Label:   foundationCopy(s.locale, "ControlAlignmentTitle"),
					Code:    compiledExample("DesignFoundation-03#control-alignment"),
					Preview: func() { foundationControlAlignment(bench) },
				})
			})
		}},
		{ID: "motion-scale", OutlineKey: "foundationNavMotion", Title: foundationCopy(s.locale, "MotionScaleTitle"), Body: func(width float32) {
			ui.Text(liveFoundation("MotionScaleMeaning")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
			s.documentExample(documentExampleOptions{
				ID:    "foundation-motion-scale",
				Label: foundationCopy(s.locale, "MotionScaleTitle"),
				Code:  compiledExample("DesignFoundation-03#motion-scale"),
				Preview: func() {
					items := []struct {
						name    string
						dur     time.Duration
						roleKey string
					}{
						{"DurationInstant", uitheme.DurationInstant, "MotionInstantRole"},
						{"DurationPress", uitheme.DurationPress, "MotionPressRole"},
						{"DurationFast", uitheme.DurationFast, "MotionFastRole"},
						{"DurationNormal", uitheme.DurationNormal, "MotionNormalRole"},
						{"DurationSlow", uitheme.DurationSlow, "MotionSlowRole"},
						{"DurationSpring", uitheme.DurationSpring, "MotionSpringRole"},
						{"DurationRelease", uitheme.DurationRelease, "MotionReleaseRole"},
					}
					bars := ui.Column().Style(style.Width(style.Fill), style.Gap(uitheme.SpaceTight))
					content := s.foundationWidth(bars, width)
					maxBar := ui.NewMemo(func() float32 { return min(float32(180), max(float32(64), content()-110)) })
					bars.Children(func() {
						for _, item := range items {
							ms := item.dur.Milliseconds()
							barW := func() float32 { return max(float32(6), maxBar.Get()*(float32(ms)/450)) }
							ui.Row().Key(item.name).Style(style.Width(style.Fill), style.Wrap(true), style.Padding(uitheme.SpaceTight, uitheme.SpaceControl), style.Gap(uitheme.SpaceTight), style.Align(style.Center), style.Justify(style.SpaceBetween), foundationPanel()).Children(func() {
								ui.Row().Style(style.Wrap(true), style.Gap(uitheme.SpaceTight), style.Align(style.Center)).Children(func() {
									foundationText(fmt.Sprintf("%s · %dms", item.name, ms), uitheme.TextMono, foundationPrimary).Style(style.MinWidth(156))

									ui.Box().Style(style.Width(barW), style.Height(8), style.Radius(uitheme.RadiusPill), style.Background(uitheme.Color(func(tok *uitheme.Tokens) style.Color { return tok.Action.Primary })))
								})
								foundationLiveText(liveFoundation(item.roleKey), uitheme.TextCaption, foundationSecondary)
							})
						}
					})
				},
			})
		}},
	}
}

type foundationAlignBench struct {
	smallText, mediumText, largeText *ui.Signal[string]
	smallSeg, mediumSeg, largeSeg    *ui.Signal[string]
	selections                       [3]foundationInputSelection
}

func foundationTypeRamp() {
	c := ui.Current()
	tokens := uitheme.TokensOf()
	ramp := []struct {
		name      string
		role      uitheme.TextRole
		sampleKey string
		sample    string
	}{
		{"TextDisplay", uitheme.TextDisplay, "RampSampleDisplay", ""},
		{"TextTitle", uitheme.TextTitle, "RampSampleTitle", ""},
		{"TextHeading", uitheme.TextHeading, "RampSampleHeading", ""},
		{"TextSection", uitheme.TextSection, "RampSampleSection", ""},
		{"TextSubheading", uitheme.TextSubheading, "RampSampleSubheading", ""},
		{"TextReading", uitheme.TextReading, "RampSampleReading", ""},
		{"TextBody", uitheme.TextBody, "RampSampleBody", ""},
		{"TextLabel", uitheme.TextLabel, "RampSampleLabel", ""},
		{"TextCaption", uitheme.TextCaption, "RampSampleCaption", ""},
		{"TextCode", uitheme.TextCode, "", "tok := app.Tokens()"},
		{"TextMono", uitheme.TextMono, "", ""},
	}
	ui.Column().Style(style.Width(style.Fill), style.Gap(uitheme.SpaceTight)).Children(func() {
		// Typeface specimen banner
		ui.Column().Style(style.Width(style.Fill), style.Padding(uitheme.SpaceControl), style.Gap(uitheme.SpaceMicro), foundationInset()).Children(func() {
			foundationLiveText(func() string {
				switch family := tokens.Get().Typography.UIFont; family {
				case "":
					return i18n.TextFor(c.Locale(), "appearanceFontSystem", nil)
				case galleryfont.Family:
					return "Geist + Noto Sans SC"
				default:
					return family
				}
			}, uitheme.TextMono, foundationTertiary)
			foundationText("Aa 永 0123456789", uitheme.TextTitle, foundationPrimary)
			foundationText("ABCDEFGHIJKLMNOPQRSTUVWXYZ  abcdefghijklmnopqrstuvwxyz  0123456789", uitheme.TextCaption, foundationSecondary)
		})
		for _, item := range ramp {
			ui.Column().Key(item.name).Style(style.Width(style.Fill), style.Padding(uitheme.SpaceTight, uitheme.SpaceControl), style.Gap(uitheme.SpaceMicro), foundationPanel()).Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Justify(style.SpaceBetween), style.Align(style.Center)).Children(func() {
					foundationText("theme."+item.name, uitheme.TextMono, foundationBrand)
					foundationLiveText(func() string {
						spec := tokens.Get().Typography.Style(item.role)
						text := fmt.Sprintf("%g DIP · lh %g · w%d", spec.Size, spec.LineHeight, spec.Weight)
						if spec.Font != "" {
							text += " · " + spec.Font
						}
						return text
					}, uitheme.TextMono, foundationTertiary)
				})
				foundationLiveText(func() string {
					tok := tokens.Get()
					if item.role == uitheme.TextMono {
						warning := tok.Status.Warning
						bg := uitheme.Composite(warning.Surface, tok.Surface.Base)
						ratio := uitheme.ContrastRatio(warning.Text, bg)
						return fmt.Sprintf("Status.Warning.Text · %s · %.1f:1 %s", uitheme.FormatHex(warning.Text), ratio, uitheme.ContrastGradeFor(ratio, uitheme.ContrastRequireText))
					}
					sample := item.sample
					if item.sampleKey != "" {
						sample = foundationCopy(c.Locale(), item.sampleKey)
					}
					spec := tok.Typography.Style(item.role)
					if spec.Font == "" {
						return fmt.Sprintf("%g · %s", spec.Size, sample)
					}
					return sample
				}, item.role, foundationPrimary)
			})
		}
	})
}

func foundationControlAlignment(bench *foundationAlignBench) {
	c := ui.Current()
	rows := []struct {
		id       string
		token    string
		height   float32
		size     button.Size
		text     *ui.Signal[string]
		seg      *ui.Signal[string]
		segItems func(locale string) []segmented.SegmentOption
	}{
		{
			"small", "ControlHeightSmall", uitheme.ControlHeightSmall, button.Small,
			bench.smallText, bench.smallSeg,
			func(string) []segmented.SegmentOption {
				return []segmented.SegmentOption{{ID: "day", Label: "A"}, {ID: "night", Label: "B"}}
			},
		},
		{
			"medium", "ControlHeightMedium", uitheme.ControlHeightMedium, button.Medium,
			bench.mediumText, bench.mediumSeg,
			func(locale string) []segmented.SegmentOption {
				return []segmented.SegmentOption{
					{ID: "light", Label: galleryText(locale, "foundationAlignLight")},
					{ID: "dark", Label: galleryText(locale, "foundationAlignDark")},
				}
			},
		},
		{
			"large", "ControlHeightLarge", uitheme.ControlHeightLarge, button.Large,
			bench.largeText, bench.largeSeg,
			func(locale string) []segmented.SegmentOption {
				return []segmented.SegmentOption{
					{ID: "std", Label: galleryText(locale, "foundationAlignStandard")},
					{ID: "oled", Label: "OLED"},
				}
			},
		},
	}
	ui.Column().Style(style.Width(style.Fill), style.Gap(uitheme.SpaceGroup)).Children(func() {
		for i, r := range rows {
			rowLabel := liveGallery("foundationControlAlignRow", map[string]any{
				"token":  r.token,
				"height": fmt.Sprintf("%g", r.height),
			})
			ui.Column().Key(r.id).Style(style.Width(style.Fill), style.Gap(uitheme.SpaceInline)).Children(func() {
				foundationLiveText(rowLabel, uitheme.TextMono, foundationTertiary)
				ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(uitheme.SpaceTight), style.Align(style.Center)).Children(func() {
					button.Button(liveFoundation("MainAction"), button.Options{
						Style: button.Style{Variant: button.Primary, Size: r.size},
						Icon:  icons.Check,
					}).Key("btn")
					button.Button(liveFoundation("RegularAction"), button.Options{
						Style: button.Style{Variant: button.Neutral, Size: r.size},
					}).Key("neutral")
					ui.Box().Style(style.Width(168)).Children(func() {
						field := input.Input(r.text, input.Options{
							Label: prop.Str(r.id),
							Size:  r.size,
						})
						field.Key("input")
						bench.selections[i].bind(field, r.text)
					})
					galleryReduced(true, func() {
						segmented.Segmented(r.seg, func() []segmented.SegmentOption {
							return r.segItems(c.Locale())
						}, segmented.Options{
							Label: prop.Str(r.id),
							Size:  r.size,
						}).Key("seg")
					})
				})
			})
		}
	})
}
