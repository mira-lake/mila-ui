package handlepool_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

func newTester(t *testing.T, view func(), w, h float32) *ui.Tester {
	t.Helper()
	ui.TakeTurn(t)
	tt := ui.NewTester(view, w, h)
	t.Cleanup(func() {
		if got := tt.Untracked(); len(got) > 0 {
			t.Errorf("untracked signal reads: %v", got)
		}
		if got := tt.OwnedWrites(); len(got) > 0 {
			t.Errorf("owned signal writes: %v", got)
		}
		if got := tt.StaticEffects(); len(got) > 0 {
			t.Errorf("static effects: %v", got)
		}
		if got := tt.StoreWrites(); len(got) > 0 {
			t.Errorf("store writes: %v", got)
		}
		tt.Close()
	})
	return tt
}

func TestSlotReleaseCancelsPendingFocusAcrossReplacement(t *testing.T) {
	var slot handlepool.Slot
	showFirst := ui.NewSignal(true)

	tt := newTester(t, func() {
		ui.Column().Children(func() {
			ui.Show(showFirst, func() {
				slot.Bind(ui.Button("Prior control").Key("prior"))
				slot.RequestFocus()
				slot.Release()
			}, func() {
				slot.Bind(ui.Button("Next control").Key("next"))
			})
		})
	}, 240, 160)

	if tt.Focused("Prior control") {
		t.Fatal("released slot kept pending focus on prior control")
	}
	showFirst.Set(false)
	tt.Frame()
	if !slot.Valid() {
		t.Fatal("next control did not bind into slot")
	}
	if tt.Focused("Next control") {
		t.Fatal("previous owner's canceled focus leaked onto next control")
	}
}

func TestSlotRequestFocusBeforeMountAndCancel(t *testing.T) {
	t.Run("delivers on mount", func(t *testing.T) {
		var slot handlepool.Slot
		open := ui.NewSignal(false)

		tt := newTester(t, func() {
			ui.Column().Children(func() {
				ui.Button("Open").OnClick(func() {
					open.Set(true)
					slot.RequestFocus()
				})
				ui.Show(open, func() {
					slot.Bind(ui.Button("Target").Key("target"))
				})
			})
		}, 240, 160)

		if slot.Valid() {
			t.Fatal("unmounted slot reported valid")
		}
		if err := tt.Click("Open"); err != nil {
			t.Fatal(err)
		}
		if !slot.Valid() || !tt.Focused("Target") {
			t.Fatalf("pending focus did not land on mounted target (valid=%v focused=%v)", slot.Valid(), tt.Focused("Target"))
		}
		if b := slot.Bounds(); b.W <= 0 || b.H <= 0 {
			t.Fatalf("bound slot returned empty bounds: %+v", b)
		}
		open.Set(false)
		tt.Frame()
		if slot.Valid() {
			t.Fatal("slot did not clear on unmount")
		}
	})

	t.Run("cancel suppresses mount focus", func(t *testing.T) {
		var slot handlepool.Slot
		open := ui.NewSignal(false)

		tt := newTester(t, func() {
			ui.Column().Children(func() {
				ui.Button("OpenCancel").OnClick(func() {
					open.Set(true)
					slot.RequestFocus()
					slot.CancelFocus()
				})
				ui.Show(open, func() {
					slot.Bind(ui.Button("Target").Key("target"))
				})
			})
		}, 240, 160)

		if err := tt.Click("OpenCancel"); err != nil {
			t.Fatal(err)
		}
		if !slot.Valid() {
			t.Fatal("target did not mount")
		}
		if tt.Focused("Target") {
			t.Fatal("canceled focus still focused target")
		}
	})
}

func TestSlotDelayedCleanupDoesNotClobberReplacement(t *testing.T) {
	var slot handlepool.Slot
	showA := ui.NewSignal(true)
	showB := ui.NewSignal(false)

	tt := newTester(t, func() {
		ui.Column().Children(func() {
			ui.Show(showA, func() {
				slot.Bind(ui.Button("First").Key("first"))
			})
			ui.Show(showB, func() {
				slot.Bind(ui.Button("Second").Key("second"))
			})
		})
	}, 240, 160)

	// Mount replacement while original is still mounted, then unmount original.
	showB.Set(true)
	tt.Frame()
	showA.Set(false)
	tt.Frame()

	if !slot.Valid() {
		t.Fatal("delayed cleanup of first mount cleared active replacement")
	}
	if !slot.Focus() || !tt.Focused("Second") {
		t.Fatal("active replacement did not keep focus capability after first cleanup")
	}
}

