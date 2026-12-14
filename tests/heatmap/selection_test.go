package heatmap_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/heatmap"
)

func TestActivityHeatmapActivationUsesCurrentDay(t *testing.T) {
	original := heatmap.HeatmapDay{Date: "2024-02-29", Value: 8, Label: "Morning total"}
	updated := heatmap.HeatmapDay{Date: original.Date, Value: 19, Label: "Daily total"}
	zero := heatmap.HeatmapDay{Date: original.Date, Label: "2024-02-29 · 0"}
	const end = "2024-03-14"
	const prior = "2024-03-01"
	for _, tc := range []struct {
		name, start, end string
		points           []heatmap.HeatmapDay
		want             heatmap.HeatmapDay
		wantSelected     string
		rejected         bool
	}{
		{name: "stable", want: original, wantSelected: original.Date},
		{name: "updated", start: original.Date, end: end, points: []heatmap.HeatmapDay{updated}, want: updated, wantSelected: original.Date},
		{name: "shifted", start: "2024-02-20", end: end, points: []heatmap.HeatmapDay{updated}, want: updated, wantSelected: original.Date},
		{name: "zero filled", start: original.Date, end: end, want: zero, wantSelected: original.Date},
		{name: "disjoint", start: "2024-04-01", end: "2024-04-14"},
		{name: "prior selection retained", start: prior, end: end, wantSelected: prior},
		{name: "rejected", start: end, end: original.Date, rejected: true, want: original, wantSelected: original.Date},
	} {
		for _, input := range []struct {
			name string
			key  ui.Key
		}{{name: "pointer"}, {name: "enter", key: ui.KeyEnter}, {name: "space", key: ui.KeySpace}} {
			t.Run(tc.name+"/"+input.name, func(t *testing.T) {
				var st heatmap.ActivityHeatmapState
				if err := st.Replace(original.Date, end, []heatmap.HeatmapDay{original}); err != nil {
					t.Fatal(err)
				}
				st.Selected = prior
				st.SetCellSize(20)
				var calls []heatmap.HeatmapDay
				h := testkit.New(t, func() {
					heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
						OnSelect: func(day heatmap.HeatmapDay) {
							if st.Selected != day.Date {
								t.Errorf("OnSelect(%+v) saw Selected = %q", day, st.Selected)
							}
							calls = append(calls, day)
						},
					})
				}, testkit.WithSize(520, 320), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()
				cell, ok := h.AccessByRole(ui.RoleButton, original.Label)
				if !ok || cell.Bounds.W <= 0 || cell.Bounds.H <= 0 {
					t.Fatalf("missing day button: %+v", cell)
				}
				pt := ui.Point{X: cell.Bounds.X + cell.Bounds.W/2, Y: cell.Bounds.Y + cell.Bounds.H/2}
				if input.key == 0 {
					h.Press(pt, 0)
				} else {
					h.Key(0, ui.KeyTab)
				}
				if !h.Focused(original.Label) || len(calls) != 0 || st.Selected != prior {
					t.Fatalf("before activation: focus = %t, calls = %+v, selected = %q", h.Focused(original.Label), calls, st.Selected)
				}
				if tc.start != "" {
					if err := st.Replace(tc.start, tc.end, tc.points); (err != nil) != tc.rejected {
						t.Fatalf("Replace returned %v, want rejection %t", err, tc.rejected)
					}
				}
				if input.key == 0 {
					h.Release(pt)
				} else {
					h.Key(0, input.key)
				}
				if st.Selected != tc.wantSelected {
					t.Errorf("Selected = %q, want %q", st.Selected, tc.wantSelected)
				}
				if tc.want.Date == "" {
					if len(calls) != 0 {
						t.Errorf("removed day invoked OnSelect: %+v", calls)
					}
					return
				}
				if len(calls) != 1 || calls[0] != tc.want {
					t.Errorf("OnSelect calls = %+v, want [%+v]", calls, tc.want)
				}
				if cell, ok := h.AccessByRole(ui.RoleButton, tc.want.Label); !ok || !cell.Focused || cell.Description != "Selected date" {
					t.Errorf("selected day button = %+v", cell)
				}
			})
		}
	}
}

