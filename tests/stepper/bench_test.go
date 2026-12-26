package stepper_test

import (
	"strconv"
	"testing"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
)

func BenchmarkPlan(b *testing.B) {
	for _, n := range []int{8, 128} {
		items := make([]stepper.StepItem, n)
		for i := range items {
			items[i] = stepper.StepItem{ID: strconv.Itoa(i), Title: "Step", State: status.Pending}
		}
		for _, op := range []string{"detail", "current", "same"} {
			b.Run(op+"/"+strconv.Itoa(n), func(b *testing.B) {
				var st stepper.State
				if err := st.Replace(items, "0"); err != nil {
					b.Fatal(err)
				}
				testkit.New(b, func() { stepper.Stepper(st.StepItems, stepper.Options{Current: st.Current, LabelsBelow: true}) }, testkit.WithReduceMotion(true))
				last := items[n-1].ID
				i := 0
				b.ReportAllocs()
				for b.Loop() {
					i = 1 - i
					switch op {
					case "detail":
						st.Update(last, status.Pending, items[i].ID)
					case "current":
						st.SetCurrent(items[i].ID)
					default:
						if err := st.Replace(items, "0"); err != nil {
							b.Fatal(err)
						}
					}
				}
			})
		}
	}
}
