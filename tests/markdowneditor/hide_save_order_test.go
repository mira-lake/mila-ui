package markdowneditor_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHideSaveWhenCleanPlacesSaveBeforeEditControls(t *testing.T) {
	t.Run("hide-save-when-clean", func(t *testing.T) {
		var state markdowneditor.State
		state.SetMarkdown("# Title\n\nBody.\n")
		saves := 0
		tt := mountEditor(t, theme.AppearanceDark, &state, markdowneditor.Options{
			Frameless:         true,
			HideSaveWhenClean: true,
			Leading:           func() { ui.Text("doc.md") },
			OnSave: func(s string) {
				saves++
				state.MarkSavedAs(s)
			},
		}, 760, 420)

		undoBefore, okU := tt.AccessByRole(ui.RoleButton, "Undo")
		fmtBefore, okF := tt.AccessByRole(ui.RoleButton, "Format")
		if !okU || !okF {
			t.Fatalf("missing Undo/Format: undo=%v fmt=%v", okU, okF)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Save"); ok {
			t.Fatal("expected Save hidden while clean")
		}

		state.Document().Edit(func(e *richtext.Edit) {
			e.ReplaceString(0, 0, "Edit ", richtext.Attributes{})
		})
		tt.Frame()

		saveBtn, okS := tt.AccessByRole(ui.RoleButton, "Save")
		undoDirty, _ := tt.AccessByRole(ui.RoleButton, "Undo")
		fmtDirty, _ := tt.AccessByRole(ui.RoleButton, "Format")
		if !okS {
			t.Fatal("missing Save button after edit")
		}
		if saveBtn.Bounds.X+saveBtn.Bounds.W > undoDirty.Bounds.X+0.5 {
			t.Fatalf("HideSaveWhenClean Save (%+v) should sit left of Undo (%+v)", saveBtn.Bounds, undoDirty.Bounds)
		}
		if math.Abs(float64(undoDirty.Bounds.X-undoBefore.Bounds.X)) > 0.5 || math.Abs(float64(fmtDirty.Bounds.X-fmtBefore.Bounds.X)) > 0.5 {
			t.Fatalf("Undo/Format shifted: undo %.1f->%.1f fmt %.1f->%.1f",
				undoBefore.Bounds.X, undoDirty.Bounds.X, fmtBefore.Bounds.X, fmtDirty.Bounds.X)
		}

		pt := saveBtn.Bounds.Center()
		tt.ClickAt(pt)
		tt.Frame()
		tt.ClickAt(pt)
		tt.Frame()
		if saves != 1 || state.FormattingOpen() {
			t.Fatalf("double-click Save: saves=%d format=%v", saves, state.FormattingOpen())
		}
	})

	t.Run("standalone-default-unchanged", func(t *testing.T) {
		var state markdowneditor.State
		state.SetMarkdown("# Title\n")
		tt := mountEditor(t, theme.AppearanceDark, &state, markdowneditor.Options{
			OnSave: func(string) {},
		}, 760, 420)

		saveBtn, okS := tt.AccessByRole(ui.RoleButton, "Save")
		fmtBtn, okF := tt.AccessByRole(ui.RoleButton, "Format")
		if !okS || !okF {
			t.Fatalf("missing standalone Save/Format: save=%v fmt=%v", okS, okF)
		}
		if !saveBtn.Disabled {
			t.Fatal("standalone clean Save should stay visible and disabled")
		}
		if saveBtn.Bounds.X < fmtBtn.Bounds.X {
			t.Fatalf("standalone Save (%+v) should remain right of Format (%+v)", saveBtn.Bounds, fmtBtn.Bounds)
		}
	})
}
