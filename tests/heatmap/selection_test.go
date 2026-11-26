package heatmap_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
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
				var s heatmap.ActivityHeatmapState
				if err := s.Replace(original.Date, end, []heatmap.HeatmapDay{original}); err != nil {
					t.Fatal(err)
				}
				s.Selected = prior
				var replace bool
				var calls []heatmap.HeatmapDay
				tt := ui.NewTester(func(c *ui.Context) {
					heatmap.ActivityHeatmap(c, &s, heatmap.ActivityHeatmapOptions{
						CellSize: 20, ReduceMotion: true, OnSelect: func(day heatmap.HeatmapDay) {
							if s.Selected != day.Date {
								t.Errorf("OnSelect(%+v) saw Selected = %q", day, s.Selected)
							}
							calls = append(calls, day)
						},
					})
					// Adopt after the buttons are built, before their input actions run.
					if replace {
						replace = false
						if err := s.Replace(tc.start, tc.end, tc.points); (err != nil) != tc.rejected {
							t.Fatalf("Replace returned %v, want rejection %t", err, tc.rejected)
						}
					}
				}, 520, 320)
				tt.SetLocale("en")
				cell, ok := tt.AccessByRole(ui.RoleButton, original.Label)
				if !ok || cell.Bounds.W <= 0 || cell.Bounds.H <= 0 {
					t.Fatalf("missing day button: %+v", cell)
				}
				x, y := cell.Bounds.X+cell.Bounds.W/2, cell.Bounds.Y+cell.Bounds.H/2
				if input.key == 0 {
					tt.Press(x, y)
				} else {
					tt.Key(0, ui.KeyTab)
				}
				if !tt.Focused(original.Label) || len(calls) != 0 || s.Selected != prior {
					t.Fatalf("before activation: focus = %t, calls = %+v, selected = %q", tt.Focused(original.Label), calls, s.Selected)
				}
				replace = tc.start != ""
				if input.key == 0 {
					tt.Release(x, y)
				} else {
					tt.Key(0, input.key)
				}
				if s.Selected != tc.wantSelected {
					t.Errorf("Selected = %q, want %q", s.Selected, tc.wantSelected)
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
				if cell, ok := tt.AccessByRole(ui.RoleButton, tc.want.Label); !ok || !cell.Focused || cell.Description != "Selected date" {
					t.Errorf("selected day button = %+v", cell)
				}
			})
		}
	}
}

func TestActivityHeatmapSelectionCallbackCanReplace(t *testing.T) {
	var s heatmap.ActivityHeatmapState
	day := heatmap.HeatmapDay{Date: "2025-04-01", Value: 2, Label: "Two activities"}
	if err := s.Replace(day.Date, day.Date, []heatmap.HeatmapDay{day}); err != nil {
		t.Fatal(err)
	}
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		heatmap.ActivityHeatmap(c, &s, heatmap.ActivityHeatmapOptions{OnSelect: func(got heatmap.HeatmapDay) {
			calls++
			if got != day || s.Selected != day.Date {
				t.Fatalf("OnSelect(%+v) saw Selected = %q", got, s.Selected)
			}
			if err := s.Replace("2025-04-02", "2025-04-02", nil); err != nil {
				t.Fatal(err)
			}
		}})
	}, 480, 320)
	if err := tt.Click(day.Label); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || s.Selected != "" || s.Summary().Peak.Date != "2025-04-02" {
		t.Fatalf("after OnSelect: calls = %d, selected = %q, peak = %+v", calls, s.Selected, s.Summary().Peak)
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
			var s heatmap.ActivityHeatmapState
			if err := s.Replace("2025-03-10", "2025-03-25", nil); err != nil {
				t.Fatal(err)
			}
			adopt := func() {
				if err := s.Replace(tc.start, tc.end, nil); err != nil {
					t.Fatal(err)
				}
			}
			var replace, nextBuild bool
			calls := 0
			tt := ui.NewTester(func(c *ui.Context) {
				if nextBuild {
					nextBuild = false
					adopt()
				}
				heatmap.ActivityHeatmap(c, &s, heatmap.ActivityHeatmapOptions{
					ReduceMotion: true, OnSelect: func(heatmap.HeatmapDay) { calls++ },
				})
				if replace {
					replace = false
					if tc.beforeFocus {
						nextBuild = true
					} else {
						adopt()
					}
				}
			}, 520, 320)
			if err := tt.Click(source + " · 0"); err != nil {
				t.Fatal(err)
			}
			replace = true
			tt.Key(0, tc.key)
			if calls != 1 {
				t.Errorf("week navigation invoked OnSelect: %d calls including initial click", calls)
			}
			if tc.want == "" {
				if s.Selected != "" {
					t.Errorf("removed date still selected: %q", s.Selected)
				}
				for _, n := range tt.AccessAll() {
					if n.Role == ui.RoleButton && n.Focused {
						t.Errorf("week navigation from removed date focused %q", n.Name)
					}
				}
			} else if !tt.Focused(tc.want+" · 0") || s.Selected != source {
				t.Errorf("want focus on %s and selection on %s, got focused = %t, selected = %q", tc.want, source, tt.Focused(tc.want+" · 0"), s.Selected)
			}
		})
	}
}

func TestActivityHeatmapWeekFocusDiscardedWhenDisabled(t *testing.T) {
	var s heatmap.ActivityHeatmapState
	const source, target = "2025-05-01", "2025-05-08"
	if err := s.Replace(source, target, nil); err != nil {
		t.Fatal(err)
	}
	var disableAfterBuild, disabled bool
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Disabled(disabled).Children(func() {
			heatmap.ActivityHeatmap(c, &s, heatmap.ActivityHeatmapOptions{
				ReduceMotion: true, OnSelect: func(heatmap.HeatmapDay) { calls++ },
			})
		})
		if disableAfterBuild {
			disableAfterBuild = false
			disabled = true
		}
	}, 520, 320)
	if err := tt.Click(source + " · 0"); err != nil {
		t.Fatal(err)
	}
	disableAfterBuild = true
	tt.Key(0, ui.KeyRight)
	if cell, ok := tt.AccessByRole(ui.RoleButton, target+" · 0"); !ok || !cell.Disabled {
		t.Fatalf("week target was not disabled: %+v", cell)
	}
	disabled = false
	tt.Frame()
	cell, ok := tt.AccessByRole(ui.RoleButton, target+" · 0")
	if !ok || cell.Disabled || cell.Focused || s.Selected != source || calls != 1 {
		t.Fatalf("after enabling: target = %+v, selected = %q, calls = %d", cell, s.Selected, calls)
	}
}
