package threadpanel_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestOverviewArtifactDetailsPopoverScrollsInShortWindowAndReturnsFocus(t *testing.T) {
	closed := false
	state := threadpanel.OverviewState{
		Open: map[string]*bool{
			"collaboration": &closed,
			"git":           &closed,
		},
	}
	data := threadpanel.OverviewData{
		Collaborators: sampleOverviewData().Collaborators,
		Artifacts:     sampleOverviewData().Artifacts[:1],
	}
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{})
	}, 400, 180, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Scroll Overview down in the 180-DIP short window until the artifact trigger is in view.
	tt.Wheel(ui.Point{X: 200, Y: 90}, 0, 400, false, 0)
	tt.Frame()
	tt.Frame()

	triggerName := "Artifact details: Review specification"
	if err := tt.Click(triggerName); err != nil {
		t.Fatalf("click artifact details trigger: %v", err)
	}
	tt.Frame()
	tt.Frame()

	copyBtn, ok := tt.AccessByRole(ui.RoleButton, "Copy artifact path")
	if !ok {
		t.Fatal("missing Copy artifact path button inside popover")
	}
	// Scroll the popover content down so the trailing location/copy row enters the visible viewport.
	if copyBtn.Offscreen || copyBtn.Bounds.Y+copyBtn.Bounds.H > 174 {
		tt.Wheel(ui.Point{X: 200, Y: 80}, 0, 260, false, 0)
		tt.Frame()
		copyBtn, ok = tt.AccessByRole(ui.RoleButton, "Copy artifact path")
		if !ok {
			t.Fatal("Copy artifact path button disappeared after scrolling popover")
		}
	}
	if copyBtn.Bounds.Y < 0 || copyBtn.Bounds.Y+copyBtn.Bounds.H > 180 {
		t.Fatalf("Copy artifact path remains clipped outside short window after scroll: %+v", copyBtn.Bounds)
	}
	tt.ClickAt(copyBtn.Bounds.Center())
	tt.Frame()
	if got := tt.Clipboard(); got != "/workspace/atlas/deliverables/review-spec-v2.md" {
		t.Fatalf("copied artifact path = %q, want /workspace/atlas/deliverables/review-spec-v2.md", got)
	}

	// Escape dismisses the popover and returns focus to the artifact details trigger.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, stillOpen := tt.AccessByRole(ui.RoleButton, "Copy artifact path"); stillOpen {
		t.Fatal("artifact details popover remained open after Escape")
	}
	trigger, ok := tt.AccessByRole(ui.RoleButton, triggerName)
	if !ok || !trigger.Focused {
		t.Fatalf("expected focus returned to %q after Escape, got ok=%v focused=%v", triggerName, ok, trigger.Focused)
	}
}

