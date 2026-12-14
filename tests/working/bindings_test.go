package working_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

func TestWorkingPaintBudgetAndCancellation(t *testing.T) {
	for variant := working.ActivityCodex; variant <= working.ActivityParticleRing; variant++ {
		t.Run(fmt.Sprint(variant), func(t *testing.T) {
			ref := working.MetricsRef{Round: "8"}
			d := working.BarData{Visible: true, Execution: working.ExecutionWorking, AnimateActivity: true,
				Slot: ref, Snapshot: working.MetricsSnapshot{Ref: ref, Metrics: []working.Metric{{ID: working.MetricIDTotal, Label: "Total", Known: true, Value: "200"}}}}
			data := ui.NewSignalFunc(d, nil)
			policy := ui.NewSignal(motion.Policy{MaxFPS: 30})
			tt := testkit.New(t, func() {
				motion.Adopt(policy)
				working.WorkingBar(data.Get, working.BarOptions{Activity: variant})
			}, testkit.WithMode(theme.AppearanceBlack), testkit.WithSize(520, 68))
			tt.Advance(time.Second - refresh)
			if !pending(tt) {
				t.Fatal("active marker and status are idle")
			}
			var allocs float64
			stats := tt.AssertBudget("moving status", testkit.Budget{
				Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero, Shaped: testkit.Zero, Bindings: testkit.Zero, Restyled: testkit.Zero,
			}, func() {
				allocs = testing.AllocsPerRun(40, func() { tt.Advance(time.Second/30 - refresh) })
			})
			if stats.Painted == 0 {
				t.Fatal("paint budget measured no moving frames")
			}
			budget := float64(14)
			if variant == working.ActivityOrb {
				budget = 32
			}
			if allocs > budget {
				t.Fatalf("allocations per active step %.1f, budget %.0f", allocs, budget)
			}
			t.Logf("allocations per active step %.1f", allocs)
			policy.Set(motion.Policy{MaxFPS: 30, ReduceMotion: true})
			tt.Frame()
			assertStopped(t, tt)
			policy.Set(motion.Policy{MaxFPS: 30, ReduceMotion: false})
			tt.Frame()
			if !pending(tt) {
				t.Fatal("motion did not resume")
			}
			policy.Set(motion.Policy{MaxFPS: 2})
			tt.Frame()
			tt.Advance(time.Second - refresh)
			d.Visible = false
			data.Set(d)
			tt.Frame()
			assertStopped(t, tt)
		})
	}
}

