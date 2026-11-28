package toolbar_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestInlineValueBecomingUnavailableDuringPress(t *testing.T) {
	for _, tc := range []struct {
		name     string
		role     ui.Role
		isSwitch bool
	}{
		{"toggle", ui.RoleToggleButton, false},
		{"switch", ui.RoleSwitch, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state toolbar.State
			checked, busy, calls := false, false, 0
			tt := ui.NewTester(func(c *ui.Context) {
				item := toolbar.Item{
					ID: "pin", Label: "Pin", ShowLabel: true, Checked: &checked,
					Switch: tc.isSwitch, Busy: busy, OnClick: func() { calls++ },
				}
				toolbar.Toolbar(c, &state, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{item}}}, toolbar.Options{Width: 260})
			}, 300, 100)
			r := mustAccess(t, tt, tc.role, "Pin").Bounds
			x, y := r.X+r.W/2, r.Y+r.H/2
			tt.Press(x, y)
			busy = true
			tt.Release(x, y)
			item := mustAccess(t, tt, tc.role, "Pin")
			if checked || item.Checked || !item.Disabled || calls != 0 {
				t.Fatalf("busy release: checked=%v, access=%+v, callbacks=%d", checked, item, calls)
			}
			busy = false
			tt.Frame()
			mustClick(t, tt, "Pin")
			if !checked || calls != 1 {
				t.Fatalf("ready click: checked=%v, callbacks=%d", checked, calls)
			}
		})
	}
}

func TestToolbarMoreKeyDoesNotCollideWithAction(t *testing.T) {
	var calls []string
	tt := ui.NewTester(func(c *ui.Context) {
		toolbar.Toolbar(c, nil, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
			{ID: "mila-toolbar-more", Label: "Original action", Icon: icons.Play()},
			{ID: "other", Label: "Secondary action with a long label"},
		}}}, toolbar.Options{Width: 76, OnAction: func(id string) { calls = append(calls, id) }})
	}, 400, 240)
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
	current := first
	tt := ui.NewTester(func(c *ui.Context) {
		h := current
		toolbar.Toolbar(c, &h.bar, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
			{ID: "run", Label: "Run"},
			{ID: "target", Label: "Target", Children: []menu.MenuGroup{{ID: "env", Items: []menu.Entry{
				{ID: "stage", Label: "Staging"},
			}}}},
		}}}, toolbar.Options{Width: 300, OnAction: func(id string) { h.calls = append(h.calls, id) }})
	}, 400, 240)
	mustClick(t, tt, "Target")
	mustAccess(t, tt, ui.RoleMenuItem, "Staging")

	current = second
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Staging"); ok {
		t.Fatal("replacement inherited previously open inline menu")
	}

	run := mustAccess(t, tt, ui.RoleButton, "Run").Bounds
	x, y := run.X+run.W/2, run.Y+run.H/2
	tt.Press(x, y)
	current = first
	tt.Frame()
	tt.Release(x, y)
	if len(first.calls)+len(second.calls) != 0 {
		t.Fatalf("press crossed host replacement: first=%v second=%v", first.calls, second.calls)
	}
	mustClick(t, tt, "Run")
	if !slices.Equal(first.calls, []string{"run"}) {
		t.Fatalf("fresh activation dispatched %v", first.calls)
	}
}

func TestToolbarFocusRecoversWhenCurrentItemBecomesUnavailable(t *testing.T) {
	unavailable := false
	tt := ui.NewTester(func(c *ui.Context) {
		toolbar.Toolbar(c, nil, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
			{ID: "first", Label: "First", Busy: unavailable},
			{ID: "middle", Label: "Middle"},
			{ID: "last", Label: "Last"},
		}}}, toolbar.Options{Width: 500, ReduceMotion: true})
	}, 560, 240)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("First") {
		t.Fatal("expected focus on First before it became busy")
	}
	unavailable = true
	tt.Frame()
	if !tt.Focused("Middle") {
		t.Fatal("focus did not recover to the nearest enabled inline action")
	}
}

func TestToolbarMoreFitsBelowDefaultTriggerWidth(t *testing.T) {
	for _, align := range []toolbar.Align{toolbar.AlignStart, toolbar.AlignEnd} {
		width := float32(22)
		tt := ui.NewTester(func(c *ui.Context) {
			toolbar.Toolbar(c, nil, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
				{ID: "run", Label: "Run a long operation", Pinned: true},
			}}}, toolbar.Options{Label: "Actions", Width: width, Chrome: true, Align: align, ReduceMotion: true})
		}, 340, 240)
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
	hidden, mounted := false, true
	clicks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			ui.Button(c, "Outside")
			ui.Column(c).Hidden(hidden).Children(func() {
				if mounted {
					toolbar.Toolbar(c, &state, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
						{ID: "run", Label: "Run a long operation", OnClick: func() { clicks++ }},
					}}}, toolbar.Options{Width: 56, ReduceMotion: true})
				}
			})
		})
	}, 340, 240)
	tt.SetLocale("en")
	mustClick(t, tt, "More actions")
	row := mustAccess(t, tt, ui.RoleMenuItem, "Run a long operation").Bounds
	x, y := row.X+row.W/2, row.Y+row.H/2
	tt.Press(x, y)
	hidden = true
	tt.Frame()
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Run a long operation"); ok {
		t.Fatal("hidden toolbar left an accessible popup")
	}
	tt.Release(x, y)
	if clicks != 0 || tt.FramePending() {
		t.Fatalf("hidden toolbar dispatched %d actions or scheduled an idle frame", clicks)
	}
	// Caller-owned open intent is cleared when leaving the owning view.
	state.Close()
	mounted = false
	tt.Frame()
	hidden, mounted = false, true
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
	state.Close()
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleMenu, "More actions"); open || state.MoreOpen {
		t.Fatal("Close did not dismiss the mounted popup")
	}
}

