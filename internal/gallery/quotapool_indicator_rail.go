package gallery

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
	"github.com/mira-lake/mila-ui/x/quotapool"
)

func renderQuotaPoolIndicatorShowcase(d *quotaPoolIndicatorDemo, variant quotapool.Variant, compactPreview bool) {
	c := ui.Current()
	d.seedVariant(variant)
	ui.DynamicOn(c.Locale, func(locale string) {
		renderQuotaPoolIndicatorShowcaseForLocale(d, variant, compactPreview, locale)
	})
}

func renderQuotaPoolIndicatorShowcaseForLocale(d *quotaPoolIndicatorDemo, variant quotapool.Variant, compactPreview bool, locale string) {
	c := ui.Current()

	items := quotaPoolMatrixItems(locale)
	if compactPreview {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(10), s.Wrap(true)).Children(func() {
			for _, item := range items[:5] {
				item := item
				quotapool.Indicator(func() quotapool.Pool { return item }, quotapool.IndicatorOptions{
					Variant: variant,
					Size:    38,
				})
			}
		})
		return
	}

	stateNames := []string{
		quotaPoolCopy(locale, "StateHealthy"),
		quotaPoolCopy(locale, "StateCritical"),
		quotaPoolCopy(locale, "StateFull"),
		quotaPoolCopy(locale, "StateSingle"),
		quotaPoolCopy(locale, "StateSubBucket"),
		quotaPoolCopy(locale, "StateDepleted"),
		quotaPoolCopy(locale, "StateUnknown"),
	}

	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(18)).Children(func() {
		// 1. Real 36 DIP rail-scale lineup.
		tokens := theme.TokensOf()
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8)).Children(func() {
			ui.Text(quotaPoolCopy(locale, "Scale36Heading")).Style(paintutil.CaptionSize(tokens), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(14), s.Align(s.Center)).Children(func() {
				for i, item := range items {
					item := item
					label := stateNames[i]
					slotW := ui.NewMemo(func() float32 {
						tok := tokens.Get()
						_ = c.Locale()
						_ = c.Zoom()
						measured := c.ShapeText(label, s.Of(
							s.Font(tok.Typography.UIFont),
							s.FontSize(tok.Typography.Caption),
						), 0).Width
						return max(float32(74), float32(math.Ceil(float64(measured)))+4)
					})
					ui.Column().Style(s.Width(slotW.Get), s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Align(s.Center), s.Gap(6)).Children(func() {
						ui.DynamicOn(d.ShowPercent.Get, func(show bool) {
							quotapool.Indicator(func() quotapool.Pool { return item }, quotapool.IndicatorOptions{
								Variant:     variant,
								Size:        36,
								HidePercent: !show,
								Interactive: true,
							})
						})
						ui.Text(label).Style(paintutil.CaptionSize(tokens), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.MaxWidth(s.Percent(100)))
					})
				}
			})
		})

		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border.Alpha(0.5))).AccessHidden(true)

		// 2. Interactive detail inspection bench.
		livePool := func() quotapool.Pool {
			var customColor s.Color
			if d.CustomTint.Get() {
				customColor = s.RGB(52, 178, 138)
			}
			return quotapool.Pool{
				ID:             "interactive-pool",
				Label:          quotaPoolCopy(locale, "InteractiveLabel"),
				Icon:           quotaPoolBrandSVG(d.BrandKey.Get()),
				Primary:        d.Primary.Get(),
				HasSecondary:   d.HasSecondary.Get(),
				Secondary:      d.Secondary.Get(),
				Color:          customColor,
				SecondaryColor: customColor,
			}
		}

		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(20), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(96), s.Height(96), s.NoShrink(true), s.Radius(14), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border.Alpha(0.65))).
				Children(func() {
					type indicatorCfg struct {
						size        float32
						hidePercent bool
					}
					ui.DynamicOn(func() indicatorCfg {
						return indicatorCfg{size: quotaPoolSizeValue(d.SizeKey.Get()), hidePercent: !d.ShowPercent.Get()}
					}, func(cfg indicatorCfg) {
						quotapool.Indicator(livePool, quotapool.IndicatorOptions{
							Variant:     variant,
							Size:        cfg.size,
							HidePercent: cfg.hidePercent,
							Interactive: true,
						})
					})
				})

			ui.Column().Style(s.Grow(1), s.Basis(240), s.MinWidth(220), s.Gap(10)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
					ui.Text(func() string {
						return fmt.Sprintf("%s · %d%%", quotaPoolCopy(locale, "PrimaryLevel"), int(math.Round(d.Primary.Get())))
					}).
						Style(s.Width(128), paintutil.CaptionSize(theme.TokensOf()), s.FontWeight(500), s.FontFeatures("tnum"))
					slider.ElasticSlider(d.Primary, 0, 100, slider.ElasticSliderOptions{
						Label: prop.Str(quotaPoolCopy(locale, "PrimaryLevel")), Step: 1, Slim: true,
					}).Style(s.Grow(1))
				})
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
					ui.Text(func() string {
						return fmt.Sprintf("%s · %d%%", quotaPoolCopy(locale, "SecondaryLevel"), int(math.Round(d.Secondary.Get())))
					}).
						Style(s.Width(128), paintutil.CaptionSize(theme.TokensOf()), s.FontWeight(500), s.FontFeatures("tnum"))
					slider.ElasticSlider(d.Secondary, 0, 100, slider.ElasticSliderOptions{
						Label: prop.Str(quotaPoolCopy(locale, "SecondaryLevel")), Step: 1, Slim: true,
					}).Disabled(inverted(d.HasSecondary)).Style(s.Grow(1))
				})
				ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(12), s.Align(s.Center)).Children(func() {
					segmented.Segmented(d.SizeKey, []segmented.SegmentOption{
						{ID: "36", Label: "36"},
						{ID: "48", Label: "48"},
						{ID: "64", Label: "64"},
					}, segmented.Options{Label: prop.Str(quotaPoolCopy(locale, "FieldSize")), Size: button.Small})

					segmented.Segmented(d.BrandKey, []segmented.SegmentOption{
						{ID: "gemini", Label: "AGY"},
						{ID: "openai", Label: "Codex"},
						{ID: "claude", Label: "Claude"},
						{ID: "kimi", Label: "Kimi"},
						{ID: "opencode", Label: "OpenCode"},
					}, segmented.Options{Label: prop.Str(quotaPoolCopy(locale, "FieldProvider")), Size: button.Small})
				})
				ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(16), s.Align(s.Center)).Children(func() {
					if variant == quotapool.VariantCornerBadge {
						ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
							toggle.Switch(d.ShowPercent, toggle.SwitchOptions{Label: prop.Str(quotaPoolCopy(locale, "FieldShowPercent"))})
							ui.Text(quotaPoolCopy(locale, "FieldShowPercent")).Style(paintutil.CaptionSize(theme.TokensOf()))
						})
					}
					ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
						toggle.Switch(d.HasSecondary, toggle.SwitchOptions{Label: prop.Str(quotaPoolCopy(locale, "FieldSecondaryRing"))})
						ui.Text(quotaPoolCopy(locale, "FieldSecondaryRing")).Style(paintutil.CaptionSize(theme.TokensOf()))
					})
					ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
						toggle.Switch(d.CustomTint, toggle.SwitchOptions{Label: prop.Str(quotaPoolCopy(locale, "FieldCustomTint"))})
						ui.Text(quotaPoolCopy(locale, "FieldCustomTint")).Style(paintutil.CaptionSize(theme.TokensOf()))
					})
				})
			})
		})
	})
}

