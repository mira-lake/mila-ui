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

// TestRecorderStripDeferredCallbacksReflectLatestBuild verifies that deferred
// OnStart, OnConfirm, OnCancel, and Escape actions honor options from the
// latest state (including mutations before the release/key event and late
// ancestor Disabled(true)).
func TestRecorderStripDeferredCallbacksReflectLatestBuild(t *testing.T) {
	t.Run("start-and-confirm-pointer-and-keyboard", func(t *testing.T) {
		for _, tc := range []struct {
			name        string
			initPhase   recorder.Phase
			targetLabel string
			mutate      func(o *recorder.Options, lateDisabled *ui.Signal[bool], swapped *int)
			wantOld     int
			wantSwap    int
		}{
			{
				name:        "start-becomes-disabled",
				initPhase:   recorder.Idle,
				targetLabel: "Start recording",
				mutate:      func(o *recorder.Options, _ *ui.Signal[bool], _ *int) { o.Disabled = true },
			},
			{
				name:        "start-late-parent-disabled",
				initPhase:   recorder.Idle,
				targetLabel: "Start recording",
				mutate:      func(_ *recorder.Options, lateDisabled *ui.Signal[bool], _ *int) { lateDisabled.Set(true) },
			},
			{
				name:        "start-clears-callback",
				initPhase:   recorder.Idle,
				targetLabel: "Start recording",
				mutate:      func(o *recorder.Options, _ *ui.Signal[bool], _ *int) { o.OnStart = nil },
			},
			{
				name:        "start-phase-switches-to-recording",
				initPhase:   recorder.Idle,
				targetLabel: "Start recording",
				mutate:      func(o *recorder.Options, _ *ui.Signal[bool], _ *int) { o.Phase = recorder.Recording },
			},
			{
				name:        "start-swaps-callback",
				initPhase:   recorder.Idle,
				targetLabel: "Start recording",
				mutate: func(o *recorder.Options, _ *ui.Signal[bool], swapped *int) {
					o.OnStart = func() { *swapped++ }
				},
				wantSwap: 1,
			},
			{
				name:        "confirm-phase-switches-to-processing",
				initPhase:   recorder.Recording,
				targetLabel: "Finish recording",
				mutate:      func(o *recorder.Options, _ *ui.Signal[bool], _ *int) { o.Phase = recorder.Processing },
			},
			{
				name:        "confirm-becomes-disabled",
				initPhase:   recorder.Recording,
				targetLabel: "Finish recording",
				mutate:      func(o *recorder.Options, _ *ui.Signal[bool], _ *int) { o.Disabled = true },
			},
			{
				name:        "confirm-late-parent-disabled",
				initPhase:   recorder.Recording,
				targetLabel: "Finish recording",
				mutate:      func(_ *recorder.Options, lateDisabled *ui.Signal[bool], _ *int) { lateDisabled.Set(true) },
			},
			{
				name:        "confirm-clears-callback",
				initPhase:   recorder.Recording,
				targetLabel: "Finish recording",
				mutate:      func(o *recorder.Options, _ *ui.Signal[bool], _ *int) { o.OnConfirm = nil },
			},
			{
				name:        "confirm-swaps-callback",
				initPhase:   recorder.Recording,
				targetLabel: "Finish recording",
				mutate: func(o *recorder.Options, _ *ui.Signal[bool], swapped *int) {
					o.OnConfirm = func() { *swapped++ }
				},
				wantSwap: 1,
			},
			{
				name:        "cancel-phase-returns-idle-while-closing",
				initPhase:   recorder.Recording,
				targetLabel: "Cancel recording",
				mutate:      func(o *recorder.Options, _ *ui.Signal[bool], _ *int) { o.Phase = recorder.Idle },
			},
			{
				name:        "cancel-becomes-disabled",
				initPhase:   recorder.Recording,
				targetLabel: "Cancel recording",
				mutate:      func(o *recorder.Options, _ *ui.Signal[bool], _ *int) { o.Disabled = true },
			},
			{
				name:        "cancel-late-parent-disabled",
				initPhase:   recorder.Recording,
				targetLabel: "Cancel recording",
				mutate:      func(_ *recorder.Options, lateDisabled *ui.Signal[bool], _ *int) { lateDisabled.Set(true) },
			},
			{
				name:        "cancel-clears-callback",
				initPhase:   recorder.Recording,
				targetLabel: "Cancel recording",
				mutate:      func(o *recorder.Options, _ *ui.Signal[bool], _ *int) { o.OnCancel = nil },
			},
			{
				name:        "cancel-swaps-callback",
				initPhase:   recorder.Recording,
				targetLabel: "Cancel recording",
				mutate: func(o *recorder.Options, _ *ui.Signal[bool], swapped *int) {
					o.OnCancel = func() { *swapped++ }
				},
				wantSwap: 1,
			},
		} {
			for _, trigger := range []string{"pointer", "keyboard"} {
				t.Run(tc.name+"/"+trigger, func(t *testing.T) {
					oldCalls, swappedCalls := 0, 0
					lateDisabled := ui.NewSignal(false)
					opts := ui.NewSignalFunc(recorder.Options{
						Phase:     tc.initPhase,
						Elapsed:   12 * time.Second,
						Samples:   []float32{0.3, 0.7, 0.5},
						OnStart:   func() { oldCalls++ },
						OnConfirm: func() { oldCalls++ },
						OnCancel:  func() { oldCalls++ },
					}, nil)
					h := testkit.New(t, func() {
						ui.Row().Style(s.Width(s.Percent(100)), s.Padding(20)).Disabled(lateDisabled).Children(func() {
							recorder.Recorder(opts)
						})
					}, testkit.WithSize(420, 120), testkit.WithMode(theme.AppearanceLight))
					h.SetLocale("en")
					h.Advance(time.Second)

					btn, ok := h.AccessByRole(ui.RoleButton, tc.targetLabel)
					if !ok {
						t.Fatalf("missing %q button", tc.targetLabel)
					}
					applyMutation := func() {
						cur := opts.Peek()
						tc.mutate(&cur, lateDisabled, &swappedCalls)
						opts.Set(cur)
					}
					if trigger == "pointer" {
						p := pt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
						h.Press(p, 0)
						applyMutation()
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
						applyMutation()
						h.Key(0, ui.KeyEnter)
					}

					if oldCalls != tc.wantOld || swappedCalls != tc.wantSwap {
						t.Fatalf("%s/%s: old=%d swapped=%d, want old=%d swapped=%d", tc.name, trigger, oldCalls, swappedCalls, tc.wantOld, tc.wantSwap)
					}
				})
			}
		}
	})

	t.Run("escape-shortcut-live-mutations", func(t *testing.T) {
		for _, tc := range []struct {
			name     string
			mutate   func(o *recorder.Options, lateDisabled *ui.Signal[bool], swapped *int)
			wantOld  int
			wantSwap int
		}{
			{
				name:   "returns-idle",
				mutate: func(o *recorder.Options, _ *ui.Signal[bool], _ *int) { o.Phase = recorder.Idle },
			},
			{
				name:   "becomes-disabled",
				mutate: func(o *recorder.Options, _ *ui.Signal[bool], _ *int) { o.Disabled = true },
			},
			{
				name:   "late-parent-disabled",
				mutate: func(_ *recorder.Options, lateDisabled *ui.Signal[bool], _ *int) { lateDisabled.Set(true) },
			},
			{
				name:   "clears-cancel",
				mutate: func(o *recorder.Options, _ *ui.Signal[bool], _ *int) { o.OnCancel = nil },
			},
			{
				name: "swaps-cancel",
				mutate: func(o *recorder.Options, _ *ui.Signal[bool], swapped *int) {
					o.OnCancel = func() { *swapped++ }
				},
				wantSwap: 1,
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				oldCalls, swappedCalls := 0, 0
				lateDisabled := ui.NewSignal(false)
				opts := ui.NewSignalFunc(recorder.Options{
					Phase:        recorder.Recording,
					ReduceMotion: true,
					OnConfirm:    func() { oldCalls++ },
					OnCancel:     func() { oldCalls++ },
				}, nil)
				h := testkit.New(t, func() {
					ui.Row().Style(s.Width(s.Percent(100)), s.Padding(20)).Disabled(lateDisabled).Children(func() {
						recorder.Recorder(opts)
					})
				}, testkit.WithSize(420, 120), testkit.WithMode(theme.AppearanceLight))
				h.SetLocale("en")

				h.Key(0, ui.KeyTab)
				if !h.Focused("Cancel recording") {
					t.Fatal("strip button did not receive focus")
				}
				cur := opts.Peek()
				tc.mutate(&cur, lateDisabled, &swappedCalls)
				opts.Set(cur)
				h.Key(0, ui.KeyEscape)

				if oldCalls != tc.wantOld || swappedCalls != tc.wantSwap {
					t.Fatalf("%s: old=%d swapped=%d, want old=%d swapped=%d", tc.name, oldCalls, swappedCalls, tc.wantOld, tc.wantSwap)
				}
			})
		}
	})
}