func TestOverviewGitFileDirReplacementNoPanicAndTrailingIsolated(t *testing.T) {
	orders := []struct {
		name  string
		files []threadpanel.GitCommitFile
	}{
		{
			name: "delete-file-then-add-child",
			files: []threadpanel.GitCommitFile{
				{Path: "docs", Added: 0, Deleted: 12},
				{Path: "docs/start.md", Added: 5, Deleted: 2},
			},
		},
		{
			name: "add-child-then-delete-file",
			files: []threadpanel.GitCommitFile{
				{Path: "docs/start.md", Added: 5, Deleted: 2},
				{Path: "docs", Added: 0, Deleted: 12},
			},
		},
	}

	for _, tc := range orders {
		t.Run(tc.name, func(t *testing.T) {
			openFiles := true
			closed := false
			state := threadpanel.OverviewState{
				Open: map[string]*bool{
					"collaboration": &closed,
					"commits":       &closed,
					"files":         &openFiles,
				},
			}
			data := threadpanel.OverviewData{
				RootPath:       "/workspace/repo",
				CommittedFiles: tc.files,
			}
			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{})
			}, 420, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			dirRow, okDir := tt.AccessByRole(ui.RoleTreeItem, "docs · 1")
			fileRow, okFile := tt.AccessByRole(ui.RoleTreeItem, "docs · +0 −12")
			childRow, okChild := tt.AccessByRole(ui.RoleTreeItem, "start.md · +5 −2")
			if !okDir || !okFile || !okChild {
				t.Fatalf("expected directory docs, deleted file docs, and child start.md rows: dir=%v file=%v child=%v",
					okDir, okFile, okChild)
			}
			if dirRow.Bounds == fileRow.Bounds {
				t.Fatalf("directory docs and deleted file docs collapsed onto identical bounds: %+v", dirRow.Bounds)
			}

			// Verify trailing stats match each row type without cross-contamination:
			// deleted file "docs" renders −12 on its row while directory "docs" renders
			// its file count "1" on its row (section totals are +5 −14).
			delStat, okDel := tt.Find("−12")
			if !okDel {
				t.Fatal("missing deleted file trailing stat −12 for docs")
			}
			if delStat.Y+delStat.H/2 < fileRow.Bounds.Y || delStat.Y+delStat.H/2 > fileRow.Bounds.Y+fileRow.Bounds.H {
				t.Fatalf("trailing −12 (%+v) did not render inside deleted file docs row (%+v); directory row is (%+v)",
					delStat, fileRow.Bounds, dirRow.Bounds)
			}
			dirCount, okCount := tt.Find("1")
			if !okCount {
				t.Fatal("missing directory trailing file count 1 for docs")
			}
			if dirCount.Y+dirCount.H/2 < dirRow.Bounds.Y || dirCount.Y+dirCount.H/2 > dirRow.Bounds.Y+dirRow.Bounds.H {
				t.Fatalf("trailing count 1 (%+v) did not render inside directory docs row (%+v)", dirCount, dirRow.Bounds)
			}
			childStat, okChildStat := tt.Find("−2")
			if !okChildStat {
				t.Fatal("missing child trailing stat −2 for docs/start.md")
			}
			if childStat.Y+childStat.H/2 < childRow.Bounds.Y || childStat.Y+childStat.H/2 > childRow.Bounds.Y+childRow.Bounds.H {
				t.Fatalf("trailing −2 (%+v) did not render inside child start.md row (%+v)", childStat, childRow.Bounds)
			}
		})
	}
}

