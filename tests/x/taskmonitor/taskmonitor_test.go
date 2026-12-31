package taskmonitor_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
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
	source := ui.NewSignalFunc([]taskmonitor.Task{}, nil)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			ui.Box().Style(s.Grow(1))
			ui.Row().Style(s.Width(s.Fill)).Children(func() {
				ui.Box().Style(s.Grow(1))

				taskmonitor.Popover(&state, source, taskmonitor.Options{
					HideWhenEmpty: true,
				})
			})
		})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	// Hidden when empty and HideWhenEmpty is true.
	if _, ok := tt.AccessByRole(ui.RoleButton, "Background tasks"); ok {
		t.Fatal("trigger should not render when empty and HideWhenEmpty is true")
	}

	// Populate tasks: trigger renders and displays running count "1".
	source.Set(sampleTasks())
	tt.Frame()
	trigger, ok := tt.AccessByRole(ui.RoleButton, "Background tasks")
	if !ok {
		t.Fatal("trigger should render once tasks are present")
	}
	if trigger.Bounds.H < 24 || trigger.Bounds.H > 28 {
		t.Fatalf("trigger height = %.1f, want 24..28 DIP", trigger.Bounds.H)
	}
	if !tt.HasText("1") {
		t.Fatal("trigger should display running count 1")
	}
	if trigger.Description != "1 running · 5 total" {
		t.Fatalf("default trigger description = %q", trigger.Description)
	}
	tt.MoveTo(trigger.Bounds.Center())
	tt.Advance(time.Second)
	if tt.HasText(trigger.Description) {
		t.Fatal("default trigger exposed its accessible description as a tooltip")
	}

	// Click opens popover; task rows appear in priority order.
	if err := tt.Click("Background tasks"); err != nil {
		t.Fatal(err)
	}
	if !state.Open() {
		t.Fatal("clicking trigger should open popover")
	}
	if !tt.HasText("go test ./tests/...") || !tt.HasText("Static lint sweep") {
		t.Fatal("open popover should render task titles")
	}

	// State.Close() closes the popover.
	state.Dismiss()
	tt.Frame()
	if state.Open() || tt.HasText("go test ./tests/...") {
		t.Fatal("State.Close() should dismiss popover and stop building rows")
	}

	// Re-open and dismiss via close button.
	if err := tt.Click("Background tasks"); err != nil {
		t.Fatal(err)
	}
	if !state.Open() {
		t.Fatal("popover should re-open")
	}
	if err := tt.Click("Close background tasks"); err != nil {
		t.Fatal(err)
	}
	if state.Open() {
		t.Fatal("close button should dismiss popover")
	}

	// Clearing all tasks hides the trigger and closes an open popover.
	if err := tt.Click("Background tasks"); err != nil {
		t.Fatal(err)
	}
	source.Set(nil)
	tt.Frame()
	if state.Open() {
		t.Fatal("clearing tasks with HideWhenEmpty should close popover")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Background tasks"); ok {
		t.Fatal("trigger should hide again when tasks become empty")
	}

	// Visible when HideWhenEmpty is false even with zero tasks.
	var alwaysState taskmonitor.State
	ttAlways := testkit.New(t, func() {
		taskmonitor.Popover(&alwaysState, []taskmonitor.Task(nil), taskmonitor.Options{})
	}, testkit.WithSize(400, 240), testkit.WithReduceMotion(true))
	ttAlways.SetLocale("en")
	if tr, ok := ttAlways.AccessByRole(ui.RoleButton, "Background tasks"); !ok || tr.Bounds.H < 24 || tr.Bounds.H > 28 {
		t.Fatalf("always-visible empty trigger = %+v (ok=%v), want 24..28 DIP", tr.Bounds, ok)
	}
}