func TestActivityHeatmapSelectionCallbackCanReplace(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	day := heatmap.HeatmapDay{Date: "2025-04-01", Value: 2, Label: "Two activities"}
	if err := st.Replace(day.Date, day.Date, []heatmap.HeatmapDay{day}); err != nil {
		t.Fatal(err)
	}
	calls := 0
	h := testkit.New(t, func() {
		heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{OnSelect: func(got heatmap.HeatmapDay) {
			calls++
			if got != day || st.Selected != day.Date {
				t.Fatalf("OnSelect(%+v) saw Selected = %q", got, st.Selected)
			}
			if err := st.Replace("2025-04-02", "2025-04-02", nil); err != nil {
				t.Fatal(err)
			}
		}})
	}, testkit.WithSize(480, 320))
	if err := h.Click(day.Label); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || st.Selected != "" || st.Summary().Peak.Date != "2025-04-02" {
		t.Fatalf("after OnSelect: calls = %d, selected = %q, peak = %+v", calls, st.Selected, st.Summary().Peak)
	}
}

func TestActivityHeatmapWeekFocusAcrossReplace(t *testing.T) {
	const source = "2025-03-12"
	for _, tc := range []struct {
		name, start, end, want string
		key                    ui.Key
		beforeFocus            bool
	}{
		{name: "right", start: "2025-03-04", end: "2025-03-25", key: ui.KeyRight, want: "2025-03-19"},
		{name: "left", start: "2025-02-24", end: "2025-03-25", key: ui.KeyLeft, want: "2025-03-05"},
		{name: "end of range", start: source, end: "2025-03-15", key: ui.KeyRight, want: "2025-03-15"},
		{name: "source removed", start: "2025-04-01", end: "2025-04-25", key: ui.KeyRight},
		{name: "target moves before focus", start: "2025-03-04", end: "2025-03-25", key: ui.KeyRight, want: "2025-03-19", beforeFocus: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st heatmap.ActivityHeatmapState
			if err := st.Replace("2025-03-10", "2025-03-25", nil); err != nil {
				t.Fatal(err)
			}
			adopt := func() {
				if err := st.Replace(tc.start, tc.end, nil); err != nil {
					t.Fatal(err)
				}
			}
			calls := 0
			h := testkit.New(t, func() {
				heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
					OnSelect: func(heatmap.HeatmapDay) { calls++ },
				})
			}, testkit.WithSize(520, 320), testkit.WithReduceMotion(true))
			if err := h.Click(source + " · 0"); err != nil {
				t.Fatal(err)
			}
			if !tc.beforeFocus {
				adopt()
			}
			h.Key(0, tc.key)
			if tc.beforeFocus {
				adopt()
				h.Frame()
			}
			if calls != 1 {
				t.Errorf("week navigation invoked OnSelect: %d calls including initial click", calls)
			}
			if tc.want == "" {
				if st.Selected != "" {
					t.Errorf("removed date still selected: %q", st.Selected)
				}
				for _, n := range h.AccessAll() {
					if n.Role == ui.RoleButton && n.Focused {
						t.Errorf("week navigation from removed date focused %q", n.Name)
					}
				}
			} else if !h.Focused(tc.want+" · 0") || st.Selected != source {
				t.Errorf("want focus on %s and selection on %s, got focused = %t, selected = %q", tc.want, source, h.Focused(tc.want+" · 0"), st.Selected)
			}
		})
	}
}

func TestActivityHeatmapWeekFocusDiscardedWhenDisabled(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	const source, target = "2025-05-01", "2025-05-08"
	if err := st.Replace(source, target, nil); err != nil {
		t.Fatal(err)
	}
	disabledSig := ui.NewSignal(false)
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Disabled(disabledSig).Children(func() {
			heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
				OnSelect: func(heatmap.HeatmapDay) { calls++ },
			})
		})
	}, testkit.WithSize(520, 320), testkit.WithReduceMotion(true))
	if err := h.Click(source + " · 0"); err != nil {
		t.Fatal(err)
	}
	disabledSig.Set(true)
	h.Frame()
	h.Key(0, ui.KeyRight)
	if cell, ok := h.AccessByRole(ui.RoleButton, target+" · 0"); !ok || !cell.Disabled {
		t.Fatalf("week target was not disabled: %+v", cell)
	}
	disabledSig.Set(false)
	h.Frame()
	cell, ok := h.AccessByRole(ui.RoleButton, target+" · 0")
	if !ok || cell.Disabled || cell.Focused || st.Selected != source || calls != 1 {
		t.Fatalf("after enabling: target = %+v, selected = %q, calls = %d", cell, st.Selected, calls)
	}
}
