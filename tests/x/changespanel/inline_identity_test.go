package changespanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func TestInlineNoteSurvivesUnrelatedDeletion(t *testing.T) {
	for _, path := range []string{"a", "b"} {
		t.Run(path, func(t *testing.T) {
			d := changespanel.Data{
				Files: []changespanel.File{{Path: "a", NewText: "one\ntwo\nfollowing"}, {Path: "b", NewText: "other"}},
				Notes: []changespanel.ReviewNote{{ID: "other", Path: path, Line: 1, Body: "other note"}, {ID: "kept", Path: "a", Line: 2, Body: "1\n2\n3\n4\n5\n6"}},
			}
			var state changespanel.State
			state.SetExpanded("a", true)
			tt, src := reviewPanel(t, &state, &d, &changespanel.Prefs{}, changespanel.Options{OnDeleteNote: func(string) {}})
			height := func() float32 {
				before := findAccessLineContaining(t, tt, "two")
				return findAccessLineContaining(t, tt, "following").Y - before.Y - before.H
			}
			if err := tt.Focus("Delete note"); err != nil {
				t.Fatal(err)
			}
			if path == "a" {
				tt.Key(0, ui.KeyTab)
			}
			tt.Frame()
			var focused uint64
			for _, info := range tt.AccessAll() {
				if info.Name == "Delete note" && info.Focused {
					focused = info.ID
				}
			}
			if focused == 0 {
				t.Fatal("missing focused delete button")
			}
			want := height()
			next := d
			next.Notes = next.Notes[1:]
			src.Set(&next)
			tt.Frame()
			if got := height(); got != want {
				t.Errorf("note height changed from %v to %v", want, got)
			}
			if info, ok := tt.AccessByRole(ui.RoleButton, "Delete note"); !ok || !info.Focused || info.ID != focused {
				t.Fatalf("focused delete button %d replaced or blurred: %+v", focused, info)
			}
		})
	}
}
