package threadpanel_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestCollaborationNowTickPreservesHoldAndHoverCard(t *testing.T) {
	t.Run("hold-to-stop-survives-clock-tick", func(t *testing.T) {
		var state threadpanel.CollaborationState
		prefs := threadpanel.CollaborationPrefs{Filter: threadpanel.CollabFilterAll}
		data := sampleCollabData()
		dataSig := ui.NewSignal(&data)
		var stopped []string

		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.CollaborationPanel(&state, dataSig, threadpanel.CollaborationOptions{
				Prefs:  &prefs,
				OnOpen: func(string) {},
				OnStop: func(id string) { stopped = append(stopped, id) },
			})
		}, 420, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		row, ok := tt.AccessByRole(ui.RoleTreeItem, "API contract worker")
		if !ok {
			t.Fatal("missing row")
		}
		tt.MoveTo(ui.Point{X: row.Bounds.X + 24, Y: row.Bounds.Y + row.Bounds.H/2})
		tt.Frame()
		stopRect, ok := tt.Find("Hold to stop: API contract worker")
		if !ok {
			t.Fatal("missing Hold to stop button")
		}
		pt := ui.Point{X: stopRect.X + stopRect.W/2, Y: stopRect.Y + stopRect.H/2}
		tt.Press(pt, 0)
		tt.Advance(300 * time.Millisecond)

		next := data
		next.Now = data.Now.Add(time.Second)
		dataSig.Set(&next)
		tt.Frame()

		tt.Advance(450 * time.Millisecond)
		tt.Release(pt)
		tt.Frame()

		if len(stopped) != 1 || stopped[0] != "child-sub" {
			t.Fatalf("Now tick interrupted Hold to stop: stopped=%v, want [child-sub]", stopped)
		}
	})

	t.Run("hovercard-survives-clock-tick", func(t *testing.T) {
		var state threadpanel.CollaborationState
		prefs := threadpanel.CollaborationPrefs{Filter: threadpanel.CollabFilterAll}
		data := sampleCollabData()
		for i := range data.Members {
			if data.Members[i].ID == "child-sub" {
				data.Members[i].Summary = "Auditing API contracts live"
			}
		}
		dataSig := ui.NewSignal(&data)

		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.CollaborationPanel(&state, dataSig, threadpanel.CollaborationOptions{
				Prefs:  &prefs,
				OnOpen: func(string) {},
			})
		}, 420, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		row, ok := tt.AccessByRole(ui.RoleTreeItem, "API contract worker")
		if !ok {
			t.Fatal("missing row")
		}
		tt.MoveTo(ui.Point{X: row.Bounds.X + 24, Y: row.Bounds.Y + row.Bounds.H/2})
		tt.Advance(hovercard.SlowOpenDelay + 100*time.Millisecond)
		if !tt.HasText("Auditing API contracts live") {
			t.Fatal("precondition failed: collaboration hovercard did not open")
		}

		next := data
		next.Now = data.Now.Add(time.Second)
		dataSig.Set(&next)
		tt.Frame()
		if !tt.HasText("Auditing API contracts live") {
			t.Fatal("Now tick dismissed open collaboration hovercard")
		}
	})
}

