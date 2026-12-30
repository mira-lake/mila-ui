package paintutil

import (
	"testing"

	s "github.com/egoist/mygo/style"
)

func TestListPairsLimitAndReuse(t *testing.T) {
	pairs := make(listPairs)
	fallback := listPaint{s.Palette.Focus.Alpha(.21), s.Palette.Text, s.Palette.Focus}
	current := listPaint{s.RGB(10, 20, 30), s.RGB(230, 220, 210), s.RGB(100, 180, 220)}
	first := pairs.pair(current, fallback, true, s.LightDark)
	for i, c := range first {
		if l, d, ok := c.Pair(); !ok || l != fallback[i] || d != current[i] {
			t.Fatal("expected a palette fallback and the original dark color")
		}
	}
	// Model other registrations without consuming the process-wide color pool.
	for i := 0; len(pairs) < maxListPairs; i++ {
		pairs[[2]s.Color{s.RGB(uint8(i), 0, 0), s.Palette.Text}] = first[0]
	}
	unexpected := func(s.Color, s.Color) s.Color { t.Fatal("registered past the limit"); return s.Color{} }
	if got := pairs.pair(current, fallback, true, unexpected); got != first {
		t.Fatal("lost a cached palette")
	}
	current[2] = s.RGB(0, 100, 200)
	if got := pairs.pair(current, fallback, true, unexpected); got != current {
		t.Fatal("partially adapted a palette past the limit")
	}
}

func TestListPairsRejectNativeExhaustion(t *testing.T) {
	current := listPaint{s.RGB(20, 30, 40), s.RGB(230, 220, 210), s.RGB(100, 180, 220)}
	fallback := listPaint{s.Palette.Focus.Alpha(.21), s.Palette.Text, s.Palette.Focus}
	pairs := make(listPairs)
	got := pairs.pair(current, fallback, true, func(light, dark s.Color) s.Color {
		if light == s.Palette.Text {
			return light
		}
		return s.LightDark(light, dark)
	})
	if got != current || len(pairs) != 1 {
		t.Fatalf("native overflow left a partial palette %v, %d pairs", got, len(pairs))
	}
}
