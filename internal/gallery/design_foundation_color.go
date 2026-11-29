package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

// --- DesignFoundation-02: Semantic Color System & WCAG Matrix ---

func (s *State) foundationColorSystemSections() []documentSection {
	return []documentSection{
		{ID: "three-modes", Title: foundationCopy(s.locale, "ThreeModesTitle"), Body: func(c *ui.Context, width float32) {
			uitheme.TypeBody.Apply(ui.Text(c, foundationCopy(c.Locale(), "ThreeModesMeaning")))
			s.documentExample(c, documentExampleOptions{
				ID:    "foundation-three-modes",
				Label: foundationCopy(c.Locale(), "ThreeModesTitle"),
				Code:  foundationThreeModesCode,
				Preview: func() {
					modes := []struct {
						mode      uitheme.AppearanceMode
						titleKey  string
						detailKey string
					}{
						{uitheme.AppearanceLight, "ModeMoonLight", "ModeMoonLightDesc"},
						{uitheme.AppearanceDark, "ModeMoonDark", "ModeMoonDarkDesc"},
						{uitheme.AppearanceBlack, "ModeOLEDBlack", "ModeOLEDBlackDesc"},
					}
					baseOpts := s.currentAppearanceOptions()
					ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceControl).AlignItems(ui.Stretch).Children(func() {
						for _, item := range modes {
							c.Key(string(item.mode))
							opts := baseOpts
							opts.Mode = item.mode
							tok := uitheme.TokensForOptions(opts)
							renderAppearanceMiniature(c, tok, foundationCopy(c.Locale(), item.titleKey), foundationCopy(c.Locale(), item.detailKey))
						}
					})
				},
			})
		}},
		{ID: "status-tones", Title: foundationCopy(s.locale, "StatusTonesTitle"), Body: func(c *ui.Context, width float32) {
			uitheme.TypeBody.Apply(ui.Text(c, foundationCopy(c.Locale(), "StatusTonesMeaning")))
			s.documentExample(c, documentExampleOptions{
				ID:    "foundation-status-tones",
				Label: foundationCopy(c.Locale(), "StatusTonesTitle"),
				Code:  foundationStatusTonesCode,
				Preview: func() {
					tok := uitheme.TokensForAppearance(s.Appearance)
					tones := []foundationToneSpecimen{
						{"neutral", "ToneNeutral", tok.Status.Neutral},
						{"info", "ToneInfo", tok.Status.Info},
						{"success", "ToneSuccess", tok.Status.Success},
						{"warning", "ToneWarning", tok.Status.Warning},
						{"danger", "ToneDanger", tok.Status.Danger},
					}
					renderToneSpecimenList(c, tok, tones)
				},
			})
		}},
		{ID: "accent-tones", Title: foundationCopy(s.locale, "AccentTonesTitle"), Body: func(c *ui.Context, width float32) {
			tok := uitheme.TokensForAppearance(s.Appearance)
			uitheme.TypeBody.Apply(ui.Text(c, foundationCopy(c.Locale(), "AccentTonesMeaning")))
			tok.ApplyInset(ui.Row(c).FillWidth().Padding(uitheme.SpaceTight, uitheme.SpaceControl).Gap(uitheme.SpaceTight).AlignItems(ui.Start)).Children(func() {
				ui.Icon(c, icons.Info()).Size(uitheme.IconSmall, uitheme.IconSmall).TextColor(tok.Text.Secondary).Margin(2, 0, 0, 0).Shrink(0)
				uitheme.TypeCaption.Apply(ui.Text(c, foundationCopy(c.Locale(), "StatusVsAccentNote"))).TextColor(tok.Text.Secondary).Grow(1).MinWidth(0)
			})
			s.documentExample(c, documentExampleOptions{
				ID:    "foundation-accent-tones",
				Label: foundationCopy(c.Locale(), "AccentTonesTitle"),
				Code:  foundationAccentTonesCode,
				Preview: func() {
					tok := uitheme.TokensForAppearance(s.Appearance)
					tones := []foundationToneSpecimen{
						{"brand", "AccentBrand", tok.Accent.Brand},
						{"blue", "AccentBlue", tok.Accent.Blue},
						{"indigo", "AccentIndigo", tok.Accent.Indigo},
						{"purple", "AccentPurple", tok.Accent.Purple},
						{"teal", "AccentTeal", tok.Accent.Teal},
						{"green", "AccentGreen", tok.Accent.Green},
						{"amber", "AccentAmber", tok.Accent.Amber},
						{"rose", "AccentRose", tok.Accent.Rose},
					}
					renderToneSpecimenList(c, tok, tones)
				},
			})
		}},
		{ID: "live-catalog", Title: foundationCopy(s.locale, "LiveCatalogTitle"), Body: func(c *ui.Context, width float32) {
			uitheme.TypeBody.Apply(ui.Text(c, foundationCopy(c.Locale(), "LiveCatalogMeaning")))
			owner := ui.Column(c).FillWidth()
			group := ui.Local(owner, "foundation-catalog-group", func() string { return string(uitheme.GroupSurface) })
			receipt := ui.Local(owner, "foundation-catalog-copied", func() foundationCopyReceipt { return foundationCopyReceipt{} })
			cache := ui.Local(owner, "foundation-catalog-cache", func() foundationCatalogCache { return foundationCatalogCache{} })
			owner.Children(func() {
				s.documentExample(c, documentExampleOptions{
					ID:    "foundation-live-catalog",
					Label: foundationCopy(c.Locale(), "LiveCatalogTitle"),
					Code:  foundationLiveCatalogCode,
					Preview: func() {
						cache.ensure(s.Appearance)
						activeSpecs := cache.activeSpecs
						lightSpecs := cache.lightSpecs
						darkSpecs := cache.darkSpecs
						blackSpecs := cache.blackSpecs
						tok := uitheme.TokensForAppearance(s.Appearance)

						ui.Column(c).FillWidth().Gap(uitheme.SpaceTight).Children(func() {
							// Accessible toggle group filter bar directly above token rows.
							groups := []struct{ id, key string }{
								{string(uitheme.GroupSurface), "GroupSurface"},
								{string(uitheme.GroupBorder), "GroupBorder"},
								{string(uitheme.GroupText), "GroupText"},
								{string(uitheme.GroupDisabled), "GroupDisabled"},
								{string(uitheme.GroupBrand), "GroupBrand"},
								{string(uitheme.GroupAction), "GroupAction"},
								{string(uitheme.GroupStatus), "GroupStatus"},
								{string(uitheme.GroupAccent), "GroupAccent"},
								{string(uitheme.GroupFocus), "GroupFocus"},
								{string(uitheme.GroupSelection), "GroupSelection"},
								{string(uitheme.GroupChart), "GroupChart"},
								{string(uitheme.GroupDiff), "GroupDiff"},
								{string(uitheme.GroupProgress), "GroupProgress"},
								{"all", "GroupAll"},
							}
							ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceInline).AlignItems(ui.Center).Children(func() {
								for _, item := range groups {
									c.Key("grp-" + item.id)
									selected := *group == item.id
									button.ToggleButton(c, &selected, foundationCopy(c.Locale(), item.key), button.Options{
										Style: button.Style{Size: button.Small},
									}).OnChange(func() { *group = item.id })
								}
							})
							ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceControl).AlignItems(ui.Center).Children(func() {
								c.Key("catalog-hc")
								button.ToggleButton(c, &s.HighContrast, foundationCopy(c.Locale(), "HighContrast"), button.Options{
									Style: button.Style{Size: button.Small},
								}).OnChange(func() { s.setHighContrast(s.HighContrast) })
								c.Key("catalog-hcd")
								button.ToggleButton(c, &s.HighContrastDiff, foundationCopy(c.Locale(), "HighContrastDiff"), button.Options{
									Style: button.Style{Size: button.Small},
								}).OnChange(func() { s.setHighContrastDiff(s.HighContrastDiff) })
								uitheme.TypeCaption.Apply(ui.Text(c, foundationCopy(c.Locale(), "HighContrastHint"))).TextColor(tok.Text.Tertiary)
							})
							ui.Column(c).FillWidth().Gap(uitheme.SpaceInline).Children(func() {
								for i, spec := range activeSpecs {
									if *group != "all" && string(spec.Group) != *group {
										continue
									}
									c.Key(spec.Name)
									hexActive := uitheme.FormatHex(spec.Color)
									hexL := uitheme.FormatHex(lightSpecs[i].Color)
									hexD := uitheme.FormatHex(darkSpecs[i].Color)
									hexB := uitheme.FormatHex(blackSpecs[i].Color)

									row := ui.Button(c, "").FillWidth().Padding(uitheme.SpaceTight, uitheme.SpaceControl).Radius(uitheme.RadiusControl).
										Background(tok.Surface.Canvas).Border(uitheme.BorderWidthBase, tok.Border.Subtle).
										Label(spec.Name + " " + spec.GoExpr + " " + hexActive).
										Tooltip(spec.GoExpr + " (" + hexActive + ")").
										OnClick(func() {
											val := spec.GoExpr + " // " + hexActive
											c.WriteClipboardThen(val, func(err error) {
												if err == nil {
													*receipt = foundationCopyReceipt{value: val, failed: false}
												} else {
													*receipt = foundationCopyReceipt{value: "", failed: true}
												}
											})
										})
									if row.Hovered() && !row.Pressed() {
										row.BorderColor(tok.Focus.Ring)
									}
									row.Children(func() {
										ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceControl).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
											ui.Row(c).Gap(uitheme.SpaceTight).AlignItems(ui.Center).Children(func() {
												swatch := ui.Box(c).Size(24, 24).Radius(uitheme.RadiusSmall)
												if spec.IsStroke {
													swatch.Background(tok.Surface.Canvas).Border(uitheme.BorderWidthStrong, spec.Color)
												} else {
													swatch.Background(spec.Color).Border(uitheme.BorderWidthBase, tok.Border.Subtle)
												}
												ui.Column(c).Gap(uitheme.SpaceHairline).AlignItems(ui.Start).Children(func() {
													uitheme.TypeLabel.Apply(ui.Text(c, spec.Name)).TextColor(tok.Text.Primary)
													uitheme.TypeMono.Apply(ui.Text(c, spec.GoExpr)).TextColor(tok.Text.Secondary)
												})
											})
											ui.Row(c).Wrap().Gap(uitheme.SpaceTight).AlignItems(ui.Center).Children(func() {
												uitheme.TypeMono.Apply(ui.Text(c, fmt.Sprintf("L %s · D %s · B %s", hexL, hexD, hexB))).TextColor(tok.Text.Tertiary)
												if spec.Contrast != uitheme.ContrastUnchecked {
													ratio := uitheme.ContrastRatio(spec.Color, spec.Against)
													badgeTone := tok.Status.Success
													if ratio < spec.Contrast.MinRatio() {
														badgeTone = tok.Status.Danger
													}
													grade := uitheme.ContrastGradeFor(ratio, spec.Contrast)
													badgeLabel := fmt.Sprintf("%.1f:1 %s", ratio, grade)
													if spec.AgainstName != "" {
														badgeLabel += " · vs " + spec.AgainstName
													}
													uitheme.ApplyToneSurface(ui.Box(c).Padding(uitheme.SpaceHairline, uitheme.SpaceInline), badgeTone, false).Children(func() {
														uitheme.TypeMono.Apply(ui.Text(c, badgeLabel)).TextColor(badgeTone.Text)
													})
												}
											})
										})
									})
								}
							})
						})
					},
					Feedback: func() {
						tok := uitheme.TokensForAppearance(s.Appearance)
						switch {
						case receipt.failed:
							uitheme.TypeCaption.Apply(ui.Text(c, foundationCopy(c.Locale(), "CopyFailed"))).TextColor(tok.Status.Danger.Text)
						case receipt.value != "":
							uitheme.TypeCode.Apply(ui.Text(c, foundationCopy(c.Locale(), "CopiedToken")+": "+receipt.value)).TextColor(tok.Status.Success.Text)
						default:
							uitheme.TypeCaption.Apply(ui.Text(c, foundationCopy(c.Locale(), "CopyHint"))).TextColor(tok.Text.Tertiary)
						}
					},
				})
			})
		}},
		{ID: "chart-series", Title: foundationCopy(s.locale, "ChartSeriesTitle"), Body: func(c *ui.Context, width float32) {
			uitheme.TypeBody.Apply(ui.Text(c, foundationCopy(c.Locale(), "ChartSeriesMeaning")))
			s.documentExample(c, documentExampleOptions{
				ID:    "foundation-chart-series",
				Label: foundationCopy(c.Locale(), "ChartSeriesTitle"),
				Code:  foundationChartSeriesCode,
				Preview: func() {
					tok := uitheme.TokensForAppearance(s.Appearance)
					names := [8]string{"Sky", "Mint", "Clay", "Amber", "Lavender", "Coral", "Teal", "Lime"}
					ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceTight).Children(func() {
						for i, col := range tok.Chart.Series {
							c.Key(names[i])
							// Measure against Surface.Base (the card face this swatch sits on).
							ratio := uitheme.ContrastRatio(col, tok.Surface.Base)
							grade := uitheme.ContrastGradeFor(ratio, uitheme.ContrastRequireNonText)
							tok.ApplyPanel(ui.Column(c).MinWidth(138).Padding(uitheme.SpaceTight, uitheme.SpaceControl).Gap(uitheme.SpaceMicro)).Children(func() {
								ui.Box(c).FillWidth().Height(14).Radius(uitheme.RadiusSmall).Background(col)
								uitheme.TypeLabel.Apply(ui.Text(c, fmt.Sprintf("[%d] %s", i, names[i]))).TextColor(tok.Text.Primary)
								uitheme.TypeMono.Apply(ui.Text(c, fmt.Sprintf("%s · %.1f:1 %s", uitheme.FormatHex(col), ratio, grade))).TextColor(tok.Text.Tertiary)
							})
						}
					})
				},
			})
		}},
	}
}

