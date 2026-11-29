package filter_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filter"
)

var menuVariants = []struct {
	name    string
	style   filter.MenuStyle
	trigger ui.Role
}{
	{"click", filter.ClickMenu, ui.RoleButton},
	{"cascade", filter.CascadingMenu, ui.RoleMenuButton},
}

func TestMenuRetiresWithAnchor(t *testing.T) {
	for _, menu := range menuVariants {
		for _, cause := range []string{"hidden fields", "hidden values", "clipped", "disabled"} {
			t.Run(menu.name+"/"+cause, func(t *testing.T) {
				var state filter.State
				values := []filter.Condition{{ID: "p", Field: "project", Operator: "eq", Values: []string{"p1"}}}
				fs := fields()
				unavailable := false
				escapes, changes := 0, 0
				tt := ui.NewTester(func(c *ui.Context) {
					c.Root().Background(ui.Hex("#ccddee"))
					c.OnShortcut(0, ui.KeyEscape, func() { escapes++ })
					y := float32(0)
					if unavailable && cause == "clipped" {
						y = 700
					}
					route := ui.Column(c).Width(600).Absolute().Top(y).
						Hidden(unavailable && (cause == "hidden fields" || cause == "hidden values"))
					route.Children(func() {
						filter.Editor(c, &state, values, fs, filter.Options{MenuStyle: menu.style, OnChange: func(next []filter.Condition) {
							values = next
							changes++
						}})
					}).Disabled(unavailable && cause == "disabled")
				}, 1000, 550)
				tt.SetLocale("en")
				click(t, tt, menu.trigger, "Add filter")
				item := access(t, tt, ui.RoleMenuItem, "Project")
				if cause != "hidden fields" {
					tt.Key(0, ui.KeyHome)
					tt.Key(0, ui.KeyRight)
					tt.Advance(time.Second)
					item = access(t, tt, ui.RoleMenuItemRadio, "中文项目")
				}
				x, y := int(item.Bounds.X+item.Bounds.W)-8, int(item.Bounds.Y+item.Bounds.H/2)
				canvas := tt.Image().RGBAAt(999, y)
				if tt.Image().RGBAAt(x, y) == canvas {
					t.Fatal("sample missed the open menu")
				}
				unavailable = true
				tt.Frame()
				if tt.Image().RGBAAt(x, y) != canvas {
					t.Fatal("unavailable anchor left a painted menu")
				}
				absent(t, tt, ui.RoleMenuItem, "Project")
				absent(t, tt, ui.RoleMenuItemRadio, "中文项目")
				tt.Key(0, ui.KeyEscape)
				if escapes != 1 {
					t.Fatal("dismissed menu kept the window Escape shortcut")
				}
				tt.ClickAt(item.Bounds.X+item.Bounds.W/2, item.Bounds.Y+item.Bounds.H/2)
				if cause == "disabled" {
					for _, button := range []struct {
						role ui.Role
						name string
					}{{menu.trigger, "Add filter"}, {ui.RoleButton, "Clear all"}, {ui.RoleButton, "Remove Project: Atlas"}} {
						if !access(t, tt, button.role, button.name).Disabled {
							t.Fatalf("%q is still enabled", button.name)
						}
						click(t, tt, button.role, button.name)
						tt.Key(0, ui.KeyEnter)
					}
				}
				unavailable = false
				tt.Frame()
				tt.Advance(time.Second)
				if access(t, tt, menu.trigger, "Add filter").Expanded || changes != 0 {
					t.Fatalf("restoring the anchor reopened the menu or changed filters: changes=%d", changes)
				}
				click(t, tt, menu.trigger, "Add filter")
				tt.Key(0, ui.KeyHome)
				tt.Key(0, ui.KeyRight)
				click(t, tt, ui.RoleMenuItemRadio, "中文项目")
				if changes != 1 || len(values) != 1 || values[0].Values[0] != "p3" {
					t.Fatalf("fresh selection = %+v, changes=%d", values, changes)
				}
			})
		}
	}
}

