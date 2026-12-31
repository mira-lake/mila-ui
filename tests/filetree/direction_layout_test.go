package filetree_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
)

func TestRenameFollowsLabelOnDirectionChange(t *testing.T) {
	st := outlineTestTree()
	var request filetree.FileTreeActionRequest
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{OnAction: func(q filetree.FileTreeActionRequest) { request = q }})
	}, testkit.WithSize(500, 400))
	h.SetLocale("en")
	h.Frame()
	clickControl(t, h, "one.go")
	h.Key(0, ui.KeyF2)
	h.Type("draft")
	var initial ui.Rect
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft, ui.LeftToRight} {
		h.SetDirection(dir)
		h.SettleFrames(2)
		field, ok := h.AccessByRole(ui.RoleTextField, "Name")
		if !ok || !field.Focused || field.Bounds.W <= 0 {
			t.Fatalf("%v: missing focused rename field: %+v", dir, field)
		}
		testkit.AssertButtonOrder(t, dir, h.MustFind("Cancel"), h.MustFind("Confirm"))
		if initial.W == 0 {
			initial = field.Bounds
		}
		want := initial.X
		if dir == ui.RightToLeft {
			want = 500 - initial.X - initial.W
		}
		if math.Abs(float64(field.Bounds.X-want)) > 1 || field.Bounds.Y != initial.Y || field.Bounds.W != initial.W {
			t.Fatalf("%v: rename field %v, initial %v, want x=%v", dir, field.Bounds, initial, want)
		}
	}
	h.Key(0, ui.KeyEnter)
	if request.Name != "draft.go" || request.Target.ID != "one" {
		t.Fatalf("direction change lost edit: %+v", request)
	}
}
