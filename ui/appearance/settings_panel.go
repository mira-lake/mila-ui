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
func SettingsPanel(c *ui.Context, state *SettingsState, value SettingsValue, o SettingsOptions) ui.Element {
	tok := theme.TokensOf(c)
	text := func(key string) string { return i18n.Text(c, key, nil) }

	maxWidth := o.MaxWidth
	if maxWidth == 0 {
		maxWidth = 780
	}

	var st *SettingsState
	return settings.Page(c, settings.PageOptions{MaxWidth: maxWidth, Gap: 24}, func() {
		anchor := ui.Column(c.Key("panel-root")).FillWidth().MinWidth(0).Gap(24)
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
				})
			}

			renderBody := func() {
				renderThemeSection(c, st, value, o)
				renderLayoutSection(c, st, value, o)
				renderMotionSection(c, st, value, o)
			}

			if o.HidePreview {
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
				Title:          text("appearanceStageTitle"),
				Status:         stageStatus,
				Scroll:         &st.PreviewScroll,
				ViewportHeight: o.ViewportHeight,
				FillHeight:     o.FillHeight,
				Gap:            22,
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

			var previewFn func()
			var pinPtr *bool
			if st.PreviewExpanded {
				pinPtr = &st.PreviewPinned
				previewFn = func() {
					renderLiveWorkbenchPreview(c, &st.Theme, value, o.AvailableWidth, o.ReduceMotion)
				}
			}

			settings.PinnedStage(c.Key("appearance-stage"), pinPtr, stageOpts, previewFn, renderBody)
		})
	})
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
