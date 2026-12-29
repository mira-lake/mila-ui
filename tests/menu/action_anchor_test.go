package menu_test

import (
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestActionMenuDismissAfterDispatch(t *testing.T) {
	for _, source := range []string{"button", "context"} {
		t.Run(source, func(t *testing.T) {
			state := menu.NewActionMenuState()
			owner := ui.NewSignal(state)
			var calls []string
			dismissals := 0
			h := testkit.New(t, func() {
				target := ui.Button("Target")
				ui.DynamicOn(owner.Get, func(st *menu.ActionMenuState) {
					menu.ActionMenu(st, menu.ActionMenuOptions{
						TriggerLabel: prop.Str("Actions"),
						Actions: func() []menu.ActionItem {
							return []menu.ActionItem{
								{ID: "copy", Label: "Copy", OnInvoke: func(string) { calls = append(calls, "copy") }},
								{ID: "hold", Label: "Hold", HoldDuration: 500 * time.Millisecond, OnInvoke: func(string) { calls = append(calls, "hold") }},
							}
						},
						OnDismiss: func() { dismissals++ },
					}, target)
				})
			}, testkit.WithSize(600, 400))
			tt := h.Tester

			open := func() {
				t.Helper()
				if source == "button" {
					menuClick(t, tt, "Actions")
				} else if err := tt.RightClick("Target"); err != nil {
					t.Fatal(err)
				}
				if state.IsOpen() != (source == "button") || state.IsContextOpen() != (source == "context") || !tt.HasText("Copy") {
					t.Fatal("failed to open the requested menu")
				}
			}
			checkClosed := func(want int) {
				t.Helper()
				if state.IsOpen() || state.IsContextOpen() || tt.HasText("Copy") || dismissals != want {
					t.Fatalf("button open=%t context open=%t dismissals=%d, want closed with %d dismissals", state.IsOpen(), state.IsContextOpen(), dismissals, want)
				}
			}

			open()
			menuClick(t, tt, "Copy")
			checkClosed(0)
			open()
			tt.Key(0, ui.KeyEscape)
			checkClosed(1)

			open()
			tt.Key(0, ui.KeyEnd)
			tt.KeyPress(0, ui.KeySpace)
			tt.Advance(600 * time.Millisecond)
			tt.KeyRelease(0, ui.KeySpace)
			if !slices.Equal(calls, []string{"copy", "hold"}) {
				t.Fatalf("actions = %v, want [copy hold]", calls)
			}
			checkClosed(1)
			open()
			tt.Key(0, ui.KeyEscape)
			checkClosed(2)

			open()
			state.Dismiss()
			tt.Frame()
			checkClosed(2)
			open()
			owner.Set(menu.NewActionMenuState())
			tt.Frame()
			checkClosed(2)
			state = owner.Peek()
			open()
			panel := h.MustAccessByRole(ui.RoleMenu, "")
			h.ClickOutside(panel.Bounds)
			checkClosed(3)
		})
	}
}

func TestActionMenuContextReopenThenReplaceTarget(t *testing.T) {
	state := menu.NewActionMenuState()
	second := ui.NewSignal(false)
	dismissals := 0
	var calls []string
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20), s.Gap(16)).Children(func() {
			a, b := ui.Button("First"), ui.Button("Second")
			ui.DynamicOn(second.Get, func(useB bool) {
				target := a
				if useB {
					target = b
				}
				menu.ActionMenu(state, menu.ActionMenuOptions{
					ObjectID:    prop.Str("row"),
					ContextOnly: true,
					Actions: func() []menu.ActionItem {
						if !state.IsContextOpen() {
							return nil
						}
						return []menu.ActionItem{
							{ID: "copy", Label: "Copy", OnInvoke: func(id string) { calls = append(calls, id) }},
							{ID: "remove", Label: "Remove", ConfirmLabel: "Confirm", OnInvoke: func(string) { t.Error("unexpected removal") }},
						}
					},
					CancelLabel: prop.Str("Cancel"),
					OnDismiss: func() {
						dismissals++
						if state.IsContextOpen() || state.ArmedID() != "" {
							t.Error("dismissal ran before clearing the old opening")
						}
						state.ContextOpen.Set(true)
					},
				}, target)
			})
		})
	}, testkit.WithSize(600, 400), testkit.WithReduceMotion(true)).Tester

	if err := tt.RightClick("First"); err != nil {
		t.Fatal(err)
	}
	menuClick(t, tt, "Remove")
	if state.ArmedID() != "remove" {
		t.Fatal("context action did not arm")
	}
	tt.Key(0, ui.KeyEscape)
	if dismissals != 1 || !state.IsContextOpen() || !tt.HasText("Remove") || tt.HasText("Confirm") {
		t.Fatalf("Escape and reopen: dismissals=%d open=%t armed=%q", dismissals, state.IsContextOpen(), state.ArmedID())
	}
	second.Set(true)
	tt.Frame()
	if dismissals != 1 || state.IsContextOpen() || tt.HasText("Copy") {
		t.Fatalf("target replacement: dismissals=%d open=%t", dismissals, state.IsContextOpen())
	}
	if err := tt.Focus("Second"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyContextMenu)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(calls, []string{"row"}) || dismissals != 1 || state.IsContextOpen() || !tt.Focused("Second") {
		t.Fatalf("keyboard action: calls=%v dismissals=%d open=%t focused=%t", calls, dismissals, state.IsContextOpen(), tt.Focused("Second"))
	}
}

