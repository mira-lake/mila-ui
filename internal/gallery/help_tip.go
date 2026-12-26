package gallery

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	helpTipBasePage    = 788
	helpTipBasicID     = "help-tip-basic"
	helpTipShortcutsID = "help-tip-shortcuts"
	helpTipSectionsID  = "help-tip-sections"
)

var helpTipIDs = [...]string{
	helpTipBasicID,
	helpTipShortcutsID,
	helpTipSectionsID,
}

type helpTipFamily struct {
	BasicForm, BasicModule, BasicPreview             helpTipBasicDemo
	ShortcutsForm, ShortcutsModule, ShortcutsPreview helpTipShortcutsDemo
	SectionsForm, SectionsModule, SectionsPreview    helpTipSectionsDemo
}

type helpTipBasicDemo struct {
	TriggerKey, PlacementKey, Receipt *ui.Signal[string]
	Disabled, ReduceMotion            *ui.Signal[bool]
	HoverScope                        hovercard.Scope
}

func (d *helpTipBasicDemo) seed() {
	if d.TriggerKey == nil {
		d.TriggerKey = ui.NewSignal("click")
		d.PlacementKey = ui.NewSignal("below-start")
		d.Receipt = ui.NewSignal("")
		d.Disabled, d.ReduceMotion = ui.NewSignal(false), ui.NewSignal(false)
	}
}

func (d *helpTipBasicDemo) triggerMode() helptip.TriggerMode {
	if d.TriggerKey.Get() == "hover" {
		return helptip.TriggerHover
	}
	return helptip.TriggerClick
}

func (d *helpTipBasicDemo) placement() helptip.Placement {
	switch d.PlacementKey.Get() {
	case "below-start":
		return helptip.PlacementBelowStart
	case "above-end":
		return helptip.PlacementAboveEnd
	default:
		return helptip.PlacementBelowEnd
	}
}

type helpTipShortcutsDemo struct {
	ShowInline, Disabled, ReduceMotion *ui.Signal[bool]
}

func (d *helpTipShortcutsDemo) seed() {
	if d.ShowInline == nil {
		d.ShowInline = ui.NewSignal(false)
		d.Disabled, d.ReduceMotion = ui.NewSignal(false), ui.NewSignal(false)
	}
}

type helpTipSectionsDemo struct {
	HoverScope             hovercard.Scope
	Disabled, ReduceMotion *ui.Signal[bool]
	Receipt                *ui.Signal[string]
}

func (d *helpTipSectionsDemo) seed() {
	if d.Receipt == nil {
		d.Receipt = ui.NewSignal("")
		d.Disabled, d.ReduceMotion = ui.NewSignal(false), ui.NewSignal(false)
	}
}

func helpTipCopy(language, key string) string { return galleryText(language, "helpTip"+key) }

