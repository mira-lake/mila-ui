package workbench

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestNavStateSoftHiddenProjectsPreserveStateAndReorder(t *testing.T) {
	var d navState
	d.init("en")

	records := defaultWorkbenchProjects("en")
	// Hide the first project (studio-app) from the sidebar tree.
	records[0].Hidden = true
	d.setHiddenProjects(records)

	visible := d.visibleProjects()
	if len(visible) != 2 || visible[0].ID != "wb-proj-code" || visible[1].ID != "wb-proj-notes" {
		t.Fatalf("visibleProjects with studio-app hidden = %+v, want [wb-proj-code wb-proj-notes]", visible)
	}
	// Authoritative d.projects still retains studio-app and its sessions/worktrees.
	if orig := d.findProjectByID("wb-proj-ui"); orig == nil || len(orig.Worktrees) != 4 {
		t.Fatalf("hidden project lost authoritative sidebar config: %+v", orig)
	}
	// Disclosure pointer binds back directly to authoritative d.projects.
	if visible[0].Open == nil {
		t.Fatal("expected visible project Open pointer bound to authoritative Expanded")
	}
	*visible[0].Open = false
	if d.projects[1].Expanded {
		t.Fatal("toggling visible project Open pointer did not update authoritative Expanded")
	}

	// Reordering visible index 1 (wb-proj-notes) to visible index 0 moves it before wb-proj-code while preserving studio-app.
	d.reorderVisibleProject(visible, "wb-proj-notes", 0)
	if d.projects[0].ID != "wb-proj-ui" || d.projects[1].ID != "wb-proj-notes" || d.projects[2].ID != "wb-proj-code" {
		t.Fatalf("authoritative order after visible reorder = [%s %s %s]", d.projects[0].ID, d.projects[1].ID, d.projects[2].ID)
	}

	// Unhiding studio-app restores all 3 projects cleanly.
	records[0].Hidden = false
	d.setHiddenProjects(records)
	if got := d.visibleProjects(); len(got) != 3 {
		t.Fatalf("visibleProjects after unhide = %d, want 3", len(got))
	}
}

// Launch from the owning window so the working indicator receives the test clock.
// Check the launch result in the same event, before a reduced-motion
// transition can close the form and clear the launched session ID.
func projectLaunchTester(t *testing.T, state *State, height float32) (*ui.Tester, func(func())) {
	t.Helper()
	var post func(func())
	tt := newWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		post = ui.Current().Post
		state.View(Host{Chrome: ChromeWindows})
	}, 1280, height, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	return tt, func(event func()) {
		t.Helper()
		post(event)
		tt.Frame()
	}
}

