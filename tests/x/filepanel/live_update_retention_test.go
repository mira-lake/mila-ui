package filepanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestFilesRow2ActionUpdatePreservesButtonMountAndFocus(t *testing.T) {
	state := &filepanel.State{}
	defer state.Reset()
	data := filepanel.Data{
		Tree:      sampleFilesTree(),
		RootPath:  "/workspace/atlas",
		OpenFiles: []string{"README.md"},
		Document:  &filepanel.Document{Path: "README.md", Revision: "r1", Content: "# Title\n\nHello\n"},
	}
	opts := filepanel.Options{Width: 760}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 760, 560, "en")

	fmtBtn, ok := tt.AccessByRole(ui.RoleButton, "Format")
	if !ok {
		t.Fatalf("missing markdown formatting toggle button; access=%v", tt.Texts())
	}
	if err := tt.Focus(fmtBtn.Name); err != nil {
		t.Fatalf("focus formatting button: %v", err)
	}
	tt.Frame()
	if !tt.Focused(fmtBtn.Name) {
		t.Fatalf("precondition failed: %q not focused", fmtBtn.Name)
	}

	// First edit flips dirty and canUndo; Row 2 action buttons must retain focus
	// while only the dirty indicators mount.
	state.Markdown.Document().InsertText("first ")
	tt.Frame()
	if !tt.Focused(fmtBtn.Name) {
		t.Fatalf("first edit remounted Row 2 actions and dropped focus from %q", fmtBtn.Name)
	}

	// Second edit + Undo flips canRedo while dirty stays true; Row 2 must stay mounted with zero remount churn.
	state.Markdown.Document().InsertText("second ")
	tt.Frame()
	if !tt.Focused(fmtBtn.Name) {
		t.Fatalf("second edit dropped focus from %q", fmtBtn.Name)
	}
	undoBtn, ok := tt.AccessByRole(ui.RoleButton, "Undo")
	if !ok {
		t.Fatal("missing Undo button after edits")
	}
	beforeUndo := tt.Stats()
	tt.ClickAt(undoBtn.Bounds.Center())
	tt.Frame()
	afterUndo := tt.Stats()
	if made := afterUndo.Made - beforeUndo.Made; made > 4 {
		t.Fatalf("Undo flipping canRedo remounted Row 2 action buttons (created %d new elements)", made)
	}
	if !tt.Focused(fmtBtn.Name) {
		t.Fatalf("Undo dropped focus from %q", fmtBtn.Name)
	}
}