func renderHelpTipBasicShowcase(d *helpTipBasicDemo, compact bool) {
	c := ui.Current()
	d.seed()
	tok := theme.TokensOf()

	if compact {
		card := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(300), style.Padding(12), style.Gap(8), paintutil.Panel(tok))
		card.Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(6)).Children(func() {
				ui.Text(liveText(helpTipCopy, "FieldQuota")).Style(paintutil.PrimaryLabel(tok), style.FontWeight(600))

				helptip.HelpTip(helptip.Options{
					Variant:  helptip.VariantHelp,
					Title:    liveText(helpTipCopy, "QuotaHelpTitle"),
					Markdown: liveText(helpTipCopy, "QuotaHelpMarkdown"),
				})
			})

			ui.Text(liveText(helpTipCopy, "PreviewCaption")).Style(cardCaption(), paintutil.MutedText(tok))
		})
		return
	}

	type helpCfg struct {
		trigger   helptip.TriggerMode
		placement helptip.Placement
		locale    string
	}
	readCfg := func() helpCfg {
		return helpCfg{trigger: d.triggerMode(), placement: d.placement(), locale: c.Locale()}
	}
	card := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(520), style.Padding(16), style.Gap(14), paintutil.Panel(tok))
	card.Children(func() {
		// Row 1: Field label + circled '?' HelpTip with Markdown bullets + footer action.
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(10)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
					ui.Text(liveText(helpTipCopy, "FieldQuota")).Style(paintutil.PrimaryLabel(tok), style.FontWeight(600))

					galleryWithReduced(d.ReduceMotion, func() {
						ui.DynamicOn(readCfg, func(cfg helpCfg) {
							helptip.HelpTip(helptip.Options{
								Variant:   helptip.VariantHelp,
								Trigger:   cfg.trigger,
								Placement: cfg.placement,
								Label:     liveText(helpTipCopy, "QuotaHelpTitle"),
								Tooltip:   liveText(helpTipCopy, "QuotaHelpTitle"),
								Title:     liveText(helpTipCopy, "QuotaHelpTitle"),
								Markdown:  liveText(helpTipCopy, "QuotaHelpMarkdown"),
								Scope:     &d.HoverScope,
								Footer: &helptip.Action{
									Label: helpTipCopy(cfg.locale, "OpenPolicyAction"),
									OnClick: func() {
										d.Receipt.Set(helpTipCopy(c.Locale(), "PolicyReceipt"))
									},
								},
							}).Disabled(d.Disabled.Get)
						})
					})
				})

				ui.Text(liveText(helpTipCopy, "FieldQuotaDesc")).Style(cardCaption(), paintutil.MutedText(tok))
			})

			ui.Text("72%").Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.Font(t.Typography.MonoFont) }), paintutil.PrimaryLabel(tok), style.FontWeight(600), style.NoShrink(true))
		})

		ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.Color(func(t *theme.Tokens) style.Color { return t.Border.Hairline }))).AccessHidden(true)

		// Row 2: Field label + circled 'i' InfoTip with Markdown rules & inline code.
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(10)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
					ui.Text(liveText(helpTipCopy, "FieldCreatePolicy")).Style(paintutil.PrimaryLabel(tok), style.FontWeight(600))

					galleryWithReduced(d.ReduceMotion, func() {
						ui.DynamicOn(readCfg, func(cfg helpCfg) {
							helptip.HelpTip(helptip.Options{
								Variant:   helptip.VariantInfo,
								Trigger:   cfg.trigger,
								Placement: cfg.placement,
								Label:     liveText(helpTipCopy, "PolicyInfoTitle"),
								Tooltip:   liveText(helpTipCopy, "PolicyInfoTitle"),
								Title:     liveText(helpTipCopy, "PolicyInfoTitle"),
								Markdown:  liveText(helpTipCopy, "PolicyInfoMarkdown"),
								Scope:     &d.HoverScope,
							}).Disabled(d.Disabled.Get)
						})
					})
				})

				ui.Text(liveText(helpTipCopy, "FieldCreatePolicyDesc")).Style(cardCaption(), paintutil.MutedText(theme.TokensOf()))
			})

			ui.Text("CreateExplicit").Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.Font(t.Typography.MonoFont) }), cardCaption(), paintutil.SecondaryText(theme.TokensOf()), style.NoShrink(true))
		})

		ui.Show(textDiffers(d.Receipt, ""), func() {
			ui.Text(d.Receipt).Role(ui.RoleStatus).Style(cardCaption(), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Selection.Mark })))
		})
	})
}

func buildPathShortcutHelpOptions(locale string) helptip.Options {
	title := helpTipCopy(locale, "ShortcutCardTitle")
	return helptip.Options{
		Variant:     helptip.VariantHelp,
		Placement:   helptip.PlacementBelowEnd,
		Label:       prop.Str(title),
		Tooltip:     prop.Str(title),
		Title:       prop.Str(title),
		Markdown:    prop.Str(helpTipCopy(locale, "ShortcutCardSummary")),
		TriggerSize: 26,
		Width:       272,
		KeepFocus:   true,
		Sections: []helptip.Section{
			{
				Heading: helpTipCopy(locale, "GroupNav"),
				Shortcuts: []helptip.ShortcutItem{
					{Label: helpTipCopy(locale, "KeyMove"), Keys: []string{"↑", "↓"}},
					{Label: helpTipCopy(locale, "KeyDrill"), Keys: []string{"Tab", "/"}},
					{Label: helpTipCopy(locale, "KeyUp"), Keys: []string{"⌫"}},
				},
			},
			{
				Heading: helpTipCopy(locale, "GroupConfirm"),
				Shortcuts: []helptip.ShortcutItem{
					{Label: helpTipCopy(locale, "KeyConfirm"), Keys: []string{"↵"}},
					{Label: helpTipCopy(locale, "KeyHidden"), Note: helpTipCopy(locale, "KeyHiddenNote")},
					{Label: helpTipCopy(locale, "KeyCancel"), Keys: []string{"Esc"}},
				},
			},
		},
	}
}

