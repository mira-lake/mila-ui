package clipboard

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestFeedbackKey(t *testing.T) {
	for status, want := range map[Status]string{
		Idle: "", Pending: "", Succeeded: "copyCopied", Failed: "copyFailed", Status(255): "",
	} {
		if got := status.FeedbackKey(); got != want {
			t.Errorf("Status(%d).FeedbackKey() = %q, want %q", status, got, want)
		}
	}
}

func TestBindActivationAndReceipt(t *testing.T) {
	ui.TakeTurn(t)
	const content = "line one\n第二行"
	var status ui.Reader[Status]
	var reads int
	var allowed, sawPending, sawDisabledWhilePending bool
	parentDisabled := ui.NewSignal(false)
	duration := time.Second

	var tt *ui.Tester
	tt = ui.NewTester(func() {
		ui.Column().Disabled(parentDisabled).Children(func() {
			b := ui.Button("Copy")
			status = Bind(b, func() string {
				reads++
				return content
			}, Options[struct{}]{
				Duration: duration,
				Allow:    func() bool { return allowed },
			})
			ui.Watch(status.Get, func(next, _ Status) {
				if next == Pending {
					sawPending = true
					info, ok := tt.AccessByRole(ui.RoleButton, "Copy")
					sawDisabledWhilePending = ok && info.Disabled && info.Busy
				}
			})
		})
	}, 160, 60)
	t.Cleanup(tt.Close)

	click := func() {
		t.Helper()
		if err := tt.Click("Copy"); err != nil {
			t.Fatal(err)
		}
	}

	tt.SetClipboard("previous")
	click()
	allowed = true
	parentDisabled.Set(true)
	tt.Frame()
	if err := tt.Click("Copy"); err == nil && (reads != 0 || status.Peek() != Idle || tt.Clipboard() != "previous") {
		t.Fatalf("blocked activation: reads=%d status=%d clipboard=%q", reads, status.Peek(), tt.Clipboard())
	}
	if reads != 0 || status.Peek() != Idle || tt.Clipboard() != "previous" {
		t.Fatalf("blocked activation: reads=%d status=%d clipboard=%q", reads, status.Peek(), tt.Clipboard())
	}

	parentDisabled.Set(false)
	tt.Frame()
	if err := tt.Focus("Copy"); err != nil {
		t.Fatal(err)
	}
	tt.FailClipboard(errors.New("write refused"))
	tt.Key(0, ui.KeyEnter)
	if !sawPending || !sawDisabledWhilePending || reads != 1 || status.Peek() != Failed || tt.Clipboard() != "previous" {
		t.Fatalf("refused write: pending=%t reads=%d status=%d clipboard=%q", sawPending, reads, status.Peek(), tt.Clipboard())
	}
	if !tt.Focused("Copy") {
		t.Fatal("keyboard focus was lost after pending write completed")
	}

	tt.FailClipboard(nil)
	tt.Key(0, ui.KeyEnter)
	if reads != 2 || status.Peek() != Succeeded || tt.Clipboard() != content {
		t.Fatalf("keyboard retry: reads=%d status=%d clipboard=%q", reads, status.Peek(), tt.Clipboard())
	}
	if rem, ok := tt.NextTimer(); !ok || rem <= duration-50*time.Millisecond || rem > duration {
		t.Fatalf("NextTimer() = (%v, %t), want within (%v, %v]", rem, ok, duration-50*time.Millisecond, duration)
	}
	// Tester.Advance adds one 16ms Frame at the end; stay well before the deadline.
	tt.Advance(duration - 50*time.Millisecond)
	if status.Peek() != Succeeded {
		t.Fatal("success feedback expired before the deadline")
	}
	tt.Advance(50 * time.Millisecond)
	if status.Peek() != Idle || reads != 2 {
		t.Fatalf("expired receipt: status=%d reads=%d", status.Peek(), reads)
	}
	if len(tt.Untracked()) != 0 || len(tt.OwnedWrites()) != 0 || len(tt.StaticEffects()) != 0 {
		t.Fatalf("reactivity issues: untracked=%v ownedWrites=%v static=%v",
			tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestBindZeroDurationReturnsIdleImmediately(t *testing.T) {
	ui.TakeTurn(t)
	var status ui.Reader[Status]
	var copied []string
	reads := 0
	tt := ui.NewTester(func() {
		b := ui.Button("Copy")
		status = Bind(b, func() string {
			reads++
			return "instant"
		}, Options[struct{}]{
			Duration: 0,
			OnCopied: func(v string) { copied = append(copied, v) },
		})
	}, 160, 60)
	t.Cleanup(tt.Close)

	if err := tt.Click("Copy"); err != nil {
		t.Fatal(err)
	}
	if status.Peek() != Idle || reads != 1 || len(copied) != 1 || copied[0] != "instant" {
		t.Fatalf("zero duration: status=%d reads=%d copied=%v", status.Peek(), reads, copied)
	}
	if tt.Timers() != 0 {
		t.Fatalf("zero duration left %d timers", tt.Timers())
	}

	tt.FailClipboard(errors.New("refused"))
	if err := tt.Click("Copy"); err != nil {
		t.Fatal(err)
	}
	if status.Peek() != Idle || reads != 2 || len(copied) != 1 || tt.Timers() != 0 {
		t.Fatalf("zero duration failure: status=%d reads=%d copied=%v timers=%d", status.Peek(), reads, copied, tt.Timers())
	}

	tt.FailClipboard(nil)
	if err := tt.Click("Copy"); err != nil {
		t.Fatal(err)
	}
	if status.Peek() != Idle || reads != 3 || len(copied) != 2 || copied[1] != "instant" || tt.Timers() != 0 {
		t.Fatalf("zero duration retry: status=%d reads=%d copied=%v timers=%d", status.Peek(), reads, copied, tt.Timers())
	}
	if len(tt.Untracked()) != 0 || len(tt.OwnedWrites()) != 0 || len(tt.StaticEffects()) != 0 {
		t.Fatalf("reactivity issues: untracked=%v ownedWrites=%v static=%v",
			tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestBindFirstAsyncValueRetiresEarlierWrite(t *testing.T) {
	for _, order := range []string{"source-first", "receipt-first"} {
		t.Run(order, func(t *testing.T) {
			ui.TakeTurn(t)
			synctest.Test(t, func(t *testing.T) {
				ready := make(chan struct{})
				var source *ui.Async[string]
				var status ui.Reader[Status]
				var copied []string
				tt := ui.NewTester(func() {
					source = ui.NewAsync(nil, func(ctx context.Context, _ int) (string, error) {
						select {
						case <-ready:
							return "loaded", nil
						case <-ctx.Done():
							return "", ctx.Err()
						}
					})
					status = Bind(ui.Button("Copy"), source.Peek, Options[string]{
						Source: source, Duration: time.Second,
						OnCopied: func(s string) { copied = append(copied, s) },
					})
				}, 160, 60)
				defer tt.Close()
				if err := tt.Focus("Copy"); err != nil {
					t.Fatal(err)
				}
				tt.SetClipboard("previous")
				if order == "source-first" {
					// Queue the result before the receipt. Key dispatches the
					// activation before its frame drains either posted callback.
					close(ready)
					synctest.Wait()
				}
				tt.Key(0, ui.KeyEnter)
				if got := tt.Clipboard(); got != "" {
					t.Fatalf("write before the first value copied %q, want an empty string", got)
				}
				wantCalls := 0
				if order == "receipt-first" {
					if status.Peek() != Succeeded || len(copied) != 1 || copied[0] != "" {
						t.Fatalf("empty write: status=%v copied=%q", status.Peek(), copied)
					}
					wantCalls = 1
					close(ready)
					synctest.Wait()
					tt.Frame()
				}
				if source.Peek() != "loaded" || status.Peek() != Idle || len(copied) != wantCalls || tt.Timers() != 0 {
					t.Fatalf("first publication: source=%q status=%v copied=%q timers=%d", source.Peek(), status.Peek(), copied, tt.Timers())
				}
				tt.Key(0, ui.KeyEnter)
				if status.Peek() != Succeeded || tt.Clipboard() != "loaded" || len(copied) != wantCalls+1 || copied[wantCalls] != "loaded" {
					t.Fatalf("retry: status=%v clipboard=%q copied=%q", status.Peek(), tt.Clipboard(), copied)
				}
			})
		})
	}
}

func TestBindRetiresPendingReceipt(t *testing.T) {
	ui.TakeTurn(t)
	for _, action := range []string{"change source", "unmount"} {
		t.Run(action, func(t *testing.T) {
			source := ui.NewSignal(1)
			shown := ui.NewSignal(true)
			var status ui.Reader[Status]
			var replaced bool
			tt := ui.NewTester(func() {
				ui.Show(shown, func() {
					b := ui.Button("Copy")
					status = Bind(b, func() string { return "same text" }, Options[int]{
						Source:   source,
						Duration: time.Second,
					})
					ui.Watch(status.Get, func(next, _ Status) {
						if next == Pending && !replaced {
							replaced = true
							if action == "unmount" {
								shown.Set(false)
							} else {
								source.Set(source.Peek() + 1)
							}
						}
					})
				})
			}, 160, 60)
			defer tt.Close()

			tt.FailClipboard(errors.New("write refused"))
			if err := tt.Click("Copy"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			shown.Set(true)
			tt.Frame()
			if !replaced || status.Peek() != Idle {
				t.Fatalf("old receipt after %s: saw pending=%t status=%d", action, replaced, status.Peek())
			}
			tt.FailClipboard(nil)
			if err := tt.Click("Copy"); err != nil {
				t.Fatal(err)
			}
			if status.Peek() != Succeeded {
				t.Fatalf("new source receipt = %d, want Succeeded", status.Peek())
			}
			if len(tt.Untracked()) != 0 || len(tt.OwnedWrites()) != 0 || len(tt.StaticEffects()) != 0 {
				t.Fatalf("reactivity issues: untracked=%v ownedWrites=%v static=%v",
					tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
			}
		})
	}
}

func TestBindNotifyReceiptAndStaleRetirement(t *testing.T) {
	ui.TakeTurn(t)
	for _, retireMode := range []string{"none", "change source", "unmount"} {
		t.Run(retireMode, func(t *testing.T) {
			source := ui.NewSignal(1)
			shown := ui.NewSignal(true)
			var status ui.Reader[Status]
			var copied []string
			var retired bool
			tt := ui.NewTester(func() {
				ui.Show(shown, func() {
					b := ui.Button("Copy")
					status = Bind(b, func() string {
						if source.Peek() != 1 {
							return "payload-b"
						}
						return "payload-a"
					}, Options[int]{
						Source:   source,
						Duration: time.Second,
						OnCopied: func(v string) {
							copied = append(copied, v)
						},
					})
					if retireMode != "none" {
						ui.Watch(status.Get, func(next, _ Status) {
							if next == Pending && !retired {
								retired = true
								if retireMode == "unmount" {
									shown.Set(false)
								} else {
									source.Set(source.Peek() + 1)
								}
							}
						})
					}
				})
			}, 160, 60)
			defer tt.Close()

			if retireMode == "none" {
				// Refused platform write must NOT invoke OnCopied.
				tt.FailClipboard(errors.New("refused"))
				if err := tt.Click("Copy"); err != nil {
					t.Fatal(err)
				}
				if status.Peek() != Failed || len(copied) != 0 {
					t.Fatalf("refused write: status=%d copied=%v, want Failed and 0 notifications", status.Peek(), copied)
				}
				// Retry after clearing failure invokes OnCopied exactly once.
				tt.FailClipboard(nil)
				if err := tt.Click("Copy"); err != nil {
					t.Fatal(err)
				}
				if status.Peek() != Succeeded || len(copied) != 1 || copied[0] != "payload-a" {
					t.Fatalf("retry success: status=%d copied=%v, want Succeeded and [payload-a]", status.Peek(), copied)
				}
				return
			}

			// When retired mid-pending by source swap or unmount, OnCopied must never fire for the stale attempt.
			if err := tt.Click("Copy"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			shown.Set(true)
			tt.Frame()
			if !retired || len(copied) != 0 {
				t.Fatalf("stale attempt after %s: retired=%v copied=%v, want 0 notifications", retireMode, retired, copied)
			}
		})
	}
}

func TestBindPendingPreservesCallerDisable(t *testing.T) {
	ui.TakeTurn(t)
	for _, outcome := range []string{"success", "failure", "retired"} {
		t.Run(outcome, func(t *testing.T) {
			source := ui.NewSignal("first")
			var b ui.Element
			var status ui.Reader[Status]
			locked := false
			var copied []string
			tt := ui.NewTester(func() {
				b = ui.Button("Copy")
				status = Bind(b, source.Peek, Options[string]{
					Source: source, Duration: time.Second,
					OnCopied: func(s string) { copied = append(copied, s) },
				})
				ui.Watch(status.Get, func(next, _ Status) {
					if next == Pending && !locked {
						locked = true
						b.Disabled(true)
						if outcome == "retired" {
							source.Set("second")
						}
					}
				})
			}, 180, 80)
			defer tt.Close()
			want := Succeeded
			switch outcome {
			case "failure":
				tt.FailClipboard(errors.New("refused"))
				want = Failed
			case "retired":
				want = Idle
			}
			if err := tt.Focus("Copy"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEnter)
			if !locked || status.Peek() != want || (want == Succeeded && len(copied) != 1) || (want != Succeeded && len(copied) != 0) {
				t.Fatalf("locked=%t status=%v want %v, copied=%v", locked, status.Peek(), want, copied)
			}
			tt.FailClipboard(nil)
			tt.SetClipboard("untouched")
			_ = tt.Click("Copy")
			info, ok := tt.AccessByRole(ui.RoleButton, "Copy")
			if !ok || !info.Disabled || tt.Focused("Copy") || tt.Clipboard() != "untouched" {
				t.Fatalf("caller lock lost: disabled=%t focus=%t clipboard=%q", info.Disabled, tt.Focused("Copy"), tt.Clipboard())
			}
			b.Disabled(false)
			if err := tt.Focus("Copy"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEnter)
			if !tt.Focused("Copy") || tt.Clipboard() != source.Peek() || status.Peek() != Succeeded {
				t.Fatalf("retry failed: focus=%t clipboard=%q status=%v", tt.Focused("Copy"), tt.Clipboard(), status.Peek())
			}
			source.Set("other")
			if tt.Timers() != 0 || status.Peek() != Idle {
				t.Fatalf("retirement: timers=%d status=%v", tt.Timers(), status.Peek())
			}
			if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects())+len(tt.StoreWrites()) != 0 {
				t.Fatalf("reactivity issues: %v %v %v %v", tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(), tt.StoreWrites())
			}
		})
	}
}

func TestBindLeavesNewFocusOwnerAlone(t *testing.T) {
	for _, when := range []string{"pending", "copied"} {
		for _, kind := range []string{"button", "read-only", "selectable"} {
			t.Run(when+"/"+kind, func(t *testing.T) {
				ui.TakeTurn(t)
				var other ui.Element
				var status ui.Reader[Status]
				var transferred bool
				move := func() {
					other.Focus()
					transferred = other.Focused()
				}
				tt := ui.NewTester(func() {
					ui.Column().Children(func() {
						switch kind {
						case "button":
							other = ui.Button("Next")
						case "read-only":
							other = ui.TextInput(ui.NewSignal("draft")).ReadOnly(true).Element
						case "selectable":
							other = ui.Text("Select this").Selectable()
						}
						status = Bind(ui.Button("Copy"), func() string { return "text" }, Options[int]{
							Duration: time.Second,
							OnCopied: func(string) {
								if when == "copied" {
									move()
								}
							},
						})
						ui.Watch(status.Get, func(s, _ Status) {
							if when == "pending" && s == Pending {
								move()
							}
						})
					})
				}, 240, 120)
				defer tt.Close()
				if err := tt.Focus("Copy"); err != nil {
					t.Fatal(err)
				}
				tt.Key(0, ui.KeyEnter)
				if !transferred || !other.Focused() || status.Peek() != Succeeded {
					t.Fatalf("target received focus=%t, kept=%t, copy focused=%t, receipt=%v", transferred, other.Focused(), tt.Focused("Copy"), status.Peek())
				}
				if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects())+len(tt.StoreWrites()) != 0 {
					t.Fatalf("reactivity issues: %v %v %v %v", tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(), tt.StoreWrites())
				}
			})
		}
	}
}

func TestBindRejectsSecondaryHijackAndMidPressDisableResurrection(t *testing.T) {
	ui.TakeTurn(t)
	ancDis := ui.NewSignal(false)
	var other, copyBtn ui.Element
	reads := 0
	var status ui.Reader[Status]

	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			other = ui.Button("Other")
			ui.Column().KeepFocus().Disabled(ancDis).Children(func() {
				copyBtn = ui.Button("Copy")
				status = Bind(copyBtn, func() string {
					reads++
					return "copied-payload"
				}, Options[struct{}]{Duration: time.Second})
			})
		})
	}, 240, 140)
	defer tt.Close()

	tt.SetClipboard("initial")
	pOther := other.Bounds().Center()
	pCopy := copyBtn.Bounds().Center()

	for _, secBtn := range []int{1, 2} {
		tt.Press(pOther, 0)
		tt.PressButton(pCopy, secBtn, 0)
		tt.Release(pCopy)
		tt.ReleaseButton(pCopy, secBtn)
		if reads != 0 || status.Peek() != Idle || tt.Clipboard() != "initial" {
			t.Fatalf("button=%d hijack triggered copy: reads=%d status=%v clip=%q", secBtn, reads, status.Peek(), tt.Clipboard())
		}
	}

	tt.Press(pCopy, 0)
	ancDis.Set(true)
	tt.Frame()
	ancDis.Set(false)
	tt.Frame()
	tt.Release(pCopy)
	if reads != 0 || status.Peek() != Idle || tt.Clipboard() != "initial" {
		t.Fatalf("mid-press disable/re-enable resurrected copy: reads=%d status=%v clip=%q", reads, status.Peek(), tt.Clipboard())
	}

	tt.ClickAt(pCopy)
	if reads != 1 || status.Peek() != Succeeded || tt.Clipboard() != "copied-payload" {
		t.Fatalf("normal click after blocked attempts failed: reads=%d status=%v clip=%q", reads, status.Peek(), tt.Clipboard())
	}
	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects())+len(tt.StoreWrites()) != 0 {
		t.Fatalf("reactivity issues: %v %v %v %v", tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(), tt.StoreWrites())
	}
}

func TestBindRejectsSyncDisableOnFocusAndMidPressIgnoreInput(t *testing.T) {
	ui.TakeTurn(t)
	ancDis := ui.NewSignal(false)
	ignore := ui.NewSignal(false)
	disableOnFocus := true
	reads := 0
	var copyBtn ui.Element
	var status ui.Reader[Status]

	tt := ui.NewTester(func() {
		ui.Column().Disabled(ancDis).IgnoreInput(ignore).Children(func() {
			copyBtn = ui.Button("Copy")
			copyBtn.OnFocus(func(focused bool) {
				if focused && disableOnFocus {
					ancDis.Set(true)
				}
			})
			status = Bind(copyBtn, func() string {
				reads++
				return "payload"
			}, Options[struct{}]{Duration: time.Second})
		})
	}, 240, 120)
	defer tt.Close()

	tt.SetClipboard("initial")
	pt := copyBtn.Bounds().Center()

	// 1. Synchronous ancestor disable during OnFocus(true) on press must not copy after re-enable.
	tt.Press(pt, 0)
	disableOnFocus = false
	ancDis.Set(false)
	tt.Release(pt)
	if reads != 0 || status.Peek() != Idle || tt.Clipboard() != "initial" {
		t.Fatalf("sync-disable on focus triggered copy: reads=%d status=%v clip=%q", reads, status.Peek(), tt.Clipboard())
	}

	// 2. Mid-press IgnoreInput(true) with frame and with Flush-only must not copy.
	for _, framed := range []bool{true, false} {
		tt.Press(pt, 0)
		ignore.Set(true)
		if framed {
			tt.Frame()
		} else {
			ui.Flush()
		}
		tt.Release(pt)
		if reads != 0 || status.Peek() != Idle || tt.Clipboard() != "initial" {
			t.Fatalf("framed=%t mid-press IgnoreInput(true) triggered copy: reads=%d status=%v", framed, reads, status.Peek())
		}
		ignore.Set(false)
		tt.Frame()
	}

	// 3. Normal click after recovery succeeds.
	tt.ClickAt(pt)
	if reads != 1 || status.Peek() != Succeeded || tt.Clipboard() != "payload" {
		t.Fatalf("normal click after recovery failed: reads=%d status=%v clip=%q", reads, status.Peek(), tt.Clipboard())
	}
}

func TestBindChainedOnKeyEnterUnmountAndSourceSwitch(t *testing.T) {
	t.Run("unmount in chained OnKey blocks Enter shortcut copy", func(t *testing.T) {
		ui.TakeTurn(t)
		show := ui.NewSignal(true)
		reads := 0
		var copyBtn ui.Element
		var status ui.Reader[Status]

		tt := ui.NewTester(func() {
			ui.Show(show, func() {
				copyBtn = ui.Button("Copy")
				status = Bind(copyBtn, func() string {
					reads++
					return "stale-payload"
				}, Options[struct{}]{Duration: time.Second})
				// Registered after Bind so MyGo runs it before Bind's OnShortcut(KeyEnter)
				// inside the same batched e.handle(x.onKey) call.
				copyBtn.OnKey(func(ev ui.KeyEvent) bool {
					if ev.Key == ui.KeyEnter {
						show.Set(false)
					}
					return false
				})
			})
		}, 160, 60)
		defer tt.Close()

		tt.SetClipboard("previous")
		if err := tt.Focus("Copy"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEnter)
		if reads != 0 || status.Peek() != Idle || tt.Clipboard() != "previous" {
			t.Fatalf("chained OnKey unmount still copied: reads=%d status=%v clip=%q", reads, status.Peek(), tt.Clipboard())
		}
	})

	t.Run("source switch in chained OnKey retires prior receipt before Enter copy", func(t *testing.T) {
		ui.TakeTurn(t)
		source := ui.NewSignal("doc-a")
		var copyBtn ui.Element
		var status ui.Reader[Status]

		tt := ui.NewTester(func() {
			copyBtn = ui.Button("Copy")
			status = Bind(copyBtn, func() string {
				return "payload:" + source.Peek()
			}, Options[string]{
				Source:   source,
				Duration: time.Second,
			})
			copyBtn.OnKey(func(ev ui.KeyEvent) bool {
				if ev.Key == ui.KeyEnter && source.Peek() == "doc-a" {
					source.Set("doc-b")
				}
				return false
			})
		}, 160, 60)
		defer tt.Close()

		if err := tt.Focus("Copy"); err != nil {
			t.Fatal(err)
		}
		// Enter switches source doc-a -> doc-b in the same batch before Bind's Enter shortcut runs.
		// Flushing before starting ensures the source watcher retires before the new copy starts,
		// so the new doc-b receipt stays Succeeded instead of being cleared on batch exit.
		tt.Key(0, ui.KeyEnter)
		if got := tt.Clipboard(); got != "payload:doc-b" {
			t.Fatalf("clipboard = %q, want %q", got, "payload:doc-b")
		}
		if status.Peek() != Succeeded {
			t.Fatalf("status after chained source-switch Enter = %v, want Succeeded", status.Peek())
		}
	})
}

func TestCopyWindowTransitions(t *testing.T) {
	for _, hidden := range []bool{false, true} {
		for _, input := range []string{"click", "enter", "space"} {
			name := "inactive"
			if hidden {
				name = "hidden"
			}
			t.Run(name+"/"+input, func(t *testing.T) {
				ui.TakeTurn(t)
				copies := 0
				var status ui.Reader[Status]
				tt := ui.NewTester(func() {
					status = Bind(ui.Button("Copy"), func() string { return "new" }, Options[struct{}]{Duration: time.Second, OnCopied: func(string) { copies++ }})
				}, 180, 60)
				defer tt.Close()
				if err := tt.Focus("Copy"); err != nil {
					t.Fatal(err)
				}
				tt.SetClipboard("prior")
				info, _ := tt.AccessByRole(ui.RoleButton, "Copy")
				p := info.Bounds.Center()
				transition := func(off bool) {
					if hidden {
						tt.SetWindowHidden(off)
					} else {
						// WindowActive only changes the accent. Losing input cancels a held press.
						if input != "enter" {
							tt.SetFocused(!off)
						}
						tt.SetWindowActive(!off)
					}
					tt.Frame()
				}
				switch input {
				case "click":
					tt.Press(p, 0)
				case "space":
					tt.KeyPress(0, ui.KeySpace)
				}
				transition(true)
				if input == "enter" {
					tt.Key(0, ui.KeyEnter)
				}
				transition(false)
				switch input {
				case "click":
					tt.Release(p)
				case "space":
					tt.KeyRelease(0, ui.KeySpace)
				}
				if copies != 0 || tt.Clipboard() != "prior" || status.Peek() != Idle {
					t.Fatal("copy crossed window loss")
				}
				if !tt.Focused("Copy") {
					t.Fatal("window change removed focus")
				}
				switch input {
				case "click":
					if err := tt.Click("Copy"); err != nil {
						t.Fatal(err)
					}
				case "space":
					tt.Key(0, ui.KeySpace)
				case "enter":
					tt.Key(0, ui.KeyEnter)
				}
				if copies != 1 || status.Peek() != Succeeded || tt.Clipboard() != "new" {
					t.Fatal("fresh activation did not copy exactly once")
				}
				transition(true)
				transition(false)
				if status.Peek() != Succeeded {
					t.Fatal("window change lost the receipt")
				}
			})
		}
	}
}

func TestCopyClickInInactiveWindow(t *testing.T) {
	ui.TakeTurn(t)
	copies := 0
	tt := ui.NewTester(func() {
		Bind(ui.Button("Copy"), func() string { return "new" }, Options[struct{}]{OnCopied: func(string) { copies++ }})
	}, 180, 60)
	defer tt.Close()
	tt.SetWindowActive(false)
	if err := tt.Click("Copy"); err != nil {
		t.Fatal(err)
	}
	if copies != 1 || tt.Clipboard() != "new" {
		t.Errorf("inactive click copied %d times", copies)
	}
	btn, ok := tt.AccessByRole(ui.RoleButton, "Copy")
	if !ok {
		t.Fatal("missing copy button")
	}
	p := btn.Bounds.Center()
	tt.Press(p, 0)
	tt.SetWindowActive(true)
	tt.Release(p)
	if copies != 2 {
		t.Errorf("got %d total copies after activating click", copies)
	}
}
