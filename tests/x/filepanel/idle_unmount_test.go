package filepanel_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestFilesPanelZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var st filepanel.State
	t.Cleanup(st.Reset)

	data := &filepanel.Data{
		RootPath:  "/workspace/atlas",
		Tree:      sampleFilesTree(),
		OpenFiles: []string{"src/main.go"},
		Document: &filepanel.Document{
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
				filepanel.Panel(&st, dataSig, filepanel.Options{}).Key("files-idle")
			})
		})
	}, testkit.WithSize(840, 640))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
	st.Reset()
}

func TestFileEditorsSettleWhileDisabled(t *testing.T) {
	for _, standalone := range []bool{false, true} {
		var panel filepanel.State
		var view filepanel.ViewState
		doc := &filepanel.Document{Path: "note.go", Content: "package note"}
		disabled := ui.NewSignal(false)
		tt := panelTester(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
				if standalone {
					filepanel.View(&view, ui.NewSignal(doc), filepanel.ViewOptions{})
				} else {
					filepanel.Panel(&panel, ui.NewSignal(&filepanel.Data{Document: doc}), filepanel.Options{Width: 740})
				}
			})
		}, 740, 450, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		disabled.Set(true)
		tt.Frame()
		tt.Frame()
		if testkit.HasPendingWork(tt) {
			t.Errorf("disabled editor (standalone=%v) did not settle in two frames: requested=%v timers=%d animating=%v", standalone, tt.FrameRequested(), tt.Timers(), tt.Animating())
		}
	}
}
