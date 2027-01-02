package working_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/working"
)

func TestRoundMetricsDetailsHeldEnter(t *testing.T) {
	ref := working.MetricsRef{Round: "4", Window: "held-enter"}
	snap := working.MetricsSnapshot{
		Ref:      ref,
		Terminal: true,
		Outcome:  "Completed",
		Metrics: []working.Metric{
			{ID: working.MetricIDTotal, Label: "Total", Value: "1.2k", Known: true},
			{ID: working.MetricIDElapsed, Label: "Elapsed", Value: "3.4s", Known: true},
		},
	}

	t.Run("close-button-held-enter", func(t *testing.T) {
		h := newWindow(t, func() {
			working.RoundMetrics(snapOf(snap), refOf(ref), working.MetricsOptions{})
		}, 640, 460, testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Details")
		if !h.HasText("Round 4") {
			t.Fatal("precondition: round details popover did not open")
		}
		h.MustFocus("Close")

		h.KeyPress(0, ui.KeyEnter)
		if h.HasText("Round 4") {
			t.Fatal("Enter on Close button did not close round details popover")
		}
		if !h.Focused("Details") {
			t.Fatal("closing round details popover did not return focus to Details trigger")
		}

		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		if h.HasText("Round 4") {
			t.Fatal("held Enter on Close button reopened round details popover via inherited repeat")
		}

		h.Key(0, ui.KeyEnter)
		if !h.HasText("Round 4") {
			t.Fatal("fresh Enter on Details trigger did not reopen round details popover")
		}
	})

	t.Run("trigger-held-enter", func(t *testing.T) {
		h := newWindow(t, func() {
			working.RoundMetrics(snapOf(snap), refOf(ref), working.MetricsOptions{})
		}, 640, 460, testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustFocus("Details")
		h.KeyPress(0, ui.KeyEnter)
		if !h.HasText("Round 4") {
			t.Fatal("initial Enter on RoundMetrics Details trigger did not open popover")
		}

		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		if !h.HasText("Round 4") {
			t.Fatal("held Enter on RoundMetrics Details trigger oscillated popover back closed")
		}

		h.Key(0, ui.KeyEnter)
		if h.HasText("Round 4") {
			t.Fatal("fresh Enter on RoundMetrics Details trigger did not close popover")
		}
	})
}

func TestBarDetailsHeldEnter(t *testing.T) {
	ref := working.MetricsRef{Round: "2", Window: "bar-held-enter"}
	data := working.BarData{
		Visible: true,
		Status:  "Ready",
		Slot:    ref,
		Snapshot: working.MetricsSnapshot{
			Ref: ref,
			Metrics: []working.Metric{
				{ID: working.MetricIDTotal, Label: "Total", Value: "800", Known: true, Group: "Tokens"},
			},
		},
	}

	h := newWindow(t, func() {
		working.Bar(barData(data), working.BarOptions{
			MetricsOptions: working.MetricsOptions{
				OnSettings: func(working.MetricsRef, string) {},
			},
		})
	}, 640, 460, testkit.WithReduceMotion(true))
	h.SetLocale("en")

	h.MustFocus("Details")
	h.KeyPress(0, ui.KeyEnter)
	if !h.HasText("Displayed metrics") {
		t.Fatal("initial Enter on Bar Details trigger did not open popover")
	}

	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if !h.HasText("Displayed metrics") {
		t.Fatal("held Enter on Bar Details trigger oscillated popover back closed")
	}

	h.Key(0, ui.KeyEnter)
	if h.HasText("Displayed metrics") {
		t.Fatal("fresh Enter on Bar Details trigger did not close popover")
	}
}
