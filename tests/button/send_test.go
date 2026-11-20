package button_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sendLabels() button.SendButtonLabels {
	return button.SendButtonLabels{
		Send:       "Send message",
		Stop:       "Stop generating",
		Submitting: "Sending message",
		Empty:      "Type a message before sending",
	}
}

func TestSendButtonStatesCallbacksAndAccessibility(t *testing.T) {
	status := button.SendIdle
	empty, disabled := false, false
	sends, stops := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(20).Children(func() {
			c.Key("send")
			button.SendButton(c, button.SendButtonOptions{
				Status:   status,
				Empty:    empty,
				Disabled: disabled,
				Labels:   sendLabels(),
				OnSend:   func() { sends++ },
				OnStop:   func() { stops++ },
			})
			ui.Button(c, "Next")
		})
	}, 320, 160)

	ready, ok := tt.AccessByRole(ui.RoleButton, "Send message")
	if !ok || ready.Disabled || !ready.Focusable {
		t.Fatalf("ready state = %+v, found=%v", ready, ok)
	}
	if err := tt.Click("Send message"); err != nil {
		t.Fatal(err)
	}
	if sends != 1 || stops != 0 {
		t.Fatalf("idle activation sends=%d stops=%d", sends, stops)
	}

	status = button.SendSubmitting
	tt.Frame()
	submitting, ok := tt.AccessByRole(ui.RoleButton, "Sending message")
	if !ok || !submitting.Disabled || !submitting.Focusable || !submitting.Busy {
		t.Fatalf("submitting state = %+v, found=%v", submitting, ok)
	}
	if err := tt.Click("Sending message"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeySpace)
	if sends != 1 || stops != 0 {
		t.Fatal("submitting state dispatched an action")
	}

	status = button.SendStreaming
	tt.Frame()
	streaming, ok := tt.AccessByRole(ui.RoleButton, "Stop generating")
	if !ok || streaming.Disabled || !streaming.Focusable || streaming.Busy {
		t.Fatalf("streaming state = %+v, found=%v", streaming, ok)
	}
	if err := tt.Click("Stop generating"); err != nil {
		t.Fatal(err)
	}
	if sends != 1 || stops != 1 {
		t.Fatalf("streaming activation sends=%d stops=%d", sends, stops)
	}

	status, empty = button.SendIdle, true
	tt.Frame()
	inactive, ok := tt.AccessByRole(ui.RoleButton, "Send message")
	if !ok || !inactive.Disabled || !inactive.Focusable {
		t.Fatalf("empty state = %+v, found=%v", inactive, ok)
	}
	if !strings.Contains(inactive.Description, "Type a message before sending") {
		t.Fatalf("empty description = %q", inactive.Description)
	}
	if err := tt.Click("Send message"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Next") {
		t.Fatal("Tab did not leave the empty send button")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Send message") {
		t.Fatal("empty send button left the Tab order")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if sends != 1 {
		t.Fatalf("empty button dispatched send %d times", sends)
	}

	disabled = true
	tt.Frame()
	unavailable, ok := tt.AccessByRole(ui.RoleButton, "Send message")
	if !ok || !unavailable.Disabled || unavailable.Focusable {
		t.Fatalf("disabled state = %+v, found=%v", unavailable, ok)
	}
}

func TestSendButtonNilCallbacksStayInert(t *testing.T) {
	status := button.SendIdle
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(20).Children(func() {
			c.Key("send")
			button.SendButton(c, button.SendButtonOptions{Status: status, Labels: sendLabels()})
		})
	}, 300, 140)
	info, ok := tt.AccessByRole(ui.RoleButton, "Send message")
	if !ok || !info.Disabled || !info.Focusable {
		t.Fatalf("unwired idle state = %+v, found=%v", info, ok)
	}
	if err := tt.Click("Send message"); err != nil {
		t.Fatal(err)
	}
	status = button.SendStreaming
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleButton, "Stop generating"); !ok || !info.Disabled {
		t.Fatalf("unwired streaming state = %+v, found=%v", info, ok)
	}
}

