package heatmap_test

import (
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/heatmap"
)

const yearStart, yearEnd = "2025-01-01", "2025-12-31"

func framePending(h *testkit.Harness) bool {
	return h.Animating() || h.FrameRequested() || h.Timers() > 0
}

func mustReplace(t testing.TB, st *heatmap.ActivityHeatmapState, start, end string, days []heatmap.HeatmapDay) {
	t.Helper()
	if err := st.Replace(start, end, days); err != nil {
		t.Fatal(err)
	}
}

type pollCase struct {
	name           string
	original, poll []heatmap.HeatmapDay
}

func pollCases() []pollCase {
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	var cases []pollCase
	for _, size := range []struct {
		name  string
		count int
	}{{"full", 365}, {"sparse", 50}} {
		days := make([]heatmap.HeatmapDay, size.count)
		for i := range days {
			key := start.AddDate(0, 0, i*365/size.count).Format(time.DateOnly)
			days[i] = heatmap.HeatmapDay{Date: key, Value: float64(i % 17)}
			if size.count == 50 {
				days[i].Label = "Activity on " + key
			}
		}
		reversed, shuffled := slices.Clone(days), slices.Clone(days)
		slices.Reverse(reversed)
		rand.New(rand.NewPCG(1, 2)).Shuffle(len(shuffled), func(i, j int) {
			shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
		})
		cases = append(cases,
			pollCase{size.name + "/ordered", days, days},
			pollCase{size.name + "/reversed", days, reversed},
			pollCase{size.name + "/shuffled", days, shuffled},
		)
	}
	return cases
}

func TestRepeatSnapshotAllocations(t *testing.T) {
	for _, tc := range pollCases() {
		t.Run(tc.name, func(t *testing.T) {
			var st heatmap.ActivityHeatmapState
			mustReplace(t, &st, yearStart, yearEnd, tc.original)
			st.Selected = "2025-06-15"
			before := st.Summary()
			allocs := testing.AllocsPerRun(30, func() {
				if err := st.Replace(yearStart, yearEnd, tc.poll); err != nil {
					t.Fatal(err)
				}
			})
			if allocs != 0 || st.Selected != "2025-06-15" || st.Summary() != before {
				t.Fatalf("repeat: allocations %g, selected %q, summary %+v", allocs, st.Selected, st.Summary())
			}
		})
	}
}

