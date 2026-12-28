package menu_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestActionMenuConfirmationAndIdentity(t *testing.T) {
	states := [2]*menu.ActionMenuState{menu.NewActionMenuState(), menu.NewActionMenuState()}
	ids := ui.NewSignalFunc([]string{"a", "b"}, nil)
	current := ui.NewSignal("a")
	calls := []string{}
	outcome := ui.NewSignal("")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.TextInput(current).Label("outside input")
			ui.For(ids, func(id string) string { return id }, func(id string) {
				idx := 0
				if id == "b" {
					idx = 1
				}
				row := ui.Row().TabStop(true).Label("row " + id)
				row.Children(func() {
					ui.Text("Same title")
					menu.ActionMenu(states[idx], menu.ActionMenuOptions{
						ObjectID:     prop.Str(id),
						Title:        prop.Str("Same title"),
						TriggerLabel: prop.Str("menu " + id),
						CancelLabel:  prop.Str("Cancel"),
						Outcome:      outcome.Get,
						Actions: func() []menu.ActionItem {
							return []menu.ActionItem{
								{ID: "pin", Label: "Pin", OnInvoke: func(target string) { calls = append(calls, "pin:"+target) }},
								{ID: "nested", Label: "Tools", Section: 1, Children: []menu.ActionItem{{ID: "copy", Label: "Copy", OnInvoke: func(target string) { calls = append(calls, "copy:"+target) }}}},
								{ID: "disabled", Label: "Unavailable", Disabled: true, Reason: "No executor", Section: 1},
								{ID: "archive", Label: "Archive", ConfirmLabel: "Confirm archive", Section: 2, OnInvoke: func(target string) {
									calls = append(calls, "archive:"+target)
									outcome.Set("Failed; original retained")
								}},
							}
						},
					}, row)
				})
			})
		})
	}, testkit.WithSize(390, 844), testkit.WithMode(theme.AppearanceDark))
	tt := h.Tester

	click := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}
	click("menu b")
	click("Archive")
	if len(calls) != 0 || states[1].ArmedID() != "archive" {
		t.Fatalf("first activation dispatched: %v %+v", calls, states[1])
	}
	click("Cancel")
	if len(calls) != 0 || states[1].ArmedID() != "" {
		t.Fatal("cancel sent intent")
	}
	click("Archive")
	rev := slices.Clone(ids.Peek())
	slices.Reverse(rev)
	ids.Set(rev)
	tt.Frame()
	click("Confirm archive")
	if !slices.Equal(calls, []string{"archive:b"}) || current.Peek() != "a" || !tt.HasText(outcome.Peek()) {
		t.Fatalf("wrong target/receipt: %v current=%s", calls, current.Peek())
	}
	_ = tt.Click("Archive")
	tt.Frame()
	if len(calls) != 1 {
		t.Fatalf("confirmation repeated: %v", calls)
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("menu b") {
		t.Fatal("keyboard close lost trigger")
	}
	click("menu b")
	click("Tools")
	if !tt.HasText("Copy") {
		t.Fatal("submenu missing")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Copy") || !states[1].IsOpen() {
		t.Fatal("Esc closed wrong level")
	}
	tt.Key(0, ui.KeyEscape)
	if err := tt.RightClick("row b"); err != nil {
		t.Fatal(err)
	}
	click("Pin")
	if calls[len(calls)-1] != "pin:b" {
		t.Fatal(calls)
	}
	click("menu b")
	click("outside input")
	if states[1].IsOpen() || !tt.Focused("outside input") {
		t.Fatal("outside close stole focus")
	}
	click("menu b")
	click("menu b")
	if states[1].IsOpen() {
		t.Fatal("repress did not close")
	}
}