func TestActionMenuNewOpeningCancelsPress(t *testing.T) {
	const hold = 500 * time.Millisecond
	for _, tc := range []struct {
		name     string
		reopen   bool
		duration time.Duration
	}{
		{"context reopen/click", true, 0},
		{"context reopen/hold", true, hold},
		{"state swap/click", false, 0},
		{"state swap/hold", false, hold},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first := menu.NewActionMenuState()
			owner := ui.NewSignal(first)
			var calls []*menu.ActionMenuState
			dismissals := 0
			tt := testkit.New(t, func() {
				target := ui.Button("Target")
				ui.DynamicOn(owner.Get, func(st *menu.ActionMenuState) {
					menu.ActionMenu(st, menu.ActionMenuOptions{
						ObjectID:     prop.Str("row"),
						TriggerLabel: prop.Str("Actions"),
						ContextOnly:  tc.reopen,
						Actions: func() []menu.ActionItem {
							return []menu.ActionItem{{
								ID: "copy", Label: "Copy", HoldDuration: tc.duration,
								OnInvoke: func(string) { calls = append(calls, st) },
							}}
						},
						OnDismiss: func() {
							dismissals++
							if tc.reopen {
								first.ContextOpen.Set(true)
							}
						},
					}, target)
				})
			}, testkit.WithSize(600, 400), testkit.WithReduceMotion(true)).Tester
			if tc.reopen {
				if err := tt.RightClick("Target"); err != nil {
					t.Fatal(err)
				}
			} else {
				menuClick(t, tt, "Actions")
			}

			pt := menuAccess(t, tt, ui.RoleMenuItem, "Copy").Bounds.Center()
			startHold := func() {
				tt.Key(0, ui.KeyHome)
				tt.KeyPress(0, ui.KeySpace)
			}
			if tc.duration > 0 {
				startHold()
				tt.Advance(240 * time.Millisecond)
			} else {
				tt.Press(pt, 0)
			}
			wantDismissals := 0
			if tc.reopen {
				tt.Key(0, ui.KeyEscape)
				wantDismissals = 1
			} else {
				// The object, action key and open value stay the same.
				second := menu.NewActionMenuState()
				second.Open.Set(true)
				owner.Set(second)
				tt.Frame()
				if first.IsOpen() {
					t.Fatal("old owner remained open")
				}
			}
			if tc.duration > 0 {
				tt.Advance(420 * time.Millisecond)
				tt.KeyRelease(0, ui.KeySpace)
			} else {
				tt.Release(pt)
			}
			st := owner.Peek()
			wantButton := !tc.reopen
			if len(calls) != 0 || dismissals != wantDismissals || st.IsContextOpen() != tc.reopen || st.IsOpen() != wantButton || !tt.HasText("Copy") {
				t.Fatalf("old press: calls=%d dismissals=%d open=%t context=%t", len(calls), dismissals, st.IsOpen(), st.IsContextOpen())
			}
			if tc.duration > 0 {
				startHold()
				tt.Advance(400 * time.Millisecond)
				if len(calls) != 0 {
					t.Fatal("fresh hold inherited elapsed time")
				}
				tt.Advance(150 * time.Millisecond)
				tt.KeyRelease(0, ui.KeySpace)
			} else {
				menuClick(t, tt, "Copy")
			}
			if len(calls) != 1 || calls[0] != st || dismissals != wantDismissals || st.IsOpen() || st.IsContextOpen() {
				t.Fatalf("fresh press: calls=%v owner=%p dismissals=%d open=%t context=%t", calls, st, dismissals, st.IsOpen(), st.IsContextOpen())
			}
		})
	}
}

