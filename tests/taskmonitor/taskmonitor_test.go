package taskmonitor_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/taskmonitor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sampleTasks() []taskmonitor.Task {
	return []taskmonitor.Task{
		{
			ID:         "done-1",
			Title:      "Format workspace",
			Kind:       taskmonitor.TaskCommand,
			Status:     taskmonitor.TaskCompleted,
			Elapsed:    "1.2s",
			Summary:    "exit 0",
			CanOpen:    true,
			CanDismiss: true,
		},
		{
			ID:      "run-1",
			Title:   "go test ./tests/...",
			Kind:    taskmonitor.TaskBuild,
			Status:  taskmonitor.TaskRunning,
			Elapsed: "12.4s",
			Summary: "14/18 packages",
			CanOpen: true,
			CanStop: true,
		},
		{
			ID:      "wait-1",
			Title:   "Deploy staging preview",
			Kind:    taskmonitor.TaskSchedule,
			Status:  taskmonitor.TaskWaiting,
			Elapsed: "4.0s",
			Summary: "Awaiting confirmation",
			CanOpen: true,
			CanStop: true,
		},
		{
			ID:         "fail-1",
			Title:      "Static lint sweep",
			Kind:       taskmonitor.TaskCommand,
			Status:     taskmonitor.TaskFailed,
			Elapsed:    "8.7s",
			Summary:    "exit 1 · 2 findings",
			CanOpen:    true,
			CanDismiss: true,
		},
		{
			ID:         "cancel-1",
			Title:      "Nightly index sync",
			Kind:       taskmonitor.TaskSchedule,
			Status:     taskmonitor.TaskCanceled,
			Elapsed:    "0.8s",
			Summary:    "Canceled by host",
			CanDismiss: true,
		},
	}
}

func TestPopoverTriggerHideWhenEmptyAndToggle(t *testing.T) {
	var state taskmonitor.State
	tasks := []taskmonitor.Task{}
	hideWhenEmpty := true

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Children(func() {
			ui.Box(c).Grow(1)
			ui.Row(c).FillWidth().Children(func() {
				ui.Box(c).Grow(1)
				c.Key("tm-popover")
				taskmonitor.Popover(c, &state, taskmonitor.Options{
					Tasks:         tasks,
					HideWhenEmpty: hideWhenEmpty,
					ReduceMotion:  true,
				})
			})
		})
	}, 640, 480)
	tt.SetLocale("en")

	// Hidden when empty and HideWhenEmpty is true.
	if _, ok := tt.AccessByRole(ui.RoleButton, "Background tasks"); ok {
		t.Fatal("trigger should not render when empty and HideWhenEmpty is true")
	}

	// Visible when HideWhenEmpty is false even with zero tasks.
	hideWhenEmpty = false
	tt.Frame()
	trigger, ok := tt.AccessByRole(ui.RoleButton, "Background tasks")
	if !ok {
		t.Fatal("trigger should render when HideWhenEmpty is false")
	}
	if trigger.Bounds.H < 24 || trigger.Bounds.H > 28 {
		t.Fatalf("trigger height = %.1f, want 24..28 DIP", trigger.Bounds.H)
	}

	// Populate tasks: 1 running task shows count "1".
	tasks = sampleTasks()
	tt.Frame()
	if !tt.HasText("1") {
		t.Fatal("trigger should display running count 1")
	}

	// Click opens popover; task rows appear in priority order.
	if err := tt.Click("Background tasks"); err != nil {
		t.Fatal(err)
	}
	if !state.Open {
		t.Fatal("clicking trigger should open popover")
	}
	if !tt.HasText("go test ./tests/...") || !tt.HasText("Static lint sweep") {
		t.Fatal("open popover should render task titles")
	}

	// State.Close() closes the popover.
	state.Close()
	tt.Frame()
	if state.Open || tt.HasText("go test ./tests/...") {
		t.Fatal("State.Close() should dismiss popover and stop building rows")
	}

	// Re-open and dismiss via close button.
	if err := tt.Click("Background tasks"); err != nil {
		t.Fatal(err)
	}
	if !state.Open {
		t.Fatal("popover should re-open")
	}
	if err := tt.Click("Close background tasks"); err != nil {
		t.Fatal(err)
	}
	if state.Open {
		t.Fatal("close button should dismiss popover")
	}
}

