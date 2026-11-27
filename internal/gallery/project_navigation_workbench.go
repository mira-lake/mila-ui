package gallery

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

const projectNavigationWorkbenchID = "project-navigation-workbench"

type navWorkbenchCodeKey struct {
	showWorktrees       bool
	showWorkerBadges    bool
	badgeTint           int
	runtimeMode         sidebar.RuntimeTagMode
	jumpEnabled         bool
	worktreePeekEnabled bool
	reduced             bool
}

type navWorkbenchDemo struct {
	Projects              []sidebar.WorkspaceProject
	SelectedID            string
	ShowWorktrees         bool
	ShowWorkerBadges      bool
	BadgeTint             float64
	ShowRuntimeTag        bool
	AlwaysShowRuntimeTag  bool
	JumpEnabled           bool
	JumpSimulated         bool
	WorktreePeekEnabled   bool
	WorktreePeekSimulated bool
	Reduced               bool
	Scroll                ui.ScrollState
	RevealID              string
	RevealSeq             uint64
	LastEvent             string
	NextSeq               int
	Archives              map[string]*button.UndoButtonState
	Archived              map[string]bool
	locale                string
	initialized           bool
	code                  exampleCodeCache[navWorkbenchCodeKey]
}

type navWorkbenchFamily struct{ Form, Module, Preview navWorkbenchDemo }

func (f *navWorkbenchFamily) close() {
	f.Form.close()
	f.Module.close()
	f.Preview.close()
}

func (d *navWorkbenchDemo) close() {
	for _, st := range d.Archives {
		if st != nil {
			st.Close()
		}
	}
	clear(d.Archives)
}

func navWorkbenchCopy(locale, key string) string {
	return galleryText(locale, "projectNavWorkbench"+key)
}

func (d *navWorkbenchDemo) runtimeTagMode() sidebar.RuntimeTagMode {
	if !d.ShowRuntimeTag {
		return sidebar.RuntimeTagHidden
	}
	if d.AlwaysShowRuntimeTag {
		return sidebar.RuntimeTagAlways
	}
	return sidebar.RuntimeTagHover
}

func (d *navWorkbenchDemo) init(locale string) {
	if !d.initialized {
		d.ShowWorktrees = true
		d.ShowWorkerBadges = true
		d.BadgeTint = float64(sidebar.DefaultWorkspaceBadgeTint * 100)
		d.ShowRuntimeTag = true
		d.AlwaysShowRuntimeTag = false
		d.JumpEnabled = true
		d.JumpSimulated = false
		d.WorktreePeekEnabled = true
		d.WorktreePeekSimulated = false
		d.Archives = make(map[string]*button.UndoButtonState)
		d.Archived = make(map[string]bool)
		d.Projects = initialWorkbenchProjects(locale)
		d.SelectedID = "wb-sess-routing"
		d.locale = locale
		d.initialized = true
		return
	}
	if d.locale != locale {
		d.relabelBuiltins(locale)
		d.locale = locale
	}
}

func (d *navWorkbenchDemo) reset(locale string) {
	d.close()
	d.ShowWorktrees = true
	d.ShowWorkerBadges = true
	d.BadgeTint = float64(sidebar.DefaultWorkspaceBadgeTint * 100)
	d.ShowRuntimeTag = true
	d.AlwaysShowRuntimeTag = false
	d.JumpEnabled = true
	d.JumpSimulated = false
	d.WorktreePeekEnabled = true
	d.WorktreePeekSimulated = false
	d.Reduced = false
	d.Scroll = ui.ScrollState{}
	d.RevealID = ""
	d.LastEvent = ""
	d.NextSeq = 0
	clear(d.Archived)
	d.Projects = initialWorkbenchProjects(locale)
	d.SelectedID = "wb-sess-routing"
	d.locale = locale
}

