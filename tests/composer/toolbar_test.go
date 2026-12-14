package composer_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sampleComposerContextState() *meter.ContextCapacityState {
	return meter.NewContextCapacityState(meter.ContextSnapshot{
		Readable: true,
		Ref: meter.ContextRef{
			Program:  "editor",
			Session:  "sess-42",
			Window:   "win-1",
			Snapshot: "snap-9",
			Request:  "req-9",
			Source:   "observed",
		},
		Scope:       "editor · sess-42",
		Basis:       "Latest confirmed request",
		Percent:     "64%",
		Used:        meter.ContextAmount{Known: true, Amount: 128000, Text: "128k"},
		Window:      meter.ContextAmount{Known: true, Amount: 200000, Text: "200k"},
		Remaining:   meter.ContextAmount{Known: true, Amount: 72000, Text: "72k"},
		SourceLabel: "Observed usage",
	})
}

func newComposerTester(t testing.TB, width, height int, dark bool, build func()) *testkit.Harness {
	tt := newTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(dark))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Justify(s.End)).Children(func() {
			build()
		})
	}, float32(width), float32(height))
	tt.Frame()
	return tt
}

func TestComposerPlusMenuDisambiguatesHostActionIDs(t *testing.T) {
	state := composer.NewState()
	var selected []string
	tt := newComposerTester(t, 680, 520, false, func() {
		composer.Composer(state, composer.Options{Toolbar: composer.ToolbarOptions{
			Actions: []composer.ToolbarAction{
				{ID: "x", Label: "First"}, {ID: "x", Label: "Second"}, {ID: "x-2", Label: "Third"},
			},
			OnAction: func(id string) { selected = append(selected, id) },
		}})
	})
	click(t, tt, "More actions")
	click(t, tt, "Third")
	if !slices.Equal(selected, []string{"x-2"}) {
		t.Fatalf("selected action IDs = %q", selected)
	}
}

func TestComposerPlusMenuAndPinToToolbar(t *testing.T) {
	state := composer.NewState()
	webEnabled := false
	var actionsRun []string
	var pinnedSnapshots [][]string
	var planEvents []bool

	tt := newComposerTester(t, 760, 520, false, func() {
		composer.Composer(state, composer.Options{
			Toolbar: composer.ToolbarOptions{
				Actions: []composer.ToolbarAction{
					{
						ID:       "add-files",
						Label:    "Add files",
						Icon:     icons.Paperclip(),
						Pinnable: false,
						Group:    "Attach",
					},
					{
						ID:         "plan",
						Label:      "Plan mode",
						ShortLabel: "Plan",
						Shortcut:   "Shift+Tab",
						Icon:       icons.Compass(),
						Toggle:     true,
						Pinnable:   true,
						IsPlanMode: true,
						Group:      "Modes",
					},
					{
						ID:         "web",
						Label:      "Web search",
						ShortLabel: "Web",
						Icon:       icons.Globe(),
						Toggle:     true,
						Active:     webEnabled,
						Pinnable:   true,
						Group:      "Modes",
					},
				},
				OnAction: func(id string) {
					actionsRun = append(actionsRun, id)
					if id == "web" {
						webEnabled = !webEnabled
					}
				},
				OnPinnedChange: func(pinned []string) {
					pinnedSnapshots = append(pinnedSnapshots, slices.Clone(pinned))
				},
			},
			OnPlanModeChange: func(on bool) {
				planEvents = append(planEvents, on)
			},
			OnSubmit: func(composer.SubmitEvent) {},
		})
	})

	// At rest, Plan and Web are tucked inside "+" menu (not on toolbar).
	if _, ok := tt.Find("Web search"); ok {
		t.Fatal("unpinned Web search should not render on toolbar while + menu is closed")
	}
	if _, ok := tt.Find("Plan mode"); ok {
		t.Fatal("unpinned Plan mode should not render on toolbar while + menu is closed")
	}

	// Open "+" menu.
	click(t, tt, "More actions")
	if _, ok := tt.Find("Add files"); !ok {
		t.Fatal("expected Add files visible in open + menu")
	}
	if _, ok := tt.Find("Plan mode"); !ok {
		t.Fatal("expected Plan mode visible in open + menu")
	}
	if _, ok := tt.Find("Web search"); !ok {
		t.Fatal("expected Web search visible in open + menu")
	}
	if _, ok := tt.Find("Pin Add files to toolbar"); ok {
		t.Fatal("non-pinnable action should not render a pin button")
	}

	// Pin both "Plan mode" and "Web search" without closing the "+" menu.
	click(t, tt, "Pin Plan mode to toolbar")
	if _, ok := tt.Find("Add files"); !ok {
		t.Fatal("pinning an item must not close the + menu")
	}
	click(t, tt, "Pin Web search to toolbar")
	if !slices.Equal(state.PinnedActions, []string{"plan", "web"}) {
		t.Fatalf("PinnedActions = %v, want [plan web]", state.PinnedActions)
	}
	if len(pinnedSnapshots) != 2 || !slices.Equal(pinnedSnapshots[1], []string{"plan", "web"}) {
		t.Fatalf("OnPinnedChange snapshots = %v", pinnedSnapshots)
	}

	// Close "+" menu via Escape.
	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.Find("Add files"); ok {
		t.Fatal("Escape should close + menu")
	}

	// Pinned items remain accessible directly on the inner toolbar.
	if _, ok := tt.Find("Plan mode"); !ok {
		t.Fatal("pinned Plan mode should remain visible on toolbar after closing + menu")
	}
	if _, ok := tt.Find("Web search"); !ok {
		t.Fatal("pinned Web search should remain visible on toolbar after closing + menu")
	}

	// Clicking pinned Plan mode toggles State.PlanMode without duplicating the standalone active Plan pill.
	click(t, tt, "Plan mode")
	if !state.PlanMode || len(planEvents) != 1 || !planEvents[0] {
		t.Fatalf("PlanMode = %v, planEvents = %v", state.PlanMode, planEvents)
	}
	if _, ok := tt.Find("Plan mode active"); ok {
		t.Fatal("pinned Plan mode must not duplicate standalone active Plan pill")
	}

	// Clicking pinned Web search toggles active state.
	click(t, tt, "Web search")
	if !webEnabled {
		t.Fatal("expected Web search toggled on")
	}

	// Unpin Plan mode while PlanMode is still active: standalone active Plan pill surfaces so mode state is never hidden.
	click(t, tt, "More actions")
	click(t, tt, "Unpin Plan mode from toolbar")
	tt.Key(0, ui.KeyEscape)
	if state.IsActionPinned("plan") {
		t.Fatal("expected plan unpinned")
	}
	if _, ok := tt.Find("Plan mode active"); !ok {
		t.Fatal("active Plan mode should surface standalone pill once unpinned")
	}

	// Executing a one-shot action from "+" menu invokes OnAction and closes the menu.
	click(t, tt, "More actions")
	click(t, tt, "Add files")
	if _, ok := tt.Find("Add files"); ok {
		t.Fatal("clicking an action should close the + menu")
	}
	if !slices.Contains(actionsRun, "add-files") {
		t.Fatalf("expected add-files in actionsRun, got %v", actionsRun)
	}
}