func TestArtifactsNowTickPreservesOpenVersionPicker(t *testing.T) {
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	state := &threadpanel.ArtifactsState{SelectedID: "doc-1"}
	defer state.Reset()
	data := threadpanel.ArtifactsData{
		Now: now,
		Items: []threadpanel.Artifact{{
			ID:    "doc-1",
			Kind:  threadpanel.ArtifactKindDoc,
			Title: "Architecture Plan",
			Revisions: []threadpanel.ArtifactRevision{
				{ID: "v1", Path: "docs/plan.md", Content: "# v1", UpdatedAt: now.Add(-10 * time.Minute)},
				{ID: "v2", Path: "docs/plan.md", Content: "# v2", UpdatedAt: now.Add(-2 * time.Minute)},
			},
		}},
	}
	dataSig := ui.NewSignal(&data)
	var picked string

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		threadpanel.ArtifactsPanel(state, dataSig, threadpanel.ArtifactsOptions{
			Width:           760,
			OnSelectVersion: func(_, rev string) { picked = rev },
		})
	}, 760, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	trigger, ok := tt.AccessNamed("Version")
	if !ok {
		t.Fatal("missing Version select trigger")
	}
	tt.ClickAt(trigger.Bounds.Center())
	tt.Frame()
	if !tt.HasText("v1") {
		t.Fatal("precondition failed: version picker popup did not open")
	}
	if !tt.HasExactText("2m") || !tt.HasExactText("10m") {
		t.Fatalf("precondition failed: expected initial relative times in version picker, texts=%v", tt.Texts())
	}

	next := data
	next.Now = now.Add(2 * time.Minute)
	dataSig.Set(&next)
	tt.Frame()
	if !tt.HasText("v1") {
		t.Fatal("Now tick closed open ArtifactsPanel version picker")
	}
	if !tt.HasExactText("4m") || !tt.HasExactText("12m") || tt.HasExactText("2m") {
		t.Fatalf("Now tick across minutes did not update open version picker relative times, texts=%v", tt.Texts())
	}
	if err := tt.Click("v1"); err != nil {
		t.Fatalf("select v1 after Now tick: %v", err)
	}
	tt.Frame()
	if picked != "v1" {
		t.Fatalf("OnSelectVersion=%q, want v1", picked)
	}
}

func TestCompanionCollabCardUpdatePreservesRowFocusAndHoverCard(t *testing.T) {
	clickedGen := 0
	makeWorkers := func(gen int, dur string) []threadpanel.WorkerItem {
		return []threadpanel.WorkerItem{{
			ID:       "w1",
			Title:    "Build worker",
			Tone:     session.Running,
			Duration: dur,
			Summary:  "Compiling workspace",
			OnClick:  func() { clickedGen = gen },
		}}
	}
	workersSig := ui.NewSignalFunc(makeWorkers(1, "12s"), nil)
	openSig := ui.NewSignal(true)
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.CompanionCollabCard(openSig, workersSig.Get, threadpanel.CompanionCollabCardOptions{})
	}, 320, 260, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	btn, ok := tt.AccessByRole(ui.RoleButton, "Build worker")
	if !ok {
		t.Fatal("missing worker row button")
	}
	if err := tt.Focus(btn.Name); err != nil {
		t.Fatalf("focus worker row: %v", err)
	}
	tt.MoveTo(btn.Bounds.Center())
	tt.Advance(hovercard.SlowOpenDelay + 100*time.Millisecond)
	if !tt.HasText("Compiling workspace") {
		t.Fatal("precondition failed: worker hovercard did not open")
	}

	before := tt.Stats()
	workersSig.Set(makeWorkers(2, "13s"))
	tt.Frame()
	after := tt.Stats()

	if made := after.Made - before.Made; made > 0 {
		t.Fatalf("CompanionCollabCard remounted row on duration/OnClick refresh (created %d elements)", made)
	}
	if !tt.HasText("13s") {
		t.Fatal("updated duration 13s did not render")
	}
	if !tt.HasText("Compiling workspace") {
		t.Fatal("worker update dismissed open hovercard")
	}
	if !tt.Focused("Build worker") {
		t.Fatal("worker update dropped keyboard focus from row")
	}
	tt.ClickAt(btn.Bounds.Center())
	tt.Frame()
	if clickedGen != 2 {
		t.Fatalf("click invoked stale OnClick gen=%d, want 2", clickedGen)
	}
}

