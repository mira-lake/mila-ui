package diffviewercore

import (
	"strings"
	"unicode"
)

// pairBase returns the first paired lines. The longer side may start
// with unpaired changes, even when connectors suppress filler rows.
func (c *SplitWordCache) pairBase(h Hunk, read func(Side, int) string) SplitWordPairKey {
	base := SplitWordPairKey{h.OldStart, h.NewStart}
	oldN, newN := h.OldEnd-h.OldStart, h.NewEnd-h.NewStart
	count := min(oldN, newN)
	extra := max(oldN, newN) - count
	// Match the editor's comparison budget without multiplying line counts.
	if extra == 0 || extra >= 4096 || count > 4096/(extra+1) {
		return base
	}
	if cached, ok := c.bases[h]; ok {
		return cached
	}
	short, long := SideOld, SideNew
	if oldN > newN {
		short, long = long, short
	}
	offset := alignmentOffset(h, short, long, count, extra, read)
	if long == SideOld {
		base.OldLine += offset
	} else {
		base.NewLine += offset
	}
	if c.bases == nil {
		c.bases = make(map[Hunk]SplitWordPairKey)
	} else if len(c.bases) >= MaxSplitWordCachePairs {
		clear(c.bases)
	}
	c.bases[h] = base
	return base
}

// Only move the alignment when the average gain exceeds half a line.
// Read each line once and discard normalized text after scoring.
func alignmentOffset(h Hunk, short, long Side, count, extra int, read func(Side, int) string) int {
	a, _ := h.lines(short)
	b, _ := h.lines(long)
	normalize := func(side Side, line int) string {
		return strings.Map(func(r rune) rune {
			if unicode.IsSpace(r) {
				return -1
			}
			return r
		}, read(side, line))
	}
	fixed := make([]string, count)
	for i := range fixed {
		fixed[i] = normalize(short, a+i)
	}
	scores := make([]float64, extra+1)
	for j := 0; j < count+extra; j++ {
		line := normalize(long, b+j)
		for offset := max(0, j-count+1); offset <= min(j, extra); offset++ {
			scores[offset] += edgeSimilarity(fixed[j-offset], line)
		}
	}
	best := 0
	for offset, score := range scores {
		if score > scores[best]+float64(count)/2 {
			best = offset
		}
	}
	return best
}

func edgeSimilarity(a, b string) float64 {
	if a == b {
		return 1
	}
	n := min(len(a), len(b))
	shared := 0
	for shared < n && a[shared] == b[shared] {
		shared++
	}
	for i := 1; shared < n && a[len(a)-i] == b[len(b)-i]; i++ {
		shared++
	}
	return float64(shared) / float64(max(len(a), len(b)))
}