func TestShortPopoverUsesResolvedSideForCompactAndScrollableLists(t *testing.T) {
	const width, height = 320, 236
	const inset, gap = 12, 6
	var state taskmonitor.State
	var tasks []taskmonitor.Task
	y := ui.NewSignal(float32(126))
	source := ui.NewSignalFunc(tasks, nil)
	tt := testkit.New(t, func() {
		ui.Box().Style(s.Position(s.Absolute), s.Top(y.Get), s.Right(16)).Children(func() {
			taskmonitor.Popover(&state, source, taskmonitor.Options{Title: prop.Str("Jobs")})
		})
	}, testkit.WithSize(width, height), testkit.WithReduceMotion(true))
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
			y.Set(tc.y)
			tasks = nil
			source.Set(tasks)
			tt.Frame()
			checkPlacement(t, tc.below)

			tasks = sampleTasks()
			source.Set(tasks)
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
			tt.Scroll(ui.Point{X: list.Bounds.X + 20, Y: before.Y + 5}, 0, 90)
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
	hidden := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Hidden(hidden).Children(func() {
			taskmonitor.Popover(&state, []taskmonitor.Task{
				{Title: "Anonymous"}, {ID: "task-0", Title: "Named"}, {ID: "task-0", Title: "Same ID"},
			}, taskmonitor.Options{Title: prop.Str("Tasks")})
		})
	}, testkit.WithSize(560, 480), testkit.WithReduceMotion(true))
	if err := tt.Click("Tasks"); err != nil {
		t.Fatal(err)
	}
	if !state.Open() || !tt.HasText("Anonymous") || !tt.HasText("Named") || !tt.HasText("Same ID") {
		t.Fatal("missing anonymous or named task rows")
	}
	hidden.Set(true)
	tt.Frame()
	hidden.Set(false)
	tt.Frame()
	if state.Open() || tt.HasText("Named") {
		t.Fatal("returning to a retained route reopened the task list")
	}
}

func TestTaskPopoverDisabledDuringAction(t *testing.T) {
	for _, action := range []string{"Stop task: Build", "Clear finished"} {
		t.Run(action, func(t *testing.T) {
			var state taskmonitor.State
			disabled, calls := ui.NewSignal(false), 0
			tt := testkit.New(t, func() {
				parent := ui.Column().Style(s.Size(s.Fill))
				parent.Children(func() {
					taskmonitor.Popover(&state, []taskmonitor.Task{
						{ID: "build", Title: "Build", CanStop: true},
						{ID: "check", Title: "Check", Status: taskmonitor.TaskCompleted},
					}, taskmonitor.Options{
						Title:           prop.Str("Tasks"),
						OnStop:          func(string) { calls++ },
						OnClearFinished: func() { calls++ },
					})
				})
				parent.Disabled(disabled)
			}, testkit.WithSize(600, 450), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			if err := tt.Click("Tasks"); err != nil {
				t.Fatal(err)
			}
			row, ok := tt.AccessByRole(ui.RoleListItem, "Build, Command, Running")
			if !ok {
				t.Fatal("missing running task")
			}
			tt.MoveTo(ui.Point{X: row.Bounds.X + 20, Y: row.Bounds.Y + row.Bounds.H/2})
			target, ok := tt.Find(action)
			if !ok {
				t.Fatalf("missing action %q", action)
			}
			x, y := target.X+target.W/2, target.Y+target.H/2
			tt.Press(ui.Point{X: x, Y: y}, 0)
			disabled.Set(true)
			tt.Release(ui.Point{X: x, Y: y})
			tt.Frame()
			if calls != 0 || state.Open() {
				t.Fatalf("action on a disabled owner made %d calls, open=%t", calls, state.Open())
			}
		})
	}
}

func TestPopoverStatusPriorityAndCallbacks(t *testing.T) {
	var state taskmonitor.State
	state.SetOpen(true)

	var opened, stopped, dismissed string
	var cleared, expandedAll int

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			ui.Box().Style(s.Grow(1))
			ui.Row().Style(s.Width(s.Fill)).Children(func() {
				ui.Box().Style(s.Grow(1))

				taskmonitor.Popover(&state, sampleTasks(), taskmonitor.Options{
					OnOpen:          func(id string) { opened = id },
					OnStop:          func(id string) { stopped = id },
					OnDismiss:       func(id string) { dismissed = id },
					OnClearFinished: func() { cleared++ },
					OnExpandAll:     func() { expandedAll++ },
				})
			})
		})
	}, testkit.WithSize(720, 560), testkit.WithReduceMotion(true))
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
	tt.MoveTo(ui.Point{X: runRow.Bounds.X + 20, Y: runRow.Bounds.Y + runRow.Bounds.H/2})
	if err := tt.Click("View output: go test ./tests/..."); err != nil {
		t.Fatal(err)
	}
	if opened != "run-1" {
		t.Fatalf("OnOpen got %q, want %q", opened, "run-1")
	}

	tt.MoveTo(ui.Point{X: runRow.Bounds.X + 20, Y: runRow.Bounds.Y + runRow.Bounds.H/2})
	if err := tt.Click("Stop task: go test ./tests/..."); err != nil {
		t.Fatal(err)
	}
	if stopped != "run-1" {
		t.Fatalf("OnStop got %q, want %q", stopped, "run-1")
	}

	// Hover failed row to reveal Dismiss action.
	tt.MoveTo(ui.Point{X: failRow.Bounds.X + 20, Y: failRow.Bounds.Y + failRow.Bounds.H/2})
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
	if expandedAll != 1 || state.Open() {
		t.Fatalf("OnExpandAll calls = %d, Open = %v; want 1, false", expandedAll, state.Open())
	}
}

