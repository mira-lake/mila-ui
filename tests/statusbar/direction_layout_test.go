package statusbar_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/statusbar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBarTooltipStaysOverPhysicalSegment(t *testing.T) {
	segs := []statusbar.Segment{
		{ID: "first", Status: statusbar.Operational, Description: "First"},
		{ID: "last", Status: statusbar.Operational, Description: "Last"},
	}
	reduced := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Direction(ui.RightToLeft).Style(s.Width(s.Fill), s.Padding(20, 80, 20, 40)).Children(func() {
			theme.WithReducedMotion(reduced, func() {
				statusbar.Bar(segs, statusbar.Options{Label: prop.Str("Health"), Style: statusbar.StyleStrip})
			})
		})
	}, testkit.WithSize(600, 180))
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		h.SetDirection(dir)
		h.Frame()
		var plot ui.Rect
		for _, node := range h.AccessAll() {
			if node.Role == ui.RoleGroup && strings.HasPrefix(node.Name, "Health") {
				plot = node.Bounds
				break
			}
		}
		if plot.W <= 0 {
			t.Fatal("missing status plot")
		}
		for i, name := range []string{"Last", "First"} {
			x := plot.X + plot.W*(.25+.5*float32(i))
			h.MoveTo(ui.Point{X: x, Y: plot.Y + plot.H/2})
			h.SettleFrames(2)
			tip, ok := h.AccessByRole(ui.RoleTooltip, "")
			b := tip.Bounds
			if !ok || !strings.Contains(tip.Name, name) || x < b.X || x > b.X+b.W || b.X < plot.X || b.X+b.W > plot.X+plot.W {
				t.Fatalf("%v: want %s over x=%v in %v, got %q at %v", dir, name, x, plot, tip.Name, b)
			}
		}
	}
}