func TestOverviewFileTreeRootPathAndRepoSwitchIsolation(t *testing.T) {
	openFiles := true
	closed := false
	state := threadpanel.OverviewState{
		Open: map[string]*bool{
			"collaboration": &closed,
			"commits":       &closed,
			"files":         &openFiles,
		},
	}
	sameFiles := []threadpanel.GitCommitFile{
		{Path: "src/a.go", Added: 3, Deleted: 1},
	}
	data := threadpanel.OverviewData{
		RootPath:       "/repo-a",
		CommittedFiles: sameFiles,
	}
	var selectedPaths []string
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{
			OnSelectFile: func(p string) { selectedPaths = append(selectedPaths, p) },
		})
	}, 420, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	rowA, ok := tt.AccessByRole(ui.RoleTreeItem, "a.go · +3 −1")
	if !ok {
		t.Fatal("missing a.go row under /repo-a")
	}
	tt.ClickAt(ui.Point{X: rowA.Bounds.X + 40, Y: rowA.Bounds.Y + rowA.Bounds.H/2})
	tt.Frame()
	if state.Selected["files"] != "src/a.go" {
		t.Fatalf("selected under /repo-a = %q, want src/a.go", state.Selected["files"])
	}

	// Copy absolute path under /repo-a.
	tt.RightClickAt(ui.Point{X: rowA.Bounds.X + 40, Y: rowA.Bounds.Y + rowA.Bounds.H/2})
	tt.Frame()
	if err := tt.Click("Copy"); err != nil {
		t.Fatalf("open Copy submenu under /repo-a: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Absolute Path"); err != nil {
		t.Fatalf("click Absolute Path under /repo-a: %v", err)
	}
	tt.Frame()
	if got := tt.Clipboard(); got != "/repo-a/src/a.go" {
		t.Fatalf("clipboard under /repo-a = %q, want /repo-a/src/a.go", got)
	}

	// Switch the same OverviewState to /repo-b with identical relative paths.
	data.RootPath = "/repo-b"
	state.Refresh()
	tt.Frame()
	tt.Frame()

	if state.Selected["files"] != "" {
		t.Fatalf("old selection leaked after switching root to /repo-b: %q", state.Selected["files"])
	}
	rowB, ok := tt.AccessByRole(ui.RoleTreeItem, "a.go · +3 −1")
	if !ok {
		t.Fatal("missing a.go row under /repo-b")
	}
	if rowB.Selected {
		t.Fatal("old tree selection remained active after switching root to /repo-b")
	}

	// Copy absolute path under /repo-b must use the new RootPath.
	tt.RightClickAt(ui.Point{X: rowB.Bounds.X + 40, Y: rowB.Bounds.Y + rowB.Bounds.H/2})
	tt.Frame()
	if err := tt.Click("Copy"); err != nil {
		t.Fatalf("open Copy submenu under /repo-b: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Absolute Path"); err != nil {
		t.Fatalf("click Absolute Path under /repo-b: %v", err)
	}
	tt.Frame()
	if got := tt.Clipboard(); got != "/repo-b/src/a.go" {
		t.Fatalf("clipboard under /repo-b = %q, want /repo-b/src/a.go", got)
	}
}

func TestOverviewUncommittedTreeRetiredAcrossEmptyRepoRoundTrip(t *testing.T) {
	openTrue := true
	closed := false
	state := threadpanel.OverviewState{
		Open: map[string]*bool{
			"collaboration": &closed,
			"commits":       &closed,
			"files":         &closed,
			"uncommitted":   &openTrue,
		},
	}
	uncommittedA := []threadpanel.GitCommitFile{
		{Path: "src/draft.go", Added: 7, Deleted: 2},
	}
	data := threadpanel.OverviewData{
		RootPath:         "/repo-a",
		CommittedFiles:   []threadpanel.GitCommitFile{{Path: "README.md", Added: 1, Deleted: 0}},
		UncommittedFiles: uncommittedA,
	}
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{})
	}, 420, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Select the uncommitted file and collapse its parent directory "src" in repo A.
	draftRow, ok := tt.AccessByRole(ui.RoleTreeItem, "draft.go · +7 −2")
	if !ok {
		t.Fatal("missing uncommitted draft.go row under /repo-a")
	}
	tt.ClickAt(ui.Point{X: draftRow.Bounds.X + 40, Y: draftRow.Bounds.Y + draftRow.Bounds.H/2})
	tt.Frame()
	if state.Selected["uncommitted"] != "src/draft.go" {
		t.Fatalf("uncommitted selection under /repo-a = %q, want src/draft.go", state.Selected["uncommitted"])
	}
	srcDir, ok := tt.AccessByRole(ui.RoleTreeItem, "src · 1")
	if !ok {
		t.Fatal("missing uncommitted src directory row under /repo-a")
	}
	tt.ClickAt(ui.Point{X: srcDir.Bounds.X + 40, Y: srcDir.Bounds.Y + srcDir.Bounds.H/2})
	tt.Frame()
	if _, visible := tt.AccessByRole(ui.RoleTreeItem, "draft.go · +7 −2"); visible {
		t.Fatal("expected draft.go to collapse under src in /repo-a")
	}

	// Switch to /repo-b where UncommittedFiles is empty (section omitted).
	data.RootPath = "/repo-b"
	data.UncommittedFiles = nil
	state.Refresh()
	tt.Frame()
	tt.Frame()
	if state.Selected["uncommitted"] != "" {
		t.Fatalf("stale uncommitted selection survived switch to empty /repo-b: %q", state.Selected["uncommitted"])
	}

	// Switch back to /repo-a: old uncommitted selection and collapsed folder state must be gone.
	data.RootPath = "/repo-a"
	data.UncommittedFiles = uncommittedA
	state.Refresh()
	tt.Frame()
	tt.Frame()
	if state.Selected["uncommitted"] != "" {
		t.Fatalf("stale uncommitted selection reappeared after returning to /repo-a: %q", state.Selected["uncommitted"])
	}
	rebuiltDraft, ok := tt.AccessByRole(ui.RoleTreeItem, "draft.go · +7 −2")
	if !ok {
		t.Fatal("old collapsed directory state persisted across A -> B(empty) -> A round trip")
	}
	if rebuiltDraft.Selected {
		t.Fatal("old uncommitted tree selection persisted across A -> B(empty) -> A round trip")
	}
}

