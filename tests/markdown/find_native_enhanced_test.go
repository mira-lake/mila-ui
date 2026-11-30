//go:build mila_enhanced

package markdown_test

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/markdown"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFindAfterCompletedStreamFinishesReveal(t *testing.T) {
	for _, code := range []bool{false, true} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			source := "压缩 " + strings.Repeat("阅读文字 ", 40) + "压缩"
			if code {
				source = "阅读说明。\n\n```text\n" + source + "\n```"
			}
			var state markdownui.State
			state.Native.Reveal = &native.Reveal{Unit: native.ByCharacter, CatchUp: time.Second, Fade: -1}
			streaming, revealed := true, false
			tt := ui.NewTester(func(c *ui.Context) {
				revealed = native.Revealed(markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{Find: true, Streaming: streaming, Height: 180}))
			}, 440, 340)
			tt.Advance(100 * time.Millisecond)
			streaming = false
			tt.Frame()
			if revealed {
				t.Fatal("precondition: stream already revealed")
			}
			if err := tt.Click("文内查找"); err != nil {
				t.Fatal(err)
			}
			tt.Type("压缩")
			tt.Frame()

			if code {
				for range 20 {
					if state.Native.Find.Count() > 0 {
						break
					}
					tt.Advance(100 * time.Millisecond)
				}
				if revealed || state.Native.Find.Count() == 0 {
					t.Fatal("precondition: no pending code hit")
				}
				expected := ""
				for _, text := range tt.Texts() {
					if strings.HasPrefix(text, "压缩 ") {
						expected = text
						break
					}
				}
				if expected == "" {
					t.Fatal("pending code paragraph missing")
				}
				tt.Key(0, ui.KeyEscape)
				if !tt.Focused(expected) {
					t.Fatal("closing during reveal focused another paragraph")
				}
				tt.Key(ui.Cmd, ui.KeyF)
			}
			for range 100 {
				if revealed {
					break
				}
				tt.Advance(100 * time.Millisecond)
			}
			if !revealed {
				t.Fatal("reveal never completed")
			}
			if !tt.HasText("1/2") {
				t.Fatalf("completed reveal kept partial results: %v", tt.Texts())
			}
		})
	}
}

func TestFindCurrentSurvivesNativeRecordRemoval(t *testing.T) {
	var state markdownui.State
	show := true
	state.Native.CodeBlock = func(c *ui.Context, b *native.CodeBlockView) {
		if show {
			b.Body(c)
		} else {
			ui.Text(c, "已折叠")
		}
	}
	tt := ui.NewTester(func(c *ui.Context) {
		markdownui.MarkdownReader(c, &state, "正文压缩。\n\n```text\n代码压缩\n```", markdownui.MarkdownReaderOptions{Find: true, Height: 180})
	}, 440, 340)
	if err := tt.Click("文内查找"); err != nil {
		t.Fatal(err)
	}
	tt.Type("压缩")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("2/2") {
		t.Fatal("precondition: second hit not selected")
	}
	show = false
	tt.Frame()
	if !tt.HasText("1/1") {
		t.Fatalf("removed record left invalid current: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("正文压缩。") {
		t.Fatal("close did not focus surviving text")
	}
}

func TestFindMatchColorsDistinctAndLegible(t *testing.T) {
	cases := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{name: "light", mode: theme.AppearanceLight},
		{name: "dark", mode: theme.AppearanceDark},
		{name: "black", mode: theme.AppearanceBlack},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode})
			var state markdownui.State
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Themed(c, app.Theme).Fill().Background(app.Theme.Background).Children(func() {
					markdownui.MarkdownReader(c, &state, "Alpha match beta match gamma.", markdownui.MarkdownReaderOptions{Find: true, Height: 160})
				})
			}, 440, 240)
			tt.Frame()
			if err := tt.Click("文内查找"); err != nil {
				t.Fatal(err)
			}
			tt.Type("match")
			tt.Frame()
			if state.Native.Find == nil || state.Native.Find.Count() != 2 {
				t.Fatalf("expected 2 hits, got %v", state.Native.Find)
			}
			other := state.Native.Find.MatchColor
			active := state.Native.Find.CurrentColor
			if other == (ui.Color{}) || active == (ui.Color{}) {
				t.Fatalf("expected non-zero find colors, got match=%v current=%v", other, active)
			}
			if other == active {
				t.Fatalf("expected distinct current and non-current match colors, both %v", active)
			}
			tok := theme.TokensFor(app.Theme)
			for label, fill := range map[string]ui.Color{"other": other, "current": active} {
				bg := theme.Composite(fill, tok.Surface.Base)
				if ratio := theme.ContrastRatio(tok.Text.Primary, bg); ratio < theme.ContrastNormalText {
					t.Errorf("%s match background contrast %.2f < %.2f", label, ratio, theme.ContrastNormalText)
				}
			}
			before := tt.Image()
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			after := tt.Image()
			if before.Bounds() != after.Bounds() {
				t.Fatal("rendered image bounds changed")
			}
			diffPixels := 0
			for i := range before.Pix {
				if before.Pix[i] != after.Pix[i] {
					diffPixels++
				}
			}
			if diffPixels == 0 {
				t.Fatal("advancing active find match did not visibly change highlight")
			}
		})
	}
}

