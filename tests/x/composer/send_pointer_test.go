package composer_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestPointerQueueProtectsStop(t *testing.T) {
	f, h := setup(t, 700, 480, func(f *fixture) {
		f.status = composer.StatusStreaming
		f.shortcut = composer.SubmitEnter
	})
	t.Cleanup(f.state.Close)
	h.MustFocus("Message composer")
	h.Type("first")
	p := h.MustAccessByRole(ui.RoleButton, "Queue message").Bounds.Center()
	sent := h.Now()
	h.ClickAt(p)
	if len(f.submits) != 1 || f.submits[0].Text != "first" || f.stops != 0 {
		t.Fatalf("first click: submits=%+v stops=%d", f.submits, f.stops)
	}
	// Advance and each input finish with one 16 ms frame.
	until := func(elapsed time.Duration) {
		h.Advance(elapsed - h.Now().Sub(sent) - 16*time.Millisecond)
	}
	until(80 * time.Millisecond)
	h.ClickAt(p)
	if len(f.submits) != 1 || f.stops != 0 || !h.Focused("Message composer") {
		t.Fatalf("second click: submits=%d stops=%d editor focus=%t", len(f.submits), f.stops, h.Focused("Message composer"))
	}
	until(290 * time.Millisecond)
	if progress := h.MustAccessByRole(ui.RoleButton, "Sending"); !progress.Busy || !progress.Disabled {
		t.Fatalf("expected inactive progress at %s: %+v", h.Now().Sub(sent), progress)
	}
	h.Press(p, 0)
	if stop := h.MustAccessByRole(ui.RoleButton, "Stop"); stop.Disabled || stop.Busy {
		t.Fatalf("expected active stop at %s: %+v", h.Now().Sub(sent), stop)
	}
	h.Release(p)
	if f.stops != 0 {
		t.Fatal("a press during feedback stopped the run on release")
	}
	h.ClickAt(p)
	if f.stops != 1 || len(f.submits) != 1 {
		t.Fatalf("after feedback: stops=%d submits=%d", f.stops, len(f.submits))
	}
}

func TestPointerQueueContinuesTyping(t *testing.T) {
	f, h := setup(t, 700, 480, func(f *fixture) {
		f.status = composer.StatusStreaming
		f.shortcut = composer.SubmitEnter
	})
	t.Cleanup(f.state.Close)
	h.MustFocus("Message composer")
	h.Type("first")
	h.ClickAt(h.MustAccessByRole(ui.RoleButton, "Queue message").Bounds.Center())
	h.Type("second")
	h.MustAccessByRole(ui.RoleButton, "Queue message")
	h.Key(0, ui.KeyEnter)
	h.MustAccessByRole(ui.RoleButton, "Stop")
	if len(f.submits) != 2 || f.submits[1].Text != "second" || f.stops != 0 {
		t.Fatalf("follow-up: submits=%+v stops=%d editor focus=%t", f.submits, f.stops, h.Focused("Message composer"))
	}
}

func TestUnmountAfterSubmit(t *testing.T) {
	setup := func(t *testing.T, lockDraft bool) (*testkit.Harness, *ui.Signal[bool], *ui.Signal[composer.Status]) {
		st := composer.NewState()
		t.Cleanup(st.Close)
		mounted := ui.NewSignal(true)
		status := ui.NewSignal(composer.StatusIdle)
		h := testkit.NewToolbar(t, 700, 480, false, func() {
			ui.Show(mounted.Get, func() {
				composer.Composer(st, composer.Options{
					Status:         status.Get,
					ReadOnly:       func() bool { return lockDraft && status.Get() == composer.StatusStreaming },
					SubmitShortcut: composer.SubmitEnter,
					OnSubmit: func(composer.SubmitEvent) {
						st.ClearDraft()
						status.Set(composer.StatusStreaming)
					},
					OnStop: func() {},
				})
			})
		})
		h.MustFocus("Message composer")
		h.Type("send me")
		return h, mounted, status
	}
	t.Run("pointer send then window blur", func(t *testing.T) {
		h, mounted, _ := setup(t, false)
		h.ClickAt(h.MustAccessByRole(ui.RoleButton, "Send").Bounds.Center())
		h.MustAccessByRole(ui.RoleButton, "Sending")
		h.SetFocused(false)
		mounted.Set(false)
		h.Frame()
		if n := h.Timers(); n != 0 {
			t.Fatalf("timers after unmount = %d, want 0", n)
		}
	})
	t.Run("focused editor", func(t *testing.T) {
		h, mounted, status := setup(t, true)
		h.Key(0, ui.KeyEnter)
		h.MustAccessByRole(ui.RoleButton, "Stop")
		if n := h.Timers(); n != 0 {
			t.Fatalf("timers with read-only replacement = %d, want 0", n)
		}
		status.Set(composer.StatusIdle)
		h.Frame()
		h.UnmountFocusedInput(mounted)
	})
}

