package gallery

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

type appearanceFontChoice struct {
	id       string
	family   string
	labelKey string
	literal  string
}

var appearanceUIFontChoices = []appearanceFontChoice{
	{id: "system", family: "", labelKey: "appearanceFontSystem"},
	{id: "inter", family: "Inter", literal: "Inter"},
	{id: "geist", family: "Geist", literal: "Geist"},
	{id: "ibm-plex", family: "IBM Plex Sans", literal: "IBM Plex Sans"},
	{id: "sf-pro", family: "SF Pro Text", literal: "SF Pro Text"},
	{id: "segoe-ui", family: "Segoe UI", literal: "Segoe UI"},
}

var appearanceMonoFontChoices = []appearanceFontChoice{
	{id: "system", family: "", labelKey: "appearanceMonoSystem"},
	{id: "geist-mono", family: "Geist Mono", literal: "Geist Mono"},
	{id: "jetbrains-mono", family: "JetBrains Mono", literal: "JetBrains Mono"},
	{id: "cascadia-mono", family: "Cascadia Mono", literal: "Cascadia Mono"},
	{id: "menlo", family: "Menlo", literal: "Menlo"},
}

var appearanceReadingFontChoices = []appearanceFontChoice{
	{id: "follow", family: "", labelKey: "appearanceReadingFontFollow"},
	{id: "serif", family: "Georgia, serif", labelKey: "appearanceReadingFontSerif"},
	{id: "custom", family: "", labelKey: "appearanceReadingFontCustom"},
}

func fontStackLead(stack string) string {
	lead, _, _ := strings.Cut(stack, ",")
	return strings.TrimSpace(lead)
}

func matchFontChoiceID(stack string, choices []appearanceFontChoice) string {
	if strings.TrimSpace(stack) == "" {
		return choices[0].id
	}
	lead := strings.ToLower(fontStackLead(stack))
	for _, ch := range choices[1:] {
		if ch.family != "" && strings.ToLower(fontStackLead(ch.family)) == lead {
			return ch.id
		}
	}
	return choices[0].id
}

func fontFamilyForID(id string, choices []appearanceFontChoice) string {
	for _, ch := range choices {
		if ch.id == id {
			return ch.family
		}
	}
	return ""
}

func uiFontFamilyForChoice(id, hostFamily string) string {
	fam := fontFamilyForID(id, appearanceUIFontChoices)
	if fam == "" {
		return ""
	}
	hostFamily = strings.TrimSpace(hostFamily)
	if hostFamily == "" {
		return fam
	}
	if id == "geist" && strings.Contains(strings.ToLower(fontStackLead(hostFamily)), "geist") {
		return fam + ", " + hostFamily
	}
	if _, tail, ok := strings.Cut(hostFamily, ","); ok {
		if tail = strings.TrimSpace(tail); tail != "" {
			return fam + ", " + tail
		}
	}
	return fam
}

func buildFontPickerOptions(locale string, choices []appearanceFontChoice) []picker.SelectOption {
	out := make([]picker.SelectOption, 0, len(choices))
	for _, ch := range choices {
		label := ch.literal
		if label == "" {
			label = galleryText(locale, ch.labelKey)
		}
		out = append(out, picker.SelectOption{ID: ch.id, Label: label})
	}
	return out
}

func codeStyleLabel(locale string, style codeblock.CodeStyle) string {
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
		return galleryText(locale, "appearanceCodeStyleAuto")
	}
}

const codeStyleAutoOptionID = "auto"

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

func codeStyleOptions(locale string) []picker.SelectOption {
	out := make([]picker.SelectOption, 0, 7)
	out = append(out, picker.SelectOption{
		ID:    codeStyleAutoOptionID,
		Label: galleryText(locale, "appearanceCodeStyleAuto"),
	})
	for _, style := range codeblock.CodeStyles() {
		out = append(out, picker.SelectOption{
			ID:    string(style),
			Label: codeStyleLabel(locale, style),
		})
	}
	return out
}

