package markdown

import (
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func maxInlineDepth(inlines []parser.Inline) int {
	type frame struct {
		from, to int
		depth    int
	}
	stack := []frame{{from: 0, to: len(inlines), depth: 0}}
	best := 0
	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		if top.from >= top.to {
			stack = stack[:len(stack)-1]
			continue
		}
		k := top.from
		n := inlines[k]
		next := n.Next
		if next <= k {
			next = k + 1
		}
		top.from = next
		switch n.Kind {
		case parser.Emphasis, parser.Strong, parser.Strikethrough, parser.Link, parser.Image:
			d := top.depth + 1
			if d > best {
				best = d
			}
			if k+1 < next {
				stack = append(stack, frame{from: k + 1, to: next, depth: d})
			}
		}
	}
	return best
}

func TestGuardInlineDepthBoundsAndFastPath(t *testing.T) {
	normalCases := []string{
		"# Heading\n\nNormal **bold** and *italic* and ***both*** with ~~strike~~ and [link](https://example.com).\n",
		"**结论。**后文与 `inline` 和 a_b_c_d_e_f_g_h。\n",
		strings.Repeat("*word* ", 120) + "\n",
		"```go\n" + strings.Repeat("*", 500) + "code" + strings.Repeat("*", 500) + "\n```\n",
		"Inline `" + strings.Repeat("*", 400) + "code" + strings.Repeat("*", 400) + "` stays verbatim.\n",
		"*** *** ***\n",
		"    " + strings.Repeat("[", 80) + "\n",
		"\t" + strings.Repeat("[", 80) + "\n",
		"- item\n\n      " + strings.Repeat("[", 80) + "\n",
	}
	for i, src := range normalCases {
		got := guardInlineDepth(src)
		if got != src {
			t.Errorf("normal case %d was modified: len %d -> %d", i, len(src), len(got))
		}
	}

	deepCases := []struct {
		name   string
		source string
		needle string
	}{
		{"deep-stars", strings.Repeat("*", 4000) + "needle" + strings.Repeat("*", 4000), "needle"},
		{"deep-underscores", strings.Repeat("_", 3000) + "needle" + strings.Repeat("_", 3000), "needle"},
		{"deep-spaced-stars", strings.Repeat("*a ", 2000) + "needle" + strings.Repeat(" a*", 2000), "needle"},
		{"deep-rule-of-three", strings.Repeat("a*b**", 1500) + "needle" + strings.Repeat("***a", 1500), "needle"},
		{"deep-brackets", strings.Repeat("[", 3000) + "needle" + strings.Repeat("](https://example.com)", 3000), "needle"},
		{"deep-images", strings.Repeat("![", 2000) + "needle" + strings.Repeat("](https://example.com/a.png)", 2000), "needle"},
		{"deep-heading", "# " + strings.Repeat("*", 2000) + "needle" + strings.Repeat("*", 2000), "needle"},
		{"deep-list-continuation", "- item\n\n    " + strings.Repeat("*", 2000) + "needle" + strings.Repeat("*", 2000), "needle"},
		{"deep-after-indented-backticks", "    ```\n\n" + strings.Repeat("*", 2000) + "needle" + strings.Repeat("*", 2000), "needle"},
		{"deep-after-quoted-fence", "> ```go\n> " + strings.Repeat("*", 500) + "\n\n" + strings.Repeat("*", 2000) + "needle" + strings.Repeat("*", 2000), "needle"},
	}
	for _, tc := range deepCases {
		t.Run(tc.name, func(t *testing.T) {
			guarded := guardInlineDepth(tc.source)
			doc := parser.Parse(guarded)
			foundNeedle := false
			for i := 0; i < doc.Len(); i++ {
				b := doc.Block(i)
				if b.Kind != parser.Paragraph && b.Kind != parser.Heading {
					continue
				}
				inlines := doc.Inlines(i)
				if d := maxInlineDepth(inlines); d > maxInlineNestingDepth {
					t.Fatalf("%s: parsed inline depth %d exceeded limit %d", tc.name, d, maxInlineNestingDepth)
				}
				if strings.Contains(parser.PlainText(inlines), tc.needle) {
					foundNeedle = true
				}
			}
			if !foundNeedle {
				t.Fatalf("%s: visible text lost %q after guarding", tc.name, tc.needle)
			}
		})
	}
}

