package gallery

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMessageImagesRoutes(t *testing.T) {
	s := New()
	s.RestoreBrowserLocation("#components/SpeechBubble-04")
	if s.Code != "SpeechBubble-04" || s.BrowserLocation() != "#components/SpeechBubble-04" {
		t.Fatalf("locator did not reach attachment messages: %s", s.BrowserLocation())
	}
	s.Close()
	for _, retired := range []string{"message-images-single", "632"} {
		r := New()
		r.Mode = "catalog"
		r.RestoreBrowserLocation("#components/" + retired)
		if r.Mode != "catalog" {
			t.Fatalf("retired locator %q unexpectedly opened %s", retired, r.BrowserLocation())
		}
		r.Close()
	}
	retiredAttachmentIDs := map[string]bool{
		"message-images-compact":    true,
		"message-images-collected":  true,
		"message-attachments-mixed": true,
		"message-images-multiple":   true,
		"message-images-overflow":   true,
	}
	for _, e := range Catalog() {
		if retiredAttachmentIDs[e.key] ||
			(e.sourceFile == "message_images.go" && e.Code != "SpeechBubble-04") {
			t.Fatalf("content-count form remains discoverable: %s (%s)", e.Code, e.key)
		}
	}
}

func TestMessageImagesHistoryClosesOriginal(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/SpeechBubble-04")
	tt := newGalleryTester(t, s.View, 1280, 1500, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale("en")
	tt.Advance(time.Second)
	d := &s.MessageImages.Form
	mustClick(t, tt, "Show all")
	tt.Advance(time.Second)
	message := (*d.Messages.Peek())[0]
	original := (*message.Images.Peek())[0]
	label := messageImageLabel("en", message, original)
	mustClick(t, tt, label)
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Image 1 of 1"); !ok || !d.Viewer.IsOpen() {
		t.Fatal("original did not open on the attachment route")
	}
	request := d.Viewer.Request()

	s.RestoreBrowserLocation("#components/SpeechBubble-03")
	tt.Frame()
	tt.Advance(time.Second)
	if d.Viewer.IsOpen() || d.Viewer.Apply(request, d.item(message, original, "en")) {
		t.Fatal("history navigation retained the original or its request")
	}
	s.RestoreBrowserLocation("#components/SpeechBubble-04")
	tt.Frame()
	tt.Advance(time.Second)
	if _, ok := tt.AccessNamed("Close image viewer"); ok || d.Viewer.IsOpen() {
		t.Fatal("returning to the attachment route reopened the original")
	}
	if !message.Expanded.Peek() || tt.Focused(label) || mediaFramePending(tt) {
		t.Fatal("route return lost disclosure, restored stale focus, or kept requesting frames")
	}
	mustClick(t, tt, label)
	tt.Advance(time.Second)
	if !d.Viewer.IsOpen() || d.Viewer.Apply(request, d.item(message, original, "en")) {
		t.Fatal("reopening the original did not establish a fresh request")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if d.Viewer.IsOpen() || !tt.Focused(label) {
		t.Fatal("Escape did not close the reopened original and return focus")
	}
}

func TestMessageImagesScrolledPreview(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/SpeechBubble-04")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	tt.Advance(time.Second)
	d := &s.MessageImages.Form
	mustClick(t, tt, "Show all")
	tt.Advance(time.Second)
	d.ImageCount.Set(4)
	tt.Advance(time.Second)
	tt.Scroll(d.Fallback.Bounds().Center(), 0, 440)
	tt.Advance(time.Second)
	m := (*d.Messages.Peek())[0]
	images := d.images(m)
	mustClick(t, tt, messageCopy("en", "RetryNamed", map[string]any{"name": images[3].Name}))
	tt.Advance(time.Second)
	before := d.Fallback.Bounds()
	if before.Y >= 0 || d.Viewer.IsOpen() {
		t.Fatalf("expected a scrolled message after retry, got bounds=%v open=%t", before, d.Viewer.IsOpen())
	}

	checkDialog := func(position int) {
		t.Helper()
		want := images[position-1]
		if !d.Viewer.IsOpen() || d.Viewer.Request().Origin != d.origin(m, want) || d.Viewer.Current().Image != want.Image.Peek() {
			t.Fatalf("expected an opening for %s, got %v", want.Name, d.Viewer.Request())
		}
		if dialog, ok := tt.AccessByRole(ui.RoleDialog, fmt.Sprintf("Image %d of 4", position)); !ok || dialog.Offscreen {
			t.Fatalf("opened %s without a visible dialog", want.Name)
		}
	}
	mustClick(t, tt, messageImageLabel("en", m, images[0]))
	checkDialog(1)
	mustClick(t, tt, messageCopy("en", "Next"))
	checkDialog(2)
	mustClick(t, tt, messageCopy("en", "Next"))
	checkDialog(4)
	last := messageImageLabel("en", m, images[3])
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if !tt.Focused(last) || d.Viewer.IsOpen() || d.Fallback.Bounds() != before {
		t.Fatal("Escape did not restore focus to the displayed attachment in place")
	}
	tt.Key(0, ui.KeyEnter)
	checkDialog(4)
	mustClick(t, tt, "Close image viewer")
	tt.Advance(time.Second)
	if !tt.Focused(last) || d.Viewer.IsOpen() || d.Fallback.Bounds() != before {
		t.Fatal("close did not restore focus to the keyboard opener in place")
	}
	tt.Scroll(before.Center(), 0, -440)
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleDialog, ""); ok || d.Viewer.IsOpen() || d.Fallback.Bounds().Y < 0 {
		t.Fatal("scrolling back did not return to the message without a viewer")
	}
}

