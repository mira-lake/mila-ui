package appearance

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ThemePicker renders a three-tier progressive-disclosure theme selector:
//
//  1. Three mode miniature preview cards (Light, Dark, Pure Black OLED) showing
//     each mode's active preset name and real cached surface tokens.
//  2. Dynamic theme preset swatch cards (4 compact Light or 4 compact Dark cards
//     with paired tactile color orbs), or a single calm inset notice strip when
//     Pure Black OLED is active. Light and Dark presets are stored independently.
//  3. An optional default-collapsed expandable live workbench preview (omitted
//     when ThemePickerOptions.HidePreview is true).
//
// Key independent instances with c.Key and retain state on the window model.
// The host adopts the returned theme.AppearanceOptions inside OnChange.
// A nil state uses element-local fallback state scoped to the mounted picker.
func ThemePicker(c *ui.Context, state *ThemePickerState, value theme.AppearanceOptions, o ThemePickerOptions) ui.Element {
	tok := theme.TokensOf(c)
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl)
	st := state
	if st == nil {
		st = ui.Local(root, "mila-appearance-theme-picker", func() ThemePickerState { return ThemePickerState{} })
	}

	mode := normalizeMode(value.Mode)
	modeGroupLabel := o.Label
	if modeGroupLabel == "" {
		modeGroupLabel = i18n.Text(c, "appearanceModeTitle", nil)
	}
	presetGroupLabel := o.PresetLabel
	if presetGroupLabel == "" {
		presetGroupLabel = i18n.Text(c, "appearancePresetTitle", nil)
	}

	lightInfo := resolvePresetInfo(theme.AppearanceLight, value.LightPreset)
	darkInfo := resolvePresetInfo(theme.AppearanceDark, value.DarkPreset)

	modeOptions := []radiocard.Option{
		{
			ID:          string(theme.AppearanceLight),
			Label:       i18n.Text(c, "appearanceModeLight", nil),
			Description: PresetLabel(c, lightInfo),
		},
		{
			ID:          string(theme.AppearanceDark),
			Label:       i18n.Text(c, "appearanceModeDark", nil),
			Description: PresetLabel(c, darkInfo),
		},
		{
			ID:          string(theme.AppearanceBlack),
			Label:       i18n.Text(c, "appearanceModeBlack", nil),
			Description: i18n.Text(c, "appearanceModeBlackSubtitle", nil),
		},
	}

	return root.Children(func() {
		// Layer 1: 3 Mode Miniature Preview Cards.
		modeVal := mode
		radiocard.RadioCards(c.Key("mode-cards"), &modeVal, modeOptions, radiocard.Options{
			Label:        modeGroupLabel,
			MinCardWidth: 168,
			Disabled:     o.Disabled,
			ReduceMotion: o.ReduceMotion,
			Preview: func(id string) {
				cardMode := normalizeMode(theme.AppearanceMode(id))
				presetID := theme.PresetMoon
				switch cardMode {
				case theme.AppearanceLight:
					presetID = value.LightPreset
				case theme.AppearanceDark:
					presetID = value.DarkPreset
				}
				sw := st.swatch(value, cardMode, presetID)
				renderModeMiniature(c, cardMode, sw)
			},
			OnChange: func(id string) {
				if o.Disabled || o.OnChange == nil {
					return
				}
				next := value
				next.Mode = normalizeMode(theme.AppearanceMode(id))
				if next.Mode != mode || value.Mode == "" {
					o.OnChange(next)
				}
			},
		})

		// Layer 2: Dynamic Preset Swatch Cards (Light/Dark) or single OLED notice.
		ui.Column(c.Key("preset-tier")).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
			if mode == theme.AppearanceBlack {
				ui.Row(c.Key("preset-oled-notice")).FillWidth().MinWidth(0).
					Padding(theme.SpaceTight, theme.SpaceControl).Gap(theme.SpaceTight).AlignItems(ui.Center).
					Radius(tok.Radius.Control).Background(tok.Surface.Inset).
					Border(theme.BorderWidthBase, tok.Border.Hairline).Children(func() {
					ui.Icon(c, icons.Eclipse()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).
						TextColor(tok.Text.Secondary).AccessHidden(true)
					ui.Text(c, i18n.Text(c, "appearancePresetOLEDNote", nil)).
						FontSize(tok.Typography.Caption).LineHeight(theme.LineHeightCompact).
						TextColor(tok.Text.Secondary).Grow(1).MinWidth(0)
				})
				return
			}

			ui.Text(c.Key("preset-heading"), presetGroupLabel).
				FontSize(tok.Typography.Caption).FontWeight(600).TextColor(tok.Text.Secondary)

			presets := theme.PresetsFor(mode)
			presetOpts := make([]radiocard.Option, 0, len(presets))
			for _, info := range presets {
				presetOpts = append(presetOpts, radiocard.Option{
					ID:    presetOptionID(info.ID),
					Label: PresetLabel(c, info),
				})
			}
			activeID := activePresetID(value, mode)
			presetVal := presetOptionID(activeID)
			radiocard.RadioCards(c.Key("preset-cards"), &presetVal, presetOpts, radiocard.Options{
				Label:        presetGroupLabel,
				Compact:      true,
				MinCardWidth: 140,
				Disabled:     o.Disabled,
				ReduceMotion: o.ReduceMotion,
				Preview: func(id string) {
					sw := st.swatch(value, mode, presetFromOptionID(id))
					renderPresetSwatchTile(c, sw)
				},
				OnChange: func(id string) {
					if o.Disabled || o.OnChange == nil {
						return
					}
					chosen := presetFromOptionID(id)
					next := value
					next.Mode = mode
					switch mode {
					case theme.AppearanceLight:
						if next.LightPreset == chosen {
							return
						}
						next.LightPreset = chosen
					case theme.AppearanceDark:
						if next.DarkPreset == chosen {
							return
						}
						next.DarkPreset = chosen
					}
					o.OnChange(next)
				},
			})
		})

		// Layer 3: Optional default-collapsed live workbench preview.
		if !o.HidePreview {
			summary := modeAndPresetSummary(c, value)
			card.ExpandableCard(c.Key("live-preview"), &st.PreviewExpanded, card.ExpandableCardOptions{
				Title: i18n.Text(c, "appearanceStageTitle", nil),
				Icon:  icons.Eye(),
				Summary: func() {
					sumTok := theme.TokensOf(c)
					ui.Row(c).Padding(2, 8).Radius(theme.RadiusPill).
						Background(sumTok.Surface.Inset).Border(theme.BorderWidthBase, sumTok.Border.Hairline).
						AlignItems(ui.Center).Children(func() {
						ui.Text(c, summary).FontSize(sumTok.Typography.Micro).FontWeight(500).
							TextColor(sumTok.Text.Secondary).SingleLine().Ellipsis("…")
					})
				},
			}, func() {
				previewVal := SettingsValue{
					Theme:        value,
					CodeStyle:    o.CodeStyle,
					ReadingWidth: o.ReadingWidth,
					Motion:       o.Motion,
				}
				renderLiveWorkbenchPreview(c, st, previewVal, o.AvailableWidth, o.ReduceMotion)
			})
		}
	})
}
