package workbench

import (
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

func defaultWorkbenchNodes() []nodeHostInfo {
	return []nodeHostInfo{
		{ID: "node-west", Label: "node-west", DefaultRoot: "~/workspaces", Online: true},
		{ID: "node-east", Label: "node-east", DefaultRoot: "~/workspaces", Online: true},
		{ID: "workstation-a", Label: "workstation-a", DefaultRoot: `C:\workspaces`, Online: true},
		{ID: "node-b", Label: "node-b", DefaultRoot: "~/workspaces", Online: true},
	}
}

func defaultWorkbenchProjects(locale string) []projectRecord {
	return []projectRecord{
		{
			ID:                "wb-proj-ui",
			Name:              "studio-app",
			Slug:              "studio-app",
			Prefix:            "sa",
			Kind:              projectKindGit,
			Scope:             projectScopeGlobal,
			RemoteURL:         "git@github.com:acme/studio-app.git",
			DefaultBaseBranch: "main",
			Automation: projectAutomationConfig{
				CopyPatterns: []string{".env", ".env.local"},
				Hooks: projectHooksConfig{
					SetupCommand:       "pnpm install",
					TeardownTimeoutSec: defaultTeardownTimeout,
				},
				QuickActions: []projectQuickAction{
					{
						ID:            "qa-dev",
						Name:          wbText(locale, "开发服", "Dev server"),
						Command:       "pnpm dev",
						StopOnArchive: true,
					},
					{
						ID:      "qa-test",
						Name:    wbText(locale, "快检测试", "Quick test"),
						Command: "go test ./...",
					},
				},
			},
			NodeOverrides: map[string]projectAutomationConfig{
				"node-west": {
					Symlinks: []projectSymlinkRule{
						{
							ID:             "sym-node-west-docs",
							TargetPath:     "docs-local",
							SourcePath:     "~/notes/studio-docs",
							AutoGitExclude: true,
						},
					},
					Hooks: projectHooksConfig{
						SetupPolicy:        hookPolicyAppend,
						SetupCommand:       "go mod download",
						TeardownPolicy:     hookPolicyInherit,
						TeardownTimeoutSec: defaultTeardownTimeout,
					},
				},
			},
			Nodes: []projectNodeBinding{
				{
					NodeID:        "node-west",
					Path:          "~/workspaces/studio-app",
					Materialized:  true,
					DefaultBranch: "main",
					AheadOfRemote: 2,
					Worktrees: []projectWorktreeEntry{
						{ID: "wb-wt-ui-main", Name: "main", Branch: "main", Path: "~/workspaces/studio-app", IsMain: true},
						{ID: "wb-wt-ui-empty", Name: "sandbox", Branch: "chore/sandbox", Path: "~/worktrees/studio-app/sandbox"},
					},
				},
				{
					NodeID:        "workstation-a",
					Path:          `C:\workspaces\studio-app`,
					Materialized:  true,
					DefaultBranch: "main",
					Worktrees: []projectWorktreeEntry{
						{ID: "wb-wt-ui-nav", Name: "nav-bar", Branch: "feat/nav-bar", Path: "~/worktrees/studio-app/nav-bar"},
					},
				},
				{
					NodeID:        "node-east",
					Path:          "~/workspaces/studio-app",
					Materialized:  true,
					DefaultBranch: "main",
					Worktrees: []projectWorktreeEntry{
						{ID: "wb-wt-ui-scroll", Name: "scroll-clip", Branch: "fix/scroll-clip", Path: "~/worktrees/studio-app/scroll-clip"},
					},
				},
			},
		},
		{
			ID:                "wb-proj-code",
			Name:              "docs-site",
			Slug:              "docs-site",
			Prefix:            "ds",
			Kind:              projectKindGit,
			Scope:             projectScopeGlobal,
			RemoteURL:         "git@github.com:acme/docs-site.git",
			DefaultBaseBranch: "main",
			Nodes: []projectNodeBinding{
				{
					NodeID:        "node-west",
					Path:          "~/workspaces/docs-site",
					Materialized:  true,
					DefaultBranch: "main",
					Worktrees: []projectWorktreeEntry{
						{ID: "wb-wt-code-main", Name: "main", Branch: "main", Path: "~/workspaces/docs-site", IsMain: true},
					},
				},
			},
		},
		{
			ID:           "wb-proj-notes",
			Name:         wbText(locale, "日常笔记", "Daily notes"),
			Slug:         "daily-notes",
			Prefix:       "note",
			Kind:         projectKindFolder,
			Scope:        projectScopeSingleNode,
			PinnedNodeID: "workstation-a",
			Nodes: []projectNodeBinding{
				{
					NodeID:       "workstation-a",
					Path:         `~\notes\daily`,
					CustomPath:   true,
					Materialized: true,
				},
			},
		},
	}
}

func (s *projectManagerState) ensureFS() *workbenchNodeFS {
	if s.fs == nil {
		s.fs = newWorkbenchNodeFS()
	}
	return s.fs
}

func (s *projectManagerState) effectiveFilterScope() string {
	switch s.filterScope {
	case projectFilterGlobal, projectFilterSingle, projectFilterHidden:
		return s.filterScope
	default:
		return projectFilterAll
	}
}

func (s *projectManagerState) ensureFilterScope() *string {
	if s.filterScope == "" {
		s.filterScope = projectFilterAll
	}
	return &s.filterScope
}

func (s *projectManagerState) detectGitForNode(nodeID, path string) bool {
	return s.ensureFS().detectGitOnNode(nodeID, path)
}

func (s *projectManagerState) detectRemoteForNode(nodeID, path string) string {
	return s.ensureFS().detectRemoteOnNode(nodeID, path)
}

type wbPathPickerSlot struct {
	state **pathpicker.State
	node  *string
}

func (slot wbPathPickerSlot) ensure(fs *workbenchNodeFS, nodeID string) *pathpicker.State {
	if nodeID == "" {
		nodeID = "node-west"
	}
	if *slot.state != nil && *slot.node == nodeID {
		return *slot.state
	}
	return slot.reset(fs, nodeID)
}

func (slot wbPathPickerSlot) reset(fs *workbenchNodeFS, nodeID string) *pathpicker.State {
	if nodeID == "" {
		nodeID = "node-west"
	}
	if *slot.state != nil {
		(*slot.state).Close()
	}
	start := fs.defaultStartPath(nodeID)
	st := pathpicker.NewState(start)
	st.ApplyDirectoryResult(fs.loadDirectory(nodeID, pathpicker.LoadRequest{Path: start}))
	*slot.state = st
	*slot.node = nodeID
	return st
}

func (slot wbPathPickerSlot) close() {
	if *slot.state != nil {
		(*slot.state).Close()
		*slot.state = nil
	}
	*slot.node = ""
}

func (s *projectManagerState) pathPickerSlot() wbPathPickerSlot {
	return wbPathPickerSlot{state: &s.pathPicker, node: &s.pathPickerNode}
}

func (s *projectManagerState) relinkPickerSlot() wbPathPickerSlot {
	return wbPathPickerSlot{state: &s.relinkPicker, node: &s.relinkPickerNode}
}

func (s *projectManagerState) ensurePathPicker(nodeID string) *pathpicker.State {
	return s.pathPickerSlot().ensure(s.ensureFS(), nodeID)
}

func (s *projectManagerState) resetPathPickerForNode(nodeID string) *pathpicker.State {
	return s.pathPickerSlot().reset(s.ensureFS(), nodeID)
}

func (s *projectManagerState) closePathPicker() {
	s.pathPickerSlot().close()
}

func (s *projectManagerState) ensureRelinkPicker(nodeID string) *pathpicker.State {
	return s.relinkPickerSlot().ensure(s.ensureFS(), nodeID)
}

func (s *projectManagerState) resetRelinkPickerForNode(nodeID string) *pathpicker.State {
	return s.relinkPickerSlot().reset(s.ensureFS(), nodeID)
}

func (s *projectManagerState) closeRelinkPicker() {
	s.relinkPickerSlot().close()
}

func (s *projectManagerState) hideUndoState(projectID string) *button.UndoButtonState {
	if s.HideUndos == nil {
		s.HideUndos = make(map[string]*button.UndoButtonState)
	}
	st := s.HideUndos[projectID]
	if st == nil {
		st = new(button.UndoButtonState)
		s.HideUndos[projectID] = st
	}
	return st
}

func (s *projectManagerState) keepRowForHideUndo(projectID string) (keep bool, targetHidden bool) {
	if s == nil {
		return false, false
	}
	st := s.HideUndos[projectID]
	if st == nil || st.Phase() != button.UndoSucceeded || st.Settled() {
		return false, false
	}
	target, ok := s.HideUndoTarget[projectID]
	if !ok {
		return false, false
	}
	return true, target
}

func (s *projectManagerState) pruneHideUndos(projects []projectRecord) {
	if s == nil || len(s.HideUndos) == 0 {
		return
	}
	hidden := make(map[string]bool, len(projects))
	for _, p := range projects {
		hidden[p.ID] = p.Hidden
	}
	for id, st := range s.HideUndos {
		current, live := hidden[id]
		if !live {
			if st != nil {
				st.Close()
			}
			delete(s.HideUndos, id)
			delete(s.HideUndoTarget, id)
			continue
		}
		if st == nil {
			delete(s.HideUndoTarget, id)
			continue
		}
		target, pending := s.HideUndoTarget[id]
		if st.Settled() || pending && st.Phase() == button.UndoPending && current == target {
			st.Reset()
			delete(s.HideUndoTarget, id)
			continue
		}
		if st.Phase() == button.UndoIdle || st.Phase() == button.UndoFailed {
			delete(s.HideUndoTarget, id)
		}
	}
}

func (s *projectManagerState) resetActiveHideUndos() {
	if s == nil {
		return
	}
	for id, st := range s.HideUndos {
		if st != nil && st.Phase() != button.UndoIdle {
			st.Reset()
		}
		delete(s.HideUndoTarget, id)
	}
}

func defaultPreferredNodeID(nodes []nodeHostInfo) string {
	for _, n := range nodes {
		if n.Online {
			return n.ID
		}
	}
	if len(nodes) > 0 {
		return nodes[0].ID
	}
	return ""
}

func (s *projectManagerState) setDraftError(field, msg string) {
	s.Draft.Error = msg
	s.Draft.ErrorField = field
	if s.Draft.EditingID != "" {
		switch field {
		case "name", "remote", "path", "node":
			s.Draft.ConfigTab = projectConfigTabGeneral
		}
	}
}
