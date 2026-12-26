package pathpicker

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
)

func TestDialogFileConfirmationDropsPreviousDirectoryError(t *testing.T) {
	for _, status := range []LoadStatus{LoadNotFound, LoadPermissionDenied} {
		t.Run(map[LoadStatus]string{LoadNotFound: "missing", LoadPermissionDenied: "denied"}[status], func(t *testing.T) {
			ui.TakeTurn(t)
			st := NewState("/old")
			defer st.Close()
			st.ApplyDirectoryResult(DirectoryResult{Path: "/old", Status: status, ErrorMessage: "previous directory"})
			value := ui.NewSignal("/old/")
			tt := ui.NewTester(func() { PathInput(value, st, InputOptions{Options: Options{Mode: ModeFile}}) }, 780, 540)
			defer tt.Close()
			tt.Frame()
			tt.Frame()
			st.OpenDialog()
			tt.Frame()
			draft := st.dialogDraft
			if draft == nil {
				t.Fatal("missing browse draft")
			}
			draft.SetPath("/new")
			if !draft.ApplyDirectoryResult(DirectoryResult{Path: "/new", Entries: []Entry{{Name: "file.txt"}}}) {
				t.Fatal("preload rejected")
			}
			tt.Frame()
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if value.Peek() != "/new/file.txt" || st.CurrentPath() != "/new" {
				t.Fatalf("value %q directory %q", value.Peek(), st.CurrentPath())
			}
			ed, ok := tt.AccessByRole(ui.RoleComboBox, "")
			if !ok || ed.Invalid || st.dir.Status != pathcore.LoadReady || st.dir.LoadedDir != "/new" || st.dir.ErrorMessage != "" {
				t.Fatalf("editor invalid=%t directory=%+v", ed.Invalid, st.dir)
			}
		})
	}
}
