package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/segmented"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

// --- DesignFoundation-03: Typography, Geometry & Control Alignment ---

func (s *State) foundationScalesSections() []documentSection {
	return []documentSection{
		{ID: "type-ramp", Title: foundationCopy(s.locale, "TypeRampTitle"), Body: func(c *ui.Context, width float32) {
			uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "TypeRampMeaning")), uitheme.TextBody)
			s.documentExample(c, documentExampleOptions{
				ID:    "foundation-type-ramp",
				Label: foundationCopy(c.Locale(), "TypeRampTitle"),
				Code:  foundationTypeRampCode,
				Preview: func() {
					tok := s.Appearance.Tokens()
					warnBg := uitheme.Composite(tok.Status.Warning.Surface, tok.Surface.Base)
					warnRatio := uitheme.ContrastRatio(tok.Status.Warning.Text, warnBg)
					liveMonoSample := fmt.Sprintf("Status.Warning.Text · %s · %.1f:1 %s",
						uitheme.FormatHex(tok.Status.Warning.Text), warnRatio,
						uitheme.ContrastGradeFor(warnRatio, uitheme.ContrastRequireText))
					ramp := []struct {
						name   string
						style  uitheme.TextStyle
						sample string
					}{
						{"TextDisplay", tok.Typography.Style(uitheme.TextDisplay), foundationCopy(c.Locale(), "RampSampleDisplay")},
						{"TextTitle", tok.Typography.Style(uitheme.TextTitle), foundationCopy(c.Locale(), "RampSampleTitle")},
						{"TextHeading", tok.Typography.Style(uitheme.TextHeading), foundationCopy(c.Locale(), "RampSampleHeading")},
						{"TextSection", tok.Typography.Style(uitheme.TextSection), foundationCopy(c.Locale(), "RampSampleSection")},
						{"TextSubheading", tok.Typography.Style(uitheme.TextSubheading), foundationCopy(c.Locale(), "RampSampleSubheading")},
						{"TextReading", tok.Typography.Style(uitheme.TextReading), foundationCopy(c.Locale(), "RampSampleReading")},
						{"TextBody", tok.Typography.Style(uitheme.TextBody), foundationCopy(c.Locale(), "RampSampleBody")},
						{"TextLabel", tok.Typography.Style(uitheme.TextLabel), foundationCopy(c.Locale(), "RampSampleLabel")},
						{"TextCaption", tok.Typography.Style(uitheme.TextCaption), foundationCopy(c.Locale(), "RampSampleCaption")},
						{"TextCode", tok.Typography.Style(uitheme.TextCode), "tok := app.Tokens()"},
						{"TextMono", tok.Typography.Style(uitheme.TextMono), liveMonoSample},
					}
					ui.Column(c).FillWidth().Gap(uitheme.SpaceTight).Children(func() {
						// Typeface specimen banner
						tok.ApplyInset(ui.Column(c).FillWidth().Padding(uitheme.SpaceControl).Gap(uitheme.SpaceMicro)).Children(func() {
							tok.Typography.Apply(ui.Text(c, "Geist + Noto Sans SC"), uitheme.TextMono).TextColor(tok.Text.Tertiary)
							tok.Typography.Apply(ui.Text(c, "Aa 永 0123456789"), uitheme.TextTitle).TextColor(tok.Text.Primary)
							tok.Typography.Apply(ui.Text(c, "ABCDEFGHIJKLMNOPQRSTUVWXYZ  abcdefghijklmnopqrstuvwxyz  0123456789"), uitheme.TextCaption).TextColor(tok.Text.Secondary)
						})
						for _, item := range ramp {
							c.Key(item.name)
							tok.ApplyPanel(ui.Column(c).FillWidth().Padding(uitheme.SpaceTight, uitheme.SpaceControl).Gap(uitheme.SpaceMicro)).Children(func() {
								ui.Row(c).FillWidth().Wrap().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
									tok.Typography.Apply(ui.Text(c, "theme."+item.name), uitheme.TextMono).TextColor(tok.Brand.Text)
									specText := fmt.Sprintf("%g DIP · lh %g · w%d", item.style.Size, item.style.LineHeight, item.style.Weight)
									if item.style.Font != "" {
										specText += " · " + item.style.Font
									}
									tok.Typography.Apply(ui.Text(c, specText), uitheme.TextMono).TextColor(tok.Text.Tertiary)
								})
								sampleText := item.sample
								if item.style.Font == "" {
									sampleText = fmt.Sprintf("%g · %s", item.style.Size, item.sample)
								}
								tok.Typography.ApplyStyle(ui.Text(c, sampleText), item.style).TextColor(tok.Text.Primary)
							})
						}
					})
				},
			})
		}},
		{ID: "space-radius", Title: foundationCopy(s.locale, "SpaceRadiusTitle"), Body: func(c *ui.Context, width float32) {
			uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "SpaceRadiusMeaning")), uitheme.TextBody)
			s.documentExample(c, documentExampleOptions{
				ID:    "foundation-space-radius",
				Label: foundationCopy(c.Locale(), "SpaceRadiusTitle"),
				Code:  foundationSpaceRadiusCode,
				Preview: func() {
					tok := s.Appearance.Tokens()
					barColor := tok.Action.Primary
					if tok.Mode == uitheme.AppearanceBlack {
						barColor = tok.Text.Primary
					}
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
						name string
						val  float32
					}{
						{"tok.Radius.Micro", tok.Radius.Micro},
						{"tok.Radius.Small", tok.Radius.Small},
						{"tok.Radius.Control", tok.Radius.Control},
						{"tok.Radius.Card", tok.Radius.Card},
						{"tok.Radius.Panel", tok.Radius.Panel},
						{"RadiusPill", uitheme.RadiusPill},
					}
					ui.Column(c).FillWidth().Gap(uitheme.SpacePanel).Children(func() {
						ui.Column(c).FillWidth().Gap(uitheme.SpaceInline).Children(func() {
							tok.Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "FullSpacingScaleTitle")), uitheme.TextCaption).FontWeight(600).TextColor(tok.Text.Tertiary)
							for _, sp := range spaces {
								c.Key(sp.name)
								ui.Row(c).FillWidth().Gap(uitheme.SpaceControl).AlignItems(ui.Center).Children(func() {
									tok.Typography.Apply(ui.Text(c, fmt.Sprintf("%s · %g", sp.name, sp.val)), uitheme.TextMono).TextColor(tok.Text.Secondary).Width(148)
									ui.Box(c).Width(sp.val * 4).Height(10).Radius(uitheme.TokensOf(c).Radius.Micro).Background(barColor)
								})
							}
						})
						ui.Column(c).FillWidth().Gap(uitheme.SpaceTight).Children(func() {
							tok.Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "RadiiTitle")), uitheme.TextCaption).FontWeight(600).TextColor(tok.Text.Tertiary)
							ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceControl).Children(func() {
								for _, rad := range radii {
									c.Key(rad.name)
									ui.Column(c).Gap(uitheme.SpaceMicro).AlignItems(ui.Start).Children(func() {
										ui.Box(c).Size(52, 32).Radius(rad.val).Background(tok.Surface.Base).Border(uitheme.BorderWidthBase, tok.Border.Base)
										tok.Typography.Apply(ui.Text(c, fmt.Sprintf("%s · %g", rad.name, rad.val)), uitheme.TextMono).TextColor(tok.Text.Secondary)
									})
								}
							})
						})
						// Concentric nested radius specimen accounting for outer 1 DIP border.
						ui.Column(c).FillWidth().Gap(uitheme.SpaceTight).Children(func() {
							tok.Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "ConcentricRadiusTitle")), uitheme.TextCaption).FontWeight(600).TextColor(tok.Text.Tertiary)
							ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceControl).Children(func() {
								pairs := []struct {
									label      string
									outer, pad float32
								}{
									{"Panel", tok.Radius.Panel, uitheme.SpaceHairline},
									{"Card", tok.Radius.Card, uitheme.SpaceHairline},
								}
								for _, p := range pairs {
									c.Key(p.label)
									inner := uitheme.NestedRadius(p.outer, p.pad+uitheme.BorderWidthBase)
									formula := fmt.Sprintf("%s %g - (pad %g + border %g) -> %g", p.label, p.outer, p.pad, uitheme.BorderWidthBase, inner)
									ui.Box(c).Padding(p.pad).Radius(p.outer).Background(tok.Surface.Base).Border(uitheme.BorderWidthBase, tok.Border.Base).Children(func() {
										ui.Box(c).Padding(uitheme.SpaceTight, uitheme.SpaceControl).Radius(inner).Background(tok.Surface.Inset).Border(uitheme.BorderWidthBase, tok.Border.Subtle).Children(func() {
											tok.Typography.Apply(ui.Text(c, formula), uitheme.TextMono).TextColor(tok.Text.Secondary)
										})
									})
								}
							})
						})
					})
				},
			})
		}},
		{ID: "elevation-shadows", Title: foundationCopy(s.locale, "ElevationShadowsTitle"), Body: func(c *ui.Context, width float32) {
			uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "ElevationShadowsMeaning")), uitheme.TextBody)
			s.documentExample(c, documentExampleOptions{
				ID:    "foundation-elevation-shadows",
				Label: foundationCopy(c.Locale(), "ElevationShadowsTitle"),
				Code:  foundationElevationShadowsCode,
				Preview: func() {
					tok := s.Appearance.Tokens()
					levels := []struct {
						name    string
						surface ui.Color
						border  ui.Color
						shadow  uitheme.ShadowSpec
					}{
						{"Shadow.None", tok.Surface.Base, tok.Border.Subtle, tok.Shadow.None},
						{"Shadow.Subtle", tok.Surface.Raised, tok.Border.Subtle, tok.Shadow.Subtle},
						{"Shadow.Card", tok.Surface.Raised, tok.Border.Base, tok.Shadow.Card},
						{"Shadow.Floating", tok.Surface.Overlay, tok.Border.Floating, tok.Shadow.Floating},
						{"Shadow.Modal", tok.Surface.Overlay, tok.Border.Floating, tok.Shadow.Modal},
					}
					ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceGroup).Children(func() {
						for _, lv := range levels {
							c.Key(lv.name)
							spec := "0 (OLED line)"
							if lv.shadow.Color.A > 0 {
								spec = fmt.Sprintf("y:%g blur:%g a:%.2f", lv.shadow.Y, lv.shadow.Blur, float32(lv.shadow.Color.A)/255.0)
							} else if lv.name == "Shadow.None" {
								spec = "y:0 blur:0"
							}
							card := ui.Column(c).MinWidth(148).Grow(1).Padding(uitheme.SpaceControl).Gap(uitheme.SpaceMicro).
								Radius(uitheme.TokensOf(c).Radius.Card).Background(lv.surface).Border(uitheme.BorderWidthBase, lv.border)
							lv.shadow.Apply(card).Children(func() {
								tok.Typography.Apply(ui.Text(c, lv.name), uitheme.TextMono).TextColor(tok.Text.Primary)
								tok.Typography.Apply(ui.Text(c, spec), uitheme.TextMono).TextColor(tok.Text.Tertiary)
							})
						}
					})
				},
			})
		}},
		{ID: "control-alignment", Title: foundationCopy(s.locale, "ControlAlignmentTitle"), Body: func(c *ui.Context, width float32) {
			uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "ControlAlignmentMeaning")), uitheme.TextBody)
			owner := ui.Column(c).FillWidth()
			bench := ui.Local(owner, "foundation-align-bench", func() foundationAlignBench {
				return foundationAlignBench{
					smallText:  "tokens.go",
					mediumText: "ui/theme",
					largeText:  "Mila UI",
					smallSeg:   "day",
					mediumSeg:  "dark",
					largeSeg:   "oled",
				}
			})
			owner.Children(func() {
				s.documentExample(c, documentExampleOptions{
					ID:    "foundation-control-alignment",
					Label: foundationCopy(c.Locale(), "ControlAlignmentTitle"),
					Code:  foundationControlAlignmentCode,
					Preview: func() {
						tok := s.Appearance.Tokens()
						rows := []struct {
							id       string
							token    string
							height   float32
							size     button.Size
							text     *string
							seg      *string
							segItems []segmented.SegmentOption
						}{
							{
								"small", "ControlHeightSmall", uitheme.ControlHeightSmall, button.Small,
								&bench.smallText, &bench.smallSeg,
								[]segmented.SegmentOption{{ID: "day", Label: "A"}, {ID: "night", Label: "B"}},
							},
							{
								"medium", "ControlHeightMedium", uitheme.ControlHeightMedium, button.Medium,
								&bench.mediumText, &bench.mediumSeg,
								[]segmented.SegmentOption{{ID: "light", Label: "Light"}, {ID: "dark", Label: "Dark"}},
							},
							{
								"large", "ControlHeightLarge", uitheme.ControlHeightLarge, button.Large,
								&bench.largeText, &bench.largeSeg,
								[]segmented.SegmentOption{{ID: "std", Label: "Std"}, {ID: "oled", Label: "OLED"}},
							},
						}
						ui.Column(c).FillWidth().Gap(uitheme.SpaceGroup).Children(func() {
							for _, r := range rows {
								c.Key(r.id)
								rowLabel := galleryText(c.Locale(), "foundationControlAlignRow", map[string]any{
									"token":  r.token,
									"height": fmt.Sprintf("%g", r.height),
								})
								ui.Column(c).FillWidth().Gap(uitheme.SpaceInline).Children(func() {
									tok.Typography.Apply(ui.Text(c, rowLabel), uitheme.TextMono).TextColor(tok.Text.Tertiary)
									ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceTight).AlignItems(ui.Center).Children(func() {
										c.Key("btn")
										button.Button(c, foundationCopy(c.Locale(), "MainAction"), button.Options{
											Style: button.Style{Variant: button.Primary, Size: r.size},
											Icon:  icons.Check(),
										})
										c.Key("neutral")
										button.Button(c, foundationCopy(c.Locale(), "RegularAction"), button.Options{
											Style: button.Style{Variant: button.Neutral, Size: r.size},
										})
										ui.Box(c).Width(168).Children(func() {
											c.Key("input")
											input.Input(c, r.text, input.Options{
												Label: r.id,
												Size:  r.size,
											})
										})
										c.Key("seg")
										segmented.Segmented(c, r.seg, r.segItems, segmented.Options{
											Label:        r.id,
											Size:         r.size,
											ReduceMotion: true,
										})
									})
								})
							}
						})
					},
				})
			})
		}},
		{ID: "motion-scale", Title: foundationCopy(s.locale, "MotionScaleTitle"), Body: func(c *ui.Context, width float32) {
			uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "MotionScaleMeaning")), uitheme.TextBody)
			s.documentExample(c, documentExampleOptions{
				ID:    "foundation-motion-scale",
				Label: foundationCopy(c.Locale(), "MotionScaleTitle"),
				Code:  foundationMotionScaleCode,
				Preview: func() {
					tok := s.Appearance.Tokens()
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
					// Clamp bar width cleanly to viewport so narrow 390 DIP screens never clip.
					maxBar := min(float32(180), max(float32(64), width-110))
					ui.Column(c).FillWidth().Gap(uitheme.SpaceTight).Children(func() {
						for _, item := range items {
							c.Key(item.name)
							ms := item.dur.Milliseconds()
							barW := maxBar * (float32(ms) / 450.0)
							if barW < 6 {
								barW = 6
							}
							tok.ApplyPanel(ui.Row(c).FillWidth().Wrap().Padding(uitheme.SpaceTight, uitheme.SpaceControl).Gap(uitheme.SpaceTight).AlignItems(ui.Center).Justify(ui.SpaceBetween)).Children(func() {
								ui.Row(c).Wrap().Gap(uitheme.SpaceTight).AlignItems(ui.Center).Children(func() {
									tok.Typography.Apply(ui.Text(c, fmt.Sprintf("%s · %dms", item.name, ms)), uitheme.TextMono).TextColor(tok.Text.Primary).MinWidth(156)
									ui.Box(c).Width(barW).Height(8).Radius(uitheme.RadiusPill).Background(tok.Action.Primary)
								})
								tok.Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), item.roleKey)), uitheme.TextCaption).TextColor(tok.Text.Secondary)
							})
						}
					})
				},
			})
		}},
	}
}

