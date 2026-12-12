package heatmap

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"testing"
)

func TestCalendarCollectionKeys(t *testing.T) {
	keys := []fmt.Stringer{
		cellKey{0, "2025-03-01"}, cellKey{math.MaxUint64, "2025-03-01"}, cellKey{0, "2025-03-02"},
		monthLabel{"Mar", 0, 20}, monthLabel{"Mar", 60, 20}, monthLabel{"Mar", 0, math.Nextafter32(20, 21)},
		monthLabel{strings.Repeat("month\n\x00", 128), 0, 20},
	}
	valid := regexp.MustCompile(`^heatmap-(month|cell)-h-[0-9a-f]{16}$`)
	seen := make(map[string]bool)
	for _, k := range keys {
		got := fmt.Sprint(k)
		if !valid.MatchString(got) || seen[got] {
			t.Errorf("invalid or repeated %T key %q", k, got)
		}
		seen[got] = true
	}
	negativeZero := float32(math.Copysign(0, -1))
	a, b := monthLabel{"Mar", negativeZero, 20}, monthLabel{"Mar", 0, 20}
	if a != b || fmt.Sprint(a) != fmt.Sprint(b) {
		t.Fatal("equal month labels produced different keys")
	}
}
