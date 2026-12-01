package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

// --- DesignFoundation-02: Semantic Color System & WCAG Matrix ---

type foundationThreeModesCache struct {
	ready  bool
	key    uitheme.AppearanceOptions
	tokens [3]uitheme.Tokens
}

func (cache *foundationThreeModesCache) ensure(baseOpts uitheme.AppearanceOptions) [3]uitheme.Tokens {
	key := baseOpts
	key.Mode = ""
	key.LightPreset = uitheme.PresetMoon
	key.DarkPreset = uitheme.PresetMoon
	if cache.ready && cache.key == key {
		return cache.tokens
	}
	cache.key = key
	for i, mode := range [3]uitheme.AppearanceMode{uitheme.AppearanceLight, uitheme.AppearanceDark, uitheme.AppearanceBlack} {
		opts := key
		opts.Mode = mode
		cache.tokens[i] = uitheme.NewAppearance(opts).Tokens()
	}
	cache.ready = true
	return cache.tokens
}

func (s *State) foundationColorSystemSections() []documentSection {
	return []documentSection{
		s.foundationThemeTryOnSection(),
		{ID: "three-modes", Title: foundationCopy(s.locale, "ThreeModesTitle"), Body: func(c *ui.Context, width float32) {
			uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "ThreeModesMeaning")), uitheme.TextBody)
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
					row := ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceControl).AlignItems(ui.Stretch)
					cache := ui.Local(row, "foundation-three-modes-cache", func() foundationThreeModesCache { return foundationThreeModesCache{} })
					tokens := cache.ensure(s.currentAppearanceOptions())
					row.Children(func() {
						for i, item := range modes {
							c.Key(string(item.mode))
							renderAppearanceMiniature(c, tokens[i], foundationCopy(c.Locale(), item.titleKey), foundationCopy(c.Locale(), item.detailKey))
						}
					})
				},
			})
		}},
		{ID: "status-tones", Title: foundationCopy(s.locale, "StatusTonesTitle"), Body: func(c *ui.Context, width float32) {
			uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "StatusTonesMeaning")), uitheme.TextBody)
			s.documentExample(c, documentExampleOptions{
				ID:    "foundation-status-tones",
				Label: foundationCopy(c.Locale(), "StatusTonesTitle"),
				Code:  foundationStatusTonesCode,
				Preview: func() {
					tok := uitheme.TokensOf(c)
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
			tok := uitheme.TokensOf(c)
			uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "AccentTonesMeaning")), uitheme.TextBody)
			tok.ApplyInset(ui.Row(c).FillWidth().Padding(uitheme.SpaceTight, uitheme.SpaceControl).Gap(uitheme.SpaceTight).AlignItems(ui.Start)).Children(func() {
				ui.Icon(c, icons.Info()).Size(uitheme.IconSmall, uitheme.IconSmall).TextColor(tok.Text.Secondary).Margin(2, 0, 0, 0).Shrink(0)
				uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "StatusVsAccentNote")), uitheme.TextCaption).TextColor(tok.Text.Secondary).Grow(1).MinWidth(0)
			})
			s.documentExample(c, documentExampleOptions{
				ID:    "foundation-accent-tones",
				Label: foundationCopy(c.Locale(), "AccentTonesTitle"),
				Code:  foundationAccentTonesCode,
				Preview: func() {
					tok := uitheme.TokensOf(c)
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
			uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "LiveCatalogMeaning")), uitheme.TextBody)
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
						tok := uitheme.TokensOf(c)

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
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "HighContrastHint")), uitheme.TextCaption).TextColor(tok.Text.Tertiary)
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

									row := ui.Button(c, "").FillWidth().Padding(uitheme.SpaceTight, uitheme.SpaceControl).Radius(uitheme.TokensOf(c).Radius.Control).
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
												swatch := ui.Box(c).Size(24, 24).Radius(uitheme.TokensOf(c).Radius.Small)
												if spec.IsStroke {
													swatch.Background(tok.Surface.Canvas).Border(uitheme.BorderWidthStrong, spec.Color)
												} else {
													swatch.Background(spec.Color).Border(uitheme.BorderWidthBase, tok.Border.Subtle)
												}
												ui.Column(c).Gap(uitheme.SpaceHairline).AlignItems(ui.Start).Children(func() {
													uitheme.TokensOf(c).Typography.Apply(ui.Text(c, spec.Name), uitheme.TextLabel).TextColor(tok.Text.Primary)
													uitheme.TokensOf(c).Typography.Apply(ui.Text(c, spec.GoExpr), uitheme.TextMono).TextColor(tok.Text.Secondary)
												})
											})
											ui.Row(c).Wrap().Gap(uitheme.SpaceTight).AlignItems(ui.Center).Children(func() {
												uitheme.TokensOf(c).Typography.Apply(ui.Text(c, fmt.Sprintf("L %s · D %s · B %s", hexL, hexD, hexB)), uitheme.TextMono).TextColor(tok.Text.Tertiary)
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
													uitheme.TokensOf(c).ApplyToneSurface(ui.Box(c).Padding(uitheme.SpaceHairline, uitheme.SpaceInline), badgeTone, false).Children(func() {
														uitheme.TokensOf(c).Typography.Apply(ui.Text(c, badgeLabel), uitheme.TextMono).TextColor(badgeTone.Text)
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
						tok := uitheme.TokensOf(c)
						switch {
						case receipt.failed:
							uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "CopyFailed")), uitheme.TextCaption).TextColor(tok.Status.Danger.Text)
						case receipt.value != "":
							uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "CopiedToken")+": "+receipt.value), uitheme.TextCode).TextColor(tok.Status.Success.Text)
						default:
							uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "CopyHint")), uitheme.TextCaption).TextColor(tok.Text.Tertiary)
						}
					},
				})
			})
		}},
		{ID: "chart-series", Title: foundationCopy(s.locale, "ChartSeriesTitle"), Body: func(c *ui.Context, width float32) {
			uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "ChartSeriesMeaning")), uitheme.TextBody)
			s.documentExample(c, documentExampleOptions{
				ID:    "foundation-chart-series",
				Label: foundationCopy(c.Locale(), "ChartSeriesTitle"),
				Code:  foundationChartSeriesCode,
				Preview: func() {
					tok := uitheme.TokensOf(c)
					names := [8]string{"Sky", "Mint", "Clay", "Amber", "Lavender", "Coral", "Teal", "Lime"}
					ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceTight).Children(func() {
						for i, col := range tok.Chart.Series {
							c.Key(names[i])
							// Measure against Surface.Base (the card face this swatch sits on).
							ratio := uitheme.ContrastRatio(col, tok.Surface.Base)
							grade := uitheme.ContrastGradeFor(ratio, uitheme.ContrastRequireNonText)
							tok.ApplyPanel(ui.Column(c).MinWidth(138).Padding(uitheme.SpaceTight, uitheme.SpaceControl).Gap(uitheme.SpaceMicro)).Children(func() {
								ui.Box(c).FillWidth().Height(14).Radius(uitheme.TokensOf(c).Radius.Small).Background(col)
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, fmt.Sprintf("[%d] %s", i, names[i])), uitheme.TextLabel).TextColor(tok.Text.Primary)
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, fmt.Sprintf("%s · %.1f:1 %s", uitheme.FormatHex(col), ratio, grade)), uitheme.TextMono).TextColor(tok.Text.Tertiary)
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
					uitheme.TokensOf(c).ApplyToneSurface(ui.Row(c).Padding(uitheme.SpaceMicro, uitheme.SpaceTight).Gap(uitheme.SpaceInline).AlignItems(ui.Center), item.tone, false).Children(func() {
						ui.Box(c).Size(8, 8).Radius(uitheme.RadiusPill).Background(item.tone.Mark)
						uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), item.nameKey)), uitheme.TextLabel).TextColor(item.tone.Text)
					})
					// Solid high-emphasis pill
					uitheme.TokensOf(c).ApplyToneSurface(ui.Row(c).Padding(uitheme.SpaceMicro, uitheme.SpaceTight).AlignItems(ui.Center), item.tone, true).Children(func() {
						uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "ToneSolid")), uitheme.TextCaption).FontWeight(500).TextColor(item.tone.OnFill)
					})
				})
				ui.Row(c).Wrap().Gap(uitheme.SpaceControl).AlignItems(ui.Center).Children(func() {
					uitheme.TokensOf(c).Typography.Apply(ui.Text(c, fmt.Sprintf("Text %s · %.1f:1 %s", uitheme.FormatHex(item.tone.Text), textRatio, uitheme.ContrastGradeFor(textRatio, uitheme.ContrastRequireText))), uitheme.TextMono).TextColor(tok.Text.Secondary)
					uitheme.TokensOf(c).Typography.Apply(ui.Text(c, fmt.Sprintf("Fill %s · %.1f:1 %s", uitheme.FormatHex(item.tone.Fill), fillRatio, uitheme.ContrastGradeFor(fillRatio, uitheme.ContrastRequireText))), uitheme.TextMono).TextColor(tok.Text.Tertiary)
				})
			})
		}
	})
}

