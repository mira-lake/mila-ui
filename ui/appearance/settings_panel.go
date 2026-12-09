package appearance

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SettingsPanel renders a complete, caller-owned three-section appearance and
// display settings panel:
//
//  1. Theme, Color & Shape (embedding ThemePicker with HidePreview: true,
//     curated & custom accent selector, global TintRow, corner radius,
//     auto-locked floating panel material, and Contrast & Code Syntax).
//  2. Zoom, Layout & Typography (window zoom, conversation reading width,
//     reading font size ElasticSlider + Follow UI chip, UI/mono fonts, and
//     Advanced Typography with BaseSize 12–16 and custom reading font stack).
//  3. Motion & Interaction (animation FPS cap, reduce motion, background
//     auto-throttle, and tooltip delay).
//
// When HidePreview is false, a single default-collapsed live workbench preview
// bar sits above the sections inside settings.PinnedStage with Show/Hide and
// (when bounded via ViewportHeight or FillHeight) Pin/Unpin controls.
// A nil state uses element-local fallback state scoped to the mounted panel.
func SettingsPanel(c *ui.Context, state *SettingsState, value SettingsValue, o SettingsOptions) ui.Element {
	tok := theme.TokensOf(c)
	text := func(key string) string { return i18n.Text(c, key, nil) }

	maxWidth := o.MaxWidth
	if maxWidth == 0 {
		maxWidth = 780
	}

	var st *SettingsState
	page := settings.Page(c, settings.PageOptions{MaxWidth: maxWidth, Gap: 24}, func() {
		anchor := ui.Column(c.Key("panel-root")).FillWidth().MinWidth(0).Gap(24)
		if o.FillHeight {
			anchor.FillHeight().MinHeight(0)
		}
		st = state
		if st == nil {
			st = ui.Local(anchor, "mila-appearance-settings-state", NewSettingsState)
		}
		st.ensureInit(tok.Action.Primary)

		totalMod := TotalModifiedCount(value)
		title := o.Title
		if title == "" {
			title = text("appearancePageTitle")
		}
		desc := o.Description
		if desc == "" {
			desc = text("appearancePageDesc")
		}
		microSize := tok.Typography.Micro
		tintPct := int(math.Round(float64(tok.DefaultTint.Percent(theme.DefaultTintAmount))))
		readingDIP := int(math.Round(float64(tok.Typography.ReadingSize)))
		stageStatus := i18n.Text(c, "appearanceStageStatus", map[string]any{
			"size": readingDIP,
			"tint": tintPct,
		})

		anchor.Children(func() {
			if !o.HideHeader {
				settings.PageHeader(c.Key("appearance-head"), settings.PageHeaderOptions{
					Title:       title,
					Context:     ContextSummary(c, value),
					Description: desc,
					Actions: func() {
						button.Button(c.Key("restore-defaults"), text("appearanceRestoreDefaults"), button.Options{
							Icon: icons.RotateCcw(),
							Style: button.Style{
								Variant:      button.Quiet,
								Size:         button.Small,
								Disabled:     o.Disabled || totalMod == 0,
								ReduceMotion: o.ReduceMotion,
							},
						}).OnClick(func() {
							st.ResetDrafts()
							resetAllDefaults(o)
						})
					},
				}).Shrink(0)
			}

			renderBody := func() {
				renderThemeSection(c, st, value, o)
				renderLayoutSection(c, st, value, o)
				renderMotionSection(c, st, value, o)
			}

			bounded := o.ViewportHeight > 0 || o.FillHeight
			boundContainer := func(el ui.Element) ui.Element {
				if o.FillHeight {
					el.Basis(0).Grow(1).MinHeight(0)
				} else if o.ViewportHeight > 0 {
					el.Height(o.ViewportHeight).MinHeight(0)
				}
				return el
			}

			if o.HidePreview {
				if bounded {
					boundContainer(ui.Scroll(c.Key("appearance-sections-scroll")).TrackScroll(&st.PreviewScroll).
						FillWidth().MinWidth(0).Padding(0, 2, 16).Gap(22)).Children(renderBody)
					return
				}
				ui.Column(c.Key("appearance-sections")).FillWidth().MinWidth(0).Gap(22).Children(renderBody)
				return
			}

			toggleLabel := text("appearanceStageExpand")
			toggleIcon := icons.ChevronDown()
			if st.PreviewExpanded {
				toggleLabel = text("appearanceStageCollapse")
				toggleIcon = icons.ChevronUp()
			}
			stageOpts := settings.PinnedStageOptions{
				Title:  text("appearanceStageTitle"),
				Status: stageStatus,
				Scroll: &st.PreviewScroll,
				Gap:    22,
				HeaderExtra: func() {
					button.Button(c.Key("stage-collapse"), toggleLabel, button.Options{
						Icon: toggleIcon,
						Style: button.Style{
							Variant:      button.Quiet,
							Size:         button.Small,
							ReduceMotion: true,
						},
					}).Height(22).Padding(0, 7).FontSize(microSize).OnClick(func() {
						st.PreviewExpanded = !st.PreviewExpanded
					})
				},
			}

			if st.PreviewExpanded {
				stageOpts.ViewportHeight = o.ViewportHeight
				stageOpts.FillHeight = o.FillHeight
				stage := settings.PinnedStage(c.Key("appearance-stage"), &st.PreviewPinned, stageOpts, func() {
					renderLiveWorkbenchPreview(c, &st.Theme, value, o.AvailableWidth, o.ReduceMotion)
				}, renderBody)
				if o.FillHeight {
					stage.Basis(0).Grow(1).MinHeight(0)
				}
				return
			}

			if bounded {
				// Keep a single bounded scroll region when the preview is collapsed
				// while PinnedStage itself remains in natural flow with Pin hidden.
				boundContainer(ui.Scroll(c.Key("appearance-collapsed-scroll")).TrackScroll(&st.PreviewScroll).
					FillWidth().MinWidth(0).Padding(0, 2, 16)).Children(func() {
					settings.PinnedStage(c.Key("appearance-stage"), nil, stageOpts, nil, renderBody)
				})
				return
			}

			settings.PinnedStage(c.Key("appearance-stage"), nil, stageOpts, nil, renderBody)
		})
	})
	if o.FillHeight {
		page.FillHeight().MinHeight(0)
	}
	return page
}

func resetAllDefaults(o SettingsOptions) {
	if o.OnResetAll != nil {
		o.OnResetAll()
		return
	}
	if o.OnTintCommit != nil {
		o.OnTintCommit(theme.Tint{})
	}
	if o.OnCodeStyleChange != nil {
		o.OnCodeStyleChange(codeblock.CodeStyleAuto)
	}
	if o.OnMotionChange != nil {
		o.OnMotionChange(motion.Policy{})
	}
	if o.OnTooltipDelayChange != nil {
		o.OnTooltipDelayChange(0)
	}
	if o.OnZoomChange != nil {
		o.OnZoomChange(1)
	}
	if o.OnReadingWidthChange != nil {
		o.OnReadingWidthChange(ReadingWidthRegular)
	}
	if o.OnThemeChange != nil {
		o.OnThemeChange(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	}
}
