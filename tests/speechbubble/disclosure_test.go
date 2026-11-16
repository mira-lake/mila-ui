package speechbubble_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
)

func TestBubbleDefaultDisclosureKeepsAttachmentsAndOriginalCopy(t *testing.T) {
	body := strings.Repeat("Keep this original line.\n", 9)
	expanded := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Children(func() {
			c.Key("message")
			speechbubble.Bubble(c, speechbubble.Options{
				Text: body, Expanded: &expanded, Metadata: "Turn 8",
				Attachments: func() {
					speechbubble.Attachment(c, speechbubble.AttachmentOptions{Name: "notes.pdf", Metadata: "24 KB"})
				},
				Actions: func() { button.CopyButton(c, "Copy original", body, button.CopyButtonOptions{}) },
			})
		})
	}, 390, 900)
	tt.SetLocale("en")
	tt.Advance(time.Second)
	before, ok := tt.Find("notes.pdf")
	if !ok || !tt.HasText("Read more") || expanded {
		t.Fatal("long message did not start folded with its attachment visible")
	}
	if err := tt.Click("Copy original"); err != nil || tt.Clipboard() != body {
		t.Fatal("folded copy lost the original body", err)
	}
	if err := tt.Click("Read more"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	after, _ := tt.Find("notes.pdf")
	if !expanded || after.Y <= before.Y || !tt.HasText("Show less") {
		t.Fatal("disclosure did not reveal the complete body above the attachment")
	}
	body += "An appended line."
	tt.Frame()
	if !expanded || !tt.HasText("Show less") {
		t.Fatal("message update reset expansion")
	}
	if err := tt.Click("Show less"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if expanded || !tt.HasText("Turn 8") || !tt.HasText("notes.pdf") || tt.FramePending() {
		t.Fatal("collapse hid independent content or failed to settle")
	}
}

func TestBubbleDisclosureUsesMeasuredLinesAndRetainsKeyedLocalState(t *testing.T) {
	order := []string{"long", "short"}
	text := strings.Repeat("长消息 English words retain their full value. ", 12)
	width := float32(200)
	lines := 2
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			for _, id := range order {
				c.Key(id)
				body := "Hi"
				if id == "long" {
					body = text
				}
				speechbubble.Bubble(c, speechbubble.Options{Text: body, MaxWidth: width, PreviewLines: lines})
			}
		})
	}, 900, 1400)
	tt.SetLocale("en")
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Read more"); !ok {
		t.Fatal("wrapped text was not folded")
	}
	if err := tt.Click("Read more"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	order[0], order[1] = order[1], order[0]
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText("Show less") || !tt.HasText("Hi") {
		t.Fatal("keyed reorder lost local expansion")
	}
	text, width, lines = "A few words fit on one line at this width.", 800, 2
	tt.Frame()
	tt.Advance(time.Second)
	if tt.HasText("Read more") || tt.HasText("Show less") {
		t.Fatal("short text acquired an unnecessary disclosure")
	}
	width = 160
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText("Show less") {
		t.Fatal("width change lost retained expansion intent")
	}
	lines = -1
	tt.Frame()
	tt.Advance(time.Second)
	if tt.HasText("Read more") || tt.HasText("Show less") {
		t.Fatal("negative line budget did not opt out of folding")
	}
}