type foundationAlignBench struct {
	smallText, mediumText, largeText string
	smallSeg, mediumSeg, largeSeg    string
}

const foundationTypeRampCode = `theme.TokensOf(c).Typography.Apply(ui.Text(c, "Page title"),theme.TextTitle)
theme.TokensOf(c).Typography.Apply(ui.Text(c, "Subsection heading"),theme.TextHeading)
theme.TokensOf(c).Typography.Apply(ui.Text(c, "Section heading"),theme.TextSection)
theme.TokensOf(c).Typography.Apply(ui.Text(c, "Explanatory copy with 1.6 line height."),theme.TextBody)
theme.TokensOf(c).Typography.Apply(ui.Text(c, "tok.Surface.Canvas"),theme.TextMono)`

const foundationSpaceRadiusCode = `inner := theme.NestedRadius(theme.TokensOf(c).Radius.Panel, theme.SpaceHairline+theme.BorderWidthBase) // 3 DIP
ui.Column(c).Gap(theme.SpaceTight).Padding(theme.SpaceMicro).Border(theme.BorderWidthBase, tok.Border.Base).Radius(theme.TokensOf(c).Radius.Panel).Children(func() {
    ui.Box(c).Height(theme.ControlHeightSmall).Radius(inner)
    ui.Box(c).Height(theme.ControlHeightCompact).Radius(theme.RadiusPill)
})`