func TestPointerSendIntoStream(t *testing.T) {
	for _, phase := range []string{"direct", "brief submission", "long submission", "failed"} {
		t.Run(phase, func(t *testing.T) {
			st := composer.NewState()
			t.Cleanup(st.Close)
			st.ReplaceDraft("send me")
			status := ui.NewSignal(composer.StatusIdle)
			var sent, stopped int
			h := testkit.NewToolbar(t, 700, 480, false, func() {
				testkit.WithReducedMotion(func() {
					composer.Composer(st, composer.Options{
						Status: status.Get,
						OnSubmit: func(composer.SubmitEvent) {
							sent++
							st.ClearDraft()
							if phase == "direct" {
								status.Set(composer.StatusStreaming)
							} else {
								status.Set(composer.StatusSubmitting)
							}
						},
						OnStop: func() { stopped++ },
					})
				})
			})
			p := h.MustAccessByRole(ui.RoleButton, "Send").Bounds.Center()
			h.ClickAt(p)
			if sent != 1 || !h.Focused("Message composer") {
				t.Fatalf("sent=%d editor focus=%t", sent, h.Focused("Message composer"))
			}
			h.Advance(100 * time.Millisecond)
			h.ClickAt(p)
			if info := h.MustAccessByRole(ui.RoleButton, "Sending"); !info.Busy || !info.Disabled || sent != 1 || stopped != 0 {
				t.Fatalf("progress=%+v sent=%d stopped=%d", info, sent, stopped)
			}
			switch phase {
			case "brief submission":
				status.Set(composer.StatusStreaming)
				h.Frame()
				h.ClickAt(p)
				h.MustAccessByRole(ui.RoleButton, "Sending")
			case "long submission":
				h.Advance(time.Second)
				h.ClickAt(p)
				h.MustAccessByRole(ui.RoleButton, "Sending")
				status.Set(composer.StatusStreaming)
				h.Frame()
			case "failed":
				status.Set(composer.StatusIdle)
				h.Frame()
				h.MustAccessByRole(ui.RoleButton, "Send")
				status.Set(composer.StatusStreaming)
				h.Frame()
			}
			if phase == "direct" || phase == "brief submission" {
				h.Advance(170 * time.Millisecond)
			}
			h.MustAccessByRole(ui.RoleButton, "Stop")
			h.ClickAt(p)
			if sent != 1 || stopped != 1 {
				t.Fatalf("sent=%d stopped=%d", sent, stopped)
			}
		})
	}
}

