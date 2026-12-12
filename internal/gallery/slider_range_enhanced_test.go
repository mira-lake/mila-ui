package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSliderRangeGalleryOverlappingThumb(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Slider-05")
	d := &s.Sliders.Forms[4]
	d.Low.Set(100)
	d.High.Set(100)
	tt := newGalleryTester(t, s.View, 390, 844)
	label := galleryText("zh-Hans", "sliderRangeLabel")
	minimum, ok := tt.AccessByRole(ui.RoleSlider, label+" minimum")
	if !ok {
		t.Fatal("missing minimum thumb")
	}
	group, ok := tt.AccessByRole(ui.RoleGroup, label)
	if !ok {
		t.Fatal("missing range group")
	}
	r := minimum.Bounds
	x, y := r.X+r.W/2, r.Y+r.H/2
	dx := (group.Bounds.W - r.W) * .15
	if dx <= 0 {
		t.Fatalf("no room for thumb movement: group=%+v thumb=%+v", group.Bounds, r)
	}
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x - dx, Y: y})
	minimum, _ = tt.AccessByRole(ui.RoleSlider, label+" minimum")
	if d.Low.Peek() != 85 || d.High.Peek() != 100 || !tt.HasText("85 – 100") || !minimum.Focused {
		t.Fatalf("overlap drag did not update and focus the minimum: %g–%g", d.Low.Peek(), d.High.Peek())
	}
	tt.CancelPress()
	tt.MoveTo(ui.Point{X: x - dx*2, Y: y})
	tt.Advance(time.Second)
	if d.Low.Peek() != 85 || d.High.Peek() != 100 || choiceMotionPending(tt) {
		t.Fatalf("canceled range drag interfered with rest: %g–%g pending=%t", d.Low.Peek(), d.High.Peek(), choiceMotionPending(tt))
	}
	tt.Key(0, ui.KeyTab)
	maximum, _ := tt.AccessByRole(ui.RoleSlider, label+" maximum")
	if !maximum.Focused {
		t.Fatal("keyboard could not reach the other endpoint")
	}
	if p := &s.Sliders.Previews[4]; p.Low.Peek() != 20 || p.High.Peek() != 80 {
		t.Fatal("range detail edits leaked to the catalog preview")
	}
}
