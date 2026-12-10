package appearance

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

const codeStyleAutoOptionID = "auto"

func codeStyleLabel(c *ui.Context, style codeblock.CodeStyle) string {
	switch style {
	case codeblock.CodeStyleMila:
		return "Mila"
	case codeblock.CodeStyleClassic:
		return "Classic"
	case codeblock.CodeStyleCatppuccin:
		return "Catppuccin"
	case codeblock.CodeStyleGitHub:
		return "GitHub"
	case codeblock.CodeStyleTokyoNight:
		return "Tokyo Night"
	case codeblock.CodeStyleDracula:
		return "Dracula"
	default:
		return i18n.Text(c, "appearanceCodeStyleAuto", nil)
	}
}

func codeStyleOptionID(style codeblock.CodeStyle) string {
	if style == codeblock.CodeStyleAuto {
		return codeStyleAutoOptionID
	}
	return string(style)
}

func codeStyleFromOptionID(id string) codeblock.CodeStyle {
	if id == "" || id == codeStyleAutoOptionID {
		return codeblock.CodeStyleAuto
	}
	return codeblock.CodeStyle(id)
}

func codeStyleOptions(c *ui.Context) []picker.SelectOption {
	out := make([]picker.SelectOption, 0, 7)
	out = append(out, picker.SelectOption{
		ID:    codeStyleAutoOptionID,
		Label: i18n.Text(c, "appearanceCodeStyleAuto", nil),
	})
	for _, style := range codeblock.CodeStyles() {
		out = append(out, picker.SelectOption{
			ID:    string(style),
			Label: codeStyleLabel(c, style),
		})
	}
	return out
}

func emitThemeUpdate(value SettingsValue, o SettingsOptions, mutate func(*theme.AppearanceOptions)) {
	if o.OnThemeChange == nil {
		return
	}
	next := value.Theme
	next.Mode = normalizeMode(next.Mode)
	mutate(&next)
	o.OnThemeChange(next)
}

func dedupeAccents(choices []AccentChoice) []AccentChoice {
	out := make([]AccentChoice, 0, len(choices))
	seenID := make(map[string]bool, len(choices))
	seenColor := make(map[ui.Color]bool, len(choices))
	for _, ch := range choices {
		if strings.TrimSpace(ch.ID) == "" || seenID[ch.ID] || seenColor[ch.Color] {
			continue
		}
		seenID[ch.ID] = true
		seenColor[ch.Color] = true
		out = append(out, ch)
	}
	return out
}

