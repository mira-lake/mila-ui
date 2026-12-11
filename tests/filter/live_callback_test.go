package filter_test

import (
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
	"unsafe"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filter"
)

func TestMenuChoiceResolvesImmutableIDAcrossOptionMutation(t *testing.T) {
	for _, menu := range menuVariants {
		t.Run(menu.name+"/reorder", func(t *testing.T) {
			var state filter.State
			var values []filter.Condition
			fs := fields()
			mutate := false
			tt := ui.NewTester(func(c *ui.Context) {
				filter.Editor(c, &state, values, fs, filter.Options{
					MenuStyle:    menu.style,
					ReduceMotion: true,
					OnChange:     func(next []filter.Condition) { values = next },
				})
				if mutate {
					mutate = false
					fs[0].Options[0], fs[0].Options[2] = fs[0].Options[2], fs[0].Options[0]
				}
			}, 1000, 520)
			tt.SetLocale("en")

			click(t, tt, menu.trigger, "Add filter")
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyRight)
			tt.Advance(time.Second)

			b := access(t, tt, ui.RoleMenuItemRadio, "中文项目").Bounds
			x, y := b.X+b.W/2, b.Y+b.H/2
			tt.Press(x, y)
			mutate = true
			tt.Release(x, y)
			if len(values) != 1 || len(values[0].Values) != 1 || values[0].Values[0] != "p3" {
				t.Fatalf("choice after option reorder = %+v, want option p3", values)
			}
		})

		t.Run(menu.name+"/disable", func(t *testing.T) {
			var state filter.State
			var values []filter.Condition
			fs := fields()
			disable := false
			tt := ui.NewTester(func(c *ui.Context) {
				filter.Editor(c, &state, values, fs, filter.Options{
					MenuStyle:    menu.style,
					ReduceMotion: true,
					OnChange:     func(next []filter.Condition) { values = next },
				})
				if disable {
					disable = false
					fs[0].Options[2].Disabled = true
				}
			}, 1000, 520)
			tt.SetLocale("en")

			click(t, tt, menu.trigger, "Add filter")
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyRight)
			tt.Advance(time.Second)

			b := access(t, tt, ui.RoleMenuItemRadio, "中文项目").Bounds
			x, y := b.X+b.W/2, b.Y+b.H/2
			tt.Press(x, y)
			disable = true
			tt.Release(x, y)
			if len(values) != 0 {
				t.Fatalf("disabled option still emitted: %+v", values)
			}
		})

		t.Run(menu.name+"/kind-mutated-to-multiple", func(t *testing.T) {
			var state filter.State
			var values []filter.Condition
			fs := fields()
			mutate := false
			changes := 0
			tt := ui.NewTester(func(c *ui.Context) {
				filter.Editor(c, &state, values, fs, filter.Options{
					MenuStyle:    menu.style,
					ReduceMotion: true,
					OnChange:     func(next []filter.Condition) { values = next; changes++ },
				})
				if mutate {
					mutate = false
					fs[0].Kind = filter.Multiple
				}
			}, 1000, 520)
			tt.SetLocale("en")

			click(t, tt, menu.trigger, "Add filter")
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyRight)
			tt.Advance(time.Second)

			b := access(t, tt, ui.RoleMenuItemRadio, "中文项目").Bounds
			x, y := b.X+b.W/2, b.Y+b.H/2
			tt.Press(x, y)
			mutate = true
			tt.Release(x, y)
			if changes != 0 || len(values) != 0 {
				t.Fatalf("leaf dispatch accepted field mutated to Multiple: changes=%d values=%+v", changes, values)
			}
		})

		t.Run(menu.name+"/operator-mutated-to-non-primary", func(t *testing.T) {
			var state filter.State
			values := []filter.Condition{{ID: "p", Field: "project", Operator: "eq", Values: []string{"p1"}}}
			fs := fields()
			mutate := false
			changes := 0
			tt := ui.NewTester(func(c *ui.Context) {
				filter.Editor(c, &state, values, fs, filter.Options{
					MenuStyle:    menu.style,
					ReduceMotion: true,
					OnChange:     func(next []filter.Condition) { values = next; changes++ },
				})
				if mutate {
					mutate = false
					values[0].Operator = "neq"
				}
			}, 1000, 520)
			tt.SetLocale("en")

			click(t, tt, menu.trigger, "Add filter")
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyRight)
			tt.Advance(time.Second)

			b := access(t, tt, ui.RoleMenuItemRadio, "中文项目").Bounds
			x, y := b.X+b.W/2, b.Y+b.H/2
			tt.Press(x, y)
			mutate = true
			tt.Release(x, y)
			if changes != 0 || values[0].Operator != "neq" || values[0].Values[0] != "p1" {
				t.Fatalf("leaf dispatch overwrote non-primary operator condition: changes=%d values=%+v", changes, values)
			}
		})

		t.Run(menu.name+"/duplicate-field-before-release", func(t *testing.T) {
			var state filter.State
			values := []filter.Condition{
				{ID: "p1", Field: "project", Operator: "eq", Values: []string{"p1"}},
				{ID: "other", Field: "status", Operator: "in", Values: []string{"running"}},
			}
			fs := fields()
			mutate := false
			changes := 0
			tt := ui.NewTester(func(c *ui.Context) {
				filter.Editor(c, &state, values, fs, filter.Options{
					MenuStyle:    menu.style,
					ReduceMotion: true,
					OnChange:     func(next []filter.Condition) { values = next; changes++ },
				})
				if mutate {
					mutate = false
					values[1].Field = "project"
				}
			}, 1000, 520)
			tt.SetLocale("en")

			click(t, tt, menu.trigger, "Add filter")
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyRight)
			tt.Advance(time.Second)

			b := access(t, tt, ui.RoleMenuItemRadio, "中文项目").Bounds
			x, y := b.X+b.W/2, b.Y+b.H/2
			tt.Press(x, y)
			mutate = true
			tt.Release(x, y)
			if changes != 0 || values[0].Values[0] != "p1" {
				t.Fatalf("leaf dispatch accepted duplicate field: changes=%d values=%+v", changes, values)
			}
		})
	}
}

