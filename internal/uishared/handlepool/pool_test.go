package handlepool

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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
	var slot Slot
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
		var slot Slot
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
		var slot Slot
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
	var slot Slot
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

func TestSlotsRegistryLifecycleAndFocusCancellation(t *testing.T) {
	var slots Slots[string]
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
				slots.CancelFocus()
			})
			ui.For(items, func(id string) string { return id }, func(id string) {
				slots.Bind(id, ui.Button(id).Key(id))
			})
		})
	}, 260, 220)

	if len(slots.entries) != 2 {
		t.Fatalf("initial Len = %d, want 2", len(slots.entries))
	}
	if !slots.Focus("beta") || !tt.Focused("beta") {
		t.Fatal("Focus(beta) failed")
	}

	if err := tt.Click("AddAndFocusGamma"); err != nil {
		t.Fatal(err)
	}
	if len(slots.entries) != 3 || !tt.Focused("gamma") {
		t.Fatalf("RequestFocus(gamma) failed: len=%d focused=%v", len(slots.entries), tt.Focused("gamma"))
	}

	if err := tt.Click("AddAndCancelDelta"); err != nil {
		t.Fatal(err)
	}
	if tt.Focused("delta") {
		t.Fatal("canceled pending focus target still took focus")
	}

	// Unmounting all items clears remaining entries cleanly.
	items.Set(nil)
	tt.Frame()
	if len(slots.entries) != 0 {
		t.Fatalf("Len after unmount = %d, want 0", len(slots.entries))
	}
	slots.Clear()
}