func initialWorkbenchProjects(locale string) []sidebar.WorkspaceProject {
	return []sidebar.WorkspaceProject{
		{
			ID: "wb-proj-mila", Label: "mila-ui", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "wb-wt-mila-main", Branch: "main", Primary: true, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "wb-sess-audit", Title: navWorkbenchCopy(locale, "SessAudit"),
							ProviderIcon: brands.Gemini(), Runtime: status.RuntimeAgent, ActiveWorkers: 1,
							Status: status.SessionStatusOptions{Tone: status.SessionIdle, Unread: true},
						},
					},
				},
				{
					ID: "wb-wt-mila-nav", Branch: "feat/session-nav", Primary: false, Expanded: true, ActiveShells: 1,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "wb-sess-routing", Title: navWorkbenchCopy(locale, "SessRouting"),
							ProviderIcon: brands.OpenAI(), Runtime: status.RuntimeAgent, ActiveWorkers: 3,
							Status: status.SessionStatusOptions{Tone: status.SessionRunning, Unread: true, QueuePaused: true},
						},
						{
							ID: "wb-sess-cli", Title: navWorkbenchCopy(locale, "SessCLI"),
							ProviderIcon: brands.Claude(), Runtime: status.RuntimeCLI,
							Status: status.SessionStatusOptions{Tone: status.SessionHibernated},
						},
					},
				},
				{
					ID: "wb-wt-mila-clip", Branch: "fix/scroll-clip", Primary: false, Expanded: false,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "wb-sess-clip", Title: navWorkbenchCopy(locale, "SessClip"),
							ProviderIcon: brands.OpenAI(), Runtime: status.RuntimeAgent,
							Status: status.SessionStatusOptions{Tone: status.SessionRunning},
						},
					},
				},
				{
					ID: "wb-wt-mila-empty", Branch: "chore/sandbox", Primary: false, Expanded: false,
				},
			},
		},
		{
			ID: "wb-proj-docs", Label: "docs-site", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "wb-wt-docs-main", Branch: "main", Primary: true, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "wb-sess-guide", Title: navWorkbenchCopy(locale, "SessGuide"),
							ProviderIcon: brands.Claude(), Runtime: status.RuntimeAgent,
							Status: status.SessionStatusOptions{Tone: status.SessionIdle},
						},
					},
				},
			},
		},
		{
			ID: "wb-proj-notes", Label: navWorkbenchCopy(locale, "ProjNotes"), Expanded: true,
			Sessions: []sidebar.WorkspaceSession{
				{
					ID: "wb-sess-checklist", Title: navWorkbenchCopy(locale, "SessChecklist"),
					ProviderIcon: brands.Gemini(), Runtime: status.RuntimeAgent,
					Status: status.SessionStatusOptions{Tone: status.SessionWaiting},
				},
			},
		},
	}
}

func (d *navWorkbenchDemo) relabelBuiltins(locale string) {
	titles := map[string]string{
		"wb-sess-audit":     navWorkbenchCopy(locale, "SessAudit"),
		"wb-sess-routing":   navWorkbenchCopy(locale, "SessRouting"),
		"wb-sess-cli":       navWorkbenchCopy(locale, "SessCLI"),
		"wb-sess-clip":      navWorkbenchCopy(locale, "SessClip"),
		"wb-sess-guide":     navWorkbenchCopy(locale, "SessGuide"),
		"wb-sess-checklist": navWorkbenchCopy(locale, "SessChecklist"),
	}
	for pi := range d.Projects {
		p := &d.Projects[pi]
		if p.ID == "wb-proj-notes" {
			p.Label = navWorkbenchCopy(locale, "ProjNotes")
		}
		for si := range p.Sessions {
			if title, ok := titles[p.Sessions[si].ID]; ok {
				p.Sessions[si].Title = title
			}
		}
		for wi := range p.Worktrees {
			for si := range p.Worktrees[wi].Sessions {
				if title, ok := titles[p.Worktrees[wi].Sessions[si].ID]; ok {
					p.Worktrees[wi].Sessions[si].Title = title
				}
			}
		}
	}
}

func (d *navWorkbenchDemo) reveal(id string) {
	d.RevealID = id
	d.RevealSeq++
}

func (d *navWorkbenchDemo) createSessionInTarget(locale, projectID, worktreeID string) {
	d.NextSeq++
	id := fmt.Sprintf("wb-gen-s-%d", d.NextSeq)
	title := fmt.Sprintf("%s #%d", navWorkbenchCopy(locale, "GenSessionPrefix"), d.NextSeq)
	icon := brands.OpenAI()
	if d.NextSeq%3 == 2 {
		icon = brands.Claude()
	} else if d.NextSeq%3 == 0 {
		icon = brands.Gemini()
	}
	sess := sidebar.WorkspaceSession{
		ID: id, Title: title, ProviderIcon: icon, Runtime: status.RuntimeAgent,
		Status: status.SessionStatusOptions{Tone: status.SessionRunning},
	}
	for pi := range d.Projects {
		p := &d.Projects[pi]
		if projectID != "" && p.ID != projectID {
			continue
		}
		p.Expanded = true
		if len(p.Worktrees) > 0 {
			wtIdx := 0
			if worktreeID != "" {
				for wi := range p.Worktrees {
					if p.Worktrees[wi].ID == worktreeID {
						wtIdx = wi
						break
					}
				}
			}
			p.Worktrees[wtIdx].Expanded = true
			p.Worktrees[wtIdx].Sessions = append([]sidebar.WorkspaceSession{sess}, p.Worktrees[wtIdx].Sessions...)
			d.SelectedID = id
			d.reveal(id)
			d.LastEvent = fmt.Sprintf("%s · %s (%s)", navWorkbenchCopy(locale, "EventCreatedSession"), title, p.Worktrees[wtIdx].Branch)
			return
		}
		p.Sessions = append([]sidebar.WorkspaceSession{sess}, p.Sessions...)
		d.SelectedID = id
		d.reveal(id)
		d.LastEvent = fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventCreatedSession"), title)
		return
	}
}