func TestNewSessionDriftBaselineWiringAndAutoWorktreeSlug(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)

	tt, inWindow := projectLaunchTester(t, s, 800)
	tt.SetLocale("en")
	tt.Frame()

	// 1. Drift baseline selection on node-west wires chosen baseline ("node:node-west" vs "remote") into launch worktree/session metadata.
	s.openNewSession("en", "wb-proj-ui", "")
	if s.newSession.nodeID != "node-west" || s.newSession.driftBaselineID != "node:node-west" {
		t.Fatalf("initial studio-app launch state: node=%q drift=%q", s.newSession.nodeID, s.newSession.driftBaselineID)
	}
	s.newSession.driftBaselineID = "remote"
	s.newSession.newWorktreeBase = ""
	s.newSession.worktreeTarget = launchWorktreeNew
	s.newSession.newWorktreeName = "sa-remote-check"
	inWindow(func() {
		s.commitNewSessionLaunch("en", composer.SubmitEvent{Text: "check remote baseline"})
		sessID := s.newSession.launchedSessionID
		meta := s.nav.sessionMeta[sessID]
		if meta == nil {
			t.Fatalf("missing sessionMeta for launched session %q", sessID)
		}
		foundBaseline := ""
		for _, f := range meta.fields {
			if f.Label == "Baseline" {
				foundBaseline = f.Value
			}
		}
		if foundBaseline != "origin/main" {
			t.Fatalf("launched session Baseline field = %q, want origin/main", foundBaseline)
		}
	})
	// Verify local node:node-west baseline also wires through cleanly.
	s.openNewSession("en", "wb-proj-ui", "")
	s.newSession.driftBaselineID = "node:node-west"
	s.newSession.newWorktreeBase = "node:node-west"
	s.newSession.worktreeTarget = launchWorktreeNew
	s.newSession.newWorktreeName = "sa-local-check"
	inWindow(func() {
		s.commitNewSessionLaunch("en", composer.SubmitEvent{Text: "check local baseline"})
		metaLocal := s.nav.sessionMeta[s.newSession.launchedSessionID]
		foundLocal := ""
		for _, f := range metaLocal.fields {
			if f.Label == "Baseline" {
				foundLocal = f.Value
			}
		}
		if foundLocal != "node-west/main" {
			t.Fatalf("launched session local Baseline field = %q, want node-west/main", foundLocal)
		}
	})

	// 2. Global project with CJK display Name uses ASCII Slug for auto-clone path and defaults unmaterialized node to launchWorktreeNew.
	cjkRec := projectRecord{
		ID:                "wb-proj-cjk",
		Name:              "设计系统",
		Slug:              "design-sys",
		Prefix:            "dsys",
		Kind:              projectKindGit,
		Scope:             projectScopeGlobal,
		RemoteURL:         "git@github.com:acme/design-sys.git",
		DefaultBaseBranch: "main",
		Nodes: []projectNodeBinding{
			{NodeID: "node-west", Path: "~/workspaces/design-sys", Materialized: true, DefaultBranch: "main"},
		},
	}
	s.projectRecords = append(s.projectRecords, cjkRec)
	s.syncSavedProject("en", cjkRec)

	s.openNewSession("en", "wb-proj-cjk", "")
	s.newSession.nodeID = "workstation-a"
	s.onLaunchNodeChanged("en")
	if s.newSession.worktreeTarget != launchWorktreeNew {
		t.Fatalf("unmaterialized Global node workstation-a worktreeTarget = %q, want %q", s.newSession.worktreeTarget, launchWorktreeNew)
	}
	inWindow(func() {
		s.commitNewSessionLaunch("en", composer.SubmitEvent{Text: "launch on windows"})
	})
	updated, ok := findProjectRecord(s.projectRecords, "wb-proj-cjk")
	if !ok {
		t.Fatal("missing wb-proj-cjk after launch")
	}
	if b, found := updated.bindingForNode("workstation-a"); !found || b.Path != `C:\workspaces\design-sys` {
		t.Fatalf("auto-cloned workstation-a binding = (%v, %+v), want C:\\workspaces\\design-sys (ASCII slug, Windows separator)", found, b)
	}

	// 3. Clone mode parent folder resolution appends repoSlug cleanly.
	fs := newWorkbenchNodeFS()
	if got := fs.resolveCloneDestination("node-west", "~/notes", "my-tool"); got != "~/notes/my-tool" {
		t.Fatalf("resolveCloneDestination(~/notes, my-tool) = %q, want ~/notes/my-tool", got)
	}
	if got := fs.resolveCloneDestination("workstation-a", `C:\workspaces`, "win-tool"); got != `C:\workspaces\win-tool` {
		t.Fatalf("resolveCloneDestination(C:\\workspaces, win-tool) = %q, want C:\\workspaces\\win-tool", got)
	}
}