func TestShortPopoverUsesResolvedSideForCompactAndScrollableLists(t *testing.T) {
	const width, height = 320, 236
	const inset, gap = 12, 6
	var state taskmonitor.State
	var tasks []taskmonitor.Task
	y := float32(126)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Absolute().Top(y).Right(16).Children(func() {
			taskmonitor.Popover(c, &state, taskmonitor.Options{Tasks: tasks, Title: "Jobs", ReduceMotion: true})
		})
	}, width, height)
	// Open before changing layout so the same popover must rebudget if its
	// trigger moves, even when its contents already fit on the old side.
	if err := tt.Click("Jobs"); err != nil {
		t.Fatal(err)
	}

	checkPlacement := func(t *testing.T, below bool) ui.Rect {
		t.Helper()
		popup, ok := tt.AccessByRole(ui.RolePopup, "Jobs")
		anchor, anchorOK := tt.AccessByRole(ui.RoleButton, "Jobs")
		if !ok || !anchorOK {
			t.Fatal("missing popup or trigger")
		}
		a, p := anchor.Bounds, popup.Bounds
		if p.Y < inset || p.Y+p.H > height-inset || p.H <= 0 {
			t.Fatalf("popup outside usable viewport: %+v", p)
		}
		if below && p.Y != a.Y+a.H+gap {
			t.Fatalf("popup did not open below: popup=%+v trigger=%+v", p, a)
		}
		if !below && p.Y+p.H != a.Y-gap {
			t.Fatalf("popup did not open above: popup=%+v trigger=%+v", p, a)
		}
		return p
	}

	for _, tc := range []struct {
		name  string
		y     float32
		below bool
	}{
		{"Above", 126, false},
		{"Below", 84, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			y = tc.y
			tasks = nil
			tt.Frame()
			checkPlacement(t, tc.below)

			tasks = sampleTasks()
			tt.Frame()
			p := checkPlacement(t, tc.below)
			list, ok := tt.AccessByRole(ui.RoleList, "Jobs")
			if !ok {
				t.Fatal("missing task list")
			}
			before, ok := tt.Find(tasks[1].Title)
			if !ok || before.Y < p.Y || before.Y+before.H > p.Y+p.H {
				t.Fatalf("first task outside the popup: %+v", before)
			}
			tt.Scroll(list.Bounds.X+20, before.Y+5, 0, 90)
			after, ok := tt.Find(tasks[1].Title)
			if !ok || after.Y >= before.Y {
				t.Fatalf("task list did not scroll: before=%+v after=%+v", before, after)
			}
			checkPlacement(t, tc.below)
		})
	}
}

func TestTaskPopoverRetiresWithHiddenRoute(t *testing.T) {
	var state taskmonitor.State
	hidden := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Hidden(hidden).Children(func() {
			taskmonitor.Popover(c, &state, taskmonitor.Options{
				Title: "Tasks", ReduceMotion: true,
				Tasks: []taskmonitor.Task{
					{Title: "Anonymous"}, {ID: "task-0", Title: "Named"}, {ID: "task-0", Title: "Same ID"},
				},
			})
		})
	}, 560, 480)
	if err := tt.Click("Tasks"); err != nil {
		t.Fatal(err)
	}
	if !state.Open || !tt.HasText("Anonymous") || !tt.HasText("Named") || !tt.HasText("Same ID") {
		t.Fatal("missing anonymous or named task rows")
	}
	hidden = true
	tt.Frame()
	hidden = false
	tt.Frame()
	if state.Open || tt.HasText("Named") {
		t.Fatal("returning to a retained route reopened the task list")
	}
}

func TestTaskPopoverDisabledDuringAction(t *testing.T) {
	for _, action := range []string{"Stop task: Build", "Clear finished"} {
		t.Run(action, func(t *testing.T) {
			var state taskmonitor.State
			disabled, calls := false, 0
			tt := ui.NewTester(func(c *ui.Context) {
				parent := ui.Column(c).Fill()
				parent.Children(func() {
					taskmonitor.Popover(c, &state, taskmonitor.Options{
						Title: "Tasks", ReduceMotion: true,
						Tasks: []taskmonitor.Task{
							{ID: "build", Title: "Build", CanStop: true},
							{ID: "check", Title: "Check", Status: taskmonitor.TaskCompleted},
						},
						OnStop:          func(string) { calls++ },
						OnClearFinished: func() { calls++ },
					})
				})
				parent.Disabled(disabled)
			}, 600, 450)
			tt.SetLocale("en")
			if err := tt.Click("Tasks"); err != nil {
				t.Fatal(err)
			}
			row, ok := tt.AccessByRole(ui.RoleListItem, "Build, Command, Running")
			if !ok {
				t.Fatal("missing running task")
			}
			tt.Move(row.Bounds.X+20, row.Bounds.Y+row.Bounds.H/2)
			target, ok := tt.Find(action)
			if !ok {
				t.Fatalf("missing action %q", action)
			}
			x, y := target.X+target.W/2, target.Y+target.H/2
			tt.Press(x, y)
			disabled = true
			tt.Release(x, y)
			tt.Frame()
			if calls != 0 || state.Open {
				t.Fatalf("action on a disabled owner made %d calls, open=%t", calls, state.Open)
			}
		})
	}
}