func (d *navWorkbenchDemo) targetProjectAndWorktree() (projectID, worktreeID string) {
	for pi := range d.Projects {
		p := &d.Projects[pi]
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			if w.ID == d.SelectedID {
				return p.ID, w.ID
			}
			for si := range w.Sessions {
				if w.Sessions[si].ID == d.SelectedID {
					return p.ID, w.ID
				}
			}
		}
		for si := range p.Sessions {
			if p.Sessions[si].ID == d.SelectedID {
				return p.ID, ""
			}
		}
	}
	if len(d.Projects) > 0 {
		p := &d.Projects[0]
		if len(p.Worktrees) > 0 {
			return p.ID, p.Worktrees[0].ID
		}
		return p.ID, ""
	}
	return "", ""
}

func (d *navWorkbenchDemo) createWorktreeWithSession(locale string) {
	d.NextSeq++
	seq := d.NextSeq
	wtID := fmt.Sprintf("wb-gen-wt-%d", seq)
	sessID := fmt.Sprintf("wb-gen-wts-%d", seq)
	branch := fmt.Sprintf("feat/task-%02d", seq)
	title := fmt.Sprintf("%s #%d", navWorkbenchCopy(locale, "GenWorktreeSession"), seq)
	targetProjID, _ := d.targetProjectAndWorktree()
	projIdx := 0
	for pi := range d.Projects {
		if d.Projects[pi].ID == targetProjID && len(d.Projects[pi].Worktrees) > 0 {
			projIdx = pi
			break
		}
	}
	p := &d.Projects[projIdx]
	p.Expanded = true
	wt := sidebar.WorkspaceWorktree{
		ID: wtID, Branch: branch, Expanded: true,
		Sessions: []sidebar.WorkspaceSession{
			{
				ID: sessID, Title: title, ProviderIcon: brands.OpenAI(), Runtime: status.RuntimeAgent,
				Status: status.SessionStatusOptions{Tone: status.SessionRunning},
			},
		},
	}
	p.Worktrees = append(p.Worktrees, wt)
	d.SelectedID = sessID
	d.reveal(sessID)
	d.LastEvent = fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventCreatedWorktree"), branch)
}

func (d *navWorkbenchDemo) createBatchThree(locale string) {
	d.NextSeq++
	seq := d.NextSeq
	wtID := fmt.Sprintf("wb-batch-wt-%d", seq)
	s1ID := fmt.Sprintf("wb-batch-s1-%d", seq)
	s2ID := fmt.Sprintf("wb-batch-s2-%d", seq)
	s3ID := fmt.Sprintf("wb-batch-s3-%d", seq)
	branch := fmt.Sprintf("feat/batch-%02d", seq)
	p := &d.Projects[0]
	p.Expanded = true
	wt := sidebar.WorkspaceWorktree{
		ID: wtID, Branch: branch, Expanded: true, ActiveShells: 1,
		Sessions: []sidebar.WorkspaceSession{
			{
				ID: s1ID, Title: fmt.Sprintf("%s A-%d", navWorkbenchCopy(locale, "GenBatchSession"), seq),
				ProviderIcon: brands.OpenAI(), Runtime: status.RuntimeAgent, ActiveWorkers: 2,
				Status: status.SessionStatusOptions{Tone: status.SessionRunning},
			},
			{
				ID: s2ID, Title: fmt.Sprintf("%s B-%d", navWorkbenchCopy(locale, "GenBatchSession"), seq),
				ProviderIcon: brands.Claude(), Runtime: status.RuntimeCLI,
				Status: status.SessionStatusOptions{Tone: status.SessionRunning},
			},
		},
	}
	p.Worktrees = append(p.Worktrees, wt)
	if len(p.Worktrees) > 0 {
		p.Worktrees[0].Expanded = true
		p.Worktrees[0].Sessions = append([]sidebar.WorkspaceSession{
			{
				ID: s3ID, Title: fmt.Sprintf("%s C-%d", navWorkbenchCopy(locale, "GenBatchSession"), seq),
				ProviderIcon: brands.Gemini(), Runtime: status.RuntimeAgent,
				Status: status.SessionStatusOptions{Tone: status.SessionRunning},
			},
		}, p.Worktrees[0].Sessions...)
	}
	d.SelectedID = s1ID
	d.reveal(s1ID)
	d.LastEvent = fmt.Sprintf("%s · %s (+3)", navWorkbenchCopy(locale, "EventCreatedBatch"), branch)
}

