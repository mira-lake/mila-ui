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

func TestFitTrailingResizesWithoutReplacingRow(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(dir.String(), func(t *testing.T) {
			var state list.State
			value := ui.NewSignal("now")
			var mounts, clicks int
			item := list.Item{ID: "a", Title: "Alpha", Trailing: func() {
				mounts++
				ui.Text(value).Key("date").Style(s.SingleLine(true))
			}}
			h := testkit.New(t, func() {
				list.List(&state, []list.Item{item}, list.Options{
					FitTrailing: true, OnActivate: func(string) { clicks++ },
				}).Direction(dir).Style(s.Width(360))
			}, testkit.WithSize(380, 120))
			before := h.MustFind("now")
			button := h.MustAccessByRole(ui.RoleButton, "Alpha")
			pt := button.Bounds.Center()
			h.Tester.Press(pt, 0)
			value.Set("a few minutes ago")
			h.Tester.Frame()
			after := h.MustFind("a few minutes ago")
			h.Tester.Release(pt)
			if mounts != 1 || clicks != 1 || after.W <= before.W || (dir == ui.LeftToRight && after.X >= before.X) || (dir == ui.RightToLeft && after.X != before.X) {
				t.Fatalf("metadata %v -> %v, mounts=%d clicks=%d", before, after, mounts, clicks)
			}
		})
	}
}