func TestOverviewGitPathPreservesLiteralBackslashFilename(t *testing.T) {
	openFiles := true
	closed := false
	state := threadpanel.OverviewState{
		Open: map[string]*bool{
			"collaboration": &closed,
			"commits":       &closed,
			"files":         &openFiles,
		},
	}
	data := threadpanel.OverviewData{
		RootPath: "/workspace/repo",
		CommittedFiles: []threadpanel.GitCommitFile{
			{Path: `a\b.go`, Added: 4, Deleted: 1},
			{Path: "a/b.go", Added: 9, Deleted: 3},
		},
	}
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{})
	}, 420, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Directory "a" must contain only "a/b.go" (count 1), while literal `a\b.go`
	// remains a distinct root-level file entry.
	dirA, okDir := tt.AccessByRole(ui.RoleTreeItem, "a · 1")
	childB, okChild := tt.AccessByRole(ui.RoleTreeItem, "b.go · +9 −3")
	backslashFile, okLit := tt.AccessByRole(ui.RoleTreeItem, `a\b.go · +4 −1`)
	if !okDir || !okChild || !okLit {
		t.Fatalf("expected dir a (count 1), child b.go, and root literal a\\b.go: dir=%v child=%v literal=%v",
			okDir, okChild, okLit)
	}
	if dirA.Bounds == backslashFile.Bounds || childB.Bounds == backslashFile.Bounds {
		t.Fatalf("literal backslash file collided with directory or slash child: dir=%+v child=%+v lit=%+v",
			dirA.Bounds, childB.Bounds, backslashFile.Bounds)
	}
}

func TestOverviewExplicitReduceMotionSectionsToggleInstantly(t *testing.T) {
	openFiles := false
	closed := false
	state := threadpanel.OverviewState{
		Open: map[string]*bool{
			"collaboration": &closed,
			"commits":       &closed,
			"files":         &openFiles,
		},
	}
	data := threadpanel.OverviewData{
		RootPath: "/workspace/repo",
		CommittedFiles: []threadpanel.GitCommitFile{
			{Path: "src/app.go", Added: 5, Deleted: 2},
		},
	}
	builds := 0
	tt := panelTester(t, func() {
		builds++
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		motion.Adopt(motion.Policy{ReduceMotion: true})
		threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{})
	}, 420, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: false}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	disc, ok := tt.AccessByRole(ui.RoleDisclosure, "Committed changes")
	if !ok {
		t.Fatal("missing Committed changes disclosure in Overview")
	}
	tt.ClickAt(ui.Point{X: disc.Bounds.X + 40, Y: disc.Bounds.Y + disc.Bounds.H/2})
	tt.Frame()
	if !openFiles {
		t.Fatal("clicking Files changed did not expand section")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "app.go · +5 −2"); !ok {
		t.Fatal("Overview file tree was not immediately visible on toggle under explicit ReduceMotion")
	}
	if tt.FrameRequested() {
		t.Fatal("Overview section toggle scheduled animation frames under explicit ReduceMotion")
	}
	before := builds
	tt.Advance(60 * time.Millisecond)
	if builds != before {
		t.Fatalf("Overview section toggle ran %d intermediate animation rebuilds under explicit ReduceMotion", builds-before)
	}
}

