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

func foundationColorSystemCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            775,
		ID:               "foundation-color-system",
		Name:             galleryText("zh-Hans", "catalog_foundation_color_system_name"),
		ShortName:        galleryText("zh-Hans", "catalog_foundation_color_system_short"),
		Purpose:          galleryText("zh-Hans", "catalog_foundation_color_system_purpose"),
		NavigationGroup:  "视觉标准",
		NavigationModule: "设计基础",
		Category:         "基础与动作",
		Topic:            "foundation",
		sourceFile:       "design_foundation_system.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.foundationColorSystemSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			renderFoundationSections(c, s.foundationColorSystemSections(), d.ContentWidth)
		},
	}
}

func foundationScalesCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            776,
		ID:               "foundation-scales",
		Name:             galleryText("zh-Hans", "catalog_foundation_scales_name"),
		ShortName:        galleryText("zh-Hans", "catalog_foundation_scales_short"),
		Purpose:          galleryText("zh-Hans", "catalog_foundation_scales_purpose"),
		NavigationGroup:  "视觉标准",
		NavigationModule: "设计基础",
		Category:         "基础与动作",
		Topic:            "foundation",
		sourceFile:       "design_foundation_system.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.foundationScalesSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			renderFoundationSections(c, s.foundationScalesSections(), d.ContentWidth)
		},
	}
}

func foundationGovernanceCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            777,
		ID:               "foundation-governance",
		Name:             galleryText("zh-Hans", "catalog_foundation_governance_name"),
		ShortName:        galleryText("zh-Hans", "catalog_foundation_governance_short"),
		Purpose:          galleryText("zh-Hans", "catalog_foundation_governance_purpose"),
		NavigationGroup:  "视觉标准",
		NavigationModule: "设计基础",
		Category:         "基础与动作",
		Topic:            "foundation",
		sourceFile:       "design_foundation_system.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.foundationGovernanceSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			renderFoundationSections(c, s.foundationGovernanceSections(), d.ContentWidth)
		},
	}
}

func renderFoundationSections(c *ui.Context, sections []documentSection, width float32) {
	for _, section := range sections {
		c.Key(section.ID)
		ui.Column(c).FillWidth().Gap(uitheme.SpaceControl).Children(func() {
			uitheme.TypeSection.Apply(ui.Text(c, section.Title))
			section.Body(c, width)
		})
	}
}

type foundationCatalogCache struct {
	ready       bool
	opts        uitheme.AppearanceOptions
	activeSpecs []uitheme.TokenSpec
	lightSpecs  []uitheme.TokenSpec
	darkSpecs   []uitheme.TokenSpec
	blackSpecs  []uitheme.TokenSpec
}

func (cache *foundationCatalogCache) ensure(app *uitheme.Appearance) {
	opts := app.Options
	opts.Mode = uitheme.ModeOf(app.Theme)
	if cache.ready && cache.opts == opts {
		return
	}
	cache.opts = opts
	cache.activeSpecs = uitheme.CatalogForAppearance(app)
	lightOpts := opts
	lightOpts.Mode = uitheme.AppearanceLight
	darkOpts := opts
	darkOpts.Mode = uitheme.AppearanceDark
	blackOpts := opts
	blackOpts.Mode = uitheme.AppearanceBlack
	cache.lightSpecs = uitheme.CatalogForAppearance(uitheme.NewAppearance(lightOpts))
	cache.darkSpecs = uitheme.CatalogForAppearance(uitheme.NewAppearance(darkOpts))
	cache.blackSpecs = uitheme.CatalogForAppearance(uitheme.NewAppearance(blackOpts))
	cache.ready = true
}

type foundationCopyReceipt struct {
	value  string
	failed bool
}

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

// --- DesignFoundation-03: Typography, Geometry & Control Alignment ---

