package toggle_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestSwitchNilBindingsStaySafe(t *testing.T) {
	var typedNil *ui.Signal[bool]
	changes := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			toggle.Switch(nil, toggle.SwitchOptions{Label: prop.Str("NilSwitch")}).OnChange(func() { changes++ })
			toggle.Switch(typedNil, toggle.SwitchOptions{Label: prop.Str("TypedNilSwitch")}).OnChange(func() { changes++ })
			toggle.SwitchRow(nil, toggle.SwitchRowOptions{Title: prop.Str("NilRow")}).OnChange(func() { changes++ })
		})
	}, testkit.WithSize(240, 180))

	for _, name := range []string{"NilSwitch", "TypedNilSwitch", "NilRow"} {
		if a := switchAccess(t, h, name); !a.Disabled || a.Checked {
			t.Fatalf("%s: %+v", name, a)
		}
		switchClick(t, h, name)
	}
	if changes != 0 {
		t.Fatalf("nil switches fired OnChange: changes=%d", changes)
	}
}

func TestToggleDisabledContract(t *testing.T) {
	t.Run("Switch", func(t *testing.T) {
		on := ui.NewSignal(false)
		busy := ui.NewSignal(false)
		changes := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return toggle.Switch(on, toggle.SwitchOptions{
					Label: prop.Str("SwitchContract"),
					Busy:  busy.Get,
				}).OnChange(func() { changes++ })
			},
			ChurnInternal: func(h *testkit.Harness) {
				busy.Set(true)
				h.Frame()
				busy.Set(false)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				info := h.MustAccessByRole(ui.RoleSwitch, "SwitchContract")
				h.ClickAt(testkit.AccessCenter(info))
			},
			Fires: func() int { return changes },
		})
	})

	t.Run("SwitchRow", func(t *testing.T) {
		on := ui.NewSignal(false)
		busy := ui.NewSignal(false)
		changes := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return toggle.SwitchRow(on, toggle.SwitchRowOptions{
					Title:       prop.Str("RowContract"),
					Description: prop.Str("Contract description"),
					Card:        true,
					Switch:      toggle.SwitchOptions{Busy: busy.Get},
				}).OnChange(func() { changes++ })
			},
			ChurnInternal: func(h *testkit.Harness) {
				busy.Set(true)
				h.Frame()
				busy.Set(false)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				info := h.MustAccessByRole(ui.RoleSwitch, "RowContract")
				h.ClickAt(testkit.AccessCenter(info))
			},
			Fires: func() int { return changes },
		})
	})

	t.Run("AutoSaveSwitch", func(t *testing.T) {
		field := status.PreferenceField[bool]{Known: true}
		saves := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return toggle.AutoSaveSwitch(&field, toggle.AutoSaveSwitchOptions{
					Title: prop.Str("AutoSaveContract"),
					Card:  true,
					OnSave: func(ch status.PreferenceChange) {
						saves++
						field.Receive(ch.PreferenceRequest, status.Confirmed, "", "")
					},
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				field.State = status.SaveUnknown
				field.Refresh()
				h.Frame()
				field.State = status.Unchanged
				field.Refresh()
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				info := h.MustAccessByRole(ui.RoleSwitch, "AutoSaveContract")
				h.ClickAt(testkit.AccessCenter(info))
			},
			Fires: func() int { return saves },
		})
	})
}

