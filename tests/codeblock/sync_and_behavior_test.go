package codeblock_test

import (
	"fmt"
	"image/color"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
)

func TestCodeBlockMemoAndAsyncSourcesUpdateAndCopy(t *testing.T) {
	t.Run("memo", func(t *testing.T) {
		var st codeblock.State
		base := ui.NewSignal("old")
		tt := testkit.New(t, func() {
			memo := ui.NewMemo(func() string { return base.Get() })
			codeblock.CodeBlock(&st, memo, codeblock.Options{Title: prop.Str("memo.txt"), Copy: true})
		}, testkit.WithSize(420, 220))
		tt.SetLocale("en")
		tt.Frame()
		base.Set("new")
		for range 5 {
			tt.Frame()
		}
		if err := tt.Click("Copy original source"); err != nil {
			t.Fatal(err)
		}
		if st.Source() != "new" || tt.Clipboard() != "new" {
			t.Fatalf("memo source=%q clipboard=%q, want %q", st.Source(), tt.Clipboard(), "new")
		}
	})

	t.Run("ready-async", func(t *testing.T) {
		var st codeblock.State
		var src *ui.AsyncSource[string]
		tt := testkit.New(t, func() {
			a, s0 := ui.NewAsyncSource[string]()
			src = s0
			src.Resolve("old")
			codeblock.CodeBlock(&st, a, codeblock.Options{Title: prop.Str("async.txt"), Copy: true})
		}, testkit.WithSize(420, 220))
		tt.SetLocale("en")
		tt.Frame()
		src.Resolve("new")
		for range 5 {
			tt.Frame()
		}
		if err := tt.Click("Copy original source"); err != nil {
			t.Fatal(err)
		}
		if st.Source() != "new" || tt.Clipboard() != "new" {
			t.Fatalf("ready async source=%q clipboard=%q, want %q", st.Source(), tt.Clipboard(), "new")
		}
	})

	t.Run("pending-async-first-resolve", func(t *testing.T) {
		var st codeblock.State
		var src *ui.AsyncSource[string]
		tt := testkit.New(t, func() {
			a, s0 := ui.NewAsyncSource[string]()
			src = s0
			codeblock.CodeBlock(&st, a.Get, codeblock.Options{Title: prop.Str("pending.txt"), Copy: true})
		}, testkit.WithSize(420, 220))
		tt.SetLocale("en")
		tt.Frame()
		src.Resolve("first")
		for range 5 {
			tt.Frame()
		}
		if err := tt.Click("Copy original source"); err != nil {
			t.Fatal(err)
		}
		if st.Source() != "first" || tt.Clipboard() != "first" {
			t.Fatalf("pending async first resolve source=%q clipboard=%q, want %q", st.Source(), tt.Clipboard(), "first")
		}
	})

	t.Run("getter-evaluated-once-on-mount", func(t *testing.T) {
		var st codeblock.State
		sig := ui.NewSignal("hello")
		reads := 0
		tt := testkit.New(t, func() {
			codeblock.CodeBlock(&st, func() string {
				reads++
				return sig.Get()
			}, codeblock.Options{HideHeader: true, Height: 120})
		}, testkit.WithSize(360, 160))
		tt.Frame()
		if reads != 1 {
			t.Fatalf("getter evaluated %d times on mount, want 1", reads)
		}
		sig.Set("world")
		tt.Frame()
		if st.Source() != "world" || reads != 2 {
			t.Fatalf("after update source=%q reads=%d, want world and 2", st.Source(), reads)
		}
	})
}

func TestCodeBlockFollowOutputStaysAtEndAfterWrappedLongAppendAndNarrow(t *testing.T) {
	distanceFromEnd := func(st *codeblock.State) float64 {
		ed := st.Editor()
		return ed.LineTop(ed.Buffer.LineCount()) - ed.ViewportHeight() - ed.ScrollY()
	}

	t.Run("long-line-append", func(t *testing.T) {
		var st codeblock.State
		st.SetWrap(true)
		var init strings.Builder
		for i := range 20 {
			fmt.Fprintf(&init, "short line %02d\n", i)
		}
		src := ui.NewSignal(init.String())
		tt := testkit.New(t, func() {
			codeblock.CodeBlock(&st, src, codeblock.Options{
				HideHeader:   true,
				Height:       120,
				FollowOutput: prop.True,
			})
		}, testkit.WithSize(300, 160))
		for range 4 {
			tt.Frame()
		}
		if dist := distanceFromEnd(&st); dist > 1 {
			t.Fatalf("initial follow distance = %.2f, want <= 1", dist)
		}

		longLine := strings.Repeat("wrapped-segment-token ", 140) + "\n"
		src.Set(src.Peek() + longLine)
		for range 6 {
			tt.Frame()
		}
		if dist := distanceFromEnd(&st); dist > 1 {
			t.Fatalf("after long wrapped append distance = %.2f (scrollY=%.2f totalH=%.2f viewH=%.2f), want <= 1",
				dist, st.Editor().ScrollY(), st.Editor().LineTop(st.Editor().Buffer.LineCount()), st.Editor().ViewportHeight())
		}

		src.Set(src.Peek() + "final line\n")
		for range 6 {
			tt.Frame()
		}
		if dist := distanceFromEnd(&st); dist > 1 {
			t.Fatalf("after second append distance = %.2f, want <= 1", dist)
		}
	})

	t.Run("narrow-viewport-keeps-following", func(t *testing.T) {
		var st codeblock.State
		st.SetWrap(true)
		var b strings.Builder
		for i := range 30 {
			fmt.Fprintf(&b, "row %02d %s\n", i, strings.Repeat("segment ", 10))
		}
		src := ui.NewSignal(b.String())
		width := ui.NewSignal[float32](820)
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(width.Get()) })).Children(func() {
				codeblock.CodeBlock(&st, src, codeblock.Options{
					HideHeader:   true,
					Height:       140,
					FollowOutput: prop.True,
				})
			})
		}, testkit.WithSize(860, 220))
		for range 4 {
			tt.Frame()
		}
		if dist := distanceFromEnd(&st); dist > 1 {
			t.Fatalf("wide initial distance = %.2f, want <= 1", dist)
		}

		width.Set(280)
		for range 6 {
			tt.Frame()
		}
		if dist := distanceFromEnd(&st); dist > 1 {
			t.Fatalf("after narrowing width distance = %.2f, want <= 1", dist)
		}

		// Explicit user scroll up must still pause following cleanly.
		st.Editor().SetScrollY(60)
		tt.Frame()
		src.Set(src.Peek() + "after-user-scroll\n")
		for range 4 {
			tt.Frame()
		}
		if got := st.Editor().ScrollY(); math.Abs(got-60) > 1 {
			t.Fatalf("user scroll up was overridden: scrollY=%.2f, want 60", got)
		}
	})
}

