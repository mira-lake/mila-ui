package menu_test

import (
	"fmt"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func placementActions(n int) []menu.ActionItem {
	list := make([]menu.ActionItem, n)
	for i := range list {
		name := fmt.Sprintf("Command %d", i+1)
		list[i] = menu.ActionItem{ID: name, Label: name, OnInvoke: func(string) {}}
	}
	return list
}

func checkActionPlacement(t *testing.T, tt *ui.Tester, side ui.Side) ui.Rect {
	t.Helper()
	trigger := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
	panel := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
	var gap float32
	switch side {
	case ui.SideBottom:
		gap = panel.Y - trigger.Y - trigger.H
	case ui.SideTop:
		gap = trigger.Y - panel.Y - panel.H
	case ui.SideRight:
		gap = panel.X - trigger.X - trigger.W
	case ui.SideLeft:
		gap = trigger.X - panel.X - panel.W
	}
	if panel.H <= 0 || math.Abs(float64(gap-4)) > .5 {
		t.Fatalf("side %v: trigger=%v panel=%v gap=%v", side, trigger, panel, gap)
	}
	return panel
}

func TestActionMenuPlacementFirstOpenAndReopen(t *testing.T) {
	state := menu.NewActionMenuState()
	top := ui.NewSignal[float32](420)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.PaddingLeft(560), s.PaddingTop(top), s.Align(s.Start)).Children(func() {
			menu.ActionMenu(state, menu.ActionMenuOptions{
				TriggerLabel: prop.Str("Actions"), Title: prop.Str("Workspace"), Detail: prop.Str("Available commands"),
				Actions: func() []menu.ActionItem { return placementActions(14) },
			}, ui.Element{})
		})
	}, testkit.WithSize(1440, 900), testkit.WithReduceMotion(true)).Tester

	menuClick(t, tt, "Actions")
	panel := checkActionPlacement(t, tt, ui.SideRight)
	last := menuAccess(t, tt, ui.RoleMenuItem, "Command 14").Bounds
	if last.H < 30 || last.Y+last.H > panel.Y+panel.H || panel.Y+panel.H > 888.5 {
		t.Fatalf("last command clipped: panel=%v row=%v", panel, last)
	}
	tt.Key(0, ui.KeyEscape)
	top.Set(20)
	tt.Frame()
	menuClick(t, tt, "Actions")
	checkActionPlacement(t, tt, ui.SideBottom)
	state.Dismiss()
	top.Set(420)
	tt.Frame()
	tt.SetDirection(ui.RightToLeft)
	state.Open.Set(true)
	tt.Frame()
	checkActionPlacement(t, tt, ui.SideLeft)
	tt.SetDirection(ui.LeftToRight)
	checkActionPlacement(t, tt, ui.SideRight)
}

func TestActionMenuPlacementFollowsScrollAndResize(t *testing.T) {
	state := menu.NewActionMenuState()
	scroll := ui.NewScrollState()
	dismissed := 0
	tt := testkit.New(t, func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(scroll).Children(func() {
			ui.Column().Style(s.Height(1600), s.Width(s.Fill), s.Padding(760, 0, 0, 480), s.Align(s.Start)).Children(func() {
				menu.ActionMenu(state, menu.ActionMenuOptions{
					TriggerLabel: prop.Str("Actions"), Actions: func() []menu.ActionItem { return placementActions(15) },
					OnDismiss: func() { dismissed++ },
				}, ui.Element{})
			})
		})
	}, testkit.WithSize(1200, 900), testkit.WithReduceMotion(true)).Tester
	if err := tt.Focus("Actions"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	checkActionPlacement(t, tt, ui.SideTop)
	for _, step := range []struct {
		scrollY float32
		side    ui.Side
	}{
		{340, ui.SideRight},
		{400, ui.SideRight},
		{700, ui.SideBottom},
		{340, ui.SideRight},
	} {
		scroll.ScrollTo(0, step.scrollY)
		tt.Frame()
		tt.Frame()
		checkActionPlacement(t, tt, step.side)
		if !tt.Focused("Command 2") || dismissed != 0 {
			t.Fatalf("scroll %v lost focus or dismissed the menu: dismissals=%d", step.scrollY, dismissed)
		}
	}
	tt.Resize(1200, 1200)
	tt.Frame()
	checkActionPlacement(t, tt, ui.SideBottom)
	tt.Key(0, ui.KeyEscape)
	if dismissed != 1 || state.IsOpen() || !tt.Focused("Actions") {
		t.Fatalf("Escape after moving: dismissals=%d open=%v focus=%v", dismissed, state.IsOpen(), tt.Focused("Actions"))
	}
}

