package gallery

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func toolIconSwatchNameKey(tone toolcall.IconTone) string {
	switch tone {
	case toolcall.IconInspect:
		return "callIconSwatchSlate"
	case toolcall.IconMutate:
		return "callIconSwatchClay"
	case toolcall.IconExecute:
		return "callIconSwatchSage"
	case toolcall.IconThink:
		return "callIconSwatchPlum"
	case toolcall.IconTeal:
		return "callIconSwatchTeal"
	case toolcall.IconSand:
		return "callIconSwatchSand"
	case toolcall.IconIndigo:
		return "callIconSwatchIndigo"
	case toolcall.IconMoss:
		return "callIconSwatchMoss"
	default:
		return "callIconSwatchNone"
	}
}

func (s *toolCallIconSettings) render() {
	c := ui.Current()
	s.ensureInit()

	tokens := theme.TokensOf()
	status := func() string {
		locale := c.Locale()
		eff := s.effectiveTint().Amount(tokens.Get().DefaultTint.Amount(theme.DefaultTintAmount))
		pct := int(math.Round(float64(eff * 100)))
		statusText := galleryText(locale, "callIconPreviewStateOff")
		if eff > 0 {
			statusText = galleryText(locale, "callIconPreviewStateOn", map[string]any{
				"tinted":    s.tintedCount(),
				"total":     len(toolSemanticCategories),
				"intensity": pct,
			})
		}
		return statusText
	}
	settings.Page(settings.PageOptions{MaxWidth: 780, Gap: 20}, func() {
		settings.PageHeader(settings.PageHeaderOptions{
			Title:       liveGallery("callIconSettingsTitle"),
			Description: liveGallery("callStyleCardHint"),
			Actions: func() {
				button.Button(liveGallery("callIconSettingsReset"), button.Options{
					Icon: icons.RotateCcw,
					Style: button.Style{
						Variant: button.Quiet,
						Size:    button.Small,
					},
				}).Disabled(s.isDefault).OnClick(func() { s.reset() })
			},
		})

		settings.PinnedStage(nil, settings.PinnedStageOptions{
			Title:  liveGallery("callIconPreviewLabel"),
			Status: status,
			Gap:    22,
		}, func() {
			s.renderLivePreviewBody()
		}, func() {
			// Section 1: Card & execution-group framing.
			settings.Section(settings.SectionOptions{
				Title:         liveGallery("callStyleFramingSection"),
				ModifiedCount: s.framingModifiedCount,
				OnReset:       func() { s.resetFraming() },
			}, func(sc *settings.Scope) {
				sc.StackedRow(settings.StackedRowOptions{
					Title:    liveGallery("callStyleCardSection"),
					Modified: func() bool { return s.cardStyle.Get() != defaultToolCardStyle },
					OnReset: func() {
						s.cardStyle.Set(defaultToolCardStyle)
						s.savePersisted()
					},
				}, func() {
					radiocard.RadioCards(s.cardStyle, func() []radiocard.Option {
						locale := c.Locale()
						text := func(key string) string { return galleryText(locale, key) }
						return []radiocard.Option{
							{ID: "outlined", Label: text("callStyleOutlined"), Description: text("callStyleOutlinedDesc")},
							{ID: "quiet", Label: text("callStyleQuiet"), Description: text("callStyleQuietDesc")},
							{ID: "soft", Label: text("callStyleSoft"), Description: text("callStyleSoftDesc")},
						}
					}, radiocard.Options{
						Label:        liveGallery("callStyleCardSection"),
						MinCardWidth: 184,
						Preview: func(id string) {
							ui.DynamicOn(tokens.Get, func(_ *theme.Tokens) { renderToolCardStylePreview(id) })
						},
						OnChange: func(string) { s.savePersisted() },
					})
				})

				sc.StackedRow(settings.StackedRowOptions{
					Title:       liveGallery("callStyleGroupSection"),
					Description: liveGallery("callStyleGroupHint"),
					Modified:    func() bool { return s.groupStyle.Get() != defaultToolGroupStyle },
					OnReset: func() {
						s.groupStyle.Set(defaultToolGroupStyle)
						s.savePersisted()
					},
				}, func() {
					radiocard.RadioCards(s.groupStyle, func() []radiocard.Option {
						locale := c.Locale()
						text := func(key string) string { return galleryText(locale, key) }
						return []radiocard.Option{
							{ID: "contained", Label: text("callStyleContained"), Description: text("callStyleContainedDesc")},
							{ID: "separated", Label: text("callStyleSeparated"), Description: text("callStyleSeparatedDesc")},
						}
					}, radiocard.Options{
						Label:        liveGallery("callStyleGroupSection"),
						MinCardWidth: 240,
						Preview: func(id string) {
							mount.KeyedInt(func() int { return int(s.readCardStyle()) }, func(raw int) {
								cs := toolcall.Style(raw)
								ui.DynamicOn(tokens.Get, func(_ *theme.Tokens) { renderToolGroupStylePreview(id, cs) })
							})
						},
						OnChange: func(string) { s.savePersisted() },
					})
				})
			})

			// Section 2: Global icon tinting master toggle + ElasticSlider (20%..100%).
			settings.Section(settings.SectionOptions{
				Title:         liveGallery("callIconSectionTinting"),
				ModifiedCount: s.tintingModifiedCount,
				OnReset:       func() { s.resetTinting() },
			}, func(sc *settings.Scope) {
				sc.Row(settings.RowOptions{
					Title:       liveGallery("callIconSettingsMaster"),
					Description: liveGallery("callIconSettingsHint"),
					Modified:    inverted(s.globalEnabled),
					OnReset: func() {
						s.globalEnabled.Set(true)
						s.savePersisted()
					},
				}, func() {
					toggle.Switch(s.globalEnabled, toggle.SwitchOptions{
						Label: liveGallery("callIconSettingsMaster"),
					}).OnChange(func() { s.savePersisted() })
				})

				sc.TintRow(&s.intensityEdit, s.tint, settings.TintRowOptions{
					Title:    liveGallery("callIconIntensityLabel"),
					OnCommit: s.savePersisted,
					OnReset:  s.savePersisted,
				}).Disabled(inverted(s.globalEnabled))

				sc.Row(settings.RowOptions{
					Title:       liveGallery("callIconBusyAccentTitle"),
					Description: liveGallery("callIconBusyAccentDesc"),
					Modified:    s.busyIconAccent.Get,
					OnReset: func() {
						s.busyIconAccent.Set(false)
						s.savePersisted()
					},
				}, func() {
					toggle.Switch(s.busyIconAccent, toggle.SwitchOptions{
						Label: liveGallery("callIconBusyAccentTitle"),
					}).Disabled(inverted(s.globalEnabled)).OnChange(func() { s.savePersisted() })
				}).Disabled(inverted(s.globalEnabled))
			})

			// Sections 3 & 4: Flat 13-category swatch pickers with per-row and per-section resets.
			s.renderSection("core", liveGallery("callIconSectionCore"), toolSectionCore)
			s.renderSection("events", liveGallery("callIconSectionEvents"), toolSectionEvents)
		})
	})
}

