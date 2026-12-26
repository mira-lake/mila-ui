package textdiffcore

import (
	"math/rand"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/go-text/typesetting/segmenter"
)

func verify(t *testing.T, a, b string, words bool) Result {
	t.Helper()
	r, err := Compare(a, b, words)
	if err != nil {
		t.Fatal(err)
	}
	verifySegments(t, a, b, r.Segments)
	return r
}

func verifySegments(t *testing.T, a, b string, segs []Segment) {
	t.Helper()
	var old, next strings.Builder
	x, y := 0, 0
	for _, s := range segs {
		if s.Kind < Equal || s.Kind > Insert || s.Text == "" || s.OldStart != x || s.NewStart != y {
			t.Fatalf("invalid segment: %+v", s)
		}
		if s.Kind != Insert {
			old.WriteString(s.Text)
			x += utf8.RuneCountInString(s.Text)
		}
		if s.Kind != Delete {
			next.WriteString(s.Text)
			y += utf8.RuneCountInString(s.Text)
		}
		if s.OldEnd != x || s.NewEnd != y {
			t.Fatalf("wrong offsets: %+v", s)
		}
	}
	if old.String() != a || next.String() != b {
		t.Fatalf("lost input: %q -> %q, segments=%+v", a, b, segs)
	}
}