func TestPanelDefaultExpandedCollapseAndFlatVariants(t *testing.T) {
	var cardState, flatState taskmonitor.State
	flatState.SetExpanded(false)

	var cleared int
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
			taskmonitor.Panel(&cardState, sampleTasks(), taskmonitor.Options{
				Title:           prop.Str("Active jobs"),
				OnClearFinished: func() { cleared++ },
			})

			taskmonitor.Panel(&flatState, sampleTasks()[:2], taskmonitor.Options{
				Title: prop.Str("Inspector tasks"),
				Flat:  true,
			})
		})
	}, testkit.WithSize(420, 680), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	if !cardState.Expanded() {
		t.Fatal("zero-value State should default Panel Expanded to true")
	}
	if flatState.Expanded() {
		t.Fatal("SetExpanded(false) should start Panel collapsed")
	}
	if !tt.HasText("go test ./tests/...") {
		t.Fatal("expanded panel should display task rows")
	}

	// Clicking disclosure collapses the framed panel.
	if err := tt.Click("Active jobs"); err != nil {
		t.Fatal(err)
	}
	if cardState.Expanded() {
		t.Fatal("clicking panel header should collapse it")
	}

	// Clicking flat panel disclosure expands it.
	if err := tt.Click("Inspector tasks"); err != nil {
		t.Fatal(err)
	}
	if !flatState.Expanded() {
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
			popState.SetOpen(true)
			tt := testkit.New(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(s.Size(s.Fill), s.Background(s.Hex("#ffffff")), s.Padding(12), s.Gap(12)).Children(func() {
					taskmonitor.Panel(&panelState, sampleTasks(), taskmonitor.Options{
						Title: prop.Str("Inspector"), Flat: true,
					})
					ui.Box().Style(s.Grow(1))
					ui.Row().Style(s.Width(s.Fill)).Children(func() {
						ui.Box().Style(s.Grow(1))

						taskmonitor.Popover(&popState, sampleTasks(), taskmonitor.Options{})
					})
				})
			}, testkit.WithSize(360, 640), testkit.WithReduceMotion(true))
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

func TestUnmountClosesPopoverState(t *testing.T) {
	state := taskmonitor.State{}
	state.SetOpen(true)
	mounted := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		ui.Show(mounted, func() {
			taskmonitor.Popover(&state, []taskmonitor.Task(nil), taskmonitor.Options{})
		})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	if !state.Open() {
		t.Fatal("mounted popover should start open")
	}
	mounted.Set(false)
	tt.Frame()
	if state.Open() {
		t.Fatal("unmounted popover state stayed open")
	}
}

func TestDelayedExitCloserCannotCloseRemountedState(t *testing.T) {
	state := taskmonitor.State{}
	state.SetOpen(true)
	key := ui.NewSignal("old")
	tt := testkit.New(t, func() {
		ui.DynamicOn(key.Get, func(k string) {
			ui.Column().Key(k).Style(s.Exit(s.Opacity(0)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 130 * time.Millisecond}})).Children(func() {
				taskmonitor.Popover(&state, []taskmonitor.Task(nil), taskmonitor.Options{})
			})
		})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	key.Set("new")
	tt.Frame()
	if !state.Open() {
		t.Fatal("the previous owner closed a newly mounted trigger")
	}
	tt.Advance(time.Second)
	if !state.Open() {
		t.Fatal("the previous owner's exit closer closed the new trigger")
	}
}

