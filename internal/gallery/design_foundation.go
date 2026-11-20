package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	uimarkdown "github.com/mira-lake/mila-ui/ui/markdown"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

func foundationCopy(locale, key string) string { return galleryText(locale, "foundation"+key) }

func (s *State) designFoundationSections() []documentSection {
	return []documentSection{
		{ID: "colors", Title: foundationCopy(s.locale, "Colors"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, foundationCopy(c.Locale(), "ColorMeaning")).FontSize(uitheme.FontBody).LineHeight(1.6)
			s.documentExample(c, documentExampleOptions{ID: "foundation-colors", Label: foundationCopy(c.Locale(), "Colors"), Code: "palette, theme := theme.PaletteFor(c.Theme()), c.Theme()\nfor _, color := range []ui.Color{\n    palette.Brand, theme.Accent,\n    theme.Danger, theme.Success, theme.Warning,\n} {\n    ui.Box(c).Size(44, 24).Radius(theme.Radius).Background(color)\n}", Preview: func() {
				palette, theme := uitheme.PaletteFor(c.Theme()), c.Theme()
				ui.Row(c).Wrap().Gap(uitheme.SpaceSection).Children(func() {
					for _, item := range []struct {
						key   string
						color ui.Color
					}{{"Brand", palette.Brand}, {"Accent", theme.Accent}, {"Danger", theme.Danger}, {"Success", theme.Success}, {"Warning", theme.Warning}} {
						c.Key(item.key)
						ui.Column(c).Gap(uitheme.SpaceInline).Children(func() {
							ui.Box(c).Size(44, 24).Radius(theme.Radius).Background(item.color)
							ui.Text(c, foundationCopy(c.Locale(), item.key)).FontSize(uitheme.FontCaption).TextColor(palette.Secondary)
						})
					}
				})
			}})
		}},
		{ID: "emphasis", Title: foundationCopy(s.locale, "Emphasis"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, foundationCopy(c.Locale(), "EmphasisMeaning")).FontSize(uitheme.FontBody).LineHeight(1.6)
			s.documentExample(c, documentExampleOptions{ID: "foundation-emphasis", Label: foundationCopy(c.Locale(), "Emphasis"), Code: foundationEmphasisCode, Preview: func() {
				ui.Row(c).Wrap().Gap(uitheme.SpaceSection).Children(func() {
					for _, item := range []struct {
						key     string
						variant button.Variant
					}{{"MainAction", button.Primary}, {"RegularAction", button.Neutral}, {"QuietAction", button.Quiet}, {"RiskAction", button.Danger}} {
						c.Key(item.key)
						ui.Column(c).Gap(uitheme.SpaceInline).AlignItems(ui.Start).Children(func() {
							ui.Text(c, foundationCopy(c.Locale(), item.key+"Role")).FontSize(uitheme.FontCaption).TextColor(c.Theme().TextMuted)
							button.Button(c, foundationCopy(c.Locale(), item.key), button.ButtonOptions{Style: button.ButtonStyle{Variant: item.variant}})
						})
					}
				})
			}})
		}},
		{ID: "states", Title: foundationCopy(s.locale, "States"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, foundationCopy(c.Locale(), "StatesMeaning")).FontSize(uitheme.FontBody).LineHeight(1.6)
			s.documentExample(c, documentExampleOptions{ID: "foundation-states", Label: foundationCopy(c.Locale(), "States"), Code: foundationStatesCode, Preview: func() {
				ui.Column(c).FillWidth().Gap(16).Children(func() {
					button.ActionGroup(c).Gap(12).Children(func() {
						c.Key("ready")
						button.Button(c, foundationCopy(c.Locale(), "Ready"), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Primary}})
						c.Key("busy")
						button.LoadingButton(c, foundationCopy(c.Locale(), "Busy"), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Primary, Busy: true, ReduceMotion: true}})
						c.Key("disabled")
						button.Button(c, foundationCopy(c.Locale(), "Unavailable"), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Primary, Disabled: true}})
					})
					owner := ui.Column(c).FillWidth().Gap(uitheme.SpaceInline)
					selected := ui.Local(owner, "foundation-selected", func() bool { return true })
					owner.Children(func() {
						button.ToggleButton(c, selected, foundationCopy(c.Locale(), "Selected"), button.ButtonOptions{Icon: icons.Zap()}).AlignSelf(ui.Start)
						ui.Text(c, foundationCopy(c.Locale(), "StatesHint")).FontSize(uitheme.FontCaption).TextColor(c.Theme().TextMuted).LineHeight(1.5)
					})
				})
			}})
		}},
		{ID: "composition", Title: foundationCopy(s.locale, "Composition"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, foundationCopy(c.Locale(), "CompositionMeaning")).FontSize(uitheme.FontBody).LineHeight(1.6)
			s.documentExample(c, documentExampleOptions{ID: "foundation-composition", Label: foundationCopy(c.Locale(), "Composition"), Code: foundationCompositionCode, Preview: func() {
				owner := ui.Column(c).FillWidth().Gap(16)
				d := ui.Local(owner, "foundation-toolbar", func() foundationToolbar { return foundationToolbar{Fast: true} })
				owner.Children(func() {
					ui.Text(c, foundationCopy(c.Locale(), "Workspace")).FontSize(uitheme.FontBody).FontWeight(600)
					button.ActionGroup(c).Gap(12).Children(func() {
						c.Key("mode")
						button.ModeButton(c, &d.Edit,
							button.ButtonMode{Label: foundationCopy(c.Locale(), "Review"), Icon: icons.Eye()},
							button.ButtonMode{Label: foundationCopy(c.Locale(), "Edit"), Icon: icons.Pencil()}, button.ButtonStyle{})
						c.Key("fast")
						button.ToggleButton(c, &d.Fast, foundationCopy(c.Locale(), "Fast"), button.ButtonOptions{Icon: icons.Zap()})
						c.Key("apply")
						button.Button(c, foundationCopy(c.Locale(), "Apply"), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Primary}, Icon: icons.Check()}).OnClick(func() { d.Applied = true })
					})
					key := "CompositionHint"
					if d.Applied {
						key = "ApplyFeedback"
					}
					ui.Text(c, foundationCopy(c.Locale(), key)).FontSize(uitheme.FontCaption).TextColor(c.Theme().TextMuted).LineHeight(1.5)
				})
			}})
		}},
		{ID: "type", Title: foundationCopy(s.locale, "Typography"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, foundationCopy(c.Locale(), "TypeMeaning")).FontSize(uitheme.FontBody).LineHeight(uitheme.LineHeightBody)
			s.documentExample(c, documentExampleOptions{ID: "foundation-type", Label: foundationCopy(c.Locale(), "Typography"), Code: foundationTypeCode, Preview: func() {
				palette := uitheme.PaletteFor(c.Theme())
				ui.Column(c).FillWidth().Gap(16).Children(func() {
					ui.Column(c).FillWidth().Gap(8).Children(func() {
						ui.Text(c, foundationCopy(c.Locale(), "UIRole")).FontSize(uitheme.FontCaption).TextColor(palette.Secondary).LineHeight(uitheme.LineHeightCaption)
						ui.Text(c, foundationCopy(c.Locale(), "TitleSample")).FontSize(uitheme.FontTitle).FontWeight(600).LineHeight(uitheme.LineHeightHeading)
					})
					ui.Column(c).FillWidth().Gap(8).Children(func() {
						ui.Text(c, foundationCopy(c.Locale(), "SectionSample")).FontSize(uitheme.FontSection).FontWeight(600).LineHeight(uitheme.LineHeightHeading)
						ui.Column(c).FillWidth().Gap(4).Children(func() {
							ui.Text(c, foundationCopy(c.Locale(), "BodySample")).FontSize(uitheme.FontBody).LineHeight(uitheme.LineHeightBody)
							ui.Text(c, foundationCopy(c.Locale(), "SecondarySample")).FontSize(uitheme.FontBody).TextColor(palette.Secondary).LineHeight(uitheme.LineHeightBody)
						})
					})
					ui.Column(c).FillWidth().Gap(4).Children(func() {
						ui.Text(c, foundationCopy(c.Locale(), "MetadataSample")).FontSize(uitheme.FontCaption).TextColor(palette.Tertiary).LineHeight(uitheme.LineHeightCaption)
						ui.Text(c, foundationCopy(c.Locale(), "DisabledSample")).FontSize(uitheme.FontCaption).TextColor(palette.Muted).LineHeight(uitheme.LineHeightCaption)
						ui.Text(c, foundationCopy(c.Locale(), "SpacingSample")).FontSize(uitheme.FontCaption).TextColor(palette.Secondary).LineHeight(uitheme.LineHeightCaption)
					})
				})
			}})
		}},
		{ID: "reading-type", Title: foundationCopy(s.locale, "ReadingTypography"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, foundationCopy(c.Locale(), "ReadingMeaning")).FontSize(uitheme.FontBody).LineHeight(uitheme.LineHeightBody)
			available := width - 2
			if !s.Browser.ModuleStageOnly {
				available -= 2 * documentExampleInset
			}
			s.documentExample(c, documentExampleOptions{ID: "foundation-reading", Label: foundationCopy(c.Locale(), "ReadingTypography"), Code: foundationReadingCode, Preview: func() {
				owner := ui.Column(c).Width(min(float32(760), max(float32(0), available))).MinWidth(0).AlignSelf(ui.Center).
					Padding(20).Background(c.Theme().Background).Radius(8)
				reader := ui.Local(owner, "foundation-reading", func() uimarkdown.MarkdownState { return uimarkdown.MarkdownState{} })
				owner.Children(func() {
					uimarkdown.MarkdownReader(c, reader, foundationCopy(c.Locale(), "ReadingSource"), uimarkdown.MarkdownReaderOptions{BodySize: uitheme.FontReading, HideHeader: true})
				})
			}})
		}},
		{ID: "sizes", Title: foundationCopy(s.locale, "Sizes"), Body: func(c *ui.Context, width float32) {
			owner := ui.Column(c).FillWidth()
			last := ui.Local(owner, "size-sample", func() string { return "" })
			owner.Children(func() {
				s.documentExample(c, documentExampleOptions{ID: "foundation-sizes", Label: foundationCopy(c.Locale(), "Sizes"), Code: "for _, size := range []button.Size{button.Small, button.Medium, button.Large} {\n    button.Button(c, label, button.ButtonOptions{Style: button.ButtonStyle{Size: size}})\n}", Preview: func() {
					button.ActionGroup(c).Children(func() {
						for _, item := range []struct {
							size button.Size
							key  string
						}{{button.Small, "Small"}, {button.Medium, "Medium"}, {button.Large, "Large"}} {
							label := foundationCopy(c.Locale(), item.key)
							c.Key(item.key)
							button.Button(c, label, button.ButtonOptions{Style: button.ButtonStyle{Size: item.size}}).OnClick(func() { *last = label })
						}
					})
				}, Feedback: func() {
					if *last != "" {
						ui.Text(c, *last).FontSize(uitheme.FontCaption).TextColor(c.Theme().TextMuted)
					}
				}})
			})
		}},
	}
}

