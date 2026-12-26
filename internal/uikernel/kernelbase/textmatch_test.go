package kernelbase

import (
	"strconv"
	"strings"
	"testing"
)

func BenchmarkCompareLowerFirstDifference(b *testing.B) {
	for _, n := range []int{64, 65536, 262144} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			x, y := "a"+strings.Repeat("X", n), "b"+strings.Repeat("Y", n)
			for b.Loop() {
				for range 1000 {
					CompareLower(x, y)
				}
			}
		})
	}
}

func TestContainsLowerLongNeedle(t *testing.T) {
	if !ContainsLower("ik", "İK") || !ContainsLower("Ⱥ", "ⱥ") {
		t.Fatal("lowercase mapping can change UTF-8 byte length")
	}
	needle := strings.Repeat("K", 1024)
	if got := testing.AllocsPerRun(10, func() { ContainsLower("K", needle) }); got != 0 {
		t.Errorf("long needle allocated %v times, want 0", got)
	}
}