func TestActionMenuDynamicContextCloseInInvoke(t *testing.T) {
	state := menu.NewActionMenuState()
	calls, dismissals := 0, 0
	tt := testkit.New(t, func() {
		target := ui.Button("Target")
		menu.ActionMenu(state, menu.ActionMenuOptions{
			ContextOnly: true,
			Actions: func() []menu.ActionItem {
				return []menu.ActionItem{{
					ID: "copy", Label: "Copy",
					OnInvoke: func(string) {
						calls++
						state.Dismiss()
					},
				}}
			},
			OnDismiss: func() { dismissals++ },
		}, target)
	}, testkit.WithSize(600, 400), testkit.WithReduceMotion(true)).Tester
	open := func() {
		t.Helper()
		if err := tt.RightClick("Target"); err != nil {
			t.Fatal(err)
		}
		if !state.IsContextOpen() || !tt.HasText("Copy") {
			t.Fatal("context menu did not open")
		}
	}
	open()
	menuClick(t, tt, "Copy")
	if calls != 1 || dismissals != 0 || state.IsContextOpen() {
		t.Fatalf("invoke and close: calls=%d dismissals=%d open=%t", calls, dismissals, state.IsContextOpen())
	}
	open()
	tt.Key(0, ui.KeyEscape)
	if calls != 1 || dismissals != 1 || state.IsContextOpen() {
		t.Fatalf("Escape after reopen: calls=%d dismissals=%d open=%t", calls, dismissals, state.IsContextOpen())
	}
}

func TestActionMenuCommandRefreshDuringHold(t *testing.T) {
	calls := 0
	items := []menu.ActionItem{
		{ID: "copy", Command: "/copy", Label: "Copy", HoldDuration: 500 * time.Millisecond, OnInvoke: func(string) { t.Error("stale action") }},
		{ID: "link", Command: "/link", Label: "Copy link to clipboard", OnInvoke: func(string) { t.Error("wrong action") }},
	}
	actions := ui.NewSignalFunc(items, nil)
	tt := testkit.New(t, func() {
		menu.ActionMenu(menu.NewActionMenuState(), menu.ActionMenuOptions{
			TriggerLabel: prop.Str("Actions"), Actions: actions.Get,
		}, ui.Element{})
	}, testkit.WithSize(600, 400), testkit.WithReduceMotion(true)).Tester

	menuClick(t, tt, "Actions")
	tt.Key(0, ui.KeyHome)
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(240 * time.Millisecond)
	// The longer sibling still determines the panel width.
	items[0].Label = "Copy name"
	items[0].OnInvoke = func(string) { calls++ }
	actions.Set(items)
	tt.Frame()
	if !tt.HasText("Copy name") || calls != 0 {
		t.Fatalf("mid-hold label updated=%t calls=%d", tt.HasText("Copy name"), calls)
	}
	tt.Advance(300 * time.Millisecond)
	tt.KeyRelease(0, ui.KeySpace)
	if calls != 1 {
		t.Fatalf("updated action fired %d times, want once", calls)
	}
}

func TestActionMenuNestedDuplicatePathAtRelease(t *testing.T) {
	for _, change := range []string{"replace callback", "disable parent", "remove duplicate"} {
		t.Run(change, func(t *testing.T) {
			var calls []string
			leaf := func(label string) menu.ActionItem {
				return menu.ActionItem{
					ID: "copy", Section: 2, Label: label,
					OnInvoke: func(id string) { calls = append(calls, label+" "+id) },
				}
			}
			actions := []menu.ActionItem{
				{ID: "tools", Label: "Other", Children: []menu.ActionItem{leaf("Other copy"), leaf("Other link")}},
				{ID: "tools", Label: "Tools", Children: []menu.ActionItem{leaf("Copy name"), leaf("Copy link")}},
			}
			state := menu.NewActionMenuState()
			dismissals := 0
			tt := testkit.New(t, func() {
				menu.ActionMenu(state, menu.ActionMenuOptions{
					ObjectID: prop.Str("row"), TriggerLabel: prop.Str("Actions"), Actions: func() []menu.ActionItem { return actions },
					OnDismiss: func() { dismissals++ },
				}, ui.Element{})
			}, testkit.WithSize(800, 400), testkit.WithReduceMotion(true)).Tester
			menuClick(t, tt, "Actions")
			menuClick(t, tt, "Tools")
			pt := menuAccess(t, tt, ui.RoleMenuItem, "Copy link").Bounds.Center()
			tt.Press(pt, 0)
			// Mutate the live source without a render between press and release.
			var want []string
			switch change {
			case "replace callback":
				actions[1].Children[1].OnInvoke = leaf("New link").OnInvoke
				want = []string{"New link row"}
			case "disable parent":
				actions[1].Disabled = true
			case "remove duplicate":
				actions[1].Children = actions[1].Children[:1]
			}
			tt.Release(pt)
			if !slices.Equal(calls, want) {
				t.Fatalf("nested action calls = %v, want %v", calls, want)
			}
			if state.IsOpen() || dismissals != 0 {
				t.Fatalf("item release: open=%t dismissals=%d", state.IsOpen(), dismissals)
			}
			menuClick(t, tt, "Actions")
			tt.Key(0, ui.KeyEscape)
			if state.IsOpen() || dismissals != 1 {
				t.Fatalf("Escape after reopen: open=%t dismissals=%d", state.IsOpen(), dismissals)
			}
		})
	}
}