func renderQuotaPoolRailDemo(d *quotaPoolRailDemo, compactPreview bool) {
	c := ui.Current()
	d.dataset.start(c)
	if !compactPreview {
		d.seed()
		watchReadingDeadline(d.Refresh.Until, d.Refresh.finish)
	}
	ui.DynamicOn(c.Locale, func(locale string) {
		renderQuotaPoolRailDemoForLocale(d, compactPreview, locale)
	})
}

func renderQuotaPoolRailDemoForLocale(d *quotaPoolRailDemo, compactPreview bool, locale string) {

	key := quotaPoolDatasetKey{
		locale:         locale,
		agyPrimary:     85,
		codexPrimary:   8,
		codexSecondary: 39,
		showAGY:        true,
		showCodex:      true,
		showOpenCode:   true,
		showKimi:       true,
		showClaude:     true,
		showQwen:       true,
	}
	if compactPreview {
		pools := d.dataset.get(key)
		ui.Row().Style(s.Width(s.Fill), s.Height(196), s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
			ui.Column().Style(s.Width(52), s.Height(184), s.Radius(10), s.Padding(8, 0), s.Gap(8), s.Align(s.Center), s.Justify(s.End), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border.Alpha(0.65))).
				Children(func() {
					for i, item := range pools[:4] {
						item := item
						quotapool.Indicator(func() quotapool.Pool { return item }, quotapool.IndicatorOptions{
							Variant:  quotapool.VariantSubmergedLogo,
							Size:     36,
							Selected: prop.Flag(i == 0),
						})
					}
				})
			first := pools[0]
			quotapool.DetailCard(func() quotapool.Pool { return first }, quotapool.DetailCardOptions{
				Width:     228,
				MaxHeight: 184,
			})
		})
		return
	}

	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12)).Children(func() {
		// Clean stage: one narrow 52-DIP rail frame + open canvas for the anchored detail popover.
		ui.Row().Style(s.Width(s.Fill), s.Height(440), s.Radius(10), s.Overflow(s.Clip), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border.Alpha(0.65))).
			Children(func() {
				railBg := theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Inset })
				ui.Column().Style(s.Width(52), s.Height(s.Fill), s.NoShrink(true), s.Background(railBg), s.BorderColor(s.Palette.Border.Alpha(0.55)), s.BorderWidth(0, 1, 0, 0)).
					Children(func() {
						ui.DynamicOn(d.railConfig, func(cfg quotaPoolRailConfig) {
							quotapool.Rail(&d.Rail, func() []quotapool.Pool { return d.pools(key) }, d.options(cfg))
						})
					})

				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Padding(20), s.Justify(s.Start), s.Align(s.End)).Children(func() {
					ui.Column().Style(s.MaxWidth(320), s.MinWidth(0), s.Align(s.End), s.Gap(6)).Children(func() {
						renderQuotaPoolRailHintAligned(d, s.End)
					})
				})
			})

		// Compact trigger bar directly below the rail stage.
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(12), s.Align(s.Center)).Children(func() {
			primaryWhen := func(open bool) func() button.Variant {
				return func() button.Variant {
					if (d.Rail.OpenID() != "") == open {
						return button.Primary
					}
					return 0
				}
			}
			ui.DynamicOn(primaryWhen(false), func(v button.Variant) {
				button.Button(quotaPoolCopy(locale, "ActionOpenPopover"), button.Options{
					Style: button.Style{Variant: v, Size: button.Small},
				}).OnClick(func() {
					d.Rail.Open("agy")
				})
			})
			ui.DynamicOn(primaryWhen(true), func(v button.Variant) {
				button.Button(quotaPoolCopy(locale, "ActionClosePopover"), button.Options{
					Style: button.Style{Variant: v, Size: button.Small},
				}).OnClick(func() {
					d.Rail.Dismiss()
				})
			})

			segmented.Segmented(d.variantKey, []segmented.SegmentOption{
				{ID: "submerged", Label: quotaPoolCopy(locale, "VariantSubmergedShort")},
				{ID: "badge", Label: quotaPoolCopy(locale, "VariantBadgeShort")},
			}, segmented.Options{
				Label: prop.Str(quotaPoolCopy(locale, "FieldStyle")),
				Size:  button.Small,
			})
			ui.Show(func() bool { return d.variant() == quotapool.VariantCornerBadge }, func() {
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					toggle.Switch(d.ShowPercent, toggle.SwitchOptions{Label: prop.Str(quotaPoolCopy(locale, "FieldShowPercent"))})
					ui.Text(quotaPoolCopy(locale, "FieldShowPercent")).Style(paintutil.CaptionSize(theme.TokensOf()))
				})
			})

			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				toggle.Switch(d.OpenOnHover, toggle.SwitchOptions{Label: prop.Str(quotaPoolCopy(locale, "FieldHoverOpen"))})
				ui.Text(quotaPoolCopy(locale, "FieldHoverOpen")).Style(paintutil.CaptionSize(theme.TokensOf()))
			})
		})
	})
}

