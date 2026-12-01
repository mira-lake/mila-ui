package gallery

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/tag"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

type foundationAccentChoice struct {
	id       string
	labelKey string
	color    ui.Color
}

var foundationAccentChoices = []foundationAccentChoice{
	{id: "default", labelKey: "AccentDefault", color: ui.Color{}},
	{id: "cobalt", labelKey: "AccentCobalt", color: ui.Hex("#2867A8")},
	{id: "indigo", labelKey: "AccentIndigoSeed", color: ui.Hex("#4F46E5")},
	{id: "pine", labelKey: "AccentPine", color: ui.Hex("#2F7A52")},
	{id: "ember", labelKey: "AccentEmber", color: ui.Hex("#C25928")},
	{id: "rose", labelKey: "AccentRoseSeed", color: ui.Hex("#B83358")},
	{id: "ink", labelKey: "AccentInk", color: ui.Hex("#18181B")},
}

type foundationTryOnCacheKey struct {
	radius           uitheme.RadiusStyle
	material         uitheme.PanelMaterial
	accent           ui.Color
	highContrast     bool
	highContrastDiff bool
	tint             uitheme.Tint
	typography       uitheme.TypographyOptions
	hostFont         string
}

type foundationTryOnCardState struct {
	query       string
	lastQuery   string
	menuOpen    bool
	lastAction  string
	selectedRow int
	listState   ui.ListState
}

type foundationTryOnState struct {
	layoutMode string // "workbench" | "panorama"
	cacheReady bool
	cacheKey   foundationTryOnCacheKey
	lightApps  []*uitheme.Appearance
	darkApps   []*uitheme.Appearance
	oledApp    *uitheme.Appearance
	cards      map[string]*foundationTryOnCardState
}

func newFoundationTryOnState() foundationTryOnState {
	return foundationTryOnState{
		layoutMode: "workbench",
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
		card = &foundationTryOnCardState{
			selectedRow: 0,
		}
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

func (s *State) foundationThemeTryOnSection() documentSection {
	return documentSection{
		ID:    "theme-try-on",
		Title: foundationCopy(s.locale, "ThemeTryOnTitle"),
		Body: func(c *ui.Context, width float32) {
			tok := uitheme.TokensOf(c)
			uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "ThemeTryOnMeaning")), uitheme.TextBody).TextColor(tok.Text.Secondary)
			inset := documentExampleInset
			if width < 520 {
				inset = uitheme.SpaceTight
			}
			available := width
			if !s.Browser.ModuleStageOnly {
				if w, _ := c.Size(); s.phonePreviewActive(w) {
					available = min(width, browserPhonePreviewInnerWidth)
				} else {
					available = max(float32(0), width-2*inset)
				}
			}
			owner := ui.Column(c).FillWidth().MinWidth(0)
			st := ui.Local(owner, "foundation-try-on-state", newFoundationTryOnState)
			owner.Children(func() {
				s.documentExample(c, documentExampleOptions{
					ID:    "foundation-theme-try-on",
					Label: foundationCopy(c.Locale(), "ThemeTryOnTitle"),
					Code:  foundationThemeTryOnCode,
					Inset: inset,
					Preview: func() {
						s.renderThemeTryOnWall(c, st, available)
					},
				})
			})
		},
	}
}

func (s *State) renderThemeTryOnWall(c *ui.Context, st *foundationTryOnState, available float32) {
	opts := s.currentAppearanceOptions()
	st.ensureAppearances(opts, s.fontFamily)
	locale := c.Locale()
	tok := uitheme.TokensOf(c)

	wallWidth := available
	if wallWidth <= 0 {
		wallWidth = 280
	}
	canPanorama := wallWidth >= 820
	cols := 2
	cardGap := float32(16)
	if wallWidth < 640 {
		cols = 1
	} else if canPanorama && st.layoutMode == "panorama" {
		cols = 4
		cardGap = 12
	}
	fillRow := cols == 1
	cardWidth := wallWidth
	if cols > 1 {
		cardWidth = float32(math.Floor(float64((wallWidth - cardGap*float32(cols-1)) / float32(cols))))
	}

	ui.Column(c).FillWidth().MinWidth(0).Gap(uitheme.SpaceSection).Children(func() {
		s.renderThemeControlDeck(c, st, opts, wallWidth, canPanorama)

		// Band 1: Light Presets
		lightPresets := foundationPresetsFor(uitheme.AppearanceLight)
		ui.Column(c.Key("try-on-light-band")).FillWidth().MinWidth(0).Gap(uitheme.SpaceControl).Children(func() {
			renderTryOnBandHeader(c, tok, foundationCopy(locale, "TryOnLightBand"), strconv.Itoa(len(lightPresets)), foundationCopy(locale, "TryOnLightBandDesc"))
			ui.Row(c).FillWidth().Wrap().Gap(cardGap).AlignItems(ui.Stretch).Children(func() {
				for i, info := range lightPresets {
					cardID := "light-" + foundationPresetKey(info.ID)
					s.renderTryOnPresetCard(c, st, cardID, info, st.lightApps[i], cardWidth, fillRow, false)
				}
			})
		})

		// Band 2: Dark & OLED Presets
		darkPresets := foundationPresetsFor(uitheme.AppearanceDark)
		ui.Column(c.Key("try-on-dark-band")).FillWidth().MinWidth(0).Gap(uitheme.SpaceControl).Children(func() {
			renderTryOnBandHeader(c, tok, foundationCopy(locale, "TryOnDarkBand"), fmt.Sprintf("%d + OLED", len(darkPresets)), foundationCopy(locale, "TryOnDarkBandDesc"))
			ui.Row(c).FillWidth().Wrap().Gap(cardGap).AlignItems(ui.Stretch).Children(func() {
				for i, info := range darkPresets {
					cardID := "dark-" + foundationPresetKey(info.ID)
					s.renderTryOnPresetCard(c, st, cardID, info, st.darkApps[i], cardWidth, fillRow, false)
				}
			})
			oledInfo := uitheme.PresetInfo{Mode: uitheme.AppearanceBlack, Name: "Pure Black (OLED)"}
			s.renderTryOnPresetCard(c, st, "black-oled", oledInfo, st.oledApp, wallWidth, true, true)
		})
	})
}

