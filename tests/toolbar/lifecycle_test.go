package toolbar_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestInlineValueBecomingUnavailableDuringPress(t *testing.T) {
	for _, tc := range []struct {
		name     string
		role     ui.AccessRole
		isSwitch bool
	}{
		{"toggle", ui.RoleToggleButton, false},
		{"switch", ui.RoleSwitch, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state toolbar.State
			checked := ui.NewSignal(false)
			busy := ui.NewSignal(false)
			calls := 0
			h := testkit.New(t, func() {
				toolbar.Toolbar(&state, func() []toolbar.Group {
					item := toolbar.Item{
						ID: "pin", Label: "Pin", ShowLabel: true, Checked: checked,
						Switch: tc.isSwitch, Busy: busy.Get(), OnClick: func() { calls++ },
					}
					return []toolbar.Group{{ID: "actions", Items: []toolbar.Item{item}}}
				}, toolbar.Options{Width: 260})
			}, testkit.WithSize(300, 100))
			tt := h.Tester
			r := mustAccess(t, tt, tc.role, "Pin").Bounds
			pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
			tt.Press(pt, 0)
			busy.Set(true)
			tt.Release(pt)
			item := mustAccess(t, tt, tc.role, "Pin")
			if checked.Peek() || item.Checked || !item.Disabled || calls != 0 {
				t.Fatalf("busy release: checked=%v, access=%+v, callbacks=%d", checked.Peek(), item, calls)
			}
			busy.Set(false)
			tt.Frame()
			mustClick(t, tt, "Pin")
			if !checked.Peek() || calls != 1 {
				t.Fatalf("ready click: checked=%v, callbacks=%d", checked.Peek(), calls)
			}
		})
	}
}

func TestToolbarMoreKeyDoesNotCollideWithAction(t *testing.T) {
	var calls []string
	h := testkit.New(t, func() {
		toolbar.Toolbar(nil, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
			{ID: "mila-toolbar-more", Label: "Original action", Icon: icons.Play()},
			{ID: "other", Label: "Secondary action with a long label"},
		}}}, toolbar.Options{Width: 76, OnAction: func(id string) { calls = append(calls, id) }})
	}, testkit.WithSize(400, 240))
	tt := h.Tester
	tt.SetLocale("en")
	mustClick(t, tt, "Original action")
	mustClick(t, tt, "More actions")
	mustClick(t, tt, "Secondary action with a long label")
	if !slices.Equal(calls, []string{"mila-toolbar-more", "other"}) {
		t.Fatalf("dispatched %v", calls)
	}
}

func TestToolbarHostReplacementCancelsPopupAndPress(t *testing.T) {
	type host struct {
		bar   toolbar.State
		calls []string
	}
	first, second := new(host), new(host)
	current := ui.NewSignal(first)
	h := testkit.New(t, func() {
		ui.DynamicOn(current.Get, func(cur *host) {
			toolbar.Toolbar(&cur.bar, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
				{ID: "run", Label: "Run"},
				{ID: "target", Label: "Target", Children: []menu.MenuGroup{{ID: "env", Items: []menu.Entry{
					{ID: "stage", Label: "Staging"},
				}}}},
			}}}, toolbar.Options{
				Width:    300,
				OnAction: func(id string) { cur.calls = append(cur.calls, id) },
			})
		})
	}, testkit.WithSize(400, 240))
	tt := h.Tester
	mustClick(t, tt, "Target")
	mustAccess(t, tt, ui.RoleMenuItem, "Staging")

	current.Set(second)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Staging"); ok {
		t.Fatal("replacement inherited previously open inline menu")
	}

	run := mustAccess(t, tt, ui.RoleButton, "Run").Bounds
	pt := ui.Point{X: run.X + run.W/2, Y: run.Y + run.H/2}
	tt.Press(pt, 0)
	current.Set(first)
	tt.Frame()
	tt.Release(pt)
	if len(first.calls)+len(second.calls) != 0 {
		t.Fatalf("press crossed host replacement: first=%v second=%v", first.calls, second.calls)
	}
	mustClick(t, tt, "Run")
	if !slices.Equal(first.calls, []string{"run"}) {
		t.Fatalf("fresh activation dispatched %v", first.calls)
	}
}

