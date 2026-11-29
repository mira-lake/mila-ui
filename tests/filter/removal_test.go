package filter_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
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
			values := []filter.Condition{
				{ID: "a", Field: "project", Operator: "eq", Values: []string{"p1"}},
				{ID: "b", Field: "status", Operator: "in", Values: []string{"running"}},
				{ID: "c", Field: "unread", Operator: "eq", Values: []string{"true"}},
			}
			update := false
			changes := 0
			tt := ui.NewTester(func(c *ui.Context) {
				filter.Editor(c, &state, values, fs, filter.Options{MenuStyle: tc.style, OnChange: func(next []filter.Condition) {
					changes++
					values = next
				}})
				// The button's deferred action sees these writes to the same slice.
				if update {
					update = false
					values[0], values[1] = values[1], values[0]
					values[0].Values = []string{"idle"}
					values[1].Values = []string{"p3"}
					if tc.missing {
						values[0].ID = "replacement"
					}
				}
			}, 1000, 480)
			tt.SetLocale("en")
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			const target = "Remove Run status: Running"
			if tc.keyboard {
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyTab)
				if !tt.Focused(target) {
					t.Fatal("remove button did not receive keyboard focus")
				}
				update = true
				tt.Key(0, ui.KeyEnter)
			} else {
				b := access(t, tt, ui.RoleButton, target).Bounds
				x, y := b.X+b.W/2, b.Y+b.H/2
				tt.Press(x, y)
				update = true
				tt.Release(x, y)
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
			if !reflect.DeepEqual(values, want) || changes != wantChanges {
				t.Fatalf("conditions = %+v, changes = %d; want %+v, %d", values, changes, want, wantChanges)
			}
			if tc.missing {
				if got := tt.Announcements(); len(got) != 0 {
					t.Fatalf("missing condition announced a removal: %v", got)
				}
			} else if !tt.Focused("Remove Project: 中文项目") {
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
	tt := ui.NewTester(func(c *ui.Context) {
		filter.Editor(c, &state, values, fs, filter.Options{OnChange: func(next []filter.Condition) {
			changes++
			if len(next) != 1 || next[0].ID != "project" {
				t.Fatalf("unexpected removal proposal: %+v", next)
			}
			next[0].ID = "other"
			next[0].Values[0] = "p3"
		}})
	}, 1000, 480)
	tt.SetLocale("en")
	for attempt := 1; attempt <= 2; attempt++ {
		click(t, tt, ui.RoleButton, "Remove Run status: Running")
		if changes != attempt || values[0].ID != "status" || values[1].ID != "project" || values[1].Values[0] != "p1" {
			t.Fatalf("attempt %d changed host storage: %+v, callbacks = %d", attempt, values, changes)
		}
		access(t, tt, ui.RoleButton, "Remove Project: Atlas")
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
			values := history[:1]
			changes := 0
			tt := ui.NewTester(func(c *ui.Context) {
				filter.Editor(c, &state, values, fs, filter.Options{OnChange: func(next []filter.Condition) {
					values = next
					changes++
				}})
			}, 960, 480)
			tt.SetLocale("en")
			for range 3 {
				tt.Key(0, ui.KeyTab)
				if tt.Focused(name) {
					break
				}
			}
			if !tt.Focused(name) {
				t.Fatal("button did not take keyboard focus")
			}
			values = history
			tt.Frame()
			if !tt.Focused(name) || changes != 0 {
				t.Fatalf("host restore: focused=%t, changes=%d", tt.Focused(name), changes)
			}
			tt.Key(0, ui.KeyEnter)
			var want []filter.Condition
			if name != "Clear all" {
				want = history[1:]
			}
			if changes != 1 || !reflect.DeepEqual(values, want) {
				t.Fatalf("activation after restore: %+v, changes=%d", values, changes)
			}
		})
	}
}

func TestRemoveFindsMovedDuplicate(t *testing.T) {
	var state filter.State
	fs := fields()
	values := []filter.Condition{
		{ID: "duplicate", Field: "project", Operator: "eq", Values: []string{"p1"}},
		{ID: "unread", Field: "unread", Operator: "eq", Values: []string{"true"}},
		{ID: "duplicate", Field: "status", Operator: "in", Values: []string{"running"}},
		{ID: "model", Field: "model", Operator: "eq", Values: []string{"model-a"}},
	}
	reorder := false
	tt := ui.NewTester(func(c *ui.Context) {
		filter.Editor(c, &state, values, fs, filter.Options{OnChange: func(next []filter.Condition) { values = next }})
		if reorder {
			reorder = false
			values[1], values[2] = values[2], values[1]
		}
	}, 1000, 480)
	tt.SetLocale("en")
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	b := access(t, tt, ui.RoleButton, "Remove Run status: Running").Bounds
	x, y := b.X+b.W/2, b.Y+b.H/2
	tt.Press(x, y)
	reorder = true
	tt.Release(x, y)
	if len(values) != 3 || values[0].Field != "project" || values[1].Field != "unread" || values[2].Field != "model" {
		t.Fatalf("conditions after removing the second duplicate: %+v", values)
	}
	if !tt.Focused("Remove Unread: Yes") {
		t.Fatal("removing the moved duplicate did not focus its new neighbor")
	}
}

