package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	uimarkdown "github.com/mira-lake/mila-ui/ui/markdown"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

func foundationCopy(locale, key string) string { return galleryText(locale, "foundation"+key) }

func foundationColorHex(col ui.Color) string { return uitheme.FormatHex(col) }

func foundationContrastRatio(fg, bg ui.Color) float64 { return uitheme.ContrastRatio(fg, bg) }

func foundationContrastLabel(ratio float64) string {
	grade := uitheme.ContrastGrade(ratio)
	if grade == "Fail" {
		return fmt.Sprintf("%.1f:1", ratio)
	}
	return fmt.Sprintf("%.1f:1 · %s", ratio, grade)
}

type foundationTokenSwatch struct {
	key   string
	token string
	color ui.Color
	ring  bool
}

func foundationSwatchCard(c *ui.Context, item foundationTokenSwatch, copied *string) {
	t := c.Theme()
	p := uitheme.TokensOf(c)
	hex := foundationColorHex(item.color)
	label := foundationCopy(c.Locale(), item.key)
	c.Key(item.key)
	card := ui.Button(c, "").Padding(10, 12).Radius(t.Radius).
		Background(t.Background).Border(1, t.Border.Alpha(.7)).
		Label(label + " " + item.token + " " + hex).
		Tooltip(item.token + " (" + hex + ")").
		OnClick(func() {
			value := item.token + " (" + hex + ")"
			c.WriteClipboardThen(value, func(err error) {
				if err == nil {
					*copied = value
				} else {
					*copied = ""
				}
			})
		})
	if uitheme.ModeOf(t) == uitheme.AppearanceBlack {
		card.Border(1, t.Border)
	}
	if card.Hovered() && !card.Pressed() {
		card.BorderColor(t.Focus)
	}
	card.Children(func() {
		ui.Column(c).MinWidth(132).Gap(uitheme.SpaceInline).AlignItems(ui.Start).Children(func() {
			chip := ui.Box(c).FillWidth().Height(24).Radius(max(float32(2), t.Radius-2))
			if item.ring {
				chip.Background(t.Background).Border(2, item.color)
			} else {
				chip.Background(item.color).Border(1, t.Border.Alpha(.55))
			}
			ui.Text(c, label).FontSize(uitheme.TokensOf(c).Typography.Caption).FontWeight(500).TextColor(t.Text).SingleLine()
			ui.Text(c, item.token).Font(uitheme.TokensOf(c).Typography.MonoFont).FontSize(11).TextColor(p.Text.Secondary).SingleLine()
			ui.Text(c, hex).Font(uitheme.TokensOf(c).Typography.MonoFont).FontSize(11).TextColor(t.TextMuted).SingleLine()
		})
	})
}

