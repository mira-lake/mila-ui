package recorder_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TestRecorderStripDeferredCallbacksReflectLatestState verifies that deferred
// OnStart, OnConfirm, OnCancel, and Escape actions honor live phase, root
// Disabled, late ancestor Disabled(true), and capability remounts.
func TestRecorderStripDeferredCallbacksReflectLatestState(t *testing.T) {
	type liveState struct {
		phase     *ui.Signal[recorder.Phase]
		selfDis   *ui.Signal[bool]
		parentDis *ui.Signal[bool]
		capsKey   *ui.Signal[int]
		hasStart  bool
		hasConf   bool
		hasCancel bool
	}

	t.Run("start-and-confirm-pointer-and-keyboard", func(t *testing.T) {
		for _, tc := range []struct {
			name        string
			initPhase   recorder.Phase
			targetLabel string
			mutate      func(st *liveState)
			wantCalls   int
		}{
			{
				name:        "start-becomes-disabled",
				initPhase:   recorder.Idle,
				targetLabel: "Start recording",
				mutate:      func(st *liveState) { st.selfDis.Set(true) },
			},
			{
				name:        "start-late-parent-disabled",
				initPhase:   recorder.Idle,
				targetLabel: "Start recording",
				mutate:      func(st *liveState) { st.parentDis.Set(true) },
			},
			{
				name:        "start-clears-callback",
				initPhase:   recorder.Idle,
				targetLabel: "Start recording",
				mutate:      func(st *liveState) { st.hasStart = false; st.capsKey.Set(1) },
			},
			{
				name:        "start-phase-switches-to-recording",
				initPhase:   recorder.Idle,
				targetLabel: "Start recording",
				mutate:      func(st *liveState) { st.phase.Set(recorder.Recording) },
			},
			{
				name:        "confirm-phase-switches-to-processing",
				initPhase:   recorder.Recording,
				targetLabel: "Finish recording",
				mutate:      func(st *liveState) { st.phase.Set(recorder.Processing) },
			},
			{
				name:        "confirm-becomes-disabled",
				initPhase:   recorder.Recording,
				targetLabel: "Finish recording",
				mutate:      func(st *liveState) { st.selfDis.Set(true) },
			},
			{
				name:        "confirm-late-parent-disabled",
				initPhase:   recorder.Recording,
				targetLabel: "Finish recording",
				mutate:      func(st *liveState) { st.parentDis.Set(true) },
			},
			{
				name:        "confirm-clears-callback",
				initPhase:   recorder.Recording,
				targetLabel: "Finish recording",
				mutate:      func(st *liveState) { st.hasConf = false; st.capsKey.Set(1) },
			},
			{
				name:        "cancel-phase-returns-idle-while-closing",
				initPhase:   recorder.Recording,
				targetLabel: "Cancel recording",
				mutate:      func(st *liveState) { st.phase.Set(recorder.Idle) },
			},
			{
				name:        "cancel-becomes-disabled",
				initPhase:   recorder.Recording,
				targetLabel: "Cancel recording",
				mutate:      func(st *liveState) { st.selfDis.Set(true) },
			},
			{
				name:        "cancel-late-parent-disabled",
				initPhase:   recorder.Recording,
				targetLabel: "Cancel recording",
				mutate:      func(st *liveState) { st.parentDis.Set(true) },
			},
			{
				name:        "cancel-clears-callback",
				initPhase:   recorder.Recording,
				targetLabel: "Cancel recording",
				mutate:      func(st *liveState) { st.hasCancel = false; st.capsKey.Set(1) },
			},
		} {
			for _, trigger := range []string{"pointer", "keyboard"} {
				t.Run(tc.name+"/"+trigger, func(t *testing.T) {
					calls := 0
					st := &liveState{
						phase:     ui.NewSignal(tc.initPhase),
						selfDis:   ui.NewSignal(false),
						parentDis: ui.NewSignal(false),
						capsKey:   ui.NewSignal(0),
						hasStart:  true,
						hasConf:   true,
						hasCancel: true,
					}
					h := testkit.New(t, func() {
						ui.Row().Style(s.Width(s.Percent(100)), s.Padding(20)).Disabled(st.parentDis).Children(func() {
							ui.DynamicOn(st.capsKey.Get, func(int) {
								o := recorder.Options{
									Phase:   st.phase.Get,
									Elapsed: constDur(12 * time.Second),
									Samples: constSamples([]float32{0.3, 0.7, 0.5}),
								}
								if st.hasStart {
									o.OnStart = func() { calls++ }
								}
								if st.hasConf {
									o.OnConfirm = func() { calls++ }
								}
								if st.hasCancel {
									o.OnCancel = func() { calls++ }
								}
								recorder.Recorder(o).Disabled(st.selfDis)
							})
						})
					}, testkit.WithSize(420, 120), testkit.WithMode(theme.AppearanceLight))
					h.SetLocale("en")
					h.Advance(time.Second)

					btn, ok := h.AccessByRole(ui.RoleButton, tc.targetLabel)
					if !ok {
						t.Fatalf("missing %q button", tc.targetLabel)
					}
					if trigger == "pointer" {
						p := pt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
						h.Press(p, 0)
						tc.mutate(st)
						h.Release(p)
					} else {
						for range 4 {
							h.Key(0, ui.KeyTab)
							if h.Focused(tc.targetLabel) {
								break
							}
						}
						if !h.Focused(tc.targetLabel) {
							t.Fatalf("could not focus %q via Tab", tc.targetLabel)
						}
						tc.mutate(st)
						h.Key(0, ui.KeyEnter)
					}

					if calls != tc.wantCalls {
						t.Fatalf("%s/%s: calls=%d, want %d", tc.name, trigger, calls, tc.wantCalls)
					}
				})
			}
		}
	})

	t.Run("escape-shortcut-live-mutations", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			mutate func(st *liveState)
		}{
			{
				name:   "returns-idle",
				mutate: func(st *liveState) { st.phase.Set(recorder.Idle) },
			},
			{
				name:   "becomes-disabled",
				mutate: func(st *liveState) { st.selfDis.Set(true) },
			},
			{
				name:   "late-parent-disabled",
				mutate: func(st *liveState) { st.parentDis.Set(true) },
			},
			{
				name:   "clears-cancel",
				mutate: func(st *liveState) { st.hasCancel = false; st.capsKey.Set(1) },
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				calls := 0
				st := &liveState{
					phase:     ui.NewSignal(recorder.Recording),
					selfDis:   ui.NewSignal(false),
					parentDis: ui.NewSignal(false),
					capsKey:   ui.NewSignal(0),
					hasConf:   true,
					hasCancel: true,
				}
				h := testkit.New(t, func() {
					ui.Row().Style(s.Width(s.Percent(100)), s.Padding(20)).Disabled(st.parentDis).Children(func() {
						ui.DynamicOn(st.capsKey.Get, func(int) {
							o := recorder.Options{
								Phase:     st.phase.Get,
								OnConfirm: func() { calls++ },
							}
							if st.hasCancel {
								o.OnCancel = func() { calls++ }
							}
							recorder.Recorder(o).Disabled(st.selfDis)
						})
					})
				}, testkit.WithSize(420, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
				h.SetLocale("en")

				h.Key(0, ui.KeyTab)
				if !h.Focused("Cancel recording") {
					t.Fatal("strip button did not receive focus")
				}
				tc.mutate(st)
				h.Key(0, ui.KeyEscape)

				if calls != 0 {
					t.Fatalf("%s: calls=%d, want 0", tc.name, calls)
				}
			})
		}
	})
}

