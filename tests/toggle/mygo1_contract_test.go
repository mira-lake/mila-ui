package toggle_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

type funcBoolReader struct {
	get  func() bool
	peek func() bool
}

func (r funcBoolReader) Get() bool  { return r.get() }
func (r funcBoolReader) Peek() bool { return r.peek() }

func TestSwitchReadOnlyAndNilBindingsStaySafe(t *testing.T) {
	var typedNil *ui.Signal[bool]
	src := ui.NewSignal(true)
	derived := ui.NewMemo(func() bool { return src.Get() })
	changes := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			toggle.Switch(nil, toggle.SwitchOptions{Label: "NilSwitch"}).OnChange(func() { changes++ })
			toggle.Switch(typedNil, toggle.SwitchOptions{Label: "TypedNilSwitch"}).OnChange(func() { changes++ })
			toggle.Switch(derived, toggle.SwitchOptions{Label: "DerivedSwitch"}).OnChange(func() { changes++ })
		})
	}, testkit.WithSize(200, 180))

	if a := switchAccess(t, h, "NilSwitch"); !a.Disabled || a.Checked {
		t.Fatalf("nil switch: %+v", a)
	}
	if a := switchAccess(t, h, "TypedNilSwitch"); !a.Disabled || a.Checked {
		t.Fatalf("typed-nil switch: %+v", a)
	}
	if a := switchAccess(t, h, "DerivedSwitch"); !a.Disabled || !a.Checked {
		t.Fatalf("derived switch: %+v", a)
	}
	switchClick(t, h, "NilSwitch")
	switchClick(t, h, "TypedNilSwitch")
	switchClick(t, h, "DerivedSwitch")
	if changes != 0 || !src.Peek() {
		t.Fatalf("read-only switches mutated or fired OnChange: changes=%d src=%v", changes, src.Peek())
	}
	src.Set(false)
	h.Frame()
	if a := switchAccess(t, h, "DerivedSwitch"); a.Checked {
		t.Fatalf("derived switch did not follow reader update: %+v", a)
	}
}

func TestSwitchNonComparableValueReaderDoesNotPanic(t *testing.T) {
	val := ui.NewSignal(false)
	useDyn := ui.NewSignal(true)
	visible := ui.NewSignal(true)

	makeReader := func() ui.Reader[bool] {
		return funcBoolReader{get: val.Get, peek: val.Peek}
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Hidden(func() bool { return !visible.Get() }).Children(func() {
			toggle.Switch(makeReader(), toggle.SwitchOptions{Label: "StaticFuncReader", ReduceMotion: true})
			toggle.Switch(nil, toggle.SwitchOptions{
				Label:        "DynFuncReader",
				ReduceMotion: true,
				ValueFunc: func() ui.Reader[bool] {
					if useDyn.Get() {
						return makeReader()
					}
					return funcBoolReader{get: func() bool { return !val.Get() }, peek: func() bool { return !val.Peek() }}
				},
			})
		})
	}, testkit.WithSize(220, 160))

	if a := switchAccess(t, h, "StaticFuncReader"); !a.Disabled || a.Checked {
		t.Fatalf("static func reader initial: %+v", a)
	}
	if a := switchAccess(t, h, "DynFuncReader"); !a.Disabled || a.Checked {
		t.Fatalf("dyn func reader initial: %+v", a)
	}

	val.Set(true)
	h.Frame()
	if !switchAccess(t, h, "StaticFuncReader").Checked || !switchAccess(t, h, "DynFuncReader").Checked {
		t.Fatal("non-comparable value readers did not update display state")
	}

	useDyn.Set(false)
	h.Frame()
	if switchAccess(t, h, "DynFuncReader").Checked {
		t.Fatal("swapped non-comparable ValueFunc reader did not update display state")
	}

	visible.Set(false)
	h.Frame()
	visible.Set(true)
	h.Frame()
	val.Set(false)
	h.Frame()
	if switchAccess(t, h, "StaticFuncReader").Checked || !switchAccess(t, h, "DynFuncReader").Checked {
		t.Fatal("non-comparable readers diverged after hide/show")
	}
}

