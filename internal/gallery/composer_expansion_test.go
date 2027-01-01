package gallery

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const conversationDraftLabel = "Message composer"

func openComposerConversation(t *testing.T, w, h int, mode theme.AppearanceMode) (*State, *ui.Tester) {
	t.Helper()
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
	s.RestoreBrowserLocation("#components/Composer-07")
	tt := newGalleryTester(t, s.View, float32(w), float32(h))
	tt.SetLocale("en")
	tt.Frame()
	clickOriginalSize(t, tt, "Original-size preview")
	return s, tt
}

func toggleConversationComposer(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	clickOriginalSize(t, tt, label)
	tt.Advance(theme.DurationFast + time.Second/60)
}

func TestComposerConversationSeededHistoryAndMotion(t *testing.T) {
	for _, size := range []struct{ w, h int }{{1280, 900}, {390, 540}} {
		t.Run(fmt.Sprintf("%dx%d", size.w, size.h), func(t *testing.T) {
			s, tt := openComposerConversation(t, size.w, size.h, theme.AppearanceDark)
			d := &s.Composers.ConversationForm
			const latest = "Watch p95 on the next run."
			last := originalSizeBounds(t, tt, latest)
			if d.transcriptScroll.MaxY() < 150 || last.H <= 0 || d.transcriptScroll.Y() != d.transcriptScroll.MaxY() {
				t.Fatalf("the seeded conversation must open with prior messages and show the latest reply, scroll %v/%v, latest %+v",
					d.transcriptScroll.Y(), d.transcriptScroll.MaxY(), last)
			}

			tt.Scroll(ui.Point{X: float32(size.w) / 2, Y: 154}, 0, -240)
			offset := d.transcriptScroll.Y()
			if offset >= d.transcriptScroll.MaxY() {
				t.Fatal("could not scroll into seeded history")
			}
			clickOriginalSize(t, tt, conversationDraftLabel)
			compact := originalSizeBounds(t, tt, conversationDraftLabel)
			viewport := originalSizeBounds(t, tt, "Investigating a latency spike")
			clickOriginalSize(t, tt, "Expand composer")
			if got := originalSizeBounds(t, tt, conversationDraftLabel); got != compact {
				t.Fatalf("expand skipped its starting geometry: %+v to %+v", compact, got)
			}
			tt.Advance(theme.DurationFast / 2)
			middle := originalSizeBounds(t, tt, conversationDraftLabel)
			if !tt.Focused(conversationDraftLabel) {
				t.Fatal("expansion moved focus away from the draft")
			}
			tt.Type("typed while expanding")
			tt.Advance(theme.DurationFast)
			expanded := originalSizeBounds(t, tt, conversationDraftLabel)
			if !(compact.H < middle.H && middle.H < expanded.H) ||
				math.Abs(float64(middle.Y+middle.H-compact.Y-compact.H)) > 0.5 {
				t.Fatalf("expansion did not interpolate upward: compact %+v, middle %+v, expanded %+v", compact, middle, expanded)
			}
			clickOriginalSize(t, tt, "Collapse composer")
			tt.Advance(theme.DurationFast / 2)
			shrinking := originalSizeBounds(t, tt, conversationDraftLabel)
			if !(compact.H < shrinking.H && shrinking.H < expanded.H) {
				t.Fatalf("collapse did not show an intermediate height: %+v", shrinking)
			}
			tt.Advance(theme.DurationFast)
			if got := originalSizeBounds(t, tt, conversationDraftLabel); got != compact ||
				d.transcriptScroll.Y() != offset || d.toolbar.Composer.Text != "typed while expanding" {
				t.Fatalf("motion moved the reading offset or draft: editor %+v, scroll %v, text %q",
					got, d.transcriptScroll.Y(), d.toolbar.Composer.Text)
			}
			if got := originalSizeBounds(t, tt, "Investigating a latency spike"); got != viewport {
				t.Fatalf("motion changed the viewport: %+v to %+v", viewport, got)
			}
			clickOriginalSize(t, tt, "Return to latest")
			if last := originalSizeBounds(t, tt, latest); last.H <= 0 || d.transcriptScroll.Y() != d.transcriptScroll.MaxY() {
				t.Fatalf("return to latest did not reveal the seeded reply: %+v", last)
			}
			clickOriginalSize(t, tt, "Expand composer")
			tt.Advance(3 * (time.Second / 60))
			reversing := originalSizeBounds(t, tt, conversationDraftLabel)
			clickOriginalSize(t, tt, "Collapse composer")
			if got := originalSizeBounds(t, tt, conversationDraftLabel); got != reversing {
				t.Fatalf("reversing the transition jumped from %+v to %+v", reversing, got)
			}
			tt.Advance(theme.DurationFast + time.Second/60)
			if got := originalSizeBounds(t, tt, conversationDraftLabel); got != compact || !tt.Focused(conversationDraftLabel) {
				t.Fatalf("reversing the transition lost the compact geometry or focus: %+v", got)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			clickOriginalSize(t, tt, "Expand composer")
			if got := originalSizeBounds(t, tt, conversationDraftLabel); got != expanded {
				t.Fatalf("reduced motion did not jump to the expanded layout: %+v, want %+v", got, expanded)
			}
			t.Logf("editor heights %v → %v → %v DIP, collapse midway %v DIP", compact.H, middle.H, expanded.H, shrinking.H)
		})
	}
}

func TestComposerConversationShortWindowLongDraftMotion(t *testing.T) {
	_, tt := openComposerConversation(t, 390, 360, theme.AppearanceDark)
	clickOriginalSize(t, tt, conversationDraftLabel)
	tt.Type(strings.Repeat("Long draft line\n", 50) + "Last line")
	height := func() float32 { return originalSizeBounds(t, tt, conversationDraftLabel).H }
	compact := height()
	sample := func(label string) map[float32]bool {
		clickOriginalSize(t, tt, label)
		frames := make(map[float32]bool)
		for elapsed := time.Duration(0); elapsed <= theme.DurationFast; elapsed += time.Second / 60 {
			tt.Advance(time.Second / 60)
			frames[height()] = true
		}
		tt.Advance(time.Second / 60)
		return frames
	}
	expanding := sample("Expand composer")
	expanded := height()
	shrinking := sample("Collapse composer")
	for _, frames := range []map[float32]bool{expanding, shrinking} {
		delete(frames, compact)
		delete(frames, expanded)
		if len(frames) < 2 {
			t.Fatalf("transition between %v and %v DIP had only these intermediate heights: %v", compact, expanded, frames)
		}
	}
}

func TestComposerConversationExpandedDraft(t *testing.T) {
	for _, size := range []struct{ w, h int }{{1280, 900}, {390, 360}} {
		t.Run(fmt.Sprintf("%dx%d", size.w, size.h), func(t *testing.T) {
			s, tt := openComposerConversation(t, size.w, size.h, theme.AppearanceDark)
			d := &s.Composers.ConversationForm
			for i := range 65 {
				d.appendMessage(composerConversationMessage{text: fmt.Sprintf("Transcript message %02d", i)})
			}
			tt.Frame()
			state := &d.toolbar.Composer
			const field = conversationDraftLabel
			clickOriginalSize(t, tt, field)
			draft := strings.Repeat("Long draft line\n", 75) + "Last line"
			tt.Type(draft)
			viewport := originalSizeBounds(t, tt, galleryText("en", "composerOriginalSizeTopic"))
			compact := originalSizeBounds(t, tt, field)
			toggleConversationComposer(t, tt, "Expand composer")
			expanded := originalSizeBounds(t, tt, field)
			t.Logf("compact editor %+v, expanded %+v, viewport %+v → %+v", compact, expanded, viewport,
				originalSizeBounds(t, tt, galleryText("en", "composerOriginalSizeTopic")))
			if !tt.Focused(field) {
				t.Fatal("expand moved focus")
			}
			tt.Type(" continued")
			caret, active := tt.TextCaret()
			t.Logf("continued typing = %t, IME active = %t, caret = %+v", state.Text == draft+" continued", active, caret)
			if state.Text != draft+" continued" || !active || !expanded.Contains(ui.Point{X: caret.X, Y: caret.Y + caret.H/2}) {
				t.Error("expanded editor did not keep new input and its caret visible")
			}
			if got := originalSizeBounds(t, tt, galleryText("en", "composerOriginalSizeTopic")); got != viewport {
				t.Errorf("expansion changed the transcript viewport to %+v", got)
			}
			if expanded.Y >= compact.Y || expanded.Y < viewport.Y {
				t.Error("expanded editor did not grow upward within the conversation")
			}
			const latest = "Transcript message 64"
			last := originalSizeBounds(t, tt, latest)
			controlsEnd := float32(0)
			for _, label := range []string{"Composer settings", "Complete Turn"} {
				r := originalSizeBounds(t, tt, label)
				controlsEnd = max(controlsEnd, r.Y+r.H)
			}
			working := originalSizeBounds(t, tt, "Working")
			if last.H <= 0 || last.Y < controlsEnd || last.Y+last.H > working.Y || d.transcriptScroll.Y() != d.transcriptScroll.MaxY() {
				t.Fatalf("latest message is behind the expanded card: %+v, editor %+v, scroll %v/%v",
					last, expanded, d.transcriptScroll.Y(), d.transcriptScroll.MaxY())
			}
			tt.Compose("nihao", 5)
			tt.Key(ui.Shift, ui.KeyTab)
			if !d.composing() || !s.Browser.OriginalSizeOpen || state.Text != draft+" continued" || state.PlanMode {
				t.Fatalf("expanded preedit lost composition, text or focus: composing=%t, draft changed=%t, Plan=%t",
					d.composing(), state.Text != draft+" continued", state.PlanMode)
			}
			toggleConversationComposer(t, tt, "Collapse composer")
			if !d.composing() || !tt.Focused(field) || state.Text != draft+" continued" {
				t.Fatal("collapsing the draft interrupted active preedit")
			}
			toggleConversationComposer(t, tt, "Expand composer")
			tt.Type("你好")
			if !strings.HasSuffix(state.Text, " continued你好") || d.composing() {
				t.Fatal("native text commit did not reach the expanded draft")
			}
			tt.Key(ui.Shift, ui.KeyLeft)
			toggleConversationComposer(t, tt, "Collapse composer")
			caret, active = tt.TextCaret()
			collapsed := originalSizeBounds(t, tt, field)
			if !active || caret.H >= collapsed.H || !collapsed.Contains(ui.Point{X: caret.X, Y: caret.Y + caret.H/2}) {
				t.Fatalf("collapse hid the caret before any new input: caret %+v, editor %+v", caret, collapsed)
			}
			tt.SetClipboard("")
			tt.Command("copy")
			if tt.Clipboard() != "好" || !tt.Focused(field) {
				t.Fatalf("collapse lost the editor selection or focus, clipboard %q", tt.Clipboard())
			}
			tt.Command("undo")
			if strings.HasSuffix(state.Text, "你好") {
				t.Fatal("collapse lost the editor undo history")
			}
			toggleConversationComposer(t, tt, "Expand composer")
			if size.w == 1280 {
				tt.Resize(390, 360)
				tt.Type(" resized")
				if !strings.HasSuffix(state.Text, " resized") {
					t.Fatal("resizing the expanded editor lost its input")
				}
			}
			// Click the real action on the short layout to check reachability.
			clickOriginalSize(t, tt, "Queue message")
			if state.OrchestrationMessageCount() != 1 || state.Text != "" {
				t.Fatal("send did not enqueue and clear the expanded draft")
			}
		})
	}
}

func TestComposerConversationExpansionKeepsReadingPosition(t *testing.T) {
	s, tt := openComposerConversation(t, 1280, 900, theme.AppearanceDark)
	d := &s.Composers.ConversationForm
	state := &d.toolbar.Composer
	for i := range 60 {
		d.appendMessage(composerConversationMessage{text: fmt.Sprintf("Transcript message %02d", i)})
	}
	tt.Frame()
	clickOriginalSize(t, tt, conversationDraftLabel)
	draft := strings.Repeat("Long draft line\n", 30) + "last"
	tt.Type(draft)
	tt.Scroll(ui.Point{X: 950, Y: 180}, 0, -650)
	tt.Advance(time.Second)
	at := d.transcriptScroll.Y()
	if at <= 0 || at >= d.transcriptScroll.MaxY() {
		t.Fatalf("user could not scroll into the transcript, scroll %v/%v", at, d.transcriptScroll.MaxY())
	}
	type visibleMessage struct {
		text string
		box  ui.Rect
	}
	var reading visibleMessage
	for i := range d.messages {
		label := d.messages[i].text
		if box, ok := tt.Find(label); ok && box.Y >= 125 && box.Y+box.H < 260 && box.W > 0 {
			reading = visibleMessage{label, box}
			break
		}
	}
	if reading.text == "" {
		t.Fatal("no transcript message in the exposed reading area")
	}
	if _, ok := d.toolbar.Files.AddPNGBytes("draft.png", composerAttachmentsChartPNG()); !ok {
		t.Fatal("failed to create draft attachment")
	}
	tt.Frame()
	toggleConversationComposer(t, tt, "Expand composer")
	d.appendMessage(composerConversationMessage{text: "New reply while reading"})
	tt.Frame()
	if got := originalSizeBounds(t, tt, reading.text); got != reading.box || d.transcriptScroll.Y() != at {
		t.Fatalf("expand or incoming reply moved the reading position from %+v/%v to %+v/%v", reading.box, at, got, d.transcriptScroll.Y())
	}
	editor := originalSizeBounds(t, tt, conversationDraftLabel)
	tt.Scroll(ui.Point{X: editor.X + 120, Y: editor.Y + 40}, 0, -150)
	if d.toolbar.Composer.EditorScroll().Y >= d.toolbar.Composer.EditorScroll().MaxY || d.transcriptScroll.Y() != at {
		t.Fatal("scrolling the draft affected the transcript or did not move the editor")
	}
	tt.Scroll(ui.Point{X: editor.X + 120, Y: editor.Y + 40}, 0, 5000)
	tt.Scroll(ui.Point{X: editor.X + 120, Y: editor.Y + 40}, 0, 5000)
	if d.transcriptScroll.Y() != at {
		t.Fatal("wheel at the end of the draft scrolled the transcript")
	}
	tt.Press(ui.Point{X: reading.box.X + 1, Y: reading.box.Y + reading.box.H/2}, 0)
	tt.MoveTo(ui.Point{X: reading.box.X + reading.box.W - 1, Y: reading.box.Y + reading.box.H/2})
	tt.Release(ui.Point{X: reading.box.X + reading.box.W - 1, Y: reading.box.Y + reading.box.H/2})
	tt.SetClipboard("")
	tt.Command("copy")
	if tt.Clipboard() != reading.text {
		t.Fatalf("copy exposed transcript selection = %q, want %q", tt.Clipboard(), reading.text)
	}
	tt.Scroll(ui.Point{X: 950, Y: 180}, 0, -250)
	if d.transcriptScroll.Y() >= at {
		t.Fatal("wheel on the exposed transcript did not scroll while expanded")
	}
	// Open the real execution popover and click its editable search field.
	for _, label := range tt.Texts() {
		if strings.Contains(label, " · ") && strings.Contains(label, "GPT") {
			clickOriginalSize(t, tt, label)
			break
		}
	}
	const search = "Search models…"
	clickOriginalSize(t, tt, search)
	el, ok := tt.AccessByRole(ui.RoleTextField, search)
	if !ok {
		t.Fatal("missing editable model search")
	}
	tt.ClickAt(ui.Point{X: el.Bounds.X + el.Bounds.W/2, Y: el.Bounds.Y + el.Bounds.H/2})
	tt.Type("claude")
	el, _ = tt.AccessByRole(ui.RoleTextField, search)
	if !el.Focused || el.Value != "claude" || state.Text != draft {
		t.Fatalf("external editor did not receive focus/text: %+v", el)
	}
	tt.Key(0, ui.KeyEscape)
	clickOriginalSize(t, tt, conversationDraftLabel)
	if !tt.Focused(conversationDraftLabel) {
		var focused string
		for _, control := range tt.AccessAll() {
			if control.Focused {
				focused = control.Name
				break
			}
		}
		t.Errorf("clicking the expanded draft after search left focus on %q", focused)
	}
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Type(" resumed")
	if state.Text != draft+" resumed" || !state.Expanded || d.toolbar.Files.Len() != 1 {
		t.Fatal("focus round trip lost the expanded draft or its attachment")
	}
	d.transcriptScroll.ScrollTo(0, d.transcriptScroll.MaxY()-64)
	tt.Frame()
	at = d.transcriptScroll.Y()
	toggleConversationComposer(t, tt, "Collapse composer")
	if d.transcriptScroll.Y() != at {
		t.Fatalf("collapse clamped the active near-tail reader from %v to %v", at, d.transcriptScroll.Y())
	}
	clickOriginalSize(t, tt, "Return to latest")
	if d.transcriptScroll.Y() != d.transcriptScroll.MaxY() {
		t.Fatal("scrolling back to the tail did not resume following")
	}
	d.appendMessage(composerConversationMessage{text: "Reply at the tail"})
	tt.Frame()
	next := originalSizeBounds(t, tt, "Reply at the tail")
	if next.H <= 0 || next.Y+next.H >= originalSizeBounds(t, tt, conversationDraftLabel).Y {
		t.Fatalf("new reply did not clear the draft at the tail: %+v", next)
	}
}

func TestComposerConversationExpansionColors(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			s, tt := openComposerConversation(t, 1280, 900, mode)
			d := &s.Composers.ConversationForm
			if d.preferences.UsageBorderMode.Peek() != "monochrome" {
				t.Fatalf("Composer-07 default UsageBorderMode = %q, want monochrome", d.preferences.UsageBorderMode.Peek())
			}
			if d.preferences.PlanCardTint.Peek() {
				t.Fatal("Composer-07 default PlanCardTint = true, want false")
			}
			// Preserve full regression coverage for standard non-usage card borders and explicit Plan card tinting.
			d.preferences.UsageBorderMode.Set("off")
			d.preferences.PlanCardTint.Set(true)
			state := &d.toolbar.Composer
			d.tray.WorkingExecKey = "completed"
			d.tray.changed.Notify()
			tt.Frame()
			tok := s.Appearance.Tokens()
			if mode == theme.AppearanceBlack {
				for _, face := range []style.Color{tok.Surface.Canvas, tok.Surface.Raised, tok.Surface.Inset} {
					if face != style.RGB(0, 0, 0) {
						t.Fatalf("OLED resting face is not pure black: %+v", face)
					}
				}
			}
			check := func(focused, plan, sendable bool) {
				t.Helper()
				r := originalSizeBounds(t, tt, conversationDraftLabel)
				send, ok := tt.AccessByRole(ui.RoleButton, "Send")
				if !ok || send.Disabled == sendable {
					t.Fatalf("Send availability = %+v, want %t", send, sendable)
				}
				if tt.Focused(conversationDraftLabel) != focused {
					t.Fatalf("draft focus differs from %t", focused)
				}
				face, border := tok.Surface.Raised, tok.Border.Control
				if plan {
					if mode != theme.AppearanceDark {
						face = theme.Composite(tok.Accent.Green.Surface, tok.Surface.Canvas)
					}
					border = tok.Accent.Green.Border
				}
				if mode == theme.AppearanceBlack && !plan {
					st := theme.OLEDFrameRest
					if focused {
						st = theme.OLEDFrameFocus
					} else if state.Expanded {
						// Pointer remains inside the composer card right after clicking Expand.
						st = theme.OLEDFrameHover
					}
					border = tok.OLEDFrameBorder(st)
				} else if focused && plan {
					border = tok.Accent.Green.Mark
					if mode == theme.AppearanceBlack {
						border = tok.Accent.Green.Text
					}
				} else if focused {
					border = tok.Focus.Ring
				}
				sendFace, sendInk := tok.Disabled.Surface, tok.Disabled.Icon
				if sendable {
					sendFace, sendInk = tok.Action.Primary, tok.Action.OnPrimary
				}
				img := tt.Image()
				pixel := func(name string, px color.RGBA, want style.Color) {
					t.Helper()
					if !composerPixelNear(px, want) {
						t.Errorf("expanded=%t focus=%t plan=%t %s = #%02x%02x%02x, want #%02x%02x%02x",
							state.Expanded, focused, plan, name, px.R, px.G, px.B, want.R, want.G, want.B)
					}
				}
				if plan {
					planButton, ok := tt.AccessByRole(ui.RoleButton, "Plan mode active")
					if !ok {
						t.Fatal("missing active Plan control")
					}
					planInk := false
					b := planButton.Bounds
					for y := int(b.Y) + 4; y < int(b.Y+b.H)-4; y++ {
						for x := int(b.X) + 5; x < int(b.X+b.W)-5; x++ {
							planInk = planInk || composerPixelNear(img.RGBAAt(x, y), tok.Accent.Green.Text)
						}
					}
					if !planInk {
						t.Errorf("expanded=%t Plan token ink is missing", state.Expanded)
					}
				}
				pixel("canvas", img.RGBAAt(20, 650), tok.Surface.Canvas)
				pixel("card face", img.RGBAAt(int(r.X)-6, int(r.Y)+12), face)
				pixel("editor surface", img.RGBAAt(int(r.X+r.W)-24, int(r.Y)+6), face)
				pixel("card edge", img.RGBAAt(int(r.X)-15, int(r.Y)+12), theme.Composite(border, face))
				b := send.Bounds
				pixel("Send face", img.RGBAAt(int(b.X)+5, int(b.Y+b.H/2)), sendFace)
				if sendable {
					var textSeen, sendInkSeen bool
					h := min(int(r.Y+r.H), int(r.Y)+22)
					for y := int(r.Y); y < h; y++ {
						for x := int(r.X); x < int(r.X)+85; x++ {
							textSeen = textSeen || composerPixelNear(img.RGBAAt(x, y), tok.Text.Primary)
						}
					}
					for y := int(b.Y) + 6; y < int(b.Y+b.H)-6; y++ {
						for x := int(b.X) + 6; x < int(b.X+b.W)-6; x++ {
							sendInkSeen = sendInkSeen || composerPixelNear(img.RGBAAt(x, y), sendInk)
						}
					}
					if !textSeen || !sendInkSeen {
						t.Errorf("expanded=%t plan=%t token ink missing: editor %t, Send %t", state.Expanded, plan, textSeen, sendInkSeen)
					}
				}
			}
			check(false, false, false)
			toggleConversationComposer(t, tt, "Expand composer")
			check(false, false, false)
			clickOriginalSize(t, tt, conversationDraftLabel)
			tt.Type("MMMMMMMM")
			// Send becomes available immediately. Sample its final colors after the transition.
			if send, ok := tt.AccessByRole(ui.RoleButton, "Send"); !ok || send.Disabled {
				t.Fatal("typing did not enable Send immediately")
			}
			tt.Advance(theme.DurationNormal)
			check(true, false, true)
			toggleConversationComposer(t, tt, "Collapse composer")
			check(true, false, true)
			tt.Key(ui.Shift, ui.KeyTab)
			check(true, true, true)
			toggleConversationComposer(t, tt, "Expand composer")
			check(true, true, true)
			draftRect := originalSizeBounds(t, tt, conversationDraftLabel)
			tt.ClickAt(ui.Point{X: max(float32(2), draftRect.X-40), Y: draftRect.Y})
			check(false, true, true)
			toggleConversationComposer(t, tt, "Collapse composer")
			check(false, true, true)
			for i := range 20 {
				d.appendMessage(composerConversationMessage{text: fmt.Sprintf("%02d %s", i, strings.Repeat("Transcript content. ", 35))})
			}
			tt.Frame()
			tt.Scroll(ui.Point{X: 955, Y: 180}, 0, -640)
			toggleConversationComposer(t, tt, "Expand composer")
			tt.MoveTo(ui.Point{X: 20, Y: 240})
			r := originalSizeBounds(t, tt, conversationDraftLabel)
			img := tt.Image()
			planFace := tok.Surface.Raised
			if mode != theme.AppearanceDark {
				planFace = theme.Composite(tok.Accent.Green.Surface, tok.Surface.Canvas)
			}
			// Long message bubbles extend underneath the trailing card pad.
			for y := int(r.Y) + 18; y < int(r.Y+r.H)-10; y++ {
				if px := img.RGBAAt(int(r.X+r.W)+10, y); !composerPixelNear(px, planFace) {
					t.Fatalf("transcript influenced the Plan face at y=%d: %v, want %+v", y, px, planFace)
				}
			}
		})
	}
}

