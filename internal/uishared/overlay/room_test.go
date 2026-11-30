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

func TestAnchoredVerticalRoom(t *testing.T) {
	for _, tc := range []struct {
		name      string
		height    float32
		anchor    ui.Rect
		pref      VerticalPreference
		maxHeight float32
		edge, gap float32
		want      float32
	}{
		{
			name:   "prefer-below-at-threshold-80-stays-below",
			height: 400, anchor: ui.Rect{Y: 282, W: 40, H: 20},
			pref: PreferBelow, maxHeight: 360, edge: 12, gap: 6,
			// below = 400 - 282 - 20 - 12 - 6 = 80; above = 282 - 12 - 6 = 264.
			want: 80,
		},
		{
			name:   "prefer-below-at-79-flips-above",
			height: 400, anchor: ui.Rect{Y: 283, W: 40, H: 20},
			pref: PreferBelow, maxHeight: 360, edge: 12, gap: 6,
			// below = 79 (<80); flips to above = 265.
			want: 265,
		},
		{
			name:   "prefer-above-at-threshold-80-stays-above",
			height: 400, anchor: ui.Rect{Y: 96, W: 40, H: 20},
			pref: PreferAbove, maxHeight: 360, edge: 12, gap: 4,
			// above = 96 - 12 - 4 = 80; below = 400 - 96 - 20 - 12 - 4 = 268.
			want: 80,
		},
		{
			name:   "prefer-above-at-79-flips-below",
			height: 400, anchor: ui.Rect{Y: 95, W: 40, H: 20},
			pref: PreferAbove, maxHeight: 360, edge: 12, gap: 4,
			// above = 79 (<80); flips to below = 269.
			want: 269,
		},
		{
			name:   "prefer-roomier-picks-larger-side",
			height: 300, anchor: ui.Rect{Y: 90, W: 40, H: 20},
			pref: PreferRoomier, maxHeight: 0, edge: 12, gap: 6,
			// above = 72, below = 172.
			want: 172,
		},
		{
			name:   "no-anchor-uses-clamped-limit",
			height: 300, anchor: ui.Rect{},
			pref: PreferBelow, maxHeight: 200, edge: 12, gap: 6,
			want: 200,
		},
		{
			name:   "no-anchor-no-max-uses-viewport-minus-edges",
			height: 120, anchor: ui.Rect{},
			pref: PreferRoomier, maxHeight: 0, edge: 12, gap: 6,
			want: 96,
		},
		{
			name:   "narrow-short-viewport",
			height: 60, anchor: ui.Rect{Y: 20, W: 30, H: 16},
			pref: PreferBelow, maxHeight: 240, edge: 12, gap: 6,
			// above = 2, below = 6; limit = 36 -> max(2, 6) = 6.
			want: 6,
		},
		{
			name:   "zero-viewport-height",
			height: 0, anchor: ui.Rect{Y: 10, W: 30, H: 16},
			pref: PreferBelow, maxHeight: 240, edge: 0, gap: 6,
			want: 0,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := AnchoredVerticalRoom(tc.height, tc.anchor, tc.pref, tc.maxHeight, tc.edge, tc.gap); got != tc.want {
				t.Errorf("AnchoredVerticalRoom = %g, want %g", got, tc.want)
			}
		})
	}
}