func TestToolbarFocusRecoversWhenCurrentItemBecomesUnavailable(t *testing.T) {
	unavailable := ui.NewSignal(false)
	h := testkit.New(t, func() {
		toolbar.Toolbar(nil, func() []toolbar.Group {
			return []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
				{ID: "first", Label: "First", Busy: unavailable.Get()},
				{ID: "middle", Label: "Middle"},
				{ID: "last", Label: "Last"},
			}}}
		}, toolbar.Options{Width: 500})
	}, testkit.WithSize(560, 240), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("First") {
		t.Fatal("expected focus on First before it became busy")
	}
	unavailable.Set(true)
	tt.Frame()
	if !tt.Focused("Middle") {
		t.Fatal("focus did not recover to the nearest enabled inline action")
	}
}

func TestToolbarMoreFitsBelowDefaultTriggerWidth(t *testing.T) {
	for _, align := range []toolbar.Align{toolbar.AlignStart, toolbar.AlignEnd} {
		width := float32(22)
		h := testkit.New(t, func() {
			toolbar.Toolbar(nil, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
				{ID: "run", Label: "Run a long operation", Pinned: true},
			}}}, toolbar.Options{Label: prop.Str("Actions"), Width: width, Chrome: true, Align: align})
		}, testkit.WithSize(340, 240), testkit.WithReduceMotion(true))
		tt := h.Tester
		tt.SetLocale("en")
		bar := mustAccess(t, tt, ui.RoleToolbar, "Actions").Bounds
		more := mustAccess(t, tt, ui.RoleMenuButton, "More actions").Bounds
		if bar.W > width || more.W <= 0 || more.X < bar.X || more.X+more.W > bar.X+bar.W {
			t.Fatalf("align=%d width=%g bar=%+v More=%+v", align, width, bar, more)
		}
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnter)
		mustAccess(t, tt, ui.RoleMenuItem, "Run a long operation")
	}
}

func TestToolbarHiddenAndRemountedPopupLifecycle(t *testing.T) {
	var state toolbar.State
	hidden := ui.NewSignal(false)
	mounted := ui.NewSignal(true)
	clicks := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill)).Children(func() {
			ui.Button("Outside")
			ui.Column().Hidden(hidden).Children(func() {
				ui.Show(mounted, func() {
					toolbar.Toolbar(&state, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
						{ID: "run", Label: "Run a long operation", OnClick: func() { clicks++ }},
					}}}, toolbar.Options{Width: 56})
				})
			})
		})
	}, testkit.WithSize(340, 240), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")
	mustClick(t, tt, "More actions")
	row := mustAccess(t, tt, ui.RoleMenuItem, "Run a long operation").Bounds
	pt := ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2}
	tt.Press(pt, 0)
	hidden.Set(true)
	tt.Frame()
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Run a long operation"); ok {
		t.Fatal("hidden toolbar left an accessible popup")
	}
	tt.Release(pt)
	if clicks != 0 || tt.Timers() != 0 {
		t.Fatalf("hidden toolbar dispatched %d actions or scheduled an idle timer (%d)", clicks, tt.Timers())
	}
	// Caller-owned open intent is cleared when leaving the owning view.
	state.Dismiss()
	mounted.Set(false)
	tt.Frame()
	hidden.Set(false)
	mounted.Set(true)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenu, "More actions"); ok {
		t.Fatal("closed toolbar remounted with a popup")
	}
	mustClick(t, tt, "More actions")
	mustClick(t, tt, "Run a long operation")
	if clicks != 1 {
		t.Fatalf("remounted action dispatched %d times", clicks)
	}
	mustClick(t, tt, "More actions")
	state.Dismiss()
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleMenu, "More actions"); open || state.IsMoreOpen() {
		t.Fatal("Close did not dismiss the mounted popup")
	}
}

