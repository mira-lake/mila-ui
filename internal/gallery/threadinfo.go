package gallery

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

const (
	threadInfoPage              = 580
	threadInfoGitPage           = 823
	threadInfoChangesPage       = 824
	threadInfoArtifactsPage     = 825
	threadInfoFilesPage         = 828
	threadInfoCollaborationPage = 829

	// Shared relative-time button inset preserved for alignment verification tests.
	threadInfoRelativeTimeInset float32 = 5
)

type threadInfoModel struct {
	threadpanel.OverviewState
	initialized bool
	Extras      bool
	Narrow      bool
	Now         time.Time
	CurrentID   string
	// OpenSession reports navigation to the host; it never stands in for a reader.
	OpenSession func(string)
}

func (d *threadInfoModel) init() {
	if d.initialized {
		return
	}
	d.initialized = true
	if d.Now.IsZero() {
		d.Now = threadInfoSampleNow()
	}
	d.OverviewState.EnsureInitialized(threadInfoOverviewData("en", d.Now, false))
}

func threadInfoText(language, key string) string { return galleryText(language, "threadInfo"+key) }

// renderThreadInfo composes the gallery preview card backed directly by
// ui/threadpanel.Overview.
func renderThreadInfo(c *ui.Context, d *threadInfoModel, height float32) ui.Element {
	d.init()
	data := threadInfoOverviewData(c.Locale(), d.Now, d.Extras)
	data.CurrentCollaboratorID = d.CurrentID
	return ui.Column(c).FillWidth().MaxWidth(520).MinWidth(0).Height(height).
		Background(c.Theme().Surface.Mix(c.Theme().Background, .35)).
		Border(1, c.Theme().Border.Alpha(.5)).Radius(6).Padding(2).Clip().
		Children(func() {
			threadpanel.Overview(c, &d.OverviewState, data, threadpanel.OverviewOptions{
				OnOpenSession: d.OpenSession,
			})
		})
}

// renderThreadInfoPane renders threadpanel.Overview full-bleed inside a viewport
// with synchronized one-screen auto-fit enabled.
func renderThreadInfoPane(c *ui.Context, d *threadInfoModel) {
	d.init()
	data := threadInfoOverviewData(c.Locale(), d.Now, d.Extras)
	data.CurrentCollaboratorID = d.CurrentID
	threadpanel.Overview(c, &d.OverviewState, data, threadpanel.OverviewOptions{
		FitViewport:   true,
		OnOpenSession: d.OpenSession,
	})
}