func TestSlotsRegistryLifecyclePruneAndFocusCancellation(t *testing.T) {
	var slots handlepool.Slots[string]
	items := ui.NewSignalFunc([]string{"alpha", "beta"}, nil)

	tt := newTester(t, func() {
		ui.Column().Children(func() {
			ui.Button("AddAndFocusGamma").OnClick(func() {
				items.Set([]string{"alpha", "beta", "gamma"})
				slots.RequestFocus("gamma")
			})
			ui.Button("AddAndCancelDelta").OnClick(func() {
				items.Set([]string{"alpha", "beta", "gamma", "delta"})
				slots.RequestFocus("delta")
				slots.Delete("delta")
			})
			ui.For(items, func(id string) string { return id }, func(id string) {
				slots.Bind(id, ui.Button(id).Key(id))
			})
		})
	}, 260, 220)

	if slots.Len() != 2 {
		t.Fatalf("initial Len = %d, want 2", slots.Len())
	}
	if !slots.Focus("beta") || !tt.Focused("beta") {
		t.Fatal("Focus(beta) failed")
	}

	if err := tt.Click("AddAndFocusGamma"); err != nil {
		t.Fatal(err)
	}
	if slots.Len() != 3 || !tt.Focused("gamma") {
		t.Fatalf("RequestFocus(gamma) failed: len=%d focused=%v", slots.Len(), tt.Focused("gamma"))
	}

	if err := tt.Click("AddAndCancelDelta"); err != nil {
		t.Fatal(err)
	}
	if tt.Focused("delta") {
		t.Fatal("deleted pending focus target still took focus")
	}

	// Prune removes non-kept keys without touching kept keys.
	slots.Prune(func(k string) bool { return k == "alpha" })
	if slots.Len() != 1 {
		t.Fatalf("Len after Prune = %d, want 1", slots.Len())
	}
	if _, ok := slots.Get("alpha"); !ok {
		t.Fatal("kept key alpha missing after Prune")
	}

	// Unmounting all items clears remaining entries cleanly.
	items.Set(nil)
	tt.Frame()
	if slots.Len() != 0 {
		t.Fatalf("Len after unmount = %d, want 0", slots.Len())
	}
	slots.Clear()
}

func TestSlotAndSlotsNilReceiverSafe(t *testing.T) {
	var s *handlepool.Slot
	if s.Valid() || s.Focused() || s.FocusWithin() || s.Focus() || s.Bounds() != (ui.Rect{}) || s.LayoutBounds() != (ui.Rect{}) {
		t.Fatal("nil *Slot returned unexpected non-zero values")
	}
	s.RequestFocus()
	s.CancelFocus()
	s.Release()

	var m *handlepool.Slots[string]
	if m.Len() != 0 || m.Focused("x") || m.FocusWithin("x") || m.Focus("x") || m.Bounds("x") != (ui.Rect{}) || m.LayoutBounds("x") != (ui.Rect{}) {
		t.Fatal("nil *Slots returned unexpected non-zero values")
	}
	m.RequestFocus("x")
	m.CancelFocus()
	m.Delete("x")
	m.Prune(nil)
	m.Clear()
}

func TestSlotAfterExitsFocusCancellation(t *testing.T) {
	exitAnim := ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.Linear}
	exitTr := &ui.Transition{Animation: exitAnim}
	heldTr := &ui.Transition{Animation: exitAnim, AfterExits: true}

	for _, tc := range []struct {
		name      string
		trigger   string // "request" or "direct"
		cancelHow string // "", "cancel", "release"
		wantFocus bool
	}{
		{name: "request delivers when not canceled", trigger: "request", wantFocus: true},
		{name: "request canceled after post before exit ends", trigger: "request", cancelHow: "cancel", wantFocus: false},
		{name: "request released after post before exit ends", trigger: "request", cancelHow: "release", wantFocus: false},
		{name: "direct focus canceled before exit ends", trigger: "direct", cancelHow: "cancel", wantFocus: false},
		{name: "direct focus released before exit ends", trigger: "direct", cancelHow: "release", wantFocus: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var slot handlepool.Slot
			confirm := ui.NewSignal(false)
			tt := newTester(t, func() {
				ui.Column().Children(func() {
					ui.ButtonBase().Label("other").Style(s.Width(80), s.Height(24))
					ui.Button("Switch").OnClick(func() {
						confirm.Set(true)
						if tc.trigger == "request" {
							slot.RequestFocus()
						}
					})
					ui.Box().Style(s.Width(200), s.Height(40)).Children(func() {
						ui.Show(confirm, func() {
							el := slot.Bind(ui.ButtonBase().Label("confirm").Style(
								s.Width(80), s.Height(24),
								ui.Animate(heldTr),
								s.Enter(s.Opacity(0)),
								s.Exit(s.Opacity(0)),
							))
							if tc.trigger == "direct" {
								if slot.Focus() {
									t.Error("AfterExits element reported immediate focus while held")
								}
							}
							_ = el
						}, func() {
							ui.ButtonBase().Label("delete").Style(
								s.Width(80), s.Height(24),
								ui.Animate(exitTr),
								s.Enter(s.Opacity(0)),
								s.Exit(s.Opacity(0)),
							)
						})
					})
				})
			}, 240, 160)

			// Click Switch: transitions delete -> confirm; Click ends with Frame(),
			// so Post has already run while delete's 120ms exit is still in flight.
			if err := tt.Click("Switch"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(32 * time.Millisecond)
			if tt.Focused("confirm") {
				t.Fatal("held AfterExits element took focus while sibling exit was still running")
			}

			switch tc.cancelHow {
			case "cancel":
				slot.CancelFocus()
			case "release":
				slot.Release()
			}

			tt.Advance(time.Second)
			if got := tt.Focused("confirm"); got != tc.wantFocus {
				t.Fatalf("after exit completed: Focused(confirm) = %v, want %v", got, tc.wantFocus)
			}
		})
	}
}

