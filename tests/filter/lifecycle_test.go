package filter_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filter"
)

var menuVariants = []struct {
	name    string
	style   filter.MenuStyle
	trigger ui.AccessRole
}{
	{"click", filter.ClickMenu, ui.RoleButton},
	{"cascade", filter.CascadingMenu, ui.RoleMenuButton},
}

func TestMenuRetiresWithAnchor(t *testing.T) {
	for _, menu := range menuVariants {
		for _, cause := range []string{"hidden fields", "hidden values", "clipped", "disabled"} {
			t.Run(menu.name+"/"+cause, func(t *testing.T) {
				var state filter.State
				values := ui.NewSignalFunc([]filter.Condition{{ID: "p", Field: "project", Operator: "eq", Values: []string{"p1"}}}, nil)
				fs := ui.NewSignalFunc(fields(), nil)
				unavailable := ui.NewSignal(false)
				escapes, changes := 0, 0
				h := testkit.New(t, func() {
					ui.Shortcut(0, ui.KeyEscape, func() { escapes++ })
					ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.Hex("#ccddee"))).Children(func() {
						route := ui.Column().Style(
							s.Width(600),
							s.Position(s.Absolute),
							s.Dynamic(func() s.Attr {
								if unavailable.Get() && cause == "clipped" {
									return s.Top(700)
								}
								return s.Top(0)
							}),
						).Hidden(func() bool {
							return unavailable.Get() && (cause == "hidden fields" || cause == "hidden values")
						}).Disabled(func() bool {
							return unavailable.Get() && cause == "disabled"
						})
						route.Children(func() {
							filter.Editor(&state, values, fs, filter.Options{
								MenuStyle: menu.style,
								OnChange: func(next []filter.Condition) {
									values.Set(next)
									changes++
								},
							})
						})
					})
				}, testkit.WithSize(1000, 550))
				h.SetLocale("en")
				click(t, h.Tester, menu.trigger, "Add filter")
				item := access(t, h.Tester, ui.RoleMenuItem, "Project")
				if cause != "hidden fields" {
					h.Key(0, ui.KeyHome)
					h.Key(0, ui.KeyRight)
					h.Advance(time.Second)
					item = access(t, h.Tester, ui.RoleMenuItemRadio, "中文项目")
				}
				x, y := int(item.Bounds.X+item.Bounds.W)-8, int(item.Bounds.Y+item.Bounds.H/2)
				canvas := h.Image().RGBAAt(999, y)
				if h.Image().RGBAAt(x, y) == canvas {
					t.Fatal("sample missed the open menu")
				}
				unavailable.Set(true)
				h.Frame()
				if cause == "disabled" {
					// Ancestor Disabled is observed during the first paint pass
					// via the zero-focus probe and retires cleanly on the next frame.
					h.Frame()
				}
				if h.Image().RGBAAt(x, y) != canvas {
					t.Fatal("unavailable anchor left a painted menu")
				}
				absent(t, h.Tester, ui.RoleMenuItem, "Project")
				absent(t, h.Tester, ui.RoleMenuItemRadio, "中文项目")
				h.Key(0, ui.KeyEscape)
				if escapes != 1 {
					t.Fatal("dismissed menu kept the window Escape shortcut")
				}
				h.ClickAt(ui.Point{X: item.Bounds.X + item.Bounds.W/2, Y: item.Bounds.Y + item.Bounds.H/2})
				if cause == "disabled" {
					for _, btn := range []struct {
						role ui.AccessRole
						name string
					}{{menu.trigger, "Add filter"}, {ui.RoleButton, "Clear all"}, {ui.RoleButton, "Remove Project: Atlas"}} {
						if !access(t, h.Tester, btn.role, btn.name).Disabled {
							t.Fatalf("%q is still enabled", btn.name)
						}
						click(t, h.Tester, btn.role, btn.name)
						h.Key(0, ui.KeyEnter)
					}
				}
				unavailable.Set(false)
				h.Frame()
				h.Advance(time.Second)
				if access(t, h.Tester, menu.trigger, "Add filter").Expanded || changes != 0 {
					t.Fatalf("restoring the anchor reopened the menu or changed filters: changes=%d", changes)
				}
				click(t, h.Tester, menu.trigger, "Add filter")
				h.Key(0, ui.KeyHome)
				h.Key(0, ui.KeyRight)
				click(t, h.Tester, ui.RoleMenuItemRadio, "中文项目")
				cur := values.Peek()
				if changes != 1 || len(cur) != 1 || cur[0].Values[0] != "p3" {
					t.Fatalf("fresh selection = %+v, changes=%d", cur, changes)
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
				disabled := ui.NewSignal(false)
				fs := ui.NewSignalFunc(fields(), nil)
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(600)).Disabled(disabled).Children(func() {
						filter.Editor(&state, []filter.Condition(nil), fs, filter.Options{
							MenuStyle: menu.style,
							OnChange: func([]filter.Condition) {
								t.Fatal("disabled anchor accepted a value")
							},
						})
					})
				}, testkit.WithSize(1000, 550))
				h.SetLocale("en")
				click(t, h.Tester, menu.trigger, "Add filter")
				h.Key(0, ui.KeyHome)
				h.Key(0, ui.KeyRight)
				b := access(t, h.Tester, ui.RoleMenuItemRadio, "中文项目").Bounds
				pt := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
				if input == "release" {
					h.Press(pt, 0)
					disabled.Set(true)
					h.Release(pt)
				} else {
					h.Key(0, ui.KeyEnd)
					disabled.Set(true)
					h.Key(0, ui.KeyEnter)
				}
				h.Frame()
				absent(t, h.Tester, ui.RoleMenuItemRadio, "中文项目")
			})
		}
	}
}