func renderToolCardStylePreview(id string) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	black := theme.ModeOf(t) == theme.AppearanceBlack
	var rowFill, rowEdge style.Color
	switch id {
	case "soft":
		switch {
		case black:
			rowEdge = style.Palette.Border.Alpha(.50)
		case t.Dark:
			rowFill, rowEdge = style.Palette.Text.Alpha(.035), style.Palette.Border.Alpha(.38)
		default:
			rowFill, rowEdge = style.Palette.Text.Alpha(.03), style.Palette.Border.Alpha(.42)
		}
	case "outlined":
		rowEdge = style.Palette.Border.Alpha(.54)
		if black {
			rowEdge = style.Palette.Border.Alpha(.68)
		}
	}
	activeFill := style.Palette.Focus.Alpha(.10)
	activeEdge := style.Palette.Focus.Alpha(.52)
	if !t.Dark {
		activeFill = style.Palette.Focus.Alpha(.08)
	}
	if black {
		activeFill = style.Color{}
		activeEdge = style.Palette.Focus.Alpha(.72)
	}
	miniRow := func(key string, tone toolcall.IconTone, labelW, sumW float32, active bool) {
		fill, edge := rowFill, rowEdge
		if active {
			fill, edge = activeFill, activeEdge
		}
		dotColor := toolcall.IconTint(theme.TokensOf().Peek(), tone, theme.Tint{})
		if dotColor.A == 0 {
			dotColor = style.Palette.TextMuted.Alpha(.70)
		}
		ui.Row().Key(key).Style(style.Width(style.Fill), style.Height(16), style.Padding(0, 6), style.Gap(5), style.Radius(4), style.Align(style.Center), style.Background(fill), style.BorderWidth(1), style.BorderColor(edge)).Children(func() {
			ui.Box().Style(style.Width(5), style.Height(5), style.Radius(2.5), style.NoShrink(true), style.Background(dotColor))
			ui.Box().Style(style.Width(labelW), style.Height(4), style.Radius(2), style.NoShrink(true), style.Background(style.Palette.Text.Alpha(.52)))
			ui.Box().Style(style.Width(sumW), style.Height(3.5), style.Radius(1.75), style.Background(style.Palette.TextMuted.Alpha(.32)))
			ui.Box().Style(style.Grow(1))
			statusInk := style.Palette.TextMuted.Alpha(.48)
			if active {
				statusInk = style.Palette.Focus.Alpha(.85)
			}
			ui.Box().Style(style.Width(4), style.Height(4), style.Radius(2), style.NoShrink(true), style.Background(statusInk))
		})
	}
	ui.Column().Style(style.Width(style.Fill), style.Height(74), style.Padding(8), style.Gap(5), style.Radius(6), style.Overflow(style.Clip), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.45)), style.Justify(style.Center)).Children(func() {
		miniRow("r1", toolcall.IconInspect, 24, 46, false)
		miniRow("r2", toolcall.IconMutate, 20, 38, false)
		miniRow("r3", toolcall.IconExecute, 28, 32, true)
	})
}

