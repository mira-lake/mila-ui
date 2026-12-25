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