func TestActionMenuHoldCannotCrossDismissAndReopen(t *testing.T) {
	state := menu.NewActionMenuState()
	calls, dismissals := 0, 0
	items := []menu.ActionItem{{
		ID: "run", Label: "Run", HoldDuration: 500 * time.Millisecond,
		OnInvoke: func(string) { t.Error("retired action fired") },
	}}
	source := ui.NewSignalFunc(items, nil)
	tt := testkit.New(t, func() {
		menu.ActionMenu(state, menu.ActionMenuOptions{
			TriggerLabel: prop.Str("Actions"), Actions: source.Get,
			OnDismiss: func() {
				dismissals++
				items[0].Label = "Run again"
				items[0].OnInvoke = func(string) { calls++ }
				source.Set(items)
				state.Open.Set(true)
			},
		}, ui.Element{})
	}, testkit.WithSize(600, 400), testkit.WithReduceMotion(true)).Tester

	menuClick(t, tt, "Actions")
	tt.Key(0, ui.KeyHome)
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(240 * time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	tt.KeyRelease(0, ui.KeySpace)
	if calls != 0 || dismissals != 1 || !state.IsOpen() || !tt.HasText("Run again") {
		t.Fatalf("after reopen calls=%d dismissals=%d open=%v", calls, dismissals, state.IsOpen())
	}
	tt.Key(0, ui.KeyHome)
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(600 * time.Millisecond)
	tt.KeyRelease(0, ui.KeySpace)
	if calls != 1 || dismissals != 1 || state.IsOpen() {
		t.Fatalf("fresh hold calls=%d dismissals=%d open=%v", calls, dismissals, state.IsOpen())
	}
}

func TestActionMenuSectionIdentity(t *testing.T) {
	var called string
	action := func(section int, label string) menu.ActionItem {
		return menu.ActionItem{
			ID: "copy:1", Section: section, Label: label,
			OnInvoke: func(string) { called = label },
		}
	}
	items := []menu.ActionItem{action(3, "Last"), action(0, "First"), action(3, "Another")}
	source := ui.NewSignalFunc(items, nil)
	tt := testkit.New(t, func() {
		menu.ActionMenu(menu.NewActionMenuState(), menu.ActionMenuOptions{
			TriggerLabel: prop.Str("Actions"), Actions: source.Get,
		}, ui.Element{})
	}, testkit.WithSize(600, 400), testkit.WithReduceMotion(true)).Tester

	menuClick(t, tt, "Actions")
	first := menuAccess(t, tt, ui.RoleMenuItem, "First")
	last := menuAccess(t, tt, ui.RoleMenuItem, "Last")
	divider := menuAccess(t, tt, ui.RoleSeparator, "")
	if !(first.Bounds.Y < divider.Bounds.Y && divider.Bounds.Y < last.Bounds.Y) {
		t.Fatal("expected one break between the populated sections")
	}
	tt.Key(0, ui.KeyEnd)
	items[2] = action(3, "Updated")
	source.Set([]menu.ActionItem{items[0], items[2]})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSeparator, ""); ok || !tt.Focused("Updated") {
		t.Fatal("removing the first section left a separator or lost focus")
	}
	tt.Key(0, ui.KeyEnter)
	if called != "Updated" {
		t.Fatalf("invoked %q, want updated second occurrence", called)
	}
}