func TestMessageImagesComposition(t *testing.T) {
	for _, width := range []int{260, 740} {
		for _, count := range []float64{1, 3, 8} {
			d := &messageImagesDemo{}
			d.seed()
			d.ImageCount.Set(count)
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(false))
				ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(8)).Children(func() { renderMessageImages(d) })
			}, float32(width), 1600)
			tt.SetLocale("en")
			tt.Advance(time.Second)
			m := (*d.Messages.Peek())[0]
			if !tt.HasText(fmt.Sprintf("%d attachments", int(count)+len(m.Files))) {
				t.Fatal("folded message count omitted images or files")
			}
			mustClick(t, tt, "Show all")
			tt.Advance(time.Second)
			for _, im := range d.images(m) {
				if im.Image.Peek() == nil {
					continue
				}
				r, ok := tt.Find(messageImageLabel("en", m, im))
				if !ok || r.W <= 0 || r.H < 60 || r.X < 0 || r.X+r.W > float32(width)+1 {
					t.Fatalf("width=%d count=%v invalid card %+v", width, count, r)
				}
			}
			if tt.HasText("Show all 8 images") || tt.HasText("Scroll for all 8 images") {
				t.Fatal("attachment count acquired a separate disclosure")
			}
			for _, name := range []string{"design-spec.pdf", "project-notes.docx", "trace.json"} {
				if !tt.HasText(name) {
					t.Fatalf("missing mixed attachment %s", name)
				}
				if _, ok := tt.AccessByRole(ui.RoleButton, name); ok {
					t.Fatal("file without a destination became interactive")
				}
			}
			im := (*m.Images.Peek())[0]
			mustClick(t, tt, messageImageLabel("en", m, im))
			tt.Advance(time.Second)
			old := d.Viewer.Request()
			if count > 1 {
				d.step(1, "en")
				tt.Frame()
				tt.Advance(time.Second)
				if d.Viewer.Current().Origin != d.origin(m, (*m.Images.Peek())[1]) || d.Viewer.Apply(old, d.item(m, im, "en")) {
					t.Fatal("switch lost message scope or accepted an old generation")
				}
				im = (*m.Images.Peek())[1]
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(time.Second)
			if d.Viewer.IsOpen() || !tt.Focused(messageImageLabel("en", m, im)) {
				t.Fatal("Escape did not return to the current attachment")
			}
			if count == 8 {
				failed := (*m.Images.Peek())[3]
				label := messageCopy("en", "RetryNamed", map[string]any{"name": failed.Name})
				before, _ := tt.Find(label)
				mustClick(t, tt, label)
				tt.Advance(time.Second)
				after, _ := tt.Find(messageImageLabel("en", m, failed))
				if failed.Image.Peek() == nil || failed.Failed || before != after {
					t.Fatal("retry changed occurrence geometry")
				}
			}
			mustClick(t, tt, messageCopy("en", "Copy"))
			if tt.Clipboard() != messageCopy("en", "Body0") {
				t.Fatal("collapsed message copy lost the full text")
			}
			tt.MoveTo(ui.Point{X: 0, Y: 0})
			tt.Advance(4 * time.Second)
			if mediaFramePending(tt) {
				t.Fatal("idle attachment message keeps drawing")
			}
		}
	}
}

