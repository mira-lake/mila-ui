package gallery

import (
	"strings"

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
	TriggerKey   string
	PlacementKey string
	Disabled     bool
	ReduceMotion bool
	Receipt      string
	HoverScope   hovercard.Scope
}

func (d *helpTipBasicDemo) seed() {
	if d.TriggerKey == "" {
		d.TriggerKey = "click"
	}
	if d.PlacementKey == "" {
		d.PlacementKey = "below-start"
	}
}

func (d *helpTipBasicDemo) triggerMode() helptip.TriggerMode {
	if d.TriggerKey == "hover" {
		return helptip.TriggerHover
	}
	return helptip.TriggerClick
}

func (d *helpTipBasicDemo) placement() helptip.Placement {
	switch d.PlacementKey {
	case "below-start":
		return helptip.PlacementBelowStart
	case "above-end":
		return helptip.PlacementAboveEnd
	default:
		return helptip.PlacementBelowEnd
	}
}

type helpTipShortcutsDemo struct {
	ShowInline   bool
	Disabled     bool
	ReduceMotion bool
	Seeded       bool
}

func (d *helpTipShortcutsDemo) seed() {
	if !d.Seeded {
		d.Seeded = true
		d.ShowInline = true
	}
}

type helpTipSectionsDemo struct {
	HoverScope   hovercard.Scope
	Disabled     bool
	ReduceMotion bool
	Receipt      string
}

func helpTipCopy(language, key string) string { return galleryText(language, "helpTip"+key) }

func renderHelpTipBasicShowcase(c *ui.Context, d *helpTipBasicDemo, appearance *theme.Appearance, compact bool) {
	d.seed()
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())

	if compact {
		card := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(300).Padding(12).Gap(8)
		tok.ApplyPanel(card)
		card.Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(6).Children(func() {
				ui.Text(c, helpTipCopy(locale, "FieldQuota")).FontSize(theme.FontLabel).FontWeight(600).TextColor(tok.Text.Primary)
				c.Key("ht-preview-help")
				helptip.HelpTip(c, helptip.Options{
					Variant:    helptip.VariantHelp,
					Title:      helpTipCopy(locale, "QuotaHelpTitle"),
					Markdown:   helpTipCopy(locale, "QuotaHelpMarkdown"),
					Appearance: appearance,
				})
			})
			ui.Text(c, helpTipCopy(locale, "PreviewCaption")).FontSize(theme.FontCaption).TextColor(tok.Text.Muted)
		})
		return
	}

	card := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(520).Padding(16).Gap(14)
	tok.ApplyPanel(card)
	card.Children(func() {
		// Row 1: Field label + circled '?' HelpTip with Markdown bullets + footer action.
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(10).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
					ui.Text(c, helpTipCopy(locale, "FieldQuota")).FontSize(theme.FontLabel).FontWeight(600).TextColor(tok.Text.Primary)
					c.Key("ht-quota")
					helptip.HelpTip(c, helptip.Options{
						Variant:      helptip.VariantHelp,
						Trigger:      d.triggerMode(),
						Placement:    d.placement(),
						Label:        helpTipCopy(locale, "QuotaHelpTitle"),
						Tooltip:      helpTipCopy(locale, "QuotaHelpTitle"),
						Title:        helpTipCopy(locale, "QuotaHelpTitle"),
						Markdown:     helpTipCopy(locale, "QuotaHelpMarkdown"),
						Scope:        &d.HoverScope,
						Appearance:   appearance,
						Disabled:     d.Disabled,
						ReduceMotion: d.ReduceMotion,
						Footer: &helptip.Action{
							Label: helpTipCopy(locale, "OpenPolicyAction"),
							OnClick: func() {
								d.Receipt = helpTipCopy(locale, "PolicyReceipt")
							},
						},
					})
				})
				ui.Text(c, helpTipCopy(locale, "FieldQuotaDesc")).FontSize(theme.FontCaption).TextColor(tok.Text.Muted)
			})
			ui.Text(c, "72%").Font("monospace").FontSize(theme.FontLabel).FontWeight(600).TextColor(tok.Text.Primary).Shrink(0)
		})

		ui.Box(c).FillWidth().Height(1).Background(tok.Border.Hairline).AccessHidden(true)

		// Row 2: Field label + circled 'i' InfoTip with Markdown rules & inline code.
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(10).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
					ui.Text(c, helpTipCopy(locale, "FieldCreatePolicy")).FontSize(theme.FontLabel).FontWeight(600).TextColor(tok.Text.Primary)
					c.Key("ht-policy")
					helptip.HelpTip(c, helptip.Options{
						Variant:      helptip.VariantInfo,
						Trigger:      d.triggerMode(),
						Placement:    d.placement(),
						Label:        helpTipCopy(locale, "PolicyInfoTitle"),
						Tooltip:      helpTipCopy(locale, "PolicyInfoTitle"),
						Title:        helpTipCopy(locale, "PolicyInfoTitle"),
						Markdown:     helpTipCopy(locale, "PolicyInfoMarkdown"),
						Scope:        &d.HoverScope,
						Appearance:   appearance,
						Disabled:     d.Disabled,
						ReduceMotion: d.ReduceMotion,
					})
				})
				ui.Text(c, helpTipCopy(locale, "FieldCreatePolicyDesc")).FontSize(theme.FontCaption).TextColor(tok.Text.Muted)
			})
			ui.Text(c, "CreateExplicit").Font("monospace").FontSize(theme.FontCaption).TextColor(tok.Text.Secondary).Shrink(0)
		})

		if d.Receipt != "" {
			ui.Text(c, d.Receipt).Role(ui.RoleStatus).FontSize(theme.FontCaption).TextColor(tok.Selection.Mark)
		}
	})
}

