package gallery

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sendbutton"
)

func TestSendButtonCatalogRegistration(t *testing.T) {
	entry, ok := LookupCatalogCode("SendButton-01")
	if !ok || entry.Code != "SendButton-01" || entry.NavigationGroup != "AI 对话与执行" || entry.NavigationModule != "发送按钮" || entry.Topic != "send-button" {
		t.Fatalf("unexpected send button registration: %+v found=%v", entry, ok)
	}
	if got := browserModuleSlug("AI 对话与执行/发送按钮"); got != "send-button" {
		t.Fatalf("send button module slug = %q", got)
	}
}

func TestSendButtonComposerRunsSendAndStopCycle(t *testing.T) {
	d := sendButtonDemo{}
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		renderSendButtonComposer(&d)
	}, 520, 280)

	ready, ok := tt.AccessByRole(ui.RoleButton, "发送")
	if !ok || ready.Disabled {
		t.Fatalf("ready send button = %+v found=%v", ready, ok)
	}
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	if sendbutton.Status(d.Status.Peek()) != sendbutton.Submitting {
		t.Fatalf("send status = %v", sendbutton.Status(d.Status.Peek()))
	}
	submitting, ok := tt.AccessByRole(ui.RoleButton, "正在发送")
	if !ok || !submitting.Disabled || !submitting.Focusable || !submitting.Busy {
		t.Fatalf("submitting send button = %+v found=%v", submitting, ok)
	}
	tt.Advance(700 * time.Millisecond)
	if sendbutton.Status(d.Status.Peek()) != sendbutton.Streaming {
		t.Fatalf("streaming status = %v", sendbutton.Status(d.Status.Peek()))
	}
	if err := tt.Click("停止"); err != nil {
		t.Fatal(err)
	}
	if sendbutton.Status(d.Status.Peek()) != sendbutton.Idle || !d.Stopped.Peek() {
		t.Fatalf("stop result status=%v stopped=%v", sendbutton.Status(d.Status.Peek()), d.Stopped.Peek())
	}
	mustClick(t, tt, "消息")
	tt.Key(0, ui.KeyEnter)
	if sendbutton.Status(d.Status.Peek()) != sendbutton.Submitting || d.Stopped.Peek() {
		t.Fatal("Enter in the draft did not start the next send")
	}
	until := d.until.Peek()
	tt.Key(0, ui.KeyEnter)
	if !d.until.Peek().Equal(until) {
		t.Fatal("a repeated Enter restarted the pending send")
	}
}

func TestSendButtonComposerEmptyStateKeepsFocus(t *testing.T) {
	d := sendButtonDemo{}
	d.init("zh-Hans")
	d.Draft.Set("review")
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		renderSendButtonComposer(&d)
	}, 520, 280)
	d.Draft.Set("")
	tt.Frame()
	empty, ok := tt.AccessByRole(ui.RoleButton, "发送")
	if !ok || !empty.Disabled || !empty.Focusable {
		t.Fatalf("empty send button = %+v found=%v", empty, ok)
	}
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	mustClick(t, tt, "消息")
	tt.Key(0, ui.KeyEnter)
	if sendbutton.Status(d.Status.Peek()) != sendbutton.Idle {
		t.Fatal("empty send button started a request")
	}
}