func TestActionMenuDisabledAnchorTabOrderAccessibilityAndCallerChaining(t *testing.T) {
	optDis := ui.NewSignal(true)
	callerDis := ui.NewSignal(false)
	st := menu.NewActionMenuState()
	invoked := 0

	h := testkit.New(t, func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Button("Before")
			menu.ActionMenu(st, menu.ActionMenuOptions{
				TriggerLabel: prop.Str("Row actions"),
				Disabled:     optDis.Get,
				Actions: func() []menu.ActionItem {
					return []menu.ActionItem{{
						ID:       "run",
						Section:  0,
						Label:    "Run",
						OnInvoke: func(string) { invoked++ },
					}}
				},
			}, ui.Element{}).Disabled(callerDis)
			ui.Button("After")
		})
	}, testkit.WithSize(420, 200), testkit.WithReduceMotion(true))
	tt := h.Tester

	// 1. Options.Disabled == true: announced disabled, skipped by Tab, ignores clicks/keys.
	trig := menuAccess(t, tt, ui.RoleMenuButton, "Row actions")
	if !trig.Disabled {
		t.Fatalf("ActionMenuOptions.Disabled=true trigger not announced disabled: %+v", trig)
	}
	face := func() color.RGBA {
		return tt.Image().RGBAAt(int(trig.Bounds.Center().X), int(trig.Bounds.Y+5))
	}
	rest := face()
	tt.MoveTo(trig.Bounds.Center())
	if face() != rest {
		t.Fatal("disabled menu trigger showed hover feedback")
	}
	if err := tt.Focus("Before"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatalf("Tab did not skip disabled ActionMenu trigger: focusedBefore=%v focusedTrig=%v focusedAfter=%v",
			tt.Focused("Before"), tt.Focused("Row actions"), tt.Focused("After"))
	}
	tt.ClickAt(trig.Bounds.Center())
	tt.Frame()
	if st.IsOpen() || invoked != 0 {
		t.Fatalf("clicking disabled ActionMenu opened menu: open=%v invoked=%d", st.IsOpen(), invoked)
	}

	// 2. Options.Disabled == false, caller .Disabled(true): caller chaining stays intact.
	optDis.Set(false)
	callerDis.Set(true)
	tt.Frame()
	trig = menuAccess(t, tt, ui.RoleMenuButton, "Row actions")
	if !trig.Disabled {
		t.Fatalf("caller .Disabled(true) on ActionMenu trigger not honored: %+v", trig)
	}
	if err := tt.Focus("Before"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatalf("Tab did not skip caller-disabled ActionMenu trigger")
	}
	tt.ClickAt(trig.Bounds.Center())
	tt.Frame()
	if st.IsOpen() {
		t.Fatal("caller-disabled ActionMenu opened on click")
	}

	// 3. Both false: enabled, tabbable, and opens cleanly.
	callerDis.Set(false)
	tt.Frame()
	trig = menuAccess(t, tt, ui.RoleMenuButton, "Row actions")
	if trig.Disabled {
		t.Fatalf("enabled ActionMenu trigger still announced disabled: %+v", trig)
	}
	if err := tt.Focus("Before"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Row actions") {
		t.Fatalf("Tab did not reach re-enabled ActionMenu trigger")
	}
	tt.ClickAt(trig.Bounds.Center())
	tt.Frame()
	if !st.IsOpen() {
		t.Fatal("re-enabled ActionMenu failed to open on click")
	}
	tt.MoveTo(menuAccess(t, tt, ui.RoleMenuItem, "Run").Bounds.Center())
	if face() == rest {
		t.Fatal("moving into the menu cleared the open trigger")
	}
	optDis.Set(true)
	tt.Frame()
	if st.IsOpen() || face() != rest {
		t.Fatal("disabling the menu left the trigger active")
	}
}

func TestActionMenuKeyboardContextAnchorsToTargetAndFocusesFirstItem(t *testing.T) {
	for _, tc := range []struct {
		name string
		mods ui.Modifiers
		key  ui.Key
	}{
		{"Shift+F10", ui.Shift, ui.KeyF10},
		{"ContextMenuKey", 0, ui.KeyContextMenu},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := menu.NewActionMenuState()
			invoked := 0
			var targetBtn ui.Element

			h := testkit.New(t, func() {
				outer := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
				outer.ContextMenu(func(m *ui.Menu) {
					m.Item("Outer native").OnClick(func() { t.Error("outer native context menu should not win") })
				})
				outer.Children(func() {
					row := ui.Row().Style(
						s.Position(s.Absolute), s.Left(260), s.Top(180), s.Width(180), s.Height(36),
					).Children(func() {
						targetBtn = ui.Button("Target Row")
					})
					menu.ActionMenu(state, menu.ActionMenuOptions{
						ObjectID:    prop.Str("row-1"),
						ContextOnly: true,
						Actions: func() []menu.ActionItem {
							return []menu.ActionItem{
								{ID: "first", Label: "First Action", OnInvoke: func(string) { invoked++ }},
								{ID: "second", Label: "Second Action", OnInvoke: func(string) {}},
							}
						},
					}, row)
				})
			}, testkit.WithSize(640, 420), testkit.WithReduceMotion(true))

			if err := h.Focus("Target Row"); err != nil {
				t.Fatal(err)
			}
			targetRect := targetBtn.Bounds()

			h.Key(tc.mods, tc.key)
			if !state.IsContextOpen() {
				t.Fatalf("%s did not open ActionMenu context popup", tc.name)
			}
			firstItem := menuAccess(t, h.Tester, ui.RoleMenuItem, "First Action")
			if firstItem.Bounds.X < targetRect.X-40 || firstItem.Bounds.Y < targetRect.Y {
				t.Fatalf("keyboard context popup detached from target: target=(%.1f,%.1f) item=(%.1f,%.1f)",
					targetRect.X, targetRect.Y, firstItem.Bounds.X, firstItem.Bounds.Y)
			}
			if !h.Focused("First Action") {
				t.Fatalf("expected First Action to be focused on %s open", tc.name)
			}

			h.Key(0, ui.KeyEnter)
			if invoked != 1 || state.IsContextOpen() || !h.Focused("Target Row") {
				t.Fatalf("immediate Enter after %s: invoked=%d open=%v returnFocus=%v",
					tc.name, invoked, state.IsContextOpen(), h.Focused("Target Row"))
			}
		})
	}
}

