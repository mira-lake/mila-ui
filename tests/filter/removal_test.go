package filter_test

import (
	"reflect"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRemoveResolvesConditionAtActivation(t *testing.T) {
	for _, tc := range []struct {
		name     string
		style    filter.MenuStyle
		keyboard bool
		missing  bool
	}{
		{"click after reorder", filter.ClickMenu, false, false},
		{"enter after reorder", filter.CascadingMenu, true, false},
		{"click after replacement", filter.CascadingMenu, false, true},
		{"enter after replacement", filter.ClickMenu, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state filter.State
			fs := fields()
			conds := []filter.Condition{
				{ID: "a", Field: "project", Operator: "eq", Values: []string{"p1"}},
				{ID: "b", Field: "status", Operator: "in", Values: []string{"running"}},
				{ID: "c", Field: "unread", Operator: "eq", Values: []string{"true"}},
			}
			values := ui.NewSignalFunc(conds, nil)
			changes := 0
			h := testkit.New(t, func() {
				filter.Editor(&state, values, fs, filter.Options{MenuStyle: tc.style, OnChange: func(next []filter.Condition) {
					changes++
					values.Set(next)
				}})
			}, testkit.WithSize(1000, 480), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			mutateInPlace := func() {
				conds[0], conds[1] = conds[1], conds[0]
				conds[0].Values = []string{"idle"}
				conds[1].Values = []string{"p3"}
				if tc.missing {
					conds[0].ID = "replacement"
				}
			}
			const target = "Remove Run status: Running"
			if tc.keyboard {
				h.Key(0, ui.KeyTab)
				h.Key(0, ui.KeyTab)
				h.Key(0, ui.KeyTab)
				h.Key(0, ui.KeyTab)
				if !h.Focused(target) {
					t.Fatal("remove button did not receive keyboard focus")
				}
				mutateInPlace()
				h.Key(0, ui.KeyEnter)
			} else {
				b := access(t, h.Tester, ui.RoleButton, target).Bounds
				pt := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
				h.Press(pt, 0)
				mutateInPlace()
				h.Release(pt)
			}

			want := []filter.Condition{
				{ID: "a", Field: "project", Operator: "eq", Values: []string{"p3"}},
				{ID: "c", Field: "unread", Operator: "eq", Values: []string{"true"}},
			}
			wantChanges := 1
			if tc.missing {
				want = append([]filter.Condition{{ID: "replacement", Field: "status", Operator: "in", Values: []string{"idle"}}}, want...)
				wantChanges = 0
			}
			cur := values.Peek()
			if !reflect.DeepEqual(cur, want) || changes != wantChanges {
				t.Fatalf("conditions = %+v, changes = %d; want %+v, %d", cur, changes, want, wantChanges)
			}
			if tc.missing {
				if got := h.Announcements(); len(got) != 0 {
					t.Fatalf("missing condition announced a removal: %v", got)
				}
			} else if !h.Focused("Remove Project: 中文项目") {
				t.Fatal("removal did not focus the new neighbor")
			}
		})
	}
}

func TestRemoveProposalCanBeRejected(t *testing.T) {
	var state filter.State
	values := []filter.Condition{
		{ID: "status", Field: "status", Operator: "in", Values: []string{"running"}},
		{ID: "project", Field: "project", Operator: "eq", Values: []string{"p1"}},
	}
	fs := fields()
	changes := 0
	h := testkit.New(t, func() {
		filter.Editor(&state, values, fs, filter.Options{OnChange: func(next []filter.Condition) {
			changes++
			if len(next) != 1 || next[0].ID != "project" {
				t.Fatalf("unexpected removal proposal: %+v", next)
			}
			next[0].ID = "other"
			next[0].Values[0] = "p3"
		}})
	}, testkit.WithSize(1000, 480))
	h.SetLocale("en")
	for attempt := 1; attempt <= 2; attempt++ {
		click(t, h.Tester, ui.RoleButton, "Remove Run status: Running")
		if changes != attempt || values[0].ID != "status" || values[1].ID != "project" || values[1].Values[0] != "p1" {
			t.Fatalf("attempt %d changed host storage: %+v, callbacks = %d", attempt, values, changes)
		}
		access(t, h.Tester, ui.RoleButton, "Remove Project: Atlas")
	}
}

func TestKeyboardFocusSurvivesHostRestoringAnotherCondition(t *testing.T) {
	for _, name := range []string{"Remove Project: Atlas", "Clear all"} {
		t.Run(name, func(t *testing.T) {
			var state filter.State
			fs := fields()
			history := []filter.Condition{
				{ID: "project", Field: "project", Operator: "eq", Values: []string{"p1"}},
				{ID: "status", Field: "status", Operator: "in", Values: []string{"running"}},
			}
			values := ui.NewSignalFunc(history[:1], nil)
			changes := 0
			h := testkit.New(t, func() {
				filter.Editor(&state, values, fs, filter.Options{OnChange: func(next []filter.Condition) {
					values.Set(next)
					changes++
				}})
			}, testkit.WithSize(960, 480))
			h.SetLocale("en")
			for range 5 {
				h.Key(0, ui.KeyTab)
				if h.Focused(name) {
					break
				}
			}
			if !h.Focused(name) {
				t.Fatal("button did not take keyboard focus")
			}
			values.Set(history)
			h.Frame()
			if !h.Focused(name) || changes != 0 {
				t.Fatalf("host restore: focused=%t, changes=%d", h.Focused(name), changes)
			}
			h.Key(0, ui.KeyEnter)
			var want []filter.Condition
			if name != "Clear all" {
				want = history[1:]
			}
			if changes != 1 || !reflect.DeepEqual(values.Peek(), want) {
				t.Fatalf("activation after restore: %+v, changes=%d", values.Peek(), changes)
			}
		})
	}
}

func TestRemoveFindsMovedDuplicate(t *testing.T) {
	var state filter.State
	fs := fields()
	conds := []filter.Condition{
		{ID: "duplicate", Field: "project", Operator: "eq", Values: []string{"p1"}},
		{ID: "unread", Field: "unread", Operator: "eq", Values: []string{"true"}},
		{ID: "duplicate", Field: "status", Operator: "in", Values: []string{"running"}},
		{ID: "model", Field: "model", Operator: "eq", Values: []string{"model-a"}},
	}
	values := ui.NewSignalFunc(conds, nil)
	h := testkit.New(t, func() {
		filter.Editor(&state, values, fs, filter.Options{OnChange: func(next []filter.Condition) { values.Set(next) }})
	}, testkit.WithSize(1000, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	b := access(t, h.Tester, ui.RoleButton, "Remove Run status: Running").Bounds
	pt := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	h.Press(pt, 0)
	conds[1], conds[2] = conds[2], conds[1]
	h.Release(pt)
	cur := values.Peek()
	if len(cur) != 3 || cur[0].Field != "project" || cur[1].Field != "unread" || cur[2].Field != "model" {
		t.Fatalf("conditions after removing the second duplicate: %+v", cur)
	}
	if !h.Focused("Remove Unread: Yes") {
		t.Fatal("removing the moved duplicate did not focus its new neighbor")
	}
}

func TestRemoveRequiresEditableConditions(t *testing.T) {
	for _, mode := range []string{"disabled", "disabled ancestor", "no callback"} {
		t.Run(mode, func(t *testing.T) {
			var state filter.State
			fs := fields()
			values := []filter.Condition{{ID: "status", Field: "status", Operator: "in", Values: []string{"running"}}}
			locked := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Disabled(func() bool { return locked.Get() && mode == "disabled ancestor" }).Children(func() {
					if mode == "no callback" {
						ui.DynamicOn(locked.Get, func(isLocked bool) {
							var onChange func([]filter.Condition)
							if !isLocked {
								onChange = func([]filter.Condition) { t.Fatal("disabled removal emitted") }
							}
							filter.Editor(&state, values, fs, filter.Options{OnChange: onChange})
						})
						return
					}
					el := filter.Editor(&state, values, fs, filter.Options{
						OnChange: func([]filter.Condition) { t.Fatal("disabled removal emitted") },
					})
					if mode == "disabled" {
						el.Disabled(locked)
					}
				})
			}, testkit.WithSize(1000, 480))
			h.SetLocale("en")
			const target = "Remove Run status: Running"
			b := access(t, h.Tester, ui.RoleButton, target).Bounds
			pt := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
			h.Press(pt, 0)
			locked.Set(true)
			h.Release(pt)
			h.Frame()
			if !access(t, h.Tester, ui.RoleButton, target).Disabled {
				t.Fatal("remove button stayed enabled")
			}
		})
	}
}

func TestKeyboardClearAllRestoresFocusAndVisibleRingToAddTrigger(t *testing.T) {
	for _, tc := range []struct {
		name  string
		style filter.MenuStyle
		role  ui.AccessRole
	}{
		{"click", filter.ClickMenu, ui.RoleButton},
		{"cascade", filter.CascadingMenu, ui.RoleMenuButton},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state filter.State
			values := ui.NewSignalFunc([]filter.Condition{
				{ID: "a", Field: "status", Operator: "in", Values: []string{"running"}},
				{ID: "b", Field: "unread", Operator: "eq", Values: []string{"true"}},
			}, nil)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			tok := theme.TokensFor(app.Theme)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(24), s.Gap(12)).Children(func() {
					ui.Button("Before")
					filter.Editor(&state, values, fields(), filter.Options{
						MenuStyle: tc.style,
						OnChange:  func(next []filter.Condition) { values.Set(next) },
					})
					ui.Button("After")
				})
			}, testkit.WithSize(1000, 480), testkit.WithMode(theme.AppearanceLight))
			h.SetLocale("en")

			for range 10 {
				h.Key(0, ui.KeyTab)
				if h.Focused("Clear all") {
					break
				}
			}
			if !h.Focused("Clear all") {
				t.Fatal("Clear all did not receive keyboard focus")
			}

			h.Key(0, ui.KeyEnter)
			h.Advance(400 * time.Millisecond)
			if len(values.Peek()) != 0 {
				t.Fatalf("Clear all left %d conditions", len(values.Peek()))
			}
			if !h.Focused("Add filter") {
				t.Fatal("keyboard Clear all did not restore focus to Add filter")
			}

			// Verify visible keyboard focus ring around the Add filter trigger.
			add := access(t, h.Tester, tc.role, "Add filter")
			img := h.Image()
			want := tok.Focus.Ring
			x := int(add.Bounds.X + add.Bounds.W/2)
			foundRing := false
			for dy := 1; dy <= 5; dy++ {
				p := img.RGBAAt(x, int(add.Bounds.Y)-dy)
				dr := int(p.R) - int(want.R)
				dg := int(p.G) - int(want.G)
				db := int(p.B) - int(want.B)
				if dr < 0 {
					dr = -dr
				}
				if dg < 0 {
					dg = -dg
				}
				if db < 0 {
					db = -db
				}
				if dr < 45 && dg < 45 && db < 45 {
					foundRing = true
					break
				}
			}
			if !foundRing {
				t.Fatal("Add filter lost visible keyboard focus ring after keyboard Clear all")
			}

			// External clear while Clear all has focus must also return focus to Add filter.
			values.Set([]filter.Condition{{ID: "a", Field: "status", Operator: "in", Values: []string{"running"}}})
			h.Frame()
			h.Key(0, ui.KeyTab)
			if !h.Focused("Clear all") {
				t.Fatal("expected focus on Clear all before external clear")
			}
			values.Set(nil)
			h.Frame()
			if !h.Focused("Add filter") {
				t.Fatal("external clear while Clear all was focused did not restore focus to Add filter")
			}
		})
	}
}

