package gallery

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/quotapool"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func renderQuotaPoolIndicatorShowcase(c *ui.Context, d *quotaPoolIndicatorDemo, variant quotapool.Variant, compactPreview bool) {
	locale := c.Locale()
	t := c.Theme()
	if variant == quotapool.VariantCornerBadge {
		d.seed(72, 58, "openai")
	} else {
		d.seed(64, 78, "gemini")
	}

	items := quotaPoolMatrixItems(locale)
	if compactPreview {
		c.Key(fmt.Sprintf("qp-preview-%d", variant))
		ui.Row(c).FillWidth().Center().Gap(10).Wrap().Children(func() {
			for i, item := range items[:5] {
				c.Key(fmt.Sprintf("p-%d", i))
				quotapool.Indicator(c, item, quotapool.IndicatorOptions{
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

	ui.Column(c).FillWidth().MinWidth(0).Gap(18).Children(func() {
		// 1. Real 36 DIP rail-scale lineup.
		ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
			ui.Text(c, quotaPoolCopy(locale, "Scale36Heading")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(t.TextMuted)
			ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(14).AlignItems(ui.Center).Children(func() {
				for i, item := range items {
					c.Key("s36-" + item.ID)
					ui.Column(c).Width(74).AlignItems(ui.Center).Gap(6).Children(func() {
						quotapool.Indicator(c, item, quotapool.IndicatorOptions{
							Variant:     variant,
							Size:        36,
							HidePercent: !d.ShowPercent,
							Interactive: true,
						})
						ui.Text(c, stateNames[i]).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted).SingleLine()
					})
				}
			})
		})

		ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(0.5)).AccessHidden(true)

		// 2. Interactive detail inspection bench.
		var customColor ui.Color
		if d.CustomTint {
			customColor = ui.RGB(52, 178, 138)
		}
		livePool := quotapool.Pool{
			ID:             "interactive-pool",
			Label:          quotaPoolCopy(locale, "InteractiveLabel"),
			Icon:           quotaPoolBrandSVG(d.BrandKey),
			Primary:        d.Primary,
			HasSecondary:   d.HasSecondary,
			Secondary:      d.Secondary,
			Color:          customColor,
			SecondaryColor: customColor,
		}
		size := quotaPoolSizeValue(d.SizeKey)

		ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(20).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(96, 96).Shrink(0).Radius(14).Center().
				Background(t.Surface).Border(1, t.Border.Alpha(0.65)).
				Children(func() {
					c.Key("live-indicator")
					quotapool.Indicator(c, livePool, quotapool.IndicatorOptions{
						Variant:     variant,
						Size:        size,
						HidePercent: !d.ShowPercent,
						Interactive: true,
					})
				})

			ui.Column(c).Grow(1).Basis(240).MinWidth(220).Gap(10).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
					ui.Text(c, fmt.Sprintf("%s · %d%%", quotaPoolCopy(locale, "PrimaryLevel"), int(math.Round(d.Primary)))).
						Width(128).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500).FontFeatures("tnum")
					c.Key("sl-primary")
					slider.ElasticSlider(c, &d.Primary, 0, 100, slider.ElasticSliderOptions{
						Label: quotaPoolCopy(locale, "PrimaryLevel"), Step: 1, Slim: true,
					}).Grow(1)
				})
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
					ui.Text(c, fmt.Sprintf("%s · %d%%", quotaPoolCopy(locale, "SecondaryLevel"), int(math.Round(d.Secondary)))).
						Width(128).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500).FontFeatures("tnum")
					c.Key("sl-secondary")
					slider.ElasticSlider(c, &d.Secondary, 0, 100, slider.ElasticSliderOptions{
						Label: quotaPoolCopy(locale, "SecondaryLevel"), Step: 1, Slim: true, Disabled: !d.HasSecondary,
					}).Grow(1)
				})
				ui.Row(c).FillWidth().Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
					c.Key("seg-size")
					segmented.Segmented(c, &d.SizeKey, []segmented.SegmentOption{
						{ID: "36", Label: "36"},
						{ID: "48", Label: "48"},
						{ID: "64", Label: "64"},
					}, segmented.Options{Label: quotaPoolCopy(locale, "FieldSize"), Size: button.Small})

					c.Key("seg-brand")
					segmented.Segmented(c, &d.BrandKey, []segmented.SegmentOption{
						{ID: "gemini", Label: "AGY"},
						{ID: "openai", Label: "Codex"},
						{ID: "claude", Label: "Claude"},
						{ID: "kimi", Label: "Kimi"},
						{ID: "opencode", Label: "OpenCode"},
					}, segmented.Options{Label: quotaPoolCopy(locale, "FieldProvider"), Size: button.Small})
				})
				ui.Row(c).FillWidth().Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
					if variant == quotapool.VariantCornerBadge {
						ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
							c.Key("sw-pct")
							toggle.Switch(c, &d.ShowPercent, toggle.SwitchOptions{Label: quotaPoolCopy(locale, "FieldShowPercent")})
							ui.Text(c, quotaPoolCopy(locale, "FieldShowPercent")).FontSize(theme.TokensOf(c).Typography.Caption)
						})
					}
					ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
						c.Key("sw-sec")
						toggle.Switch(c, &d.HasSecondary, toggle.SwitchOptions{Label: quotaPoolCopy(locale, "FieldSecondaryRing")})
						ui.Text(c, quotaPoolCopy(locale, "FieldSecondaryRing")).FontSize(theme.TokensOf(c).Typography.Caption)
					})
					ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
						c.Key("sw-tint")
						toggle.Switch(c, &d.CustomTint, toggle.SwitchOptions{Label: quotaPoolCopy(locale, "FieldCustomTint")})
						ui.Text(c, quotaPoolCopy(locale, "FieldCustomTint")).FontSize(theme.TokensOf(c).Typography.Caption)
					})
				})
			})
		})
	})
}

