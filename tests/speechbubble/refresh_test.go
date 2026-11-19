package speechbubble_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
)

func TestBubbleEmptyAttachmentSlotTakesNoPreviewHeight(t *testing.T) {
	visible, withAttachment := true, true
	render := func(c *ui.Context, attachments func()) {
		speechbubble.Bubble(c, speechbubble.Options{
			Attachments: attachments,
			Metadata:    "Turn 1",
		})
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Hidden(!visible).Children(func() {
			render(c, func() {
				if withAttachment {
					speechbubble.Attachment(c, speechbubble.AttachmentOptions{Name: "notes.pdf"})
				}
			})
		})
	}, 360, 500)
	tt.Advance(time.Second)
	withAttachment = false
	tt.Frame()
	tt.Advance(time.Second)
	empty, ok := tt.Find("Turn 1")
	control := ui.NewTester(func(c *ui.Context) { render(c, nil) }, 360, 500)
	want, _ := control.Find("Turn 1")
	if !ok || empty.Y != want.Y || tt.FramePending() {
		t.Fatalf("empty attachment slot kept preview height: footer y=%g, want %g", empty.Y, want.Y)
	}
	visible = false
	tt.Frame()
	withAttachment = true
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleGroup, "notes.pdf"); ok {
		t.Fatal("hidden message exposed the restored attachment")
	}
	visible = true
	tt.Frame()
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleGroup, "notes.pdf"); !ok || tt.FramePending() {
		t.Fatal("remounted message did not expose its restored attachment and settle")
	}
}

func TestBubbleLargerBudgetRevealsActionsBeforeTheyBecomeReachable(t *testing.T) {
	lines := 2
	opened := ""
	tt := ui.NewTester(func(c *ui.Context) {
		speechbubble.Bubble(c, speechbubble.Options{
			PreviewLines: lines,
			Metadata:     "Turn 2",
			Attachments: func() {
				ui.Column(c).Width(280).Gap(12).Children(func() {
					for _, name := range []string{"first.pdf", "last.pdf"} {
						c.Key(name)
						speechbubble.Attachment(c, speechbubble.AttachmentOptions{
							Name: name, OnOpen: func() { opened = name },
						})
					}
				})
			},
		})
	}, 360, 500)
	tt.SetLocale("en")
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Show all"); !ok {
		t.Fatal("short preview did not acquire disclosure")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "last.pdf"); ok {
		t.Fatal("short preview exposed the last attachment")
	}
	lines = 12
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
	if _, ok := tt.AccessByRole(ui.RoleButton, "last.pdf"); !ok || tt.FramePending() {
		t.Fatal("the now-complete message did not restore its actions and settle")
	}
}
