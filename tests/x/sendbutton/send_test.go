package sendbutton_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sendbutton"
)

func sendLabels() sendbutton.Labels {
	return sendbutton.Labels{
		Send:       prop.Str("Send message"),
		Stop:       prop.Str("Stop generating"),
		Submitting: prop.Str("Sending message"),
		Empty:      prop.Str("Type a message before sending"),
	}
}

func TestSendButtonStatesCallbacksAndAccessibility(t *testing.T) {
	status := ui.NewSignal(sendbutton.Idle)
	empty := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	sends, stops := 0, 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			sendbutton.Button(sendbutton.Options{
				Status: status.Get,
				Empty:  empty.Get,
				Labels: sendLabels(),
				OnSend: func() { sends++ },
				OnStop: func() { stops++ },
			}).Disabled(disabled)
			ui.Button("Next")
		})
	}, testkit.WithSize(320, 160), testkit.WithMode(theme.AppearanceLight))

	ready := tt.MustAccessByRole(ui.RoleButton, "Send message")
	if ready.Disabled || !ready.Focusable {
		t.Fatalf("ready state = %+v", ready)
	}
	tt.MustClick("Send message")
	if sends != 1 || stops != 0 {
		t.Fatalf("idle activation sends=%d stops=%d", sends, stops)
	}

	status.Set(sendbutton.Submitting)
	tt.Frame()
	submitting := tt.MustAccessByRole(ui.RoleButton, "Sending message")
	if !submitting.Disabled || !submitting.Focusable || !submitting.Busy {
		t.Fatalf("submitting state = %+v", submitting)
	}
	tt.MustClick("Sending message")
	tt.Key(0, ui.KeySpace)
	if sends != 1 || stops != 0 {
		t.Fatal("submitting state dispatched an action")
	}

	status.Set(sendbutton.Streaming)
	tt.Frame()
	streaming := tt.MustAccessByRole(ui.RoleButton, "Stop generating")
	if streaming.Disabled || !streaming.Focusable || streaming.Busy {
		t.Fatalf("streaming state = %+v", streaming)
	}
	tt.MustClick("Stop generating")
	if sends != 1 || stops != 1 {
		t.Fatalf("streaming activation sends=%d stops=%d", sends, stops)
	}

	status.Set(sendbutton.Idle)
	empty.Set(true)
	tt.Frame()
	inactive := tt.MustAccessByRole(ui.RoleButton, "Send message")
	if !inactive.Disabled || !inactive.Focusable {
		t.Fatalf("empty state = %+v", inactive)
	}
	if !strings.Contains(inactive.Description, "Type a message before sending") {
		t.Fatalf("empty description = %q", inactive.Description)
	}
	tt.MustClick("Send message")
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

	disabled.Set(true)
	tt.Frame()
	unavailable := tt.MustAccessByRole(ui.RoleButton, "Send message")
	if !unavailable.Disabled || unavailable.Focusable {
		t.Fatalf("disabled state = %+v", unavailable)
	}
}

func TestSendTooltipFollowsOnlyIdle(t *testing.T) {
	status := ui.NewSignal(sendbutton.Idle)
	tip := ui.NewSignal("Send message (Enter)")
	labels := sendLabels()
	labels.SendTooltip = tip.Get
	h := testkit.New(t, func() {
		sendbutton.Button(sendbutton.Options{Status: status.Get, Labels: labels, OnSend: func() {}, OnStop: func() {}})
	})
	h.MoveTo(h.MustFind("Send message").Center())
	h.Advance(time.Second)
	h.MustAccessByRole(ui.RoleTooltip, tip.Peek())
	status.Set(sendbutton.Streaming)
	h.Frame()
	h.MustAccessByRole(ui.RoleTooltip, "Stop generating")
	tip.Set("")
	status.Set(sendbutton.Idle)
	h.Frame()
	h.MustAccessByRole(ui.RoleTooltip, "Send message")
}

func TestSendButtonNilCallbacksStayInert(t *testing.T) {
	status := ui.NewSignal(sendbutton.Idle)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			sendbutton.Button(sendbutton.Options{Status: status.Get, Labels: sendLabels()})
		})
	}, testkit.WithSize(300, 140), testkit.WithMode(theme.AppearanceLight))
	info := tt.MustAccessByRole(ui.RoleButton, "Send message")
	if !info.Disabled || !info.Focusable {
		t.Fatalf("unwired idle state = %+v", info)
	}
	tt.MustClick("Send message")
	status.Set(sendbutton.Streaming)
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleButton, "Stop generating"); !ok || !info.Disabled {
		t.Fatalf("unwired streaming state = %+v, found=%v", info, ok)
	}
}

