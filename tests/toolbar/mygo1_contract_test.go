package toolbar_test

import (
	"bytes"
	"fmt"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestToolbarStateWindowFreeAndFirstReadTracking(t *testing.T) {
	// Window-free operations on nil, zero, and constructed State must never panic.
	var nilState *toolbar.State
	if nilState.IsMoreOpen() {
		t.Fatal("nil State reported MoreOpen")
	}
	nilState.SetMoreOpen(true)
	nilState.Close()

	var zero toolbar.State
	if zero.IsMoreOpen() {
		t.Fatal("zero State reported MoreOpen")
	}
	zero.SetMoreOpen(true)
	if !zero.IsMoreOpen() {
		t.Fatal("zero State SetMoreOpen(true) did not stick")
	}
	zero.Close()
	if zero.IsMoreOpen() {
		t.Fatal("zero State Close did not clear MoreOpen")
	}

	st := toolbar.NewState()
	var seen []bool
	h := testkit.New(t, func() {
		ui.Effect(func() {
			seen = append(seen, st.IsMoreOpen())
		})
	}, testkit.WithSize(200, 100))
	if len(seen) != 1 || seen[0] {
		t.Fatalf("initial IsMoreOpen trace = %v, want [false]", seen)
	}
	st.SetMoreOpen(true)
	h.Frame()
	if len(seen) != 2 || !seen[1] {
		t.Fatalf("IsMoreOpen did not establish first-read dependency: %v", seen)
	}
}

func TestToolbarZeroFrameKeepFocusAndSecondaryButtonCapture(t *testing.T) {
	for _, btn := range []int{1, 2} {
		t.Run(fmt.Sprintf("button=%d", btn), func(t *testing.T) {
			ancDis := ui.NewSignal(false)
			var calls []string
			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
					ui.Button("FocusHost")
					ui.Column().KeepFocus().Disabled(ancDis).Children(func() {
						toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{
							{ID: "a", Label: "Alpha", ShowLabel: true, OnClick: func() { calls = append(calls, "a") }},
							{ID: "b", Label: "Beta", ShowLabel: true, OnClick: func() { calls = append(calls, "b") }},
						}}}, toolbar.Options{Width: 320})
					})
				})
			}, testkit.WithSize(400, 160), testkit.WithReduceMotion(true))
			tt := h.Tester

			tt.Key(0, ui.KeyTab)
			if !tt.Focused("FocusHost") {
				t.Fatal("FocusHost did not take focus")
			}
			ra := mustAccess(t, tt, ui.RoleButton, "Alpha").Bounds
			rb := mustAccess(t, tt, ui.RoleButton, "Beta").Bounds
			pa := ui.Point{X: ra.X + ra.W/2, Y: ra.Y + ra.H/2}
			pb := ui.Point{X: rb.X + rb.W/2, Y: rb.Y + rb.H/2}

			// Secondary/middle press on Beta while primary is held on Alpha must not fire Beta.
			tt.Press(pa, 0)
			tt.PressButton(pb, btn, 0)
			tt.Release(pb)
			tt.ReleaseButton(pb, btn)
			if len(calls) != 0 {
				t.Fatalf("button=%d capture activated sibling button: %v", btn, calls)
			}
			if !tt.Focused("FocusHost") {
				t.Fatalf("button=%d capture disturbed FocusHost", btn)
			}

			// Zero-frame KeepFocus ancestor disable must block activation and preserve focus.
			tt.Press(pa, 0)
			ancDis.Set(true)
			tt.Release(pa)
			if len(calls) != 0 {
				t.Fatalf("zero-frame KeepFocus ancestor disable fired action: %v", calls)
			}
			if !tt.Focused("FocusHost") {
				t.Fatal("KeepFocus toolbar button stole focus")
			}
		})
	}
}