func assertStopped(t *testing.T, tt *testkit.Harness) {
	t.Helper()
	if pending(tt) {
		t.Fatalf("work retained after stopping: frame=%t animating=%t timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
	}
	tt.AssertBudget("stopped", testkit.Budget{Painted: testkit.Zero, Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero}, func() { tt.Advance(time.Second - refresh) })
}

func TestWorkingSettingsDispatchUsesCurrentOwner(t *testing.T) {
	for _, location := range []string{"working", "round"} {
		t.Run(location, func(t *testing.T) {
			ref := working.MetricsRef{Round: "12", Window: "test"}
			delivered := 0
			disabled := ui.NewSignal(false)
			snap := working.MetricsSnapshot{Ref: ref, Terminal: true, Metrics: []working.Metric{{ID: "total", Label: "Total", Value: "128", Known: true}}}
			snapSig := ui.NewSignalFunc(snap, nil)
			slotSig := ui.NewSignal(ref)
			onSettings := func(got working.MetricsRef, place string) {
				if got != ref || place != location {
					t.Fatalf("wrong settings target %v, %q", got, place)
				}
				delivered++
				slotSig.Set(working.MetricsRef{Round: "other", Window: "test"})
			}
			tt := newWindow(t, func() {
				ui.Column().Style(st.Width(st.Fill), st.Pose(st.Transform{X: 8, Y: 5})).Disabled(disabled).Children(func() {
					if location == "round" {
						working.RoundMetrics(snapSig.Get, slotSig.Get, working.MetricsOptions{OnSettings: onSettings})
					} else {
						working.WorkingBar(func() working.BarData {
							return working.BarData{Snapshot: snapSig.Get(), Slot: slotSig.Get(), Visible: true, Status: "Finished"}
						}, working.BarOptions{MetricsOptions: working.MetricsOptions{OnSettings: onSettings}})
					}
				})
			}, 580, 450)
			tt.SetLocale("en")
			tt.MustFocus("Details")
			tt.Key(0, ui.KeyEnter)
			const label = "Displayed metrics"
			tt.MustFocus(label)
			snap.Metrics = []working.Metric{{ID: "total", Label: "Total", Value: "129", Known: true}}
			snapSig.Set(snap)
			tt.Frame()
			if !tt.Focused(label) || !tt.HasText("129") {
				t.Fatal("updated readings replaced the focused settings action")
			}
			tt.Key(0, ui.KeySpace)
			if delivered != 1 || tt.HasText(label) {
				t.Fatalf("current=%d open=%t", delivered, tt.HasText(label))
			}
			slotSig.Set(ref)
			tt.Frame()
			tt.Frame()
			tt.MustClick("Details")
			target := tt.MustFind(label)
			point := ui.Point{X: target.X + target.W/2, Y: target.Y + target.H/2}
			tt.Press(point, 0)
			disabled.Set(true)
			tt.Release(point)
			tt.Frame()
			disabled.Set(false)
			tt.Frame()
			if delivered != 1 || tt.HasText(label) {
				t.Fatalf("disabled anchor accepted or kept its panel: current=%d open=%t", delivered, tt.HasText(label))
			}
		})
	}
}

func TestDetailsRequiresMatchingPrimaryPress(t *testing.T) {
	for _, secondary := range []int{1, 2} {
		t.Run(fmt.Sprint(secondary), func(t *testing.T) {
			calls := 0
			tt := newWindow(t, func() {
				working.WorkingBar(barData(working.BarData{
					Visible:  true,
					Status:   "Ready",
					Snapshot: working.MetricsSnapshot{Metrics: []working.Metric{{ID: "total", Label: "Total", Value: "24", Known: true}}},
				}), working.BarOptions{
					MetricsOptions: working.MetricsOptions{
						OnSettings: func(working.MetricsRef, string) { calls++ },
					},
				})
				ui.Button("Outside")
			}, 520, 420)
			tt.SetLocale("en")
			steal := func(a, b ui.Rect) {
				target := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
				tt.Press(ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2}, 0)
				tt.PressButton(target, secondary, 1)
				tt.Release(target)
				tt.ReleaseButton(target, secondary)
			}
			steal(tt.MustFind("Outside"), tt.MustFind("Details"))
			if tt.HasText("Displayed metrics") {
				t.Fatal("transferred release opened details")
			}
			tt.MustClick("Details")
			settings := tt.MustFind("Displayed metrics")
			steal(tt.MustFind("Total"), settings)
			if calls != 0 {
				t.Fatal("transferred release invoked settings")
			}
			tt.MustClick("Displayed metrics")
			if calls != 1 {
				t.Fatalf("next valid click delivered %d calls", calls)
			}
		})
	}
}

func TestWorkingSwitchesObservationsAndRetainsControls(t *testing.T) {
	first := ui.NewSignal("First")
	second := ui.NewSignal("Second")
	selected := ui.NewSignal(first)
	key := ui.NewSignal("a")
	mounts, removed, reads := 0, 0, 0
	tt := newWindow(t, func() {
		working.WorkingBar(func() working.BarData {
			reads++
			return working.BarData{Visible: true, Status: selected.Get().Get()}
		}, working.BarOptions{
			Trailing: func() {
				ui.DynamicOn(key.Get, func(name string) {
					mounts++
					ui.OnCleanup(func() { removed++ })
					ui.Button(name)
				})
			},
		})
	}, 420, 64, testkit.WithReduceMotion(true))
	tt.MustFocus("a")
	selected.Set(second)
	tt.Frame()
	if !tt.HasText("Second") || !tt.Focused("a") || mounts != 1 || removed != 0 {
		t.Fatal("switching readings replaced the controls or kept the old status")
	}
	n := reads
	first.Set("Unused")
	tt.Frame()
	if tt.HasText("Unused") || reads != n {
		t.Fatal("the previous source still invalidates the status")
	}
	key.Set("b")
	tt.Frame()
	if !tt.HasText("b") || tt.HasText("a") || mounts != 2 || removed != 1 {
		t.Fatalf("new controls failed to replace their owner: mounts=%d removed=%d", mounts, removed)
	}
	selected.Set(first)
	tt.Frame()
	if !tt.HasText("Unused") || tt.HasText("Second") {
		t.Fatal("returning to the first source lost its latest value")
	}
}

