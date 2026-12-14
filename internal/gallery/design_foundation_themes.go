package gallery

import (
	"math"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

type foundationAccentChoice struct {
	id       string
	labelKey string
	color    style.Color
}

var foundationAccentChoices = []foundationAccentChoice{
	{id: "default", labelKey: "AccentDefault", color: style.Color{}},
	{id: "cobalt", labelKey: "AccentCobalt", color: style.Hex("#2867A8")},
	{id: "indigo", labelKey: "AccentIndigoSeed", color: style.Hex("#4F46E5")},
	{id: "pine", labelKey: "AccentPine", color: style.Hex("#2F7A52")},
	{id: "ember", labelKey: "AccentEmber", color: style.Hex("#C25928")},
	{id: "rose", labelKey: "AccentRoseSeed", color: style.Hex("#B83358")},
	{id: "ink", labelKey: "AccentInk", color: style.Hex("#18181B")},
}

type foundationTryOnCacheKey struct {
	radius           uitheme.RadiusStyle
	material         uitheme.PanelMaterial
	accent           style.Color
	highContrast     bool
	highContrastDiff bool
	tint             uitheme.Tint
	typography       uitheme.TypographyOptions
	hostFont         string
}

type foundationTryOnState struct {
	layoutMode *ui.Signal[string] // "workbench" | "panorama"
	cacheReady bool
	cacheKey   foundationTryOnCacheKey
	lightApps  []*uitheme.Appearance
	darkApps   []*uitheme.Appearance
	oledApp    *uitheme.Appearance
	cards      map[string]*foundationTryOnCardState
}

func newFoundationTryOnState() foundationTryOnState {
	return foundationTryOnState{
		layoutMode: ui.NewSignal("workbench"),
		cards:      make(map[string]*foundationTryOnCardState, 10),
	}
}

func foundationTintID(t uitheme.Tint) string {
	if !t.IsSet() {
		return "40"
	}
	switch int(math.Round(float64(t.Percent(uitheme.DefaultTintAmount)))) {
	case 0:
		return "0"
	case 40:
		return "40"
	case 100:
		return "100"
	default:
		return ""
	}
}

func foundationTintFromID(id string) uitheme.Tint {
	switch id {
	case "0":
		return uitheme.TintPercent(0)
	case "100":
		return uitheme.TintPercent(100)
	default:
		return uitheme.TintPercent(uitheme.DefaultTintPercent)
	}
}

func (st *foundationTryOnState) card(id string) *foundationTryOnCardState {
	if st.cards == nil {
		st.cards = make(map[string]*foundationTryOnCardState, 10)
	}
	card := st.cards[id]
	if card == nil {
		card = newFoundationTryOnCard()
		st.cards[id] = card
	}
	return card
}

func (st *foundationTryOnState) ensureAppearances(base uitheme.AppearanceOptions, hostFont string) {
	key := foundationTryOnCacheKey{
		radius:           base.Radius,
		material:         base.PanelMaterial,
		accent:           base.Accent,
		highContrast:     base.HighContrast,
		highContrastDiff: base.HighContrastDiff,
		tint:             base.Tint,
		typography:       base.Typography,
		hostFont:         hostFont,
	}
	if st.cacheReady && st.cacheKey == key {
		return
	}
	st.cacheKey = key
	st.cacheReady = true
	makeApp := func(mode uitheme.AppearanceMode, preset uitheme.PresetID) *uitheme.Appearance {
		opts := uitheme.AppearanceOptions{
			Mode:             mode,
			Radius:           key.radius,
			PanelMaterial:    key.material,
			Accent:           key.accent,
			HighContrast:     key.highContrast,
			HighContrastDiff: key.highContrastDiff,
			Tint:             key.tint,
			Typography:       key.typography,
		}
		switch mode {
		case uitheme.AppearanceLight:
			opts.LightPreset = preset
		case uitheme.AppearanceDark:
			opts.DarkPreset = preset
		}
		app := uitheme.NewAppearance(opts)
		if app.Options.Typography.UIFont == "" && key.hostFont != "" {
			app.Theme.Font = key.hostFont
		}
		return app
	}
	lightPresets := foundationPresetsFor(uitheme.AppearanceLight)
	st.lightApps = st.lightApps[:0]
	for _, info := range lightPresets {
		st.lightApps = append(st.lightApps, makeApp(uitheme.AppearanceLight, info.ID))
	}
	darkPresets := foundationPresetsFor(uitheme.AppearanceDark)
	st.darkApps = st.darkApps[:0]
	for _, info := range darkPresets {
		st.darkApps = append(st.darkApps, makeApp(uitheme.AppearanceDark, info.ID))
	}
	st.oledApp = makeApp(uitheme.AppearanceBlack, uitheme.PresetMoon)
}

func (s *State) foundationThemeTryOnSection() documentReadingSection {
	return documentReadingSection{
		ID:    "theme-try-on",
		Title: foundationCopy(s.locale, "ThemeTryOnTitle"),
		Body: func(width float32) {
			locale := ui.Current().Locale()

			foundationText(foundationCopy(locale, "ThemeTryOnMeaning"), uitheme.TextBody, foundationSecondary)
			owner := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
			content := s.foundationWidth(owner, width)
			module := s.Browser.ModuleStageOnly
			// The centered preview reserves the minimum inset. Leave the
			// remaining margin on each side only when the page is wide.
			available := ui.NewMemo(func() float32 {
				w := content()
				if !module {
					inset := documentExampleInset
					if w < 520 {
						inset = uitheme.SpaceTight
					}
					w -= 2 * inset
				}
				if w <= 0 {
					return 280
				}
				return w
			})
			st := s.designFoundationDemo().ensureTryOn()
			owner.Children(func() {
				s.documentExample(documentExampleOptions{
					ID:    "foundation-theme-try-on",
					Label: foundationCopy(locale, "ThemeTryOnTitle"),
					Code:  foundationThemeTryOnCode,
					Inset: uitheme.SpaceTight,
					Preview: func() {
						s.renderThemeTryOnWall(st, available.Get)
					},
				})
			})
		},
	}
}

func (s *State) renderThemeTryOnWall(st *foundationTryOnState, wallWidth func() float32) {
	locale := ui.Current().Locale()
	options := s.foundationOptions()
	canPanorama := func() bool { return wallWidth() >= 820 }
	panorama := func() bool { return canPanorama() && st.layoutMode.Get() == "panorama" }
	gap := func() float32 {
		if panorama() {
			return 12
		}
		return 16
	}
	columns := ui.NewMemo(func() int {
		if panorama() {
			return 4
		}
		if wallWidth() >= 640 {
			return 2
		}
		return 1
	})
	cardWidth := ui.NewMemo(func() float32 {
		cols := float32(columns.Get())
		return float32(math.Floor(float64((wallWidth() - gap()*(cols-1)) / cols)))
	})
	ui.Column().Style(style.Width(wallWidth), style.MaxWidth(style.Percent(100)), style.MinWidth(0), style.Gap(uitheme.SpaceSection)).Children(func() {
		s.renderThemeControlDeck(st, options, wallWidth, canPanorama)
		for _, band := range []struct {
			mode        uitheme.AppearanceMode
			title, desc string
		}{
			{uitheme.AppearanceLight, "TryOnLightBand", "TryOnLightBandDesc"},
			{uitheme.AppearanceDark, "TryOnDarkBand", "TryOnDarkBandDesc"},
		} {
			presets := foundationPresetsFor(band.mode)
			count := strconv.Itoa(len(presets))
			if band.mode == uitheme.AppearanceDark {
				count += " + OLED"
			}
			ui.Column().Key("try-on-"+string(band.mode)+"-band").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(uitheme.SpaceControl)).Children(func() {
				renderTryOnBandHeader(foundationCopy(locale, band.title), count, foundationCopy(locale, band.desc))
				ui.Box().Style(style.Width(style.Fill), style.Columns(func() style.TrackList {
					return style.Repeat(columns.Get(), style.Fr(1))
				}), style.Gap(gap), style.Align(style.Stretch)).Children(func() {
					for i, info := range presets {
						cardID := string(band.mode) + "-" + foundationPresetKey(info.ID)
						candidate := func() *uitheme.Appearance {
							st.ensureAppearances(options.Get(), s.fontFamily)
							if band.mode == uitheme.AppearanceDark {
								return st.darkApps[i]
							}
							return st.lightApps[i]
						}
						renderTryOnPresetCard(st.card(cardID), info, candidate, cardWidth.Get, false, func() { s.useTryOnPreset(info) }).Key("try-on-card-" + cardID)
					}
				})
				if band.mode == uitheme.AppearanceDark {
					oledInfo := uitheme.PresetInfo{Mode: uitheme.AppearanceBlack, Name: "Pure Black (OLED)"}
					renderTryOnPresetCard(st.card("black-oled"), oledInfo, func() *uitheme.Appearance {
						st.ensureAppearances(options.Get(), s.fontFamily)
						return st.oledApp
					}, wallWidth, true, func() { s.useTryOnPreset(oledInfo) }).Key("try-on-card-black-oled")
				}
			})
		}
	})
}

