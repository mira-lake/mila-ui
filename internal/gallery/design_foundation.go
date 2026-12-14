package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	uimarkdown "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

func foundationCopy(locale, key string) string { return galleryText(locale, "foundation"+key) }

func foundationColorHex(col style.Color) string { return uitheme.FormatHex(col) }

func foundationContrastRatio(fg, bg style.Color) float64 { return uitheme.ContrastRatio(fg, bg) }

func foundationContrastLabel(ratio float64) string {
	grade := uitheme.ContrastGrade(ratio)
	if grade == "Fail" {
		return fmt.Sprintf("%.1f:1", ratio)
	}
	return fmt.Sprintf("%.1f:1 · %s", ratio, grade)
}

type foundationTokenSwatch struct {
	key, token string
	color      func(*uitheme.Tokens) style.Color
	ring       bool
}

func foundationSwatchCard(item foundationTokenSwatch, copyToken func(string)) {
	tokens := uitheme.TokensOf()
	hex := ui.NewMemo(func() string { return foundationColorHex(item.color(tokens.Get())) })
	label := foundationCopy(ui.Current().Locale(), item.key)
	value := func() string { return item.token + " (" + hex.Get() + ")" }
	button.Button(func() string { return label + " " + item.token + " " + hex.Get() }, button.Options{
		Style: button.Style{Variant: button.Quiet},
		Content: func() {
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(uitheme.SpaceInline), style.Align(style.Start)).Children(func() {
				ui.Box().Style(style.Width(style.Fill), style.Height(24), uitheme.Style(func(tok *uitheme.Tokens) style.Attr {
					bg, edge, w := item.color(tok), tok.Border.Control, uitheme.BorderWidthBase
					if item.ring {
						bg, edge, w = tok.Native.Background, bg, uitheme.BorderWidthStrong
					}
					return style.Of(style.Radius(max(float32(2), tok.Radius.Control-2)), style.Background(bg), style.BorderWidth(w), style.BorderColor(edge))
				}))
				ui.Text(label).Style(uitheme.TextRoleStyle(uitheme.TextCaption), style.FontWeight(style.Medium), style.TextColor(style.Palette.Text), style.SingleLine(true))
				foundationText(item.token, uitheme.TextMono, foundationSecondary).Style(style.SingleLine(true))
				ui.Text(hex).Style(uitheme.TextRoleStyle(uitheme.TextMono), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
			})
		},
	}).Key(item.key).Style(style.Height(style.Auto), style.MinWidth(0), style.Padding(10, 12), foundationCopyFace(true)).
		Tooltip(value).OnClick(func() { copyToken(value()) })
}

func foundationCopyFace(swatch bool) style.Attr {
	return uitheme.Style(func(tok *uitheme.Tokens) style.Attr {
		edge := tok.Border.Subtle
		if swatch {
			edge = tok.Native.Border
			if tok.Mode != uitheme.AppearanceBlack {
				edge = edge.Alpha(.7)
			}
		}
		return style.Of(style.Radius(tok.Radius.Control), style.Background(tok.Surface.Canvas),
			style.BorderWidth(uitheme.BorderWidthBase), style.BorderColor(edge),
			style.Hover(style.Background(tok.Surface.Hover), style.BorderColor(edge)),
			style.Pressed(style.Background(tok.Surface.Canvas), style.BorderColor(edge)))
	})
}

// The module adds its own responsive padding inside the document measure.
// Read the full-width section there, using Body's width until first layout.
func (s *State) foundationWidth(section ui.Element, initial float32) func() float32 {
	if !s.Browser.ModuleStageOnly {
		return s.previewWidth(initial)
	}
	size := section.Size()
	return ui.NewMemo(func() float32 {
		if w := size.Get().Width; w > 0 {
			return w
		}
		return initial
	}).Get
}

func foundationSwatches(width func() float32, items []foundationTokenSwatch, copyToken func(string)) {
	tracks := func() style.TrackList {
		w := width()
		columns := 3
		if w < 360 {
			columns = 1
		} else if w < 540 {
			columns = 2
		}
		return style.Repeat(columns, style.Fr(1))
	}
	ui.Box().Style(style.Width(style.Fill), style.Columns(tracks), style.Gap(10)).Children(func() {
		for _, item := range items {
			foundationSwatchCard(item, copyToken)
		}
	})
}