func renderToolGroupStylePreview(id string, cardStyle toolcall.Style) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	black := theme.ModeOf(t) == theme.AppearanceBlack
	headFill := style.Palette.Surface.Alpha(.78)
	containerFill := t.Background.Mix(t.Surface, .28)
	railInk := style.Palette.Border.Alpha(.58)
	headDiv := style.Palette.Border.Alpha(.64)
	if t.Dark {
		headFill = style.Palette.Surface.Alpha(.66)
		containerFill = t.Background.Mix(t.Surface, .22)
		railInk = style.Palette.Border.Alpha(.54)
		headDiv = style.Palette.Border.Alpha(.58)
	}
	if black {
		headFill = style.Palette.Background
		containerFill = style.Palette.Background
		railInk = style.Palette.Border.Alpha(.58)
		headDiv = style.Palette.Border.Alpha(.78)
	}
	headerBar := func(contained bool) {
		bar := ui.Row().Key("head").Style(style.Width(style.Fill), style.Height(18), style.Padding(0, 7), style.Gap(5), style.Align(style.Center), style.Background(headFill))
		if contained {
			bar.Style(style.BorderWidth(0, 0, 1, 0), style.BorderColor(headDiv))
		} else {
			bar.Style(style.Radius(5), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.72)))
		}
		bar.Children(func() {
			ui.Box().Style(style.Width(5), style.Height(5), style.Radius(2.5), style.NoShrink(true), style.Background(toolcall.IconTint(theme.TokensOf().Peek(), toolcall.IconThink, theme.TintAmount(.65))))
			ui.Box().Style(style.Width(36), style.Height(4), style.Radius(2), style.Background(style.Palette.Text.Alpha(.58)))
			pill := ui.Box().Style(style.Width(18), style.Height(8), style.Radius(3))
			if black {
				pill.Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.58)))
			} else {
				pill.Style(style.Background(style.Palette.Text.Alpha(.08)))
			}
			ui.Box().Style(style.Grow(1))
			ui.Box().Style(style.Width(4), style.Height(4), style.Radius(2), style.Background(style.Palette.TextMuted.Alpha(.52)))
		})
	}
	childRow := func(key string, tone toolcall.IconTone, labelW, sumW float32) {
		row := ui.Row().Key(key).Style(style.Width(style.Fill), style.Height(15), style.Padding(0, 6), style.Gap(5), style.Radius(4), style.Align(style.Center))
		switch cardStyle {
		case toolcall.Outlined:
			edge := style.Palette.Border.Alpha(.48)
			if black {
				edge = style.Palette.Border.Alpha(.60)
			}
			row.Style(style.BorderWidth(1), style.BorderColor(edge))
		case toolcall.Soft:
			switch {
			case black:
				row.Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.50)))
			case t.Dark:
				row.Style(style.Background(style.Palette.Text.Alpha(.038))).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.36)))
			default:
				row.Style(style.Background(style.Palette.Text.Alpha(.032))).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.40)))
			}
		}
		row.Children(func() {
			ui.Box().Style(style.Width(5), style.Height(5), style.Radius(2.5), style.NoShrink(true), style.Background(toolcall.IconTint(theme.TokensOf().Peek(), tone, theme.Tint{})))
			ui.Box().Style(style.Width(labelW), style.Height(3.5), style.Radius(1.75), style.Background(style.Palette.Text.Alpha(.48)))
			ui.Box().Style(style.Width(sumW), style.Height(3), style.Radius(1.5), style.Background(style.Palette.TextMuted.Alpha(.30)))
			ui.Box().Style(style.Grow(1))
			ui.Box().Style(style.Width(3.5), style.Height(3.5), style.Radius(1.75), style.Background(style.Palette.TextMuted.Alpha(.45)))
		})
	}
	ui.Column().Style(style.Width(style.Fill), style.Height(84), style.Padding(8), style.Radius(6), style.Overflow(style.Clip), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.45)), style.Justify(style.Center)).Children(func() {
		if id == "separated" {
			ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
				headerBar(false)
				ui.Row().Style(style.Width(style.Fill), style.PaddingStart(9), style.Gap(7), style.Align(style.Stretch)).Children(func() {
					ui.Box().Style(style.Width(1), style.Background(railInk))
					ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(3)).Children(func() {
						childRow("c1", toolcall.IconInspect, 24, 52)
						childRow("c2", toolcall.IconExecute, 28, 40)
					})
				})
			})
			return
		}
		ui.Column().Style(style.Width(style.Fill), style.Radius(7), style.Overflow(style.Clip), style.Background(containerFill), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.74))).Children(func() {
			headerBar(true)
			ui.Row().Style(style.Width(style.Fill), style.PaddingStart(9), style.Gap(7), style.Align(style.Stretch)).Style(style.Padding(4, 5, 5, 9)).Children(func() {
				ui.Box().Style(style.Width(1), style.Background(railInk))
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(3)).Children(func() {
					childRow("c1", toolcall.IconInspect, 24, 52)
					childRow("c2", toolcall.IconExecute, 28, 40)
				})
			})
		})
	})
}

