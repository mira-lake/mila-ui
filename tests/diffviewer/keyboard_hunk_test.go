package diffviewer_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
)

func TestHunkActionsFollowKeyboardOrPointer(t *testing.T) {
	const changes = "new1\na\nb\nc\nd\nnew2"
	for _, tc := range []struct {
		action, count, target string
		tabs                  int
		key                   ui.Key
	}{
		{"Revert", "2 / 2", "new2", 1, ui.KeyEnter},
		{"Keep", "2 / 2", "new2", 2, ui.KeyEnter},
		{"Keep", "2 / 2", "new2", 2, ui.KeySpace},
		{"Revert", "2 / 2", "new2", 1, 0},
		{"Revert", "2 / 2", "new1", 0, 0},
		{"Revert", "0 / 2", "new1", 1, ui.KeyEnter},
		{"Revert", "0 / 2", "new1", 1, ui.KeySpace},
		{"Revert", "0 / 2", "new1", 1, 0},
		{"Revert", "1 / 2", "new2", 1, ui.KeyEnter},
	} {
		t.Run(tc.action+tc.count, func(t *testing.T) {
			next := changes
			switch tc.count {
			case "0 / 2":
				next = "a\nb\n" + changes
			case "1 / 2":
				next = "new1\n" + strings.Repeat("line\n", 30) + "new2"
			}
			old := strings.ReplaceAll(next, "new", "old")
			d := editor.DiffState{Old: editor.NewBuffer(old), New: editor.NewBuffer(next), HunkActions: true, ExpandUnchanged: true}
			tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 300}) }, 900, 500)
			tt.SetLocale("en")
			if tc.count == "2 / 2" {
				first, _ := tt.AccessByRole(ui.RoleInsertion, "new1")
				tt.ClickAt(first.Bounds.Center())
				tt.KeyPress(0, ui.KeyDown)
				for range 4 {
					tt.KeyRepeat(0, ui.KeyDown)
				}
				tt.KeyRelease(0, ui.KeyDown)
			} else {
				if tc.count == "1 / 2" {
					d.SetScrollY(480)
					tt.Frame()
				}
				focusNativeCode(t, tt, "New text")
			}
			row, ok := tt.AccessByRole(ui.RoleInsertion, tc.target)
			if !ok || row.Offscreen || !tt.HasText(tc.count) {
				t.Fatalf("missing %s or %s", tc.target, tc.count)
			}
			if tc.count != "2 / 2" || tc.tabs == 0 {
				tt.MoveTo(row.Bounds.Center())
				if tc.tabs > 0 {
					tt.Frame() // Let the native hover slot mount before Tab.
				}
			}
			for range tc.tabs {
				tt.Key(0, ui.KeyTab)
			}
			p := buttonCenter(t, tt, tc.action)
			if tc.tabs > 0 && !tt.Focused(tc.action) || p.Y < row.Bounds.Y || p.Y > row.Bounds.Y+row.Bounds.H {
				t.Fatalf("action at %v did not follow %v", p, row.Bounds)
			}
			if tc.key == 0 {
				tt.ClickAt(p)
			} else {
				tt.KeyRepeat(0, tc.key)
				tt.KeyRelease(0, tc.key)
				if d.Old.String() != old || d.New.String() != next {
					t.Fatal("repeat activated change")
				}
				tt.Key(0, tc.key)
			}
			before := strings.Replace(tc.target, "new", "old", 1)
			if tc.action == "Keep" {
				old = strings.Replace(old, before, tc.target, 1)
			} else {
				next = strings.Replace(next, tc.target, before, 1)
			}
			if d.Old.String() != old || d.New.String() != next {
				t.Fatalf("wrong change: old=%q new=%q", d.Old.String(), d.New.String())
			}
		})
	}
}