func TestPopoverStatusPriorityAndCallbacks(t *testing.T) {
	var state taskmonitor.State
	state.Open = true

	var opened, stopped, dismissed string
	var cleared, expandedAll int

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Children(func() {
			ui.Box(c).Grow(1)
			ui.Row(c).FillWidth().Children(func() {
				ui.Box(c).Grow(1)
				c.Key("tm-popover")
				taskmonitor.Popover(c, &state, taskmonitor.Options{
					Tasks:           sampleTasks(),
					ReduceMotion:    true,
					OnOpen:          func(id string) { opened = id },
					OnStop:          func(id string) { stopped = id },
					OnDismiss:       func(id string) { dismissed = id },
					OnClearFinished: func() { cleared++ },
					OnExpandAll:     func() { expandedAll++ },
				})
			})
		})
	}, 720, 560)
	tt.SetLocale("en")

	// Priority ordering: running row should appear above waiting, failed, and completed rows.
	runRow, okRun := tt.AccessByRole(ui.RoleListItem, "go test ./tests/..., Build, Running")
	waitRow, okWait := tt.AccessByRole(ui.RoleListItem, "Deploy staging preview, Schedule, Waiting")
	failRow, okFail := tt.AccessByRole(ui.RoleListItem, "Static lint sweep, Command, Failed")
	doneRow, okDone := tt.AccessByRole(ui.RoleListItem, "Format workspace, Command, Completed")
	if !okRun || !okWait || !okFail || !okDone {
		t.Fatalf("missing expected accessible rows: run=%v wait=%v fail=%v done=%v", okRun, okWait, okFail, okDone)
	}
	if !(runRow.Bounds.Y < waitRow.Bounds.Y && waitRow.Bounds.Y < failRow.Bounds.Y && failRow.Bounds.Y < doneRow.Bounds.Y) {
		t.Fatalf("unexpected row order Y: run=%.1f wait=%.1f fail=%.1f done=%.1f",
			runRow.Bounds.Y, waitRow.Bounds.Y, failRow.Bounds.Y, doneRow.Bounds.Y)
	}

	// Hover running row to reveal Open and Stop actions.
	tt.Move(runRow.Bounds.X+20, runRow.Bounds.Y+runRow.Bounds.H/2)
	if err := tt.Click("View output: go test ./tests/..."); err != nil {
		t.Fatal(err)
	}
	if opened != "run-1" {
		t.Fatalf("OnOpen got %q, want %q", opened, "run-1")
	}

	tt.Move(runRow.Bounds.X+20, runRow.Bounds.Y+runRow.Bounds.H/2)
	if err := tt.Click("Stop task: go test ./tests/..."); err != nil {
		t.Fatal(err)
	}
	if stopped != "run-1" {
		t.Fatalf("OnStop got %q, want %q", stopped, "run-1")
	}

	// Hover failed row to reveal Dismiss action.
	tt.Move(failRow.Bounds.X+20, failRow.Bounds.Y+failRow.Bounds.H/2)
	if err := tt.Click("Dismiss task: Static lint sweep"); err != nil {
		t.Fatal(err)
	}
	if dismissed != "fail-1" {
		t.Fatalf("OnDismiss got %q, want %q", dismissed, "fail-1")
	}

	// Clear finished footer button.
	if err := tt.Click("Clear finished"); err != nil {
		t.Fatal(err)
	}
	if cleared != 1 {
		t.Fatalf("OnClearFinished calls = %d, want 1", cleared)
	}

	// Expand all header button closes popover and triggers callback.
	if err := tt.Click("View all in sidebar"); err != nil {
		t.Fatal(err)
	}
	if expandedAll != 1 || state.Open {
		t.Fatalf("OnExpandAll calls = %d, Open = %v; want 1, false", expandedAll, state.Open)
	}
}

