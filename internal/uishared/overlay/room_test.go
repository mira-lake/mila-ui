package overlay

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestVerticalRoom(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		height, edge, gap    float32
		anchor               ui.Rect
		wantAbove, wantBelow float32
	}{
		{
			name: "fractional visual bounds", height: 240, edge: 12, gap: 4,
			anchor: ui.Rect{Y: 63.5, W: 80, H: 21.25}, wantAbove: 47.5, wantBelow: 139.25,
		},
		{
			name: "near top edge", height: 240, edge: 12, gap: 6,
			anchor: ui.Rect{Y: 8, W: 80, H: 32}, wantBelow: 182,
		},
		{
			name: "near bottom edge", height: 160, edge: 12, gap: 4,
			anchor: ui.Rect{Y: 112, W: 80, H: 35}, wantAbove: 96,
		},
		{
			name: "anchor fills viewport", height: 40, edge: 10, gap: 4,
			anchor: ui.Rect{Y: 10, W: 80, H: 20},
		},
		{
			name: "no inset or gap", height: 100,
			anchor: ui.Rect{Y: 40, W: 80, H: 25}, wantAbove: 40, wantBelow: 35,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			above, below := VerticalRoom(tc.height, tc.anchor, tc.edge, tc.gap)
			if above != tc.wantAbove || below != tc.wantBelow {
				t.Errorf("VerticalRoom = (above %g, below %g), want (%g, %g)", above, below, tc.wantAbove, tc.wantBelow)
			}
		})
	}
}