func ascendingUnmatchedBackticks(k int) string {
	var b strings.Builder
	b.Grow(k*(k+1)/2 + k + 8)
	b.WriteString("[prefix ")
	for n := 1; n <= k; n++ {
		for range n {
			b.WriteByte('`')
		}
		b.WriteByte('a')
	}
	return b.String()
}

func TestGuardInlineDepthAscendingBackticksLinear(t *testing.T) {
	// k=600 produces ~180 KiB input; a cubic scanner would perform ~3.6e10 steps.
	src := ascendingUnmatchedBackticks(600)
	got := guardInlineDepth(src)
	if got != src {
		t.Fatalf("ascending unmatched backticks was modified: len %d -> %d", len(src), len(got))
	}
}

func BenchmarkGuardInlineDepthAscendingBackticks(b *testing.B) {
	for _, k := range []int{100, 200, 400} {
		src := ascendingUnmatchedBackticks(k)
		b.Run(fmt.Sprintf("k=%d", k), func(b *testing.B) {
			b.SetBytes(int64(len(src)))
			b.ResetTimer()
			for range b.N {
				if guardInlineDepth(src) != src {
					b.Fatal("unexpected modification")
				}
			}
		})
	}
}

func TestFormatJSONControlledBudget(t *testing.T) {
	validShallow := `{"a":[1,2],"b":"hello"}`
	got, err := formatJSONWithLimit(validShallow, 256)
	if err != nil {
		t.Fatalf("shallow valid JSON failed: %v", err)
	}
	if !strings.Contains(got, "\n  \"a\":") {
		t.Fatalf("unexpected formatted output: %q", got)
	}

	deepNested := strings.Repeat("[", 40) + "0" + strings.Repeat("]", 40)
	// Exceeds small 256-byte budget: must return exact input and error.
	gotOver, err := formatJSONWithLimit(deepNested, 256)
	if err == nil {
		t.Fatal("expected budget overflow error on deep JSON")
	}
	if gotOver != deepNested {
		t.Fatal("over-budget FormatJSON did not return exact verbatim input")
	}

	// Within generous budget: succeeds.
	gotOK, err := formatJSONWithLimit(deepNested, 1<<20)
	if err != nil || !strings.Contains(gotOK, "0") {
		t.Fatalf("within-budget deep JSON failed: err=%v", err)
	}

	// Invalid JSON returns verbatim input and error.
	invalid := `{"broken": [1, 2`
	gotInv, err := formatJSONWithLimit(invalid, 1024)
	if err == nil || gotInv != invalid {
		t.Fatalf("invalid JSON: got=%q err=%v", gotInv, err)
	}
}

func TestFindIndexSortAndLineScanCountersOnIdleRepaints(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 40; i++ {
		fmt.Fprintf(&b, "Paragraph %d with targetword repeated targetword.\n\n", i)
	}
	b.WriteString("```go\n")
	for i := 0; i < 160; i++ {
		fmt.Fprintf(&b, "line_%d := \"targetword\"\n", i)
	}
	b.WriteString("```\n\n| ColA | ColB |\n| --- | --- |\n")
	for i := 0; i < 30; i++ {
		fmt.Fprintf(&b, "| row %d targetword | val %d |\n", i, i)
	}
	source := b.String()

	var st State
	tt := ui.NewTester(func() {
		MarkdownReader(&st, source, MarkdownReaderOptions{
			Find:   true,
			Height: 280,
		})
	}, 540, 360)
	defer tt.Close()
	tt.Frame()

	st.SetFindOpen(true)
	st.SetFindQuery("targetword")
	tt.Frame()
	tt.Frame()

	if ui.Untrack(st.FindCount) < 200 {
		t.Fatalf("expected >= 200 matches, got %d", ui.Untrack(st.FindCount))
	}
	sortsBefore := st.find.sortCount
	scansBefore := st.find.lineScanCount

	for i := 0; i < 10; i++ {
		if v := ui.Untrack(st.View); v != nil {
			v.Element.Repaint()
		}
		tt.Frame()
	}

	if st.find.sortCount != sortsBefore {
		t.Fatalf("idle repaints re-sorted find entries: before=%d after=%d", sortsBefore, st.find.sortCount)
	}
	if st.find.lineScanCount != scansBefore {
		t.Fatalf("idle repaints rescanned code lines: before=%d after=%d", scansBefore, st.find.lineScanCount)
	}
}

