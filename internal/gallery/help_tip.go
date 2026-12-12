package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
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
		d.ShowInline = ui.NewSignal(true)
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
	locale := c.Locale()

	if compact {
		card := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(300), style.Padding(12), style.Gap(8))
		card.Style(theme.Style(func(t *theme.Tokens) style.Attr { return t.PanelStyle() }))
		card.Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(6)).Children(func() {
				ui.Text(helpTipCopy(locale, "FieldQuota")).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Label) }), style.FontWeight(600), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Primary })))

				helptip.HelpTip(helptip.Options{
					Variant:  helptip.VariantHelp,
					Title:    helpTipCopy(locale, "QuotaHelpTitle"),
					Markdown: helpTipCopy(locale, "QuotaHelpMarkdown"),
				})
			})

			ui.Text(helpTipCopy(locale, "PreviewCaption")).Style(cardCaption(), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Muted })))
		})
		return
	}

	card := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(520), style.Padding(16), style.Gap(14))
	card.Style(theme.Style(func(t *theme.Tokens) style.Attr { return t.PanelStyle() }))
	card.Children(func() {
		// Row 1: Field label + circled '?' HelpTip with Markdown bullets + footer action.
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(10)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
					ui.Text(helpTipCopy(locale, "FieldQuota")).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Label) }), style.FontWeight(600), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Primary })))

					helptip.HelpTip(helptip.Options{
						Variant:       helptip.VariantHelp,
						TriggerFunc:   d.triggerMode,
						PlacementFunc: d.placement,
						Label:         helpTipCopy(locale, "QuotaHelpTitle"),
						Tooltip:       helpTipCopy(locale, "QuotaHelpTitle"),
						Title:         helpTipCopy(locale, "QuotaHelpTitle"),
						Markdown:      helpTipCopy(locale, "QuotaHelpMarkdown"),
						Scope:         &d.HoverScope,

						DisabledFunc:     d.Disabled.Get,
						ReduceMotionFunc: d.ReduceMotion.Get,
						Footer: &helptip.Action{
							Label: helpTipCopy(locale, "OpenPolicyAction"),
							OnClick: func() {
								d.Receipt.Set(helpTipCopy(locale, "PolicyReceipt"))
							},
						},
					})
				})

				ui.Text(helpTipCopy(locale, "FieldQuotaDesc")).Style(cardCaption(), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Muted })))
			})

			ui.Text("72%").Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.Font(t.Typography.MonoFont) }), theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Label) }), style.FontWeight(600), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Primary })), style.NoShrink(true))
		})

		ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.Color(func(t *theme.Tokens) style.Color { return t.Border.Hairline }))).AccessHidden(true)

		// Row 2: Field label + circled 'i' InfoTip with Markdown rules & inline code.
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(10)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
					ui.Text(helpTipCopy(locale, "FieldCreatePolicy")).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Label) }), style.FontWeight(600), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Primary })))

					helptip.HelpTip(helptip.Options{
						Variant:       helptip.VariantInfo,
						TriggerFunc:   d.triggerMode,
						PlacementFunc: d.placement,
						Label:         helpTipCopy(locale, "PolicyInfoTitle"),
						Tooltip:       helpTipCopy(locale, "PolicyInfoTitle"),
						Title:         helpTipCopy(locale, "PolicyInfoTitle"),
						Markdown:      helpTipCopy(locale, "PolicyInfoMarkdown"),
						Scope:         &d.HoverScope,

						DisabledFunc:     d.Disabled.Get,
						ReduceMotionFunc: d.ReduceMotion.Get,
					})
				})

				ui.Text(helpTipCopy(locale, "FieldCreatePolicyDesc")).Style(cardCaption(), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Muted })))
			})

			ui.Text("CreateExplicit").Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.Font(t.Typography.MonoFont) }), cardCaption(), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Secondary })), style.NoShrink(true))
		})

		ui.Show(func() bool { return d.Receipt.Get() != "" }, func() {
			ui.Text(d.Receipt).Role(ui.RoleStatus).Style(cardCaption(), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Selection.Mark })))
		})
	})
}