func TestSendButtonGalleryPhaseChangeRequiresFreshPress(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/SendButton-01")
	tt := newGalleryTester(t, s.View, 1280, 1000)
	mustClick(t, tt, "发送")

	progress, ok := tt.AccessByRole(ui.RoleButton, "正在发送")
	if !ok || !progress.Busy || !progress.Disabled {
		t.Fatalf("composer progress = %+v, found=%v", progress, ok)
	}
	r := progress.Bounds
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Advance(700 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleButton, "停止"); !ok {
		t.Fatal("the host did not advance to Streaming while the button was held")
	}
	tt.Release(ui.Point{X: x, Y: y})
	d := &s.SendButtons.Form
	if sendbutton.Status(d.Status.Peek()) != sendbutton.Streaming || d.Stopped.Peek() {
		t.Fatal("release of a Submitting press stopped the new stream")
	}
	if !tt.Focused("停止") {
		t.Fatal("the focused composer action lost focus as the stream began")
	}
	mustClick(t, tt, "消息")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	if d.Draft.Peek() != "" {
		t.Fatalf("expected an empty draft during streaming, got %q", d.Draft.Peek())
	}
	tt.ClickAt(ui.Point{X: x, Y: y})
	empty, ok := tt.AccessByRole(ui.RoleButton, "发送")
	if sendbutton.Status(d.Status.Peek()) != sendbutton.Idle || !d.Stopped.Peek() || !ok || !empty.Disabled ||
		!empty.Focusable || !tt.Focused("发送") {
		t.Fatal("a fresh Stop press did not return focus and the stop result to the composer")
	}
}

func TestSendButtonGalleryArcSleepsOffRoute(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/SendButton-01")
	builds := 0
	tt := newGalleryTester(t, func() { builds++; s.View() }, 1280, 1400)
	assertPaintOnly := func() {
		t.Helper()
		before := builds
		stats := tt.Stats()
		pixels := bytes.Clone(tt.Image().Pix)
		tt.Advance(300 * time.Millisecond)
		if builds != before || tt.Stats().Made != stats.Made || tt.Stats().Measured != stats.Measured || tt.Stats().Arranged != stats.Arranged || bytes.Equal(pixels, tt.Image().Pix) {
			t.Fatalf("visible variant arc should repaint without rebuilding: builds %d -> %d", before, builds)
		}
	}
	tt.Advance(time.Second)
	assertPaintOnly()
	s.browserNavigate("", "~")
	tt.Frame()
	tt.Advance(time.Second)
	before := builds
	assertButtonStageIdle(t, tt, time.Second)
	if builds != before {
		t.Fatalf("visited SendButton-01 kept the catalog awake: builds %d -> %d", before, builds)
	}
	s.RestoreBrowserLocation("#components/SendButton-01")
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
			s.RestoreBrowserLocation("#components/SendButton-01")
			builds := 0
			reduced := mode == "reduced-motion-rebuild"
			tt := newGalleryTester(b, func() { builds++; s.View() }, 1280, 1400,
				ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}})
			tt.Advance(time.Second)

			before := builds
			stats := tt.Stats()
			b.ReportAllocs()
			for b.Loop() {
				if reduced {
					tt.Frame()
				} else {
					tt.Advance(time.Second / 60)
				}
			}
			if !reduced && (builds != before || tt.Stats().Made != stats.Made || tt.Stats().Measured != stats.Measured || tt.Stats().Arranged != stats.Arranged || (!tt.FrameRequested() && tt.Timers() == 0)) {
				b.Fatal("variant should still be repainting without view rebuilds")
			}
		})
	}
}

func TestSendButtonComposerSuspendsAndPreservesDraft(t *testing.T) {
	d := sendButtonDemo{}
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
			renderSendButtonComposer(&d)
			renderSendButtonSettings(&d)
		})
	}, 540, 260)
	tt.SetLocale("zh-Hans")
	mustClick(t, tt, "发送")
	due := d.until.Peek()
	tt.SetWindowHidden(true)
	tt.Advance(time.Second)
	if tt.Timers() != 0 || tt.FrameRequested() || sendbutton.Status(d.Status.Peek()) != sendbutton.Submitting || d.until.Peek() != due {
		t.Fatal("hidden composer advanced or kept waking")
	}
	tt.SetWindowHidden(false)
	if sendbutton.Status(d.Status.Peek()) != sendbutton.Streaming || !tt.HasText("停止") {
		t.Fatal("composer missed the elapsed deadline")
	}
	mustClick(t, tt, "停止")
	mustClick(t, tt, "消息")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("test")
	d.ReduceMotion.Set(true)
	tt.Frame()
	if d.Stopped.Peek() || d.Draft.Peek() != "test" || !tt.Focused("消息") {
		t.Fatal("editing or settings replaced the draft")
	}
	mustClick(t, tt, "发送")
	mustClick(t, tt, sendButtonCopy("zh-Hans", "Reset"))
	tt.Advance(time.Second)
	if sendbutton.Status(d.Status.Peek()) != sendbutton.Idle || !d.until.Peek().IsZero() || d.Draft.Peek() != sendButtonCopy("zh-Hans", "Draft") || tt.Timers() != 0 {
		t.Fatal("reset did not retire the previous request")
	}
}