func renderTryOnBandHeader(title, count, desc string) {
	ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(uitheme.SpaceTight), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
		ui.Row().Style(style.Gap(uitheme.SpaceTight), style.Align(style.Center)).Children(func() {
			ui.Box().Style(style.Width(3), style.Height(14), style.Radius(uitheme.RadiusPill), style.Background(uitheme.Color(func(t *uitheme.Tokens) style.Color { return t.Brand.Primary }))).AccessHidden(true)
			foundationText(title, uitheme.TextHeading, foundationPrimary)
			ui.Row().Style(style.Padding(1, 7), tryOnPill(), style.Radius(uitheme.RadiusPill)).Children(func() {
				foundationText(count, uitheme.TextMono, foundationTertiary)
			})
		})
		foundationText(desc, uitheme.TextCaption, foundationTertiary)
	})
}

func tryOnPill() style.Attr {
	return uitheme.Style(func(tok *uitheme.Tokens) style.Attr {
		return style.Of(style.Radius(tok.Radius.Small), style.Background(tok.Surface.Inset), style.BorderWidth(uitheme.BorderWidthBase), style.BorderColor(tok.Border.Hairline))
	})
}

func (s *State) renderThemeControlDeck(st *foundationTryOnState, opts ui.Reader[uitheme.AppearanceOptions], wallWidth func() float32, canPanorama func() bool) {
	locale := ui.Current().Locale()
	tokens := uitheme.TokensOf()
	tightDeck := ui.NewMemo(func() bool { return wallWidth() < 400 })
	rowGap := func() float32 {
		if tightDeck.Get() {
			return uitheme.SpaceControl
		}
		return uitheme.SpaceGroup
	}
	title := foundationCopy(locale, "TryOnSwitcherTitle")
	ui.Column().Key("try-on-control-deck").Style(foundationPanel(), style.Width(style.Fill), style.MinWidth(0), style.Gap(uitheme.SpaceControl), style.Dynamic(func() style.Attr {
		if tightDeck.Get() {
			return style.Padding(uitheme.SpaceControl, uitheme.SpaceTight)
		}
		return style.Padding(uitheme.SpaceControl, uitheme.SpaceGroup)
	})).
		Role(ui.RoleGroup).Label(title).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(uitheme.SpaceTight), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
			ui.Row().Style(style.Gap(uitheme.SpaceTight), style.Align(style.Center)).Children(func() {
				ui.Icon(icons.Palette()).Style(style.Width(uitheme.IconDefault), style.Height(uitheme.IconDefault), style.TextColor(uitheme.Color(func(t *uitheme.Tokens) style.Color { return t.Brand.Primary }))).AccessHidden(true)
				foundationText(title, uitheme.TextLabel, foundationPrimary).Style(style.FontWeight(style.Semibold))
			})
			ui.Row().Style(style.MaxWidth(style.Percent(100)), style.Padding(2, 8), tryOnPill()).Children(func() {
				foundationLiveText(func() string { return foundationAppearanceSummary(locale, *tokens.Get()) }, uitheme.TextMono, foundationSecondary).Style(style.MinWidth(0))
			})
		})
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(rowGap), style.Align(style.Start)).Children(func() {
			for _, section := range []struct {
				mode           uitheme.AppearanceMode
				label          string
				grow, minWidth float32
			}{
				{uitheme.AppearanceLight, "TryOnLightPresetLabel", 1, 240},
				{uitheme.AppearanceDark, "TryOnDarkPresetLabel", 1.35, 280},
			} {
				col := ui.Column().Key("deck-"+string(section.mode)+"-presets").Style(style.Gap(uitheme.SpaceInline), style.Dynamic(func() style.Attr {
					if wallWidth() < 600 {
						return style.Of(style.Width(style.Fill), style.MinWidth(0))
					}
					return style.Of(style.Grow(section.grow), style.MinWidth(section.minWidth))
				}))
				col.Children(func() {
					heading := foundationCopy(locale, section.label)
					foundationText(heading, uitheme.TextCaption, foundationTertiary).Style(style.FontWeight(style.Semibold))
					ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(uitheme.SpaceInline)).Children(func() {
						presetButton := func(info uitheme.PresetInfo, label string) {
							active := func() bool { return tryOnActive(tokens.Get(), info) }
							key := string(info.Mode) + "-preset-" + foundationPresetKey(info.ID)
							if info.Mode == uitheme.AppearanceBlack {
								key = "preset-oled"
							}
							ui.DynamicOn(func() button.Variant {
								if active() {
									return button.Primary
								}
								return button.Neutral
							}, func(v button.Variant) {
								button.Button(label, button.Options{
									Icon: func() *ui.SVG {
										o := opts.Get()
										if (info.Mode == uitheme.AppearanceLight && o.LightPreset == info.ID) ||
											(info.Mode == uitheme.AppearanceDark && o.Mode != uitheme.AppearanceBlack && o.DarkPreset == info.ID) ||
											(info.Mode == uitheme.AppearanceBlack && active()) {
											return icons.Check()
										}
										return nil
									},
									Style: button.Style{Size: button.Small, Variant: v},
								}).Key(key).Style(style.Padding(0, 8)).Label(heading + " · " + label).OnClick(func() { s.useTryOnPreset(info) })
							})
						}
						for _, info := range foundationPresetsFor(section.mode) {
							presetButton(info, foundationPresetLabel(locale, info))
						}
						if section.mode == uitheme.AppearanceDark {
							presetButton(uitheme.PresetInfo{Mode: uitheme.AppearanceBlack}, foundationCopy(locale, "PresetOLEDShort"))
						}
					})
				})
			}
		})
		ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(uitheme.Color(func(tok *uitheme.Tokens) style.Color { return tok.Border.Hairline }))).AccessHidden(true)
		// Row 2: RadiusStyle, PanelMaterial, Tint, Layout
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(rowGap), style.Align(style.End)).Children(func() {
			deckControlCol := func(key string) ui.Element {
				return ui.Column().Key(key).Style(style.MinWidth(0), style.MaxWidth(style.Percent(100)), style.Gap(uitheme.SpaceInline), style.Width(func() style.Length {
					if tightDeck.Get() {
						return style.Fill
					}
					return style.Auto
				}))
			}
			// Segmented requires a writable signal. Mirror external changes from the
			// window here so both the module and the reading page follow its settings.
			setting := func(current func() string) *ui.Signal[string] {
				val := ui.NewSignal(ui.Untrack(current))
				ui.Watch(current, func(next, _ string) { val.Set(next) })
				return val
			}
			radiusVal := setting(func() string { return foundationRadiusID(tokens.Get().Radius.Style) })
			deckControlCol("deck-radius").Children(func() {
				foundationText(foundationCopy(locale, "TryOnRadiusLabel"), uitheme.TextCaption, foundationTertiary).Style(style.FontWeight(600))
				segmented.Segmented(radiusVal, []segmented.SegmentOption{
					{ID: "sharp", Label: foundationCopy(locale, "RadiusSharp")},
					{ID: "compact", Label: foundationCopy(locale, "RadiusCompact")},
					{ID: "soft", Label: foundationCopy(locale, "RadiusSoft")},
				}, segmented.Options{
					Label: prop.Str(foundationCopy(locale, "TryOnRadiusLabel")),
					Size:  button.Small,
					OnChange: func(id string) {
						s.setRadiusStyle(foundationRadiusFromID(id))
					},
				}).Key("radius-seg")
			})
			// PanelMaterial
			matVal := setting(func() string {
				if opts.Get().PanelMaterial == uitheme.PanelTranslucent {
					return "translucent"
				}
				return "solid"
			})
			deckControlCol("deck-material").Children(func() {
				foundationText(foundationCopy(locale, "TryOnMaterialLabel"), uitheme.TextCaption, foundationTertiary).Style(style.FontWeight(600))
				segmented.Segmented(matVal, []segmented.SegmentOption{
					{ID: "solid", Label: foundationCopy(locale, "MaterialSolid")},
					{ID: "translucent", Label: foundationCopy(locale, "MaterialTranslucent")},
				}, segmented.Options{
					Label: prop.Str(foundationCopy(locale, "TryOnMaterialLabel")),
					Size:  button.Small,
					OnChange: func(id string) {
						if id == "translucent" {
							s.setPanelMaterial(uitheme.PanelTranslucent)
						} else {
							s.setPanelMaterial(uitheme.PanelSolid)
						}
					},
				}).Key("material-seg")
			})
			// Tint quick toggle (0% / 40% / 100%) derived directly from live AppearanceOptions.Tint
			tintVal := setting(func() string { return foundationTintID(opts.Get().Tint) })
			deckControlCol("deck-tint").Children(func() {
				foundationText(foundationCopy(locale, "TryOnTintLabel"), uitheme.TextCaption, foundationTertiary).Style(style.FontWeight(600))
				segmented.Segmented(tintVal, []segmented.SegmentOption{
					{ID: "0", Label: foundationCopy(locale, "TryOnTint0")},
					{ID: "40", Label: foundationCopy(locale, "TryOnTint40")},
					{ID: "100", Label: foundationCopy(locale, "TryOnTint100")},
				}, segmented.Options{
					Label: prop.Str(foundationCopy(locale, "TryOnTintLabel")),
					Size:  button.Small,
					OnChange: func(id string) {
						s.setAppearanceTint(foundationTintFromID(id))
					},
				}).Key("tint-seg")
			})
			ui.Show(canPanorama, func() {
				deckControlCol("deck-layout").Children(func() {
					foundationText(foundationCopy(locale, "TryOnLayoutLabel"), uitheme.TextCaption, foundationTertiary).Style(style.FontWeight(600))
					segmented.Segmented(st.layoutMode, []segmented.SegmentOption{
						{ID: "workbench", Label: foundationCopy(locale, "TryOnLayout2Up")},
						{ID: "panorama", Label: foundationCopy(locale, "TryOnLayout4Up")},
					}, segmented.Options{
						Label: prop.Str(foundationCopy(locale, "TryOnLayoutLabel")),
						Size:  button.Small,
					}).Key("layout-seg")
				})
			})
		})
		// Row 3: Optional Accent Swatch override
		ui.Row().Key("deck-accent").Style(style.Width(style.Fill), style.Wrap(true), style.Gap(uitheme.SpaceTight), style.Align(style.Center)).Children(func() {
			foundationText(foundationCopy(locale, "TryOnAccentLabel"), uitheme.TextCaption, foundationTertiary).Style(style.FontWeight(600))
			for _, choice := range foundationAccentChoices {
				name := foundationCopy(locale, choice.labelKey)
				button.Button(foundationCopy(locale, "TryOnAccentLabel")+" · "+name, button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Small, Selected: func() bool { return opts.Get().Accent == choice.color }},
					Content: func() {
						dot := ui.Box().Style(style.Width(10), style.Height(10), style.Radius(uitheme.RadiusPill)).AccessHidden(true)
						if choice.color.A == 0 {
							dot.Style(uitheme.Style(func(t *uitheme.Tokens) style.Attr {
								return style.Of(style.Background(t.Action.Primary), style.BorderWidth(uitheme.BorderWidthBase), style.BorderColor(t.Border.Control))
							}))
						} else {
							dot.Style(style.Background(choice.color))
						}
						foundationText(name, uitheme.TextCaption, foundationPrimary).Style(style.SingleLine(true)).AccessHidden(true)
					},
				}).Key("accent-"+choice.id).Style(style.Height(26), style.Padding(0, 8), style.Gap(6), style.BorderWidth(uitheme.BorderWidthBase),
					uitheme.Style(func(tok *uitheme.Tokens) style.Attr {
						if opts.Get().Accent == choice.color {
							return style.Of(style.Background(tok.Selection.Surface), style.BorderColor(tok.Selection.Border))
						}
						return style.BorderColor(tok.Border.Subtle)
					})).Tooltip(name).OnClick(func() { s.setAccentColor(choice.color) })
			}
		})
	})
}