func TestSlotAfterExitsCancelPreservesExistingFocus(t *testing.T) {
	exitAnim := ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.Linear}
	exitTr := &ui.Transition{Animation: exitAnim}
	heldTr := &ui.Transition{Animation: exitAnim, AfterExits: true}

	var slot handlepool.Slot
	confirm := ui.NewSignal(false)
	var other ui.Element
	tt := newTester(t, func() {
		ui.Column().Children(func() {
			other = ui.ButtonBase().Label("other").Style(s.Width(80), s.Height(24))
			ui.Button("Switch").OnClick(func() {
				confirm.Set(true)
				slot.RequestFocus()
			})
			ui.Box().Style(s.Width(200), s.Height(40)).Children(func() {
				ui.Show(confirm, func() {
					slot.Bind(ui.ButtonBase().Label("confirm").Style(
						s.Width(80), s.Height(24),
						ui.Animate(heldTr),
						s.Enter(s.Opacity(0)),
						s.Exit(s.Opacity(0)),
					))
				}, func() {
					ui.ButtonBase().Label("delete").Style(
						s.Width(80), s.Height(24),
						ui.Animate(exitTr),
						s.Enter(s.Opacity(0)),
						s.Exit(s.Opacity(0)),
					)
				})
			})
		})
	}, 240, 160)

	if err := tt.Click("Switch"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(32 * time.Millisecond)
	// Give focus to an unrelated control while confirm is still held, then cancel slot.
	other.Focus()
	tt.Frame()
	if !tt.Focused("other") {
		t.Fatal("other did not take focus")
	}
	slot.CancelFocus()
	tt.Advance(time.Second)
	if !tt.Focused("other") {
		t.Fatal("CancelFocus disturbed existing focus on other")
	}
	if tt.Focused("confirm") {
		t.Fatal("canceled AfterExits target stole focus back")
	}
}

func TestSlotsAfterExitsFocusCancellation(t *testing.T) {
	exitAnim := ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.Linear}
	exitTr := &ui.Transition{Animation: exitAnim}
	heldTr := &ui.Transition{Animation: exitAnim, AfterExits: true}

	for _, tc := range []struct {
		name      string
		cancelHow string // "", "cancel", "delete", "clear", "supersede"
		wantFocus bool
	}{
		{name: "delivers when not canceled", wantFocus: true},
		{name: "CancelFocus suppresses after post", cancelHow: "cancel", wantFocus: false},
		{name: "Delete suppresses after post", cancelHow: "delete", wantFocus: false},
		{name: "Clear suppresses after post", cancelHow: "clear", wantFocus: false},
		{name: "superseding RequestFocus for unmounted key suppresses old held target", cancelHow: "supersede", wantFocus: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var slots handlepool.Slots[string]
			confirm := ui.NewSignal(false)
			tt := newTester(t, func() {
				ui.Column().Children(func() {
					ui.Button("Switch").OnClick(func() {
						confirm.Set(true)
						slots.RequestFocus("confirm")
					})
					ui.Box().Style(s.Width(200), s.Height(40)).Children(func() {
						ui.Show(confirm, func() {
							slots.Bind("confirm", ui.ButtonBase().Label("confirm").Style(
								s.Width(80), s.Height(24),
								ui.Animate(heldTr),
								s.Enter(s.Opacity(0)),
								s.Exit(s.Opacity(0)),
							))
						}, func() {
							ui.ButtonBase().Label("delete").Style(
								s.Width(80), s.Height(24),
								ui.Animate(exitTr),
								s.Enter(s.Opacity(0)),
								s.Exit(s.Opacity(0)),
							)
						})
					})
				})
			}, 240, 160)

			if err := tt.Click("Switch"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(32 * time.Millisecond)
			if tt.Focused("confirm") {
				t.Fatal("held AfterExits element took focus before exit finished")
			}

			switch tc.cancelHow {
			case "cancel":
				slots.CancelFocus()
			case "delete":
				slots.Delete("confirm")
			case "clear":
				slots.Clear()
			case "supersede":
				slots.RequestFocus("later-key")
			}

			tt.Advance(time.Second)
			if got := tt.Focused("confirm"); got != tc.wantFocus {
				t.Fatalf("after exit completed: Focused(confirm) = %v, want %v", got, tc.wantFocus)
			}
		})
	}
}