func TestActionMenuResetInCallback(t *testing.T) {
	for _, mode := range []string{"replace", "dismiss", "invoke"} {
		t.Run(mode, func(t *testing.T) {
			var st menu.ActionMenuState
			show := ui.NewSignal(true)
			reset := func() {
				if mode != "invoke" {
					show.Set(false)
				}
				st = menu.ActionMenuState{}
				if mode == "replace" {
					st = *menu.NewActionMenuState()
					st.Open.Set(true)
				}
			}
			h := testkit.New(t, func() {
				ui.Show(show, func() {
					menu.ActionMenu(&st, menu.ActionMenuOptions{
						TriggerLabel: prop.Str("Actions"), OnDismiss: reset,
						Actions: func() []menu.ActionItem {
							return []menu.ActionItem{{ID: "done", Label: "Done", OnInvoke: func(string) { reset() }}}
						},
					}, ui.Element{})
				})
			})
			menuClick(t, h.Tester, "Actions")
			if mode == "invoke" {
				menuClick(t, h.Tester, "Done")
			} else {
				h.Key(0, ui.KeyEscape)
			}
			h.Frame()
			if show.Peek() != (mode == "invoke") || st.IsOpen() != (mode == "replace") {
				t.Fatalf("shown %t, replacement open %t", show.Peek(), st.IsOpen())
			}
		})
	}
}

func TestActionMenuResetWithoutUnmount(t *testing.T) {
	for _, mode := range []string{"dismiss", "invoke", "confirm"} {
		for _, kind := range []string{"zero", "replace"} {
			for _, source := range []string{"button", "context"} {
				t.Run(mode+"/"+kind+"/"+source, func(t *testing.T) {
					var st menu.ActionMenuState
					var events []string
					reset := func(event string) {
						events = append(events, event)
						if len(events) == 1 {
							st = menu.ActionMenuState{}
							if kind == "replace" {
								st = *menu.NewActionMenuState()
							}
						}
					}
					h := testkit.New(t, func() {
						target := ui.Button("Row")
						menu.ActionMenu(&st, menu.ActionMenuOptions{
							TriggerLabel: prop.Str("Actions"), OnDismiss: func() { reset("dismiss") },
							Actions: func() []menu.ActionItem {
								return []menu.ActionItem{
									{ID: "done", Label: "Done", OnInvoke: func(string) { reset("invoke") }},
									{ID: "remove", Label: "Remove", ConfirmLabel: "Confirm", OnInvoke: func(string) { reset("confirm") }},
								}
							},
						}, target)
					}, testkit.WithSize(600, 400))
					open := func() {
						t.Helper()
						if source == "button" {
							h.MustClick("Actions")
						} else if err := h.RightClick("Row"); err != nil {
							t.Fatal(err)
						}
						h.Frame()
						if !h.HasText("Done") || st.IsOpen() != (source == "button") || st.IsContextOpen() != (source == "context") {
							t.Fatalf("failed to open after %v", events)
						}
					}
					closed := func() {
						t.Helper()
						h.Frame()
						if h.HasText("Done") || st.IsOpen() || st.IsContextOpen() {
							t.Fatalf("still open after %v", events)
						}
					}
					open()
					switch mode {
					case "dismiss":
						h.Key(0, ui.KeyEscape)
					case "invoke":
						h.MustClick("Done")
					case "confirm":
						h.MustClick("Remove")
						h.MustClick("Confirm")
					}
					closed()
					open()
					h.MustClick("Done")
					closed()
					open()
					h.Key(0, ui.KeyEscape)
					closed()
					if !slices.Equal(events, []string{mode, "invoke", "dismiss"}) {
						t.Fatalf("events %v", events)
					}
				})
			}
		}
	}
}