func TestCanceledPressDropsTarget(t *testing.T) {
	current, hits, checked := 1, 0, 0
	h := testkit.New(t, func() {
		sendbutton.Button(sendbutton.Options{
			Labels: sendLabels(), OnSend: func() { hits++ },
			CaptureTarget: func() func() bool {
				at := current
				return func() bool { checked++; return at == current }
			},
		})
	}, testkit.WithSize(260, 120))
	pt := h.MustFind(sendLabels().Send()).Center()
	h.Press(pt, 0)
	current++
	h.Release(pt)
	if checked != 1 || hits != 0 {
		t.Fatal("changed destination", checked, hits)
	}
	h.Press(pt, 0)
	h.Release(ui.Point{X: -20, Y: -20})
	h.PressButton(pt, 1, 1)
	h.ReleaseButton(pt, 1)
	h.Frame()
	if checked != 1 || hits != 0 {
		t.Fatal("canceled click checked its destination", checked, hits)
	}
	h.ClickAt(pt)
	if checked != 2 || hits != 1 {
		t.Fatal("fresh click", checked, hits)
	}
}

func TestSendButtonRejectsPressAcrossActionChanges(t *testing.T) {
	type phase struct {
		status   sendbutton.Status
		empty    bool
		disabled bool
	}
	ready := phase{status: sendbutton.Idle}
	stop := phase{status: sendbutton.Streaming}
	submitting := phase{status: sendbutton.Submitting}
	empty := phase{status: sendbutton.Idle, empty: true}
	disabled := phase{status: sendbutton.Idle, disabled: true}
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
			current := ui.NewSignal(test.start)
			sends, stops := 0, 0
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(20)).Children(func() {
					sendbutton.Button(sendbutton.Options{
						Status: func() sendbutton.Status { return current.Get().status },
						Empty:  func() bool { return current.Get().empty },
						Labels: sendLabels(),
						OnSend: func() { sends++ },
						OnStop: func() { stops++ },
					}).Disabled(func() bool { return current.Get().disabled })
				})
			}, testkit.WithSize(280, 120))
			startLabel := sendLabels().Send()
			switch test.start.status {
			case sendbutton.Submitting:
				startLabel = sendLabels().Submitting()
			case sendbutton.Streaming:
				startLabel = sendLabels().Stop()
			}
			rect := tt.MustFind(startLabel)
			pt := ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
			tt.Press(pt, 0)
			for _, next := range test.during {
				current.Set(next)
				tt.Frame()
			}
			current.Set(test.end)
			tt.Release(pt)
			if sends != 0 || stops != 0 {
				t.Fatalf("stale release dispatched send=%d stop=%d", sends, stops)
			}
			tt.ClickAt(pt)
			tt.Key(0, ui.KeySpace)
			tt.Key(0, ui.KeyEnter)
			wantSends, wantStops := 3, 0
			if current.Peek().status == sendbutton.Streaming {
				wantSends, wantStops = 0, 3
			}
			if sends != wantSends || stops != wantStops {
				t.Fatalf("fresh activations dispatched send=%d stop=%d, want %d, %d", sends, stops, wantSends, wantStops)
			}
		})
	}
}

func TestSendButtonRemountDropsThePriorPress(t *testing.T) {
	shown := ui.NewSignal(true)
	sends := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			ui.Show(shown, func() {
				sendbutton.Button(sendbutton.Options{
					Labels: sendLabels(), OnSend: func() { sends++ },
				})
			})
		})
	}, testkit.WithSize(280, 120))
	r := tt.MustFind("Send message")
	pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.Press(pt, 0)
	shown.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.MotionPending() {
		t.Fatal("unmounted button kept a frame pending")
	}
	shown.Set(true)
	tt.Frame()
	tt.Release(pt)
	if sends != 0 {
		t.Fatal("release after remount activated the new button")
	}
	tt.ClickAt(pt)
	if sends != 1 {
		t.Fatalf("fresh click after remount sent %d times", sends)
	}
}