func (d *navWorkbenchDemo) toggleHibernateSelected(locale string) {
	for pi := range d.Projects {
		p := &d.Projects[pi]
		for si := range p.Sessions {
			s := &p.Sessions[si]
			if s.ID == d.SelectedID {
				d.flipSessionHibernate(locale, s)
				return
			}
		}
		for wi := range p.Worktrees {
			for si := range p.Worktrees[wi].Sessions {
				s := &p.Worktrees[wi].Sessions[si]
				if s.ID == d.SelectedID {
					d.flipSessionHibernate(locale, s)
					return
				}
			}
		}
	}
	d.LastEvent = navWorkbenchCopy(locale, "EventNoSessionSelected")
}

func (d *navWorkbenchDemo) flipSessionHibernate(locale string, s *sidebar.WorkspaceSession) {
	if s.Status.Tone == status.SessionHibernated {
		s.Status.Tone = status.SessionRunning
		d.LastEvent = fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventResumed"), s.Title)
	} else {
		s.Status.Tone = status.SessionHibernated
		s.Status.QueuePaused = false
		d.LastEvent = fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventHibernated"), s.Title)
	}
}

func (d *navWorkbenchDemo) disposeSessionArchive(id string) {
	if st := d.Archives[id]; st != nil {
		st.Close()
		delete(d.Archives, id)
	}
	delete(d.Archived, id)
}

func (d *navWorkbenchDemo) removeSelectedSession(locale string) {
	for pi := range d.Projects {
		p := &d.Projects[pi]
		if idx := slices.IndexFunc(p.Sessions, func(s sidebar.WorkspaceSession) bool { return s.ID == d.SelectedID }); idx >= 0 {
			removed := p.Sessions[idx]
			d.disposeSessionArchive(removed.ID)
			p.Sessions = slices.Delete(p.Sessions, idx, idx+1)
			d.selectFallback()
			d.LastEvent = fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventRemovedSession"), removed.Title)
			return
		}
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			if idx := slices.IndexFunc(w.Sessions, func(s sidebar.WorkspaceSession) bool { return s.ID == d.SelectedID }); idx >= 0 {
				removed := w.Sessions[idx]
				d.disposeSessionArchive(removed.ID)
				w.Sessions = slices.Delete(w.Sessions, idx, idx+1)
				d.selectFallback()
				d.LastEvent = fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventRemovedSession"), removed.Title)
				return
			}
		}
	}
	d.LastEvent = navWorkbenchCopy(locale, "EventNoSessionSelected")
}

func (d *navWorkbenchDemo) removeSelectedWorktree(locale string) {
	_, wtID := d.targetProjectAndWorktree()
	for pi := range d.Projects {
		p := &d.Projects[pi]
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			if w.ID != wtID {
				continue
			}
			if w.Primary {
				d.LastEvent = navWorkbenchCopy(locale, "EventProtectPrimary")
				return
			}
			branch := w.Branch
			for _, s := range w.Sessions {
				d.disposeSessionArchive(s.ID)
			}
			p.Worktrees = slices.Delete(p.Worktrees, wi, wi+1)
			d.selectFallback()
			d.LastEvent = fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventRemovedWorktree"), branch)
			return
		}
	}
	d.LastEvent = navWorkbenchCopy(locale, "EventProtectPrimary")
}

func (d *navWorkbenchDemo) selectFallback() {
	for pi := range d.Projects {
		p := &d.Projects[pi]
		for wi := range p.Worktrees {
			if len(p.Worktrees[wi].Sessions) > 0 {
				d.SelectedID = p.Worktrees[wi].Sessions[0].ID
				return
			}
		}
		if len(p.Sessions) > 0 {
			d.SelectedID = p.Sessions[0].ID
			return
		}
	}
	d.SelectedID = ""
}

