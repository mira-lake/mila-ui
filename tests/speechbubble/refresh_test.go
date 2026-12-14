package speechbubble_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
)

func TestBubbleEmptyAttachmentSlotTakesNoPreviewHeight(t *testing.T) {
	hidden, withAttachment := ui.NewSignal(false), ui.NewSignal(true)
	render := func(attachments func()) {
		speechbubble.Bubble(speechbubble.Options{
			Attachments: attachments,
			Metadata:    prop.Str("Turn 1"),
		})
	}
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Hidden(hidden).Children(func() {
			render(func() {
				ui.Show(withAttachment, func() {
					speechbubble.Attachment(speechbubble.AttachmentOptions{Name: prop.Str("notes.pdf")})
				})
			})
		})
	}, testkit.WithSize(360, 500))
	tt.Advance(time.Second)
	withAttachment.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	empty, ok := tt.Find("Turn 1")
	control := testkit.New(t, func() { render(nil) }, testkit.WithSize(360, 500))
	want, _ := control.Find("Turn 1")
	if !ok || empty.Y != want.Y || tt.FrameRequested() {
		t.Fatalf("empty attachment slot kept preview height: footer y=%g, want %g", empty.Y, want.Y)
	}
	hidden.Set(true)
	tt.Frame()
	withAttachment.Set(true)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleGroup, "notes.pdf"); ok {
		t.Fatal("hidden message exposed the restored attachment")
	}
	hidden.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleGroup, "notes.pdf"); !ok || tt.FrameRequested() {
		t.Fatal("remounted message did not expose its restored attachment and settle")
	}
}

func TestBubbleLargerBudgetRevealsActionsBeforeTheyBecomeReachable(t *testing.T) {
	lines := ui.NewSignal(2)
	opened := ""
	tt := testkit.New(t, func() {
		ui.DynamicOn(lines.Get, func(n int) {
			speechbubble.Bubble(speechbubble.Options{
				PreviewLines: n,
				Metadata:     prop.Str("Turn 2"),
				Attachments: func() {
					ui.Column().Style(s.Width(280), s.Gap(12)).Children(func() {
						for _, name := range []string{"first.pdf", "last.pdf"} {

							speechbubble.Attachment(speechbubble.AttachmentOptions{
								Name: prop.Str(name), OnOpen: func() { opened = name },
							})
						}
					})
				},
			})
		})
	}, testkit.WithSize(360, 500))
	tt.SetLocale("en")
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Show all"); !ok {
		t.Fatal("short preview did not acquire disclosure")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "last.pdf"); ok {
		t.Fatal("short preview exposed the last attachment")
	}
	lines.Set(12)
	tt.Frame()
	card, ok := tt.AccessByRole(ui.RoleButton, "last.pdf")
	footer, _ := tt.Find("Turn 2")
	if !ok || card.Bounds.Y+card.Bounds.H > footer.Y {
		t.Fatalf("budget update did not reveal the complete actionable body: card %+v, footer %+v", card.Bounds, footer)
	}
	if err := tt.Click("last.pdf"); err != nil || opened != "last.pdf" {
		t.Fatalf("newly revealed attachment did not activate: %q, %v", opened, err)
	}
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleButton, "last.pdf"); !ok || tt.FrameRequested() {
		t.Fatal("the now-complete message did not restore its actions and settle")
	}
}
