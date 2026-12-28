package markdown

import (
	"context"
	"math"
	"os"
	"os/exec"
	"runtime/debug"
	"strings"
	"testing"
	"testing/synctest"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
)

func TestGuardDelimiterConsumption(t *testing.T) {
	for _, src := range []string{
		strings.Repeat("[ [x](y) ](*a) ", 80) + "mid" + strings.Repeat(" z*", 80),
		strings.Repeat("*a [x](b*\r\n) ", 80) + "mid" + strings.Repeat(" z*", 80),
		strings.Repeat("*a [x](b*\r) ", 80) + "mid" + strings.Repeat(" z*", 80),
		"a**b c* d* " + strings.Repeat("*a ", 64) + "mid" + strings.Repeat(" z*", 64) + " z**",
		strings.Repeat("a**b c* d* ", 80) + "mid" + strings.Repeat(" z**", 80),
		strings.Repeat(`\![ [x](y) ](*a) `, 80) + "mid" + strings.Repeat(" z*", 80),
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
	for _, src := range []string{strings.Repeat("*", 128) + "x" + strings.Repeat("*", 128), strings.Repeat("[x](b*) ", 100), strings.Repeat("![ [x](y) ](*a) ", 80)} {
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
	for _, heading := range []string{"- Heading", "# Heading"} {
		b.Run(heading, func(b *testing.B) {
			src := strings.Repeat(heading+"\n\n[example](https://example.org)\n\n", 1200)
			th := &nativemd.Theme{}
			for b.Loop() {
				splitFlow(parser.Parse(src), th)
			}
		})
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
	src := strings.Repeat("# Heading\n\n[example](https://example.org)\n\n", 120)
	th := &nativemd.Theme{}
	for _, dest := range []string{"#top", "<#top>", "\\#top", "&#35;top", " \n#top"} {
		if d := splitFlow(parser.Parse(src+"[local]("+dest+")"), th); d != nil {
			t.Errorf("split anchor link %q", dest)
		}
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

func churnRail() {
	var sc FocusRailScope
	_, free := sc.allocateTrackKey("item")
	for range 200 {
		sc.allocateTrackKey("item")
	}
	for range 100 {
		free()
		_, free = sc.allocateTrackKey("item")
		sc.allocateTrackKey("item")
	}
}
func TestRailChurn(t *testing.T) {
	if n := testing.AllocsPerRun(2, churnRail); n > 3000 {
		t.Errorf("%g allocations", n)
	}
}
func BenchmarkRailChurn(b *testing.B) {
	for b.Loop() {
		churnRail()
	}
}
func BenchmarkLeadingSpace(b *testing.B) {
	src := strings.Repeat(" ", 16<<20) + "{}"
	for b.Loop() {
		FormatJSON(src)
	}
}
func BenchmarkGuardLinks(b *testing.B) {
	src := strings.Repeat("**see** [example](https://example.org) ", 1200)
	for b.Loop() {
		guardInlineDepth(src)
	}
}

func TestMathNoWrap(t *testing.T) {
	e := findBlockEntry{kind: findBlockMath, parserKind: parser.MathBlock, plain: strings.Repeat("x + ", 100) + "y"}
	if l := e.ensureLayout(100, nil, false, true); len(l.Lines) != 1 {
		t.Errorf("formula wrapped to %d lines", len(l.Lines))
	}
}

func overlayFixture(t testing.TB, n int) (*ui.Tester, *findBlockEntry) {
	t.Helper()
	e := &findBlockEntry{kind: findBlockCode, plain: strings.Repeat("x\n", n)}
	f := readerFind{overlayEntries: []*findBlockEntry{e}, matchesByEntry: map[uint64][]findMatch{0: appendLiteralMatches(nil, e.plain, "x", 0, -1, 1)}}
	tt := ui.NewTester(func() {
		e.el = ui.Column().Style(s.Width(400), s.Height(float32(n)*24), s.NoShrink(true))
		f.registerCodeBody(func() int { return 0 }, e.el)
		e.el.Draw(func(p *ui.Painter, r ui.Rect) {
			r.H = 100
			f.paintOverlayBlocks(p, r, 1, nil, nil, false, false)
		})
	}, 400, 200)
	t.Cleanup(tt.Close)
	tt.Frame()
	return tt, e
}

func TestCodeOverlayViewport(t *testing.T) {
	tt, e := overlayFixture(t, 100)
	old := e.selection
	if old == nil {
		t.Fatal("missing selection")
	}
	calls := 0
	e.selection = func(l *ui.TextLayout, a, b int) []ui.Rect { calls++; return old(l, a, b) }
	e.el.Repaint()
	tt.Frame()
	if calls == 0 || calls > 10 {
		t.Errorf("shaped %d hits for 100 DIP viewport", calls)
	}
}

func BenchmarkOverlayCode(b *testing.B) {
	tt, e := overlayFixture(b, 10000)
	for b.Loop() {
		e.el.Repaint()
		tt.Frame()
	}
}

func TestWideCodeReveal(t *testing.T) {
	var st State
	src := "~~~\n" + strings.Repeat("row\n", 90) + strings.Repeat("x", 200) + "needle\n~~~"
	tt := ui.NewTester(func() { Reader(&st, src, ReaderOptions{Find: true, Height: 150}) }, 400, 300)
	defer tt.Close()
	tt.Frame()
	st.SetFindOpen(true)
	st.SetFindQuery("needle")
	for range 6 {
		tt.Frame()
	}
	if len(st.find.matches) != 1 || len(st.find.sorted) == 0 {
		t.Fatal("missing code match")
	}
	e := st.find.sorted[0]
	body := st.find.codeBody(e.sourceLine)
	if !body.el.Valid() || body.scroll.X() < 500 {
		t.Fatal("target remained to the right of the viewport")
	}
	hits, ok := st.find.codeMatchRects(e, st.find.matches[0], st.Native.Theme, false)
	if !ok || len(hits) != 1 || hits[0].W < 20 || hits[0].Y <= 0 || hits[0].Y >= 300 {
		t.Errorf("clipped hit %v", hits)
	}
}

func (f *readerFind) codeMatchRects(e *findBlockEntry, m findMatch, th *nativemd.Theme, wrap bool) ([]ui.Rect, bool) {
	g := e.codeLayout(f.codeBody(e.sourceLine), th, wrap)
	if g.lay == nil {
		return nil, false
	}
	r := clipSelection(e.selectionRects(g.lay, m), g.x, g.y, g.bounds)
	return r, len(r) > 0
}

func TestJSONLeadingSpace(t *testing.T) {
	prefix := strings.Repeat(" \r\n\t", 1<<15)
	if text, err := FormatJSON(prefix + "{} \t"); err != nil || text != "{} \t" {
		t.Fatal("whitespace changed")
	}
	if text, err := FormatJSON(prefix + "{"); err == nil || text != prefix+"{" {
		t.Fatal("invalid input changed")
	}
}

func TestFlowControlFocus(t *testing.T) {
	f := flowWindow{sections: make([]flowSection, 10)}
	tt := ui.NewTester(func() {
		f.el = ui.Column()
		f.el.Children(func() { ui.Button("Copy code") })
		f.bindSelection(ui.Current(), ui.NewMemo(func() string { return "" }))
	}, 300, 120)
	defer tt.Close()
	tt.Frame()
	if err := tt.Focus("Copy code"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	if len(f.active) > 0 {
		t.Fatal("control shortcut mounted the document")
	}
}

func TestTaskReleaseBatch(t *testing.T) {
	var st State
	calls, releases := 0, 0
	st.Native.OnTask = func(int, bool) { calls++ }
	disabled := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		root := ui.Column().Disabled(disabled)
		inactive := ui.NewSignal(false)
		m := readerBodyMount{
			d:    &readerBodyDeps{st: &st, dis: watchDisabled(root), reducedMotion: inactive},
			gate: &readerOwnerGate{alive: true}, view: &readerViewState{},
			readPaused: inactive.Get, winHidden: inactive,
		}
		opts, _ := m.prepareNativeViewOptions()
		root.Children(func() {
			ui.Button("Task").OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerRelease {
					releases++
					if releases == 2 {
						disabled.Set(true)
						if m.d.dis.peek() {
							t.Error("ancestor already disabled before dispatch")
						}
					}
					opts.OnTask(1, true)
				}
			})
		})
	}, 300, 100)
	defer tt.Close()
	tt.Frame()
	for range 2 {
		if err := tt.Click("Task"); err != nil {
			t.Fatal(err)
		}
	}
	if releases != 2 || calls != 1 {
		t.Fatalf("%d releases and %d task callbacks", releases, calls)
	}
}

func TestAsyncFirstDocument(t *testing.T) {
	const doc = "# Ready\n\n| A | B |\n| --- | --- |\n| a | b |"
	for _, mode := range []string{"direct", "getter", "streaming", "copy"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				release := make(chan struct{})
				var st State
				var source *ui.Async[string]
				var key ui.Reader[uint64]
				tt := ui.NewTester(func() {
					source = ui.NewAsync(nil, func(ctx context.Context, _ int) (string, error) {
						select {
						case <-ctx.Done():
							return "", ctx.Err()
						case <-release:
							return doc, nil
						}
					})
					o := ReaderOptions{TrackHeadings: true, CopySource: true}
					switch mode {
					case "direct":
						Reader(&st, source, o)
					case "getter":
						Reader(&st, func() string { return source.Get() }, o)
					case "streaming":
						o.Streaming = func() bool { return source.Get() != "" }
						Reader(&st, doc, o)
					case "copy":
						key, _ = bindCopyRetireKey(nil, source.Get, nil, nil)
					}
				}, 300, 200)
				defer tt.Close()
				tt.Frame()
				if key != nil && key.Peek() != 0 {
					t.Fatal("retired before delivery")
				}
				close(release)
				synctest.Wait()
				for range 4 {
					tt.Frame()
				}
				if source.Peek() != doc {
					t.Fatal("missing first value")
				}
				switch mode {
				case "copy":
					if key.Peek() != 1 {
						t.Errorf("copy revision %d", key.Peek())
					}
				case "streaming":
					if !st.streamingActive || len(st.tableFit.cols) != 0 {
						t.Errorf("streaming %v, retained columns %v", st.streamingActive, st.tableFit.cols)
					}
				default:
					if st.outline.source != doc || len(st.tableFit.cols) == 0 {
						t.Errorf("outline source %q, columns %v", st.outline.source, st.tableFit.cols)
					}
				}
			})
		})
	}
}
