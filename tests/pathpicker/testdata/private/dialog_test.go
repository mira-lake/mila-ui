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

func TestFavoriteEchoReusesBothListings(t *testing.T) {
	ui.TakeTurn(t)
	st := NewState("/work")
	defer st.Close()
	result := DirectoryResult{Path: "/work", Entries: []Entry{{Name: "alpha", IsDir: true}, {Name: "omega", IsDir: true}}}
	st.ApplyDirectoryResult(result)
	value := ui.NewSignal("/work/")
	tt := ui.NewTester(func() { PathInput(value, st, InputOptions{}) }, 780, 540)
	defer tt.Close()
	tt.Frame()
	st.OpenDialog()
	tt.Frame()
	draft := st.dialogDraft
	if draft == nil || draft.listing == nil || st.listing == nil {
		t.Fatal("missing listings")
	}
	inputRows, dialogRows := st.listing, draft.listing
	result.Entries[1].Favorite = true
	if !st.ApplyDirectoryResult(result) {
		t.Fatal("favorite update rejected")
	}
	tt.Frame()
	for _, state := range []*State{st, draft} {
		if &state.entries[0] != &state.listing.entries[0] || !state.listing.itemAt(1).Entry.Favorite {
			t.Error("reused row still points to the previous entry")
		}
	}
	if !st.entries[1].Favorite || !draft.entries[1].Favorite || st.listing != inputRows || draft.listing != dialogRows {
		t.Fatalf("favorite update rebuilt input=%t dialog=%t", st.listing != inputRows, draft.listing != dialogRows)
	}
}