func TestToolbarOverflowAndInlineSubmenuSecondaryButtonCapture(t *testing.T) {
	for _, btn := range []int{1, 2} {
		t.Run(fmt.Sprintf("overflow-button=%d", btn), func(t *testing.T) {
			st := toolbar.NewState()
			chk := ui.NewSignal(false)
			var actions []string
			h := testkit.New(t, func() {
				toolbar.Toolbar(st, []toolbar.Group{{Items: []toolbar.Item{
					{ID: "first", Label: "First", OnClick: func() { actions = append(actions, "first") }},
					{ID: "second", Label: "Second", Checked: chk, OnClick: func() { actions = append(actions, "second") }},
					{ID: "sub", Label: "SubBranch", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "leaf", Label: "SubLeaf"}}}}},
				}}}, toolbar.Options{
					Width:     36,
					MoreLabel: prop.Str("More"),
					OnAction:  func(id string) { actions = append(actions, "act:"+id) },
				})
			}, testkit.WithSize(460, 320), testkit.WithReduceMotion(true))
			tt := h.Tester

			mustClick(t, tt, "More")
			if !st.IsMoreOpen() {
				t.Fatal("More menu did not open")
			}

			// 1. Leaf capture: press primary on First, press secondary/middle on Second,
			//    release primary on Second, then release secondary/middle.
			//    Menu must stay open (native choose blocked), Checked untouched, zero actions.
			ra := mustAccess(t, tt, ui.RoleMenuItem, "First").Bounds
			rb := mustAccess(t, tt, ui.RoleMenuItemCheckBox, "Second").Bounds
			pa := ui.Point{X: ra.X + ra.W/2, Y: ra.Y + ra.H/2}
			pb := ui.Point{X: rb.X + rb.W/2, Y: rb.Y + rb.H/2}
			tt.Press(pa, 0)
			tt.PressButton(pb, btn, 0)
			tt.Release(pb)
			tt.ReleaseButton(pb, btn)
			if !st.IsMoreOpen() || chk.Peek() || len(actions) != 0 {
				t.Fatalf("overflow leaf button=%d capture broke menu: open=%v chk=%v actions=%v", btn, st.IsMoreOpen(), chk.Peek(), actions)
			}

			// 2. Submenu branch capture: press primary on First, press secondary/middle on
			//    SubBranch, release primary on SubBranch, release secondary/middle.
			//    SubLeaf must NOT open and More menu must stay open.
			rs := mustAccess(t, tt, ui.RoleMenuItem, "SubBranch").Bounds
			ps := ui.Point{X: rs.X + rs.W/2, Y: rs.Y + rs.H/2}
			tt.Press(pa, 0)
			tt.PressButton(ps, btn, 0)
			tt.Release(ps)
			tt.ReleaseButton(ps, btn)
			if !st.IsMoreOpen() || tt.HasText("SubLeaf") || len(actions) != 0 {
				t.Fatalf("overflow submenu button=%d capture opened submenu or closed menu: open=%v hasSub=%v actions=%v", btn, st.IsMoreOpen(), tt.HasText("SubLeaf"), actions)
			}
		})

		t.Run(fmt.Sprintf("inline-submenu-button=%d", btn), func(t *testing.T) {
			chk := ui.NewSignal(false)
			var actions []string
			h := testkit.New(t, func() {
				toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{{
					ID:    "view",
					Label: "View",
					Children: []menu.MenuGroup{{Items: []menu.Entry{
						{ID: "one", Label: "One"},
						{ID: "two", Label: "Two", Checked: chk},
					}}},
				}}}}, toolbar.Options{
					Width:    280,
					OnAction: func(id string) { actions = append(actions, id) },
				})
			}, testkit.WithSize(460, 320), testkit.WithReduceMotion(true))
			tt := h.Tester

			mustClick(t, tt, "View")
			ra := mustAccess(t, tt, ui.RoleMenuItem, "One").Bounds
			rb := mustAccess(t, tt, ui.RoleMenuItemCheckBox, "Two").Bounds
			pa := ui.Point{X: ra.X + ra.W/2, Y: ra.Y + ra.H/2}
			pb := ui.Point{X: rb.X + rb.W/2, Y: rb.Y + rb.H/2}
			tt.Press(pa, 0)
			tt.PressButton(pb, btn, 0)
			tt.Release(pb)
			tt.ReleaseButton(pb, btn)
			if chk.Peek() || len(actions) != 0 {
				t.Fatalf("inline submenu button=%d capture mutated or dispatched: chk=%v actions=%v", btn, chk.Peek(), actions)
			}
		})
	}
}