func TestClearAllFocusDoesNotStealAcrossExternalFocusHideOrLateDisable(t *testing.T) {
	t.Run("outside-button-keeps-focus-on-external-clear", func(t *testing.T) {
		var state filter.State
		values := ui.NewSignalFunc([]filter.Condition{{ID: "a", Field: "status", Operator: "in", Values: []string{"running"}}}, nil)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
				ui.Button("Outside")
				filter.Editor(&state, values, fields(), filter.Options{
					MenuStyle: filter.CascadingMenu,
					OnChange:  func(next []filter.Condition) { values.Set(next) },
				})
			})
		}, testkit.WithSize(1000, 480))
		h.SetLocale("en")
		h.Key(0, ui.KeyTab)
		if !h.Focused("Outside") {
			t.Fatal("Outside button did not take focus")
		}
		values.Set(nil)
		h.Frame()
		if !h.Focused("Outside") || h.Focused("Add filter") {
			t.Fatal("external clear stole focus from outside button")
		}
	})

	for _, cause := range []string{"hidden", "late-disabled"} {
		t.Run(cause, func(t *testing.T) {
			var state filter.State
			values := ui.NewSignalFunc([]filter.Condition{{ID: "a", Field: "status", Operator: "in", Values: []string{"running"}}}, nil)
			unavailable := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
					ui.Button("Outside")
					box := ui.Column().Style(s.Width(s.Fill)).
						Hidden(func() bool { return unavailable.Get() && cause == "hidden" })
					if cause == "late-disabled" {
						box.Disabled(unavailable)
					}
					box.Children(func() {
						filter.Editor(&state, values, fields(), filter.Options{
							MenuStyle: filter.CascadingMenu,
							OnChange: func(next []filter.Condition) {
								values.Set(next)
								unavailable.Set(true)
							},
						})
					})
				})
			}, testkit.WithSize(1000, 480))
			h.SetLocale("en")
			for range 10 {
				h.Key(0, ui.KeyTab)
				if h.Focused("Clear all") {
					break
				}
			}
			if !h.Focused("Clear all") {
				t.Fatal("Clear all did not take focus")
			}
			h.Key(0, ui.KeyEnter)
			h.Frame()
			if err := h.Click("Outside"); err != nil {
				t.Fatal(err)
			}
			unavailable.Set(false)
			h.Frame()
			if !h.Focused("Outside") || h.Focused("Add filter") {
				t.Fatalf("%s recovery stole focus from Outside to Add filter", cause)
			}
		})
	}
}

