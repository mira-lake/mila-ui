package sidebar_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/sidebar"
)

func TestSidebarMovingGuides(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		for _, reduced := range []bool{false, true} {
			t.Run(fmt.Sprintf("rtl=%t/reduced=%t", rtl, reduced), func(t *testing.T) {
				remove := ui.NewSignal(false)
				h := testkit.New(t, func() {
					sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
						children := []sidebar.SidebarNode{{ID: "a", Label: "One"}, {ID: "b", Label: "Two"}}
						if remove.Get() {
							children = children[1:]
						}
						return []sidebar.SidebarNode{
							{ID: "first", Label: "First", Expanded: true, Children: children},
							{ID: "next", Label: "Next", Children: []sidebar.SidebarNode{{ID: "c", Label: "Three"}}},
						}
					}, sidebar.Options{
						TreeGuides: true, SelectedID: prop.Str("b"), AnimateChanges: true,
						GuideRowHeight: 34, GuideGroupGap: 6,
					}).Style(s.Width(280), s.Height(310), s.Translate(8, 6))
				}, testkit.WithSize(300, 330), testkit.WithReduceMotion(reduced))
				if rtl {
					h.SetDirection(ui.RightToLeft)
				}
				check := func() float32 {
					t.Helper()
					child := h.MustAccessByRole(ui.RoleTreeItem, "Two").Bounds
					group := h.MustAccessByRole(ui.RoleTreeItem, "Next").Bounds
					x := func(inset float32) int {
						if rtl {
							return int(child.X + child.W - inset)
						}
						return int(child.X + inset)
					}
					cy, gy := int(child.Y+child.H/2), int(group.Y+group.H/2)
					image := h.Image()
					background := image.RGBAAt(x(2), cy)
					if image.RGBAAt(x(24), cy) == background || image.RGBAAt(x(24), cy+3) != background {
						t.Fatalf("elbow detached from visible child at y=%v", child.Y+child.H/2)
					}
					if image.RGBAAt(x(14), cy-3) == background || image.RGBAAt(x(14), cy+3) != background {
						t.Fatalf("trunk missed visible child at y=%v", child.Y+child.H/2)
					}
					if image.RGBAAt(x(-8), gy) == image.RGBAAt(x(-5), gy) {
						t.Fatalf("marker detached from visible group at y=%v", group.Y+group.H/2)
					}
					return child.Y
				}
				h.Advance(350 * time.Millisecond)
				start := check()
				end := h.MustAccessByRole(ui.RoleTreeItem, "One").Bounds.Y
				remove.Set(true)
				h.Frame()
				if y := check(); reduced && y != end || !reduced && y != start {
					t.Fatalf("unexpected first frame y=%v", y)
				}
				h.Advance(40 * time.Millisecond)
				if y := check(); !reduced && (y <= end || y >= start) {
					t.Fatalf("expected a moving row, got y=%v", y)
				}
				remove.Set(false)
				h.Frame()
				check()
				h.Advance(40 * time.Millisecond)
				check()
				h.Advance(400 * time.Millisecond)
				if y := check(); y != start || h.Timers() != 0 || h.FrameRequested() {
					t.Fatalf("guides did not settle at y=%v, got %v", start, y)
				}
			})
		}
	}
}