func TestRestingTaskActionsReachableByTab(t *testing.T) {
	var state taskmonitor.State
	calls := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(12)).Children(func() {
			ui.Button("Before")
			taskmonitor.Panel(&state, sampleTasks()[:1], taskmonitor.Options{OnOpen: func(string) { calls++ }})
			ui.Button("After")
		})
	}, testkit.WithSize(540, 320), testkit.WithReduceMotion(true))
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

			var panel, footer ui.Element
			source := ui.NewSignalFunc(tasks, nil)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(320), s.Height(560), s.Padding(8), s.Gap(8)).Children(func() {
					panel = taskmonitor.Panel(&state, source, taskmonitor.Options{
						Title: prop.Str("Inspector tasks"),
						Flat:  flat,
					})
					ui.Box().Style(s.Grow(1), s.MinHeight(0))
					footer = ui.Text("Footer slot").Style(s.NoShrink(true))
				})
			}, testkit.WithSize(360, 600), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			initialFooterY := footer.Bounds().Y

			// Stage 2 (default): expanded in compact bounded scroll mode.
			if !state.Expanded() || state.FullHeight() {
				t.Fatalf("initial state = (Expanded=%v, FullHeight=%v), want (true, false)", state.Expanded(), state.FullHeight())
			}
			compactH := panel.Bounds().H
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
			if !state.Expanded() || !state.FullHeight() {
				t.Fatalf("after full-height toggle: (Expanded=%v, FullHeight=%v), want (true, true)", state.Expanded(), state.FullHeight())
			}
			fullH := panel.Bounds().H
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
			source.Set(tasks)
			tt.Frame()
			if panel.Bounds().H > 530 {
				t.Fatalf("overflowing full-height panel exceeded container: got=%.1f", panel.Bounds().H)
			}
			if footer.Bounds().Y != initialFooterY {
				t.Fatalf("overflowing panel shifted footer: got=%.1f want=%.1f", footer.Bounds().Y, initialFooterY)
			}
			firstBefore, ok := tt.Find("Background job 1")
			if !ok {
				t.Fatal("missing first task before scroll")
			}
			tt.Scroll(ui.Point{X: panel.Bounds().X + 40, Y: panel.Bounds().Y + panel.Bounds().H/2}, 0, 600)
			tt.Frame()
			firstAfter, _ := tt.Find("Background job 1")
			lastAfter, okLast := tt.Find("Background job 22")
			if !okLast || firstAfter.Y >= firstBefore.Y || lastAfter.Y+lastAfter.H > panel.Bounds().Y+panel.Bounds().H+1 {
				t.Fatalf("overflowing full-height panel did not scroll to last row: firstBefore=%+v firstAfter=%+v lastAfter=%+v panel=%+v", firstBefore, firstAfter, lastAfter, panel.Bounds())
			}
			if footer.Bounds().Y != initialFooterY {
				t.Fatalf("scrolling shifted footer: got=%.1f want=%.1f", footer.Bounds().Y, initialFooterY)
			}

			// Collapse and reopen preserves scroll offset while omitting rows while fully collapsed.
			if err := tt.Click("Inspector tasks"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if state.Expanded() {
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
			source.Set(tasks)
			tt.Frame()
			if err := tt.Click("Return to compact height"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !state.Expanded() || state.FullHeight() {
				t.Fatalf("after compact toggle: (Expanded=%v, FullHeight=%v), want (true, false)", state.Expanded(), state.FullHeight())
			}
			if panel.Bounds().H >= fullH-80 {
				t.Fatalf("panel did not return to compact height: got=%.1f full=%.1f", panel.Bounds().H, fullH)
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

	var panel, footer ui.Element
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Height(360), s.Padding(8), s.Gap(8)).Children(func() {
			panel = taskmonitor.Panel(&state, tasks, taskmonitor.Options{
				Title: prop.Str("Overflow jobs"),
			})
			ui.Box().Style(s.Grow(1), s.MinHeight(0))
			footer = ui.Text("Pinned footer").Style(s.NoShrink(true))
		})
	}, testkit.WithSize(360, 400))
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	prevH := panel.Bounds().H
	initialFooterY := footer.Bounds().Y
	if err := tt.Click("Overflow jobs"); err != nil {
		t.Fatal(err)
	}
	for step := range 12 {
		tt.Advance(25 * time.Millisecond)
		if panel.Bounds().H > prevH+0.5 {
			t.Fatalf("step %d: collapsing panel jumped taller: prev=%.1f got=%.1f", step, prevH, panel.Bounds().H)
		}
		if footer.Bounds().Y > initialFooterY+0.5 {
			t.Fatalf("step %d: collapsing panel pushed footer down: initial=%.1f got=%.1f", step, initialFooterY, footer.Bounds().Y)
		}
		prevH = panel.Bounds().H
	}
}

