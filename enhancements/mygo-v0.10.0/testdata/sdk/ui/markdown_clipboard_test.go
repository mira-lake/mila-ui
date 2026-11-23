package ui_test

import (
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

func TestMarkdownClipboardWritesAndLateReply(t *testing.T) {
	for _, change := range []string{"replace fence", "replace document", "remount button"} {
		t.Run(change, func(t *testing.T) {
			source, payload := "```go\none\n```\n", "one\n"
			shown := true
			opts := markdown.Options{
				Reveal: &markdown.Reveal{Unit: markdown.AtOnce, Fade: -1},
				CodeBlock: func(c *ui.Context, b *markdown.CodeBlockView) {
					if shown {
						b.CopyButton(c)
					}
					b.Body(c)
				},
			}
			tt := ui.NewTester(func(c *ui.Context) { markdown.Stream(c, source, &opts) }, 420, 280)
			p := ui.ProbeClipboard(tt)
			click := func() {
				t.Helper()
				if err := tt.Click("Copy code"); err != nil {
					t.Fatal(err)
				}
			}
			tt.SetClipboard("previous")
			tt.FailClipboard(errors.New("write refused"))
			click()
			source += "\nappended prose\n"
			tt.Frame()
			click() // the closed fence still owns its pending write
			tt.Advance(3 * time.Second)
			if p.Writes != 1 || len(p.Replies) != 1 || tt.Clipboard() != "previous" || tt.HasText("Copied") || tt.HasText("Copy failed") {
				t.Fatalf("pending: %d writes, %d replies, %q, %q", p.Writes, len(p.Replies), tt.Clipboard(), tt.Texts())
			}

			switch change {
			case "replace fence":
				source, payload = "```go\ntwo\n```\n", "two\n"
			case "replace document":
				source = "```go\none\n```\n\nother prose\n"
			case "remount button":
				shown = false
				tt.Frame()
				if _, ok := tt.Find("Copy code"); ok || !tt.HasText("one") {
					t.Fatal("expected only the fence body to remain")
				}
				shown = true
			}
			tt.Frame()
			tt.FailClipboard(nil)
			click()
			if p.Writes != 2 || len(p.Replies) != 2 || tt.Clipboard() != payload || tt.HasText("Copied") {
				t.Fatalf("replacement: %d writes, %d replies, %q, %q", p.Writes, len(p.Replies), tt.Clipboard(), tt.Texts())
			}
			p.Replies[1]()
			tt.Frame()
			p.Replies[0]()
			tt.Frame()
			if p.Writes != 2 || !tt.HasText("Copied") || tt.HasText("Copy failed") {
				t.Fatalf("late refusal: %d writes, feedback %q", p.Writes, tt.Texts())
			}
			t.Logf("writes=%d, replies=%d, clipboard=%q, feedback=%q", p.Writes, len(p.Replies), tt.Clipboard(), tt.Texts())
		})
	}
}
