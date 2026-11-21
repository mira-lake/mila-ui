package markdown_test

import (
	"errors"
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
	for _, scenario := range []string{"source-updated", "reader-replaced", "copy-disabled"} {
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
			switch scenario {
			case "source-updated":
				source = "# Replacement\n"
			case "reader-replaced":
				state = &markdownui.MarkdownState{}
			case "copy-disabled":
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

func TestMarkdownSourceCopyRefusalAndImmediateRetry(t *testing.T) {
	const source = "**Before**\r\n\r\n```go\r\n\tvalue := 42  \r\n```\r\n"
	var state markdownui.MarkdownState
	tt := ui.NewTester(func(c *ui.Context) {
		markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{CopySource: true})
	}, 620, 420)
	tt.SetLocale("en")
	tt.SetClipboard("previous")
	tt.FailClipboard(errors.New("write refused"))
	if err := tt.Click("Copy original Markdown"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "previous" || tt.HasText("Original Markdown copied") || !tt.HasText("Copy failed") {
		t.Fatalf("refused copy: clipboard %q, feedback %q", tt.Clipboard(), tt.Texts())
	}
	tt.FailClipboard(nil)
	if err := tt.Click("Copy failed"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != source || !tt.HasText("Original Markdown copied") || tt.HasText("Copy failed") {
		t.Fatalf("retry: clipboard %q, feedback %q", tt.Clipboard(), tt.Texts())
	}
}

func TestMarkdownFenceReceiptDoesNotFollowReplacedReader(t *testing.T) {
	const source = "```go\npackage document\n```\n"
	var first, second markdownui.MarkdownState
	shown := &first
	tt := ui.NewTester(func(c *ui.Context) {
		markdownui.MarkdownReader(c.Key("reader"), shown, source, markdownui.MarkdownReaderOptions{CopyCode: true})
	}, 450, 300)
	tt.SetLocale("en")
	if err := tt.Click("Copy code"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Copied") {
		t.Fatal("missing original copy feedback")
	}
	shown = &second
	tt.Frame()
	if tt.HasText("Copied") || !tt.HasText("Copy") {
		t.Fatal("new reader inherited the previous reader's fence receipt")
	}
}