func renderTryOnBandHeader(c *ui.Context, tok uitheme.Tokens, title, count, desc string) {
	ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceTight).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		ui.Row(c).Gap(uitheme.SpaceTight).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(3, 14).Radius(uitheme.RadiusPill).Background(tok.Brand.Primary).AccessHidden(true)
			uitheme.TokensOf(c).Typography.Apply(ui.Text(c, title), uitheme.TextHeading).FontWeight(600).TextColor(tok.Text.Primary)
			ui.Row(c).Padding(1, 7).Radius(uitheme.RadiusPill).Background(tok.Surface.Inset).Border(uitheme.BorderWidthBase, tok.Border.Hairline).Children(func() {
				uitheme.TokensOf(c).Typography.Apply(ui.Text(c, count), uitheme.TextMono).TextColor(tok.Text.Tertiary)
			})
		})
		uitheme.TokensOf(c).Typography.Apply(ui.Text(c, desc), uitheme.TextCaption).TextColor(tok.Text.Tertiary)
	})
}

func (s *State) renderThemeControlDeck(c *ui.Context, st *foundationTryOnState, opts uitheme.AppearanceOptions, wallWidth float32, canPanorama bool) {
	locale := c.Locale()
	tok := uitheme.TokensOf(c)
	narrowDeck := wallWidth < 600
	tightDeck := wallWidth < 400
	deckPadH := uitheme.SpaceGroup
	rowGap := uitheme.SpaceGroup
	if tightDeck {
		deckPadH = uitheme.SpaceTight
		rowGap = uitheme.SpaceControl
	}

	deck := tok.ApplyPanel(ui.Column(c.Key("try-on-control-deck")).FillWidth().MinWidth(0).Padding(uitheme.SpaceControl, deckPadH).Gap(uitheme.SpaceControl)).
		Role(ui.RoleGroup).Label(foundationCopy(locale, "TryOnSwitcherTitle"))
	deck.Children(func() {
		// Header with live active summary
		ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceTight).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Row(c).Gap(uitheme.SpaceTight).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, icons.Palette()).Size(uitheme.IconDefault, uitheme.IconDefault).TextColor(tok.Brand.Primary).AccessHidden(true)
				uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(locale, "TryOnSwitcherTitle")), uitheme.TextLabel).FontWeight(600).TextColor(tok.Text.Primary)
			})
			ui.Row(c).MaxWidthPercent(100).Padding(2, 8).Radius(uitheme.TokensOf(c).Radius.Small).Background(tok.Surface.Inset).Border(uitheme.BorderWidthBase, tok.Border.Hairline).Children(func() {
				uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationAppearanceSummary(locale, tok)), uitheme.TextMono).TextColor(tok.Text.Secondary).MinWidth(0)
			})
		})

		// Row 1: LightPreset and DarkPreset switchers
		ui.Row(c).FillWidth().Wrap().Gap(rowGap).AlignItems(ui.Start).Children(func() {
			// Light Presets
			lightCol := ui.Column(c.Key("deck-light-presets")).MinWidth(0).Gap(uitheme.SpaceInline)
			if narrowDeck {
				lightCol.FillWidth()
			} else {
				lightCol.Grow(1).MinWidth(240)
			}
			lightCol.Children(func() {
				uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(locale, "TryOnLightPresetLabel")), uitheme.TextCaption).FontWeight(600).TextColor(tok.Text.Tertiary)
				ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceInline).Children(func() {
					for _, info := range foundationPresetsFor(uitheme.AppearanceLight) {
						info := info
						label := foundationPresetLabel(locale, info)
						active := tok.Mode == uitheme.AppearanceLight && tok.Preset == info.ID
						saved := opts.LightPreset == info.ID
						variant := button.Neutral
						if active {
							variant = button.Primary
						}
						var icon *ui.SVG
						if saved {
							icon = icons.Check()
						}
						c.Key("light-preset-" + foundationPresetKey(info.ID))
						button.Button(c, label, button.Options{
							Icon:  icon,
							Style: button.Style{Variant: variant, Size: button.Small, ReduceMotion: true},
						}).Padding(0, 8).Label(foundationCopy(locale, "TryOnLightPresetLabel") + " · " + label).OnClick(func() {
							s.applyPreset(uitheme.AppearanceLight, info.ID)
						})
					}
				})
			})

			// Dark Presets + OLED
			darkCol := ui.Column(c.Key("deck-dark-presets")).MinWidth(0).Gap(uitheme.SpaceInline)
			if narrowDeck {
				darkCol.FillWidth()
			} else {
				darkCol.Grow(1.35).MinWidth(280)
			}
			darkCol.Children(func() {
				uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(locale, "TryOnDarkPresetLabel")), uitheme.TextCaption).FontWeight(600).TextColor(tok.Text.Tertiary)
				ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceInline).Children(func() {
					for _, info := range foundationPresetsFor(uitheme.AppearanceDark) {
						info := info
						label := foundationPresetLabel(locale, info)
						active := tok.Mode == uitheme.AppearanceDark && tok.Preset == info.ID
						saved := opts.DarkPreset == info.ID
						variant := button.Neutral
						if active {
							variant = button.Primary
						}
						var icon *ui.SVG
						if saved {
							icon = icons.Check()
						}
						c.Key("dark-preset-" + foundationPresetKey(info.ID))
						button.Button(c, label, button.Options{
							Icon:  icon,
							Style: button.Style{Variant: variant, Size: button.Small, ReduceMotion: true},
						}).Padding(0, 8).Label(foundationCopy(locale, "TryOnDarkPresetLabel") + " · " + label).OnClick(func() {
							s.applyPreset(uitheme.AppearanceDark, info.ID)
						})
					}
					oledActive := tok.Mode == uitheme.AppearanceBlack
					oledVariant := button.Neutral
					var oledIcon *ui.SVG
					if oledActive {
						oledVariant = button.Primary
						oledIcon = icons.Check()
					}
					oledLabel := foundationCopy(locale, "PresetOLEDShort")
					c.Key("preset-oled")
					button.Button(c, oledLabel, button.Options{
						Icon:  oledIcon,
						Style: button.Style{Variant: oledVariant, Size: button.Small, ReduceMotion: true},
					}).Padding(0, 8).Label(foundationCopy(locale, "TryOnDarkPresetLabel") + " · " + oledLabel).OnClick(func() {
						s.selectAppearance(uitheme.AppearanceBlack)
					})
				})
			})
		})

		ui.Box(c).FillWidth().Height(1).Background(tok.Border.Hairline).AccessHidden(true)

		// Row 2: RadiusStyle, PanelMaterial, Tint, Layout
		ui.Row(c).FillWidth().Wrap().Gap(rowGap).AlignItems(ui.End).Children(func() {
			deckControlCol := func(key string) ui.Element {
				col := ui.Column(c.Key(key)).MinWidth(0).MaxWidthPercent(100).Gap(uitheme.SpaceInline)
				if tightDeck {
					col.FillWidth()
				}
				return col
			}

			// RadiusStyle
			radiusVal := foundationRadiusID(tok.Radius.Style)
			deckControlCol("deck-radius").Children(func() {
				uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(locale, "TryOnRadiusLabel")), uitheme.TextCaption).FontWeight(600).TextColor(tok.Text.Tertiary)
				segmented.Segmented(c.Key("radius-seg"), &radiusVal, []segmented.SegmentOption{
					{ID: "sharp", Label: foundationCopy(locale, "RadiusSharp")},
					{ID: "compact", Label: foundationCopy(locale, "RadiusCompact")},
					{ID: "soft", Label: foundationCopy(locale, "RadiusSoft")},
				}, segmented.Options{
					Label: foundationCopy(locale, "TryOnRadiusLabel"),
					Size:  button.Small,
					OnChange: func(id string) {
						s.setRadiusStyle(foundationRadiusFromID(id))
					},
				})
			})

			// PanelMaterial
			matVal := "solid"
			if opts.PanelMaterial == uitheme.PanelTranslucent {
				matVal = "translucent"
			}
			deckControlCol("deck-material").Children(func() {
				uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(locale, "TryOnMaterialLabel")), uitheme.TextCaption).FontWeight(600).TextColor(tok.Text.Tertiary)
				segmented.Segmented(c.Key("material-seg"), &matVal, []segmented.SegmentOption{
					{ID: "solid", Label: foundationCopy(locale, "MaterialSolid")},
					{ID: "translucent", Label: foundationCopy(locale, "MaterialTranslucent")},
				}, segmented.Options{
					Label: foundationCopy(locale, "TryOnMaterialLabel"),
					Size:  button.Small,
					OnChange: func(id string) {
						if id == "translucent" {
							s.setPanelMaterial(uitheme.PanelTranslucent)
						} else {
							s.setPanelMaterial(uitheme.PanelSolid)
						}
					},
				})
			})

			// Tint quick toggle (0% / 40% / 100%) derived directly from live AppearanceOptions.Tint
			tintVal := foundationTintID(opts.Tint)
			deckControlCol("deck-tint").Children(func() {
				uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(locale, "TryOnTintLabel")), uitheme.TextCaption).FontWeight(600).TextColor(tok.Text.Tertiary)
				segmented.Segmented(c.Key("tint-seg"), &tintVal, []segmented.SegmentOption{
					{ID: "0", Label: foundationCopy(locale, "TryOnTint0")},
					{ID: "40", Label: foundationCopy(locale, "TryOnTint40")},
					{ID: "100", Label: foundationCopy(locale, "TryOnTint100")},
				}, segmented.Options{
					Label: foundationCopy(locale, "TryOnTintLabel"),
					Size:  button.Small,
					OnChange: func(id string) {
						s.setAppearanceTint(foundationTintFromID(id))
					},
				})
			})

			if canPanorama {
				deckControlCol("deck-layout").Children(func() {
					uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(locale, "TryOnLayoutLabel")), uitheme.TextCaption).FontWeight(600).TextColor(tok.Text.Tertiary)
					segmented.Segmented(c.Key("layout-seg"), &st.layoutMode, []segmented.SegmentOption{
						{ID: "workbench", Label: foundationCopy(locale, "TryOnLayout2Up")},
						{ID: "panorama", Label: foundationCopy(locale, "TryOnLayout4Up")},
					}, segmented.Options{
						Label: foundationCopy(locale, "TryOnLayoutLabel"),
						Size:  button.Small,
					})
				})
			}
		})

		// Row 3: Optional Accent Swatch override
		ui.Row(c.Key("deck-accent")).FillWidth().Wrap().Gap(uitheme.SpaceTight).AlignItems(ui.Center).Children(func() {
			uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(locale, "TryOnAccentLabel")), uitheme.TextCaption).FontWeight(600).TextColor(tok.Text.Tertiary)
			for _, choice := range foundationAccentChoices {
				choice := choice
				selected := opts.Accent == choice.color
				name := foundationCopy(locale, choice.labelKey)
				c.Key("accent-" + choice.id)
				btn := button.StyleButton(c, ui.Button(c, ""), button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: true}).
					Height(26).Padding(0, 8).Gap(6).Radius(tok.Radius.Control).
					Label(foundationCopy(locale, "TryOnAccentLabel") + " · " + name).
					Tooltip(name).
					OnClick(func() { s.setAccentColor(choice.color) })
				if selected {
					btn.Background(tok.Selection.Surface).Border(uitheme.BorderWidthBase, tok.Selection.Border)
				} else {
					btn.Border(uitheme.BorderWidthBase, tok.Border.Subtle)
				}
				btn.Children(func() {
					dot := ui.Box(c).Size(10, 10).Radius(uitheme.RadiusPill).AccessHidden(true)
					if choice.color.A == 0 {
						dot.Background(tok.Action.Primary).Border(uitheme.BorderWidthBase, tok.Border.Control)
					} else {
						dot.Background(choice.color)
					}
					uitheme.TokensOf(c).Typography.Apply(ui.Text(c, name), uitheme.TextCaption).TextColor(tok.Text.Primary).SingleLine().AccessHidden(true)
				})
			}
		})
	})
}