func TestStateCloseReleasesInternalReferencesAndRemounts(t *testing.T) {
	longDoc := "# Long Heading\n\n" + strings.Repeat("Retained content paragraph for release verification.\n\n", 800)
	var st State
	showSig := ui.NewSignal(true)

	tt := ui.NewTester(func() {
		ui.Show(showSig.Get, func() {
			MarkdownReader(&st, longDoc, MarkdownReaderOptions{
				Find:          true,
				TrackHeadings: true,
				FocusRail:     true,
				CopySource:    true,
				Height:        240,
			})
		})
	}, 520, 320)
	defer tt.Close()
	tt.Frame()
	tt.Frame()

	if st.rawSource == "" || st.displaySource == "" || st.outline.ctx.Value() == nil || st.outline.reducedPeek == nil {
		t.Fatal("expected mounted reader state to hold active runtime references")
	}

	showSig.Set(false)
	tt.Frame()

	if st.rawSource != "" || st.displaySource != "" || st.displayCached {
		t.Fatalf("unmounted State retained source strings: rawLen=%d dispLen=%d cached=%v",
			len(st.rawSource), len(st.displaySource), st.displayCached)
	}
	if st.outline.ctx.Value() != nil || st.outline.reducedPeek != nil || len(st.outline.markers) != 0 {
		t.Fatal("unmounted State retained outline context, closure, or markers")
	}
	if len(st.find.entries) != 0 || len(st.find.codeBodies) != 0 || len(st.focusRail.markers) != 0 {
		t.Fatal("unmounted State retained find or focus-rail entries")
	}
	if st.theme != nil || st.local.Theme != nil || ui.Untrack(st.ResolvedTheme) != nil {
		t.Fatal("unmounted State retained theme references")
	}

	// Remounting the exact same State with the exact same long document must rebuild cleanly.
	showSig.Set(true)
	tt.Frame()
	tt.Frame()
	if st.rawSource != longDoc || len(ui.Untrack(st.Headings)) == 0 {
		t.Fatalf("remounted State failed to rebuild: rawMatch=%v headings=%d",
			st.rawSource == longDoc, len(ui.Untrack(st.Headings)))
	}
}

func TestReaderHostPublishesLastLayoutAndAvailability(t *testing.T) {
	width, height := ui.NewSignal(float32(100)), ui.NewSignal(float32(100))
	disabled := ui.NewSignal(false)
	var measured ui.Reader[float32]
	var dis *disabledMonitor
	var sizes []ui.Size
	var widths []float32
	var states []bool
	tt := ui.NewTester(func() {
		root := ui.Box().Style(s.Width(width), s.Height(height)).Disabled(disabled)
		dis = watchDisabled(root)
		measured = readerWidth(root)
		ui.Watch(measured.Get, func(w, _ float32) { widths = append(widths, w) })
		ui.Watch(root.Size().Get, func(sz, _ ui.Size) { sizes = append(sizes, sz) })
		ui.Watch(dis.get, func(v, _ bool) { states = append(states, v) })
	}, 300, 200)
	defer tt.Close()
	tt.Frame()
	tt.Frame()

	sizes, widths, states = nil, nil, nil
	resize := func(w, h float32, d bool) {
		width.Set(w)
		height.Set(h)
		disabled.Set(d)
		ui.Flush()
	}
	resize(120, 110, true)
	resize(140, 130, false)
	resize(160, 150, true)
	tt.Frame()
	tt.Frame()
	if len(sizes) != 1 || sizes[0] != (ui.Size{Width: 160, Height: 150}) || len(widths) != 1 || widths[0] != 160 ||
		len(states) != 1 || !states[0] || !dis.sync() {
		t.Fatalf("latest sample: sizes=%v widths=%v states=%v", sizes, widths, states)
	}

	sizes, widths, states = nil, nil, nil
	resize(185, 175, false)
	resize(160, 150, true)
	tt.Frame()
	tt.Frame()
	if len(sizes) != 0 || len(widths) != 0 || len(states) != 0 || !dis.peek() {
		t.Fatalf("reversed change published: sizes=%v widths=%v states=%v", sizes, widths, states)
	}
	resize(160.25, 150, false)
	tt.Frame()
	tt.Frame()
	if len(widths) != 0 || measured.Peek() != 160 || dis.peek() {
		t.Fatalf("fractional change or re-enable: width=%g disabled=%v", measured.Peek(), dis.peek())
	}
}