func TestToolbarOpenInlineMenuFoldsAndReturnsFocus(t *testing.T) {
	width := float32(320)
	var actions []string
	tt := ui.NewTester(func(c *ui.Context) {
		toolbar.Toolbar(c, nil, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
			{ID: "first", Label: "First", Icon: icons.Play()},
			{ID: "target", Label: "Target", Children: []menu.MenuGroup{{ID: "env", Items: []menu.Entry{
				{ID: "stage", Label: "Staging"},
			}}}},
			{ID: "last", Label: "Long secondary command"},
		}}}, toolbar.Options{Width: width, OnAction: func(id string) { actions = append(actions, id) }, ReduceMotion: true})
	}, 420, 280)
	tt.SetLocale("en")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	mustAccess(t, tt, ui.RoleMenuItem, "Staging")
	width = 80
	tt.Frame()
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
		selected := true
		tt := ui.NewTester(func(c *ui.Context) {
			toolbar.Toolbar(c, nil, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
				{ID: "target", Label: "Execution target", Children: []menu.MenuGroup{{ID: "env", Items: []menu.Entry{
					{ID: "prod", Label: "Production", Selected: &selected},
				}}}},
			}}}, toolbar.Options{Width: 40, MenuWidth: width, OnAction: func(id string) { calls = append(calls, id) }})
		}, 132, 310)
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
		if !selected || !slices.Equal(calls, []string{"prod"}) {
			t.Fatalf("radio activation mutated selection or dispatched wrong ID: selected=%v actions=%v", selected, calls)
		}
	}
}

func TestToolbarUnavailableFocusUsesInlineNeighborEvenWithMore(t *testing.T) {
	for _, remove := range []bool{false, true} {
		var unavailable bool
		tt := ui.NewTester(func(c *ui.Context) {
			items := []toolbar.Item{
				{ID: "neighbor", Label: "Neighbor", Icon: icons.Play()},
				{ID: "current", Label: "Current", Icon: icons.Play(), Disabled: unavailable},
				{ID: "overflow", Label: "A much longer overflow command"},
			}
			if remove && unavailable {
				items = append(items[:1], items[2:]...)
			}
			toolbar.Toolbar(c, nil, []toolbar.Group{{Items: items}}, toolbar.Options{
				Width: 120, MoreLabel: "More", ReduceMotion: true,
			})
		}, 360, 200)
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyRight)
		if !tt.Focused("Current") {
			t.Fatal("Current was not focused before becoming unavailable")
		}
		unavailable = true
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
			current := &state
			mounted, hidden := true, false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Hidden(hidden).Children(func() {
					if mounted {
						toolbar.Toolbar(c, current, []toolbar.Group{{Items: []toolbar.Item{
							{ID: "operation", Label: "A long operation"},
						}}}, toolbar.Options{Width: 40, MoreLabel: "More"})
					}
				})
			}, 360, 200)
			mustClick(t, tt, "More")
			if !state.MoreOpen {
				t.Fatal("More was not open before hiding or removal")
			}
			switch mode {
			case "window hidden":
				tt.SetWindowHidden(true)
			case "ancestor hidden":
				hidden = true
				tt.Frame()
				tt.Advance(20 * time.Millisecond)
			case "unmount":
				mounted = false
				tt.Frame()
			case "replace":
				current = &other
				tt.Frame()
			}
			if state.MoreOpen {
				t.Fatal("retired toolbar retained an open menu intent")
			}
			current, mounted, hidden = &state, true, false
			tt.SetWindowHidden(false)
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleMenuItem, "A long operation"); ok {
				t.Fatal("menu reopened when the toolbar returned")
			}
		})
	}
}