func TestPanelDefaultExpandedCollapseAndFlatVariants(t *testing.T) {
	var cardState, flatState taskmonitor.State
	flatState.SetExpanded(false)

	var cleared int
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
			c.Key("framed-panel")
			taskmonitor.Panel(c, &cardState, taskmonitor.Options{
				Title:           "Active jobs",
				Tasks:           sampleTasks(),
				ReduceMotion:    true,
				OnClearFinished: func() { cleared++ },
			})
			c.Key("flat-panel")
			taskmonitor.Panel(c, &flatState, taskmonitor.Options{
				Title:        "Inspector tasks",
				Tasks:        sampleTasks()[:2],
				Flat:         true,
				ReduceMotion: true,
			})
		})
	}, 420, 680)
	tt.SetLocale("en")

	if !cardState.Expanded {
		t.Fatal("zero-value State should default Panel Expanded to true")
	}
	if flatState.Expanded {
		t.Fatal("SetExpanded(false) should start Panel collapsed")
	}
	if !tt.HasText("go test ./tests/...") {
		t.Fatal("expanded panel should display task rows")
	}

	// Clicking disclosure collapses the framed panel.
	if err := tt.Click("Active jobs"); err != nil {
		t.Fatal(err)
	}
	if cardState.Expanded {
		t.Fatal("clicking panel header should collapse it")
	}

	// Clicking flat panel disclosure expands it.
	if err := tt.Click("Inspector tasks"); err != nil {
		t.Fatal(err)
	}
	if !flatState.Expanded {
		t.Fatal("clicking collapsed flat panel header should expand it")
	}
}

func TestNarrowAndAppearancesRenderCleanly(t *testing.T) {
	for _, opts := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack, PanelMaterial: theme.PanelTranslucent},
		{Mode: theme.AppearanceBlack, HighContrast: true, PanelMaterial: theme.PanelTranslucent},
	} {
		t.Run(fmt.Sprintf("%s/contrast=%t", opts.Mode, opts.HighContrast), func(t *testing.T) {
			app := theme.NewAppearance(opts)
			var popState, panelState taskmonitor.State
			popState.Open = true
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Background(ui.Hex("#ffffff")).Padding(12).Gap(12).Children(func() {
					c.Key("panel")
					taskmonitor.Panel(c, &panelState, taskmonitor.Options{
						Title: "Inspector", Tasks: sampleTasks(), Flat: true, ReduceMotion: true,
					})
					ui.Box(c).Grow(1)
					ui.Row(c).FillWidth().Children(func() {
						ui.Box(c).Grow(1)
						c.Key("pop")
						taskmonitor.Popover(c, &popState, taskmonitor.Options{
							Tasks: sampleTasks(), ReduceMotion: true,
						})
					})
				})
			}, 360, 640)
			tt.SetLocale("zh-Hans")
			list, ok := tt.AccessByRole(ui.RoleList, "后台任务")
			if !ok || !tt.HasText("后台任务") {
				t.Fatal("missing localized popover heading or accessible list")
			}
			want := app.Tokens().Surface.Overlay
			got := tt.Image().RGBAAt(int(list.Bounds.X)+1, int(list.Bounds.Y)+12)
			if got.R != want.R || got.G != want.G || got.B != want.B || got.A != 255 {
				t.Fatalf("popover face over a white backdrop = %v, want opaque %v", got, want)
			}
		})
	}
}

func TestUnmountClosesReplacementStateAtStableKey(t *testing.T) {
	first := taskmonitor.State{Open: true}
	next := taskmonitor.State{Open: true}
	owner := &first
	mounted := true
	var triggerID uint64
	tt := ui.NewTester(func(c *ui.Context) {
		if mounted {
			triggerID = taskmonitor.Popover(c.Key("trigger"), owner, taskmonitor.Options{ReduceMotion: true}).ID()
		}
	}, 640, 480)
	firstID := triggerID
	owner = &next
	tt.Frame()
	if firstID == 0 || triggerID != firstID || !next.Open {
		t.Fatal("replacement did not mount open at the original trigger identity")
	}
	if first.Open {
		t.Error("the replaced owner stayed open")
	}
	mounted = false
	tt.Frame()
	if next.Open {
		t.Fatal("the replacement owner stayed open after unmount")
	}
}

func TestDelayedExitCloserCannotCloseRemountedState(t *testing.T) {
	state := taskmonitor.State{Open: true}
	key := "old"
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c.Key(key)).Transition(ui.ElementTransition{
			ExitDuration: 130 * time.Millisecond, Exit: &ui.Motion{Opacity: 0},
		}).Children(func() {
			taskmonitor.Popover(c, &state, taskmonitor.Options{ReduceMotion: true})
		})
	}, 640, 480)
	key = "new"
	tt.Frame()
	if !state.Open {
		t.Fatal("the previous owner closed a newly mounted trigger")
	}
	tt.Advance(time.Second)
	if !state.Open {
		t.Fatal("the previous owner's exit closer closed the new trigger")
	}
}