func (s *State) designFoundationSections() []documentSection {
	return []documentSection{
		{ID: "surfaces", Title: foundationCopy(s.locale, "Surfaces"), Body: func(c *ui.Context, width float32) {
			t := c.Theme()
			p := uitheme.TokensOf(c)
			ui.Text(c, foundationCopy(c.Locale(), "SurfacesMeaning")).FontSize(uitheme.TokensOf(c).Typography.Body).LineHeight(uitheme.LineHeightBody)
			ui.Column(c).FillWidth().Padding(14, 16).Gap(uitheme.SpaceInline).Radius(t.Radius).
				Background(t.Background).Border(1, t.Border).Children(func() {
				ui.Text(c, foundationCopy(c.Locale(), "OLEDContractTitle")).FontSize(uitheme.TokensOf(c).Typography.Body).FontWeight(600).TextColor(t.Text)
				for _, ruleKey := range []string{"OLEDRuleCanvas", "OLEDRuleLines", "OLEDRuleSelection", "OLEDRuleActions", "OLEDRuleInverse"} {
					c.Key(ruleKey)
					ui.Text(c, "• "+foundationCopy(c.Locale(), ruleKey)).FontSize(uitheme.TokensOf(c).Typography.Caption).TextColor(p.Text.Secondary).LineHeight(uitheme.LineHeightCaption)
				}
			})
			owner := ui.Column(c).FillWidth()
			copied := ui.Local(owner, "foundation-surface-copied", func() string { return "" })
			owner.Children(func() {
				s.documentExample(c, documentExampleOptions{
					ID:    "foundation-surfaces",
					Label: foundationCopy(c.Locale(), "Surfaces"),
					Code:  foundationSurfaceCode,
					Preview: func() {
						t := c.Theme()
						tok := uitheme.TokensOf(c)
						black := tok.Mode == uitheme.AppearanceBlack
						ui.Column(c).FillWidth().Gap(20).Children(func() {
							// Live surface and boundary hierarchy specimen.
							ui.Column(c).FillWidth().Padding(16).Gap(12).Radius(tok.Radius.Panel).
								Background(tok.Surface.Canvas).Border(uitheme.BorderWidthBase, tok.Border.Base).Children(func() {
								ui.Row(c).FillWidth().Wrap().Gap(12).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
									ui.Text(c, foundationCopy(c.Locale(), "SurfaceSpecimenTitle")).FontSize(uitheme.TokensOf(c).Typography.Body).FontWeight(600).TextColor(tok.Text.Primary)
									modeName := galleryText(c.Locale(), "shellDark")
									switch tok.Mode {
									case uitheme.AppearanceLight:
										modeName = galleryText(c.Locale(), "shellLight")
									case uitheme.AppearanceBlack:
										modeName = galleryText(c.Locale(), "shellBlack")
									}
									if tok.Preset != uitheme.PresetMoon && tok.Mode != uitheme.AppearanceBlack {
										modeName += " · " + foundationPresetLabel(c.Locale(), foundationActivePresetInfo(tok))
									}
									if s.HighContrast {
										modeName += " · " + foundationCopy(c.Locale(), "HighContrast")
									}
									ui.Text(c, modeName).Font(uitheme.TokensOf(c).Typography.MonoFont).FontSize(11).TextColor(tok.Text.Tertiary)
								})
								ui.Row(c).FillWidth().Wrap().Gap(12).AlignItems(ui.Stretch).Children(func() {
									// Panel card surface
									ui.Column(c).Grow(1).MinWidth(160).Padding(12).Gap(8).Radius(tok.Radius.Control).
										Background(tok.Surface.Base).Border(uitheme.BorderWidthBase, tok.Border.Base).Children(func() {
										ui.Text(c, foundationCopy(c.Locale(), "SurfaceCard")).FontSize(uitheme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(tok.Text.Primary)
										ui.Text(c, foundationColorHex(tok.Surface.Base)).Font(uitheme.TokensOf(c).Typography.MonoFont).FontSize(11).TextColor(tok.Text.Tertiary)
										ui.Column(c).FillWidth().Padding(8, 10).Radius(max(float32(2), tok.Radius.Control-2)).
											Background(tok.Surface.Inset).Border(uitheme.BorderWidthBase, tok.Border.Subtle).Children(func() {
											ui.Text(c, foundationCopy(c.Locale(), "SurfaceInset")+" · "+foundationColorHex(tok.Surface.Inset)).Font(uitheme.TokensOf(c).Typography.MonoFont).FontSize(11).TextColor(tok.Text.Secondary)
										})
									})
									// Floating panel surface with selection & focus cues
									ui.Column(c).Grow(1).MinWidth(180).Padding(12).Gap(8).Radius(tok.Radius.Control).
										Background(tok.Surface.Overlay).Border(uitheme.BorderWidthBase, tok.Border.Floating).Children(func() {
										ui.Text(c, foundationCopy(c.Locale(), "SurfaceOverlay")).FontSize(uitheme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(tok.Text.Primary)
										// Selected row specimen
										selRow := ui.Row(c).FillWidth().Padding(6, 10).Radius(max(float32(2), tok.Radius.Control-2)).AlignItems(ui.Center).Gap(8)
										if black {
											selRow.Background(tok.Surface.Canvas).Border(uitheme.BorderWidthBase, tok.Border.Base).Draw(func(painter *ui.Painter, r ui.Rect) {
												painter.Fill(ui.Rect{X: r.X + 4, Y: r.Y + 5, W: 2, H: max(float32(4), r.H-10)}, tok.Text.Primary, 0)
											})
										} else {
											selRow.Background(tok.Selection.TextSurface)
										}
										selRow.Children(func() {
											ui.Text(c, foundationCopy(c.Locale(), "SurfaceSelectedItem")).FontSize(uitheme.TokensOf(c).Typography.Caption).FontWeight(500).TextColor(tok.Text.Primary)
										})
										// Focused outline specimen
										ui.Row(c).FillWidth().Padding(6, 10).Radius(max(float32(2), tok.Radius.Control-2)).
											Background(tok.Surface.Canvas).Border(tok.Focus.Width, tok.Focus.Ring).Children(func() {
											ui.Text(c, foundationCopy(c.Locale(), "SurfaceFocusedItem")).FontSize(uitheme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Primary)
										})
									})
								})
								// Restrained action color contrast on canvas
								ui.Row(c).FillWidth().Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
									c.Key("surface-primary")
									button.Button(c, foundationCopy(c.Locale(), "MainAction"), button.Options{Style: button.Style{Variant: button.Primary, Size: button.Small}})
									c.Key("surface-neutral")
									button.Button(c, foundationCopy(c.Locale(), "RegularAction"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}})
									c.Key("surface-danger")
									button.Button(c, foundationCopy(c.Locale(), "RiskAction"), button.Options{Style: button.Style{Variant: button.Danger, Size: button.Small}})
								})
							})
							// Token swatch grid
							ui.Row(c).FillWidth().Wrap().Gap(10).Children(func() {
								for _, item := range []foundationTokenSwatch{
									{key: "TokenBackground", token: "t.Background", color: t.Background},
									{key: "TokenSurface", token: "t.Surface", color: t.Surface},
									{key: "TokenSurfaceHover", token: "t.SurfaceHover", color: t.SurfaceHover},
									{key: "TokenSurfacePressed", token: "t.SurfacePressed", color: t.SurfacePressed},
									{key: "TokenInset", token: "tok.Surface.Inset", color: tok.Surface.Inset},
									{key: "TokenOverlay", token: "tok.Surface.Overlay", color: tok.Surface.Overlay},
									{key: "TokenBorder", token: "t.Border", color: t.Border, ring: true},
									{key: "TokenFloatingBorder", token: "tok.Border.Floating", color: tok.Border.Floating, ring: true},
									{key: "TokenFocus", token: "tok.Focus.Ring", color: tok.Focus.Ring, ring: true},
									{key: "TokenSelection", token: "t.Selection", color: t.Selection},
									{key: "TokenInverse", token: "t.Inverse", color: t.Inverse},
								} {
									foundationSwatchCard(c, item, copied)
								}
							})
						})
					},
					Settings: func() {
						ui.Row(c).FillWidth().Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
							c.Key("foundation-high-contrast")
							button.ToggleButton(c, &s.HighContrast, foundationCopy(c.Locale(), "HighContrast"), button.Options{
								Style: button.Style{Size: button.Small},
							}).OnChange(func() {
								s.setHighContrast(s.HighContrast)
							})
							ui.Text(c, foundationCopy(c.Locale(), "HighContrastHint")).FontSize(uitheme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).LineHeight(uitheme.LineHeightCaption)
						})
					},
					Feedback: func() {
						if *copied != "" {
							ui.Text(c, foundationCopy(c.Locale(), "CopiedToken")+": "+*copied).Font(uitheme.TokensOf(c).Typography.MonoFont).FontSize(uitheme.TokensOf(c).Typography.Caption).TextColor(c.Theme().Success)
						} else {
							ui.Text(c, foundationCopy(c.Locale(), "CopyHint")).FontSize(uitheme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
						}
					},
				})
			})
		}},
		{ID: "colors", Title: foundationCopy(s.locale, "Colors"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, foundationCopy(c.Locale(), "ColorMeaning")).FontSize(uitheme.TokensOf(c).Typography.Body).LineHeight(1.6)
			owner := ui.Column(c).FillWidth()
			copied := ui.Local(owner, "foundation-color-copied", func() string { return "" })
			owner.Children(func() {
				s.documentExample(c, documentExampleOptions{ID: "foundation-colors", Label: foundationCopy(c.Locale(), "Colors"), Code: foundationColorsCode, Preview: func() {
					palette, t := uitheme.TokensOf(c), c.Theme()
					ui.Column(c).FillWidth().Gap(20).Children(func() {
						ui.Row(c).FillWidth().Wrap().Gap(10).Children(func() {
							for _, item := range []foundationTokenSwatch{
								{key: "Brand", token: "p.Brand.Primary", color: palette.Brand.Primary},
								{key: "Accent", token: "t.Accent", color: t.Accent},
								{key: "Danger", token: "t.Danger", color: t.Danger},
								{key: "DestructiveFill", token: "p.Action.DangerFill", color: palette.Action.DangerFill},
								{key: "Success", token: "t.Success", color: t.Success},
								{key: "Warning", token: "t.Warning", color: t.Warning},
							} {
								foundationSwatchCard(c, item, copied)
							}
						})
						// Text hierarchy with live WCAG contrast ratio against canvas
						ui.Column(c).FillWidth().Padding(14, 16).Gap(8).Radius(t.Radius).
							Background(t.Background).Border(1, t.Border).Children(func() {
							ui.Text(c, foundationCopy(c.Locale(), "TextContrastTitle")).FontSize(uitheme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(t.TextMuted)
							for _, row := range []struct {
								key   string
								token string
								color ui.Color
							}{
								{"TextPrimary", "t.Text", t.Text},
								{"TextSecondary", "p.Text.Secondary", palette.Text.Secondary},
								{"TextTertiary", "t.TextMuted", t.TextMuted},
								{"TextMuted", "p.Text.Muted", palette.Text.Muted},
							} {
								c.Key(row.key)
								ratio := foundationContrastRatio(row.color, t.Background)
								ui.Row(c).FillWidth().Wrap().Gap(12).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
									ui.Text(c, foundationCopy(c.Locale(), row.key)).FontSize(uitheme.TokensOf(c).Typography.Body).TextColor(row.color)
									ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
										ui.Text(c, row.token).Font(uitheme.TokensOf(c).Typography.MonoFont).FontSize(11).TextColor(palette.Text.Secondary)
										ui.Text(c, foundationColorHex(row.color)).Font(uitheme.TokensOf(c).Typography.MonoFont).FontSize(11).TextColor(t.TextMuted)
										ui.Text(c, foundationContrastLabel(ratio)).Font(uitheme.TokensOf(c).Typography.MonoFont).FontSize(11).TextColor(palette.Text.Secondary)
									})
								})
							}
						})
					})
				}, Feedback: func() {
					if *copied != "" {
						ui.Text(c, foundationCopy(c.Locale(), "CopiedToken")+": "+*copied).Font(uitheme.TokensOf(c).Typography.MonoFont).FontSize(uitheme.TokensOf(c).Typography.Caption).TextColor(c.Theme().Success)
					} else {
						ui.Text(c, foundationCopy(c.Locale(), "CopyHint")).FontSize(uitheme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
					}
				}})
			})
		}},
		{ID: "emphasis", Title: foundationCopy(s.locale, "Emphasis"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, foundationCopy(c.Locale(), "EmphasisMeaning")).FontSize(uitheme.TokensOf(c).Typography.Body).LineHeight(1.6)
			s.documentExample(c, documentExampleOptions{ID: "foundation-emphasis", Label: foundationCopy(c.Locale(), "Emphasis"), Code: foundationEmphasisCode, Preview: func() {
				ui.Row(c).Wrap().Gap(uitheme.SpaceSection).Children(func() {
					for _, item := range []struct {
						key     string
						variant button.Variant
					}{{"MainAction", button.Primary}, {"RegularAction", button.Neutral}, {"QuietAction", button.Quiet}, {"RiskAction", button.Danger}} {
						c.Key(item.key)
						ui.Column(c).Gap(uitheme.SpaceInline).AlignItems(ui.Start).Children(func() {
							ui.Text(c, foundationCopy(c.Locale(), item.key+"Role")).FontSize(uitheme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
							button.Button(c, foundationCopy(c.Locale(), item.key), button.Options{Style: button.Style{Variant: item.variant}})
						})
					}
				})
			}})
		}},
		{ID: "states", Title: foundationCopy(s.locale, "States"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, foundationCopy(c.Locale(), "StatesMeaning")).FontSize(uitheme.TokensOf(c).Typography.Body).LineHeight(1.6)
			s.documentExample(c, documentExampleOptions{ID: "foundation-states", Label: foundationCopy(c.Locale(), "States"), Code: foundationStatesCode, Preview: func() {
				ui.Column(c).FillWidth().Gap(16).Children(func() {
					button.ActionGroup(c).Gap(12).Children(func() {
						c.Key("ready")
						button.Button(c, foundationCopy(c.Locale(), "Ready"), button.Options{Style: button.Style{Variant: button.Primary}})
						c.Key("busy")
						button.LoadingButton(c, foundationCopy(c.Locale(), "Busy"), button.Options{Style: button.Style{Variant: button.Primary, Busy: true, ReduceMotion: true}})
						c.Key("disabled")
						button.Button(c, foundationCopy(c.Locale(), "Unavailable"), button.Options{Style: button.Style{Variant: button.Primary, Disabled: true}})
					})
					owner := ui.Column(c).FillWidth().Gap(uitheme.SpaceInline)
					selected := ui.Local(owner, "foundation-selected", func() bool { return true })
					owner.Children(func() {
						button.ToggleButton(c, selected, foundationCopy(c.Locale(), "Selected"), button.Options{Icon: icons.Zap()}).AlignSelf(ui.Start)
						ui.Text(c, foundationCopy(c.Locale(), "StatesHint")).FontSize(uitheme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).LineHeight(1.5)
					})
				})
			}})
		}},
		{ID: "composition", Title: foundationCopy(s.locale, "Composition"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, foundationCopy(c.Locale(), "CompositionMeaning")).FontSize(uitheme.TokensOf(c).Typography.Body).LineHeight(1.6)
			s.documentExample(c, documentExampleOptions{ID: "foundation-composition", Label: foundationCopy(c.Locale(), "Composition"), Code: foundationCompositionCode, Preview: func() {
				owner := ui.Column(c).FillWidth().Gap(16)
				d := ui.Local(owner, "foundation-toolbar", func() foundationToolbar { return foundationToolbar{Fast: true} })
				owner.Children(func() {
					ui.Text(c, foundationCopy(c.Locale(), "Workspace")).FontSize(uitheme.TokensOf(c).Typography.Body).FontWeight(600)
					button.ActionGroup(c).Gap(12).Children(func() {
						c.Key("mode")
						button.ModeButton(c, &d.Edit,
							button.ButtonMode{Label: foundationCopy(c.Locale(), "Review"), Icon: icons.Eye()},
							button.ButtonMode{Label: foundationCopy(c.Locale(), "Edit"), Icon: icons.Pencil()}, button.Style{})
						c.Key("fast")
						button.ToggleButton(c, &d.Fast, foundationCopy(c.Locale(), "Fast"), button.Options{Icon: icons.Zap()})
						c.Key("apply")
						button.Button(c, foundationCopy(c.Locale(), "Apply"), button.Options{Style: button.Style{Variant: button.Primary}, Icon: icons.Check()}).OnClick(func() { d.Applied = true })
					})
					key := "CompositionHint"
					if d.Applied {
						key = "ApplyFeedback"
					}
					ui.Text(c, foundationCopy(c.Locale(), key)).FontSize(uitheme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).LineHeight(1.5)
				})
			}})
		}},
		{ID: "type", Title: foundationCopy(s.locale, "Typography"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, foundationCopy(c.Locale(), "TypeMeaning")).FontSize(uitheme.TokensOf(c).Typography.Body).LineHeight(uitheme.LineHeightBody)
			s.documentExample(c, documentExampleOptions{ID: "foundation-type", Label: foundationCopy(c.Locale(), "Typography"), Code: foundationTypeCode, Preview: func() {
				palette := uitheme.TokensOf(c)
				ui.Column(c).FillWidth().Gap(16).Children(func() {
					ui.Column(c).FillWidth().Gap(8).Children(func() {
						ui.Text(c, foundationCopy(c.Locale(), "UIRole")).FontSize(uitheme.TokensOf(c).Typography.Caption).TextColor(palette.Text.Secondary).LineHeight(uitheme.LineHeightCaption)
						ui.Text(c, foundationCopy(c.Locale(), "TitleSample")).FontSize(uitheme.TokensOf(c).Typography.Title).FontWeight(600).LineHeight(uitheme.LineHeightHeading)
					})
					ui.Column(c).FillWidth().Gap(8).Children(func() {
						ui.Text(c, foundationCopy(c.Locale(), "SectionSample")).FontSize(uitheme.TokensOf(c).Typography.Section).FontWeight(600).LineHeight(uitheme.LineHeightHeading)
						ui.Column(c).FillWidth().Gap(4).Children(func() {
							ui.Text(c, foundationCopy(c.Locale(), "BodySample")).FontSize(uitheme.TokensOf(c).Typography.Body).LineHeight(uitheme.LineHeightBody)
							ui.Text(c, foundationCopy(c.Locale(), "SecondarySample")).FontSize(uitheme.TokensOf(c).Typography.Body).TextColor(palette.Text.Secondary).LineHeight(uitheme.LineHeightBody)
						})
					})
					ui.Column(c).FillWidth().Gap(4).Children(func() {
						tok := uitheme.TokensOf(c)
						ui.Text(c, foundationCopy(c.Locale(), "MetadataSample")).FontSize(uitheme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Tertiary).LineHeight(uitheme.LineHeightCaption)
						ui.Text(c, foundationCopy(c.Locale(), "DisabledSample")).FontSize(uitheme.TokensOf(c).Typography.Caption).TextColor(tok.Disabled.Text).LineHeight(uitheme.LineHeightCaption)
						spaces := fmt.Sprintf("%g / %g / %g / %g / %g",
							uitheme.SpaceMicro, uitheme.SpaceInline, uitheme.SpaceControl, uitheme.SpaceSection, uitheme.SpacePage)
						radii := fmt.Sprintf("%g / %g", c.Theme().Radius, uitheme.TokensOf(c).Radius.Panel)
						ui.Text(c, galleryText(c.Locale(), "foundationSpacingSample", map[string]any{"spaces": spaces, "radii": radii})).
							FontSize(uitheme.TokensOf(c).Typography.Caption).TextColor(palette.Text.Secondary).LineHeight(uitheme.LineHeightCaption)
					})
				})
			}})
		}},
		{ID: "reading-type", Title: foundationCopy(s.locale, "ReadingTypography"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, foundationCopy(c.Locale(), "ReadingMeaning")).FontSize(uitheme.TokensOf(c).Typography.Body).LineHeight(uitheme.LineHeightBody)
			available := width - 2
			if !s.Browser.ModuleStageOnly {
				available -= 2 * documentExampleInset
			}
			s.documentExample(c, documentExampleOptions{ID: "foundation-reading", Label: foundationCopy(c.Locale(), "ReadingTypography"), Code: foundationReadingCode, Preview: func() {
				owner := ui.Column(c).Width(min(float32(760), max(float32(0), available))).MinWidth(0).AlignSelf(ui.Center).
					Padding(20).Background(c.Theme().Background).Radius(8)
				reader := ui.Local(owner, "foundation-reading", func() uimarkdown.State { return uimarkdown.State{} })
				owner.Children(func() {
					uimarkdown.MarkdownReader(c, reader, foundationCopy(c.Locale(), "ReadingSource"), uimarkdown.MarkdownReaderOptions{BodySize: uitheme.TokensOf(c).Typography.ReadingSize, Style: s.codeStyle, HideHeader: true})
				})
			}})
		}},
		{ID: "geometry", Title: foundationCopy(s.locale, "Geometry"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, foundationCopy(c.Locale(), "GeometryMeaning")).FontSize(uitheme.TokensOf(c).Typography.Body).LineHeight(uitheme.LineHeightBody)
			s.documentExample(c, documentExampleOptions{ID: "foundation-geometry", Label: foundationCopy(c.Locale(), "Geometry"), Code: foundationGeometryCode, Preview: func() {
				t := c.Theme()
				p := uitheme.TokensOf(c)
				barColor := t.Accent
				if uitheme.ModeOf(t) == uitheme.AppearanceBlack {
					barColor = t.Text
				}
				ui.Column(c).FillWidth().Gap(20).Children(func() {
					// Spacing scale
					ui.Column(c).FillWidth().Gap(8).Children(func() {
						ui.Text(c, foundationCopy(c.Locale(), "SpacingScaleTitle")).FontSize(uitheme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(t.TextMuted)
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
							c.Key(sp.name)
							ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
								ui.Text(c, fmt.Sprintf("%s · %g", sp.name, sp.val)).Font(uitheme.TokensOf(c).Typography.MonoFont).FontSize(11).TextColor(p.Text.Secondary).Width(136)
								ui.Box(c).Width(sp.val * 4).Height(10).Radius(2).Background(barColor)
							})
						}
					})
					// Radii and icons
					ui.Row(c).FillWidth().Wrap().Gap(24).AlignItems(ui.Start).Children(func() {
						ui.Column(c).Gap(8).Children(func() {
							ui.Text(c, foundationCopy(c.Locale(), "RadiiTitle")).FontSize(uitheme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(t.TextMuted)
							ui.Row(c).Wrap().Gap(12).Children(func() {
								for _, rad := range []struct {
									name string
									val  float32
								}{
									{"CapacityTrackRadius", uitheme.CapacityTrackRadius},
									{"t.Radius", t.Radius},
									{"RadiusPanel", uitheme.TokensOf(c).Radius.Panel},
								} {
									c.Key(rad.name)
									ui.Column(c).Gap(uitheme.SpaceMicro).AlignItems(ui.Start).Children(func() {
										ui.Box(c).Size(44, 32).Radius(rad.val).Background(t.Surface).Border(1, t.Border)
										ui.Text(c, fmt.Sprintf("%s · %g", rad.name, rad.val)).Font(uitheme.TokensOf(c).Typography.MonoFont).FontSize(11).TextColor(p.Text.Secondary)
									})
								}
							})
						})
						ui.Column(c).Gap(8).Children(func() {
							ui.Text(c, foundationCopy(c.Locale(), "IconsTitle")).FontSize(uitheme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(t.TextMuted)
							ui.Row(c).Wrap().Gap(16).AlignItems(ui.End).Children(func() {
								for _, ic := range []struct {
									name string
									val  float32
								}{
									{"IconSmall", uitheme.IconSmall},
									{"IconDefault", uitheme.IconDefault},
									{"IconLarge", uitheme.IconLarge},
								} {
									c.Key(ic.name)
									ui.Column(c).Gap(uitheme.SpaceMicro).AlignItems(ui.Start).Children(func() {
										ui.Icon(c, icons.Sparkles()).Size(ic.val, ic.val).TextColor(t.Text)
										ui.Text(c, fmt.Sprintf("%s · %g", ic.name, ic.val)).Font(uitheme.TokensOf(c).Typography.MonoFont).FontSize(11).TextColor(p.Text.Secondary)
									})
								}
							})
						})
					})
					// Capacity rails
					ui.Column(c).FillWidth().Gap(8).Children(func() {
						ui.Text(c, foundationCopy(c.Locale(), "CapacityRailTitle")).FontSize(uitheme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(t.TextMuted)
						for _, rail := range []struct {
							name string
							h    float32
						}{
							{"CapacityTrackHeight", uitheme.CapacityTrackHeight},
							{"CapacityTrackCompactHeight", uitheme.CapacityTrackCompactHeight},
						} {
							c.Key(rail.name)
							r := min(uitheme.CapacityTrackRadius, rail.h/2)
							ui.Row(c).FillWidth().Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
								ui.Text(c, fmt.Sprintf("%s · %g", rail.name, rail.h)).Font(uitheme.TokensOf(c).Typography.MonoFont).FontSize(11).TextColor(p.Text.Secondary).Width(210)
								ui.Row(c).Width(160).Height(rail.h).Radius(r).Background(p.Surface.Inset).Border(1, t.Border).Clip().Children(func() {
									ui.Box(c).Width(104).Height(rail.h).Background(t.Accent)
								})
							})
						}
					})
				})
			}})
		}},
		{ID: "sizes", Title: foundationCopy(s.locale, "Sizes"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, foundationCopy(c.Locale(), "SizesMeaning")).FontSize(uitheme.TokensOf(c).Typography.Body).LineHeight(uitheme.LineHeightBody)
			owner := ui.Column(c).FillWidth()
			last := ui.Local(owner, "size-sample", func() string { return "" })
			owner.Children(func() {
				s.documentExample(c, documentExampleOptions{ID: "foundation-sizes", Label: foundationCopy(c.Locale(), "Sizes"), Code: "for _, size := range []button.Size{button.Small, button.Medium, button.Large} {\n    button.Button(c, label, button.Options{Style: button.Style{Size: size}})\n}", Preview: func() {
					tok := uitheme.TokensOf(c)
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
					ui.Column(c).FillWidth().Gap(uitheme.SpaceControl).Children(func() {
						button.ActionGroup(c).Children(func() {
							for _, item := range scaleItems {
								label := galleryText(c.Locale(), "foundation"+item.key, map[string]any{"height": fmt.Sprintf("%g", item.size.Height())})
								c.Key(item.key)
								button.Button(c, label, button.Options{Style: button.Style{Size: item.size}}).OnClick(func() { *last = label })
							}
						})
						ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceTight).AlignItems(ui.Stretch).Children(func() {
							for _, item := range scaleItems {
								c.Key("guide-" + item.key)
								label := galleryText(c.Locale(), "foundation"+item.key, map[string]any{"height": fmt.Sprintf("%g", item.size.Height())})
								tok.ApplyPanel(ui.Column(c).Grow(1).MinWidth(176).Padding(uitheme.SpaceTight, uitheme.SpaceControl).Gap(uitheme.SpaceMicro)).Children(func() {
									ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(uitheme.SpaceInline).Children(func() {
										uitheme.TokensOf(c).Typography.Apply(ui.Text(c, label), uitheme.TextLabel).FontWeight(600).TextColor(tok.Text.Primary)
										uitheme.TokensOf(c).Typography.Apply(ui.Text(c, item.token), uitheme.TextMono).TextColor(tok.Text.Tertiary)
									})
									uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), item.guideKey)), uitheme.TextCaption).TextColor(tok.Text.Secondary)
								})
							}
						})
					})
				}, Feedback: func() {
					if *last != "" {
						ui.Text(c, *last).FontSize(uitheme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
					}
				}})
			})
		}},
	}
}

