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

func TestChartKeyboardInspectionClearsOnBlurAfterUnavailability(t *testing.T) {
	for _, kind := range []string{"line", "area", "bar", "pie"} {
		for _, mode := range []string{"inactive", "window-hidden", "offscreen", "hidden-route", "disabled"} {
			t.Run(kind+"/"+mode, func(t *testing.T) {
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

				var inspected []string
				onInspect := func(id string) { inspected = append(inspected, id) }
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

				scroll := ui.NewScrollState()
				hidden := ui.NewSignal(false)
				disabled := ui.NewSignal(false)

				tt := newReducedPlotTester(t, func() {
					ui.ScrollView().Style(style.Size(style.Fill, style.Fill)).TrackScroll(scroll).Children(func() {
						ui.Column().Style(style.Width(style.Fill), style.Gap(12)).Hidden(hidden).Children(func() {
							var el ui.Element
							switch kind {
							case "line":
								el = chart.LineChart(&lineState, chart.LineChartOptions{
									Label:     prop.Str("Graph"),
									OnInspect: onInspect,
								})
							case "area":
								el = chart.AreaChart(&areaState, chart.AreaChartOptions{
									LineChartOptions: chart.LineChartOptions{
										Label:     prop.Str("Graph"),
										OnInspect: onInspect,
									},
								})
							case "bar":
								el = chart.BarChart(&barState, chart.BarChartOptions{
									Label:     prop.Str("Graph"),
									OnInspect: onInspect,
								})
							case "pie":
								el = chart.PieChart(&pieState, chart.PieChartOptions{
									Label:     prop.Str("Graph"),
									Donut:     true,
									ShowTotal: true,
									OnInspect: onInspect,
								})
							}
							el.Disabled(disabled)
							ui.Button("After")
						})
						ui.Box().Style(style.Height(900))
					})
				}, 640, 500)
				tt.SetLocale("en")

				for range 8 {
					tt.Key(0, ui.KeyTab)
					if plot, ok := tt.AccessByRole(ui.RoleGroup, "Graph"); ok && plot.Focused {
						break
					}
				}
				if plot, ok := tt.AccessByRole(ui.RoleGroup, "Graph"); !ok || !plot.Focused {
					t.Fatal("could not focus plot via Tab")
				}

				tt.Key(0, ui.KeyRight)
				firstID := inspectedID()
				if firstID == "" {
					t.Fatal("keyboard Right did not inspect a datum")
				}

				switch mode {
				case "inactive":
					tt.SetWindowActive(false)
					tt.Frame()
					tt.SetWindowActive(true)
					tt.Frame()
				case "window-hidden":
					tt.SetWindowHidden(true)
					tt.Frame()
					tt.SetWindowHidden(false)
					tt.Frame()
				case "offscreen":
					scroll.ScrollTo(0, scroll.MaxY())
					tt.Frame()
					scroll.ScrollTo(0, 0)
					tt.Frame()
				case "hidden-route":
					hidden.Set(true)
					tt.Frame()
					if inspectedID() != "" || len(inspected) < 2 || inspected[len(inspected)-1] != "" {
						t.Fatalf("%s/hidden-route: keyboard inspection stuck after hiding: id=%q events=%v", kind, inspectedID(), inspected)
					}
					return
				case "disabled":
					disabled.Set(true)
					tt.Frame()
					if inspectedID() != "" || len(inspected) < 2 || inspected[len(inspected)-1] != "" {
						t.Fatalf("%s/disabled: keyboard inspection stuck after disabling: id=%q events=%v", kind, inspectedID(), inspected)
					}
					return
				}

				// Keyboard inspection stays active while the plot remains focused after reactivation.
				if inspectedID() != firstID {
					t.Fatalf("%s/%s: keyboard inspection lost before blur: got %q want %q", kind, mode, inspectedID(), firstID)
				}

				// Blurring after reactivation must clear inspection and emit OnInspect("").
				inspected = nil
				tt.Key(0, ui.KeyTab)
				if inspectedID() != "" {
					t.Fatalf("%s/%s: keyboard inspection %q stayed stuck after blur (events=%v)", kind, mode, inspectedID(), inspected)
				}
				if !slices.Equal(inspected, []string{""}) {
					t.Fatalf("%s/%s: blur callback mismatch: got %v want [\"\"]", kind, mode, inspected)
				}
			})
		}
	}
}

