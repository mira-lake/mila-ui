package diffviewercore

import (
	"math"
	"testing"
)

func TestSplitPairOffset(t *testing.T) {
	for _, longer := range []Side{SideNew, SideOld} {
		h := Hunk{0, 1, 0, 3}
		if longer == SideOld {
			h = Hunk{0, 3, 0, 1}
		}
		reads := 0
		read := func(side Side, line int) string {
			reads++
			if side == longer {
				return [...]string{"prep()", "check()", "return compute(alpha, gamma)"}[line]
			}
			return "return compute(alpha, beta)"
		}
		top := func(side Side, line int) float64 {
			if side != longer {
				line += 2
			}
			return float64(line * 20)
		}
		p := SplitWordProjectParams{WantOld: true, WantNew: true, Pane: PaneLayout{OldW: 300, NewX: 301, NewW: 300}, LineHeight: 20, LocalBottom: 80, CacheKey: SplitWordCacheKey{Inline: InlineWord}}
		var cache SplitWordCache
		project := func() []SplitWordHighlight {
			return ProjectSplitWordHighlights(nil, &cache, p, []Hunk{h}, top, read, testShape, false)
		}
		out := project()
		if len(out) != 2 || out[0].Rect.Y != 40 || out[1].Rect.Y != 40 || out[0].Rect.W+out[1].Rect.W != 9 {
			t.Errorf("longer side %d: %+v", longer, out)
		}
		reads = 0
		p.LocalTop = 40
		if len(project()) != 2 || reads != 0 {
			t.Errorf("warm viewport lost pair or reread %d lines", reads)
		}
	}
}

func TestSplitTextInsets(t *testing.T) {
	x, oldW, newW := ClassicSplitWordLayout((GutterMarks{}).Width(8, 0, 10, 10, true), 8, 300, 300, 10, true)
	if x != 26 || oldW != 270 || newW != 260 {
		t.Errorf("text inset and widths = %v %v %v", x, oldW, newW)
	}
	if w := SideWrapWidth(299.5, 46, 8, 10, true); w != 219 {
		t.Errorf("wrap width = %v", w)
	}
}

func TestProjectionInvalidInputs(t *testing.T) {
	top := func(_ Side, i int) float64 {
		if i < 0 {
			t.Errorf("negative line %d", i)
			return math.Inf(1)
		}
		return float64(i * 20)
	}
	read := func(s Side, i int) string {
		if s == SideOld {
			return "old"
		}
		return "new"
	}
	pane := PaneLayout{OldW: 300, NewX: 301, NewW: 300}
	hunks := []Hunk{{-1, 0, -1, 0}, {0, 1, 0, 1}}
	bands := ProjectGutterBands(nil, GutterProjectParams{WantNew: true, Pane: pane, GutterW: 46, LineHeight: 20, LocalBottom: 80}, hunks, nil, top, nil)
	if len(bands) != 1 {
		t.Errorf("bands = %v", bands)
	}
	p := SplitWordProjectParams{WantNew: true, Pane: pane, LineHeight: 20, LocalBottom: 80, CacheKey: SplitWordCacheKey{Inline: InlineWord}}
	for _, tw := range []float32{0, float32(math.NaN()), float32(math.Inf(1))} {
		p.TrackW = tw
		if got := ProjectSplitWordHighlights(nil, &SplitWordCache{}, p, hunks, top, read, testShape, false); len(got) != 1 {
			t.Errorf("track %v: %v", tw, got)
		}
		hunks = hunks[len(hunks)-1:]
	}
}

func TestIgnoreSpaceAdjacentWord(t *testing.T) {
	e := computePair("Name    oldValue", "Name newValue", SplitWordCacheKey{Inline: InlineWord}, true, 300, 300, testShape)
	if len(e.OldSpans) != 1 || e.OldSpans[0] != (SplitWordSpan{8, 16}) || len(e.NewSpans) != 1 || e.NewSpans[0] != (SplitWordSpan{5, 13}) {
		t.Errorf("changed fields = %+v", e)
	}
}