func TestSendButtonRejectsPressAcrossActionChanges(t *testing.T) {
	type phase struct {
		status   button.SendStatus
		empty    bool
		disabled bool
	}
	ready := phase{status: button.SendIdle}
	stop := phase{status: button.SendStreaming}
	submitting := phase{status: button.SendSubmitting}
	empty := phase{status: button.SendIdle, empty: true}
	disabled := phase{status: button.SendIdle, disabled: true}
	for _, test := range []struct {
		name   string
		start  phase
		during []phase
		end    phase
	}{
		{"send-to-stop", ready, []phase{stop}, stop},
		{"stop-to-send", stop, []phase{ready}, ready},
		{"submitting-to-stop", submitting, []phase{stop}, stop},
		{"empty-to-send", empty, []phase{ready}, ready},
		{"disabled-to-send", disabled, []phase{ready}, ready},
		{"temporarily-disabled", ready, []phase{disabled, ready}, ready},
		{"temporarily-submitting", ready, []phase{submitting, ready}, ready},
		{"phase-changes-on-release-build", stop, nil, ready},
	} {
		t.Run(test.name, func(t *testing.T) {
			current := test.start
			sends, stops := 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Padding(20).Children(func() {
					c.Key("send")
					button.SendButton(c, button.SendButtonOptions{
						Status: current.status, Empty: current.empty, Disabled: current.disabled,
						Labels: sendLabels(), OnSend: func() { sends++ }, OnStop: func() { stops++ },
					})
				})
			}, 280, 120)
			startLabel := sendLabels().Send
			switch test.start.status {
			case button.SendSubmitting:
				startLabel = sendLabels().Submitting
			case button.SendStreaming:
				startLabel = sendLabels().Stop
			}
			rect, ok := tt.Find(startLabel)
			if !ok {
				t.Fatalf("button %q missing", startLabel)
			}
			x, y := rect.X+rect.W/2, rect.Y+rect.H/2
			tt.Press(x, y)
			for _, next := range test.during {
				current = next
				tt.Frame()
			}
			current = test.end
			tt.Release(x, y)
			if sends != 0 || stops != 0 {
				t.Fatalf("stale release dispatched send=%d stop=%d", sends, stops)
			}
			tt.ClickAt(x, y)
			tt.Key(0, ui.KeySpace)
			tt.Key(0, ui.KeyEnter)
			wantSends, wantStops := 3, 0
			if current.status == button.SendStreaming {
				wantSends, wantStops = 0, 3
			}
			if sends != wantSends || stops != wantStops {
				t.Fatalf("fresh activations dispatched send=%d stop=%d, want %d, %d", sends, stops, wantSends, wantStops)
			}
		})
	}
}

func TestSendButtonRemountDropsThePriorPress(t *testing.T) {
	shown, sends := true, 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Padding(20).Children(func() {
			if shown {
				c.Key("send")
				button.SendButton(c, button.SendButtonOptions{
					Labels: sendLabels(), OnSend: func() { sends++ },
				})
			}
		})
	}, 280, 120)
	r, ok := tt.Find("Send message")
	if !ok {
		t.Fatal("send button is missing")
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(x, y)
	shown = false
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("unmounted button kept a frame pending")
	}
	shown = true
	tt.Frame()
	tt.Release(x, y)
	if sends != 0 {
		t.Fatal("release after remount activated the new button")
	}
	tt.ClickAt(x, y)
	if sends != 1 {
		t.Fatalf("fresh click after remount sent %d times", sends)
	}
}

func TestSendButtonKeyRepeatDoesNotActivateNewAction(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		status := button.SendIdle
		sends, stops := 0, 0
		tt := ui.NewTester(func(c *ui.Context) {
			button.SendButton(c, button.SendButtonOptions{
				Status: status, Labels: sendLabels(),
				OnSend: func() { sends++ }, OnStop: func() { stops++ },
			})
		}, 280, 120)
		tt.Key(0, ui.KeyTab)
		tt.KeyDown(key)
		if sends != 1 {
			t.Fatalf("%v did not send once on key-down, got %d", key, sends)
		}
		status = button.SendStreaming
		tt.Frame()
		tt.KeyRepeat(0, key)
		tt.KeyUp(key)
		if stops != 0 {
			t.Fatalf("%v held from Send stopped the new stream", key)
		}
		tt.Key(0, key)
		if stops != 1 {
			t.Fatalf("fresh %v activation stopped %d times", key, stops)
		}
	}
}