func renderAppearanceMiniature(c *ui.Context, tok uitheme.Tokens, title, description string) {
	ui.Column(c).Grow(1).MinWidth(210).MaxWidthPercent(100).Padding(uitheme.SpaceControl).Gap(uitheme.SpaceTight).
		Radius(uitheme.TokensOf(c).Radius.Panel).Background(tok.Surface.Canvas).Border(uitheme.BorderWidthBase, tok.Border.Base).Children(func() {
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			uitheme.TokensOf(c).Typography.Apply(ui.Text(c, title), uitheme.TextLabel).FontWeight(600).TextColor(tok.Text.Primary)
			uitheme.TokensOf(c).Typography.Apply(ui.Text(c, uitheme.FormatHex(tok.Surface.Canvas)), uitheme.TextMono).TextColor(tok.Text.Tertiary)
		})
		uitheme.TokensOf(c).Typography.Apply(ui.Text(c, description), uitheme.TextCaption).TextColor(tok.Text.Secondary)
		// Base panel + Inset well specimen
		ui.Column(c).FillWidth().Padding(uitheme.SpaceTight).Gap(uitheme.SpaceInline).
			Radius(uitheme.TokensOf(c).Radius.Card).Background(tok.Surface.Base).Border(uitheme.BorderWidthBase, tok.Border.Subtle).Children(func() {
			uitheme.TokensOf(c).Typography.Apply(ui.Text(c, "Base · "+uitheme.FormatHex(tok.Surface.Base)), uitheme.TextMono).TextColor(tok.Text.Secondary)
			ui.Box(c).FillWidth().Padding(uitheme.SpaceMicro, uitheme.SpaceTight).
				Radius(uitheme.TokensOf(c).Radius.Small).Background(tok.Surface.Inset).Border(uitheme.BorderWidthBase, tok.Border.Control).Children(func() {
				uitheme.TokensOf(c).Typography.Apply(ui.Text(c, "Inset · "+uitheme.FormatHex(tok.Surface.Inset)), uitheme.TextMono).TextColor(tok.Text.Tertiary)
			})
		})
		// Action + status chips
		ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceInline).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Padding(uitheme.SpaceMicro, uitheme.SpaceTight).Radius(uitheme.TokensOf(c).Radius.Control).Background(tok.Action.Primary).Children(func() {
				uitheme.TokensOf(c).Typography.Apply(ui.Text(c, "Primary"), uitheme.TextCaption).FontWeight(500).TextColor(tok.Action.OnPrimary)
			})
			ui.Box(c).Padding(uitheme.SpaceMicro, uitheme.SpaceTight).Radius(uitheme.TokensOf(c).Radius.Control).
				Background(tok.Status.Success.Surface).Border(uitheme.BorderWidthBase, tok.Status.Success.Border).Children(func() {
				uitheme.TokensOf(c).Typography.Apply(ui.Text(c, "OK"), uitheme.TextCaption).TextColor(tok.Status.Success.Text)
			})
			ui.Box(c).Padding(uitheme.SpaceMicro, uitheme.SpaceTight).Radius(uitheme.TokensOf(c).Radius.Control).
				Background(tok.Status.Warning.Surface).Border(uitheme.BorderWidthBase, tok.Status.Warning.Border).Children(func() {
				uitheme.TokensOf(c).Typography.Apply(ui.Text(c, "Warn"), uitheme.TextCaption).TextColor(tok.Status.Warning.Text)
			})
			ui.Box(c).Padding(uitheme.SpaceMicro, uitheme.SpaceTight).Radius(uitheme.TokensOf(c).Radius.Control).
				Background(tok.Status.Danger.Surface).Border(uitheme.BorderWidthBase, tok.Status.Danger.Border).Children(func() {
				uitheme.TokensOf(c).Typography.Apply(ui.Text(c, "Risk"), uitheme.TextCaption).TextColor(tok.Status.Danger.Text)
			})
		})
		// Focus & brand bar
		ui.Row(c).FillWidth().Gap(uitheme.SpaceInline).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(12, 12).Radius(uitheme.RadiusPill).Background(tok.Brand.Primary)
			ui.Box(c).Grow(1).Height(4).Radius(uitheme.TokensOf(c).Radius.Micro).Background(tok.Focus.Ring)
		})
	})
}

