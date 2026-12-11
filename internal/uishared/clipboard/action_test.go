package clipboard

import (
	"errors"
	"testing"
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

	tt := ui.NewTester(func() {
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
					sawDisabledWhilePending = true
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
	if len(tt.Untracked()) != 0 || len(tt.OwnedWrites()) != 0 || len(tt.StaticEffects()) != 0 {
		t.Fatalf("reactivity issues: untracked=%v ownedWrites=%v static=%v",
			tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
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
