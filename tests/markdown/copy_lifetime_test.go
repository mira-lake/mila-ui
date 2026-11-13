package markdown_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
)

func TestMarkdownReaderCopySourceFeedbackExpiresAtTwoSeconds(t *testing.T) {
	source := "# Original\n"
	state := &markdownui.MarkdownState{}
	tt := ui.NewTester(func(c *ui.Context) {
		markdownui.MarkdownReader(c, state, source, markdownui.MarkdownReaderOptions{CopySource: true})
	}, 620, 420)
	if err := tt.Click("复制原始Markdown"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != source || !tt.HasText("已复制原始Markdown") {
		t.Fatal("copy did not preserve exact source and immediate feedback")
	}
	tt.Advance(1999 * time.Millisecond)
	if !tt.HasText("已复制原始Markdown") {
		t.Fatal("copy confirmation expired before two seconds")
	}
	tt.Advance(time.Millisecond)
	if tt.HasText("已复制原始Markdown") {
		t.Fatal("copy confirmation remained at two seconds")
	}
}

func TestMarkdownReaderCopySourceFeedbackInvalidates(t *testing.T) {
	for _, scenario := range []string{"source-updated", "copy-disabled"} {
		t.Run(scenario, func(t *testing.T) {
			source := "# Original\n"
			state := &markdownui.MarkdownState{}
			copySource := true
			tt := ui.NewTester(func(c *ui.Context) {
				markdownui.MarkdownReader(c, state, source, markdownui.MarkdownReaderOptions{CopySource: copySource})
			}, 620, 420)
			if err := tt.Click("复制原始Markdown"); err != nil {
				t.Fatal(err)
			}
			if scenario == "source-updated" {
				source = "# Replacement\n"
			} else {
				copySource = false
			}
			tt.Frame()
			if tt.HasText("已复制原始Markdown") {
				t.Fatal("invalidated copy feedback remained visible")
			}
			if scenario == "copy-disabled" {
				if tt.HasText("复制原始Markdown") {
					t.Fatal("disabled source copy retained its action")
				}
				copySource = true
				tt.Frame()
				if tt.HasText("已复制原始Markdown") {
					t.Fatal("re-enabling source copy restored stale feedback")
				}
			}
			if err := tt.Click("复制原始Markdown"); err != nil {
				t.Fatal(err)
			}
			if tt.Clipboard() != source || !tt.HasText("已复制原始Markdown") {
				t.Fatal("a real recopy did not use current source and fresh feedback")
			}
		})
	}
}