func renderQuotaPoolRailDemo(c *ui.Context, d *quotaPoolRailDemo, compactPreview bool) {
	locale := c.Locale()
	t := c.Theme()
	pools := d.dataset.get(quotaPoolDatasetKey{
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
	})
	if compactPreview {
		c.Key("qp-rail-preview")
		ui.Row(c).FillWidth().Height(196).Center().Gap(12).Children(func() {
			ui.Column(c).Width(52).Height(184).Radius(10).Padding(8, 0).Gap(8).
				AlignItems(ui.Center).Justify(ui.End).
				Background(t.Surface).Border(1, t.Border.Alpha(0.65)).
				Children(func() {
					for i, item := range pools[:4] {
						c.Key("preview-" + item.ID)
						quotapool.Indicator(c, item, quotapool.IndicatorOptions{
							Variant:  quotapool.VariantSubmergedLogo,
							Size:     36,
							Selected: i == 0,
						})
					}
				})
			quotapool.DetailCard(c, pools[0], quotapool.DetailCardOptions{
				Width:     228,
				MaxHeight: 184,
			})
		})
		return
	}

	d.seed()
	d.Refresh.apply(c, locale, pools)

	c.Key("qp-rail-stage")
	ui.Column(c).FillWidth().MinWidth(0).Gap(12).Children(func() {
		// Clean stage: one narrow 52-DIP rail frame + open canvas for the anchored detail popover.
		ui.Row(c).FillWidth().Height(440).Radius(10).Clip().
			Background(t.Background).Border(1, t.Border.Alpha(0.65)).
			Children(func() {
				railBg := theme.TokensOf(c).Surface.Inset
				ui.Column(c).Width(52).FillHeight().Shrink(0).
					Background(railBg).
					BorderWidth(0, 1, 0, 0).BorderColor(t.Border.Alpha(0.55)).
					Children(func() {
						quotapool.Rail(c, &d.Rail, pools, quotapool.RailOptions{
							Variant:     d.Variant,
							HidePercent: !d.ShowPercent,
							AlignBottom: true,
							OpenOnHover: d.OpenOnHover,
							DisplayMode: d.DisplayMode,
							OnDisplayModeChange: func(mode quotapool.DisplayMode) {
								d.DisplayMode = mode
							},
							OnRefresh: func(pool quotapool.Pool) {
								d.Refresh.start(pool.ID, c.Now())
								d.LastAction = galleryText(locale, "quotaPoolRefreshed", map[string]any{"name": pool.Label})
							},
						})
					})

				ui.Column(c).Grow(1).FillHeight().Padding(20).Justify(ui.End).Gap(6).Children(func() {
					renderQuotaPoolRailHint(c, &d.Rail)
					if d.LastAction != "" {
						ui.Text(c, d.LastAction).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted).Role(ui.RoleStatus)
					}
				})
			})

		// Compact trigger bar directly below the rail stage.
		ui.Row(c).FillWidth().Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			isOpen := d.Rail.OpenID != ""
			openVariant := button.Primary
			var closeVariant button.Variant
			if isOpen {
				openVariant = 0
				closeVariant = button.Primary
			}
			c.Key("btn-open-popover")
			button.Button(c, quotaPoolCopy(locale, "ActionOpenPopover"), button.Options{
				Style: button.Style{Variant: openVariant, Size: button.Small},
			}).OnClick(func() {
				d.Rail.Open("agy")
			})
			c.Key("btn-close-popover")
			button.Button(c, quotaPoolCopy(locale, "ActionClosePopover"), button.Options{
				Style: button.Style{Variant: closeVariant, Size: button.Small},
			}).OnClick(func() {
				d.Rail.Dismiss()
			})

			variantKey := "submerged"
			if d.Variant == quotapool.VariantCornerBadge {
				variantKey = "badge"
			}
			c.Key("seg-rail-variant")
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
			if d.Variant == quotapool.VariantCornerBadge {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					c.Key("sw-rail-pct")
					toggle.Switch(c, &d.ShowPercent, toggle.SwitchOptions{Label: quotaPoolCopy(locale, "FieldShowPercent")})
					ui.Text(c, quotaPoolCopy(locale, "FieldShowPercent")).FontSize(theme.TokensOf(c).Typography.Caption)
				})
			}

			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				c.Key("sw-rail-hover")
				toggle.Switch(c, &d.OpenOnHover, toggle.SwitchOptions{Label: quotaPoolCopy(locale, "FieldHoverOpen")})
				ui.Text(c, quotaPoolCopy(locale, "FieldHoverOpen")).FontSize(theme.TokensOf(c).Typography.Caption)
			})
		})
	})
}

func renderQuotaPoolRailHint(c *ui.Context, rail *quotapool.RailState) {
	key := "RailHintClosed"
	if rail.OpenID != "" {
		key = "RailHintPreview"
		if rail.Pinned {
			key = "RailHintOpen"
		}
	}
	ui.Text(c, quotaPoolCopy(c.Locale(), key)).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
}