func TestSendButtonKeyRepeatDoesNotActivateNewAction(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		status := ui.NewSignal(sendbutton.Idle)
		sends, stops := 0, 0
		tt := testkit.New(t, func() {
			sendbutton.Button(sendbutton.Options{
				Status: status.Get, Labels: sendLabels(),
				OnSend: func() { sends++ }, OnStop: func() { stops++ },
			})
		}, testkit.WithSize(280, 120))
		tt.Key(0, ui.KeyTab)
		tt.KeyPress(0, key)
		if sends != 1 {
			t.Fatalf("%v did not send once on key-down, got %d", key, sends)
		}
		status.Set(sendbutton.Streaming)
		tt.Frame()
		tt.KeyRepeat(0, key)
		tt.KeyRelease(0, key)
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
	for _, shape := range []sendbutton.Shape{sendbutton.Round, sendbutton.Square} {
		for _, size := range []button.Size{button.Small, button.Medium, button.Large} {
			status := ui.NewSignal(sendbutton.Idle)
			empty := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(20)).Children(func() {
					sendbutton.Button(sendbutton.Options{
						Status: status.Get, Empty: empty.Get, Size: size, Shape: shape,
						Labels: sendLabels(), OnSend: func() {}, OnStop: func() {},
					})
				})
			}, testkit.WithSize(320, 180), testkit.WithMode(theme.AppearanceDark))
			want := size.Height()
			ready := tt.MustFind("Send message")
			if ready.W != want || ready.H != want {
				t.Fatalf("%v/%v ready bounds = %+v, want %v square", shape, size, ready, want)
			}
			empty.Set(true)
			tt.Frame()
			emptyBounds := tt.MustFind("Send message")
			if emptyBounds != ready {
				t.Fatalf("%v/%v empty moved bounds: %+v -> %+v", shape, size, ready, emptyBounds)
			}
			empty.Set(false)
			status.Set(sendbutton.Submitting)
			tt.Frame()
			submitting := tt.MustFind("Sending message")
			if submitting != ready {
				t.Fatalf("%v/%v submitting moved bounds: %+v -> %+v", shape, size, ready, submitting)
			}
			status.Set(sendbutton.Streaming)
			tt.Frame()
			stopping := tt.MustFind("Stop generating")
			if stopping != ready {
				t.Fatalf("%v/%v streaming moved bounds: %+v -> %+v", shape, size, ready, stopping)
			}
		}
	}
}

func TestSendButtonDispatchMotion(t *testing.T) {
	for _, source := range []string{"button", "editor"} {
		t.Run(source, func(t *testing.T) {
			revision := ui.NewSignal(uint64(7))
			reduced := ui.NewSignal(false)
			sends := 0
			tt := testkit.New(t, func() {
				theme.WithReducedMotion(reduced, func() {
					o := sendbutton.Options{Size: button.Small, Labels: sendLabels(), OnSend: func() { sends++ }}
					if source == "editor" {
						o.SendRevision = revision.Get
					}
					sendbutton.Button(o)
				})
			}, testkit.WithSize(120, 64))
			if tt.Animating() {
				t.Fatal("mount replayed an earlier dispatch")
			}
			tt.Key(0, ui.KeyTab)
			tt.Advance(time.Second)
			r := tt.MustAccessByRole(ui.RoleButton, "Send message").Bounds
			glyph := func() []byte {
				pt := r.Center()
				return testkit.CropRGBA(tt.Image(), ui.Rect{X: pt.X - 8, Y: pt.Y - 8, W: 16, H: 16}).Pix
			}
			rest := glyph()
			tt.Key(0, ui.KeyEnter)
			if sends != 1 {
				t.Fatalf("immediate sends = %d", sends)
			}
			if source == "editor" {
				tt.Advance(40 * time.Millisecond)
				if !bytes.Equal(rest, glyph()) {
					t.Fatal("an external revision must be the only trigger")
				}
				revision.Set(8)
				tt.Frame()
			}
			tt.AssertBudget("dispatch paint", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero}, func() {
				tt.Advance(44 * time.Millisecond)
				if bytes.Equal(rest, glyph()) {
					t.Fatal("the arrow did not move")
				}
				tt.Advance(116 * time.Millisecond)
			})
			if !bytes.Equal(rest, glyph()) || tt.Animating() || sends != 1 {
				t.Fatal("dispatch did not return to the same idle face within 200 ms")
			}
			tt.Key(0, ui.KeyEnter)
			revision.Set(9)
			tt.Advance(32 * time.Millisecond)
			reduced.Set(true)
			tt.Frame()
			if !bytes.Equal(rest, glyph()) || tt.Animating() {
				t.Fatal("reduce motion did not cancel the flight")
			}
			tt.Key(0, ui.KeyEnter)
			revision.Set(10)
			tt.Advance(44 * time.Millisecond)
			if !bytes.Equal(rest, glyph()) || tt.Animating() || sends != 3 {
				t.Fatal("reduced motion should send with a static arrow")
			}
		})
	}
}