func TestSwitchAndSwitchRowInternalDisabledNeverClobbersChainedDisabled(t *testing.T) {
	for _, kind := range []string{"Switch", "SwitchRow"} {
		t.Run(kind, func(t *testing.T) {
			sig := ui.NewSignal(false)
			optDis := ui.NewSignal(true)
			useWritable := ui.NewSignal(false)
			changes := 0

			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
					ui.Button("Anchor")
					opts := toggle.SwitchOptions{
						Label:        "Locked",
						DisabledFunc: optDis.Get,
						ReduceMotion: true,
						ValueFunc: func() ui.Reader[bool] {
							if useWritable.Get() {
								return sig
							}
							return funcBoolReader{get: sig.Get, peek: sig.Peek}
						},
					}
					if kind == "Switch" {
						toggle.Switch(nil, opts).Disabled(true).OnChange(func() { changes++ })
					} else {
						toggle.SwitchRow(nil, toggle.SwitchRowOptions{
							Title:  "Locked",
							Switch: opts,
						}).Disabled(true).OnChange(func() { changes++ })
					}
				})
			}, testkit.WithSize(280, 140))

			// Toggle internal DisabledFunc true -> false AND read-only -> writable.
			optDis.Set(false)
			useWritable.Set(true)
			h.Frame()

			info := switchAccess(t, h, "Locked")
			if !info.Disabled {
				t.Fatalf("%s: internal DisabledFunc/ValueFunc clobbered caller-chained .Disabled(true)", kind)
			}
			for range 3 {
				h.Key(0, ui.KeyTab)
				if h.Focused("Locked") {
					t.Fatalf("%s: caller-disabled switch took Tab focus", kind)
				}
			}
			h.Key(0, ui.KeySpace)
			r := info.Bounds
			h.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			if sig.Peek() || changes != 0 {
				t.Fatalf("%s: caller-disabled switch mutated or fired OnChange: on=%v changes=%d", kind, sig.Peek(), changes)
			}
		})
	}
}

func TestSwitchAbortedDragReleaseDoesNotFallbackToClick(t *testing.T) {
	t.Run("busy true then false mid-drag", func(t *testing.T) {
		on := ui.NewSignal(false)
		busy := ui.NewSignal(false)
		changes := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				toggle.Switch(on, toggle.SwitchOptions{
					Label:        "AbortBusy",
					BusyFunc:     busy.Get,
					ReduceMotion: true,
				}).OnChange(func() { changes++ })
			})
		}, testkit.WithSize(160, 80))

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
					Label:        "AbortBounce",
					ReduceMotion: true,
				}).OnChange(func() { changes++ })
			})
		}, testkit.WithSize(160, 80))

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