func TestToolbarSameDispatchHostSwapBlocksOldCommandAndMore(t *testing.T) {
	stA := toolbar.NewState()
	stB := toolbar.NewState()
	owner := ui.NewSignal(stA)
	swapOnUp := false
	var calls []string

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12)).ObserveInput(func(ev ui.InputEvent) {
			if swapOnUp && ev.Kind == ui.InputPointerUp && ev.Button == 0 {
				swapOnUp = false
				owner.Set(stB)
			}
		}).Children(func() {
			ui.DynamicOn(owner.Get, func(st *toolbar.State) {
				toolbar.Toolbar(st, []toolbar.Group{{Items: []toolbar.Item{
					{ID: "run", Label: "Run", ShowLabel: true, Pinned: true, OnClick: func() { calls = append(calls, "run") }},
					{ID: "extra", Label: "Extra folded item", OnClick: func() { calls = append(calls, "extra") }},
				}}}, toolbar.Options{
					Width:     110,
					MoreLabel: prop.Str("More"),
					OnAction:  func(id string) { calls = append(calls, "act:"+id) },
				})
			})
		})
	}, testkit.WithSize(400, 260), testkit.WithReduceMotion(true))
	tt := h.Tester

	// 1. Inline command pressed on A, host swapped A->B in same PointerUp dispatch:
	//    old command must NOT fire and B must stay closed.
	rRun := mustAccess(t, tt, ui.RoleButton, "Run").Bounds
	pRun := ui.Point{X: rRun.X + rRun.W/2, Y: rRun.Y + rRun.H/2}
	tt.Press(pRun, 0)
	swapOnUp = true
	tt.Release(pRun)
	tt.Frame()
	if len(calls) != 0 || stB.IsMoreOpen() {
		t.Fatalf("same-dispatch host swap fired old inline command: calls=%v moreB=%v", calls, stB.IsMoreOpen())
	}

	// 2. Overflow menu open on B, press folded leaf, swap B->A in same PointerUp dispatch:
	//    old overflow command must NOT fire and A must stay closed.
	mustClick(t, tt, "More")
	rExtra := mustAccess(t, tt, ui.RoleMenuItem, "Extra folded item").Bounds
	pExtra := ui.Point{X: rExtra.X + rExtra.W/2, Y: rExtra.Y + rExtra.H/2}
	tt.Press(pExtra, 0)
	owner.Set(stA)
	tt.Release(pExtra)
	tt.Frame()
	if len(calls) != 0 || stA.IsMoreOpen() {
		t.Fatalf("same-dispatch host swap fired old overflow item: calls=%v moreA=%v", calls, stA.IsMoreOpen())
	}
}

func TestToolbarInlineSubmenuCheckboxesLiveSyncExternalSignalsAndSingleFlipAfterReorder(t *testing.T) {
	lvl1 := ui.NewSignal(false)
	lvl2 := ui.NewSignal(false)
	other := ui.NewSignal(false)
	reordered := ui.NewSignal(false)
	var actions []string

	groups := func() []toolbar.Group {
		nestedItems := []menu.Entry{
			{ID: "nested-other", Label: "NestedOther", Checked: other, Control: menu.MenuControlCheckbox},
			{ID: "nested-target", Label: "NestedTarget", Checked: lvl2, Control: menu.MenuControlCheckbox},
		}
		if reordered.Get() {
			nestedItems[0], nestedItems[1] = nestedItems[1], nestedItems[0]
		}
		return []toolbar.Group{{Items: []toolbar.Item{{
			ID:    "opts",
			Label: "Options",
			Children: []menu.MenuGroup{{Items: []menu.Entry{
				{ID: "top-chk", Label: "TopCheck", Checked: lvl1, Control: menu.MenuControlCheckbox},
				{ID: "sub", Label: "NestedGroup", Children: []menu.MenuGroup{{Items: nestedItems}}},
			}}},
		}}}}
	}

	h := testkit.New(t, func() {
		toolbar.Toolbar(nil, groups, toolbar.Options{
			Width:    260,
			OnAction: func(id string) { actions = append(actions, id) },
		})
	}, testkit.WithSize(560, 320), testkit.WithReduceMotion(true))
	tt := h.Tester

	// Open Options and hover NestedGroup so both level-1 and level-2 checkboxes are mounted.
	mustClick(t, tt, "Options")
	subRow := mustAccess(t, tt, ui.RoleMenuItem, "NestedGroup").Bounds
	tt.MoveTo(ui.Point{X: subRow.X + subRow.W/2, Y: subRow.Y + subRow.H/2})
	tt.Advance(250 * time.Millisecond)

	if mustAccess(t, tt, ui.RoleMenuItemCheckBox, "TopCheck").Checked || mustAccess(t, tt, ui.RoleMenuItemCheckBox, "NestedTarget").Checked {
		t.Fatal("initial projected checkboxes should be unchecked")
	}

	// Mutate both external signals while the menu stays open: AX Checked must update live.
	lvl1.Set(true)
	lvl2.Set(true)
	tt.Frame()
	if !mustAccess(t, tt, ui.RoleMenuItemCheckBox, "TopCheck").Checked {
		t.Fatal("level-1 projected checkbox did not live-sync external signal update")
	}
	if !mustAccess(t, tt, ui.RoleMenuItemCheckBox, "NestedTarget").Checked {
		t.Fatal("level-2 projected checkbox did not live-sync external signal update")
	}

	// Reorder nested items while open, then click NestedTarget: must toggle lvl2 ONCE (true->false)
	// without touching sibling 'other', and dispatch "nested-target".
	reordered.Set(true)
	tt.Frame()
	mustClick(t, tt, "NestedTarget")
	if lvl2.Peek() || other.Peek() || len(actions) != 1 || actions[0] != "nested-target" {
		t.Fatalf("post-reorder click wrong target or double-flipped: lvl2=%v other=%v actions=%v", lvl2.Peek(), other.Peek(), actions)
	}
}