func TestSlotAndSlotsNilReceiverSafe(t *testing.T) {
	var s *Slot
	if s.Valid() || s.Focused() || s.Focus() || s.Bounds() != (ui.Rect{}) {
		t.Fatal("nil *Slot returned unexpected non-zero values")
	}
	s.RequestFocus()
	s.CancelFocus()
	s.Release()

	var m *Slots[string]
	if m.Focused("x") || m.Focus("x") {
		t.Fatal("nil *Slots returned unexpected non-zero values")
	}
	m.RequestFocus("x")
	m.CancelFocus()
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
			var slot, disabled Slot
			var hidden Slots[int]
			confirm := ui.NewSignal(false)
			tt := newTester(t, func() {
				ui.Column().Children(func() {
					disabled.Bind(ui.ButtonBase().Disabled(true).Style(s.Size(80, 24)))
					hidden.Bind(1, ui.ButtonBase().Hidden(true))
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

			// Neither rejected focus request replaces the held native focus.
			if disabled.Focus() || hidden.Focus(1) {
				t.Fatal("unavailable control took focus")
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

	var slot Slot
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
		cancelHow string // "", "cancel", "clear", "supersede"
		wantFocus bool
	}{
		{name: "delivers when not canceled", wantFocus: true},
		{name: "CancelFocus suppresses after post", cancelHow: "cancel", wantFocus: false},
		{name: "Clear suppresses after post", cancelHow: "clear", wantFocus: false},
		{name: "superseding RequestFocus for unmounted key suppresses old held target", cancelHow: "supersede", wantFocus: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var slots Slots[string]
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

func TestCancelOlderHeldFocusKeepsNewerTarget(t *testing.T) {
	anim := ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.Linear}
	var abandoned, first Slot
	var second Slots[int]
	show := ui.NewSignal(false)
	tt := newTester(t, func() {
		ui.Show(show, func() {
			ui.Row().Style(ui.Animate(&ui.Transition{Animation: anim, AfterExits: true}), s.Enter(s.Opacity(0))).Children(func() {
				abandoned.Bind(ui.Button("Older"))
				first.Bind(ui.Button("First"))
				second.Bind(1, ui.Button("Second"))
			})
		}, func() {
			ui.Box().Style(s.Size(120, 30), ui.Animate(&ui.Transition{Animation: anim}), s.Exit(s.Opacity(0)))
		})
	}, 240, 120)
	show.Set(true)
	tt.Frame()
	abandoned.Focus()
	old := abandoned.held.child
	if first.Focus() || second.Focus(1) {
		t.Fatal("focus delivered before exit")
	}
	first.CancelFocus()
	tt.Advance(time.Second)
	if !second.Focused(1) {
		t.Fatal("canceling the first request displaced the second")
	}
	if old.Valid() {
		t.Error("superseded request retained its relay")
	}
	if second.held.current != nil || second.held.child.Valid() {
		t.Fatal("completed handoff retained its key or relay")
	}
}

func TestFocusRedirectKeepsEditing(t *testing.T) {
	for _, nested := range []bool{true, false} {
		name := "sibling"
		if nested {
			name = "descendant"
		}
		t.Run(name, func(t *testing.T) {
			var slot Slot
			var slots Slots[int]
			var editor ui.Element
			var redirects, commits int
			tt := newTester(t, func() {
				group := ui.Row().Focusable().OnFocus(func(on bool) {
					if on {
						redirects++
						editor.Focus()
					}
				})
				edit := func() {
					editor = ui.TextInput(ui.NewSignal("draft")).Element.OnFocus(func(on bool) {
						if !on {
							commits++
						}
					})
				}
				if nested {
					group.Children(edit)
				} else {
					edit()
				}
				slot.Bind(group)
				slots.Bind(1, group)
			}, 240, 100)
			if slot.Focus() || !editor.Focused() {
				t.Error("focus left the destination editor")
			}
			tt.Frame()
			tt.Frame()
			if !editor.Focused() || commits != 0 || redirects != 1 || slot.held.child.Valid() {
				t.Errorf("direct redirect focused=%t commits=%d redirects=%d relay=%v", editor.Focused(), commits, redirects, slot.held.child.Valid())
			}
			slots.RequestFocus(1)
			tt.Frame()
			tt.Frame()
			if !editor.Focused() || commits != 1 || redirects != 2 || slots.held.current != nil {
				t.Errorf("posted redirect focused=%t commits=%d redirects=%d held=%t", editor.Focused(), commits, redirects, slots.held.current != nil)
			}
		})
	}
}

func TestRejectedFocusRetiresRelay(t *testing.T) {
	var slots Slots[int]
	tt := newTester(t, func() {
		ui.Column().Children(func() {
			slots.Bind(1, ui.Button("Disabled").Disabled(true))
			slots.Bind(2, ui.Button("Hidden").Hidden(true))
			slots.Bind(3, ui.Button("Inert").IgnoreInput(true))
		})
	}, 240, 140)
	for key := 1; key <= 3; key++ {
		if slots.Focus(key) {
			t.Fatalf("unavailable target %d took focus", key)
		}
		child := slots.held.child
		tt.Frame()
		tt.Frame()
		if child.Valid() || slots.held.current != nil {
			t.Errorf("rejected target %d retained relay=%v binding=%t", key, child.Valid(), slots.held.current != nil)
		}
	}
}

func TestTextFocusAfterExit(t *testing.T) {
	for _, how := range []string{"deliver", "cancel", "release", "posted cancel", "posted release"} {
		t.Run(how, func(t *testing.T) {
			anim := ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.Linear}
			var slot Slot
			var target ui.Element
			show := ui.NewSignal(false)
			tt := newTester(t, func() {
				ui.Show(show, func() {
					ui.Row().Style(ui.Animate(&ui.Transition{Animation: anim, AfterExits: true}), s.Enter(s.Opacity(0))).Children(func() {
						target = slot.Bind(ui.Text("target").Focusable())
					})
				}, func() {
					ui.Box().Style(s.Size(120, 30), ui.Animate(&ui.Transition{Animation: anim}), s.Exit(s.Opacity(0)))
				})
			}, 240, 120)
			show.Set(true)
			tt.Frame()
			if how == "posted cancel" || how == "posted release" {
				slot.RequestFocus()
				tt.Frame()
			} else if slot.Focus() {
				t.Fatal("focused before exit")
			}
			if how == "deliver" {
				tt.Advance(time.Second)
				if !target.Focused() {
					t.Fatal("text did not receive focus after exit")
				}
				return
			}
			if how == "cancel" || how == "posted cancel" {
				slot.CancelFocus()
			} else {
				slot.Release()
			}
			tt.Advance(time.Second)
			if target.Focused() {
				t.Error("canceled text request took focus")
			}
		})
	}
}

func TestTextFocusDelivery(t *testing.T) {
	var slot Slot
	var slots Slots[int]
	tt := newTester(t, func() {
		ui.Row().Children(func() {
			slot.Bind(ui.Text("first").Focusable())
			slots.Bind(1, ui.Text("second").Focusable())
		})
	}, 160, 50)
	if !slot.Focus() || !slots.Focus(1) {
		t.Error("text did not receive direct focus")
	}
	slot.RequestFocus()
	tt.Frame()
	if !slot.Focused() {
		t.Error("text did not receive posted focus")
	}
	slots.RequestFocus(1)
	tt.Frame()
	if !slots.Focused(1) {
		t.Error("keyed text did not receive posted focus")
	}
}

func TestFocusDeliveryReusesMountedTargets(t *testing.T) {
	var slot Slot
	var slots Slots[int]
	tt := newTester(t, func() {
		ui.Row().Children(func() {
			slot.Bind(ui.Box().Focusable().Style(s.Size(30)))
			slots.Bind(1, ui.Box().Focusable().Style(s.Size(30)))
		})
	}, 100, 50)
	tt.Frame()
	before := tt.Stats()
	for range 3 {
		if !slot.Focus() {
			t.Fatal("slot focus failed")
		}
		tt.Frame()
		if !slots.Focus(1) {
			t.Fatal("keyed focus failed")
		}
		tt.Frame()
		slot.RequestFocus()
		tt.Frame()
		if !slot.Focused() {
			t.Fatal("posted focus failed")
		}
		slots.RequestFocus(1)
		tt.Frame()
		if !slots.Focused(1) {
			t.Fatal("posted keyed focus failed")
		}
	}
	after := tt.Stats()
	if after.Made != before.Made || after.Measured != before.Measured || after.Arranged != before.Arranged {
		t.Fatalf("repeated focus made %d nodes, measured %d and arranged %d, want zero", after.Made-before.Made, after.Measured-before.Measured, after.Arranged-before.Arranged)
	}
}

func TestKeyedFocusRechecksReplacementAfterExit(t *testing.T) {
	for _, how := range []string{"cancel", "clear", "posted cancel", "posted clear"} {
		t.Run(how, func(t *testing.T) {
			anim := ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.Linear}
			var slots Slots[int]
			var target ui.Element
			show := ui.NewSignal(false)
			tt := newTester(t, func() {
				ui.Show(show, func() {
					ui.Row().Style(ui.Animate(&ui.Transition{Animation: anim, AfterExits: true}), s.Enter(s.Opacity(0))).Children(func() {
						target = slots.Bind(1, ui.Text("target").Focusable())
					})
				}, func() {
					slots.Bind(1, ui.Box().Focusable().Style(s.Size(120, 30), ui.Animate(&ui.Transition{Animation: anim}), s.Exit(s.Opacity(0))))
				})
			}, 240, 120)
			if !slots.Focus(1) {
				t.Fatal("initial target did not take focus")
			}
			show.Set(true)
			tt.Frame()
			if how == "posted cancel" || how == "posted clear" {
				slots.RequestFocus(1)
				tt.Frame()
			} else if slots.Focus(1) {
				t.Fatal("focused before exit")
			}
			if how == "cancel" || how == "posted cancel" {
				slots.CancelFocus()
			} else {
				slots.Clear()
			}
			tt.Advance(time.Second)
			if target.Focused() {
				t.Error("canceled text request took focus")
			}
			show.Set(false)
			tt.Advance(time.Second)
			if !slots.Focus(1) {
				t.Fatal("replacement container did not take focus")
			}
		})
	}
}

func TestTextWithOwnTransitionDoesNotStealFocus(t *testing.T) {
	anim := ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.Linear}
	var slot Slot
	show := ui.NewSignal(false)
	tt := newTester(t, func() {
		ui.Show(show, func() {
			slot.Bind(ui.Text("target").Focusable().Style(ui.Animate(&ui.Transition{Animation: anim, AfterExits: true}), s.Enter(s.Opacity(0))))
		}, func() {
			ui.Box().Style(s.Size(120, 30), ui.Animate(&ui.Transition{Animation: anim}), s.Exit(s.Opacity(0)))
		})
	}, 240, 120)
	show.Set(true)
	tt.Frame()
	if slot.Focus() {
		t.Fatal("focused before exit")
	}
	slot.CancelFocus()
	tt.Advance(time.Second)
	if slot.Focused() {
		t.Fatal("canceled text request took focus")
	}
	if !slot.Focus() {
		t.Fatal("settled text did not take focus")
	}
}

func TestReentrantFocusCancelsReplacedTarget(t *testing.T) {
	var slots Slots[int]
	var old ui.Element
	show, replace := ui.NewSignal(false), ui.NewSignal(false)
	anim := ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.Linear}
	tt := newTester(t, func() {
		slots.Bind(1, ui.Button("First").OnFocus(func(on bool) {
			if on {
				slots.Focus(2)
			}
		}))
		ui.Show(show, func() {
			ui.Row().Style(ui.Animate(&ui.Transition{Animation: anim, AfterExits: true}), s.Enter(s.Opacity(0))).Children(func() {
				old = slots.Bind(2, ui.Button("Old"))
			})
		}, func() {
			ui.Box().Style(s.Size(120, 30), ui.Animate(&ui.Transition{Animation: anim}), s.Exit(s.Opacity(0)))
		})
		ui.Show(replace, func() { slots.Bind(2, ui.Button("New")) })
	}, 240, 160)
	show.Set(true)
	tt.Frame()
	slots.Focus(1)
	relay := slots.held.child
	if !relay.Valid() {
		t.Fatal("nested focus did not start a handoff")
	}
	replace.Set(true)
	tt.Frame()
	if relay.Valid() {
		t.Error("replacement retained old relay")
	}
	tt.Advance(time.Second)
	if !old.Valid() || old.Focused() || !slots.Focused(1) {
		t.Errorf("old valid=%v focused=%v first focused=%v", old.Valid(), old.Focused(), slots.Focused(1))
	}
}

func TestUnavailableTextPreservesFocusAfterExit(t *testing.T) {
	for _, how := range []string{"disabled", "hidden", "inert", "disabled during exit"} {
		t.Run(how, func(t *testing.T) {
			var slot Slot
			var first ui.Element
			var blurs int
			show, disabled := ui.NewSignal(false), ui.NewSignal(how == "disabled")
			anim := ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.Linear}
			tt := newTester(t, func() {
				first = ui.Button("First").OnFocus(func(on bool) {
					if !on {
						blurs++
					}
				})
				ui.Show(show, func() {
					ui.Row().Style(ui.Animate(&ui.Transition{Animation: anim, AfterExits: true}), s.Enter(s.Opacity(0))).Children(func() {
						slot.Bind(ui.Text("target").Focusable().Disabled(disabled).Hidden(how == "hidden").IgnoreInput(how == "inert"))
					})
				}, func() {
					ui.Box().Style(s.Size(120, 30), ui.Animate(&ui.Transition{Animation: anim}), s.Exit(s.Opacity(0)))
				})
			}, 240, 160)
			first.Focus()
			show.Set(true)
			tt.Frame()
			slot.Focus()
			if how == "disabled during exit" {
				disabled.Set(true)
			}
			tt.Advance(time.Second)
			if !first.Focused() || blurs != 0 || slot.held.target.Valid() {
				t.Fatalf("first focused=%v blurs=%d relay=%v", first.Focused(), blurs, slot.held.target.Valid())
			}
		})
	}
}

func TestWaitingTextYieldsToDirectFocus(t *testing.T) {
	var slot Slot
	var other ui.Element
	var blurs int
	show := ui.NewSignal(false)
	anim := ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.Linear}
	tt := newTester(t, func() {
		other = ui.Button("Other").OnFocus(func(on bool) {
			if !on {
				blurs++
			}
		})
		ui.Show(show, func() {
			ui.Row().Style(ui.Animate(&ui.Transition{Animation: anim, AfterExits: true}), s.Enter(s.Opacity(0))).Children(func() {
				slot.Bind(ui.Text("target").Focusable())
			})
		}, func() {
			ui.Box().Style(s.Size(120, 30), ui.Animate(&ui.Transition{Animation: anim}), s.Exit(s.Opacity(0)))
		})
	}, 240, 160)
	show.Set(true)
	tt.Frame()
	if slot.Focus() || slot.held.target != slot.Element() {
		t.Fatal("expected a deferred text focus request")
	}
	other.Focus()
	if !other.Focused() {
		t.Fatal("direct focus failed")
	}
	tt.Advance(time.Second)
	if !other.Focused() || slot.Focused() || blurs != 0 || slot.held.target.Valid() {
		t.Fatalf("other focused=%v text focused=%v blurs=%d relay=%v", other.Focused(), slot.Focused(), blurs, slot.held.target.Valid())
	}
}