func TestSwitchValueFuncNilGapAndConstantClosureZeroStaticEffects(t *testing.T) {
	sigA := ui.NewSignal(false)
	active := ui.NewSignal[ui.Reader[bool]](sigA)
	changes := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			toggle.Switch(nil, toggle.SwitchOptions{
				ValueFunc: active.Get,
				LabelFunc: func() string { return "Swappable" },
				BusyFunc:  func() bool { return false },
			}).OnChange(func() { changes++ })
		})
	}, testkit.WithSize(220, 120))

	r := switchAccess(t, h, "Swappable").Bounds
	pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}

	// Press on A, swap A -> nil -> A, then release: stale gesture must retire.
	h.Press(pt, 0)
	active.Set(nil)
	active.Set(sigA)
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
				toggle.Switch(on, toggle.SwitchOptions{Label: "Kept"}).OnChange(func() { changes++ })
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
					toggle.Switch(a, toggle.SwitchOptions{Label: "Alpha", ReduceMotion: true}).OnChange(func() { changesA++ })
					toggle.Switch(b, toggle.SwitchOptions{Label: "Beta", ReduceMotion: true}).OnChange(func() { changesB++ })
				})
			}, testkit.WithSize(200, 140))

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
					Label:        "Symbolic",
					OnColor:      s.Palette.Accent,
					ReduceMotion: true,
				})
			})
		})
	}, testkit.WithSize(160, 80), testkit.WithMode(theme.AppearanceLight))

	// Reference switch rendered directly under customTheme from frame 1.
	refOn := ui.NewSignal(true)
	ref := testkit.New(t, func() {
		ui.Themed(customTheme).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				toggle.Switch(refOn, toggle.SwitchOptions{
					Label:        "Symbolic",
					OnColor:      s.Palette.Accent,
					ReduceMotion: true,
				})
			})
		})
	}, testkit.WithSize(160, 80), testkit.WithMode(theme.AppearanceLight))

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
	t.Run("retry press on A then swap to B blocks both and fresh click on B saves once", func(t *testing.T) {
		fieldA := status.PreferenceField[bool]{Ref: status.PreferenceRef{Target: "a"}, Known: true}
		fieldB := status.PreferenceField[bool]{Ref: status.PreferenceRef{Target: "b"}, Known: true}
		// Put both A and B into SaveFailed so the Retry button stays mounted across swap.
		fieldA.Edit(true)
		reqA := fieldA.Begin("save").PreferenceRequest
		fieldA.Receive(reqA, status.SaveFailed, "fail A", "")
		fieldB.Edit(true)
		reqB := fieldB.Begin("save").PreferenceRequest
		fieldB.Receive(reqB, status.SaveFailed, "fail B", "")

		cur := ui.NewSignal(&fieldA)
		rev := ui.NewSignal(0)
		var saved []string
		h := testkit.New(t, func() {
			toggle.AutoSaveSwitch(nil, toggle.AutoSaveSwitchOptions{
				FieldFunc: func() *status.PreferenceField[bool] {
					_ = rev.Get()
					return cur.Get()
				},
				Title:        "AutoSave",
				ReduceMotion: true,
				OnSave:       func(ch status.PreferenceChange) { saved = append(saved, ch.Ref.Target) },
			})
		}, testkit.WithSize(300, 180))
		h.SetLocale("en")
		h.Frame()

		retryBounds := h.MustAccessByRole(ui.RoleButton, "Retry save").Bounds
		pt := ui.Point{X: retryBounds.X + retryBounds.W/2, Y: retryBounds.Y + retryBounds.H/2}

		// Press Retry on A, swap FieldFunc directly to B, release: zero saves on A or B.
		h.Press(pt, 0)
		cur.Set(&fieldB)
		h.Release(pt)
		if len(saved) != 0 || fieldA.State != status.SaveFailed || fieldB.State != status.SaveFailed {
			t.Fatalf("retry swap A->B dispatched stale save: saved=%v A=%v B=%v", saved, fieldA.State, fieldB.State)
		}

		// Fresh click on B dispatches B exactly once.
		h.ClickAt(pt)
		if len(saved) != 1 || saved[0] != "b" {
			t.Fatalf("fresh retry on B saved=%v, want [b]", saved)
		}
	})

	t.Run("retry same request swaps OnSaveFunc callback and blocks closed/nil/new-request", func(t *testing.T) {
		fieldA := status.PreferenceField[bool]{Ref: status.PreferenceRef{Target: "a"}, Known: true}
		fieldA.Edit(true)
		req1 := fieldA.Begin("save").PreferenceRequest
		fieldA.Receive(req1, status.SaveFailed, "err1", "")

		cur := ui.NewSignal(&fieldA)
		rev := ui.NewSignal(0)
		var cbLog []string
		cbSig := ui.NewSignalFunc(func(ch status.PreferenceChange) { cbLog = append(cbLog, "cb1:"+ch.Ref.Target) }, nil)

		h := testkit.New(t, func() {
			toggle.AutoSaveSwitch(nil, toggle.AutoSaveSwitchOptions{
				FieldFunc: func() *status.PreferenceField[bool] {
					_ = rev.Get()
					return cur.Get()
				},
				Title:        "AutoSave",
				ReduceMotion: true,
				OnSaveFunc:   cbSig.Get,
			})
		}, testkit.WithSize(300, 180))
		h.SetLocale("en")
		h.Frame()

		retryBounds := h.MustAccessByRole(ui.RoleButton, "Retry save").Bounds
		pt := ui.Point{X: retryBounds.X + retryBounds.W/2, Y: retryBounds.Y + retryBounds.H/2}

		// Same request, swapped OnSaveFunc mid-press -> invokes new callback once.
		h.Press(pt, 0)
		cbSig.Set(func(ch status.PreferenceChange) { cbLog = append(cbLog, "cb2:"+ch.Ref.Target) })
		h.Release(pt)
		if len(cbLog) != 1 || cbLog[0] != "cb2:a" {
			t.Fatalf("same-request callback swap: cbLog=%v, want [cb2:a]", cbLog)
		}

		// Fail the new request (Request #2), press Retry, replace with Request #3 failure mid-press -> blocked.
		req2 := fieldA.PendingRequest()
		fieldA.Receive(req2, status.SaveFailed, "err2", "")
		rev.Set(rev.Peek() + 1)
		h.Frame()
		h.Press(pt, 0)
		req3 := fieldA.Begin("save").PreferenceRequest
		fieldA.Receive(req3, status.SaveFailed, "err3", "")
		rev.Set(rev.Peek() + 1)
		h.Release(pt)
		if len(cbLog) != 1 {
			t.Fatalf("request replacement mid-press dispatched retry: %v", cbLog)
		}

		// Close field mid-press -> blocked.
		h.Press(pt, 0)
		fieldA.Close()
		rev.Set(rev.Peek() + 1)
		h.Release(pt)
		if len(cbLog) != 1 {
			t.Fatalf("closed field mid-press dispatched retry: %v", cbLog)
		}
	})

	t.Run("check press on A then swap to B blocks both and same-request callback swap works", func(t *testing.T) {
		fieldA := status.PreferenceField[bool]{Ref: status.PreferenceRef{Target: "a"}, Known: true}
		fieldB := status.PreferenceField[bool]{Ref: status.PreferenceRef{Target: "b"}, Known: true}
		fieldA.Edit(true)
		reqA := fieldA.Begin("save").PreferenceRequest
		fieldA.Receive(reqA, status.SaveUnknown, "unk A", "")
		fieldB.Edit(true)
		reqB := fieldB.Begin("save").PreferenceRequest
		fieldB.Receive(reqB, status.SaveUnknown, "unk B", "")

		cur := ui.NewSignal(&fieldA)
		rev := ui.NewSignal(0)
		var checked []string
		checkCb := ui.NewSignalFunc(func(r status.PreferenceRequest) { checked = append(checked, "c1:"+r.Ref.Target) }, nil)

		h := testkit.New(t, func() {
			toggle.AutoSaveSwitch(nil, toggle.AutoSaveSwitchOptions{
				FieldFunc: func() *status.PreferenceField[bool] {
					_ = rev.Get()
					return cur.Get()
				},
				Title:        "AutoSave",
				ReduceMotion: true,
				OnSave:       func(status.PreferenceChange) {},
				OnCheckFunc:  checkCb.Get,
			})
		}, testkit.WithSize(300, 180))
		h.SetLocale("en")
		h.Frame()

		checkBounds := h.MustAccessByRole(ui.RoleButton, "Check save result").Bounds
		pt := ui.Point{X: checkBounds.X + checkBounds.W/2, Y: checkBounds.Y + checkBounds.H/2}

		// Press Check on A, swap directly to B, release -> zero checks on A or B.
		h.Press(pt, 0)
		cur.Set(&fieldB)
		h.Release(pt)
		if len(checked) != 0 {
			t.Fatalf("check swap A->B dispatched stale check: %v", checked)
		}

		// Press Check on B, swap OnCheckFunc mid-press (same request) -> calls new callback once for B.
		h.Press(pt, 0)
		checkCb.Set(func(r status.PreferenceRequest) { checked = append(checked, "c2:"+r.Ref.Target) })
		h.Release(pt)
		if len(checked) != 1 || checked[0] != "c2:b" {
			t.Fatalf("same-request check callback swap: checked=%v, want [c2:b]", checked)
		}

		// Press Check on B, swap to nil mid-press -> blocked.
		h.Press(pt, 0)
		cur.Set(nil)
		h.Release(pt)
		if len(checked) != 1 {
			t.Fatalf("nil swap mid-press dispatched check: %v", checked)
		}
	})
}

