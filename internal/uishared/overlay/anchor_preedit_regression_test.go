package overlay

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
)

func TestAnchorSlotSynchronousRebindKeepsOverlayOpen(t *testing.T) {
	t.Run("DynamicOn replacement", func(t *testing.T) {
		ui.TakeTurn(t)
		rev := ui.NewSignal(0)
		open := ui.NewSignal(true)
		discards := 0
		slot := NewAnchorSlot()

		tt := ui.NewTester(func() {
			WatchAnchorWith(ui.Element{}, WatchAnchorOptions{
				Source:  slot,
				Open:    open,
				Discard: func() { discards++ },
			})
			ui.Column().Style(s.Padding(8)).Children(func() {
				ui.DynamicOn(rev.Get, func(int) {
					btn := ui.Button("Anchor").Style(s.Width(64), s.Height(24))
					slot.Bind(btn)
				})
			})
		}, 200, 100)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		tt.Frame()
		tt.Frame()
		if !open.Peek() || discards != 0 || !slot.Peek().Valid() {
			t.Fatalf("initial state: open=%v discards=%d valid=%v", open.Peek(), discards, slot.Peek().Valid())
		}

		rev.Set(1)
		tt.Frame()
		tt.Frame()
		if !open.Peek() || discards != 0 || !slot.Peek().Valid() {
			t.Fatalf("after DynamicOn rebind: open=%v discards=%d valid=%v", open.Peek(), discards, slot.Peek().Valid())
		}
	})

	t.Run("Show branch swap and true unmount", func(t *testing.T) {
		ui.TakeTurn(t)
		branch := ui.NewSignal(true)
		mounted := ui.NewSignal(true)
		open := ui.NewSignal(true)
		discards := 0
		slot := NewAnchorSlot()

		tt := ui.NewTester(func() {
			WatchAnchorWith(ui.Element{}, WatchAnchorOptions{
				Source:  slot,
				Open:    open,
				Discard: func() { discards++ },
			})
			ui.Column().Style(s.Padding(8)).Children(func() {
				ui.Show(mounted, func() {
					ui.Show(branch, func() {
						slot.Bind(ui.Button("A").Style(s.Width(64), s.Height(24)))
					}, func() {
						slot.Bind(ui.Button("B").Style(s.Width(64), s.Height(24)))
					})
				})
			})
		}, 200, 100)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		tt.Frame()
		tt.Frame()
		if !open.Peek() || discards != 0 || !slot.Peek().Valid() {
			t.Fatalf("initial state: open=%v discards=%d valid=%v", open.Peek(), discards, slot.Peek().Valid())
		}

		branch.Set(false)
		tt.Frame()
		tt.Frame()
		if !open.Peek() || discards != 0 || !slot.Peek().Valid() {
			t.Fatalf("after Show branch swap: open=%v discards=%d valid=%v", open.Peek(), discards, slot.Peek().Valid())
		}

		// True unmount must still retire the overlay and clear the slot.
		mounted.Set(false)
		tt.Frame()
		tt.Frame()
		if open.Peek() || discards != 1 || slot.Peek().Valid() {
			t.Fatalf("after true unmount: open=%v discards=%d valid=%v", open.Peek(), discards, slot.Peek().Valid())
		}
	})
}

func TestCancelPreeditTypedNilReadOnlyAndNilContext(t *testing.T) {
	t.Run("typed-nil readOnly does not panic", func(t *testing.T) {
		ui.TakeTurn(t)
		val := ui.NewSignal("")
		var ed *ui.TextInputElement
		var ctx *ui.Context
		tt := ui.NewTester(func() {
			ctx = ui.Current()
			ed = ui.TextInput(val)
			ed.Label("Field")
		}, 160, 60)
		t.Cleanup(tt.Close)

		ed.Focus()
		tt.Frame()
		tt.Compose("ni", 2)
		tt.Frame()

		var typedNil *ui.Signal[bool]
		if !CancelPreedit(ctx, ed, typedNil) {
			t.Fatal("expected CancelPreedit to cancel active composition")
		}
		tt.Frame()
		tt.Frame()
	})

	t.Run("nil context falls back to current window context cleanly", func(t *testing.T) {
		ui.TakeTurn(t)
		val := ui.NewSignal("")
		trigger := ui.NewSignal(false)
		var ed *ui.TextInputElement
		var cancelled bool
		tt := ui.NewTester(func() {
			ed = ui.TextInput(val)
			ed.Label("Field")
			ui.Watch(trigger.Get, func(on, _ bool) {
				if on {
					cancelled = CancelPreedit(nil, ed, nil)
				}
			})
		}, 160, 60)
		t.Cleanup(tt.Close)

		ed.Focus()
		tt.Frame()
		tt.Compose("ni", 2)
		tt.Frame()
		trigger.Set(true)
		tt.Frame()
		tt.Frame()
		if !cancelled {
			t.Fatal("expected CancelPreedit(nil, ...) inside window context to cancel preedit")
		}
	})

	t.Run("nil context outside window returns false safely", func(t *testing.T) {
		ui.TakeTurn(t)
		val := ui.NewSignal("")
		var ed *ui.TextInputElement
		tt := ui.NewTester(func() {
			ed = ui.TextInput(val)
			ed.Label("Field")
		}, 160, 60)
		t.Cleanup(tt.Close)

		ed.Focus()
		tt.Frame()
		tt.Compose("ni", 2)
		tt.Frame()
		if CancelPreedit(nil, ed, nil) {
			t.Fatal("expected CancelPreedit(nil, ...) outside window context to return false")
		}
	})
}

func TestAnchoredVerticalRoomNonFiniteInputs(t *testing.T) {
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))

	for _, tc := range []struct {
		name   string
		height float32
		anchor ui.Rect
	}{
		{"NaN viewport with anchor", nan, ui.Rect{Y: 40, W: 80, H: 20}},
		{"NaN viewport without anchor", nan, ui.Rect{}},
		{"+Inf viewport with anchor", posInf, ui.Rect{Y: 40, W: 80, H: 20}},
		{"-Inf viewport with anchor", negInf, ui.Rect{Y: 40, W: 80, H: 20}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := AnchoredVerticalRoom(tc.height, tc.anchor, PreferBelow, 240, 12, 6)
			if math.IsNaN(float64(got)) || math.IsInf(float64(got), 0) || got < 0 {
				t.Fatalf("AnchoredVerticalRoom(%v, %+v) = %v, want finite non-negative", tc.height, tc.anchor, got)
			}
			above, below := VerticalRoom(tc.height, tc.anchor, 12, 6)
			if math.IsNaN(float64(above)) || math.IsInf(float64(above), 0) ||
				math.IsNaN(float64(below)) || math.IsInf(float64(below), 0) {
				t.Fatalf("VerticalRoom(%v, %+v) = (%v, %v), want finite", tc.height, tc.anchor, above, below)
			}
		})
	}
}