func TestMenuDismissalMotion(t *testing.T) {
	for _, menu := range menuVariants {
		t.Run(menu.name, func(t *testing.T) {
			var state filter.State
			fs := fields()
			h := testkit.New(t, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.Hex("#ccddee"))).Children(func() {
					filter.Editor(&state, []filter.Condition(nil), fs, filter.Options{MenuStyle: menu.style})
				})
			}, testkit.WithSize(1000, 550))
			h.SetLocale("en")
			click(t, h.Tester, menu.trigger, "Add filter")
			b := access(t, h.Tester, ui.RoleMenuItem, "Project").Bounds
			x, y := int(b.X+b.W)-8, int(b.Y+b.H/2)
			canvas := h.Image().RGBAAt(0, y)
			if h.Image().RGBAAt(x, y) == canvas {
				t.Fatal("sample missed the open menu")
			}
			h.Key(0, ui.KeyEscape)
			absent(t, h.Tester, ui.RoleMenuItem, "Project")
			if painted := h.Image().RGBAAt(x, y) != canvas; painted != (menu.style == filter.ClickMenu) {
				t.Fatalf("painted immediately after dismissal = %t", painted)
			}
			h.Advance(time.Second)
			if h.Image().RGBAAt(x, y) != canvas {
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
		values := ui.NewSignalFunc([]filter.Condition(nil), nil)
		fs := []filter.Field{{ID: "field", Label: "Field", Kind: filter.Choice,
			Operators: []filter.Operator{{ID: "eq", Label: "is"}},
			Options:   []filter.Option{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}, {ID: "c", Label: "Third"}, {ID: "d", Label: "Fourth"}},
		}}
		fsSig := ui.NewSignalFunc(fs, nil)
		h := testkit.New(t, func() {
			filter.Editor(&state, values, fsSig, filter.Options{OnChange: func(next []filter.Condition) { values.Set(next) }})
		}, testkit.WithSize(580, 400))
		h.SetLocale("en")
		click(t, h.Tester, ui.RoleButton, "Add filter")
		click(t, h.Tester, ui.RoleMenuItem, "Field")
		h.Key(0, ui.KeyEnd)
		fs[0].Options = fs[0].Options[:2]
		fsSig.Set(fs)
		h.Key(0, tc.key)
		h.Key(0, ui.KeyEnter)
		cur := values.Peek()
		if len(cur) != 1 || len(cur[0].Values) != 1 || cur[0].Values[0] != tc.want {
			t.Fatalf("key %v selected %+v, want %q", tc.key, cur, tc.want)
		}
	}
}