func TestActionMenuPlacementTracksContentAndHeight(t *testing.T) {
	state := menu.NewActionMenuState()
	state.Open.Set(true)
	actions := ui.NewSignalFunc(placementActions(9), nil)
	title := ui.NewSignal("")
	height := ui.NewSignal[float32](0)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(370, 0, 0, 480), s.Align(s.Start)).Children(func() {
			ui.DynamicOn(height.Get, func(maxH float32) {
				menu.ActionMenu(state, menu.ActionMenuOptions{
					TriggerLabel: prop.Str("Actions"), Title: title.Get, Actions: actions.Get, MaxHeight: maxH,
				}, ui.Element{})
			})
		})
	}, testkit.WithSize(1200, 780), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.Frame()
	checkActionPlacement(t, tt, ui.SideBottom)
	title.Set("Available commands")
	tt.Frame()
	checkActionPlacement(t, tt, ui.SideRight)
	height.Set(220)
	tt.Frame()
	state.Open.Set(true)
	tt.Frame()
	checkActionPlacement(t, tt, ui.SideBottom)
	height.Set(0)
	tt.Frame()
	state.Open.Set(true)
	tt.Frame()
	checkActionPlacement(t, tt, ui.SideRight)
	actions.Set(placementActions(3))
	tt.Frame()
	checkActionPlacement(t, tt, ui.SideBottom)
	tt.Frame()
	tt.Frame()
	h.AssertBudget("idle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, tt.Frame)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("stationary popup kept working: timers=%d stats=%+v", tt.Timers(), tt.Stats())
	}
}

func TestActionMenuPlacementFollowsPoseAndKeepsSubmenu(t *testing.T) {
	state := menu.NewActionMenuState()
	pose := ui.NewSignal(s.Transform{})
	list := placementActions(14)
	list[0] = menu.ActionItem{ID: "tools", Label: "Tools", Children: []menu.ActionItem{
		{ID: "copy", Label: "Copy", OnInvoke: func(string) {}},
	}}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20, 0, 0, 480), s.Align(s.Start)).Children(func() {
			menu.ActionMenu(state, menu.ActionMenuOptions{
				TriggerLabel: prop.Str("Actions"), Actions: func() []menu.ActionItem { return list },
			}, ui.Element{}).Style(ui.LivePose(pose))
		})
	}, testkit.WithSize(1200, 900), testkit.WithReduceMotion(true))
	tt := h.Tester
	menuClick(t, tt, "Actions")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Copy") {
		t.Fatal("submenu did not take keyboard focus")
	}
	pose.Set(s.Transform{Y: 400})
	h.SettleFrames(3)
	if !state.IsOpen() || !tt.Focused("Copy") {
		t.Fatal("moving the trigger interrupted the submenu")
	}
	tt.Key(0, ui.KeyEscape)
	h.SettleFrames(2)
	checkActionPlacement(t, tt, ui.SideRight)
	if !tt.Focused("Tools") || tt.HasText("Copy") {
		t.Fatal("Escape did not return to the parent item")
	}
	h.AssertBudget("native flip", testkit.Budget{Made: testkit.Zero}, func() {
		pose.Set(s.Transform{Y: 440, X: 600})
		h.SettleFrames(3)
	})
	checkActionPlacement(t, tt, ui.SideLeft)
	pose.Set(s.Transform{})
	h.SettleFrames(3)
	checkActionPlacement(t, tt, ui.SideBottom)
}

func TestActionMenuPlacementNarrowWindow(t *testing.T) {
	state := menu.NewActionMenuState()
	x := ui.NewSignal[float32](156)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.PaddingTop(320), s.PaddingLeft(x), s.Align(s.Start)).Children(func() {
			menu.ActionMenu(state, menu.ActionMenuOptions{TriggerLabel: prop.Str("Actions"), Actions: func() []menu.ActionItem { return placementActions(14) }}, ui.Element{})
		})
	}, testkit.WithSize(360, 700), testkit.WithReduceMotion(true))
	tt := h.Tester
	menuClick(t, tt, "Actions")
	for _, left := range []float32{156, 180, 80, 300, 30} {
		x.Set(left)
		h.SettleFrames(3)
		r := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
		if left == 300 {
			checkActionPlacement(t, tt, ui.SideLeft)
		}
		if left == 30 {
			checkActionPlacement(t, tt, ui.SideRight)
		}
		if r.W < 279 || r.X < 11.5 || r.X+r.W > 348.5 {
			t.Fatalf("narrow window clipped panel at trigger %g: %v", left, r)
		}
	}
}

