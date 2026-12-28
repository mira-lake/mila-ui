package filter_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filter"
)

func BenchmarkClickMenuArrowNavigationWithLargeOtherField(b *testing.B) {
	eq := []filter.Operator{{ID: "eq", Label: "is"}}
	for _, otherCount := range []int{0, 20000} {
		b.Run("other-"+strconv.Itoa(otherCount), func(b *testing.B) {
			smallOpts := make([]filter.Option, 5)
			for i := range smallOpts {
				smallOpts[i] = filter.Option{ID: "s-" + strconv.Itoa(i), Label: "Small " + strconv.Itoa(i)}
			}
			largeOpts := make([]filter.Option, otherCount)
			for i := range largeOpts {
				largeOpts[i] = filter.Option{ID: "l-" + strconv.Itoa(i), Label: "Large " + strconv.Itoa(i)}
			}
			fs := []filter.Field{
				{ID: "small", Label: "Small", Kind: filter.Choice, Operators: eq, Options: smallOpts},
				{ID: "large", Label: "Large", Kind: filter.Choice, Operators: eq, Options: largeOpts},
			}
			var state filter.State
			values := ui.NewSignalFunc([]filter.Condition(nil), nil)
			h := testkit.New(b, func() {
				filter.Editor(&state, values, fs, filter.Options{
					MenuStyle: filter.ClickMenu,
					OnChange:  func(next []filter.Condition) { values.Set(next) },
				})
			}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			add, ok := h.AccessByRole(ui.RoleButton, "Add filter")
			if !ok {
				b.Fatal("missing Add filter")
			}
			h.ClickAt(add.Bounds.Center())
			h.Key(0, ui.KeyHome)
			h.Key(0, ui.KeyRight)
			// Warm up.
			for range 5 {
				h.Key(0, ui.KeyDown)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				h.Key(0, ui.KeyDown)
			}
		})
	}
}

func BenchmarkCascadingSubmenuUnrelatedFieldUpdate(b *testing.B) {
	eq := []filter.Operator{{ID: "eq", Label: "is"}}
	for _, optCount := range []int{100, 400, 800} {
		b.Run("opts-"+strconv.Itoa(optCount), func(b *testing.B) {
			opts := make([]filter.Option, optCount)
			for i := range opts {
				opts[i] = filter.Option{ID: "o-" + strconv.Itoa(i), Label: "Option " + strconv.Itoa(i)}
			}
			fs := []filter.Field{
				{ID: "many", Label: "Many", Kind: filter.Choice, Operators: eq, Options: opts},
				{ID: "other", Label: "Other", Kind: filter.Choice, Operators: eq, Options: []filter.Option{{ID: "x", Label: "X"}}},
			}
			fsSig := ui.NewSignalFunc(fs, nil)
			values := ui.NewSignalFunc([]filter.Condition{{
				ID: "many", Field: "many", Operator: "eq", Values: []string{"o-" + strconv.Itoa(optCount-1)},
			}}, nil)
			var state filter.State
			h := testkit.New(b, func() {
				filter.Editor(&state, values, fsSig, filter.Options{
					MenuStyle: filter.CascadingMenu,
					OnChange:  func(next []filter.Condition) { values.Set(next) },
				})
			}, testkit.WithSize(1080, 640), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			add, ok := h.AccessByRole(ui.RoleMenuButton, "Add filter")
			if !ok {
				b.Fatal("missing Add filter")
			}
			h.ClickAt(add.Bounds.Center())
			h.Key(0, ui.KeyHome)
			h.Key(0, ui.KeyRight)
			h.Advance(time.Second)

			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				fs[1].Label = "Other " + strconv.Itoa(i)
				fsSig.Set(fs)
				h.Frame()
			}
		})
	}
}

func BenchmarkDynamicConditionUpdateWithLargeFields(b *testing.B) {
	eq := []filter.Operator{{ID: "eq", Label: "is"}}
	largeOpts := make([]filter.Option, 20000)
	for i := range largeOpts {
		largeOpts[i] = filter.Option{ID: "o-" + strconv.Itoa(i), Label: "Opt " + strconv.Itoa(i)}
	}
	fs := []filter.Field{
		{ID: "small", Label: "Small", Kind: filter.Choice, Operators: eq, Options: []filter.Option{
			{ID: "a", Label: "A"},
			{ID: "b", Label: "B"},
		}},
		{ID: "large", Label: "Large", Kind: filter.Choice, Operators: eq, Options: largeOpts},
	}
	fsSig := ui.NewSignalFunc(fs, nil)
	condsSig := ui.NewSignalFunc([]filter.Condition{
		{ID: "small", Field: "small", Operator: "eq", Values: []string{"a"}},
	}, nil)
	var state filter.State
	h := testkit.New(b, func() {
		filter.Editor(&state, condsSig, fsSig, filter.Options{
			MenuStyle: filter.ClickMenu,
			OnChange:  func(next []filter.Condition) { condsSig.Set(next) },
		})
	}, testkit.WithSize(720, 420), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	condA := []filter.Condition{{ID: "small", Field: "small", Operator: "eq", Values: []string{"a"}}}
	condB := []filter.Condition{{ID: "small", Field: "small", Operator: "eq", Values: []string{"b"}}}

	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		if i%2 == 0 {
			condsSig.Set(condB)
		} else {
			condsSig.Set(condA)
		}
		h.Frame()
	}
}

func BenchmarkFilterHot(b *testing.B) {
	for _, scenario := range []string{"arrow", "forward", "chips"} {
		b.Run(scenario, func(b *testing.B) {
			fs := fields()
			cs := projectConditions()
			if scenario == "chips" {
				for i := range 19 {
					f := fs[0]
					f.ID = "field" + strconv.Itoa(i)
					fs = append(fs, f)
					c := cs[0]
					c.ID, c.Field = f.ID, f.ID
					cs = append(cs, c)
				}
			} else {
				fs[0].Options = make([]filter.Option, 20000)
				for i := range fs[0].Options {
					id := strconv.Itoa(i)
					fs[0].Options[i] = filter.Option{ID: id, Label: id}
				}
				cs[0].Values = []string{"19999"}
			}
			sig := ui.NewSignalFunc(fs, nil)
			var st filter.State
			h := testkit.New(b, func() { filter.Editor(&st, cs, sig, filter.Options{OnChange: func([]filter.Condition) {}}) }, testkit.WithSize(1080, 640), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			if scenario != "chips" {
				add, ok := h.AccessByRole(ui.RoleButton, "Add filter")
				if !ok {
					b.Fatal("missing add trigger")
				}
				h.ClickAt(add.Bounds.Center())
				h.Key(0, ui.KeyRight)
				if !st.Open() {
					b.Fatal("menu closed")
				}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				switch scenario {
				case "chips":
					fs[1].Label = strconv.Itoa(i)
					sig.Set(fs)
					h.Frame()
				case "forward":
					h.Key(0, ui.KeyRight)
				default:
					if i%2 == 0 {
						h.Key(0, ui.KeyDown)
					} else {
						h.Key(0, ui.KeyUp)
					}
				}
			}
		})
	}
}