// TestRecorderInPlaceDeferredCallbacksReflectLatestState verifies the same
// latest-state phase and late-disabled contract for Expansion InPlace.
func TestRecorderInPlaceDeferredCallbacksReflectLatestState(t *testing.T) {
	type liveState struct {
		phase     *ui.Signal[recorder.Phase]
		selfDis   *ui.Signal[bool]
		parentDis *ui.Signal[bool]
		capsKey   *ui.Signal[int]
		hasStart  bool
		hasConf   bool
		hasCancel bool
	}

	for _, tc := range []struct {
		name      string
		initPhase recorder.Phase
		label     string
		useEscape bool
		mutate    func(st *liveState)
	}{
		{
			name:      "start-disabled",
			initPhase: recorder.Idle,
			label:     "Start recording",
			mutate:    func(st *liveState) { st.selfDis.Set(true) },
		},
		{
			name:      "start-late-parent-disabled",
			initPhase: recorder.Idle,
			label:     "Start recording",
			mutate:    func(st *liveState) { st.parentDis.Set(true) },
		},
		{
			name:      "start-nil-callback",
			initPhase: recorder.Idle,
			label:     "Start recording",
			mutate:    func(st *liveState) { st.hasStart = false; st.capsKey.Set(1) },
		},
		{
			name:      "confirm-switch-processing",
			initPhase: recorder.Recording,
			label:     "Finish recording",
			mutate:    func(st *liveState) { st.phase.Set(recorder.Processing) },
		},
		{
			name:      "confirm-late-parent-disabled",
			initPhase: recorder.Recording,
			label:     "Finish recording",
			mutate:    func(st *liveState) { st.parentDis.Set(true) },
		},
		{
			name:      "escape-returns-idle",
			initPhase: recorder.Recording,
			label:     "Finish recording",
			useEscape: true,
			mutate:    func(st *liveState) { st.phase.Set(recorder.Idle) },
		},
		{
			name:      "escape-late-parent-disabled",
			initPhase: recorder.Processing,
			label:     "Processing",
			useEscape: true,
			mutate:    func(st *liveState) { st.parentDis.Set(true) },
		},
		{
			name:      "escape-clears-cancel",
			initPhase: recorder.Recording,
			label:     "Finish recording",
			useEscape: true,
			mutate:    func(st *liveState) { st.hasCancel = false; st.capsKey.Set(1) },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			st := &liveState{
				phase:     ui.NewSignal(tc.initPhase),
				selfDis:   ui.NewSignal(false),
				parentDis: ui.NewSignal(false),
				capsKey:   ui.NewSignal(0),
				hasStart:  true,
				hasConf:   true,
				hasCancel: true,
			}
			h := testkit.New(t, func() {
				ui.Row().Style(s.Padding(20)).Disabled(st.parentDis).Children(func() {
					ui.DynamicOn(st.capsKey.Get, func(int) {
						o := recorder.Options{
							Expansion: recorder.InPlace,
							Size:      recorder.SizeSmall,
							Phase:     st.phase.Get,
							Elapsed:   constDur(9 * time.Second),
						}
						if st.hasStart {
							o.OnStart = func() { calls++ }
						}
						if st.hasConf {
							o.OnConfirm = func() { calls++ }
						}
						if st.hasCancel {
							o.OnCancel = func() { calls++ }
						}
						recorder.Recorder(o).Disabled(st.selfDis)
					})
				})
			}, testkit.WithSize(200, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			if tc.useEscape {
				h.Key(0, ui.KeyTab)
				if !h.Focused(tc.label) {
					t.Fatalf("could not focus %q", tc.label)
				}
				tc.mutate(st)
				h.Key(0, ui.KeyEscape)
			} else {
				btn, ok := h.AccessByRole(ui.RoleButton, tc.label)
				if !ok {
					t.Fatalf("missing %q button", tc.label)
				}
				p := pt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
				h.Press(p, 0)
				tc.mutate(st)
				h.Release(p)
			}

			if calls != 0 {
				t.Fatalf("%s: calls=%d, want 0", tc.name, calls)
			}
		})
	}
}

func TestRecorderRepeatedRenderStableAllocs(t *testing.T) {
	noop := func() {}
	samples := []float32{0.2, 0.7, 0.4, 0.9}

	build := func(expansion recorder.Expansion, withStartConfirm, withCancel bool) *testkit.Harness {
		opts := recorder.Options{
			Expansion: expansion,
			Phase:     constPhase(recorder.Recording),
			Elapsed:   constDur(42 * time.Second),
			Samples:   constSamples(samples),
		}
		if withStartConfirm {
			opts.OnStart = noop
			opts.OnConfirm = noop
		}
		if withCancel {
			opts.OnCancel = noop
		}
		h := testkit.New(t, func() {
			ui.Row().Style(s.Width(s.Percent(100)), s.Padding(20)).Children(func() {
				recorder.Recorder(opts)
			})
		}, testkit.WithSize(400, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		for range 10 {
			h.Frame()
		}
		return h
	}

	t.Run("strip", func(t *testing.T) {
		noCB := build(recorder.Centered, false, false)
		withCB := build(recorder.Centered, true, true)
		baseAllocs := testing.AllocsPerRun(50, func() { noCB.Frame() })
		first := testing.AllocsPerRun(50, func() { withCB.Frame() })
		later := testing.AllocsPerRun(50, func() { withCB.Frame() })
		if first > baseAllocs+1 {
			t.Fatalf("strip with callbacks allocated more than baseline: withCB=%.1f baseline=%.1f", first, baseAllocs)
		}
		if later > first+1 {
			t.Fatalf("strip repeated render allocations grew: first=%.1f later=%.1f", first, later)
		}
	})

	t.Run("inplace", func(t *testing.T) {
		noCB := build(recorder.InPlace, false, false)
		withClick := build(recorder.InPlace, true, false)
		withAll := build(recorder.InPlace, true, true)
		baseAllocs := testing.AllocsPerRun(50, func() { noCB.Frame() })
		clickAllocs := testing.AllocsPerRun(50, func() { withClick.Frame() })
		allFirst := testing.AllocsPerRun(50, func() { withAll.Frame() })
		allLater := testing.AllocsPerRun(50, func() { withAll.Frame() })
		if clickAllocs > baseAllocs+1 {
			t.Fatalf("in-place click/input callbacks allocated more than baseline: withClick=%.1f baseline=%.1f", clickAllocs, baseAllocs)
		}
		if allFirst > baseAllocs+2 {
			t.Fatalf("in-place with Escape exceeded fixed budget: withAll=%.1f baseline=%.1f", allFirst, baseAllocs)
		}
		if allLater > allFirst+1 {
			t.Fatalf("in-place repeated render allocations grew: first=%.1f later=%.1f", allFirst, allLater)
		}
	})
}