func renderHelpTipShortcutsShowcase(d *helpTipShortcutsDemo, compact bool) {
	c := ui.Current()
	d.seed()
	tok := theme.TokensOf()

	if compact {
		card := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(300), paintutil.Panel(tok))
		card.Children(func() {
			ui.DynamicOn(c.Locale, func(locale string) {
				helptip.RenderContent(buildPathShortcutHelpOptions(locale))
			})
		})
		return
	}

	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(560), style.Gap(14)).Children(func() {
		// Interactive panel header demonstrating the top-right '?' button with
		// an opt-in inline comparison toggle beside it so the popover never
		// overlaps an identical card by default.
		headerCard := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Overflow(style.Clip), paintutil.Panel(tok))
		headerCard.Children(func() {
			ui.Row().Style(
				style.Width(style.Fill),
				style.MinWidth(0),
				style.Wrap(true),
				style.Padding(10, 14),
				style.Align(style.Center),
				style.Gap(8),
				paintutil.BorderHairline(tok),
				style.Dynamic(func() style.Attr {
					if d.ShowInline.Get() {
						return style.BorderWidth(0, 0, 1, 0)
					}
					return style.BorderWidth(0)
				}),
			).Children(func() {
				ui.Row().Style(style.Grow(1), style.MinWidth(140), style.Align(style.Center), style.Gap(8)).Children(func() {
					ui.Icon(icons.FolderOpen()).Style(style.Width(15), style.Height(15), paintutil.MutedText(tok), style.NoShrink(true)).AccessHidden(true)

					ui.Text(liveText(helpTipCopy, "PanelHeaderTitle")).Style(paintutil.PrimaryLabel(tok), style.FontWeight(600), style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
				})

				ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(8)).Children(func() {
					button.Button(liveText(helpTipCopy, "OptShowInline"), button.Options{
						Style: button.Style{
							Variant:  button.Quiet,
							Size:     button.Small,
							Selected: d.ShowInline.Get,
						},
					}).OnClick(func() {
						d.ShowInline.Set(!d.ShowInline.Peek())
					})

					galleryWithReduced(d.ReduceMotion, func() {
						ui.DynamicOn(c.Locale, func(locale string) {
							helptip.HelpTip(buildPathShortcutHelpOptions(locale)).Disabled(d.Disabled.Get)
						})
					})
				})
			})
			ui.Show(d.ShowInline, func() {
				ui.Row().Style(style.Width(style.Fill), style.Padding(12, 14), style.Align(style.Center)).Children(func() {
					ui.Text(liveText(helpTipCopy, "PanelHeaderHint")).Style(cardCaption(), paintutil.MutedText(tok))
				})
			})
		})

		// Optional inline card anatomy preview using helptip.RenderContent directly.

		ui.Show(d.ShowInline, func() {
			specimen := ui.Column().Style(style.Width(280), style.MaxWidth(style.Percent(100)), style.Overflow(style.Clip), paintutil.Panel(tok))
			specimen.Children(func() {
				galleryWithReduced(d.ReduceMotion, func() {
					ui.DynamicOn(c.Locale, func(locale string) {
						helptip.RenderContent(buildPathShortcutHelpOptions(locale)).Disabled(d.Disabled.Get)
					})
				}, style.Width(style.Fill), style.MinWidth(0))
			})
		})
	})
}