func TestCodeBlockDirectSetSourcePreservesScroll(t *testing.T) {
	for _, tc := range []struct {
		name      string
		ending    string
		selection bool
	}{
		{"lf-caret", "\n", false},
		{"crlf-caret", "\r\n", false},
		{"lf-selection", "\n", true},
		{"crlf-selection", "\r\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var b strings.Builder
			for i := range 120 {
				fmt.Fprintf(&b, "line %03d content%s", i, tc.ending)
			}
			initial := b.String()
			var st codeblock.State
			tt := testkit.New(t, func() {
				codeblock.CodeBlock(&st, initial, codeblock.Options{Height: 160, HideHeader: true})
			}, testkit.WithSize(420, 220))
			if tc.selection {
				st.Select(0, 8)
				tt.Frame()
			}
			st.Editor().SetScrollY(900)
			tt.Frame()
			before := st.Editor().ScrollY()
			if before < 800 {
				t.Fatalf("precondition failed: scrollY=%.2f", before)
			}

			st.SetSource(initial + "appended line" + tc.ending)
			for range 3 {
				tt.Frame()
			}
			if got := st.Editor().ScrollY(); math.Abs(got-before) > 1 {
				t.Fatalf("direct SetSource jumped scrollY from %.2f to %.2f", before, got)
			}
		})
	}
}

func TestCodeBlockAppendUnchangedSelectionsPreservesUndoHistory(t *testing.T) {
	var st codeblock.State
	initial := "alpha beta gamma\nsecond line\n"
	st.SetSource(initial)
	st.Select(0, 5)  // "alpha"
	st.Select(6, 10) // "beta"
	if got := st.SelectedSource(); got != "beta" {
		t.Fatalf("initial selection = %q, want beta", got)
	}

	st.SetSource(initial + "third line\n")
	if got := st.SelectedSource(); got != "beta" {
		t.Fatalf("after LF append selection = %q, want beta", got)
	}
	st.Editor().Run(editor.UndoSelection)
	if got := st.SelectedSource(); got != "alpha" {
		t.Fatalf("first UndoSelection after append = %q, want alpha (duplicate selection pushed)", got)
	}

	// Caret positioned at old EOF stays pinned at old EOF on SetSource append.
	var eofState codeblock.State
	eofState.SetSource("abc\n")
	eofState.Select(4, 4)
	eofState.SetSource("abc\ndef\n")
	if got := eofState.Editor().Selection(); got != (editor.Selection{Anchor: 4, Head: 4}) {
		t.Fatalf("caret at old EOF moved to %+v, want {4 4}", got)
	}
}

func BenchmarkCodeBlockMultiSelectionContinuousAppend(b *testing.B) {
	var base strings.Builder
	var sels []editor.Selection
	for range 512 {
		start := base.Len()
		base.WriteString("tok ")
		sels = append(sels, editor.Selection{Anchor: start, Head: start + 3})
	}
	base.WriteByte('\n')
	initial := base.String()
	const appends = 256
	snaps := make([]string, appends)
	cur := initial
	for i := range appends {
		cur += "next\n"
		snaps[i] = cur
	}

	b.ReportAllocs()
	for b.Loop() {
		var st codeblock.State
		st.SetSource(initial)
		st.Editor().SetSelections(sels...)
		for _, snap := range snaps {
			st.SetSource(snap)
		}
	}
}