func (s *State) renderTryOnPresetCard(c *ui.Context, st *foundationTryOnState, cardID string, info uitheme.PresetInfo, candidateApp *uitheme.Appearance, cardWidth float32, fillRow, featuredOLED bool) {
	locale := c.Locale()
	cardState := st.card(cardID)
	presetName := foundationPresetLabel(locale, info)
	presetDesc := foundationPresetTag(locale, info)
	outerTok := uitheme.TokensOf(c)
	isCurrent := outerTok.Mode == info.Mode &&
		(info.Mode == uitheme.AppearanceBlack || outerTok.Preset == info.ID)

	c.Key("try-on-card-" + cardID)
	uitheme.WithAppearance(c, candidateApp, func() {
		tok := uitheme.TokensOf(c)
		black := tok.Mode == uitheme.AppearanceBlack
		compactCard := cardWidth < 380

		card := ui.Column(c).MinWidth(0).Background(tok.Surface.Canvas).Clip().
			Role(ui.RoleGroup).Label(presetName)
		if fillRow || featuredOLED {
			card.FillWidth()
		} else {
			card.Width(cardWidth)
		}
		if black {
			spec := tok.OLEDCornerSpec(false, uitheme.CornerBracketRest)
			if isCurrent {
				spec = tok.OLEDCornerSpec(false, uitheme.CornerBracketFocus)
			}
			uitheme.ApplyCornerBrackets(card, tok.Radius.Panel, spec)
		} else {
			edge := tok.Border.Base
			if isCurrent {
				edge = tok.Action.Primary
			}
			card.Border(uitheme.BorderWidthBase, edge).Radius(tok.Radius.Panel)
		}

		card.Children(func() {
			// 1. Card Top Header Bar: fixed 2-tier alignment so sibling cards never drift vertically
			btnContrast := uitheme.ContrastRatio(tok.Action.OnPrimary, tok.Action.Primary)
			ui.Column(c.Key("header")).FillWidth().MinWidth(0).Padding(9, 12).Gap(4).
				BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline).Children(func() {
				ui.Row(c).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
					ui.Row(c).Gap(7).AlignItems(ui.Center).Grow(1).MinWidth(0).Children(func() {
						ui.Box(c).Size(3, 15).Radius(uitheme.RadiusPill).Background(tok.Brand.Primary).Shrink(0).AccessHidden(true)
						uitheme.TokensOf(c).Typography.Apply(ui.Text(c, presetName), uitheme.TextLabel).FontWeight(600).TextColor(tok.Text.Primary).SingleLine().Ellipsis("…").MinWidth(0)
					})
					ui.Row(c).Gap(5).AlignItems(ui.Center).Shrink(0).Children(func() {
						if !compactCard {
							ui.Row(c).Padding(1, 5).Radius(tok.Radius.Small).Background(tok.Surface.Inset).Border(uitheme.BorderWidthBase, tok.Border.Hairline).Children(func() {
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, fmt.Sprintf("Btn %.1f:1", btnContrast)), uitheme.TextMono).FontFeatures("tnum").TextColor(tok.Text.Secondary).SingleLine()
							})
							ui.Row(c).Padding(1, 5).Radius(tok.Radius.Small).Background(tok.Surface.Inset).Border(uitheme.BorderWidthBase, tok.Border.Hairline).Children(func() {
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, uitheme.FormatHex(tok.Surface.Canvas)), uitheme.TextMono).TextColor(tok.Text.Tertiary).SingleLine()
							})
						}
						useLabel := foundationCopy(locale, "TryOnUsePreset")
						useVariant := button.Quiet
						var useIcon *ui.SVG
						if isCurrent {
							useLabel = foundationCopy(locale, "TryOnActivePreset")
							useVariant = button.Neutral
							useIcon = icons.Check()
						}
						c.Key("use-preset")
						button.Button(c, useLabel, button.Options{
							Icon:  useIcon,
							Style: button.Style{Variant: useVariant, Size: button.Small, ReduceMotion: true},
						}).Height(24).Padding(0, 7).FontSize(uitheme.TokensOf(c).Typography.Micro).
							Label(presetName + " · " + useLabel).
							OnClick(func() {
								if info.Mode == uitheme.AppearanceBlack {
									s.selectAppearance(uitheme.AppearanceBlack)
								} else {
									s.applyPreset(info.Mode, info.ID)
								}
							})
					})
				})
				if !compactCard {
					ui.Text(c, presetDesc).FontSize(tok.Typography.Micro).LineHeight(uitheme.LineHeightCompact).TextColor(tok.Text.Tertiary).SingleLine().Ellipsis("…").Padding(0, 0, 0, 10)
				}
			})

			// 2. Miniature Workbench Body: Mini Sidebar + Interactive Controls & Portal Overlay
			bodyLayout := ui.Row(c.Key("workbench")).FillWidth().MinWidth(0).AlignItems(ui.Stretch)
			if compactCard {
				bodyLayout.Column()
			}
			bodyLayout.Children(func() {
				// 2a. Mini Sidebar Preview
				sidebarBox := ui.Column(c.Key("mini-sidebar")).Background(navigationBackground(c)).Padding(10, 7).Gap(4)
				if compactCard {
					sidebarBox.FillWidth().BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline)
				} else {
					sbWidth := float32(104)
					if cardWidth >= 480 {
						sbWidth = 120
					}
					if featuredOLED {
						sbWidth = 168
					}
					sidebarBox.Width(sbWidth).Shrink(0).BorderWidth(0, 1, 0, 0).BorderColor(tok.Border.Hairline)
				}
				sidebarBox.Children(func() {
					ui.Row(c).FillWidth().Gap(5).AlignItems(ui.Center).Padding(0, 6, 3, 6).Children(func() {
						ui.Box(c).Size(2, 10).Radius(uitheme.RadiusPill).Background(tok.Brand.Primary).AccessHidden(true)
						ui.Text(c, foundationCopy(locale, "TryOnSidebarSection")).FontSize(tok.Typography.Micro).LineHeight(uitheme.LineHeightCompact).FontWeight(600).TextColor(tok.Text.Tertiary).SingleLine()
					})
					navList := ui.Column(c).FillWidth().Gap(3)
					if compactCard {
						navList.Row().Wrap().Gap(4)
					}
					navList.Children(func() {
						selRow := tok.ApplyInteractive(ui.Row(c).Padding(4, 8, 4, 11).AlignItems(ui.Center).Gap(5), true, false, false)
						if !compactCard {
							selRow.FillWidth()
						}
						selRow.Children(func() {
							ui.Text(c, foundationCopy(locale, "TryOnNavActive")).FontSize(tok.Typography.Micro).LineHeight(uitheme.LineHeightCompact).FontWeight(600).TextColor(tok.Selection.Text).SingleLine()
						})
						hoverBg := tok.Surface.Hover
						if black {
							hoverBg = tok.Surface.Canvas
						}
						hoverRow := ui.Row(c).Padding(4, 8).Radius(tok.Radius.Control).Background(hoverBg).AlignItems(ui.Center)
						if black {
							hoverRow.Border(uitheme.BorderWidthBase, tok.Border.Subtle)
						}
						if !compactCard {
							hoverRow.FillWidth()
						}
						hoverRow.Children(func() {
							ui.Text(c, foundationCopy(locale, "TryOnNavHover")).FontSize(tok.Typography.Micro).LineHeight(uitheme.LineHeightCompact).TextColor(tok.Text.Secondary).SingleLine()
						})
						if !compactCard {
							ui.Row(c).FillWidth().Padding(4, 8).Radius(tok.Radius.Control).AlignItems(ui.Center).Children(func() {
								ui.Text(c, foundationCopy(locale, "TryOnNavRest")).FontSize(tok.Typography.Micro).LineHeight(uitheme.LineHeightCompact).TextColor(tok.Text.Tertiary).SingleLine()
							})
						}
					})
				})

				// 2b. Interactive Controls + Portal Menu + Tags + Virtualized List Pane
				pane := ui.Column(c.Key("mini-pane")).Grow(1).MinWidth(0).Padding(10, 10).Gap(9)
				pane.Children(func() {
					// Real control card sitting on browserCatalogSurface
					ctrlCard := ui.Column(c.Key("controls-surface")).FillWidth().MinWidth(0).Padding(9).Gap(8).
						Radius(tok.Radius.Card).Background(browserCatalogSurface(tok)).Border(uitheme.BorderWidthBase, browserCatalogBorder(tok))
					ctrlCard.Children(func() {
						// Real Buttons + Portal Menu Trigger
						ui.Row(c).FillWidth().Wrap().Gap(5).AlignItems(ui.Center).Children(func() {
							primaryLbl := foundationCopy(locale, "TryOnBtnPrimary")
							c.Key("btn-primary")
							button.Button(c, primaryLbl, button.Options{
								Style: button.Style{Variant: button.Primary, Size: button.Small, ReduceMotion: true},
							}).Padding(0, 8).Label(presetName + " · " + primaryLbl).OnClick(func() {
								cardState.lastAction = primaryLbl
							})

							secondaryLbl := foundationCopy(locale, "TryOnBtnSecondary")
							c.Key("btn-secondary")
							button.Button(c, secondaryLbl, button.Options{
								Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: true},
							}).Padding(0, 8).Label(presetName + " · " + secondaryLbl).OnClick(func() {
								cardState.lastAction = secondaryLbl
							})

							if !compactCard {
								quietLbl := foundationCopy(locale, "TryOnBtnQuiet")
								c.Key("btn-quiet")
								button.Button(c, quietLbl, button.Options{
									Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: true},
								}).Padding(0, 6).Label(presetName + " · " + quietLbl).OnClick(func() {
									cardState.query = ""
									cardState.selectedRow = 0
									cardState.lastAction = quietLbl
								})
							}

							// Real clickable Portal Menu proving scoped Appearance propagation without sibling bleed
							matName := foundationCopy(locale, "MaterialSolid")
							if tok.PanelMaterial == uitheme.PanelTranslucent && !black {
								matName = foundationCopy(locale, "MaterialTranslucent")
							}
							menuLbl := foundationCopy(locale, "TryOnMenuTrigger")
							groups := []menu.MenuGroup{
								{
									ID:    "scoped-actions",
									Label: foundationCopy(locale, "TryOnMenuGroup"),
									Items: []menu.Entry{
										{ID: "inspect", Label: foundationCopy(locale, "TryOnMenuInspect"), Icon: icons.Compass(), Value: uitheme.FormatHex(tok.Surface.Overlay)},
										{ID: "apply", Label: foundationCopy(locale, "TryOnMenuApply"), Icon: icons.Check()},
										{ID: "clear", Label: foundationCopy(locale, "TryOnMenuReset"), Icon: icons.RotateCcw(), Danger: true},
									},
								},
							}
							c.Key("portal-menu")
							trigger := menu.DropdownMenu(c, &cardState.menuOpen, groups, menu.Options{
								Label:  menuLbl,
								Title:  presetName,
								Detail: matName + " · " + uitheme.FormatHex(tok.Surface.Overlay),

								Trigger: button.Options{
									Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: true},
								},
								OnAction: func(id string) {
									switch id {
									case "inspect":
										cardState.lastAction = foundationCopy(locale, "TryOnMenuInspect") + " " + uitheme.FormatHex(tok.Surface.Overlay)
									case "apply":
										if info.Mode == uitheme.AppearanceBlack {
											s.selectAppearance(uitheme.AppearanceBlack)
										} else {
											s.applyPreset(info.Mode, info.ID)
										}
										cardState.lastAction = foundationCopy(locale, "TryOnActivePreset")
									case "clear":
										cardState.query = ""
										cardState.selectedRow = 0
										cardState.lastAction = ""
									}
								},
							})
							if trigger.Valid() {
								trigger.Label(presetName + " · " + menuLbl)
							}
						})

						// Real Input control
						c.Key("try-on-input")
						input.Input(c, &cardState.query, input.Options{
							Label:       presetName + " · " + foundationCopy(locale, "TryOnInputLabel"),
							Placeholder: foundationCopy(locale, "TryOnInputPlaceholder"),
							Icon:        icons.Search(),
							Size:        button.Small,
						})

						// Compact semantic tags & status badges
						ui.Row(c).FillWidth().Wrap().Gap(5).AlignItems(ui.Center).Children(func() {
							c.Key("tag-brand")
							tag.Tag(c, foundationCopy(locale, "TryOnTagBrand"), tag.Options{Tone: tag.TagBrand, ReduceMotion: true})
							c.Key("tag-ok")
							tag.Tag(c, foundationCopy(locale, "TryOnTagReady"), tag.Options{Tone: tag.TagSuccess, ReduceMotion: true})
							c.Key("tag-warn")
							tag.Tag(c, foundationCopy(locale, "TryOnTagReview"), tag.Options{Tone: tag.TagWarning, ReduceMotion: true})
							c.Key("tag-risk")
							tag.Tag(c, foundationCopy(locale, "TryOnTagAlert"), tag.Options{Tone: tag.TagDanger, ReduceMotion: true})
							if cardState.lastAction != "" {
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, "· "+cardState.lastAction), uitheme.TextMono).TextColor(tok.Text.Tertiary).SingleLine()
							}
						})
					})

					// 3. Compact 8-family semantic ink + derived Moss tool-icon swatch row
					renderTryOnInkSwatchRow(c, tok, locale)

					// 4. Compact Virtualized ui.List snippet proving deferred row builder inheritance
					renderTryOnDeferredList(c, cardState, presetName, locale)
				})
			})
		})
	})
}

