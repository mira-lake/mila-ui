package undobutton_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/undobutton"
)

func TestHeldEnterDoesNotCommitNextButton(t *testing.T) {
	var a, b undobutton.State
	var next ui.Element
	n := 0

	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			undobutton.Button(&a, "A", undobutton.Options{
				Duration: 300 * time.Millisecond,
				OnCommit: func(id uint64) {
					a.Complete(id, nil)
					next.Focus()
				},
			})
			next = undobutton.Button(&b, "B", undobutton.Options{
				OnCommit: func(uint64) { n++ },
			})
		})
	})

	h.Key(0, ui.KeyTab)
	h.KeyPress(0, ui.KeyEnter)
	h.Advance(500 * time.Millisecond)
	if a.Phase() != undobutton.Succeeded ||
		!next.Focused() || b.Phase() != undobutton.Idle {
		t.Fatal("first button did not commit and hand focus to the second")
	}

	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	h.Advance(3 * time.Second)

	if n != 0 {
		t.Fatalf("B commits=%d", n)
	}
}

func TestHeldCancelDoesNotRestartCountdown(t *testing.T) {
	var st undobutton.State
	calls := 0

	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Button("before")
			undobutton.Button(&st, "Archive", undobutton.Options{
				OnCommit: func(uint64) { calls++ },
			})
			ui.Button("after")
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))

	h.Key(0, ui.KeyTab)
	if !h.Focused("before") {
		t.Fatal("expected focus on before")
	}
	h.Key(0, ui.KeyTab)

	h.Key(0, ui.KeyEnter)
	h.KeyPress(0, ui.KeyEnter)
	if st.Phase() != undobutton.Idle {
		t.Fatalf("expected Idle after cancel press, got %v", st.Phase())
	}
	h.Advance(500 * time.Millisecond)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	h.Advance(3 * time.Second)

	if calls != 0 {
		t.Fatalf("cancelled undo button re-armed and committed %d time(s)", calls)
	}
}