func renderThemeSection(c *ui.Context, st *SettingsState, value SettingsValue, o SettingsOptions) {
	tok := theme.TokensOf(c)
	opts := value.Theme
	mode := normalizeMode(opts.Mode)
	opaqueFloating := theme.TraitsFor(mode, opts.HighContrast).OpaqueFloating
	text := func(key string) string { return i18n.Text(c, key, nil) }

	settings.Section(c.Key("sec-theme"), settings.SectionOptions{
		Title:         text("appearanceSecThemeTitle"),
		Description:   text("appearanceSecThemeDesc"),
		ModifiedCount: ThemeModifiedCount(value),
		Disabled:      o.Disabled,
		OnReset: func() {
			if o.OnTintCommit != nil {
				o.OnTintCommit(theme.Tint{})
			}
			if o.OnCodeStyleChange != nil {
				o.OnCodeStyleChange(codeblock.CodeStyleAuto)
			}
			emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) {
				t.Mode = theme.AppearanceDark
				t.LightPreset = theme.PresetMoon
				t.DarkPreset = theme.PresetMoon
				t.Accent = ui.Color{}
				t.Tint = theme.Tint{}
				t.Radius = theme.RadiusCompact
				t.PanelMaterial = theme.PanelSolid
				t.HighContrast = false
				t.HighContrastDiff = false
			})
		},
	}, func(sc *settings.Scope) {
		// 1. Embedded ThemePicker (Mode miniature cards + dynamic 4 preset swatch cards or OLED notice).
		sc.Block(c.Key("theme-picker-block"), settings.BlockOptions{Disabled: o.Disabled}, func() {
			ThemePicker(c.Key("theme-picker"), &st.Theme, opts, ThemePickerOptions{
				HidePreview:  true,
				Disabled:     o.Disabled,
				ReduceMotion: o.ReduceMotion,
				OnChange: func(next theme.AppearanceOptions) {
					if o.OnThemeChange != nil {
						o.OnThemeChange(next)
					}
				},
			})
		})

		// 2. Primary Accent (Preset toggle + curated circular swatches + custom ColorPicker).
		sc.Row(c.Key("accent"), settings.RowOptions{
			Title:         text("appearanceAccentTitle"),
			Description:   text("appearanceAccentDesc"),
			MinLabelWidth: 168,
			Modified:      opts.Accent.A != 0,
			OnReset: func() {
				emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.Accent = ui.Color{} })
			},
		}, func() {
			renderAccentPicker(c, st, value, o, tok)
		})

		// 3. Interface Color Tint (Global: true bound to stable &st.tintCommitted).
		committedTint := opts.Tint
		st.tintCommitted = committedTint
		sc.TintRow(c.Key("global-tint"), &st.tintEdit, &st.tintCommitted, settings.TintRowOptions{
			Title:       text("appearanceTintTitle"),
			Description: text("appearanceTintDesc"),
			Global:      true,
			Disabled:    o.Disabled,
			OnChange: func() {
				if o.OnTintPreview != nil {
					o.OnTintPreview(st.tintEdit.PreviewTint(st.tintCommitted))
				}
			},
			OnCommit: func() {
				if o.OnTintCommit != nil {
					o.OnTintCommit(st.tintCommitted)
				}
			},
			OnCancel: func() {
				if o.OnTintPreview != nil {
					o.OnTintPreview(committedTint)
				}
			},
			OnReset: func() {
				if o.OnTintCommit != nil {
					o.OnTintCommit(theme.Tint{})
				}
			},
		})

		// 4. Corner Radius.
		radVal := radiusID(opts.Radius)
		sc.Row(c.Key("radius"), settings.RowOptions{
			Title:       text("appearanceRadiusTitle"),
			Description: text("appearanceRadiusDesc"),
			Modified:    opts.Radius != theme.RadiusCompact,
			OnReset: func() {
				emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.Radius = theme.RadiusCompact })
			},
		}, func() {
			segmented.Segmented(c.Key("radius-seg"), &radVal, []segmented.SegmentOption{
				{ID: "sharp", Label: text("appearanceRadiusSharp")},
				{ID: "compact", Label: text("appearanceRadiusCompact")},
				{ID: "soft", Label: text("appearanceRadiusSoft")},
			}, segmented.Options{
				Label:        text("appearanceRadiusTitle"),
				Size:         button.Small,
				Disabled:     o.Disabled,
				ReduceMotion: o.ReduceMotion,
				OnChange: func(id string) {
					emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.Radius = radiusFromID(id) })
				},
			})
		})

		// 5. Floating Panel Material (auto-locked to Solid in OLED or OS ReduceTransparency).
		reduceTrans := c.Preferences().ReduceTransparency
		materialLocked := opaqueFloating || reduceTrans
		matVal := "solid"
		if !materialLocked && opts.PanelMaterial == theme.PanelTranslucent {
			matVal = "translucent"
		}
		matNotice := ""
		if opaqueFloating {
			matNotice = text("appearanceMaterialLockedOLED")
		} else if reduceTrans {
			matNotice = text("appearanceMaterialLockedOS")
		}
		sc.Row(c.Key("material"), settings.RowOptions{
			Title:       text("appearanceMaterialTitle"),
			Description: text("appearanceMaterialDesc"),
			Notice:      matNotice,
			Modified:    opts.PanelMaterial != theme.PanelSolid,
			Disabled:    o.Disabled || materialLocked,
			OnReset: func() {
				emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.PanelMaterial = theme.PanelSolid })
			},
		}, func() {
			segmented.Segmented(c.Key("material-seg"), &matVal, []segmented.SegmentOption{
				{ID: "solid", Label: text("appearanceMaterialSolid")},
				{ID: "translucent", Label: text("appearanceMaterialTranslucent")},
			}, segmented.Options{
				Label:        text("appearanceMaterialTitle"),
				Size:         button.Small,
				Disabled:     o.Disabled || materialLocked,
				ReduceMotion: o.ReduceMotion,
				OnChange: func(id string) {
					mat := theme.PanelSolid
					if id == "translucent" {
						mat = theme.PanelTranslucent
					}
					emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.PanelMaterial = mat })
				},
			})
		})

		// 6. DisclosureRow: Contrast & Code Syntax (collapsed by default).
		contrastModified := opts.HighContrast || opts.HighContrastDiff || value.CodeStyle != codeblock.CodeStyleAuto
		contrastParts := make([]string, 0, 3)
		if opts.HighContrast {
			contrastParts = append(contrastParts, text("appearanceContrastHCShort"))
		}
		if opts.HighContrastDiff {
			contrastParts = append(contrastParts, text("appearanceContrastDiffShort"))
		}
		if len(contrastParts) == 0 {
			contrastParts = append(contrastParts, text("appearanceContrastStandard"))
		}
		contrastParts = append(contrastParts, codeStyleLabel(c, value.CodeStyle))

		sc.DisclosureRow(c.Key("contrast-syntax"), &st.ContrastOpen, settings.DisclosureRowOptions{
			Title:       text("appearanceContrastDisclosureTitle"),
			Description: text("appearanceContrastDisclosureDesc"),
			Summary:     strings.Join(contrastParts, " · "),
			Modified:    contrastModified,
			OnReset: func() {
				if o.OnCodeStyleChange != nil {
					o.OnCodeStyleChange(codeblock.CodeStyleAuto)
				}
				emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) {
					t.HighContrast = false
					t.HighContrastDiff = false
				})
			},
		}, func() {
			settings.Nested(c.Key("contrast-nested"), func(sub *settings.Scope) {
				hc := opts.HighContrast
				sub.Row(c.Key("hc-ui"), settings.RowOptions{
					Title:       text("appearanceHCUITitle"),
					Description: text("appearanceHCUIDesc"),
					Modified:    opts.HighContrast,
					OnReset: func() {
						emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.HighContrast = false })
					},
				}, func() {
					toggle.Switch(c.Key("hc-ui-sw"), &hc, toggle.SwitchOptions{
						Label:        text("appearanceHCUITitle"),
						Disabled:     o.Disabled,
						ReduceMotion: o.ReduceMotion,
					}).OnChange(func() {
						emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.HighContrast = hc })
					})
				})

				hcd := opts.HighContrastDiff
				sub.Row(c.Key("hc-diff"), settings.RowOptions{
					Title:       text("appearanceHCDiffTitle"),
					Description: text("appearanceHCDiffDesc"),
					Modified:    opts.HighContrastDiff,
					OnReset: func() {
						emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.HighContrastDiff = false })
					},
				}, func() {
					toggle.Switch(c.Key("hc-diff-sw"), &hcd, toggle.SwitchOptions{
						Label:        text("appearanceHCDiffTitle"),
						Disabled:     o.Disabled,
						ReduceMotion: o.ReduceMotion,
					}).OnChange(func() {
						emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.HighContrastDiff = hcd })
					})
				})

				codeStyleVal := codeStyleOptionID(value.CodeStyle)
				sub.Row(c.Key("code-style"), settings.RowOptions{
					Title:       text("appearanceCodeStyleTitle"),
					Description: text("appearanceCodeStyleDesc"),
					Modified:    value.CodeStyle != codeblock.CodeStyleAuto,
					OnReset: func() {
						if o.OnCodeStyleChange != nil {
							o.OnCodeStyleChange(codeblock.CodeStyleAuto)
						}
					},
				}, func() {
					ui.Box(c).Width(204).MaxWidthPercent(100).Children(func() {
						picker.Select(c.Key("code-style-picker"), &codeStyleVal, codeStyleOptions(c), picker.SelectOptions{
							Label:      text("appearanceCodeStyleTitle"),
							PopupWidth: 220,
							Disabled:   o.Disabled,
							OnChange: func() {
								if o.OnCodeStyleChange != nil {
									o.OnCodeStyleChange(codeStyleFromOptionID(codeStyleVal))
								}
							},
						})
					})
				})
			})
		})
	})
}

