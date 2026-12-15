package threadpanel_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func TestOverviewZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	t.Run("SettledNormalMotion", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		var st threadpanel.OverviewState
		now := time.Date(2026, 11, 14, 18, 0, 0, 0, time.UTC)
		data := sampleOverviewData()
		data.Now = now
		// Keep collaborators in settled non-running states under normal motion.
		for i := range data.Collaborators {
			if data.Collaborators[i].Tone == status.SessionRunning || data.Collaborators[i].Tone == status.SessionAgents {
				data.Collaborators[i].Tone = status.SessionIdle
			}
		}
		st.EnsureInitialized(data)
		dataSig := ui.NewSignal(&data)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Show(mounted, func() {
					threadpanel.Overview(&st, dataSig, threadpanel.OverviewOptions{}).Key("overview-idle")
				})
			})
		}, testkit.WithSize(420, 760), testkit.WithNow(now))

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
	})

	t.Run("ActiveCollaboratorsReducedMotion", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		var st threadpanel.OverviewState
		data := sampleOverviewData()
		st.EnsureInitialized(data)
		dataSig := ui.NewSignal(&data)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Show(mounted, func() {
					threadpanel.Overview(&st, dataSig, threadpanel.OverviewOptions{}).Key("overview-reduced")
				})
			})
		}, testkit.WithSize(420, 760), testkit.WithReduceMotion(true), testkit.WithNow(data.Now))

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
	})
}

func TestChangesPanelZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var st threadpanel.ChangesState
	data := sampleChangesData()
	data.Notes = sampleNotes()
	dataSig := ui.NewSignal(&data)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Show(mounted, func() {
				threadpanel.ChangesPanel(&st, dataSig, threadpanel.ChangesOptions{}).Key("changes-idle")
			})
		})
	}, testkit.WithSize(960, 720))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}

func TestFilesPanelZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var st threadpanel.FilesState
	t.Cleanup(st.Close)

	data := &threadpanel.FilesData{
		RootPath:  "/workspace/atlas",
		Tree:      sampleFilesTree(),
		OpenFiles: []string{"src/main.go"},
		Document: &threadpanel.FileDocument{
			Path:     "src/main.go",
			Revision: "rev-1",
			Content:  "package main\n\nfunc main() {}\n",
			Language: "go",
		},
	}
	dataSig := ui.NewSignal(data)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Show(mounted, func() {
				threadpanel.FilesPanel(&st, dataSig, threadpanel.FilesOptions{}).Key("files-idle")
			})
		})
	}, testkit.WithSize(840, 640))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
	st.Close()
}