type foundationToolbar struct {
	Fast, Edit, Applied bool
}

const foundationTypeCode = `ui.Column(c).FillWidth().Gap(16).Children(func() {
    ui.Column(c).FillWidth().Gap(8).Children(func() {
        ui.Text(c, role).FontSize(theme.FontCaption).
            LineHeight(theme.LineHeightCaption)
        ui.Text(c, title).FontSize(theme.FontTitle).FontWeight(600).
            LineHeight(theme.LineHeightHeading)
    })
    ui.Column(c).FillWidth().Gap(8).Children(func() {
        ui.Text(c, section).FontSize(theme.FontSection).FontWeight(600).
            LineHeight(theme.LineHeightHeading)
        ui.Column(c).FillWidth().Gap(4).Children(func() {
            ui.Text(c, body).FontSize(theme.FontBody).LineHeight(theme.LineHeightBody)
            ui.Text(c, help).FontSize(theme.FontBody).LineHeight(theme.LineHeightBody)
        })
    })
    // Supporting metadata forms a separate group, not another heading level.
    ui.Text(c, metadata).FontSize(theme.FontCaption).LineHeight(theme.LineHeightCaption)
})`

const foundationReadingCode = `// Retain one reader per original document/window, outside View.
// The host bounds its surface to the available width, up to 760 DIP,
// and supplies 20 DIP inner padding, as in the Markdown gallery.
markdown.MarkdownReader(c.Key("reading"), &reader, source,
    markdown.MarkdownReaderOptions{BodySize: theme.FontReading, HideHeader: true},
)
// Body 16 / line height 1.7; the heading and spacing ratios scale together.
// Omit BodySize for the compact 14 DIP reader baseline.`

