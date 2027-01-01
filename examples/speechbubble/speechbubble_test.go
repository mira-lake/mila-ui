package speechbubbleexamples_test

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	speechbubbleexamples "github.com/mira-lake/mila-ui/examples/speechbubble"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/speechbubble"
)

func TestSpeechBubble06CopyAfterTranslation(t *testing.T) {
	ui.TakeTurn(t)
	sent := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill)).Children(func() {
			speechbubbleexamples.SpeechBubble06(sent)
		})
	}, 960, 640)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Advance(time.Second)
	center := func(role ui.AccessRole, name string) ui.Point {
		t.Helper()
		n, ok := tt.AccessByRole(role, name)
		if !ok || n.Offscreen {
			t.Fatalf("no visible %q", name)
		}
		return n.Bounds.Center()
	}
	toggle := center(ui.RoleToggleButton, "Show original")
	copyAt := center(ui.RoleButton, "Copy")
	tr, _ := tt.AccessByRole(ui.RoleToggleButton, "Show original")
	cp, _ := tt.AccessByRole(ui.RoleButton, "Copy")
	if cp.Bounds.H != tr.Bounds.H || copyAt.Y != toggle.Y {
		t.Errorf("inconsistent footer icons: copy %v, translation %v", cp.Bounds, tr.Bounds)
	}
	tt.MoveTo(toggle)
	tt.Advance(time.Second)
	if got := center(ui.RoleButton, "Copy"); got != copyAt {
		t.Fatalf("copy moved on hover: %v -> %v", copyAt, got)
	}
	tt.ClickAt(toggle)
	tt.Advance(time.Second)
	copyAt.Y = center(ui.RoleButton, "Copy").Y
	tt.MoveTo(ui.Point{X: toggle.X, Y: copyAt.Y})
	tt.Advance(time.Second)
	next := center(ui.RoleButton, "Copy")
	if next != copyAt {
		t.Fatalf("copy moved while hovering the translation toggle: %v -> %v", copyAt, next)
	}
	tt.MoveTo(next)
	tt.Advance(time.Second)
	tt.ClickAt(next)
	tt.Advance(time.Second)
	if !sent.Peek() || tt.Clipboard() != "Update the confirmation dialog primary button label to 确认删除 and add regression tests." {
		t.Fatalf("copy after translation: sent=%v, clipboard=%q", sent.Peek(), tt.Clipboard())
	}
}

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

		scroll := ui.NewScrollState()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.ScrollView().TrackScroll(scroll).Style(style.Size(style.Fill)).Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceGroup)).Children(func() {
					speechbubbleexamples.SpeechBubble04(model, "Please review the attached layout and spec.")
				})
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
		tt.Key(0, ui.KeyEscape)
		tt.Advance(time.Second)
		tt.Resize(960, 260)
		tt.Scroll(model.Images[0].Trigger.Bounds().Center(), 0, 40)
		tt.Advance(time.Second)
		offset := scroll.Y()
		card, ok := tt.AccessByRole(ui.RoleButton, "layout-01.png")
		if offset <= theme.SpaceGroup || !ok || card.Offscreen || card.Bounds.Empty() {
			t.Fatalf("expected the message top offscreen and its attachment visible, offset=%g card=%v", offset, card.Bounds)
		}
		checkOpen := func() {
			t.Helper()
			dialog, ok := tt.AccessByRole(ui.RoleDialog, "")
			if !model.Viewer.IsOpen() || !ok || dialog.Offscreen || dialog.Bounds.Empty() {
				t.Fatalf("expected a visible image viewer, open=%t bounds=%v", model.Viewer.IsOpen(), dialog.Bounds)
			}
		}
		if err := tt.Click("layout-01.png"); err != nil {
			t.Fatal(err)
		}
		checkOpen()
		tt.Key(0, ui.KeyEscape)
		tt.Advance(time.Second)
		if _, ok := tt.AccessByRole(ui.RoleDialog, ""); ok || model.Viewer.IsOpen() || !tt.Focused("layout-01.png") || scroll.Y() != offset {
			t.Fatal("Escape did not close the viewer and restore attachment focus in place")
		}
		tt.Key(0, ui.KeyEnter)
		checkOpen()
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