func TestCompanionCollabCardAnonymousRemovalCancelsPress(t *testing.T) {
	var clickedA, clickedB int
	workerA := threadpanel.WorkerItem{
		Title:   "Anonymous A",
		Tone:    session.Running,
		OnClick: func() { clickedA++ },
	}
	workerB := threadpanel.WorkerItem{
		Title:   "Anonymous B",
		Tone:    session.Running,
		OnClick: func() { clickedB++ },
	}
	workersSig := ui.NewSignalFunc([]threadpanel.WorkerItem{workerA, workerB}, nil)
	openSig := ui.NewSignal(true)
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.CompanionCollabCard(openSig, workersSig.Get, threadpanel.CompanionCollabCardOptions{})
	}, 320, 260, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	btnA, ok := tt.AccessByRole(ui.RoleButton, "Anonymous A")
	if !ok {
		t.Fatal("missing Anonymous A button")
	}
	pt := btnA.Bounds.Center()
	tt.Press(pt, 0)
	// Remove A while pressed so B shifts into index 0.
	workersSig.Set([]threadpanel.WorkerItem{workerB})
	tt.Frame()
	tt.Release(pt)
	tt.Frame()

	if clickedA != 0 || clickedB != 0 {
		t.Fatalf("releasing press after anonymous A removal triggered click: clickedA=%d clickedB=%d", clickedA, clickedB)
	}
}

func TestCollaborationAndOverviewStructuralBinding(t *testing.T) {
	t.Run("current-id-switch-cancels-active-stop-hold", func(t *testing.T) {
		now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
		var state threadpanel.CollaborationState
		prefs := threadpanel.CollaborationPrefs{Filter: threadpanel.CollabFilterActive}
		data := threadpanel.CollaborationData{
			CurrentID: "session-a",
			Now:       now,
			Members: []threadpanel.CollabMember{{
				ID:        "sub-1",
				Title:     "Subagent worker",
				Relation:  threadpanel.CollabRelationSubagent,
				Tone:      session.Running,
				StartedAt: now.Add(-10 * time.Second),
				CanStop:   true,
			}},
		}
		dataSig := ui.NewSignal(&data)
		var stopped []string
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.CollaborationPanel(&state, dataSig, threadpanel.CollaborationOptions{
				Prefs:  &prefs,
				OnOpen: func(string) {},
				OnStop: func(id string) { stopped = append(stopped, id) },
			})
		}, 420, 500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		row, ok := tt.AccessByRole(ui.RoleTreeItem, "Subagent worker")
		if !ok {
			t.Fatal("missing Subagent worker row")
		}
		tt.MoveTo(ui.Point{X: row.Bounds.X + 24, Y: row.Bounds.Y + row.Bounds.H/2})
		tt.Frame()
		stopRect, ok := tt.Find("Hold to stop: Subagent worker")
		if !ok {
			t.Fatal("missing Hold to stop button")
		}
		pt := ui.Point{X: stopRect.X + stopRect.W/2, Y: stopRect.Y + stopRect.H/2}
		tt.Press(pt, 0)
		tt.Advance(300 * time.Millisecond)

		next := data
		next.CurrentID = "session-b"
		dataSig.Set(&next)
		tt.Frame()

		tt.Advance(450 * time.Millisecond)
		tt.Release(pt)
		tt.Frame()
		if len(stopped) != 0 {
			t.Fatalf("CurrentID switch failed to cancel active stop hold: stopped=%v", stopped)
		}
	})

	t.Run("collab-expanded-and-completed-pointer-swap", func(t *testing.T) {
		now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
		oldExp := false
		oldComp := false
		state := threadpanel.CollaborationState{
			Expanded:      map[string]*bool{"child-a": &oldExp},
			CompletedOpen: &oldComp,
		}
		prefs := threadpanel.CollaborationPrefs{Filter: threadpanel.CollabFilterAll}
		data := threadpanel.CollaborationData{
			CurrentID: "cur",
			Now:       now,
			Members: []threadpanel.CollabMember{
				{ID: "cur", Title: "Current", Relation: threadpanel.CollabRelationCurrent, Tone: session.Running},
				{ID: "child-a", ParentID: "cur", Title: "Child A", Relation: threadpanel.CollabRelationChildSession, Tone: session.Running},
				{ID: "grand-1", ParentID: "child-a", Title: "Grandchild 1", Relation: threadpanel.CollabRelationSubagent, Tone: session.Running},
				{ID: "done-1", ParentID: "cur", Title: "Done worker", Relation: threadpanel.CollabRelationSubagent, Completed: true, Tone: session.Idle},
			},
		}
		dataSig := ui.NewSignal(&data)
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.CollaborationPanel(&state, dataSig, threadpanel.CollaborationOptions{Prefs: &prefs})
		}, 420, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		newExp := false
		newComp := false
		state.Expanded["child-a"] = &newExp
		state.CompletedOpen = &newComp
		state.Refresh()
		tt.Frame()

		childRow, ok := tt.AccessByRole(ui.RoleTreeItem, "Child A")
		if !ok {
			t.Fatal("missing Child A row")
		}
		if err := tt.Focus(childRow.Name); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		// Dismiss the keyboard hovercard opened by focusing Child A before clicking Completed.
		tt.Key(0, ui.KeyEscape)
		tt.Frame()

		compBtn, ok := tt.AccessByRole(ui.RoleButton, "Completed · 1")
		if !ok {
			t.Fatalf("missing Completed · 1 toggle button; access=%+v", tt.AccessAll())
		}
		tt.ClickAt(compBtn.Bounds.Center())
		tt.Frame()

		if !newExp || oldExp {
			t.Fatalf("Expanded pointer swap wrote stale pointer: newExp=%v oldExp=%v", newExp, oldExp)
		}
		if !newComp || oldComp {
			t.Fatalf("CompletedOpen pointer swap wrote stale pointer: newComp=%v oldComp=%v", newComp, oldComp)
		}
	})

	t.Run("overview-collab-open-same-value-pointer-swap", func(t *testing.T) {
		oldOpen := false
		state := threadpanel.OverviewState{
			CollaborationOpen: map[string]*bool{"p1": &oldOpen},
		}
		data := threadpanel.OverviewData{
			Collaborators: []threadpanel.OverviewCollaborator{
				{ID: "p1", Title: "Parent Worker", Tone: session.Running},
				{ID: "c1", ParentID: "p1", Title: "Child Worker", Tone: session.Running},
			},
		}
		dataSig := ui.NewSignal(&data)
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.Overview(&state, dataSig, threadpanel.OverviewOptions{})
		}, 420, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		newOpen := false
		state.CollaborationOpen["p1"] = &newOpen
		state.Refresh()
		tt.Frame()

		row, ok := tt.AccessByRole(ui.RoleTreeItem, "Parent Worker")
		if !ok {
			t.Fatal("missing Parent Worker row")
		}
		if err := tt.Focus(row.Name); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		if !newOpen || oldOpen {
			t.Fatalf("CollaborationOpen same-value pointer swap wrote stale pointer: newOpen=%v oldOpen=%v", newOpen, oldOpen)
		}
	})
}