func (s *State) renderAppearanceThemeSection(c *ui.Context, d *appearanceSettingsDemo) {
	locale := c.Locale()
	tok := theme.TokensOf(c)
	opts := s.currentAppearanceOptions()
	text := func(key string) string { return galleryText(locale, key) }

	settings.Section(c.Key("sec-theme"), settings.SectionOptions{
		Title:         text("appearanceSecThemeTitle"),
		Description:   text("appearanceSecThemeDesc"),
		ModifiedCount: s.appearanceThemeModifiedCount(),
		OnReset: func() {
			s.appearanceTint = theme.Tint{}
			s.codeStyle = codeblock.CodeStyleAuto
			s.updateAppearanceOptions(func(o *theme.AppearanceOptions) {
				o.Mode = theme.AppearanceDark
				o.LightPreset = theme.PresetMoon
				o.DarkPreset = theme.PresetMoon
				o.Accent = ui.Color{}
				o.Tint = theme.Tint{}
				o.Radius = theme.RadiusCompact
				o.PanelMaterial = theme.PanelSolid
				o.HighContrast = false
				o.HighContrastDiff = false
			})
		},
	}, func(sc *settings.Scope) {
		// 1. Appearance Mode
		modeVal := string(opts.Mode)
		sc.Row(c.Key("mode"), settings.RowOptions{
			Title:       text("appearanceModeTitle"),
			Description: text("appearanceModeDesc"),
			Modified:    opts.Mode != theme.AppearanceDark,
			OnReset:     func() { s.selectAppearance(theme.AppearanceDark) },
		}, func() {
			segmented.Segmented(c.Key("mode-seg"), &modeVal, []segmented.SegmentOption{
				{ID: string(theme.AppearanceLight), Label: text("appearanceModeLight")},
				{ID: string(theme.AppearanceDark), Label: text("appearanceModeDark")},
				{ID: string(theme.AppearanceBlack), Label: text("appearanceModeBlack")},
			}, segmented.Options{
				Label: text("appearanceModeTitle"),
				Size:  button.Small,
				OnChange: func(id string) {
					s.selectAppearance(theme.AppearanceMode(id))
				},
			})
		})

		// 2. Theme Preset (polarity-independent; disabled in OLED with helper explanation)
		isOLED := opts.Mode == theme.AppearanceBlack
		presetModified := (opts.Mode == theme.AppearanceLight && opts.LightPreset != theme.PresetMoon) ||
			(opts.Mode == theme.AppearanceDark && opts.DarkPreset != theme.PresetMoon)
		presetNotice := ""
		if isOLED {
			presetNotice = text("appearancePresetOLEDNote")
		}
		sc.StackedRow(c.Key("preset"), settings.StackedRowOptions{
			Title:       text("appearancePresetTitle"),
			Description: text("appearancePresetDesc"),
			Notice:      presetNotice,
			Modified:    presetModified,
			Disabled:    isOLED,
			OnReset: func() {
				if !isOLED {
					s.applyPreset(opts.Mode, theme.PresetMoon)
				}
			},
		}, func() {
			displayMode := opts.Mode
			presets := theme.PresetsFor(displayMode)
			if isOLED {
				// Keep steady calm card cadence while dimmed in OLED mode.
				displayMode = theme.AppearanceDark
				presets = theme.PresetsFor(theme.AppearanceDark)
			}
			activePreset := opts.LightPreset
			if displayMode == theme.AppearanceDark {
				activePreset = opts.DarkPreset
			}
			ui.Row(c.Key("preset-cards")).FillWidth().MinWidth(0).Wrap().Gap(8).
				Role(ui.RoleRadioGroup).Label(text("appearancePresetTitle")).Children(func() {
				for _, info := range presets {
					info := info
					selected := !isOLED && activePreset == info.ID
					s.renderAppearancePresetCard(c, d, opts, info, selected, isOLED)
				}
			})
		})

		// 3. Primary Accent (Follow Preset + curated swatches + custom ColorPicker)
		sc.Row(c.Key("accent"), settings.RowOptions{
			Title:         text("appearanceAccentTitle"),
			Description:   text("appearanceAccentDesc"),
			MinLabelWidth: 168,
			Modified:      opts.Accent.A != 0,
			OnReset:       func() { s.setAccentColor(ui.Color{}) },
		}, func() {
			s.renderAppearanceAccentPicker(c, d, opts, tok)
		})

		// 4. Interface Color Tint (Global: true bound directly to *theme.Tint)
		sc.TintRow(c.Key("global-tint"), &d.tintEdit, &s.appearanceTint, settings.TintRowOptions{
			Title:       text("appearanceTintTitle"),
			Description: text("appearanceTintDesc"),
			Global:      true,
			OnChange: func() {
				s.previewAppearanceTint(d.tintEdit.PreviewTint(s.appearanceTint))
			},
			OnCommit: func() {
				s.setAppearanceTint(s.appearanceTint)
			},
			OnReset: func() {
				s.setAppearanceTint(theme.Tint{})
			},
		})

		// 5. Corner Radius
		radiusVal := foundationRadiusID(opts.Radius)
		sc.Row(c.Key("radius"), settings.RowOptions{
			Title:       text("appearanceRadiusTitle"),
			Description: text("appearanceRadiusDesc"),
			Modified:    opts.Radius != theme.RadiusCompact,
			OnReset:     func() { s.setRadiusStyle(theme.RadiusCompact) },
		}, func() {
			segmented.Segmented(c.Key("radius-seg"), &radiusVal, []segmented.SegmentOption{
				{ID: "sharp", Label: foundationCopy(locale, "RadiusSharp")},
				{ID: "compact", Label: foundationCopy(locale, "RadiusCompact")},
				{ID: "soft", Label: foundationCopy(locale, "RadiusSoft")},
			}, segmented.Options{
				Label: text("appearanceRadiusTitle"),
				Size:  button.Small,
				OnChange: func(id string) {
					s.setRadiusStyle(foundationRadiusFromID(id))
				},
			})
		})

		// 6. Floating Panel Material (auto-locked to Solid in OLED or OS ReduceTransparency)
		reduceTrans := c.Preferences().ReduceTransparency
		materialLocked := isOLED || reduceTrans
		matVal := "solid"
		if !materialLocked && opts.PanelMaterial == theme.PanelTranslucent {
			matVal = "translucent"
		}
		matNotice := ""
		if isOLED {
			matNotice = text("appearanceMaterialLockedOLED")
		} else if reduceTrans {
			matNotice = text("appearanceMaterialLockedOS")
		}
		sc.Row(c.Key("material"), settings.RowOptions{
			Title:       text("appearanceMaterialTitle"),
			Description: text("appearanceMaterialDesc"),
			Notice:      matNotice,
			Modified:    opts.PanelMaterial != theme.PanelSolid,
			Disabled:    materialLocked,
			OnReset:     func() { s.setPanelMaterial(theme.PanelSolid) },
		}, func() {
			segmented.Segmented(c.Key("material-seg"), &matVal, []segmented.SegmentOption{
				{ID: "solid", Label: foundationCopy(locale, "MaterialSolid")},
				{ID: "translucent", Label: foundationCopy(locale, "MaterialTranslucent")},
			}, segmented.Options{
				Label:    text("appearanceMaterialTitle"),
				Size:     button.Small,
				Disabled: materialLocked,
				OnChange: func(id string) {
					if id == "translucent" {
						s.setPanelMaterial(theme.PanelTranslucent)
					} else {
						s.setPanelMaterial(theme.PanelSolid)
					}
				},
			})
		})

		// 7. DisclosureRow: Contrast & Code Syntax (collapsed by default)
		contrastModified := opts.HighContrast || opts.HighContrastDiff || s.codeStyle != codeblock.CodeStyleAuto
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
		contrastParts = append(contrastParts, codeStyleLabel(locale, s.codeStyle))

		sc.DisclosureRow(c.Key("contrast-syntax"), &d.contrastOpen, settings.DisclosureRowOptions{
			Title:       text("appearanceContrastDisclosureTitle"),
			Description: text("appearanceContrastDisclosureDesc"),
			Summary:     strings.Join(contrastParts, " · "),
			Modified:    contrastModified,
			OnReset: func() {
				s.codeStyle = codeblock.CodeStyleAuto
				s.setHighContrast(false)
				s.setHighContrastDiff(false)
			},
		}, func() {
			settings.Nested(c.Key("contrast-nested"), func(sub *settings.Scope) {
				hc := opts.HighContrast
				sub.Row(c.Key("hc-ui"), settings.RowOptions{
					Title:       text("appearanceHCUITitle"),
					Description: text("appearanceHCUIDesc"),
					Modified:    opts.HighContrast,
					OnReset:     func() { s.setHighContrast(false) },
				}, func() {
					toggle.Switch(c.Key("hc-ui-sw"), &hc, toggle.SwitchOptions{
						Label: text("appearanceHCUITitle"),
					}).OnChange(func() { s.setHighContrast(hc) })
				})

				hcd := opts.HighContrastDiff
				sub.Row(c.Key("hc-diff"), settings.RowOptions{
					Title:       text("appearanceHCDiffTitle"),
					Description: text("appearanceHCDiffDesc"),
					Modified:    opts.HighContrastDiff,
					OnReset:     func() { s.setHighContrastDiff(false) },
				}, func() {
					toggle.Switch(c.Key("hc-diff-sw"), &hcd, toggle.SwitchOptions{
						Label: text("appearanceHCDiffTitle"),
					}).OnChange(func() { s.setHighContrastDiff(hcd) })
				})

				codeStyleVal := codeStyleOptionID(s.codeStyle)
				sub.Row(c.Key("code-style"), settings.RowOptions{
					Title:       text("appearanceCodeStyleTitle"),
					Description: text("appearanceCodeStyleDesc"),
					Modified:    s.codeStyle != codeblock.CodeStyleAuto,
					OnReset:     func() { s.setCodeStyle(codeblock.CodeStyleAuto) },
				}, func() {
					ui.Box(c).Width(204).MaxWidthPercent(100).Children(func() {
						picker.Select(c.Key("code-style-picker"), &codeStyleVal, codeStyleOptions(locale), picker.SelectOptions{
							Label:      text("appearanceCodeStyleTitle"),
							PopupWidth: 220,
							OnChange: func() {
								s.setCodeStyle(codeStyleFromOptionID(codeStyleVal))
							},
						})
					})
				})
			})
		})
	})
}

