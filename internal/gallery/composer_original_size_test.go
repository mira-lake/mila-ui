package gallery

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestComposerOriginalSizeLayout(t *testing.T) {
	for _, size := range [][2]int{{1280, 900}, {390, 844}} {
		w, h := size[0], size[1]
		t.Run(fmt.Sprintf("%dx%d", w, h), func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Composer-03")
			tt := ui.NewTester(s.View, w, h)
			tt.SetLocale("en")
			tt.Frame()

			d := &s.Composers.AttachmentsForm
			d.ThresholdKey = "compact"
			d.Composer.Text = "Keep this draft"
			doc := s.documentState()
			doc.Scroll.Y = 140
			tt.Frame()
			detailY := doc.Scroll.Y
			if detailY < 100 {
				t.Fatalf("detail scroll precondition = %v", detailY)
			}

			clickOriginalSize(t, tt, "Original-size preview")
			if !tt.HasText(fmt.Sprintf("%d × %d DIP", w, h)) || tt.HasText("View all 7") {
				t.Fatal("preview should show the window dimensions in place of the detail")
			}
			if location := s.BrowserLocation(); location != "#components/Composer-03" {
				t.Fatalf("preview changed canonical route: %s", location)
			}
			if !tt.Focused("Back to details") || d.Composer.Text != "Keep this draft" {
				t.Fatal("preview did not move focus and retain the draft")
			}
			body := originalSizeBounds(t, tt, "Investigating a latency spike")
			before := originalSizeBounds(t, tt, "Message composer")
			send := originalSizeBounds(t, tt, "Send")
			if body.Y != 44 || body.Y+body.H > before.Y || body.H < float32(h)/2 {
				t.Fatalf("conversation viewport %+v does not fill the space above editor %+v", body, before)
			}
			if send.X+send.W > float32(w)-documentExampleInset || send.Y+send.H < float32(h)-40 || send.Y+send.H > float32(h) {
				t.Fatalf("send control %+v is outside the bottom dock", send)
			}
			if before.W > composerAttachmentsWidth || before.W < min(600, float32(w)-110) ||
				before.X < documentExampleInset || before.X+before.W > float32(w)-documentExampleInset {
				t.Fatalf("editor width should respond within the host gutters: %+v", before)
			}
			clickOriginalSize(t, tt, "Message composer")
			for range 4 {
				tt.Key(0, ui.KeyEnter)
				tt.Type("Another line")
			}
			after := originalSizeBounds(t, tt, "Message composer")
			bodyAfter := originalSizeBounds(t, tt, "Investigating a latency spike")
			if after.H <= before.H || bodyAfter.H >= body.H ||
				originalSizeBounds(t, tt, "Send").Y != send.Y {
				t.Fatalf("editor should grow upward and give up conversation space: before %+v after %+v", before, after)
			}
			draft := d.Composer.Text
			tt.SetClipboard(strings.Repeat("retry interval\n", 6))
			tt.Key(ui.Cmd, ui.KeyV)
			if len(d.Composer.PastedSnippets()) != 2 || d.Composer.Text != draft {
				t.Fatal("paste should add exactly one card using the detail thresholds")
			}
			clickOriginalSize(t, tt, "Back to details")
			if !tt.Focused("Original-size preview") || doc.Scroll.Y != detailY ||
				d.Composer.Text != draft || len(d.Composer.PastedSnippets()) != 2 {
				t.Fatalf("return lost focus, scroll or draft state: focus=%t scroll=%v want=%v", tt.Focused("Original-size preview"), doc.Scroll.Y, detailY)
			}
		})
	}
}

func TestComposerOriginalSizeEscape(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-03")
	tt := ui.NewTester(s.View, 390, 844)
	tt.SetLocale("en")
	tt.Frame()
	clickOriginalSize(t, tt, "Original-size preview")
	send := originalSizeBounds(t, tt, "Send")
	tt.Scroll(48, send.Y+send.H/2, 500, 0)
	clickOriginalSize(t, tt, "Preview pasted text (14 lines)")
	if !tt.HasText("Restore to editor") {
		t.Fatal("pasted card popover did not open")
	}
	restore := originalSizeBounds(t, tt, "Restore to editor")
	chip := originalSizeBounds(t, tt, "Preview pasted text (14 lines)")
	if restore.X < 0 || restore.X+restore.W > 390 || restore.Y+restore.H > chip.Y {
		t.Fatalf("pasted card popup clipped or below its anchor: %+v", restore)
	}
	tt.Key(0, ui.KeyEscape)
	if !s.Browser.OriginalSizeOpen || tt.HasText("Restore to editor") {
		t.Fatal("first Escape should close the popover and keep the preview")
	}

	clickOriginalSize(t, tt, "Message composer")
	tt.Compose("nihao", 5)
	tt.Key(0, ui.KeyEscape)
	if !s.Browser.OriginalSizeOpen || s.Composers.AttachmentsForm.Composer.Text != "" {
		t.Fatal("Escape during preedit should leave the preview open and draft uncommitted")
	}
	tt.Compose("", 0)
	tt.Key(0, ui.KeyEscape)
	if s.Browser.OriginalSizeOpen || !tt.Focused("Original-size preview") {
		t.Fatal("idle Escape should return focus to the detail's preview action")
	}

	s.RestoreBrowserLocation("#components/Composer-01")
	tt.Frame()
	if tt.HasText("Original-size preview") {
		t.Fatal("sibling form should not expose the attachment preview action")
	}
	s.RestoreBrowserLocation("#components/module/composer")
	tt.Frame()
	if s.Mode != "module" || tt.HasText("Original-size preview") {
		t.Fatal("module should not expose the form's preview action")
	}
}

func clickOriginalSize(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}

func originalSizeBounds(t *testing.T, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	box, ok := tt.Find(label)
	if !ok {
		t.Fatalf("missing %q", label)
	}
	return box
}
