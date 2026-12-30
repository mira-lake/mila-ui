package chart_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestChartBlurClearsKeyboardInspection(t *testing.T) {
	for _, kind := range []string{"line", "area", "bar", "pie"} {
		t.Run(kind, func(t *testing.T) {
			var (
				lineState chart.LineChartState
				areaState chart.AreaChartState
				barState  chart.BarChartState
				pieState  chart.PieChartState
			)
			if err := lineState.Replace(lineData()); err != nil {
				t.Fatal(err)
			}
			if err := areaState.Replace(areaPair(20)); err != nil {
				t.Fatal(err)
			}
			if err := barState.Replace(barData()); err != nil {
				t.Fatal(err)
			}
			if err := pieState.Replace(pieData()); err != nil {
				t.Fatal(err)
			}

			var inspected, activated []string
			onInspect := func(id string) { inspected = append(inspected, id) }
			onActivate := func(id string) { activated = append(activated, id) }

			inspectedID := func() string {
				switch kind {
				case "line":
					return lineState.InspectedID()
				case "area":
					return areaState.InspectedID()
				case "bar":
					return barState.InspectedID()
				default:
					return pieState.InspectedID()
				}
			}
			programmaticInspect := func(id string) {
				switch kind {
				case "line":
					lineState.Inspect(id)
				case "area":
					areaState.Inspect(id)
				case "bar":
					barState.Inspect(id)
				default:
					pieState.Inspect(id)
				}
			}

			tt := newReducedPlotTester(t, func() {
				ui.Column().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
					switch kind {
					case "line":
						chart.LineChart(&lineState, chart.LineChartOptions{
							Label:      prop.Str("Graph"),
							OnInspect:  onInspect,
							OnActivate: onActivate,
						})
					case "area":
						chart.AreaChart(&areaState, chart.AreaChartOptions{
							LineChartOptions: chart.LineChartOptions{
								Label:      prop.Str("Graph"),
								OnInspect:  onInspect,
								OnActivate: onActivate,
							},
						})
					case "bar":
						chart.BarChart(&barState, chart.BarChartOptions{
							Label:      prop.Str("Graph"),
							OnInspect:  onInspect,
							OnActivate: onActivate,
						})
					case "pie":
						chart.PieChart(&pieState, chart.PieChartOptions{
							Label:      prop.Str("Graph"),
							Donut:      true,
							ShowTotal:  true,
							OnInspect:  onInspect,
							OnActivate: onActivate,
						})
					}
					ui.Button("After")
				})
			}, 640, 500)
			tt.SetLocale("en")

			// Focus plot by Tab, step with keyboard (including held arrow repeat), then Tab out.
			for range 8 {
				tt.Key(0, ui.KeyTab)
				if plot, ok := tt.AccessByRole(ui.RoleGroup, "Graph"); ok && plot.Focused {
					break
				}
			}
			if plot, ok := tt.AccessByRole(ui.RoleGroup, "Graph"); !ok || !plot.Focused {
				t.Fatal("could not focus plot via Tab")
			}

			tt.KeyPress(0, ui.KeyRight)
			tt.KeyRepeat(0, ui.KeyRight)
			tt.KeyRelease(0, ui.KeyRight)
			if inspectedID() == "" {
				t.Fatal("keyboard arrow navigation did not inspect a datum")
			}

			// Normal Enter activation and Escape clearing while keeping focus work on first try.
			wantID := inspectedID()
			tt.Key(0, ui.KeyEnter)
			if !slices.Equal(activated, []string{wantID}) {
				t.Fatalf("Enter activation failed: got %v want [%s]", activated, wantID)
			}
			inspected = nil
			tt.Key(0, ui.KeyEscape)
			if inspectedID() != "" {
				t.Fatalf("Escape did not clear inspection: got %q", inspectedID())
			}
			if !slices.Equal(inspected, []string{""}) {
				t.Fatalf("%s: Escape callback sequence mismatch: got %v want [\"\"]", kind, inspected)
			}
			if plot, ok := tt.AccessByRole(ui.RoleGroup, "Graph"); !ok || !plot.Focused {
				t.Fatal("Escape lost focus on plot")
			}

			// Inspect again via keyboard, then Tab away to "After".
			inspected = nil
			tt.Key(0, ui.KeyRight)
			firstID := inspectedID()
			if firstID == "" {
				t.Fatal("second keyboard Right did not inspect a datum")
			}
			if !slices.Equal(inspected, []string{firstID}) {
				t.Fatalf("%s: Right callback sequence mismatch: got %v want [%q]", kind, inspected, firstID)
			}
			inspected = nil
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("After") {
				t.Fatal("Tab did not move focus to After")
			}
			if inspectedID() != "" {
				t.Fatalf("%s: keyboard inspection %q persisted after focus left plot", kind, inspectedID())
			}
			if !slices.Equal(inspected, []string{""}) {
				t.Fatalf("%s: blur callback sequence mismatch: got %v want [\"\"]", kind, inspected)
			}

			// Tabbing back and pressing Right immediately resumes keyboard inspection,
			// and a second blur emits exactly [resumedID, ""].
			inspected = nil
			tt.Key(ui.Shift, ui.KeyTab)
			tt.Key(0, ui.KeyRight)
			resumedID := inspectedID()
			if resumedID == "" {
				t.Fatal("refocusing plot did not resume keyboard inspection")
			}
			tt.Key(0, ui.KeyTab)
			if inspectedID() != "" {
				t.Fatalf("second blur left stale inspection %q", inspectedID())
			}
			if !slices.Equal(inspected, []string{resumedID, ""}) {
				t.Fatalf("%s: refocus/blur callback sequence mismatch: got %v want [%q \"\"]", kind, inspected, resumedID)
			}

			// Host programmatic Inspect must not be cleared by focus/blur without keyboard navigation.
			hostID := "b"
			if kind == "area" {
				hostID = "p"
			}
			programmaticInspect(hostID)
			tt.Frame()
			inspected = nil
			tt.Key(ui.Shift, ui.KeyTab)
			tt.Key(0, ui.KeyTab)
			if inspectedID() != hostID {
				t.Fatalf("focus/blur cleared host programmatic inspection: got %q want %q", inspectedID(), hostID)
			}
			if len(inspected) != 0 {
				t.Fatalf("%s: focus/blur on host programmatic inspection emitted unexpected callbacks: %v", kind, inspected)
			}
		})
	}
}