func TestOverviewCollaborationSlimRowsAndHoverCard(t *testing.T) {
	var state threadpanel.OverviewState
	data := threadpanel.OverviewData{
		Collaborators: []threadpanel.OverviewCollaborator{
			{
				ID:           "root-active",
				Title:        "Active child worker",
				ProviderIcon: icons.Terminal(),
				Tone:         session.Running,
				Duration:     "1m 12s",
				Relation:     session.CollabRelationChildSession,
				Subscription: session.CollabSubscriptionSubscribed,
				DeliveryMode: session.CollabDeliveryQueued,
				Runtime:      session.RuntimeAgent,
				Worktree:     "feat/slim-row",
				Summary:      "Checking trailing alignment across panels.",
				UpdatedText:  "Started · 1m",
				DefaultOpen:  false,
			},
			{
				ID:       "nested-child",
				ParentID: "root-active",
				Title:    "Hidden grandchild",
				Tone:     session.Idle,
			},
			{
				ID:            "done-sub",
				Title:         "Settled subagent",
				ProviderIcon:  icons.Bot(),
				Tone:          session.Unread, // must never render unread; completed shows quiet check
				Completed:     true,
				Duration:      "9m 99s", // must stay hidden inline when completed
				TotalDuration: "46s",
				Relation:      session.CollabRelationSubagent,
				Subscription:  session.CollabSubscriptionSubscribed,
				DeliveryMode:  session.CollabDeliveryImmediate,
				Summary:       "Contrast check finished.",
				UpdatedText:   "Finished · 4m",
			},
		},
	}

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{})
	}, 420, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// 1. Active row shows title, worktree badge, collapsed (+1) count, active duration, and trailing status dot to the right of title.
	titleRect, ok := tt.Find("Active child worker")
	if !ok {
		t.Fatal("missing Active child worker title")
	}
	if !tt.HasText("feat/slim-row") {
		t.Fatalf("missing Worktree badge on Overview collaborator; texts=%v", tt.Texts())
	}
	if !tt.HasText("(+1)") {
		t.Fatalf("missing collapsed (+1) descendant badge on Overview collaborator; texts=%v", tt.Texts())
	}
	durRect, ok := tt.Find("1m 12s")
	if !ok {
		t.Fatalf("missing active-only duration on Overview collaborator; texts=%v", tt.Texts())
	}
	statusRect, ok := tt.Find("Running")
	if !ok {
		t.Fatalf("missing trailing Running status dot; texts=%v", tt.Texts())
	}
	if durRect.X <= titleRect.X || statusRect.X <= durRect.X {
		t.Fatalf("expected [title < duration < trailing status dot], got title=%+v dur=%+v status=%+v",
			titleRect, durRect, statusRect)
	}

	// 2. Completed row hides inline Duration and shows trailing quiet Completed status (never unread).
	if tt.HasText("9m 99s") {
		t.Fatal("completed Overview collaborator must not linger inline Duration")
	}
	settledTitleRect, ok := tt.Find("Settled subagent")
	if !ok {
		t.Fatal("missing Settled subagent title")
	}
	completedRect, ok := tt.Find("Completed")
	if !ok {
		t.Fatalf("expected trailing Completed quiet check on settled collaborator; texts=%v", tt.Texts())
	}
	if completedRect.X <= settledTitleRect.X {
		t.Fatalf("expected trailing Completed check right of title: title=%+v completed=%+v", settledTitleRect, completedRect)
	}

	// 3. Slow left-opening hover card surfaces secondary metadata without cluttering the main row.
	tt.MoveTo(ui.Point{X: titleRect.X + 20, Y: titleRect.Y + titleRect.H/2})
	tt.Frame()
	tt.Advance(hovercard.SlowOpenDelay + 40*time.Millisecond)
	tt.Frame()
	if !tt.HasText("Checking trailing alignment across panels.") || !tt.HasText("Started · 1m") {
		t.Fatalf("expected slow hover card summary and footer on Overview collaborator; texts=%v", tt.Texts())
	}
}

func TestOverviewArtifactOutsideClickKeepsTargetFocus(t *testing.T) {
	var state threadpanel.OverviewState
	data := threadpanel.OverviewData{Artifacts: sampleOverviewData().Artifacts[:1]}
	clicks := 0
	tt := panelTester(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			ui.Button("Outside").OnClick(func() { clicks++ })
			threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{})
		})
	}, 440, 540, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Artifact details: Review specification"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !state.ArtifactDetailsOpen("specification") {
		t.Fatal("artifact details did not open")
	}
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if state.ArtifactDetailsOpen("specification") || clicks != 1 || !tt.Focused("Outside") {
		t.Fatalf("outside press left open=%v clicks=%d focus=%v", state.ArtifactDetailsOpen("specification"), clicks, tt.Focused("Outside"))
	}
}