func (s *State) renderAppearancePresetCard(
	c *ui.Context,
	d *appearanceSettingsDemo,
	opts theme.AppearanceOptions,
	info theme.PresetInfo,
	selected bool,
	disabled bool,
) {
	locale := c.Locale()
	outerTok := theme.TokensOf(c)
	label := foundationPresetLabel(locale, info)
	swatch := d.presetSwatch(opts, info.Mode, info.ID)

	btn := ui.ButtonBase(c.Key("preset-"+foundationPresetKey(info.ID))).
		Role(ui.RoleRadio).Checked(selected).Disabled(disabled).
		Label(label).Tooltip(label).
		Basis(148).Grow(1).MinWidth(132).MaxWidth(210).
		Padding(8, 10).Gap(6).Column().AlignItems(ui.Stretch).
		Radius(outerTok.Radius.Card)
	if !disabled {
		btn.Cursor(ui.CursorPointer)
	}
	outerTok.ConfigureFocusRing(btn, false)

	bg, edge := outerTok.Surface.Subtle, outerTok.Border.Subtle
	if selected {
		bg, edge = outerTok.Selection.Surface, outerTok.Selection.Border
	} else if !disabled && btn.Hovered() {
		bg, edge = outerTok.Surface.Hover, outerTok.Border.Base
	}
	btn.Background(bg).Border(theme.BorderWidthBase, edge).OnClick(func() {
		if !disabled {
			s.applyPreset(info.Mode, info.ID)
		}
	})

	btn.Children(func() {
		// Miniature surface & accent preview swatch cached from candidate tokens.
		ui.Row(c).FillWidth().Height(28).Padding(5, 6).Gap(5).AlignItems(ui.Center).
			Radius(outerTok.Radius.Small).Background(swatch.canvas).
			Border(theme.BorderWidthBase, swatch.borderSubtle).AccessHidden(true).Children(func() {
			ui.Box(c).Size(3, 16).Radius(theme.RadiusPill).Background(swatch.brandPrimary).Shrink(0)
			ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
				ui.Box(c).WidthPercent(72).Height(4).Radius(theme.RadiusPill).Background(swatch.textPrimary)
				ui.Box(c).WidthPercent(48).Height(3).Radius(theme.RadiusPill).Background(swatch.textMuted)
			})
			ui.Box(c).Size(14, 10).Radius(swatch.smallRadius).Background(swatch.actionPrimary).Shrink(0)
		})

		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(4).AccessHidden(true).Children(func() {
			ink := outerTok.Text.Primary
			if disabled {
				ink = outerTok.Disabled.Text
			}
			ui.Text(c, label).FontSize(outerTok.Typography.Caption).FontWeight(500).
				TextColor(ink).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
			if selected {
				ui.Icon(c, icons.Check()).Size(12, 12).Shrink(0).TextColor(outerTok.Selection.Mark)
			}
		})
	})
}