type foundationToolbar struct {
	Fast, Edit, Applied bool
}

const foundationSurfaceCode = `// Construct one coherent appearance per window and adopt it once per build pass.
appearance := theme.NewAppearance(theme.AppearanceOptions{
    Mode:         theme.AppearanceBlack, // OLED: #000000 surfaces + neutral strokes
    HighContrast: false,
})
theme.Adopt(c, appearance)

tok := theme.TokensOf(c)
tok.ApplyFloating(ui.Column(c)).
    Padding(theme.SpaceControl).Children(func() {
    ui.Text(c, "OLED panel").TextColor(tok.Text.Primary)
    ui.Text(c, "Zero gray fill; boundaries rely on space and strokes.").TextColor(tok.Text.Secondary)
})`

const foundationColorsCode = `p, t := theme.TokensOf(c), c.Theme()
for _, color := range []ui.Color{
    p.Brand.Primary, t.Accent, t.Danger, p.Action.DangerFill, t.Success, t.Warning,
} {
    ui.Box(c).Size(44, 24).Radius(t.Radius).Background(color)
}
// Text hierarchy on the window canvas: t.Text, p.Text.Secondary, p.Text.Tertiary, p.Muted.`

const foundationGeometryCode = `// Shared spacing, radius, icon and capacity-rail tokens from ui/theme.
ui.Column(c).Gap(theme.SpaceControl).Padding(theme.SpaceSection).
    Radius(theme.TokensOf(c).Radius.Panel).Children(func() {
    ui.Icon(c, icons.Sparkles()).Size(theme.IconDefault, theme.IconDefault)
    ui.Box(c).Height(theme.CapacityTrackHeight).Radius(theme.CapacityTrackRadius)
})`