func buildPathShortcutHelpOptions(locale string, appearance *theme.Appearance, disabled, reduced bool) helptip.Options {
	title := helpTipCopy(locale, "ShortcutCardTitle")
	return helptip.Options{
		Variant:      helptip.VariantHelp,
		Placement:    helptip.PlacementBelowEnd,
		Label:        title,
		Tooltip:      title,
		Title:        title,
		Markdown:     helpTipCopy(locale, "ShortcutCardSummary"),
		TriggerSize:  26,
		Width:        272,
		KeepFocus:    true,
		Appearance:   appearance,
		Disabled:     disabled,
		ReduceMotion: reduced,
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

func renderHelpTipShortcutsShowcase(c *ui.Context, d *helpTipShortcutsDemo, appearance *theme.Appearance, compact bool) {
	d.seed()
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())
	helpOpts := buildPathShortcutHelpOptions(locale, appearance, d.Disabled, d.ReduceMotion)

	if compact {
		card := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(300)
		tok.ApplyPanel(card)
		card.Children(func() {
			helptip.RenderContent(c, helpOpts)
		})
		return
	}

	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(560).Gap(14).Children(func() {
		// Interactive panel header demonstrating the top-right '?' button.
		headerCard := ui.Column(c).FillWidth().MinWidth(0).Clip()
		tok.ApplyPanel(headerCard)
		headerCard.Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).Padding(10, 14).AlignItems(ui.Center).Gap(8).
				BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline).Children(func() {
				ui.Icon(c, icons.FolderOpen()).Size(15, 15).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
				ui.Text(c, helpTipCopy(locale, "PanelHeaderTitle")).FontSize(theme.FontLabel).FontWeight(600).
					TextColor(tok.Text.Primary).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
				c.Key("panel-help-btn")
				helptip.HelpTip(c, helpOpts)
			})
			ui.Row(c).FillWidth().Padding(12, 14).AlignItems(ui.Center).Children(func() {
				ui.Text(c, helpTipCopy(locale, "PanelHeaderHint")).FontSize(theme.FontCaption).TextColor(tok.Text.Muted)
			})
		})

		// Optional inline card anatomy preview using helptip.RenderContent directly.
		if d.ShowInline {
			specimen := ui.Column(c).Width(280).MaxWidthPercent(100).Clip()
			tok.ApplyPanel(specimen)
			specimen.Children(func() {
				c.Key("inline-shortcut-specimen")
				helptip.RenderContent(c, helpOpts)
			})
		}
	})
}