func composerPixelNear(got color.RGBA, want style.Color) bool {
	return got.A == want.A && math.Abs(float64(got.R)-float64(want.R)) <= 2 &&
		math.Abs(float64(got.G)-float64(want.G)) <= 2 && math.Abs(float64(got.B)-float64(want.B)) <= 2
}

func TestComposerConversationSelectionDirectionAfterCollapse(t *testing.T) {
	for _, prefix := range []string{"", strings.Repeat("Draft line\n", 75)} {
		t.Run(fmt.Sprintf("length-%d", len(prefix)), func(t *testing.T) {
			_, tt := openComposerConversation(t, 1280, 900, theme.AppearanceDark)
			clickOriginalSize(t, tt, conversationDraftLabel)
			tt.Type(prefix + "abc")
			toggleConversationComposer(t, tt, "Expand composer")
			tt.Key(ui.Shift, ui.KeyLeft)
			toggleConversationComposer(t, tt, "Collapse composer")
			tt.Key(ui.Shift, ui.KeyLeft)
			tt.SetClipboard("")
			tt.Command("copy")
			if got := tt.Clipboard(); got != "bc" {
				t.Fatalf("continued selection = %q, want bc", got)
			}
			tt.Key(0, ui.KeyHome)
			toggleConversationComposer(t, tt, "Expand composer")
			tt.Key(ui.Shift, ui.KeyRight)
			toggleConversationComposer(t, tt, "Collapse composer")
			tt.Key(ui.Shift, ui.KeyRight)
			tt.SetClipboard("")
			tt.Command("copy")
			if got := tt.Clipboard(); got != "ab" {
				t.Fatalf("continued forward selection = %q, want ab", got)
			}
		})
	}
}