func TestTallContextMenuKeepsLastActionVisible(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprintf("rtl=%t", rtl), func(t *testing.T) {
			state := menu.NewActionMenuState()
			var target ui.Element
			actions := placementActions(14)
			invoked := 0
			actions[13].OnInvoke = func(string) { invoked++ }
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					target = ui.Box().Style(s.Width(150), s.Height(40))
					if rtl {
						target.Direction(ui.RightToLeft)
					}
					target.Children(func() {
						menu.ActionMenu(state, menu.ActionMenuOptions{
							ContextOnly: true, ObjectID: prop.Str("project"), Title: prop.Str("Workspace"), Detail: prop.Str("Available commands"),
							Actions: func() []menu.ActionItem {
								if !state.IsContextOpen() {
									return nil
								}
								return actions
							},
						}, target)
					})
				})
			}, testkit.WithSize(1200, 800), testkit.WithReduceMotion(true)).Tester
			tt.RightClickAt(target.Bounds().Center())
			tt.Frame()
			last := menuAccess(t, tt, ui.RoleMenuItem, "Command 14").Bounds
			if last.W <= 0 || last.H < 30 || last.Y+last.H > 788.5 {
				t.Fatalf("last action clipped: %v", last)
			}
			tt.ClickAt(last.Center())
			if invoked != 1 || state.IsContextOpen() {
				t.Fatalf("last action invoked %d times, menu open=%v", invoked, state.IsContextOpen())
			}
			state.Dismiss()
		})
	}
}

func TestTallContextMenuUsesPointOnWideTarget(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprintf("rtl=%t", rtl), func(t *testing.T) {
			state := menu.NewActionMenuState()
			defer state.Dismiss()
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					target := ui.Box().Style(s.Width(1080), s.Height(50))
					if rtl {
						target.Direction(ui.RightToLeft)
					}
					target.Children(func() {
						menu.ActionMenu(state, menu.ActionMenuOptions{
							ContextOnly: true, ObjectID: prop.Str("project"), Title: prop.Str("Workspace"),
							Actions: func() []menu.ActionItem { return placementActions(14) },
						}, target)
					})
				})
			}, testkit.WithSize(1200, 800), testkit.WithReduceMotion(true)).Tester

			at := ui.Point{X: 210, Y: 400}
			if rtl {
				at.X = 990
			}
			tt.RightClickAt(at)
			for frame := range 3 {
				panel := menuAccess(t, tt, ui.RoleMenu, "").Bounds
				edge := panel.X
				if rtl {
					edge += panel.W
				}
				if panel.W <= 0 || math.Abs(float64(edge-at.X)) > 1 {
					t.Fatalf("frame %d: context panel %+v missed pointer %+v", frame, panel, at)
				}
				tt.Frame()
			}
		})
	}
}

func TestActionMenuPlacementTracksWrappedReason(t *testing.T) {
	state := menu.NewActionMenuState()
	reason := ui.NewSignal("One line")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(100, 0, 0, 120), s.Align(s.Start)).Children(func() {
			menu.ActionMenu(state, menu.ActionMenuOptions{TriggerLabel: prop.Str("Actions"), Actions: func() []menu.ActionItem {
				list := placementActions(1)
				list[0].Reason = reason.Get()
				return list
			}}, ui.Element{})
		})
	}, testkit.WithSize(800, 240), testkit.WithReduceMotion(true))
	h.MustClick("Actions")
	checkActionPlacement(t, h.Tester, ui.SideBottom)
	reason.Set("This command requires additional permissions. Contact the workspace owner to request access before trying again.")
	h.SettleFrames(2)
	checkActionPlacement(t, h.Tester, ui.SideRight)
	reason.Set("One line")
	h.SettleFrames(2)
	checkActionPlacement(t, h.Tester, ui.SideBottom)
}

func TestActionMenuDragAcrossPlacement(t *testing.T) {
	title := ui.NewSignal("")
	calls := 0
	items := placementActions(9)
	items[0].OnInvoke = func(string) { calls++ }
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(370, 0, 0, 480), s.Align(s.Start)).Children(func() {
			menu.ActionMenu(menu.NewActionMenuState(), menu.ActionMenuOptions{TriggerLabel: prop.Str("Actions"), Title: title.Get, Actions: func() []menu.ActionItem { return items }}, ui.Element{})
		})
	}, testkit.WithSize(1200, 780), testkit.WithReduceMotion(true))
	h.Press(h.MustFind("Actions").Center(), 0)
	h.Frame()
	checkActionPlacement(t, h.Tester, ui.SideBottom)
	title.Set("Available commands")
	h.SettleFrames(2)
	checkActionPlacement(t, h.Tester, ui.SideRight)
	pt := h.MustFind("Command 1").Center()
	h.MoveTo(pt)
	h.Release(pt)
	if calls != 1 {
		t.Fatal("lost drag")
	}
}
