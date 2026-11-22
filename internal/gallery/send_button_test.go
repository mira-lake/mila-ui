package gallery

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSendButtonCatalogRegistration(t *testing.T) {
	entry, ok := LookupCatalogPage(735)
	if !ok || entry.Code != "SendButton-01" || entry.NavigationGroup != "AI 组件" || entry.NavigationModule != "发送按钮" || entry.Doc != "docs/components/send-button.md" {
		t.Fatalf("unexpected send button registration: %+v found=%v", entry, ok)
	}
	if got := browserModuleSlug("AI 组件/发送按钮"); got != "send-button" {
		t.Fatalf("send button module slug = %q", got)
	}
}

func TestSendButtonComposerRunsSendAndStopCycle(t *testing.T) {
	d := sendButtonDemo{}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		renderSendButtonComposer(c, &d)
	}, 520, 280)

	ready, ok := tt.AccessByRole(ui.RoleButton, "发送")
	if !ok || ready.Disabled {
		t.Fatalf("ready send button = %+v found=%v", ready, ok)
	}
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	if d.Status != button.SendSubmitting {
		t.Fatalf("send status = %v", d.Status)
	}
	submitting, ok := tt.AccessByRole(ui.RoleButton, "正在发送")
	if !ok || !submitting.Disabled || !submitting.Focusable || !submitting.Busy {
		t.Fatalf("submitting send button = %+v found=%v", submitting, ok)
	}
	tt.Advance(700 * time.Millisecond)
	if d.Status != button.SendStreaming {
		t.Fatalf("streaming status = %v", d.Status)
	}
	if err := tt.Click("停止"); err != nil {
		t.Fatal(err)
	}
	if d.Status != button.SendIdle || !d.Stopped {
		t.Fatalf("stop result status=%v stopped=%v", d.Status, d.Stopped)
	}
}

func TestSendButtonComposerEmptyStateKeepsFocus(t *testing.T) {
	d := sendButtonDemo{Draft: "review", lastDraft: "review", initialized: true}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		renderSendButtonComposer(c, &d)
	}, 520, 280)
	d.Draft = ""
	tt.Frame()
	empty, ok := tt.AccessByRole(ui.RoleButton, "发送")
	if !ok || !empty.Disabled || !empty.Focusable {
		t.Fatalf("empty send button = %+v found=%v", empty, ok)
	}
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	if d.Status != button.SendIdle {
		t.Fatal("empty send button started a request")
	}
}

func TestSendButtonGalleryPhaseChangeRequiresFreshPress(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/" + sendButtonID)
	tt := ui.NewTester(s.View, 1280, 1000)
	mustClick(t, tt, "发送")

	progress, ok := tt.AccessByRole(ui.RoleButton, "正在发送")
	if !ok || !progress.Busy || !progress.Disabled {
		t.Fatalf("composer progress = %+v, found=%v", progress, ok)
	}
	r := progress.Bounds
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(x, y)
	tt.Advance(700 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleButton, "停止"); !ok {
		t.Fatal("the host did not advance to Streaming while the button was held")
	}
	tt.Release(x, y)
	d := &s.SendButtons.Form
	if d.Status != button.SendStreaming || d.Stopped {
		t.Fatal("release of a Submitting press stopped the new stream")
	}
	if !tt.Focused("停止") {
		t.Fatal("the focused composer action lost focus as the stream began")
	}
	mustClick(t, tt, "消息")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	if d.Draft != "" {
		t.Fatalf("expected an empty draft during streaming, got %q", d.Draft)
	}
	tt.ClickAt(x, y)
	empty, ok := tt.AccessByRole(ui.RoleButton, "发送")
	if d.Status != button.SendIdle || !d.Stopped || !ok || !empty.Disabled ||
		!empty.Focusable || !tt.Focused("发送") {
		t.Fatal("a fresh Stop press did not return focus and the stop result to the composer")
	}
}

func TestSendButtonGalleryArcSleepsOffRoute(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/" + sendButtonID)
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) { builds++; s.View(c) }, 1280, 1400)
	assertPaintOnly := func() {
		t.Helper()
		before := builds
		pixels := bytes.Clone(tt.Image().Pix)
		tt.Advance(300 * time.Millisecond)
		if builds != before || bytes.Equal(pixels, tt.Image().Pix) {
			t.Fatalf("visible variant arc should repaint without rebuilding: builds %d -> %d", before, builds)
		}
	}
	tt.Advance(time.Second)
	assertPaintOnly()
	s.browserNavigate(-1, "~")
	tt.Frame()
	tt.Advance(time.Second)
	before := builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatalf("visited SendButton-01 kept the catalog awake: builds %d -> %d", before, builds)
	}
	s.RestoreBrowserLocation("#components/" + sendButtonID)
	tt.Frame()
	tt.Advance(time.Second)
	assertPaintOnly()
}

// BenchmarkSendButtonGallery measures the full SendButton-01 software view,
// including its permanently submitting variant while the composer is idle.
func BenchmarkSendButtonGallery(b *testing.B) {
	for _, mode := range []string{"moving-variant", "reduced-motion-rebuild"} {
		b.Run(mode, func(b *testing.B) {
			s := New()
			b.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + sendButtonID)
			builds := 0
			reduced := mode == "reduced-motion-rebuild"
			tt := ui.NewTesterWith(func(c *ui.Context) { builds++; s.View(c) }, 1280, 1400,
				ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}})
			tt.Advance(time.Second)

			before := builds
			b.ReportAllocs()
			for b.Loop() {
				if reduced {
					tt.Frame()
				} else {
					tt.Advance(time.Second / 60)
				}
			}
			if !reduced && (builds != before || !tt.FramePending()) {
				b.Fatal("variant should still be repainting without view rebuilds")
			}
		})
	}
}