func TestPanelExternalCollapseReturnsFocusFromFullHeightButton(t *testing.T) {
	var first, second taskmonitor.State
	tasks := sampleTasks()[:2]
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Height(500), s.Padding(8), s.Gap(8)).Children(func() {
			taskmonitor.Panel(&first, tasks, taskmonitor.Options{Title: prop.Str("First jobs")})

			taskmonitor.Panel(&second, tasks, taskmonitor.Options{Title: prop.Str("Second jobs")})
		})
	}, testkit.WithSize(360, 520), testkit.WithReduceMotion(true))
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
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(280), s.Height(320), s.Padding(8)).Children(func() {
			taskmonitor.Panel(&state, tasks, taskmonitor.Options{
				Title:  prop.Str("Tasks"),
				Flat:   true,
				OnOpen: func(id string) { opened = id },
				OnStop: func(string) {},
			})
		})
	}, testkit.WithSize(320, 360), testkit.WithReduceMotion(true))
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
	tt.MoveTo(ui.Point{X: row.Bounds.X + 24, Y: row.Bounds.Y + row.Bounds.H/2})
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
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.Column().Style(s.Width(320), s.Height(320), s.Padding(8)).Children(func() {
			taskmonitor.Panel(&state, tasks, taskmonitor.Options{
				Title: prop.Str("Jobs"),
				Flat:  true,
			})
		})
	}, testkit.WithSize(360, 360), testkit.WithReduceMotion(true))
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

func TestOutOfRangeStatusUsesCanceledLabel(t *testing.T) {
	var state taskmonitor.State
	tt := testkit.New(t, func() {
		taskmonitor.Panel(&state, []taskmonitor.Task{{ID: "task", Title: "Compile", Status: taskmonitor.TaskStatus(255)}}, taskmonitor.Options{})
	}, testkit.WithSize(320, 220))
	tt.SetLocale("en")
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Compile, Command, Canceled"); !ok {
		t.Fatalf("missing fallback label: %v", tt.AccessAll())
	}
}