type foundationToneSpecimen struct {
	id      string
	nameKey string
	tone    uitheme.Tone
}

func renderToneSpecimenList(c *ui.Context, tok uitheme.Tokens, tones []foundationToneSpecimen) {
	ui.Column(c).FillWidth().Gap(uitheme.SpaceTight).Children(func() {
		for _, item := range tones {
			c.Key(item.id)
			// Pills sit inside an ApplyPanel card whose backing surface is Surface.Base.
			quietBg := uitheme.Composite(item.tone.Surface, tok.Surface.Base)
			textRatio := uitheme.ContrastRatio(item.tone.Text, quietBg)
			fillRatio := uitheme.ContrastRatio(item.tone.OnFill, item.tone.Fill)
			tok.ApplyPanel(ui.Row(c).FillWidth().Wrap().Padding(uitheme.SpaceControl).Gap(uitheme.SpaceControl).AlignItems(ui.Center).Justify(ui.SpaceBetween)).Children(func() {
				ui.Row(c).Wrap().Gap(uitheme.SpaceTight).AlignItems(ui.Center).Children(func() {
					// Quiet semantic pill
					uitheme.ApplyToneSurface(ui.Row(c).Padding(uitheme.SpaceMicro, uitheme.SpaceTight).Gap(uitheme.SpaceInline).AlignItems(ui.Center), item.tone, false).Children(func() {
						ui.Box(c).Size(8, 8).Radius(uitheme.RadiusPill).Background(item.tone.Mark)
						uitheme.TypeLabel.Apply(ui.Text(c, foundationCopy(c.Locale(), item.nameKey))).TextColor(item.tone.Text)
					})
					// Solid high-emphasis pill
					uitheme.ApplyToneSurface(ui.Row(c).Padding(uitheme.SpaceMicro, uitheme.SpaceTight).AlignItems(ui.Center), item.tone, true).Children(func() {
						uitheme.TypeCaption.Apply(ui.Text(c, foundationCopy(c.Locale(), "ToneSolid"))).FontWeight(500).TextColor(item.tone.OnFill)
					})
				})
				ui.Row(c).Wrap().Gap(uitheme.SpaceControl).AlignItems(ui.Center).Children(func() {
					uitheme.TypeMono.Apply(ui.Text(c, fmt.Sprintf("Text %s · %.1f:1 %s", uitheme.FormatHex(item.tone.Text), textRatio, uitheme.ContrastGradeFor(textRatio, uitheme.ContrastRequireText)))).TextColor(tok.Text.Secondary)
					uitheme.TypeMono.Apply(ui.Text(c, fmt.Sprintf("Fill %s · %.1f:1 %s", uitheme.FormatHex(item.tone.Fill), fillRatio, uitheme.ContrastGradeFor(fillRatio, uitheme.ContrastRequireText)))).TextColor(tok.Text.Tertiary)
				})
			})
		}
	})
}

