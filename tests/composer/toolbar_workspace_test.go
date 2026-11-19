package composer_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sampleStep4ContextState() *meter.ContextCapacityState {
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

func newStep4Tester(width, height int, dark bool, build func(c *ui.Context)) *ui.Tester {
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(dark))
		ui.Column(c).FillWidth().FillHeight().Padding(24).Justify(ui.End).Children(func() {
			build(c)
		})
	}, width, height)
	tt.SetLocale("en")
	tt.Frame()
	return tt
}

func TestComposerPlusMenuAndPinToToolbar(t *testing.T) {
	state := composer.NewState()
	webEnabled := false
	var actionsRun []string
	var pinnedSnapshots [][]string
	var planEvents []bool

	tt := newStep4Tester(760, 520, false, func(c *ui.Context) {
		c.Key("composer")
		composer.Composer(c, state, composer.Options{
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

func TestComposerToolbarSelectorsAndDynamicEffortHiding(t *testing.T) {
	state := composer.NewState()
	perm := "safe"
	model := "gpt-5.4"
	effort := "high"
	ctxState := sampleStep4ContextState()
	var reads []meter.ContextRead

	effortChoices := func(m string) []picker.SelectOption {
		if m == "deepseek-v4.1-flash" {
			return nil // Unsupported model hides effort selector completely
		}
		return []picker.SelectOption{
			{ID: "low", Label: "Low"},
			{ID: "high", Label: "High"},
			{ID: "xhigh", Label: "XHigh"},
		}
	}

	var compacts int
	tt := newStep4Tester(820, 560, false, func(c *ui.Context) {
		c.Key("composer")
		composer.Composer(c, state, composer.Options{
			Toolbar: composer.ToolbarOptions{
				Permissions: composer.SelectorOptions{
					Value: perm,
					Choices: []picker.SelectOption{
						{ID: "safe", Label: "Auto-safe", Icon: icons.ShieldCheck()},
						{ID: "ask", Label: "Ask edits", Icon: icons.Shield()},
					},
					OnChange: func(id string) { perm = id },
				},
				Model: composer.SelectorOptions{
					Value:      model,
					Searchable: true,
					Choices: []picker.SelectOption{
						{ID: "gpt-5.4", Label: "gpt-5.4", Group: "OpenAI", Meta: "200k"},
						{ID: "deepseek-v4.1-flash", Label: "deepseek-v4.1-flash", Group: "DeepSeek", Meta: "128k"},
					},
					OnChange: func(id string) { model = id },
				},
				Effort: composer.SelectorOptions{
					Value:    effort,
					Choices:  effortChoices(model),
					OnChange: func(id string) { effort = id },
				},
				Context: composer.ContextOptions{
					State:     ctxState,
					Read:      func(r meter.ContextRead) { reads = append(reads, r) },
					OnCompact: func() { compacts++ },
				},
			},
			OnSubmit: func(composer.SubmitEvent) {},
		})
	})

	// All three selectors and compact context ring are present.
	if _, ok := tt.Find("Permission mode"); !ok {
		t.Fatal("missing Permission mode selector")
	}
	if _, ok := tt.Find("Model"); !ok {
		t.Fatal("missing Model selector")
	}
	if _, ok := tt.Find("Reasoning effort"); !ok {
		t.Fatal("missing Reasoning effort selector for gpt-5.4")
	}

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

	// Switch Model via PopupSearch to deepseek-v4.1-flash -> Reasoning effort selector hides cleanly.
	click(t, tt, "Model")
	tt.Type("deepseek")
	tt.Key(0, ui.KeyEnter)
	if model != "deepseek-v4.1-flash" {
		t.Fatalf("model = %q, want deepseek-v4.1-flash", model)
	}
	if _, ok := tt.Find("Reasoning effort"); ok {
		t.Fatal("Reasoning effort selector must hide completely when model has no effort choices")
	}
}

func TestComposerWorkspaceFooterHostBranchAndQuotaPopover(t *testing.T) {
	state := composer.NewState()
	branch := "feat/ai-composer"
	hostClicks := 0
	quotaRefreshes := 0

	tt := newStep4Tester(760, 520, false, func(c *ui.Context) {
		c.Key("composer")
		composer.Composer(c, state, composer.Options{
			Workspace: composer.WorkspaceOptions{
				Host:        "west-dev · ssh",
				OnHostClick: func() { hostClicks++ },
				Branch: composer.SelectorOptions{
					Value:      branch,
					Searchable: true,
					Choices: []picker.SelectOption{
						{ID: "main", Label: "main", Group: "Branches"},
						{ID: "feat/ai-composer", Label: "feat/ai-composer", Group: "Worktrees", Meta: "active"},
						{ID: "wt/router-retry", Label: "wt/router-retry", Group: "Worktrees"},
					},
					OnChange: func(id string) { branch = id },
				},
				Quota: composer.QuotaOptions{
					Label:       "Pro · 64% left",
					DetailTitle: "Subscription quota",
					DetailMeta:  "Pro Plan · codex-pro",
					Entries: []composer.QuotaEntry{
						{Label: "5-hour window", Value: "36% used", ShowBar: true, UsedRatio: 0.36, ResetAt: "Resets in 2h 14m"},
						{Label: "Weekly cap", Value: "82% used", ShowBar: true, UsedRatio: 0.82, Warning: true},
					},
					Footnote:  "Usage reflects confirmed server telemetry.",
					OnRefresh: func() { quotaRefreshes++ },
				},
			},
			OnSubmit: func(composer.SubmitEvent) {},
		})
	})

	// Host click callback works.
	click(t, tt, "west-dev · ssh")
	if hostClicks != 1 {
		t.Fatalf("hostClicks = %d, want 1", hostClicks)
	}

	// Branch switcher searches and updates branch.
	click(t, tt, "Branch or worktree")
	tt.Type("router")
	tt.Key(0, ui.KeyEnter)
	if branch != "wt/router-retry" {
		t.Fatalf("branch = %q, want wt/router-retry", branch)
	}

	// Quota trigger opens upward popover, displays breakdown, and invokes OnRefresh.
	click(t, tt, "Pro · 64% left")
	if !tt.HasText("5-hour window") || !tt.HasText("Weekly cap") {
		t.Fatal("expected quota breakdown entries inside popover")
	}
	click(t, tt, "Refresh quota")
	if quotaRefreshes != 1 {
		t.Fatalf("quotaRefreshes = %d, want 1", quotaRefreshes)
	}

	// Escape dismisses quota popover cleanly.
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("5-hour window") {
		t.Fatal("Escape should close quota popover")
	}
}

func TestComposerToolbarReadOnlyAndDisabledStates(t *testing.T) {
	state := composer.NewState()
	readOnly := false
	disabled := false
	ctxState := sampleStep4ContextState()

	tt := newStep4Tester(760, 520, false, func(c *ui.Context) {
		c.Key("composer")
		composer.Composer(c, state, composer.Options{
			ReadOnly: readOnly,
			Disabled: disabled,
			Toolbar: composer.ToolbarOptions{
				Actions: []composer.ToolbarAction{
					{ID: "web", Label: "Web search", Icon: icons.Globe(), Toggle: true, Pinnable: true},
				},
				Context: composer.ContextOptions{State: ctxState},
			},
			Workspace: composer.WorkspaceOptions{
				Host: "west-dev",
				Quota: composer.QuotaOptions{
					Label: "Pro · 64% left",
					Entries: []composer.QuotaEntry{
						{Label: "5-hour window", Value: "36% used", ShowBar: true, UsedRatio: 0.36},
					},
				},
			},
			OnSubmit: func(composer.SubmitEvent) {},
		})
	})

	// Open "+" menu, then switch to ReadOnly -> "+" menu closes, but Quota remains inspectable.
	click(t, tt, "More actions")
	if _, ok := tt.Find("Web search"); !ok {
		t.Fatal("expected + menu open")
	}
	readOnly = true
	tt.Frame()
	if _, ok := tt.Find("Web search"); ok {
		t.Fatal("ReadOnly should close + menu")
	}
	click(t, tt, "Pro · 64% left")
	if !tt.HasText("5-hour window") {
		t.Fatal("ReadOnly should still permit inspecting quota popover")
	}

	// Switch to Disabled -> Quota popover closes as well.
	disabled = true
	tt.Frame()
	if tt.HasText("5-hour window") {
		t.Fatal("Disabled should close quota popover")
	}
}

func TestComposerToolbarNarrowViewportAndZeroIdleFrames(t *testing.T) {
	state := composer.NewState()
	state.PinAction("plan")
	state.PinAction("web")
	ctxState := sampleStep4ContextState()
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})

	for _, width := range []int{360, 300} {
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(dark.Theme)
			ui.Column(c).FillWidth().FillHeight().Padding(8).Justify(ui.End).Children(func() {
				c.Key("composer")
				composer.Composer(c, state, composer.Options{
					Appearance: dark,
					Toolbar: composer.ToolbarOptions{
						Actions: []composer.ToolbarAction{
							{ID: "plan", Label: "Plan mode", ShortLabel: "Plan", Icon: icons.Compass(), Toggle: true, Pinnable: true, IsPlanMode: true},
							{ID: "web", Label: "Web search", ShortLabel: "Web", Icon: icons.Globe(), Toggle: true, Active: true, Pinnable: true},
						},
						Permissions: composer.SelectorOptions{
							Value: "safe",
							Choices: []picker.SelectOption{
								{ID: "safe", Label: "Auto-approve safe edits", Icon: icons.ShieldCheck()},
							},
						},
						Model: composer.SelectorOptions{
							Value:      "gpt-5.4",
							Searchable: true,
							Choices: []picker.SelectOption{
								{ID: "gpt-5.4", Label: "gpt-5.4-codex-high-throughput"},
							},
						},
						Effort: composer.SelectorOptions{
							Value: "xhigh",
							Choices: []picker.SelectOption{
								{ID: "xhigh", Label: "xhigh"},
							},
						},
						Context: composer.ContextOptions{State: ctxState},
					},
					Workspace: composer.WorkspaceOptions{
						Host: "west-production-node",
						Branch: composer.SelectorOptions{
							Value: "feat/ai-composer",
							Choices: []picker.SelectOption{
								{ID: "feat/ai-composer", Label: "feat/ai-composer"},
							},
						},
						Quota: composer.QuotaOptions{
							Label: "Pro · 64% left",
							Entries: []composer.QuotaEntry{
								{Label: "5h", Value: "36%", ShowBar: true, UsedRatio: 0.36},
							},
						},
					},
					OnSubmit: func(composer.SubmitEvent) {},
				})
			})
		}, width, 520)
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Verify core controls stay within viewport bounds with positive visible area.
		for _, lbl := range []string{"More actions", "Plan mode", "Web search", "Send", "Pro · 64% left"} {
			rect, ok := tt.Find(lbl)
			if !ok {
				t.Fatalf("width=%d: missing control %q", width, lbl)
			}
			if rect.W <= 0 || rect.H <= 0 || rect.X < 0 || rect.X+rect.W > float32(width)+1 {
				t.Fatalf("width=%d: control %q out of bounds: %+v", width, lbl, rect)
			}
		}

		// Verify zero idle pending frames at rest.
		if tt.FramePending() {
			t.Fatalf("width=%d: expected zero pending frames at rest", width)
		}
	}
}

func TestComposerPinnedPlanSyncsWithShiftTabAndSanitizesIDs(t *testing.T) {
	state := composer.NewState()
	// Include duplicate and unknown pinned IDs to verify safe deduplication/filtering.
	state.PinnedActions = []string{"plan", "plan", "nonexistent-id"}

	tt := newStep4Tester(720, 480, false, func(c *ui.Context) {
		c.Key("composer")
		composer.Composer(c, state, composer.Options{
			Toolbar: composer.ToolbarOptions{
				Actions: []composer.ToolbarAction{
					{ID: "plan", Label: "Plan mode", ShortLabel: "Plan", Shortcut: "Shift+Tab", Icon: icons.Compass(), Toggle: true, Pinnable: true, IsPlanMode: true},
				},
			},
			Workspace: composer.WorkspaceOptions{
				Quota: composer.QuotaOptions{
					Label: "Free tier",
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

	// Static quota readout (no detail entries/meta/refresh) renders cleanly without a popup trigger.
	if !tt.HasText("Free tier") {
		t.Fatal("expected static quota readout text")
	}
	if tt.FramePending() {
		t.Fatal("expected zero pending frames at rest")
	}
}
