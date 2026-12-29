package pathpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

func TestBrowseCreationSupersedesInitialRead(t *testing.T) {
	s := pathpicker.NewState("/work")
	defer s.Close()
	v := ui.NewSignal("/work/archive")
	var first pathpicker.LoadRequest
	var r pathpicker.CreateRequest
	var got pathpicker.ConfirmEvent
	var entries []pathpicker.Entry

	h := newEnTester(t, func() {
		pathpicker.PathInput(v, s, pathpicker.InputOptions{Options: pathpicker.Options{
			CreatePolicy: pathpicker.CreateAuto,
			OnLoadDirectory: func(l pathpicker.LoadRequest) {
				if l.Inline && first.RequestID == 0 {
					first = l
					return
				}
				s.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: l.RequestID,
					Status:    pathpicker.LoadReady, Entries: entries,
				})
			},
			OnCreateDirectory: func(c pathpicker.CreateRequest) { r = c },
			OnConfirm:         func(e pathpicker.ConfirmEvent) { got = e },
		}})
	}, 840, 620)

	h.Click("Browse")
	h.Click("New Folder")
	h.Type("archive")
	h.Key(0, ui.KeyEnter)

	entries = []pathpicker.Entry{{Name: "archive", IsDir: true}}
	if first.RequestID == 0 || r.FullPath != v.Peek() ||
		!s.ApplyCreateResult(pathpicker.CreateResult{
			RequestID: r.RequestID, CreatedPath: r.FullPath,
		}) {
		t.Fatal(first, r)
	}

	h.Frame()
	if err := h.Click("Cancel"); err != nil {
		t.Fatal(err)
	}

	old := s.ApplyDirectoryResult(pathpicker.DirectoryResult{
		RequestID: first.RequestID, Status: pathpicker.LoadReady,
	})
	h.Frame()
	focusOmnibar(t, h)
	h.Key(0, ui.KeyEnter)

	if old || got.Path != r.FullPath || got.WillCreate {
		t.Fatalf("accepted=%t confirmed=%+v", old, got)
	}
}
