package list_test

import (
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/list"
)

func TestEmbeddedRevealUsesRowStart(t *testing.T) {
	items := make([]list.Item, 100)
	for i := range items {
		items[i] = list.Item{ID: strconv.Itoa(i), Title: "Row " + strconv.Itoa(i)}
	}
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(dir.String(), func(t *testing.T) {
			var st list.State
			scroll := ui.NewScrollState()
			h := testkit.New(t, func() {
				ui.ScrollView().Direction(dir).Style(s.Size(240, 160), s.Overflow(s.ScrollBoth)).
					TrackScroll(scroll).Children(func() {
					ui.Column().Style(s.Width(480), s.NoShrink(true)).Children(func() {
						list.List(&st, items, list.Options{})
					})
				})
			}, testkit.WithSize(240, 160))
			if scroll.MaxX() <= 0 {
				t.Fatal("expected a horizontally clipped list")
			}
			// ScrollState.X is measured from the logical start in either direction.
			scroll.ScrollTo(scroll.MaxX(), 0)
			h.Frame()
			st.Reveal("99")
			h.SettleFrames(3)
			row, ok := h.AccessByRole(ui.RoleListItem, "Row 99")
			if !ok || row.Offscreen || scroll.X() != 0 {
				t.Fatalf("revealed row %v, scroll x=%v, want 0", row.Bounds, scroll.X())
			}
		})
	}
}
