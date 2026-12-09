package appearance

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func defaultUIFontChoices(c *ui.Context) []FontChoice {
	return []FontChoice{
		{ID: "system", Label: i18n.Text(c, "appearanceFontSystem", nil)},
		{ID: "inter", Label: "Inter", Family: "Inter"},
		{ID: "geist", Label: "Geist", Family: "Geist"},
		{ID: "ibm-plex", Label: "IBM Plex Sans", Family: "IBM Plex Sans"},
		{ID: "sf-pro", Label: "SF Pro Text", Family: "SF Pro Text"},
		{ID: "segoe-ui", Label: "Segoe UI", Family: "Segoe UI"},
	}
}

func defaultMonoFontChoices(c *ui.Context) []FontChoice {
	return []FontChoice{
		{ID: "system", Label: i18n.Text(c, "appearanceMonoSystem", nil)},
		{ID: "geist-mono", Label: "Geist Mono", Family: "Geist Mono"},
		{ID: "jetbrains-mono", Label: "JetBrains Mono", Family: "JetBrains Mono"},
		{ID: "cascadia-mono", Label: "Cascadia Mono", Family: "Cascadia Mono"},
		{ID: "menlo", Label: "Menlo", Family: "Menlo"},
	}
}

func readingFontChoices(c *ui.Context) []FontChoice {
	return []FontChoice{
		{ID: "follow", Label: i18n.Text(c, "appearanceReadingFontFollow", nil)},
		{ID: "serif", Label: i18n.Text(c, "appearanceReadingFontSerif", nil), Family: "Georgia, serif"},
		{ID: "custom", Label: i18n.Text(c, "appearanceReadingFontCustom", nil)},
	}
}

func fontStackLead(stack string) string {
	lead, _, _ := strings.Cut(stack, ",")
	return strings.TrimSpace(lead)
}

func matchFontChoiceID(stack string, choices []FontChoice) string {
	if len(choices) == 0 {
		return ""
	}
	if strings.TrimSpace(stack) == "" {
		return choices[0].ID
	}
	lead := strings.ToLower(fontStackLead(stack))
	for _, ch := range choices[1:] {
		if ch.Family != "" && strings.ToLower(fontStackLead(ch.Family)) == lead {
			return ch.ID
		}
	}
	return choices[0].ID
}

func fontFamilyForID(id string, choices []FontChoice) string {
	for _, ch := range choices {
		if ch.ID == id {
			return ch.Family
		}
	}
	return ""
}