func TestCodeBlockWrapMetricsInvalidatesOnLineNumbersAndFontChange(t *testing.T) {
	t.Run("compact-height-grows-with-line-numbers", func(t *testing.T) {
		var st codeblock.State
		st.SetWrap(true)
		src := strings.Repeat("x", 26)
		tt := testkit.New(t, func() {
			codeblock.CodeBlock(&st, src, codeblock.Options{
				Label:      prop.Str("wrapped"),
				Compact:    true,
				HideHeader: true,
			})
		}, testkit.WithSize(260, 200))
		for range 4 {
			tt.Frame()
		}
		hOff := st.Editor().ViewportHeight()
		contentOff := st.Editor().LineTop(st.Editor().Buffer.LineCount())
		st.SetLineNumbers(true)
		for range 6 {
			tt.Frame()
		}
		hOn := st.Editor().ViewportHeight()
		contentH := st.Editor().LineTop(st.Editor().Buffer.LineCount())
		if contentH <= contentOff {
			t.Fatalf("precondition failed: toggling line numbers did not wrap line (content %.1f -> %.1f)", contentOff, contentH)
		}
		if hOn < contentH {
			t.Fatalf("line numbers wrapped line to %.1f DIP, but viewport stayed %.1f DIP (was %.1f)", contentH, hOn, hOff)
		}
	})

	t.Run("fixed-height-static-frame-repaints-gutter-after-line-numbers", func(t *testing.T) {
		var st codeblock.State
		st.SetWrap(true)
		src := strings.Repeat("a", 28) + "\nsecond\n"
		tt := testkit.New(t, func() {
			codeblock.CodeBlock(&st, src, codeblock.Options{
				HideHeader: true,
				Height:     120,
				Highlights: []codeblock.CodeLineRange{{First: 2, Last: 2}},
			})
		}, testkit.WithSize(260, 160), testkit.WithMode(themeui.AppearanceLight))
		tt.SettleFrames(4)
		ed := st.Editor()
		beforeLine2 := ed.LineTop(1)
		st.SetLineNumbers(true)
		// Frame 1 lays out the newly enabled gutter and paints DrawOver, queuing
		// wrapCache.requestSample. Frame 2 executes the posted sample callback:
		// without repaint accumulation, view.Repaint() is never called and the
		// cached display list stays frozen on the stale unwrapped gutter row.
		tt.Frame()
		afterLine2 := ed.LineTop(1)
		if afterLine2 <= beforeLine2+1 {
			t.Fatalf("precondition failed: line 1 did not wrap when line numbers enabled (line2 top %.1f -> %.1f)", beforeLine2, afterLine2)
		}
		tt.Frame()
		img := tt.Image()
		bg := ed.Theme.Background
		wantBg := color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: 255}
		fill := ed.LineBackgrounds[0].Color.Over(bg)
		wantRow := color.RGBA{R: fill.R, G: fill.G, B: fill.B, A: 255}
		yOld := int(beforeLine2) + 8
		yNew := int(afterLine2) + 8
		if got := img.RGBAAt(12, yOld); got != wantBg {
			t.Fatalf("stale gutter highlight stayed at old unwrapped row y=%d: got %v, want bg %v", yOld, got, wantBg)
		}
		if got := img.RGBAAt(12, yNew); got != wantRow {
			t.Fatalf("gutter highlight missing at wrapped row y=%d on static frame: got %v, want %v", yNew, got, wantRow)
		}
	})

	t.Run("fixed-height-static-frame-repaints-gutter-after-source-wrap", func(t *testing.T) {
		// On a fixed-height wrapped block with LineNumbers already enabled,
		// replacing line 1 with a wrapping line leaves editor backgroundKey
		// unchanged. Frame 1 draws DrawOver with stale wrapCache and queues
		// requestSample(false) before requestSample(true); coalescing must
		// retain repaint intent so Frame 2 repaints the gutter at the wrapped row.
		var st codeblock.State
		st.SetWrap(true)
		st.SetLineNumbers(true)
		tt := testkit.New(t, func() {
			codeblock.CodeBlock(&st, "short\nsecond\n", codeblock.Options{
				HideHeader: true,
				Height:     120,
				Highlights: []codeblock.CodeLineRange{{First: 2, Last: 2}},
			})
		}, testkit.WithSize(260, 160), testkit.WithMode(themeui.AppearanceLight))
		tt.SettleFrames(4)
		ed := st.Editor()
		beforeLine2 := ed.LineTop(1)

		st.SetSource(strings.Repeat("a", 40) + "\nsecond\n")
		tt.Frame()
		tt.Frame()
		tt.Frame()

		afterLine2 := ed.LineTop(1)
		if afterLine2 <= beforeLine2+1 {
			t.Fatalf("precondition failed: line 1 did not wrap (line2 top %.1f -> %.1f)", beforeLine2, afterLine2)
		}
		img := tt.Image()
		bg := ed.Theme.Background
		wantBg := color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: 255}
		fill := ed.LineBackgrounds[0].Color.Over(bg)
		wantRow := color.RGBA{R: fill.R, G: fill.G, B: fill.B, A: 255}
		yOld := int(beforeLine2) + 8
		yNew := int(afterLine2) + 8
		if got := img.RGBAAt(12, yOld); got != wantBg {
			t.Fatalf("stale gutter highlight stayed frozen at old row y=%d: got %v, want bg %v", yOld, got, wantBg)
		}
		if got := img.RGBAAt(12, yNew); got != wantRow {
			t.Fatalf("gutter highlight missing at wrapped row y=%d after static settle: got %v, want %v", yNew, got, wantRow)
		}
	})

	t.Run("font-change-invalidates-wrap-cache-on-fixed-height", func(t *testing.T) {
		var st codeblock.State
		st.SetWrap(true)
		st.SetLineNumbers(true)
		baseSize := ui.NewSignal[float32](11)
		monoFont := ui.NewSignal("monospace")
		src := strings.Repeat("m", 24) + "\nsecond\n"
		tt := testkit.New(t, func() {
			tok := ui.NewMemo(func() *themeui.Tokens {
				return themeui.NewAppearance(themeui.AppearanceOptions{
					Mode: themeui.AppearanceLight,
					Typography: themeui.TypographyOptions{
						MonoFont: monoFont.Get(),
						BaseSize: baseSize.Get(),
					},
				}).TokensPtr()
			})
			themeui.WithTokens(tok, func() {
				codeblock.CodeBlock(&st, src, codeblock.Options{
					HideHeader: true,
					Height:     120,
					Highlights: []codeblock.CodeLineRange{{First: 2, Last: 2}},
				})
			})
		}, testkit.WithSize(260, 160), testkit.WithMode(themeui.AppearanceLight))
		tt.SettleFrames(4)
		ed := st.Editor()
		beforeLine2 := ed.LineTop(1)
		monoFont.Set("DejaVu Sans Mono")
		baseSize.Set(18)
		tt.Frame()
		tt.Frame()
		afterLine2 := ed.LineTop(1)
		if afterLine2 <= beforeLine2+10 {
			t.Fatalf("precondition failed: font change did not wrap line 1 (line2 top %.1f -> %.1f)", beforeLine2, afterLine2)
		}
		img := tt.Image()
		bg := ed.Theme.Background
		fill := ed.LineBackgrounds[0].Color.Over(bg)
		wantRow := color.RGBA{R: fill.R, G: fill.G, B: fill.B, A: 255}
		yNew := int(afterLine2) + 8
		if got := img.RGBAAt(12, yNew); got != wantRow {
			t.Fatalf("gutter highlight misaligned after font change at y=%d: got %v, want %v", yNew, got, wantRow)
		}
	})

	t.Run("gutter-highlight-aligns-with-wrapped-line-after-line-numbers", func(t *testing.T) {
		var st codeblock.State
		st.SetWrap(true)
		src := strings.Repeat("a", 28) + "\nsecond\n"
		tt := testkit.New(t, func() {
			codeblock.CodeBlock(&st, src, codeblock.Options{
				HideHeader: true,
				Height:     120,
				Highlights: []codeblock.CodeLineRange{{First: 2, Last: 2}},
			})
		}, testkit.WithSize(260, 160), testkit.WithMode(themeui.AppearanceLight))
		for range 4 {
			tt.Frame()
		}
		st.SetLineNumbers(true)
		for range 6 {
			tt.Frame()
		}
		ed := st.Editor()
		yLine2 := int(ed.LineTop(1)) + 8
		img := tt.Image()
		bg := ed.Theme.Background
		wantBg := color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: 255}
		fill := ed.LineBackgrounds[0].Color.Over(bg)
		wantRow := color.RGBA{R: fill.R, G: fill.G, B: fill.B, A: 255}
		if got := img.RGBAAt(10, yLine2); got != wantRow {
			t.Fatalf("gutter pixel at line 2 (y=%d) = %v, want highlight %v (line1Top=%.1f line2Top=%.1f)",
				yLine2, got, wantRow, ed.LineTop(0), ed.LineTop(1))
		}
		if ed.LineTop(1) >= 35 {
			yWrapRow := int(ed.LineTop(0)) + 24
			if got := img.RGBAAt(10, yWrapRow); got != wantBg {
				t.Fatalf("wrapped continuation of line 1 at y=%d painted %v, want bg %v", yWrapRow, got, wantBg)
			}
		}
	})
}