func TestChartStationaryReleaseKeepsKeyboardBlurCleanup(t *testing.T) {
	for _, kind := range []string{"line", "area", "bar", "pie"} {
		for _, cycleInactive := range []bool{false, true} {
			name := kind + "/direct"
			if cycleInactive {
				name = kind + "/inactive-cycle"
			}
			t.Run(name, func(t *testing.T) {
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

				var inspected []string
				onInspect := func(id string) { inspected = append(inspected, id) }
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
								Label: prop.Str("Graph"), HideLegend: true, OnInspect: onInspect,
							})
						case "area":
							chart.AreaChart(&areaState, chart.AreaChartOptions{
								LineChartOptions: chart.LineChartOptions{
									Label: prop.Str("Graph"), HideLegend: true, OnInspect: onInspect,
								},
							})
						case "bar":
							chart.BarChart(&barState, chart.BarChartOptions{
								Label: prop.Str("Graph"), HideLegend: true, HideValueAxis: true, OnInspect: onInspect,
							})
						case "pie":
							chart.PieChart(&pieState, chart.PieChartOptions{
								Label: prop.Str("Graph"), Donut: true, HideLegend: true, OnInspect: onInspect,
							})
						}
						ui.Button("After")
					})
				}, 600, 460)
				tt.SetLocale("en")

				p := plotPoint(t, tt, 0.1)
				if kind == "pie" {
					c := plotPoint(t, tt, 0.5)
					p = ui.Point{X: c.X + 70, Y: c.Y - 70}
				}

				// Hold first datum, move inspection to the last datum via keyboard,
				// release in place without moving, then Tab away.
				tt.Press(p, 0)
				tt.Key(0, ui.KeyEnd)
				endID := inspectedID()
				if endID == "" {
					t.Fatal("KeyEnd did not inspect last datum")
				}
				tt.Release(p)
				if cycleInactive {
					tt.SetWindowActive(false)
					tt.Frame()
					tt.SetWindowActive(true)
					tt.Frame()
				}
				inspected = nil
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("After") {
					t.Fatal("Tab did not move focus to After")
				}
				if inspectedID() != "" {
					t.Fatalf("%s: keyboard inspection %q stuck after stationary release + blur (events=%v)", name, inspectedID(), inspected)
				}
				if !slices.Equal(inspected, []string{""}) {
					t.Fatalf("%s: blur callback mismatch: got %v want [\"\"]", name, inspected)
				}

				// Reverse control 1: keyboard Home followed by moving pointer over that same datum transfers ownership to pointer, so Tab keeps it.
				tt.Key(ui.Shift, ui.KeyTab)
				tt.Key(0, ui.KeyHome)
				homeID := inspectedID()
				if homeID == "" {
					t.Fatal("KeyHome did not inspect first datum")
				}
				tt.MoveTo(ui.Point{X: p.X + 1, Y: p.Y})
				tt.Key(0, ui.KeyTab)
				if inspectedID() != homeID {
					t.Fatalf("%s: pointer takeover lost inspection on Tab: got %q want %q", name, inspectedID(), homeID)
				}

				// Reverse control 2: host programmatic Inspect on the same ID transfers ownership to host, so Tab keeps it.
				tt.Key(ui.Shift, ui.KeyTab)
				tt.Key(0, ui.KeyHome)
				programmaticInspect(homeID)
				tt.Frame()
				tt.Key(0, ui.KeyTab)
				if inspectedID() != homeID {
					t.Fatalf("%s: host Inspect lost inspection on Tab: got %q want %q", name, inspectedID(), homeID)
				}
			})
		}
	}
}

