package button_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
)

func TestReceiptStrokeFeedback(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		mounted := ui.NewSignal(true)
		copies := 0
		h := testkit.New(t, func() {
			ui.Show(mounted, func() {
				button.CopyButton("Copy", "payload", button.CopyButtonOptions{Style: button.Style{IconOnly: true}, FeedbackDuration: time.Second, OnCopied: func(string) { copies++ }})
			})
		}, testkit.WithSize(180, 90), testkit.WithReduceMotion(reduce))
		h.SettleFrames(4)
		h.MustFocus("Copy")
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(2)
		mid := h.Image()
		h.SettleFrames(25)
		if testkit.ImagesEqual(mid, h.Image()) != reduce {
			t.Fatalf("receipt progress, reduced=%t", reduce)
		}
		done := h.Image()
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(2)
		again := h.Image()
		h.SettleFrames(25)
		if copies != 2 || !testkit.ImagesEqual(done, h.Image()) || testkit.ImagesEqual(again, done) != reduce {
			t.Fatalf("receipt restart, reduced=%t copies=%d", reduce, copies)
		}
		h.Advance(time.Second)
		h.SettleFrames(30)
		if testkit.ImagesEqual(done, h.Image()) {
			t.Fatal("receipt did not retire")
		}
		h.AssertZeroIdleRepaints(100)
		h.Key(0, ui.KeyEnter)
		h.AssertCleanUnmount(mounted)
	}
}