func TestTaskSummaryVisibleOnHover(t *testing.T) {
	tasks := sampleTasks()[:1]
	var state taskmonitor.State
	tt := testkit.New(t, func() {
		taskmonitor.Panel(&state, tasks, taskmonitor.Options{Flat: true})
	}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	row, ok := tt.AccessByRole(ui.RoleListItem, "Format workspace, Command, Completed")
	if !ok || row.Description != tasks[0].Summary {
		t.Fatalf("row summary = %q", row.Description)
	}
	tt.MoveTo(ui.Point{X: row.Bounds.X + 8, Y: row.Bounds.Y + row.Bounds.H/2})
	tt.Advance(time.Second)
	if !tt.HasText(tasks[0].Summary) {
		t.Fatal("hover did not show task summary")
	}
}

func TestPanelReportsOnlyHiddenFailures(t *testing.T) {
	var state taskmonitor.State
	tasks := make([]taskmonitor.Task, 11)
	for i := range tasks {
		id := fmt.Sprintf("job-%d", i)
		tasks[i] = taskmonitor.Task{ID: id, Title: id, Status: taskmonitor.TaskRunning}
	}
	tasks[10].Status = taskmonitor.TaskFailed
	source := ui.NewSignalFunc(tasks, nil)
	var panel ui.Element
	h := testkit.New(t, func() {
		panel = taskmonitor.Panel(&state, source, taskmonitor.Options{Title: prop.Str("Jobs")})
	}, testkit.WithSize(320, 580), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	check := func(count, description string) {
		t.Helper()
		h.Frame()
		h.Frame()
		header, ok := h.AccessByRole(ui.RoleDisclosure, "Jobs")
		if !ok || header.Description != description || !h.HasText(count) {
			t.Fatalf("want %q and %q, got %q, %v", count, description, header.Description, h.Texts())
		}
	}
	check("10 running", "10 running · 11 total · 1 failed")
	at := ui.Point{X: panel.Bounds().X + 50, Y: panel.Bounds().Y + 110}
	h.Scroll(at, 0, 800)
	check("10 running", "10 running · 11 total")
	state.SetExpanded(false)
	check("10 running", "10 running · 11 total · 1 failed")
	state.SetExpanded(true)
	state.SetFullHeight(true)
	check("11", "10 running · 11 total")
	h.Resize(320, 240)
	h.Frame()
	h.Scroll(at, 0, -800)
	check("11", "10 running · 11 total · 1 failed")
	h.Scroll(at, 0, 800)
	check("11", "10 running · 11 total")
	h.Resize(320, 580)
	state.SetFullHeight(false)
	h.Frame()
	h.Scroll(at, 0, -800)
	check("10 running", "10 running · 11 total · 1 failed")
	next := append([]taskmonitor.Task(nil), tasks...)
	next[10].Status = taskmonitor.TaskCompleted
	source.Set(next)
	check("10 running", "10 running · 11 total")
}

func TestPanelSummaryWithoutRunningTasks(t *testing.T) {
	var state taskmonitor.State
	source := ui.NewSignalFunc([]taskmonitor.Task(nil), nil)
	h := testkit.New(t, func() {
		taskmonitor.Panel(&state, source, taskmonitor.Options{Title: prop.Str("Jobs")})
	}, testkit.WithSize(340, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	for _, tc := range []struct {
		statuses []taskmonitor.TaskStatus
		want     string
	}{
		{nil, "0"},
		{[]taskmonitor.TaskStatus{taskmonitor.TaskCompleted}, "1"},
		{[]taskmonitor.TaskStatus{taskmonitor.TaskFailed, taskmonitor.TaskCompleted}, "2"},
		{[]taskmonitor.TaskStatus{taskmonitor.TaskWaiting}, "1 waiting"},
		{[]taskmonitor.TaskStatus{taskmonitor.TaskWaiting, taskmonitor.TaskFailed}, "1 waiting"},
	} {
		tasks := make([]taskmonitor.Task, len(tc.statuses))
		for i, status := range tc.statuses {
			id := fmt.Sprintf("job-%d", i)
			tasks[i] = taskmonitor.Task{ID: id, Title: id, Status: status}
		}
		source.Set(tasks)
		for _, expanded := range []bool{true, false} {
			state.SetExpanded(expanded)
			h.Frame()
			h.Frame()
			if h.HasText("0 running") || !h.HasText(tc.want) {
				t.Errorf("statuses %v, expanded %t: want %q, got %v", tc.statuses, expanded, tc.want, h.Texts())
			}
		}
	}
}

func TestPopoverPrefersAboveWhenComposerSpaceFits(t *testing.T) {
	// Reproduces a composer utility rail positioned ~316 DIP from the top of a
	// 900-DIP window (298 DIP available above, Stop button ~120 DIP below).
	// The popover must stay above the trigger and must not cover the Stop button.
	for _, tc := range []struct {
		name  string
		count int
	}{
		{"compact-3", 3},
		{"scrollable-12", 12},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state taskmonitor.State
			tasks := make([]taskmonitor.Task, 0, tc.count)
			for i := range tc.count {
				status := taskmonitor.TaskRunning
				if i > 0 {
					status = taskmonitor.TaskCompleted
				}
				tasks = append(tasks, taskmonitor.Task{
					ID:      fmt.Sprintf("proc-%d", i+1),
					Title:   fmt.Sprintf("worker-%d", i+1),
					Kind:    taskmonitor.TaskCommand,
					Status:  status,
					Elapsed: "12s",
					CanStop: status == taskmonitor.TaskRunning,
				})
			}
			stopped := 0
			tt := testkit.New(t, func() {
				ui.Box().Style(s.Size(s.Fill)).Children(func() {
					ui.Box().Style(s.Position(s.Absolute), s.Top(316), s.Right(40)).Children(func() {
						taskmonitor.Popover(&state, tasks, taskmonitor.Options{
							Title:              prop.Str("Background processes"),
							ProcessMode:        true,
							PreferAboveCompact: true,
						})
					})
					ui.Box().Style(s.Position(s.Absolute), s.Top(430), s.Right(40)).Children(func() {
						ui.Button("Stop").OnClick(func() { stopped++ })
					})
				})
			}, testkit.WithSize(720, 900), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			if err := tt.Click("Background processes"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			popup, ok := tt.AccessByRole(ui.RolePopup, "Background processes")
			anchor, anchorOK := tt.AccessByRole(ui.RoleButton, "Background processes")
			stopBtn, stopOK := tt.AccessByRole(ui.RoleButton, "Stop")
			if !ok || !anchorOK || !stopOK {
				t.Fatalf("missing popup/anchor/stop: popup=%v anchor=%v stop=%v", ok, anchorOK, stopOK)
			}
			if popup.Bounds.Y+popup.Bounds.H > anchor.Bounds.Y-5 {
				t.Fatalf("popover opened below trigger instead of above: popup=%+v anchor=%+v", popup.Bounds, anchor.Bounds)
			}
			if !popup.Bounds.Intersect(stopBtn.Bounds).Empty() {
				t.Fatalf("popover overlapped Stop button below trigger: popup=%+v stop=%+v", popup.Bounds, stopBtn.Bounds)
			}
			// Clicking Stop center while the popover is open must hit Stop once without interception.
			tt.ClickAt(stopBtn.Bounds.Center())
			tt.Frame()
			if stopped != 1 {
				t.Fatalf("clicking Stop while popover was open fired %d times, want 1", stopped)
			}
		})
	}
}

func TestPopoverDefaultPreserves340Rule(t *testing.T) {
	// Ordinary TaskMonitor callers keep the 340-DIP roomier-side rule: at Y=248 in a
	// 900-DIP window (230 above < 340, 610 below >= 340), the popover opens below,
	// then flips back above when moved to Y=400 (382 above >= 340) and below again at Y=248.
	const gap = 6
	for _, tc := range []struct {
		name  string
		count int
	}{
		{"compact-3", 3},
		{"scrollable-12", 12},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state taskmonitor.State
			tasks := make([]taskmonitor.Task, 0, tc.count)
			for i := range tc.count {
				tasks = append(tasks, taskmonitor.Task{
					ID:      fmt.Sprintf("job-%d", i+1),
					Title:   fmt.Sprintf("job-%d", i+1),
					Kind:    taskmonitor.TaskCommand,
					Status:  taskmonitor.TaskCompleted,
					Elapsed: "4s",
				})
			}
			y := ui.NewSignal(float32(248))
			tt := testkit.New(t, func() {
				ui.Box().Style(s.Size(s.Fill)).Children(func() {
					ui.Box().Style(s.Position(s.Absolute), s.Top(y.Get), s.Right(40)).Children(func() {
						taskmonitor.Popover(&state, tasks, taskmonitor.Options{
							Title: prop.Str("Jobs"),
						})
					})
				})
			}, testkit.WithSize(720, 900), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			if err := tt.Click("Jobs"); err != nil {
				t.Fatal(err)
			}
			checkSide := func(step string, wantBelow bool) {
				t.Helper()
				tt.Frame()
				tt.Frame()
				popup, ok := tt.AccessByRole(ui.RolePopup, "Jobs")
				anchor, anchorOK := tt.AccessByRole(ui.RoleButton, "Jobs")
				if !ok || !anchorOK {
					t.Fatalf("%s: missing popup=%v anchor=%v", step, ok, anchorOK)
				}
				if wantBelow && popup.Bounds.Y < anchor.Bounds.Y+anchor.Bounds.H+gap-1 {
					t.Fatalf("%s: want popover below trigger: popup=%+v anchor=%+v", step, popup.Bounds, anchor.Bounds)
				}
				if !wantBelow && popup.Bounds.Y+popup.Bounds.H > anchor.Bounds.Y-gap+1 {
					t.Fatalf("%s: want popover above trigger: popup=%+v anchor=%+v", step, popup.Bounds, anchor.Bounds)
				}
			}

			checkSide("initial-y248", true)
			y.Set(400)
			checkSide("moved-y400", false)
			y.Set(248)
			checkSide("returned-y248", true)
		})
	}
}

func TestPopoverCompactAboveRecomputesOnTriggerMove(t *testing.T) {
	// Opening a popover with PreferAboveCompact at Y=400 (382 above) then moving the
	// trigger up to Y=248 (230 above) must keep it above and cap MaxHeight to fit;
	// moving into a cramped top zone (above < 220) must flip below; moving back down
	// to Y=248 and Y=400 must flip back above and restore full height.
	const edge, gap = 12, 6
	for _, tc := range []struct {
		name     string
		count    int
		crampedY float32
		tall     bool
	}{
		{"compact-3", 3, 180, false},
		{"scrollable-12", 12, 120, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state taskmonitor.State
			tasks := make([]taskmonitor.Task, 0, tc.count)
			for i := range tc.count {
				status := taskmonitor.TaskRunning
				if i > 0 {
					status = taskmonitor.TaskCompleted
				}
				tasks = append(tasks, taskmonitor.Task{
					ID:      fmt.Sprintf("proc-%d", i+1),
					Title:   fmt.Sprintf("worker-%d", i+1),
					Kind:    taskmonitor.TaskCommand,
					Status:  status,
					Elapsed: "12s",
					CanStop: status == taskmonitor.TaskRunning,
				})
			}
			y := ui.NewSignal(float32(400))
			tt := testkit.New(t, func() {
				ui.Box().Style(s.Size(s.Fill)).Children(func() {
					ui.Box().Style(s.Position(s.Absolute), s.Top(y.Get), s.Right(40)).Children(func() {
						taskmonitor.Popover(&state, tasks, taskmonitor.Options{
							Title:              prop.Str("Background processes"),
							ProcessMode:        true,
							PreferAboveCompact: true,
						})
					})
				})
			}, testkit.WithSize(720, 900), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			if err := tt.Click("Background processes"); err != nil {
				t.Fatal(err)
			}
			measure := func(step string) (ui.Rect, ui.Rect) {
				t.Helper()
				tt.Frame()
				tt.Frame()
				popup, ok := tt.AccessByRole(ui.RolePopup, "Background processes")
				anchor, anchorOK := tt.AccessByRole(ui.RoleButton, "Background processes")
				if !ok || !anchorOK {
					t.Fatalf("%s: missing popup=%v anchor=%v", step, ok, anchorOK)
				}
				return popup.Bounds, anchor.Bounds
			}

			p400, a400 := measure("start-y400")
			if p400.Y+p400.H > a400.Y-gap+1 || (tc.tall && p400.H < 280) {
				t.Fatalf("start-y400: want popup above trigger, popup=%+v anchor=%+v", p400, a400)
			}

			y.Set(248)
			p248, a248 := measure("move-up-y248")
			if p248.Y < edge-1 || p248.Y+p248.H > a248.Y-gap+1 {
				t.Fatalf("move-up-y248: popup flipped below or overflowed top edge: popup=%+v anchor=%+v", p248, a248)
			}
			if p248.H > 231 {
				t.Fatalf("move-up-y248: popup height %.1f exceeded available 230 DIP space above trigger", p248.H)
			}

			y.Set(tc.crampedY)
			pCramped, aCramped := measure("move-cramped")
			if pCramped.Y < aCramped.Y+aCramped.H+gap-1 {
				t.Fatalf("move-cramped: want popup flipped below trigger: popup=%+v anchor=%+v", pCramped, aCramped)
			}

			y.Set(248)
			p248Back, a248Back := measure("move-back-y248")
			if p248Back.Y < edge-1 || p248Back.Y+p248Back.H > a248Back.Y-gap+1 || p248Back.H > 231 {
				t.Fatalf("move-back-y248: want compact popup back above trigger: popup=%+v anchor=%+v", p248Back, a248Back)
			}

			y.Set(400)
			p400Back, a400Back := measure("move-back-y400")
			if p400Back.Y+p400Back.H > a400Back.Y-gap+1 || p400Back.H < p400.H-2 {
				t.Fatalf("move-back-y400: popup did not restore full height (want >= %.1f): popup=%+v anchor=%+v", p400.H, p400Back, a400Back)
			}

			// Crossing below window midpoint (above > below) and returning to Y=248 must still recompute.
			y.Set(600)
			p600, a600 := measure("move-down-y600")
			if p600.Y+p600.H > a600.Y-gap+1 || (tc.tall && p600.H < 280) {
				t.Fatalf("move-down-y600: want full-height popup above trigger: popup=%+v anchor=%+v", p600, a600)
			}
			y.Set(248)
			p248Again, a248Again := measure("move-from-y600-to-y248")
			if p248Again.Y < edge-1 || p248Again.Y+p248Again.H > a248Again.Y-gap+1 || p248Again.H > 231 {
				t.Fatalf("move-from-y600-to-y248: want compact popup above trigger: popup=%+v anchor=%+v", p248Again, a248Again)
			}
		})
	}
}

func TestPanelKeepsFailureAlertUntilReadable(t *testing.T) {
	var state taskmonitor.State
	var tasks []taskmonitor.Task
	for _, id := range []string{"A", "B", "C", "D", "E", "F"} {
		tasks = append(tasks, taskmonitor.Task{ID: id, Title: id, Status: taskmonitor.TaskRunning})
	}
	tasks = append(tasks, taskmonitor.Task{ID: "G", Title: "G", Status: taskmonitor.TaskFailed})
	h := testkit.New(t, func() {
		taskmonitor.Panel(&state, tasks, taskmonitor.Options{Title: prop.Str("Jobs"), CompactMaxHeight: 220})
	}, testkit.WithSize(320, 580), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.Frame()
	header := h.MustAccessByRole(ui.RoleDisclosure, "Jobs")
	if header.Description != "6 running · 7 total · 1 failed" {
		t.Fatalf("partially clipped failure missing from %q", header.Description)
	}
}