func TestRemoveEnterRepeatAfterFocusTransfer(t *testing.T) {
	for _, style := range []filter.MenuStyle{filter.ClickMenu, filter.CascadingMenu} {
		var state filter.State
		values := ui.NewSignalFunc([]filter.Condition{
			{ID: "a", Field: "project", Operator: "eq", Values: []string{"p1"}},
			{ID: "b", Field: "status", Operator: "in", Values: []string{"running"}},
		}, nil)
		h := testkit.New(t, func() {
			filter.Editor(&state, values, fields(), filter.Options{MenuStyle: style, OnChange: func(v []filter.Condition) { values.Set(v) }})
		}, testkit.WithSize(960, 480), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyTab)
		for _, want := range []int{1, 0} {
			h.KeyPress(0, ui.KeyEnter)
			if len(values.Peek()) != want {
				t.Fatalf("fresh Enter conditions=%v", values.Peek())
			}
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyRelease(0, ui.KeyEnter)
			if len(values.Peek()) != want || state.Open() {
				t.Fatalf("repeat conditions=%v open=%t", values.Peek(), state.Open())
			}
		}
	}
}
func TestCascadeOpeningKeyDoesNotChoose(t *testing.T) {
	var st filter.State
	calls := 0
	h := testkit.New(t, func() {
		filter.Editor(&st, []filter.Condition(nil), fields(), filter.Options{MenuStyle: filter.CascadingMenu, OnChange: func([]filter.Condition) { calls++ }})
	}, testkit.WithSize(960, 540), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleMenuButton, "Add filter")
	h.Key(0, ui.KeyHome)
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if calls != 0 {
		t.Fatal("repeat selected an option")
	}
	h.Key(0, ui.KeyEnter)
	if calls != 1 {
		t.Fatal("fresh Enter failed")
	}
}
