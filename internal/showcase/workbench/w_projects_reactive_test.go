package workbench

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/undobutton"
)

func TestProjectFormDraftStaysLocalUntilSave(t *testing.T) {
	nodes := defaultWorkbenchNodes()
	projects := defaultWorkbenchProjects("en")
	var state projectManagerState
	t.Cleanup(state.close)
	state.openNewDialog(nodes)
	var routes, changes int
	state.workspaceChanged = func() { changes++ }
	tt := newWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		wbWatchChange(state.observe, func() { routes++ })
		renderProjectFormDialog(&state, &projects, nodes, "en", true, nil, nil)
	}, 900, 760, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	before := routes
	if err := tt.Click("Project name"); err != nil {
		t.Fatal(err)
	}
	tt.Compose("xiangmu", 7)
	if state.Draft.Name != "" {
		t.Fatalf("preedit entered draft: %q", state.Draft.Name)
	}
	tt.Type("项目")
	tt.Frame()
	check := func(want string) {
		t.Helper()
		field, ok := tt.AccessByRole(ui.RoleTextField, "Project name")
		if !ok || !field.Focused || field.Value != want || state.Draft.Name != want {
			t.Fatalf("name field=%+v draft=%q, want focused %q", field, state.Draft.Name, want)
		}
	}
	check("项目")
	tt.Key(ui.Cmd, ui.KeyZ)
	check("")
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	check("项目")
	tt.SetFocused(false)
	if tt.Timers() != 0 {
		t.Fatalf("inactive form left %d timers", tt.Timers())
	}
	tt.SetFocused(true)
	if routes != before || changes != 0 {
		t.Fatalf("draft edits rerouted %d times and published %d changes", routes-before, changes)
	}
	old := state.pathPicker
	state.openNewDialog(nodes)
	tt.Frame()
	if state.Draft.Name != "" || state.pathPicker == old || routes == before {
		t.Fatalf("reopened form retained previous draft or picker, routes=%d", routes)
	}
	if err := tt.Click("Directory path"); err != nil {
		t.Fatal(err)
	}
	tt.Type("~/workspaces/orbit-cli")
	tt.Frame()
	probes := state.fs.inspectCount
	for range 4 {
		tt.Frame()
	}
	if got := state.fs.inspectCount - probes; got != 0 {
		t.Fatalf("unchanged directory triggered %d more probes", got)
	}
	if err := tt.Click("Create project"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if changes != 1 || state.DialogOpen || state.pathPicker != nil || len(projects) != 4 {
		t.Fatalf("save changes=%d open=%v picker=%p count=%d", changes, state.DialogOpen, state.pathPicker, len(projects))
	}
	if active, _ := tt.TextInputActive(); active {
		t.Fatal("dismissed form still owns text input")
	}
	// The window drops its last scheduled caret blink when it next fires.
	frames := tt.Stats().Frames
	tt.Advance(time.Second)
	if tt.Stats().Frames != frames || workbenchPending(tt) {
		t.Fatalf("dismissed form produced %d frames and left %d timers", tt.Stats().Frames-frames, tt.Timers())
	}
}