func (d *navWorkbenchDemo) pruneSettledArchives() {
	isSettled := func(s sidebar.WorkspaceSession) bool {
		if !d.Archived[s.ID] {
			return false
		}
		st := d.Archives[s.ID]
		return st == nil || st.Phase() != button.UndoSucceeded || st.Settled()
	}
	for pi := range d.Projects {
		p := &d.Projects[pi]
		p.Sessions = slices.DeleteFunc(p.Sessions, func(s sidebar.WorkspaceSession) bool {
			if isSettled(s) {
				d.disposeSessionArchive(s.ID)
				return true
			}
			return false
		})
		for si := range p.Sessions {
			p.Sessions[si].Exiting = d.Archived[p.Sessions[si].ID]
		}
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			w.Sessions = slices.DeleteFunc(w.Sessions, func(s sidebar.WorkspaceSession) bool {
				if isSettled(s) {
					d.disposeSessionArchive(s.ID)
					return true
				}
				return false
			})
			for si := range w.Sessions {
				w.Sessions[si].Exiting = d.Archived[w.Sessions[si].ID]
			}
		}
	}
}

func (d *navWorkbenchDemo) markSessionRead(sessionID string) {
	for pi := range d.Projects {
		p := &d.Projects[pi]
		for si := range p.Sessions {
			if p.Sessions[si].ID == sessionID {
				p.Sessions[si].Status.Unread = false
				return
			}
		}
		for wi := range p.Worktrees {
			for si := range p.Worktrees[wi].Sessions {
				if p.Worktrees[wi].Sessions[si].ID == sessionID {
					p.Worktrees[wi].Sessions[si].Status.Unread = false
					return
				}
			}
		}
	}
}

func renderNavWorkbenchPane(c *ui.Context, d *navWorkbenchDemo, compact bool) {
	locale := c.Locale()
	d.init(locale)
	d.pruneSettledArchives()
	tok := theme.TokensFor(c.Theme())
	paneW, paneH := float32(340), float32(476)
	if compact {
		paneW, paneH = 290, 176
	}
	monochromeBadges := d.BadgeTint <= 0
	badgeTint := float32(d.BadgeTint / 100)
	pane := sidebar.WorkspaceTree(c, d.Projects, sidebar.WorkspaceTreeOptions{
		Label:              navWorkbenchCopy(locale, "Name"),
		SelectedID:         d.SelectedID,
		ShowWorktrees:      d.ShowWorktrees,
		RuntimeTagMode:     d.runtimeTagMode(),
		HideWorkerBadges:   !d.ShowWorkerBadges,
		BadgeTintIntensity: badgeTint,
		MonochromeBadges:   monochromeBadges,
		Jump: sidebar.WorkspaceJumpOptions{
			Enabled:     !compact && d.JumpEnabled,
			ForceActive: !compact && d.JumpSimulated,
		},
		WorktreePeek: sidebar.WorkspaceWorktreePeekOptions{
			Enabled:     !compact && d.WorktreePeekEnabled,
			ForceActive: !compact && d.WorktreePeekSimulated,
		},
		AnimateChanges: true,
		ReduceMotion:   d.Reduced || compact,
		Scroll:         &d.Scroll,
		RevealID:       d.RevealID,
		RevealSeq:      d.RevealSeq,
		OnSelectWorktree: func(_, wtID string) {
			d.SelectedID = wtID
			d.LastEvent = fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventOpenedWorktree"), wtID)
		},
		OnSelectSession: func(_, _, sID string) {
			d.SelectedID = sID
			d.markSessionRead(sID)
			d.LastEvent = fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventOpenedSession"), sID)
		},
		OnProjectTail: func(c *ui.Context, project sidebar.WorkspaceProject, row ui.Element) {
			if compact {
				return
			}
			c.Key("proj-new")
			label := projectNavigationText(locale, "new")
			sidebar.RowAction(c, row, label, icons.MessageSquarePlus()).
				Label(label + " · " + project.Label).
				OnClick(func() { d.createSessionInTarget(locale, project.ID, "") })
		},
		OnWorktreeTail: func(c *ui.Context, project sidebar.WorkspaceProject, wt sidebar.WorkspaceWorktree, row ui.Element) {
			if compact {
				return
			}
			// Inject workspace entry to the left while keeping "+" anchored at
			// the exact rightmost 28-DIP edge matching project rows.
			c.Key("wt-open")
			openLabel := navWorkbenchCopy(locale, "OpenWorktreeAction")
			sidebar.RowAction(c, row, openLabel, icons.AppWindow()).
				Label(openLabel + " · " + wt.Branch).
				OnClick(func() {
					d.SelectedID = wt.ID
					d.LastEvent = fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventOpenedWorktree"), wt.Branch)
				})
			c.Key("wt-new")
			newLabel := projectNavigationText(locale, "new")
			sidebar.RowAction(c, row, newLabel, icons.MessageSquarePlus()).
				Label(newLabel + " · " + wt.Branch).
				OnClick(func() { d.createSessionInTarget(locale, project.ID, wt.ID) })
		},
		OnSessionTail: func(c *ui.Context, _ sidebar.WorkspaceProject, _ *sidebar.WorkspaceWorktree, sess sidebar.WorkspaceSession, row ui.Element) bool {
			if compact {
				return false
			}
			st := d.Archives[sess.ID]
			if st == nil {
				st = new(button.UndoButtonState)
				d.Archives[sess.ID] = st
			}
			primary := projectNavigationText(locale, "archive")
			c.Key("archive-action")
			archive := button.UndoButton(c, st, primary, button.UndoButtonOptions{
				Style:        button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
				Icon:         icons.Archive(),
				UndoLabel:    projectNavigationText(locale, "undo") + " · " + sess.Title,
				SuccessLabel: projectNavigationText(locale, "archived") + " · " + sess.Title,
				OnCommit: func(ticket uint64) {
					if st.Complete(ticket, nil) {
						d.Archived[sess.ID] = true
						d.LastEvent = fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventRemovedSession"), sess.Title)
						if d.SelectedID == sess.ID {
							d.selectFallback()
						}
					}
				},
			})
			if st.Phase() == button.UndoIdle {
				archive.Label(primary + " · " + sess.Title)
			}
			active := st.Phase() != button.UndoIdle
			el := sidebar.StyleRowAction(row, archive, active)
			el.Absolute().Top(0).Left(0).Right(0).Bottom(0)
			if st.Settled() {
				c.After(1)
			}
			return active
		},
	}).Width(paneW).MaxWidthPercent(100).Height(paneH)
	paneBG := tok.Surface.Canvas
	if tok.Mode != theme.AppearanceBlack {
		paneBG = c.Theme().Background
	}
	pane.Background(paneBG).Radius(theme.RadiusPanel).Border(theme.BorderWidthBase, tok.Border.Subtle)
}

