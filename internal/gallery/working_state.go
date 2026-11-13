package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const workingStateID = "working-state-definitions"

func stateCopy(locale, key string) string { return galleryText(locale, "workingState"+key) }

func renderWorkingDefinitions(c *ui.Context) {
	items := make([]descriptions.DescriptionItem, 0, 8)
	for _, key := range []string{"Working", "Thinking", "Waiting", "Completed", "Stopped", "Failed", "Paused", "Ready"} {
		items = append(items, descriptions.DescriptionItem{ID: key, Label: stateCopy(c.Locale(), key), Value: stateCopy(c.Locale(), key+"Meaning"), Detail: stateCopy(c.Locale(), key+"Visual")})
	}
	descriptions.Descriptions(c, descriptions.DescriptionsOptions{Label: stateCopy(c.Locale(), "Execution"), Items: items, Bordered: true, Compact: true, LabelWidth: 116})
}

func (s *State) workingStateSections() []documentSection {
	return []documentSection{
		{ID: "execution", Title: stateCopy(s.locale, "Execution"), Body: func(c *ui.Context, _ float32) { renderWorkingDefinitions(c) }},
		{ID: "connection", Title: stateCopy(s.locale, "Connection"), Body: func(c *ui.Context, _ float32) {
			descriptions.Descriptions(c, descriptions.DescriptionsOptions{Label: stateCopy(c.Locale(), "Connection"), Compact: true, LabelWidth: 116, Items: []descriptions.DescriptionItem{
				{ID: "connection", Label: stateCopy(c.Locale(), "Disconnected"), Value: stateCopy(c.Locale(), "DisconnectedMeaning"), Detail: stateCopy(c.Locale(), "DisconnectedVisual")},
				{ID: "round", Label: stateCopy(c.Locale(), "Round"), Value: stateCopy(c.Locale(), "RoundMeaning"), Detail: stateCopy(c.Locale(), "RoundVisual")},
			}})
		}},
		{ID: "flow", Title: stateCopy(s.locale, "Flow"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, stateCopy(c.Locale(), "FlowExample")).FontSize(theme.FontBody).LineHeight(1.7)
			button.Button(c, stateCopy(c.Locale(), "OpenExample"), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet}}).OnClick(func() {
				s.Page, s.Mode = workingBarCatalogEntry(5).Index, ""
			})
		}},
	}
}

func workingStateCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 250, ID: workingStateID, Name: stateCopy("zh-Hans", "Name"), ShortName: stateCopy("zh-Hans", "Name"), Purpose: stateCopy("zh-Hans", "Purpose"), NavigationGroup: "视觉标准", NavigationModule: "状态定义", Category: "反馈与状态", Doc: "docs/components/working-state.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.workingStateSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		}, sections: func(s *State) []documentSection { return s.workingStateSections() },
	}
}