func TestSwitchAbortedDragReleaseDoesNotFallbackToClick(t *testing.T) {
	t.Run("busy true then false mid-drag", func(t *testing.T) {
		on := ui.NewSignal(false)
		busy := ui.NewSignal(false)
		changes := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				toggle.Switch(on, toggle.SwitchOptions{
					Label: prop.Str("AbortBusy"),
					Busy:  busy.Get,
				}).OnChange(func() { changes++ })
			})
		}, testkit.WithSize(160, 80), testkit.WithReduceMotion(true))

		r := switchAccess(t, h, "AbortBusy").Bounds
		p0 := ui.Point{X: r.X + 8, Y: r.Y + r.H/2}
		p1 := ui.Point{X: r.X + r.W - 8, Y: r.Y + r.H/2}
		h.Press(p0, 0)
		h.MoveTo(p1)
		busy.Set(true)
		h.Frame()
		busy.Set(false)
		h.Frame()
		h.Release(p1)
		if on.Peek() || changes != 0 {
			t.Fatalf("release after mid-drag Busy abort fell back to click: on=%v changes=%d", on.Peek(), changes)
		}

		// Subsequent normal click still works.
		h.ClickAt(p0)
		if !on.Peek() || changes != 1 {
			t.Fatalf("normal click after aborted drag failed: on=%v changes=%d", on.Peek(), changes)
		}
	})

	t.Run("host value bounce false-true-false mid-drag", func(t *testing.T) {
		on := ui.NewSignal(false)
		changes := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				toggle.Switch(on, toggle.SwitchOptions{
					Label: prop.Str("AbortBounce"),
				}).OnChange(func() { changes++ })
			})
		}, testkit.WithSize(160, 80), testkit.WithReduceMotion(true))

		r := switchAccess(t, h, "AbortBounce").Bounds
		p0 := ui.Point{X: r.X + 8, Y: r.Y + r.H/2}
		p1 := ui.Point{X: r.X + r.W - 8, Y: r.Y + r.H/2}
		h.Press(p0, 0)
		h.MoveTo(p1)
		on.Set(true)
		h.Frame()
		on.Set(false)
		h.Frame()
		h.Release(p1)
		if on.Peek() || changes != 0 {
			t.Fatalf("release after mid-drag value bounce fell back to click: on=%v changes=%d", on.Peek(), changes)
		}

		// Subsequent normal click still works.
		h.ClickAt(p0)
		if !on.Peek() || changes != 1 {
			t.Fatalf("normal click after bounced drag failed: on=%v changes=%d", on.Peek(), changes)
		}
	})
}

func TestSwitchDynamicRemountAndConstantClosuresZeroStaticEffects(t *testing.T) {
	sigA := ui.NewSignal(false)
	active := ui.NewSignal(sigA)
	changes := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			ui.DynamicOn(active.Get, func(sig *ui.Signal[bool]) {
				toggle.Switch(sig, toggle.SwitchOptions{
					Label: prop.Str("Swappable"),
					Busy:  prop.False,
				}).OnChange(func() { changes++ })
			})
		})
	}, testkit.WithSize(220, 120))

	r := switchAccess(t, h, "Swappable").Bounds
	pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}

	// Press on A, remount through nil -> A, then release: stale gesture must retire.
	h.Press(pt, 0)
	active.Set(nil)
	h.Frame()
	active.Set(sigA)
	h.Frame()
	h.Release(pt)
	if sigA.Peek() || changes != 0 {
		t.Fatalf("A->nil->A mid-press toggled stale gesture: a=%v changes=%d", sigA.Peek(), changes)
	}

	// Fresh click on A works normally.
	h.ClickAt(pt)
	if !sigA.Peek() || changes != 1 {
		t.Fatalf("fresh click after A->nil->A failed: a=%v changes=%d", sigA.Peek(), changes)
	}
}

func TestSwitchZeroFrameAncestorDisableUnderKeepFocus(t *testing.T) {
	on := ui.NewSignal(false)
	ancDis := ui.NewSignal(false)
	changes := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			ui.Button("FocusHost")
			ui.Column().KeepFocus().Disabled(ancDis).Children(func() {
				toggle.Switch(on, toggle.SwitchOptions{Label: prop.Str("Kept")}).OnChange(func() { changes++ })
			})
		})
	}, testkit.WithSize(220, 140))

	h.Key(0, ui.KeyTab)
	if !h.Focused("FocusHost") {
		t.Fatal("FocusHost did not take focus")
	}
	r := switchAccess(t, h, "Kept").Bounds
	pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	h.Press(pt, 0)
	ancDis.Set(true) // Zero frames before release under KeepFocus.
	h.Release(pt)
	if on.Peek() || changes != 0 {
		t.Fatalf("zero-frame KeepFocus ancestor disable toggled switch: on=%v changes=%d", on.Peek(), changes)
	}
	if !h.Focused("FocusHost") {
		t.Fatal("KeepFocus switch stole focus from FocusHost")
	}
}