func TestOverviewLiveUpdatesPreserveOpenPopoversAndPickers(t *testing.T) {
	baseData := func(dur string) threadpanel.OverviewData {
		return threadpanel.OverviewData{
			ParentOptions: []threadpanel.OverviewSelectOption{
				{ID: "none", Label: "None"},
				{ID: "p1", Label: "Parent Alpha"},
				{ID: "p2", Label: "Parent Beta"},
			},
			Collaborators: []threadpanel.OverviewCollaborator{{
				ID:       "c1",
				Title:    "Review worker",
				Tone:     session.Running,
				Duration: dur,
			}},
			Artifacts: []threadpanel.Artifact{{
				ID:    "art-1",
				Kind:  threadpanel.ArtifactKindDoc,
				Title: "Spec",
				Revisions: []threadpanel.ArtifactRevision{
					{ID: "1", Path: "docs/spec-v1.md", Content: "# v1"},
					{ID: "2", Path: "docs/spec-v2.md", Content: "# v2"},
				},
			}},
		}
	}

	t.Run("parent-picker-survives-collaborator-tick", func(t *testing.T) {
		var state threadpanel.OverviewState
		d := baseData("10s")
		dataSig := ui.NewSignal(&d)
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.Overview(&state, dataSig, threadpanel.OverviewOptions{})
		}, 420, 640, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		var trigger ui.AccessInfo
		found := false
		for _, n := range tt.AccessAll() {
			if n.Name == "Parent" && (n.Role == ui.RoleComboBox || n.Role == ui.RoleButton) {
				trigger, found = n, true
				break
			}
		}
		if !found {
			t.Fatal("missing Parent picker trigger")
		}
		tt.ClickAt(trigger.Bounds.Center())
		tt.Frame()
		if !tt.HasText("Parent Beta") {
			t.Fatal("precondition failed: Parent picker did not open")
		}

		next := baseData("11s")
		dataSig.Set(&next)
		tt.Frame()
		if !tt.HasText("Parent Beta") {
			t.Fatal("collaborator duration update closed open Parent picker")
		}
	})

	t.Run("artifact-details-popover-survives-collaborator-tick", func(t *testing.T) {
		var state threadpanel.OverviewState
		d := baseData("10s")
		dataSig := ui.NewSignal(&d)
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.Overview(&state, dataSig, threadpanel.OverviewOptions{})
		}, 420, 640, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		btn, ok := tt.AccessByRole(ui.RoleButton, "Artifact details: Spec")
		if !ok {
			t.Fatal("missing artifact details trigger")
		}
		tt.ClickAt(btn.Bounds.Center())
		tt.Frame()
		if !tt.HasText("docs/spec-v2.md") {
			t.Fatal("precondition failed: artifact details popover did not open")
		}

		before := tt.Stats()
		next := baseData("11s")
		dataSig.Set(&next)
		tt.Frame()
		after := tt.Stats()
		if !tt.HasText("11s") {
			t.Fatal("updated collaborator duration 11s did not render")
		}
		if !tt.HasText("docs/spec-v2.md") {
			t.Fatal("collaborator duration update closed artifact details popover")
		}
		if made := after.Made - before.Made; made > 0 {
			t.Fatalf("collaborator duration update remounted Overview/popover subtree (created %d elements)", made)
		}
	})
}