func renderTryOnInkSwatchRow(c *ui.Context, tok uitheme.Tokens, locale string) {
	mossTone := uitheme.Tone{
		Text:           tok.Accent.Green.Text.Mix(tok.Accent.Amber.Text, 0.45),
		Mark:           tok.Accent.Green.Mark.Mix(tok.Accent.Amber.Mark, 0.45),
		Surface:        tok.Accent.Green.Surface.Mix(tok.Accent.Amber.Surface, 0.45),
		SurfaceHover:   tok.Accent.Green.SurfaceHover.Mix(tok.Accent.Amber.SurfaceHover, 0.45),
		SurfacePressed: tok.Accent.Green.SurfacePressed.Mix(tok.Accent.Amber.SurfacePressed, 0.45),
		Border:         tok.Accent.Green.Border.Mix(tok.Accent.Amber.Border, 0.45),
		Fill:           tok.Accent.Green.Fill.Mix(tok.Accent.Amber.Fill, 0.45),
		FillHover:      tok.Accent.Green.FillHover.Mix(tok.Accent.Amber.FillHover, 0.45),
		FillPressed:    tok.Accent.Green.FillPressed.Mix(tok.Accent.Amber.FillPressed, 0.45),
		OnFill:         tok.Accent.Green.OnFill,
	}

	families := []struct {
		id   string
		name string
		icon *ui.SVG
		tone uitheme.Tone
	}{
		{"brand", "Brand", icons.Pencil(), tok.Accent.Brand},
		{"blue", "Blue", icons.Search(), tok.Accent.Blue},
		{"indigo", "Indigo", icons.Layers(), tok.Accent.Indigo},
		{"purple", "Purple", icons.Sparkles(), tok.Accent.Purple},
		{"teal", "Teal", icons.Globe(), tok.Accent.Teal},
		{"green", "Green", icons.Terminal(), tok.Accent.Green},
		{"moss", "Moss", icons.Cpu(), mossTone},
		{"amber", "Amber", icons.FileText(), tok.Accent.Amber},
		{"rose", "Rose", icons.Flag(), tok.Accent.Rose},
	}

	tintPct := int(tok.DefaultTint.Percent(uitheme.DefaultTintAmount) + 0.5)
	ui.Column(c.Key("ink-swatches")).FillWidth().MinWidth(0).Gap(5).Children(func() {
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, foundationCopy(locale, "TryOnInkRowTitle")).FontSize(tok.Typography.Micro).LineHeight(uitheme.LineHeightCompact).FontWeight(600).TextColor(tok.Text.Tertiary).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
			uitheme.TokensOf(c).Typography.Apply(ui.Text(c, fmt.Sprintf("Tint %d%%", tintPct)), uitheme.TextMono).FontFeatures("tnum").TextColor(tok.Text.Tertiary).SingleLine().Shrink(0)
		})
		ui.Row(c).FillWidth().Wrap().Gap(4).AlignItems(ui.Center).Children(func() {
			for _, f := range families {
				c.Key("ink-" + f.id)
				tinted := tok.TintTone(f.tone, tok.DefaultTint)
				glyph := tok.TintColor(f.tone.Mark, tok.Text.Tertiary, tok.DefaultTint)
				chip := ui.Row(c).Padding(3, 6).Gap(4).Radius(tok.Radius.Small).
					Background(tinted.Surface).Border(uitheme.BorderWidthBase, tinted.Border).
					AlignItems(ui.Center).Tooltip(f.name + " · " + uitheme.FormatHex(glyph))
				chip.Children(func() {
					ui.Icon(c, f.icon).Size(12, 12).TextColor(glyph).AccessHidden(true)
					ui.Text(c, f.name).FontSize(tok.Typography.Micro).LineHeight(uitheme.LineHeightCompact).TextColor(tinted.Text).SingleLine()
				})
			}
		})
	})
}

