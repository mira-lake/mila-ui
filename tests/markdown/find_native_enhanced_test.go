//go:build mila_enhanced

package markdown_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/markdown"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
)

func TestFindAfterCompletedStreamFinishesReveal(t *testing.T) {
	for _, code := range []bool{false, true} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			source := "压缩 " + strings.Repeat("阅读文字 ", 40) + "压缩"
			if code {
				source = "阅读说明。\n\n```text\n" + source + "\n```"
			}
			var state markdownui.MarkdownState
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
	var state markdownui.MarkdownState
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

func BenchmarkFindWarmDocument(b *testing.B) {
	for _, size := range []int{8, 64} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			source := strings.Repeat(strings.Repeat("阅读文字 ", 256)+"压缩\n\n", size)
			var state markdownui.MarkdownState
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
