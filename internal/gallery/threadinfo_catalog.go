package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
)

func (s *State) threadInfoModel() *threadInfoModel {
	index := 0
	if s.Browser.ModuleStageOnly {
		index = 1
	}
	return &s.ThreadInfos[index]
}

func (s *State) threadInfoDetail() documentDetail {
	d := s.threadInfoModel()
	stage := documentStage{
		ID:    "interface",
		Title: threadInfoText(s.locale, "Title"),
		Preview: func(c *ui.Context, _ float32) {
			width := float32(420)
			if d.Narrow {
				width = 300
			}
			renderThreadInfo(c, d, 960).MaxWidth(width)
		},
		Settings: func(c *ui.Context) {
			ui.Row(c).Wrap().Gap(16).Children(func() {
				checkbox.Checkbox(c, &d.Narrow, checkbox.Options{Label: threadInfoText(c.Locale(), "Narrow")})
				checkbox.Checkbox(c, &d.Extras, checkbox.Options{Label: threadInfoText(c.Locale(), "RelatedSections")})
			})
		},
	}
	if id := d.Collaboration.Requested; id != "" {
		stage.Feedback = func(c *ui.Context) {
			ui.Text(c, fmt.Sprintf(threadInfoText(c.Locale(), "NavigationRequest"), threadInfoText(c.Locale(), threadInfoCollaboratorByID(id).Title))).
				FontSize(12).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus)
		}
	}
	return documentDetail{Stages: []documentStage{stage}}
}

func threadInfoCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: threadInfoPage, ID: "thread-info", Name: threadInfoText("zh-Hans", "Title"), ShortName: threadInfoText("zh-Hans", "Title"),
		Purpose: threadInfoText("zh-Hans", "Purpose"), NavigationGroup: "工作台与场景", NavigationModule: "会话信息面板", Category: "布局与容器",
		Topic:      "thread-info",
		Guide:      "thread-info",
		sourceFile: "threadinfo.go", Measure: MeasureWide, LivePreview: false, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.threadInfoDetail() },
		render:   func(s *State, c *ui.Context, _ demoSize) { renderThreadInfo(c, s.threadInfoModel(), 960) },
	}
}