func (s *State) renderAppearanceAccentPicker(c *ui.Context, d *appearanceSettingsDemo, opts theme.AppearanceOptions, tok theme.Tokens) {
	locale := c.Locale()
	text := func(key string) string { return galleryText(locale, key) }

	ui.Row(c.Key("accent-swatches")).MinWidth(0).MaxWidthPercent(100).Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
		// Follow preset chip
		followSelected := opts.Accent.A == 0
		followLabel := foundationCopy(locale, "AccentDefault")
		followBtn := ui.ButtonBase(c.Key("accent-follow")).
			Role(ui.RoleRadio).Checked(followSelected).Label(followLabel).Tooltip(followLabel).
			Height(24).Padding(0, 8).Gap(5).Radius(tok.Radius.Control).AlignItems(ui.Center).Cursor(ui.CursorPointer)
		tok.ConfigureFocusRing(followBtn, false)
		if followSelected {
			followBtn.Background(tok.Selection.Surface).Border(theme.BorderWidthBase, tok.Selection.Border)
		} else {
			followBtn.Background(tok.Surface.Subtle).Border(theme.BorderWidthBase, tok.Border.Subtle)
		}
		followBtn.OnClick(func() { s.setAccentColor(ui.Color{}) }).Children(func() {
			ui.Box(c).Size(9, 9).Radius(theme.RadiusPill).Background(tok.Action.Primary).AccessHidden(true)
			ui.Text(c, followLabel).FontSize(tok.Typography.Micro).FontWeight(500).TextColor(tok.Text.Primary).SingleLine().AccessHidden(true)
		})

		// Curated swatches
		isCurated := false
		for _, choice := range foundationAccentChoices[1:] {
			choice := choice
			selected := opts.Accent == choice.color
			if selected {
				isCurated = true
			}
			name := foundationCopy(locale, choice.labelKey)
			dot := ui.ButtonBase(c.Key("accent-"+choice.id)).
				Role(ui.RoleRadio).Checked(selected).
				Label(text("appearanceAccentTitle")+" · "+name).Tooltip(name).
				Size(24, 24).Radius(theme.RadiusPill).Center().Cursor(ui.CursorPointer)
			tok.ConfigureFocusRing(dot, false)
			if selected {
				dot.Border(1.5, tok.Focus.Ring).Background(tok.Selection.Surface)
			} else if dot.Hovered() {
				dot.Border(theme.BorderWidthBase, tok.Border.Base)
			}
			dot.OnClick(func() { s.setAccentColor(choice.color) }).Children(func() {
				ui.Box(c).Size(14, 14).Radius(theme.RadiusPill).Background(choice.color).
					Border(theme.BorderWidthBase, tok.Border.Hairline).AccessHidden(true)
			})
		}

		// Custom native ColorPicker well
		if opts.Accent.A != 0 && !isCurated {
			d.customAccentColor = opts.Accent
		}
		canvas := tok.Surface.Canvas
		colorpicker.ColorPicker(c.Key("accent-custom"), &d.accentPicker, &d.customAccentColor, colorpicker.Options{
			Label:        text("appearanceAccentCustom"),
			Background:   &canvas,
			ShowContrast: true,
			OnChange: func(col ui.Color) {
				if col.A != 0 {
					s.setAccentColor(col)
				}
			},
		})
	})
}