func renderAppearanceMiniature(c *ui.Context, tok uitheme.Tokens, title, description string) {
	ui.Column(c).Grow(1).MinWidth(210).Padding(uitheme.SpaceControl).Gap(uitheme.SpaceTight).
		Radius(uitheme.RadiusPanel).Background(tok.Surface.Canvas).Border(uitheme.BorderWidthBase, tok.Border.Base).Children(func() {
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			uitheme.TypeLabel.Apply(ui.Text(c, title)).FontWeight(600).TextColor(tok.Text.Primary)
			uitheme.TypeMono.Apply(ui.Text(c, uitheme.FormatHex(tok.Surface.Canvas))).TextColor(tok.Text.Tertiary)
		})
		uitheme.TypeCaption.Apply(ui.Text(c, description)).TextColor(tok.Text.Secondary)
		// Base panel + Inset well specimen
		ui.Column(c).FillWidth().Padding(uitheme.SpaceTight).Gap(uitheme.SpaceInline).
			Radius(uitheme.RadiusCard).Background(tok.Surface.Base).Border(uitheme.BorderWidthBase, tok.Border.Subtle).Children(func() {
			uitheme.TypeMono.Apply(ui.Text(c, "Base · "+uitheme.FormatHex(tok.Surface.Base))).TextColor(tok.Text.Secondary)
			ui.Box(c).FillWidth().Padding(uitheme.SpaceMicro, uitheme.SpaceTight).
				Radius(uitheme.RadiusSmall).Background(tok.Surface.Inset).Border(uitheme.BorderWidthBase, tok.Border.Control).Children(func() {
				uitheme.TypeMono.Apply(ui.Text(c, "Inset · "+uitheme.FormatHex(tok.Surface.Inset))).TextColor(tok.Text.Tertiary)
			})
		})
		// Action + status chips
		ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceInline).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Padding(uitheme.SpaceMicro, uitheme.SpaceTight).Radius(uitheme.RadiusControl).Background(tok.Action.Primary).Children(func() {
				uitheme.TypeCaption.Apply(ui.Text(c, "Primary")).FontWeight(500).TextColor(tok.Action.OnPrimary)
			})
			ui.Box(c).Padding(uitheme.SpaceMicro, uitheme.SpaceTight).Radius(uitheme.RadiusControl).
				Background(tok.Status.Success.Surface).Border(uitheme.BorderWidthBase, tok.Status.Success.Border).Children(func() {
				uitheme.TypeCaption.Apply(ui.Text(c, "OK")).TextColor(tok.Status.Success.Text)
			})
			ui.Box(c).Padding(uitheme.SpaceMicro, uitheme.SpaceTight).Radius(uitheme.RadiusControl).
				Background(tok.Status.Warning.Surface).Border(uitheme.BorderWidthBase, tok.Status.Warning.Border).Children(func() {
				uitheme.TypeCaption.Apply(ui.Text(c, "Warn")).TextColor(tok.Status.Warning.Text)
			})
			ui.Box(c).Padding(uitheme.SpaceMicro, uitheme.SpaceTight).Radius(uitheme.RadiusControl).
				Background(tok.Status.Danger.Surface).Border(uitheme.BorderWidthBase, tok.Status.Danger.Border).Children(func() {
				uitheme.TypeCaption.Apply(ui.Text(c, "Risk")).TextColor(tok.Status.Danger.Text)
			})
		})
		// Focus & brand bar
		ui.Row(c).FillWidth().Gap(uitheme.SpaceInline).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(12, 12).Radius(uitheme.RadiusPill).Background(tok.Brand.Primary)
			ui.Box(c).Grow(1).Height(4).Radius(uitheme.RadiusMicro).Background(tok.Focus.Ring)
		})
	})
}

