package divider_test

import (
	"fmt"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestDividerExtremeFiniteLength(t *testing.T) {
	for _, tc := range []struct {
		name string
		l    float32
	}{
		{"1e12", 1e12},
		{"1e20", 1e20},
		{"1e30", 1e30},
		{"MaxFloat32", math.MaxFloat32},
	} {
		t.Run(fmt.Sprintf("horizontal/%s", tc.name), func(t *testing.T) {
			var el ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(320), s.Height(120)).Children(func() {
					el = divider.Divider(divider.Options{Length: tc.l}).Label("Rule")
				})
			}, testkit.WithSize(320, 120))
			h.Frame()
			_ = h.Image()
			b := el.Bounds()
			t.Logf("horizontal %s bounds=%+v", tc.name, b)
			if math.IsNaN(float64(b.W)) || math.IsInf(float64(b.W), 0) || b.W <= 0 || b.W > 16384 {
				t.Fatalf("horizontal divider extreme length overflowed bounds: %+v", b)
			}
		})

		t.Run(fmt.Sprintf("vertical/%s", tc.name), func(t *testing.T) {
			var el ui.Element
			h := testkit.New(t, func() {
				ui.Row().Style(s.Width(320), s.Height(120)).Children(func() {
					el = divider.Divider(divider.Options{Orientation: ui.Vertical, Length: tc.l}).Label("VRule")
				})
			}, testkit.WithSize(320, 120))
			h.Frame()
			_ = h.Image()
			b := el.Bounds()
			t.Logf("vertical %s bounds=%+v", tc.name, b)
			if math.IsNaN(float64(b.H)) || math.IsInf(float64(b.H), 0) || b.H <= 0 || b.H > 16384 {
				t.Fatalf("vertical divider extreme length overflowed bounds: %+v", b)
			}
		})

		t.Run(fmt.Sprintf("dynamic-empty-text/%s", tc.name), func(t *testing.T) {
			var el ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(320), s.Height(120)).Children(func() {
					el = divider.Divider(divider.Options{Length: tc.l, Text: prop.Str("")}).Label("DynRule")
				})
			}, testkit.WithSize(320, 120))
			h.Frame()
			_ = h.Image()
			b := el.Bounds()
			t.Logf("dynamic-empty-text %s bounds=%+v", tc.name, b)
			if math.IsNaN(float64(b.W)) || math.IsInf(float64(b.W), 0) || b.W <= 0 || b.W > 16384 {
				t.Fatalf("dynamic-empty-text divider extreme length overflowed bounds: %+v", b)
			}
		})
	}
}
