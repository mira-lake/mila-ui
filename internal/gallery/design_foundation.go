package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

func foundationCopy(locale, key string) string { return galleryText(locale, "foundation"+key) }

func (s *State) designFoundationSections() []documentSection {
	return []documentSection{
		{ID: "colors", Title: foundationCopy(s.locale, "Colors"), Body: func(c *ui.Context, width float32) {
			s.documentExample(c, documentExampleOptions{ID: "foundation-colors", Label: foundationCopy(c.Locale(), "Colors"), Code: "palette, theme := mila.Colors(dark), c.Theme()\nfor _, color := range []ui.Color{\n    palette.Brand, theme.Accent,\n    theme.Danger, theme.Success, theme.Warning,\n} {\n    ui.Box(c).Size(44, 24).Radius(theme.Radius).Background(color)\n}", Preview: func() {
				palette, theme := mila.Colors(s.Dark), c.Theme()
				ui.Row(c).Wrap().Gap(mila.SpaceSection).Children(func() {
					for _, item := range []struct {
						key   string
						color ui.Color
					}{{"Brand", palette.Brand}, {"Accent", theme.Accent}, {"Danger", theme.Danger}, {"Success", theme.Success}, {"Warning", theme.Warning}} {
						c.Key(item.key)
						ui.Column(c).Gap(mila.SpaceInline).Children(func() {
							ui.Box(c).Size(44, 24).Radius(theme.Radius).Background(item.color)
							ui.Text(c, foundationCopy(c.Locale(), item.key)).FontSize(mila.FontCaption).TextColor(palette.Secondary)
						})
					}
				})
			}})
		}},
		{ID: "type", Title: foundationCopy(s.locale, "Typography"), Body: func(c *ui.Context, width float32) {
			s.documentExample(c, documentExampleOptions{ID: "foundation-type", Label: foundationCopy(c.Locale(), "Typography"), Code: "ui.Text(c, title).FontSize(mila.FontTitle).FontWeight(600)\nui.Text(c, section).FontSize(mila.FontSection).FontWeight(600)\nui.Text(c, body).FontSize(mila.FontBody)\nui.Text(c, metadata).FontSize(mila.FontCaption)\n// Spacing: 4 / 6 / 12 / 24 / 32 DIP; radii: 6 / 12 DIP", Preview: func() {
				palette := mila.Colors(s.Dark)
				ui.Column(c).FillWidth().Gap(mila.SpaceInline).Children(func() {
					ui.Text(c, foundationCopy(c.Locale(), "TitleSample")).FontSize(mila.FontTitle).FontWeight(600)
					ui.Text(c, foundationCopy(c.Locale(), "SectionSample")).FontSize(mila.FontSection).FontWeight(600)
					ui.Text(c, foundationCopy(c.Locale(), "BodySample")).FontSize(mila.FontBody)
					ui.Text(c, foundationCopy(c.Locale(), "SecondarySample")).FontSize(mila.FontBody).TextColor(palette.Secondary)
					ui.Text(c, foundationCopy(c.Locale(), "MetadataSample")).FontSize(mila.FontCaption).TextColor(palette.Tertiary)
					ui.Text(c, foundationCopy(c.Locale(), "DisabledSample")).FontSize(mila.FontCaption).TextColor(palette.Muted)
					ui.Text(c, foundationCopy(c.Locale(), "SpacingSample")).FontSize(mila.FontCaption).TextColor(palette.Secondary)
				})
			}})
		}},
		{ID: "sizes", Title: foundationCopy(s.locale, "Sizes"), Body: func(c *ui.Context, width float32) {
			owner := ui.Column(c).FillWidth()
			last := ui.Local(owner, "size-sample", func() string { return "" })
			owner.Children(func() {
				s.documentExample(c, documentExampleOptions{ID: "foundation-sizes", Label: foundationCopy(c.Locale(), "Sizes"), Code: "for _, size := range []mila.Size{mila.Small, mila.Medium, mila.Large} {\n    mila.Button(c, label, mila.ButtonOptions{Style: mila.ButtonStyle{Size: size}})\n}", Preview: func() {
					mila.ActionGroup(c).Children(func() {
						for _, item := range []struct {
							size mila.Size
							key  string
						}{{mila.Small, "Small"}, {mila.Medium, "Medium"}, {mila.Large, "Large"}} {
							label := foundationCopy(c.Locale(), item.key)
							c.Key(item.key)
							mila.Button(c, label, mila.ButtonOptions{Style: mila.ButtonStyle{Size: item.size}}).OnClick(func() { *last = label })
						}
					})
				}, Feedback: func() {
					if *last != "" {
						ui.Text(c, *last).FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
					}
				}})
			})
		}},
	}
}