func (s *State) designFoundationSections() []documentReadingSection {
	return []documentReadingSection{
		{ID: "surfaces", Title: foundationCopy(s.locale, "Surfaces"), Body: func(width float32) {
			locale := ui.Current().Locale()
			ui.Text(foundationCopy(locale, "SurfacesMeaning")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
			ui.Column().Style(style.Width(style.Fill), style.Padding(14, 16), style.Gap(uitheme.SpaceInline),
				paintutil.ControlRadius(uitheme.TokensOf()),
				style.Background(style.Palette.Background), style.BorderWidth(uitheme.BorderWidthBase), style.BorderColor(style.Palette.Border)).Children(func() {
				ui.Text(foundationCopy(locale, "OLEDContractTitle")).Style(uitheme.TextRoleStyle(uitheme.TextBody), style.FontWeight(style.Semibold), style.TextColor(style.Palette.Text))
				for _, ruleKey := range []string{"OLEDRuleCanvas", "OLEDRuleLines", "OLEDRuleSelection", "OLEDRuleActions", "OLEDRuleInverse"} {
					foundationText("• "+foundationCopy(locale, ruleKey), uitheme.TextCaption, foundationSecondary).Key(ruleKey)
				}
			})
			copyToken, feedback := foundationClipboard(locale, false)
			options := s.foundationOptions()
			section := ui.Column().Style(style.Width(style.Fill))
			section.Children(func() {
				s.documentExample(documentExampleOptions{ID: "foundation-surfaces", Label: foundationCopy(locale, "Surfaces"), Code: foundationSurfaceCode,
					Preview: func() {
						ui.Column().Style(style.Width(style.Fill), style.Gap(20)).Children(func() {
							foundationSurfaceSpecimen(locale)
							foundationSwatches(s.foundationWidth(section, width), []foundationTokenSwatch{
								{"TokenBackground", "t.Background", func(tok *uitheme.Tokens) style.Color { return tok.Native.Background }, false},
								{"TokenSurface", "t.Surface", func(tok *uitheme.Tokens) style.Color { return tok.Native.Surface }, false},
								{"TokenSurfaceHover", "t.SurfaceHover", func(tok *uitheme.Tokens) style.Color { return tok.Native.SurfaceHover }, false},
								{"TokenSurfacePressed", "t.SurfacePressed", func(tok *uitheme.Tokens) style.Color { return tok.Native.SurfacePressed }, false},
								{"TokenInset", "tok.Surface.Inset", func(tok *uitheme.Tokens) style.Color { return tok.Surface.Inset }, false},
								{"TokenOverlay", "tok.Surface.Overlay", func(tok *uitheme.Tokens) style.Color { return tok.Surface.Overlay }, false},
								{"TokenBorder", "t.Border", func(tok *uitheme.Tokens) style.Color { return tok.Native.Border }, true},
								{"TokenFloatingBorder", "tok.Border.Floating", func(tok *uitheme.Tokens) style.Color { return tok.Border.Floating }, true},
								{"TokenFocus", "tok.Focus.Ring", func(tok *uitheme.Tokens) style.Color { return tok.Focus.Ring }, true},
								{"TokenSelection", "t.Selection", func(tok *uitheme.Tokens) style.Color { return tok.Native.Selection }, false},
								{"TokenInverse", "tok.Surface.Inverse", func(tok *uitheme.Tokens) style.Color { return tok.Surface.Inverse }, false},
							}, copyToken)
						})
					},
					Settings: func() {
						ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(uitheme.SpaceControl), style.Align(style.Center)).Children(func() {
							foundationContrastToggle(locale, "HighContrast", func() bool { return options.Get().HighContrast }, s.setHighContrast).Key("foundation-high-contrast")
							ui.Text(foundationCopy(locale, "HighContrastHint")).Style(uitheme.TextRoleStyle(uitheme.TextCaption), style.TextColor(style.Palette.TextMuted))
						})
					},
					Feedback: feedback,
				})
			})
		}},
		{ID: "colors", Title: foundationCopy(s.locale, "Colors"), Body: func(width float32) {
			locale := ui.Current().Locale()
			ui.Text(foundationCopy(locale, "ColorMeaning")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
			copyToken, feedback := foundationClipboard(locale, false)
			section := ui.Column().Style(style.Width(style.Fill))
			section.Children(func() {
				s.documentExample(documentExampleOptions{ID: "foundation-colors", Label: foundationCopy(locale, "Colors"), Code: foundationColorsCode,
					Preview: func() {
						ui.Column().Style(style.Width(style.Fill), style.Gap(20)).Children(func() {
							foundationSwatches(s.foundationWidth(section, width), []foundationTokenSwatch{
								{"Brand", "p.Brand.Primary", func(tok *uitheme.Tokens) style.Color { return tok.Brand.Primary }, false},
								{"Accent", "t.Accent", func(tok *uitheme.Tokens) style.Color { return tok.Native.Accent }, false},
								{"Danger", "t.Danger", func(tok *uitheme.Tokens) style.Color { return tok.Native.Danger }, false},
								{"DestructiveFill", "p.Action.DangerFill", func(tok *uitheme.Tokens) style.Color { return tok.Action.DangerFill }, false},
								{"Success", "t.Success", func(tok *uitheme.Tokens) style.Color { return tok.Native.Success }, false},
								{"Warning", "t.Warning", func(tok *uitheme.Tokens) style.Color { return tok.Native.Warning }, false},
							}, copyToken)
							foundationTextContrast(locale)
						})
					},
					Feedback: feedback,
				})
			})
		}},
		{ID: "emphasis", Title: foundationCopy(s.locale, "Emphasis"), Body: func(width float32) {
			locale := ui.Current().Locale()
			ui.Text(foundationCopy(locale, "EmphasisMeaning")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
			s.documentExample(documentExampleOptions{ID: "foundation-emphasis", Label: foundationCopy(locale, "Emphasis"), Code: foundationEmphasisCode, Preview: func() {
				ui.Row().Style(style.Wrap(true), style.Gap(uitheme.SpaceSection)).Children(func() {
					for _, item := range []struct {
						key     string
						variant button.Variant
					}{{"MainAction", button.Primary}, {"RegularAction", button.Neutral}, {"QuietAction", button.Quiet}, {"RiskAction", button.Danger}} {
						ui.Column().Style(style.Gap(uitheme.SpaceInline), style.Align(style.Start)).Children(func() {
							ui.Text(foundationCopy(locale, item.key+"Role")).Style(uitheme.TextRoleStyle(uitheme.TextCaption), style.TextColor(style.Palette.TextMuted))
							button.Button(foundationCopy(locale, item.key), button.Options{Style: button.Style{Variant: item.variant}}).Key(item.key)
						})
					}
				})
			}})
		}},
		{ID: "states", Title: foundationCopy(s.locale, "States"), Body: func(width float32) {
			locale := ui.Current().Locale()
			ui.Text(foundationCopy(locale, "StatesMeaning")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
			selected := s.designFoundationDemo().ensureSelected()
			s.documentExample(documentExampleOptions{ID: "foundation-states", Label: foundationCopy(locale, "States"), Code: foundationStatesCode, Preview: func() {
				ui.Column().Style(style.Width(style.Fill), style.Gap(16)).Children(func() {
					button.ActionGroup().Style(style.Gap(12)).Children(func() {
						button.Button(foundationCopy(locale, "Ready"), button.Options{Style: button.Style{Variant: button.Primary}}).Key("ready")
						uitheme.WithReducedMotion(ui.NewSignal(true), func() {
							button.LoadingButton(foundationCopy(locale, "Busy"), button.Options{Style: button.Style{Variant: button.Primary, Busy: prop.True}}).Key("busy")
						})
						button.Button(foundationCopy(locale, "Unavailable"), button.Options{Style: button.Style{Variant: button.Primary}}).Disabled(true).Key("disabled")
					})
					owner := ui.Column().Style(style.Width(style.Fill), style.Gap(uitheme.SpaceInline))
					owner.Children(func() {
						button.ToggleButton(selected, foundationCopy(locale, "Selected"), button.Options{Icon: icons.Zap}).Style(style.AlignSelf(style.Start))
						ui.Text(foundationCopy(locale, "StatesHint")).Style(uitheme.TextRoleStyle(uitheme.TextCaption), style.TextColor(style.Palette.TextMuted))
					})
				})
			}})
		}},
		{ID: "composition", Title: foundationCopy(s.locale, "Composition"), Body: func(width float32) {
			locale := ui.Current().Locale()
			ui.Text(foundationCopy(locale, "CompositionMeaning")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
			d := s.designFoundationDemo().ensureToolbar()
			s.documentExample(documentExampleOptions{ID: "foundation-composition", Label: foundationCopy(locale, "Composition"), Code: foundationCompositionCode, Preview: func() {
				owner := ui.Column().Style(style.Width(style.Fill), style.Gap(16))
				owner.Children(func() {
					ui.Text(foundationCopy(locale, "Workspace")).Style(uitheme.TextRoleStyle(uitheme.TextBody), style.FontWeight(600))
					button.ActionGroup().Style(style.Gap(12)).Children(func() {
						button.ModeButton(d.Edit, [2]button.ButtonMode{
							{Label: func() string { return foundationCopy(locale, "Review") }, Icon: icons.Eye},
							{Label: func() string { return foundationCopy(locale, "Edit") }, Icon: icons.Pencil},
						}, button.Style{}).Key("mode")
						button.ToggleButton(d.Fast, foundationCopy(locale, "Fast"), button.Options{Icon: icons.Zap}).Key("fast")
						button.Button(foundationCopy(locale, "Apply"), button.Options{Style: button.Style{Variant: button.Primary}, Icon: icons.Check}).Key("apply").OnClick(setFlag(d.Applied, true))
					})
					ui.Text(func() string {
						if d.Applied.Get() {
							return foundationCopy(locale, "ApplyFeedback")
						}
						return foundationCopy(locale, "CompositionHint")
					}).Style(uitheme.TextRoleStyle(uitheme.TextCaption), style.TextColor(style.Palette.TextMuted))
				})
			}})
		}},
		{ID: "type", Title: foundationCopy(s.locale, "Typography"), Body: func(width float32) {
			locale := ui.Current().Locale()
			ui.Text(foundationCopy(locale, "TypeMeaning")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
			s.documentExample(documentExampleOptions{ID: "foundation-type", Label: foundationCopy(locale, "Typography"), Code: foundationTypeCode, Preview: func() {
				ui.Column().Style(style.Width(style.Fill), style.Gap(16)).Children(func() {
					ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
						ui.Text(foundationCopy(locale, "UIRole")).Style(uitheme.TextRoleStyle(uitheme.TextCaption), style.TextColor(uitheme.Color(foundationSecondary)))
						ui.Text(foundationCopy(locale, "TitleSample")).Style(uitheme.TextRoleStyle(uitheme.TextTitle), style.FontWeight(600))
					})
					ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
						ui.Text(foundationCopy(locale, "SectionSample")).Style(uitheme.TextRoleStyle(uitheme.TextSection), style.FontWeight(600))
						ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
							ui.Text(foundationCopy(locale, "BodySample")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
							ui.Text(foundationCopy(locale, "SecondarySample")).Style(uitheme.TextRoleStyle(uitheme.TextBody), style.TextColor(uitheme.Color(foundationSecondary)))
						})
					})
					ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
						tok := uitheme.TokensOf()
						ui.Text(foundationCopy(locale, "MetadataSample")).Style(uitheme.TextRoleStyle(uitheme.TextCaption), style.TextColor(uitheme.Color(foundationTertiary)))
						ui.Text(foundationCopy(locale, "DisabledSample")).Style(uitheme.TextRoleStyle(uitheme.TextCaption), style.TextColor(uitheme.Color(foundationDisabled)))
						spaces := fmt.Sprintf("%g / %g / %g / %g / %g",
							uitheme.SpaceMicro, uitheme.SpaceInline, uitheme.SpaceControl, uitheme.SpaceSection, uitheme.SpacePage)
						foundationLiveText(func() string {
							radius := tok.Get().Radius
							radii := fmt.Sprintf("%g / %g", radius.Control, radius.Panel)
							return galleryText(locale, "foundationSpacingSample", map[string]any{"spaces": spaces, "radii": radii})
						}, uitheme.TextCaption, foundationSecondary)
					})
				})
			}})
		}},
		{ID: "reading-type", Title: foundationCopy(s.locale, "ReadingTypography"), Body: func(float32) {
			locale := ui.Current().Locale()
			ui.Text(foundationCopy(locale, "ReadingMeaning")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
			s.documentExample(documentExampleOptions{ID: "foundation-reading", Label: foundationCopy(locale, "ReadingTypography"), Code: foundationReadingCode, Preview: func() {
				owner := ui.Column().Style(style.Width(style.Fill), style.MaxWidth(760), style.MinWidth(0), style.AlignSelf(style.Center), style.Padding(20), style.Background(style.Palette.Background), style.Radius(8))
				tokens := uitheme.TokensOf()
				owner.Children(func() {
					type readingCfg struct {
						bodySize  float32
						codeStyle codeblock.CodeStyle
					}
					ui.DynamicOn(func() readingCfg {
						return readingCfg{bodySize: tokens.Get().Typography.ReadingSize, codeStyle: s.effectiveCodeStyle()}
					}, func(cfg readingCfg) {
						var md uimarkdown.State
						uimarkdown.MarkdownReader(&md, foundationCopy(locale, "ReadingSource"), uimarkdown.MarkdownReaderOptions{BodySize: cfg.bodySize, Style: cfg.codeStyle, HideHeader: true}).Key("reading")
					})
				})
			}})
		}},
		{ID: "geometry", Title: foundationCopy(s.locale, "Geometry"), Body: func(width float32) {
			locale := ui.Current().Locale()
			ui.Text(foundationCopy(locale, "GeometryMeaning")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
			s.documentExample(documentExampleOptions{ID: "foundation-geometry", Label: foundationCopy(locale, "Geometry"), Code: foundationGeometryCode, Preview: func() {
				tokens := uitheme.TokensOf()
				barColor := uitheme.Color(func(tok *uitheme.Tokens) style.Color {
					if tok.Mode == uitheme.AppearanceBlack {
						return tok.Native.Text
					}
					return tok.Native.Accent
				})
				ui.Column().Style(style.Width(style.Fill), style.Gap(20)).Children(func() {
					// Spacing scale
					ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
						ui.Text(foundationCopy(locale, "SpacingScaleTitle")).Style(uitheme.TextRoleStyle(uitheme.TextCaption), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
						for _, sp := range []struct {
							name string
							val  float32
						}{
							{"SpaceMicro", uitheme.SpaceMicro},
							{"SpaceInline", uitheme.SpaceInline},
							{"SpaceControl", uitheme.SpaceControl},
							{"SpaceSection", uitheme.SpaceSection},
							{"SpacePage", uitheme.SpacePage},
						} {
							ui.Row().Key(sp.name).Style(style.Width(style.Fill), style.Gap(12), style.Align(style.Center)).Children(func() {
								ui.Textf("%s · %g", sp.name, sp.val).Style(uitheme.TextRoleStyle(uitheme.TextMono), style.TextColor(uitheme.Color(foundationSecondary)), style.Width(136))
								ui.Box().Style(style.Width(sp.val*4), style.Height(10), style.Radius(2), style.Background(barColor))
							})
						}
					})
					// Radii and icons
					ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(24), style.Align(style.Start)).Children(func() {
						ui.Column().Style(style.Gap(8)).Children(func() {
							ui.Text(foundationCopy(locale, "RadiiTitle")).Style(uitheme.TextRoleStyle(uitheme.TextCaption), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
							ui.Row().Style(style.Wrap(true), style.Gap(12)).Children(func() {
								for _, rad := range []struct {
									name string
									val  func() float32
								}{
									{"CapacityTrackRadius", func() float32 { return uitheme.CapacityTrackRadius }},
									{"t.Radius", func() float32 { return tokens.Get().Native.Radius }},
									{"RadiusPanel", func() float32 { return tokens.Get().Radius.Panel }},
								} {
									ui.Column().Key(rad.name).Style(style.Gap(uitheme.SpaceMicro), style.Align(style.Start)).Children(func() {
										ui.Box().Style(style.Width(44), style.Height(32), style.Radius(rad.val), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
										ui.Text(func() string { return fmt.Sprintf("%s · %g", rad.name, rad.val()) }).Style(uitheme.TextRoleStyle(uitheme.TextMono), style.TextColor(uitheme.Color(foundationSecondary)))
									})
								}
							})
						})
						ui.Column().Style(style.Gap(8)).Children(func() {
							ui.Text(foundationCopy(locale, "IconsTitle")).Style(uitheme.TextRoleStyle(uitheme.TextCaption), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
							ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.End)).Children(func() {
								for _, ic := range []struct {
									name string
									val  float32
								}{
									{"IconSmall", uitheme.IconSmall},
									{"IconDefault", uitheme.IconDefault},
									{"IconLarge", uitheme.IconLarge},
								} {
									ui.Column().Key(ic.name).Style(style.Gap(uitheme.SpaceMicro), style.Align(style.Start)).Children(func() {
										ui.Icon(icons.Sparkles()).Style(style.Width(ic.val), style.Height(ic.val), style.TextColor(style.Palette.Text))
										ui.Textf("%s · %g", ic.name, ic.val).Style(uitheme.TextRoleStyle(uitheme.TextMono), style.TextColor(uitheme.Color(foundationSecondary)))
									})
								}
							})
						})
					})
					// Capacity rails
					ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
						ui.Text(foundationCopy(locale, "CapacityRailTitle")).Style(uitheme.TextRoleStyle(uitheme.TextCaption), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
						for _, rail := range []struct {
							name string
							h    float32
						}{
							{"CapacityTrackHeight", uitheme.CapacityTrackHeight},
							{"CapacityTrackCompactHeight", uitheme.CapacityTrackCompactHeight},
						} {
							r := min(uitheme.CapacityTrackRadius, rail.h/2)
							ui.Row().Key(rail.name).Style(style.Width(style.Fill), style.Wrap(true), style.Gap(12), style.Align(style.Center)).Children(func() {
								ui.Textf("%s · %g", rail.name, rail.h).Style(uitheme.TextRoleStyle(uitheme.TextMono), style.TextColor(uitheme.Color(foundationSecondary)), style.Width(210))
								ui.Row().Style(style.Width(160), style.Height(rail.h), style.Radius(r), style.Background(uitheme.Color(func(tok *uitheme.Tokens) style.Color { return tok.Surface.Inset })), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Overflow(style.Clip)).Children(func() {
									ui.Box().Style(style.Width(104), style.Height(rail.h), style.Background(style.Palette.Accent))
								})
							})
						}
					})
				})
			}})
		}},
		{ID: "sizes", Title: foundationCopy(s.locale, "Sizes"), Body: func(width float32) {
			locale := ui.Current().Locale()
			ui.Text(foundationCopy(locale, "SizesMeaning")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
			owner := ui.Column().Style(style.Width(style.Fill))
			last := ui.NewSignal("")
			owner.Children(func() {
				s.documentExample(documentExampleOptions{ID: "foundation-sizes", Label: foundationCopy(locale, "Sizes"), Code: foundationSizesCode, Preview: func() {
					scaleItems := []struct {
						size     button.Size
						key      string
						guideKey string
						token    string
					}{
						{button.Small, "Small", "SmallUsage", "button.Small"},
						{button.Medium, "Medium", "MediumUsage", "button.Medium"},
						{button.Large, "Large", "LargeUsage", "button.Large"},
					}
					ui.Column().Style(style.Width(style.Fill), style.Gap(uitheme.SpaceControl)).Children(func() {
						button.ActionGroup().Children(func() {
							for _, item := range scaleItems {
								label := galleryText(locale, "foundation"+item.key, map[string]any{"height": fmt.Sprintf("%g", item.size.Height())})
								button.Button(label, button.Options{Style: button.Style{Size: item.size}}).Key(item.key).OnClick(func() { last.Set(label) })
							}
						})
						ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(uitheme.SpaceTight), style.Align(style.Stretch)).Children(func() {
							for _, item := range scaleItems {
								label := galleryText(locale, "foundation"+item.key, map[string]any{"height": fmt.Sprintf("%g", item.size.Height())})
								ui.Column().Key("guide-"+item.key).Style(style.Grow(1), style.MinWidth(176), style.Padding(uitheme.SpaceTight, uitheme.SpaceControl), style.Gap(uitheme.SpaceMicro), foundationPanel()).Children(func() {
									ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Align(style.Center), style.Gap(uitheme.SpaceInline)).Children(func() {
										foundationText(label, uitheme.TextLabel, foundationPrimary).Style(style.FontWeight(600))
										foundationText(item.token, uitheme.TextMono, foundationTertiary)
									})
									foundationText(foundationCopy(locale, item.guideKey), uitheme.TextCaption, foundationSecondary)
								})
							}
						})
					})
				}, Feedback: func() {
					ui.Show(textDiffers(last, ""), func() {
						ui.Text(last).Style(uitheme.TextRoleStyle(uitheme.TextCaption), style.TextColor(style.Palette.TextMuted))
					})
				}})
			})
		}},
	}
}