func BenchmarkRepeatSnapshot(b *testing.B) {
	for _, tc := range pollCases() {
		b.Run(tc.name, func(b *testing.B) {
			var st heatmap.ActivityHeatmapState
			mustReplace(b, &st, yearStart, yearEnd, tc.original)
			b.ReportAllocs()
			for b.Loop() {
				if err := st.Replace(yearStart, yearEnd, tc.poll); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestRepeatSnapshotImplicitDaysAndSelection(t *testing.T) {
	const key = "2025-02-28"
	forms := [][]heatmap.HeatmapDay{nil, {{Date: key}}, {{Date: key, Label: key + " · 0"}}}
	for _, original := range forms {
		var st heatmap.ActivityHeatmapState
		mustReplace(t, &st, yearStart, yearEnd, original)
		for _, poll := range forms {
			for _, selected := range []string{key, "2025-02-29", "2026-01-01"} {
				allocs := testing.AllocsPerRun(10, func() {
					st.Selected = selected
					if err := st.Replace(yearStart, yearEnd, poll); err != nil {
						t.Fatal(err)
					}
				})
				want := ""
				if selected == key {
					want = key
				}
				if allocs != 0 || st.Selected != want {
					t.Fatalf("adopted %v, poll %v, selected %q: %g allocations, retained %q", original, poll, selected, allocs, st.Selected)
				}
			}
		}
	}
}

func TestSnapshotLabelAndSignedZero(t *testing.T) {
	const key = "2025-01-01"
	var st heatmap.ActivityHeatmapState
	negativeZero := math.Copysign(0, -1)
	h := testkit.New(t, func() {
		heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{})
	}, testkit.WithSize(400, 240), testkit.WithReduceMotion(true))
	for _, tc := range []struct {
		value     float64
		label     string
		omit      bool
		wantLabel string
	}{
		{value: 2, label: "First label", wantLabel: "First label"},
		{value: 2, label: "Second label", wantLabel: "Second label"},
		{value: 2, wantLabel: key + " · 2"},
		{value: negativeZero, wantLabel: key + " · -0"},
		{value: negativeZero, label: "Quiet", wantLabel: "Quiet"},
		{label: "Quiet", wantLabel: "Quiet"},
		{omit: true, wantLabel: key + " · 0"},
		{value: negativeZero, label: key + " · -0", wantLabel: key + " · -0"},
		{omit: true, wantLabel: key + " · 0"},
	} {
		days := []heatmap.HeatmapDay{{Date: key, Value: tc.value, Label: tc.label}}
		if tc.omit {
			days = nil
		}
		mustReplace(t, &st, key, key, days)
		h.Frame()
		peak := st.Summary().Peak
		if peak.Date != key || math.Float64bits(peak.Value) != math.Float64bits(tc.value) || peak.Label != tc.wantLabel {
			t.Fatalf("Replace(%v): peak %+v, want %q with value %g", days, peak, tc.wantLabel, tc.value)
		}
		if _, ok := h.AccessByRole(ui.RoleButton, tc.wantLabel); !ok {
			t.Fatalf("Replace(%v): missing cell label %q", days, tc.wantLabel)
		}
	}
}

func TestRepeatSnapshotRejectionIsAtomic(t *testing.T) {
	const start, end = "2025-02-27", "2025-03-01"
	first := heatmap.HeatmapDay{Date: start, Value: 3, Label: "First"}
	last := heatmap.HeatmapDay{Date: end, Value: 1, Label: "Last"}
	var st heatmap.ActivityHeatmapState
	mustReplace(t, &st, start, end, []heatmap.HeatmapDay{first, last})
	before := st.Summary()
	st.Selected = "outside"
	h := testkit.New(t, func() {
		heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{})
	}, testkit.WithSize(400, 240))
	h.Advance(time.Second)
	for _, tc := range []struct {
		start, end string
		days       []heatmap.HeatmapDay
		wantError  string
	}{
		{"2025-2-27", end, nil, "heatmap start:"},
		{start, "2025-02-29", nil, "heatmap end:"},
		{end, start, nil, "1–366 days"},
		{"2024-01-01", "2025-01-01", nil, "1–366 days"},
		{start, start, []heatmap.HeatmapDay{first, first}, "more entries"},
		{start, end, []heatmap.HeatmapDay{last, last}, "duplicated"},
		{start, end, []heatmap.HeatmapDay{first, {Date: "2025-02-29"}}, "day out of range"},
		{start, end, []heatmap.HeatmapDay{first, {Date: "2025-3-1"}}, "cannot parse"},
		{start, end, []heatmap.HeatmapDay{first, {Date: "2025-03-02"}}, "outside the range"},
		{start, end, []heatmap.HeatmapDay{first, {Date: end, Value: -1}}, "invalid value"},
		{start, end, []heatmap.HeatmapDay{first, {Date: end, Value: math.NaN()}}, "invalid value"},
		{start, end, []heatmap.HeatmapDay{first, {Date: end, Value: math.Inf(-1)}}, "invalid value"},
		{start, end, []heatmap.HeatmapDay{first, {Date: end, Value: math.Inf(1)}}, "invalid value"},
		{start, end, []heatmap.HeatmapDay{{Date: end, Value: math.MaxFloat64}, {Date: start, Value: math.MaxFloat64}}, "total exceeds"},
	} {
		err := st.Replace(tc.start, tc.end, tc.days)
		if err == nil || !strings.Contains(err.Error(), tc.wantError) {
			t.Fatalf("Replace(%q, %q, %v): %v, want %q", tc.start, tc.end, tc.days, err, tc.wantError)
		}
		h.Frame()
		_, hasFirst := h.AccessByRole(ui.RoleButton, first.Label)
		_, hasLast := h.AccessByRole(ui.RoleButton, last.Label)
		if st.Summary() != before || st.Selected != "outside" || !hasFirst || !hasLast || framePending(h) {
			t.Fatalf("rejection %q changed snapshot, selection or animation", err)
		}
	}
}