func TestCodeBlockCompactControlsLanguageLabelStaysSynced(t *testing.T) {
	t.Run("dynamic-language-switch", func(t *testing.T) {
		var st codeblock.State
		lang := ui.NewSignal("go")
		tt := testkit.New(t, func() {
			codeblock.CodeBlock(&st, "package main\n", codeblock.Options{
				Title:    prop.Str("sample"),
				Language: lang.Get,
				Compact:  true,
				Controls: true,
			})
		}, testkit.WithSize(420, 200))
		tt.SetLocale("en")
		tt.Frame()
		if _, ok := tt.Find("Go"); !ok {
			t.Fatal("initial Go label missing")
		}

		lang.Set("unknown")
		for range 3 {
			tt.Frame()
		}
		if _, ok := tt.Find("unknown"); ok {
			t.Fatal("compact mode showed unrecognized language label")
		}

		lang.Set("tsx")
		for range 4 {
			tt.Frame()
		}
		if _, ok := tt.Find("TypeScript"); !ok {
			t.Fatalf("compact mode dropped TypeScript label after unknown (buffer lang=%v)", st.Editor().Buffer.Language())
		}

		lang.Set("diff")
		for range 3 {
			tt.Frame()
		}
		if _, ok := tt.Find("Diff"); !ok {
			t.Fatal("compact mode missing Diff label")
		}
	})

	t.Run("pending-async-language-first-resolve", func(t *testing.T) {
		var st codeblock.State
		var langSrc *ui.AsyncSource[string]
		tt := testkit.New(t, func() {
			a, s0 := ui.NewAsyncSource[string]()
			langSrc = s0
			codeblock.CodeBlock(&st, "package main\n", codeblock.Options{
				Title:    prop.Str("async.go"),
				Language: a.Get,
				Compact:  true,
				Controls: true,
			})
		}, testkit.WithSize(420, 200))
		tt.SetLocale("en")
		tt.Frame()

		langSrc.Resolve("go")
		for range 4 {
			tt.Frame()
		}
		if st.Editor().Buffer.Language() != editor.LanguageNamed("go") {
			t.Fatalf("editor language after first async resolve = %v, want Go", st.Editor().Buffer.Language())
		}
		if _, ok := tt.Find("Go"); !ok {
			t.Fatal("header label did not appear after first async language resolve")
		}
	})
}

func TestCodeBlockExternalWatchNotifiedOnMountAndRemount(t *testing.T) {
	var st codeblock.State
	st.SetSource("aaa")

	var watchedSource string
	watchedHighlights := -1

	phase := ui.NewSignal(0)
	tt := testkit.New(t, func() {
		ui.Watch(st.Source, func(v, _ string) { watchedSource = v })
		ui.Watch(func() int { return len(st.Highlights()) }, func(v, _ int) { watchedHighlights = v })
		ui.DynamicOn(phase.Get, func(p int) {
			switch p {
			case 0:
				// Not mounted yet; external watchers already exist.
			case 1:
				codeblock.CodeBlock(&st, "bbb", codeblock.Options{
					HideHeader: true,
					Height:     120,
					Highlights: []codeblock.CodeLineRange{{First: 1, Last: 1}},
				})
			case 2:
				codeblock.CodeBlock(&st, "replacement\n", codeblock.Options{
					HideHeader: true,
					Height:     120,
				})
			}
		})
	}, testkit.WithSize(360, 180))
	tt.Frame()

	phase.Set(1)
	for range 3 {
		tt.Frame()
	}
	if watchedSource != "bbb" || watchedHighlights != 1 {
		t.Fatalf("after mount external watch got source=%q highlights=%d, want bbb and 1", watchedSource, watchedHighlights)
	}

	phase.Set(2)
	for range 3 {
		tt.Frame()
	}
	if watchedSource != "replacement\n" || watchedHighlights != 0 {
		t.Fatalf("after remount external watch got source=%q highlights=%d, want replacement\\n and 0", watchedSource, watchedHighlights)
	}

	// Pre-mount SelectedSource subscription must also observe native editor selections after mount.
	var fresh codeblock.State
	freshSel := ""
	mounted := ui.NewSignal(false)
	tt2 := testkit.New(t, func() {
		ui.Watch(fresh.SelectedSource, func(v, _ string) { freshSel = v })
		ui.Show(mounted.Get, func() {
			codeblock.CodeBlock(&fresh, "hello world", codeblock.Options{HideHeader: true, Height: 100})
		})
	}, testkit.WithSize(360, 160))
	tt2.Frame()
	mounted.Set(true)
	for range 3 {
		tt2.Frame()
	}
	fresh.Editor().Select(0, 5)
	tt2.Frame()
	if freshSel != "hello" {
		t.Fatalf("pre-mount SelectedSource watcher = %q after native selection, want hello", freshSel)
	}
}