type foundationToolbar struct {
	Fast, Edit, Applied *ui.Signal[bool]
}

func foundationSurfaceSpecimen(locale string) {
	tokens := uitheme.TokensOf()
	ui.Column().Style(style.Width(style.Fill), style.Padding(16), style.Gap(uitheme.SpaceControl),
		uitheme.Style(func(t *uitheme.Tokens) style.Attr {
			return style.Of(style.Radius(t.Radius.Panel), style.Background(t.Surface.Canvas), style.BorderWidth(uitheme.BorderWidthBase), style.BorderColor(t.Border.Base))
		})).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(uitheme.SpaceControl), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
			foundationText(foundationCopy(locale, "SurfaceSpecimenTitle"), uitheme.TextBody, foundationPrimary).Style(style.FontWeight(style.Semibold))
			foundationLiveText(func() string {
				tok := tokens.Get()
				name := galleryText(locale, "shellDark")
				switch tok.Mode {
				case uitheme.AppearanceLight:
					name = galleryText(locale, "shellLight")
				case uitheme.AppearanceBlack:
					name = galleryText(locale, "shellBlack")
				}
				if tok.Preset != uitheme.PresetMoon && tok.Mode != uitheme.AppearanceBlack {
					name += " · " + foundationPresetLabel(locale, foundationActivePresetInfo(*tok))
				}
				if tok.HighContrast {
					name += " · " + foundationCopy(locale, "HighContrast")
				}
				return name
			}, uitheme.TextMono, foundationTertiary)
		})
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(uitheme.SpaceControl), style.Align(style.Stretch)).Children(func() {
			panel := style.Of(style.Grow(1), style.Padding(uitheme.SpaceControl), style.Gap(uitheme.SpaceTight), style.BorderWidth(uitheme.BorderWidthBase))
			ui.Column().Style(panel, style.MinWidth(160), uitheme.Style(func(t *uitheme.Tokens) style.Attr {
				return style.Of(style.Radius(t.Radius.Control), style.Background(t.Surface.Base), style.BorderColor(t.Border.Base))
			})).Children(func() {
				foundationText(foundationCopy(locale, "SurfaceCard"), uitheme.TextCaption, foundationPrimary).Style(style.FontWeight(style.Semibold))
				foundationLiveText(func() string { return foundationColorHex(tokens.Get().Surface.Base) }, uitheme.TextMono, foundationTertiary)
				ui.Column().Style(style.Width(style.Fill), style.Padding(8, 10), uitheme.Style(func(t *uitheme.Tokens) style.Attr {
					return style.Of(style.Radius(max(float32(2), t.Radius.Control-2)), style.Background(t.Surface.Inset), style.BorderWidth(uitheme.BorderWidthBase), style.BorderColor(t.Border.Subtle))
				})).Children(func() {
					foundationLiveText(func() string {
						return foundationCopy(locale, "SurfaceInset") + " · " + foundationColorHex(tokens.Get().Surface.Inset)
					}, uitheme.TextMono, foundationSecondary)
				})
			})
			ui.Column().Style(panel, style.MinWidth(180), uitheme.Style(func(t *uitheme.Tokens) style.Attr {
				return style.Of(style.Radius(t.Radius.Control), style.Background(t.Surface.Overlay), style.BorderColor(t.Border.Floating))
			})).Children(func() {
				foundationText(foundationCopy(locale, "SurfaceOverlay"), uitheme.TextCaption, foundationPrimary).Style(style.FontWeight(style.Semibold))
				row := ui.Row().Style(style.Width(style.Fill), style.Padding(6, 10), style.Align(style.Center), style.Gap(8))
				foundationInteractive(row, true, false, false).Children(func() {
					foundationText(foundationCopy(locale, "SurfaceSelectedItem"), uitheme.TextCaption, foundationPrimary).Style(style.FontWeight(style.Medium))
				})
				ui.Row().Style(style.Width(style.Fill), style.Padding(6, 10), uitheme.Style(func(t *uitheme.Tokens) style.Attr {
					return style.Of(style.Radius(max(float32(2), t.Radius.Control-2)), style.Background(t.Surface.Canvas), style.BorderWidth(t.Focus.Width), style.BorderColor(t.Focus.Ring))
				})).Children(func() {
					foundationText(foundationCopy(locale, "SurfaceFocusedItem"), uitheme.TextCaption, foundationPrimary)
				})
			})
		})
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(10), style.Align(style.Center)).Children(func() {
			button.Button(foundationCopy(locale, "MainAction"), button.Options{Style: button.Style{Variant: button.Primary, Size: button.Small}}).Key("surface-primary")
			button.Button(foundationCopy(locale, "RegularAction"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).Key("surface-neutral")
			button.Button(foundationCopy(locale, "RiskAction"), button.Options{Style: button.Style{Variant: button.Danger, Size: button.Small}}).Key("surface-danger")
		})
	})
}