func TestMessageImagesIdentityAndRemoval(t *testing.T) {
	d := &messageImagesDemo{}
	d.seed()
	d.ImageCount.Set(8)
	other := &messageImagesDemo{}
	other.seed()
	other.ImageCount.Set(8)
	m := (*d.Messages.Peek())[0]
	im := (*m.Images.Peek())[0]
	req := d.Viewer.Open(d.item(m, im, "en"))
	if d.Viewer.Apply(imageviewer.Request{Origin: other.origin((*other.Messages.Peek())[0], (*(*other.Messages.Peek())[0].Images.Peek())[0]), Generation: req.Generation}, d.item(m, im, "en")) {
		t.Fatal("cross-window receipt")
	}
	reversed := slices.Clone(*m.Images.Peek())
	slices.Reverse(reversed)
	m.Images.Set(new(reversed))
	d.step(-1, "en")
	if d.Viewer.Current().Origin.Source != m.ID {
		t.Fatal("reorder lost message")
	}
	req = d.Viewer.Open(d.item(m, im, "en"))
	m.Images.Set(new(slices.DeleteFunc(slices.Clone(*m.Images.Peek()), func(x *messageImage) bool { return x.ID == im.ID })))
	tt := newGalleryTester(t, func() { renderMessageImages(d) }, 400, 400)
	tt.Advance(time.Second)
	if d.Viewer.IsOpen() || d.Viewer.Apply(req, d.item(m, im, "en")) {
		t.Fatal("deleted original remained live")
	}
	removed := &imageMessage{ID: "removed-message", Expanded: ui.NewSignal(true), Images: ui.NewSignal(&[]*messageImage{{ID: "original", Image: im.Image}})}
	d.Messages.Set(new(append(slices.Clone(*d.Messages.Peek()), removed)))
	d.Viewer.Open(d.item(removed, (*removed.Images.Peek())[0], "en"))
	tt.Frame()
	d.Messages.Set(new((*d.Messages.Peek())[:1]))
	tt.Frame()
	tt.Advance(time.Second)
	if d.Viewer.IsOpen() {
		t.Fatal("deleted message remained live")
	}
}

func TestMessageImagesViewerPositionAndConfiguration(t *testing.T) {
	d := &messageImagesDemo{}
	d.seed()
	d.ImageCount.Set(8)

	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { renderMessageImages(d) })

	}, 390, 1100)
	tt.SetLocale("en")
	tt.Advance(time.Second)
	m := (*d.Messages.Peek())[0]
	mustClick(t, tt, "Show all")
	tt.Advance(time.Second)
	mustClick(t, tt, messageImageLabel("en", m, (*m.Images.Peek())[1]))
	tt.Advance(time.Second)
	mustClick(t, tt, messageCopy("en", "Next"))
	tt.Advance(time.Second)
	if d.Viewer.Current().Origin.Item != "figure-4" || d.Viewer.Current().Title != "Image 5 of 8" || d.Viewer.Current().Metadata != "You · 10:42" || !m.Expanded.Peek() {
		t.Fatalf("switch changed message disclosure or lost image position: %+v", d.Viewer.Current())
	}
	// A host may fold the source while the modal is open; return reveals it.
	m.Expanded.Set(false)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	label := messageImageLabel("en", m, (*m.Images.Peek())[4])
	if !tt.Focused(label) {
		t.Fatal("focus did not return to the current card")
	}
	mustClick(t, tt, label)
	d.Viewer.Open(d.item(m, (*m.Images.Peek())[7], "en"))
	tt.Frame()
	tt.Advance(time.Second)
	next, ok := tt.AccessByRole(ui.RoleButton, messageCopy("en", "Next"))
	if !ok || !next.Disabled {
		t.Fatal("last image has an enabled next action")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	last := messageImageLabel("en", m, (*m.Images.Peek())[7])
	if !tt.Focused(last) {
		t.Fatal("Escape after host replacement did not return focus to the last image")
	}
	mustClick(t, tt, last)
	old := d.Viewer.Request()
	d.ImageCount.Set(1)
	d.IncludeFiles.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if d.Viewer.IsOpen() || d.Viewer.Apply(old, d.item(m, (*m.Images.Peek())[7], "en")) || tt.HasText("design-spec.pdf") {
		t.Fatal("configuration left a removed attachment/viewer live")
	}
	if !d.Fallback.Focused() {
		t.Fatal("removing the displayed image did not return focus to the message list")
	}
	if !tt.HasText("1 attachment") || tt.HasText("11 attachments") {
		t.Fatal("removing files left a stale attachment summary")
	}
}