func TestSendButtonKeepsGlyphOnDisableFrame(t *testing.T) {
	for _, when := range []string{"on-send", "mid-flight"} {
		t.Run(when, func(t *testing.T) {
			disabled := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				sendbutton.Button(sendbutton.Options{
					Labels: sendLabels(),
					OnSend: func() { disabled.Set(when == "on-send") },
				}).Disabled(disabled)
			}, testkit.WithSize(120, 64))
			tt.Key(0, ui.KeyTab)
			tt.Advance(time.Second)
			pt := tt.MustAccessByRole(ui.RoleButton, "Send message").Bounds.Center()
			tt.Key(0, ui.KeyEnter)
			if when == "mid-flight" {
				tt.Frame()
				disabled.Set(true)
				tt.Frame()
			}
			// Inspect the first disabled frame, before the next animation tick.
			pix := testkit.CropRGBA(tt.Image(), ui.Rect{X: pt.X - 6, Y: pt.Y - 6, W: 12, H: 12}).Pix
			if bytes.Equal(pix, bytes.Repeat(pix[:4], len(pix)/4)) {
				t.Fatal("button face went blank on disable")
			}
		})
	}
}

func TestSendButtonSubmittingArcPaintsWithoutViewRebuilds(t *testing.T) {
	status := ui.NewSignal(sendbutton.Submitting)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			sendbutton.Button(sendbutton.Options{
				Status: status.Get, Labels: sendLabels(),
				OnSend: func() {}, OnStop: func() {},
			})
		})
	}, testkit.WithSize(280, 120), testkit.WithMode(theme.AppearanceDark))
	assertArc := func(moving bool) {
		t.Helper()
		first := bytes.Clone(tt.Image().Pix)
		tt.AssertBudget("send arc paint-only", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
			tt.Advance(300 * time.Millisecond)
		})
		if moved := !bytes.Equal(first, tt.Image().Pix); moved != moving || tt.MotionPending() != moving {
			t.Fatalf("arc moved=%v, pending=%v, want both %v", moved, tt.MotionPending(), moving)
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
	status.Set(sendbutton.Streaming)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	assertArc(false)
}

func TestSendButtonReducedMotionSubmittingStaysStill(t *testing.T) {
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			sendbutton.Button(sendbutton.Options{
				Status: func() sendbutton.Status { return sendbutton.Submitting }, Labels: sendLabels(),
				OnSend: func() {}, OnStop: func() {},
			})
		})
	}, testkit.WithSize(280, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	first := append([]byte(nil), tt.Image().Pix...)
	tt.Advance(300 * time.Millisecond)
	if !bytes.Equal(first, tt.Image().Pix) || tt.MotionPending() {
		t.Fatal("reduced-motion submitting state animated")
	}
}

func TestSendButtonUnknownStatusFallsBackToIdle(t *testing.T) {
	sends := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			sendbutton.Button(sendbutton.Options{
				Status: func() sendbutton.Status { return sendbutton.Status(99) }, Labels: sendLabels(),
				OnSend: func() { sends++ }, OnStop: func() {},
			})
		})
	}, testkit.WithSize(280, 120), testkit.WithMode(theme.AppearanceLight))
	info := tt.MustAccessByRole(ui.RoleButton, "Send message")
	if info.Disabled {
		t.Fatalf("unknown status = %+v", info)
	}
	tt.MustClick("Send message")
	if sends != 1 {
		t.Fatalf("unknown status dispatched send %d times", sends)
	}
}

