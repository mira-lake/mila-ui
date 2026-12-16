package speechbubbleexamples_test

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	speechbubbleexamples "github.com/mira-lake/mila-ui/examples/speechbubble"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSpeechBubbleExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	t.Run("SpeechBubble-01", func(t *testing.T) {
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(speechbubbleexamples.SpeechBubble01)
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Copy message"); err != nil {
			t.Fatalf("click Copy message: %v", err)
		}
		if tt.Clipboard() == "" {
			t.Fatal("copy button did not write bubble text to clipboard")
		}
	})

	t.Run("SpeechBubble-02", func(t *testing.T) {
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(speechbubbleexamples.SpeechBubble02)
		}, 960, 640)
		defer tt.Close()

		for _, want := range []string{
			"Leading, for an incoming message.",
			"Centered, for a standalone quotation.",
			"Yes, let’s continue with this direction.",
		} {
			if !tt.HasText(want) {
				t.Fatalf("missing bubble text %q", want)
			}
		}
	})

	t.Run("SpeechBubble-03", func(t *testing.T) {
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(speechbubbleexamples.SpeechBubble03)
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if !tt.HasText("Turn 73") {
			t.Fatal("missing Turn 73 metadata")
		}
	})

	t.Run("SpeechBubble-04", func(t *testing.T) {
		bmp := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 320, 200)))
		model := &speechbubbleexamples.AttachmentMessageModel{
			ID:       "msg-1",
			Window:   "win-1",
			Expanded: ui.NewSignal(true),
			Images: []*speechbubbleexamples.ImageAttachment{
				{ID: "img-1", Name: "layout-01.png", Size: "2.4 MB", Image: bmp},
			},
			Files: []speechbubbleexamples.FileAttachment{
				{ID: "spec", Card: speechbubble.AttachmentOptions{Name: prop.Str("design-spec.pdf"), Metadata: prop.Str("1.8 MB")}},
			},
		}
		defer model.ReplyReader.Reset()
		defer model.Viewer.Dismiss()

		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceGroup)).Children(func() {
				speechbubbleexamples.SpeechBubble04(model, "Please review the attached layout and spec.")
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Advance(time.Second)

		if !tt.HasText("design-spec.pdf") {
			t.Fatal("missing file attachment card")
		}
		if err := tt.Click("layout-01.png"); err != nil {
			t.Fatalf("open image attachment: %v", err)
		}
		if !model.Viewer.IsOpen() {
			t.Fatal("clicking image attachment did not open imageviewer")
		}
	})

	t.Run("SpeechBubble-05", func(t *testing.T) {
		var clicked speechbubble.InlineTag
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				speechbubbleexamples.SpeechBubble05(func(tag speechbubble.InlineTag) { clicked = tag })
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("/review"); err != nil {
			t.Fatalf("click /review inline tag: %v", err)
		}
		if clicked.ID != "cmd-review" {
			t.Fatalf("clicked inline tag = %+v, want cmd-review", clicked)
		}
	})
}
