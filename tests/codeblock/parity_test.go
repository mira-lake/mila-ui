package codeblock_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCodeBlockAllStylesGoldenAndActiveLineContrast(t *testing.T) {
	goldenDarkBg := map[codeblock.CodeStyle]s.Color{
		codeblock.CodeStyleClassic:    s.Hex("#1e1e1e"),
		codeblock.CodeStyleCatppuccin: s.Hex("#1e1e2e"),
		codeblock.CodeStyleGitHub:     s.Hex("#0d1117"),
		codeblock.CodeStyleTokyoNight: s.Hex("#1a1b26"),
		codeblock.CodeStyleDracula:    s.Hex("#282a36"),
	}
	goldenLightBg := map[codeblock.CodeStyle]s.Color{
		codeblock.CodeStyleClassic:    s.Hex("#ffffff"),
		codeblock.CodeStyleCatppuccin: s.Hex("#eff1f5"),
		codeblock.CodeStyleGitHub:     s.Hex("#ffffff"),
		codeblock.CodeStyleTokyoNight: s.Hex("#e1e2e7"),
		codeblock.CodeStyleDracula:    s.Hex("#fffbeb"),
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			parent := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc}).Theme
			for _, style := range codeblock.CodeStyles() {
				code := codeblock.CodeThemeFor(parent, style)
				if style != codeblock.CodeStyleMila {
					wantBg := goldenLightBg[style]
					if parent.Dark {
						wantBg = goldenDarkBg[style]
					}
					if code.Background != wantBg {
						t.Errorf("%s/%s hc=%t background = %v, want %v", mode, style, hc, code.Background, wantBg)
					}
				}
				activeBg := theme.Composite(code.ActiveLine, code.Background)
				if r := theme.ContrastRatio(code.Cursor, activeBg); r < theme.ContrastNormalText {
					t.Errorf("%s/%s hc=%t cursor contrast %.4f < 4.5", mode, style, hc, r)
				}
				for _, bg := range []s.Color{code.Background, activeBg} {
					if r := theme.ContrastRatio(code.LineNumber, bg); r < theme.ContrastNormalText {
						t.Errorf("%s/%s hc=%t lineNumber contrast %.4f < 4.5", mode, style, hc, r)
					}
					if r := theme.ContrastRatio(code.Text, bg); r < theme.ContrastNormalText {
						t.Errorf("%s/%s hc=%t text contrast %.4f < 4.5", mode, style, hc, r)
					}
					for k, tok := range code.Tokens {
						if tok.Color.A != 0 {
							if r := theme.ContrastRatio(tok.Color, bg); r < theme.ContrastNormalText {
								t.Errorf("%s/%s hc=%t token %d contrast %.4f < 4.5", mode, style, hc, k, r)
							}
						}
					}
				}
			}
		}
	}
}

func TestCodeBlockLiveActionAndPulseRetargeting(t *testing.T) {
	var st codeblock.State
	st.SetLineNumbers(true)
	source := "line 1\nline 2\nline 3\nline 4\nline 5\nline 6\n"
	actionCalls := 0
	themeSig := ui.NewSignal[*editor.Theme](nil)
	tt := testkit.New(t, func() {
		ui.DynamicOn(themeSig.Get, func(custom *editor.Theme) {
			codeblock.CodeBlock(&st, source, codeblock.Options{
				Title:       prop.Str("demo.go"),
				Language:    prop.Str("go"),
				Height:      160,
				Controls:    true,
				Collapsible: true,
				Highlights:  []codeblock.CodeLineRange{{First: 2, Last: 3}},
				Theme:       custom,
				Actions: func() {
					ui.Button("Ping").Key("host-ping").OnClick(func() {
						actionCalls++
						st.ScrollTo(5)
					})
				},
			})
		})
	}, testkit.WithSize(440, 220))

	if err := tt.Click("Ping"); err != nil {
		t.Fatal(err)
	}
	if actionCalls != 1 {
		t.Fatalf("host action calls = %d, want 1", actionCalls)
	}
	if bgs := st.Editor().LineBackgrounds; len(bgs) != 2 || bgs[1].First != 4 {
		t.Fatalf("host action ScrollTo(5) did not start pulse on line 5: %+v", bgs)
	}

	// Retarget pulse from an unhighlighted line (5) onto a highlighted line (2) mid-fade.
	tt.Advance(theme.DurationSlow + 150*time.Millisecond)
	st.ScrollTo(2)
	tt.Frame()
	if bgs := st.Editor().LineBackgrounds; len(bgs) != 2 || bgs[1].First != 1 {
		t.Fatalf("retargeted pulse did not move to highlighted line 2: %+v", bgs)
	}

	// Collapsing during active pulse immediately clears the pulse and pending frames.
	st.SetCollapsed(true)
	tt.Frame()
	if tt.MotionPending() {
		t.Fatal("collapsing during locate pulse left a pending frame")
	}
	if bgs := st.Editor().LineBackgrounds; len(bgs) != 1 {
		t.Fatalf("collapsing did not clear transient locate pulse background: %+v", bgs)
	}

	// Custom theme with zero tokens inherits defaults for highlight wash evaluation without mutating caller theme.
	custom := &editor.Theme{
		Background:       s.Hex("#0d1117"),
		Text:             s.Hex("#e6edf3"),
		LineNumber:       s.Hex("#9aa4b0"),
		ActiveLineNumber: s.Hex("#e6edf3"),
	}
	before := *custom
	st.SetCollapsed(false)
	themeSig.Set(custom)
	st.ScrollTo(5)
	tt.Frame()
	if *custom != before {
		t.Fatal("highlight contrast evaluation mutated caller custom *editor.Theme")
	}
	if len(st.Editor().LineBackgrounds) != 2 {
		t.Fatalf("expected static + pulse backgrounds under custom theme, got %+v", st.Editor().LineBackgrounds)
	}
	tt.Advance(theme.DurationSlow + 1100*time.Millisecond)
	if len(st.Editor().LineBackgrounds) != 1 || tt.MotionPending() {
		t.Fatalf("custom theme pulse did not settle: bgs=%+v anim=%t req=%t timers=%d", st.Editor().LineBackgrounds, tt.Animating(), tt.FrameRequested(), tt.Timers())
	}
}