func FuzzCompareAndRefine(f *testing.F) {
	f.Add("e\u0301\r\n🇨🇳", "é\n🇨🇦", false)
	f.Add("👩‍💻.", "👩‍💻. More.", true)
	f.Add("\u0600  !", "\u0600   !", true)
	f.Fuzz(func(t *testing.T, old, next string, words bool) {
		if len(old)+len(next) > 1024 {
			return
		}
		r, err := Compare(old, next, words)
		if !utf8.ValidString(old) || !utf8.ValidString(next) {
			if err == nil {
				t.Fatal("accepted invalid UTF-8")
			}
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		boundaries := func(text string) map[int]bool {
			ends := map[int]bool{0: true}
			var seg segmenter.Segmenter
			seg.InitWithString(text)
			it := seg.GraphemeIterator()
			for it.Next() {
				g := it.Grapheme()
				ends[g.Offset+len(g.Text)] = true
			}
			return ends
		}
		a, b := boundaries(old), boundaries(next)
		check := func(segs []Segment) {
			verifySegments(t, old, next, segs)
			for _, s := range segs {
				if !a[s.OldEnd] || !b[s.NewEnd] {
					t.Fatalf("split a grapheme in %q -> %q at %+v", old, next, s)
				}
			}
		}
		check(r.Segments)
		if words && !r.Coarse {
			check(RefineWordSegments(r.Segments).Segments)
		}
	})
}

func TestUnicodeWhitespaceAndReconstruction(t *testing.T) {
	pairs := [][2]string{{"", ""}, {"", "新增"}, {"删除", ""}, {" a\r\n\t正文  ", " a\n\t正文 \n"}, {"我们明天发布。", "我们下周发布。"}, {"cafe\u0301 👨‍👩‍👧‍👦 🇨🇳 👍🏽", "café 👩‍👩‍👧‍👦 🇬🇧 👍🏻"}, {"hello world", "hello worlds"}, {"a a a", "a b a"}}
	for _, words := range []bool{false, true} {
		for _, p := range pairs {
			verify(t, p[0], p[1], words)
		}
	}
	rng := rand.New(rand.NewSource(19))
	units := []string{"中", "a", " ", "\n", "👩‍💻", "e\u0301", "\t", "é", "。"}
	for i := 0; i < 200; i++ {
		var a, b strings.Builder
		for j := 0; j < 30; j++ {
			u := units[rng.Intn(len(units))]
			a.WriteString(u)
			if rng.Intn(4) != 0 {
				b.WriteString(u)
			}
			if rng.Intn(4) == 0 {
				b.WriteString(units[rng.Intn(len(units))])
			}
		}
		verify(t, a.String(), b.String(), i%2 == 0)
	}
}

func TestClustersAndEnglishWordsRemainWhole(t *testing.T) {
	for _, words := range []bool{false, true} {
		r := verify(t, "Hi 👨‍👩‍👧‍👦 e\u0301 🇨🇳", "Hi 👩‍👩‍👧‍👦 o\u0301 🇬🇧", words)
		for _, s := range r.Segments {
			for _, fragment := range []string{"👨", "👩", "\u0301", "🇨"} {
				if s.Text == fragment {
					t.Fatalf("split grapheme: %+v", s)
				}
			}
		}
	}
	r := verify(t, "launch tomorrow", "launch tonight", true)
	if len(r.Segments) != 3 || r.Segments[1].Text != "tomorrow" || r.Segments[2].Text != "tonight" {
		t.Fatalf("word split: %+v", r)
	}
}

func TestBoundedFallbackAndLocalChanges(t *testing.T) {
	r := verify(t, strings.Repeat("甲", 2000), strings.Repeat("乙", 2000), false)
	if !r.Coarse {
		t.Fatal("large changed region must be coarse")
	}
	prefix, suffix := strings.Repeat("共同", 5000), strings.Repeat("结尾", 5000)
	r = verify(t, prefix+"甲"+suffix, prefix+"乙"+suffix, false)
	if r.Coarse {
		t.Fatal("local change should keep fine detail")
	}
	for _, s := range []string{"\xff", strings.Repeat("x", (256<<10)+1)} {
		if _, err := Compare(s, "", true); err == nil {
			t.Fatal("invalid input accepted")
		}
	}
}

func TestFineComparisonBudgetBoundaries(t *testing.T) {
	for _, tc := range []struct {
		oldCount, newCount int
		coarse             bool
	}{
		{8191, 1, false},
		{8192, 1, true},
		{8192, 0, false},
		{0, 8193, true},
		{1024, 1024, false},
		{1024, 1025, true},
	} {
		old, next := strings.Repeat("甲", tc.oldCount), strings.Repeat("乙", tc.newCount)
		for _, edges := range [][2]string{{"", ""}, {"heading\r\n共", "同\nending"}} {
			r := verify(t, edges[0]+old+edges[1], edges[0]+next+edges[1], false)
			if r.Coarse != tc.coarse {
				t.Errorf("%d by %d tokens with edges %q: coarse = %v, want %v", tc.oldCount, tc.newCount, edges, r.Coarse, tc.coarse)
			}
		}
	}
}

func TestParagraphEditRuns(t *testing.T) {
	for _, tc := range []struct{ name, prefix, deleted, inserted, suffix string }{
		{"last line", "a\n", "b", "c", ""},
		{"last CRLF line", "a\r\n", "b", "c", ""},
		{"last Unicode line", "a\u2028", "b", "c", ""},
		{"delete entire text", "", "a\nb", "", ""},
		{"insert entire text", "", "", "a\nb", ""},
		{"insert blank line", "α\r", "", "\r", "尾"},
		{"delete blank line", "🇨🇳\n\n", "\n", "", "尾"},
		{"shared CR", "字\nA", "\r", "\r\n", "\u0301tail"},
		{"shared LF", "字\n", "\r\n", "\n", " \t尾"},
		{"combining marks", "中\u2028 \t", "e\u0301", "e\u0308", "\u2029\t尾"},
		{"flag pairs", "首\u0085", "🇨🇳", "🇨🇦", "🇬🇧\f尾"},
		{"joined emoji", "首\v", "👩‍💻", "👩‍🔧", "\r尾"},
		{"shared separator bytes", "首\n", "\u2028", "\u2029", "\n尾"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, words := range []bool{false, true} {
				old, next := tc.prefix+tc.deleted+tc.suffix, tc.prefix+tc.inserted+tc.suffix
				r := verify(t, old, next, words)
				got := r.Segments
				for _, want := range []Segment{
					{Kind: Equal, Text: tc.prefix}, {Kind: Delete, Text: tc.deleted},
					{Kind: Insert, Text: tc.inserted}, {Kind: Equal, Text: tc.suffix},
				} {
					if want.Text == "" {
						continue
					}
					if len(got) == 0 || got[0].Kind != want.Kind || got[0].Text != want.Text {
						t.Fatalf("words=%t: want run %v %q, got %+v", words, want.Kind, want.Text, r.Segments)
					}
					got = got[1:]
				}
				if len(got) != 0 || r.Coarse {
					t.Fatalf("words=%t: unexpected result %+v", words, r)
				}
			}
		})
	}
}