func renderHelpTipSectionsShowcase(c *ui.Context, d *helpTipSectionsDemo, appearance *theme.Appearance, compact bool) {
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())

	renderLegend := func() {
		items := []struct {
			dot   ui.Color
			label string
		}{
			{tok.Status.Success.Mark, helpTipCopy(locale, "LegendSynced")},
			{tok.Status.Warning.Mark, helpTipCopy(locale, "LegendStale")},
			{tok.Status.Danger.Mark, helpTipCopy(locale, "LegendDenied")},
		}
		ui.Column(c).FillWidth().Gap(5).Children(func() {
			for _, it := range items {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(7).Children(func() {
					ui.Box(c).Size(7, 7).Radius(theme.RadiusPill).Background(it.dot).Shrink(0).AccessHidden(true)
					ui.Text(c, it.label).FontSize(theme.FontCaption).TextColor(tok.Text.Secondary).Grow(1).MinWidth(0)
				})
			}
		})
	}

	if compact {
		card := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(300).Padding(12).Gap(8)
		tok.ApplyPanel(card)
		card.Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				ui.Text(c, helpTipCopy(locale, "LegendCardTitle")).FontSize(theme.FontLabel).FontWeight(600).TextColor(tok.Text.Primary)
				c.Key("sec-preview-tip")
				helptip.HelpTip(c, helptip.Options{
					Variant:    helptip.VariantInfo,
					Title:      helpTipCopy(locale, "LegendCardTitle"),
					Markdown:   helpTipCopy(locale, "LegendSummary"),
					Sections:   []helptip.Section{{Heading: helpTipCopy(locale, "LegendHeading"), Body: renderLegend}},
					Appearance: appearance,
				})
			})
		})
		return
	}

	card := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(540).Padding(16).Gap(12)
	tok.ApplyPanel(card)
	card.Children(func() {
		ui.Text(c, helpTipCopy(locale, "SectionsIntro")).FontSize(theme.FontCaption).TextColor(tok.Text.Muted)

		ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Gap(16).Children(func() {
			// Sibling 1: Click popover with Markdown + custom status legend + action.
			ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Text(c, helpTipCopy(locale, "LegendCardTitle")).FontSize(theme.FontLabel).FontWeight(600).TextColor(tok.Text.Primary)
				c.Key("ht-legend")
				helptip.HelpTip(c, helptip.Options{
					Variant:      helptip.VariantInfo,
					Placement:    helptip.PlacementBelowStart,
					Label:        helpTipCopy(locale, "LegendCardTitle"),
					Tooltip:      helpTipCopy(locale, "LegendCardTitle"),
					Title:        helpTipCopy(locale, "LegendCardTitle"),
					Markdown:     helpTipCopy(locale, "LegendSummary"),
					Width:        280,
					Appearance:   appearance,
					Disabled:     d.Disabled,
					ReduceMotion: d.ReduceMotion,
					Sections: []helptip.Section{
						{Heading: helpTipCopy(locale, "LegendHeading"), Body: renderLegend},
						{Heading: helpTipCopy(locale, "LegendTipsHeading"), Markdown: helpTipCopy(locale, "LegendTipsMarkdown")},
					},
					Footer: &helptip.Action{
						Label: helpTipCopy(locale, "RefreshCheckAction"),
						OnClick: func() {
							d.Receipt = helpTipCopy(locale, "RefreshCheckReceipt")
						},
					},
				})
			})

			// Sibling 2: Hover-triggered read-only help card sharing Scope.
			ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Text(c, helpTipCopy(locale, "HoverSiblingTitle")).FontSize(theme.FontLabel).FontWeight(600).TextColor(tok.Text.Primary)
				c.Key("ht-hover-1")
				helptip.HelpTip(c, helptip.Options{
					Variant:      helptip.VariantHelp,
					Trigger:      helptip.TriggerHover,
					Placement:    helptip.PlacementBelowStart,
					Label:        helpTipCopy(locale, "HoverSiblingTitle"),
					Title:        helpTipCopy(locale, "HoverSiblingTitle"),
					Markdown:     helpTipCopy(locale, "HoverSiblingMarkdown"),
					Scope:        &d.HoverScope,
					Appearance:   appearance,
					Disabled:     d.Disabled,
					ReduceMotion: d.ReduceMotion,
				})
			})

			// Sibling 3: Second hover-triggered card sharing the same Scope for instant handoff.
			ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Text(c, helpTipCopy(locale, "HoverSibling2Title")).FontSize(theme.FontLabel).FontWeight(600).TextColor(tok.Text.Primary)
				c.Key("ht-hover-2")
				helptip.HelpTip(c, helptip.Options{
					Variant:      helptip.VariantInfo,
					Trigger:      helptip.TriggerHover,
					Placement:    helptip.PlacementBelowStart,
					Label:        helpTipCopy(locale, "HoverSibling2Title"),
					Title:        helpTipCopy(locale, "HoverSibling2Title"),
					Markdown:     helpTipCopy(locale, "HoverSibling2Markdown"),
					Scope:        &d.HoverScope,
					Appearance:   appearance,
					Disabled:     d.Disabled,
					ReduceMotion: d.ReduceMotion,
				})
			})
		})

		if d.Receipt != "" {
			ui.Text(c, d.Receipt).Role(ui.RoleStatus).FontSize(theme.FontCaption).TextColor(tok.Selection.Mark)
		}
	})
}