func TestMessageImagesSwitchResetsViewportAndDrag(t *testing.T) {
	d := &messageImagesDemo{}
	d.seed()
	d.ImageCount.Set(3)
	m := (*d.Messages.Peek())[0]
	d.Viewer.Open(d.item(m, (*m.Images.Peek())[0], "en"))
	tt := newGalleryTester(t, func() { c := ui.Current(); c.SetTheme(theme.Theme(true)); renderMessageImages(d) }, 1000, 800)
	tt.SetLocale("en")
	tt.Advance(time.Second)
	d.Viewer.ActualSize()
	tt.Frame()
	tt.Advance(time.Second)
	tt.Press(ui.Point{X: 500, Y: 400}, 0)
	tt.MoveTo(ui.Point{X: 560, Y: 440})
	if x, y := d.Viewer.Pan(); x == 0 && y == 0 {
		t.Fatal("initial message original did not pan")
	}
	d.step(1, "en")
	// A queued zoom before the next original's first layout must use its own
	// fit scale, even when the previous original was actual-size and dragging.
	d.Viewer.ZoomIn()
	tt.Frame()
	tt.Advance(time.Second)
	want := float32(800-64-60) / 2640 * 1.5
	if got := d.Viewer.EffectiveScale(); got < want-.001 || got > want+.001 {
		t.Fatalf("group switch inherited stale scale: got %v want %v", got, want)
	}
	d.Viewer.ActualSize()
	tt.Frame()
	tt.Advance(time.Second)
	tt.MoveTo(ui.Point{X: 680, Y: 500})
	if x, y := d.Viewer.Pan(); x != 0 || y != 0 {
		t.Fatalf("group switch inherited drag: (%v,%v)", x, y)
	}
	tt.Release(ui.Point{X: 680, Y: 500})
	if !d.Viewer.IsOpen() {
		t.Fatal("old gesture release dismissed new original")
	}
}