func TestRestingTaskActionsReachableByTab(t *testing.T) {
	var state taskmonitor.State
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(12).Children(func() {
			ui.Button(c, "Before")
			taskmonitor.Panel(c, &state, taskmonitor.Options{Tasks: sampleTasks()[:1], ReduceMotion: true, OnOpen: func(string) { calls++ }})
			ui.Button(c, "After")
		})
	}, 540, 320)
	tt.SetLocale("en")
	const action = "View output: Format workspace"
	actionPixels := func() []byte {
		node, ok := tt.AccessByRole(ui.RoleButton, action)
		if !ok {
			t.Fatal("missing action")
		}
		b := node.Bounds
		img := tt.Image()
		var pix []byte
		for y := int(b.Y); y < int(b.Y+b.H); y++ {
			pix = append(pix, img.Pix[img.PixOffset(int(b.X), y):img.PixOffset(int(b.X+b.W), y)]...)
		}
		return pix
	}
	rest := actionPixels()
	for i := 0; i < 5 && !tt.Focused(action); i++ {
		tt.Key(0, ui.KeyTab)
		if tt.Focused("After") {
			break
		}
	}
	if !tt.Focused(action) {
		t.Fatal("Tab skipped resting row action")
	}
	if bytes.Equal(rest, actionPixels()) {
		t.Fatal("focused action is still hidden")
	}
	tt.Key(0, ui.KeyEnter)
	if calls != 1 {
		t.Fatal("focused action did not activate")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("Tab failed to leave row")
	}
	if !bytes.Equal(rest, actionPixels()) {
		t.Fatal("action did not return to resting appearance")
	}
	for i := 0; i < 2 && !tt.Focused(action); i++ {
		tt.Key(ui.Shift, ui.KeyTab)
	}
	if !tt.Focused(action) {
		t.Fatal("reverse Tab skipped resting row action")
	}
}