func (s *toolCallIconSettings) renderLivePreviewBody() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)

	type previewSample struct {
		catID   string
		nameKey string
		summary string
		elapsed string
		icon    func() *ui.SVG
	}
	ui.DynamicOn(c.Locale, func(locale string) {
		text := func(key string) string { return galleryText(locale, key) }
		samples := [...]previewSample{
			{"read", "callTraceRead", "x/toolcall/toolcall.go", "0.1s", icons.FileText},
			{"edit", "callHeadEditName", "x/toolcall/toolcall.go", "0.2s", icons.FilePenLine},
			{"command", "callCommand", "go test ./tests/x/toolcall", "1.4s", icons.Terminal},
			{"web", "callHeadWebSearchName", "mygo ui.Theme", "0.4s", icons.Globe},
			{"mcp", "callHeadMcpName", "workspace-memory.search", "0.3s", icons.Plug},
			{"think", "callHeadApproachName", text("callIconPreviewThinkSummary"), "0.8s", icons.Sparkles},
		}
		var nameWidth float32
		for _, sample := range samples {
			w := ui.ShapeRichText([]ui.Span{{Text: text(sample.nameKey)}}, style.Of(style.Font(t.Font), style.FontSize(13), style.FontWeight(600)), 0).Width
			nameWidth = max(nameWidth, float32(math.Ceil(float64(w))))
		}
		nameWidth += 2

		countText := galleryText(locale, "callGroupCount", map[string]any{"count": len(samples) - 1})
		s.mountToolGroup("system", &s.previewGroup, toolcall.GroupOptions{
			Header: toolcall.Options{
				Name:            prop.Str(text("callGroupName")),
				Icon:            icons.Layers(),
				Summary:         prop.Str(countText),
				ExpandedSummary: prop.Str(countText),
				Status:          prop.Str(text("callDone")),
				Succeeded:       prop.True,
				HideStatusText:  prop.True,
			},
			Rows: func() {
				const previewSource = `package example

import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/prop"
    "github.com/mira-lake/mila-ui/x/toolcall"
)

func example() ui.Element {
    expanded := ui.NewSignal(false)
    return toolcall.ToolCall(expanded, toolcall.Options{
        Name: prop.Str("Read"), Summary: prop.Str("main.go"),
        Detail: func() { ui.Text("package main") },
    })
}`
				const previewDiff = "@@ -178,3 +178,9 @@ type Options struct {\n \tExpandedSummary prop.Text\n+\tOnOpenSummary    func()\n+\tOpenSummaryLabel prop.Text\n+\tDiffStats        func() *DiffStats\n+\tTrailingAction   func() *Action\n \tNameWidth       float32\n"
				const previewCmdOutput = "ok  \tgithub.com/mira-lake/mila-ui/tests/x/toolcall\t0.42s\nPASS"
				monoDetail := theme.Style(func(tok *theme.Tokens) style.Attr {
					return style.Of(style.Font(tok.Typography.MonoFont), style.FontSize(12), style.LineHeight(1.45))
				})
				previewStats := &toolcall.DiffStats{Added: 18, Deleted: 4}
				for _, sample := range samples {
					o := toolcall.Options{
						NameWidth: nameWidth,
						Name:      prop.Str(text(sample.nameKey)),
						Icon:      sample.icon(),
						Summary:   prop.Str(sample.summary),
						Status:    prop.Str(text("callDone")),
						Elapsed:   prop.Str(sample.elapsed),
						Succeeded: prop.True,
					}
					var expanded *ui.Signal[bool]
					switch sample.catID {
					case "read":
						path := sample.summary
						expanded = s.previewExpandedSignal(sample.catID)
						o.OpenSummaryLabel = prop.Str(text("callOpenFile") + " · " + path)
						o.OnOpenSummary = func() {
							s.fileDrawer.openTarget(toolCallFileTarget{Path: path, Language: "go", Source: previewSource, Mode: toolCallFileViewSource})
						}
						o.Detail = func() {
							ui.Text(previewSource).Style(monoDetail)
						}
					case "edit":
						path := sample.summary
						expanded = s.previewExpandedSignal(sample.catID)
						o.OpenSummaryLabel = prop.Str(text("callOpenFile") + " · " + path)
						o.OnOpenSummary = func() {
							s.fileDrawer.openTarget(toolCallFileTarget{Path: path, Language: "go", Source: previewSource, Diff: previewDiff, Stats: previewStats, Mode: toolCallFileViewSource})
						}
						o.DiffStats = func() *toolcall.DiffStats { return previewStats }
						diffAction := makeFileDiffAction(locale, path, func() {
							s.fileDrawer.openTarget(toolCallFileTarget{Path: path, Language: "go", Source: previewSource, Diff: previewDiff, Stats: previewStats, Mode: toolCallFileViewDiff})
						})
						o.TrailingAction = func() *toolcall.Action { return diffAction }
						o.Detail = func() {
							ui.Text(previewDiff).Style(monoDetail)
						}
					case "command":
						expanded = s.previewExpandedSignal(sample.catID)
						o.Detail = func() {
							ui.Text(previewCmdOutput).Style(monoDetail)
						}
					}
					s.mountToolCall(sample.catID, expanded, o)
				}
			},
		})
	})
	s.fileDrawer.render()
}