func TestToolbarClosedMoreReturnsFocusToTrailingActionWhenItDisappears(t *testing.T) {
	width := float32(55)
	tt := ui.NewTester(func(c *ui.Context) {
		toolbar.Toolbar(c, nil, []toolbar.Group{{Items: []toolbar.Item{
			{ID: "first", Label: "First", Icon: icons.Play()},
			{ID: "second", Label: "Second"},
		}}}, toolbar.Options{Width: width, MoreLabel: "More", ReduceMotion: true})
	}, 360, 220)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("More") {
		t.Fatal("More was not focused before widening")
	}
	width = 200
	tt.Frame()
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
	width := float32(480)
	tt := ui.NewTester(func(c *ui.Context) {
		toolbar.Toolbar(c, &state, groups, toolbar.Options{
			Width: width, MoreLabel: "More", ReduceMotion: true,
			OnAction: func(id string) { actions = append(actions, id) },
		})
	}, 520, 200)
	tt.SetDirection(ui.RightToLeft)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("Undo") {
		t.Fatal("Left from the first action did not focus Undo in RTL")
	}
	const iconsWidth = 3*36 + 2*4
	width = iconsWidth
	tt.Frame()
	if !tt.Focused("Undo") {
		t.Fatal("Undo lost focus when its label compacted")
	}
	tt.Key(0, ui.KeyEnter)
	mustClick(t, tt, "Redo")
	if !tt.Focused("Redo") {
		t.Fatal("click did not focus the compact Redo button")
	}

	width = iconsWidth - 0.25
	tt.Frame()
	if !tt.Focused("More") {
		t.Fatal("folding Redo did not move focus to More")
	}
	tt.Key(0, ui.KeyEnter)
	mustAccess(t, tt, ui.RoleMenuItem, "Redo")
	width = iconsWidth
	tt.Frame()
	if state.MoreOpen || !tt.Focused("Redo") {
		t.Fatal("widening to the icon row did not close More and restore focus to Redo")
	}
	want := []string{"undo", "redo"}
	if !slices.Equal(clicks, want) || !slices.Equal(actions, want) {
		t.Fatalf("item callbacks = %v, host actions = %v, want %v each", clicks, actions, want)
	}
}

func TestToolbarInitiallyHiddenRetiresOpenOverflow(t *testing.T) {
	state := toolbar.State{MoreOpen: true}
	hidden := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Hidden(hidden).Children(func() {
			toolbar.Toolbar(c, &state, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
				{ID: "run", Label: "Run a long operation", OnClick: func() {}},
			}}}, toolbar.Options{Width: 56, ReduceMotion: true})
		})
	}, 340, 240)
	tt.Advance(time.Second)
	if state.MoreOpen || tt.FramePending() {
		t.Fatal("first hidden mount retained the overflow or an idle frame")
	}
	hidden = false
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
	disabled, actions := false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		parent := ui.Column(c)
		parent.Children(func() {
			toolbar.Toolbar(c, &state, []toolbar.Group{{Items: []toolbar.Item{
				{ID: "run", Label: "Run a long operation", OnClick: func() { actions++ }},
			}}}, toolbar.Options{Width: 56, MoreLabel: "More", ReduceMotion: true})
		})
		parent.Disabled(disabled)
	}, 360, 240)
	mustClick(t, tt, "More")
	r := mustAccess(t, tt, ui.RoleMenuItem, "Run a long operation").Bounds
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(x, y)
	disabled = true
	tt.Release(x, y)
	tt.Frame()
	if actions != 0 || state.MoreOpen {
		t.Fatalf("disabled toolbar left overflow actions=%d, open=%t", actions, state.MoreOpen)
	}
}

func TestToolbarAncestorDisablesInlineControls(t *testing.T) {
	for _, late := range []bool{false, true} {
		var toggle, sw, disabled bool
		calls := 0
		tt := ui.NewTester(func(c *ui.Context) {
			parent := ui.Column(c)
			if !late {
				parent.Disabled(disabled)
			}
			parent.Children(func() {
				toolbar.Toolbar(c, nil, []toolbar.Group{{Items: []toolbar.Item{
					{ID: "toggle", Label: "Toggle", Checked: &toggle},
					{ID: "switch", Label: "Switch", Checked: &sw, Switch: true},
					{ID: "button", Label: "Button", Variant: toolbar.VariantPrimary},
				}}}, toolbar.Options{Width: 400, ReduceMotion: true, OnAction: func(string) { calls++ }})
			})
			if late {
				parent.Disabled(disabled)
			}
		}, 500, 150)
		for _, tc := range []struct {
			role ui.Role
			name string
		}{
			{ui.RoleToggleButton, "Toggle"}, {ui.RoleSwitch, "Switch"}, {ui.RoleButton, "Button"},
		} {
			r := mustAccess(t, tt, tc.role, tc.name).Bounds
			x, y := r.X+r.W/2, r.Y+r.H/2
			tt.Press(x, y)
			disabled = true
			tt.Release(x, y)
			if !mustAccess(t, tt, tc.role, tc.name).Disabled || toggle || sw || calls != 0 {
				t.Fatalf("late=%t: ancestor disabled during %q press: toggle=%t switch=%t calls=%d", late, tc.name, toggle, sw, calls)
			}
			disabled = false
			tt.Frame()
		}
	}
}