func renderHelpTipSectionsShowcase(d *helpTipSectionsDemo, compact bool) {
	d.seed()
	c := ui.Current()
	tok := theme.TokensOf()

	renderLegend := func() {
		legendTok := theme.TokensOf()
		items := []struct {
			dot func() style.Color
			key string
		}{
			{func() style.Color { return legendTok.Get().Status.Success.Mark }, "LegendSynced"},
			{func() style.Color { return legendTok.Get().Status.Warning.Mark }, "LegendStale"},
			{func() style.Color { return legendTok.Get().Status.Danger.Mark }, "LegendDenied"},
		}
		ui.Column().Style(style.Width(style.Fill), style.Gap(5)).Children(func() {
			for _, it := range items {
				ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(7)).Children(func() {
					ui.Box().Style(style.Width(7), style.Height(7), style.Radius(theme.RadiusPill), style.Background(it.dot), style.NoShrink(true)).AccessHidden(true)

					ui.Text(liveText(helpTipCopy, it.key)).Style(cardCaption(), paintutil.SecondaryText(legendTok), style.Grow(1), style.MinWidth(0))
				})
			}
		})
	}

	if compact {
		card := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(300), style.Padding(12), style.Gap(8), paintutil.Panel(tok))
		card.Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
				ui.Text(liveText(helpTipCopy, "LegendCardTitle")).Style(paintutil.PrimaryLabel(tok), style.FontWeight(600))

				ui.DynamicOn(c.Locale, func(locale string) {
					helptip.HelpTip(helptip.Options{
						Variant:  helptip.VariantInfo,
						Title:    liveText(helpTipCopy, "LegendCardTitle"),
						Markdown: liveText(helpTipCopy, "LegendSummary"),
						Sections: []helptip.Section{{Heading: helpTipCopy(locale, "LegendHeading"), Body: renderLegend}},
					})
				})
			})
		})
		return
	}

	card := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(540), style.Padding(16), style.Gap(12), paintutil.Panel(tok))
	card.Children(func() {
		ui.Text(liveText(helpTipCopy, "SectionsIntro")).Style(cardCaption(), paintutil.MutedText(tok))

		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.Gap(16)).Children(func() {
			// Sibling 1: Click popover with Markdown + custom status legend + action.
			ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
				ui.Text(liveText(helpTipCopy, "LegendCardTitle")).Style(paintutil.PrimaryLabel(tok), style.FontWeight(600))

				galleryWithReduced(d.ReduceMotion, func() {
					ui.DynamicOn(c.Locale, func(locale string) {
						helptip.HelpTip(helptip.Options{
							Variant:   helptip.VariantInfo,
							Placement: helptip.PlacementBelowStart,
							Label:     liveText(helpTipCopy, "LegendCardTitle"),
							Tooltip:   liveText(helpTipCopy, "LegendCardTitle"),
							Title:     liveText(helpTipCopy, "LegendCardTitle"),
							Markdown:  liveText(helpTipCopy, "LegendSummary"),
							Width:     280,
							Sections: []helptip.Section{
								{Heading: helpTipCopy(locale, "LegendHeading"), Body: renderLegend},
								{
									Heading:  helpTipCopy(locale, "LegendTipsHeading"),
									Markdown: helpTipCopy(locale, "LegendTipsMarkdown"),
								},
							},
							Footer: &helptip.Action{
								Label: helpTipCopy(locale, "RefreshCheckAction"),
								OnClick: func() {
									d.Receipt.Set(helpTipCopy(c.Locale(), "RefreshCheckReceipt"))
								},
							},
						}).Disabled(d.Disabled.Get)
					})
				})
			})

			// Sibling 2: Hover-triggered read-only help card sharing Scope.
			ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
				ui.Text(liveText(helpTipCopy, "HoverSiblingTitle")).Style(paintutil.PrimaryLabel(tok), style.FontWeight(600))

				galleryWithReduced(d.ReduceMotion, func() {
					helptip.HelpTip(helptip.Options{
						Variant:   helptip.VariantHelp,
						Trigger:   helptip.TriggerHover,
						Placement: helptip.PlacementBelowStart,
						Label:     liveText(helpTipCopy, "HoverSiblingTitle"),
						Title:     liveText(helpTipCopy, "HoverSiblingTitle"),
						Markdown:  liveText(helpTipCopy, "HoverSiblingMarkdown"),
						Scope:     &d.HoverScope,
					}).Disabled(d.Disabled.Get)
				})
			})

			// Sibling 3: Second hover-triggered card sharing the same Scope for instant handoff.
			ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
				ui.Text(liveText(helpTipCopy, "HoverSibling2Title")).Style(paintutil.PrimaryLabel(tok), style.FontWeight(600))

				galleryWithReduced(d.ReduceMotion, func() {
					helptip.HelpTip(helptip.Options{
						Variant:   helptip.VariantInfo,
						Trigger:   helptip.TriggerHover,
						Placement: helptip.PlacementBelowStart,
						Label:     liveText(helpTipCopy, "HoverSibling2Title"),
						Title:     liveText(helpTipCopy, "HoverSibling2Title"),
						Markdown:  liveText(helpTipCopy, "HoverSibling2Markdown"),
						Scope:     &d.HoverScope,
					}).Disabled(d.Disabled.Get)
				})
			})
		})

		ui.Show(textDiffers(d.Receipt, ""), func() {
			ui.Text(d.Receipt).Role(ui.RoleStatus).Style(cardCaption(), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Selection.Mark })))
		})
	})
}