func TestSendButtonGeometryStaysFixedAcrossShapesSizesAndStates(t *testing.T) {
	for _, shape := range []button.SendShape{button.SendRound, button.SendSquare} {
		for _, size := range []button.Size{button.Small, button.Medium, button.Large} {
			status, empty := button.SendIdle, false
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Padding(20).Children(func() {
					c.Key("send")
					button.SendButton(c, button.SendButtonOptions{
						Status: status, Empty: empty, Size: size, Shape: shape,
						Labels: sendLabels(), OnSend: func() {}, OnStop: func() {},
					})
				})
			}, 320, 180)
			want := size.Height()
			ready, _ := tt.Find("Send message")
			if ready.W != want || ready.H != want {
				t.Fatalf("%v/%v ready bounds = %+v, want %v square", shape, size, ready, want)
			}
			empty = true
			tt.Frame()
			emptyBounds, _ := tt.Find("Send message")
			if emptyBounds != ready {
				t.Fatalf("%v/%v empty moved bounds: %+v -> %+v", shape, size, ready, emptyBounds)
			}
			empty, status = false, button.SendSubmitting
			tt.Frame()
			submitting, _ := tt.Find("Sending message")
			if submitting != ready {
				t.Fatalf("%v/%v submitting moved bounds: %+v -> %+v", shape, size, ready, submitting)
			}
			status = button.SendStreaming
			tt.Frame()
			stopping, _ := tt.Find("Stop generating")
			if stopping != ready {
				t.Fatalf("%v/%v streaming moved bounds: %+v -> %+v", shape, size, ready, stopping)
			}
		}
	}
}

func TestSendButtonSubmittingArcPaintsWithoutViewRebuilds(t *testing.T) {
	builds := 0
	status := button.SendSubmitting
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Padding(20).Children(func() {
			c.Key("send")
			button.SendButton(c, button.SendButtonOptions{
				Status: status, Labels: sendLabels(),
				OnSend: func() {}, OnStop: func() {},
			})
		})
	}, 280, 120)
	assertArc := func(moving bool) {
		t.Helper()
		before := builds
		first := bytes.Clone(tt.Image().Pix)
		tt.Advance(300 * time.Millisecond)
		if moved := !bytes.Equal(first, tt.Image().Pix); moved != moving || tt.FramePending() != moving {
			t.Fatalf("arc moved=%v, pending frame=%v, want both %v", moved, tt.FramePending(), moving)
		}
		if builds != before {
			t.Fatalf("arc paint rebuilt the view %d times", builds-before)
		}
	}
	assertArc(true)
	tt.SetWindowActive(false)
	assertArc(false)
	tt.SetWindowActive(true)
	assertArc(true)
	tt.SetWindowHidden(true)
	assertArc(false)
	tt.SetWindowHidden(false)
	assertArc(true)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	assertArc(false)
	tt.SetPreferences(ui.Preferences{})
	assertArc(true)
	status = button.SendStreaming
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	assertArc(false)
}

func TestSendButtonReducedMotionSubmittingStaysStill(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(20).Children(func() {
			c.Key("send")
			button.SendButton(c, button.SendButtonOptions{
				Status: button.SendSubmitting, ReduceMotion: true, Labels: sendLabels(),
				OnSend: func() {}, OnStop: func() {},
			})
		})
	}, 280, 120)
	first := append([]byte(nil), tt.Image().Pix...)
	tt.Advance(300 * time.Millisecond)
	if !bytes.Equal(first, tt.Image().Pix) || tt.FramePending() {
		t.Fatal("reduced-motion submitting state animated")
	}
}

func TestSendButtonUnknownStatusFallsBackToIdle(t *testing.T) {
	sends := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(20).Children(func() {
			c.Key("send")
			button.SendButton(c, button.SendButtonOptions{
				Status: button.SendStatus(99), Labels: sendLabels(),
				OnSend: func() { sends++ }, OnStop: func() {},
			})
		})
	}, 280, 120)
	info, ok := tt.AccessByRole(ui.RoleButton, "Send message")
	if !ok || info.Disabled {
		t.Fatalf("unknown status = %+v, found=%v", info, ok)
	}
	if err := tt.Click("Send message"); err != nil {
		t.Fatal(err)
	}
	if sends != 1 {
		t.Fatalf("unknown status dispatched send %d times", sends)
	}
}