func TestSendButtonCrossfadesWithReducedMotion(t *testing.T) {
	for _, mode := range []string{"animated", "local-reduced", "system-reduced"} {
		t.Run(mode, func(t *testing.T) {
			status := ui.NewSignal(sendbutton.Idle)
			reduced := mode == "local-reduced"
			opts := []testkit.Option{
				testkit.WithSize(280, 120),
				testkit.WithMode(theme.AppearanceLight),
			}
			if mode == "system-reduced" {
				opts = append(opts, testkit.WithReduceMotion(true))
			}
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(20)).Children(func() {
					mountSend := func() {
						sendbutton.Button(sendbutton.Options{
							Status: status.Get, Labels: sendLabels(),
							OnSend: func() {}, OnStop: func() {},
						})
					}
					if reduced {
						theme.WithReducedMotion(ui.NewSignal(true), mountSend)
					} else {
						mountSend()
					}
				})
			}, opts...)
			ready := bytes.Clone(tt.Image().Pix)
			status.Set(sendbutton.Streaming)
			tt.Frame()
			before := append([]byte(nil), tt.Image().Pix...)
			tt.Advance(60 * time.Millisecond)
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
			// Build the union silhouette mask of the two static glyph endpoints inside
			// the button box. Under reduced motion, crossfading changes opacity only:
			// pixels outside the union of both glyph silhouettes (matching the solid
			// button fill in both resting endpoints) must never be touched by arrow
			// lift, scale, or blur.
			btnRect := tt.MustAccessByRole(ui.RoleButton, "Stop generating").Bounds
			img := tt.Image()
			stride := img.Stride
			scale := img.Bounds().Dx() / 280
			if scale < 1 {
				scale = 1
			}
			// Sample solid button background inside the round/square face above the centered glyph.
			bgX := int(btnRect.X+btnRect.W/2) * scale
			bgY := (int(btnRect.Y) + 3) * scale
			bgOff := bgY*stride + bgX*4
			bgR, bgG, bgB := ready[bgOff], ready[bgOff+1], ready[bgOff+2]
			isOutsideUnion := func(off int) bool {
				return ready[off] == bgR && ready[off+1] == bgG && ready[off+2] == bgB &&
					settled[off] == bgR && settled[off+1] == bgG && settled[off+2] == bgB
			}
			alteredOutside := func(frame []byte) bool {
				x0 := (int(btnRect.X) + 2) * scale
				y0 := (int(btnRect.Y) + 2) * scale
				x1 := (int(btnRect.X+btnRect.W) - 2) * scale
				y1 := (int(btnRect.Y+btnRect.H) - 2) * scale
				for y := y0; y < y1; y++ {
					for x := x0; x < x1; x++ {
						off := y*stride + x*4
						if isOutsideUnion(off) {
							if frame[off] != bgR || frame[off+1] != bgG || frame[off+2] != bgB {
								return true
							}
						}
					}
				}
				return false
			}
			if mode == "animated" {
				if !alteredOutside(during) {
					t.Fatal("animated crossfade did not apply lift/blur outside static glyph silhouettes")
				}
			} else {
				if alteredOutside(during) {
					t.Fatalf("%s crossfade altered pixels outside static glyph silhouettes (lift/scale/blur leaked)", mode)
				}
				status.Set(sendbutton.Idle)
				tt.Advance(75 * time.Millisecond)
				backDuring := append([]byte(nil), tt.Image().Pix...)
				if alteredOutside(backDuring) {
					t.Fatalf("%s reverse crossfade altered pixels outside static glyph silhouettes", mode)
				}
			}
		})
	}
}

func TestSendButtonSubmittingPausesWhenDisabledOrClippedOffscreen(t *testing.T) {
	disabled := ui.NewSignal(false)
	parentDisabled := ui.NewSignal(false)
	left := ui.NewSignal[float32](0)

	tt := testkit.New(t, func() {
		ui.Box().Style(s.Width(44), s.Height(44), s.Overflow(s.Clip)).Disabled(parentDisabled).Children(func() {
			sendbutton.Button(sendbutton.Options{
				Status: func() sendbutton.Status { return sendbutton.Submitting },
				Labels: sendLabels(),
				OnSend: func() {},
				OnStop: func() {},
			}).Disabled(disabled).Style(s.Position(s.Absolute), s.Top(0), s.Dynamic(func() s.Attr { return s.Left(left.Get()) }))
		})
	}, testkit.WithSize(120, 120), testkit.WithMode(theme.AppearanceDark))

	assertMotion := func(name string, want bool) {
		t.Helper()
		tt.Frame()
		tt.Frame()
		first := bytes.Clone(tt.Image().Pix)
		tt.AssertBudget("send "+name, testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
			tt.Advance(300 * time.Millisecond)
		})
		if moved := !bytes.Equal(first, tt.Image().Pix); moved != want || tt.MotionPending() != want {
			t.Fatalf("%s: moved=%v pending=%v, want motion=%v", name, moved, tt.MotionPending(), want)
		}
	}

	assertMotion("visible enabled", true)

	disabled.Set(true)
	assertMotion("disabled option", false)

	disabled.Set(false)
	assertMotion("re-enabled", true)

	parentDisabled.Set(true)
	assertMotion("disabled ancestor", false)

	parentDisabled.Set(false)
	assertMotion("enabled ancestor", true)

	// Offset just outside the 44x44 clip (still inside MyGo's paint margin).
	left.Set(45)
	assertMotion("clipped offscreen", false)

	left.Set(0)
	assertMotion("visible again", true)
}