func TestSwitchSecondaryButtonCaptureDoesNotActivateSibling(t *testing.T) {
	for _, btn := range []int{1, 2} {
		t.Run(fmt.Sprintf("button=%d", btn), func(t *testing.T) {
			a := ui.NewSignal(false)
			b := ui.NewSignal(false)
			changesA, changesB := 0, 0

			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
					toggle.Switch(a, toggle.SwitchOptions{Label: prop.Str("Alpha")}).OnChange(func() { changesA++ })
					toggle.Switch(b, toggle.SwitchOptions{Label: prop.Str("Beta")}).OnChange(func() { changesB++ })
				})
			}, testkit.WithSize(200, 140), testkit.WithReduceMotion(true))

			ra := switchAccess(t, h, "Alpha").Bounds
			rb := switchAccess(t, h, "Beta").Bounds
			pa := ui.Point{X: ra.X + ra.W/2, Y: ra.Y + ra.H/2}
			pb := ui.Point{X: rb.X + rb.W/2, Y: rb.Y + rb.H/2}
			restAlpha := captureSwitchRect(h, ra)

			// Primary press on Alpha, secondary/middle press on Beta while primary
			// stays held, then release primary over Beta while secondary is held.
			h.Press(pa, 0)
			h.PressButton(pb, btn, 0)
			h.Release(pb)
			h.ReleaseButton(pb, btn)
			h.Frame()

			if a.Peek() || b.Peek() || changesA != 0 || changesB != 0 {
				t.Fatalf("button=%d capture activated sibling: a=%v b=%v changesA=%d changesB=%d", btn, a.Peek(), b.Peek(), changesA, changesB)
			}
			// Alpha's visual pressed appearance rolls back cleanly after pointer leaves to Beta.
			afterAlpha := captureSwitchRect(h, ra)
			if !bytes.Equal(restAlpha, afterAlpha) {
				t.Fatalf("button=%d capture left Alpha stuck in pressed appearance", btn)
			}

			// Subsequent normal click on Beta still activates cleanly.
			h.ClickAt(pb)
			if !b.Peek() || changesB != 1 {
				t.Fatalf("normal click on Beta after button=%d press failed: b=%v changesB=%d", btn, b.Peek(), changesB)
			}
		})

		t.Run(fmt.Sprintf("mid-drag-button=%d", btn), func(t *testing.T) {
			a := ui.NewSignal(false)
			b := ui.NewSignal(false)
			changesA, changesB := 0, 0

			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
					toggle.Switch(a, toggle.SwitchOptions{Label: prop.Str("Alpha")}).OnChange(func() { changesA++ })
					toggle.Switch(b, toggle.SwitchOptions{Label: prop.Str("Beta")}).OnChange(func() { changesB++ })
				})
			}, testkit.WithSize(200, 140), testkit.WithReduceMotion(true))

			ra := switchAccess(t, h, "Alpha").Bounds
			rb := switchAccess(t, h, "Beta").Bounds
			paStart := ui.Point{X: ra.X + 8, Y: ra.Y + ra.H/2}
			paDragged := ui.Point{X: ra.X + ra.W - 4, Y: ra.Y + ra.H/2}
			pb := ui.Point{X: rb.X + rb.W/2, Y: rb.Y + rb.H/2}
			restAlpha := captureSwitchRect(h, ra)

			// Press Alpha, drag past drag threshold so preview moves toward On, then
			// press secondary/middle button on Beta and release primary over Beta.
			h.Press(paStart, 0)
			h.MoveTo(paDragged)
			h.Frame()
			draggedAlpha := captureSwitchRect(h, ra)
			if bytes.Equal(restAlpha, draggedAlpha) {
				t.Fatalf("expected Alpha drag preview to differ from resting appearance before hijack")
			}

			h.PressButton(pb, btn, 0)
			h.Release(pb)
			h.ReleaseButton(pb, btn)
			h.Frame()

			if a.Peek() || b.Peek() || changesA != 0 || changesB != 0 {
				t.Fatalf("mid-drag button=%d capture activated switch: a=%v b=%v changesA=%d changesB=%d", btn, a.Peek(), b.Peek(), changesA, changesB)
			}
			afterAlpha := captureSwitchRect(h, ra)
			if !bytes.Equal(restAlpha, afterAlpha) {
				t.Fatalf("mid-drag button=%d capture left Alpha stuck in dragged preview", btn)
			}

			// Normal click on Alpha still works cleanly after reverted drag hijack.
			h.ClickAt(paStart)
			if !a.Peek() || changesA != 1 {
				t.Fatalf("normal click on Alpha after mid-drag hijack failed: a=%v changesA=%d", a.Peek(), changesA)
			}
		})
	}
}