func TestUnchangedLinesDoNotIncreaseEditAllocations(t *testing.T) {
	for _, sep := range []string{"\n", "\r\n", "\r", "\v", "\f", "\u0085", "\u2028", "\u2029"} {
		for _, words := range []bool{false, true} {
			allocs := func(lines int) float64 {
				edge := strings.Repeat("same 字 👩‍💻"+sep, lines)
				old, next := edge+"old"+sep+edge, edge+"new"+sep+edge
				return testing.AllocsPerRun(3, func() {
					if _, err := Compare(old, next, words); err != nil {
						t.Fatal(err)
					}
				})
			}
			short, long := allocs(2), allocs(256)
			if long > short {
				t.Errorf("break=%q words=%t: extending the equal lines grew allocations from %.0f to %.0f", sep, words, short, long)
			}
		}
	}
}

func TestEqualInputsRetainRangesAndValidation(t *testing.T) {
	for _, words := range []bool{false, true} {
		for _, text := range []string{"", " \t正文 e\u0301 👩‍💻\r\n  ", strings.Repeat("x", 256<<10)} {
			r := verify(t, text, text, words)
			if r.Coarse {
				t.Fatal("equal input reported a coarse comparison")
			}
			if text == "" {
				if r.Segments != nil {
					t.Fatal("empty comparison changed its nil segment representation")
				}
				continue
			}
			n := utf8.RuneCountInString(text)
			want := Segment{Kind: Equal, Text: text, OldEnd: n, NewEnd: n}
			if len(r.Segments) != 1 || r.Segments[0] != want {
				t.Fatalf("equal comparison lost its exact run or ranges: %+v", r)
			}
		}
		for _, invalid := range []string{"\xff", strings.Repeat("x", (256<<10)+1)} {
			if _, err := Compare(invalid, invalid, words); err == nil {
				t.Fatal("equal input bypassed validation")
			}
		}
	}
}

func TestWordRewritesDoNotAnchorOnlyOnSpaces(t *testing.T) {
	for _, pair := range [][2]string{
		{"We are really excited", "Starting next week"},
		{"old \tphrase\r\n", "new  wording\r\n"},
		{"前 old word 后", "前 new text 后"},
	} {
		r := verify(t, pair[0], pair[1], true)
		for _, s := range r.Segments {
			if s.Kind == Equal && strings.Trim(s.Text, " \t") == "" {
				t.Fatalf("unrelated words aligned only on whitespace: %+v", r)
			}
		}
	}
	verify(t, "x"+strings.Repeat(" ", 50000)+"old", "x"+strings.Repeat(" ", 50000)+"new", true)
}

func TestWordGapRuns(t *testing.T) {
	middle := strings.Repeat("界 ", 500) + "café"
	old, next := " "+middle+" ", "\t"+middle+"\t"
	got := verify(t, old, next, true)
	for i := 1; i < len(got.Segments); i++ {
		if got.Segments[i].Kind == got.Segments[i-1].Kind {
			t.Errorf("adjacent runs at %d of %d", i, len(got.Segments))
			break
		}
	}
	if n := testing.AllocsPerRun(5, func() { Compare(old, next, true) }); n > 200 {
		t.Errorf("word gaps allocated %.1f objects", n)
	}
}
