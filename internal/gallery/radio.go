package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/radio"
)

func renderRadio(c *ui.Context) {
	text := func(key string) string { return galleryText(c.Locale(), key) }
	owner := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(420)
	selected := ui.Local(owner, "notifications", func() string { return "mentions" })
	owner.Children(func() {
		ui.RadioGroup(c, func() {
			for _, item := range []struct{ id, label, description string }{
				{"all", "radioNotifyAll", "radioNotifyAllHint"},
				{"mentions", "radioNotifyMentions", "radioNotifyMentionsHint"},
				{"none", "radioNotifyNone", ""},
			} {
				opts := radio.Options{Label: text(item.label)}
				if item.description != "" {
					opts.Description = text(item.description)
				}
				radio.Radio(c.Key(item.id), selected, item.id, opts)
			}
		}).Label(text("radioNotify")).FillWidth().MinWidth(0).Gap(2)
	})
}

func radioCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 753, ID: "radio-basic", Name: galleryText("zh-Hans", "catalog_radio_basic_name"),
		ShortName: galleryText("zh-Hans", "catalog_radio_basic_short"), Purpose: galleryText("zh-Hans", "catalog_radio_basic_purpose"),
		NavigationGroup: "基础控件", NavigationModule: "单选按钮", Category: "输入与选择", Doc: "docs/components/radio.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(_ *State, c *ui.Context, _ demoSize) { renderRadio(c) },
		sections: func(s *State) []documentSection {
			return []documentSection{{ID: "notifications", Title: galleryText(s.locale, "radioNotify"), Body: func(c *ui.Context, _ float32) { renderRadio(c) }}}
		},
	}
}