const foundationTypeCode = `ui.Column(c).FillWidth().Gap(16).Children(func() {
    ui.Column(c).FillWidth().Gap(8).Children(func() {
        ui.Text(c, role).FontSize(theme.TokensOf(c).Typography.Caption).
            LineHeight(theme.LineHeightCaption)
        ui.Text(c, title).FontSize(theme.TokensOf(c).Typography.Title).FontWeight(600).
            LineHeight(theme.LineHeightHeading)
    })
    ui.Column(c).FillWidth().Gap(8).Children(func() {
        ui.Text(c, section).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600).
            LineHeight(theme.LineHeightHeading)
        ui.Column(c).FillWidth().Gap(4).Children(func() {
            ui.Text(c, body).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(theme.LineHeightBody)
            ui.Text(c, help).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(theme.LineHeightBody)
        })
    })
    // Supporting metadata forms a separate group, not another heading level.
    ui.Text(c, metadata).FontSize(theme.TokensOf(c).Typography.Caption).LineHeight(theme.LineHeightCaption)
})`

const foundationReadingCode = `// Retain one reader per original document/window, outside View.
// The host bounds its surface to the available width, up to 760 DIP,
// and supplies 20 DIP inner padding, as in the Markdown gallery.
markdown.MarkdownReader(c.Key("reading"), &reader, source,
    markdown.MarkdownReaderOptions{BodySize: theme.TokensOf(c).Typography.ReadingSize, HideHeader: true},
)
// Body 16 / line height 1.7; the heading and spacing ratios scale together.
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
    c.Key(action.label)
    button.Button(c, action.label, button.Options{
        Style: button.Style{Variant: action.variant},
    })
}`