func TestSendButtonKeyDoesNotLeakToFollowingSibling(t *testing.T) {
	firstClicks, secondClicks := 0, 0
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Gap(8), s.Padding(12)).Children(func() {
			sendbutton.Button(sendbutton.Options{Status: func() sendbutton.Status { return sendbutton.Idle }, Labels: sendLabels(), OnSend: func() {}})
			ui.Button("After 1").OnClick(func() { firstClicks++ })
			sendbutton.Button(sendbutton.Options{Status: func() sendbutton.Status { return sendbutton.Streaming }, Labels: sendLabels(), OnStop: func() {}})
			ui.Button("After 2").OnClick(func() { secondClicks++ })
		})
	}, testkit.WithSize(420, 100), testkit.WithMode(theme.AppearanceLight))

	tt.MustClick("After 1")
	tt.MustClick("After 2")
	if firstClicks != 1 || secondClicks != 1 {
		t.Fatalf("sibling clicks = (%d, %d), want (1, 1)", firstClicks, secondClicks)
	}
}

func TestKeyboardActivationGuards(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		var sends, checks int
		var allow, disableOnKey bool
		h := testkit.New(t, func() {
			parent := ui.Column()
			parent.ObserveInput(func(ev ui.InputEvent) {
				if disableOnKey && ev.Kind == ui.InputKeyDown {
					parent.Disabled(true)
				}
			})
			parent.Children(func() {
				sendbutton.Button(sendbutton.Options{Labels: sendLabels(), OnSend: func() { sends++ }, CaptureTarget: func() func() bool { return func() bool { checks++; return allow } }})
			})
		}, testkit.WithSize(200, 100))
		h.MustFocus("Send message")
		h.Key(0, key)
		if sends != 0 || checks != 1 {
			t.Fatalf("%v rejected target: sends=%d checks=%d", key, sends, checks)
		}
		allow = true
		h.KeyPress(0, key)
		if sends != 1 {
			t.Fatalf("%v did not send on key down", key)
		}
		h.KeyRelease(0, key)
		h.SetWindowHidden(true)
		h.Key(0, key)
		if sends != 1 {
			t.Fatalf("%v sent while hidden", key)
		}
		h.SetWindowHidden(false)
		h.Frame()
		if !h.Focused("Send message") {
			h.MustFocus("Send message")
		}
		disableOnKey = true
		h.Key(0, key)
		if sends != 1 {
			t.Fatalf("%v sent under disabled ancestor", key)
		}
	}
}

func TestSendButtonTargetCapture(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  ui.Key
		mods ui.Modifiers
		want int
	}{
		{"Space", ui.KeySpace, 0, 1}, {"Enter", ui.KeyEnter, 0, 1}, {"modified", ui.KeySpace, ui.Shift, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			captures, checks, sends := 0, 0, 0
			h := testkit.New(t, func() {
				sendbutton.Button(sendbutton.Options{Labels: sendLabels(), OnSend: func() { sends++ }, CaptureTarget: func() func() bool {
					captures++
					return func() bool { checks++; return true }
				}})
			})
			h.MustFocus("Send message")
			h.KeyPress(tc.mods, tc.key)
			h.KeyRepeat(tc.mods, tc.key)
			h.KeyRelease(tc.mods, tc.key)
			if captures != tc.want || checks != tc.want || sends != tc.want {
				t.Fatalf("captures=%d checks=%d sends=%d", captures, checks, sends)
			}
		})
	}
}

func TestSendButtonUnavailableSkipsHost(t *testing.T) {
	for _, state := range []string{"empty", "submitting", "hidden", "inactive", "disabled"} {
		t.Run(state, func(t *testing.T) {
			calls := 0
			disabled := ui.NewSignal(false)
			status := sendbutton.Idle
			label := "Send message"
			if state == "submitting" {
				label = "Sending message"
				status = sendbutton.Submitting
			}
			h := testkit.New(t, func() {
				sendbutton.Button(sendbutton.Options{
					Labels: sendLabels(), Empty: prop.Flag(state == "empty"),
					Status: func() sendbutton.Status { return status },
					OnSend: func() { calls++ },
					CaptureTarget: func() func() bool {
						calls++
						return func() bool { calls++; return true }
					},
				}).Disabled(disabled)
			})
			h.Key(0, ui.KeyTab)
			pt := h.MustFind(label)
			switch state {
			case "hidden":
				h.SetWindowHidden(true)
			case "inactive":
				h.SetWindowActive(false)
			case "disabled":
				disabled.Set(true)
				h.Frame()
			}
			h.Key(0, ui.KeyEnter)
			h.Key(0, ui.KeySpace)
			h.ClickAt(pt.Center())
			if calls != 0 {
				t.Fatalf("host calls=%d", calls)
			}
		})
	}
}