func foundationTextContrast(locale string) {
	tokens := uitheme.TokensOf()
	ui.Column().Style(style.Width(style.Fill), style.Padding(14, 16), style.Gap(8),
		paintutil.ControlRadius(uitheme.TokensOf()),
		style.Background(style.Palette.Background), style.BorderWidth(uitheme.BorderWidthBase), style.BorderColor(style.Palette.Border)).Children(func() {
		ui.Text(foundationCopy(locale, "TextContrastTitle")).Style(uitheme.TextRoleStyle(uitheme.TextCaption), style.FontWeight(style.Semibold), style.TextColor(style.Palette.TextMuted))
		for _, row := range []struct {
			key, token string
			color      func(*uitheme.Tokens) style.Color
		}{
			{"TextPrimary", "t.Text", func(t *uitheme.Tokens) style.Color { return t.Native.Text }},
			{"TextSecondary", "p.Text.Secondary", foundationSecondary},
			{"TextTertiary", "t.TextMuted", func(t *uitheme.Tokens) style.Color { return t.Native.TextMuted }},
			{"TextMuted", "p.Text.Muted", func(t *uitheme.Tokens) style.Color { return t.Text.Muted }},
		} {
			ui.Row().Key(row.key).Style(style.Width(style.Fill), style.Wrap(true), style.Gap(12), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
				foundationText(foundationCopy(locale, row.key), uitheme.TextBody, row.color)
				ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
					foundationText(row.token, uitheme.TextMono, foundationSecondary)
					ui.Text(func() string { return foundationColorHex(row.color(tokens.Get())) }).Style(uitheme.TextRoleStyle(uitheme.TextMono), style.TextColor(style.Palette.TextMuted))
					foundationLiveText(func() string {
						tok := tokens.Get()
						return foundationContrastLabel(foundationContrastRatio(row.color(tok), tok.Native.Background))
					}, uitheme.TextMono, foundationSecondary)
				})
			})
		}
	})
}