type tryOnDeferredRowSpec struct {
	id    string
	label string
	role  func(uitheme.Tokens) (ui.Color, ui.Color)
}

var tryOnDeferredRows = []tryOnDeferredRowSpec{
	{id: "canvas", label: "Canvas", role: func(t uitheme.Tokens) (ui.Color, ui.Color) { return t.Surface.Canvas, t.Accent.Blue.Mark }},
	{id: "raised", label: "Raised", role: func(t uitheme.Tokens) (ui.Color, ui.Color) { return t.Surface.Raised, t.Accent.Purple.Mark }},
	{id: "overlay", label: "Overlay", role: func(t uitheme.Tokens) (ui.Color, ui.Color) { return t.Surface.Overlay, t.Accent.Teal.Mark }},
	{id: "primary", label: "Primary", role: func(t uitheme.Tokens) (ui.Color, ui.Color) { return t.Action.Primary, t.Accent.Green.Mark }},
	{id: "focus", label: "Focus", role: func(t uitheme.Tokens) (ui.Color, ui.Color) { return t.Focus.Ring, t.Accent.Amber.Mark }},
	{id: "brand", label: "Brand", role: func(t uitheme.Tokens) (ui.Color, ui.Color) { return t.Brand.Primary, t.Accent.Brand.Mark }},
}