func TestToolbarOverflowSubmenuSideClampCoalescesReverseSample(t *testing.T) {
	st := toolbar.NewState()
	padLeft := ui.NewSignal[float32](20)
	h := testkit.New(t, func() {
		ui.Row().Style(
			s.Size(s.Fill, s.Fill),
			s.Dynamic(func() s.Attr { return s.Padding(12, 12, 12, padLeft.Get()) }),
		).Children(func() {
			toolbar.Toolbar(st, []toolbar.Group{{Items: []toolbar.Item{{
				ID:    "branch",
				Label: "Branch",
				Children: []menu.MenuGroup{{Items: []menu.Entry{
					{ID: "item", Label: "Wide submenu action item"},
				}}},
			}}}}, toolbar.Options{
				Width:     36,
				MenuWidth: 220,
				MoreLabel: prop.Str("More"),
				OnAction:  func(string) {},
			})
		})
	}, testkit.WithSize(520, 280), testkit.WithReduceMotion(true))
	tt := h.Tester

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyRight)
	baseBounds := mustAccess(t, tt, ui.RoleMenuItem, "Wide submenu action item").Bounds

	// Push near right edge so side clamp samples a non-zero offset, then restore
	// padLeft so the submenu settles back to its original X without a stuck shift.
	padLeft.Set(340)
	tt.Frame()
	padLeft.Set(20)
	tt.Frame()
	tt.Frame()
	restoredBounds := mustAccess(t, tt, ui.RoleMenuItem, "Wide submenu action item").Bounds
	if math.Abs(float64(restoredBounds.X-baseBounds.X)) > 1 {
		t.Fatalf("reverse clamp 0->offset->0 committed stale shift: baseX=%g restoredX=%g", baseBounds.X, restoredBounds.X)
	}
}

func TestToolbarDisabledContractAndConstPropsZeroStaticEffects(t *testing.T) {
	fires := 0
	rev := ui.NewSignal(0)
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			return toolbar.Toolbar(nil, func() []toolbar.Group {
				_ = rev.Get()
				return []toolbar.Group{{Items: []toolbar.Item{
					{ID: "run", Label: "Run", Icon: icons.Play(), ShowLabel: true, OnClick: func() { fires++ }},
				}}}
			}, toolbar.Options{
				Label:           prop.Str("Actions"),
				MoreLabel:       prop.Str("More"),
				FontSize:        14,
				Size:            theme.ControlMedium,
				Align:           toolbar.AlignStart,
				Chrome:          false,
				Width:           240,
				MenuWidth:       200,
				MenuMaxHeight:   300,
				OverflowSummary: toolbar.OverflowSummaryDot,
				OnAction:        func(string) { fires++ },
			})
		},
		ChurnInternal: func(h *testkit.Harness) {
			rev.Set(rev.Peek() + 1)
		},
		Trigger: func(h *testkit.Harness) {
			if btn, ok := h.AccessByRole(ui.RoleButton, "Run"); ok {
				h.ClickAt(testkit.AccessCenter(btn))
			}
		},
		Fires: func() int { return fires },
	})
}

func TestToolbarDynamicThemedSubtreeAndPurePaintSwitchTravel(t *testing.T) {
	subTheme := ui.NewSignal(theme.Theme(false))
	on := ui.NewSignal(false)
	reduce := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Themed(subTheme).Children(func() {
			theme.WithReducedMotion(reduce, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12)).Children(func() {
					toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{
						{ID: "sw", Label: "Auto", Checked: on, Switch: true},
					}}}, toolbar.Options{Width: 200})
				})
			})
		})
	}, testkit.WithSize(320, 120))
	tt := h.Tester

	before := bytes.Clone(tt.Image().Pix)
	subTheme.Set(theme.Theme(true))
	tt.Frame()
	tt.Frame()
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("dynamic ui.Themed switch did not repaint toolbar")
	}

	// 1. Switch thumb travel must stay pure-paint (Made == 0, Measured == 0) and settle cleanly.
	on.Set(true)
	tt.Frame()
	h.AssertBudget("switch-travel", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		tt.Advance(60 * time.Millisecond)
		tt.Advance(100 * time.Millisecond)
	})
	tt.Advance(time.Second)
	if tt.Timers() != 0 || tt.Animating() {
		t.Fatalf("settled toolbar switch left pending work: timers=%d animating=%v", tt.Timers(), tt.Animating())
	}

	// 2. Immediate stop: start a fresh switch animation, then flip ReduceMotion=true
	//    mid-travel and verify animation stops IMMEDIATELY (without advancing 1s).
	on.Set(false)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("expected active switch animation before ReduceMotion stop")
	}
	reduce.Set(true)
	tt.Frame()
	if tt.Animating() || tt.Timers() != 0 {
		t.Fatalf("ReduceMotion did not immediately stop switch motion: animating=%v timers=%d", tt.Animating(), tt.Timers())
	}
}