func TestChartInspectRetirementSuppressesActivation(t *testing.T) {
	for _, kind := range []string{"line", "area", "bar", "pie", "spark"} {
		for _, action := range []string{"none", "unmount", "disable", "hide", "dialog"} {
			t.Run(kind+"/"+action, func(t *testing.T) {
				var (
					lineState  chart.LineChartState
					areaState  chart.AreaChartState
					barState   chart.BarChartState
					pieState   chart.PieChartState
					sparkState chart.SparklineState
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
				if err := sparkState.Replace(sparklineSample()); err != nil {
					t.Fatal(err)
				}

				show := ui.NewSignal(true)
				disabled := ui.NewSignal(false)
				hidden := ui.NewSignal(false)
				dialogOpen := ui.NewSignal(false)
				armed := false
				var activated []string

				onInspect := func(id string) {
					if !armed || (kind != "spark" && id == "") {
						return
					}
					switch action {
					case "unmount":
						show.Set(false)
					case "disable":
						disabled.Set(true)
					case "hide":
						hidden.Set(true)
					case "dialog":
						dialogOpen.Set(true)
					}
				}
				onActivate := func(id string) { activated = append(activated, id) }

				tt := newReducedPlotTester(t, func() {
					ui.Column().Style(style.Width(style.Fill)).Hidden(hidden).Children(func() {
						ui.Show(show.Get, func() {
							var el ui.Element
							switch kind {
							case "line":
								el = chart.LineChart(&lineState, chart.LineChartOptions{
									Label: prop.Str("Graph"), HideLegend: true, OnInspect: onInspect, OnActivate: onActivate,
								})
							case "area":
								el = chart.AreaChart(&areaState, chart.AreaChartOptions{
									LineChartOptions: chart.LineChartOptions{
										Label: prop.Str("Graph"), HideLegend: true, OnInspect: onInspect, OnActivate: onActivate,
									},
								})
							case "bar":
								el = chart.BarChart(&barState, chart.BarChartOptions{
									Label: prop.Str("Graph"), HideLegend: true, HideValueAxis: true, OnInspect: onInspect, OnActivate: onActivate,
								})
							case "pie":
								el = chart.PieChart(&pieState, chart.PieChartOptions{
									Label: prop.Str("Graph"), Donut: true, HideLegend: true, OnInspect: onInspect, OnActivate: onActivate,
								})
							case "spark":
								el = chart.Sparkline(&sparkState, chart.SparklineOptions{
									Label: prop.Str("Graph"), OnInspect: onInspect, OnActivate: onActivate,
								})
							}
							el.Disabled(disabled)
						})
					})
					ui.DialogBase(dialogOpen, func(_, panel ui.Element) {
						panel.Children(func() { ui.Button("Confirm") })
					})
				}, 600, 460)

				p := plotPoint(t, tt, 0.1)
				if kind == "pie" {
					c := plotPoint(t, tt, 0.5)
					p = ui.Point{X: c.X + 70, Y: c.Y - 70}
				}

				if kind == "spark" {
					// Touch press followed by Space/Enter clears touch inspection (OnInspect(""))
					// and activates the inspected point in the same dispatch with ev.touch == false.
					tt.UsePointer(ui.PointerTouch, 0.5)
					tt.Press(p, 0)
					armed = true
					tt.Key(0, ui.KeySpace)
					tt.Frame()
				} else {
					// Press on the first datum, move inspection to the last datum via keyboard while
					// still held, then release with a sub-target nudge so release emits both OnInspect
					// (back to the pressed datum) and activation in the same dispatch.
					tt.Press(p, 0)
					tt.Key(0, ui.KeyEnd)
					armed = true
					tt.Release(ui.Point{X: p.X + 0.5, Y: p.Y})
					tt.Frame()
				}

				if action == "none" {
					if len(activated) != 1 {
						t.Fatalf("%s/none: expected normal activation, got %v", kind, activated)
					}
					return
				}
				if len(activated) != 0 {
					t.Fatalf("%s/%s: OnActivate fired after synchronous OnInspect retired plot: %v", kind, action, activated)
				}
			})
		}
	}
}