func TestActionMenuConfirmationIgnoresRepeatedActivation(t *testing.T) {
	for _, device := range []string{"pointer", "keyboard", "space", "miss", "miss during space"} {
		t.Run(device, func(t *testing.T) {
			var state menu.ActionMenuState
			calls := 0
			h := testkit.New(t, func() {
				menu.ActionMenu(&state, menu.ActionMenuOptions{
					ObjectID: prop.Str("original"), TriggerLabel: prop.Str("Actions"), CancelLabel: prop.Str("Cancel"),
					Actions: func() []menu.ActionItem {
						return []menu.ActionItem{{ID: "delete", Label: "Delete", ConfirmLabel: "Confirm delete", OnInvoke: func(string) { calls++ }}}
					},
				}, ui.Element{})
			}, testkit.WithSize(500, 320))
			tt := h.Tester
			menuClick(t, tt, "Actions")
			r := menuAccess(t, tt, ui.RoleMenuItem, "Delete").Bounds
			pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
			if device == "space" {
				tt.Key(0, ui.KeyHome)
				tt.KeyPress(0, ui.KeySpace)
				tt.KeyRepeat(0, ui.KeySpace)
				tt.KeyRelease(0, ui.KeySpace)
			} else if device == "miss" || device == "miss during space" {
				tt.ClickCount(pt, 1)
				tt.Advance(34 * time.Millisecond)
				if device == "miss during space" {
					tt.KeyPress(0, ui.KeySpace)
				}
				tt.PressButton(pt, 0, 2)
				outside := ui.Point{X: 490, Y: 310}
				tt.MoveTo(outside)
				tt.ReleaseButton(outside, 0)
				tt.Key(0, ui.KeyHome)
			} else if device == "pointer" {
				tt.ClickCount(pt, 1)
				tt.Advance(34 * time.Millisecond)
				tt.ClickCount(pt, 2)
				tt.Advance(34 * time.Millisecond)
				tt.ClickCount(pt, 3)
			} else {
				tt.Key(0, ui.KeyHome)
				tt.KeyPress(0, ui.KeyEnter)
				tt.KeyRepeat(0, ui.KeyEnter)
				tt.KeyRelease(0, ui.KeyEnter)
			}
			if calls != 0 || state.ArmedID() != "delete" {
				t.Fatalf("a repeated activation confirmed the action: calls=%d armed=%q", calls, state.ArmedID())
			}
			if device == "miss during space" {
				tt.KeyRelease(0, ui.KeySpace)
			} else if device == "pointer" {
				tt.Advance(time.Second)
				tt.ClickAt(pt)
			} else {
				tt.Key(0, ui.KeyEnter)
			}
			if calls != 1 {
				t.Fatalf("a fresh activation invoked %d times", calls)
			}
		})
	}
}

func TestActionMenuOutOfRangeSectionsDoNotInflateCommandLayout(t *testing.T) {
	measure := func(actions []menu.ActionItem) (panelW, itemX float32) {
		t.Helper()
		var state menu.ActionMenuState
		h := testkit.New(t, func() {
			menu.ActionMenu(&state, menu.ActionMenuOptions{
				ObjectID:     prop.Str("obj"),
				TriggerLabel: prop.Str("Actions"),
				Actions:      func() []menu.ActionItem { return actions },
			}, ui.Element{})
		}, testkit.WithSize(900, 320))
		tt := h.Tester
		menuClick(t, tt, "Actions")
		item := menuAccess(t, tt, ui.RoleMenuItem, "Run")
		panel := menuAccess(t, tt, ui.RoleMenu, "Actions")
		return panel.Bounds.W, item.Bounds.X
	}

	base := []menu.ActionItem{
		{ID: "run", Label: "Run", Command: "/go", Section: 0, OnInvoke: func(string) {}},
	}
	withOutOfRange := []menu.ActionItem{
		{ID: "neg", Label: "Hidden negative section item", Command: "/very-long-negative-section-command-prefix", Section: -1, OnInvoke: func(string) {}},
		{ID: "run", Label: "Run", Command: "/go", Section: 0, OnInvoke: func(string) {}},
		{ID: "high", Label: "Hidden overflow section item", Command: "/very-long-overflow-section-command-prefix", Section: 4, OnInvoke: func(string) {}},
	}

	baseW, baseX := measure(base)
	gotW, gotX := measure(withOutOfRange)
	if gotW != baseW || gotX != baseX {
		t.Fatalf("out-of-range section items affected command layout: got (panelW=%.1f, itemX=%.1f), want (%.1f, %.1f)",
			gotW, gotX, baseW, baseX)
	}
}