func TestSendButtonWindowChangeCancelsPress(t *testing.T) {
	for _, state := range []string{"hidden", "inactive"} {
		t.Run(state, func(t *testing.T) {
			checks, sends := 0, 0
			h := testkit.New(t, func() {
				sendbutton.Button(sendbutton.Options{
					Labels:        sendLabels(),
					OnSend:        func() { sends++ },
					CaptureTarget: func() func() bool { return func() bool { checks++; return true } },
				})
			})
			pt := h.MustFind("Send message").Center()
			h.Press(pt, 0)
			if state == "hidden" {
				h.SetWindowHidden(true)
				h.SetWindowHidden(false)
			} else {
				h.SetWindowActive(false)
				h.SetWindowActive(true)
			}
			h.Release(pt)
			if checks != 0 || sends != 0 {
				t.Fatalf("stale press checks=%d sends=%d", checks, sends)
			}
			h.ClickAt(pt)
			if checks != 1 || sends != 1 {
				t.Fatalf("fresh press checks=%d sends=%d", checks, sends)
			}
		})
	}
}

func TestSendButtonTargetCheckCannotRedirectAction(t *testing.T) {
	for _, path := range []string{"pointer", "enter", "space"} {
		t.Run(path, func(t *testing.T) {
			status := ui.NewSignal(sendbutton.Idle)
			h := testkit.New(t, func() {
				sendbutton.Button(sendbutton.Options{
					Labels: sendLabels(), Status: status.Get,
					CaptureTarget: func() func() bool {
						return func() bool { status.Set(sendbutton.Streaming); return true }
					},
					OnSend: func() { t.Error("sent after action changed") },
					OnStop: func() { t.Error("redirected to stop") },
				})
			})
			h.MustFocus("Send message")
			switch path {
			case "pointer":
				h.MustClick("Send message")
			case "enter":
				h.Key(0, ui.KeyEnter)
			case "space":
				h.Key(0, ui.KeySpace)
			}
			if status.Peek() != sendbutton.Streaming {
				t.Fatal("target not checked")
			}
		})
	}
}

func TestSendButtonPointerDuringSpace(t *testing.T) {
	captures, sends := 0, 0
	h := testkit.New(t, func() {
		sendbutton.Button(sendbutton.Options{
			Labels:        sendLabels(),
			OnSend:        func() { sends++ },
			CaptureTarget: func() func() bool { captures++; return nil },
		})
	})
	h.MustFocus("Send message")
	h.KeyPress(0, ui.KeySpace)
	h.MustClick("Send message")
	h.KeyRelease(0, ui.KeySpace)
	if captures != 2 || sends != 2 {
		t.Fatalf("overlapping activations captures=%d sends=%d", captures, sends)
	}
}

func TestSendButtonTargetCheckChangesActionThroughWatch(t *testing.T) {
	for _, path := range []string{"pointer", "enter", "space"} {
		for _, effect := range []string{"action", "disable", "unmount", "capture"} {
			t.Run(path+"/"+effect, func(t *testing.T) {
				status := ui.NewSignal(sendbutton.Idle)
				checked := ui.NewSignal(false)
				show := ui.NewSignal(true)
				disabled := ui.NewSignal(false)
				checks, sends, stops := 0, 0, 0
				check := func() bool {
					checks++
					checked.Set(true)
					return true
				}
				h := testkit.New(t, func() {
					ui.Watch(checked.Get, func(next, _ bool) {
						if !next {
							return
						}
						switch effect {
						case "disable":
							disabled.Set(true)
						case "unmount":
							show.Set(false)
						default:
							status.Set(sendbutton.Streaming)
						}
					})
					ui.Show(show, func() {
						sendbutton.Button(sendbutton.Options{
							Labels: sendLabels(), Status: status.Get,
							CaptureTarget: func() func() bool {
								if effect == "capture" {
									check()
									return nil
								}
								return check
							},
							OnSend: func() { sends++ },
							OnStop: func() { stops++ },
						}).Disabled(disabled)
					})
				})
				h.MustFocus("Send message")
				switch path {
				case "pointer":
					h.MustClick("Send message")
				case "enter":
					h.Key(0, ui.KeyEnter)
				case "space":
					h.Key(0, ui.KeySpace)
				}
				if checks != 1 || sends != 0 || stops != 0 {
					t.Fatalf("checks=%d sends=%d stops=%d", checks, sends, stops)
				}
			})
		}
	}
}