const foundationThreeModesCode = `// Resolve semantic tokens live for any appearance without hardcoding hex values.
light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Tokens()
dark  := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Tokens()
black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Tokens()
_ = []ui.Color{light.Surface.Base, dark.Surface.Base, black.Surface.Base}`

const foundationStatusTonesCode = `tok := theme.TokensFor(c.Theme())
theme.TokensOf(c).ApplyToneSurface(ui.Row(c).Padding(theme.SpaceMicro, theme.SpaceTight), tok.Status.Success, false).Children(func() {
    theme.TokensOf(c).Typography.Apply(ui.Text(c, "Healthy"),theme.TextLabel).TextColor(tok.Status.Success.Text)
})
theme.TokensOf(c).ApplyToneSurface(ui.Row(c).Padding(theme.SpaceMicro, theme.SpaceTight), tok.Status.Danger, true).Children(func() {
    theme.TokensOf(c).Typography.Apply(ui.Text(c, "Breach"),theme.TextCaption).TextColor(tok.Status.Danger.OnFill)
})`

const foundationAccentTonesCode = `tok := theme.TokensFor(c.Theme())
theme.TokensOf(c).ApplyToneSurface(ui.Row(c).Padding(theme.SpaceMicro, theme.SpaceTight), tok.Accent.Purple, false).Children(func() {
    theme.TokensOf(c).Typography.Apply(ui.Text(c, "Reasoning"),theme.TextLabel).TextColor(tok.Accent.Purple.Text)
})
theme.TokensOf(c).ApplyToneInteractive(ui.Row(c).Padding(theme.SpaceMicro, theme.SpaceTight), tok.Accent.Teal, false, true, false).Children(func() {
    theme.TokensOf(c).Typography.Apply(ui.Text(c, "Streaming"),theme.TextLabel).TextColor(tok.Accent.Teal.Text)
})`

const foundationLiveCatalogCode = `// Enumerate every semantic token from the adopted appearance and verify WCAG ratios live.
for _, spec := range appearance.Catalog() {
    if spec.Contrast != theme.ContrastUnchecked {
        ratio := theme.ContrastRatio(spec.Color, spec.Against)
        _ = theme.ContrastGradeFor(ratio, spec.Contrast)
    }
}`

const foundationChartSeriesCode = `tok := theme.TokensFor(c.Theme())
for i, color := range tok.Chart.Series {
    c.Key(i)
    ui.Box(c).Size(24, 12).Radius(theme.TokensOf(c).Radius.Small).Background(color)
}`
