//go:build mila_enhanced

package markdown_test

import (
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func TestReaderFenceCopyReceiptAcrossStreamAndRemount(t *testing.T) {
	var state markdown.MarkdownState
	state.Native.Reveal = &native.Reveal{Unit: native.AtOnce, Fade: -1}
	o := markdown.MarkdownReaderOptions{CopyCode: true, Streaming: true}
	source := "```go\r\n\twork()  \r\n"
	tt := ui.NewTester(func(c *ui.Context) { markdown.MarkdownReader(c, &state, source, o) }, 540, 320)
	tt.SetLocale("ja")
	tt.SetClipboard("previous")
	const action, failed, copied = "コードをコピー", "コピーに失敗しました", "コピーしました"
	a, ok := tt.AccessByRole(ui.RoleButton, action)
	if !ok || !a.Disabled {
		t.Fatal("unfinished fence allowed copying")
	}
	tt.ClickAt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
	if tt.Clipboard() != "previous" {
		t.Fatal("unfinished fence changed the clipboard")
	}

	source += "```\r\n"
	tt.Frame()
	tt.FailClipboard(errors.New("write refused"))
	if err := tt.Click(action); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "previous" || !tt.HasText(failed) || tt.HasText(copied) {
		t.Fatalf("refusal: clipboard %q, feedback %q", tt.Clipboard(), tt.Texts())
	}
	tt.FailClipboard(nil)
	if err := tt.Click(action); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "\twork()  \n" || !tt.HasText(copied) || tt.HasText(failed) {
		t.Fatalf("retry: clipboard %q, feedback %q", tt.Clipboard(), tt.Texts())
	}
	source += "\r\nnext paragraph\r\n"
	tt.Frame()
	o.Streaming = false
	tt.Frame()
	if !tt.HasText(copied) {
		t.Fatal("appending prose and finishing the stream lost the closed fence's receipt")
	}
	o.CopyCode = false
	tt.Frame()
	if _, ok := tt.Find(action); ok || !tt.HasText("work()") {
		t.Fatal("disabling CopyCode should remove the action and keep the body")
	}
	o.CopyCode = true
	tt.Frame()
	if _, ok := tt.Find(action); !ok || tt.HasText(copied) || tt.HasText(failed) {
		t.Fatal("remounted action inherited a receipt")
	}

	tt.FailClipboard(errors.New("write refused"))
	if err := tt.Click(action); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2 * time.Second)
	if _, ok := tt.Find("コピー"); !ok || tt.HasText(failed) {
		t.Fatal("refusal did not return to the idle caption after two seconds")
	}
}
