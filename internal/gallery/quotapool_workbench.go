package gallery

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/quotapool"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func renderQuotaPoolWorkbench(d *quotaPoolWorkbenchDemo, width, height float32, compactPreview bool) {
	c := ui.Current()
	locale := c.Locale()

	d.seed()

	watchReadingDeadline(d.Refresh.Until, d.Refresh.finish)
	pools := ui.NewMemoFunc(func() []quotapool.Pool {
		return d.pools(quotaPoolDatasetKey{
			locale:         locale,
			splitAGY:       d.SplitAGYSecondary.Get(),
			customTint:     d.colorKey.Get() == "custom",
			expandTwelve:   d.ExpandTwelve.Get(),
			agyPrimary:     d.AGYPrimary.Get(),
			codexPrimary:   d.CodexPrimary.Get(),
			codexSecondary: d.CodexSecondary.Get(),
			showAGY:        d.ShowAGY.Get(),
			showCodex:      d.ShowCodex.Get(),
			showOpenCode:   d.ShowOpenCode.Get(),
			showKimi:       d.ShowKimi.Get(),
			showClaude:     d.ShowClaude.Get(),
			showQwen:       d.ShowQwen.Get(),
		})
	}, nil)

	if compactPreview {
		ui.Row().Style(style.Width(style.Fill), style.Height(196), style.Radius(10), style.Overflow(style.Clip), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(0.65))).
			Children(func() {
				railBg := theme.Color(func(tok *theme.Tokens) style.Color { return tok.Surface.Inset })
				ui.Column().Style(style.Width(48), style.Height(style.Fill), style.NoShrink(true), style.Padding(8, 0), style.Align(style.Center), style.Background(railBg), style.BorderColor(style.Palette.Border.Alpha(0.55)), style.BorderWidth(0, 1, 0, 0)).
					Children(func() {
						ui.Icon(icons.Home()).Style(style.Width(15), style.Height(15), style.TextColor(style.Palette.TextMuted)).AccessHidden(true)
						ui.Box().Style(style.Grow(1), style.Width(style.Fill), style.MinHeight(0)).Children(func() {
							quotapool.Rail(&d.Rail, pools, quotapool.RailOptions{
								Width:           48,
								PoolSize:        32,
								VariantFunc:     d.variant,
								HidePercentFunc: func() bool { return !d.ShowPercent.Get() },
								AlignBottom:     true,
							})
						})
						ui.Icon(icons.Settings()).Style(style.Width(15), style.Height(15), style.TextColor(style.Palette.TextMuted)).AccessHidden(true)
					})
				ui.Column().Style(style.Grow(1), style.Height(style.Fill), style.Padding(14), style.Gap(6)).Children(func() {
					ui.Text(quotaPoolCopy(locale, "WorkbenchSettingsTitle")).Style(theme.Style(func(tok *theme.Tokens) style.Attr { return style.FontSize(tok.Typography.Body) }), style.FontWeight(600))
					ui.Text(quotaPoolCopy(locale, "WorkbenchSettingsDesc")).Style(theme.Style(func(tok *theme.Tokens) style.Attr { return style.FontSize(tok.Typography.Caption) }), style.TextColor(style.Palette.TextMuted))
				})
			})
		return
	}

	railBg := theme.Color(func(tok *theme.Tokens) style.Color { return tok.Surface.Inset })
	quietIcon := button.Style{Variant: button.Quiet, Size: button.Small}

	displayModified := func() int {
		n := 0
		if d.variant() != quotapool.VariantSubmergedLogo {
			n++
		}
		if d.displayMode() != quotapool.DisplayUsed {
			n++
		}
		if d.ShowPercent.Get() {
			n++
		}
		if d.OpenOnHover.Get() {
			n++
		}
		if d.colorKey.Get() == "custom" {
			n++
		}

		return n
	}
	bucketsModified := func() int {
		n := 0
		if d.SplitAGYSecondary.Get() {
			n++
		}
		if d.ExpandTwelve.Get() {
			n++
		}
		if !d.ShowAGY.Get() || !d.ShowCodex.Get() || !d.ShowOpenCode.Get() || !d.ShowKimi.Get() || !d.ShowClaude.Get() || d.ShowQwen.Get() {
			n++
		}

		return n
	}
	root := ui.Row().Style(style.MinWidth(0), style.MinHeight(0), style.Background(style.Palette.Background))
	if width > 0 && height > 0 {
		root.Style(style.Width(width), style.Height(height))
	} else {
		root.Style(style.Width(style.Fill), style.Height(style.Fill))
	}
	root.Children(func() {
		// Authentic 52-DIP A1 navigation rail: top nav icons + flexible quota pool rail + bottom settings/avatar.
		ui.Column().Style(style.Width(52), style.Height(style.Fill), style.NoShrink(true), style.Padding(10, 0), style.Gap(6), style.Align(style.Center), style.Background(railBg), style.BorderColor(style.Palette.Border.Alpha(0.55)), style.BorderWidth(0, 1, 0, 0)).
			Children(func() {
				button.IconButton(quotaPoolCopy(locale, "NavHome"), icons.Home(), quietIcon)
				button.IconButton(quotaPoolCopy(locale, "NavThreads"), icons.MessageSquare(), quietIcon)
				button.IconButton(quotaPoolCopy(locale, "NavTasks"), icons.ListChecks(), quietIcon)

				ui.Box().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(80)).Children(func() {
					o := d.options(locale)
					o.Width, o.PoolSize = 52, 36
					quotapool.Rail(&d.Rail, pools, o)
				})

				ui.Box().Style(style.Width(24), style.Height(1), style.Background(style.Palette.Border.Alpha(0.5))).AccessHidden(true)
				button.IconButton(quotaPoolCopy(locale, "NavSettings"), icons.Settings(), quietIcon)
				ui.Box().Style(style.Width(28), style.Height(28), style.Radius(14), style.Align(style.Center), style.Justify(style.Center), style.Background(style.Palette.Accent.Alpha(0.18)), style.BorderWidth(1), style.BorderColor(style.Palette.Accent.Alpha(0.35))).
					Label(quotaPoolCopy(locale, "NavAccount")).
					Children(func() {
						ui.Text("U").Style(style.FontSize(10), style.FontWeight(700), style.TextColor(style.Palette.Text), style.SingleLine(true))
					})
			})

		// Center main pane: full live settings page driving the A1 rail on the left.
		ui.ScrollView().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Height(style.Fill)).TrackScroll(d.SettingsScroll).Children(func() {
			ui.Box().Style(style.Width(style.Fill), style.Padding(20, 24)).Children(func() {
				settings.Page(settings.PageOptions{}, func() {
					settings.PageHeader(settings.PageHeaderOptions{
						Title:       quotaPoolCopy(locale, "WorkbenchSettingsTitle"),
						ContextFunc: func() string { return fmt.Sprintf("A1 Rail · %d", len(pools.Get())) },
						Description: quotaPoolCopy(locale, "WorkbenchSettingsDesc"),
					})

					renderQuotaPoolRailHint(&d.quotaPoolRailDemo)

					// Section 1: Display & interaction.
					settings.Section(settings.SectionOptions{
						Title:             quotaPoolCopy(locale, "SecDisplay"),
						ModifiedCountFunc: displayModified,
						OnReset: func() {
							d.variantKey.Set("submerged")
							d.modeKey.Set("used")
							d.ShowPercent.Set(false)
							d.OpenOnHover.Set(false)
							d.colorKey.Set("semantic")
						},
					}, func(sc *settings.Scope) {
						sc.Row(settings.RowOptions{
							Title:        quotaPoolCopy(locale, "FieldStyle"),
							Description:  quotaPoolCopy(locale, "FieldStyleDesc"),
							ModifiedFunc: func() bool { return d.variant() != quotapool.VariantSubmergedLogo },
							OnReset:      func() { d.variantKey.Set("submerged") },
						}, func() {
							segmented.Segmented(d.variantKey, []segmented.SegmentOption{
								{ID: "submerged", Label: quotaPoolCopy(locale, "VariantSubmergedShort")},
								{ID: "badge", Label: quotaPoolCopy(locale, "VariantBadgeShort")},
							}, segmented.Options{
								Label: quotaPoolCopy(locale, "FieldStyle"),
								Size:  button.Small,
							})
						})

						sc.Row(settings.RowOptions{
							Title:        quotaPoolCopy(locale, "FieldDisplayMode"),
							Description:  quotaPoolCopy(locale, "FieldDisplayModeDesc"),
							ModifiedFunc: func() bool { return d.displayMode() != quotapool.DisplayUsed },
							OnReset:      func() { d.modeKey.Set("used") },
						}, func() {
							segmented.Segmented(d.modeKey, []segmented.SegmentOption{
								{ID: "used", Label: quotaPoolCopy(locale, "DisplayModeUsed")},
								{ID: "remaining", Label: quotaPoolCopy(locale, "DisplayModeRemaining")},
							}, segmented.Options{
								Label: quotaPoolCopy(locale, "FieldDisplayMode"),
								Size:  button.Small,
							})
						})

						sc.Row(settings.RowOptions{
							Title:        quotaPoolCopy(locale, "FieldCornerPercent"),
							Description:  quotaPoolCopy(locale, "FieldCornerPercentDesc"),
							ModifiedFunc: func() bool { return d.ShowPercent.Get() },
							OnReset:      func() { d.ShowPercent.Set(false) },
						}, func() {
							toggle.Switch(d.ShowPercent, toggle.SwitchOptions{
								Label:        quotaPoolCopy(locale, "FieldCornerPercent"),
								DisabledFunc: func() bool { return d.variant() != quotapool.VariantCornerBadge },
							})
						})

						sc.Row(settings.RowOptions{
							Title:        quotaPoolCopy(locale, "FieldHoverOpen"),
							Description:  quotaPoolCopy(locale, "FieldHoverOpenDesc"),
							ModifiedFunc: func() bool { return d.OpenOnHover.Get() },
							OnReset:      func() { d.OpenOnHover.Set(false) },
						}, func() {
							toggle.Switch(d.OpenOnHover, toggle.SwitchOptions{Label: quotaPoolCopy(locale, "FieldHoverOpen")})
						})

						sc.Row(settings.RowOptions{
							Title:        quotaPoolCopy(locale, "FieldColorMode"),
							Description:  quotaPoolCopy(locale, "FieldColorModeDesc"),
							ModifiedFunc: func() bool { return d.colorKey.Get() == "custom" },
							OnReset:      func() { d.colorKey.Set("semantic") },
						}, func() {
							segmented.Segmented(d.colorKey, []segmented.SegmentOption{
								{ID: "semantic", Label: quotaPoolCopy(locale, "ColorSemantic")},
								{ID: "custom", Label: quotaPoolCopy(locale, "ColorCustom")},
							}, segmented.Options{
								Label: quotaPoolCopy(locale, "FieldColorMode"),
								Size:  button.Small,
							})
						})
					})

					// Section 2: Subscriptions & bucket splitting.
					settings.Section(settings.SectionOptions{
						Title:             quotaPoolCopy(locale, "SecPools"),
						ModifiedCountFunc: bucketsModified,
						OnReset: func() {
							d.SplitAGYSecondary.Set(false)
							d.ShowAGY.Set(true)
							d.ShowCodex.Set(true)
							d.ShowOpenCode.Set(true)
							d.ShowKimi.Set(true)
							d.ShowClaude.Set(true)
							d.ShowQwen.Set(false)
							d.ExpandTwelve.Set(false)
						},
					}, func(sc *settings.Scope) {
						sc.Row(settings.RowOptions{
							Title:        quotaPoolCopy(locale, "FieldSplitAGY"),
							Description:  quotaPoolCopy(locale, "FieldSplitAGYDesc"),
							ModifiedFunc: func() bool { return d.SplitAGYSecondary.Get() },
							OnReset:      func() { d.SplitAGYSecondary.Set(false) },
						}, func() {
							toggle.Switch(d.SplitAGYSecondary, toggle.SwitchOptions{Label: quotaPoolCopy(locale, "FieldSplitAGY")})
						})

						sc.Row(settings.RowOptions{
							Title:        quotaPoolCopy(locale, "FieldDenseList"),
							Description:  quotaPoolCopy(locale, "FieldDenseListDesc"),
							ModifiedFunc: func() bool { return d.ExpandTwelve.Get() },
							OnReset:      func() { d.ExpandTwelve.Set(false) },
						}, func() {
							toggle.Switch(d.ExpandTwelve, toggle.SwitchOptions{Label: quotaPoolCopy(locale, "FieldDenseList")})
						})

						sc.Block(settings.BlockOptions{}, func() {
							ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
								ui.Text(quotaPoolCopy(locale, "FieldVisibleProviders")).Style(theme.Style(func(tok *theme.Tokens) style.Attr { return style.FontSize(tok.Typography.Caption) }), style.FontWeight(500), style.TextColor(style.Palette.TextMuted))
								ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(14), style.Align(style.Center)).Children(func() {
									providerSwitch := func(key, title string, ptr *ui.Signal[bool]) {
										ui.Row().Key("prov-"+key).Style(style.Gap(6), style.Align(style.Center)).Children(func() {
											toggle.Switch(ptr, toggle.SwitchOptions{Label: title})
											ui.Text(title).Style(theme.Style(func(tok *theme.Tokens) style.Attr { return style.FontSize(tok.Typography.Caption) }))
										})
									}
									providerSwitch("agy", "Antigravity", d.ShowAGY)
									providerSwitch("codex", "Codex", d.ShowCodex)
									providerSwitch("opencode", "OpenCode", d.ShowOpenCode)
									providerSwitch("kimi", "Kimi", d.ShowKimi)
									providerSwitch("claude", "Claude", d.ShowClaude)
									providerSwitch("qwen", "Qwen", d.ShowQwen)
								})
							})
						})
					})

					// Section 3: Reserve level calibration (collapsible disclosure).
					settings.Section(settings.SectionOptions{
						Title: quotaPoolCopy(locale, "SecLevels"),
					}, func(sc *settings.Scope) {
						summary := func() string {
							return fmt.Sprintf("AGY %d%% · Codex %d%%/%d%%",
								int(math.Round(d.AGYPrimary.Get())),
								int(math.Round(d.CodexPrimary.Get())),
								int(math.Round(d.CodexSecondary.Get())),
							)
						}
						sc.DisclosureRow(d.LevelsExpanded, settings.DisclosureRowOptions{
							Title:       quotaPoolCopy(locale, "FieldCalibrateLevels"),
							SummaryFunc: summary,
						}, func() {
							ui.Column().Style(style.Width(style.Fill), style.Gap(10)).Children(func() {
								level := func(title, label string, value *ui.Signal[float64], initial float64) {
									sc.StackedRow(settings.StackedRowOptions{
										Title:        title,
										ValueFunc:    func() string { return fmt.Sprintf("%d%%", int(math.Round(value.Get()))) },
										ModifiedFunc: func() bool { return math.Round(value.Get()) != initial },
										OnReset:      func() { value.Set(initial) },
									}, func() {
										slider.ElasticSlider(value, 0, 100, slider.ElasticSliderOptions{Label: label, Step: 1, Slim: true})
									})
								}
								level("Antigravity · 5h", "Antigravity 5h", d.AGYPrimary, 85)
								level("Codex · 5h", "Codex 5h", d.CodexPrimary, 8)
								level("Codex · 7d", "Codex 7d", d.CodexSecondary, 39)
							})
						})
					})
				})
			})
		})
	})
}

func (s *State) quotaPoolWorkbenchOriginalSize() {
	c := ui.Current()
	size := c.Size()
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background)).Children(func() {
		s.originalSizeHeader("quotapool-workbench-original-size-back")
		ui.Box().Style(style.Width(style.Fill), style.Height(func() float32 { return max(float32(240), size.Get().Height-originalSizeHeaderHeight) }), style.Overflow(style.Clip)).Children(func() {
			renderQuotaPoolWorkbench(&s.QuotaPools.WorkbenchForm, 0, 0, false)
		})
	})
	ui.Shortcut(0, ui.KeyEscape, func() {
		if !c.ShortcutRepeated() {
			s.closeOriginalSize()
		}
	})
}