func TestPanelThreeStageHeightAndToggleDoesNotCollapse(t *testing.T) {
	for _, flat := range []bool{false, true} {
		t.Run(fmt.Sprintf("flat=%t", flat), func(t *testing.T) {
			var state taskmonitor.State
			tasks := make([]taskmonitor.Task, 0, 10)
			for i := range 10 {
				tasks = append(tasks, taskmonitor.Task{
					ID:      fmt.Sprintf("job-%d", i+1),
					Title:   fmt.Sprintf("Background job %d", i+1),
					Kind:    taskmonitor.TaskKind(i % 4),
					Status:  taskmonitor.TaskRunning,
					Elapsed: fmt.Sprintf("%d.0s", i+1),
					CanOpen: true,
					CanStop: true,
				})
			}

			var panelBounds, footerBounds ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Width(320).Height(560).Padding(8).Gap(8).Children(func() {
					panelBounds = taskmonitor.Panel(c, &state, taskmonitor.Options{
						Title:        "Inspector tasks",
						Tasks:        tasks,
						Flat:         flat,
						ReduceMotion: true,
					}).Bounds()
					ui.Box(c).Grow(1).MinHeight(0)
					footerBounds = ui.Text(c, "Footer slot").Shrink(0).Bounds()
				})
			}, 360, 600)
			tt.SetLocale("en")
			tt.Frame()
			initialFooterY := footerBounds.Y

			// Stage 2 (default): expanded in compact bounded scroll mode.
			if !state.Expanded || state.FullHeight {
				t.Fatalf("initial state = (Expanded=%v, FullHeight=%v), want (true, false)", state.Expanded, state.FullHeight)
			}
			compactH := panelBounds.H
			if compactH < 200 || compactH > 310 {
				t.Fatalf("compact panel height = %.1f, want bounded ~212 DIP list + header", compactH)
			}

			// Stage 3: clicking Maximize2 expands naturally to fit all tasks without
			// stretching into empty space below its content, and without collapsing.
			headerBtn, ok := tt.AccessByRole(ui.RoleDisclosure, "Inspector tasks")
			toggleBtn, toggleOK := tt.AccessByRole(ui.RoleButton, "Expand to full height")
			if !ok || !toggleOK {
				t.Fatalf("missing header buttons: header=%v toggle=%v", ok, toggleOK)
			}
			if headerBtn.Bounds.H > 44 {
				t.Fatalf("header trigger height = %.1f, want single-line <= 44 DIP", headerBtn.Bounds.H)
			}
			if toggleBtn.Bounds.X <= headerBtn.Bounds.X+headerBtn.Bounds.W-1 || toggleBtn.Bounds.Y+toggleBtn.Bounds.H < headerBtn.Bounds.Y || toggleBtn.Bounds.Y > headerBtn.Bounds.Y+headerBtn.Bounds.H {
				t.Fatalf("full-height button must share the header row to the right of trigger: header=%+v toggle=%+v", headerBtn.Bounds, toggleBtn.Bounds)
			}
			if err := tt.Click("Expand to full height"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !state.Expanded || !state.FullHeight {
				t.Fatalf("after full-height toggle: (Expanded=%v, FullHeight=%v), want (true, true)", state.Expanded, state.FullHeight)
			}
			fullH := panelBounds.H
			if fullH <= compactH+80 {
				t.Fatalf("full-height panel did not expand to show all 10 rows: compact=%.1f full=%.1f", compactH, fullH)
			}
			if fullH >= 480 {
				t.Fatalf("full-height panel stretched into empty container void: full=%.1f", fullH)
			}
			headerFull, _ := tt.AccessByRole(ui.RoleDisclosure, "Inspector tasks")
			if headerFull.Bounds.H > 44 {
				t.Fatalf("full-height header stretched vertically: %.1f DIP", headerFull.Bounds.H)
			}

			// When tasks overflow the container, full-height panel caps within the container,
			// scrolls all the way to the last row, and keeps the footer pinned.
			for i := 10; i < 22; i++ {
				tasks = append(tasks, taskmonitor.Task{
					ID:     fmt.Sprintf("job-%d", i+1),
					Title:  fmt.Sprintf("Background job %d", i+1),
					Kind:   taskmonitor.TaskKind(i % 4),
					Status: taskmonitor.TaskRunning,
				})
			}
			tt.Frame()
			if panelBounds.H > 530 {
				t.Fatalf("overflowing full-height panel exceeded container: got=%.1f", panelBounds.H)
			}
			if footerBounds.Y != initialFooterY {
				t.Fatalf("overflowing panel shifted footer: got=%.1f want=%.1f", footerBounds.Y, initialFooterY)
			}
			firstBefore, ok := tt.Find("Background job 1")
			if !ok {
				t.Fatal("missing first task before scroll")
			}
			tt.Scroll(panelBounds.X+40, panelBounds.Y+panelBounds.H/2, 0, 600)
			tt.Frame()
			firstAfter, _ := tt.Find("Background job 1")
			lastAfter, okLast := tt.Find("Background job 22")
			if !okLast || firstAfter.Y >= firstBefore.Y || lastAfter.Y+lastAfter.H > panelBounds.Y+panelBounds.H+1 {
				t.Fatalf("overflowing full-height panel did not scroll to last row: firstBefore=%+v firstAfter=%+v lastAfter=%+v panel=%+v", firstBefore, firstAfter, lastAfter, panelBounds)
			}
			if footerBounds.Y != initialFooterY {
				t.Fatalf("scrolling shifted footer: got=%.1f want=%.1f", footerBounds.Y, initialFooterY)
			}

			// Collapse and reopen preserves scroll offset while omitting rows while fully collapsed.
			if err := tt.Click("Inspector tasks"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if state.Expanded {
				t.Fatal("clicking header should collapse panel")
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Return to compact height"); ok {
				t.Fatal("full-height toggle must be hidden while collapsed")
			}
			if tt.HasText("Background job 22") {
				t.Fatal("fully collapsed panel should skip building task rows")
			}
			if err := tt.Click("Inspector tasks"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			lastReopened, okReopened := tt.Find("Background job 22")
			if !okReopened || lastReopened.Y != lastAfter.Y {
				t.Fatalf("reopening panel lost scroll position: before=%+v after=%+v", lastAfter, lastReopened)
			}

			// Clicking Minimize2 returns to Stage 2 compact mode without collapsing.
			tasks = tasks[:10]
			tt.Frame()
			if err := tt.Click("Return to compact height"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !state.Expanded || state.FullHeight {
				t.Fatalf("after compact toggle: (Expanded=%v, FullHeight=%v), want (true, false)", state.Expanded, state.FullHeight)
			}
			if panelBounds.H >= fullH-80 {
				t.Fatalf("panel did not return to compact height: got=%.1f full=%.1f", panelBounds.H, fullH)
			}
		})
	}
}

func TestPanelCollapseFromOverflowingFullHeightIsMonotonic(t *testing.T) {
	var state taskmonitor.State
	state.SetFullHeight(true)
	tasks := make([]taskmonitor.Task, 0, 30)
	for i := range 30 {
		tasks = append(tasks, taskmonitor.Task{
			ID:     fmt.Sprintf("job-%d", i+1),
			Title:  fmt.Sprintf("Overflow job %d", i+1),
			Kind:   taskmonitor.TaskCommand,
			Status: taskmonitor.TaskRunning,
		})
	}

	var panelBounds, footerBounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(320).Height(360).Padding(8).Gap(8).Children(func() {
			panelBounds = taskmonitor.Panel(c, &state, taskmonitor.Options{
				Title: "Overflow jobs",
				Tasks: tasks,
			}).Bounds()
			ui.Box(c).Grow(1).MinHeight(0)
			footerBounds = ui.Text(c, "Pinned footer").Shrink(0).Bounds()
		})
	}, 360, 400)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	prevH := panelBounds.H
	initialFooterY := footerBounds.Y
	if err := tt.Click("Overflow jobs"); err != nil {
		t.Fatal(err)
	}
	for step := range 12 {
		tt.Advance(25 * time.Millisecond)
		if panelBounds.H > prevH+0.5 {
			t.Fatalf("step %d: collapsing panel jumped taller: prev=%.1f got=%.1f", step, prevH, panelBounds.H)
		}
		if footerBounds.Y > initialFooterY+0.5 {
			t.Fatalf("step %d: collapsing panel pushed footer down: initial=%.1f got=%.1f", step, initialFooterY, footerBounds.Y)
		}
		prevH = panelBounds.H
	}
}