func TestToolbarOpenInlineMenuFoldsAndReturnsFocus(t *testing.T) {
	width := ui.NewSignal[float32](320)
	var actions []string
	h := testkit.New(t, func() {
		ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(width.Get()) })).Children(func() {
			toolbar.Toolbar(nil, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
				{ID: "first", Label: "First", Icon: icons.Play()},
				{ID: "target", Label: "Target", Children: []menu.MenuGroup{{ID: "env", Items: []menu.Entry{
					{ID: "stage", Label: "Staging"},
				}}}},
				{ID: "last", Label: "Long secondary command"},
			}}}, toolbar.Options{OnAction: func(id string) { actions = append(actions, id) }})
		})
	}, testkit.WithSize(420, 280), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")
	settleLayout(t, tt)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	mustAccess(t, tt, ui.RoleMenuItem, "Staging")
	width.Set(80)
	tt.Frame()
	settleLayout(t, tt)
	if _, ok := tt.AccessByRole(ui.RoleMenu, "Target"); ok || !tt.Focused("More actions") {
		t.Fatal("folding the open inline menu did not close it and recover focus to More")
	}
	tt.Key(0, ui.KeyEnter)
	mustAccess(t, tt, ui.RoleMenuItem, "Target")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	mustAccess(t, tt, ui.RoleMenuItem, "Staging")
	tt.Key(0, ui.KeyEscape)
	mustAccess(t, tt, ui.RoleMenu, "More actions")
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("More actions") || len(actions) != 0 {
		t.Fatalf("Escape recovery: More focused=%v, actions=%v", tt.Focused("More actions"), actions)
	}
}

func TestToolbarSubmenuRadioAndViewportContract(t *testing.T) {
	for _, width := range []float32{0, 260} {
		var calls []string
		selected := ui.NewSignal(true)
		h := testkit.New(t, func() {
			toolbar.Toolbar(nil, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
				{ID: "target", Label: "Execution target", Children: []menu.MenuGroup{{ID: "env", Items: []menu.Entry{
					{ID: "prod", Label: "Production", Selected: selected},
				}}}},
			}}}, toolbar.Options{Width: 40, MenuWidth: width, OnAction: func(id string) { calls = append(calls, id) }})
		}, testkit.WithSize(132, 310))
		tt := h.Tester
		tt.SetLocale("en")
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnter)
		root := mustAccess(t, tt, ui.RoleMenu, "More actions").Bounds
		tt.Key(0, ui.KeyRight)
		child := mustAccess(t, tt, ui.RoleMenu, "Execution target").Bounds
		for _, bounds := range []ui.Rect{root, child} {
			if bounds.W <= 0 || bounds.X < 11.9 || bounds.X+bounds.W > 120.1 {
				t.Fatalf("MenuWidth=%g panel outside viewport margins: %+v", width, bounds)
			}
		}
		if !mustAccess(t, tt, ui.RoleMenuItemRadio, "Production").Checked {
			t.Fatal("overflow child lost its read-only selected state")
		}
		tt.Key(0, ui.KeyEnter)
		if !selected.Peek() || !slices.Equal(calls, []string{"prod"}) {
			t.Fatalf("radio activation mutated selection or dispatched wrong ID: selected=%v actions=%v", selected.Peek(), calls)
		}
	}
}

func TestToolbarUnavailableFocusUsesInlineNeighborEvenWithMore(t *testing.T) {
	for _, remove := range []bool{false, true} {
		unavailable := ui.NewSignal(false)
		h := testkit.New(t, func() {
			toolbar.Toolbar(nil, func() []toolbar.Group {
				unavail := unavailable.Get()
				items := []toolbar.Item{
					{ID: "neighbor", Label: "Neighbor", Icon: icons.Play()},
					{ID: "current", Label: "Current", Icon: icons.Play(), Disabled: unavail},
					{ID: "overflow", Label: "A much longer overflow command"},
				}
				if remove && unavail {
					items = append(items[:1], items[2:]...)
				}
				return []toolbar.Group{{Items: items}}
			}, toolbar.Options{
				Width: 120, MoreLabel: prop.Str("More"),
			})
		}, testkit.WithSize(360, 200), testkit.WithReduceMotion(true))
		tt := h.Tester
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyRight)
		if !tt.Focused("Current") {
			t.Fatal("Current was not focused before becoming unavailable")
		}
		unavailable.Set(true)
		tt.Frame()
		if !tt.Focused("Neighbor") {
			t.Errorf("remove=%v: focus did not return to the surviving inline neighbor", remove)
		}
	}
}