func TestSendButtonCrossfadesWithReducedMotion(t *testing.T) {
	for _, mode := range []string{"animated", "local-reduced", "system-reduced"} {
		t.Run(mode, func(t *testing.T) {
			status := button.SendIdle
			reduced := mode == "local-reduced"
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Padding(20).Children(func() {
					c.Key("send")
					button.SendButton(c, button.SendButtonOptions{
						Status: status, ReduceMotion: reduced, Labels: sendLabels(),
						OnSend: func() {}, OnStop: func() {},
					})
				})
			}, 280, 120)
			if mode == "system-reduced" {
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			}
			ready := bytes.Clone(tt.Image().Pix)
			status = button.SendStreaming
			tt.Frame()
			before := append([]byte(nil), tt.Image().Pix...)
			if mode != "animated" && !bytes.Equal(ready, before) {
				t.Fatal("outgoing glyph moved before its opacity changed")
			}
			tt.Advance(75 * time.Millisecond)
			during := append([]byte(nil), tt.Image().Pix...)
			if bytes.Equal(before, during) {
				t.Fatalf("%s crossfade did not animate", mode)
			}
			tt.Advance(200 * time.Millisecond)
			settled := append([]byte(nil), tt.Image().Pix...)
			tt.Advance(100 * time.Millisecond)
			if !bytes.Equal(settled, tt.Image().Pix) {
				t.Fatalf("%s crossfade did not settle", mode)
			}
			if mode != "animated" {
				status = button.SendIdle
				tt.Frame()
				if !bytes.Equal(settled, tt.Image().Pix) {
					t.Fatal("outgoing stop glyph changed size before its opacity changed")
				}
			}
		})
	}
}

func TestSendButtonSubmittingPausesWhenDisabledOrClippedOffscreen(t *testing.T) {
	builds := 0
	disabled := false
	parentDisabled := false
	left := float32(0)

	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(true))
		ui.Box(c).Size(44, 44).Clip().Disabled(parentDisabled).Children(func() {
			c.Key("send")
			button.SendButton(c, button.SendButtonOptions{
				Status:   button.SendSubmitting,
				Disabled: disabled,
				Labels:   sendLabels(),
				OnSend:   func() {},
				OnStop:   func() {},
			}).Absolute().Left(left).Top(0)
		})
	}, 120, 120)

	assertMotion := func(name string, want bool) {
		t.Helper()
		tt.Frame()
		before := builds
		first := bytes.Clone(tt.Image().Pix)
		tt.Advance(300 * time.Millisecond)
		if moved := !bytes.Equal(first, tt.Image().Pix); moved != want || tt.FramePending() != want || builds != before {
			t.Fatalf("%s: moved=%v pending=%v builds %d->%d, want motion=%v", name, moved, tt.FramePending(), before, builds, want)
		}
	}

	assertMotion("visible enabled", true)

	disabled = true
	assertMotion("disabled option", false)

	disabled = false
	assertMotion("re-enabled", true)

	parentDisabled = true
	assertMotion("disabled ancestor", false)

	parentDisabled = false
	assertMotion("enabled ancestor", true)

	// Offset just outside the 44x44 clip (still inside MyGo's paint margin).
	left = 45
	assertMotion("clipped offscreen", false)

	left = 0
	assertMotion("visible again", true)
}

func TestSendButtonKeyDoesNotLeakToFollowingSibling(t *testing.T) {
	firstClicks, secondClicks := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Row(c).Gap(8).Padding(12).Children(func() {
			c.Key("send-1")
			button.SendButton(c, button.SendButtonOptions{Status: button.SendIdle, Labels: sendLabels(), OnSend: func() {}})
			ui.Button(c, "After 1").OnClick(func() { firstClicks++ })
			c.Key("send-2")
			button.SendButton(c, button.SendButtonOptions{Status: button.SendStreaming, Labels: sendLabels(), OnStop: func() {}})
			ui.Button(c, "After 2").OnClick(func() { secondClicks++ })
		})
	}, 420, 100)

	if err := tt.Click("After 1"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("After 2"); err != nil {
		t.Fatal(err)
	}
	if firstClicks != 1 || secondClicks != 1 {
		t.Fatalf("sibling clicks = (%d, %d), want (1, 1)", firstClicks, secondClicks)
	}
}