func (s *State) foundationScalesSections() []documentSection {
	return []documentSection{
		{ID: "type-ramp", Title: foundationCopy(s.locale, "TypeRampTitle"), Body: func(c *ui.Context, width float32) {
			uitheme.TypeBody.Apply(ui.Text(c, foundationCopy(c.Locale(), "TypeRampMeaning")))
			s.documentExample(c, documentExampleOptions{
				ID:    "foundation-type-ramp",
				Label: foundationCopy(c.Locale(), "TypeRampTitle"),
				Code:  foundationTypeRampCode,
				Preview: func() {
					tok := uitheme.TokensForAppearance(s.Appearance)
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
						{"TypeDisplay", uitheme.TypeDisplay, foundationCopy(c.Locale(), "RampSampleDisplay")},
						{"TypeTitle", uitheme.TypeTitle, foundationCopy(c.Locale(), "RampSampleTitle")},
						{"TypeHeading", uitheme.TypeHeading, foundationCopy(c.Locale(), "RampSampleHeading")},
						{"TypeSection", uitheme.TypeSection, foundationCopy(c.Locale(), "RampSampleSection")},
						{"TypeSubheading", uitheme.TypeSubheading, foundationCopy(c.Locale(), "RampSampleSubheading")},
						{"TypeReading", uitheme.TypeReading, foundationCopy(c.Locale(), "RampSampleReading")},
						{"TypeBody", uitheme.TypeBody, foundationCopy(c.Locale(), "RampSampleBody")},
						{"TypeLabel", uitheme.TypeLabel, foundationCopy(c.Locale(), "RampSampleLabel")},
						{"TypeCaption", uitheme.TypeCaption, foundationCopy(c.Locale(), "RampSampleCaption")},
						{"TypeCode", uitheme.TypeCode, "tok := theme.TokensForAppearance(app)"},
						{"TypeMono", uitheme.TypeMono, liveMonoSample},
					}
					ui.Column(c).FillWidth().Gap(uitheme.SpaceTight).Children(func() {
						// Typeface specimen banner
						tok.ApplyInset(ui.Column(c).FillWidth().Padding(uitheme.SpaceControl).Gap(uitheme.SpaceMicro)).Children(func() {
							uitheme.TypeMono.Apply(ui.Text(c, "Geist + Noto Sans SC")).TextColor(tok.Text.Tertiary)
							uitheme.TypeTitle.Apply(ui.Text(c, "Aa 永 0123456789")).TextColor(tok.Text.Primary)
							uitheme.TypeCaption.Apply(ui.Text(c, "ABCDEFGHIJKLMNOPQRSTUVWXYZ  abcdefghijklmnopqrstuvwxyz  0123456789")).TextColor(tok.Text.Secondary)
						})
						for _, item := range ramp {
							c.Key(item.name)
							tok.ApplyPanel(ui.Column(c).FillWidth().Padding(uitheme.SpaceTight, uitheme.SpaceControl).Gap(uitheme.SpaceMicro)).Children(func() {
								ui.Row(c).FillWidth().Wrap().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
									uitheme.TypeMono.Apply(ui.Text(c, "theme."+item.name)).TextColor(tok.Brand.Text)
									specText := fmt.Sprintf("%g DIP · lh %g · w%d", item.style.Size, item.style.LineHeight, item.style.Weight)
									if item.style.Mono {
										specText += " · mono"
									}
									uitheme.TypeMono.Apply(ui.Text(c, specText)).TextColor(tok.Text.Tertiary)
								})
								sampleText := item.sample
								if !item.style.Mono {
									sampleText = fmt.Sprintf("%g · %s", item.style.Size, item.sample)
								}
								item.style.Apply(ui.Text(c, sampleText)).TextColor(tok.Text.Primary)
							})
						}
					})
				},
			})
		}},
		{ID: "space-radius", Title: foundationCopy(s.locale, "SpaceRadiusTitle"), Body: func(c *ui.Context, width float32) {
			uitheme.TypeBody.Apply(ui.Text(c, foundationCopy(c.Locale(), "SpaceRadiusMeaning")))
			s.documentExample(c, documentExampleOptions{
				ID:    "foundation-space-radius",
				Label: foundationCopy(c.Locale(), "SpaceRadiusTitle"),
				Code:  foundationSpaceRadiusCode,
				Preview: func() {
					tok := uitheme.TokensForAppearance(s.Appearance)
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
						{"RadiusMicro", uitheme.RadiusMicro},
						{"RadiusSmall", uitheme.RadiusSmall},
						{"RadiusControl", uitheme.RadiusControl},
						{"RadiusCard", uitheme.RadiusCard},
						{"RadiusPanel", uitheme.RadiusPanel},
						{"RadiusPill", uitheme.RadiusPill},
					}
					ui.Column(c).FillWidth().Gap(uitheme.SpacePanel).Children(func() {
						ui.Column(c).FillWidth().Gap(uitheme.SpaceInline).Children(func() {
							uitheme.TypeCaption.Apply(ui.Text(c, foundationCopy(c.Locale(), "FullSpacingScaleTitle"))).FontWeight(600).TextColor(tok.Text.Tertiary)
							for _, sp := range spaces {
								c.Key(sp.name)
								ui.Row(c).FillWidth().Gap(uitheme.SpaceControl).AlignItems(ui.Center).Children(func() {
									uitheme.TypeMono.Apply(ui.Text(c, fmt.Sprintf("%s · %g", sp.name, sp.val))).TextColor(tok.Text.Secondary).Width(148)
									ui.Box(c).Width(sp.val * 4).Height(10).Radius(uitheme.RadiusMicro).Background(barColor)
								})
							}
						})
						ui.Column(c).FillWidth().Gap(uitheme.SpaceTight).Children(func() {
							uitheme.TypeCaption.Apply(ui.Text(c, foundationCopy(c.Locale(), "RadiiTitle"))).FontWeight(600).TextColor(tok.Text.Tertiary)
							ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceControl).Children(func() {
								for _, rad := range radii {
									c.Key(rad.name)
									ui.Column(c).Gap(uitheme.SpaceMicro).AlignItems(ui.Start).Children(func() {
										ui.Box(c).Size(52, 32).Radius(rad.val).Background(tok.Surface.Base).Border(uitheme.BorderWidthBase, tok.Border.Base)
										uitheme.TypeMono.Apply(ui.Text(c, fmt.Sprintf("%s · %g", rad.name, rad.val))).TextColor(tok.Text.Secondary)
									})
								}
							})
						})
						// Concentric nested radius specimen accounting for outer 1 DIP border.
						ui.Column(c).FillWidth().Gap(uitheme.SpaceTight).Children(func() {
							uitheme.TypeCaption.Apply(ui.Text(c, foundationCopy(c.Locale(), "ConcentricRadiusTitle"))).FontWeight(600).TextColor(tok.Text.Tertiary)
							ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceControl).Children(func() {
								pairs := []struct {
									label      string
									outer, pad float32
								}{
									{"Panel", uitheme.RadiusPanel, uitheme.SpaceHairline},
									{"Card", uitheme.RadiusCard, uitheme.SpaceHairline},
								}
								for _, p := range pairs {
									c.Key(p.label)
									inner := uitheme.NestedRadius(p.outer, p.pad+uitheme.BorderWidthBase)
									formula := fmt.Sprintf("%s %g - (pad %g + border %g) -> %g", p.label, p.outer, p.pad, uitheme.BorderWidthBase, inner)
									ui.Box(c).Padding(p.pad).Radius(p.outer).Background(tok.Surface.Base).Border(uitheme.BorderWidthBase, tok.Border.Base).Children(func() {
										ui.Box(c).Padding(uitheme.SpaceTight, uitheme.SpaceControl).Radius(inner).Background(tok.Surface.Inset).Border(uitheme.BorderWidthBase, tok.Border.Subtle).Children(func() {
											uitheme.TypeMono.Apply(ui.Text(c, formula)).TextColor(tok.Text.Secondary)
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
			uitheme.TypeBody.Apply(ui.Text(c, foundationCopy(c.Locale(), "ElevationShadowsMeaning")))
			s.documentExample(c, documentExampleOptions{
				ID:    "foundation-elevation-shadows",
				Label: foundationCopy(c.Locale(), "ElevationShadowsTitle"),
				Code:  foundationElevationShadowsCode,
				Preview: func() {
					tok := uitheme.TokensForAppearance(s.Appearance)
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
								Radius(uitheme.RadiusCard).Background(lv.surface).Border(uitheme.BorderWidthBase, lv.border)
							lv.shadow.Apply(card).Children(func() {
								uitheme.TypeMono.Apply(ui.Text(c, lv.name)).TextColor(tok.Text.Primary)
								uitheme.TypeMono.Apply(ui.Text(c, spec)).TextColor(tok.Text.Tertiary)
							})
						}
					})
				},
			})
		}},
		{ID: "control-alignment", Title: foundationCopy(s.locale, "ControlAlignmentTitle"), Body: func(c *ui.Context, width float32) {
			uitheme.TypeBody.Apply(ui.Text(c, foundationCopy(c.Locale(), "ControlAlignmentMeaning")))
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
						tok := uitheme.TokensForAppearance(s.Appearance)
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
									uitheme.TypeMono.Apply(ui.Text(c, rowLabel)).TextColor(tok.Text.Tertiary)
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
			uitheme.TypeBody.Apply(ui.Text(c, foundationCopy(c.Locale(), "MotionScaleMeaning")))
			s.documentExample(c, documentExampleOptions{
				ID:    "foundation-motion-scale",
				Label: foundationCopy(c.Locale(), "MotionScaleTitle"),
				Code:  foundationMotionScaleCode,
				Preview: func() {
					tok := uitheme.TokensForAppearance(s.Appearance)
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
									uitheme.TypeMono.Apply(ui.Text(c, fmt.Sprintf("%s · %dms", item.name, ms))).TextColor(tok.Text.Primary).MinWidth(156)
									ui.Box(c).Width(barW).Height(8).Radius(uitheme.RadiusPill).Background(tok.Action.Primary)
								})
								uitheme.TypeCaption.Apply(ui.Text(c, foundationCopy(c.Locale(), item.roleKey))).TextColor(tok.Text.Secondary)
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

// --- DesignFoundation-04: States, Recipes & Governance ---

func (s *State) foundationGovernanceSections() []documentSection {
	return []documentSection{
		{ID: "state-matrix", Title: foundationCopy(s.locale, "StateMatrixTitle"), Body: func(c *ui.Context, width float32) {
			uitheme.TypeBody.Apply(ui.Text(c, foundationCopy(c.Locale(), "StateMatrixMeaning")))
			s.documentExample(c, documentExampleOptions{
				ID:    "foundation-state-matrix",
				Label: foundationCopy(c.Locale(), "StateMatrixTitle"),
				Code:  foundationStateMatrixCode,
				Preview: func() {
					tok := uitheme.TokensForAppearance(s.Appearance)
					variants := []struct {
						id, key string
						variant button.Variant
					}{
						{"primary", "MainActionRole", button.Primary},
						{"neutral", "RegularActionRole", button.Neutral},
						{"quiet", "QuietActionRole", button.Quiet},
						{"danger", "RiskActionRole", button.Danger},
					}
					ui.Column(c).FillWidth().Gap(uitheme.SpaceControl).Children(func() {
						for _, v := range variants {
							c.Key(v.id)
							tok.ApplyPanel(ui.Row(c).FillWidth().Wrap().Padding(uitheme.SpaceTight, uitheme.SpaceControl).Gap(uitheme.SpaceControl).AlignItems(ui.Center)).Children(func() {
								uitheme.TypeLabel.Apply(ui.Text(c, foundationCopy(c.Locale(), v.key))).TextColor(tok.Text.Secondary).Width(92)
								c.Key("ready")
								button.Button(c, foundationCopy(c.Locale(), "Ready"), button.Options{
									Style: button.Style{Variant: v.variant, Size: button.Small},
								})
								c.Key("busy")
								button.LoadingButton(c, foundationCopy(c.Locale(), "Busy"), button.Options{
									Style: button.Style{Variant: v.variant, Size: button.Small, Busy: true, ReduceMotion: true},
								})
								c.Key("disabled")
								button.Button(c, foundationCopy(c.Locale(), "Unavailable"), button.Options{
									Style: button.Style{Variant: v.variant, Size: button.Small, Disabled: true},
								})
							})
						}
						// Clarify ReduceMotion static ring fallback vs normal animated busy indicator and keyboard focus.
						tok.ApplyInset(ui.Row(c).FillWidth().Padding(uitheme.SpaceTight, uitheme.SpaceControl).Gap(uitheme.SpaceTight).AlignItems(ui.Start)).Children(func() {
							ui.Icon(c, icons.Info()).Size(uitheme.IconSmall, uitheme.IconSmall).TextColor(tok.Text.Secondary).Margin(2, 0, 0, 0).Shrink(0)
							uitheme.TypeCaption.Apply(ui.Text(c, foundationCopy(c.Locale(), "BusyReduceMotionNote"))).TextColor(tok.Text.Secondary).Grow(1).MinWidth(0)
						})
						// Deterministic interactive row state matrix (Rest/Hover/Pressed/Selected/Focused/Focused+Selected/Disabled)
						ui.Column(c).FillWidth().Gap(uitheme.SpaceInline).Children(func() {
							uitheme.TypeCaption.Apply(ui.Text(c, foundationCopy(c.Locale(), "InteractiveMatrixTitle"))).FontWeight(600).TextColor(tok.Text.Tertiary)
							ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceTight).Children(func() {
								cells := []struct {
									id       string
									key      string
									selected bool
									hovered  bool
									pressed  bool
									focused  bool
									disabled bool
								}{
									{"rest", "StateRest", false, false, false, false, false},
									{"hover", "StateHover", false, true, false, false, false},
									{"pressed", "StatePressed", false, false, true, false, false},
									{"selected", "StateSelected", true, false, false, false, false},
									{"sel-hover", "StateSelHover", true, true, false, false, false},
									{"sel-press", "StateSelPressed", true, false, true, false, false},
									{"focused", "StateFocused", false, false, false, true, false},
									{"focused-sel", "StateFocusedSelected", true, false, false, true, false},
									{"disabled", "StateDisabled", false, false, false, false, true},
								}
								for _, cell := range cells {
									c.Key("cell-" + cell.id)
									// Outer padding gives DrawOver outer focus rings room without clipping.
									ui.Box(c).Padding(uitheme.SpaceMicro).Children(func() {
										box := ui.Row(c).MinWidth(124).Padding(uitheme.SpaceTight, uitheme.SpaceControl).AlignItems(ui.Center)
										textColor := tok.Text.Primary
										if cell.disabled {
											tok.ApplyDisabled(box)
											textColor = tok.Disabled.Text
										} else {
											tok.ApplyInteractiveIn(c, box, cell.selected, cell.hovered, cell.pressed)
											if cell.selected {
												textColor = tok.Selection.Text
											}
											if cell.focused {
												tok.ApplyFocusRing(box, false)
											}
										}
										box.Children(func() {
											uitheme.TypeLabel.Apply(ui.Text(c, foundationCopy(c.Locale(), cell.key))).TextColor(textColor)
										})
									})
								}
							})
						})
						// Focus & Invalid ring pair on ApplyControl fields
						ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceControl).Children(func() {
							ui.Box(c).Grow(1).MinWidth(180).Padding(uitheme.SpaceMicro).Children(func() {
								field := tok.ApplyControl(ui.Box(c).FillWidth().Padding(uitheme.SpaceTight, uitheme.SpaceControl))
								tok.ApplyFocusRing(field, false).Children(func() {
									uitheme.TypeLabel.Apply(ui.Text(c, foundationCopy(c.Locale(), "FocusRingSpecimen"))).TextColor(tok.Text.Primary)
								})
							})
							ui.Box(c).Grow(1).MinWidth(180).Padding(uitheme.SpaceMicro).Children(func() {
								field := tok.ApplyControl(ui.Box(c).FillWidth().Padding(uitheme.SpaceTight, uitheme.SpaceControl))
								tok.ApplyFocusRing(field, true).Children(func() {
									uitheme.TypeLabel.Apply(ui.Text(c, foundationCopy(c.Locale(), "InvalidRingSpecimen"))).TextColor(tok.Status.Danger.Text)
								})
							})
						})
					})
				},
			})
		}},
		{ID: "selection-markers", Title: foundationCopy(s.locale, "SelectionMarkersTitle"), Body: func(c *ui.Context, width float32) {
			uitheme.TypeBody.Apply(ui.Text(c, foundationCopy(c.Locale(), "SelectionMarkersMeaning")))
			owner := ui.Column(c).FillWidth()
			barChoice := ui.Local(owner, "foundation-sel-bar", func() string { return "tokens" })
			checkChoice := ui.Local(owner, "foundation-sel-check", func() string { return "standard" })
			segChoice := ui.Local(owner, "foundation-sel-seg", func() string { return "preview" })
			owner.Children(func() {
				s.documentExample(c, documentExampleOptions{
					ID:    "foundation-selection-markers",
					Label: foundationCopy(c.Locale(), "SelectionMarkersTitle"),
					Code:  foundationSelectionMarkersCode,
					Preview: func() {
						tok := uitheme.TokensForAppearance(s.Appearance)
						black := tok.Mode == uitheme.AppearanceBlack
						ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceControl).AlignItems(ui.Stretch).Children(func() {
							// 1. Leading indicator bar (navigation & list rows)
							tok.ApplyPanel(ui.Column(c.Key("marker-bar")).Grow(1).MinWidth(210).Padding(uitheme.SpaceControl).Gap(uitheme.SpaceTight)).Children(func() {
								barTitle := foundationCopy(c.Locale(), "SelectionMarkerBarTitle")
								uitheme.TypeLabel.Apply(ui.Text(c, barTitle)).FontWeight(600).TextColor(tok.Text.Primary)
								uitheme.TypeCaption.Apply(ui.Text(c, foundationCopy(c.Locale(), "SelectionMarkerBarDesc"))).TextColor(tok.Text.Secondary)
								ui.Column(c).FillWidth().Gap(uitheme.SpaceMicro).Role(ui.RoleListBox).Label(barTitle).Children(func() {
									for _, item := range []struct{ id, key string }{
										{"overview", "SelectionMarkerItemOverview"},
										{"tokens", "SelectionMarkerItemTokens"},
									} {
										c.Key(item.id)
										selected := *barChoice == item.id
										label := foundationCopy(c.Locale(), item.key)
										row := ui.Button(c, "").FillWidth().Padding(uitheme.SpaceInline, uitheme.SpaceControl).
											Role(ui.RoleOption).Selected(selected).Label(label).
											OnClick(func() { *barChoice = item.id })
										tok.ApplyInteractiveIn(c, row, selected, row.Hovered(), row.Pressed())
										tok.ConfigureFocusRing(row, false)
										fg, weight := tok.Text.Secondary, 400
										if selected {
											fg, weight = tok.Selection.Text, 500
										}
										row.Children(func() {
											ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
												uitheme.TypeCaption.Apply(ui.Text(c, label)).FontWeight(weight).TextColor(fg)
											})
										})
									}
								})
							})
							// 2. Checkmark + subtle row fill (dropdown & select items)
							tok.ApplyPanel(ui.Column(c.Key("marker-check")).Grow(1).MinWidth(210).Padding(uitheme.SpaceControl).Gap(uitheme.SpaceTight)).Children(func() {
								checkTitle := foundationCopy(c.Locale(), "SelectionMarkerCheckTitle")
								uitheme.TypeLabel.Apply(ui.Text(c, checkTitle)).FontWeight(600).TextColor(tok.Text.Primary)
								uitheme.TypeCaption.Apply(ui.Text(c, foundationCopy(c.Locale(), "SelectionMarkerCheckDesc"))).TextColor(tok.Text.Secondary)
								ui.Column(c).FillWidth().Gap(uitheme.SpaceMicro).Role(ui.RoleListBox).Label(checkTitle).Children(func() {
									for _, item := range []struct{ id, key string }{
										{"compact", "SelectionMarkerOptionCompact"},
										{"standard", "SelectionMarkerOptionStandard"},
									} {
										c.Key(item.id)
										selected := *checkChoice == item.id
										label := foundationCopy(c.Locale(), item.key)
										row := ui.Button(c, "").FillWidth().Padding(uitheme.SpaceInline, uitheme.SpaceControl).
											Radius(uitheme.RadiusSmall).Role(ui.RoleOption).Selected(selected).Label(label).
											OnClick(func() { *checkChoice = item.id })
										tok.ConfigureFocusRing(row, false)
										fg, weight := tok.Text.Secondary, 400
										switch {
										case selected && black:
											row.Background(tok.Surface.Canvas).Border(uitheme.BorderWidthBase, tok.Border.Base)
											fg, weight = tok.Selection.Text, 500
										case selected:
											row.Background(tok.Selection.Surface)
											fg, weight = tok.Selection.Text, 500
										case row.Pressed():
											row.Background(tok.Surface.Pressed)
											fg = tok.Text.Primary
										case row.Hovered():
											row.Background(tok.Surface.Hover)
											fg = tok.Text.Primary
										default:
											row.Background(ui.Transparent)
										}
										row.Children(func() {
											ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
												uitheme.TypeCaption.Apply(ui.Text(c, label)).FontWeight(weight).TextColor(fg)
												if selected {
													ui.Icon(c, icons.Check()).Size(uitheme.IconSmall, uitheme.IconSmall).TextColor(tok.Selection.Mark)
												}
											})
										})
									}
								})
							})
							// 3. Outlined segment highlight (segmented controls)
							tok.ApplyPanel(ui.Column(c.Key("marker-segment")).Grow(1).MinWidth(210).Padding(uitheme.SpaceControl).Gap(uitheme.SpaceTight)).Children(func() {
								uitheme.TypeLabel.Apply(ui.Text(c, foundationCopy(c.Locale(), "SelectionMarkerSegmentTitle"))).FontWeight(600).TextColor(tok.Text.Primary)
								uitheme.TypeCaption.Apply(ui.Text(c, foundationCopy(c.Locale(), "SelectionMarkerSegmentDesc"))).TextColor(tok.Text.Secondary)
								c.Key("marker-segmented-control")
								segmented.Segmented(c, segChoice, []segmented.SegmentOption{
									{ID: "preview", Label: foundationCopy(c.Locale(), "SelectionMarkerSegPreview")},
									{ID: "code", Label: foundationCopy(c.Locale(), "SelectionMarkerSegCode")},
								}, segmented.Options{
									Label:        foundationCopy(c.Locale(), "SelectionMarkerSegmentTitle"),
									Size:         button.Small,
									ReduceMotion: true,
								})
							})
						})
					},
				})
			})
		}},
		{ID: "style-recipes", Title: foundationCopy(s.locale, "StyleRecipesTitle"), Body: func(c *ui.Context, width float32) {
			uitheme.TypeBody.Apply(ui.Text(c, foundationCopy(c.Locale(), "StyleRecipesMeaning")))
			s.documentExample(c, documentExampleOptions{
				ID:    "foundation-style-recipes",
				Label: foundationCopy(c.Locale(), "StyleRecipesTitle"),
				Code:  foundationRecipesCode,
				Preview: func() {
					tok := uitheme.TokensForAppearance(s.Appearance)
					ui.Column(c).FillWidth().Gap(uitheme.SpaceControl).Children(func() {
						ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceControl).AlignItems(ui.Stretch).Children(func() {
							tok.ApplyPanel(ui.Column(c).Grow(1).MinWidth(180).Padding(uitheme.SpaceControl).Gap(uitheme.SpaceMicro)).Children(func() {
								uitheme.TypeMono.Apply(ui.Text(c, "theme.ApplyPanel")).TextColor(tok.Brand.Text)
								uitheme.TypeCaption.Apply(ui.Text(c, foundationCopy(c.Locale(), "RecipePanelDesc"))).TextColor(tok.Text.Secondary)
							})
							tok.ApplyInset(ui.Column(c).Grow(1).MinWidth(180).Padding(uitheme.SpaceControl).Gap(uitheme.SpaceMicro)).Children(func() {
								uitheme.TypeMono.Apply(ui.Text(c, "theme.ApplyInset")).TextColor(tok.Brand.Text)
								uitheme.TypeCaption.Apply(ui.Text(c, foundationCopy(c.Locale(), "RecipeInsetDesc"))).TextColor(tok.Text.Secondary)
							})
							tok.ApplyControl(ui.Column(c).Grow(1).MinWidth(180).Padding(uitheme.SpaceControl).Gap(uitheme.SpaceMicro)).Children(func() {
								uitheme.TypeMono.Apply(ui.Text(c, "theme.ApplyControl")).TextColor(tok.Brand.Text)
								uitheme.TypeCaption.Apply(ui.Text(c, foundationCopy(c.Locale(), "RecipeControlDesc"))).TextColor(tok.Text.Secondary)
							})
						})
						ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceControl).AlignItems(ui.Stretch).Children(func() {
							tok.ApplyFloating(ui.Column(c).Grow(1).MinWidth(180).Padding(uitheme.SpaceControl).Gap(uitheme.SpaceMicro), s.Appearance).Children(func() {
								uitheme.TypeMono.Apply(ui.Text(c, "theme.ApplyFloating")).TextColor(tok.Brand.Text)
								uitheme.TypeCaption.Apply(ui.Text(c, foundationCopy(c.Locale(), "RecipeFloatingDesc"))).TextColor(tok.Text.Secondary)
							})
							tok.ApplyInteractiveIn(c, ui.Column(c).Grow(1).MinWidth(180).Padding(uitheme.SpaceControl).Gap(uitheme.SpaceMicro), true, false, false).Children(func() {
								uitheme.TypeMono.Apply(ui.Text(c, "Tokens.ApplyInteractiveIn")).TextColor(tok.Brand.Text)
								uitheme.TypeCaption.Apply(ui.Text(c, foundationCopy(c.Locale(), "RecipeInteractiveDesc"))).TextColor(tok.Text.Secondary)
							})
							tok.ApplyDisabled(ui.Column(c).Grow(1).MinWidth(180).Padding(uitheme.SpaceControl).Gap(uitheme.SpaceMicro)).Children(func() {
								uitheme.TypeMono.Apply(ui.Text(c, "theme.ApplyDisabled")).TextColor(tok.Disabled.Text)
								uitheme.TypeCaption.Apply(ui.Text(c, foundationCopy(c.Locale(), "RecipeDisabledDesc"))).TextColor(tok.Disabled.Text)
							})
						})
					})
				},
			})
		}},
		{ID: "token-governance", Title: foundationCopy(s.locale, "GovernanceContractTitle"), Body: func(c *ui.Context, width float32) {
			tok := uitheme.TokensForAppearance(s.Appearance)
			uitheme.TypeBody.Apply(ui.Text(c, foundationCopy(c.Locale(), "GovernanceContractMeaning")))
			rules := []struct{ titleKey, descKey string }{
				{"GovRuleSemanticTitle", "GovRuleSemanticDesc"},
				{"GovRuleExtendTitle", "GovRuleExtendDesc"},
				{"GovRuleWCAGTitle", "GovRuleWCAGDesc"},
				{"GovRuleRatchetTitle", "GovRuleRatchetDesc"},
			}
			ui.Column(c).FillWidth().Gap(uitheme.SpaceTight).Children(func() {
				for _, r := range rules {
					c.Key(r.titleKey)
					tok.ApplyPanel(ui.Column(c).FillWidth().Padding(uitheme.SpaceControl).Gap(uitheme.SpaceMicro)).Children(func() {
						uitheme.TypeLabel.Apply(ui.Text(c, foundationCopy(c.Locale(), r.titleKey))).FontWeight(600).TextColor(tok.Text.Primary)
						uitheme.TypeCaption.Apply(ui.Text(c, foundationCopy(c.Locale(), r.descKey))).TextColor(tok.Text.Secondary)
					})
				}
			})
		}},
	}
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

const foundationTypeRampCode = `theme.TypeTitle.Apply(ui.Text(c, "Page title"))
theme.TypeHeading.Apply(ui.Text(c, "Subsection heading"))
theme.TypeSection.Apply(ui.Text(c, "Section heading"))
theme.TypeBody.Apply(ui.Text(c, "Explanatory copy with 1.6 line height."))
theme.TypeMono.Apply(ui.Text(c, "tok.Surface.Canvas"))`

const foundationSpaceRadiusCode = `inner := theme.NestedRadius(theme.RadiusPanel, theme.SpaceHairline+theme.BorderWidthBase) // 3 DIP
ui.Column(c).Gap(theme.SpaceTight).Padding(theme.SpaceMicro).Border(theme.BorderWidthBase, tok.Border.Base).Radius(theme.RadiusPanel).Children(func() {
    ui.Box(c).Height(theme.ControlHeightSmall).Radius(inner)
    ui.Box(c).Height(theme.ControlHeightCompact).Radius(theme.RadiusPill)
})`

const foundationElevationShadowsCode = `tok := theme.TokensFor(c.Theme())
tok.Shadow.Card.Apply(ui.Box(c).Background(tok.Surface.Raised).Border(theme.BorderWidthBase, tok.Border.Base).Radius(theme.RadiusCard))
tok.Shadow.Modal.Apply(ui.Box(c).Background(tok.Surface.Overlay).Border(theme.BorderWidthBase, tok.Border.Floating).Radius(theme.RadiusPanel))`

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

const foundationStateMatrixCode = `// Combine ApplyInteractiveIn (Draw leading mark) with ApplyFocusRing (DrawOver outer ring)
// without losing selection or overwriting control borders.
tok := theme.TokensForAppearance(appearance)
row := tok.ApplyInteractiveIn(c, ui.Row(c).Padding(theme.SpaceTight, theme.SpaceControl), true, false, false)
tok.ApplyFocusRing(row, false)
field := tok.ApplyControl(ui.Box(c).Padding(theme.SpaceTight, theme.SpaceControl))
tok.ApplyFocusRing(field, true)`

const foundationSelectionMarkersCode = `// Three selection marker conventions aligned across Light, Dark, and OLED Pure Black:
// 1. Navigation & list rows: leading indicator bar via ApplyInteractiveIn.
tok.ApplyInteractiveIn(c, ui.Row(c).Padding(theme.SpaceInline, theme.SpaceControl), true, false, false)
// 2. Dropdown & select items: checkmark paired with subtle row fill (or border in OLED).
ui.Icon(c, icons.Check()).Size(theme.IconSmall, theme.IconSmall).TextColor(tok.Selection.Mark)
// 3. Segmented controls: outlined active segment thumb.
segmented.Segmented(c, &mode, options, segmented.Options{Label: "View", Size: button.Small})`

const foundationRecipesCode = `// Shared recipes replace repeated surface, border, radius and elevation chains.
tok := theme.TokensForAppearance(appearance)
tok.ApplyPanel(ui.Column(c).Padding(theme.SpaceControl))
tok.ApplyInset(ui.Column(c).Padding(theme.SpaceControl))
tok.ApplyControl(ui.Column(c).Padding(theme.SpaceControl))
tok.ApplyFloating(ui.Column(c).Padding(theme.SpaceControl), appearance)
tok.ApplyInteractiveIn(c, ui.Row(c).Padding(theme.SpaceTight), selected, hovered, pressed)
tok.ConfigureFocusRing(ui.Button(c, "Action"), false)
tok.ApplyDisabled(ui.Box(c).Padding(theme.SpaceTight))`