func TestExtractInlineVisiblePreservesLeafTextPastMaxStack(t *testing.T) {
	// 265 nested Strong levels exceed extractInlineVisible's 256-frame stack
	// while remaining well within Go's call stack for parser.Parse.
	src := strings.Repeat("**", 265) + "deepest-leaf" + strings.Repeat("**", 265)
	doc := parser.Parse(src)
	plain, _, _ := extractInlineVisible(doc, 1, nil, 0)
	if !strings.Contains(plain, "deepest-leaf") {
		t.Fatalf("extractInlineVisible dropped leaf text beyond stack bound: got %q", plain)
	}
}

func TestFenceCopyAsyncCompletionWhileInactiveNeverSchedulesTimer(t *testing.T) {
	for _, cause := range []string{"inactive-flag-only-before-reply", "host-signal-before-reply"} {
		t.Run(cause, func(t *testing.T) {
			var st State
			inactive := ui.NewSignal(false)
			inactiveNow := false
			var btn ui.Element
			var ctx *ui.Context
			tt := ui.NewTester(func() {
				ctx = ui.Current()
				red := ui.NewSignal(false)
				btn = buildFenceCopyButton(
					ctx,
					&st,
					func() string { return "work()\n" },
					func() bool { return false },
					func() bool { return inactiveNow },
					func() bool { return inactiveNow },
					inactive,
					nil,
					red,
				)
				// PointerRelease fires just before OnClick inside engine.pointerUp,
				// so a Post enqueued here runs FIFO ahead of WriteClipboardThen's
				// posted completion callback while the write is still in flight.
				btn.OnPointer(func(ev ui.PointerEvent) {
					if ev.Kind == ui.PointerRelease && ev.Button == 0 {
						ctx.Post(func() {
							inactiveNow = true
							if cause == "host-signal-before-reply" {
								inactive.Set(true)
							}
						})
					}
				})
			}, 300, 120)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Frame()

			r, ok := tt.Find("Copy")
			if !ok {
				t.Fatalf("missing Copy button in %v", tt.Texts())
			}
			tt.ClickAt(r.Center())
			tt.Frame()

			if tt.Timers() != 0 {
				t.Fatalf("%s: async completion while inactive scheduled %d timer(s)", cause, tt.Timers())
			}
			for _, tx := range tt.Texts() {
				if tx == "Copied" {
					t.Fatalf("%s: async completion while inactive still showed Copied", cause)
				}
			}

			// Re-enabling must not resurrect a receipt.
			inactiveNow = false
			inactive.Set(false)
			tt.Frame()
			if tt.Timers() != 0 {
				t.Fatalf("%s: re-enabling resurrected %d timer(s)", cause, tt.Timers())
			}
			for _, tx := range tt.Texts() {
				if tx == "Copied" {
					t.Fatalf("%s: re-enabling resurrected stale Copied receipt", cause)
				}
			}
		})
	}
}