func renderAccentPicker(c *ui.Context, st *SettingsState, value SettingsValue, o SettingsOptions, tok theme.Tokens) {
	text := func(key string) string { return i18n.Text(c, key, nil) }
	opts := value.Theme
	rawAccents := o.Accents
	if len(rawAccents) == 0 {
		rawAccents = DefaultAccents(c)
	}
	accents := dedupeAccents(rawAccents)
	hairline := tok.Border.Hairline
	focusRing := tok.Focus.Ring
	canvas := tok.Surface.Canvas
	microSize := tok.Typography.Micro

	ui.Row(c.Key("accent-swatches")).MinWidth(0).MaxWidthPercent(100).Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
		// Preset (follow theme accent) toggle chip.
		followSelected := opts.Accent.A == 0
		followLabel := text("appearanceAccentDefault")
		button.ToggleButton(c.Key("accent-follow"), &followSelected, followLabel, button.Options{
			Icon: icons.Palette(),
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				Disabled:     o.Disabled,
				ReduceMotion: o.ReduceMotion,
			},
		}).Height(24).Padding(0, 8).FontSize(microSize).Tooltip(followLabel).OnChange(func() {
			if opts.Accent.A != 0 {
				emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.Accent = ui.Color{} })
			}
		})

		// Curated circular accent swatch toggle buttons.
		isCurated := false
		for _, choice := range accents {
			choice := choice
			isSelected := opts.Accent == choice.Color && choice.Color.A != 0
			if isSelected {
				isCurated = true
			}
			selected := isSelected
			swatchColor := choice.Color
			accLabel := text("appearanceAccentTitle") + " · " + choice.Label
			button.ToggleButton(c.Key("accent-swatch-"+choice.ID), &selected, "", button.Options{
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Small,
					Pill:         true,
					IconOnly:     true,
					Disabled:     o.Disabled,
					ReduceMotion: o.ReduceMotion,
				},
			}).Size(24, 24).Padding(0).Label(accLabel).Tooltip(choice.Label).DrawOver(func(p *ui.Painter, r ui.Rect) {
				cx := r.X + r.W/2
				cy := r.Y + r.H/2
				if isSelected {
					strokeCircle(p, cx, cy, 10.5, focusRing, 1.5)
					strokeCircle(p, cx, cy, 8.5, canvas, 1.5)
				}
				fillCircle(p, cx, cy, 7, swatchColor)
				strokeCircle(p, cx, cy, 7, hairline, theme.BorderWidthBase)
			}).OnChange(func() {
				if opts.Accent != choice.Color {
					emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.Accent = choice.Color })
				}
			})
		}

		// Custom native ColorPicker well.
		if opts.Accent.A != 0 && !isCurated {
			st.CustomAccent = opts.Accent
		}
		bg := canvas
		colorpicker.ColorPicker(c.Key("accent-custom"), &st.accentPicker, &st.CustomAccent, colorpicker.Options{
			Label:        text("appearanceAccentCustom"),
			Background:   &bg,
			ShowContrast: true,
			Disabled:     o.Disabled,
			ReduceMotion: o.ReduceMotion,
			OnChange: func(col ui.Color) {
				if col.A != 0 {
					emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.Accent = col })
				}
			},
		})
	})
}
