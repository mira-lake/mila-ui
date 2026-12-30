package chart_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestSparklineStaticAfterHover(t *testing.T) {
	var st chart.SparklineState
	if err := st.Replace(sparklineSample()); err != nil {
		t.Fatal(err)
	}

	mounted, static := ui.NewSignal(true), ui.NewSignal(false)
	var events []string

	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			ui.DynamicOn(static.Get, func(v bool) {
				chart.Sparkline(&st, chart.SparklineOptions{
					Label:     prop.Str("Output speed"),
					Unit:      prop.Str("tok/s"),
					ShowValue: true,
					Static:    v,
					OnInspect: func(id string) {
						events = append(events, id)
					},
				})
			})
		})
	}, testkit.WithSize(360, 140), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	plot := h.MustAccessByRole(ui.RoleGroup, "Output speed")
	r := plot.Bounds
	h.MoveTo(ui.Point{X: r.X + 4, Y: r.Y + r.H/2})
	if st.InspectedID() != "p0" {
		t.Fatalf("pointer hover did not inspect p0: id=%q events=%v", st.InspectedID(), events)
	}

	if err := st.Replace(sparklineSample()); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if len(events) != 1 || events[0] != "p0" {
		t.Fatalf("unexpected inspection on refresh: %q", events)
	}
	static.Set(true)
	h.Frame()
	h.Frame()
	h.Advance(time.Second)

	if st.InspectedID() != "" || len(events) != 2 || events[len(events)-1] != "" {
		t.Fatalf("Static switch after pointer hover missed OnInspect(\"\"): id=%q events=%v", st.InspectedID(), events)
	}

	static.Set(false)
	h.Frame()
	h.MoveTo(ui.Point{X: r.X + r.W - 4, Y: r.Y + r.H/2})
	if st.InspectedID() != "p3" {
		t.Fatalf("last point not inspected: %q", st.InspectedID())
	}
	static.Set(true)
	mounted.Set(false)
	h.Frame()
	if st.InspectedID() != "" {
		t.Fatalf("inspection survived static unmount: %q", st.InspectedID())
	}
}
