package diffviewercore

import "testing"

func TestConnectorPanes(t *testing.T) {
	pane := ComputePaneLayout(0, 800, 40, 8, 0, 40, 0, 56, false, true)
	if pane.OldW != 372 || pane.NewX != 428 || pane.NewW != 372 {
		t.Error(pane)
	}
}

func TestInlineGranularity(t *testing.T) {
	var c SplitWordCache
	for _, tc := range []struct {
		mode InlineMode
		want int
	}{{InlineWord, 3}, {inlineWordAlt, 2}, {inlineWordLine, 1}} {
		p := SplitWordProjectParams{WantOld: true, Pane: PaneLayout{OldW: 400}, LineHeight: 20, LocalBottom: 80, CacheKey: SplitWordCacheKey{Inline: tc.mode}}
		out := ProjectSplitWordHighlights(nil, &c, p, []Hunk{{OldEnd: 1, NewEnd: 1}}, func(_ Side, i int) float64 { return float64(i * 20) }, func(s Side, _ int) string {
			if s == SideOld {
				return "aa.bb middle cc"
			}
			return "xx.yy middle zz"
		}, testShape, false)
		if len(out) != tc.want {
			t.Errorf("mode %v: %v", tc.mode, out)
		}
	}
}

func TestIgnoreSpace(t *testing.T) {
	var c SplitWordCache
	p := SplitWordProjectParams{WantOld: true, Pane: PaneLayout{OldW: 400}, LineHeight: 20, LocalBottom: 80, CacheKey: SplitWordCacheKey{Inline: InlineChar}}
	out := ProjectSplitWordHighlights(nil, &c, p, []Hunk{{OldEnd: 1, NewEnd: 1}}, func(_ Side, i int) float64 { return float64(i * 20) }, func(s Side, _ int) string {
		if s == SideOld {
			return "return  a + b"
		}
		return "return a + c"
	}, testShape, true)
	if len(out) != 1 {
		t.Errorf("space highlighted alongside changed letter: %v", out)
	}
}

func testShape(s string) (float32, func([]SplitWordSpan, int, int) []SplitWordSpan) {
	return float32(len(s)), func(dst []SplitWordSpan, start, end int) []SplitWordSpan {
		return append(dst, SplitWordSpan{X0: float32(start), X1: float32(end)})
	}
}
