package markdown

import (
	"math"
	"os"
	"os/exec"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
)

func TestGuardDelimiterConsumption(t *testing.T) {
	for _, src := range []string{
		strings.Repeat("*a [x](b*) ", 80) + "mid" + strings.Repeat(" z*", 80),
		strings.Repeat("*a [x](b \"c*\") ", 80) + "mid" + strings.Repeat(" z*", 80),
		"한" + strings.Repeat("*", 130) + ".x" + strings.Repeat("*", 130),
		strings.Repeat("*", 128) + strings.Repeat("x* ", 128),
		strings.Repeat("*a ", 80) + "[x](invalid " + strings.Repeat(" z*", 80),
	} {
		if d := maxInlineDepth(parser.Parse(guardInlineDepth(src)).Inlines(1)); d > 64 {
			t.Errorf("%.18q depth %d", src, d)
		}
	}
	for _, src := range []string{strings.Repeat("*", 128) + "x" + strings.Repeat("*", 128), strings.Repeat("[x](b*) ", 100)} {
		if guardInlineDepth(src) != src {
			t.Error("modified shallow input")
		}
	}
}

func TestRailRecursiveKey(t *testing.T) {
	if os.Getenv("RAIL_TEST_CHILD") == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestRailRecursiveKey$")
		cmd.Env = append(os.Environ(), "RAIL_TEST_CHILD=1")
		if err := cmd.Run(); err != nil {
			t.Fatal(err)
		}
		return
	}
	debug.SetMaxStack(1 << 20)
	k := map[string]any{}
	k["self"] = k
	var sc FocusRailScope
	a, _ := sc.allocateTrackKey(k)
	b, _ := sc.allocateTrackKey(k)
	if a == b {
		t.Fatal("duplicate key")
	}
}

func TestRailKeyReuse(t *testing.T) {
	var sc FocusRailScope
	first, free := sc.allocateTrackKey("item")
	other, _ := sc.allocateTrackKey("item#1")
	second, release := sc.allocateTrackKey("item")
	free()
	again, _ := sc.allocateTrackKey("item")
	release()
	next, _ := sc.allocateTrackKey("item")
	if first != again || second != next || other == second {
		t.Fatal(first, other, second, again, next)
	}
	if n := testing.AllocsPerRun(2, func() {
		var sc FocusRailScope
		for range 100 {
			sc.allocateTrackKey("item")
		}
	}); n > 1000 {
		t.Errorf("%g allocations for 100 siblings", n)
	}
}

func BenchmarkDuplicateTracks(b *testing.B) {
	for b.Loop() {
		var sc FocusRailScope
		for range 1000 {
			sc.allocateTrackKey("item")
		}
	}
}

func BenchmarkTrailingSpace(b *testing.B) {
	src := "{}" + strings.Repeat(" ", 16<<20)
	for b.Loop() {
		FormatJSON(src)
	}
}

func TestTrailingSpaceBudget(t *testing.T) {
	for _, limit := range []int{5, 6} {
		n, ok := projectedJSONIndentSize("  {} \r\n\t", limit)
		if ok != (limit == 6) || n != 6 {
			t.Errorf("limit %d got %d %v", limit, n, ok)
		}
	}
}

func TestPaddingFinite(t *testing.T) {
	for _, v := range []float64{math.NaN(), math.Inf(1)} {
		if finiteMarkdownTheme(nativemd.Theme{InlineCodePadding: float32(v)}).InlineCodePadding != 0 {
			t.Error(v)
		}
	}
}

func TestFenceLineEdit(t *testing.T) {
	var st State
	src := ui.NewSignal("a b\n\n~~~go\nneedle\n~~~")
	tt := ui.NewTester(func() { Reader(&st, src, ReaderOptions{Find: true, Height: 200}) }, 420, 320)
	defer tt.Close()
	tt.Frame()
	st.SetFindOpen(true)
	st.SetFindQuery("needle")
	for _, step := range []string{"initial", "edit", "wrap"} {
		if step == "edit" {
			src.Set("a\nb\n\n~~~go\nneedle\n~~~")
		}
		if step == "wrap" {
			st.SetWrapCode(!st.WrapCode())
		}
		for range 4 {
			tt.Frame()
		}
		if len(st.find.matches) != 1 {
			t.Fatal("missing match")
		}
		m := st.find.matches[0]
		e := st.find.sorted[m.entryIdx]
		if _, ok := st.find.codeMatchRects(e, m, st.Native.Theme, st.WrapCode()); !ok {
			t.Errorf("%s missing body at %d", step, e.sourceLine)
		}
	}
}