func TestSendButtonUsesCompiledCanonicalCode(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/SendButton-01")
	tt := newGalleryTester(t, s.View, 1280, 960)
	tt.SetLocale("en")

	want := compiledExample("SendButton-01")
	for _, lang := range []string{"zh-Hans", "en"} {
		s.locale = lang
		detail := s.sendButtonDetail()
		if detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("SendButton-01 (%s): expected static compiled example, dynamic=%v", lang, detail.BuildCode != nil)
		}
	}
	mustClick(t, tt, sendButtonCopy("en", "Disabled"))
	if !s.SendButtons.Form.Disabled.Peek() {
		t.Fatal("Disabled setting did not update live send button state")
	}
	if detail := s.sendButtonDetail(); detail.BuildCode != nil || detail.resolveCode() != want {
		t.Fatal("SendButton-01 compiled code changed after toggling settings")
	}
}

func TestSendButtonStatusNearActionAndResetInSettings(t *testing.T) {
	for _, lang := range []string{"en", "zh-Hans"} {
		t.Run(lang, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/SendButton-01")
			tt := newGalleryTester(t, s.View, 1440, 900)
			tt.SetLocale(lang)
			tt.Frame()

			hint, ok := tt.Find(sendButtonCopy(lang, "ReadyHint"))
			if !ok {
				t.Fatalf("missing ready hint in %s", lang)
			}
			send, ok := tt.Find(sendButtonCopy(lang, "SendWord"))
			if !ok {
				t.Fatalf("missing send button in %s", lang)
			}
			reset, ok := tt.Find(sendButtonCopy(lang, "Reset"))
			if !ok {
				t.Fatalf("missing reset button in %s", lang)
			}
			disable, ok := tt.Find(sendButtonCopy(lang, "Disabled"))
			if !ok {
				t.Fatalf("missing disable checkbox in %s", lang)
			}

			// Status hint must sit directly beside the Send button on the same row.
			hintCenterY := hint.Y + hint.H/2
			gap := send.X - (hint.X + hint.W)
			if hintCenterY < send.Y || hintCenterY > send.Y+send.H || gap < 4 || gap > 20 {
				t.Fatalf("status hint not placed beside send button (%s): hint=%+v send=%+v gap=%.1f", lang, hint, send, gap)
			}
			// Reset must live in the Settings row below, aligned with Disable button.
			resetCenterY := reset.Y + reset.H/2
			disableCenterY := disable.Y + disable.H/2
			if reset.Y <= send.Y+send.H || resetCenterY < disableCenterY-8 || resetCenterY > disableCenterY+8 {
				t.Fatalf("reset button not in settings row (%s): reset=%+v send=%+v disable=%+v", lang, reset, send, disable)
			}

			// Clicking Reset in Settings still restores draft and idle status, and the
			// live status stays directly beside the fixed-footprint button across phases.
			mustClick(t, tt, sendButtonCopy(lang, "SendWord"))
			if sendbutton.Status(s.SendButtons.Form.Status.Peek()) != sendbutton.Submitting {
				t.Fatalf("expected Submitting after click, got %v", s.SendButtons.Form.Status.Peek())
			}
			subHint, ok := tt.Find(sendButtonCopy(lang, "SubmittingHint"))
			if !ok {
				t.Fatalf("missing submitting hint in %s", lang)
			}
			var subBounds ui.Rect
			var foundBusy bool
			for _, node := range tt.AccessAll() {
				if node.Role == ui.RoleButton && node.Busy {
					subBounds, foundBusy = node.Bounds, true
					break
				}
			}
			if !foundBusy || subBounds != send {
				t.Fatalf("send button shifted or not busy in Submitting (%s): found=%v %+v -> %+v", lang, foundBusy, send, subBounds)
			}
			if subGap := send.X - (subHint.X + subHint.W); subGap < 4 || subGap > 20 {
				t.Fatalf("submitting hint not beside button (%s): hint=%+v send=%+v gap=%.1f", lang, subHint, send, subGap)
			}
			mustClick(t, tt, sendButtonCopy(lang, "Reset"))
			if sendbutton.Status(s.SendButtons.Form.Status.Peek()) != sendbutton.Idle {
				t.Fatalf("Reset from Settings did not return to Idle: %v", s.SendButtons.Form.Status.Peek())
			}
		})
	}

	// Narrow viewport keeps the right-aligned status clear of the Send button without overflow.
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/SendButton-01")
	tt := newGalleryTester(t, s.View, 390, 844)
	tt.SetLocale("en")
	tt.Frame()
	hint, ok := tt.Find(sendButtonCopy("en", "ReadyHint"))
	send, hasSend := tt.Find(sendButtonCopy("en", "SendWord"))
	if !ok || !hasSend || hint.X+hint.W > send.X || send.X+send.W > 390 {
		t.Fatalf("narrow SendButton-01 layout overflow or overlap: hint=%+v send=%+v", hint, send)
	}
}