func renderQuotaPoolRailHint(d *quotaPoolRailDemo) {
	renderQuotaPoolRailHintAligned(d, s.Start)
}

func renderQuotaPoolRailHintAligned(d *quotaPoolRailDemo, align s.Alignment) {
	c := ui.Current()
	caption := paintutil.CaptionSize(theme.TokensOf())
	ui.Text(func() string {
		key := "RailHintClosed"
		if d.Rail.OpenID() != "" {
			key = "RailHintPreview"
			if d.Rail.Pinned() {
				key = "RailHintOpen"
			}
		}
		return quotaPoolCopy(c.Locale(), key)
	}).Style(caption, s.TextColor(s.Palette.TextMuted), s.TextAlign(align))
	request := ui.NewMemo(func() string {
		if d.Refresh.Until.Get().IsZero() || d.Rail.OpenID() != d.Refresh.PoolID {
			return ""
		}
		return galleryText(c.Locale(), "quotaPoolRefreshed", map[string]any{"name": d.Refresh.poolName})
	})
	ui.Show(func() bool { return request.Get() != "" }, func() {
		ui.Text(request.Get).Style(caption, s.TextColor(s.Palette.TextMuted), s.TextAlign(align)).Role(ui.RoleStatus)
	})
}

func (d *quotaPoolIndicatorDemo) seedVariant(variant quotapool.Variant) {
	if variant == quotapool.VariantCornerBadge {
		d.seed(72, 58, "openai")
	} else {
		d.seed(64, 78, "gemini")
	}
}