func TestAutoSaveSwitchNilFieldAndZeroIdleTimers(t *testing.T) {
	h := testkit.New(t, func() {
		toggle.AutoSaveSwitch(nil, toggle.AutoSaveSwitchOptions{
			Title:        "Missing",
			ReduceMotion: true,
		})
	}, testkit.WithSize(260, 120))
	h.SetLocale("en")
	if !h.HasText("Current setting has not been loaded") {
		t.Fatalf("nil AutoSaveSwitch did not show unloaded state: %v", h.Texts())
	}
	h.Advance(time.Second)
	if motionPending(h) {
		t.Fatalf("nil AutoSaveSwitch left motion/timers pending: timers=%d", h.Timers())
	}

	// FieldFunc swapping from nil -> known -> nil stays clean and idle.
	f := status.PreferenceField[bool]{Known: true}
	cur := ui.NewSignal[*status.PreferenceField[bool]](nil)
	h2 := testkit.New(t, func() {
		toggle.AutoSaveSwitch(nil, toggle.AutoSaveSwitchOptions{
			FieldFunc: cur.Get,
			Title:     "Dynamic",
			OnSave:    func(status.PreferenceChange) {},
		})
	}, testkit.WithSize(260, 140))
	if _, ok := h2.AccessByRole(ui.RoleSwitch, "Dynamic"); ok {
		t.Fatal("nil FieldFunc mounted switch")
	}
	cur.Set(&f)
	h2.Frame()
	switchAccess(t, h2, "Dynamic")
	cur.Set(nil)
	h2.Frame()
	if _, ok := h2.AccessByRole(ui.RoleSwitch, "Dynamic"); ok {
		t.Fatal("nil FieldFunc left switch mounted")
	}
	h2.Advance(time.Second)
	if motionPending(h2) {
		t.Fatalf("swapped AutoSaveSwitch left timers pending: %d", h2.Timers())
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
