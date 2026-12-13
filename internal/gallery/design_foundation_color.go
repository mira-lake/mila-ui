package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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

func (s *State) foundationColorSystemSections() []documentReadingSection {
	return []documentReadingSection{
		s.foundationThemeTryOnSection(),
		{ID: "three-modes", Title: foundationCopy(s.locale, "ThreeModesTitle"), Body: func(width float32) {
			locale := ui.Current().Locale()
			ui.Text(foundationCopy(locale, "ThreeModesMeaning")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
			s.documentExample(documentExampleOptions{
				ID:    "foundation-three-modes",
				Label: foundationCopy(locale, "ThreeModesTitle"),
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
					row := ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(uitheme.SpaceControl), style.Align(style.Stretch))
					var cache foundationThreeModesCache
					options := s.foundationOptions()
					previews := ui.NewMemo(func() *[3]uitheme.Tokens {
						values := cache.ensure(options.Get())
						return &values
					})
					row.Children(func() {
						for i, item := range modes {
							renderAppearanceMiniature(item.mode, func() *uitheme.Tokens { return &previews.Get()[i] }, foundationCopy(locale, item.titleKey), foundationCopy(locale, item.detailKey))
						}
					})
				},
			})
		}},
		{ID: "status-tones", Title: foundationCopy(s.locale, "StatusTonesTitle"), Body: func(width float32) {
			locale := ui.Current().Locale()
			ui.Text(foundationCopy(locale, "StatusTonesMeaning")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
			s.documentExample(documentExampleOptions{
				ID:    "foundation-status-tones",
				Label: foundationCopy(locale, "StatusTonesTitle"),
				Code:  foundationStatusTonesCode,
				Preview: func() {
					tones := []foundationToneSpecimen{
						{"neutral", "ToneNeutral", func(tok *uitheme.Tokens) uitheme.Tone { return tok.Status.Neutral }},
						{"info", "ToneInfo", func(tok *uitheme.Tokens) uitheme.Tone { return tok.Status.Info }},
						{"success", "ToneSuccess", func(tok *uitheme.Tokens) uitheme.Tone { return tok.Status.Success }},
						{"warning", "ToneWarning", func(tok *uitheme.Tokens) uitheme.Tone { return tok.Status.Warning }},
						{"danger", "ToneDanger", func(tok *uitheme.Tokens) uitheme.Tone { return tok.Status.Danger }},
					}
					renderToneSpecimenList(tones)
				},
			})
		}},
		{ID: "accent-tones", Title: foundationCopy(s.locale, "AccentTonesTitle"), Body: func(width float32) {
			locale := ui.Current().Locale()

			ui.Text(foundationCopy(locale, "AccentTonesMeaning")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
			ui.Row().Style(style.Width(style.Fill), style.Padding(uitheme.SpaceTight, uitheme.SpaceControl), style.Gap(uitheme.SpaceTight), style.Align(style.Start), foundationInset()).Children(func() {
				ui.Icon(icons.Info()).Style(style.Width(uitheme.IconSmall), style.Height(uitheme.IconSmall), style.TextColor(uitheme.Color(foundationSecondary)), style.Margin(2, 0, 0, 0), style.NoShrink(true))
				foundationText(foundationCopy(locale, "StatusVsAccentNote"), uitheme.TextCaption, foundationSecondary).Style(style.Grow(1), style.MinWidth(0))
			})
			s.documentExample(documentExampleOptions{
				ID:    "foundation-accent-tones",
				Label: foundationCopy(locale, "AccentTonesTitle"),
				Code:  foundationAccentTonesCode,
				Preview: func() {
					tones := []foundationToneSpecimen{
						{"brand", "AccentBrand", func(tok *uitheme.Tokens) uitheme.Tone { return tok.Accent.Brand }},
						{"blue", "AccentBlue", func(tok *uitheme.Tokens) uitheme.Tone { return tok.Accent.Blue }},
						{"indigo", "AccentIndigo", func(tok *uitheme.Tokens) uitheme.Tone { return tok.Accent.Indigo }},
						{"purple", "AccentPurple", func(tok *uitheme.Tokens) uitheme.Tone { return tok.Accent.Purple }},
						{"teal", "AccentTeal", func(tok *uitheme.Tokens) uitheme.Tone { return tok.Accent.Teal }},
						{"green", "AccentGreen", func(tok *uitheme.Tokens) uitheme.Tone { return tok.Accent.Green }},
						{"amber", "AccentAmber", func(tok *uitheme.Tokens) uitheme.Tone { return tok.Accent.Amber }},
						{"rose", "AccentRose", func(tok *uitheme.Tokens) uitheme.Tone { return tok.Accent.Rose }},
					}
					renderToneSpecimenList(tones)
				},
			})
		}},
		{ID: "live-catalog", Title: foundationCopy(s.locale, "LiveCatalogTitle"), Body: func(width float32) {
			locale := ui.Current().Locale()
			ui.Text(foundationCopy(locale, "LiveCatalogMeaning")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
			owner := ui.Column().Style(style.Width(style.Fill))
			group := s.designFoundationDemo().ensureCatalogGroup()
			copyToken, feedback := foundationClipboard(locale, true)
			options := s.foundationOptions()
			owner.Children(func() {
				s.documentExample(documentExampleOptions{
					ID:       "foundation-live-catalog",
					Label:    foundationCopy(locale, "LiveCatalogTitle"),
					Code:     foundationLiveCatalogCode,
					Preview:  func() { foundationCatalog(locale, group, options, s.setHighContrast, s.setHighContrastDiff, copyToken) },
					Feedback: feedback,
				})
			})
		}},
		{ID: "chart-series", Title: foundationCopy(s.locale, "ChartSeriesTitle"), Body: func(width float32) {
			locale := ui.Current().Locale()
			ui.Text(foundationCopy(locale, "ChartSeriesMeaning")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
			s.documentExample(documentExampleOptions{
				ID:    "foundation-chart-series",
				Label: foundationCopy(locale, "ChartSeriesTitle"),
				Code:  foundationChartSeriesCode,
				Preview: func() {
					names := [8]string{"Sky", "Mint", "Clay", "Amber", "Lavender", "Coral", "Teal", "Lime"}
					ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(uitheme.SpaceTight)).Children(func() {
						tokens := uitheme.TokensOf()
						for i, name := range names {
							ui.Column().Key(name).Style(foundationPanel(), style.MinWidth(138), style.Padding(uitheme.SpaceTight, uitheme.SpaceControl), style.Gap(uitheme.SpaceMicro)).Children(func() {
								ui.Box().Style(style.Width(style.Fill), style.Height(14), uitheme.Style(func(tok *uitheme.Tokens) style.Attr {
									return style.Of(style.Radius(tok.Radius.Small), style.Background(tok.Chart.Series[i]))
								}))
								foundationText(fmt.Sprintf("[%d] %s", i, name), uitheme.TextLabel, foundationPrimary)
								foundationLiveText(func() string {
									tok := tokens.Get()
									col := tok.Chart.Series[i]
									ratio := uitheme.ContrastRatio(col, tok.Surface.Base)
									return fmt.Sprintf("%s · %.1f:1 %s", uitheme.FormatHex(col), ratio, uitheme.ContrastGradeFor(ratio, uitheme.ContrastRequireNonText))
								}, uitheme.TextMono, foundationTertiary)
							})
						}
					})
				},
			})
		}},
	}
}

type foundationToneSpecimen struct {
	id, nameKey string
	tone        func(*uitheme.Tokens) uitheme.Tone
}

func renderToneSpecimenList(tones []foundationToneSpecimen) {
	locale := ui.Current().Locale()
	tokens := uitheme.TokensOf()
	ui.Column().Style(style.Width(style.Fill), style.Gap(uitheme.SpaceTight)).Children(func() {
		for _, item := range tones {
			ui.Row().Key(item.id).Style(foundationPanel(), style.Width(style.Fill), style.Wrap(true), style.Padding(uitheme.SpaceControl), style.Gap(uitheme.SpaceControl), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
				ui.Row().Style(style.Wrap(true), style.Gap(uitheme.SpaceTight), style.Align(style.Center)).Children(func() {
					pill := func(solid bool) ui.Element {
						return ui.Row().Style(style.Padding(uitheme.SpaceMicro, uitheme.SpaceTight), style.Gap(uitheme.SpaceInline), style.Align(style.Center), uitheme.Style(func(tok *uitheme.Tokens) style.Attr {
							return tok.ToneSurfaceStyle(item.tone(tok), solid)
						}))
					}
					pill(false).Children(func() {
						ui.Box().Style(style.Width(8), style.Height(8), style.Radius(uitheme.RadiusPill), style.Background(uitheme.Color(func(tok *uitheme.Tokens) style.Color { return item.tone(tok).Mark })))
						ui.Text(foundationCopy(locale, item.nameKey)).Style(uitheme.TextRoleStyle(uitheme.TextLabel))
					})
					pill(true).Children(func() {
						ui.Text(foundationCopy(locale, "ToneSolid")).Style(uitheme.TextRoleStyle(uitheme.TextCaption), style.FontWeight(style.Medium))
					})
				})
				ui.Row().Style(style.Wrap(true), style.Gap(uitheme.SpaceControl), style.Align(style.Center)).Children(func() {
					foundationLiveText(func() string {
						tok := tokens.Get()
						tone := item.tone(tok)
						bg := uitheme.Composite(tone.Surface, tok.Surface.Base)
						ratio := uitheme.ContrastRatio(tone.Text, bg)
						return fmt.Sprintf("Text %s · %.1f:1 %s", uitheme.FormatHex(tone.Text), ratio, uitheme.ContrastGradeFor(ratio, uitheme.ContrastRequireText))
					}, uitheme.TextMono, foundationSecondary)
					foundationLiveText(func() string {
						tone := item.tone(tokens.Get())
						ratio := uitheme.ContrastRatio(tone.OnFill, tone.Fill)
						return fmt.Sprintf("Fill %s · %.1f:1 %s", uitheme.FormatHex(tone.Fill), ratio, uitheme.ContrastGradeFor(ratio, uitheme.ContrastRequireText))
					}, uitheme.TextMono, foundationTertiary)
				})
			})
		}
	})
}

func renderAppearanceMiniature(mode uitheme.AppearanceMode, current func() *uitheme.Tokens, title, description string) {
	// These three comparison cards always show the default light, dark and black palettes.
	face := func(resolve func(*uitheme.Tokens) style.Attr) style.Attr {
		return style.Dynamic(func() style.Attr { return resolve(current()) })
	}
	ui.Column().Key(string(mode)).Style(style.Grow(1), style.MinWidth(210), style.MaxWidth(style.Percent(100)), style.Padding(uitheme.SpaceControl), style.Gap(uitheme.SpaceTight),
		face(func(t *uitheme.Tokens) style.Attr {
			return style.Of(style.Radius(t.Radius.Panel), style.Background(t.Surface.Canvas), style.BorderWidth(uitheme.BorderWidthBase), style.BorderColor(t.Border.Base))
		})).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Align(style.Center)).Children(func() {
			ui.Text(title).Style(uitheme.TextRoleStyle(uitheme.TextLabel), style.FontWeight(style.Semibold), style.TextColor(func() style.Color { return current().Text.Primary }))
			ui.Text(func() string { return uitheme.FormatHex(current().Surface.Canvas) }).Style(uitheme.TextRoleStyle(uitheme.TextMono), style.TextColor(func() style.Color { return current().Text.Tertiary }))
		})
		ui.Text(description).Style(uitheme.TextRoleStyle(uitheme.TextCaption), style.TextColor(func() style.Color { return current().Text.Secondary }))
		ui.Column().Style(style.Width(style.Fill), style.Padding(uitheme.SpaceTight), style.Gap(uitheme.SpaceInline), face(func(t *uitheme.Tokens) style.Attr {
			return style.Of(style.Radius(t.Radius.Card), style.Background(t.Surface.Base), style.BorderWidth(uitheme.BorderWidthBase), style.BorderColor(t.Border.Subtle))
		})).Children(func() {
			ui.Text(func() string { return "Base · " + uitheme.FormatHex(current().Surface.Base) }).Style(uitheme.TextRoleStyle(uitheme.TextMono), style.TextColor(func() style.Color { return current().Text.Secondary }))
			ui.Box().Style(style.Width(style.Fill), style.Padding(uitheme.SpaceMicro, uitheme.SpaceTight), face(func(t *uitheme.Tokens) style.Attr {
				return style.Of(style.Radius(t.Radius.Small), style.Background(t.Surface.Inset), style.BorderWidth(uitheme.BorderWidthBase), style.BorderColor(t.Border.Control))
			})).Children(func() {
				ui.Text(func() string { return "Inset · " + uitheme.FormatHex(current().Surface.Inset) }).Style(uitheme.TextRoleStyle(uitheme.TextMono), style.TextColor(func() style.Color { return current().Text.Tertiary }))
			})
		})
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(uitheme.SpaceInline), style.Align(style.Center)).Children(func() {
			ui.Box().Style(style.Padding(uitheme.SpaceMicro, uitheme.SpaceTight), face(func(t *uitheme.Tokens) style.Attr {
				return style.Of(style.Radius(t.Radius.Control), style.Background(t.Action.Primary), style.TextColor(t.Action.OnPrimary))
			})).Children(func() {
				ui.Text("Primary").Style(uitheme.TextRoleStyle(uitheme.TextCaption), style.FontWeight(style.Medium))
			})
			for _, chip := range []struct {
				name string
				tone func(*uitheme.Tokens) uitheme.Tone
			}{
				{"OK", func(t *uitheme.Tokens) uitheme.Tone { return t.Status.Success }},
				{"Warn", func(t *uitheme.Tokens) uitheme.Tone { return t.Status.Warning }},
				{"Risk", func(t *uitheme.Tokens) uitheme.Tone { return t.Status.Danger }},
			} {
				ui.Box().Style(style.Padding(uitheme.SpaceMicro, uitheme.SpaceTight), face(func(t *uitheme.Tokens) style.Attr {
					return style.Of(t.ToneSurfaceStyle(chip.tone(t), false), style.Radius(t.Radius.Control))
				})).Children(func() { ui.Text(chip.name).Style(uitheme.TextRoleStyle(uitheme.TextCaption)) })
			}
		})
		ui.Row().Style(style.Width(style.Fill), style.Gap(uitheme.SpaceInline), style.Align(style.Center)).Children(func() {
			ui.Box().Style(style.Width(12), style.Height(12), style.Radius(uitheme.RadiusPill), style.Background(func() style.Color { return current().Brand.Primary }))
			ui.Box().Style(style.Grow(1), style.Height(4), face(func(t *uitheme.Tokens) style.Attr {
				return style.Of(style.Radius(t.Radius.Micro), style.Background(t.Focus.Ring))
			}))
		})
	})
}

