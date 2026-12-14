package speechbubble_test

import (
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBubbleAttachmentPreviewOmitsEmptyTailAndKeepsOriginal(t *testing.T) {
	text := "📎 First line\n第二行\nThird line\nFourth line\nLast visible line\n \t\u3000\nLater paragraph."
	lines, expanded := ui.NewSignal(6), ui.NewSignal(false)
	source := ui.NewSignal(text)
	var bubble ui.Element

	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.DynamicOn(lines.Get, func(n int) {
			speechbubble.Bubble(speechbubble.Options{
				Text: source.Get, Expanded: expanded, PreviewLines: n, AttachmentCount: 1,
				Attachments: func() {
					ui.Column().Style(s.Width(300), s.MaxWidth(s.Percent(100))).Children(func() {
						speechbubble.Attachment(speechbubble.AttachmentOptions{Name: prop.Str("notes.pdf")})
					})
				},
				Actions: func() { button.CopyButton("Copy original", source, button.CopyButtonOptions{}) },
			}).Ref(&bubble)
		})
	}, testkit.WithSize(390, 800))
	tt.SetLocale("en")
	tt.Advance(time.Second)
	toggle, ok := tt.Find("Show all")
	lineHeight := theme.TokensFor(theme.Theme(false)).Typography.ReadingSize * theme.LineHeightBody
	if !ok || math.Abs(float64(toggle.Y-bubble.Bounds().Y-12-4-5*lineHeight)) > 1 {
		t.Fatalf("blank preview row still separates text from disclosure: %+v %+v", bubble.Bounds(), toggle)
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
	if _, visible := tt.AccessByRole(ui.RoleGroup, "notes.pdf"); !visible || !expanded.Peek() {
		t.Fatal("opening did not reveal the complete message")
	}
	expanded.Set(false)
	text = strings.Repeat("A filled row.\n", 9)
	source.Set(text)
	tt.Frame()
	tt.Advance(time.Second)
	toggle, _ = tt.Find("Show all")
	if math.Abs(float64(toggle.Y-bubble.Bounds().Y-12-4-6*lineHeight)) > 1 {
		t.Fatal("a text update reused the trimmed preview height")
	}
	lines.Set(4)
	tt.Frame()
	tt.Advance(time.Second)
	toggle, _ = tt.Find("Show all")
	if math.Abs(float64(toggle.Y-bubble.Bounds().Y-12-4-4*lineHeight)) > 1 || tt.FrameRequested() {
		t.Fatal("line-budget update did not settle at the new preview height")
	}
}