func TestRemoveRequiresEditableConditions(t *testing.T) {
	for _, mode := range []string{"disabled", "disabled ancestor", "no callback"} {
		t.Run(mode, func(t *testing.T) {
			var state filter.State
			fs := fields()
			values := []filter.Condition{{ID: "status", Field: "status", Operator: "in", Values: []string{"running"}}}
			locked := false
			tt := ui.NewTester(func(c *ui.Context) {
				opts := filter.Options{Disabled: locked && mode == "disabled"}
				if !locked || mode != "no callback" {
					opts.OnChange = func([]filter.Condition) { t.Fatal("disabled removal emitted") }
				}
				ui.Column(c).Disabled(locked && mode == "disabled ancestor").Children(func() {
					filter.Editor(c, &state, values, fs, opts)
				})
			}, 1000, 480)
			tt.SetLocale("en")
			const target = "Remove Run status: Running"
			b := access(t, tt, ui.RoleButton, target).Bounds
			x, y := b.X+b.W/2, b.Y+b.H/2
			tt.Press(x, y)
			locked = true
			tt.Release(x, y)
			if !access(t, tt, ui.RoleButton, target).Disabled {
				t.Fatal("remove button stayed enabled")
			}
		})
	}
}

func TestKeyboardClearAllRestoresFocusAndVisibleRingToAddTrigger(t *testing.T) {
	for _, tc := range []struct {
		name  string
		style filter.MenuStyle
		role  ui.Role
	}{
		{"click", filter.ClickMenu, ui.RoleButton},
		{"cascade", filter.CascadingMenu, ui.RoleMenuButton},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state filter.State
			values := []filter.Condition{
				{ID: "a", Field: "status", Operator: "in", Values: []string{"running"}},
				{ID: "b", Field: "unread", Operator: "eq", Values: []string{"true"}},
			}
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			tok := theme.TokensFor(app.Theme)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				ui.Column(c).FillWidth().Padding(24).Gap(12).Children(func() {
					ui.Button(c, "Before")
					filter.Editor(c, &state, values, fields(), filter.Options{
						Scope:     "sessions",
						MenuStyle: tc.style,
						OnChange:  func(next []filter.Condition) { values = next },
					})
					ui.Button(c, "After")
				})
			}, 1000, 480)
			tt.SetLocale("en")

			for range 10 {
				tt.Key(0, ui.KeyTab)
				if tt.Focused("Clear all") {
					break
				}
			}
			if !tt.Focused("Clear all") {
				t.Fatal("Clear all did not receive keyboard focus")
			}

			tt.Key(0, ui.KeyEnter)
			tt.Advance(400 * time.Millisecond)
			if len(values) != 0 {
				t.Fatalf("Clear all left %d conditions", len(values))
			}
			if !tt.Focused("Add filter") {
				t.Fatal("keyboard Clear all did not restore focus to Add filter")
			}

			// Verify visible keyboard focus ring around the Add filter trigger.
			add := access(t, tt, tc.role, "Add filter")
			img := tt.Image()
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
			values = []filter.Condition{{ID: "a", Field: "status", Operator: "in", Values: []string{"running"}}}
			tt.Frame()
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Clear all") {
				t.Fatal("expected focus on Clear all before external clear")
			}
			values = nil
			tt.Frame()
			if !tt.Focused("Add filter") {
				t.Fatal("external clear while Clear all was focused did not restore focus to Add filter")
			}
		})
	}
}

func TestClearAllFocusDoesNotStealAcrossExternalFocusHideOrLateDisable(t *testing.T) {
	t.Run("outside-button-keeps-focus-on-external-clear", func(t *testing.T) {
		var state filter.State
		values := []filter.Condition{{ID: "a", Field: "status", Operator: "in", Values: []string{"running"}}}
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).FillWidth().Padding(16).Gap(8).Children(func() {
				ui.Button(c, "Outside")
				filter.Editor(c, &state, values, fields(), filter.Options{
					Scope:     "sessions",
					MenuStyle: filter.CascadingMenu,
					OnChange:  func(next []filter.Condition) { values = next },
				})
			})
		}, 1000, 480)
		tt.SetLocale("en")
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("Outside") {
			t.Fatal("Outside button did not take focus")
		}
		values = nil
		tt.Frame()
		if !tt.Focused("Outside") || tt.Focused("Add filter") {
			t.Fatal("external clear stole focus from outside button")
		}
	})

	for _, cause := range []string{"hidden", "late-disabled"} {
		t.Run(cause, func(t *testing.T) {
			var state filter.State
			values := []filter.Condition{{ID: "a", Field: "status", Operator: "in", Values: []string{"running"}}}
			unavailable := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).FillWidth().Padding(16).Gap(8).Children(func() {
					ui.Button(c, "Outside")
					box := ui.Column(c).FillWidth().Hidden(unavailable && cause == "hidden").Children(func() {
						filter.Editor(c, &state, values, fields(), filter.Options{
							Scope:     "sessions",
							MenuStyle: filter.CascadingMenu,
							OnChange: func(next []filter.Condition) {
								values = next
								unavailable = true
							},
						})
					})
					if cause == "late-disabled" {
						box.Disabled(unavailable)
					}
				})
			}, 1000, 480)
			tt.SetLocale("en")
			for range 10 {
				tt.Key(0, ui.KeyTab)
				if tt.Focused("Clear all") {
					break
				}
			}
			if !tt.Focused("Clear all") {
				t.Fatal("Clear all did not take focus")
			}
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if err := tt.Click("Outside"); err != nil {
				t.Fatal(err)
			}
			unavailable = false
			tt.Frame()
			if !tt.Focused("Outside") || tt.Focused("Add filter") {
				t.Fatalf("%s recovery stole focus from Outside to Add filter", cause)
			}
		})
	}
}