func TestGutterMarkColumns(t *testing.T) {
	for _, tc := range []struct {
		marks            GutterMarks
		numbered, hidden float32
	}{
		{GutterMarks{Any: true}, 46, 24},
		{GutterMarks{Any: true, OtherIcon: true}, 63, 41},
		{GutterMarks{Any: true, Bookmark: true, OtherIcon: true}, 67, 45},
	} {
		if w := tc.marks.Width(8, 20, 1, 1, false); w != tc.numbered {
			t.Errorf("%+v with numbers: %v", tc.marks, w)
		}
		if w := tc.marks.Width(8, 20, 1, 1, true); w != tc.hidden {
			t.Errorf("%+v without numbers: %v", tc.marks, w)
		}
	}
}

func TestConnectorBands(t *testing.T) {
	top := func(_ Side, i int) float64 { return float64(i * 20) }
	h := Hunk{9, 10, 19, 20}
	for _, side := range []Side{SideOld, SideNew} {
		y0, y1, ok := HunkSideBand(side, h, top)
		if !ok || y1-y0 != 20 {
			t.Errorf("side %v: %v..%v", side, y0, y1)
		}
	}
	h.NewEnd = h.NewStart
	y0, y1, ok := HunkSideBand(SideNew, h, top)
	if !ok || y0 != 380 || y1 != y0 {
		t.Errorf("deletion anchor %v..%v", y0, y1)
	}
}

func TestPairAlignmentBudgetAndInvalidation(t *testing.T) {
	var cache SplitWordCache
	cache.SyncKey(SplitWordCacheKey{})
	h := Hunk{10, 12, 20, 23}
	read := func(s Side, i int) string {
		if s == SideOld {
			return []string{"first value", "second value"}[i-10]
		}
		return []string{"new", "firstvalue!", "secondvalue!"}[i-20]
	}
	if base := cache.pairBase(h, read); base.NewLine != 21 {
		t.Fatalf("multiline pairing: %+v", base)
	}
	cache.SyncKey(SplitWordCacheKey{NewVer: 1})
	if base := cache.pairBase(h, func(Side, int) string { return "same" }); base.NewLine != 20 {
		t.Fatalf("stale pairing: %+v", base)
	}
	h.NewEnd = 2070 // Two rows across 2049 alignments exceed the budget.
	if base := cache.pairBase(h, func(Side, int) string { t.Fatal("read outside comparison budget"); return "" }); base.NewLine != 20 {
		t.Fatal(base)
	}
}

func projectAfterAsymmetricHunk(cache *SplitWordCache, dst []SplitWordHighlight, version uint64) (int, []SplitWordHighlight) {
	p := SplitWordProjectParams{
		WantOld: true, WantNew: true, Pane: PaneLayout{OldW: 300, NewX: 301, NewW: 300},
		LineHeight: 20, LocalBottom: 80, ScrollY: 5060 * 20,
		CacheKey: SplitWordCacheKey{Inline: InlineWord, NewVer: version},
	}
	reads := 0
	read := func(side Side, line int) string {
		if line < 5000 {
			reads++
		}
		if side == SideOld {
			return "return before"
		}
		return "return after"
	}
	out := ProjectSplitWordHighlights(dst, cache, p, []Hunk{{0, 60, 0, 120}, {5000, 5001, 5060, 5061}}, func(side Side, line int) float64 {
		if side == SideOld && line >= 60 {
			line += 60
		}
		return float64(line * 20)
	}, read, testShape, false)
	return reads, out
}

func TestSkipOffscreenAsymmetricPredecessor(t *testing.T) {
	var cache SplitWordCache
	for ver := uint64(1); ver <= 2; ver++ {
		reads, out := projectAfterAsymmetricHunk(&cache, nil, ver)
		if reads != 0 || len(out) != 2 {
			t.Errorf("version %d read %d offscreen lines, highlights=%v", ver, reads, out)
		}
	}
}

func BenchmarkSkipOffscreenAsymmetricPredecessor(b *testing.B) {
	var cache SplitWordCache
	var dst []SplitWordHighlight
	var version uint64
	for b.Loop() {
		version++
		_, dst = projectAfterAsymmetricHunk(&cache, dst, version)
	}
}
