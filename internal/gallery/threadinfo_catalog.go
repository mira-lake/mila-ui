package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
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
	return s.threadInfoModel().detail(s.locale)
}

func (d *threadInfoModel) detail(locale string) documentDetail {
	d.init()
	width := func() float32 {
		if d.Narrow.Get() {
			return 300
		}
		return 420
	}
	stage := documentStage{
		ID: "interface", Title: threadInfoText(locale, "Title"),
		Preview: func(_ float32) {
			renderThreadInfo(d, 960).Style(style.MaxWidth(width))
		},
		Settings: func() {
			ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
				checkbox.Checkbox(d.Narrow, checkbox.Options{LabelFunc: threadInfoLabel("Narrow")})
				checkbox.Checkbox(d.Extras, checkbox.Options{LabelFunc: threadInfoLabel("RelatedSections")})
			})
		},
		Feedback: threadInfoFeedback("NavigationRequest", func() string {
			if id := d.requested.Get(); id != "" {
				return threadInfoText(ui.Current().Locale(), threadInfoCollaboratorByID(id).Title)
			}
			return ""
		}),
	}
	return documentDetail{
		Stages: []documentStage{stage},
		BuildCode: func() string {
			return fmt.Sprintf(`threadpanel.Overview(&state.Overview, threadpanel.OverviewData{}, threadpanel.OverviewOptions{
    Snapshot: func() (threadpanel.OverviewData, threadpanel.OverviewOptions) {
        return overviewData(%t), threadpanel.OverviewOptions{
            FitViewport: true,
            OnOpenSession: openSession,
            OnOpenGit: openGitPanel,
            OnOpenChanges: openChangesPanel,
            OnOpenArtifacts: openArtifactsPanel,
        }
    },
}).Key("thread-overview").Style(style.MaxWidth(%g))`, d.Extras.Get(), width())
		},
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
		render:   func(s *State, _ demoSize) { renderThreadInfo(s.threadInfoModel(), 960) },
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
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.threadInfoGitDetail(), d.ContentWidth)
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
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.threadInfoChangesDetail(), d.ContentWidth)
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
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.threadInfoArtifactsDetail(), d.ContentWidth)
		},
	}
}