func buildPathShortcutHelpOptions(locale string, disabled, reduced func() bool) helptip.Options {
	title := helpTipCopy(locale, "ShortcutCardTitle")
	return helptip.Options{
		Variant:     helptip.VariantHelp,
		Placement:   helptip.PlacementBelowEnd,
		Label:       title,
		Tooltip:     title,
		Title:       title,
		Markdown:    helpTipCopy(locale, "ShortcutCardSummary"),
		TriggerSize: 26,
		Width:       272,
		KeepFocus:   true,

		DisabledFunc:     disabled,
		ReduceMotionFunc: reduced,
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
	locale := c.Locale()
	helpOpts := buildPathShortcutHelpOptions(locale, d.Disabled.Get, d.ReduceMotion.Get)

	if compact {
		card := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(300))
		card.Style(theme.Style(func(t *theme.Tokens) style.Attr { return t.PanelStyle() }))
		card.Children(func() {
			helptip.RenderContent(helpOpts)
		})
		return
	}

	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(560), style.Gap(14)).Children(func() {
		// Interactive panel header demonstrating the top-right '?' button.
		headerCard := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Overflow(style.Clip))
		headerCard.Style(theme.Style(func(t *theme.Tokens) style.Attr { return t.PanelStyle() }))
		headerCard.Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(10, 14), style.Align(style.Center), style.Gap(8), style.BorderColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Border.Hairline })), style.BorderWidth(0, 0, 1, 0)).Children(func() {
				ui.Icon(icons.FolderOpen()).Style(style.Width(15), style.Height(15), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Muted })), style.NoShrink(true)).AccessHidden(true)

				ui.Text(helpTipCopy(locale, "PanelHeaderTitle")).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Label) }), style.FontWeight(600), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Primary })), style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))

				helptip.HelpTip(helpOpts)
			})
			ui.Row().Style(style.Width(style.Fill), style.Padding(12, 14), style.Align(style.Center)).Children(func() {
				ui.Text(helpTipCopy(locale, "PanelHeaderHint")).Style(cardCaption(), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Muted })))
			})
		})

		// Optional inline card anatomy preview using helptip.RenderContent directly.

		ui.Show(d.ShowInline.Get, func() {
			specimen := ui.Column().Style(style.Width(280), style.MaxWidth(style.Percent(100)), style.Overflow(style.Clip))
			specimen.Style(theme.Style(func(t *theme.Tokens) style.Attr { return t.PanelStyle() }))
			specimen.Children(func() {
				helptip.RenderContent(helpOpts)
			})
		})
	})
}