const foundationThreeModesCode = `light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Tokens()
dark  := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Tokens()
black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Tokens()
ui.Row().Style(style.Gap(theme.SpaceInline)).Children(func() {
    for _, tokens := range []*theme.Tokens{&light, &dark, &black} {
        ui.Box().Style(style.Width(48), style.Height(32), style.Background(tokens.Surface.Base),
            style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tokens.Border.Base))
    }
})`

const foundationStatusTonesCode = `ui.Row().Style(style.Padding(theme.SpaceMicro, theme.SpaceTight),
    theme.Style(func(tok *theme.Tokens) style.Attr {
        return tok.ToneSurfaceStyle(tok.Status.Success, false)
    })).Children(func() {
    ui.Text("Healthy").Style(theme.TextRoleStyle(theme.TextLabel))
})
ui.Row().Style(style.Padding(theme.SpaceMicro, theme.SpaceTight),
    theme.Style(func(tok *theme.Tokens) style.Attr {
        return tok.ToneSurfaceStyle(tok.Status.Danger, true)
    })).Children(func() {
    ui.Text("Breach").Style(theme.TextRoleStyle(theme.TextCaption))
})`

const foundationAccentTonesCode = `ui.Row().Style(style.Padding(theme.SpaceMicro, theme.SpaceTight),
    theme.Style(func(tok *theme.Tokens) style.Attr {
        return tok.ToneSurfaceStyle(tok.Accent.Purple, false)
    })).Children(func() {
    ui.Text("Reasoning").Style(theme.TextRoleStyle(theme.TextLabel))
})
ui.Row().Style(style.Padding(theme.SpaceMicro, theme.SpaceTight),
    theme.Style(func(tok *theme.Tokens) style.Attr {
        return tok.ToneInteractiveStateStyle(tok.Accent.Teal, false, true, false)
    })).Children(func() {
    ui.Text("Streaming").Style(theme.TextRoleStyle(theme.TextLabel))
})`

const foundationLiveCatalogCode = `// Check the contrast of each token against its assigned surface.
tokens := theme.TokensOf()
catalog := ui.NewMemoFunc(func() []theme.TokenSpec { return tokens.Get().Catalog() }, nil)
ui.Column().Style(style.Gap(theme.SpaceInline)).Children(func() {
    for i := range catalog.Peek() {
        ui.Show(func() bool { return catalog.Get()[i].Contrast != theme.ContrastUnchecked }, func() {
            ui.Text(func() string {
                spec := catalog.Get()[i]
                ratio := theme.ContrastRatio(spec.Color, spec.Against)
                return spec.Name + " · " + theme.ContrastGradeFor(ratio, spec.Contrast)
            }).Style(theme.TextRoleStyle(theme.TextMono))
        })
    }
})`

const foundationChartSeriesCode = `tokens := theme.TokensOf()
for i := range tokens.Peek().Chart.Series {
    ui.Box().Style(style.Width(24), style.Height(12), theme.Style(func(tok *theme.Tokens) style.Attr {
        return style.Of(style.Radius(tok.Radius.Small), style.Background(tok.Chart.Series[i]))
    }))
}`