func TestToolbarReadOnlyCheckedReaderIsDisabledAndLiveSynced(t *testing.T) {
	backing := ui.NewSignal(false)
	readOnly := ui.NewMemo(func() bool { return backing.Get() })
	calls := 0
	h := testkit.New(t, func() {
		toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{
			{ID: "pin", Label: "Pin", Checked: readOnly, OnClick: func() { calls++ }},
			{ID: "sw", Label: "Mode", Checked: readOnly, Switch: true, OnClick: func() { calls++ }},
		}}}, toolbar.Options{Width: 320})
	}, testkit.WithSize(400, 140), testkit.WithReduceMotion(true))
	tt := h.Tester

	pin := mustAccess(t, tt, ui.RoleToggleButton, "Pin")
	sw := mustAccess(t, tt, ui.RoleSwitch, "Mode")
	if !pin.Disabled || !sw.Disabled || pin.Checked || sw.Checked {
		t.Fatalf("read-only bindings initial state wrong: pin=%+v sw=%+v", pin, sw)
	}
	tt.ClickAt(ui.Point{X: pin.Bounds.X + pin.Bounds.W/2, Y: pin.Bounds.Y + pin.Bounds.H/2})
	tt.ClickAt(ui.Point{X: sw.Bounds.X + sw.Bounds.W/2, Y: sw.Bounds.Y + sw.Bounds.H/2})
	if calls != 0 || backing.Peek() {
		t.Fatalf("read-only bindings mutated or fired callbacks: calls=%d backing=%t", calls, backing.Peek())
	}

	backing.Set(true)
	tt.Frame()
	if !mustAccess(t, tt, ui.RoleToggleButton, "Pin").Checked || !mustAccess(t, tt, ui.RoleSwitch, "Mode").Checked {
		t.Fatal("read-only bindings did not live-sync backing signal changes")
	}
}

func TestToolbarMidPressDisableReenableDoesNotResurrectClick(t *testing.T) {
	ancDis := ui.NewSignal(false)
	toggleSig := ui.NewSignal(false)
	clicks := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12)).KeepFocus().Disabled(ancDis).Children(func() {
			toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{
				{ID: "save", Label: "Save", OnClick: func() { clicks++ }},
				{ID: "auto", Label: "Auto", Checked: toggleSig, Switch: true, OnClick: func() { clicks++ }},
			}}}, toolbar.Options{Width: 320})
		})
	}, testkit.WithSize(400, 140), testkit.WithReduceMotion(true))
	tt := h.Tester

	savePt := testkit.AccessCenter(mustAccess(t, tt, ui.RoleButton, "Save"))
	swPt := testkit.AccessCenter(mustAccess(t, tt, ui.RoleSwitch, "Auto"))

	// Press -> disable -> frame -> re-enable -> frame -> release must NOT resurrect click.
	tt.Press(savePt, 0)
	ancDis.Set(true)
	tt.Frame()
	ancDis.Set(false)
	tt.Frame()
	tt.Release(savePt)
	tt.Frame()

	tt.Press(swPt, 0)
	ancDis.Set(true)
	tt.Frame()
	ancDis.Set(false)
	tt.Frame()
	tt.Release(swPt)
	tt.Frame()

	if clicks != 0 || toggleSig.Peek() {
		t.Fatalf("mid-press disable/re-enable resurrected toolbar activation: clicks=%d toggle=%v", clicks, toggleSig.Peek())
	}

	// Normal clicks work afterward.
	tt.ClickAt(savePt)
	tt.ClickAt(swPt)
	if clicks != 2 || !toggleSig.Peek() {
		t.Fatalf("normal clicks after canceled presses failed: clicks=%d toggle=%v", clicks, toggleSig.Peek())
	}
}