func uiFontFamilyForChoice(id string, choices []FontChoice, hostFamily string) string {
	fam := fontFamilyForID(id, choices)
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

func fontPickerOptions(choices []FontChoice) []picker.SelectOption {
	out := make([]picker.SelectOption, 0, len(choices))
	for _, ch := range choices {
		out = append(out, picker.SelectOption{ID: ch.ID, Label: ch.Label})
	}
	return out
}

func normalizeThemeExceptReadingSize(o theme.AppearanceOptions) theme.AppearanceOptions {
	o.Mode = normalizeMode(o.Mode)
	o.Typography.ReadingSize = 0
	return o
}

func sameThemeExceptReadingSize(a, b theme.AppearanceOptions) bool {
	return normalizeThemeExceptReadingSize(a) == normalizeThemeExceptReadingSize(b)
}

func abortReadingSizeDrag(st *SettingsState) {
	st.readingDragging = false
	st.readingSawPreview = false
	st.readingDragGen++
	st.readingSizeEdit = settings.SliderEdit{}
	st.readingInit = false
}

func renderLayoutSection(c *ui.Context, st *SettingsState, value SettingsValue, o SettingsOptions) {
	opts := value.Theme
	text := func(key string) string { return i18n.Text(c, key, nil) }
	uiFonts := o.UIFonts
	if len(uiFonts) == 0 {
		uiFonts = defaultUIFontChoices(c)
	}
	monoFonts := o.MonoFonts
	if len(monoFonts) == 0 {
		monoFonts = defaultMonoFontChoices(c)
	}
	readFonts := readingFontChoices(c)

	settings.Section(c.Key("sec-layout"), settings.SectionOptions{
		Title:         text("appearanceSecLayoutTitle"),
		Description:   text("appearanceSecLayoutDesc"),
		ModifiedCount: LayoutModifiedCount(value),
		Disabled:      o.Disabled,
		OnReset: func() {
			st.ResetDrafts()
			if o.OnZoomChange != nil {
				o.OnZoomChange(1)
			}
			if o.OnReadingWidthChange != nil {
				o.OnReadingWidthChange(ReadingWidthRegular)
			}
			emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) {
				t.Typography = theme.TypographyOptions{}
			})
		},
	}, func(sc *settings.Scope) {
		// 1. Window Zoom.
		curZoom := effectiveZoom(value.Zoom)
		zoomID := zoomLevelID(curZoom)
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
			Modified:    math.Abs(float64(curZoom-1.0)) > 0.001,
			OnReset: func() {
				if o.OnZoomChange != nil {
					o.OnZoomChange(1)
				}
			},
		}, func() {
			segmented.Segmented(c.Key("zoom-seg"), &zoomID, zoomOpts, segmented.Options{
				Label:        text("appearanceZoomTitle"),
				Size:         button.Small,
				Disabled:     o.Disabled,
				ReduceMotion: o.ReduceMotion,
				OnChange: func(id string) {
					if o.OnZoomChange != nil {
						o.OnZoomChange(zoomFromID(id))
					}
				},
			})
		})

		// 2. Conversation Reading Width.
		rwID := string(effectiveReadingWidth(value.ReadingWidth))
		sc.Row(c.Key("reading-width"), settings.RowOptions{
			Title:       text("appearanceReadingWidthTitle"),
			Description: text("appearanceReadingWidthDesc"),
			Modified:    rwID != string(ReadingWidthRegular),
			OnReset: func() {
				if o.OnReadingWidthChange != nil {
					o.OnReadingWidthChange(ReadingWidthRegular)
				}
			},
		}, func() {
			segmented.Segmented(c.Key("rw-seg"), &rwID, []segmented.SegmentOption{
				{ID: string(ReadingWidthRegular), Label: text("appearanceReadingWidthRegular")},
				{ID: string(ReadingWidthWide), Label: text("appearanceReadingWidthWide")},
				{ID: string(ReadingWidthFull), Label: text("appearanceReadingWidthFull")},
			}, segmented.Options{
				Label:        text("appearanceReadingWidthTitle"),
				Size:         button.Small,
				Disabled:     o.Disabled,
				ReduceMotion: o.ReduceMotion,
				OnChange: func(id string) {
					if o.OnReadingWidthChange != nil {
						o.OnReadingWidthChange(effectiveReadingWidth(ReadingWidth(id)))
					}
				},
			})
		})

		// 3. Reading Font Size (ElasticSlider 12–24 DIP + explicit Follow UI reset chip).
		baseDIP := effectiveBaseSizeDIP(opts)
		renderReadingSizeRow(c, sc, st, value, opts, o, baseDIP, text)

		// 4. Interface Font.
		uiFontID := matchFontChoiceID(opts.Typography.UIFont, uiFonts)
		sc.Row(c.Key("ui-font"), settings.RowOptions{
			Title:       text("appearanceUIFontTitle"),
			Description: text("appearanceUIFontDesc"),
			Modified:    opts.Typography.UIFont != "",
			OnReset: func() {
				emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.Typography.UIFont = "" })
			},
		}, func() {
			ui.Box(c).Width(204).MaxWidthPercent(100).Children(func() {
				picker.Select(c.Key("ui-font-picker"), &uiFontID, fontPickerOptions(uiFonts), picker.SelectOptions{
					Label:      text("appearanceUIFontTitle"),
					PopupWidth: 220,
					Disabled:   o.Disabled,
					OnChange: func() {
						fam := uiFontFamilyForChoice(uiFontID, uiFonts, o.HostUIFont)
						emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.Typography.UIFont = fam })
					},
				})
			})
		})

		// 5. Code Monospace Font.
		monoFontID := matchFontChoiceID(opts.Typography.MonoFont, monoFonts)
		sc.Row(c.Key("mono-font"), settings.RowOptions{
			Title:       text("appearanceMonoFontTitle"),
			Description: text("appearanceMonoFontDesc"),
			Modified:    opts.Typography.MonoFont != "",
			OnReset: func() {
				emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.Typography.MonoFont = "" })
			},
		}, func() {
			ui.Box(c).Width(204).MaxWidthPercent(100).Children(func() {
				picker.Select(c.Key("mono-font-picker"), &monoFontID, fontPickerOptions(monoFonts), picker.SelectOptions{
					Label:      text("appearanceMonoFontTitle"),
					PopupWidth: 220,
					Disabled:   o.Disabled,
					OnChange: func() {
						fam := fontFamilyForID(monoFontID, monoFonts)
						emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.Typography.MonoFont = fam })
					},
				})
			})
		})

		// 6. DisclosureRow: Advanced Typography (collapsed by default).
		readingFontID := st.syncReadingFontState(opts.Typography.ReadingFont)
		advSummaryFont := text("appearanceReadingFontFollow")
		if readingFontID == "serif" {
			advSummaryFont = text("appearanceReadingFontSerif")
		} else if readingFontID == "custom" {
			advSummaryFont = text("appearanceReadingFontCustom")
		}
		advModified := baseDIP != 14 || opts.Typography.ReadingFont != ""

		sc.DisclosureRow(c.Key("advanced-typo"), &st.AdvancedTypographyOpen, settings.DisclosureRowOptions{
			Title:       text("appearanceAdvancedTypoTitle"),
			Description: text("appearanceAdvancedTypoDesc"),
			Summary:     fmt.Sprintf("%d DIP · %s", baseDIP, advSummaryFont),
			Modified:    advModified,
			OnReset: func() {
				st.readingFontCustom = false
				st.customReadingFont = ""
				st.lastSharedReadingFont = ""
				st.readingFontSynced = true
				emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) {
					t.Typography.BaseSize = 0
					t.Typography.ReadingFont = ""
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
						emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.Typography.BaseSize = 0 })
					},
				}, func() {
					segmented.Segmented(c.Key("base-size-seg"), &baseID, []segmented.SegmentOption{
						{ID: "12", Label: "12"},
						{ID: "13", Label: "13"},
						{ID: "14", Label: "14"},
						{ID: "15", Label: "15"},
						{ID: "16", Label: "16"},
					}, segmented.Options{
						Label:        text("appearanceBaseSizeTitle"),
						Size:         button.Small,
						Disabled:     o.Disabled,
						ReduceMotion: o.ReduceMotion,
						OnChange: func(id string) {
							if v, err := strconv.Atoi(id); err == nil {
								emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.Typography.BaseSize = float32(v) })
							}
						},
					})
				})

				sub.Row(c.Key("reading-font"), settings.RowOptions{
					Title:       text("appearanceReadingFontTitle"),
					Description: text("appearanceReadingFontDesc"),
					Modified:    opts.Typography.ReadingFont != "",
					OnReset: func() {
						st.readingFontCustom = false
						st.customReadingFont = ""
						st.lastSharedReadingFont = ""
						st.readingFontSynced = true
						emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.Typography.ReadingFont = "" })
					},
				}, func() {
					ui.Column(c).Width(204).MaxWidthPercent(100).Gap(6).Children(func() {
						picker.Select(c.Key("reading-font-picker"), &readingFontID, fontPickerOptions(readFonts), picker.SelectOptions{
							Label:      text("appearanceReadingFontTitle"),
							PopupWidth: 220,
							Disabled:   o.Disabled,
							OnChange: func() {
								switch readingFontID {
								case "serif":
									st.readingFontCustom = false
									st.lastSharedReadingFont = "Georgia, serif"
									st.readingFontSynced = true
									emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.Typography.ReadingFont = "Georgia, serif" })
								case "custom":
									st.readingFontCustom = true
									if strings.TrimSpace(st.customReadingFont) != "" {
										st.lastSharedReadingFont = st.customReadingFont
										st.readingFontSynced = true
										emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.Typography.ReadingFont = st.customReadingFont })
									}
								default:
									st.readingFontCustom = false
									st.customReadingFont = ""
									st.lastSharedReadingFont = ""
									st.readingFontSynced = true
									emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.Typography.ReadingFont = "" })
								}
							},
						})
						if st.readingFontCustom {
							input.Input(c.Key("custom-reading-font"), &st.customReadingFont, input.Options{
								Label:       text("appearanceReadingFontCustom"),
								Placeholder: "Newsreader, Georgia, serif",
								Size:        button.Small,
								Disabled:    o.Disabled,
							}).OnChange(func() {
								st.lastSharedReadingFont = st.customReadingFont
								st.readingFontSynced = true
								emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.Typography.ReadingFont = st.customReadingFont })
							})
						}
					})
				})
			})
		})
	})
}