const foundationSurfaceCode = `// Adopt a single appearance at the window root.
appearance := theme.NewAppearance(theme.AppearanceOptions{
    Mode:         theme.AppearanceBlack,
    HighContrast: false,
})
tokens := theme.AdoptAppearance(appearance)
ui.Column().Style(style.Padding(theme.SpaceControl),
    theme.Style(func(tok *theme.Tokens) style.Attr { return tok.Recipes.Floating })).
    MaterialFunc(func() ui.Material { return tokens.Get().FloatingMaterial() }).
    Children(func() {
        ui.Text("OLED panel").Style(style.TextColor(style.Palette.Text))
        ui.Text("Space and strokes separate black surfaces.").Style(
            style.TextColor(theme.Color(func(tok *theme.Tokens) style.Color { return tok.Text.Secondary })))
    })`

const foundationColorsCode = `for _, color := range []func(*theme.Tokens) style.Color{
    func(p *theme.Tokens) style.Color { return p.Brand.Primary },
    func(p *theme.Tokens) style.Color { return p.Native.Accent },
    func(p *theme.Tokens) style.Color { return p.Native.Danger },
    func(p *theme.Tokens) style.Color { return p.Action.DangerFill },
    func(p *theme.Tokens) style.Color { return p.Native.Success },
    func(p *theme.Tokens) style.Color { return p.Native.Warning },
} {
    ui.Box().Style(style.Width(44), style.Height(24), theme.Style(func(tok *theme.Tokens) style.Attr {
        return style.Of(style.Radius(tok.Radius.Control), style.Background(color(tok)))
    }))
}
// Canvas text roles include Text.Primary, Text.Secondary, Text.Tertiary and Text.Muted.`