func TestMetricStripSwitchesScrollOwner(t *testing.T) {
	a, b := ui.NewScrollState(), ui.NewScrollState()
	owner := ui.NewSignal(a)
	metrics := []working.Metric{{ID: "elapsed", Label: "Elapsed", Value: "12m", Known: true}, {ID: "total", Label: "Total", Value: "321", Known: true}}
	tt := newWindow(t, func() {
		ui.Row().Style(st.Width(st.Fill)).Children(func() {
			ui.DynamicOn(owner.Get, func(sc *ui.ScrollState) {
				working.MetricStrip(metrics, working.MetricStripOptions{
					IDs:    []string{"elapsed", "total"},
					Scroll: sc,
				})
			})
		})
	}, 106, 48)
	point := ui.Point{X: 60, Y: 16}
	tt.Scroll(point, 70, 0)
	if a.X() <= 0 || b.X() != 0 {
		t.Fatal("initial scroll went to the wrong owner")
	}
	owner.Set(b)
	tt.Frame()
	if b.X() != 0 || b.MaxX() == 0 {
		t.Fatal("new scroll owner did not start in its own viewport")
	}
	old := a.X()
	tt.Scroll(point, 30, 0)
	if a.X() != old || b.X() <= 0 {
		t.Fatal("scroll was delivered to an old owner")
	}
}

func TestWorkingSubtreePalette(t *testing.T) {
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	light := theme.Theme(false)
	rows := []working.Metric{{ID: "total", Label: "Total", Known: true, Value: "42", Tone: working.MetricToneWarning}}
	render := func(palette *ui.Signal[*ui.Theme]) *testkit.Harness {
		return testkit.New(t, func() {
			ui.Themed(palette).Style(st.Width(st.Fill)).Children(func() {
				working.WorkingBar(barData(working.BarData{Visible: true, Execution: working.ExecutionWorking, AnimateActivity: true,
					Snapshot: working.MetricsSnapshot{Metrics: rows}}), working.BarOptions{})
				working.RoundMetrics(snapOf(working.MetricsSnapshot{Metrics: rows, Terminal: true}), nil, working.MetricsOptions{})
				ui.Row().Style(st.Width(st.Fill)).Children(func() {
					working.MetricStrip(rows, working.MetricStripOptions{IDs: []string{"total"}})
				})
			})
		}, testkit.WithSize(480, 128), testkit.WithReduceMotion(true))
	}
	source := ui.NewSignal(dark)
	mounted := render(source)
	mounted.Frame()
	initial := mounted.Image().Pix
	source.Set(light)
	mounted.Frame()
	source.Set(dark)
	mounted.Frame()
	if !bytes.Equal(initial, mounted.Image().Pix) {
		t.Error("an obsolete queued palette was applied")
	}
	source.Set(light)
	mounted.Frame()
	mounted.Frame()
	fresh := render(ui.NewSignal(light))
	fresh.Frame()
	if !bytes.Equal(mounted.Image().Pix, fresh.Image().Pix) {
		t.Error("changing a subtree palette left stale colors")
	}
	source.Set(dark)
	mounted.Frame()
	mounted.Frame()
	if !bytes.Equal(initial, mounted.Image().Pix) {
		t.Error("returning to the original palette left stale colors")
	}
	assertStopped(t, mounted)
}

