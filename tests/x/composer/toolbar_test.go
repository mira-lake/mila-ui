package composer_test

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/contextmeter"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func sampleComposerContextState() *contextmeter.ContextCapacityState {
	return contextmeter.NewContextCapacityState(contextmeter.ContextSnapshot{
		Readable: true,
		Ref: contextmeter.ContextRef{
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
		Used:        contextmeter.ContextAmount{Known: true, Amount: 128000, Text: "128k"},
		Window:      contextmeter.ContextAmount{Known: true, Amount: 200000, Text: "200k"},
		Remaining:   contextmeter.ContextAmount{Known: true, Amount: 72000, Text: "72k"},
		SourceLabel: "Observed usage",
	})
}

func TestComposerPlusMenuDisambiguatesHostActionIDs(t *testing.T) {
	state := composer.NewState()
	var selected []string
	tt := testkit.NewToolbar(t, 680, 520, false, func() {
		composer.Composer(state, composer.Options{Toolbar: composer.ToolbarOptions{
			Actions: actionsVal([]composer.ToolbarAction{
				{ID: "x", Label: "First"}, {ID: "x", Label: "Second"}, {ID: "x-2", Label: "Third"},
			}),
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
	webEnabled := ui.NewSignal(false)
	var actionsRun []string
	var pinnedSnapshots [][]string
	var planEvents []bool

	tt := testkit.NewToolbar(t, 760, 520, false, func() {
		composer.Composer(state, composer.Options{
			Toolbar: composer.ToolbarOptions{
				Actions: func() []composer.ToolbarAction {
					return []composer.ToolbarAction{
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
							Active:     webEnabled.Get(),
							Pinnable:   true,
							Group:      "Modes",
						},
					}
				},
				OnAction: func(id string) {
					actionsRun = append(actionsRun, id)
					if id == "web" {
						webEnabled.Set(!webEnabled.Peek())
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
	if !webEnabled.Peek() {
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
	var reads []contextmeter.ContextRead

	var compacts int
	tt := testkit.NewToolbar(t, 820, 560, false, func() {
		composer.Composer(state, composer.Options{
			Toolbar: composer.ToolbarOptions{
				Context: composer.ContextOptions{
					State:     ctxState,
					Read:      func(r contextmeter.ContextRead) { reads = append(reads, r) },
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
	readOnly := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	ctxState := sampleComposerContextState()

	tt := testkit.NewToolbar(t, 760, 520, false, func() {
		composer.Composer(state, composer.Options{
			ReadOnly: readOnly.Get,
			Toolbar: composer.ToolbarOptions{
				Actions: actionsVal([]composer.ToolbarAction{
					{ID: "web", Label: "Web search", Icon: icons.Globe(), Toggle: true, Pinnable: true},
				}),
				Context: composer.ContextOptions{State: ctxState},
			},
			OnSubmit: func(composer.SubmitEvent) {},
		}).Disabled(disabled)
	})

	// Open "+" menu, then switch to ReadOnly. The context ring stays available for inspection.
	click(t, tt, "More actions")
	if _, ok := tt.Find("Web search"); !ok {
		t.Fatal("expected + menu open")
	}
	readOnly.Set(true)
	tt.Frame()
	if _, ok := tt.Find("Web search"); ok {
		t.Fatal("ReadOnly should close + menu")
	}
	click(t, tt, "Context capacity 64%")
	if !ctxState.Open() {
		t.Fatal("ReadOnly should permit inspecting context capacity")
	}

	disabled.Set(true)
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
		tt := testkit.NewDeferred(t, func() {
			theme.AdoptAppearance(dark)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8), s.Justify(s.End)).Children(func() {
				composer.Composer(state, composer.Options{
					Toolbar: composer.ToolbarOptions{
						Actions: actionsVal([]composer.ToolbarAction{
							{ID: "plan", Label: "Plan mode", ShortLabel: "Plan", Icon: icons.Compass(), Toggle: true, Pinnable: true, IsPlanMode: true},
							{ID: "web", Label: "Web search", ShortLabel: "Web", Icon: icons.Globe(), Toggle: true, Active: true, Pinnable: true},
						}),
						Execution: modelpicker.Options{
							ModelID: prop.Str("row"),
							Models:  testkit.Fixed([]modelpicker.Model{{ID: "row", Label: "Row long model name"}}),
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

	tt := testkit.NewToolbar(t, 720, 480, false, func() {
		composer.Composer(state, composer.Options{
			Toolbar: composer.ToolbarOptions{
				Actions: actionsVal([]composer.ToolbarAction{
					{ID: "plan", Label: "Plan mode", ShortLabel: "Plan", Shortcut: "Shift+Tab", Icon: icons.Compass(), Toggle: true, Pinnable: true, IsPlanMode: true},
				}),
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
	tt := testkit.NewToolbar(t, 820, 560, false, func() {
		testkit.WithReducedMotion(func() {
			composer.Composer(state, composer.Options{Toolbar: composer.ToolbarOptions{Context: composer.ContextOptions{State: capacity}}})
		})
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

func TestComposerToolbarContextSnapshotZeroOwnedWritesAndClear(t *testing.T) {
	for _, startActive := range []bool{true, false} {
		name := "start-clean-toggle-snapshot"
		if startActive {
			name = "start-with-snapshot"
		}
		t.Run(name, func(t *testing.T) {
			state := composer.NewState()
			shared := sampleComposerContextState()
			applySnapshot := func(active bool) {
				snap := shared.Snapshot()
				if active {
					snap.Buffer = &contextmeter.ContextAmount{Known: true, Amount: 16000, Text: "16k"}
					snap.Compaction = contextmeter.ContextCompaction{Phase: contextmeter.ContextCompactionRunning}
				} else {
					snap.Buffer = nil
					snap.Compaction = contextmeter.ContextCompaction{}
				}
				if !shared.Update(snap.Ref, snap) {
					t.Fatal("ContextCapacityState.Update rejected")
				}
			}
			if startActive {
				applySnapshot(true)
			}

			tt := testkit.NewToolbar(t, 820, 560, false, func() {
				testkit.WithReducedMotion(func() {
					composer.Composer(state, composer.Options{
						Toolbar: composer.ToolbarOptions{
							Context: composer.ContextOptions{
								State:        shared,
								ReserveLabel: prop.Str("Reserve"),
								OnCompact:    func() {},
							},
						},
						OnSubmit: func(composer.SubmitEvent) {},
					})
				})
			})

			if !startActive {
				applySnapshot(true)
				tt.Frame()
			}
			// Trigger an unrelated state refresh as well.
			state.Refresh()
			tt.Frame()

			if owned := tt.OwnedWrites(); len(owned) != 0 {
				t.Fatalf("context snapshot triggered OwnedWrites: %v", owned)
			}

			click(t, tt, "Context capacity 64%")
			if !shared.Open() {
				t.Fatal("expected shared state Open() to stay synced with popover")
			}
			if !tt.HasText("Summarizing…") || !tt.HasText("Reserve, 16k") {
				t.Fatalf("expected compacting and reserve buffer rendered in popover, got texts=%v", tt.Texts())
			}

			// Clearing compaction and buffer on the snapshot restores the idle view with zero OwnedWrites.
			applySnapshot(false)
			tt.Frame()
			if owned := tt.OwnedWrites(); len(owned) != 0 {
				t.Fatalf("clearing context snapshot triggered OwnedWrites: %v", owned)
			}
			if tt.HasText("Summarizing…") || tt.HasText("Reserve, 16k") {
				t.Fatalf("clearing snapshot left stale UI: %v", tt.Texts())
			}
			if !tt.HasText("Compact context") {
				t.Fatalf("expected Compact context restored after clearing Compaction: %v", tt.Texts())
			}
		})
	}
}

func TestComposerSendArrowOnSubmit(t *testing.T) {
	for _, trigger := range []string{"Enter", "Click"} {
		t.Run(trigger, func(t *testing.T) {
			const draft = "hello"
			state := composer.NewState()
			t.Cleanup(state.Close)
			state.Text = draft
			var submitted []string
			h := testkit.NewToolbar(t, 640, 320, false, func() {
				composer.Composer(state, composer.Options{
					SubmitShortcut: composer.SubmitEnter,
					OnSubmit:       func(e composer.SubmitEvent) { submitted = append(submitted, e.Text) },
				})
			})
			center := testkit.RectCenter(h.MustFind("Send"))
			if trigger == "Enter" {
				click(t, h, "Message composer")
			} else {
				h.MoveTo(center)
			}
			h.Advance(300 * time.Millisecond)

			// Weight the arrow by contrast against the button face so a change
			// in the pressed color alone cannot move its center of mass.
			area := ui.Rect{X: center.X - 7, Y: center.Y - 7, W: 14, H: 14}
			arrowY := func() float64 {
				img := testkit.CropRGBA(h.Image(), area)
				bg := img.RGBAAt(0, 0)
				var sum, weight int
				for y := range img.Rect.Dy() {
					for x := range img.Rect.Dx() {
						w := testkit.ColorDist(img.RGBAAt(x, y), bg)
						sum += y * w
						weight += w
					}
				}
				if weight == 0 {
					t.Fatal("missing send arrow")
				}
				return float64(sum) / float64(weight)
			}
			before := arrowY()
			if trigger == "Enter" {
				h.Key(0, ui.KeyEnter)
			} else {
				h.ClickAt(center)
			}
			if !slices.Equal(submitted, []string{draft}) {
				t.Fatalf("immediate submissions = %q, want [%q]", submitted, draft)
			}
			h.Advance(60 * time.Millisecond)
			during := arrowY()
			h.Advance(220 * time.Millisecond)
			if after := arrowY(); during > before-0.5 || after != before {
				t.Errorf("send arrow Y = %.2f → %.2f → %.2f, want a lift and return", before, during, after)
			}
			if len(submitted) != 1 || state.Text != draft {
				t.Errorf("after motion: submissions = %q, draft = %q", submitted, state.Text)
			}
		})
	}
}

func TestComposerToolbarStableAcrossSubmissions(t *testing.T) {
	for _, tc := range []struct {
		locale, editor, plus, capacity, voice             string
		send, sending, stop, enqueue, queue, escape, save string
	}{
		{"en", "Message composer", "More actions", "Context capacity 64%", "Start recording", "Send", "Sending", "Stop", "Queue message", "Queue", "Press Esc again to stop generating", "Enter · Save"},
		{"zh-Hans", "消息输入框", "更多操作", "上下文容量 64%", "开始录音", "发送", "正在发送", "停止", "排队发送", "排队", "再按一次 Esc 停止当前生成", "Enter 归位"},
	} {
		for _, width := range []int{334, 422, 434, 451, 608} {
			t.Run(fmt.Sprintf("%s/%d", tc.locale, width), func(t *testing.T) {
				state := composer.NewState()
				t.Cleanup(state.Close)
				state.PinAction("web")
				model := toolbarModel()
				model.Label = "Model Pro 6.3"
				model.ShortLabel = ""
				if width == 451 {
					model.Label = "Model with a long display name"
				}
				status := ui.NewSignal(composer.StatusIdle)
				var comp ui.Element
				h := testkit.NewToolbar(t, width+48, 480, false, func() {
					comp = composer.Composer(state, composer.Options{
						Status:             status.Get,
						SubmitShortcut:     composer.SubmitEnter,
						EscapeStop:         composer.EscapeStopDouble,
						SendModeVisibility: composer.SendModeHidden,
						Orchestration:      composer.OrchestrationOptions{Enabled: true},
						Voice:              composer.VoiceOptions{Enabled: true, OnStart: func() {}},
						Toolbar: composer.ToolbarOptions{
							Actions: actionsVal([]composer.ToolbarAction{{ID: "web", Label: "Web", Icon: icons.Globe(), Pinnable: true}}),
							Execution: modelpicker.Options{
								ModelID:      prop.Str(model.ID),
								Models:       testkit.Fixed([]modelpicker.Model{model}),
								Effort:       prop.Str("high"),
								PermissionID: prop.Str("readonly"),
								Permissions:  testkit.Fixed(toolbarPermissions()),
							},
							Context: composer.ContextOptions{State: sampleComposerContextState()},
						},
						OnSubmit: func(composer.SubmitEvent) { status.Set(composer.StatusSubmitting); state.ClearDraft() },
						OnStop:   func() { status.Set(composer.StatusIdle) },
					})
				})
				h.SetLocale(tc.locale)
				h.Frame()
				bounds := func(send string) [6]ui.Rect {
					// The checkout banner also has a Save action. Match the one on the toolbar.
					voice := h.MustFind(tc.voice)
					var action ui.Rect
					for _, node := range h.AccessAll() {
						if node.Role == ui.RoleButton && node.Name == send && node.Bounds.Y == voice.Y {
							action = node.Bounds
							break
						}
					}
					if action.W == 0 {
						t.Fatalf("missing toolbar button %q", send)
					}
					return [6]ui.Rect{
						h.MustFind(tc.plus), h.MustFind("Web"), h.MustFind(model.Label + " · High · Read-only"),
						h.MustFind(tc.capacity), voice, action,
					}
				}
				idle := bounds(tc.send)
				t.Logf("idle toolbar bounds: %v", idle)
				for i, button := range idle[1:] {
					if idle[i].X+idle[i].W > button.X {
						t.Errorf("toolbar targets overlap: %v and %v", idle[i], button)
					}
				}
				checkPosition := func(send string) {
					t.Helper()
					h.Frame()
					if got := bounds(send); got != idle {
						t.Errorf("%s: bounds %v, want %v", send, got, idle)
					}
				}
				check := func(send string, armed bool) {
					t.Helper()
					checkPosition(send)
					if got := slices.Contains(h.Texts(), tc.queue); got != (send == tc.enqueue) {
						t.Errorf("%s: queue hint visible=%v", send, got)
					}
					if hint, ok := h.AccessByRole(ui.RoleStatus, tc.escape); ok != armed {
						t.Errorf("%s: Escape hint visible=%v", send, ok)
					} else if ok && (hint.Bounds.W <= 0 || hint.Bounds.H <= 0 ||
						hint.Bounds.Y+hint.Bounds.H > comp.Bounds().Y ||
						hint.Bounds.X < 0 || hint.Bounds.X+hint.Bounds.W > float32(width+48)) {
						t.Errorf("Escape hint %v outside the available space above %v", hint.Bounds, comp.Bounds())
					}
				}
				check(tc.send, false)
				click(t, h, tc.editor)
				h.Type("first")
				state.AddPastedSnippet("attached text")
				check(tc.send, false)
				if !slices.ContainsFunc(h.AccessAll(), func(n ui.AccessInfo) bool {
					r := n.Bounds
					return n.Role == ui.RoleScroll && r.W > 0 && r.X >= idle[1].X+idle[1].W &&
						r.X+r.W <= idle[2].X && r.Y <= idle[0].Y+idle[0].H/2 && r.Y+r.H > idle[0].Y+idle[0].H/2
				}) {
					t.Error("attachment strip is hidden or overlaps toolbar actions")
				}
				h.Key(0, ui.KeyEnter)
				check(tc.sending, false)
				status.Set(composer.StatusStreaming)
				check(tc.stop, false)
				h.Type("follow-up")
				check(tc.enqueue, false)
				click(t, h, tc.enqueue)
				check(tc.sending, false)
				status.Set(composer.StatusStreaming)
				// A fast host response keeps the pointer feedback in the same slot.
				check(tc.sending, false)
				h.Advance(300 * time.Millisecond)
				check(tc.stop, false)
				click(t, h, tc.editor)
				h.Key(0, ui.KeyEscape)
				check(tc.stop, true)
				h.Advance(time.Second)
				check(tc.stop, false)
				status.Set(composer.StatusIdle)
				check(tc.send, false)

				// The queue rail has its own label once a block is present.
				block := state.EnqueueBlock("revise me", nil, nil)
				if !state.CheckoutBlock(block.ID) {
					t.Fatal("could not edit queued message")
				}
				checkPosition(tc.save)
				if !state.CancelCheckout() {
					t.Fatal("could not return to draft")
				}
				checkPosition(tc.send)
			})
		}
	}
}

func TestComposerToolbarExecutionPlacement(t *testing.T) {
	state := composer.NewState()
	ctxState := sampleComposerContextState()
	models := []modelpicker.Model{toolbarModel()}
	perms := toolbarPermissions()
	modelID := "row-5.4"
	effort := "high"
	fast := true
	permID := "ask"
	disabled := false

	rev := ui.NewSignal(0)
	tt := testkit.NewToolbar(t, 760, 560, false, func() {
		composer.Composer(state, composer.Options{
			Toolbar: composer.ToolbarOptions{
				Actions: actionsVal([]composer.ToolbarAction{
					{ID: "plan", Label: "Plan mode", ShortLabel: "Plan", Icon: icons.Compass(), IsPlanMode: true, Pinnable: true},
				}),
				Execution: modelpicker.Options{
					Models:             testkit.Fixed(models),
					ModelID:            func() string { rev.Get(); return modelID },
					OnModelChange:      func(id string) { modelID = id; rev.Set(rev.Peek() + 1) },
					Effort:             func() string { rev.Get(); return effort },
					OnEffortChange:     func(id string) { effort = id; rev.Set(rev.Peek() + 1) },
					Fast:               func() bool { rev.Get(); return fast },
					OnFastChange:       func(v bool) { fast = v; rev.Set(rev.Peek() + 1) },
					Permissions:        testkit.Fixed(perms),
					PermissionID:       func() string { rev.Get(); return permID },
					OnPermissionChange: func(id string) { permID = id; rev.Set(rev.Peek() + 1) },
				},
				Context: composer.ContextOptions{State: ctxState},
			},
			OnSubmit: func(composer.SubmitEvent) {},
		}).Disabled(func() bool { rev.Get(); return disabled })
	})

	plusBtn, ok := tt.AccessByRole(ui.RoleButton, "More actions")
	if !ok {
		t.Fatalf("missing leading plus menu button")
	}
	execBtn, ok := tt.AccessByRole(ui.RoleButton, "Row-5.4 · High · Fast · Ask before edits")
	if !ok {
		t.Fatalf("missing toolbar modelpicker.Picker trigger")
	}
	ctxRect, ok := tt.Find("Context capacity 64%")
	if !ok {
		t.Fatalf("missing toolbar ContextCapacity ring")
	}

	// Execution picker leads the context capacity ring in the trailing group.
	if execBtn.Bounds.X <= plusBtn.Bounds.X+plusBtn.Bounds.W+40 {
		t.Fatalf("expected modelpicker.Picker on the right side, got exec=%+v plus=%+v", execBtn.Bounds, plusBtn.Bounds)
	}
	if execBtn.Bounds.X+execBtn.Bounds.W > ctxRect.X+1 {
		t.Fatalf("expected ContextCapacity ring to the right of modelpicker.Picker, got exec=%+v ctx=%+v", execBtn.Bounds, ctxRect)
	}

	// Opening from the Composer toolbar reveals the unified popover.
	tt.ClickAt(ui.Point{X: execBtn.Bounds.X + execBtn.Bounds.W/2, Y: execBtn.Bounds.Y + execBtn.Bounds.H/2})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSlider, "Reasoning effort"); !ok {
		t.Fatalf("expected ReasoningSlider in opened toolbar modelpicker.Picker popover")
	}

	// Disabling Composer closes the popover and disables the trigger.
	disabled = true
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSlider, "Reasoning effort"); ok {
		t.Fatalf("disabling Composer should close modelpicker.Picker popover")
	}
}

func toolbarModel() modelpicker.Model {
	return modelpicker.Model{
		ID: "row-5.4", Label: "Row-5.4", ShortLabel: "Row-5.4", Provider: "Team01", Meta: "1M ctx", Icon: icons.Layers(),
		SupportedEfforts: []modelpicker.Level{{ID: "low", Label: "Low"}, {ID: "medium", Label: "Medium"}, {ID: "high", Label: "High"}, {ID: "xhigh", Label: "Extra High", ShortLabel: "Max", Ultra: true}},
		DefaultEffort:    "high", SupportsFast: true,
	}
}

func toolbarPermissions() []modelpicker.Permission {
	return []modelpicker.Permission{
		{ID: "readonly", Label: "Read-only", ShortLabel: "Read-only", Icon: icons.Eye(), Tone: modelpicker.PermissionToneMuted},
		{ID: "ask", Label: "Ask before edits", ShortLabel: "Ask", Icon: icons.Shield()},
		{ID: "full", Label: "Full access", ShortLabel: "Full", Icon: icons.ShieldAlert(), Tone: modelpicker.PermissionToneWarning},
	}
}

func TestToolbarActionLiveAvailability(t *testing.T) {
	for _, mode := range []string{"pinned", "menu"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			ro := ui.NewSignal(false)
			f.opts.ReadOnly = ro.Get
			f.actions = []composer.ToolbarAction{{ID: "run", Label: "Run", Pinnable: true}}
			f.opts.Toolbar.OnAction = func(string) { t.Error("stale action") }
			if mode == "pinned" {
				f.state.PinAction("run")
			}
			f.remount()
			if mode == "menu" {
				click(t, f.Harness, "More actions")
			}
			f.MustFocus("Run")
			f.batch(func() {
				if mode == "pinned" {
					ro.Set(true)
				} else {
					f.actions[0].Disabled = true
				}
			}, func() { f.Key(0, ui.KeyEnter) })
		})
	}
}

func TestShortcutGuideOutsideWindow(t *testing.T) {
	for _, row := range composer.ShortcutGuide(composer.SubmitEnter, composer.SendModeQueue, true, composer.EscapeStopDouble) {
		if row.Keys == "" || row.Action == "" {
			t.Fatalf("empty shortcut: %+v", row)
		}
	}
}

func TestSendLabelFollowsAction(t *testing.T) {
	for _, width := range []float32{360, 760} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			st := composer.NewState()
			t.Cleanup(st.Close)
			label, hint := ui.NewSignal(""), ui.NewSignal("")
			status := ui.NewSignal(composer.StatusIdle)
			blocked := ui.NewSignal(false)
			st.ReplaceDraft("notes")
			h := testkit.NewDeferred(t, func() {
				composer.Composer(st, composer.Options{
					Status:             status.Get,
					SendLabel:          label.Get,
					SendHint:           hint.Get,
					SubmitDisabled:     blocked.Get,
					SubmitShortcut:     composer.SubmitEnter,
					SendModeVisibility: composer.SendModeHidden,
					Orchestration:      composer.OrchestrationOptions{Enabled: true},
					OnSubmit:           func(composer.SubmitEvent) {},
					OnStop:             func() {},
				})
			}, width, 480, testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()
			start := h.MustAccessByRole(ui.RoleButton, "Send").Bounds
			check := func(name, hint string) {
				t.Helper()
				h.Frame()
				b := h.MustAccessByRole(ui.RoleButton, name)
				if b.Description != name+" (Enter)" || b.Bounds != start {
					t.Errorf("send %q: got %q at %v, expected shortcut and bounds %v", name, b.Description, b.Bounds, start)
				}
				for _, text := range []string{"Queue", "排队", "Decline"} {
					if slices.Contains(h.Texts(), text) != (text == hint) {
						t.Fatalf("queue hint %q, want %q at width %g: %v", text, hint, width, h.Texts())
					}
				}
			}
			check("Send", "")
			label.Set("Send the current draft to the review team")
			st.ClearDraft()
			h.Frame()
			if _, ok := h.AccessByRole(ui.RoleButton, label.Peek()); !ok {
				t.Error("empty draft lost its send label")
			}
			st.ReplaceDraft("notes")
			check(label.Peek(), "")
			status.Set(composer.StatusStreaming)
			check(label.Peek(), "")
			label.Set("")
			check("Queue message", "Queue")
			h.SetLocale("zh-Hans")
			check("排队发送", "排队")
			label.Set("发送到当前会话")
			check(label.Peek(), "")
			h.SetLocale("en")
			blocked.Set(true)
			h.Frame()
			if b, ok := h.AccessByRole(ui.RoleButton, label.Peek()); !ok || !b.Disabled {
				t.Error("blocked follow-up lost its send label or became enabled")
			}
			blocked.Set(false)
			hint.Set("Decline")
			check(label.Peek(), "Decline")
			label.Set("")
			check("Queue message", "Decline")
			label.Set("Send to review")
			status.Set(composer.StatusSubmitting)
			h.Frame()
			h.MustAccessByRole(ui.RoleButton, "Sending")
			if h.HasText("Decline") {
				t.Fatal("send hint visible while submitting")
			}
			status.Set(composer.StatusStreaming)
			st.ClearDraft()
			h.Frame()
			h.MustAccessByRole(ui.RoleButton, "Stop")
			if h.HasText("Decline") {
				t.Fatal("send hint visible during Stop")
			}
			if !st.CheckoutBlock(st.EnqueueBlock("edit", nil, nil).ID) {
				t.Fatal("checkout failed")
			}
			h.Frame()
			h.MustAccessByRole(ui.RoleButton, "Enter · Save")
			if _, ok := h.AccessByRole(ui.RoleButton, label.Peek()); ok || h.HasText("Decline") {
				t.Fatal("send label or hint leaked into checkout")
			}
		})
	}
}

func TestSendHintWithoutQueue(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	hint := ui.NewSignal("Go")
	blocked := ui.NewSignal(false)
	h := testkit.NewDeferred(t, func() {
		composer.Composer(st, composer.Options{
			SendHint:         hint.Get,
			SubmitDisabled:   blocked.Get,
			AllowEmptySubmit: prop.True,
			OnSubmit:         func(composer.SubmitEvent) {},
		})
	}, 480, 320)
	h.SetLocale("en")
	h.Frame()
	button := h.MustFind("Send")
	if h.HasText("Go") {
		t.Fatal("empty draft showed a hint")
	}
	st.ReplaceDraft("notes")
	h.Frame()
	short := h.MustFind("Go")
	hint.Set("Decline")
	h.Frame()
	long := h.MustFind("Decline")
	if long != short || long.Y+long.H > button.Y || long.Center().X != button.Center().X || h.MustFind("Send") != button {
		t.Fatalf("hint should stay above Send: %v -> %v over %v", short, long, button)
	}
	h.ClickAt(ui.Point{X: long.X + long.W - 1, Y: long.Center().Y})
	if !h.Focused("Message composer") {
		t.Fatal("clicking the outer edge of the hint missed the editor")
	}
	if _, ok := h.AccessNamed("Decline"); ok {
		t.Fatal("screen reader would repeat the visual hint")
	}
	blocked.Set(true)
	h.Frame()
	if h.HasText("Decline") {
		t.Fatal("blocked send showed a hint")
	}
	blocked.Set(false)
	hint.Set("A very long hint that needs to be truncated before it can crowd out the composer controls or shift the send button")
	h.Frame()
	if box := h.MustFind(hint.Peek()); box != short || h.MustFind("Send") != button {
		t.Fatalf("oversized hint %v moved or obscured the send button at %v", box, button)
	}
}

func TestCustomSendBadgeAndShortcut(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	status := ui.NewSignal(composer.StatusStreaming)
	custom := ui.NewSignal(true)
	const action = "拒绝并发送"
	h := testkit.NewDeferred(t, func() {
		composer.Composer(st, composer.Options{
			Status: status.Get,
			SendLabel: func() string {
				if custom.Get() && st.Text != "" {
					return action
				}
				return ""
			},
			SubmitShortcut:     composer.SubmitEnter,
			SendModeVisibility: composer.SendModeHidden,
			Orchestration:      composer.OrchestrationOptions{Enabled: true},
			OnSubmit:           func(composer.SubmitEvent) {},
			OnStop:             func() {},
		})
	}, 760, 400, testkit.WithReduceMotion(true))
	h.SetLocale("zh-Hans")
	h.Frame()
	box := h.MustFind("停止")
	h.MustClick("消息输入框")
	h.Type("change")
	// Allow the Stop glyph to finish fading before comparing the corner.
	h.Advance(300 * time.Millisecond)
	check := func(label string) []byte {
		t.Helper()
		b := h.MustAccessByRole(ui.RoleButton, label)
		if b.Bounds != box {
			t.Fatalf("button moved from %v to %v", box, b.Bounds)
		}
		// Compare the lower-right corner with the same button outside streaming.
		return testkit.CropRGBA(h.Image(), ui.Rect{X: box.X + box.W/2, Y: box.Y + box.H/2, W: box.W / 2, H: box.H / 2}).Pix
	}
	first := check(action)
	h.MoveTo(box.Center())
	h.Advance(time.Second)
	if tip := h.MustAccessByRole(ui.RoleTooltip, ""); tip.Name != action+" (Enter)" {
		t.Errorf("tooltip after first input = %q", tip.Name)
	}
	h.MoveTo(ui.Point{X: 1, Y: 1})
	status.Set(composer.StatusIdle)
	h.Frame()
	plain := check(action)
	if !slices.Equal(first, plain) {
		t.Error("custom send name retained a delivery badge")
	}
	status.Set(composer.StatusStreaming)
	custom.Set(false)
	h.Frame()
	if slices.Equal(check("排队发送"), plain) {
		t.Error("default send name lost the queue badge")
	}
	custom.Set(true)
	h.Frame()
	if !slices.Equal(check(action), plain) {
		t.Error("restoring custom name did not remove the queue badge")
	}
}

func TestImmediateDeliveryMenu(t *testing.T) {
	f, h := setup(t, 680, 480, func(f *fixture) {
		f.status = composer.StatusStreaming
		f.sendModeVisibility = composer.SendModeWhenStreaming
	})
	t.Cleanup(f.state.Close)
	h.SetLocale("zh-Hans")
	f.state.ReplaceDraft("draft")
	h.Frame()
	h.MustClick("排队")
	for _, mode := range []string{"排队", "立即发送", "打断并发送"} {
		if !h.HasExactText(mode) {
			t.Errorf("missing delivery mode %q", mode)
		}
	}
	h.MustClick("立即发送")
	h.Frame()
	if f.state.SendMode != composer.SendModeSteer {
		t.Fatalf("immediate delivery selected %v", f.state.SendMode)
	}
	h.MustAccessByRole(ui.RoleButton, "立即发送")
}

func TestSendHintEditorClearance(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	hint := ui.NewSignal("")
	h := testkit.NewToolbar(t, 390, 480, false, func() {
		composer.Composer(st, composer.Options{
			MinLines: 1, MaxLines: 3,
			Toolbar:  composer.ToolbarOptions{Actions: actionsVal([]composer.ToolbarAction{{ID: "web", Label: "Web", Icon: icons.Globe()}})},
			SendHint: hint.Get, SendModeVisibility: composer.SendModeHidden,
			Voice:    composer.VoiceOptions{Enabled: true, OnStart: func() {}},
			OnSubmit: func(composer.SubmitEvent) {},
		})
	})
	h.SetLocale("en")
	rng := rand.New(rand.NewPCG(42, 19))
	toolbar := func() [3]ui.Rect {
		return [3]ui.Rect{h.MustFind("More actions"), h.MustFind("Start recording"), h.MustFind("Send")}
	}
	for i := range 24 {
		if i == 12 {
			st.SelectDraftSlot(1)
		}
		width := []float32{390, 1100, float32(390 + rng.IntN(710))}[rng.IntN(3)]
		h.Resize(width, 480)
		st.SetSendMode(composer.SendMode(rng.IntN(3)))
		n := []int{1, 2, 9}[rng.IntN(3)]
		draft := strings.Repeat("notes\n", n-1) + strings.Repeat("m", 1+rng.IntN(int(width/12)))
		st.ReplaceDraft(draft)
		hint.Set("")
		h.Advance(time.Second)
		before, editor := toolbar(), h.MustFind("Message composer")
		hint.Set([]string{"拒绝", "Queue", "Send for review"}[rng.IntN(3)])
		h.Advance(time.Second)
		box := h.MustFind(hint.Peek())
		expand := h.MustFind("Expand composer")
		slots, _ := h.Find("Draft box 2/2")
		if toolbar() != before || h.MustFind("Message composer") != editor {
			t.Fatalf("hint %v displaced editor or toolbar at width %g", box, width)
		}
		if !editor.Contains(box.Center()) || !box.Intersect(expand).Empty() || !box.Intersect(slots).Empty() ||
			n > 3 && box.X+box.W > editor.X+editor.W-8 {
			t.Fatalf("hint %v conflicts with editor %v, expand %v, slots %v or scrollbar", box, editor, expand, slots)
		}
		h.ClickAt(box.Center())
		if caret, ok := h.TextCaret(); !ok || caret.X+caret.W > box.X || st.Expanded {
			t.Fatalf("clicking hint %v should place the caret at the end of a clear line, got %v", box, caret)
		}
	}
}

func TestSendHintFitsCommonActions(t *testing.T) {
	for _, tc := range []struct {
		locale, send, expand string
		hints                []string
	}{
		{"en", "Send", "Expand composer", []string{"Queue", "Decline", "Reject"}},
		{"zh-Hans", "发送", "展开输入框", []string{"排队", "拒绝"}},
	} {
		for _, size := range []float32{theme.BaseSizeMin, 14, theme.BaseSizeMax} {
			t.Run(fmt.Sprintf("%s/%g", tc.locale, size), func(t *testing.T) {
				st := composer.NewState()
				t.Cleanup(st.Close)
				hint := ui.NewSignal("")
				app := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: size}})
				var ctx *ui.Context
				var card ui.Element
				h := testkit.NewDeferred(t, func() {
					ctx = ui.Current()
					theme.AdoptAppearance(app)
					card = composer.Composer(st, composer.Options{SendHint: hint.Get, MaxLines: 2, OnSubmit: func(composer.SubmitEvent) {}})
				}, 390, 360, testkit.WithReduceMotion(true))
				h.SetLocale(tc.locale)
				for i, draft := range []string{"first\nsecond", strings.Repeat("notes ", 100)} {
					st.ReplaceDraft(draft)
					h.Frame()
					h.Frame()
					send, expand := h.MustFind(tc.send), h.MustFind(tc.expand)
					var initial ui.Rect
					for _, label := range tc.hints {
						hint.Set(label)
						h.Frame()
						box := h.MustFind(label)
						if initial.Empty() {
							initial = box
						}
						typ := app.Tokens().Typography
						needed := ctx.ShapeText(label, s.Of(s.Font(typ.UIFont), s.FontSize(typ.Micro)), 0).Width
						if box.W < needed || box != initial || box.X+box.W > card.Bounds().X+card.Bounds().W-4 ||
							i == 0 && box.Center().X != send.Center().X || i == 1 && box.X+box.W > expand.X+expand.W ||
							!box.Intersect(expand).Empty() || send != h.MustFind(tc.send) {
							t.Fatalf("%q needs %g, got %v in %v above %v beside %v", label, needed, box, card.Bounds(), send, expand)
						}
						h.ClickAt(box.Center())
						if caret, ok := h.TextCaret(); !ok || caret.X+caret.W > box.X {
							t.Fatalf("%q at %v overlaps the line ending at %v", label, box, caret)
						}
					}
				}
			})
		}
	}
}

func TestSendHintDraftSlotFirstFrame(t *testing.T) {
	for _, lo := range []int{1, 2} {
		t.Run(fmt.Sprint(lo), func(t *testing.T) {
			st := composer.NewState()
			t.Cleanup(st.Close)
			h := testkit.NewToolbar(t, 438, 360, false, func() {
				composer.Composer(st, composer.Options{MinLines: lo, SendHint: prop.Str("Decline"), OnSubmit: func(composer.SubmitEvent) {}})
			})
			h.Frame()
			want := h.MustFind("Expand composer")
			st.SelectDraftSlot(1)
			for range 2 {
				h.Frame()
				if got := h.MustFind("Expand composer"); got != want {
					t.Fatalf("expand moved on slot change: %v → %v", want, got)
				}
			}
		})
	}
}

func TestSendHintSingleLineGap(t *testing.T) {
	for _, disable := range []bool{false, true} {
		st := composer.NewState()
		t.Cleanup(st.Close)
		st.SelectDraftSlot(1)
		st.ReplaceDraft("abc\ndef")
		h := testkit.NewToolbar(t, 438, 360, false, func() {
			composer.Composer(st, composer.Options{MinLines: 1, MaxLines: 1, DisableExpand: disable, SendHint: prop.Str("Decline"), OnSubmit: func(composer.SubmitEvent) {}})
		})
		h.Frame()
		name := "Expand composer"
		if disable {
			name = "Draft box 2/2"
		}
		if badge, hint := h.MustFind(name), h.MustFind("Decline"); badge.X+badge.W >= hint.X {
			t.Errorf("%s %v touches hint %v", name, badge, hint)
		}
	}
}

func TestComposerToolbarWrapping(t *testing.T) {
	type scenario struct {
		width, pins, attachments                 int
		hint, voice, collapsed, menu, host, plan bool
	}
	rng := rand.New(rand.NewPCG(75, 35))
	coin := func() bool { return rng.IntN(2) == 1 }
	for _, size := range []float32{theme.BaseSizeMin, 14, theme.BaseSizeMax} {
		for _, lo := range []int{1, 2} {
			cases := []scenario{
				{width: 390, hint: true},
				{width: 320, pins: 2, hint: true, voice: true, attachments: 1, menu: true},
				{width: 320, pins: 1, hint: true, voice: true, menu: true, collapsed: true, attachments: 1},
				{width: 345, pins: 2, hint: true, voice: true, menu: true, collapsed: true, attachments: 12},
				{width: 360, pins: 2, voice: true, menu: true},
				{width: 421, pins: 1, menu: true},
				{width: 438, pins: 1, voice: true, menu: true, plan: true},
				{width: 450, pins: 1, voice: true, menu: true},
				{width: 450, pins: 1, voice: true, menu: true, hint: true, host: true},
				{width: 480, pins: 1, voice: true, menu: true},
			}
			for _, width := range []int{320, 421, 1100, 320 + rng.IntN(781), 320 + rng.IntN(781)} {
				cases = append(cases, scenario{width: width, pins: rng.IntN(3), hint: coin(), voice: coin(), attachments: rng.IntN(2), menu: coin()})
			}
			for _, tc := range cases {
				t.Run(fmt.Sprintf("%g/%d/%d", size, lo, tc.width), func(t *testing.T) {
					st := composer.NewState()
					t.Cleanup(st.Close)
					actions := []composer.ToolbarAction{
						{ID: "web", Label: "Web", Icon: icons.Globe(), Pinnable: true},
						{ID: "pin", Label: "Pin", Icon: icons.Layers(), Pinnable: true},
					}
					for _, a := range actions[:tc.pins] {
						st.PinAction(a.ID)
					}
					st.PlanMode = tc.plan
					st.SetDockCollapsed(tc.collapsed)
					for range tc.attachments {
						st.AddPastedSnippet("text")
					}
					if lo == 1 {
						st.SetSendMode(composer.SendMode(rng.IntN(3)))
					}
					model := toolbarModel()
					o := composer.Options{
						MinLines: lo, Status: func() composer.Status { return composer.StatusStreaming },
						Voice:    composer.VoiceOptions{Enabled: tc.voice, OnStart: func() {}},
						OnSubmit: func(composer.SubmitEvent) {}, OnStop: func() {},
						Toolbar: composer.ToolbarOptions{
							Actions:   actionsVal(actions),
							Execution: modelpicker.Options{ModelID: prop.Str(model.ID), Models: testkit.Fixed([]modelpicker.Model{model}), Effort: prop.Str("high")},
							Context:   composer.ContextOptions{State: sampleComposerContextState()},
						},
					}
					if !tc.menu {
						o.SendModeVisibility = composer.SendModeHidden
					}
					if tc.hint {
						o.SendHint = prop.Str("Decline")
					}
					var card, host ui.Element
					if tc.host {
						o.TrailingToolbar = func() {
							host = ui.Row().Style(s.MinWidth(0)).Children(func() { ui.Text("Extra").Style(s.Width(40), s.SingleLine(true)) })
						}
					}
					h := testkit.NewDeferred(t, func() {
						theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: size}}))
						card = composer.Composer(st, o)
					}, float32(tc.width), 360, testkit.WithReduceMotion(true))
					h.MustFocus("Message composer")
					h.Frame()
					first := h.MustFind("Message composer")
					for n := 1; n <= tc.width; n++ {
						h.Type("a ")
						h.Frame()
						editor := h.MustFind("Message composer")
						bounds := toolbarTargets(t, h, card.Bounds(), host, tc.hint)
						for range 3 {
							h.Frame()
							if next := h.MustFind("Message composer"); next != editor || !slices.Equal(bounds, toolbarTargets(t, h, card.Bounds(), host, tc.hint)) {
								t.Fatalf("%+v after %d words: layout changed, editor %v → %v", tc, n, editor, next)
							}
						}
						if editor.H > first.H {
							return
						}
					}
					t.Fatal("text never wrapped past minimum height")
				})
			}
		}
	}
}

func toolbarTargets(t *testing.T, h *testkit.Harness, card ui.Rect, host ui.Element, hint bool) []ui.Rect {
	t.Helper()
	var boxes []ui.Rect
	if host.Valid() {
		if host.Bounds().W < 40 {
			t.Fatalf("host squeezed: %v", host.Bounds())
		}
		boxes = append(boxes, host.Bounds())
	}
	if hint {
		box := h.MustFind("Decline")
		if caret, ok := h.TextCaret(); !ok || caret.X+caret.W > box.X {
			t.Fatalf("caret %v conflicts with hint %v", caret, box)
		}
		boxes = append(boxes, box)
	}
	for _, n := range h.AccessAll() {
		if n.Bounds.Empty() || n.Role != ui.RoleButton && n.Role != ui.RoleMenuButton {
			continue
		}
		for _, p := range boxes {
			if !p.Intersect(n.Bounds).Empty() {
				t.Fatalf("%s %v overlaps %v", n.Name, n.Bounds, p)
			}
		}
		if n.Bounds.X < card.X || n.Bounds.X+n.Bounds.W > card.X+card.W {
			t.Fatalf("%s %v outside %v", n.Name, n.Bounds, card)
		}
		boxes = append(boxes, n.Bounds)
	}
	return boxes
}

func TestComposerExhaustedToolbar(t *testing.T) {
	var narrowGap float32
	for _, width := range []float32{170, 220, 300} {
		st := composer.NewState()
		t.Cleanup(st.Close)
		model := toolbarModel()
		var card ui.Element
		h := testkit.NewDeferred(t, func() {
			card = composer.Composer(st, composer.Options{
				UsageBorder: composer.UsageBorderOptions{Enabled: true},
				Toolbar: composer.ToolbarOptions{
					Execution: modelpicker.Options{ModelID: prop.Str(model.ID), Models: testkit.Fixed([]modelpicker.Model{model}), Effort: prop.Str("high")},
					Context:   composer.ContextOptions{State: sampleComposerContextState()},
				},
				OnSubmit: func(composer.SubmitEvent) {},
			})
		}, width, 360, testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(3)
		label, send := h.MustFind("0%"), h.MustFind("Send")
		gap := h.MustFind("Context capacity 64%").X - label.X - label.W
		if width == 170 {
			narrowGap = gap
		} else if gap <= narrowGap {
			t.Errorf("quota gap did not tighten on narrow toolbar, %g vs %g at %g", narrowGap, gap, width)
		}
		if label.Empty() || send.X+send.W > card.Bounds().X+card.Bounds().W {
			t.Errorf("width %g quota %v, send %v outside %v", width, label, send, card.Bounds())
		}
		for _, r := range toolbarTargets(t, h, card.Bounds(), ui.Element{}, false) {
			if !label.Intersect(r).Empty() {
				t.Errorf("quota %v overlaps control %v", label, r)
			}
		}
	}
}