func TestPointerQueueDoesNotDelayKeyboardActions(t *testing.T) {
	for _, k := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		f, h := setup(t, 700, 480, func(f *fixture) {
			f.status = composer.StatusStreaming
			f.state.ReplaceDraft("keyboard")
		})
		t.Cleanup(f.state.Close)
		h.MustFocus("Queue message")
		h.Key(0, k)
		if !h.Focused("Stop") || len(f.submits) != 1 || f.stops != 0 {
			t.Fatalf("keyboard activation %v: submits=%d stops=%d", k, len(f.submits), f.stops)
		}
		h.Key(0, k)
		if f.stops != 1 {
			t.Fatalf("key %v stopped %d times", k, f.stops)
		}
	}
	st := composer.NewState()
	t.Cleanup(st.Close)
	var sent, stopped int
	h := testkit.NewToolbar(t, 700, 480, false, func() {
		composer.Composer(st, composer.Options{
			Status: statusVal(composer.StatusStreaming), EscapeStop: composer.EscapeStopSingle,
			OnSubmit: func(composer.SubmitEvent) { sent++; st.ClearDraft() },
			OnStop:   func() { stopped++ },
		})
	})
	h.MustFocus("Message composer")
	h.Type("keyboard")
	h.Key(ui.Cmd, ui.KeyEnter)
	h.MustAccessByRole(ui.RoleButton, "Stop")
	h.Type("pointer")
	h.ClickAt(h.MustAccessByRole(ui.RoleButton, "Queue message").Bounds.Center())
	h.MustAccessByRole(ui.RoleButton, "Sending")
	h.Key(0, ui.KeyEscape)
	if sent != 2 || stopped != 1 {
		t.Fatalf("explicit Escape: sent=%d stopped=%d", sent, stopped)
	}
}

func TestPointerSendKeepsPreeditAndPressTarget(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	var editor *ui.TextAreaElement
	var sent, stopped, owner int
	h := testkit.NewToolbar(t, 700, 480, false, func() {
		ui.TextInput(ui.NewSignal("")).Label("Outside")
		composer.Composer(st, composer.Options{
			Status:   statusVal(composer.StatusStreaming),
			OnEditor: func(e *ui.TextAreaElement) { editor = e },
			CaptureTarget: func() func() bool {
				captured := owner
				return func() bool { return captured == owner }
			},
			OnSubmit: func(composer.SubmitEvent) { sent++ },
			OnStop:   func() { stopped++ },
		})
	})
	h.MustFocus("Message composer")
	h.Type("draft")
	p := h.MustAccessByRole(ui.RoleButton, "Queue message").Bounds.Center()
	h.Compose("nihao", 5)
	h.ClickAt(p)
	if !editor.Composing() || !editor.Focused() || sent != 0 || st.Text != "draft" {
		t.Fatalf("pointer changed preedit: composing=%t focused=%t sent=%d draft=%q", editor.Composing(), editor.Focused(), sent, st.Text)
	}
	h.Compose("", 0)
	h.Press(p, 0)
	h.Compose("zhong", 5)
	h.Release(p)
	if !editor.Composing() || sent != 0 {
		t.Fatalf("released while composing: composing=%t sent=%d", editor.Composing(), sent)
	}
	h.Compose("", 0)
	h.Press(p, 0)
	owner++
	h.Release(p)
	if sent != 0 {
		t.Fatal("send followed a different press target")
	}
	h.Press(p, 0)
	h.MustFocus("Outside")
	h.Release(p)
	if !h.Focused("Outside") || sent != 0 {
		t.Fatal("stale send took focus back from another field")
	}
	st.ClearDraft()
	h.Frame()
	h.ClickAt(p)
	if stopped != 1 {
		t.Fatal("a canceled press blocked an existing stop action")
	}
}

