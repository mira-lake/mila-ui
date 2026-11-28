package filter_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filter"
)

type conditionHost struct {
	state    *filter.State
	scope    string
	revision uint64
	values   []filter.Condition
	changes  int
}

func newConditionHost(style filter.MenuStyle) (*conditionHost, *ui.Tester) {
	host := &conditionHost{
		state: new(filter.State), scope: "first",
		values: []filter.Condition{{ID: "same", Field: "project", Operator: "eq", Values: []string{"p1"}}},
	}
	fs := fields()
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(600).Children(func() {
			filter.Editor(c, host.state, host.values, fs, filter.Options{
				MenuStyle: style, Scope: host.scope, Revision: host.revision,
				OnChange: func(next []filter.Condition) { host.values = next; host.changes++ },
			})
		})
	}, 1000, 550)
	tt.SetLocale("en")
	return host, tt
}

func (h *conditionHost) update(tt *ui.Tester, change string) {
	switch change {
	case "state":
		h.state = new(filter.State)
	case "state round trip":
		original := h.state
		h.state = new(filter.State)
		tt.Frame()
		h.state = original
	case "scope", "reopen":
		h.scope = "second"
	case "scope round trip":
		h.scope = "second"
		tt.Frame()
		h.scope = "first"
	case "revision":
		h.revision++
	case "values":
		h.values[0].Values[0] = "p2" // Same option label and button bounds.
	case "equal snapshot":
		h.values = slices.Clone(h.values)
		h.values[0].Values = slices.Clone(h.values[0].Values)
	}
	tt.Frame()
}

func TestDestructivePressStaysWithConditionSource(t *testing.T) {
	for _, name := range []string{"Clear all", "Remove Project: Atlas"} {
		for _, change := range []string{"state", "state round trip", "scope", "scope round trip", "revision", "values", "equal snapshot"} {
			t.Run(name+"/"+change, func(t *testing.T) {
				host, tt := newConditionHost(filter.ClickMenu)
				b := access(t, tt, ui.RoleButton, name).Bounds
				x, y := b.X+b.W/2, b.Y+b.H/2
				tt.Press(x, y)
				host.update(tt, change)
				if got := access(t, tt, ui.RoleButton, name).Bounds; got != b {
					t.Fatalf("button moved during press: %+v to %+v", b, got)
				}
				tt.Release(x, y)
				if change != "equal snapshot" {
					if host.changes != 0 || len(host.values) != 1 || len(tt.Announcements()) != 0 {
						t.Fatalf("old press fired on replacement: %+v, changes=%d", host.values, host.changes)
					}
					click(t, tt, ui.RoleButton, name)
				}
				if host.changes != 1 || len(host.values) != 0 || !tt.Focused("Add filter") {
					t.Fatalf("valid press: %+v, changes=%d, Add focused=%t", host.values, host.changes, tt.Focused("Add filter"))
				}
			})
		}
	}
}

func TestMenuPressStaysWithConditionSource(t *testing.T) {
	for _, menu := range menuVariants {
		for _, change := range []string{"scope", "revision", "values", "state", "reopen", "equal snapshot"} {
			t.Run(menu.name+"/"+change, func(t *testing.T) {
				host, tt := newConditionHost(menu.style)
				click(t, tt, menu.trigger, "Add filter")
				tt.Key(0, ui.KeyHome)
				tt.Key(0, ui.KeyRight)
				tt.Advance(time.Second)
				b := access(t, tt, ui.RoleMenuItemRadio, "中文项目").Bounds
				x, y := b.X+b.W/2, b.Y+b.H/2
				tt.Press(x, y)
				host.update(tt, change)
				if change != "equal snapshot" {
					absent(t, tt, ui.RoleMenuItemRadio, "中文项目")
				}
				if change == "reopen" {
					for range 4 {
						if tt.Focused("Add filter") {
							break
						}
						tt.Key(0, ui.KeyTab)
					}
					tt.Key(0, ui.KeyDown)
					tt.Key(0, ui.KeyHome)
					tt.Key(0, ui.KeyRight)
					if got := access(t, tt, ui.RoleMenuItemRadio, "中文项目").Bounds; !got.Contains(x, y) {
						t.Fatalf("release at (%v, %v) misses reopened item %+v", x, y, got)
					}
				}
				tt.Release(x, y)
				if change == "equal snapshot" {
					if host.changes != 1 || len(host.values) != 1 || host.values[0].Values[0] != "p3" {
						t.Fatalf("valid choice: %+v, changes=%d", host.values, host.changes)
					}
				} else if host.changes != 0 {
					t.Fatalf("old choice wrote to new source: %+v", host.values)
				}
			})
		}
	}
}
