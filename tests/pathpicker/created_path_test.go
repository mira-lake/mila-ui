package pathpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

func TestAutoStyleCreatedFolderWithBackslash(t *testing.T) {
	const name = `reports\Q4`
	const want = "~/workspaces/" + name
	open := ui.NewSignal(true)
	st := pathpicker.NewState("~/workspaces")
	defer st.Close()
	fs := newFakeFS()
	var got pathpicker.ConfirmEvent
	h := newEnTester(t, func() {
		pathpicker.PathPickerDialog(open, st, pathpicker.DialogOptions{Options: pathpicker.Options{
			OnLoadDirectory: fs.load(st),
			OnCreateDirectory: func(r pathpicker.CreateRequest) {
				fs.dirs[r.FullPath] = nil
				st.ApplyCreateResult(pathpicker.CreateResult{RequestID: r.RequestID, CreatedPath: r.FullPath})
			},
			OnConfirm: func(e pathpicker.ConfirmEvent) { got = e },
		}})
	}, 840, 620)
	if err := h.Click("New Folder"); err != nil {
		t.Fatal(err)
	}
	h.Type(name)
	h.Key(0, ui.KeyEnter)
	for n := 1; n <= 2; n++ {
		browserPress(h, centerOf(t, h, ui.RoleListItem, name), n)
	}
	h.Key(0, ui.KeyEnter)
	if got.Path != want || got.Name != name {
		t.Fatalf("confirmed %+v, current %q", got, st.CurrentPath())
	}
}