func TestMessageImagesNavigationDuringHostUpdate(t *testing.T) {
	for _, tc := range []struct {
		action, change        string
		start, release, fresh int // One-based positions; release is zero when closed.
	}{
		{"Next", "replace", 1, 5, 6},
		{"Previous", "replace", 7, 5, 2},
		{"Next", "reopen", 1, 1, 2},
		{"Previous", "reopen", 7, 7, 6},
		{"Next", "apply", 2, 3, 5},
		{"Previous", "apply", 5, 3, 2},
		{"Next", "close", 1, 0, 2},
		{"Previous", "close", 7, 0, 6},
	} {
		for _, timing := range []string{"at-release", "after-two-frames"} {
			t.Run(tc.action+"/"+tc.change+"/"+timing, func(t *testing.T) {
				var d messageImagesDemo
				d.seed()
				t.Cleanup(d.Viewer.Dismiss)
				d.ImageCount.Set(8)
				m := (*d.Messages.Peek())[0]
				m.Expanded.Set(true)
				open := func(position int) imageviewer.Request {
					return d.Viewer.Open(d.item(m, (*m.Images.Peek())[position-1], "en"))
				}
				req := open(tc.start)
				label := messageCopy("en", tc.action)
				tt := releaseGalleryViewerAction(t, label, timing == "after-two-frames", d.navigation, func(actions func()) {
					ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { renderMessageImagesWithStyle(&d, codeblock.CodeStyleAuto, nil, actions) })
				}, func() {
					switch tc.change {
					case "replace":
						req = open(5)
					case "reopen":
						req = open(tc.start)
					case "apply":
						im := (*m.Images.Peek())[tc.start-1]
						im.Image.Set(sharedImageViewerAssets().compact)
						if !d.Viewer.Apply(req, d.item(m, im, "en")) {
							t.Fatal("current request rejected the updated image")
						}
						// The third original becomes available before navigation runs.
						(*m.Images.Peek())[2].Image.Set(sharedImageViewerAssets().standard)
					case "close":
						d.Viewer.Dismiss()
						req = d.Viewer.Request()
					}
				})
				if tc.change != "apply" && d.Viewer.Request() != req {
					t.Fatal("release changed the host's latest request")
				}
				if tc.release == 0 {
					opener := messageImageLabel("en", m, (*m.Images.Peek())[tc.start-1])
					if d.Viewer.IsOpen() || !tt.Focused(opener) {
						t.Fatal("release after close did not leave focus on the attachment")
					}
					mustClick(t, tt, opener)
				} else if want := d.origin(m, (*m.Images.Peek())[tc.release-1]); d.Viewer.Current().Origin != want {
					t.Fatalf("release displayed %v, want %v", d.Viewer.Current().Origin, want)
				}
				mustClick(t, tt, label)
				target := (*m.Images.Peek())[tc.fresh-1]
				if got := d.Viewer.Current().Origin; got != d.origin(m, target) {
					t.Fatalf("fresh click displayed %v, want %s", got, target.ID)
				}
				tt.Key(0, ui.KeyEscape)
				tt.Advance(time.Second)
				if d.Viewer.IsOpen() || !tt.Focused(messageImageLabel("en", m, target)) {
					t.Fatal("Escape did not close and return focus to the displayed image")
				}
			})
		}
	}
}

func TestMessageImagesReplyIsCompleteMarkdown(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		for _, width := range []int{260, 740} {
			d := &messageImagesDemo{}
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(false))
				ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(8)).Children(func() { renderMessageImages(d) })
			}, float32(width), 1600)
			tt.SetLocale(locale)
			tt.Advance(time.Second)
			if len(*d.Messages.Peek()) != 1 {
				t.Fatal("assistant reply retained an attachment-message model")
			}
			source := messageCopy(locale, "Body1")
			paragraphs := strings.Split(source, "\n\n")
			if !tt.HasText(strings.Trim(paragraphs[0], "*")) || !tt.HasText(paragraphs[1]) || tt.HasText(source) {
				t.Fatal("assistant reply was folded or Markdown markers rendered literally")
			}
			mustClick(t, tt, messageCopy(locale, "CopyReply"))
			if tt.Clipboard() != source {
				t.Fatal("assistant copy did not preserve the original Markdown")
			}
			(*d.Messages.Peek())[0].Expanded.Set(true)
			d.ImageCount.Set(8)
			d.IncludeFiles.Set(false)
			tt.Frame()
			tt.Advance(time.Second)
			more, all := "展开全文", "展开全部"
			if locale == "en" {
				more, all = "Read more", "Show all"
			}
			if tt.HasText(more) || tt.HasText(all) {
				t.Fatal("assistant reply acquired its own disclosure")
			}
			if !tt.HasText(paragraphs[1]) {
				t.Fatal("attachment settings changed the complete assistant reply")
			}
		}
	}
	s := New()
	defer s.Close()
	want := compiledExample("SpeechBubble-04")
	for _, lang := range []string{"zh-Hans", "en"} {
		s.locale = lang
		detail := s.messageImagesSections()
		if detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("SpeechBubble-04 (%s): expected static compiled example, dynamic=%v", lang, detail.BuildCode != nil)
		}
	}
}

func renderMessageImages(d *messageImagesDemo) {
	renderMessageImagesWithStyle(d, codeblock.CodeStyleAuto, nil, d.navigation)
}