func TestPanelExternalCollapseReturnsFocusFromFullHeightButton(t *testing.T) {
	var first, second taskmonitor.State
	tasks := sampleTasks()[:2]
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(320).Height(500).Padding(8).Gap(8).Children(func() {
			c.Key("first")
			taskmonitor.Panel(c, &first, taskmonitor.Options{Title: "First jobs", Tasks: tasks, ReduceMotion: true})
			c.Key("second")
			taskmonitor.Panel(c, &second, taskmonitor.Options{Title: "Second jobs", Tasks: tasks, ReduceMotion: true})
		})
	}, 360, 520)
	tt.SetLocale("en")
	tt.Frame()

	for i := 0; i < 4 && !tt.Focused("Expand to full height"); i++ {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("Expand to full height") {
		t.Fatal("Tab did not reach First jobs full-height toggle")
	}

	// Collapsing the second panel externally must not steal focus from the first.
	second.SetExpanded(false)
	tt.Frame()
	if !tt.Focused("Expand to full height") {
		t.Fatal("collapsing an unrelated panel stole focus from First jobs")
	}

	// Collapsing the focused panel externally returns focus to its disclosure trigger.
	first.SetExpanded(false)
	tt.Frame()
	if !tt.Focused("First jobs") {
		t.Fatal("external SetExpanded(false) did not return focus from full-height toggle to disclosure trigger")
	}
}

func TestRowRestingFullWidthAndHoverOverlayZeroShift(t *testing.T) {
	var state taskmonitor.State
	tasks := []taskmonitor.Task{
		{
			ID:      "long-1",
			Title:   "Run full architecture verification suite",
			Kind:    taskmonitor.TaskBuild,
			Status:  taskmonitor.TaskRunning,
			Elapsed: "14.2s",
			CanOpen: true,
			CanStop: true,
		},
	}
	var opened string
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(280).Height(320).Padding(8).Children(func() {
			taskmonitor.Panel(c, &state, taskmonitor.Options{
				Title:        "Tasks",
				Tasks:        tasks,
				Flat:         true,
				ReduceMotion: true,
				OnOpen:       func(id string) { opened = id },
				OnStop:       func(string) {},
			})
		})
	}, 320, 360)
	tt.SetLocale("en")
	tt.Frame()

	row, ok := tt.AccessByRole(ui.RoleListItem, "Run full architecture verification suite, Build, Running")
	if !ok {
		t.Fatal("missing task row")
	}
	elapsed, ok := tt.Find("14.2s")
	if !ok {
		t.Fatal("missing elapsed readout")
	}
	// At rest, elapsed sits flush against the row's right padding with zero reserved action gap.
	trailingGap := (row.Bounds.X + row.Bounds.W) - (elapsed.X + elapsed.W)
	if trailingGap > 16 {
		t.Fatalf("resting row reserved dead trailing space: gap=%.1f (row=%+v elapsed=%+v)", trailingGap, row.Bounds, elapsed)
	}

	// Hovering reveals overlay actions without shifting elapsed or title geometry.
	tt.Move(row.Bounds.X+24, row.Bounds.Y+row.Bounds.H/2)
	elapsedHovered, ok := tt.Find("14.2s")
	if !ok || elapsedHovered.X != elapsed.X || elapsedHovered.W != elapsed.W {
		t.Fatalf("hover shifted row geometry: rest=%+v hovered=%+v", elapsed, elapsedHovered)
	}
	if err := tt.Click("View output: Run full architecture verification suite"); err != nil {
		t.Fatal(err)
	}
	if opened != "long-1" {
		t.Fatalf("hover overlay open action got %q, want %q", opened, "long-1")
	}
}

