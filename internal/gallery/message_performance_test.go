package gallery

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestMessageDisclosureDoesNotMountCatalogOrRebuildAtRest(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/SpeechBubble-04")
	builds := 0
	tt := newGalleryTester(t, func() { builds++; s.View() }, 1000, 850)
	tt.SetLocale("en")
	tt.Advance(time.Second)
	s.MessageImages.Form.ImageCount.Set(8)
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText("11 attachments") {
		t.Fatal("the folded message did not receive all eight images and three files")
	}
	message := (*s.MessageImages.Form.Messages.Peek())[0]
	label := messageImageLabel("en", message, (*message.Images.Peek())[7])
	for _, open := range []bool{true, false, true, false} {
		message.Expanded.Set(open)
		tt.Frame()
		tt.Advance(time.Second)
		// Collapsing retains the attachment body but removes its actions from the access tree.
		if _, available := tt.AccessByRole(ui.RoleButton, label); available != open || !tt.HasText("design-spec.pdf") {
			t.Fatalf("attachment retention or interactivity did not follow disclosure %t", open)
		}
		if s.Browser.LastFrameVisiblePreviews != 0 || s.Browser.LastFrameHiddenPreviews != 0 {
			t.Fatal("message disclosure mounted unrelated catalog previews")
		}
		before, stats := builds, tt.Stats()
		tt.Advance(time.Second)
		if builds != before || tt.Stats().Made != stats.Made || tt.Stats().Arranged != stats.Arranged || galleryPending(tt) {
			t.Fatal("message disclosure kept rebuilding after settling")
		}
	}
}

// BenchmarkMessageDisclosure requests one frame per operation. The transition
// paints the disclosure while both settled states measure idle requests.
func BenchmarkMessageDisclosure(b *testing.B) {
	for _, images := range []int{1, 8} {
		for _, phase := range []string{"collapsed", "transition", "expanded"} {
			b.Run(fmt.Sprintf("images=%d/%s", images, phase), func(b *testing.B) {
				s := New()
				b.Cleanup(s.Close)
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/SpeechBubble-04")
				builds := 0
				tt := newGalleryTester(b, func() { builds++; s.View() }, 1000, 850)
				tt.Advance(time.Second)
				s.MessageImages.Form.ImageCount.Set(float64(images))
				tt.Frame()
				tt.Advance(time.Second)
				m := (*s.MessageImages.Form.Messages.Peek())[0]
				if phase == "expanded" {
					m.Expanded.Set(true)
					tt.Frame()
					tt.Advance(time.Second)
				}
				b.ReportAllocs()
				builds = 0
				before := tt.Stats()
				b.ResetTimer()
				for i := range b.N {
					measureMessageDisclosureFrame(tt, m.Expanded, phase, i)
				}
				b.StopTimer()
				after := tt.Stats()
				frames := after.Frames - before.Frames
				want := 0
				if phase == "transition" {
					want = b.N
				}
				if frames != want {
					b.Fatalf("%s: rendered %d frames for %d requests", phase, frames, b.N)
				}
				b.ReportMetric(float64(frames)/float64(b.N), "frames/op")
				b.ReportMetric(float64(b.N-frames)/float64(b.N), "idle/op")
				b.ReportMetric(float64(after.Made-before.Made)/float64(b.N), "nodes/op")
				b.ReportMetric(float64(builds)/float64(b.N), "builds/op")
			})
		}
	}
}

func measureMessageDisclosureFrame(tt *ui.Tester, expanded *ui.Signal[bool], phase string, i int) {
	if phase == "transition" && i%16 == 0 {
		expanded.Set(i%32 < 16)
	}
	tt.Frame()
}

func TestMessageDisclosureFrameAccounting(t *testing.T) {
	for _, images := range []int{1, 8} {
		t.Run(fmt.Sprintf("images=%d", images), func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/SpeechBubble-04")
			tt := newGalleryTester(t, s.View, 1000, 850)
			tt.Advance(time.Second)
			d := &s.MessageImages.Form
			d.ImageCount.Set(float64(images))
			tt.Frame()
			tt.Advance(time.Second)
			expanded := (*d.Messages.Peek())[0].Expanded
			footerY := func() float32 {
				t.Helper()
				r, ok := tt.Find(fmt.Sprintf("附件 %d 个", images+3))
				if !ok || r.H <= 0 {
					t.Fatal("missing disclosure footer")
				}
				return r.Y
			}
			for _, phase := range []string{"collapsed", "transition", "expanded"} {
				expanded.Set(phase == "expanded")
				tt.Frame()
				tt.Advance(time.Second)
				start := footerY()
				var middle float32
				before := tt.Stats()
				for i := range 32 {
					measureMessageDisclosureFrame(tt, expanded, phase, i)
					after := tt.Stats()
					if phase == "transition" {
						if after.Frames != before.Frames+1 || after.Painted == before.Painted {
							t.Fatalf("transition %d: rendered %d frames, painted %d nodes", i, after.Frames-before.Frames, after.Painted-before.Painted)
						}
					} else if after.Frames != before.Frames || after.Painted != before.Painted {
						t.Fatalf("%s %d: idle request rendered a frame", phase, i)
					}
					if i == 15 {
						middle = footerY()
					}
					before = after
				}
				end := footerY()
				t.Logf("%s footer: %g → %g → %g", phase, start, middle, end)
				if phase == "transition" && (middle <= start || end >= middle) {
					t.Fatal("the measured frames did not expand and collapse the message")
				}
			}
		})
	}
}