func TestStopCannotResubmitDraft(t *testing.T) {
	for _, keyboard := range []bool{false, true} {
		d := sendButtonDemo{}
		tt := newGalleryTester(t, func() { renderSendButtonComposer(&d) }, 520, 280)
		mustClick(t, tt, "发送")
		tt.Advance(time.Second)
		stop, ok := tt.AccessByRole(ui.RoleButton, "停止")
		if !ok {
			t.Fatal("missing stop action")
		}
		if keyboard {
			tt.KeyPress(0, ui.KeyEnter)
			tt.KeyRepeat(0, ui.KeyEnter)
			tt.KeyRelease(0, ui.KeyEnter)
		} else {
			tt.ClickAt(stop.Bounds.Center())
			tt.PressButton(stop.Bounds.Center(), 0, 2)
			tt.ReleaseButton(stop.Bounds.Center(), 0)
		}
		if !d.Stopped.Peek() || d.Status.Peek() != int(sendbutton.Idle) {
			t.Errorf("repeat resubmitted the draft (keyboard=%v)", keyboard)
		}
		send, ok := tt.AccessByRole(ui.RoleButton, "发送")
		if !ok || send.Disabled || !tt.Focused("发送") {
			t.Errorf("retained draft is not ready to resend (keyboard=%v)", keyboard)
		}
		if keyboard {
			tt.Key(0, ui.KeyEnter)
		} else {
			tt.ClickAt(stop.Bounds.Center())
		}
		if d.Status.Peek() != int(sendbutton.Submitting) {
			t.Errorf("fresh activation did not send (keyboard=%v)", keyboard)
		}
	}
}

func TestSendHintClearsDraft(t *testing.T) {
	var d sendButtonDemo
	tt := newGalleryTester(t, func() { renderSendButtonComposer(&d) }, 520, 280)
	b, _ := tt.AccessByRole(ui.RoleButton, "发送")
	tt.MoveTo(b.Bounds.Center())
	tt.Advance(time.Second)
	field, _ := tt.Find("消息")
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "发送")
	if !ok || field.Empty() || !field.Intersect(tip.Bounds).Empty() {
		t.Fatalf("send tip %v overlaps draft %v", tip.Bounds, field)
	}
}