func TestSendKeyboardPendingDisable(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		disabled := ui.NewSignal(false)
		h := testkit.New(t, func() {
			sendbutton.Button(sendbutton.Options{
				Labels: sendLabels(),
				OnSend: func() { t.Errorf("sent after %v disabled the button", key) },
			}).Disabled(disabled).OnKey(func(ui.KeyEvent) bool {
				disabled.Set(true)
				return false
			})
		})
		h.MustFocus("Send message")
		h.Key(0, key)
		if !disabled.Peek() {
			t.Fatal("key handler did not run")
		}
	}
}

func TestSendKeyboardQueuedDestination(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		switchThread := ui.NewSignal(false)
		thread := "first"
		h := testkit.New(t, func() {
			ui.Watch(switchThread.Get, func(next, _ bool) {
				if next {
					thread = "second"
				}
			})
			sendbutton.Button(sendbutton.Options{Labels: sendLabels(), CaptureTarget: func() func() bool {
				original := thread
				switchThread.Set(true)
				return func() bool { return thread == original }
			}, OnSend: func() { t.Errorf("%v sent to %s", key, thread) }})
		})
		h.MustFocus("Send message")
		h.Key(0, key)
		if thread != "second" {
			t.Fatal("thread did not switch")
		}
	}
}

func TestSendTargetCheckMovesFocus(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		move := ui.NewSignal(false)
		h := testkit.New(t, func() {
			other := ui.Button("Other")
			ui.Watch(move.Get, func(next, _ bool) {
				if next {
					other.Focus()
				}
			})
			sendbutton.Button(sendbutton.Options{
				Labels: sendLabels(),
				CaptureTarget: func() func() bool {
					return func() bool {
						move.Set(true)
						return true
					}
				},
				OnSend: func() { t.Errorf("%v sent after losing focus", key) },
			})
		})
		h.MustFocus("Send message")
		h.Key(0, key)
		if !h.Focused("Other") {
			t.Fatal("target check did not move focus")
		}
	}
}

func TestSendPointerQueuedDestination(t *testing.T) {
	switchThread := ui.NewSignal(false)
	thread := "first"
	h := testkit.New(t, func() {
		ui.Watch(switchThread.Get, func(next, _ bool) {
			if next {
				thread = "second"
			}
		})
		sendbutton.Button(sendbutton.Options{Labels: sendLabels(), CaptureTarget: func() func() bool {
			original := thread
			return func() bool { return thread == original }
		}, OnSend: func() { t.Errorf("sent to %s", thread) }}).OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerRelease {
				switchThread.Set(true)
			}
		})
	})
	h.MustClick("Send message")
	if thread != "second" {
		t.Fatal("thread did not switch")
	}
}

func TestStopClickSeriesDoesNotStartAnotherRequest(t *testing.T) {
	phase := ui.NewSignal(sendbutton.Streaming)
	sends := 0
	h := testkit.New(t, func() {
		sendbutton.Button(sendbutton.Options{Status: phase.Get, Labels: sendLabels(),
			OnStop: func() { phase.Set(sendbutton.Idle) }, OnSend: func() { sends++ },
		})
	})
	at := h.MustFind("Stop generating").Center()
	for count := 1; count <= 3; count++ {
		h.PressButton(at, 0, count)
		h.ReleaseButton(at, 0)
	}
	if sends != 0 {
		t.Errorf("repeat dispatched %d requests", sends)
	}
	h.ClickAt(at)
	if sends != 1 {
		t.Fatalf("want a single fresh send, got %d", sends)
	}
}

func TestStopClickAfterInactivePress(t *testing.T) {
	for _, initial := range []sendbutton.Status{sendbutton.Streaming, sendbutton.Submitting} {
		phase := ui.NewSignal(initial)
		stops := 0
		var b ui.Element
		h := testkit.New(t, func() {
			b = sendbutton.Button(sendbutton.Options{Status: phase.Get, OnStop: func() { stops++ }})
		})
		at := b.Bounds().Center()
		h.PressButton(at, 0, 1)
		release := at
		if initial == sendbutton.Streaming {
			release.X += b.Bounds().W
		}
		h.ReleaseButton(release, 0)
		if stops != 0 {
			t.Fatal("inactive click stopped the stream")
		}
		phase.Set(sendbutton.Streaming)
		h.Frame()
		for count := 2; count <= 3; count++ {
			h.PressButton(at, 0, count)
			h.ReleaseButton(at, 0)
			if stops != 1 {
				t.Errorf("phase %v click %d: got %d stops, want 1", initial, count, stops)
			}
		}
	}
}