func TestWorkingSubtreeTypography(t *testing.T) {
	const status = "Resolving dependencies and checking available updates"
	small := *theme.Theme(false)
	small.FontSize = theme.BaseSizeMin
	large := small
	large.Font, large.FontSize = theme.DefaultMonoFont, theme.BaseSizeMax
	render := func(palette *ui.Signal[*ui.Theme]) *testkit.Harness {
		tt := testkit.New(t, func() {
			ui.Themed(palette).Style(st.Width(st.Fill)).Children(func() {
				working.WorkingBar(barData(working.BarData{
					Visible: true, Status: status,
					Snapshot: working.MetricsSnapshot{
						Metrics: []working.Metric{{ID: working.MetricIDTotal, Label: "Total", Known: true, Value: "42"}},
					},
				}), working.BarOptions{HideActivity: true})
			})
		}, testkit.WithSize(640, 64), testkit.WithReduceMotion(true))
		tt.Frame()
		return tt
	}
	source := ui.NewSignal(&small)
	mounted := render(source)
	initial := mounted.MustFind(status)
	fresh := render(ui.NewSignal(&large))
	target := fresh.MustFind(status)
	if initial.W == target.W {
		t.Fatalf("font change did not exercise status sizing: %v", initial)
	}
	check := func(want *testkit.Harness) {
		t.Helper()
		if got, expected := mounted.MustFind(status), want.MustFind(status); got != expected {
			t.Errorf("status slot after changing font = %v, fresh slot = %v", got, expected)
		}
		if !bytes.Equal(mounted.Image().Pix, want.Image().Pix) {
			t.Error("status and inline readings differ from a fresh mount with the same font")
		}
	}
	source.Set(&large)
	mounted.Frame()
	mounted.Frame()
	check(fresh)
	// Reverse the change before the queued palette update can run.
	source.Set(&small)
	mounted.Frame()
	source.Set(&large)
	mounted.Frame()
	check(fresh)
	mounted.Frame()
	check(fresh)
	source.Set(&small)
	mounted.Frame()
	mounted.Frame()
	check(render(ui.NewSignal(&small)))
	assertStopped(t, mounted)
}

func TestMetricUpdatesKeepMountedRows(t *testing.T) {
	for _, view := range []string{"strip", "structured", "grouped"} {
		t.Run(view, func(t *testing.T) {
			metrics := []working.Metric{
				{ID: "total", Label: "Total", Value: "123", Known: true, Group: "Usage", Tone: working.MetricToneWarning, AlertNote: "Early"},
				{ID: "input", Label: "Input", Value: "101", Known: true, Group: "Usage"},
				{ID: "hit", Label: "Hit", Value: "40%", Known: true, Group: "Cache"},
				{ID: "custom", Label: "Custom", Value: "789", Known: true, Group: "Cache"},
			}
			ids := []string{"total", "input", "hit", "custom"}
			rev := ui.NewSignal(0)
			tt := newWindow(t, func() {
				if view == "strip" {
					ui.Row().Style(st.Width(st.Fill)).Children(func() {
						working.MetricStrip(func() []working.Metric {
							rev.Get()
							return metrics
						}, working.MetricStripOptions{IDs: ids})
					})
					return
				}
				opts := working.MetricsOptions{IDs: []string{}}
				if view == "grouped" {
					opts.DetailIDs = ids
				}
				working.RoundMetrics(func() working.MetricsSnapshot {
					rev.Get()
					return working.MetricsSnapshot{Terminal: true, Metrics: metrics}
				}, nil, opts)
			}, 780, 520, testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			if view != "strip" {
				tt.MustClick("Details")
			}
			tt.Frame()
			tt.AssertBudget("update values", testkit.Budget{Made: testkit.Zero}, func() {
				metrics[0].Value, metrics[0].AlertNote = "124", "Late"
				metrics[1].Value, metrics[2].Value, metrics[3].Value = "102", "42%", "790"
				rev.Set(1)
				tt.Frame()
			})
			for _, want := range []string{"124", "102", "42%", "790"} {
				if !tt.HasText(want) {
					t.Errorf("missing updated reading %q in %v", want, tt.Texts())
				}
			}
			if view != "strip" && (!tt.HasText("Late") || tt.HasText("Early")) {
				t.Errorf("stale diagnostic in %v", tt.Texts())
			}
		})
	}
}