const foundationThreeModesCode = `// Resolve semantic tokens live for any appearance without hardcoding hex values.
light := theme.TokensForOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight})
dark  := theme.TokensForOptions(theme.AppearanceOptions{Mode: theme.AppearanceDark})
black := theme.TokensForOptions(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
_ = []ui.Color{light.Surface.Base, dark.Surface.Base, black.Surface.Base}`

const foundationStatusTonesCode = `tok := theme.TokensFor(c.Theme())
theme.ApplyToneSurface(ui.Row(c).Padding(theme.SpaceMicro, theme.SpaceTight), tok.Status.Success, false).Children(func() {
    theme.TypeLabel.Apply(ui.Text(c, "Healthy")).TextColor(tok.Status.Success.Text)
})
theme.ApplyToneSurface(ui.Row(c).Padding(theme.SpaceMicro, theme.SpaceTight), tok.Status.Danger, true).Children(func() {
    theme.TypeCaption.Apply(ui.Text(c, "Breach")).TextColor(tok.Status.Danger.OnFill)
})`

const foundationAccentTonesCode = `tok := theme.TokensFor(c.Theme())
theme.ApplyToneSurface(ui.Row(c).Padding(theme.SpaceMicro, theme.SpaceTight), tok.Accent.Purple, false).Children(func() {
    theme.TypeLabel.Apply(ui.Text(c, "Reasoning")).TextColor(tok.Accent.Purple.Text)
})
theme.ApplyToneInteractive(ui.Row(c).Padding(theme.SpaceMicro, theme.SpaceTight), tok.Accent.Teal, false, true, false).Children(func() {
    theme.TypeLabel.Apply(ui.Text(c, "Streaming")).TextColor(tok.Accent.Teal.Text)
})`

const foundationLiveCatalogCode = `// Enumerate every semantic token from the adopted appearance and verify WCAG ratios live.
for _, spec := range theme.CatalogForAppearance(appearance) {
    if spec.Contrast != theme.ContrastUnchecked {
        ratio := theme.ContrastRatio(spec.Color, spec.Against)
        _ = theme.ContrastGradeFor(ratio, spec.Contrast)
    }
}`

const foundationChartSeriesCode = `tok := theme.TokensFor(c.Theme())
for i, color := range tok.Chart.Series {
    c.Key(i)
    ui.Box(c).Size(24, 12).Radius(theme.RadiusSmall).Background(color)
}`