func TestWaitingTextCancellation(t *testing.T) {
	for _, how := range []string{"cancel", "replace", "new text", "new button"} {
		t.Run(how, func(t *testing.T) {
			var slot, next Slot
			var prior, old ui.Element
			show, replace := ui.NewSignal(false), ui.NewSignal(false)
			anim := ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.Linear}
			tt := newTester(t, func() {
				prior = ui.Button("Prior")
				ui.Show(show, func() {
					ui.Row().Style(ui.Animate(&ui.Transition{Animation: anim, AfterExits: true}), s.Enter(s.Opacity(0))).Children(func() {
						old = slot.Bind(ui.Text("old").Focusable())
						if how == "new button" {
							next.Bind(ui.Button("New"))
						} else {
							next.Bind(ui.Text("new").Focusable())
						}
					})
				}, func() {
					ui.Box().Style(s.Size(120, 30), ui.Animate(&ui.Transition{Animation: anim}), s.Exit(s.Opacity(0)))
				})
				ui.Show(replace, func() { slot.Bind(ui.Button("Replacement")) })
			}, 240, 160)
			prior.Focus()
			show.Set(true)
			tt.Frame()
			before := tt.Stats().Made
			slot.Focus()
			wantNext := how == "new button" || how == "new text"
			if wantNext {
				next.Focus()
			}
			if how == "replace" {
				replace.Set(true)
				tt.Frame()
			} else {
				slot.CancelFocus()
			}
			if how == "cancel" && tt.Stats().Made != before {
				t.Error("text focus cancellation created a temporary element")
			}
			tt.Advance(time.Second)
			if !old.Valid() || old.Focused() || prior.Focused() == wantNext || next.Focused() != wantNext {
				t.Fatalf("old=%v prior=%v next=%v", old.Focused(), prior.Focused(), next.Focused())
			}
			if tt.FrameRequested() || tt.Animating() {
				t.Error("unexpected work after transition settled")
			}
		})
	}
}