func TestComposerConversationScrollDuringExpansion(t *testing.T) {
	s, tt := openComposerConversation(t, 1280, 900, theme.AppearanceDark)
	d := &s.Composers.ConversationForm
	scroll := d.transcriptScroll
	if scroll.Y() != scroll.MaxY() || scroll.MaxY() <= 120 {
		t.Fatalf("expected to start at the tail, scroll %v/%v", scroll.Y(), scroll.MaxY())
	}
	clickOriginalSize(t, tt, "Expand composer")
	tt.Advance(theme.DurationFast / 3)
	tail := scroll.MaxY()
	tt.Scroll(ui.Point{X: 950, Y: 180}, 0, -120)
	at := scroll.Y()
	if at >= tail || scroll.MaxY() <= tail {
		t.Fatalf("wheel did not take over a growing transcript, scroll %v/%v, previous tail %v", at, scroll.MaxY(), tail)
	}
	tt.Advance(theme.DurationFast)
	if !d.readingHistory.Peek() || scroll.Y() != at {
		t.Fatalf("expansion moved the reader from %v to %v/%v", at, scroll.Y(), scroll.MaxY())
	}
}

func TestComposerConversationVisualSelectionAfterCollapse(t *testing.T) {
	_, tt := openComposerConversation(t, 1280, 900, theme.AppearanceDark)
	clickOriginalSize(t, tt, conversationDraftLabel)
	draft := strings.Repeat("Draft line\n", 75) + "abc אבג def"
	tt.Type(draft)
	toggleConversationComposer(t, tt, "Expand composer")
	selectAcrossRuns := func() {
		tt.Key(ui.Ctrl, ui.KeyEnd)
		for range 5 {
			tt.Key(ui.Shift, ui.KeyLeft)
		}
	}
	selectAcrossRuns()
	tt.SetClipboard("")
	tt.Command("copy")
	want := tt.Clipboard()
	if want == "" || strings.HasSuffix(draft, want) {
		t.Fatalf("expected a discontiguous visual selection, got %q", want)
	}
	selectAcrossRuns()
	toggleConversationComposer(t, tt, "Collapse composer")
	tt.SetClipboard("")
	tt.Command("copy")
	if got := tt.Clipboard(); got != want {
		t.Fatalf("collapse changed the native visual selection from %q to %q", want, got)
	}
}

