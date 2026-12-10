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

func TestBindWhenActivationAndReceipt(t *testing.T) {
	const content = "line one\n第二行"
	var status Status
	var reads int
	var allowed, disabled, sawPending bool
	duration := time.Second
	tt := ui.NewTester(func(c *ui.Context) {
		parent := ui.Column(c)
		parent.Children(func() {
			b := ui.Button(c, "Copy")
			status = BindWhen(c, b, 1, func() string {
				reads++
				return content
			}, duration, func() bool { return allowed })
			if status == Pending {
				sawPending = true
				if !b.IsDisabled() {
					t.Error("pending write left the button enabled")
				}
			}
		})
		parent.Disabled(disabled)
	}, 160, 60)
	click := func() {
		t.Helper()
		if err := tt.Click("Copy"); err != nil {
			t.Fatal(err)
		}
	}

	tt.SetClipboard("previous")
	click()
	allowed, disabled = true, true
	click()
	if reads != 0 || status != Idle || tt.Clipboard() != "previous" {
		t.Fatalf("blocked activation: reads=%d status=%d clipboard=%q", reads, status, tt.Clipboard())
	}
	disabled = false
	tt.Frame()
	tt.FailClipboard(errors.New("write refused"))
	click()
	if !sawPending || reads != 1 || status != Failed || tt.Clipboard() != "previous" {
		t.Fatalf("refused write: pending=%t reads=%d status=%d clipboard=%q", sawPending, reads, status, tt.Clipboard())
	}
	tt.FailClipboard(nil)
	tt.Key(0, ui.KeyEnter)
	if reads != 2 || status != Succeeded || tt.Clipboard() != content {
		t.Fatalf("keyboard retry: reads=%d status=%d clipboard=%q", reads, status, tt.Clipboard())
	}
	tt.Advance(duration - time.Millisecond)
	if status != Succeeded {
		t.Fatal("success feedback expired before the deadline")
	}
	tt.Advance(time.Millisecond)
	if status != Idle || reads != 2 {
		t.Fatalf("expired receipt: status=%d reads=%d", status, reads)
	}
	duration = 0
	click()
	if status != Idle || reads != 3 {
		t.Fatalf("zero feedback duration: status=%d reads=%d", status, reads)
	}
}

func TestBindRetiresPendingReceipt(t *testing.T) {
	for _, action := range []string{"change source", "unmount"} {
		t.Run(action, func(t *testing.T) {
			source, shown := 1, true
			var status Status
			var replaced bool
			tt := ui.NewTester(func(c *ui.Context) {
				if !shown {
					return
				}
				b := ui.Button(c.Key("copy"), "Copy")
				status = Bind(c, b, source, func() string { return "same text" }, time.Second)
				if status == Pending && !replaced {
					replaced = true
					if action == "unmount" {
						shown = false
					} else {
						source++
					}
				}
			}, 160, 60)
			tt.FailClipboard(errors.New("write refused"))
			if err := tt.Click("Copy"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			shown = true
			tt.Frame()
			if !replaced || status != Idle {
				t.Fatalf("old receipt after %s: saw pending=%t status=%d", action, replaced, status)
			}
			tt.FailClipboard(nil)
			if err := tt.Click("Copy"); err != nil {
				t.Fatal(err)
			}
			if status != Succeeded {
				t.Fatalf("new source receipt = %d, want success", status)
			}
		})
	}
}

func TestBindWhenNotifyReceiptAndStaleRetirement(t *testing.T) {
	for _, retireMode := range []string{"none", "change source", "unmount"} {
		t.Run(retireMode, func(t *testing.T) {
			source, shown := 1, true
			var status Status
			var copied []string
			var retired bool
			tt := ui.NewTester(func(c *ui.Context) {
				if !shown {
					return
				}
				b := ui.Button(c.Key("copy"), "Copy")
				val := "payload-a"
				if source != 1 {
					val = "payload-b"
				}
				status = BindWhenNotify(c, b, source, func() string { return val }, time.Second, nil, func(v string) {
					copied = append(copied, v)
				})
				if retireMode != "none" && status == Pending && !retired {
					retired = true
					if retireMode == "unmount" {
						shown = false
					} else {
						source++
					}
				}
			}, 160, 60)

			if retireMode == "none" {
				// Refused platform write must NOT invoke onCopied.
				tt.FailClipboard(errors.New("refused"))
				if err := tt.Click("Copy"); err != nil {
					t.Fatal(err)
				}
				if status != Failed || len(copied) != 0 {
					t.Fatalf("refused write: status=%d copied=%v, want Failed and 0 notifications", status, copied)
				}
				// Retry after clearing failure invokes onCopied exactly once.
				tt.FailClipboard(nil)
				if err := tt.Click("Copy"); err != nil {
					t.Fatal(err)
				}
				if status != Succeeded || len(copied) != 1 || copied[0] != "payload-a" {
					t.Fatalf("retry success: status=%d copied=%v, want Succeeded and [payload-a]", status, copied)
				}
				return
			}

			// When retired mid-pending by source swap or unmount, onCopied must never fire for the stale attempt.
			if err := tt.Click("Copy"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			shown = true
			tt.Frame()
			if !retired || len(copied) != 0 {
				t.Fatalf("stale attempt after %s: retired=%v copied=%v, want 0 notifications", retireMode, retired, copied)
			}
		})
	}
}