// TestRecorderInPlaceDeferredCallbacksReflectLatestBuild verifies the same
// latest-state option and late-ancestor-disabled contract for ExpansionInPlace.
func TestRecorderInPlaceDeferredCallbacksReflectLatestBuild(t *testing.T) {
	for _, tc := range []struct {
		name      string
		initPhase recorder.Phase
		label     string
		useEscape bool
		mutate    func(o *recorder.Options, lateDisabled *ui.Signal[bool], swapped *int)
		wantOld   int
		wantSwap  int
	}{
		{
			name:      "start-disabled",
			initPhase: recorder.Idle,
			label:     "Start recording",
			mutate:    func(o *recorder.Options, _ *ui.Signal[bool], _ *int) { o.Disabled = true },
		},
		{
			name:      "start-late-parent-disabled",
			initPhase: recorder.Idle,
			label:     "Start recording",
			mutate:    func(_ *recorder.Options, lateDisabled *ui.Signal[bool], _ *int) { lateDisabled.Set(true) },
		},
		{
			name:      "start-nil-callback",
			initPhase: recorder.Idle,
			label:     "Start recording",
			mutate:    func(o *recorder.Options, _ *ui.Signal[bool], _ *int) { o.OnStart = nil },
		},
		{
			name:      "start-swap-callback",
			initPhase: recorder.Idle,
			label:     "Start recording",
			mutate: func(o *recorder.Options, _ *ui.Signal[bool], swapped *int) {
				o.OnStart = func() { *swapped++ }
			},
			wantSwap: 1,
		},
		{
			name:      "confirm-switch-processing",
			initPhase: recorder.Recording,
			label:     "Finish recording",
			mutate:    func(o *recorder.Options, _ *ui.Signal[bool], _ *int) { o.Phase = recorder.Processing },
		},
		{
			name:      "confirm-late-parent-disabled",
			initPhase: recorder.Recording,
			label:     "Finish recording",
			mutate:    func(_ *recorder.Options, lateDisabled *ui.Signal[bool], _ *int) { lateDisabled.Set(true) },
		},
		{
			name:      "confirm-swap-callback",
			initPhase: recorder.Recording,
			label:     "Finish recording",
			mutate: func(o *recorder.Options, _ *ui.Signal[bool], swapped *int) {
				o.OnConfirm = func() { *swapped++ }
			},
			wantSwap: 1,
		},
		{
			name:      "escape-returns-idle",
			initPhase: recorder.Recording,
			label:     "Finish recording",
			useEscape: true,
			mutate:    func(o *recorder.Options, _ *ui.Signal[bool], _ *int) { o.Phase = recorder.Idle },
		},
		{
			name:      "escape-late-parent-disabled",
			initPhase: recorder.Processing,
			label:     "Processing",
			useEscape: true,
			mutate:    func(_ *recorder.Options, lateDisabled *ui.Signal[bool], _ *int) { lateDisabled.Set(true) },
		},
		{
			name:      "escape-clears-cancel",
			initPhase: recorder.Recording,
			label:     "Finish recording",
			useEscape: true,
			mutate:    func(o *recorder.Options, _ *ui.Signal[bool], _ *int) { o.OnCancel = nil },
		},
		{
			name:      "escape-swaps-cancel",
			initPhase: recorder.Processing,
			label:     "Processing",
			useEscape: true,
			mutate: func(o *recorder.Options, _ *ui.Signal[bool], swapped *int) {
				o.OnCancel = func() { *swapped++ }
			},
			wantSwap: 1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			oldCalls, swappedCalls := 0, 0
			lateDisabled := ui.NewSignal(false)
			opts := ui.NewSignalFunc(recorder.Options{
				Expansion:    recorder.InPlace,
				Size:         recorder.SizeSmall,
				Phase:        tc.initPhase,
				Elapsed:      9 * time.Second,
				ReduceMotion: true,
				OnStart:      func() { oldCalls++ },
				OnConfirm:    func() { oldCalls++ },
				OnCancel:     func() { oldCalls++ },
			}, nil)
			h := testkit.New(t, func() {
				ui.Row().Style(s.Padding(20)).Disabled(lateDisabled).Children(func() {
					recorder.Recorder(opts)
				})
			}, testkit.WithSize(200, 100), testkit.WithMode(theme.AppearanceLight))
			h.SetLocale("en")

			applyMutation := func() {
				cur := opts.Peek()
				tc.mutate(&cur, lateDisabled, &swappedCalls)
				opts.Set(cur)
			}
			if tc.useEscape {
				h.Key(0, ui.KeyTab)
				if !h.Focused(tc.label) {
					t.Fatalf("could not focus %q", tc.label)
				}
				applyMutation()
				h.Key(0, ui.KeyEscape)
			} else {
				btn, ok := h.AccessByRole(ui.RoleButton, tc.label)
				if !ok {
					t.Fatalf("missing %q button", tc.label)
				}
				p := pt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
				h.Press(p, 0)
				applyMutation()
				h.Release(p)
			}

			if oldCalls != tc.wantOld || swappedCalls != tc.wantSwap {
				t.Fatalf("%s: old=%d swapped=%d, want old=%d swapped=%d", tc.name, oldCalls, swappedCalls, tc.wantOld, tc.wantSwap)
			}
		})
	}
}

func TestRecorderRepeatedRenderStableAllocs(t *testing.T) {
	noop := func() {}
	samples := []float32{0.2, 0.7, 0.4, 0.9}

	build := func(expansion recorder.Expansion, withStartConfirm, withCancel bool) *testkit.Harness {
		opts := recorder.Options{
			Expansion:    expansion,
			Phase:        recorder.Recording,
			Elapsed:      42 * time.Second,
			Samples:      samples,
			ReduceMotion: true,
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
		}, testkit.WithSize(400, 100), testkit.WithMode(theme.AppearanceLight))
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