func TestComposerToolbarContextCapacity(t *testing.T) {
	state := composer.NewState()
	ctxState := sampleComposerContextState()
	var reads []meter.ContextRead

	var compacts int
	tt := newComposerTester(t, 820, 560, false, func() {
		composer.Composer(state, composer.Options{
			Toolbar: composer.ToolbarOptions{
				Context: composer.ContextOptions{
					State:     ctxState,
					Read:      func(r meter.ContextRead) { reads = append(reads, r) },
					OnCompact: func() { compacts++ },
				},
			},
			OnSubmit: func(composer.SubmitEvent) {},
		})
	})

	// Compact ContextCapacity ring is 28x28, opens upward, expands details for Read, and auto-closes on Compact.
	ctxRect, ok := tt.Find("Context capacity 64%")
	if !ok {
		t.Fatal("missing compact context capacity trigger")
	}
	if ctxRect.W < 26 || ctxRect.W > 30 || ctxRect.H < 26 || ctxRect.H > 30 {
		t.Fatalf("expected compact 28x28 context ring trigger, got %+v", ctxRect)
	}
	click(t, tt, "Context capacity 64%")
	click(t, tt, "Details")
	click(t, tt, "View full context")
	if len(reads) != 1 || reads[0].Ref.Session != "sess-42" {
		t.Fatalf("unexpected context reads: %+v", reads)
	}
	click(t, tt, "Compact context")
	if compacts != 1 || ctxState.Open() {
		t.Fatalf("expected quick compact to invoke callback and auto-close popover: compacts=%d open=%v", compacts, ctxState.Open())
	}
}