func TestFindBlackModeNonCurrentMatchVisibleAndSwitches(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := theme.TokensFor(app.Theme)
	var state markdownui.State
	const (
		line1 = "First line match here."
		line2 = "Second line match here."
	)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Themed(c, app.Theme).Fill().Background(app.Theme.Background).Children(func() {
			markdownui.MarkdownReader(c, &state, line1+"\n\n"+line2, markdownui.MarkdownReaderOptions{Find: true, Height: 180})
		})
	}, 440, 260)
	tt.Frame()
	if err := tt.Click("文内查找"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	// Capture unsearched baseline with the find bar already open so paragraph positions stay identical.
	p1, ok1 := tt.Find(line1)
	p2, ok2 := tt.Find(line2)
	if !ok1 || !ok2 {
		t.Fatalf("missing markdown paragraphs: p1=%v p2=%v", ok1, ok2)
	}
	unsearched := tt.Image()

	tt.Type("match")
	tt.Frame()
	if state.Native.Find == nil || state.Native.Find.Count() != 2 || state.Native.Find.Current() != 1 {
		t.Fatalf("expected 2 hits with hit 1 active, got %v", state.Native.Find)
	}
	if state.Native.Find.MatchColor != tok.Accent.Blue.SurfacePressed {
		t.Fatalf("OLED MatchColor = %v, want Accent.Blue.SurfacePressed %v", state.Native.Find.MatchColor, tok.Accent.Blue.SurfacePressed)
	}
	hit1Img := tt.Image()

	// Count pure-canvas background pixels (avoiding text glyphs and caret) inside rect that changed
	// from the unsearched canvas to a visible non-canvas highlight fill.
	canvas := color.RGBA{R: tok.Surface.Base.R, G: tok.Surface.Base.G, B: tok.Surface.Base.B, A: 255}
	countHighlightedCanvas := func(base, curr *image.RGBA, rect ui.Rect) int {
		n := 0
		for y := int(rect.Y); y < int(rect.Y+rect.H); y++ {
			for x := int(rect.X); x < int(rect.X+rect.W); x++ {
				if base.RGBAAt(x, y) == canvas && curr.RGBAAt(x, y) != canvas {
					n++
				}
			}
		}
		return n
	}
	diffRect := func(a, b *image.RGBA, rect ui.Rect) int {
		n := 0
		for y := int(rect.Y); y < int(rect.Y+rect.H); y++ {
			for x := int(rect.X); x < int(rect.X+rect.W); x++ {
				if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
					n++
				}
			}
		}
		return n
	}

	if got := countHighlightedCanvas(unsearched, hit1Img, p2); got == 0 {
		t.Fatal("OLED non-current second match painted no visible background difference against pure black canvas")
	}

	// Switch active hit from 1 -> 2 and verify both paragraphs visibly swap highlight roles.
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if state.Native.Find.Current() != 2 {
		t.Fatalf("expected current hit 2 after Enter, got %d", state.Native.Find.Current())
	}
	hit2Img := tt.Image()
	if diffRect(hit1Img, hit2Img, p1) == 0 {
		t.Fatal("switching from hit 1 to hit 2 did not visibly update first match highlight")
	}
	if diffRect(hit1Img, hit2Img, p2) == 0 {
		t.Fatal("switching from hit 1 to hit 2 did not visibly update second match highlight")
	}
	if got := countHighlightedCanvas(unsearched, hit2Img, p1); got == 0 {
		t.Fatal("OLED non-current first match lost visible background highlight after advancing to hit 2")
	}
}

func BenchmarkFindWarmDocument(b *testing.B) {
	for _, size := range []int{8, 64} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			source := strings.Repeat(strings.Repeat("阅读文字 ", 256)+"压缩\n\n", size)
			var state markdownui.State
			tt := ui.NewTester(func(c *ui.Context) {
				markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{Find: true, Height: 180})
			}, 500, 300)
			if err := tt.Click("文内查找"); err != nil {
				b.Fatal(err)
			}
			tt.Type("压缩")
			tt.Advance(3 * time.Second)
			if state.Native.Find == nil || state.Native.Find.Count() != size {
				b.Fatal("warm fixture has wrong hit count")
			}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}