const foundationStatesCode = `button.Button(c, "Ready", button.Options{
    Style: button.Style{Variant: button.Primary},
})
button.LoadingButton(c, "Processing", button.Options{
    Style: button.Style{
        Variant: button.Primary, Busy: true, ReduceMotion: true,
    },
})
button.Button(c, "Unavailable", button.Options{
    Style: button.Style{Variant: button.Primary, Disabled: true},
})
// selected belongs to the caller; it starts true in this example.
button.ToggleButton(c, &selected, "Fast mode", button.Options{
    Icon: icons.Zap(),
})`

const foundationCompositionCode = `// Keep fast, edit and applied on the caller's model. Start fast = true.
button.ActionGroup(c).Gap(12).Children(func() {
    c.Key("mode")
    button.ModeButton(c, &edit,
        button.ButtonMode{Label: "Review", Icon: icons.Eye()},
        button.ButtonMode{Label: "Edit", Icon: icons.Pencil()},
        button.Style{},
    )
    c.Key("fast")
    button.ToggleButton(c, &fast, "Fast", button.Options{Icon: icons.Zap()})
    c.Key("apply")
    button.Button(c, "Apply changes", button.Options{
        Style: button.Style{Variant: button.Primary}, Icon: icons.Check(),
    }).OnClick(func() { applied = true })
})`
