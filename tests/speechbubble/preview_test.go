package speechbubble_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBubbleAttachmentPreviewOmitsEmptyTailAndKeepsOriginal(t *testing.T) {
	text := "📎 First line\n第二行\nThird line\nFourth line\nLast visible line\n \t\u3000\nLater paragraph."
	lines, expanded := 6, false
	var bubble ui.Handle
	var bounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		speechbubble.Bubble(c, speechbubble.Options{
			Text: text, Expanded: &expanded, PreviewLines: lines, AttachmentCount: 1,
			Attachments: func() {
				ui.Column(c).Width(300).MaxWidthPercent(100).Children(func() {
					speechbubble.Attachment(c, speechbubble.AttachmentOptions{Name: "notes.pdf"})
				})
			},
			Actions: func() { button.CopyButton(c, "Copy original", text, button.CopyButtonOptions{}) },
		}).Bind(&bubble)
		bounds = bubble.Bounds(c)
	}, 390, 800)
	tt.SetLocale("en")
	tt.Advance(time.Second)
	toggle, ok := tt.Find("Show all")
	lineHeight := theme.TokensFor(theme.Theme(false)).Typography.ReadingSize * theme.LineHeightBody
	if !ok || math.Abs(float64(toggle.Y-bounds.Y-12-4-5*lineHeight)) > 1 {
		t.Fatalf("blank preview row still separates text from disclosure: %+v %+v", bounds, toggle)
	}
	if err := tt.Click("Copy original"); err != nil || tt.Clipboard() != text {
		t.Fatal("preview trimming changed copied text", err)
	}
	if _, visible := tt.AccessByRole(ui.RoleGroup, "notes.pdf"); visible {
		t.Fatal("preview trimming exposed a folded attachment")
	}
	if err := tt.Click("Show all"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if _, visible := tt.AccessByRole(ui.RoleGroup, "notes.pdf"); !visible || !expanded {
		t.Fatal("opening did not reveal the complete message")
	}
	expanded = false
	text = strings.Repeat("A filled row.\n", 9)
	tt.Frame()
	tt.Advance(time.Second)
	toggle, _ = tt.Find("Show all")
	if math.Abs(float64(toggle.Y-bounds.Y-12-4-6*lineHeight)) > 1 {
		t.Fatal("a text update reused the trimmed preview height")
	}
	lines = 4
	tt.Frame()
	tt.Advance(time.Second)
	toggle, _ = tt.Find("Show all")
	if math.Abs(float64(toggle.Y-bounds.Y-12-4-4*lineHeight)) > 1 || tt.FramePending() {
		t.Fatal("line-budget update did not settle at the new preview height")
	}
}