func TestValueActivationChecksDisabledAnchor(t *testing.T) {
	for _, menu := range menuVariants {
		for _, input := range []string{"release", "enter"} {
			t.Run(menu.name+"/"+input, func(t *testing.T) {
				var state filter.State
				disabled := false
				fs := fields()
				tt := ui.NewTester(func(c *ui.Context) {
					ui.Column(c).Width(600).Children(func() {
						filter.Editor(c, &state, nil, fs, filter.Options{MenuStyle: menu.style, OnChange: func([]filter.Condition) {
							t.Fatal("disabled anchor accepted a value")
						}})
					}).Disabled(disabled)
				}, 1000, 550)
				tt.SetLocale("en")
				click(t, tt, menu.trigger, "Add filter")
				tt.Key(0, ui.KeyHome)
				tt.Key(0, ui.KeyRight)
				b := access(t, tt, ui.RoleMenuItemRadio, "中文项目").Bounds
				x, y := b.X+b.W/2, b.Y+b.H/2
				if input == "release" {
					tt.Press(x, y)
					disabled = true
					tt.Release(x, y)
				} else {
					tt.Key(0, ui.KeyEnd)
					disabled = true
					tt.Key(0, ui.KeyEnter)
				}
				absent(t, tt, ui.RoleMenuItemRadio, "中文项目")
			})
		}
	}
}

func TestMenuDismissalMotion(t *testing.T) {
	for _, menu := range menuVariants {
		t.Run(menu.name, func(t *testing.T) {
			var state filter.State
			fs := fields()
			tt := ui.NewTester(func(c *ui.Context) {
				c.Root().Background(ui.Hex("#ccddee"))
				filter.Editor(c, &state, nil, fs, filter.Options{MenuStyle: menu.style})
			}, 1000, 550)
			tt.SetLocale("en")
			click(t, tt, menu.trigger, "Add filter")
			b := access(t, tt, ui.RoleMenuItem, "Project").Bounds
			x, y := int(b.X+b.W)-8, int(b.Y+b.H/2)
			canvas := tt.Image().RGBAAt(0, y)
			if tt.Image().RGBAAt(x, y) == canvas {
				t.Fatal("sample missed the open menu")
			}
			tt.Key(0, ui.KeyEscape)
			absent(t, tt, ui.RoleMenuItem, "Project")
			if painted := tt.Image().RGBAAt(x, y) != canvas; painted != (menu.style == filter.ClickMenu) {
				t.Fatalf("painted immediately after dismissal = %t", painted)
			}
			tt.Advance(time.Second)
			if tt.Image().RGBAAt(x, y) != canvas {
				t.Fatal("closed menu remained painted")
			}
		})
	}
}

func TestFacetArrowSeedsFromCurrentRowsAfterTheyShrink(t *testing.T) {
	for _, tc := range []struct {
		key  ui.Key
		want string
	}{{ui.KeyDown, "a"}, {ui.KeyUp, "b"}} {
		var state filter.State
		var values []filter.Condition
		fs := []filter.Field{{ID: "field", Label: "Field", Kind: filter.Choice,
			Operators: []filter.Operator{{ID: "eq", Label: "is"}},
			Options:   []filter.Option{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}, {ID: "c", Label: "Third"}, {ID: "d", Label: "Fourth"}},
		}}
		tt := ui.NewTester(func(c *ui.Context) {
			filter.Editor(c, &state, values, fs, filter.Options{OnChange: func(next []filter.Condition) { values = next }})
		}, 580, 400)
		tt.SetLocale("en")
		click(t, tt, ui.RoleButton, "Add filter")
		click(t, tt, ui.RoleMenuItem, "Field")
		tt.Key(0, ui.KeyEnd)
		fs[0].Options = fs[0].Options[:2]
		tt.Key(0, tc.key)
		tt.Key(0, ui.KeyEnter)
		if len(values) != 1 || len(values[0].Values) != 1 || values[0].Values[0] != tc.want {
			t.Fatalf("key %v selected %+v, want %q", tc.key, values, tc.want)
		}
	}
}