func TestDisabledEscape(t *testing.T) {
	var st State
	st.SetFindOpen(true)
	f := mountedFind{st: &st, enabledNow: func() bool { return false }, isCurrentOwner: func() bool { return true }, canFocus: func() bool { return false }}
	if f.handleKey(nil, ui.KeyEvent{Key: ui.KeyEscape}) {
		t.Fatal("inactive reader consumed Escape")
	}
}

func TestStreamingTableWork(t *testing.T) {
	var st State
	st.streamingActive = true
	p := &resolvedReaderPresentation{theme: &nativemd.Theme{}}
	st.fitTables(p, "a | b\n---|---\n1|2", tableViewport{hostWidth: 500})
	if st.parsed != nil {
		t.Error("parsed tables during stream")
	}
	st.streamingActive = false
	st.fitTables(p, "a | b\n---|---\n1|2", tableViewport{})
	if len(st.tableFit.cols) != 1 {
		t.Error("missing settled table")
	}
}

func BenchmarkStreamPipes(b *testing.B) {
	var st State
	st.streamingActive = true
	p := &resolvedReaderPresentation{theme: &nativemd.Theme{}}
	src := strings.Repeat("word | text\n\n", 3000)
	docs := []string{src + "abc", src + "xyz"}
	i := 0
	for b.Loop() {
		st.fitTables(p, docs[i%2], tableViewport{hostWidth: 500})
		i++
	}
}

func BenchmarkFlowExternalLinks(b *testing.B) {
	src := strings.Repeat("- Heading\n\n[example](https://example.org)\n\n", 1200)
	th := &nativemd.Theme{}
	for b.Loop() {
		splitFlow(parser.Parse(src), th)
	}
}

func TestCachedCodeShape(t *testing.T) {
	e := findBlockEntry{kind: findBlockCode, plain: "x"}
	if n := testing.AllocsPerRun(10, func() { e.ensureLayout(400, nil, false, false) }); n != 0 {
		t.Errorf("%g allocations", n)
	}
}

func BenchmarkCachedCodeShape(b *testing.B) {
	e := findBlockEntry{kind: findBlockCode, plain: strings.Repeat("x\n", 10000)}
	e.ensureLayout(400, nil, false, false)
	for b.Loop() {
		for range 10000 {
			e.ensureLayout(400, nil, false, false)
		}
	}
}

func TestFlowLinkPreflight(t *testing.T) {
	src := strings.Repeat("- Heading\n\n[example](https://example.org)\n\n", 120)
	th := &nativemd.Theme{}
	if d := splitFlow(parser.Parse(src+"[local](#top)"), th); d != nil {
		t.Error("split anchor link")
	}
	plain := strings.ReplaceAll(src, "](", "x(")
	base := testing.AllocsPerRun(3, func() { splitFlow(parser.Parse(plain), th) })
	if n := testing.AllocsPerRun(3, func() { splitFlow(parser.Parse(src), th) }); n-base > 0 {
		t.Errorf("extra allocations %g", n-base)
	}
}

func TestVisibleAnchorBoundaries(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"x<a name='spot'></a>y", "xy"},
		{"x<a id='spot' href='target'>y</a>", "x<a id='spot' href='target'>y</a>"},
		{"x</a>y", "x</a>y"},
		{"x<a name='spot'/>y</a>", "xy</a>"},
	} {
		plain, _, _ := extractInlineVisible(parser.Parse(tc.input), 1, nil, 0)
		if plain != tc.want {
			t.Errorf("%q got %q", tc.input, plain)
		}
	}
}