func TestPointerSendHostFocusAndOwner(t *testing.T) {
	for _, change := range []string{"focus", "remount", "slot", "close", "unmount"} {
		t.Run(change, func(t *testing.T) {
			st, next := composer.NewState(), composer.NewState()
			t.Cleanup(st.Close)
			t.Cleanup(next.Close)
			owner := ui.NewSignal(st)
			outside := ui.NewSignal("")
			var sent, stopped int
			h := testkit.NewToolbar(t, 720, 480, false, func() {
				field := ui.TextInput(outside).Label("Outside")
				ui.DynamicOn(owner.Get, func(active *composer.State) {
					if active == nil {
						return
					}
					composer.Composer(active, composer.Options{
						Status: statusVal(composer.StatusStreaming),
						OnSubmit: func(composer.SubmitEvent) {
							sent++
							st.ClearDraft()
							switch change {
							case "remount":
								owner.Set(next)
							case "slot":
								if !st.SelectDraftSlot(1) {
									t.Fatal("cannot switch slots")
								}
							case "close":
								st.Close()
							case "unmount":
								owner.Set(nil)
							}
							field.Focus()
						},
						OnStop: func() { stopped++ },
					})
				})
			})
			h.MustFocus("Message composer")
			h.Type("first")
			h.ClickAt(h.MustAccessByRole(ui.RoleButton, "Queue message").Bounds.Center())
			if change == "unmount" {
				owner.Set(st)
				h.Frame()
			}
			switch change {
			case "slot", "remount", "unmount":
				h.ClickAt(h.MustAccessByRole(ui.RoleButton, "Stop").Bounds.Center())
				if stopped != 1 {
					t.Fatal("old activation blocked a different target")
				}
			}
			h.Type("outside")
			h.Advance(time.Second)
			if sent != 1 || !h.Focused("Outside") || outside.Peek() != "outside" || st.Text != "" || next.Text != "" {
				t.Fatalf("sent=%d focused=%t outside=%q drafts=%q/%q", sent, h.Focused("Outside"), outside.Peek(), st.Text, next.Text)
			}
		})
	}
}

func TestPointerQueueFeedbackRetires(t *testing.T) {
	for _, change := range []string{"disabled", "rejected", "finished", "checkout", "new draft"} {
		t.Run(change, func(t *testing.T) {
			f, h := setup(t, 700, 480, func(f *fixture) {
				f.status = composer.StatusStreaming
				f.shortcut = composer.SubmitEnter
				f.clearOnSubmit = change != "rejected"
			})
			st := f.state
			t.Cleanup(st.Close)
			h.MustFocus("Message composer")
			h.Type("first")
			p := h.MustAccessByRole(ui.RoleButton, "Queue message").Bounds.Center()
			h.ClickAt(p)
			switch change {
			case "disabled":
				f.disabled = true
				f.update()
				// Inherited disablement reaches the host gate after layout.
				h.SettleFrames(2)
				if !h.MustAccessByRole(ui.RoleButton, "Stop").Disabled {
					t.Fatal("disabled composer exposed a live stop")
				}
				h.ClickAt(p)
				f.disabled = false
				f.update()
				h.Frame()
			case "rejected":
				if st.Text != "first" || h.MustAccessByRole(ui.RoleButton, "Queue message").Disabled {
					t.Fatal("host retained draft but action changed")
				}
				st.ClearDraft()
			case "finished":
				f.status = composer.StatusIdle
				f.update()
				h.Frame()
				h.MustAccessByRole(ui.RoleButton, "Send")
				f.status = composer.StatusStreaming
				f.update()
			case "checkout":
				a, b := st.EnqueueBlock("a", nil, nil), st.EnqueueBlock("b", nil, nil)
				if !st.MergeBlocks(b.ID, a.ID) || !st.CheckoutBlock(a.ID) {
					t.Fatal("cannot open merged checkout")
				}
				h.Frame()
				click(t, h, "Next message")
				h.Key(0, ui.KeyEnter)
				if st.HasActiveCheckout() {
					t.Fatal("saving a queued edit was blocked")
				}
			case "new draft":
				h.Type("next")
				h.MustAccessByRole(ui.RoleButton, "Queue message")
				st.ClearDraft()
			}
			h.Frame()
			stop := h.MustAccessByRole(ui.RoleButton, "Stop")
			if stop.Disabled || f.stops != 0 {
				t.Fatalf("before fresh click: disabled=%t stops=%d", stop.Disabled, f.stops)
			}
			h.ClickAt(stop.Bounds.Center())
			if len(f.submits) != 1 || f.stops != 1 {
				t.Fatalf("submits=%d stops=%d", len(f.submits), f.stops)
			}
		})
	}
}