func navWorkbenchSource(d *navWorkbenchDemo) string {
	mode := d.runtimeTagMode()
	tintPct := int(d.BadgeTint + 0.5)
	key := navWorkbenchCodeKey{
		d.ShowWorktrees, d.ShowWorkerBadges, tintPct, mode,
		d.JumpEnabled, d.WorktreePeekEnabled, d.Reduced,
	}
	return d.code.get(key, func() string {
		modeExpr := "sidebar.RuntimeTagHover"
		switch mode {
		case sidebar.RuntimeTagAlways:
			modeExpr = "sidebar.RuntimeTagAlways"
		case sidebar.RuntimeTagHidden:
			modeExpr = "sidebar.RuntimeTagHidden"
		}
		tintLines := fmt.Sprintf("    BadgeTintIntensity: %.2f,", float32(tintPct)/100)
		if tintPct <= 0 {
			tintLines = "    MonochromeBadges:   true,"
		}
		return fmt.Sprintf(`sidebar.WorkspaceTree(c, model.Projects, sidebar.WorkspaceTreeOptions{
    Label:            "Workspace Navigation",
    SelectedID:       model.SelectedID,
    ShowWorktrees:    %t,
    RuntimeTagMode:   %s,
    HideWorkerBadges: %t,
%s
    Jump:             sidebar.WorkspaceJumpOptions{Enabled: %t},
    WorktreePeek:     sidebar.WorkspaceWorktreePeekOptions{Enabled: %t},
    AnimateChanges:   true,
    ReduceMotion:     %t,
    Scroll:           &model.Scroll,
    OnSelectWorktree: openWorktreeTabGroup, // double-click
    OnSelectSession:  openSessionAndConfirmRead,
    OnWorktreeTail:   buildWorktreeTailActions, // [Open workspace] [+]
    OnSessionTail:    buildArchiveUndoAction,
}).Width(340).Height(476)`,
			d.ShowWorktrees, modeExpr, !d.ShowWorkerBadges, tintLines,
			d.JumpEnabled, d.WorktreePeekEnabled, d.Reduced)
	})
}

func navWorkbenchTintReadout(locale string, pct float64) string {
	n := int(pct + 0.5)
	if n <= 0 {
		return navWorkbenchCopy(locale, "BadgeTintMono")
	}
	switch {
	case n < 50:
		return fmt.Sprintf("%s %d%%", galleryText(locale, "callIconIntensitySoft"), n)
	case n < 85:
		return fmt.Sprintf("%s %d%%", galleryText(locale, "callIconIntensityStandard"), n)
	default:
		return fmt.Sprintf("%s %d%%", galleryText(locale, "callIconIntensityVivid"), n)
	}
}

