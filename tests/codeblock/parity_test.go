package codeblock_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCodeBlockAllStylesGoldenAndActiveLineContrast(t *testing.T) {
	goldenDarkBg := map[codeblock.CodeStyle]ui.Color{
		codeblock.CodeStyleClassic:    ui.Hex("#1e1e1e"),
		codeblock.CodeStyleCatppuccin: ui.Hex("#1e1e2e"),
		codeblock.CodeStyleGitHub:     ui.Hex("#0d1117"),
		codeblock.CodeStyleTokyoNight: ui.Hex("#1a1b26"),
		codeblock.CodeStyleDracula:    ui.Hex("#282a36"),
	}
	goldenLightBg := map[codeblock.CodeStyle]ui.Color{
		codeblock.CodeStyleClassic:    ui.Hex("#ffffff"),
		codeblock.CodeStyleCatppuccin: ui.Hex("#eff1f5"),
		codeblock.CodeStyleGitHub:     ui.Hex("#ffffff"),
		codeblock.CodeStyleTokyoNight: ui.Hex("#e1e2e7"),
		codeblock.CodeStyleDracula:    ui.Hex("#fffbeb"),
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
				for _, bg := range []ui.Color{code.Background, activeBg} {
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
	var s codeblock.State
	s.LineNumbers = true
	source := "line 1\nline 2\nline 3\nline 4\nline 5\nline 6\n"
	actionCalls := 0
	opts := codeblock.Options{
		Title:       "demo.go",
		Language:    "go",
		Height:      160,
		Controls:    true,
		Collapsible: true,
		Highlights:  []codeblock.CodeLineRange{{First: 2, Last: 3}},
		Actions: func() {
			// Verify host toolbar actions observe current click count and fire live.
		},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		opts.Actions = func() {
			ui.Button(c.Key("host-ping"), "Ping").OnClick(func() {
				actionCalls++
				s.ScrollTo(5)
			})
		}
		codeblock.CodeBlock(c, &s, source, opts)
	}, 440, 220)

	if err := tt.Click("Ping"); err != nil {
		t.Fatal(err)
	}
	if actionCalls != 1 {
		t.Fatalf("host action calls = %d, want 1", actionCalls)
	}
	if bgs := s.Editor().LineBackgrounds; len(bgs) != 2 || bgs[1].First != 4 {
		t.Fatalf("host action ScrollTo(5) did not start pulse on line 5: %+v", bgs)
	}

	// Retarget pulse from an unhighlighted line (5) onto a highlighted line (2) mid-fade.
	tt.Advance(theme.DurationSlow + 150*time.Millisecond)
	s.ScrollTo(2)
	tt.Frame()
	if bgs := s.Editor().LineBackgrounds; len(bgs) != 2 || bgs[1].First != 1 {
		t.Fatalf("retargeted pulse did not move to highlighted line 2: %+v", bgs)
	}

	// Collapsing during active pulse immediately clears the pulse and pending frames.
	s.Collapsed = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("collapsing during locate pulse left a pending frame")
	}
	if bgs := s.Editor().LineBackgrounds; len(bgs) != 1 {
		t.Fatalf("collapsing did not clear transient locate pulse background: %+v", bgs)
	}

	// Custom theme with zero tokens inherits defaults for highlight wash evaluation without mutating caller theme.
	custom := &editor.Theme{
		Background:       ui.Hex("#0d1117"),
		Text:             ui.Hex("#e6edf3"),
		LineNumber:       ui.Hex("#9aa4b0"),
		ActiveLineNumber: ui.Hex("#e6edf3"),
	}
	before := *custom
	s.Collapsed = false
	opts.Theme = custom
	s.ScrollTo(5)
	tt.Frame()
	if *custom != before {
		t.Fatal("highlight contrast evaluation mutated caller custom *editor.Theme")
	}
	if len(s.Editor().LineBackgrounds) != 2 {
		t.Fatalf("expected static + pulse backgrounds under custom theme, got %+v", s.Editor().LineBackgrounds)
	}
	tt.Advance(theme.DurationSlow + 1100*time.Millisecond)
	if len(s.Editor().LineBackgrounds) != 1 || tt.FramePending() {
		t.Fatalf("custom theme pulse did not settle: bgs=%+v pending=%t", s.Editor().LineBackgrounds, tt.FramePending())
	}
}

func newHighlightedPulseFixture(lines int) (*ui.Tester, *codeblock.State) {
	s := &codeblock.State{LineNumbers: true}
	var src []byte
	for i := 1; i <= lines; i++ {
		src = fmt.Appendf(src, "const item%04d = %d;\n", i, i)
	}
	source := string(src)
	opts := codeblock.Options{
		Title:      "bench.ts",
		Language:   "typescript",
		Height:     240,
		Highlights: []codeblock.CodeLineRange{{First: 10, Last: 15}},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		codeblock.CodeBlock(c, s, source, opts)
	}, 560, 300)
	tt.Frame()
	return tt, s
}

func TestCodeBlockHighlightedPulseMidFadeFrame(t *testing.T) {
	tt, s := newHighlightedPulseFixture(100)
	s.ScrollTo(20)
	tt.Frame()
	bgs := s.Editor().LineBackgrounds
	if len(bgs) != 2 || bgs[0].First != 9 || bgs[0].Last != 14 || bgs[1].First != 19 || bgs[1].Last != 19 {
		t.Fatalf("hold frame mismatch: bgs=%+v", bgs)
	}

	// Advance into mid-fade and assert static highlight, transient pulse, and pending frame.
	tt.Advance(theme.DurationSlow + 300*time.Millisecond)
	bgs = s.Editor().LineBackgrounds
	if len(bgs) != 2 || bgs[0].First != 9 || bgs[0].Last != 14 || bgs[1].First != 19 || bgs[1].Last != 19 || bgs[1].Color.A == 0 || !tt.FramePending() {
		t.Fatalf("mid-fade frame mismatch: bgs=%+v pending=%t", bgs, tt.FramePending())
	}

	// Advance past fade completion and verify clean settle.
	tt.Advance(700 * time.Millisecond)
	bgs = s.Editor().LineBackgrounds
	if len(bgs) != 1 || bgs[0].First != 9 || bgs[0].Last != 14 || tt.FramePending() {
		t.Fatalf("settled frame mismatch: bgs=%+v pending=%t", bgs, tt.FramePending())
	}
}

func BenchmarkCodeBlockStaticHighlightFrame(b *testing.B) {
	for _, lines := range []int{100, 1000} {
		b.Run(fmt.Sprint(lines), func(b *testing.B) {
			tt, _ := newHighlightedPulseFixture(lines)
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
			tt, s := newHighlightedPulseFixture(lines)
			armFade := func() {
				s.ScrollTo(20)
				tt.Frame()
				tt.Advance(theme.DurationSlow + 16*time.Millisecond)
			}
			armFade()
			if bgs := s.Editor().LineBackgrounds; len(bgs) != 2 || bgs[1].First != 19 || !tt.FramePending() {
				b.Fatalf("benchmark precondition failed: bgs=%+v pending=%t", bgs, tt.FramePending())
			}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				if !tt.FramePending() {
					armFade()
				}
				tt.Advance(16 * time.Millisecond)
			}
		})
	}
}