func TestPointerQueueSecondDispatchHasOwnDeadline(t *testing.T) {
	f, h := setup(t, 700, 480, func(f *fixture) { f.status = composer.StatusStreaming })
	t.Cleanup(f.state.Close)
	h.MustFocus("Message composer")
	h.Type("first")
	p := h.MustAccessByRole(ui.RoleButton, "Queue message").Bounds.Center()
	h.ClickAt(p)
	h.Advance(100 * time.Millisecond)
	h.Type("second")
	h.ClickAt(p)
	h.Advance(150 * time.Millisecond)
	h.ClickAt(p)
	if len(f.submits) != 2 || f.submits[1].Text != "second" || f.stops != 0 {
		t.Fatalf("old deadline affected next send: submits=%+v stops=%d", f.submits, f.stops)
	}
	h.Advance(120 * time.Millisecond)
	h.ClickAt(p)
	if f.stops != 1 {
		t.Fatalf("stops=%d after second deadline", f.stops)
	}
}

func TestPointerSendRejectsStalePressBeforeBlur(t *testing.T) {
	for _, change := range []string{"destination", "draft", "mode"} {
		for _, preedit := range []string{"", "候选"} {
			name := change
			if preedit != "" {
				name += "/preedit"
			}
			t.Run(name, func(t *testing.T) {
				st := composer.NewState()
				t.Cleanup(st.Close)
				st.ReplaceDraft("first")
				var sent, owner, blurs int
				var external *ui.TextInputElement
				value := ui.NewSignal("")
				h := testkit.NewToolbar(t, 700, 480, false, func() {
					external = ui.TextInput(value)
					external.Label("Outside").OnFocus(func(focused bool) {
						if !focused {
							blurs++
						}
					})
					composer.Composer(st, composer.Options{
						Status: statusVal(composer.StatusStreaming),
						CaptureTarget: func() func() bool {
							captured := owner
							return func() bool { return owner == captured }
						},
						OnSubmit: func(composer.SubmitEvent) { sent++ },
					})
				})
				h.MustFocus("Outside")
				if preedit != "" {
					h.Compose(preedit, 2)
					if !external.Composing() || value.Peek() != "" {
						t.Fatal("external input did not start preedit")
					}
				}
				p := h.MustAccessByRole(ui.RoleButton, "Queue message").Bounds.Center()
				h.Press(p, 0)
				switch change {
				case "destination":
					owner++
				case "draft":
					st.ReplaceDraft("replacement")
				case "mode":
					st.SetSendMode(composer.SendModeSteer)
				}
				h.Release(p)
				if external.Composing() != (preedit != "") || value.Peek() != "" {
					t.Fatalf("rejected release committed preedit: value=%q", value.Peek())
				}
				if sent != 0 || !h.Focused("Outside") || blurs != 0 {
					t.Fatalf("stale press: sent=%d outside focused=%t blurs=%d", sent, h.Focused("Outside"), blurs)
				}
				h.ClickAt(p)
				if external.Composing() || value.Peek() != preedit {
					t.Fatalf("valid focus transfer did not commit preedit: value=%q", value.Peek())
				}
				if sent != 1 || !h.Focused("Message composer") || blurs != 1 {
					t.Fatalf("fresh press: sent=%d editor focused=%t blurs=%d", sent, h.Focused("Message composer"), blurs)
				}
			})
		}
	}
}

func TestPointerSendRechecksTargetAfterBlur(t *testing.T) {
	for _, change := range []string{"draft", "destination"} {
		t.Run(change, func(t *testing.T) {
			st := composer.NewState()
			t.Cleanup(st.Close)
			st.ReplaceDraft("first")
			var sent, owner int
			h := testkit.NewToolbar(t, 700, 480, false, func() {
				ui.TextInput(ui.NewSignal("")).Label("Outside").OnFocus(func(focused bool) {
					if !focused {
						if change == "draft" {
							st.ReplaceDraft("replacement")
						} else {
							owner++
						}
					}
				})
				composer.Composer(st, composer.Options{
					Status: statusVal(composer.StatusStreaming),
					CaptureTarget: func() func() bool {
						captured := owner
						return func() bool { return owner == captured }
					},
					OnSubmit: func(composer.SubmitEvent) { sent++ },
				})
			})
			h.MustFocus("Outside")
			p := h.MustAccessByRole(ui.RoleButton, "Queue message").Bounds.Center()
			h.ClickAt(p)
			if sent != 0 || !h.Focused("Message composer") {
				t.Fatalf("target changed during focus transfer: sent=%d draft=%q owner=%d", sent, st.Text, owner)
			}
			h.ClickAt(p)
			if sent != 1 {
				t.Fatalf("fresh click sent %d times", sent)
			}
		})
	}
}

