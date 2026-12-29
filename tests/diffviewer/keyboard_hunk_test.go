package diffviewer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
)

func TestHunkActionsFollowKeyboardOrPointer(t *testing.T) {
	const old = "old1\na\nb\nc\nd\nold2"
	const next = "new1\na\nb\nc\nd\nnew2"
	for _, tc := range []struct {
		action           string
		tabs             int
		key              ui.Key
		wantOld, wantNew string
	}{
		{"Revert", 1, ui.KeyEnter, old, "new1\na\nb\nc\nd\nold2"},
		{"Keep", 2, ui.KeyEnter, "old1\na\nb\nc\nd\nnew2", next},
		{"Keep", 2, ui.KeySpace, "old1\na\nb\nc\nd\nnew2", next},
		{"Revert", 0, 0, old, "old1\na\nb\nc\nd\nnew2"},
		{"Revert", 1, 0, old, "new1\na\nb\nc\nd\nold2"},
	} {
		t.Run(tc.action, func(t *testing.T) {
			d := editor.DiffState{
				Old: editor.NewBuffer(old), New: editor.NewBuffer(next),
				HunkActions: true, ExpandUnchanged: true,
			}
			tt := tester(t, func() {
				diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 300})
			}, 900, 500)
			tt.SetLocale("en")
			row, ok := tt.AccessByRole(ui.RoleInsertion, "new1")
			if !ok {
				t.Fatal("missing first insertion")
			}
			tt.ClickAt(row.Bounds.Center())
			tt.KeyPress(0, ui.KeyDown)
			for range 4 {
				tt.KeyRepeat(0, ui.KeyDown)
			}
			tt.KeyRelease(0, ui.KeyDown)
			tt.Frame()
			for range tc.tabs {
				tt.Key(0, ui.KeyTab)
			}
			if tc.tabs > 0 && !tt.Focused(tc.action) || !tt.HasText("2 / 2") {
				t.Fatal("expected keyboard action on second change")
			}
			tt.Frame()
			if tc.tabs > 0 {
				second, ok := tt.AccessByRole(ui.RoleInsertion, "new2")
				if !ok || buttonCenter(t, tt, tc.action).Y < second.Bounds.Y {
					t.Error("focused actions did not follow second change")
				}
			}
			if tc.key == 0 {
				tt.ClickAt(buttonCenter(t, tt, tc.action))
			} else {
				tt.Key(0, tc.key)
			}
			if d.Old.String() != tc.wantOld || d.New.String() != tc.wantNew {
				t.Fatalf("key %v edited wrong change: old=%q new=%q", tc.key, d.Old.String(), d.New.String())
			}
		})
	}
}