func newHighlightedPulseFixture(tb testing.TB, lines int) (*testkit.Harness, *codeblock.State) {
	st := &codeblock.State{}
	st.SetLineNumbers(true)
	var src []byte
	for i := 1; i <= lines; i++ {
		src = fmt.Appendf(src, "const item%04d = %d;\n", i, i)
	}
	source := string(src)
	opts := codeblock.Options{
		Title:      prop.Str("bench.ts"),
		Language:   prop.Str("typescript"),
		Height:     240,
		Highlights: []codeblock.CodeLineRange{{First: 10, Last: 15}},
	}
	tt := testkit.New(tb, func() {
		codeblock.CodeBlock(st, source, opts)
	}, testkit.WithSize(560, 300))
	tt.Frame()
	return tt, st
}

func TestCodeBlockHighlightedPulseMidFadeFrame(t *testing.T) {
	tt, st := newHighlightedPulseFixture(t, 100)
	st.ScrollTo(20)
	tt.Frame()
	bgs := st.Editor().LineBackgrounds
	if len(bgs) != 2 || bgs[0].First != 9 || bgs[0].Last != 14 || bgs[1].First != 19 || bgs[1].Last != 19 {
		t.Fatalf("hold frame mismatch: bgs=%+v", bgs)
	}

	tt.Advance(theme.DurationSlow + 300*time.Millisecond)
	bgs = st.Editor().LineBackgrounds
	if len(bgs) != 2 || bgs[0].First != 9 || bgs[0].Last != 14 || bgs[1].First != 19 || bgs[1].Last != 19 || bgs[1].Color.A == 0 || !tt.MotionPending() {
		t.Fatalf("mid-fade frame mismatch: bgs=%+v pending=%t", bgs, tt.MotionPending())
	}

	tt.Advance(700 * time.Millisecond)
	bgs = st.Editor().LineBackgrounds
	if len(bgs) != 1 || bgs[0].First != 9 || bgs[0].Last != 14 || tt.MotionPending() {
		t.Fatalf("settled frame mismatch: bgs=%+v pending=%t", bgs, tt.MotionPending())
	}
}

func BenchmarkCodeBlockStaticHighlightFrame(b *testing.B) {
	for _, lines := range []int{100, 1000} {
		b.Run(fmt.Sprint(lines), func(b *testing.B) {
			tt, _ := newHighlightedPulseFixture(b, lines)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}

func BenchmarkCodeBlockHighlightedPulseFrame(b *testing.B) {
	for _, lines := range []int{100, 1000} {
		b.Run(fmt.Sprint(lines), func(b *testing.B) {
			tt, st := newHighlightedPulseFixture(b, lines)
			armFade := func() {
				st.ScrollTo(20)
				tt.Frame()
				tt.Advance(theme.DurationSlow + 16*time.Millisecond)
			}
			armFade()
			if bgs := st.Editor().LineBackgrounds; len(bgs) != 2 || bgs[1].First != 19 || !tt.MotionPending() {
				b.Fatalf("benchmark precondition failed: bgs=%+v pending=%t", bgs, tt.MotionPending())
			}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				if !tt.MotionPending() {
					armFade()
				}
				tt.Advance(16 * time.Millisecond)
			}
		})
	}
}