func TestProjectManagerObservesRelinkAndRecordChanges(t *testing.T) {
	nodes := defaultWorkbenchNodes()
	projects := defaultWorkbenchProjects("en")
	var state projectManagerState
	t.Cleanup(state.close)
	revision := ui.NewSignal[uint64](0)
	bump := func() { bumpRev(revision) }
	state.observeWorkspace = func() { revision.Get() }
	state.workspaceChanged = bump
	var target string
	tt := newWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Watch(func() string { state.observe(); return state.relinkNodeID }, func(id, _ string) { target = id })
		renderProjectsManagerView(&state, &projects, nodes, "en", true, projectManagerActions{})
	}, 1100, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tree := state.tree
	unchanged := state.rows["proj:wb-proj-code"].project
	projects[0].Name = "project-alpha"
	bump()
	tt.Frame()
	if !tt.HasText("project-alpha") || state.tree != tree || unchanged == nil || state.rows["proj:wb-proj-code"].project != unchanged {
		t.Fatalf("record change failed to retain other project rows: %v", tt.Texts())
	}
	if err := tt.Click("Hide in sidebar · project-alpha"); err != nil {
		t.Fatal(err)
	}
	undo := state.HideUndos[projects[0].ID]
	if undo.Phase() != undobutton.Pending {
		t.Fatal("expected a pending hide")
	}
	projects[0].Hidden = true
	bump()
	tt.Frame()
	if undo.Phase() != undobutton.Idle {
		t.Fatal("external hide left a stale undo")
	}
	projects[0].Hidden = false
	bump()
	tt.Advance(3 * time.Second)
	if projects[0].Hidden {
		t.Fatal("stale undo hid a restored project")
	}
	state.openEditDialog(projects[0], nodes)
	state.openRelinkDialog(projects[0], "node-west", "", true, nodes)
	tt.Frame()
	if target != "node-west" {
		t.Fatalf("first target=%q", target)
	}
	if err := tt.Click("Target node"); err != nil {
		t.Fatal(err)
	}
	for _, opt := range tt.AccessAll() {
		if opt.Role == ui.RoleListItem && opt.Selectable && opt.Name == "node-east" {
			tt.ClickAt(opt.Bounds.Center())
			break
		}
	}
	tt.Frame()
	if target != "node-east" || state.relinkPickerNode != target {
		t.Fatalf("new target=%q, picker=%q", target, state.relinkPickerNode)
	}
	if path, ok := tt.AccessByRole(ui.RoleComboBox, "Node directory path"); !ok || path.Value != state.relinkPath {
		t.Fatalf("relinked path=%q, want %q", path.Value, state.relinkPath)
	}
	state.openEditDialog(projects[1], nodes)
	tt.Frame()
	if target != "" || state.relinkPicker != nil || state.relinkOpen || state.Draft.EditingID != projects[1].ID {
		t.Fatalf("edit target changed but relink stayed open: target=%q draft=%q", target, state.Draft.EditingID)
	}
	state.dismissTransient()
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatalf("manager kept %d timers after dismissal", tt.Timers())
	}
}

func TestProjectManagerActionsRequireMatchingPress(t *testing.T) {
	nodes := defaultWorkbenchNodes()
	projects := defaultWorkbenchProjects("en")
	var state projectManagerState
	t.Cleanup(state.close)
	disabled := ui.NewSignal(false)
	closed := 0
	tt := newWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceBlack))
		renderProjectsManagerView(&state, &projects, nodes, "en", true, projectManagerActions{
			OnClose: func() { closed++ },
		}).Disabled(disabled)
	}, 1100, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	add, ok := tt.AccessByRole(ui.RoleButton, "New project")
	closeButton, closeOK := tt.AccessByRole(ui.RoleButton, "Close")
	if !ok || !closeOK || add.Offscreen || closeButton.Offscreen {
		t.Fatal("missing project toolbar actions")
	}
	a, b := add.Bounds.Center(), closeButton.Bounds.Center()
	for _, other := range []int{1, 2} {
		tt.PressButton(a, 0, 1)
		tt.PressButton(b, other, 1)
		tt.ReleaseButton(b, 0)
		tt.ReleaseButton(b, other)
		if state.DialogOpen || closed != 0 {
			t.Fatalf("button %d transferred an action, dialog=%v closed=%d", other, state.DialogOpen, closed)
		}
	}
	tt.PressButton(a, 0, 1)
	disabled.Set(true)
	tt.ReleaseButton(a, 0)
	if state.DialogOpen {
		t.Fatal("disabled ancestor accepted new project")
	}
	disabled.Set(false)
	tt.Frame()

	// Disable -> re-enable -> refocus mid-press must never resurrect the stale press.
	tt.PressButton(a, 0, 1)
	disabled.Set(true)
	tt.Frame()
	disabled.Set(false)
	tt.Frame()
	if err := tt.Focus("New project"); err != nil {
		t.Fatal(err)
	}
	tt.ReleaseButton(a, 0)
	if state.DialogOpen {
		t.Fatal("disable/re-enable/refocus cycle resurrected stale press on new project")
	}

	// Same-button secondary press steal must cancel the held primary press.
	tt.PressButton(a, 0, 1)
	tt.PressButton(a, 2, 1)
	tt.ReleaseButton(a, 0)
	tt.ReleaseButton(a, 2)
	if state.DialogOpen {
		t.Fatal("secondary button press on the same button did not cancel primary press")
	}

	if err := tt.Focus("New project"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if !state.DialogOpen {
		t.Fatal("keyboard could not open project dialog")
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		// Keyboard focus on the close action shows its tooltip first.
		tt.Key(0, ui.KeyEscape)
		if !state.DialogOpen {
			t.Fatal("dismissing the tooltip also closed the dialog")
		}
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if state.DialogOpen || state.pathPicker != nil {
		t.Fatal("Escape retained new project dialog")
	}
}