func TestClickMenuCloseReleasesLargeRowStringsOnEmptySource(t *testing.T) {
	for _, tc := range []struct {
		name  string
		count int
	}{
		{"cached-size", 32},
		{"oversized", 320},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state filter.State
			makeFields := func() ([]filter.Field, weak.Pointer[byte], weak.Pointer[byte]) {
				opts := make([]filter.Option, tc.count)
				var weakLabel, weakHint weak.Pointer[byte]
				for i := range opts {
					lbl := strings.Clone("Option payload " + strings.Repeat("x", 32) + "-" + strconv.Itoa(i))
					hint := strings.Clone("Hint payload " + strings.Repeat("h", 32) + "-" + strconv.Itoa(i))
					if i == tc.count-1 {
						weakLabel = weak.Make(unsafe.StringData(lbl))
						weakHint = weak.Make(unsafe.StringData(hint))
					}
					opts[i] = filter.Option{ID: "opt-" + strconv.Itoa(i), Label: lbl, Hint: hint}
				}
				fs := []filter.Field{{
					ID:        "big",
					Label:     "Big field",
					Kind:      filter.Choice,
					Operators: []filter.Operator{{ID: "eq", Label: "is"}},
					Options:   opts,
				}}
				return fs, weakLabel, weakHint
			}

			fs, weakLabel, weakHint := makeFields()
			tt := ui.NewTester(func(c *ui.Context) {
				filter.Editor(c, &state, nil, fs, filter.Options{MenuStyle: filter.ClickMenu})
			}, 640, 480)
			tt.SetLocale("en")

			click(t, tt, ui.RoleButton, "Add filter")
			click(t, tt, ui.RoleMenuItem, "Big field")
			tt.Key(0, ui.KeyEscape)
			fs = nil
			for range 4 {
				tt.Advance(250 * time.Millisecond)
				tt.Frame()
			}

			for range 4 {
				runtime.GC()
				if weakLabel.Value() == nil && weakHint.Value() == nil {
					break
				}
			}
			if weakLabel.Value() != nil || weakHint.Value() != nil {
				t.Fatalf("filter State retained menu row strings after close and empty source (label=%v hint=%v)", weakLabel.Value() != nil, weakHint.Value() != nil)
			}
			runtime.KeepAlive(tt)
			runtime.KeepAlive(&state)
		})
	}
}
