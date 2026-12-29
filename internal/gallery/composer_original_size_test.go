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
			tt := newGalleryTester(t, s.View, float32(w), float32(h))
			tt.SetLocale("en")
			tt.Frame()

			if w == 390 {
				firstRow := originalSizeBounds(t, tt, "Back to catalogue")
				secondRow := originalSizeBounds(t, tt, "Previous")
				for _, label := range []string{"Back to catalogue", "View all 9", "Previous", "Next"} {
					box := originalSizeBounds(t, tt, label)
					center := box.Y + box.H/2
					if (center < firstRow.Y || center > firstRow.Y+firstRow.H) &&
						(center < secondRow.Y || center > secondRow.Y+secondRow.H) {
						t.Fatalf("narrow English navigation action %q is on an extra row: %+v", label, box)
					}
				}
				if tt.HasText("On this page") {
					t.Fatal("single-section Composer-03 should hide On this page TOC trigger")
				}
			}
			entry := originalSizeBounds(t, tt, "Original-size preview")
			contents := originalSizeBounds(t, tt, "Message composer")
			if entry.Y+entry.H > contents.Y || entry.Y < 150 {
				t.Fatalf("preview action %+v should be above the example in the document: %+v", entry, contents)
			}

			d := &s.Composers.AttachmentsForm
			d.ThresholdKey.Set("compact")
			d.Composer.ReplaceDraft("Keep this draft")
			doc := s.documentState()
			doc.Scroll.ScrollTo(0, entry.Y-doc.viewport.Bounds().Y-8)
			tt.Frame()
			detailY := doc.Scroll.Y()
			if detailY < 100 {
				t.Fatalf("detail scroll precondition = %v", detailY)
			}

			clickOriginalSize(t, tt, "Original-size preview")
			if !tt.HasText(fmt.Sprintf("%d × %d DIP", w, h)) || tt.HasText("View all 8") {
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
			// The component contributes its own border and inner padding. Measure
			// from the editor and Send edges on opposite sides of the card.
			wantWidth, inset := float32(680), float32(15)
			if w == 390 {
				wantWidth, inset = 366, 11
			}
			cardLeft, cardRight := before.X-inset, send.X+send.W+inset
			if cardRight-cardLeft != wantWidth || cardLeft != (float32(w)-wantWidth)/2 {
				t.Fatalf("card spans %.0f–%.0f, want centered %.0f DIP", cardLeft, cardRight, wantWidth)
			}
			response := originalSizeBounds(t, tt, galleryText("en", "composerOriginalSizeResponse"))
			if response.X != cardLeft || response.X+response.W > cardRight {
				t.Fatalf("conversation response %+v should share card edges %.0f–%.0f", response, cardLeft, cardRight)
			}
			if send.Y+send.H < float32(h)-40 || send.Y+send.H > float32(h) {
				t.Fatalf("send control %+v is outside the bottom dock", send)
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
			beforeSnippets := len(d.Composer.PastedSnippets())
			tt.SetClipboard(strings.Repeat("retry interval\n", 6))
			tt.Key(ui.Cmd, ui.KeyV)
			if len(d.Composer.PastedSnippets()) != beforeSnippets+1 || !strings.HasPrefix(d.Composer.Text, draft) || !strings.Contains(d.Composer.Text, "[Paste ") {
				t.Fatalf("paste should add one card and insert an inline anchor: text=%q snippets=%d want=%d", d.Composer.Text, len(d.Composer.PastedSnippets()), beforeSnippets+1)
			}
			afterPasteDraft := d.Composer.Text
			clickOriginalSize(t, tt, "Back to details")
			if !tt.Focused("Original-size preview") || doc.Scroll.Y() != detailY ||
				d.Composer.Text != afterPasteDraft || len(d.Composer.PastedSnippets()) != beforeSnippets+1 {
				t.Fatalf("return lost focus, scroll or draft state: focus=%t scroll=%v want=%v", tt.Focused("Original-size preview"), doc.Scroll.Y(), detailY)
			}
		})
	}
}

func TestComposerOriginalSizeEscape(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-03")
	tt := newGalleryTester(t, s.View, 390, 844)
	tt.SetLocale("en")
	tt.Frame()
	clickOriginalSize(t, tt, "Original-size preview")
	send := originalSizeBounds(t, tt, "Send")
	tt.Scroll(ui.Point{X: 96, Y: send.Y + send.H/2}, 500, 0)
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

	beforeDraft := s.Composers.AttachmentsForm.Composer.Text
	clickOriginalSize(t, tt, "Message composer")
	tt.Compose("nihao", 5)
	tt.Key(0, ui.KeyEscape)
	if !s.Browser.OriginalSizeOpen || s.Composers.AttachmentsForm.Composer.Text != beforeDraft {
		t.Fatal("Escape during preedit should leave the preview open and draft uncommitted")
	}
	tt.Compose("", 0)
	clickOriginalSize(t, tt, "Expand composer")
	if !s.Composers.AttachmentsForm.Composer.Expanded {
		t.Fatal("inline expansion did not reach the shared Composer")
	}
	tt.Key(0, ui.KeyEscape)
	if !s.Browser.OriginalSizeOpen || s.Composers.AttachmentsForm.Composer.Expanded {
		t.Fatal("Escape while expanded should collapse the composer first and keep the preview open")
	}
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

func TestComposerOriginalSizeEscapeBeforeEditorFocus(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-03")
	tt := newGalleryTester(t, s.View, 1280, 900)
	tt.SetLocale("en")
	clickOriginalSize(t, tt, "Original-size preview")
	clickOriginalSize(t, tt, "Expand composer")
	d := &s.Composers.AttachmentsForm
	if !d.Composer.Expanded || tt.Focused("Message composer") {
		t.Fatal("expected expanded composer with focus outside the editor")
	}
	tt.Key(0, ui.KeyEscape)
	if !s.Browser.OriginalSizeOpen || d.Composer.Expanded {
		t.Fatal("first Escape should collapse without closing the preview")
	}
	tt.Key(0, ui.KeyEscape)
	if s.Browser.OriginalSizeOpen || !tt.Focused("Original-size preview") {
		t.Fatal("second Escape should close the preview and restore focus")
	}
}