func TestFilterAddHoldAcrossDismissDoesNotReopenOnNewData(t *testing.T) {
	for _, input := range []string{"mouse", "space"} {
		t.Run(input, func(t *testing.T) {
			var state filter.State
			values := ui.NewSignalFunc([]filter.Condition(nil), nil)
			fsSig := ui.NewSignalFunc(fields(), nil)
			h := testkit.New(t, func() {
				filter.Editor(&state, values, fsSig, filter.Options{
					MenuStyle: filter.ClickMenu,
					OnChange:  func(next []filter.Condition) { values.Set(next) },
				})
			}, testkit.WithSize(580, 400), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			addInfo := access(t, h.Tester, ui.RoleButton, "Add filter")
			pt := testkit.AccessCenter(addInfo)

			if input == "mouse" {
				h.Press(pt, 0)
			} else {
				if err := h.Focus("Add filter"); err != nil {
					t.Fatal(err)
				}
				h.KeyPress(0, ui.KeySpace)
			}

			// Host switches dataset and calls Dismiss() while Add is held down.
			fsSig.Set([]filter.Field{{
				ID: "env", Label: "Environment", Kind: filter.Choice,
				Operators: []filter.Operator{{ID: "eq", Label: "is"}},
				Options:   []filter.Option{{ID: "prod", Label: "Production"}},
			}})
			state.Dismiss()
			h.Frame()

			if input == "mouse" {
				h.Release(pt)
			} else {
				h.KeyRelease(0, ui.KeySpace)
			}
			h.Frame()

			if state.Open() {
				t.Fatalf("%s hold on Add across State.Dismiss() reopened menu on new dataset", input)
			}
			absent(t, h.Tester, ui.RoleMenuItem, "Environment")

			// A fresh activation opens the new dataset's menu cleanly.
			if input == "mouse" {
				h.ClickAt(pt)
			} else {
				h.KeyPress(0, ui.KeySpace)
				h.KeyRelease(0, ui.KeySpace)
			}
			h.Frame()
			if !state.Open() {
				t.Fatalf("%s fresh activation on Add after Dismiss did not open menu", input)
			}
			access(t, h.Tester, ui.RoleMenuItem, "Environment")
		})
	}
}

func TestDynamicRemountPreservesLiveEditorCore(t *testing.T) {
	var state filter.State
	gen := ui.NewSignal(1)
	values := ui.NewSignalFunc([]filter.Condition{
		{ID: "p", Field: "project", Operator: "eq", Values: []string{"p1"}},
	}, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(560)).Children(func() {
			ui.DynamicOn(gen.Get, func(_ int) {
				filter.Editor(&state, values, fields(), filter.Options{
					MenuStyle: filter.ClickMenu,
					OnChange:  func(next []filter.Condition) { values.Set(next) },
				})
			})
		})
	}, testkit.WithSize(600, 500), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	gen.Set(2)
	h.Frame()

	click(t, h.Tester, ui.RoleButton, "Add filter")
	if !state.Open() {
		t.Fatal("menu did not open on remounted editor")
	}
	values.Set([]filter.Condition{
		{ID: "p", Field: "project", Operator: "eq", Values: []string{"p2"}},
	})
	h.Frame()
	h.Advance(200 * time.Millisecond)
	if state.Open() {
		t.Fatal("external condition update did not close menu after dynamic remount")
	}
}

func TestEditorNeverVisibleKeyboard(t *testing.T) {
	for _, m := range menuVariants {
		t.Run(m.name, func(t *testing.T) {
			var state filter.State
			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(20)).Children(func() {
					filter.Editor(&state, []filter.Condition{}, fields(), filter.Options{MenuStyle: m.style, OnChange: func([]filter.Condition) { t.Error("invisible edit") }})
				})
			}, testkit.WithSize(1000, 5))
			h.SetLocale("en")
			h.SettleFrames(3)
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyEnter)
			if state.Open() || h.HasText("Project") {
				t.Fatal("transient offscreen menu")
			}
			h.SettleFrames(4)
			if h.HasText("Project") {
				t.Fatal("offscreen menu")
			}
		})
	}
}

func TestFilterInactivePreservesMenu(t *testing.T) {
	for _, m := range menuVariants {
		t.Run(m.name, func(t *testing.T) {
			var state filter.State
			h := testkit.New(t, func() {
				filter.Editor(&state, []filter.Condition(nil), fields(), filter.Options{MenuStyle: m.style, OnChange: func([]filter.Condition) { t.Fatal("inactive edit") }})
			}, testkit.WithSize(1000, 500))
			h.SetLocale("en")
			click(t, h.Tester, m.trigger, "Add filter")
			access(t, h.Tester, ui.RoleMenuItem, "Project")
			h.SetWindowActive(false)
			h.SettleFrames(4)
			if !state.Open() {
				t.Fatal("lost filter menu on inactive window")
			}
			h.SetWindowActive(true)
			h.SettleFrames(3)
			access(t, h.Tester, ui.RoleMenuItem, "Project")
		})
	}
}
