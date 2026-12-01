package gallery

import (
	"fmt"
	"math"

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

func renderQuotaPoolWorkbench(c *ui.Context, d *quotaPoolWorkbenchDemo, width, height float32, compactPreview bool) {
	locale := c.Locale()
	t := c.Theme()
	d.seed()

	pools := d.dataset.get(quotaPoolDatasetKey{
		locale:         locale,
		splitAGY:       d.SplitAGYSecondary,
		customTint:     d.CustomTint,
		expandTwelve:   d.ExpandTwelve,
		agyPrimary:     d.AGYPrimary,
		codexPrimary:   d.CodexPrimary,
		codexSecondary: d.CodexSecondary,
		showAGY:        d.ShowAGY,
		showCodex:      d.ShowCodex,
		showOpenCode:   d.ShowOpenCode,
		showKimi:       d.ShowKimi,
		showClaude:     d.ShowClaude,
		showQwen:       d.ShowQwen,
	})
	d.Refresh.apply(c, locale, pools)

	if compactPreview {
		c.Key("qp-workbench-preview")
		ui.Row(c).FillWidth().Height(196).Radius(10).Clip().
			Background(t.Background).Border(1, t.Border.Alpha(0.65)).
			Children(func() {
				railBg := theme.TokensOf(c).Surface.Inset
				ui.Column(c).Width(48).FillHeight().Shrink(0).Padding(8, 0).AlignItems(ui.Center).
					Background(railBg).BorderWidth(0, 1, 0, 0).BorderColor(t.Border.Alpha(0.55)).
					Children(func() {
						ui.Icon(c, icons.Home()).Size(15, 15).TextColor(t.TextMuted).AccessHidden(true)
						ui.Box(c).Grow(1).FillWidth().MinHeight(0).Children(func() {
							quotapool.Rail(c, &d.Rail, pools, quotapool.RailOptions{
								Width:       48,
								PoolSize:    32,
								Variant:     d.Variant,
								HidePercent: !d.ShowCornerPercent,
								AlignBottom: true,
							})
						})
						ui.Icon(c, icons.Settings()).Size(15, 15).TextColor(t.TextMuted).AccessHidden(true)
					})
				ui.Column(c).Grow(1).FillHeight().Padding(14).Gap(6).Children(func() {
					ui.Text(c, quotaPoolCopy(locale, "WorkbenchSettingsTitle")).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(600)
					ui.Text(c, quotaPoolCopy(locale, "WorkbenchSettingsDesc")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted)
				})
			})
		return
	}

	railBg := theme.TokensOf(c).Surface.Inset
	quietIcon := button.Style{Variant: button.Quiet, Size: button.Small}

	displayModified := 0
	if d.Variant != quotapool.VariantSubmergedLogo {
		displayModified++
	}
	if d.DisplayMode != quotapool.DisplayUsed {
		displayModified++
	}
	if d.ShowCornerPercent {
		displayModified++
	}
	if d.OpenOnHover {
		displayModified++
	}
	if d.CustomTint {
		displayModified++
	}

	bucketsModified := 0
	if d.SplitAGYSecondary {
		bucketsModified++
	}
	if d.ExpandTwelve {
		bucketsModified++
	}
	if !d.ShowAGY || !d.ShowCodex || !d.ShowOpenCode || !d.ShowKimi || !d.ShowClaude || d.ShowQwen {
		bucketsModified++
	}

	c.Key("qp-workbench-root")
	ui.Row(c).Width(width).Height(height).MinWidth(0).MinHeight(0).
		Background(t.Background).
		Children(func() {
			// Authentic 52-DIP A1 navigation rail: top nav icons + flexible quota pool rail + bottom settings/avatar.
			ui.Column(c).Width(52).FillHeight().Shrink(0).Padding(10, 0).Gap(6).AlignItems(ui.Center).
				Background(railBg).
				BorderWidth(0, 1, 0, 0).BorderColor(t.Border.Alpha(0.55)).
				Children(func() {
					c.Key("a1-home")
					button.IconButton(c, quotaPoolCopy(locale, "NavHome"), icons.Home(), quietIcon)
					c.Key("a1-threads")
					button.IconButton(c, quotaPoolCopy(locale, "NavThreads"), icons.MessageSquare(), quietIcon)
					c.Key("a1-tasks")
					button.IconButton(c, quotaPoolCopy(locale, "NavTasks"), icons.ListChecks(), quietIcon)

					ui.Box(c).FillWidth().Grow(1).MinHeight(80).Children(func() {
						quotapool.Rail(c, &d.Rail, pools, quotapool.RailOptions{
							Width:       52,
							PoolSize:    36,
							Variant:     d.Variant,
							HidePercent: !d.ShowCornerPercent,
							AlignBottom: true,
							OpenOnHover: d.OpenOnHover,
							DisplayMode: d.DisplayMode,
							OnDisplayModeChange: func(mode quotapool.DisplayMode) {
								d.DisplayMode = mode
							},
							OnRefresh: func(pool quotapool.Pool) {
								d.Refresh.start(pool.ID, c.Now())
								d.LastFooterFeedback = galleryText(locale, "quotaPoolRefreshed", map[string]any{"name": pool.Label})
							},
						})
					})

					ui.Box(c).Width(24).Height(1).Background(t.Border.Alpha(0.5)).AccessHidden(true)
					c.Key("a1-settings")
					button.IconButton(c, quotaPoolCopy(locale, "NavSettings"), icons.Settings(), quietIcon)
					ui.Box(c).Size(28, 28).Radius(14).Center().
						Background(t.Accent.Alpha(0.18)).Border(1, t.Accent.Alpha(0.35)).
						Label(quotaPoolCopy(locale, "NavAccount")).
						Children(func() {
							ui.Text(c, "U").FontSize(10).FontWeight(700).TextColor(t.Text).SingleLine()
						})
				})

			// Center main pane: full live settings page driving the A1 rail on the left.
			ui.Scroll(c).Grow(1).Basis(0).MinWidth(0).FillHeight().TrackScroll(&d.SettingsScroll).Children(func() {
				ui.Box(c).FillWidth().Padding(20, 24).Children(func() {
					settings.Page(c, settings.PageOptions{}, func() {
						settings.PageHeader(c.Key("qp-settings-header"), settings.PageHeaderOptions{
							Title:       quotaPoolCopy(locale, "WorkbenchSettingsTitle"),
							Context:     fmt.Sprintf("A1 Rail · %d", len(pools)),
							Description: quotaPoolCopy(locale, "WorkbenchSettingsDesc"),
						})

						renderQuotaPoolRailHint(c, &d.Rail)
						if d.LastFooterFeedback != "" {
							ui.Text(c, d.LastFooterFeedback).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted).Role(ui.RoleStatus)
						}

						// Section 1: Display & interaction.
						settings.Section(c.Key("qp-sec-display"), settings.SectionOptions{
							Title:         quotaPoolCopy(locale, "SecDisplay"),
							ModifiedCount: displayModified,
							OnReset: func() {
								d.Variant = quotapool.VariantSubmergedLogo
								d.DisplayMode = quotapool.DisplayUsed
								d.ShowCornerPercent = false
								d.OpenOnHover = false
								d.CustomTint = false
							},
						}, func(sc *settings.Scope) {
							variantKey := "submerged"
							if d.Variant == quotapool.VariantCornerBadge {
								variantKey = "badge"
							}
							sc.Row(c.Key("row-variant"), settings.RowOptions{
								Title:       quotaPoolCopy(locale, "FieldStyle"),
								Description: quotaPoolCopy(locale, "FieldStyleDesc"),
								Modified:    d.Variant != quotapool.VariantSubmergedLogo,
								OnReset:     func() { d.Variant = quotapool.VariantSubmergedLogo },
							}, func() {
								segmented.Segmented(c, &variantKey, []segmented.SegmentOption{
									{ID: "submerged", Label: quotaPoolCopy(locale, "VariantSubmergedShort")},
									{ID: "badge", Label: quotaPoolCopy(locale, "VariantBadgeShort")},
								}, segmented.Options{
									Label: quotaPoolCopy(locale, "FieldStyle"),
									Size:  button.Small,
									OnChange: func(id string) {
										if id == "badge" {
											d.Variant = quotapool.VariantCornerBadge
										} else {
											d.Variant = quotapool.VariantSubmergedLogo
										}
									},
								})
							})

							modeKey := "used"
							if d.DisplayMode == quotapool.DisplayRemaining {
								modeKey = "remaining"
							}
							sc.Row(c.Key("row-display-mode"), settings.RowOptions{
								Title:       quotaPoolCopy(locale, "FieldDisplayMode"),
								Description: quotaPoolCopy(locale, "FieldDisplayModeDesc"),
								Modified:    d.DisplayMode != quotapool.DisplayUsed,
								OnReset:     func() { d.DisplayMode = quotapool.DisplayUsed },
							}, func() {
								segmented.Segmented(c, &modeKey, []segmented.SegmentOption{
									{ID: "used", Label: quotaPoolCopy(locale, "DisplayModeUsed")},
									{ID: "remaining", Label: quotaPoolCopy(locale, "DisplayModeRemaining")},
								}, segmented.Options{
									Label: quotaPoolCopy(locale, "FieldDisplayMode"),
									Size:  button.Small,
									OnChange: func(id string) {
										if id == "remaining" {
											d.DisplayMode = quotapool.DisplayRemaining
										} else {
											d.DisplayMode = quotapool.DisplayUsed
										}
									},
								})
							})

							sc.Row(c.Key("row-corner-percent"), settings.RowOptions{
								Title:       quotaPoolCopy(locale, "FieldCornerPercent"),
								Description: quotaPoolCopy(locale, "FieldCornerPercentDesc"),
								Modified:    d.ShowCornerPercent,
								OnReset:     func() { d.ShowCornerPercent = false },
							}, func() {
								toggle.Switch(c, &d.ShowCornerPercent, toggle.SwitchOptions{
									Label:    quotaPoolCopy(locale, "FieldCornerPercent"),
									Disabled: d.Variant != quotapool.VariantCornerBadge,
								})
							})

							sc.Row(c.Key("row-hover"), settings.RowOptions{
								Title:       quotaPoolCopy(locale, "FieldHoverOpen"),
								Description: quotaPoolCopy(locale, "FieldHoverOpenDesc"),
								Modified:    d.OpenOnHover,
								OnReset:     func() { d.OpenOnHover = false },
							}, func() {
								toggle.Switch(c, &d.OpenOnHover, toggle.SwitchOptions{Label: quotaPoolCopy(locale, "FieldHoverOpen")})
							})

							colorKey := "semantic"
							if d.CustomTint {
								colorKey = "custom"
							}
							sc.Row(c.Key("row-color"), settings.RowOptions{
								Title:       quotaPoolCopy(locale, "FieldColorMode"),
								Description: quotaPoolCopy(locale, "FieldColorModeDesc"),
								Modified:    d.CustomTint,
								OnReset:     func() { d.CustomTint = false },
							}, func() {
								segmented.Segmented(c, &colorKey, []segmented.SegmentOption{
									{ID: "semantic", Label: quotaPoolCopy(locale, "ColorSemantic")},
									{ID: "custom", Label: quotaPoolCopy(locale, "ColorCustom")},
								}, segmented.Options{
									Label: quotaPoolCopy(locale, "FieldColorMode"),
									Size:  button.Small,
									OnChange: func(id string) {
										d.CustomTint = id == "custom"
									},
								})
							})
						})

						// Section 2: Subscriptions & bucket splitting.
						settings.Section(c.Key("qp-sec-pools"), settings.SectionOptions{
							Title:         quotaPoolCopy(locale, "SecPools"),
							ModifiedCount: bucketsModified,
							OnReset: func() {
								d.SplitAGYSecondary = false
								d.ShowAGY = true
								d.ShowCodex = true
								d.ShowOpenCode = true
								d.ShowKimi = true
								d.ShowClaude = true
								d.ShowQwen = false
								d.ExpandTwelve = false
							},
						}, func(sc *settings.Scope) {
							sc.Row(c.Key("row-split-agy"), settings.RowOptions{
								Title:       quotaPoolCopy(locale, "FieldSplitAGY"),
								Description: quotaPoolCopy(locale, "FieldSplitAGYDesc"),
								Modified:    d.SplitAGYSecondary,
								OnReset:     func() { d.SplitAGYSecondary = false },
							}, func() {
								toggle.Switch(c, &d.SplitAGYSecondary, toggle.SwitchOptions{Label: quotaPoolCopy(locale, "FieldSplitAGY")})
							})

							sc.Row(c.Key("row-expand-12"), settings.RowOptions{
								Title:       quotaPoolCopy(locale, "FieldDenseList"),
								Description: quotaPoolCopy(locale, "FieldDenseListDesc"),
								Modified:    d.ExpandTwelve,
								OnReset:     func() { d.ExpandTwelve = false },
							}, func() {
								toggle.Switch(c, &d.ExpandTwelve, toggle.SwitchOptions{Label: quotaPoolCopy(locale, "FieldDenseList")})
							})

							sc.Block(c.Key("row-providers"), settings.BlockOptions{}, func() {
								ui.Column(c).FillWidth().Gap(8).Children(func() {
									ui.Text(c, quotaPoolCopy(locale, "FieldVisibleProviders")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500).TextColor(t.TextMuted)
									ui.Row(c).FillWidth().Wrap().Gap(14).AlignItems(ui.Center).Children(func() {
										providerSwitch := func(key, title string, ptr *bool) {
											c.Key("prov-" + key)
											ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
												toggle.Switch(c, ptr, toggle.SwitchOptions{Label: title})
												ui.Text(c, title).FontSize(theme.TokensOf(c).Typography.Caption)
											})
										}
										providerSwitch("agy", "Antigravity", &d.ShowAGY)
										providerSwitch("codex", "Codex", &d.ShowCodex)
										providerSwitch("opencode", "OpenCode", &d.ShowOpenCode)
										providerSwitch("kimi", "Kimi", &d.ShowKimi)
										providerSwitch("claude", "Claude", &d.ShowClaude)
										providerSwitch("qwen", "Qwen", &d.ShowQwen)
									})
								})
							})
						})

						// Section 3: Reserve level calibration (collapsible disclosure).
						settings.Section(c.Key("qp-sec-levels"), settings.SectionOptions{
							Title: quotaPoolCopy(locale, "SecLevels"),
						}, func(sc *settings.Scope) {
							summary := fmt.Sprintf("AGY %d%% · Codex %d%%/%d%%",
								int(math.Round(d.AGYPrimary)),
								int(math.Round(d.CodexPrimary)),
								int(math.Round(d.CodexSecondary)),
							)
							sc.DisclosureRow(c.Key("row-levels-disclosure"), &d.LevelsExpanded, settings.DisclosureRowOptions{
								Title:   quotaPoolCopy(locale, "FieldCalibrateLevels"),
								Summary: summary,
							}, func() {
								ui.Column(c).FillWidth().Gap(10).Children(func() {
									sc.StackedRow(c.Key("sl-wb-agy"), settings.StackedRowOptions{
										Title:    "Antigravity · 5h",
										Value:    fmt.Sprintf("%d%%", int(math.Round(d.AGYPrimary))),
										Modified: math.Round(d.AGYPrimary) != 85,
										OnReset:  func() { d.AGYPrimary = 85 },
									}, func() {
										slider.ElasticSlider(c, &d.AGYPrimary, 0, 100, slider.ElasticSliderOptions{
											Label: "Antigravity 5h", Step: 1, Slim: true,
										})
									})
									sc.StackedRow(c.Key("sl-wb-codex-5h"), settings.StackedRowOptions{
										Title:    "Codex · 5h",
										Value:    fmt.Sprintf("%d%%", int(math.Round(d.CodexPrimary))),
										Modified: math.Round(d.CodexPrimary) != 8,
										OnReset:  func() { d.CodexPrimary = 8 },
									}, func() {
										slider.ElasticSlider(c, &d.CodexPrimary, 0, 100, slider.ElasticSliderOptions{
											Label: "Codex 5h", Step: 1, Slim: true,
										})
									})
									sc.StackedRow(c.Key("sl-wb-codex-7d"), settings.StackedRowOptions{
										Title:    "Codex · 7d",
										Value:    fmt.Sprintf("%d%%", int(math.Round(d.CodexSecondary))),
										Modified: math.Round(d.CodexSecondary) != 39,
										OnReset:  func() { d.CodexSecondary = 39 },
									}, func() {
										slider.ElasticSlider(c, &d.CodexSecondary, 0, 100, slider.ElasticSliderOptions{
											Label: "Codex 7d", Step: 1, Slim: true,
										})
									})
								})
							})
						})
					})
				})
			})
		})
}

func (s *State) quotaPoolWorkbenchOriginalSize(c *ui.Context) {
	w, h := c.Size()
	c.Key("quotapool-workbench-original-size-stage")
	ui.Column(c).Fill().Background(c.Theme().Background).Children(func() {
		s.originalSizeHeader(c, "quotapool-workbench-original-size-back", w, h)
		c.Key("quotapool-workbench-full")
		bodyH := max(float32(240), h-44)
		ui.Box(c).Width(w).Height(bodyH).Clip().Children(func() {
			renderQuotaPoolWorkbench(c, &s.QuotaPools.WorkbenchForm, w, bodyH, false)
		})
	})
	if c.Shortcut(0, ui.KeyEscape) && !c.ShortcutRepeated() {
		s.closeOriginalSize()
	}
}