func TestFilesRow2ActionUpdatePreservesButtonMountAndFocus(t *testing.T) {
	state := &threadpanel.FilesState{}
	defer state.Reset()
	data := threadpanel.FilesData{
		Tree:      sampleFilesTree(),
		RootPath:  "/workspace/atlas",
		OpenFiles: []string{"README.md"},
		Document:  &threadpanel.FileDocument{Path: "README.md", Revision: "r1", Content: "# Title\n\nHello\n"},
	}
	opts := threadpanel.FilesOptions{Width: 760}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 760, 560, "en")

	fmtBtn, ok := tt.AccessByRole(ui.RoleButton, "Format")
	if !ok {
		t.Fatalf("missing markdown formatting toggle button; access=%v", tt.Texts())
	}
	if err := tt.Focus(fmtBtn.Name); err != nil {
		t.Fatalf("focus formatting button: %v", err)
	}
	tt.Frame()
	if !tt.Focused(fmtBtn.Name) {
		t.Fatalf("precondition failed: %q not focused", fmtBtn.Name)
	}

	// First edit flips dirty and canUndo; Row 2 action buttons must retain focus
	// while only the dirty indicators mount.
	state.Markdown.Document().InsertText("first ")
	tt.Frame()
	if !tt.Focused(fmtBtn.Name) {
		t.Fatalf("first edit remounted Row 2 actions and dropped focus from %q", fmtBtn.Name)
	}

	// Second edit + Undo flips canRedo while dirty stays true; Row 2 must stay mounted with zero remount churn.
	state.Markdown.Document().InsertText("second ")
	tt.Frame()
	if !tt.Focused(fmtBtn.Name) {
		t.Fatalf("second edit dropped focus from %q", fmtBtn.Name)
	}
	undoBtn, ok := tt.AccessByRole(ui.RoleButton, "Undo")
	if !ok {
		t.Fatal("missing Undo button after edits")
	}
	beforeUndo := tt.Stats()
	tt.ClickAt(undoBtn.Bounds.Center())
	tt.Frame()
	afterUndo := tt.Stats()
	if made := afterUndo.Made - beforeUndo.Made; made > 4 {
		t.Fatalf("Undo flipping canRedo remounted Row 2 action buttons (created %d new elements)", made)
	}
	if !tt.Focused(fmtBtn.Name) {
		t.Fatalf("Undo dropped focus from %q", fmtBtn.Name)
	}
}
