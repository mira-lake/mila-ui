package gallery

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMessageImagesRoutes(t *testing.T) {
	for i, id := range messageImageIDs {
		code := fmt.Sprintf("SpeechBubble-%02d", i+4)
		e, ok := LookupCatalogCode(code)
		if !ok || e.ID != id || e.NavigationModule != "消息气泡" {
			t.Fatalf("missing %s: %+v", code, e)
		}
		s := New()
		s.RestoreBrowserLocation("#components/" + code)
		if s.Page != []int{632, 633, 634, 711}[i] {
			t.Fatal("wrong route")
		}
		s.Close()
	}
}
func TestMessageImagesComposition(t *testing.T) {
	for _, width := range []int{260, 740} {
		for index := range 4 {
			d := &messageImagesDemo{}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Fill().Padding(8).Children(func() { renderMessageImages(c, d, index) })
			}, width, 1100)
			tt.SetLocale("en")
			tt.Advance(time.Second)
			for _, m := range d.Messages {
				for _, im := range m.Images[:min(4, len(m.Images))] {
					if im.Image == nil {
						continue
					}
					r, _ := tt.Find(messageImageLabel("en", m, im))
					if r.W <= 0 || r.H < 60 || r.X < 0 || r.X+r.W > float32(width)+1 {
						t.Fatalf("width=%d index=%d invalid thumb %+v", width, index, r)
					}
				}
			}
			if index == 3 {
				for _, name := range []string{"design-spec.pdf", "project-notes.docx", "trace.json"} {
					r, ok := tt.Find(name)
					if !ok || r.W <= 0 || r.X < 0 || r.X+r.W > float32(width)+1 {
						t.Fatalf("mixed file escaped parent: %s %+v", name, r)
					}
					if _, ok := tt.AccessByRole(ui.RoleButton, name); ok {
						t.Fatalf("file without host destination became interactive: %s", name)
					}
				}
			}
			m := d.Messages[0]
			im := m.Images[0]
			label := messageImageLabel("en", m, im)
			mustClick(t, tt, label)
			tt.Advance(time.Second)
			if d.Viewer.Current().Origin != d.origin(m, im) {
				t.Fatal("wrong original")
			}
			old := d.Viewer.Request()
			if len(m.Images) > 1 {
				if width < 390 {
					d.step(1, "en")
					tt.Frame()
				} else {
					mustClick(t, tt, messageCopy("en", "Next"))
				}
				tt.Advance(time.Second)
				if d.Viewer.Current().Origin != d.origin(m, m.Images[1]) {
					t.Fatal("switch crossed message")
				}
				if d.Viewer.Apply(old, d.item(m, im, "en")) {
					t.Fatal("late result accepted")
				}
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(time.Second)
			if d.Viewer.IsOpen() {
				t.Fatal("escape")
			}
			target := m.Images[0]
			if len(m.Images) > 1 {
				target = m.Images[1]
			}
			if !tt.Focused(messageImageLabel("en", m, target)) {
				t.Fatal("close did not focus current original")
			}
			if index == 2 {
				before, _ := tt.Find(messageCopy("en", "Expand", map[string]any{"count": 8}))
				mustClick(t, tt, messageCopy("en", "Expand", map[string]any{"count": 8}))
				tt.Advance(time.Second)
				after, _ := tt.Find(messageCopy("en", "Collapse", map[string]any{"count": 8}))
				if before.Y != after.Y || !m.Expanded {
					t.Fatal("expansion moved reading position")
				}
				// Open the last original through host switching; keep the message scope.
				d.Viewer.Open(d.item(m, m.Images[6], "en"))
				tt.Advance(time.Second)
				d.step(1, "en")
				tt.Frame()
				tt.Advance(time.Second)
				if d.Viewer.Current().Origin.Item != "figure-7" {
					t.Fatal("last original inaccessible")
				}
				tt.Key(0, ui.KeyEscape)
				tt.Advance(time.Second)
				mustClick(t, tt, messageCopy("en", "Collapse", map[string]any{"count": 8}))
				tt.Advance(time.Second)
				if m.Expanded {
					t.Fatal("collapse")
				}
			}
			if index == 2 {
				failed := m.Images[3]
				label := messageCopy("en", "RetryNamed", map[string]any{"name": failed.Name})
				before, ok := tt.Find(label)
				if !ok {
					t.Fatal("failed attachment has no retry action")
				}
				mustClick(t, tt, label)
				tt.Advance(time.Second)
				after, ok := tt.Find(messageImageLabel("en", m, failed))
				if !ok || failed.Image == nil || failed.Failed || after != before {
					t.Fatalf("retry lost occurrence geometry: before=%+v after=%+v", before, after)
				}
			}
			tt.Move(0, 0)
			tt.Advance(3 * time.Second)
			if tt.FramePending() {
				t.Fatal("idle frame loop")
			}
		}
	}
}
func TestMessageImagesIdentityAndRemoval(t *testing.T) {
	d := &messageImagesDemo{}
	d.seed(2)
	other := &messageImagesDemo{}
	other.seed(2)
	m := d.Messages[0]
	im := m.Images[0]
	req := d.Viewer.Open(d.item(m, im, "en"))
	if d.Viewer.Apply(imageviewer.Request{Origin: other.origin(other.Messages[0], other.Messages[0].Images[0]), Generation: req.Generation}, d.item(m, im, "en")) {
		t.Fatal("cross-window receipt")
	}
	slices.Reverse(m.Images)
	d.step(-1, "en")
	if d.Viewer.Current().Origin.Source != m.ID {
		t.Fatal("reorder lost message")
	}
	req = d.Viewer.Open(d.item(m, im, "en"))
	m.Images = slices.DeleteFunc(m.Images, func(x *messageImage) bool { return x.ID == im.ID })
	tt := ui.NewTester(func(c *ui.Context) { d.reconcile(c) }, 400, 400)
	tt.Advance(time.Second)
	if d.Viewer.IsOpen() || d.Viewer.Apply(req, d.item(m, im, "en")) {
		t.Fatal("deleted original remained live")
	}
	d.Viewer.Open(d.item(d.Messages[1], d.Messages[1].Images[0], "en"))
	d.Messages = d.Messages[:1]
	tt.Frame()
	tt.Advance(time.Second)
	if d.Viewer.IsOpen() {
		t.Fatal("deleted message remained live")
	}
}