func TestCodeBlockInitiallyHiddenSkipsLocatePulseAnimation(t *testing.T) {
	var b strings.Builder
	for i := range 200 {
		fmt.Fprintf(&b, "line %03d\n", i+1)
	}
	hidden := ui.NewSignal(true)
	var st codeblock.State
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Hidden(hidden.Get).Children(func() {
			codeblock.CodeBlock(&st, b.String(), codeblock.Options{HideHeader: true, Height: 160})
		})
	}, testkit.WithSize(400, 220))
	for range 3 {
		tt.Frame()
	}

	st.ScrollTo(100)
	tt.Frame()
	if tt.Timers() != 0 || tt.MotionPending() {
		t.Fatalf("initially hidden block started locate pulse: timers=%d pending=%t", tt.Timers(), tt.MotionPending())
	}
	tt.Advance(500 * time.Millisecond)
	if tt.Timers() != 0 || tt.MotionPending() {
		t.Fatalf("initially hidden block still animating after 500ms: timers=%d pending=%t", tt.Timers(), tt.MotionPending())
	}

	// Showing the container later starts and settles the pending locate pulse cleanly.
	hidden.Set(false)
	tt.Frame()
	if len(st.Editor().LineBackgrounds) != 1 || st.Editor().LineBackgrounds[0].First != 99 {
		t.Fatalf("unhidden block did not show locate pulse on line 100: %+v", st.Editor().LineBackgrounds)
	}
	tt.Advance(themeui.DurationSlow + 2*themeui.DurationRelease + 100*time.Millisecond)
	if len(st.Editor().LineBackgrounds) != 0 || tt.MotionPending() {
		t.Fatalf("pulse after unhide did not settle: bgs=%d pending=%t", len(st.Editor().LineBackgrounds), tt.MotionPending())
	}
}

func TestCodeBlockSetHighlightsUnchangedZeroAlloc(t *testing.T) {
	var st codeblock.State
	ranges := make([]codeblock.CodeLineRange, 4096)
	for i := range ranges {
		ranges[i] = codeblock.CodeLineRange{First: i + 1, Last: i + 1}
	}
	st.SetHighlights(ranges)
	allocs := testing.AllocsPerRun(20, func() {
		st.SetHighlights(ranges)
	})
	if allocs != 0 {
		t.Fatalf("unchanged SetHighlights allocated %.1f times/op, want 0", allocs)
	}
}

func BenchmarkCodeBlockOffscreenHighlightsPaint(b *testing.B) {
	for _, kind := range []struct {
		name string
		step int
	}{
		{"contiguous-25k", 1},
		{"disjoint-12k", 2},
	} {
		b.Run(kind.name, func(b *testing.B) {
			var sb strings.Builder
			sb.Grow(26000 * 16)
			for i := 1; i <= 26000; i++ {
				fmt.Fprintf(&sb, "const v%05d = %d\n", i, i)
			}
			var ranges []codeblock.CodeLineRange
			for line := 1000; line < 26000; line += kind.step {
				ranges = append(ranges, codeblock.CodeLineRange{First: line, Last: line})
			}
			var st codeblock.State
			st.SetLineNumbers(true)
			tt := testkit.New(b, func() {
				codeblock.CodeBlock(&st, sb.String(), codeblock.Options{
					HideHeader: true,
					Height:     700,
					Highlights: ranges,
				})
			}, testkit.WithSize(640, 740))
			tt.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; b.Loop(); i++ {
				st.Editor().SetScrollY(float64((i % 20) * 18))
				tt.Frame()
			}
		})
	}
}

func TestCodeBlockCompactCollapsibleEmptyTitleHasAccessibleName(t *testing.T) {
	var st codeblock.State
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&st, "package main\n", codeblock.Options{
			Compact:     true,
			Collapsible: true,
		})
	}, testkit.WithSize(260, 160))
	tt.SetLocale("en")
	tt.Frame()

	btn, ok := tt.AccessByRole(ui.RoleDisclosure, "")
	if !ok {
		t.Fatal("missing compact collapsible disclosure control")
	}
	if btn.Name == "" {
		t.Fatalf("compact collapsible disclosure has empty accessible name: %+v", btn)
	}
	tt.ClickAt(btn.Bounds.Center())
	tt.Frame()
	btnCollapsed, ok := tt.AccessByRole(ui.RoleDisclosure, "")
	if !ok || btnCollapsed.Name == "" || btnCollapsed.Name == btn.Name {
		t.Fatalf("collapsed disclosure name = %q (expanded was %q), want distinct localized name", btnCollapsed.Name, btn.Name)
	}
}

func TestCodeBlockGoToLineAllowsTabAndHostShortcuts(t *testing.T) {
	var st codeblock.State
	hostF8 := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyF8 && k.Mods == 0 {
				hostF8++
				return true
			}
			return false
		}).Children(func() {
			codeblock.CodeBlock(&st, "line 1\nline 2\nline 3\n", codeblock.Options{
				Label:  prop.Str("Source"),
				Height: 180,
			})
			ui.Button("After")
		})
	}, testkit.WithSize(500, 300))
	tt.SetLocale("en")
	tt.Frame()
	clickCodeBody(t, tt.Tester, "Source")
	tt.Key(ui.Ctrl, ui.KeyG)
	if !tt.Focused("Go to line") {
		t.Fatal("Ctrl+G did not focus Go to line input")
	}

	tt.Key(0, ui.KeyF8)
	if hostF8 != 1 {
		t.Fatalf("host F8 shortcut count = %d, want 1", hostF8)
	}

	tt.Key(0, ui.KeyTab)
	if tt.Focused("Go to line") {
		t.Fatal("Tab stayed trapped inside Go to line input")
	}
}

func TestCodeBlockCustomThemeResolvesAllSymbolicColors(t *testing.T) {
	sym := s.LightDark(s.Hex("#112233"), s.Hex("#ddeeff"))
	custom := &editor.Theme{
		Background: s.Hex("#14161a"),
	}
	// Populate every style.Color field (including arrays and Tokens) via reflection
	// so future SDK additions cannot silently miss symbolic resolution.
	colorType := reflect.TypeOf(s.Color{})
	var populate func(v reflect.Value)
	populate = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Struct:
			if v.Type() == colorType {
				if v.Interface().(s.Color) == (s.Color{}) {
					v.Set(reflect.ValueOf(sym))
				}
				return
			}
			for i := range v.NumField() {
				if v.Type().Field(i).IsExported() {
					populate(v.Field(i))
				}
			}
		case reflect.Array:
			for i := range v.Len() {
				populate(v.Index(i))
			}
		}
	}
	populate(reflect.ValueOf(custom).Elem())

	parent := themeui.NewAppearance(themeui.AppearanceOptions{Mode: themeui.AppearanceLight}).TokensPtr()
	var ap codeblock.AppearanceState
	_, resolved := ap.ResolveFor(parent, codeblock.CodeStyleAuto, codeblock.CodeColorAuto, custom)

	var check func(path string, v reflect.Value)
	check = func(path string, v reflect.Value) {
		switch v.Kind() {
		case reflect.Struct:
			if v.Type() == colorType {
				c := v.Interface().(s.Color)
				if c.Themed() {
					t.Errorf("field %s remained symbolic (%v)", path, c)
				}
				if path != "Background" && c != s.Hex("#112233") {
					t.Errorf("field %s resolved to %v, want light host value #112233", path, c)
				}
				return
			}
			for i := range v.NumField() {
				f := v.Type().Field(i)
				if f.IsExported() {
					next := f.Name
					if path != "" {
						next = path + "." + f.Name
					}
					check(next, v.Field(i))
				}
			}
		case reflect.Array:
			for i := range v.Len() {
				check(fmt.Sprintf("%s[%d]", path, i), v.Index(i))
			}
		}
	}
	check("", reflect.ValueOf(resolved).Elem())
}