const foundationEmphasisCode = `for _, action := range []struct {
    label string
    variant button.Variant
}{
    {"Apply", button.Primary},
    {"Save draft", button.Neutral},
    {"More", button.Quiet},
    {"Delete", button.Danger},
} {
    c.Key(action.label)
    button.Button(c, action.label, button.ButtonOptions{
        Style: button.ButtonStyle{Variant: action.variant},
    })
}`

const foundationStatesCode = `button.Button(c, "Ready", button.ButtonOptions{
    Style: button.ButtonStyle{Variant: button.Primary},
})
button.LoadingButton(c, "Processing", button.ButtonOptions{
    Style: button.ButtonStyle{
        Variant: button.Primary, Busy: true, ReduceMotion: true,
    },
})
button.Button(c, "Unavailable", button.ButtonOptions{
    Style: button.ButtonStyle{Variant: button.Primary, Disabled: true},
})
// selected belongs to the caller; it starts true in this example.
button.ToggleButton(c, &selected, "Fast mode", button.ButtonOptions{
    Icon: icons.Zap(),
})`

const foundationCompositionCode = `// Keep fast, edit and applied on the caller's model. Start fast = true.
button.ActionGroup(c).Gap(12).Children(func() {
    c.Key("mode")
    button.ModeButton(c, &edit,
        button.ButtonMode{Label: "Review", Icon: icons.Eye()},
        button.ButtonMode{Label: "Edit", Icon: icons.Pencil()},
        button.ButtonStyle{},
    )
    c.Key("fast")
    button.ToggleButton(c, &fast, "Fast", button.ButtonOptions{Icon: icons.Zap()})
    c.Key("apply")
    button.Button(c, "Apply changes", button.ButtonOptions{
        Style: button.ButtonStyle{Variant: button.Primary}, Icon: icons.Check(),
    }).OnClick(func() { applied = true }) // Demo click receipt, not a saved result.
})`