const foundationElevationShadowsCode = `tok := theme.TokensFor(c.Theme())
tok.Shadow.Card.Apply(ui.Box(c).Background(tok.Surface.Raised).Border(theme.BorderWidthBase, tok.Border.Base).Radius(theme.TokensOf(c).Radius.Card))
tok.Shadow.Modal.Apply(ui.Box(c).Background(tok.Surface.Overlay).Border(theme.BorderWidthBase, tok.Border.Floating).Radius(theme.TokensOf(c).Radius.Panel))`

const foundationControlAlignmentCode = `// Buttons, inputs and segmented inner items share theme.ControlHeightSmall/Medium/Large.
ui.Row(c).Gap(theme.SpaceTight).AlignItems(ui.Center).Children(func() {
    button.Button(c, "Apply", button.Options{Style: button.Style{Variant: button.Primary, Size: button.Medium}})
    input.Input(c, &query, input.Options{Label: "Filter", Size: button.Medium})
    segmented.Segmented(c, &mode, options, segmented.Options{Label: "Mode", Size: button.Medium})
})`

const foundationMotionScaleCode = `// Honor system ReduceMotion by snapping to theme.DurationInstant.
duration := theme.DurationNormal
if reduceMotion {
    duration = theme.DurationInstant
}
_ = duration`