func renderReadingSizeRow(
	c *ui.Context,
	sc *settings.Scope,
	st *SettingsState,
	value SettingsValue,
	opts theme.AppearanceOptions,
	o SettingsOptions,
	baseDIP int,
	text func(string) string,
) {
	tok := theme.TokensOf(c)
	microSize := tok.Typography.Micro
	mutedInk := tok.Text.Muted
	followDIP := baseDIP + 2
	if st.readingDragging {
		if !sameThemeExceptReadingSize(opts, st.readingDragBase) {
			abortReadingSizeDrag(st)
		} else if opts.Typography.ReadingSize == st.readingLastPreview {
			st.readingSawPreview = true
		} else if st.readingSawPreview || opts.Typography.ReadingSize != st.readingStartOpt {
			abortReadingSizeDrag(st)
		}
	}
	if !st.readingDragging {
		if !st.readingInit || st.lastReadingBase != tok.Typography.Body || st.lastReadingOpt != opts.Typography.ReadingSize {
			st.readingInit = true
			st.lastReadingBase = tok.Typography.Body
			st.lastReadingOpt = opts.Typography.ReadingSize
			st.readingSizeVal = float64(tok.Typography.ReadingSize)
		}
	}
	gen := st.readingDragGen
	liveReading := st.readingSizeEdit.Preview(st.readingSizeVal)
	liveReadingDIP := int(math.Round(liveReading))
	readingExplicit := opts.Typography.ReadingSize != 0
	readingValueText := fmt.Sprintf("%d DIP", liveReadingDIP)
	if !readingExplicit && !st.readingDragging {
		readingValueText = i18n.Text(c, "appearanceReadingSizeFollowLabel", map[string]any{"size": followDIP})
	}
	followChipLabel := i18n.Text(c, "appearanceReadingSizeFollowChip", map[string]any{"size": followDIP})

	sc.StackedRow(c.Key("reading-size"), settings.StackedRowOptions{
		Title:       text("appearanceReadingSizeTitle"),
		Description: text("appearanceReadingSizeDesc"),
		Value:       readingValueText,
		Modified:    readingExplicit,
		OnReset: func() {
			abortReadingSizeDrag(st)
			emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.Typography.ReadingSize = 0 })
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
					Disabled:     o.Disabled || !readingExplicit,
					ReduceMotion: true,
				},
			}).Height(22).Padding(0, 8).FontSize(microSize).OnClick(func() {
				abortReadingSizeDrag(st)
				emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.Typography.ReadingSize = 0 })
			})
		},
	}, func() {
		st.readingSizeEdit.ElasticSlider(c.Key("reading-size-slider"), &st.readingSizeVal, float64(theme.ReadingSizeMin), float64(theme.ReadingSizeMax), slider.ElasticSliderOptions{
			Label:        text("appearanceReadingSizeTitle"),
			Step:         1,
			Slim:         true,
			Disabled:     o.Disabled,
			ReduceMotion: o.ReduceMotion,
			OnChange: func() {
				if st.readingDragGen != gen {
					return
				}
				preview := float32(math.Round(st.readingSizeEdit.Preview(st.readingSizeVal)))
				if !st.readingDragging {
					st.readingDragging = true
					st.readingStartOpt = opts.Typography.ReadingSize
					st.readingDragBase = normalizeThemeExceptReadingSize(opts)
					st.readingLastPreview = preview
					st.readingSawPreview = false
					if preview != opts.Typography.ReadingSize {
						emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.Typography.ReadingSize = preview })
					}
					return
				}
				if preview != st.readingLastPreview {
					st.readingLastPreview = preview
					st.readingSawPreview = false
					emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.Typography.ReadingSize = preview })
				}
			},
			OnCommit: func() {
				if st.readingDragGen != gen {
					return
				}
				prevEmitted := opts.Typography.ReadingSize
				if st.readingDragging {
					prevEmitted = st.readingLastPreview
				}
				st.readingDragging = false
				st.readingSawPreview = false
				committed := float32(math.Round(st.readingSizeVal))
				if committed != prevEmitted {
					emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.Typography.ReadingSize = committed })
				}
			},
			OnCancel: func() {
				if st.readingDragGen != gen {
					return
				}
				restore := st.readingStartOpt
				shouldRestore := st.readingDragging && (restore != st.readingLastPreview || restore != opts.Typography.ReadingSize)
				st.readingDragging = false
				st.readingSawPreview = false
				st.readingDragGen++
				st.readingInit = false
				if shouldRestore {
					emitThemeUpdate(value, o, func(t *theme.AppearanceOptions) { t.Typography.ReadingSize = restore })
				}
			},
		})
		ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "12 DIP").FontSize(microSize).FontFeatures("tnum").TextColor(mutedInk)
			ui.Text(c, fmt.Sprintf("%d DIP", followDIP)).FontSize(microSize).FontFeatures("tnum").TextColor(mutedInk)
			ui.Text(c, "24 DIP").FontSize(microSize).FontFeatures("tnum").TextColor(mutedInk)
		})
	})
}
