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
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filter"
)

func TestMenuChoiceResolvesImmutableIDAcrossOptionMutation(t *testing.T) {
	for _, menu := range menuVariants {
		t.Run(menu.name+"/reorder", func(t *testing.T) {
			var state filter.State
			values := ui.NewSignalFunc([]filter.Condition(nil), nil)
			fs := fields()
			fsSig := ui.NewSignalFunc(fs, nil)
			h := testkit.New(t, func() {
				filter.Editor(&state, values, fsSig, filter.Options{
					MenuStyle: menu.style,
					OnChange:  func(next []filter.Condition) { values.Set(next) },
				})
			}, testkit.WithSize(1000, 520), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			click(t, h.Tester, menu.trigger, "Add filter")
			h.Key(0, ui.KeyHome)
			h.Key(0, ui.KeyRight)
			h.Advance(time.Second)

			b := access(t, h.Tester, ui.RoleMenuItemRadio, "中文项目").Bounds
			pt := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
			h.Press(pt, 0)
			fs[0].Options[0], fs[0].Options[2] = fs[0].Options[2], fs[0].Options[0]
			h.Release(pt)
			cur := values.Peek()
			if len(cur) != 1 || len(cur[0].Values) != 1 || cur[0].Values[0] != "p3" {
				t.Fatalf("choice after option reorder = %+v, want option p3", cur)
			}
		})

		t.Run(menu.name+"/disable", func(t *testing.T) {
			var state filter.State
			values := ui.NewSignalFunc([]filter.Condition(nil), nil)
			fs := fields()
			fsSig := ui.NewSignalFunc(fs, nil)
			h := testkit.New(t, func() {
				filter.Editor(&state, values, fsSig, filter.Options{
					MenuStyle: menu.style,
					OnChange:  func(next []filter.Condition) { values.Set(next) },
				})
			}, testkit.WithSize(1000, 520), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			click(t, h.Tester, menu.trigger, "Add filter")
			h.Key(0, ui.KeyHome)
			h.Key(0, ui.KeyRight)
			h.Advance(time.Second)

			b := access(t, h.Tester, ui.RoleMenuItemRadio, "中文项目").Bounds
			pt := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
			h.Press(pt, 0)
			fs[0].Options[2].Disabled = true
			h.Release(pt)
			if len(values.Peek()) != 0 {
				t.Fatalf("disabled option still emitted: %+v", values.Peek())
			}
		})

		t.Run(menu.name+"/kind-mutated-to-multiple", func(t *testing.T) {
			var state filter.State
			values := ui.NewSignalFunc([]filter.Condition(nil), nil)
			fs := fields()
			fsSig := ui.NewSignalFunc(fs, nil)
			changes := 0
			h := testkit.New(t, func() {
				filter.Editor(&state, values, fsSig, filter.Options{
					MenuStyle: menu.style,
					OnChange:  func(next []filter.Condition) { values.Set(next); changes++ },
				})
			}, testkit.WithSize(1000, 520), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			click(t, h.Tester, menu.trigger, "Add filter")
			h.Key(0, ui.KeyHome)
			h.Key(0, ui.KeyRight)
			h.Advance(time.Second)

			b := access(t, h.Tester, ui.RoleMenuItemRadio, "中文项目").Bounds
			pt := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
			h.Press(pt, 0)
			fs[0].Kind = filter.Multiple
			h.Release(pt)
			if changes != 0 || len(values.Peek()) != 0 {
				t.Fatalf("leaf dispatch accepted field mutated to Multiple: changes=%d values=%+v", changes, values.Peek())
			}
		})

		t.Run(menu.name+"/operator-mutated-to-non-primary", func(t *testing.T) {
			var state filter.State
			conds := []filter.Condition{{ID: "p", Field: "project", Operator: "eq", Values: []string{"p1"}}}
			values := ui.NewSignalFunc(conds, nil)
			fs := fields()
			fsSig := ui.NewSignalFunc(fs, nil)
			changes := 0
			h := testkit.New(t, func() {
				filter.Editor(&state, values, fsSig, filter.Options{
					MenuStyle: menu.style,
					OnChange:  func(next []filter.Condition) { values.Set(next); changes++ },
				})
			}, testkit.WithSize(1000, 520), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			click(t, h.Tester, menu.trigger, "Add filter")
			h.Key(0, ui.KeyHome)
			h.Key(0, ui.KeyRight)
			h.Advance(time.Second)

			b := access(t, h.Tester, ui.RoleMenuItemRadio, "中文项目").Bounds
			pt := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
			h.Press(pt, 0)
			conds[0].Operator = "neq"
			h.Release(pt)
			cur := values.Peek()
			if changes != 0 || cur[0].Operator != "neq" || cur[0].Values[0] != "p1" {
				t.Fatalf("leaf dispatch overwrote non-primary operator condition: changes=%d values=%+v", changes, cur)
			}
		})

		t.Run(menu.name+"/duplicate-field-before-release", func(t *testing.T) {
			var state filter.State
			conds := []filter.Condition{
				{ID: "p1", Field: "project", Operator: "eq", Values: []string{"p1"}},
				{ID: "other", Field: "status", Operator: "in", Values: []string{"running"}},
			}
			values := ui.NewSignalFunc(conds, nil)
			fs := fields()
			fsSig := ui.NewSignalFunc(fs, nil)
			changes := 0
			h := testkit.New(t, func() {
				filter.Editor(&state, values, fsSig, filter.Options{
					MenuStyle: menu.style,
					OnChange:  func(next []filter.Condition) { values.Set(next); changes++ },
				})
			}, testkit.WithSize(1000, 520), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			click(t, h.Tester, menu.trigger, "Add filter")
			h.Key(0, ui.KeyHome)
			h.Key(0, ui.KeyRight)
			h.Advance(time.Second)

			b := access(t, h.Tester, ui.RoleMenuItemRadio, "中文项目").Bounds
			pt := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
			h.Press(pt, 0)
			conds[1].Field = "project"
			h.Release(pt)
			cur := values.Peek()
			if changes != 0 || cur[0].Values[0] != "p1" {
				t.Fatalf("leaf dispatch accepted duplicate field: changes=%d values=%+v", changes, cur)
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

			initFs, weakLabel, weakHint := makeFields()
			fsSig := ui.NewSignalFunc(initFs, nil)
			h := testkit.New(t, func() {
				filter.Editor(&state, []filter.Condition(nil), fsSig, filter.Options{MenuStyle: filter.ClickMenu})
			}, testkit.WithSize(640, 480))
			h.SetLocale("en")

			click(t, h.Tester, ui.RoleButton, "Add filter")
			click(t, h.Tester, ui.RoleMenuItem, "Big field")
			h.Key(0, ui.KeyEscape)
			initFs = nil
			fsSig.Set(nil)
			for range 4 {
				h.Advance(250 * time.Millisecond)
				h.Frame()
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
			runtime.KeepAlive(h)
			runtime.KeepAlive(&state)
		})
	}
}