func TestActionMenuReadsOncePerUpdate(t *testing.T) {
	st := menu.NewActionMenuState()
	rev := ui.NewSignal(0)
	reads, calls := 0, 0
	items := []menu.ActionItem{{
		ID: "archive", Label: "Archive", ConfirmLabel: "Confirm archive",
		OnInvoke: func(string) { t.Fatal("invoked the original action") },
	}}
	h := testkit.New(t, func() {
		menu.ActionMenu(st, menu.ActionMenuOptions{
			TriggerLabel: prop.Str("Actions"),
			Actions: func() []menu.ActionItem {
				rev.Get()
				reads++
				return items
			},
		}, ui.Element{})
	}, testkit.WithReduceMotion(true))
	update := func(label, armed string) {
		t.Helper()
		reads = 0
		rev.Set(rev.Peek() + 1)
		h.Frame()
		if reads != 1 {
			t.Errorf("update to %q read actions %d times, want 1", label, reads)
		}
		if !h.HasText(label) || st.ArmedID() != armed {
			t.Fatalf("want %q and armed %q, got %v and armed %q", label, armed, h.Texts(), st.ArmedID())
		}
	}
	h.MustClick("Actions")
	items[0].Label = "Archive session"
	update("Archive session", "")
	h.MustClick("Archive session")
	items[0].ConfirmLabel = "Confirm now"
	update("Confirm now", "archive")
	items[0].Disabled = true
	update("Archive session", "")
	items[0].Disabled = false
	update("Archive session", "")
	h.MustClick("Archive session")
	h.Tester.Advance(time.Second)
	// Replace the source without notifying the view before dispatch.
	items = slices.Clone(items)
	items[0].OnInvoke = func(string) { calls++ }
	h.MustClick("Confirm now")
	if calls != 1 || st.DispatchedID() != "archive" {
		t.Fatalf("calls=%d dispatched=%q", calls, st.DispatchedID())
	}
}

func TestActionMenuEmptyParentClearsConfirmation(t *testing.T) {
	var state menu.ActionMenuState
	nested := ui.NewSignal(false)
	calls := 0
	h := testkit.New(t, func() {
		menu.ActionMenu(&state, menu.ActionMenuOptions{
			ObjectID: prop.Str("original"), TriggerLabel: prop.Str("Actions"), CancelLabel: prop.Str("Cancel"),
			Actions: func() []menu.ActionItem {
				items := []menu.ActionItem{{ID: "delete", Label: "Delete", ConfirmLabel: "Confirm delete", OnInvoke: func(string) { calls++ }}}
				if nested.Get() {
					return []menu.ActionItem{{Label: "Parent", Children: items}}
				}
				return items
			},
		}, ui.Element{})
	}, testkit.WithSize(500, 320))
	tt := h.Tester
	menuClick(t, tt, "Actions")
	menuClick(t, tt, "Delete")
	if state.ArmedID() != "delete" {
		t.Fatal("action was not armed")
	}
	nested.Set(true)
	tt.Frame()
	if state.ArmedID() != "" {
		t.Error("disabled parent kept confirmation armed")
	}
	nested.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if calls != 0 || state.ArmedID() != "delete" {
		t.Fatalf("restored action: calls=%d armed=%q", calls, state.ArmedID())
	}
}

func TestActionMenuDispatchedAncestorClearsConfirmation(t *testing.T) {
	st := menu.NewActionMenuState()
	nested := ui.NewSignal(false)
	a := menu.ActionItem{ID: "a", Label: "Archive", ConfirmLabel: "Confirm archive", OnInvoke: func(string) {}}
	b := menu.ActionItem{ID: "b", Label: "Delete", ConfirmLabel: "Confirm delete", OnInvoke: func(string) { t.Fatal("stale confirmation") }}
	tt := testkit.New(t, func() {
		menu.ActionMenu(st, menu.ActionMenuOptions{TriggerLabel: prop.Str("Actions"), Actions: func() []menu.ActionItem {
			if nested.Get() {
				return []menu.ActionItem{{ID: "a", Label: "Tools", Children: []menu.ActionItem{b}}}
			}
			return []menu.ActionItem{a, b}
		}}, ui.Element{})
	}).Tester
	menuClick(t, tt, "Actions")
	menuClick(t, tt, "Archive")
	menuClick(t, tt, "Confirm archive")
	menuClick(t, tt, "Delete")
	if st.ArmedID() != "b" || st.DispatchedID() != "a" {
		t.Fatal("unexpected confirmation state")
	}
	nested.Set(true)
	tt.Frame()
	if st.ArmedID() != "" {
		t.Fatal("retained confirmation below a dispatched parent")
	}
	nested.Set(false)
	tt.Frame()
	menuClick(t, tt, "Delete")
	if st.ArmedID() != "b" {
		t.Fatal("expected fresh confirmation")
	}
}