func TestComposerToolbarReadOnlyAndDisabledStates(t *testing.T) {
	state := composer.NewState()
	readOnly := false
	disabled := false
	ctxState := sampleComposerContextState()

	rev := ui.NewSignal(0)
	tt := newComposerTester(t, 760, 520, false, func() {
		composer.Composer(state, composer.Options{OptionsFunc: func() composer.Options {
			rev.Get()
			return composer.Options{
				ReadOnly: readOnly,
				Disabled: disabled,
				Toolbar: composer.ToolbarOptions{
					Actions: []composer.ToolbarAction{
						{ID: "web", Label: "Web search", Icon: icons.Globe(), Toggle: true, Pinnable: true},
					},
					Context: composer.ContextOptions{State: ctxState},
				},
				OnSubmit: func(composer.SubmitEvent) {},
			}
		}})
	})

	// Open "+" menu, then switch to ReadOnly. The context ring stays available for inspection.
	click(t, tt, "More actions")
	if _, ok := tt.Find("Web search"); !ok {
		t.Fatal("expected + menu open")
	}
	readOnly = true
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	if _, ok := tt.Find("Web search"); ok {
		t.Fatal("ReadOnly should close + menu")
	}
	click(t, tt, "Context capacity 64%")
	if !ctxState.Open() {
		t.Fatal("ReadOnly should permit inspecting context capacity")
	}

	disabled = true
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	if ctxState.Open() {
		t.Fatal("Disabled should close the context popover")
	}
}

func TestComposerToolbarNarrowViewportAndZeroIdleFrames(t *testing.T) {
	state := composer.NewState()
	state.PinAction("plan")
	state.PinAction("web")
	ctxState := sampleComposerContextState()
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})

	for _, width := range []int{360, 300} {
		tt := newTester(t, func() {
			theme.AdoptAppearance(dark)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8), s.Justify(s.End)).Children(func() {
				composer.Composer(state, composer.Options{
					Toolbar: composer.ToolbarOptions{
						Actions: []composer.ToolbarAction{
							{ID: "plan", Label: "Plan mode", ShortLabel: "Plan", Icon: icons.Compass(), Toggle: true, Pinnable: true, IsPlanMode: true},
							{ID: "web", Label: "Web search", ShortLabel: "Web", Icon: icons.Globe(), Toggle: true, Active: true, Pinnable: true},
						},
						Execution: composer.ExecutionOptions{
							ModelID: "row",
							Models:  []composer.ExecutionModel{{ID: "row", Label: "Row long model name"}},
						},
						Context: composer.ContextOptions{State: ctxState},
					},
					OnSubmit: func(composer.SubmitEvent) {},
				})
			})
		}, float32(width), 520)
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Verify core controls stay within viewport bounds with positive visible area.
		for _, lbl := range []string{"More actions", "Plan mode", "Web search", "Context capacity 64%", "Row long model name", "Send"} {
			rect, ok := tt.Find(lbl)
			if !ok {
				t.Fatalf("width=%d: missing control %q", width, lbl)
			}
			if rect.W <= 0 || rect.H <= 0 || rect.X < 0 || rect.X+rect.W > float32(width)+1 {
				t.Fatalf("width=%d: control %q out of bounds: %+v", width, lbl, rect)
			}
		}

		// Verify zero idle pending frames at rest.
		if tt.FrameRequested() || tt.Animating() {
			t.Fatalf("width=%d: expected zero pending frames at rest", width)
		}
	}
}

func TestComposerPinnedPlanSyncsWithShiftTabAndSanitizesIDs(t *testing.T) {
	state := composer.NewState()
	// Include duplicate and unknown pinned IDs to verify safe deduplication/filtering.
	state.PinnedActions = []string{"plan", "plan", "nonexistent-id"}

	tt := newComposerTester(t, 720, 480, false, func() {
		composer.Composer(state, composer.Options{
			Toolbar: composer.ToolbarOptions{
				Actions: []composer.ToolbarAction{
					{ID: "plan", Label: "Plan mode", ShortLabel: "Plan", Shortcut: "Shift+Tab", Icon: icons.Compass(), Toggle: true, Pinnable: true, IsPlanMode: true},
				},
			},
			OnSubmit: func(composer.SubmitEvent) {},
		})
	})

	// Focus editor and press Shift+Tab -> activates Plan mode without duplicating standalone pill.
	click(t, tt, "Message composer")
	tt.Key(ui.Shift, ui.KeyTab)
	if !state.PlanMode {
		t.Fatal("Shift+Tab should activate PlanMode")
	}
	if _, ok := tt.Find("Plan mode active"); ok {
		t.Fatal("pinned Plan mode must not duplicate standalone active Plan pill after Shift+Tab")
	}

	if tt.Animating() {
		t.Fatal("toggling a pinned action started an animation")
	}
	tt.Frame()
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("expected zero pending frames at rest")
	}
}

