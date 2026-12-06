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
	if id := d.CollaborationRequested; id != "" {
		stage.Feedback = func(c *ui.Context) {
			ui.Text(c, fmt.Sprintf(threadInfoText(c.Locale(), "NavigationRequest"), threadInfoText(c.Locale(), threadInfoCollaboratorByID(id).Title))).
				FontSize(12).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus)
		}
	}
	return documentDetail{
		Stages: []documentStage{stage},
		Code: `c.Key("thread-overview")
threadpanel.Overview(c, &state.Overview, data, threadpanel.OverviewOptions{
    FitViewport:   true,
    OnOpenSession: openSession,
    OnOpenGit:     openGitPanel,
    OnOpenChanges: openChangesPanel,
    OnOpenArtifacts: openArtifactsPanel,
})`,
	}
}

func threadInfoCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index: threadInfoPage, ID: "thread-info",
		Name: threadInfoText("zh-Hans", "Title"), ShortName: threadInfoText("zh-Hans", "Title"),
		Purpose:         threadInfoText("zh-Hans", "Purpose"),
		NavigationGroup: "工作台与场景", NavigationModule: "会话面板", Category: "布局与容器",
		Topic: "thread-info", Guide: "thread-info",
		sourceFile: "threadinfo.go", Measure: MeasureWide, LivePreview: false, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.threadInfoDetail() },
		render:   func(s *State, c *ui.Context, _ demoSize) { renderThreadInfo(c, s.threadInfoModel(), 960) },
	}
}

func threadInfoGitCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index: threadInfoGitPage, ID: "thread-info-git",
		Name: threadInfoText("zh-Hans", "GitTitle"), ShortName: threadInfoText("zh-Hans", "GitTitle"),
		Purpose:         threadInfoText("zh-Hans", "GitPurpose"),
		NavigationGroup: "工作台与场景", NavigationModule: "会话面板", Category: "布局与容器",
		Topic: "thread-info", Guide: "thread-info",
		sourceFile: "threadinfo_panels.go", Measure: MeasureWide, LivePreview: false, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.threadInfoGitDetail() },
		render: func(s *State, c *ui.Context, d demoSize) {
			s.renderDocumentDetail(c, s.threadInfoGitDetail(), d.ContentWidth)
		},
	}
}

func threadInfoChangesCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index: threadInfoChangesPage, ID: "thread-info-changes",
		Name: threadInfoText("zh-Hans", "ChangesTitle"), ShortName: threadInfoText("zh-Hans", "ChangesTitle"),
		Purpose:         threadInfoText("zh-Hans", "ChangesPurpose"),
		NavigationGroup: "工作台与场景", NavigationModule: "会话面板", Category: "布局与容器",
		Topic: "thread-info", Guide: "thread-info",
		sourceFile: "threadinfo_panels.go", Measure: MeasureWide, LivePreview: false, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.threadInfoChangesDetail() },
		render: func(s *State, c *ui.Context, d demoSize) {
			s.renderDocumentDetail(c, s.threadInfoChangesDetail(), d.ContentWidth)
		},
	}
}

func threadInfoArtifactsCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index: threadInfoArtifactsPage, ID: "thread-info-artifacts",
		Name: threadInfoText("zh-Hans", "ArtifactsTitle"), ShortName: threadInfoText("zh-Hans", "ArtifactsTitle"),
		Purpose:         threadInfoText("zh-Hans", "ArtifactsPurpose"),
		NavigationGroup: "工作台与场景", NavigationModule: "会话面板", Category: "布局与容器",
		Topic: "thread-info", Guide: "thread-info",
		sourceFile: "threadinfo_panels.go", Measure: MeasureWide, LivePreview: false, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.threadInfoArtifactsDetail() },
		render: func(s *State, c *ui.Context, d demoSize) {
			s.renderDocumentDetail(c, s.threadInfoArtifactsDetail(), d.ContentWidth)
		},
	}
}