func renderTryOnDeferredList(c *ui.Context, cardState *foundationTryOnCardState, presetName, locale string) {
	cardTheme := c.Theme()
	tok := uitheme.TokensOf(c)
	quiet := *cardTheme
	quiet.Accent, quiet.AccentText = ui.Transparent, cardTheme.Text
	quiet.InactiveAccent = ui.Transparent
	quiet.SurfaceHover = ui.Transparent

	query := strings.ToLower(strings.TrimSpace(cardState.query))
	filtered := tryOnDeferredRows
	if query != "" {
		matched := make([]tryOnDeferredRowSpec, 0, len(tryOnDeferredRows))
		for _, spec := range tryOnDeferredRows {
			tokenCol, _ := spec.role(tok)
			if strings.Contains(strings.ToLower(spec.label), query) ||
				strings.Contains(strings.ToLower(uitheme.FormatHex(tokenCol)), query) {
				matched = append(matched, spec)
			}
		}
		filtered = matched
	}
	if cardState.lastQuery != query {
		cardState.lastQuery = query
		cardState.listState = ui.ListState{}
		cardState.selectedRow = 0
	}
	if len(filtered) == 0 {
		cardState.selectedRow = -1
	} else if cardState.selectedRow < 0 || cardState.selectedRow >= len(filtered) {
		cardState.selectedRow = 0
	}

	cardState.listState.Selected = &cardState.selectedRow
	cardState.listState.Label = func(i int) string {
		if i < 0 || i >= len(filtered) {
			return ""
		}
		return filtered[i].label
	}

	ui.Column(c.Key("deferred-list-wrap")).FillWidth().MinWidth(0).Gap(4).Children(func() {
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, foundationCopy(locale, "TryOnDeferredListTitle")).FontSize(tok.Typography.Micro).LineHeight(uitheme.LineHeightCompact).FontWeight(600).TextColor(tok.Text.Tertiary).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
			if query != "" {
				uitheme.TokensOf(c).Typography.Apply(ui.Text(c, fmt.Sprintf("%d/%d", len(filtered), len(tryOnDeferredRows))), uitheme.TextMono).FontFeatures("tnum").TextColor(tok.Text.Tertiary).SingleLine().Shrink(0)
			}
		})
		box := ui.Column(c).FillWidth().MinWidth(0).Height(78).Padding(3).
			Radius(tok.Radius.Control).Background(tok.Surface.Inset).Border(uitheme.BorderWidthBase, tok.Border.Hairline).Clip()
		box.Children(func() {
			if len(filtered) == 0 {
				ui.Row(c).FillWidth().FillHeight().Center().Children(func() {
					ui.Text(c, foundationCopy(locale, "TryOnListEmpty")).FontSize(tok.Typography.Micro).LineHeight(uitheme.LineHeightCompact).TextColor(tok.Text.Tertiary)
				})
				return
			}
			ui.Themed(c, &quiet).Background(ui.Transparent).FillWidth().FillHeight().MinWidth(0).MinHeight(0).Children(func() {
				native := ui.List(c, &cardState.listState, len(filtered)).
					Label(presetName + " · " + foundationCopy(locale, "TryOnDeferredListTitle")).
					FillWidth().FillHeight().MinWidth(0).MinHeight(0).
					ItemKey(func(i int) any { return filtered[i].id })
				native.Rows(func(r ui.ListRow) {
					if r.Index < 0 || r.Index >= len(filtered) {
						return
					}
					spec := filtered[r.Index]
					ui.Themed(r.Context, cardTheme).FillWidth().Children(func() {
						rowTok := uitheme.TokensOf(r.Context)
						tokenCol, dotCol := spec.role(rowTok)
						tintedDot := rowTok.TintColor(dotCol, rowTok.Text.Tertiary, rowTok.DefaultTint)
						row := rowTok.ApplyInteractive(
							ui.Row(r.Context).FillWidth().Height(24).Padding(0, 8, 0, 10).Gap(6).AlignItems(ui.Center).Justify(ui.SpaceBetween),
							r.Selected(), r.Hovered(), r.Pressed(),
						)
						row.Children(func() {
							ui.Row(r.Context).Gap(6).AlignItems(ui.Center).MinWidth(0).Children(func() {
								ui.Box(r.Context).Size(7, 7).Radius(uitheme.RadiusPill).Background(tintedDot).Shrink(0).AccessHidden(true)
								ui.Text(r.Context, spec.label).FontSize(rowTok.Typography.Micro).LineHeight(uitheme.LineHeightCompact).TextColor(rowTok.Text.Primary).SingleLine()
							})
							rowTok.Typography.Apply(ui.Text(r.Context, uitheme.FormatHex(tokenCol)), uitheme.TextMono).TextColor(rowTok.Text.Tertiary).SingleLine()
						})
					})
				})
			})
		})
	})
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

