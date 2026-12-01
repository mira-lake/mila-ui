package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (s *State) threadInfoModel() *threadInfoModel {
	index := 0
	if s.Browser.ModuleStageOnly {
		index = 1
	}
	return &s.ThreadInfos[index]
}

func (s *State) threadInfoSections() []documentSection {
	return []documentSection{
		{ID: "interface", Title: threadInfoText(s.locale, "Title"), Body: func(c *ui.Context, _ float32) {
			d := s.threadInfoModel()
			width := float32(420)
			if d.Narrow {
				width = 300
			}
			o := documentExampleOptions{
				ID:    "thread-info",
				Label: threadInfoText(c.Locale(), "Title"),
				Preview: func() {
					renderThreadInfo(c, d, 960).MaxWidth(width)
				},
				Settings: func() {
					ui.Row(c).Wrap().Gap(16).Children(func() {
						checkbox.Checkbox(c, &d.Narrow, checkbox.Options{Label: threadInfoText(c.Locale(), "Narrow")})
						checkbox.Checkbox(c, &d.Extras, checkbox.Options{Label: threadInfoText(c.Locale(), "RelatedSections")})
					})
				},
			}
			if id := d.Collaboration.Requested; id != "" {
				o.Feedback = func() {
					ui.Text(c, fmt.Sprintf(threadInfoText(c.Locale(), "NavigationRequest"), threadInfoText(c.Locale(), threadInfoCollaboratorByID(id).Title))).
						FontSize(12).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus)
				}
			}
			s.documentExample(c, o)
		}},
		{ID: "composition", Title: threadInfoText(s.locale, "Controls"), Body: func(c *ui.Context, _ float32) {
			ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
				for _, item := range []struct{ Code, Key string }{
					{"Descriptions-08", "UseMetadata"}, {"Select-10", "UsePicker"}, {"ExpandableCard-07", "UseSections"},
					{"List-01", "UseList"}, {"FileTree-08", "UseFileTree"}, {"Timeline-01", "UseTimeline"}, {"DiffStats-02", "UseStats"}, {"RelativeTime-01", "UseTime"}, {"SessionStatus-01", "UseCollaboration"},
				} {
					ui.Row(c).FillWidth().MinWidth(0).Gap(12).AlignItems(ui.Center).Children(func() {
						button.Button(c, item.Code, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small, Disabled: s.ThreadInfoNavigate == nil}}).Width(170).Justify(ui.Start).OnClick(func() {
							if s.ThreadInfoNavigate != nil {
								s.ThreadInfoNavigate(item.Code)
							}
						})
						ui.Text(c, threadInfoText(c.Locale(), item.Key)).FontSize(theme.TokensOf(c).Typography.Body).MinWidth(0).Grow(1).TextColor(c.Theme().TextMuted)
					})
				}
			})
		}},
	}
}

func threadInfoCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: threadInfoPage, ID: "thread-info", Name: threadInfoText("zh-Hans", "Title"), ShortName: threadInfoText("zh-Hans", "Title"),
		Purpose: threadInfoText("zh-Hans", "Purpose"), NavigationGroup: "工作台与场景", NavigationModule: "会话信息面板", Category: "布局与容器",
		Topic:      "thread-info",
		sourceFile: "threadinfo.go", Measure: MeasureWide, LivePreview: false, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.threadInfoSections() },
		render:   func(s *State, c *ui.Context, _ demoSize) { renderThreadInfo(c, s.threadInfoModel(), 960) },
	}
}