func TestActionMenuContextAfterBusyReset(t *testing.T) {
	open := ui.NewSignal(false)
	ctx := ui.NewSignal(false)
	busy := ui.NewSignal(false)
	st := menu.ActionMenuState{Open: open, ContextOpen: ctx}
	calls := 0

	h := testkit.New(t, func() {
		row := ui.Button("Row")
		menu.ActionMenu(&st, menu.ActionMenuOptions{
			TriggerLabel: prop.Str("Actions"),
			Disabled:     busy.Get,
			Actions: func() []menu.ActionItem {
				return []menu.ActionItem{{
					ID: "run", Label: "Run",
					OnInvoke: func(string) {
						calls++
						st = menu.ActionMenuState{Open: open, ContextOpen: ctx}
						busy.Set(true)
					},
				}}
			},
		}, row)
	}, testkit.WithSize(640, 480))

	launch := func() {
		h.MustFocus("Row")
		h.Key(ui.Shift, ui.KeyF10)
		h.Frame()
	}

	launch()
	h.Key(0, ui.KeyEnter)
	h.Frame()

	if calls != 1 || !busy.Peek() || ctx.Peek() {
		t.Fatal("first activation failed")
	}

	busy.Set(false)
	h.Frame()
	launch()

	if !ctx.Peek() || !h.Focused("Run") {
		t.Errorf("busy=%t ctx=%t visible=%t",
			busy.Peek(), ctx.Peek(), h.HasText("Run"))
	}

	h.Key(0, ui.KeyEscape)
	ctx.Set(true)
	h.Frame()

	if !ctx.Peek() || !h.HasText("Run") {
		t.Errorf("programmatic ctx=%t visible=%t",
			ctx.Peek(), h.HasText("Run"))
	}
}

func TestActionMenuExternalFormReset(t *testing.T) {
	open, ctx := ui.NewSignal(false), ui.NewSignal(false)
	st := menu.ActionMenuState{Open: open, ContextOpen: ctx}
	calls := 0
	h := testkit.New(t, func() {
		ui.Button("Reset").OnClick(func() { st = menu.ActionMenuState{Open: open, ContextOpen: ctx} })
		ui.Button("Replace").OnClick(func() {
			st = *menu.NewActionMenuState()
			st.Open, st.ContextOpen = open, ctx
		})
		menu.ActionMenu(&st, menu.ActionMenuOptions{
			TriggerLabel: prop.Str("Actions"),
			Actions: func() []menu.ActionItem {
				return []menu.ActionItem{{ID: "run", Label: "Run", OnInvoke: func(string) { calls++ }}}
			},
		}, ui.Button("Row"))
	})
	h.MustClick("Reset")
	h.MustFocus("Actions")
	h.Key(0, ui.KeyDown)
	if !open.Peek() || !h.Focused("Run") {
		t.Error("button did not focus the action after reset")
	}
	h.Key(0, ui.KeyEnter)
	h.MustClick("Replace")
	h.MustFocus("Row")
	h.Key(ui.Shift, ui.KeyF10)
	if !ctx.Peek() || !h.Focused("Run") {
		t.Error("context menu did not focus the action after replacement")
	}
	h.Key(0, ui.KeyEnter)
	if calls != 2 {
		t.Fatalf("calls=%d", calls)
	}
}

func TestActionMenuConfirmationKeepsEditorFocus(t *testing.T) {
	open, ctx := ui.NewSignal(false), ui.NewSignal(false)
	st := menu.ActionMenuState{Open: open, ContextOpen: ctx}
	draft := ui.NewSignal("")
	confirmed, deleted := 0, 0

	h := testkit.New(t, func() {
		editor := ui.TextInput(draft).Label("Editor")

		menu.ActionMenu(&st, menu.ActionMenuOptions{
			TriggerLabel: prop.Str("Actions"),
			Actions: func() []menu.ActionItem {
				return []menu.ActionItem{
					{
						ID:           "edit",
						Label:        "Edit",
						ConfirmLabel: "Confirm",
						OnInvoke: func(string) {
							confirmed++
							st = menu.ActionMenuState{Open: open, ContextOpen: ctx}
							editor.Focus()
							if !editor.Focused() {
								t.Fatal("focus failed in callback")
							}
						},
					},
					{
						ID: "delete", Label: "Delete",
						OnInvoke: func(string) { deleted++ },
					},
				}
			},
		}, ui.Element{})
	}, testkit.WithSize(640, 480))

	h.MustFocus("Actions")
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyEnter)
	h.Frame()

	if confirmed != 1 || !open.Peek() {
		t.Fatal("confirmation failed")
	}

	focused := h.Focused("Editor")

	h.KeyPress(0, ui.KeyD)
	h.Type("d")
	h.KeyRelease(0, ui.KeyD)
	h.Key(0, ui.KeyEnter)

	if !focused || draft.Peek() != "d" || deleted != 0 {
		t.Fatalf("editor=%t draft=%q deleted=%d",
			focused, draft.Peek(), deleted)
	}
}