func (s *State) helpTipSections(variant int) documentDetail {
	switch variant {
	case 0:
		d := &s.HelpTips.BasicForm
		if s.Browser.ModuleStageOnly {
			d = &s.HelpTips.BasicModule
		}
		d.seed()
		return documentDetail{
			Stages: []documentStage{{
				ID:      "usage",
				Title:   helpTipCopy(s.locale, "BasicSectionTitle"),
				Preview: func(_ float32) { renderHelpTipBasicShowcase(d, false) },
				Settings: func() {
					c := ui.Current()
					ui.Column().Style(style.Gap(10)).Children(func() {
						ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(12)).Children(func() {
							ui.Text(liveText(helpTipCopy, "SettingTrigger")).Style(cardCaption(), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Muted })))

							segmented.Segmented(d.TriggerKey, func() []segmented.SegmentOption {
								locale := c.Locale()
								return []segmented.SegmentOption{
									{ID: "click", Label: helpTipCopy(locale, "TriggerClick")},
									{ID: "hover", Label: helpTipCopy(locale, "TriggerHover")},
								}
							}, segmented.Options{Label: liveText(helpTipCopy, "SettingTrigger"), Size: button.Small})
						})
						ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(12)).Children(func() {
							ui.Text(liveText(helpTipCopy, "SettingPlacement")).Style(cardCaption(), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Muted })))

							segmented.Segmented(d.PlacementKey, func() []segmented.SegmentOption {
								locale := c.Locale()
								return []segmented.SegmentOption{
									{ID: "below-end", Label: helpTipCopy(locale, "PlaceBelowEnd")},
									{ID: "below-start", Label: helpTipCopy(locale, "PlaceBelowStart")},
									{ID: "above-end", Label: helpTipCopy(locale, "PlaceAboveEnd")},
								}
							}, segmented.Options{Label: liveText(helpTipCopy, "SettingPlacement"), Size: button.Small})
						})
						ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
							checkbox.Checkbox(d.Disabled, checkbox.Options{Label: liveText(helpTipCopy, "OptDisabled")})
							checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: liveText(helpTipCopy, "OptReduceMotion")})
						})
					})
				},
			}},
			Code: compiledExample("HelpTip-01"),
		}
	case 1:
		d := &s.HelpTips.ShortcutsForm
		if s.Browser.ModuleStageOnly {
			d = &s.HelpTips.ShortcutsModule
		}
		d.seed()
		return documentDetail{
			Stages: []documentStage{{
				ID:      "usage",
				Title:   helpTipCopy(s.locale, "ShortcutsSectionTitle"),
				Preview: func(_ float32) { renderHelpTipShortcutsShowcase(d, false) },
				Settings: func() {
					ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
						checkbox.Checkbox(d.Disabled, checkbox.Options{Label: liveText(helpTipCopy, "OptDisabled")})
						checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: liveText(helpTipCopy, "OptReduceMotion")})
					})
				},
			}},
			Code: compiledExample("HelpTip-02"),
		}
	default:
		d := &s.HelpTips.SectionsForm
		if s.Browser.ModuleStageOnly {
			d = &s.HelpTips.SectionsModule
		}
		d.seed()
		return documentDetail{
			Stages: []documentStage{{
				ID:      "usage",
				Title:   helpTipCopy(s.locale, "SectionsSectionTitle"),
				Preview: func(_ float32) { renderHelpTipSectionsShowcase(d, false) },
				Settings: func() {
					ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
						checkbox.Checkbox(d.Disabled, checkbox.Options{Label: liveText(helpTipCopy, "OptDisabled")})
						checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: liveText(helpTipCopy, "OptReduceMotion")})
					})
				},
			}},
			Code: compiledExample("HelpTip-03"),
		}
	}
}

func helpTipCatalogEntry(index int) CatalogEntry {
	id := helpTipIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{
		Index:            helpTipBasePage + index,
		ID:               id,
		Name:             galleryText("zh-Hans", key+"_name"),
		ShortName:        galleryText("zh-Hans", key+"_short"),
		Purpose:          galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup:  "基础控件",
		NavigationModule: "帮助气泡",
		Category:         "反馈与状态",
		Topic:            "help-tip",
		Guide:            "helptip",
		sourceFile:       "help_tip.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.helpTipSections(index) },
	}
}
