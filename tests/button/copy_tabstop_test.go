package button_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
)

func TestCopyButtonNoTabStopPreservedAcrossBusyCycle(t *testing.T) {
	t.Run("NoTabStop true stays out of Tab order after Busy clears", func(t *testing.T) {
		busy := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Row().Children(func() {
				ui.Button("Before")
				button.CopyButton("Copy", "payload", button.CopyButtonOptions{
					Style: button.Style{Busy: busy.Get, NoTabStop: true},
				})
				ui.Button("After")
			})
		}, testkit.WithSize(360, 80))

		for _, state := range []bool{false, true, false} {
			busy.Set(state)
			h.Frame()
			h.MustFocus("Before")
			h.Key(0, ui.KeyTab)
			h.Frame()
			if !h.Focused("After") || h.Focused("Copy") {
				t.Fatalf("busy=%v: Tab stopped on Copy=%v After=%v (want After)",
					state, h.Focused("Copy"), h.Focused("After"))
			}
		}
	})

	t.Run("NoTabStop false skips Tab while Busy and restores after Busy clears", func(t *testing.T) {
		busy := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Row().Children(func() {
				ui.Button("Before")
				button.CopyButton("Copy", "payload", button.CopyButtonOptions{
					Style: button.Style{Busy: busy.Get},
				})
				ui.Button("After")
			})
		}, testkit.WithSize(360, 80))

		h.MustFocus("Before")
		h.Key(0, ui.KeyTab)
		h.Frame()
		if !h.Focused("Copy") {
			t.Fatal("initial idle Tab did not reach Copy")
		}

		busy.Set(true)
		h.Frame()
		h.MustFocus("Before")
		h.Key(0, ui.KeyTab)
		h.Frame()
		if !h.Focused("After") || h.Focused("Copy") {
			t.Fatalf("busy=true: Tab did not skip Copy (copy=%v after=%v)", h.Focused("Copy"), h.Focused("After"))
		}

		busy.Set(false)
		h.Frame()
		h.MustFocus("Before")
		h.Key(0, ui.KeyTab)
		h.Frame()
		if !h.Focused("Copy") {
			t.Fatalf("busy=false: Tab did not restore Copy (copy=%v after=%v)", h.Focused("Copy"), h.Focused("After"))
		}
	})
}