func (s *toolCallIconSettings) renderSection(key string, title prop.Text, section toolSemanticSection) {
	c := ui.Current()
	tokens := theme.TokensOf()
	dim := func() bool {
		return s.effectiveTint().Amount(tokens.Get().DefaultTint.Amount(theme.DefaultTintAmount)) <= 0
	}
	settings.Section(settings.SectionOptions{
		Title: title, ModifiedCount: func() int { return s.sectionModifiedCount(section) }, OnReset: func() { s.resetSection(section) },
	}, func(sc *settings.Scope) {
		for i, cat := range toolSemanticCategories {
			if cat.section != section {
				continue
			}
			current := s.tones[i]
			name := liveGallery(cat.nameKey)
			ink := s.iconColor(cat.id)
			sc.Row(settings.RowOptions{
				Title: name, Description: liveGallery(cat.examplesKey), MinLabelWidth: 200,
				Modified: func() bool { return toolcall.IconTone(current.Get()) != cat.defaultTone },
				OnReset:  func() { current.Set(uint8(cat.defaultTone)); s.savePersisted() },
				Leading: func() {
					ui.Icon(cat.icon()).Style(style.Width(14), style.Height(14), style.NoShrink(true), style.TextColor(func() style.Color {
						if col := ink(); col.A != 0 {
							return col
						}
						return style.Palette.TextMuted.Alpha(.88)
					}))
				},
			}, func() {
				ui.RadioGroup(func() {
					swatch := func(tone toolcall.IconTone) {
						label := liveGallery(toolIconSwatchNameKey(tone))
						color := func() style.Color { return toolcall.IconTint(tokens.Get(), tone, s.effectiveTint()) }
						hover := ui.NewSignal(false)
						btn := ui.RadioBase(current, uint8(tone)).Key(int(tone)).Label(func() string { return name() + " · " + label() }).Tooltip(label).
							Style(style.Width(22), style.Height(22), style.Radius(11), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer),
								style.Dynamic(func() style.Attr {
									black := theme.ModeOf(c.Theme()) == theme.AppearanceBlack
									if toolcall.IconTone(current.Get()) != tone {
										if black {
											return style.Hover(style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.72)))
										}
										return style.Hover(style.Background(style.Palette.Text.Alpha(.06)))
									}
									ring, bg := style.Palette.TextMuted.Alpha(.65), style.Palette.Text.Alpha(.07)
									if black {
										ring, bg = style.Palette.Focus, style.Palette.Background
									}
									if tinted := color(); tinted.A != 0 && !dim() {
										ring = tinted.Alpha(.88)
										if black {
											ring = tinted.Alpha(.92)
										} else {
											bg = tinted.Alpha(.15)
										}
									}
									return style.Of(style.BorderWidth(1.5), style.BorderColor(ring), style.Background(bg))
								})).Disabled(inverted(s.globalEnabled))
						btn.OnHover(hover.Set).OnChange(s.savePersisted)
						btn.Children(func() {
							if tone == toolcall.IconNeutral {
								ui.Icon(icons.Ban()).Style(style.Width(11), style.Height(11), style.TextColor(func() style.Color {
									if dim() {
										return style.Palette.TextMuted.Alpha(.38)
									}
									return style.Palette.TextMuted.Alpha(.72)
								})).AccessHidden(true)
							} else {
								ui.Box().Style(style.Width(11), style.Height(11), style.Radius(5.5), style.Background(func() style.Color {
									if dim() {
										return toolcall.IconTint(tokens.Get(), tone, theme.TintAmount(.40)).Alpha(.38)
									}
									fill := color()
									if toolcall.IconTone(current.Get()) != tone && !hover.Get() {
										return fill.Alpha(.84)
									}
									return fill
								})).AccessHidden(true)
							}
						})
					}
					swatch(toolcall.IconNeutral)
					for _, tone := range toolcall.IconTones() {
						swatch(tone)
					}
					ui.Text(func() string {
						locale := c.Locale()
						if dim() {
							return galleryText(locale, "callIconSwatchOff")
						}
						return galleryText(locale, toolIconSwatchNameKey(toolcall.IconTone(current.Get())))
					}).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.MinWidth(38), style.PaddingStart(3), style.SingleLine(true))
				}).Key(key+cat.id).Label(name).Style(style.Direction(style.Horizontal), style.NoShrink(true), style.Wrap(true), style.Gap(5), style.Align(style.Center))
			})
		}
	})
}