func TestComposerReducedMotionSettlesContextRing(t *testing.T) {
	state := composer.NewState()
	capacity := sampleComposerContextState()
	tt := newComposerTester(t, 820, 560, false, func() {
		composer.Composer(state, composer.Options{ReduceMotion: true, Toolbar: composer.ToolbarOptions{Context: composer.ContextOptions{State: capacity}}})
	})
	snap := capacity.Snapshot()
	snap.Used.Amount = 16000
	snap.Percent = "8%"
	if !capacity.Update(snap.Ref, snap) {
		t.Fatal("capacity update rejected")
	}
	tt.Frame()
	if _, ok := tt.Find("Context capacity 8%"); !ok || (tt.FrameRequested() || tt.Animating()) {
		t.Fatalf("capacity update: visible=%v pending=%v", ok, (tt.FrameRequested() || tt.Animating()))
	}
}

func TestComposerToolbarContextCompatZeroOwnedWritesAndClear(t *testing.T) {
	for _, startActive := range []bool{true, false} {
		name := "start-clean-toggle-compat"
		if startActive {
			name = "start-with-compat"
		}
		t.Run(name, func(t *testing.T) {
			state := composer.NewState()
			shared := sampleComposerContextState()
			compacting := ui.NewSignal(startActive)
			var initBuf *meter.ContextAmount
			if startActive {
				initBuf = &meter.ContextAmount{Known: true, Amount: 16000, Text: "16k"}
			}
			bufSig := ui.NewSignal(initBuf)
			rev := ui.NewSignal(0)

			tt := newComposerTester(t, 820, 560, false, func() {
				composer.Composer(state, composer.Options{
					OptionsFunc: func() composer.Options {
						_ = rev.Get()
						return composer.Options{
							ReduceMotion: true,
							Toolbar: composer.ToolbarOptions{
								Context: composer.ContextOptions{
									State:        shared,
									Compacting:   compacting.Get(),
									Buffer:       bufSig.Get(),
									ReserveLabel: "Reserve",
									OnCompact:    func() {},
								},
							},
							OnSubmit: func(composer.SubmitEvent) {},
						}
					},
				})
			})

			if !startActive {
				compacting.Set(true)
				bufSig.Set(&meter.ContextAmount{Known: true, Amount: 16000, Text: "16k"})
				tt.Frame()
			}
			// Trigger an unrelated toolbar rebuild as well.
			rev.Set(1)
			tt.Frame()

			if owned := tt.OwnedWrites(); len(owned) != 0 {
				t.Fatalf("compat context options triggered OwnedWrites: %v", owned)
			}
			// Shared caller state must never be mutated by composer render/build.
			if snap := shared.Snapshot(); snap.Buffer != nil || snap.Compaction.Phase != meter.ContextCompactionIdle {
				t.Fatalf("shared ContextCapacityState was mutated: buf=%+v phase=%v", snap.Buffer, snap.Compaction.Phase)
			}

			click(t, tt, "Context capacity 64%")
			if !shared.Open() {
				t.Fatal("expected shared state Open() to stay synced with popover")
			}
			if !tt.HasText("Summarizing…") || !tt.HasText("Reserve, 16k") {
				t.Fatalf("expected compacting and reserve buffer rendered in popover, got texts=%v", tt.Texts())
			}

			// Clearing Compacting=false and Buffer=nil must clear both cleanly with zero OwnedWrites.
			compacting.Set(false)
			bufSig.Set(nil)
			tt.Frame()
			if owned := tt.OwnedWrites(); len(owned) != 0 {
				t.Fatalf("clearing compat context options triggered OwnedWrites: %v", owned)
			}
			if tt.HasText("Summarizing…") || tt.HasText("Reserve, 16k") {
				t.Fatalf("clearing Compacting=false and Buffer=nil left stale UI: %v", tt.Texts())
			}
			if !tt.HasText("Compact context") {
				t.Fatalf("expected Compact context restored after clearing Compacting: %v", tt.Texts())
			}
			if snap := shared.Snapshot(); snap.Buffer != nil || snap.Compaction.Phase != meter.ContextCompactionIdle {
				t.Fatalf("shared ContextCapacityState mutated after clear: buf=%+v phase=%v", snap.Buffer, snap.Compaction.Phase)
			}
		})
	}
}

func newTester(t testing.TB, view func(), w, h float32, opts ...testkit.Option) *testkit.Harness {
	t.Helper()
	ready := ui.NewSignal(false)
	tt := testkit.New(t, func() { ui.Show(ready.Get, view) }, append(opts, testkit.WithSize(w, h), testkit.WithoutTheme())...)
	tt.SetLocale("en")
	ready.Set(true)
	tt.Frame()
	return tt
}