func TestComposerConversationDynamicLineBoundsSurviveCollapse(t *testing.T) {
	s, tt := openComposerConversation(t, 1280, 900, theme.AppearanceDark)
	d := &s.Composers.ConversationForm
	clickOriginalSize(t, tt, conversationDraftLabel)
	tt.Type("L1\nL2\nL3\nL4\nL5\nL6")
	tt.Frame()
	tallCompact := originalSizeBounds(t, tt, conversationDraftLabel).H

	// Shrink stage below the 200 DIP threshold -> live line bounds switch from 2..5 to 1..2.
	tt.Resize(390, 360)
	tt.Frame()
	tt.Frame()
	shortCompact := originalSizeBounds(t, tt, conversationDraftLabel).H
	if !(shortCompact < tallCompact-10) {
		t.Fatalf("expected compact height below threshold to shrink: tall=%.1f short=%.1f", tallCompact, shortCompact)
	}

	// Keep focus with collapsed caret, enable ReduceMotion, then expand & collapse via UI button.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	clickOriginalSize(t, tt, "Expand composer")
	tt.Frame()
	clickOriginalSize(t, tt, "Collapse composer")
	tt.Frame()
	if got := originalSizeBounds(t, tt, conversationDraftLabel).H; math.Abs(float64(got-shortCompact)) > 0.5 {
		t.Fatalf("ReduceMotion collapse overwrote short line bounds: got=%.1f want=%.1f (tall=%.1f)", got, shortCompact, tallCompact)
	}

	// Direct host SetExpanded(false) must also preserve the live short line bounds.
	d.toolbar.Composer.SetExpanded(true)
	tt.Frame()
	d.toolbar.Composer.SetExpanded(false)
	tt.Frame()
	if got := originalSizeBounds(t, tt, conversationDraftLabel).H; math.Abs(float64(got-shortCompact)) > 0.5 {
		t.Fatalf("direct SetExpanded(false) overwrote short line bounds: got=%.1f want=%.1f", got, shortCompact)
	}

	// Growing back above the 200 DIP threshold restores 2..5 lines and survives collapse too.
	tt.Resize(1280, 900)
	tt.Frame()
	tt.Frame()
	if got := originalSizeBounds(t, tt, conversationDraftLabel).H; math.Abs(float64(got-tallCompact)) > 0.5 {
		t.Fatalf("regrowing stage did not restore tall line bounds: got=%.1f want=%.1f", got, tallCompact)
	}
	d.toolbar.Composer.SetExpanded(true)
	tt.Frame()
	d.toolbar.Composer.SetExpanded(false)
	tt.Frame()
	if got := originalSizeBounds(t, tt, conversationDraftLabel).H; math.Abs(float64(got-tallCompact)) > 0.5 {
		t.Fatalf("collapse after regrow overwrote tall line bounds: got=%.1f want=%.1f", got, tallCompact)
	}
}