func TestActionMenuKeyboardContextReopen(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeyEscape} {
		open, ctx := ui.NewSignal(false), ui.NewSignal(false)
		st := menu.ActionMenuState{Open: open, ContextOpen: ctx}
		calls, dismissed := 0, 0

		reopen := func() {
			if ctx.Peek() {
				t.Fatal("callback saw old open state")
			}
			if calls+dismissed == 1 {
				st = menu.ActionMenuState{Open: open, ContextOpen: ctx}
				ctx.Set(true)
			}
		}

		h := testkit.New(t, func() {
			row := ui.Button("Row")
			menu.ActionMenu(&st, menu.ActionMenuOptions{
				TriggerLabel: prop.Str("Actions"),
				OnDismiss: func() {
					dismissed++
					reopen()
				},
				Actions: func() []menu.ActionItem {
					return []menu.ActionItem{{
						ID: "run", Label: "Run",
						OnInvoke: func(string) {
							calls++
							reopen()
						},
					}}
				},
			}, row)
		}, testkit.WithSize(640, 480))

		h.MustFocus("Row")
		h.Key(ui.Shift, ui.KeyF10)
		h.Key(0, key)
		h.Frame()

		if calls+dismissed != 1 ||
			(dismissed == 1) != (key == ui.KeyEscape) ||
			!ctx.Peek() || !h.HasText("Run") {
			t.Fatalf("key=%v reopen failed", key)
		}

		focused, before := h.Focused("Run"), calls
		h.Key(0, ui.KeyEnter)

		if !focused || calls != before+1 {
			t.Errorf("key=%v focused=%t calls=%d want=%d",
				key, focused, calls, before+1)
		}
	}
}

func TestActionMenuResetConfirmation(t *testing.T) {
	for _, when := range []string{"closed", "open", "confirmed", "armed"} {
		t.Run(when, func(t *testing.T) {
			open, ctx := ui.NewSignal(false), ui.NewSignal(false)
			st := menu.ActionMenuState{Open: open, ContextOpen: ctx}
			reset := func() { st = menu.ActionMenuState{Open: open, ContextOpen: ctx} }
			refresh := ui.NewSignal(0)
			calls := 0
			h := testkit.New(t, func() {
				menu.ActionMenu(&st, menu.ActionMenuOptions{
					TriggerLabel: prop.Str("Actions"), CancelLabel: prop.Str("Cancel"),
					Actions: func() []menu.ActionItem {
						_ = refresh.Get()
						return []menu.ActionItem{
							{ID: "reset", Label: "Reset", ConfirmLabel: "Proceed", OnInvoke: func(string) { reset() }},
							{ID: "remove", Label: "Remove", ConfirmLabel: "Confirm", OnInvoke: func(string) { calls++ }},
						}
					},
				}, ui.Element{})
			})
			if when == "closed" {
				reset()
			}
			h.MustClick("Actions")
			switch when {
			case "open":
				reset()
			case "armed":
				h.MustClick("Remove")
				if !h.HasText("Cancel") {
					t.Fatal("missing confirmation")
				}
				reset()
				refresh.Set(1)
				h.SettleFrames(2)
				if h.HasText("Cancel") || !h.HasText("Remove") {
					t.Fatal("retained confirmation", h.Texts())
				}
			case "confirmed":
				h.MustClick("Reset")
				h.MustClick("Proceed")
			}
			h.MustClick("Remove")
			if !h.HasText("Confirm") || !h.HasText("Cancel") {
				t.Fatal(h.Texts())
			}
			h.MustClick("Cancel")
			if h.HasText("Cancel") || !h.HasText("Remove") || calls != 0 {
				t.Fatal(h.Texts())
			}
			h.MustClick("Remove")
			h.MustClick("Confirm")
			if calls != 1 || !h.MustAccessNamed("Remove").Disabled || h.HasText("Cancel") {
				t.Fatal(calls, h.Texts())
			}
		})
	}
}

func TestActionMenuClearWhileOpen(t *testing.T) {
	st := menu.NewActionMenuState()
	open := st.Open
	h := testkit.New(t, func() {
		menu.ActionMenu(st, menu.ActionMenuOptions{TriggerLabel: prop.Str("Actions"), Actions: func() []menu.ActionItem {
			return []menu.ActionItem{{ID: "run", Label: "Run", OnInvoke: func(string) {}}}
		}}, ui.Element{})
	})
	h.MustClick("Actions")
	*st = menu.ActionMenuState{}
	open.Set(false)
	h.Frame()
	if h.HasText("Run") {
		t.Fatal("popup survived reset")
	}
}