const foundationThemeTryOnCode = `// Retain the window Appearance on host state and construct candidate presets once
// (rebuild only when options change) instead of allocating NewAppearance per frame.
theme.Adopt(c, appearance)

wall := ui.Column(c).FillWidth().Gap(12)
candidates := ui.Local(wall, "preset-cards", func() []*theme.Appearance {
    presets := theme.PresetsFor(theme.AppearanceLight)
    apps := make([]*theme.Appearance, 0, len(presets))
    for _, info := range presets {
        apps = append(apps, theme.NewAppearance(theme.AppearanceOptions{
            Mode:          info.Mode,
            LightPreset:   info.ID,
            Radius:        theme.RadiusCompact,
            PanelMaterial: theme.PanelTranslucent,
            Tint:          theme.TintPercent(40),
        }))
    }
    return apps
})

wall.Children(func() {
    for i, candidate := range *candidates {
        c.Key(i)
        theme.WithAppearance(c, candidate, func() {
            ctok := theme.TokensOf(c)
            ui.Column(c).Background(ctok.Surface.Canvas).Padding(12).Children(func() {
                button.Button(c, theme.FormatHex(ctok.Surface.Canvas), button.Options{
                    Style: button.Style{Variant: button.Primary, Size: button.Small},
                })
            })
        })
    }
})`