func TestToolbarDismissesOverflowOnWindowHideAndUnmount(t *testing.T) {
	for _, mode := range []string{"window hidden", "ancestor hidden", "unmount", "replace"} {
		t.Run(mode, func(t *testing.T) {
			var state, other toolbar.State
			current := ui.NewSignal(&state)
			mounted := ui.NewSignal(true)
			hidden := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Hidden(hidden).Children(func() {
					ui.Show(mounted, func() {
						ui.DynamicOn(current.Get, func(st *toolbar.State) {
							toolbar.Toolbar(st, []toolbar.Group{{Items: []toolbar.Item{
								{ID: "operation", Label: "A long operation"},
							}}}, toolbar.Options{Width: 40, MoreLabel: prop.Str("More")})
						})
					})
				})
			}, testkit.WithSize(360, 200))
			tt := h.Tester
			mustClick(t, tt, "More")
			if !state.IsMoreOpen() {
				t.Fatal("More was not open before hiding or removal")
			}
			switch mode {
			case "window hidden":
				tt.SetWindowHidden(true)
			case "ancestor hidden":
				hidden.Set(true)
				tt.Frame()
				tt.Advance(20 * time.Millisecond)
			case "unmount":
				mounted.Set(false)
				tt.Frame()
			case "replace":
				current.Set(&other)
				tt.Frame()
			}
			if state.IsMoreOpen() {
				t.Fatal("retired toolbar retained an open menu intent")
			}
			current.Set(&state)
			mounted.Set(true)
			hidden.Set(false)
			tt.SetWindowHidden(false)
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleMenuItem, "A long operation"); ok {
				t.Fatal("menu reopened when the toolbar returned")
			}
		})
	}
}

func TestToolbarClosedMoreReturnsFocusToTrailingActionWhenItDisappears(t *testing.T) {
	width := ui.NewSignal[float32](55)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(width.Get()) })).Children(func() {
			toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{
				{ID: "first", Label: "First", Icon: icons.Play()},
				{ID: "second", Label: "Second"},
			}}}, toolbar.Options{MoreLabel: prop.Str("More")})
		})
	}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))
	tt := h.Tester
	settleLayout(t, tt)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("More") {
		t.Fatal("More was not focused before widening")
	}
	width.Set(200)
	tt.Frame()
	settleLayout(t, tt)
	if !tt.Focused("Second") {
		t.Fatal("focus did not return to the trailing action after More disappeared")
	}
}

func TestToolbarPinnedFocusAndActivationAcrossCompactWidth(t *testing.T) {
	var clicks, actions []string
	item := func(id, label string, icon *ui.SVG) toolbar.Item {
		return toolbar.Item{
			ID: id, Label: label, Icon: icon, Pinned: true, ShowLabel: true,
			OnClick: func() { clicks = append(clicks, id) },
		}
	}
	groups := []toolbar.Group{{Items: []toolbar.Item{
		item("save", "Save", icons.Save()),
		item("undo", "Undo", icons.Undo2()),
		item("redo", "Redo", icons.Redo2()),
	}}}
	var state toolbar.State
	width := ui.NewSignal[float32](480)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(width.Get()) })).Children(func() {
			toolbar.Toolbar(&state, groups, toolbar.Options{
				MoreLabel: prop.Str("More"),
				OnAction:  func(id string) { actions = append(actions, id) },
			})
		})
	}, testkit.WithSize(520, 200), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetDirection(ui.RightToLeft)
	settleLayout(t, tt)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("Undo") {
		t.Fatal("Left from the first action did not focus Undo in RTL")
	}
	const iconsWidth = 3*36 + 2*4
	width.Set(iconsWidth)
	tt.Frame()
	settleLayout(t, tt)
	if !tt.Focused("Undo") {
		t.Fatal("Undo lost focus when its label compacted")
	}
	tt.Key(0, ui.KeyEnter)
	mustClick(t, tt, "Redo")
	if !tt.Focused("Redo") {
		t.Fatal("click did not focus the compact Redo button")
	}

	width.Set(iconsWidth - 0.25)
	tt.Frame()
	settleLayout(t, tt)
	if !tt.Focused("More") {
		t.Fatal("folding Redo did not move focus to More")
	}
	tt.Key(0, ui.KeyEnter)
	mustAccess(t, tt, ui.RoleMenuItem, "Redo")
	width.Set(iconsWidth)
	tt.Frame()
	settleLayout(t, tt)
	if state.IsMoreOpen() || !tt.Focused("Redo") {
		t.Fatal("widening to the icon row did not close More and restore focus to Redo")
	}
	want := []string{"undo", "redo"}
	if !slices.Equal(clicks, want) || !slices.Equal(actions, want) {
		t.Fatalf("item callbacks = %v, host actions = %v, want %v each", clicks, actions, want)
	}
}