func tryOnActive(t *uitheme.Tokens, info uitheme.PresetInfo) bool {
	return t.Mode == info.Mode && (info.Mode == uitheme.AppearanceBlack || t.Preset == info.ID)
}

func (s *State) useTryOnPreset(info uitheme.PresetInfo) {
	if info.Mode == uitheme.AppearanceBlack {
		s.selectAppearance(info.Mode)
	} else {
		s.applyPreset(info.Mode, info.ID)
	}
}

func foundationRadiusID(style uitheme.RadiusStyle) string {
	switch style {
	case uitheme.RadiusSharp:
		return "sharp"
	case uitheme.RadiusSoft:
		return "soft"
	default:
		return "compact"
	}
}

func foundationRadiusFromID(id string) uitheme.RadiusStyle {
	switch id {
	case "sharp":
		return uitheme.RadiusSharp
	case "soft":
		return uitheme.RadiusSoft
	default:
		return uitheme.RadiusCompact
	}
}

const foundationThemeTryOnCode = `// The window adopts the host's appearance. Each preview has its own scope.
theme.AdoptAppearance(appearance)
ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceControl)).Children(func() {
    for _, info := range theme.PresetsFor(theme.AppearanceLight) {
        candidate := theme.NewAppearance(theme.AppearanceOptions{
            Mode:          info.Mode,
            LightPreset:   info.ID,
            Radius:        theme.RadiusCompact,
            PanelMaterial: theme.PanelTranslucent,
            Tint:          theme.TintPercent(40),
        })
        theme.WithAppearance(candidate, func() {
            tokens := theme.TokensOf()
            ui.Column().Style(style.Background(style.Palette.Background), style.Padding(theme.SpaceControl)).Children(func() {
                button.Button(func() string { return theme.FormatHex(tokens.Get().Surface.Canvas) }, button.Options{
                    Style: button.Style{Variant: button.Primary, Size: button.Small},
                })
            })
        })
    }
})`