func (s *State) helpTipSections(variant int) []documentSection {
	switch variant {
	case 0:
		d := &s.HelpTips.BasicForm
		if s.Browser.ModuleStageOnly {
			d = &s.HelpTips.BasicModule
		}
		d.seed()
		return []documentSection{
			{
				ID:    "usage",
				Title: helpTipCopy(s.locale, "BasicSectionTitle"),
				Body: func(c *ui.Context, _ float32) {
					locale := c.Locale()
					tok := theme.TokensFor(c.Theme())
					code := `// Imports: MyGo ui; Mila ui/helptip.
c.Key("quota-help")
helptip.HelpTip(c, helptip.Options{
    Variant:  helptip.VariantHelp,
    Title:    "Workspace Quota",
    Markdown: "Tracks **active runs** and ` + "`cache`" + ` layers.\n\n- Resets daily at 00:00 UTC\n- Paused jobs do not consume quota",
    Footer:   &helptip.Action{Label: "View quota policy", OnClick: openRules},
})`
					s.documentExample(c, documentExampleOptions{
						ID:      helpTipBasicID,
						Label:   helpTipCopy(locale, "BasicSectionTitle"),
						Code:    code,
						Preview: func() { renderHelpTipBasicShowcase(c, d, s.Appearance, false) },
						Settings: func() {
							ui.Column(c).Gap(10).Children(func() {
								ui.Row(c).Wrap().AlignItems(ui.Center).Gap(12).Children(func() {
									ui.Text(c, helpTipCopy(locale, "SettingTrigger")).FontSize(theme.FontCaption).TextColor(tok.Text.Muted)
									c.Key("ht-trigger")
									segmented.Segmented(c, &d.TriggerKey, []segmented.SegmentOption{
										{ID: "click", Label: helpTipCopy(locale, "TriggerClick")},
										{ID: "hover", Label: helpTipCopy(locale, "TriggerHover")},
									}, segmented.Options{Label: helpTipCopy(locale, "SettingTrigger"), Size: button.Small})
								})
								ui.Row(c).Wrap().AlignItems(ui.Center).Gap(12).Children(func() {
									ui.Text(c, helpTipCopy(locale, "SettingPlacement")).FontSize(theme.FontCaption).TextColor(tok.Text.Muted)
									c.Key("ht-placement")
									segmented.Segmented(c, &d.PlacementKey, []segmented.SegmentOption{
										{ID: "below-end", Label: helpTipCopy(locale, "PlaceBelowEnd")},
										{ID: "below-start", Label: helpTipCopy(locale, "PlaceBelowStart")},
										{ID: "above-end", Label: helpTipCopy(locale, "PlaceAboveEnd")},
									}, segmented.Options{Label: helpTipCopy(locale, "SettingPlacement"), Size: button.Small})
								})
								ui.Row(c).Wrap().Gap(16).Children(func() {
									checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: helpTipCopy(locale, "OptDisabled")})
									checkbox.Checkbox(c, &d.ReduceMotion, checkbox.Options{Label: helpTipCopy(locale, "OptReduceMotion")})
								})
							})
						},
					})
				},
			},
			{
				ID:    "contract",
				Title: helpTipCopy(s.locale, "ContractTitle"),
				Body: func(c *ui.Context, _ float32) {
					ui.Text(c, helpTipCopy(c.Locale(), "BasicContract")).FontSize(theme.FontBody).LineHeight(1.7)
				},
			},
		}
	case 1:
		d := &s.HelpTips.ShortcutsForm
		if s.Browser.ModuleStageOnly {
			d = &s.HelpTips.ShortcutsModule
		}
		d.seed()
		return []documentSection{
			{
				ID:    "usage",
				Title: helpTipCopy(s.locale, "ShortcutsSectionTitle"),
				Body: func(c *ui.Context, _ float32) {
					locale := c.Locale()
					code := `// Imports: MyGo ui; Mila ui/helptip.
c.Key("picker-help")
helptip.HelpTip(c, helptip.Options{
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
})`
					s.documentExample(c, documentExampleOptions{
						ID:      helpTipShortcutsID,
						Label:   helpTipCopy(locale, "ShortcutsSectionTitle"),
						Code:    code,
						Preview: func() { renderHelpTipShortcutsShowcase(c, d, s.Appearance, false) },
						Settings: func() {
							ui.Row(c).Wrap().Gap(16).Children(func() {
								checkbox.Checkbox(c, &d.ShowInline, checkbox.Options{Label: helpTipCopy(locale, "OptShowInline")})
								checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: helpTipCopy(locale, "OptDisabled")})
								checkbox.Checkbox(c, &d.ReduceMotion, checkbox.Options{Label: helpTipCopy(locale, "OptReduceMotion")})
							})
						},
					})
				},
			},
			{
				ID:    "contract",
				Title: helpTipCopy(s.locale, "ContractTitle"),
				Body: func(c *ui.Context, _ float32) {
					ui.Text(c, helpTipCopy(c.Locale(), "ShortcutsContract")).FontSize(theme.FontBody).LineHeight(1.7)
				},
			},
		}
	default:
		d := &s.HelpTips.SectionsForm
		if s.Browser.ModuleStageOnly {
			d = &s.HelpTips.SectionsModule
		}
		return []documentSection{
			{
				ID:    "usage",
				Title: helpTipCopy(s.locale, "SectionsSectionTitle"),
				Body: func(c *ui.Context, _ float32) {
					locale := c.Locale()
					code := `// Imports: MyGo ui; Mila ui/helptip.
c.Key("status-legend")
helptip.HelpTip(c, helptip.Options{
    Variant:  helptip.VariantInfo,
    Title:    "Directory Sync Status",
    Markdown: "Entries reflect the latest confirmed snapshot from the host.",
    Sections: []helptip.Section{
        {Heading: "Status Legend", Body: renderStatusLegend},
        {Heading: "Concurrency Notes", Markdown: "- Older ` + "`RequestID`" + ` replies are discarded automatically"},
    },
})`
					s.documentExample(c, documentExampleOptions{
						ID:      helpTipSectionsID,
						Label:   helpTipCopy(locale, "SectionsSectionTitle"),
						Code:    code,
						Preview: func() { renderHelpTipSectionsShowcase(c, d, s.Appearance, false) },
						Settings: func() {
							ui.Row(c).Wrap().Gap(16).Children(func() {
								checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: helpTipCopy(locale, "OptDisabled")})
								checkbox.Checkbox(c, &d.ReduceMotion, checkbox.Options{Label: helpTipCopy(locale, "OptReduceMotion")})
							})
						},
					})
				},
			},
			{
				ID:    "contract",
				Title: helpTipCopy(s.locale, "ContractTitle"),
				Body: func(c *ui.Context, _ float32) {
					ui.Text(c, helpTipCopy(c.Locale(), "SectionsContract")).FontSize(theme.FontBody).LineHeight(1.7)
				},
			},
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
		sourceFile:       "help_tip.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.helpTipSections(index) },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.helpTipSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
