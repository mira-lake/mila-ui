package clipboard

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

func TestBindExternalLockSkipsTabAndPreservesCallerTabStop(t *testing.T) {
	t.Run("disabled skips Tab and restores on unlock", func(t *testing.T) {
		ui.TakeTurn(t)
		locked := ui.NewSignal(true)
		var first, copyBtn, third ui.Element
		tt := ui.NewTester(func() {
			ui.Row().Children(func() {
				first = ui.Button("First")
				copyBtn = ui.Button("Copy").KeepFocus()
				Bind(copyBtn, func() string { return "payload" }, Options[struct{}]{
					Disabled: readers.FlagOf(locked.Get),
				})
				third = ui.Button("Third")
			})
		}, 240, 60)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		first.Focus()
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if !third.Focused() || copyBtn.Focused() {
			t.Fatalf("locked Tab: first=%v copy=%v third=%v (want third focused)",
				first.Focused(), copyBtn.Focused(), third.Focused())
		}

		// Unlocking restores Tab reachability for a button that was disabled by Bind.
		locked.Set(false)
		tt.Frame()
		first.Focus()
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if !copyBtn.Focused() {
			t.Fatalf("unlocked Tab: first=%v copy=%v third=%v (want copy focused)",
				first.Focused(), copyBtn.Focused(), third.Focused())
		}
	})

	t.Run("busy skips Tab without dropping focus", func(t *testing.T) {
		ui.TakeTurn(t)
		busy := ui.NewSignal(false)
		var first, copyBtn, third ui.Element
		tt := ui.NewTester(func() {
			ui.Row().Children(func() {
				first = ui.Button("First")
				copyBtn = ui.Button("Copy")
				Bind(copyBtn, func() string { return "payload" }, Options[struct{}]{
					Busy: busy.Get,
				})
				third = ui.Button("Third")
			})
		}, 240, 60)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		busy.Set(true)
		tt.Frame()
		first.Focus()
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if !third.Focused() || copyBtn.Focused() {
			t.Fatalf("busy Tab: first=%v copy=%v third=%v (want third focused)",
				first.Focused(), copyBtn.Focused(), third.Focused())
		}
	})

	t.Run("caller TabStop(false) is preserved when external lock stays inactive", func(t *testing.T) {
		ui.TakeTurn(t)
		locked := ui.NewSignal(false)
		var first, copyBtn, third ui.Element
		tt := ui.NewTester(func() {
			ui.Row().Children(func() {
				first = ui.Button("First")
				copyBtn = ui.Button("Copy").TabStop(false)
				Bind(copyBtn, func() string { return "payload" }, Options[struct{}]{
					Disabled: locked,
				})
				third = ui.Button("Third")
			})
		}, 240, 60)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		first.Focus()
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if !third.Focused() || copyBtn.Focused() {
			t.Fatalf("caller TabStop(false) overwritten: first=%v copy=%v third=%v",
				first.Focused(), copyBtn.Focused(), third.Focused())
		}
	})

	t.Run("dynamic TabStop policy updates and stays respected across lock cycles", func(t *testing.T) {
		ui.TakeTurn(t)
		locked := ui.NewSignal(false)
		allowTab := ui.NewSignal(true)
		var first, copyBtn, third ui.Element
		tt := ui.NewTester(func() {
			ui.Row().Children(func() {
				first = ui.Button("First")
				copyBtn = ui.Button("Copy")
				Bind(copyBtn, func() string { return "payload" }, Options[struct{}]{
					Disabled: locked,
					TabStop:  allowTab.Get,
				})
				third = ui.Button("Third")
			})
		}, 240, 60)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		tabFromFirst := func() bool {
			first.Focus()
			tt.Frame()
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			return copyBtn.Focused()
		}

		if !tabFromFirst() {
			t.Fatal("expected Tab to stop on Copy when unlocked and allowTab=true")
		}
		allowTab.Set(false)
		tt.Frame()
		if tabFromFirst() || !third.Focused() {
			t.Fatalf("dynamic TabStop(false) did not skip Copy: copy=%v third=%v", copyBtn.Focused(), third.Focused())
		}
		allowTab.Set(true)
		tt.Frame()
		if !tabFromFirst() {
			t.Fatal("dynamic TabStop(true) did not restore Copy")
		}

		// Policy flipped false while externally locked must remain false after unlock.
		locked.Set(true)
		tt.Frame()
		allowTab.Set(false)
		tt.Frame()
		locked.Set(false)
		tt.Frame()
		if tabFromFirst() || !third.Focused() {
			t.Fatalf("unlock overrode policy flipped during lock: copy=%v third=%v", copyBtn.Focused(), third.Focused())
		}
	})

	t.Run("external lock blurs focused button while pending write retains focus", func(t *testing.T) {
		ui.TakeTurn(t)
		locked := ui.NewSignal(false)
		var copyBtn ui.Element
		var status ui.Reader[Status]
		tt := ui.NewTester(func() {
			copyBtn = ui.Button("Copy")
			status = Bind(copyBtn, func() string { return "payload" }, Options[struct{}]{
				Disabled: locked,
			})
		}, 200, 60)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		copyBtn.Focus()
		tt.Frame()
		if !copyBtn.Focused() {
			t.Fatal("Copy did not take initial focus")
		}

		// Keyboard activation completes cleanly and retains keyboard focus.
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if !copyBtn.Focused() || status.Peek() != Idle {
			t.Fatalf("after keyboard write: focused=%v status=%v", copyBtn.Focused(), status.Peek())
		}

		// External lock must blur the focused button.
		locked.Set(true)
		tt.Frame()
		tt.Frame()
		if copyBtn.Focused() {
			t.Fatal("external lock did not blur focused copy button")
		}
	})
}