func (s *State) renderAppearanceLayoutSection(c *ui.Context, d *appearanceSettingsDemo) {
	locale := c.Locale()
	opts := s.currentAppearanceOptions()
	text := func(key string) string { return galleryText(locale, key) }

	settings.Section(c.Key("sec-layout"), settings.SectionOptions{
		Title:         text("appearanceSecLayoutTitle"),
		Description:   text("appearanceSecLayoutDesc"),
		ModifiedCount: s.appearanceLayoutModifiedCount(),
		OnReset: func() {
			d.readingDragging = false
			d.readingFontCustom = false
			d.customReadingFont = ""
			d.lastSharedReadingFont = ""
			d.readingFontSynced = true
			s.setZoom(1)
			s.setReadingWidth("regular")
			s.setTypographyOptions(func(ty *theme.TypographyOptions) {
				*ty = theme.TypographyOptions{}
			})
		},
	}, func(sc *settings.Scope) {
		// 1. Window Zoom
		zoomID := zoomLevelID(s.effectiveZoom())
		levels := theme.ZoomLevels()
		zoomOpts := make([]segmented.SegmentOption, 0, len(levels))
		for _, z := range levels {
			pct := int(math.Round(float64(z * 100)))
			zoomOpts = append(zoomOpts, segmented.SegmentOption{
				ID:    strconv.Itoa(pct),
				Label: fmt.Sprintf("%d%%", pct),
			})
		}
		sc.Row(c.Key("zoom"), settings.RowOptions{
			Title:       text("appearanceZoomTitle"),
			Description: text("appearanceZoomDesc"),
			Modified:    math.Abs(float64(s.effectiveZoom()-1.0)) > 0.001,
			OnReset:     func() { s.setZoom(1) },
		}, func() {
			segmented.Segmented(c.Key("zoom-seg"), &zoomID, zoomOpts, segmented.Options{
				Label: text("appearanceZoomTitle"),
				Size:  button.Small,
				OnChange: func(id string) {
					s.setZoom(zoomFromID(id))
				},
			})
		})

		// 2. Conversation Reading Width
		rwID := s.effectiveReadingWidth()
		sc.Row(c.Key("reading-width"), settings.RowOptions{
			Title:       text("appearanceReadingWidthTitle"),
			Description: text("appearanceReadingWidthDesc"),
			Modified:    rwID != "regular",
			OnReset:     func() { s.setReadingWidth("regular") },
		}, func() {
			segmented.Segmented(c.Key("rw-seg"), &rwID, []segmented.SegmentOption{
				{ID: "regular", Label: text("appearanceReadingWidthRegular")},
				{ID: "wide", Label: text("appearanceReadingWidthWide")},
				{ID: "full", Label: text("appearanceReadingWidthFull")},
			}, segmented.Options{
				Label: text("appearanceReadingWidthTitle"),
				Size:  button.Small,
				OnChange: func(id string) {
					s.setReadingWidth(id)
				},
			})
		})

		// 3. Reading Font Size (ElasticSlider 12–24 DIP + explicit Follow UI reset chip)
		tok := theme.TokensOf(c)
		microSize := tok.Typography.Micro
		mutedInk := tok.Text.Muted
		baseDIP := effectiveBaseSizeDIP(opts)
		followDIP := baseDIP + 2
		if !d.readingDragging {
			if !d.readingInit || d.lastReadingBase != tok.Typography.Body || d.lastReadingOpt != opts.Typography.ReadingSize {
				d.readingInit = true
				d.lastReadingBase = tok.Typography.Body
				d.lastReadingOpt = opts.Typography.ReadingSize
				d.readingSizeVal = float64(tok.Typography.ReadingSize)
			}
		}
		liveReading := d.readingSizeEdit.Preview(d.readingSizeVal)
		liveReadingDIP := int(math.Round(liveReading))
		readingExplicit := opts.Typography.ReadingSize != 0
		readingValueText := fmt.Sprintf("%d DIP", liveReadingDIP)
		if !readingExplicit && !d.readingDragging {
			readingValueText = galleryText(locale, "appearanceReadingSizeFollowLabel", map[string]any{"size": followDIP})
		}
		followChipLabel := galleryText(locale, "appearanceReadingSizeFollowChip", map[string]any{"size": followDIP})

		sc.StackedRow(c.Key("reading-size"), settings.StackedRowOptions{
			Title:       text("appearanceReadingSizeTitle"),
			Description: text("appearanceReadingSizeDesc"),
			Value:       readingValueText,
			Modified:    readingExplicit,
			OnReset: func() {
				d.readingDragging = false
				s.setTypographyOptions(func(ty *theme.TypographyOptions) { ty.ReadingSize = 0 })
			},
			HeaderTrailing: func() {
				variant := button.Quiet
				if !readingExplicit {
					variant = button.Neutral
				}
				button.Button(c.Key("follow-ui-chip"), followChipLabel, button.Options{
					Style: button.Style{
						Variant:      variant,
						Size:         button.Small,
						Disabled:     !readingExplicit,
						ReduceMotion: true,
					},
				}).Height(22).Padding(0, 8).FontSize(microSize).OnClick(func() {
					d.readingDragging = false
					s.setTypographyOptions(func(ty *theme.TypographyOptions) { ty.ReadingSize = 0 })
				})
			},
		}, func() {
			d.readingSizeEdit.ElasticSlider(c.Key("reading-size-slider"), &d.readingSizeVal, float64(theme.ReadingSizeMin), float64(theme.ReadingSizeMax), slider.ElasticSliderOptions{
				Label: text("appearanceReadingSizeTitle"),
				Step:  1,
				Slim:  true,
				OnChange: func() {
					d.readingDragging = true
					preview := float32(math.Round(d.readingSizeEdit.Preview(d.readingSizeVal)))
					if preview != s.currentAppearanceOptions().Typography.ReadingSize {
						s.setTypographyOptions(func(ty *theme.TypographyOptions) { ty.ReadingSize = preview })
					}
				},
				OnCommit: func() {
					d.readingDragging = false
					committed := float32(math.Round(d.readingSizeVal))
					if committed != s.currentAppearanceOptions().Typography.ReadingSize {
						s.setTypographyOptions(func(ty *theme.TypographyOptions) { ty.ReadingSize = committed })
					}
				},
			})
			ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "12 DIP").FontSize(microSize).FontFeatures("tnum").TextColor(mutedInk)
				ui.Text(c, fmt.Sprintf("%d DIP", followDIP)).FontSize(microSize).FontFeatures("tnum").TextColor(mutedInk)
				ui.Text(c, "24 DIP").FontSize(microSize).FontFeatures("tnum").TextColor(mutedInk)
			})
		})

		// 4. Interface Font
		uiFontID := matchFontChoiceID(opts.Typography.UIFont, appearanceUIFontChoices)
		sc.Row(c.Key("ui-font"), settings.RowOptions{
			Title:       text("appearanceUIFontTitle"),
			Description: text("appearanceUIFontDesc"),
			Modified:    opts.Typography.UIFont != "",
			OnReset: func() {
				s.setTypographyOptions(func(ty *theme.TypographyOptions) { ty.UIFont = "" })
			},
		}, func() {
			ui.Box(c).Width(204).MaxWidthPercent(100).Children(func() {
				picker.Select(c.Key("ui-font-picker"), &uiFontID, buildFontPickerOptions(locale, appearanceUIFontChoices), picker.SelectOptions{
					Label:      text("appearanceUIFontTitle"),
					PopupWidth: 220,
					OnChange: func() {
						fam := uiFontFamilyForChoice(uiFontID, s.fontFamily)
						s.setTypographyOptions(func(ty *theme.TypographyOptions) { ty.UIFont = fam })
					},
				})
			})
		})

		// 5. Code Monospace Font
		monoFontID := matchFontChoiceID(opts.Typography.MonoFont, appearanceMonoFontChoices)
		sc.Row(c.Key("mono-font"), settings.RowOptions{
			Title:       text("appearanceMonoFontTitle"),
			Description: text("appearanceMonoFontDesc"),
			Modified:    opts.Typography.MonoFont != "",
			OnReset: func() {
				s.setTypographyOptions(func(ty *theme.TypographyOptions) { ty.MonoFont = "" })
			},
		}, func() {
			ui.Box(c).Width(204).MaxWidthPercent(100).Children(func() {
				picker.Select(c.Key("mono-font-picker"), &monoFontID, buildFontPickerOptions(locale, appearanceMonoFontChoices), picker.SelectOptions{
					Label:      text("appearanceMonoFontTitle"),
					PopupWidth: 220,
					OnChange: func() {
						fam := fontFamilyForID(monoFontID, appearanceMonoFontChoices)
						s.setTypographyOptions(func(ty *theme.TypographyOptions) { ty.MonoFont = fam })
					},
				})
			})
		})

		// 6. DisclosureRow: Advanced Typography (collapsed by default)
		readingFontID := d.syncReadingFontState(opts.Typography.ReadingFont)

		advSummaryFont := text("appearanceReadingFontFollow")
		if readingFontID == "serif" {
			advSummaryFont = text("appearanceReadingFontSerif")
		} else if readingFontID == "custom" {
			advSummaryFont = text("appearanceReadingFontCustom")
		}
		advModified := baseDIP != 14 || opts.Typography.ReadingFont != ""

		sc.DisclosureRow(c.Key("advanced-typo"), &d.advancedTypoOpen, settings.DisclosureRowOptions{
			Title:       text("appearanceAdvancedTypoTitle"),
			Description: text("appearanceAdvancedTypoDesc"),
			Summary:     fmt.Sprintf("%d DIP · %s", baseDIP, advSummaryFont),
			Modified:    advModified,
			OnReset: func() {
				d.readingFontCustom = false
				d.customReadingFont = ""
				d.lastSharedReadingFont = ""
				d.readingFontSynced = true
				s.setTypographyOptions(func(ty *theme.TypographyOptions) {
					ty.BaseSize = 0
					ty.ReadingFont = ""
				})
			},
		}, func() {
			settings.Nested(c.Key("typo-nested"), func(sub *settings.Scope) {
				baseID := strconv.Itoa(baseDIP)
				sub.Row(c.Key("base-size"), settings.RowOptions{
					Title:       text("appearanceBaseSizeTitle"),
					Description: text("appearanceBaseSizeDesc"),
					Modified:    baseDIP != 14,
					OnReset: func() {
						s.setTypographyOptions(func(ty *theme.TypographyOptions) { ty.BaseSize = 0 })
					},
				}, func() {
					segmented.Segmented(c.Key("base-size-seg"), &baseID, []segmented.SegmentOption{
						{ID: "12", Label: "12"},
						{ID: "13", Label: "13"},
						{ID: "14", Label: "14"},
						{ID: "15", Label: "15"},
						{ID: "16", Label: "16"},
					}, segmented.Options{
						Label: text("appearanceBaseSizeTitle"),
						Size:  button.Small,
						OnChange: func(id string) {
							if v, err := strconv.Atoi(id); err == nil {
								s.setTypographyOptions(func(ty *theme.TypographyOptions) { ty.BaseSize = float32(v) })
							}
						},
					})
				})

				sub.Row(c.Key("reading-font"), settings.RowOptions{
					Title:       text("appearanceReadingFontTitle"),
					Description: text("appearanceReadingFontDesc"),
					Modified:    opts.Typography.ReadingFont != "",
					OnReset: func() {
						d.readingFontCustom = false
						d.customReadingFont = ""
						d.lastSharedReadingFont = ""
						d.readingFontSynced = true
						s.setTypographyOptions(func(ty *theme.TypographyOptions) { ty.ReadingFont = "" })
					},
				}, func() {
					ui.Column(c).Width(204).MaxWidthPercent(100).Gap(6).Children(func() {
						picker.Select(c.Key("reading-font-picker"), &readingFontID, buildFontPickerOptions(locale, appearanceReadingFontChoices), picker.SelectOptions{
							Label:      text("appearanceReadingFontTitle"),
							PopupWidth: 220,
							OnChange: func() {
								switch readingFontID {
								case "serif":
									d.readingFontCustom = false
									d.lastSharedReadingFont = "Georgia, serif"
									d.readingFontSynced = true
									s.setTypographyOptions(func(ty *theme.TypographyOptions) { ty.ReadingFont = "Georgia, serif" })
								case "custom":
									d.readingFontCustom = true
									if strings.TrimSpace(d.customReadingFont) != "" {
										d.lastSharedReadingFont = d.customReadingFont
										d.readingFontSynced = true
										s.setTypographyOptions(func(ty *theme.TypographyOptions) { ty.ReadingFont = d.customReadingFont })
									}
								default:
									d.readingFontCustom = false
									d.customReadingFont = ""
									d.lastSharedReadingFont = ""
									d.readingFontSynced = true
									s.setTypographyOptions(func(ty *theme.TypographyOptions) { ty.ReadingFont = "" })
								}
							},
						})
						if d.readingFontCustom {
							input.StyleInput(c, ui.TextInput(c.Key("custom-reading-font"), &d.customReadingFont)).
								Label(text("appearanceReadingFontCustom")).
								Placeholder("Newsreader, Georgia, serif").
								FillWidth().OnChange(func() {
								d.lastSharedReadingFont = d.customReadingFont
								d.readingFontSynced = true
								s.setTypographyOptions(func(ty *theme.TypographyOptions) { ty.ReadingFont = d.customReadingFont })
							})
						}
					})
				})
			})
		})
	})
}

