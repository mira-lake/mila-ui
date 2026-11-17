package button_test

import (
	"bytes"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
	"strings"
	"testing"
	"time"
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
	before := builds
	first := append([]byte(nil), tt.Image().Pix...)
	tt.Advance(300 * time.Millisecond)
	if bytes.Equal(first, tt.Image().Pix) {
		t.Fatal("submitting arc did not paint")
	}
	if builds != before {
		t.Fatalf("arc paint rebuilt the view %d times", builds-before)
	}

	status = button.SendStreaming
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	settled := append([]byte(nil), tt.Image().Pix...)
	tt.Advance(300 * time.Millisecond)
	if !bytes.Equal(settled, tt.Image().Pix) || tt.FramePending() {
		t.Fatal("arc kept painting after leaving submitting")
	}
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
			status = button.SendStreaming
			tt.Frame()
			before := append([]byte(nil), tt.Image().Pix...)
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
		})
	}
}