func (s *State) projectNavigationWorkbenchSections() []documentSection {
	d := &s.NavWorkbench.Form
	if s.Browser.ModuleStageOnly {
		d = &s.NavWorkbench.Module
	}
	return []documentSection{
		{ID: "usage", Title: navWorkbenchCopy(s.locale, "UsageTitle"), Body: func(c *ui.Context, width float32) {
			locale := c.Locale()
			d.init(locale)
			var feedback func()
			if d.LastEvent != "" {
				feedback = func() {
					ui.Text(c, d.LastEvent).FontSize(theme.FontCaption).
						TextColor(theme.TokensFor(c.Theme()).Text.Secondary).Role(ui.RoleStatus)
				}
			}
			s.documentExample(c, documentExampleOptions{
				ID:    projectNavigationWorkbenchID,
				Label: navWorkbenchCopy(locale, "UsageTitle"),
				Code:  navWorkbenchSource(d),
				Preview: func() {
					ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
						renderNavWorkbenchPane(c, d, false)
						ui.Text(c, navWorkbenchCopy(locale, "Hint")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
					})
				},
				Settings: func() {
					ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Children(func() {
						ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
							label := navWorkbenchCopy(locale, "ShowWorktreesToggle")
							ui.Text(c, label).FontSize(theme.FontLabel).TextColor(c.Theme().Text).SingleLine().AccessHidden(true)
							c.Key("wb-show-worktrees")
							toggle.Switch(c, &d.ShowWorktrees, toggle.SwitchOptions{Label: label, ReduceMotion: d.Reduced})
						})
						ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
							label := navWorkbenchCopy(locale, "ShowWorkerBadgesToggle")
							ui.Text(c, label).FontSize(theme.FontLabel).TextColor(c.Theme().Text).SingleLine().AccessHidden(true)
							c.Key("wb-show-worker-badges")
							toggle.Switch(c, &d.ShowWorkerBadges, toggle.SwitchOptions{Label: label, ReduceMotion: d.Reduced})
						})
						ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
							label := navWorkbenchCopy(locale, "BadgeTintLabel")
							ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
								ui.Text(c, label).FontSize(theme.FontLabel).TextColor(c.Theme().Text).SingleLine().AccessHidden(true)
								ui.Text(c, navWorkbenchTintReadout(locale, d.BadgeTint)).FontSize(theme.FontCaption).
									TextColor(theme.TokensFor(c.Theme()).Text.Secondary).SingleLine().AccessHidden(true)
							})
							c.Key("wb-badge-tint")
							slider.Slider(c, &d.BadgeTint, 0, 100, slider.Options{Label: label, Step: 5})
						})
						ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
							label := navWorkbenchCopy(locale, "ShowRuntimeTagToggle")
							ui.Text(c, label).FontSize(theme.FontLabel).TextColor(c.Theme().Text).SingleLine().AccessHidden(true)
							c.Key("wb-show-runtime-tag")
							toggle.Switch(c, &d.ShowRuntimeTag, toggle.SwitchOptions{Label: label, ReduceMotion: d.Reduced})
						})
						ui.Row(c).FillWidth().MinWidth(0).PaddingStart(theme.SpaceControl).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
							label := navWorkbenchCopy(locale, "AlwaysShowRuntimeToggle")
							textColor := c.Theme().Text
							if !d.ShowRuntimeTag {
								textColor = theme.TokensFor(c.Theme()).Disabled.Text
							}
							ui.Text(c, label).FontSize(theme.FontLabel).TextColor(textColor).SingleLine().AccessHidden(true)
							c.Key("wb-always-runtime-tag")
							toggle.Switch(c, &d.AlwaysShowRuntimeTag, toggle.SwitchOptions{
								Label:        label,
								Disabled:     !d.ShowRuntimeTag,
								ReduceMotion: d.Reduced,
							})
						})

						ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
							label := navWorkbenchCopy(locale, "JumpEnabledToggle")
							ui.Text(c, label).FontSize(theme.FontLabel).TextColor(c.Theme().Text).SingleLine().AccessHidden(true)
							c.Key("wb-jump-enabled")
							toggle.Switch(c, &d.JumpEnabled, toggle.SwitchOptions{Label: label, ReduceMotion: d.Reduced})
						})
						ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
							label := navWorkbenchCopy(locale, "WorktreePeekEnabledToggle")
							textColor := c.Theme().Text
							if !d.ShowWorktrees {
								textColor = theme.TokensFor(c.Theme()).Disabled.Text
							}
							ui.Text(c, label).FontSize(theme.FontLabel).TextColor(textColor).SingleLine().AccessHidden(true)
							c.Key("wb-wt-peek-enabled")
							toggle.Switch(c, &d.WorktreePeekEnabled, toggle.SwitchOptions{
								Label:        label,
								Disabled:     !d.ShowWorktrees,
								ReduceMotion: d.Reduced,
							})
						})
						c.Key("wb-reduced")
						checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: navHoverCopy(locale, "Reduced")})

						ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
							ui.Text(c, navWorkbenchCopy(locale, "LabTitle")).FontSize(theme.FontCaption).FontWeight(600).TextColor(c.Theme().TextMuted)
							ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceTight).Children(func() {
								c.Key("lab-sim-jump")
								jumpVariant := button.Neutral
								if d.JumpSimulated && d.JumpEnabled {
									jumpVariant = button.Primary
								}
								button.Button(c, navWorkbenchCopy(locale, "ActSimulateJump"), button.Options{
									Style: button.Style{Variant: jumpVariant, Size: button.Small, Disabled: !d.JumpEnabled, ReduceMotion: d.Reduced},
									Icon:  icons.Hash(),
								}).OnClick(func() {
									d.JumpSimulated = !d.JumpSimulated
									if d.JumpSimulated {
										d.WorktreePeekSimulated = false
									}
								})
								c.Key("lab-sim-wt-peek")
								wtPeekVariant := button.Neutral
								if d.WorktreePeekSimulated && d.WorktreePeekEnabled && d.ShowWorktrees {
									wtPeekVariant = button.Primary
								}
								button.Button(c, navWorkbenchCopy(locale, "ActSimulateWorktreePeek"), button.Options{
									Style: button.Style{Variant: wtPeekVariant, Size: button.Small, Disabled: !d.WorktreePeekEnabled || !d.ShowWorktrees, ReduceMotion: d.Reduced},
									Icon:  icons.Eye(),
								}).OnClick(func() {
									d.WorktreePeekSimulated = !d.WorktreePeekSimulated
									if d.WorktreePeekSimulated {
										d.JumpSimulated = false
									}
								})
								c.Key("lab-new-session")
								button.Button(c, navWorkbenchCopy(locale, "ActNewSession"), button.Options{
									Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: d.Reduced},
									Icon:  icons.MessageSquarePlus(),
								}).OnClick(func() {
									pID, wID := d.targetProjectAndWorktree()
									d.createSessionInTarget(locale, pID, wID)
								})
								c.Key("lab-new-wt-session")
								button.Button(c, navWorkbenchCopy(locale, "ActNewWorktreeSession"), button.Options{
									Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: d.Reduced},
									Icon:  icons.GitBranch(),
								}).OnClick(func() { d.createWorktreeWithSession(locale) })
								c.Key("lab-batch-3")
								button.Button(c, navWorkbenchCopy(locale, "ActBatchThree"), button.Options{
									Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: d.Reduced},
									Icon:  icons.Layers(),
								}).OnClick(func() { d.createBatchThree(locale) })
								c.Key("lab-hibernate")
								button.Button(c, navWorkbenchCopy(locale, "ActToggleHibernate"), button.Options{
									Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: d.Reduced},
									Icon:  icons.Moon(),
								}).OnClick(func() { d.toggleHibernateSelected(locale) })
								c.Key("lab-remove-session")
								button.Button(c, navWorkbenchCopy(locale, "ActRemoveSession"), button.Options{
									Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: d.Reduced},
									Icon:  icons.Archive(),
								}).OnClick(func() { d.removeSelectedSession(locale) })
								c.Key("lab-remove-wt")
								button.Button(c, navWorkbenchCopy(locale, "ActRemoveWorktree"), button.Options{
									Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: d.Reduced},
									Icon:  icons.Trash(),
								}).OnClick(func() { d.removeSelectedWorktree(locale) })
								c.Key("lab-reset")
								button.Button(c, holdCopy(locale, "Reset"), button.Options{
									Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: d.Reduced},
									Icon:  icons.RotateCcw(),
								}).OnClick(func() { d.reset(locale) })
							})
						})
					})
				},
				Feedback: feedback,
			})
		}},
		{ID: "contract", Title: navWorkbenchCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, navWorkbenchCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
}

func projectNavigationWorkbenchCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            796,
		ID:               projectNavigationWorkbenchID,
		Name:             navWorkbenchCopy("zh-Hans", "Name"),
		ShortName:        navWorkbenchCopy("zh-Hans", "Name"),
		Purpose:          navWorkbenchCopy("zh-Hans", "Description"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "项目与会话导航",
		Category:         "导航与菜单",
		Topic:            "project-navigation-workbench",
		sourceFile:       "project_navigation_workbench.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.projectNavigationWorkbenchSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.projectNavigationWorkbenchSections() },
	}
}