func (s *State) renderAppearanceMotionSection(c *ui.Context, d *appearanceSettingsDemo) {
	locale := c.Locale()
	text := func(key string) string { return galleryText(locale, key) }

	settings.Section(c.Key("sec-motion"), settings.SectionOptions{
		Title:         text("appearanceSecMotionTitle"),
		Description:   text("appearanceSecMotionDesc"),
		ModifiedCount: s.appearanceMotionModifiedCount(),
		OnReset: func() {
			s.motionPolicy = motion.Policy{}
			s.setTooltipDelay(0)
		},
	}, func(sc *settings.Scope) {
		// 1. Animation Frame-Rate Cap (Uncapped Auto FIRST)
		fpsID := motionFPSID(s.motionPolicy.MaxFPS)
		sc.Row(c.Key("fps-cap"), settings.RowOptions{
			Title:       text("appearanceFPSTitle"),
			Description: text("appearanceFPSDesc"),
			Modified:    s.motionPolicy.MaxFPS != motion.FPSAuto,
			OnReset:     func() { s.motionPolicy.MaxFPS = motion.FPSAuto },
		}, func() {
			segmented.Segmented(c.Key("fps-seg"), &fpsID, []segmented.SegmentOption{
				{ID: "auto", Label: text("appearanceFPSAuto")},
				{ID: "120", Label: "120 FPS"},
				{ID: "60", Label: "60 FPS"},
				{ID: "30", Label: "30 FPS"},
			}, segmented.Options{
				Label: text("appearanceFPSTitle"),
				Size:  button.Small,
				OnChange: func(id string) {
					s.motionPolicy.MaxFPS = motionFPSFromID(id)
				},
			})
		})

		// 2. Reduce Motion (ORs with OS preference; does not change color tint)
		reduceNotice := ""
		if c.Preferences().ReduceMotion {
			reduceNotice = text("appearanceReduceMotionOSActive")
		}
		sc.Row(c.Key("reduce-motion"), settings.RowOptions{
			Title:       text("appearanceReduceMotionTitle"),
			Description: text("appearanceReduceMotionDesc"),
			Notice:      reduceNotice,
			Modified:    s.motionPolicy.ReduceMotion,
			OnReset:     func() { s.motionPolicy.ReduceMotion = false },
		}, func() {
			toggle.Switch(c.Key("reduce-motion-sw"), &s.motionPolicy.ReduceMotion, toggle.SwitchOptions{
				Label: text("appearanceReduceMotionTitle"),
			})
		})

		// 3. DisclosureRow: Background Saving & Hover Rhythm (collapsed by default)
		bgThrottle := !s.motionPolicy.NoBackgroundThrottle
		delayID := tooltipDelayID(s.tooltipDelay)
		delayMS := 600
		switch delayID {
		case "brisk":
			delayMS = 300
		case "calm":
			delayMS = 1000
		}
		throttleSummary := text("appearanceBgThrottleOnShort")
		if !bgThrottle {
			throttleSummary = text("appearanceBgThrottleOffShort")
		}
		motionAdvMod := s.motionPolicy.NoBackgroundThrottle || !isStandardTooltipDelay(s.tooltipDelay)

		sc.DisclosureRow(c.Key("bg-hover"), &d.hoverMotionOpen, settings.DisclosureRowOptions{
			Title:       text("appearanceBgHoverTitle"),
			Description: text("appearanceBgHoverDesc"),
			Summary:     fmt.Sprintf("%s · %d ms", throttleSummary, delayMS),
			Modified:    motionAdvMod,
			OnReset: func() {
				s.motionPolicy.NoBackgroundThrottle = false
				s.setTooltipDelay(0)
			},
		}, func() {
			settings.Nested(c.Key("bg-hover-nested"), func(sub *settings.Scope) {
				sub.Row(c.Key("bg-throttle"), settings.RowOptions{
					Title:       text("appearanceBgThrottleTitle"),
					Description: text("appearanceBgThrottleDesc"),
					Modified:    s.motionPolicy.NoBackgroundThrottle,
					OnReset:     func() { s.motionPolicy.NoBackgroundThrottle = false },
				}, func() {
					toggle.Switch(c.Key("bg-throttle-sw"), &bgThrottle, toggle.SwitchOptions{
						Label: text("appearanceBgThrottleTitle"),
					}).OnChange(func() {
						s.motionPolicy.NoBackgroundThrottle = !bgThrottle
					})
				})

				sub.Row(c.Key("tooltip-delay"), settings.RowOptions{
					Title:       text("appearanceTooltipDelayTitle"),
					Description: text("appearanceTooltipDelayDesc"),
					Modified:    !isStandardTooltipDelay(s.tooltipDelay),
					OnReset:     func() { s.setTooltipDelay(0) },
				}, func() {
					segmented.Segmented(c.Key("tooltip-delay-seg"), &delayID, []segmented.SegmentOption{
						{ID: "brisk", Label: text("appearanceTooltipBrisk")},
						{ID: "standard", Label: text("appearanceTooltipStandard")},
						{ID: "calm", Label: text("appearanceTooltipCalm")},
					}, segmented.Options{
						Label: text("appearanceTooltipDelayTitle"),
						Size:  button.Small,
						OnChange: func(id string) {
							s.setTooltipDelay(tooltipDelayFromID(id))
						},
					})
				})
			})
		})
	})
}