func renderHelpTipSectionsShowcase(d *helpTipSectionsDemo, compact bool) {
	d.seed()
	c := ui.Current()
	locale := c.Locale()

	renderLegend := func() {
		legendTok := theme.TokensOf()
		items := []struct {
			dot   func() style.Color
			label string
		}{
			{func() style.Color { return legendTok.Get().Status.Success.Mark }, helpTipCopy(locale, "LegendSynced")},
			{func() style.Color { return legendTok.Get().Status.Warning.Mark }, helpTipCopy(locale, "LegendStale")},
			{func() style.Color { return legendTok.Get().Status.Danger.Mark }, helpTipCopy(locale, "LegendDenied")},
		}
		ui.Column().Style(style.Width(style.Fill), style.Gap(5)).Children(func() {
			for _, it := range items {
				ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(7)).Children(func() {
					ui.Box().Style(style.Width(7), style.Height(7), style.Radius(theme.RadiusPill), style.Background(it.dot), style.NoShrink(true)).AccessHidden(true)

					ui.Text(it.label).Style(cardCaption(), style.TextColor(func() style.Color { return legendTok.Get().Text.Secondary }), style.Grow(1), style.MinWidth(0))
				})
			}
		})
	}

	if compact {
		card := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(300), style.Padding(12), style.Gap(8))
		card.Style(theme.Style(func(t *theme.Tokens) style.Attr { return t.PanelStyle() }))
		card.Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
				ui.Text(helpTipCopy(locale, "LegendCardTitle")).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Label) }), style.FontWeight(600), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Primary })))

				helptip.HelpTip(helptip.Options{
					Variant:  helptip.VariantInfo,
					Title:    helpTipCopy(locale, "LegendCardTitle"),
					Markdown: helpTipCopy(locale, "LegendSummary"),
					Sections: []helptip.Section{{Heading: helpTipCopy(locale, "LegendHeading"), Body: renderLegend}},
				})
			})
		})
		return
	}

	card := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(540), style.Padding(16), style.Gap(12))
	card.Style(theme.Style(func(t *theme.Tokens) style.Attr { return t.PanelStyle() }))
	card.Children(func() {
		ui.Text(helpTipCopy(locale, "SectionsIntro")).Style(cardCaption(), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Muted })))

		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.Gap(16)).Children(func() {
			// Sibling 1: Click popover with Markdown + custom status legend + action.
			ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
				ui.Text(helpTipCopy(locale, "LegendCardTitle")).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Label) }), style.FontWeight(600), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Primary })))

				helptip.HelpTip(helptip.Options{
					Variant:   helptip.VariantInfo,
					Placement: helptip.PlacementBelowStart,
					Label:     helpTipCopy(locale, "LegendCardTitle"),
					Tooltip:   helpTipCopy(locale, "LegendCardTitle"),
					Title:     helpTipCopy(locale, "LegendCardTitle"),
					Markdown:  helpTipCopy(locale, "LegendSummary"),
					Width:     280,

					DisabledFunc:     d.Disabled.Get,
					ReduceMotionFunc: d.ReduceMotion.Get,
					Sections: []helptip.Section{
						{Heading: helpTipCopy(locale, "LegendHeading"), Body: renderLegend},
						{Heading: helpTipCopy(locale, "LegendTipsHeading"), Markdown: helpTipCopy(locale, "LegendTipsMarkdown")},
					},
					Footer: &helptip.Action{
						Label: helpTipCopy(locale, "RefreshCheckAction"),
						OnClick: func() {
							d.Receipt.Set(helpTipCopy(locale, "RefreshCheckReceipt"))
						},
					},
				})
			})

			// Sibling 2: Hover-triggered read-only help card sharing Scope.
			ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
				ui.Text(helpTipCopy(locale, "HoverSiblingTitle")).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Label) }), style.FontWeight(600), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Primary })))

				helptip.HelpTip(helptip.Options{
					Variant:   helptip.VariantHelp,
					Trigger:   helptip.TriggerHover,
					Placement: helptip.PlacementBelowStart,
					Label:     helpTipCopy(locale, "HoverSiblingTitle"),
					Title:     helpTipCopy(locale, "HoverSiblingTitle"),
					Markdown:  helpTipCopy(locale, "HoverSiblingMarkdown"),
					Scope:     &d.HoverScope,

					DisabledFunc:     d.Disabled.Get,
					ReduceMotionFunc: d.ReduceMotion.Get,
				})
			})

			// Sibling 3: Second hover-triggered card sharing the same Scope for instant handoff.
			ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
				ui.Text(helpTipCopy(locale, "HoverSibling2Title")).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Label) }), style.FontWeight(600), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Primary })))

				helptip.HelpTip(helptip.Options{
					Variant:   helptip.VariantInfo,
					Trigger:   helptip.TriggerHover,
					Placement: helptip.PlacementBelowStart,
					Label:     helpTipCopy(locale, "HoverSibling2Title"),
					Title:     helpTipCopy(locale, "HoverSibling2Title"),
					Markdown:  helpTipCopy(locale, "HoverSibling2Markdown"),
					Scope:     &d.HoverScope,

					DisabledFunc:     d.Disabled.Get,
					ReduceMotionFunc: d.ReduceMotion.Get,
				})
			})
		})

		ui.Show(func() bool { return d.Receipt.Get() != "" }, func() {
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
		code := `// Import the helptip package.

helptip.HelpTip(helptip.Options{
    Disabled: %t, ReduceMotion: %t,
    Variant:  helptip.VariantHelp,
    Trigger: helptip.%s, Placement: helptip.%s,
    Title:    "Workspace Quota",
    Markdown: "Tracks **active runs** and ` + "`cache`" + ` layers.\n\n- Resets daily at 00:00 UTC\n- Paused jobs do not consume quota",
    Footer:   &helptip.Action{Label: "View quota policy", OnClick: openRules},
})`
		return documentDetail{
			Stages: []documentStage{{
				ID:      "usage",
				Title:   helpTipCopy(s.locale, "BasicSectionTitle"),
				Preview: func(_ float32) { renderHelpTipBasicShowcase(d, false) },
				Settings: func() {
					c := ui.Current()
					locale := c.Locale()
					ui.Column().Style(style.Gap(10)).Children(func() {
						ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(12)).Children(func() {
							ui.Text(helpTipCopy(locale, "SettingTrigger")).Style(cardCaption(), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Muted })))

							segmented.Segmented(d.TriggerKey, []segmented.SegmentOption{
								{ID: "click", Label: helpTipCopy(locale, "TriggerClick")},
								{ID: "hover", Label: helpTipCopy(locale, "TriggerHover")},
							}, segmented.Options{Label: helpTipCopy(locale, "SettingTrigger"), Size: button.Small})
						})
						ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(12)).Children(func() {
							ui.Text(helpTipCopy(locale, "SettingPlacement")).Style(cardCaption(), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Muted })))

							segmented.Segmented(d.PlacementKey, []segmented.SegmentOption{
								{ID: "below-end", Label: helpTipCopy(locale, "PlaceBelowEnd")},
								{ID: "below-start", Label: helpTipCopy(locale, "PlaceBelowStart")},
								{ID: "above-end", Label: helpTipCopy(locale, "PlaceAboveEnd")},
							}, segmented.Options{Label: helpTipCopy(locale, "SettingPlacement"), Size: button.Small})
						})
						ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
							checkbox.Checkbox(d.Disabled, checkbox.Options{Label: helpTipCopy(locale, "OptDisabled")})
							checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: helpTipCopy(locale, "OptReduceMotion")})
						})
					})
				},
			}},
			BuildCode: func() string {
				trigger := "TriggerClick"
				if d.triggerMode() == helptip.TriggerHover {
					trigger = "TriggerHover"
				}
				placement := "PlacementBelowEnd"
				switch d.placement() {
				case helptip.PlacementBelowStart:
					placement = "PlacementBelowStart"
				case helptip.PlacementAboveEnd:
					placement = "PlacementAboveEnd"
				}
				return fmt.Sprintf(code, d.Disabled.Get(), d.ReduceMotion.Get(), trigger, placement)
			},
		}
	case 1:
		d := &s.HelpTips.ShortcutsForm
		if s.Browser.ModuleStageOnly {
			d = &s.HelpTips.ShortcutsModule
		}
		d.seed()
		code := `// Import the helptip package.

options := helptip.Options{
    Disabled: %t, ReduceMotion: %t,
    Variant:   helptip.VariantHelp,
    Placement: helptip.PlacementBelowEnd,
    KeepFocus: true,
    Title:     "Navigation & Shortcuts",
    Markdown:  "Filter live or drill straight in. **Left and Right arrows** stay with the text cursor.",
    Sections: []helptip.Section{
        {
            Heading: "Navigation",
            Shortcuts: []helptip.ShortcutItem{
                {Label: "Move selection", Keys: []string{"↑", "↓"}},
                {Label: "Open folder", Keys: []string{"Tab", "/"}},
                {Label: "Go to parent", Keys: []string{"⌫"}},
            },
        },
        {
            Heading: "Selection & Tips",
            Shortcuts: []helptip.ShortcutItem{
                {Label: "Confirm target", Keys: []string{"↵"}},
                {Label: "Reveal dotfiles", Note: "Type leading ` + "`.`" + `"},
                {Label: "Close / Cancel", Keys: []string{"Esc"}},
            },
        },
    },
}
helptip.HelpTip(options)`
		return documentDetail{
			Stages: []documentStage{{
				ID:      "usage",
				Title:   helpTipCopy(s.locale, "ShortcutsSectionTitle"),
				Preview: func(_ float32) { renderHelpTipShortcutsShowcase(d, false) },
				Settings: func() {
					c := ui.Current()
					locale := c.Locale()
					ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
						checkbox.Checkbox(d.ShowInline, checkbox.Options{Label: helpTipCopy(locale, "OptShowInline")})
						checkbox.Checkbox(d.Disabled, checkbox.Options{Label: helpTipCopy(locale, "OptDisabled")})
						checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: helpTipCopy(locale, "OptReduceMotion")})
					})
				},
			}},
			BuildCode: func() string {
				out := fmt.Sprintf(code, d.Disabled.Get(), d.ReduceMotion.Get())
				if d.ShowInline.Get() {
					out += "\nhelptip.RenderContent(options)"
				}
				return out
			},
		}
	default:
		d := &s.HelpTips.SectionsForm
		if s.Browser.ModuleStageOnly {
			d = &s.HelpTips.SectionsModule
		}
		d.seed()
		code := `// Import the helptip package.

helptip.HelpTip(helptip.Options{
    Disabled: %t, ReduceMotion: %t,
    Variant:  helptip.VariantInfo,
    Title:    "Directory Sync Status",
    Markdown: "Entries reflect the latest confirmed snapshot from the host.",
    Sections: []helptip.Section{
        {Heading: "Status Legend", Body: renderStatusLegend},
        {Heading: "Concurrency Notes", Markdown: "- Older ` + "`RequestID`" + ` replies are discarded automatically"},
    },
})`
		return documentDetail{
			Stages: []documentStage{{
				ID:      "usage",
				Title:   helpTipCopy(s.locale, "SectionsSectionTitle"),
				Preview: func(_ float32) { renderHelpTipSectionsShowcase(d, false) },
				Settings: func() {
					c := ui.Current()
					locale := c.Locale()
					ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
						checkbox.Checkbox(d.Disabled, checkbox.Options{Label: helpTipCopy(locale, "OptDisabled")})
						checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: helpTipCopy(locale, "OptReduceMotion")})
					})
				},
			}},
			BuildCode: func() string { return fmt.Sprintf(code, d.Disabled.Get(), d.ReduceMotion.Get()) },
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
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.helpTipSections(index), d.ContentWidth)
		},
	}
}