func TestKindIconsUniformWidthAndFailedTitleTint(t *testing.T) {
	if taskmonitor.TaskCommand != 0 || taskmonitor.TaskBuild != 2 || taskmonitor.TaskSchedule != 3 {
		t.Fatalf("unexpected TaskKind numeric values: command=%d build=%d schedule=%d",
			taskmonitor.TaskCommand, taskmonitor.TaskBuild, taskmonitor.TaskSchedule)
	}
	var state taskmonitor.State
	tasks := []taskmonitor.Task{
		{ID: "cmd", Title: "Alpha command", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskRunning},
		{ID: "rsv", Title: "Reserved fallback", Kind: taskmonitor.TaskKind(1), Status: taskmonitor.TaskWaiting},
		{ID: "bld", Title: "Gamma build", Kind: taskmonitor.TaskBuild, Status: taskmonitor.TaskFailed},
		{ID: "sch", Title: "Delta schedule", Kind: taskmonitor.TaskSchedule, Status: taskmonitor.TaskCompleted},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(320).Height(320).Padding(8).Children(func() {
			taskmonitor.Panel(c, &state, taskmonitor.Options{
				Title:        "Jobs",
				Tasks:        tasks,
				Flat:         true,
				ReduceMotion: true,
			})
		})
	}, 360, 360)
	tt.SetLocale("en")
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleListItem, "Reserved fallback, Command, Waiting"); !ok {
		t.Fatal("reserved/unknown TaskKind(1) did not fall back to Command label")
	}

	var firstIconX, firstTitleX float32
	for i, tc := range []struct {
		kind  string
		title string
	}{
		{"Command", "Alpha command"},
		{"Build", "Gamma build"},
		{"Schedule", "Delta schedule"},
	} {
		icon, ok := tt.AccessByRole(ui.RoleImage, tc.kind)
		if !ok {
			t.Fatalf("missing accessible kind icon %q", tc.kind)
		}
		if icon.Bounds.W != 16 || icon.Bounds.H != 16 {
			t.Fatalf("kind icon %q size = %.1fx%.1f, want 16x16", tc.kind, icon.Bounds.W, icon.Bounds.H)
		}
		titleRect, ok := tt.Find(tc.title)
		if !ok {
			t.Fatalf("missing title %q", tc.title)
		}
		if i == 0 {
			firstIconX = icon.Bounds.X
			firstTitleX = titleRect.X
		} else {
			if icon.Bounds.X != firstIconX {
				t.Fatalf("kind icon %q X = %.1f, want %.1f", tc.kind, icon.Bounds.X, firstIconX)
			}
			if titleRect.X != firstTitleX {
				t.Fatalf("title %q X = %.1f, want aligned %.1f", tc.title, titleRect.X, firstTitleX)
			}
		}
	}

	// Verify failed title renders with distinct red danger ink compared to running title.
	runRect, _ := tt.Find("Alpha command")
	failRect, _ := tt.Find("Gamma build")
	img := tt.Image()
	hasRedDominant := func(r ui.Rect) bool {
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				px := img.RGBAAt(x, y)
				if int(px.R)-int(px.G) > 40 && int(px.R)-int(px.B) > 40 {
					return true
				}
			}
		}
		return false
	}
	if !hasRedDominant(failRect) {
		t.Fatal("failed task title did not render with danger red text color")
	}
	if hasRedDominant(runRect) {
		t.Fatal("running task title unexpectedly rendered with danger red text color")
	}
}

func TestUnknownStatusUsesCanceledMarkLabel(t *testing.T) {
	var state taskmonitor.State
	tt := ui.NewTester(func(c *ui.Context) {
		taskmonitor.Panel(c, &state, taskmonitor.Options{Tasks: []taskmonitor.Task{{ID: "task", Title: "Compile", Status: taskmonitor.TaskStatus(255)}}})
	}, 320, 220)
	tt.SetLocale("en")
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Compile, Command, Canceled"); !ok {
		t.Fatalf("missing fallback label: %v", tt.AccessAll())
	}
}

func TestTaskSummaryVisibleOnHover(t *testing.T) {
	tasks := sampleTasks()[:1]
	var state taskmonitor.State
	tt := ui.NewTester(func(c *ui.Context) {
		taskmonitor.Panel(c, &state, taskmonitor.Options{Tasks: tasks, Flat: true, ReduceMotion: true})
	}, 420, 240)
	tt.SetLocale("en")
	row, ok := tt.AccessByRole(ui.RoleListItem, "Format workspace, Command, Completed")
	if !ok || row.Description != tasks[0].Summary {
		t.Fatalf("row summary = %q", row.Description)
	}
	tt.Move(row.Bounds.X+8, row.Bounds.Y+row.Bounds.H/2)
	tt.Advance(time.Second)
	if !tt.HasText(tasks[0].Summary) {
		t.Fatal("hover did not show task summary")
	}
}