const foundationGeometryCode = `ui.Column().Style(style.Gap(theme.SpaceControl), style.Padding(theme.SpaceSection),
    theme.Style(func(tok *theme.Tokens) style.Attr { return style.Radius(tok.Radius.Panel) })).
    Children(func() {
        ui.Icon(icons.Sparkles()).Style(style.Width(theme.IconDefault), style.Height(theme.IconDefault))
        ui.Box().Style(style.Height(theme.CapacityTrackHeight), style.Radius(theme.CapacityTrackRadius))
    })`

const foundationTypeCode = `ui.Column().Style(style.Width(style.Fill), style.Gap(16)).Children(func() {
    ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
        ui.Text(role).Style(theme.TextRoleStyle(theme.TextCaption))
        ui.Text(title).Style(theme.TextRoleStyle(theme.TextTitle))
    })
    ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
        ui.Text(section).Style(theme.TextRoleStyle(theme.TextSection))
        ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
            ui.Text(body).Style(theme.TextRoleStyle(theme.TextBody))
            ui.Text(help).Style(theme.TextRoleStyle(theme.TextBody))
        })
    })
    ui.Text(metadata).Style(theme.TextRoleStyle(theme.TextCaption))
})`

const foundationReadingCode = `// Keep one reader per document and window. The host limits the column
// to 760 DIP and supplies 20 DIP of inner padding.
tokens := theme.TokensOf()
markdown.MarkdownReader(&reader, source, markdown.MarkdownReaderOptions{
    BodySize: tokens.Peek().Typography.ReadingSize,
    HideHeader: true,
})
// Body 16 / line height 1.7. Heading and spacing ratios scale together.
// Omit BodySize for the compact 14 DIP reader baseline.`