func TestPointerSendIndirectAction(t *testing.T) {
	for _, when := range []string{"empty", "submitting", "rejected"} {
		t.Run(when, func(t *testing.T) {
			st := composer.NewState()
			t.Cleanup(st.Close)
			status := ui.NewSignal(composer.StatusIdle)
			var sent, owner int
			if when == "submitting" {
				status.Set(composer.StatusSubmitting)
			}
			if when == "rejected" {
				st.ReplaceDraft("first")
			}
			var h *testkit.Harness
			h = testkit.NewToolbar(t, 800, 480, false, func() {
				// Redirect Enter during capture. The button receives the activation
				// without its own input observer seeing another event first.
				ui.TextInput(ui.NewSignal("")).Label("Outside").ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEnter {
						h.MustFocus("Queue message")
					}
				})
				composer.Composer(st, composer.Options{
					Status: status.Get,
					CaptureTarget: func() func() bool {
						id := owner
						return func() bool { return id == owner }
					},
					OnSubmit: func(composer.SubmitEvent) { sent++; st.ClearDraft() },
					OnStop:   func() {},
				})
			})
			h.MustFocus("Outside")
			name := "Send"
			if when == "submitting" {
				name = "Sending"
			}
			initial := h.MustAccessByRole(ui.RoleButton, name)
			p := initial.Bounds.Center()
			h.Press(p, 0)
			owner++
			h.Release(p)
			if sent != 0 || !h.Focused("Outside") {
				t.Fatal("inactive release submitted or moved focus")
			}
			st.ReplaceDraft("next")
			status.Set(composer.StatusStreaming)
			h.Frame()
			action := h.MustAccessByRole(ui.RoleButton, "Queue message")
			if action.ID != initial.ID {
				t.Fatal("unexpected replacement")
			}
			h.Key(0, ui.KeyEnter)
			if sent != 1 || h.Focused("Message composer") {
				t.Errorf("indirect submission count=%d editor focus=%v", sent, h.Focused("Message composer"))
			}
			if stop, ok := h.AccessByRole(ui.RoleButton, "Stop"); !ok || stop.Disabled || !stop.Focused {
				t.Errorf("indirect submission started pointer feedback or stole button focus: %s", h.Texts())
			}
		})
	}
}

func TestPointerSendFromFocusedButton(t *testing.T) {
	for _, name := range []string{"Send", "Queue message"} {
		f, h := setup(t, 700, 480, func(f *fixture) {
			if name != "Send" {
				f.status = composer.StatusStreaming
			}
		})
		t.Cleanup(f.state.Close)
		h.MustFocus("Message composer")
		h.Type("first")
		h.MustFocus(name)
		p := h.MustAccessByRole(ui.RoleButton, name).Bounds.Center()
		h.Press(p, 0)
		h.MustFocus("Message composer")
		h.Release(p)
		if len(f.submits) != 0 {
			t.Fatal("focus loss did not cancel press")
		}
		for range 16 {
			h.Key(0, ui.KeyTab)
			if h.Focused(name) {
				break
			}
		}
		if !h.Focused(name) {
			t.Fatalf("Tab did not reach %s", name)
		}
		h.ClickAt(p)
		if len(f.submits) != 1 || !h.Focused("Message composer") {
			t.Errorf("%s submits=%d editor focus=%t", name, len(f.submits), h.Focused("Message composer"))
		}
	}
}
