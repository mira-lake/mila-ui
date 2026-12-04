package workbench

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui/editor"

	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/working"
)

func (s *State) activeSession() *sessionMeta {
	for _, tab := range s.tabs {
		if tab.ID == s.activeTabID && tab.Kind == tabSession {
			if sess, ok := s.sessions[tab.SessionID]; ok {
				return sess
			}
		}
	}
	if s.lastSessionID != "" {
		if sess, ok := s.sessions[s.lastSessionID]; ok {
			return sess
		}
	}
	for _, tab := range s.tabs {
		if tab.Kind == tabSession {
			if sess, ok := s.sessions[tab.SessionID]; ok {
				return sess
			}
		}
	}
	if sess, ok := s.sessions["sess-stream-sse"]; ok {
		return sess
	}
	for _, p := range s.projects {
		for _, wt := range p.Worktrees {
			for _, ws := range wt.Sessions {
				if sess, ok := s.sessions[ws.ID]; ok {
					return sess
				}
			}
		}
		for _, ws := range p.Sessions {
			if sess, ok := s.sessions[ws.ID]; ok {
				return sess
			}
		}
	}
	var bestID string
	var best *sessionMeta
	for id, sess := range s.sessions {
		if best == nil || id < bestID {
			bestID = id
			best = sess
		}
	}
	return best
}

func (s *State) activeSessionID() string {
	if sess := s.activeSession(); sess != nil {
		return sess.ID
	}
	return ""
}

func (s *State) findWorkspaceSession(sessionID string) (*sidebar.WorkspaceProject, *sidebar.WorkspaceWorktree, *sidebar.WorkspaceSession) {
	for pi := range s.projects {
		p := &s.projects[pi]
		for wi := range p.Worktrees {
			wt := &p.Worktrees[wi]
			for si := range wt.Sessions {
				if wt.Sessions[si].ID == sessionID {
					return p, wt, &wt.Sessions[si]
				}
			}
		}
		for si := range p.Sessions {
			if p.Sessions[si].ID == sessionID {
				return p, nil, &p.Sessions[si]
			}
		}
	}
	return nil, nil, nil
}

func (s *State) openSession(sessionID string) {
	if _, ok := s.sessions[sessionID]; !ok {
		return
	}
	s.lastSessionID = sessionID
	_, _, ws := s.findWorkspaceSession(sessionID)
	title := sessionID
	if ws != nil {
		if ws.Status.Unread {
			ws.Status.Unread = false
			s.treeVersion++
		}
		title = ws.Title
	}
	tabID := "tab:" + sessionID
	for _, tab := range s.tabs {
		if tab.ID == tabID {
			s.activeTabID = tab.ID
			return
		}
	}
	s.tabs = append(s.tabs, &centerTab{
		ID:        tabID,
		Kind:      tabSession,
		SessionID: sessionID,
		Title:     title,
	})
	s.activeTabID = tabID
}

func (s *State) providerForModel(modelID string) string {
	for _, m := range s.models {
		if m.ID == modelID {
			return m.ProviderID
		}
	}
	if len(s.providers) > 0 {
		return s.providers[0].ID
	}
	return ""
}

func (s *State) openFileTab(filePath string) {
	doc, ok := s.fileDocs[filePath]
	if !ok {
		return
	}
	tabID := "file:" + doc.Path
	for _, tab := range s.tabs {
		if tab.ID == tabID {
			s.activeTabID = tab.ID
			return
		}
	}
	base := doc.Path
	if idx := strings.LastIndexByte(base, '/'); idx >= 0 {
		base = base[idx+1:]
	}
	s.tabs = append(s.tabs, &centerTab{
		ID:        tabID,
		Kind:      tabFile,
		FilePath:  doc.Path,
		Title:     base,
		CodeState: &codeblock.State{},
	})
	s.activeTabID = tabID
}

func (s *State) openDiffFile(fileID string) {
	for _, df := range s.diffFiles {
		if df.ID == fileID || df.Path == fileID {
			s.activeDiffID = df.ID
			s.activeInspector = inspectorDiff
			s.toolClosed = false
			return
		}
	}
}

