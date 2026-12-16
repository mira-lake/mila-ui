package threadcore

import "testing"

func TestNextEpochWraparoundClearsMarks(t *testing.T) {
	marks := []uint32{5, 10, 42}
	gen := ^uint32(0) // math.MaxUint32
	got := nextEpoch(&gen, marks)
	if got != 1 || gen != 1 {
		t.Fatalf("wrapped nextEpoch = (%d, gen=%d), want (1, 1)", got, gen)
	}
	for i, m := range marks {
		if m != 0 {
			t.Fatalf("marks[%d] = %d after wraparound, want 0", i, m)
		}
	}
}