func TestSwitchDynamicThemedSubtreeFirstFrameSymbolicAccentMatchesReference(t *testing.T) {
	customAccent := s.Hex("#E11D48")
	customTheme := theme.Theme(true)
	customTheme.Accent = customAccent

	sub := ui.NewSignal(theme.Theme(false))
	on := ui.NewSignal(true)

	h := testkit.New(t, func() {
		ui.Themed(sub).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				toggle.Switch(on, toggle.SwitchOptions{
					Label:   prop.Str("Symbolic"),
					OnColor: func() s.Color { return s.Palette.Accent },
				})
			})
		})
	}, testkit.WithSize(160, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	// Reference switch rendered directly under customTheme from frame 1.
	refOn := ui.NewSignal(true)
	ref := testkit.New(t, func() {
		ui.Themed(customTheme).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				toggle.Switch(refOn, toggle.SwitchOptions{
					Label:   prop.Str("Symbolic"),
					OnColor: func() s.Color { return s.Palette.Accent },
				})
			})
		})
	}, testkit.WithSize(160, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	r := switchAccess(t, h, "Symbolic").Bounds
	refR := switchAccess(t, ref, "Symbolic").Bounds
	refPx := ref.Image().RGBAAt(int(refR.X+10), int(refR.Y+refR.H/2))
	lightPx := h.Image().RGBAAt(int(r.X+10), int(r.Y+r.H/2))

	// Switch theme dynamically and verify the VERY FIRST Frame() matches refPx!
	sub.Set(customTheme)
	h.Frame()
	firstFramePx := h.Image().RGBAAt(int(r.X+10), int(r.Y+r.H/2))
	if firstFramePx == lightPx {
		t.Fatalf("first frame after dynamic ui.Themed switch kept stale light color: %v", firstFramePx)
	}
	if firstFramePx != refPx {
		t.Fatalf("first frame symbolic Accent track pixel %v != reference %v", firstFramePx, refPx)
	}
}