func TestWorkbenchStateAndLaunchContracts(t *testing.T) {
	nodes := defaultWorkbenchNodes()

	t.Run("Reopen Edit Config assigns unique automation item IDs", func(t *testing.T) {
		projects := defaultWorkbenchProjects("zh-Hans")
		var st projectManagerState
		t.Cleanup(st.close)

		st.openEditDialog(projects[0], nodes)
		st.Draft.NewActionName = "Lint"
		st.Draft.NewActionCommand = "golangci-lint run"
		if !st.Draft.addQuickAction() {
			t.Fatal("first addQuickAction failed")
		}
		st.Draft.NewSymlinkTarget = "cache-a"
		st.Draft.NewSymlinkSource = "~/notes/cache-a"
		if !st.Draft.addSymlink() {
			t.Fatal("first addSymlink failed")
		}
		if _, ok := st.saveDraft(&projects, nodes, "zh-Hans"); !ok {
			t.Fatalf("first saveDraft failed: %q", st.Draft.Error)
		}

		// Reopen Edit Config and add a second action & symlink; IDs must NOT collide with round 1!
		st.openEditDialog(projects[0], nodes)
		st.Draft.NewActionName = "Bench"
		st.Draft.NewActionCommand = "go test -bench=."
		if !st.Draft.addQuickAction() {
			t.Fatal("second addQuickAction failed")
		}
		st.Draft.NewSymlinkTarget = "cache-b"
		st.Draft.NewSymlinkSource = "~/notes/cache-b"
		if !st.Draft.addSymlink() {
			t.Fatal("second addSymlink failed")
		}
		qas := st.Draft.Automation.QuickActions
		if len(qas) < 4 {
			t.Fatalf("expected >=4 quick actions, got %+v", qas)
		}
		id1, id2 := qas[len(qas)-2].ID, qas[len(qas)-1].ID
		if id1 == id2 {
			t.Fatalf("duplicate QuickAction ID across reopen: %q == %q", id1, id2)
		}
		syms := st.Draft.Automation.Symlinks
		if len(syms) < 2 || syms[0].ID == syms[1].ID {
			t.Fatalf("duplicate Symlink ID across reopen: %+v", syms)
		}
		st.Draft.removeQuickAction(id2)
		st.Draft.removeSymlink(syms[1].ID)
		if len(st.Draft.Automation.QuickActions) != len(qas)-1 {
			t.Fatalf("removing second QuickAction deleted more than one item: %+v", st.Draft.Automation.QuickActions)
		}
		if len(st.Draft.Automation.Symlinks) != 1 || st.Draft.Automation.Symlinks[0].TargetPath != "cache-a" {
			t.Fatalf("removing second Symlink did not preserve first: %+v", st.Draft.Automation.Symlinks)
		}
	})

	t.Run("Global same-remote on already-bound node is rejected without clobbering binding or FS", func(t *testing.T) {
		projects := defaultWorkbenchProjects("zh-Hans")
		var st projectManagerState
		t.Cleanup(st.close)

		// Directory mode: node-east already bound to ~/workspaces/studio-app; adding ~/workspaces/studio-app-mirror must fail.
		st.openNewDialog(nodes)
		st.Draft.NodeID = "node-east"
		st.Draft.Path = "~/workspaces/studio-app-mirror"
		if dedup := st.currentAddDedup(projects); dedup.Kind != projectDedupNodeAlreadyBound {
			t.Fatalf("expected projectDedupNodeAlreadyBound, got %+v", dedup)
		}
		if _, ok := st.saveDraft(&projects, nodes, "zh-Hans"); ok {
			t.Fatal("saveExistingDraft should reject second checkout on already-bound node")
		}
		if st.Draft.Error == "" {
			t.Fatal("expected clear error message for already-bound node")
		}
		if b, ok := projects[0].bindingForNode("node-east"); !ok || b.Path != "~/workspaces/studio-app" {
			t.Fatalf("existing node-east binding was clobbered: ok=%v b=%+v", ok, b)
		}

		// Clone mode: HTTPS equivalent of studio-app remote onto already-bound node-west must fail BEFORE cloning to disk.
		st.openNewDialog(nodes)
		st.Draft.AddMode = projectAddModeClone
		st.Draft.NodeID = "node-west"
		st.Draft.CloneURL = "https://github.com/acme/studio-app.git"
		st.Draft.Path = "~/workspaces/studio-app-extra"
		st.Draft.PathEdited = true
		if _, ok := st.saveDraft(&projects, nodes, "zh-Hans"); ok {
			t.Fatal("saveCloneDraft should reject clone of same remote on already-bound node")
		}
		if insp := st.ensureFS().inspectDirOnNode("node-west", "~/workspaces/studio-app-extra"); insp.Kind != dirInspectNotFound {
			t.Fatalf("rejected clone wrote directory to FS: %+v", insp)
		}
		if b, ok := projects[0].bindingForNode("node-west"); !ok || b.Path != "~/workspaces/studio-app" {
			t.Fatalf("existing node-west binding was clobbered: ok=%v b=%+v", ok, b)
		}

		// Unbind cleans up stale NodeOverrides for the removed node.
		if !st.unbindProjectNode(&projects, "wb-proj-ui", "node-west") {
			t.Fatal("unbindProjectNode(node-west) failed")
		}
		if _, stillHasOverride := projects[0].NodeOverrides["node-west"]; stillHasOverride {
			t.Fatal("unbindProjectNode left stale NodeOverrides for node-west")
		}
	})

	t.Run("Closed Add Project dialog performs zero FS probes across steady frames", func(t *testing.T) {
		projects := defaultWorkbenchProjects("zh-Hans")
		var st projectManagerState
		t.Cleanup(st.close)
		st.DialogOpen = false
		st.Draft.NodeID = "node-west"
		st.Draft.Path = "~/workspaces/studio-app"

		tt := newWorkbenchTester(t, func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceDark))
			renderProjectFormDialog(&st, &projects, nodes, ui.Current().Locale(), true, nil, nil)
		}, 900, 700, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		before := st.ensureFS().inspectCount
		for range 30 {
			tt.Frame()
		}
		if after := st.ensureFS().inspectCount; after != before {
			t.Fatalf("closed Add Project dialog probed FS %d times across 30 idle frames", after-before)
		}
	})

	t.Run("On-demand clone failure aborts cleanly while matching-remote directory reuses", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		tt, inWindow := projectLaunchTester(t, s, 820)
		tt.SetLocale("zh-Hans")
		tt.Frame()

		// Conflicting repo already occupies ~/workspaces/render-lab on node-east (acme/render-lab.git != acme/conflict-lab.git).
		conflictProj := projectRecord{
			ID:                "wb-proj-conflict",
			Name:              "conflict-lab",
			Slug:              "render-lab",
			Prefix:            "cl",
			Kind:              projectKindGit,
			Scope:             projectScopeGlobal,
			RemoteURL:         "git@github.com:acme/conflict-lab.git",
			DefaultBaseBranch: "main",
			Nodes: []projectNodeBinding{
				{NodeID: "node-west", Path: "~/workspaces/conflict-lab", Materialized: true, DefaultBranch: "main"},
			},
		}
		s.projectRecords = append(s.projectRecords, conflictProj)
		s.syncSavedProject("zh-Hans", conflictProj)

		s.openNewSession("zh-Hans", "wb-proj-conflict", "")
		s.newSession.nodeID = "node-east"
		s.onLaunchNodeChanged("zh-Hans")
		s.newSession.composer.ReplaceDraft("important unsent prompt")
		beforeSessions := len(s.nav.findProjectByID("wb-proj-conflict").Worktrees)

		inWindow(func() {
			s.commitNewSessionLaunch("zh-Hans", composer.SubmitEvent{Text: "important unsent prompt"})
		})
		if !s.newSession.open || s.newSession.active {
			t.Fatalf("failed on-demand clone must stay on launch form: open=%v active=%v", s.newSession.open, s.newSession.active)
		}
		if s.newSession.launchError == "" {
			t.Fatal("failed on-demand clone must set launchError")
		}
		if got := s.newSession.composer.Text; got != "important unsent prompt" {
			t.Fatalf("failed on-demand clone lost composer draft: got %q", got)
		}
		if updated, _ := findProjectRecord(s.projectRecords, "wb-proj-conflict"); updated != nil {
			if _, bound := updated.bindingForNode("node-east"); bound {
				t.Fatal("failed on-demand clone must not bind node-east")
			}
		}
		if len(s.nav.findProjectByID("wb-proj-conflict").Worktrees) != beforeSessions {
			t.Fatal("failed on-demand clone must not create worktrees or sessions")
		}

		// Matching remote already on node-east at ~/workspaces/render-lab reuses cleanly.
		reuseProj := projectRecord{
			ID:                "wb-proj-reuse",
			Name:              "render-lab-global",
			Slug:              "render-lab",
			Prefix:            "rl",
			Kind:              projectKindGit,
			Scope:             projectScopeGlobal,
			RemoteURL:         "git@github.com:acme/render-lab.git",
			DefaultBaseBranch: "develop",
			Nodes: []projectNodeBinding{
				{NodeID: "node-west", Path: "~/workspaces/render-lab-node-west", Materialized: true, DefaultBranch: "develop"},
			},
		}
		s.projectRecords = append(s.projectRecords, reuseProj)
		s.syncSavedProject("zh-Hans", reuseProj)
		s.openNewSession("zh-Hans", "wb-proj-reuse", "")
		s.newSession.nodeID = "node-east"
		s.onLaunchNodeChanged("zh-Hans")
		tt.Frame()
		inWindow(func() {
			s.commitNewSessionLaunch("zh-Hans", composer.SubmitEvent{Text: "reuse existing checkout"})
			if !s.newSession.active || s.newSession.launchError != "" {
				t.Fatalf("matching-remote reuse failed: active=%v err=%q", s.newSession.active, s.newSession.launchError)
			}
		})
		tt.Frame()
		if s.newSession.open {
			t.Fatal("expected New Session to close after reduced-motion launch transition")
		}
		if updated, _ := findProjectRecord(s.projectRecords, "wb-proj-reuse"); updated != nil {
			if b, ok := updated.bindingForNode("node-east"); !ok || b.Path != "~/workspaces/render-lab" {
				t.Fatalf("matching-remote reuse did not bind ~/workspaces/render-lab: ok=%v b=%+v", ok, b)
			}
		}
	})

	t.Run("Manual branch/path collision rejected and AutoValue preview matches committed branch", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		tt, inWindow := projectLaunchTester(t, s, 820)
		tt.SetLocale("zh-Hans")
		tt.Frame()

		// Launch feat/a on node-west -> succeeds.
		s.openNewSession("zh-Hans", "wb-proj-ui", "")
		s.newSession.nodeID = "node-west"
		s.newSession.worktreeTarget = launchWorktreeNew
		s.newSession.newWorktreeName = "feat/a"
		inWindow(func() {
			s.commitNewSessionLaunch("zh-Hans", composer.SubmitEvent{Text: "first"})
			if !s.newSession.active || s.newSession.launchError != "" {
				t.Fatalf("initial feat/a launch failed: active=%v err=%q", s.newSession.active, s.newSession.launchError)
			}
		})
		wtCountAfterFirst := len(s.nav.findProjectByID("wb-proj-ui").Worktrees)

		// Duplicate branch feat/a -> rejected.
		s.openNewSession("zh-Hans", "wb-proj-ui", "")
		s.newSession.nodeID = "node-west"
		s.newSession.worktreeTarget = launchWorktreeNew
		s.newSession.newWorktreeName = "feat/a"
		inWindow(func() {
			s.commitNewSessionLaunch("zh-Hans", composer.SubmitEvent{Text: "dup"})
		})
		if s.newSession.active || !s.newSession.open || s.newSession.launchError == "" {
			t.Fatalf("duplicate branch feat/a should be rejected: active=%v open=%v err=%q", s.newSession.active, s.newSession.open, s.newSession.launchError)
		}

		// Slug-colliding branch feat-a -> shares same worktree path as feat/a -> rejected.
		s.newSession.newWorktreeName = "feat-a"
		inWindow(func() {
			s.commitNewSessionLaunch("zh-Hans", composer.SubmitEvent{Text: "slug collide"})
		})
		if s.newSession.active || !s.newSession.open || s.newSession.launchError == "" {
			t.Fatalf("path-colliding branch feat-a should be rejected: active=%v open=%v err=%q", s.newSession.active, s.newSession.open, s.newSession.launchError)
		}

		// Windows case-insensitive branch collision on workstation-a (existing feat/nav-bar).
		s.newSession.nodeID = "workstation-a"
		s.newSession.worktreeTarget = launchWorktreeNew
		s.newSession.newWorktreeName = "Feat/Nav-Bar"
		inWindow(func() {
			s.commitNewSessionLaunch("zh-Hans", composer.SubmitEvent{Text: "win case collide"})
		})
		if s.newSession.active || !s.newSession.open || s.newSession.launchError == "" {
			t.Fatalf("Windows case-insensitive branch collision Feat/Nav-Bar should be rejected: active=%v open=%v err=%q", s.newSession.active, s.newSession.open, s.newSession.launchError)
		}
		if len(s.nav.findProjectByID("wb-proj-ui").Worktrees) != wtCountAfterFirst {
			t.Fatal("rejected branch collisions created unexpected worktrees")
		}

		// AutoValue preview branch matches committed branch even when base auto name is occupied.
		s.openNewSession("zh-Hans", "wb-proj-ui", "")
		s.newSession.nodeID = "node-west"
		s.newSession.worktreeTarget = launchWorktreeNew
		s.newSession.newWorktreeName = ""
		proj, _ := findProjectRecord(s.projectRecords, "wb-proj-ui")
		firstPreview := s.uniqueAutoWorktreeBranch(*proj, "node-west")
		// Occupy that exact branch first, then compute the new preview and commit with empty manual name.
		s.newSession.newWorktreeName = firstPreview
		inWindow(func() {
			s.commitNewSessionLaunch("zh-Hans", composer.SubmitEvent{Text: "occupy"})
		})

		s.openNewSession("zh-Hans", "wb-proj-ui", "")
		s.newSession.nodeID = "node-west"
		s.newSession.worktreeTarget = launchWorktreeNew
		s.newSession.newWorktreeName = ""
		s.newSession.newWorktreeAutoSeq = 0
		proj, _ = findProjectRecord(s.projectRecords, "wb-proj-ui")
		preview := s.uniqueAutoWorktreeBranch(*proj, "node-west")
		if preview == firstPreview {
			t.Fatalf("uniqueAutoWorktreeBranch returned already-occupied branch %q", preview)
		}
		inWindow(func() {
			s.commitNewSessionLaunch("zh-Hans", composer.SubmitEvent{Text: "auto"})
			if !s.newSession.active || s.newSession.launchError != "" {
				t.Fatalf("auto worktree launch failed: active=%v err=%q", s.newSession.active, s.newSession.launchError)
			}
			var launchedBranch string
			for _, wt := range s.nav.findProjectByID("wb-proj-ui").Worktrees {
				for _, sess := range wt.Sessions {
					if sess.ID == s.newSession.launchedSessionID {
						launchedBranch = wt.Branch
						break
					}
				}
			}
			if launchedBranch != preview {
				t.Fatalf("committed auto worktree branch = %q, want %q", launchedBranch, preview)
			}
		})
	})

	t.Run("Global-to-Single demotion reconciles nav worktrees without re-homing dropped node sessions", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		tt := newWorkbenchTester(t, func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceDark))
			s.View(Host{Chrome: ChromeWindows})
		}, 1280, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("zh-Hans")
		tt.Frame()

		// Initially wb-sess-shell (on node-west) is selected.
		if s.nav.selectedID != "wb-sess-shell" {
			t.Fatalf("expected initial selection wb-sess-shell, got %q", s.nav.selectedID)
		}
		s.projectMgr.openEditDialog(s.projectRecords[0], s.nodes)
		s.projectMgr.Draft.Scope = projectScopeSingleNode
		s.projectMgr.Draft.KeepNodeID = "workstation-a"
		saved, ok := s.projectMgr.saveDraft(&s.projectRecords, s.nodes, "zh-Hans")
		if !ok {
			t.Fatalf("save demotion failed: %q", s.projectMgr.Draft.Error)
		}
		s.syncSavedProject("zh-Hans", saved)

		navProj := s.nav.findProjectByID("wb-proj-ui")
		if navProj == nil {
			t.Fatal("missing wb-proj-ui in nav")
		}
		hasMainWorkstationA, hasNavWorkstationA := false, false
		for _, wt := range navProj.Worktrees {
			if wt.Node != "workstation-a" {
				t.Fatalf("dropped node worktree survived demotion: %+v", wt)
			}
			for _, sess := range wt.Sessions {
				if sess.ID == "wb-sess-shell" || sess.ID == "wb-sess-contrast" || sess.ID == "wb-sess-clip" {
					t.Fatalf("session %q from dropped node was re-homed onto workstation-a", sess.ID)
				}
			}
			if wt.Primary {
				hasMainWorkstationA = true
			}
			if wt.ID == "wb-wt-ui-nav" {
				hasNavWorkstationA = true
			}
		}
		if !hasMainWorkstationA || !hasNavWorkstationA {
			t.Fatalf("expected clean primary workstation-a worktree and surviving feat/nav-bar; got %+v", navProj.Worktrees)
		}
		if s.nav.selectedID == "wb-sess-shell" {
			t.Fatal("selectedID stayed on retired node-west session wb-sess-shell")
		}
	})

	t.Run("Leaving Project Config closes edit state and never pops fallback dialog", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		tt := newWorkbenchTester(t, func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceDark))
			s.View(Host{Chrome: ChromeWindows})
		}, 1280, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("zh-Hans")
		tt.Frame()

		s.openProjectsManager("zh-Hans")
		s.projectMgr.openEditDialog(s.projectRecords[0], s.nodes)
		tt.Frame()
		if !s.showProjects || !s.projectMgr.DialogOpen || s.projectMgr.Draft.EditingID != "wb-proj-ui" {
			t.Fatal("expected full-pane Project Config open")
		}
		// Navigate away via Command Palette to Archived.
		s.handlePaletteChoice("zh-Hans", "act:open-archived")
		tt.Frame()
		if s.showProjects || s.projectMgr.DialogOpen || s.projectMgr.Draft.EditingID != "" {
			t.Fatalf("Edit Config stayed open after leaving Projects Manager: show=%v open=%v edit=%q", s.showProjects, s.projectMgr.DialogOpen, s.projectMgr.Draft.EditingID)
		}
		if tt.HasText("保存更改") {
			t.Fatal("fallback Configure Project modal popped up on Archived route")
		}
	})

	t.Run("Restoring archived session of removed project restores projectRecord and New Session target", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		tt := newWorkbenchTester(t, func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceDark))
			s.View(Host{Chrome: ChromeWindows})
		}, 1280, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("zh-Hans")
		tt.Frame()

		// Remove docs-site (wb-proj-code), which has archived session wb-arch-stream-eof.
		if snap, ok := findProjectRecord(s.projectRecords, "wb-proj-code"); ok {
			s.projectMgr.rememberRemovedProject(snap.clone())
		}
		removeProjectByID(&s.projectRecords, "wb-proj-code")
		s.syncRemovedProject("wb-proj-code")
		if _, exists := findProjectRecord(s.projectRecords, "wb-proj-code"); exists {
			t.Fatal("wb-proj-code should be removed from projectRecords")
		}

		// Restore archived session -> project returns to BOTH nav AND projectRecords!
		s.restoreArchivedSessions("zh-Hans", []string{"wb-arch-stream-eof"})
		rec, exists := findProjectRecord(s.projectRecords, "wb-proj-code")
		if !exists || rec.Hidden || rec.RemoteURL != "git@github.com:acme/docs-site.git" {
			t.Fatalf("restoring archived session did not restore projectRecord: exists=%v rec=%+v", exists, rec)
		}
		s.openNewSession("zh-Hans", "wb-proj-code", "")
		if s.newSession.projectID != "wb-proj-code" {
			t.Fatalf("New Session projectID = %q, want wb-proj-code", s.newSession.projectID)
		}
	})

	t.Run("Locale switch migrates untouched built-in draft names without clobbering custom edits", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		tt := newWorkbenchTester(t, func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceDark))
			s.View(Host{Chrome: ChromeWindows})
		}, 1280, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("zh-Hans")
		tt.Frame()

		// Open Edit Config on Daily notes (untouched default name), switch locale to en.
		s.openProjectsManager("zh-Hans")
		s.projectMgr.openEditDialog(s.projectRecords[2], s.nodes)
		tt.SetLocale("en")
		tt.Frame()
		if s.projectMgr.Draft.Name != "Daily notes" {
			t.Fatalf("untouched built-in Draft.Name = %q after locale switch, want Daily notes", s.projectMgr.Draft.Name)
		}

		// Open Edit Config on studio-app in en, customize qa-dev while leaving qa-test untouched, switch to zh-Hans.
		s.projectMgr.openEditDialog(s.projectRecords[0], s.nodes)
		s.projectMgr.Draft.Automation.QuickActions[0].Name = "Custom Vite"
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if s.projectMgr.Draft.Automation.QuickActions[0].Name != "Custom Vite" {
			t.Fatalf("custom qa-dev name clobbered on locale switch: %q", s.projectMgr.Draft.Automation.QuickActions[0].Name)
		}
		if s.projectMgr.Draft.Automation.QuickActions[1].Name != "快检测试" {
			t.Fatalf("untouched qa-test did not migrate to zh-Hans: %q", s.projectMgr.Draft.Automation.QuickActions[1].Name)
		}
	})
}