const foundationEmphasisCode = `for _, action := range []struct {
    label string
    variant button.Variant
}{
    {"Apply", button.Primary},
    {"Save draft", button.Neutral},
    {"More", button.Quiet},
    {"Delete", button.Danger},
} {
    button.Button(action.label, button.Options{
        Style: button.Style{Variant: action.variant},
    })
}`

const foundationStatesCode = `button.Button("Ready", button.Options{
    Style: button.Style{Variant: button.Primary},
})
theme.WithReducedMotion(ui.NewSignal(true), func() {
    button.LoadingButton("Processing", button.Options{
        Style: button.Style{Variant: button.Primary, Busy: prop.True},
    })
})
button.Button("Unavailable", button.Options{
    Style: button.Style{Variant: button.Primary},
}).Disabled(true)
selected := ui.NewSignal(true)
button.ToggleButton(selected, "Fast mode", button.Options{Icon: icons.Zap})`

const foundationCompositionCode = `fast, edit, applied := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
button.ActionGroup().Style(style.Gap(12)).Children(func() {
    button.ModeButton(edit, [2]button.ButtonMode{
        {Label: prop.Str("Review"), Icon: icons.Eye},
        {Label: prop.Str("Edit"), Icon: icons.Pencil},
    }, button.Style{})
    button.ToggleButton(fast, "Fast", button.Options{Icon: icons.Zap})
    button.Button("Apply changes", button.Options{
        Style: button.Style{Variant: button.Primary}, Icon: icons.Check,
    }).OnClick(func() { applied.Set(true) })
})
ui.Show(applied.Get, func() { ui.Text("Applied") })`

const foundationSizesCode = `for _, size := range []button.Size{button.Small, button.Medium, button.Large} {
    button.Button(label, button.Options{Style: button.Style{Size: size}})
}`
