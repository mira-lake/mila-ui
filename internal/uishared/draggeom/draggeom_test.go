package draggeom_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/internal/uishared/draggeom"
)

type slot struct{ start, extent float32 }

func axis(s slot) (float32, float32) { return s.start, s.extent }

func TestLanding(t *testing.T) {
	forward := []slot{{0, 10}, {12, 25}, {39, 15}}
	reversed := []slot{{44, 10}, {17, 25}, {0, 15}}
	for _, tc := range []struct {
		name     string
		slots    []slot
		from, to int
		reversed bool
		want     float32
	}{
		{"same slot", forward, 1, 1, false, 12},
		{"toward higher coordinate", forward, 0, 1, false, 27},
		{"toward lower coordinate", forward, 2, 0, false, 0},
		{"reversed toward lower coordinate", reversed, 0, 1, true, 17},
		{"reversed toward higher coordinate", reversed, 1, 0, true, 29},
		{"reversed same slot", reversed, 1, 1, true, 17},
		{"invalid from", forward, -1, 1, false, 0},
		{"invalid to", forward, 0, 3, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := draggeom.Landing(tc.slots, tc.from, tc.to, tc.reversed, axis); got != tc.want {
				t.Errorf("landing = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestNearest(t *testing.T) {
	for _, tc := range []struct {
		name     string
		slots    []slot
		from     int
		position float32
		reversed bool
		index    int
		distance float32
	}{
		{"variable extent", []slot{{0, 10}, {12, 25}, {39, 15}}, 0, 28, false, 1, 1},
		{"reversed extent", []slot{{44, 10}, {17, 25}, {0, 15}}, 1, 28, true, 0, 1},
		{"ties favor start even if it comes later", []slot{{0, 10}, {20, 10}}, 1, 10, false, 1, 10},
		{"other ties favor first candidate", []slot{{0, 10}, {20, 10}, {40, 10}}, 2, 10, false, 0, 10},
		{"empty", nil, -1, 5, false, -1, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, distance := draggeom.Nearest(tc.slots, tc.from, tc.position, tc.reversed, axis)
			if index != tc.index || distance != tc.distance {
				t.Errorf("nearest = (%d, %v), want (%d, %v)", index, distance, tc.index, tc.distance)
			}
		})
	}
}

func TestNeighborShift(t *testing.T) {
	for _, tc := range []struct {
		from, to int
		step     float32
		want     []float32
	}{
		{1, 3, 12, []float32{0, 0, -12, -12, 0}},
		{3, 1, 12, []float32{0, 12, 12, 0, 0}},
		{1, 3, -12, []float32{0, 0, 12, 12, 0}},
		{3, 1, -12, []float32{0, -12, -12, 0, 0}},
		{2, 2, 12, []float32{0, 0, 0, 0, 0}},
	} {
		for i, want := range tc.want {
			if got := draggeom.NeighborShift(i, tc.from, tc.to, tc.step); got != want {
				t.Errorf("slot %d, move %d → %d, step %v: shift = %v, want %v", i, tc.from, tc.to, tc.step, got, want)
			}
		}
	}
}
