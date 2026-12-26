package toggle_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func BenchmarkSwitchAnimation(b *testing.B) {
	on := ui.NewSignal(false)
	h := testkit.New(b, func() {
		ui.Column().Children(func() {
			for range 8 {
				toggle.Switch(on, toggle.SwitchOptions{
					OnText: prop.Str("On"), OffText: prop.Str("Off"),
					OnIcon: icons.Check, OffIcon: icons.Minus, TrackIcon: true,
				})
			}
		})
	}, testkit.WithSize(120, 300))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if i%10 == 0 {
			on.Set(!on.Peek())
		}
		h.Frame()
	}
}

func BenchmarkSwitchDrag(b *testing.B) {
	other := ui.NewSignal(false)
	h := testkit.New(b, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			toggle.Switch(ui.NewSignal(false), toggle.SwitchOptions{Label: prop.Str("Drag")})
			for range 64 {
				toggle.Switch(other, toggle.SwitchOptions{})
			}
		})
	}, testkit.WithSize(180, 360))
	r := h.MustAccessByRole(ui.RoleSwitch, "Drag").Bounds
	pt := ui.Point{X: r.X + 10, Y: r.Y + 18}
	h.Press(pt, 0)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pt.X = r.X + float32(16+i%12)
		h.MoveTo(pt)
	}
}