func TestOverviewVisibilityDoesNotReplayExpandedGroups(t *testing.T) {
	state := threadpanel.OverviewState{CollaborationOpen: map[string]*bool{"parent": new(true)}}
	data := threadpanel.OverviewData{Collaborators: []threadpanel.OverviewCollaborator{
		{ID: "parent", Title: "Parent", Tone: session.Idle},
		{ID: "child", Title: "Child", ParentID: "parent", Tone: session.Idle},
	}}
	tt := panelTester(t, func() {
		threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{})
	}, 440, 540)
	tt.Advance(time.Second)
	if !tt.HasText("Child") || tt.Animating() {
		t.Fatal("expected an idle expanded group")
	}
	for _, hidden := range []bool{true, false} {
		tt.SetWindowHidden(hidden)
		tt.Frame()
		if tt.Animating() || (!hidden && !tt.HasText("Child")) {
			t.Fatalf("hidden=%v animating=%v child=%v", hidden, tt.Animating(), tt.HasText("Child"))
		}
	}
}

func TestOverviewFileSelectionFromHost(t *testing.T) {
	open := true
	state := threadpanel.OverviewState{
		Open:     map[string]*bool{"files": &open},
		Selected: map[string]string{"files": "src/a.go"},
	}
	d := threadpanel.OverviewData{CommittedFiles: []threadpanel.GitCommitFile{
		{Path: "src/a.go", Added: 3, Deleted: 1},
		{Path: "src/b.go", Added: 3, Deleted: 1},
	}}
	tt := panelTester(t, func() {
		threadpanel.Overview(&state, ui.NewSignal(&d), threadpanel.OverviewOptions{OnSelectFile: func(string) { t.Error("echoed host selection") }})
	}, 420, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	for _, name := range []string{"a.go", "b.go"} {
		if name == "b.go" {
			state.Selected["files"] = "src/b.go"
			state.Refresh()
		}
		tt.Frame()
		row, ok := tt.AccessByRole(ui.RoleTreeItem, name+" · +3 −1")
		if !ok || !row.Selected || state.Selected["files"] != "src/"+name {
			t.Errorf("host selection for %s: row=%v selected=%v state=%q", name, ok, row.Selected, state.Selected["files"])
		}
	}
}

func TestOverviewFileHostRevertsClick(t *testing.T) {
	for _, original := range []string{"", "src/a.go"} {
		t.Run(original, func(t *testing.T) {
			open := true
			state := threadpanel.OverviewState{Open: map[string]*bool{"files": &open}, Selected: map[string]string{"files": original}}
			d := threadpanel.OverviewData{CommittedFiles: []threadpanel.GitCommitFile{
				{Path: "src/a.go", Added: 1}, {Path: "src/b.go", Added: 1},
			}}
			tt := panelTester(t, func() { threadpanel.Overview(&state, ui.NewSignal(&d), threadpanel.OverviewOptions{}) }, 420, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()
			const target = "b.go · +1 −0"
			b, ok := tt.AccessByRole(ui.RoleTreeItem, target)
			if !ok {
				t.Fatal("missing b.go", tt.Texts())
			}
			tt.ClickAt(ui.Point{X: b.Bounds.X + 40, Y: b.Bounds.Center().Y})
			if state.Selected["files"] != "src/b.go" {
				t.Fatal("click did not select b.go")
			}
			state.Selected["files"] = original
			state.Refresh()
			tt.Frame()
			b, ok = tt.AccessByRole(ui.RoleTreeItem, target)
			a, found := tt.AccessByRole(ui.RoleTreeItem, "a.go · +1 −0")
			if !ok || !found || b.Selected || a.Selected != (original != "") || state.Selected["files"] != original {
				t.Error("host could not undo user selection")
			}
		})
	}
}

func TestOverviewSamePathDirectoryAndFileSelection(t *testing.T) {
	for _, section := range []string{"files", "uncommitted"} {
		t.Run(section, func(t *testing.T) {
			open := true
			var selected []string
			st := threadpanel.OverviewState{Open: map[string]*bool{section: &open}}
			files := []threadpanel.GitCommitFile{
				{Path: "docs", Deleted: 12},
				{Path: "docs/start.md", Added: 5},
			}
			d := threadpanel.OverviewData{CommittedFiles: files}
			if section == "uncommitted" {
				d.CommittedFiles, d.UncommittedFiles = nil, files
			}
			src := ui.NewSignal(&d)
			tt := panelTester(t, func() {
				threadpanel.Overview(&st, src, threadpanel.OverviewOptions{
					OnSelectFile: func(p string) { selected = append(selected, p) },
				})
			}, 420, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()

			row := func(name string) ui.AccessInfo {
				t.Helper()
				r, ok := tt.AccessByRole(ui.RoleTreeItem, name)
				if !ok {
					t.Fatalf("missing %s", name)
				}
				return r
			}

			const dir, file = "docs · 1", "docs · +0 −12"

			b := row(dir).Bounds
			tt.ClickAt(ui.Point{X: b.X + 48, Y: b.Center().Y})
			tt.Frame()
			if !row(dir).Selected || row(file).Selected || st.Selected[section] != "docs" {
				t.Fatalf("before refresh: dir=%v file=%v state=%q", row(dir).Selected, row(file).Selected, st.Selected[section])
			}

			st.Refresh()
			tt.Frame()
			if !row(dir).Selected || row(file).Selected {
				t.Errorf("after refresh: dir=%v file=%v state=%q", row(dir).Selected, row(file).Selected, st.Selected[section])
			}
			if len(selected) != 0 {
				t.Fatalf("before file click: %v", selected)
			}

			b = row(file).Bounds
			tt.ClickAt(ui.Point{X: b.X + 48, Y: b.Center().Y})
			tt.Frame()
			if len(selected) != 1 || selected[0] != "docs" {
				t.Fatalf("after file click: %v", selected)
			}

			// Removing the selected file must clear selection rather than falling back to the same-named directory.
			next := threadpanel.OverviewData{}
			if section == "uncommitted" {
				next.UncommittedFiles = files[1:]
			} else {
				next.CommittedFiles = files[1:]
			}
			src.Set(&next)
			tt.Frame()
			if row(dir).Selected || st.Selected[section] != "" {
				t.Fatalf("removed file fell back to directory: dir=%v state=%q", row(dir).Selected, st.Selected[section])
			}
		})
	}
}

func TestOverviewDirectoryRemovedLeavesPlainFileUnselected(t *testing.T) {
	for _, section := range []string{"files", "uncommitted"} {
		t.Run(section, func(t *testing.T) {
			open := true
			st := threadpanel.OverviewState{Open: map[string]*bool{section: &open}}
			files := []threadpanel.GitCommitFile{
				{Path: "docs", Deleted: 12},
				{Path: "docs/start.md", Added: 5},
			}
			d := threadpanel.OverviewData{CommittedFiles: files}
			if section == "uncommitted" {
				d.CommittedFiles, d.UncommittedFiles = nil, files
			}
			src := ui.NewSignal(&d)
			tt := panelTester(t, func() {
				threadpanel.Overview(&st, src, threadpanel.OverviewOptions{})
			}, 420, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()

			row := func(name string) ui.AccessInfo {
				t.Helper()
				r, ok := tt.AccessByRole(ui.RoleTreeItem, name)
				if !ok {
					t.Fatalf("missing %s", name)
				}
				return r
			}
			const dir, file = "docs · 1", "docs · +0 −12"

			b := row(dir).Bounds
			tt.ClickAt(ui.Point{X: b.X + 48, Y: b.Center().Y})
			tt.Frame()
			if !row(dir).Selected || st.Selected[section] != "docs" {
				t.Fatalf("dir not selected: dir=%v state=%q", row(dir).Selected, st.Selected[section])
			}

			// Remove the only child file so directory "docs" disappears and only plain file "docs" remains.
			next := threadpanel.OverviewData{}
			if section == "uncommitted" {
				next.UncommittedFiles = files[:1]
			} else {
				next.CommittedFiles = files[:1]
			}
			src.Set(&next)
			tt.Frame()
			if row(file).Selected || st.Selected[section] != "" {
				t.Fatalf("removed directory left stale selection or selected file: file=%v state=%q", row(file).Selected, st.Selected[section])
			}
			st.Refresh()
			tt.Frame()
			if row(file).Selected || st.Selected[section] != "" {
				t.Fatalf("refresh after removed directory selected file: file=%v state=%q", row(file).Selected, st.Selected[section])
			}
		})
	}
}