func TestToolbarInitiallyHiddenRetiresOpenOverflow(t *testing.T) {
	state := toolbar.NewState()
	state.SetMoreOpen(true)
	hidden := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Hidden(hidden).Children(func() {
			toolbar.Toolbar(state, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
				{ID: "run", Label: "Run a long operation", OnClick: func() {}},
			}}}, toolbar.Options{Width: 56})
		})
	}, testkit.WithSize(340, 240), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.Advance(time.Second)
	if state.IsMoreOpen() || tt.Timers() != 0 {
		t.Fatalf("first hidden mount retained overflow=%t or timer=%d", state.IsMoreOpen(), tt.Timers())
	}
	hidden.Set(false)
	tt.SetLocale("en")
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleMenuItem, "Run a long operation"); open {
		t.Fatal("showing the toolbar reopened the retired overflow")
	}
	mustClick(t, tt, "More actions")
	mustAccess(t, tt, ui.RoleMenuItem, "Run a long operation")
}

func TestToolbarBlocksOverflowReleaseAfterLateAncestorDisable(t *testing.T) {
	var state toolbar.State
	disabled := ui.NewSignal(false)
	actions := 0
	h := testkit.New(t, func() {
		parent := ui.Column()
		parent.Children(func() {
			toolbar.Toolbar(&state, []toolbar.Group{{Items: []toolbar.Item{
				{ID: "run", Label: "Run a long operation", OnClick: func() { actions++ }},
			}}}, toolbar.Options{Width: 56, MoreLabel: prop.Str("More")})
		})
		parent.Disabled(disabled)
	}, testkit.WithSize(360, 240), testkit.WithReduceMotion(true))
	tt := h.Tester
	mustClick(t, tt, "More")
	r := mustAccess(t, tt, ui.RoleMenuItem, "Run a long operation").Bounds
	pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.Press(pt, 0)
	disabled.Set(true)
	tt.Release(pt)
	tt.Frame()
	if actions != 0 || state.IsMoreOpen() {
		t.Fatalf("disabled toolbar left overflow actions=%d, open=%t", actions, state.IsMoreOpen())
	}
}

func TestToolbarAncestorDisablesInlineControls(t *testing.T) {
	for _, late := range []bool{false, true} {
		toggle := ui.NewSignal(false)
		sw := ui.NewSignal(false)
		disabled := ui.NewSignal(false)
		calls := 0
		h := testkit.New(t, func() {
			parent := ui.Column()
			if !late {
				parent.Disabled(disabled)
			}
			parent.Children(func() {
				toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{
					{ID: "toggle", Label: "Toggle", Checked: toggle},
					{ID: "switch", Label: "Switch", Checked: sw, Switch: true},
					{ID: "button", Label: "Button", Variant: toolbar.VariantPrimary},
				}}}, toolbar.Options{Width: 400, OnAction: func(string) { calls++ }})
			})
			if late {
				parent.Disabled(disabled)
			}
		}, testkit.WithSize(500, 150), testkit.WithReduceMotion(true))
		tt := h.Tester
		for _, tc := range []struct {
			role ui.AccessRole
			name string
		}{
			{ui.RoleToggleButton, "Toggle"}, {ui.RoleSwitch, "Switch"}, {ui.RoleButton, "Button"},
		} {
			r := mustAccess(t, tt, tc.role, tc.name).Bounds
			pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
			tt.Press(pt, 0)
			disabled.Set(true)
			tt.Release(pt)
			if !mustAccess(t, tt, tc.role, tc.name).Disabled || toggle.Peek() || sw.Peek() || calls != 0 {
				t.Fatalf("late=%t: ancestor disabled during %q press: toggle=%t switch=%t calls=%d", late, tc.name, toggle.Peek(), sw.Peek(), calls)
			}
			disabled.Set(false)
			tt.Frame()
		}
	}
}