func TestAutoSaveSwitchRetryAndCheckGestureIdentityGuards(t *testing.T) {
	t.Run("retry press on A then remount onto B blocks stale save and fresh click on B saves once", func(t *testing.T) {
		fieldA := status.PreferenceField[bool]{Ref: status.PreferenceRef{Target: "a"}, Known: true}
		fieldB := status.PreferenceField[bool]{Ref: status.PreferenceRef{Target: "b"}, Known: true}
		fieldA.Edit(true)
		reqA := fieldA.Begin("save").PreferenceRequest
		fieldA.Receive(reqA, status.SaveFailed, "fail A", "")
		fieldB.Edit(true)
		reqB := fieldB.Begin("save").PreferenceRequest
		fieldB.Receive(reqB, status.SaveFailed, "fail B", "")

		cur := ui.NewSignal(&fieldA)
		var saved []string
		h := testkit.New(t, func() {
			ui.DynamicOn(cur.Get, func(f *status.PreferenceField[bool]) {
				toggle.AutoSaveSwitch(f, toggle.AutoSaveSwitchOptions{
					Title:  prop.Str("AutoSave"),
					OnSave: func(ch status.PreferenceChange) { saved = append(saved, ch.Ref.Target) },
				})
			})
		}, testkit.WithSize(300, 180), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		retryBounds := h.MustAccessByRole(ui.RoleButton, "Retry save").Bounds
		pt := ui.Point{X: retryBounds.X + retryBounds.W/2, Y: retryBounds.Y + retryBounds.H/2}

		h.Press(pt, 0)
		cur.Set(&fieldB)
		h.Frame()
		h.Release(pt)
		if len(saved) != 0 || fieldA.State != status.SaveFailed || fieldB.State != status.SaveFailed {
			t.Fatalf("retry swap A->B dispatched stale save: saved=%v A=%v B=%v", saved, fieldA.State, fieldB.State)
		}

		h.ClickAt(pt)
		if len(saved) != 1 || saved[0] != "b" {
			t.Fatalf("fresh retry on B saved=%v, want [b]", saved)
		}
	})

	t.Run("retry blocks replaced request and closed field mid-press", func(t *testing.T) {
		fieldA := status.PreferenceField[bool]{Ref: status.PreferenceRef{Target: "a"}, Known: true}
		fieldA.Edit(true)
		req1 := fieldA.Begin("save").PreferenceRequest
		fieldA.Receive(req1, status.SaveFailed, "err1", "")

		var cbLog []string
		h := testkit.New(t, func() {
			toggle.AutoSaveSwitch(&fieldA, toggle.AutoSaveSwitchOptions{
				Title:  prop.Str("AutoSave"),
				OnSave: func(ch status.PreferenceChange) { cbLog = append(cbLog, ch.Ref.Target) },
			})
		}, testkit.WithSize(300, 180), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		retryBounds := h.MustAccessByRole(ui.RoleButton, "Retry save").Bounds
		pt := ui.Point{X: retryBounds.X + retryBounds.W/2, Y: retryBounds.Y + retryBounds.H/2}

		h.ClickAt(pt)
		if len(cbLog) != 1 || cbLog[0] != "a" {
			t.Fatalf("initial retry: cbLog=%v, want [a]", cbLog)
		}

		// Fail the new request (Request #2), press Retry, replace with Request #3 failure mid-press -> blocked.
		req2 := fieldA.PendingRequest()
		fieldA.Receive(req2, status.SaveFailed, "err2", "")
		h.Frame()
		h.Press(pt, 0)
		req3 := fieldA.Begin("save").PreferenceRequest
		fieldA.Receive(req3, status.SaveFailed, "err3", "")
		h.Release(pt)
		if len(cbLog) != 1 {
			t.Fatalf("request replacement mid-press dispatched retry: %v", cbLog)
		}

		// Close field mid-press -> blocked.
		h.Press(pt, 0)
		fieldA.Close()
		h.Release(pt)
		if len(cbLog) != 1 {
			t.Fatalf("closed field mid-press dispatched retry: %v", cbLog)
		}
	})

	t.Run("check press on A then remount onto B blocks stale check and fresh click on B checks once", func(t *testing.T) {
		fieldA := status.PreferenceField[bool]{Ref: status.PreferenceRef{Target: "a"}, Known: true}
		fieldB := status.PreferenceField[bool]{Ref: status.PreferenceRef{Target: "b"}, Known: true}
		fieldA.Edit(true)
		reqA := fieldA.Begin("save").PreferenceRequest
		fieldA.Receive(reqA, status.SaveUnknown, "unk A", "")
		fieldB.Edit(true)
		reqB := fieldB.Begin("save").PreferenceRequest
		fieldB.Receive(reqB, status.SaveUnknown, "unk B", "")

		cur := ui.NewSignal(&fieldA)
		var checked []string

		h := testkit.New(t, func() {
			ui.DynamicOn(cur.Get, func(f *status.PreferenceField[bool]) {
				toggle.AutoSaveSwitch(f, toggle.AutoSaveSwitchOptions{
					Title:   prop.Str("AutoSave"),
					OnSave:  func(status.PreferenceChange) {},
					OnCheck: func(r status.PreferenceRequest) { checked = append(checked, r.Ref.Target) },
				})
			})
		}, testkit.WithSize(300, 180), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		checkBounds := h.MustAccessByRole(ui.RoleButton, "Check save result").Bounds
		pt := ui.Point{X: checkBounds.X + checkBounds.W/2, Y: checkBounds.Y + checkBounds.H/2}

		h.Press(pt, 0)
		cur.Set(&fieldB)
		h.Frame()
		h.Release(pt)
		if len(checked) != 0 {
			t.Fatalf("check swap A->B dispatched stale check: %v", checked)
		}

		h.ClickAt(pt)
		if len(checked) != 1 || checked[0] != "b" {
			t.Fatalf("fresh check on B: checked=%v, want [b]", checked)
		}

		// Remount to nil mid-press -> blocked.
		h.Press(pt, 0)
		cur.Set(nil)
		h.Frame()
		h.Release(pt)
		if len(checked) != 1 {
			t.Fatalf("nil swap mid-press dispatched check: %v", checked)
		}
	})
}

func TestAutoSaveSwitchNilFieldAndZeroIdleTimers(t *testing.T) {
	h := testkit.New(t, func() {
		toggle.AutoSaveSwitch(nil, toggle.AutoSaveSwitchOptions{
			Title: prop.Str("Missing"),
		})
	}, testkit.WithSize(260, 120), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	if !h.HasText("Current setting has not been loaded") {
		t.Fatalf("nil AutoSaveSwitch did not show unloaded state: %v", h.Texts())
	}
	h.Advance(time.Second)
	if motionPending(h) {
		t.Fatalf("nil AutoSaveSwitch left motion/timers pending: timers=%d", h.Timers())
	}

	// DynamicOn swapping from nil -> known -> nil stays clean and idle.
	f := status.PreferenceField[bool]{Known: true}
	cur := ui.NewSignal[*status.PreferenceField[bool]](nil)
	h2 := testkit.New(t, func() {
		ui.DynamicOn(cur.Get, func(field *status.PreferenceField[bool]) {
			toggle.AutoSaveSwitch(field, toggle.AutoSaveSwitchOptions{
				Title:  prop.Str("Dynamic"),
				OnSave: func(status.PreferenceChange) {},
			})
		})
	}, testkit.WithSize(260, 140))
	if _, ok := h2.AccessByRole(ui.RoleSwitch, "Dynamic"); ok {
		t.Fatal("nil field mounted switch")
	}
	cur.Set(&f)
	h2.Frame()
	switchAccess(t, h2, "Dynamic")
	cur.Set(nil)
	h2.Frame()
	if _, ok := h2.AccessByRole(ui.RoleSwitch, "Dynamic"); ok {
		t.Fatal("nil field left switch mounted")
	}
	h2.Advance(time.Second)
	if motionPending(h2) {
		t.Fatalf("swapped AutoSaveSwitch left timers pending: %d", h2.Timers())
	}
}

func TestAutoSaveSwitchRetryRejectsMouseAndSpaceVersionChange(t *testing.T) {
	for _, input := range []string{"mouse", "space"} {
		t.Run(input, func(t *testing.T) {
			field := status.PreferenceField[bool]{Ref: status.PreferenceRef{Target: "pref"}, Known: true}
			field.Edit(true)
			req1 := field.Begin("save").PreferenceRequest
			field.Receive(req1, status.SaveFailed, "save failed", "")

			var saves []status.PreferenceChange
			h := testkit.New(t, func() {
				toggle.AutoSaveSwitch(&field, toggle.AutoSaveSwitchOptions{
					Title:  prop.Str("AutoSave"),
					OnSave: func(ch status.PreferenceChange) { saves = append(saves, ch) },
				})
			}, testkit.WithSize(320, 180), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			retryBounds := h.MustAccessByRole(ui.RoleButton, "Retry save").Bounds
			pt := ui.Point{X: retryBounds.X + retryBounds.W/2, Y: retryBounds.Y + retryBounds.H/2}

			if input == "mouse" {
				h.Press(pt, 0)
			} else {
				if err := h.Focus("Retry save"); err != nil {
					t.Fatal(err)
				}
				h.KeyPress(0, ui.KeySpace)
			}

			// Edit the failed draft to a new version while Retry is held down.
			field.Edit(false)
			field.Refresh()
			h.Frame()

			if input == "mouse" {
				h.Release(pt)
			} else {
				h.KeyRelease(0, ui.KeySpace)
			}
			h.Frame()

			if len(saves) != 0 {
				t.Fatalf("%s hold across draft version edit dispatched stale save: %+v", input, saves)
			}

			// A fresh activation on the new unsaved version saves once cleanly.
			if input == "mouse" {
				h.ClickAt(pt)
			} else {
				h.KeyPress(0, ui.KeySpace)
				h.KeyRelease(0, ui.KeySpace)
			}
			h.Frame()
			if len(saves) != 1 {
				t.Fatalf("%s fresh retry after version change = %d saves, want 1", input, len(saves))
			}
		})
	}
}

func captureSwitchRect(h *testkit.Harness, r ui.Rect) []byte {
	img := h.Image()
	var out []byte
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			c := img.RGBAAt(x, y)
			out = append(out, c.R, c.G, c.B, c.A)
		}
	}
	return out
}