func (s *State) createNewSession(locale, projectID, worktreeID string) {
	if len(s.projects) == 0 {
		return
	}
	// Resolve target (project, optional worktree) first so sidebar insertion and
	// session metadata always describe the exact same destination.
	var targetProj *sidebar.WorkspaceProject
	var targetWT *sidebar.WorkspaceWorktree
	for pi := range s.projects {
		p := &s.projects[pi]
		if projectID != "" && p.ID != projectID {
			continue
		}
		targetProj = p
		if len(p.Worktrees) > 0 {
			for wi := range p.Worktrees {
				if worktreeID == "" || p.Worktrees[wi].ID == worktreeID {
					targetWT = &p.Worktrees[wi]
					break
				}
			}
			if targetWT == nil {
				targetWT = &p.Worktrees[0]
			}
		}
		break
	}
	if targetProj == nil {
		targetProj = &s.projects[0]
		if len(targetProj.Worktrees) > 0 {
			targetWT = &targetProj.Worktrees[0]
		}
	}

	id := fmt.Sprintf("sess-new-%d", s.nextSessionSeq)
	s.nextSessionSeq++
	title := wbText(locale, fmt.Sprintf("新会话 #%d", s.nextSessionSeq-1), fmt.Sprintf("New Session #%d", s.nextSessionSeq-1))
	wsRow := sidebar.WorkspaceSession{
		ID:           id,
		Title:        title,
		ProviderIcon: brands.Codex(),
		Runtime:      status.RuntimeAgent,
		Status:       status.SessionStatusOptions{Tone: status.SessionIdle},
	}

	resolvedWTID := ""
	branch := ""
	node := "local"
	workDir := targetProj.Label
	if targetWT != nil {
		resolvedWTID = targetWT.ID
		branch = targetWT.Branch
		if targetWT.Node != "" {
			node = targetWT.Node
		}
		if wtMeta, ok := s.worktrees[targetWT.ID]; ok {
			branch = wtMeta.Branch
			node = wtMeta.Node
			workDir = wtMeta.Path
		}
		targetWT.Sessions = append([]sidebar.WorkspaceSession{wsRow}, targetWT.Sessions...)
		if targetWT.Open != nil {
			*targetWT.Open = true
		}
	} else {
		targetProj.Sessions = append([]sidebar.WorkspaceSession{wsRow}, targetProj.Sessions...)
	}
	if targetProj.Open != nil {
		*targetProj.Open = true
	}
	s.treeVersion++

	modelID := "codex-5.4"
	modelLabel := "Codex 5.4"
	effort := "high"
	if cur := s.activeSession(); cur != nil && cur.ModelID != "" {
		modelID = cur.ModelID
		modelLabel = cur.ModelLabel
		if cur.Effort != "" {
			effort = cur.Effort
		}
	}

	s.sessions[id] = &sessionMeta{
		ID:             id,
		ProjectID:      targetProj.ID,
		WorktreeID:     resolvedWTID,
		Branch:         branch,
		Node:           node,
		WorkDir:        workDir,
		ProviderName:   "Codex",
		ProviderIcon:   brands.Codex(),
		Runtime:        status.RuntimeAgent,
		ModelID:        modelID,
		ModelLabel:     modelLabel,
		Effort:         effort,
		UpdatedAgo:     0,
		Execution:      working.ExecutionReady,
		WorkingStatusZ: "新会话已就绪，输入目标开始执行",
		WorkingStatusE: "Ready for instructions",
		TokensUsed:     12000,
		ContextWindow:  256000,
		ContextPct:     "5%",
		Turns: []*conversationTurn{
			{
				ID:            fmt.Sprintf("turn-init-%d", s.nextTurnSeq),
				MdState:       &markdown.State{},
				AssistantMdZh: "新工作区会话已创建。可以直接使用 `@` 引用文件、`/` 触发快捷命令，或从右侧文件树拖拽文件到输入框。",
				AssistantMdEn: "Session ready. Use `@` to reference workspace files, `/` for commands, or drag files from the Files pane into the composer.",
				AssistantMeta: modelLabel,
			},
		},
	}
	s.nextTurnSeq++
	s.openSession(id)
	s.focusComposer = true
}

func (s *State) activeDiff() *diffFileEntry {
	for _, df := range s.diffFiles {
		if df.ID == s.activeDiffID {
			return df
		}
	}
	if len(s.diffFiles) > 0 {
		return s.diffFiles[0]
	}
	return nil
}

func (s *State) syncFileAnnotations(df *diffFileEntry) {
	if df == nil || df.State == nil {
		return
	}
	anns := make([]editor.DiffAnnotation, 0, len(df.Annotations))
	byID := make(map[string]*diffAnnotationEntry, len(df.Annotations))
	for i := range df.Annotations {
		a := &df.Annotations[i]
		byID[a.ID] = a
		anns = append(anns, editor.DiffAnnotation{
			Side:   a.Side,
			Line:   a.Line,
			Height: 58,
			Key:    a.ID,
		})
	}
	df.AnnByID = byID
	df.State.Annotations = anns
}