func TestCodeBlockAutoStyleAndPairedPresetsAndHostConfig(t *testing.T) {
	t.Run("apply-face-auto-follows-preset", func(t *testing.T) {
		parent := themeui.NewAppearance(themeui.AppearanceOptions{
			Mode:        themeui.AppearanceLight,
			LightPreset: themeui.PresetMistSlate,
		}).Theme
		autoFace := codeblock.ApplyFace(parent, codeblock.CodeStyleAuto, false)
		githubFace := codeblock.ApplyFace(parent, codeblock.CodeStyleGitHub, false)
		codeTheme := codeblock.CodeThemeFor(parent, codeblock.CodeStyleAuto)
		if autoFace.Background != githubFace.Background || autoFace.Background != codeTheme.Background {
			t.Fatalf("ApplyFace Auto bg=%v, GitHub bg=%v, CodeThemeFor Auto bg=%v",
				autoFace.Background, githubFace.Background, codeTheme.Background)
		}
	})

	t.Run("forced-dark-keeps-paired-preset", func(t *testing.T) {
		opts := themeui.AppearanceOptions{
			Mode:        themeui.AppearanceLight,
			LightPreset: themeui.PresetMistSlate,
			DarkPreset:  themeui.PresetMidnightSlate,
		}
		outer := themeui.NewAppearance(opts)
		var apFromApp, apFromTok codeblock.AppearanceState
		wantApp, _ := apFromApp.ResolveAppearance(*outer, codeblock.CodeStyleAuto, codeblock.CodeColorDark, nil)
		gotApp, _ := apFromTok.ResolveFor(outer.TokensPtr(), codeblock.CodeStyleAuto, codeblock.CodeColorDark, nil)
		if gotApp.Theme.Background != wantApp.Theme.Background || gotApp.Tokens().Preset != themeui.PresetMidnightSlate {
			t.Fatalf("ResolveFor forced dark preset=%q bg=%v, want %q bg=%v",
				gotApp.Tokens().Preset, gotApp.Theme.Background, themeui.PresetMidnightSlate, wantApp.Theme.Background)
		}

		// Also verify mounted CodeBlock under adopted paired presets.
		var st codeblock.State
		tt := testkit.New(t, func() {
			codeblock.CodeBlock(&st, "const x = 1;\n", codeblock.Options{
				HideHeader: true,
				Height:     100,
				ColorMode:  codeblock.CodeColorDark,
			})
		}, testkit.WithSize(360, 140), testkit.WithAppearanceOptions(opts))
		tt.Frame()
		if st.ResolvedTheme().Background != wantApp.Theme.Background {
			t.Fatalf("mounted forced-dark CodeBlock bg=%v, want paired MidnightSlate bg=%v",
				st.ResolvedTheme().Background, wantApp.Theme.Background)
		}
	})

	t.Run("preserves-host-non-color-config", func(t *testing.T) {
		opts := themeui.AppearanceOptions{
			Mode:         themeui.AppearanceLight,
			ReduceMotion: true,
			Typography: themeui.TypographyOptions{
				UIFont:      "Inter",
				MonoFont:    "JetBrains Mono",
				ReadingFont: "Newsreader",
				BaseSize:    14,
				ReadingSize: 16,
			},
		}
		outer := themeui.NewAppearance(opts)
		outer.Theme.TooltipWarm = 3 * time.Second
		outer.Theme.DisabledOpacity = 0.76

		applied := codeblock.ApplyFace(outer.Theme, codeblock.CodeStyleMila, true)
		if applied.TooltipWarm != 3*time.Second || applied.DisabledOpacity != 0.76 {
			t.Fatalf("ApplyFace dropped host metrics: TooltipWarm=%v DisabledOpacity=%v",
				applied.TooltipWarm, applied.DisabledOpacity)
		}

		var ap codeblock.AppearanceState
		local, _ := ap.ResolveFor(outer.TokensPtr(), codeblock.CodeStyleMila, codeblock.CodeColorDark, nil)
		if local.Theme.TooltipWarm != 3*time.Second || local.Theme.DisabledOpacity != 0.76 {
			t.Fatalf("ResolveFor dropped native metrics: TooltipWarm=%v DisabledOpacity=%v",
				local.Theme.TooltipWarm, local.Theme.DisabledOpacity)
		}
		localTok := local.Tokens()
		wantReadingFont := outer.Tokens().Typography.ReadingFont
		if localTok.Typography.ReadingFont != wantReadingFont || !localTok.ReduceMotion {
			t.Fatalf("ResolveFor dropped tokens config: ReadingFont=%q (want %q) ReduceMotion=%t",
				localTok.Typography.ReadingFont, wantReadingFont, localTok.ReduceMotion)
		}
	})
}

func BenchmarkCodeBlockCustomThemeResolve(b *testing.B) {
	parent := themeui.NewAppearance(themeui.AppearanceOptions{Mode: themeui.AppearanceLight}).TokensPtr()
	var ap codeblock.AppearanceState
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		custom := &editor.Theme{
			Background: s.RGB(uint8(20+(i%40)), 24, 32),
		}
		_, _ = ap.ResolveFor(parent, codeblock.CodeStyleAuto, codeblock.CodeColorAuto, custom)
	}
}

