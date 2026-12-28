package diffviewercore

import (
	"math"
	"strings"
	"testing"
)

func TestNormalizedScopeContext(t *testing.T) {
	var c ScopeHintCache
	c.RebuildPrefix(1, 1, -1, nil, 0, nil)
	if c.NeedsRebuild(1, 1, -1) || c.NeedsRebuild(1, 1, 0) || !c.NeedsRebuild(1, 1, 1) {
		t.Error("negative context should share zero context")
	}
}

func BenchmarkNegativeScopeContext(b *testing.B) {
	var c ScopeHintCache
	hunks := []Hunk{{0, 1, 0, 1}, {1000, 1001, 1000, 1001}}
	source := strings.Repeat("step()\n", 1001)
	for b.Loop() {
		if c.NeedsRebuild(1, 1, -1) {
			c.RebuildPrefix(1, 1, -1, hunks, 1001, func(int) string { return source })
		}
	}
}

func TestPeakCacheReset(t *testing.T) {
	s := StatsCache{Hunks: make([]Hunk, 16384)}
	c := ScopeHintCache{allGaps: make([]ScopeGapSpan, 16384), hints: make(map[int]ScopeGapHint), matchScratch: make(map[int]scopeGapMatch)}
	for i := range c.allGaps {
		c.hints[i] = ScopeGapHint{}
		c.matchScratch[i] = scopeGapMatch{}
	}
	s.Reset()
	c.Reset()
	if cap(s.Hunks) != 0 || cap(c.allGaps) != 0 || c.hints != nil || c.matchScratch != nil {
		t.Error("oversized cache retained after a source change")
	}
}

func BenchmarkRetainedHunks(b *testing.B) {
	s := StatsCache{Hunks: make([]Hunk, 16384)}
	for b.Loop() {
		s.Reset()
	}
	b.ReportMetric(float64(cap(s.Hunks)), "retained-hunks")
}

func TestDirectoryInvalidWidth(t *testing.T) {
	dir := strings.Repeat("parent/", 30) + "leaf"
	got, cut := CompactDirectoryPath(dir, 500, 50, func(string) float32 { return float32(math.NaN()) })
	if !cut || got != "…/leaf" {
		t.Errorf("invalid measure kept %q", got)
	}
}

func TestDirectoryZeroBudgetCrossing(t *testing.T) {
	var c RowMeasureCache
	for _, w := range []float32{476.25, 476, 476.25} {
		_, _, got, _ := c.Resolve(FontKey{}, "file", "one/two/leaf", w, 0, 0, 0, true, false, func(string) float32 { return 400 }, func(string) float32 { return 80 })
		want := "…/leaf"
		if w == 476 {
			want = "one/two/leaf"
		}
		if got != want {
			t.Errorf("width %v: got %q want %q", w, got, want)
		}
	}
}
