package filtercore

import (
	"strconv"
	"testing"
)

func BenchmarkProjectFieldRows(b *testing.B) {
	for _, n := range []int{100, 1000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			fields := make(testFieldCatalog, n)
			items := make([]Condition, n)
			for i := range n {
				fid := "f-" + strconv.Itoa(i)
				fields[i] = testField{
					ID:        fid,
					Label:     "Field " + strconv.Itoa(i),
					Kind:      KindChoice,
					Operators: []Operator{{ID: "eq", Label: "is"}},
					Options:   []Option{{ID: "o1", Label: "Opt 1"}},
				}
				items[i] = Condition{
					ID:       "c-" + strconv.Itoa(i),
					Field:    fid,
					Operator: "eq",
					Values:   []string{"o1"},
				}
			}
			cc := &testCondCatalog{items: items}
			var scratch Scratch
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				_ = ProjectFieldRows(&fields, cc, false, "Unavailable", &scratch)
			}
		})
	}
}

func BenchmarkSelectTargetValueCollision(b *testing.B) {
	for _, n := range []int{1000, 5000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			fields := testFieldCatalog{
				{
					ID:        "target",
					Label:     "Target",
					Kind:      KindChoice,
					Operators: []Operator{{ID: "eq", Label: "is"}},
					Options:   []Option{{ID: "v1", Label: "V1"}},
				},
			}
			items := make([]Condition, 0, n+1)
			items = append(items, Condition{ID: "target", Field: "other-0", Operator: "eq", Text: "x"})
			for i := 1; i <= n; i++ {
				items = append(items, Condition{
					ID:       "condition-" + strconv.Itoa(i),
					Field:    "other-" + strconv.Itoa(i),
					Operator: "eq",
					Text:     "x",
				})
			}
			cc := &testCondCatalog{items: items}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				var st State
				_, _, _, ok := st.SelectTargetValue(ConditionKey{}, cc, &fields, "target", "v1")
				if !ok {
					b.Fatal("SelectTargetValue failed")
				}
			}
		})
	}
}

func BenchmarkProjectRowsAndChipsColdAndWarm(b *testing.B) {
	const n = 200
	fields := make(testFieldCatalog, n)
	items := make([]Condition, n)
	for i := range n {
		fid := "f-" + strconv.Itoa(i)
		fields[i] = testField{
			ID:        fid,
			Label:     "Field " + strconv.Itoa(i),
			Kind:      KindChoice,
			Operators: []Operator{{ID: "eq", Label: "is"}},
			Options:   []Option{{ID: "o1", Label: "Opt 1"}},
		}
		items[i] = Condition{
			ID:       "c-" + strconv.Itoa(i),
			Field:    fid,
			Operator: "eq",
			Values:   []string{"o1"},
		}
	}
	cc := &testCondCatalog{items: items}

	b.Run("field-rows-cold-200", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			var scratch Scratch
			_ = ProjectFieldRows(&fields, cc, false, "Unavailable", &scratch)
		}
	})
	b.Run("field-rows-warm-200", func(b *testing.B) {
		var scratch Scratch
		_ = ProjectFieldRows(&fields, cc, false, "Unavailable", &scratch)
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			_ = ProjectFieldRows(&fields, cc, false, "Unavailable", &scratch)
		}
	})
	b.Run("chips-cold-200", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			var scratch Scratch
			_ = ProjectChips(&fields, cc, "Unavailable", &scratch)
		}
	})
	b.Run("chips-warm-200", func(b *testing.B) {
		var scratch Scratch
		_ = ProjectChips(&fields, cc, "Unavailable", &scratch)
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			_ = ProjectChips(&fields, cc, "Unavailable", &scratch)
		}
	})
}