func TestCodeBlockCustomThemeSymbolicTransparentPreserved(t *testing.T) {
	// An explicit symbolic ActiveLine whose active-mode branch resolves to
	// s.Transparent (RGBA{0,0,0,0}) must stay themed prior to resolution and
	// must NOT be overwritten back to defaults.ActiveLine by a second zero-value
	// inheritance pass during highlight contrast capping.
	ink := s.RGB(0x8c, 0x8c, 0x8c) // ~4.84:1 on #202020, drops <4.5:1 if dark default ActiveLine is applied
	symTransparent := s.LightDark(s.RGBA(0xff, 0xff, 0xff, 0.12), s.Transparent)
	if !symTransparent.Themed() {
		t.Fatal("precondition failed: LightDark with distinct branches must be symbolic/themed")
	}
	custom := &editor.Theme{
		Background:       s.RGB(0x20, 0x20, 0x20),
		Text:             ink,
		LineNumber:       ink,
		ActiveLineNumber: ink,
		ActiveLine:       symTransparent,
	}
	for kind := range custom.Tokens {
		custom.Tokens[kind].Color = ink
	}
	var st codeblock.State
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&st, "line 1\nline 2\nline 3\n", codeblock.Options{
			Height:     120,
			HideHeader: true,
			Theme:      custom,
			Highlights: []codeblock.CodeLineRange{{First: 2, Last: 2}},
		})
	}, testkit.WithSize(400, 160), testkit.WithMode(themeui.AppearanceDark))
	tt.Frame()

	bgs := st.Editor().LineBackgrounds
	if len(bgs) == 0 || bgs[0].Color.A == 0 {
		t.Fatalf("explicit symbolic transparent ActiveLine was wrongly replaced by defaults: LineBackgrounds=%+v", bgs)
	}

	t.Run("zero-value-inheritance-and-translucent-bg", func(t *testing.T) {
		// On AppearanceBlack (canvas #000000), a 50%-alpha #202020 background
		// composites to #101010, distinct from opaque #202020 and zero-value
		// inherited #000000.
		halfAlphaBg := s.RGBA(0x20, 0x20, 0x20, 0.5)
		if halfAlphaBg.A != 128 {
			t.Fatalf("precondition failed: expected 50%% alpha byte 128, got %d", halfAlphaBg.A)
		}
		readableInk := s.RGB(0xe6, 0xed, 0xf3)
		makeTheme := func(bg s.Color) *editor.Theme {
			ct := &editor.Theme{
				Background:       bg,
				Text:             readableInk,
				LineNumber:       readableInk,
				ActiveLineNumber: readableInk,
				ActiveLine:       s.RGBA(1, 0, 0, 0),
			}
			for kind := range ct.Tokens {
				ct.Tokens[kind].Color = readableInk
			}
			return ct
		}
		translucent := makeTheme(halfAlphaBg)
		opaque := makeTheme(s.RGB(0x20, 0x20, 0x20))
		zeroBg := &editor.Theme{
			ActiveLine: s.RGBA(1, 0, 0, 0),
		}
		mountHighlightColor := func(ct *editor.Theme) s.Color {
			var stx codeblock.State
			ttx := testkit.New(t, func() {
				codeblock.CodeBlock(&stx, "a\nb\nc\n", codeblock.Options{
					Height:     120,
					HideHeader: true,
					Theme:      ct,
					Highlights: []codeblock.CodeLineRange{{First: 1, Last: 1}},
				})
			}, testkit.WithSize(400, 160), testkit.WithMode(themeui.AppearanceBlack))
			ttx.Frame()
			if len(stx.Editor().LineBackgrounds) == 0 || stx.Editor().LineBackgrounds[0].Color.A == 0 {
				t.Fatalf("highlight missing for custom theme: %+v", stx.Editor().LineBackgrounds)
			}
			return stx.Editor().LineBackgrounds[0].Color
		}
		colHalf := mountHighlightColor(translucent)
		colOpaque := mountHighlightColor(opaque)
		colZero := mountHighlightColor(zeroBg)
		if colHalf == colOpaque {
			t.Fatalf("50%% translucent bg (%v) matched opaque #202020 (%v)", colHalf, colOpaque)
		}
		if colHalf == colZero {
			t.Fatalf("50%% translucent bg (%v) matched zero-value #000000 (%v)", colHalf, colZero)
		}
		// Compositing halfAlphaBg (#202020 @ 0.5) over #000000 yields #101010.
		wantComposited := themeui.Composite(halfAlphaBg, s.RGB(0, 0, 0))
		colExplicitHalf := mountHighlightColor(makeTheme(wantComposited))
		if colHalf != colExplicitHalf {
			t.Fatalf("translucent highlight wash %v != explicit composited bg (%v) wash %v", colHalf, wantComposited, colExplicitHalf)
		}
	})

	t.Run("wide-gamut-dual-backdrop-readability", func(t *testing.T) {
		// Use a low-luminance out-of-sRGB Display P3 ink on a dark host surface
		// so initial contrast is lower on Background than on the lighter
		// ActiveLine composite (~4.5% white over Background), forcing single-
		// backdrop fitting on Background alone to fall below 4.5:1 on activeBg.
		base := themeui.NewAppearance(themeui.AppearanceOptions{Mode: themeui.AppearanceDark}).Theme
		wideFace := *base
		darkWideInk := s.P3(0.0, 0.08, 0.0)
		if !darkWideInk.IsWide() {
			t.Fatalf("precondition failed: expected wide P3 color, got %+v", darkWideInk)
		}
		wideFace.Text = darkWideInk
		wideFace.TextMuted = darkWideInk

		applied := codeblock.ApplyFace(&wideFace, codeblock.CodeStyleMila, true)
		got := codeblock.CodeThemeFor(&wideFace, codeblock.CodeStyleMila)
		activeBg := themeui.Composite(got.ActiveLine, got.Background)
		if themeui.ContrastRatio(darkWideInk, applied.Background) >= themeui.ContrastRatio(darkWideInk, activeBg) {
			t.Fatalf("precondition failed: expected lower initial contrast on bg (%v, cr=%.3f) than activeBg (%v, cr=%.3f)",
				applied.Background, themeui.ContrastRatio(darkWideInk, applied.Background),
				activeBg, themeui.ContrastRatio(darkWideInk, activeBg))
		}
		for _, check := range []struct {
			name string
			ink  s.Color
		}{
			{"text", got.Text},
			{"lineNumber", got.LineNumber},
		} {
			r1 := themeui.ContrastRatio(check.ink, got.Background)
			r2 := themeui.ContrastRatio(check.ink, activeBg)
			if r1 < themeui.ContrastNormalText || r2 < themeui.ContrastNormalText {
				t.Fatalf("wide-gamut %s contrast bg=%.3f activeBg=%.3f, want >= %.1f on both",
					check.name, r1, r2, themeui.ContrastNormalText)
			}
		}
		// Single-backdrop fitting on Background alone stops near 4.95 on bg
		// (yielding <4.5 on the lighter activeBg); dual-backdrop fitting lifts
		// Text above 5.0 on Background to satisfy activeBg as well.
		if crBg := themeui.ContrastRatio(got.Text, got.Background); crBg < 5.05 {
			t.Fatalf("expected dual-backdrop fitting to lift wide text above single-backdrop stop (~4.95 on bg), got crBg=%.3f", crBg)
		}
	})
}

