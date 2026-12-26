package kernelbase

import (
	"math"
	"testing"
)

func TestClampVelocity(t *testing.T) {
	negZero := float32(math.Copysign(0, -1))
	for _, tc := range []struct {
		name      string
		v, maxAbs float32
		want      float32
	}{
		{"zero", 0, 20, 0},
		{"negative zero", negZero, 20, 0},
		{"within", 12, 20, 12},
		{"negative within", -12, 20, -12},
		{"exact positive bound", 20, 20, 20},
		{"exact negative bound", -20, 20, -20},
		{"positive clamp", 21, 20, 20},
		{"negative clamp", -21, 20, -20},
		{"positive infinity", float32(math.Inf(1)), 20, 20},
		{"negative infinity", float32(math.Inf(-1)), 20, -20},
		{"nan velocity", float32(math.NaN()), 20, 0},
		{"nan velocity infinite bound", float32(math.NaN()), float32(math.Inf(1)), 0},
		{"zero bound", 12, 0, 0},
		{"negative bound", 12, -1, 0},
		{"negative infinity bound", 12, float32(math.Inf(-1)), 0},
		{"nan bound", 12, float32(math.NaN()), 0},
		{"infinite bound positive inf", float32(math.Inf(1)), float32(math.Inf(1)), float32(math.Inf(1))},
		{"infinite bound negative inf", float32(math.Inf(-1)), float32(math.Inf(1)), float32(math.Inf(-1))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := ClampVelocity(tc.v, tc.maxAbs)
			if math.IsNaN(float64(got)) || got != tc.want {
				t.Errorf("ClampVelocity(%v, %v) = %v, want %v", tc.v, tc.maxAbs, got, tc.want)
			}
		})
	}
}

func TestInvalidSlotLandings(t *testing.T) {
	nan, inf := float32(math.NaN()), float32(math.Inf(1))
	for _, bad := range []SlotSpan{{nan, 10}, {-100, nan}, {-100, inf}, {-100, -inf}, {math.MaxFloat32, math.MaxFloat32}} {
		slots := []SlotSpan{{10, 10}, {100, 20}, bad}
		at := func(i int) SlotSpan { return slots[i] }
		if a, b := SlotsSpan(3, at); a != 10 || b != 120 {
			t.Errorf("with %+v span = (%v, %v), want (10,120)", bad, a, b)
		}
		if got := SlotLanding(3, at, 0, 2, false); got != 0 {
			t.Errorf("landing at %+v = %v, want 0", bad, got)
		}
		for _, tc := range []struct {
			pos  float32
			want int
		}{{0, 0}, {-inf, 0}, {inf, 1}, {-100, 0}} {
			if got := NearestSlot(3, at, 0, 2, tc.pos, 1000, 1000, false); got != tc.want {
				t.Errorf("with %+v pos %v nearest = %d, want %d", bad, tc.pos, got, tc.want)
			}
		}
	}
	at := func(int) SlotSpan { return SlotSpan{nan, 10} }
	if got := NearestSlot(3, at, 1, 0, 0, 1, 1, false); got != 1 {
		t.Errorf("all invalid: got %d, want source 1", got)
	}
	slots := []SlotSpan{{0, -5}, {10, 5}, {nan, 10}}
	if got := NearestSlot(3, func(i int) SlotSpan { return slots[i] }, 1, 2, 0, 0, 0, false); got != 0 {
		t.Errorf("valid origin: got %d, want 0", got)
	}
}

func TestNearestSlotExtremePositions(t *testing.T) {
	for _, reversed := range []bool{false, true} {
		sign := float32(1)
		if reversed {
			sign = -1
		}
		at := func(i int) SlotSpan { return SlotSpan{sign * float32(i*10), 10} }
		for _, tc := range []struct {
			from, current int
			pos, cap      float32
			want          int
		}{
			{0, 0, math.MaxFloat32, 0, 2},
			{2, 2, -math.MaxFloat32, 0, 0},
			{0, 1, math.MaxFloat32, 9, 2},
			{0, 1, math.MaxFloat32, 10, 1},
			{2, 2, 15, 0, 2},
			{0, 0, 15, 0, 1},
		} {
			if got := NearestSlot(3, at, tc.from, tc.current, sign*tc.pos, tc.cap, 1, reversed); got != tc.want {
				t.Errorf("reversed=%v %+v: got %d", reversed, tc, got)
			}
		}
	}
}