func TestCopyFocusRestorationDoesNotStealFocusIfUserMovedFocus(t *testing.T) {
	var st State
	var otherBtn ui.Element
	var copyBtn ui.Element
	var ctx *ui.Context
	tt := ui.NewTester(func() {
		ctx = ui.Current()
		red := ui.NewSignal(false)
		ui.Row().Children(func() {
			otherBtn = ui.Button("Other target")
			copyBtn = buildFenceCopyButton(
				ctx,
				&st,
				func() string { return "work()\n" },
				func() bool { return false },
				nil,
				nil,
				nil,
				nil,
				red,
			)
		})
		// While WriteClipboardThen is in flight (before its posted callback runs),
		// simulate the user moving focus to otherBtn.
		copyBtn.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerRelease && ev.Button == 0 {
				ctx.Post(func() {
					otherBtn.Focus()
				})
			}
		})
	}, 400, 120)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()

	copyBtn.Focus()
	tt.Frame()
	r, ok := tt.Find("Copy")
	if !ok {
		t.Fatalf("missing Copy button in %v", tt.Texts())
	}
	tt.ClickAt(r.Center())
	tt.Frame()

	if !ui.Untrack(otherBtn.Focused) {
		t.Fatal("async copy completion stole focus back after user moved focus to another control")
	}
}

func TestOwnerSwitchKeepsConstantRootKeyDispatchWork(t *testing.T) {
	states := make([]State, 80)
	ownerSig := ui.NewSignal(&states[0])
	var root ui.Element
	tt := ui.NewTester(func() {
		ui.DynamicOn(ownerSig.Get, func(st *State) {
			root = MarkdownReader(st, "Searchable alpha.", MarkdownReaderOptions{
				Find:   true,
				Height: 180,
			})
		})
	}, 460, 240)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()

	// Measure baseline allocations for an unrelated key on generation 0.
	prose, ok := tt.Find("Searchable alpha.")
	if !ok {
		t.Fatal("missing prose")
	}
	tt.ClickAt(prose.Center())

	for i := 1; i < len(states); i++ {
		ownerSig.Set(&states[i])
		tt.Frame()
	}
	if !root.Valid() {
		t.Fatal("reader root invalidated")
	}
	prose, ok = tt.Find("Searchable alpha.")
	if !ok {
		t.Fatal("missing prose after switches")
	}
	tt.ClickAt(prose.Center())
	tt.Key(0, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Frame()

	last := len(states) - 1
	if !ui.Untrack(states[last].FindOpen) {
		t.Fatal("final owner did not respond to Cmd+F")
	}
	if states[last].keyDispatches != 2 {
		t.Fatalf("final owner keyDispatches = %d, want 2 (KeyA + Cmd+F)", states[last].keyDispatches)
	}
	for i := 0; i < last; i++ {
		if states[i].keyDispatches != 0 {
			t.Fatalf("retired owner %d was still invoked %d time(s) on key dispatch", i, states[i].keyDispatches)
		}
		if ui.Untrack(states[i].FindOpen) {
			t.Fatalf("retired owner %d reacted to Cmd+F", i)
		}
	}
}

func TestReaderPartialThemeUsesScopedCodeFont(t *testing.T) {
	var st State
	var custom nativemd.Theme
	doc := parser.Parse("`value`")
	read := func(font string) (*nativemd.Theme, uint64) {
		t.Helper()
		app := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{MonoFont: font}})
		tok := app.Tokens()
		p := st.resolvePresentation(&tok, codeblock.CodeStyleMila, codeblock.CodeColorAuto, 0, &custom)
		want := custom.CodeFont
		if want == "" {
			want = tok.Typography.MonoFont
		}
		if p.theme.CodeFont != want {
			t.Fatalf("code font = %q, want %q", p.theme.CodeFont, want)
		}
		plain, _, hash := extractInlineVisible(doc, 1, p.theme, 0)
		if plain != "value" {
			t.Fatalf("inline code = %q", plain)
		}
		return p.theme, hash
	}
	first, hash := read("Reader Mono")
	if again, _ := read("Reader Mono"); first != again {
		t.Fatal("unchanged presentation lost its theme")
	}
	next, changed := read("Alternate Mono")
	if next == first || hash == changed || custom.CodeFont != "" {
		t.Fatal("scoped font change left stale text metrics or changed the caller's theme")
	}
	custom.CodeFont = "Explicit Mono"
	_, explicit := read("Alternate Mono")
	if explicit == changed {
		t.Fatal("explicit font did not update inline code metrics")
	}
}