func TestPairedPresetNormalizationAndEqualValues(t *testing.T) {
	t.Run("invalid-dark-preset-normalizes-to-moon", func(t *testing.T) {
		opts := themeui.AppearanceOptions{
			Mode:        themeui.AppearanceLight,
			LightPreset: themeui.PresetMistSlate,
			DarkPreset:  themeui.PresetMistSlate, // invalid light preset in dark slot
		}
		outer := themeui.NewAppearance(opts)
		if got := outer.Tokens().PairedPreset(themeui.AppearanceDark); got != themeui.PresetMoon {
			t.Fatalf("PairedPreset(Dark) for light preset in dark slot = %q, want %q", got, themeui.PresetMoon)
		}

		// Both ResolveFor and ResolveAppearance forced dark must pick Moon dark
		// Mila syntax rather than light GitHub syntax.
		wantDark := themeui.NewAppearance(themeui.AppearanceOptions{Mode: themeui.AppearanceDark})
		var apWant, apFor, apApp codeblock.AppearanceState
		_, wantSyntax := apWant.ResolveAppearance(*wantDark, codeblock.CodeStyleAuto, codeblock.CodeColorDark, nil)
		_, gotForSyntax := apFor.ResolveFor(outer.TokensPtr(), codeblock.CodeStyleAuto, codeblock.CodeColorDark, nil)
		_, gotAppSyntax := apApp.ResolveAppearance(*outer, codeblock.CodeStyleAuto, codeblock.CodeColorDark, nil)
		if gotForSyntax.Background != wantSyntax.Background || gotForSyntax.Tokens != wantSyntax.Tokens {
			t.Fatalf("ResolveFor forced dark with invalid DarkPreset got bg=%v, want Moon dark bg=%v", gotForSyntax.Background, wantSyntax.Background)
		}
		if gotAppSyntax.Background != wantSyntax.Background || gotAppSyntax.Tokens != wantSyntax.Tokens {
			t.Fatalf("ResolveAppearance forced dark with invalid DarkPreset got bg=%v, want Moon dark bg=%v", gotAppSyntax.Background, wantSyntax.Background)
		}
	})

	t.Run("equal-values-tracks-effective-paired-preset", func(t *testing.T) {
		tokMoon := themeui.NewAppearance(themeui.AppearanceOptions{
			Mode:        themeui.AppearanceLight,
			LightPreset: themeui.PresetMistSlate,
			DarkPreset:  themeui.PresetMoon,
		}).Tokens()
		tokMidnight := themeui.NewAppearance(themeui.AppearanceOptions{
			Mode:        themeui.AppearanceLight,
			LightPreset: themeui.PresetMistSlate,
			DarkPreset:  themeui.PresetMidnightSlate,
		}).Tokens()
		if tokMoon.EqualValues(tokMidnight) {
			t.Fatal("EqualValues returned true when valid opposite-mode DarkPreset changed Moon -> MidnightSlate")
		}
		// Invalid DarkPreset normalizes to Moon and matches explicit Moon and empty default.
		tokInvalid := themeui.NewAppearance(themeui.AppearanceOptions{
			Mode:        themeui.AppearanceLight,
			LightPreset: themeui.PresetMistSlate,
			DarkPreset:  themeui.PresetMistSlate,
		}).Tokens()
		tokDefaultDark := themeui.NewAppearance(themeui.AppearanceOptions{
			Mode:        themeui.AppearanceLight,
			LightPreset: themeui.PresetMistSlate,
		}).Tokens()
		if !tokMoon.EqualValues(tokInvalid) {
			t.Fatal("EqualValues returned false when invalid DarkPreset normalized to Moon")
		}
		if !tokMoon.EqualValues(tokDefaultDark) {
			t.Fatal("EqualValues returned false when empty DarkPreset normalized to Moon")
		}
		// Dark mode switching its valid opposite-mode LightPreset must also be detected.
		tokDarkMoon := themeui.NewAppearance(themeui.AppearanceOptions{
			Mode:        themeui.AppearanceDark,
			DarkPreset:  themeui.PresetMidnightSlate,
			LightPreset: themeui.PresetMoon,
		}).Tokens()
		tokDarkMist := themeui.NewAppearance(themeui.AppearanceOptions{
			Mode:        themeui.AppearanceDark,
			DarkPreset:  themeui.PresetMidnightSlate,
			LightPreset: themeui.PresetMistSlate,
		}).Tokens()
		if tokDarkMoon.EqualValues(tokDarkMist) {
			t.Fatal("EqualValues returned true when valid opposite-mode LightPreset changed Moon -> MistSlate")
		}
		// TokensFor receives only the native theme (empty stored paired presets
		// normalize to Preset for the active mode and Moon for the opposite mode),
		// so EqualValues ignores the redundant current-mode preset.
		appMist := themeui.NewAppearance(themeui.AppearanceOptions{
			Mode:        themeui.AppearanceLight,
			LightPreset: themeui.PresetMistSlate,
		})
		appMist.Editor = nil
		tokNative := themeui.TokensFor(appMist.Theme)
		if !appMist.Tokens().EqualValues(tokNative) {
			t.Fatal("EqualValues failed to match MistSlate appearance tokens with TokensFor(app.Theme)")
		}
	})
}