func TestMessageImagesRevealAndViewerPosition(t *testing.T) {
	d := &messageImagesDemo{}
	var viewport ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		renderMessageImages(c, d, 2)
		viewport = d.Messages[0].Scroll.Bounds(c)
	}, 390, 1100)
	tt.SetLocale("en")
	m := d.Messages[0]
	mustClick(t, tt, messageImageLabel("en", m, m.Images[1]))
	tt.Advance(time.Second)
	mustClick(t, tt, messageCopy("en", "Next"))
	tt.Advance(time.Second)
	if !m.Expanded || d.Viewer.Current().Origin.Item != "figure-4" || d.Viewer.Current().Title != "Image 5 of 8" || d.Viewer.Current().Metadata != "You · 10:42" {
		t.Fatalf("wrong position: %+v", d.Viewer.Current())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	label := messageImageLabel("en", m, m.Images[4])
	r, ok := tt.Find(label)
	if !ok || !tt.Focused(label) || r.Y < viewport.Y-.5 || r.Y+r.H > viewport.Y+viewport.H+.5 {
		t.Fatalf("focused original outside viewport: thumb=%+v viewport=%+v", r, viewport)
	}
	// Switching to the end leaves no enabled forward target; unavailable slots
	// are skipped and do not count as selectable originals.
	d.Viewer.Open(d.item(m, m.Images[7], "en"))
	d.Return = d.origin(m, m.Images[7])
	tt.Frame()
	tt.Advance(time.Second)
	req := d.Viewer.Request()
	next, ok := tt.AccessByRole(ui.RoleButton, messageCopy("en", "Next"))
	if !ok || !next.Disabled {
		t.Fatal("last next button remained enabled")
	}
	mustClick(t, tt, messageCopy("en", "Next"))
	if d.Viewer.Request() != req {
		t.Fatal("disabled next advanced generation")
	}
	mustClick(t, tt, messageCopy("en", "Previous"))
	tt.Advance(time.Second)
	if d.Viewer.Current().Title != "Image 7 of 8" {
		t.Fatal("wrong reverse position")
	}
	d.Viewer.Open(d.item(m, m.Images[0], "en"))
	tt.Frame()
	tt.Advance(time.Second)
	previous, ok := tt.AccessByRole(ui.RoleButton, messageCopy("en", "Previous"))
	if !ok || !previous.Disabled {
		t.Fatal("first previous remained enabled")
	}
}

func TestMessageImagesSwitchResetsViewportAndDrag(t *testing.T) {
	d := &messageImagesDemo{}
	d.seed(1)
	m := d.Messages[0]
	d.Viewer.Open(d.item(m, m.Images[0], "en"))
	tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(theme.Theme(true)); renderMessageImages(c, d, 1) }, 1000, 800)
	tt.SetLocale("en")
	tt.Advance(time.Second)
	d.Viewer.ActualSize()
	tt.Frame()
	tt.Advance(time.Second)
	tt.Press(500, 400)
	tt.Move(560, 440)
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
	tt.Move(680, 500)
	if x, y := d.Viewer.Pan(); x != 0 || y != 0 {
		t.Fatalf("group switch inherited drag: (%v,%v)", x, y)
	}
	tt.Release(680, 500)
	if !d.Viewer.IsOpen() {
		t.Fatal("old gesture release dismissed new original")
	}
}
