package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/undobutton"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

const (
	projectNavigationWorkbenchID = "project-navigation-workbench"
	projectNavigationSettingsID  = "project-navigation-settings"
)

type navWorkbenchWorktreeMeta struct {
	BaseRef          string
	Ahead            int
	Behind           int
	DirtyFiles       int
	UnmergedCommits  int
	HasRemote        bool
	HasUpstream      bool
	Locked           bool
	Node             string
	Path             string
	ActiveShellNames []string
	PRURL            string
}

type navWorkbenchSessionMeta struct {
	Program       string
	FamilyWorkers int
	Values        map[string]string
	Workers       []sidebar.SessionHoverWorker
}

// Retained with the query when the workbench page is revisited.
type navWorkbenchSearch struct {
	initialID string
	choiceID  string
}

type navWorkbenchDemo struct {
	Projects     []sidebar.WorkspaceProject
	SelectedID   string
	WorktreeMeta map[string]*navWorkbenchWorktreeMeta
	SessionMeta  map[string]*navWorkbenchSessionMeta

	// Orthogonal display and interaction preferences (shared by WorkspaceTree-01 and -05).
	Prefs                 sidebar.WorkspacePrefs
	BadgeTint             *ui.Signal[theme.Tint]
	BadgeTintEdit         settings.SliderEdit
	AlwaysShowRuntimeTag  *ui.Signal[bool]
	DotSemantics          *ui.Signal[string]
	DotSaturation         *ui.Signal[string]
	HoverWarmMode         *ui.Signal[string]
	HoverFields           *ui.Signal[*navFieldSet]
	HoverFieldOrder       reorderlist.State
	JumpEnabled           *ui.Signal[bool]
	JumpModifier          *ui.Signal[string]
	JumpSimulated         *ui.Signal[bool]
	WorktreePeekEnabled   *ui.Signal[bool]
	WorktreePeekModifier  *ui.Signal[string]
	WorktreePeekSimulated *ui.Signal[bool]
	Reduced               *ui.Signal[bool]

	// Top-bar quick search, view menu, and temporary disclosure overrides.
	Workspace sidebar.WorkspaceState
	Filter    sidebar.WorkspaceFilterState
	search    *navWorkbenchSearch
	structure *ui.Signal[bool]

	// Retained interactive states (disposed in close).
	HoverScope    hovercard.Scope
	WorktreeMenus map[string]*menu.ActionMenuState
	SessionMenus  map[string]*menu.ActionMenuState
	Archives      map[string]*undobutton.State
	Archived      map[string]bool

	Scroll          *ui.ScrollState
	SettingsUI      navSettingsPreviewState
	RevealID        string
	RevealSeq       uint64
	LastEvent       *ui.Signal[string]
	NextSeq         int
	locale          string
	initialized     bool
	archiveWatchers int
}

type navWorkbenchFamily struct{ Form, Module, Preview navWorkbenchDemo }

func (f *navWorkbenchFamily) watchArchives() {
	f.Form.watchArchives()
	f.Module.watchArchives()
	f.Preview.watchArchives()
}

func (f *navWorkbenchFamily) close() {
	f.Form.close()
	f.Module.close()
	f.Preview.close()
}

func (d *navWorkbenchDemo) close() {
	d.HoverScope.Dismiss()
	d.HoverFieldOrder.Cancel()
	d.SettingsUI.clearTransient()
	for _, m := range d.WorktreeMenus {
		m.Dismiss()
	}
	for _, m := range d.SessionMenus {
		m.Dismiss()
	}
	// Reset can wake the settlement watcher synchronously.
	clear(d.Archived)
	for _, st := range d.Archives {
		if st != nil {
			st.Reset()
		}
	}
	clear(d.Archives)
	clear(d.WorktreeMenus)
	clear(d.SessionMenus)
}

func navWorkbenchCopy(locale, key string) string {
	return galleryText(locale, "projectNavWorkbench"+key)
}

func (d *navWorkbenchDemo) runtimeTagMode() sidebar.RuntimeTagMode {
	d.Filter.Track()
	if !d.Prefs.ShowRuntimeTag() {
		return sidebar.RuntimeTagHidden
	}
	if d.AlwaysShowRuntimeTag.Get() {
		return sidebar.RuntimeTagAlways
	}
	return sidebar.RuntimeTagHover
}

func (d *navWorkbenchDemo) dotSemantics() session.DotSemantics {
	return navDotSemantics(d.DotSemantics.Get())
}

func navDotSemantics(id string) session.DotSemantics {
	if id == "minimal" {
		return session.DotMinimal
	}
	return session.DotFull
}

func (d *navWorkbenchDemo) dotSaturation() session.DotSaturation {
	switch d.DotSaturation.Get() {
	case "soft":
		return session.DotSoft
	case "mono":
		return session.DotMonochrome
	default:
		return session.DotStandard
	}
}

func (d *navWorkbenchDemo) hoverWarmDelay() time.Duration {
	if d.HoverWarmMode.Get() == "instant" {
		return -1
	}
	return hovercard.SlowWarmDelay
}

func (d *navWorkbenchDemo) jumpModifier() ui.Modifiers {
	if d.JumpModifier == nil {
		return ui.Alt
	}
	switch d.JumpModifier.Get() {
	case "ctrl":
		return ui.Ctrl
	case "ctrl-alt":
		return ui.Ctrl | ui.Alt
	default:
		return ui.Alt
	}
}

func (d *navWorkbenchDemo) jumpModifierLabel() string {
	if d.JumpModifier == nil {
		return "Alt"
	}
	switch d.JumpModifier.Get() {
	case "ctrl":
		return "Ctrl"
	case "ctrl-alt":
		return "Ctrl+Alt"
	default:
		return "Alt"
	}
}

func (d *navWorkbenchDemo) worktreePeekModifier() ui.Modifiers {
	if d.WorktreePeekModifier == nil {
		return ui.Alt | ui.Shift
	}
	switch d.WorktreePeekModifier.Get() {
	case "ctrl-shift":
		return ui.Ctrl | ui.Shift
	default:
		return ui.Alt | ui.Shift
	}
}

func (d *navWorkbenchDemo) worktreePeekModifierLabel() string {
	if d.WorktreePeekModifier == nil {
		return "Alt+Shift"
	}
	switch d.WorktreePeekModifier.Get() {
	case "ctrl-shift":
		return "Ctrl+Shift"
	default:
		return "Alt+Shift"
	}
}

func (d *navWorkbenchDemo) initPrefs() {
	d.Scroll = ui.NewScrollState()
	d.structure = ui.NewSignal(false)
	d.LastEvent = ui.NewSignal("")
	d.BadgeTint = ui.NewSignal(theme.Tint{})
	d.AlwaysShowRuntimeTag = ui.NewSignal(false)
	d.DotSemantics = ui.NewSignal("full")
	d.DotSaturation = ui.NewSignal("standard")
	d.HoverWarmMode = ui.NewSignal("calm")
	d.HoverFields = ui.NewSignalFunc(new(defaultSessionHoverFields()), func(a, b *navFieldSet) bool { return *a == *b })
	d.JumpEnabled = ui.NewSignal(true)
	d.JumpModifier = ui.NewSignal("alt")
	d.JumpSimulated = ui.NewSignal(false)
	d.WorktreePeekEnabled = ui.NewSignal(true)
	d.WorktreePeekModifier = ui.NewSignal("alt-shift")
	d.WorktreePeekSimulated = ui.NewSignal(false)
	d.Reduced = ui.NewSignal(false)
	d.SettingsUI.init()
}

func (d *navWorkbenchDemo) init(locale string) {
	if !d.initialized {
		d.initPrefs()
		d.Filter.Reset()
		d.WorktreeMenus = make(map[string]*menu.ActionMenuState)
		d.SessionMenus = make(map[string]*menu.ActionMenuState)
		d.Archives = make(map[string]*undobutton.State)
		d.Archived = make(map[string]bool)
		d.seedData(locale)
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
	defer d.structureChanged()
	d.close()
	d.Prefs = sidebar.WorkspacePrefs{}
	d.resetPrefs()
	d.Reduced.Set(false)
	d.search = nil
	d.Filter.Reset()
	d.Scroll = ui.NewScrollState()
	d.RevealID = ""
	d.LastEvent.Set("")
	d.NextSeq = 0
	d.seedData(locale)
	d.locale = locale
}

func (d *navWorkbenchDemo) worktreeMenuState(id string) *menu.ActionMenuState {
	if d.WorktreeMenus == nil {
		d.WorktreeMenus = make(map[string]*menu.ActionMenuState)
	}
	st := d.WorktreeMenus[id]
	if st == nil {
		st = menu.NewActionMenuState()
		d.WorktreeMenus[id] = st
	}
	return st
}

func (d *navWorkbenchDemo) sessionMenuState(id string) *menu.ActionMenuState {
	if d.SessionMenus == nil {
		d.SessionMenus = make(map[string]*menu.ActionMenuState)
	}
	st := d.SessionMenus[id]
	if st == nil {
		st = menu.NewActionMenuState()
		d.SessionMenus[id] = st
	}
	return st
}

// Only an explicit open can designate a search result. A later fallback,
// creation or workspace switch cancels that intent even if the ID recurs.
func (d *navWorkbenchDemo) setSelection(id string) {
	d.SelectedID = id
	if d.search != nil {
		if d.searching() {
			d.search.choiceID = ""
		} else {
			d.search = nil
		}
	}
}

func (d *navWorkbenchDemo) openSession(id string) {
	d.setSelection(id)
	if d.search != nil {
		d.search.choiceID = id
	}
	d.markSessionRead(id)
}

func (d *navWorkbenchDemo) reveal(id string) {
	d.RevealID = id
	d.RevealSeq++
	d.Workspace.Reveal(sidebar.WorkspaceTarget{SessionID: id})
}

func (d *navWorkbenchDemo) createProject(locale string) {
	defer d.structureChanged()
	d.NextSeq++
	seq := d.NextSeq
	projID := fmt.Sprintf("wb-gen-p-%d", seq)
	wtID := fmt.Sprintf("wb-gen-pwt-%d", seq)
	sessID := fmt.Sprintf("wb-gen-ps-%d", seq)
	label := fmt.Sprintf("workspace-%02d", seq)
	title := fmt.Sprintf("%s #%d", navWorkbenchCopy(locale, "GenSessionPrefix"), seq)
	d.Projects = append(d.Projects, sidebar.WorkspaceProject{
		ID: projID, Label: label, Expanded: true,
		Worktrees: []sidebar.WorkspaceWorktree{
			{
				ID: wtID, Branch: "main", Node: "west1", Primary: true, Expanded: true,
				Sessions: []sidebar.WorkspaceSession{
					{
						ID: sessID, Title: title, ProviderIcon: brands.OpenAI(), Runtime: session.RuntimeAgent,
						Status: sidebar.SessionStatus{Tone: session.Running},
					},
				},
			},
		},
	})
	d.setSelection(sessID)
	d.reveal(sessID)
	d.LastEvent.Set(fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventCreatedProject"), label))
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
		ID: id, Title: title, ProviderIcon: icon, Runtime: session.RuntimeAgent,
		Status: sidebar.SessionStatus{Tone: session.Running},
	}
	for pi := range d.Projects {
		p := &d.Projects[pi]
		if projectID != "" && p.ID != projectID {
			continue
		}
		defer d.structureChanged()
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
			d.setSelection(id)
			d.reveal(id)
			d.LastEvent.Set(fmt.Sprintf("%s · %s (%s)", navWorkbenchCopy(locale, "EventCreatedSession"), title, p.Worktrees[wtIdx].Branch))
			return
		}
		p.Sessions = append([]sidebar.WorkspaceSession{sess}, p.Sessions...)
		d.setSelection(id)
		d.reveal(id)
		d.LastEvent.Set(fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventCreatedSession"), title))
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
	defer d.structureChanged()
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
		ID: wtID, Branch: branch, Node: "desk", Expanded: true,
		Sessions: []sidebar.WorkspaceSession{
			{
				ID: sessID, Title: title, ProviderIcon: brands.OpenAI(), Runtime: session.RuntimeAgent,
				Status: sidebar.SessionStatus{Tone: session.Running},
			},
		},
	}
	p.Worktrees = append(p.Worktrees, wt)
	d.setSelection(sessID)
	d.reveal(sessID)
	d.LastEvent.Set(fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventCreatedWorktree"), branch))
}

func (d *navWorkbenchDemo) createBatchThree(locale string) {
	defer d.structureChanged()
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
		ID: wtID, Branch: branch, Node: "east2", Expanded: true, ActiveShells: 1,
		Sessions: []sidebar.WorkspaceSession{
			{
				ID: s1ID, Title: fmt.Sprintf("%s A-%d", navWorkbenchCopy(locale, "GenBatchSession"), seq),
				ProviderIcon: brands.OpenAI(), Runtime: session.RuntimeAgent, ActiveWorkers: 2,
				Status: sidebar.SessionStatus{Tone: session.Running},
			},
			{
				ID: s2ID, Title: fmt.Sprintf("%s B-%d", navWorkbenchCopy(locale, "GenBatchSession"), seq),
				ProviderIcon: brands.Claude(), Runtime: session.RuntimeCLI,
				Status: sidebar.SessionStatus{Tone: session.Running},
			},
		},
	}
	p.Worktrees = append(p.Worktrees, wt)
	if len(p.Worktrees) > 0 {
		p.Worktrees[0].Expanded = true
		p.Worktrees[0].Sessions = append([]sidebar.WorkspaceSession{
			{
				ID: s3ID, Title: fmt.Sprintf("%s C-%d", navWorkbenchCopy(locale, "GenBatchSession"), seq),
				ProviderIcon: brands.Gemini(), Runtime: session.RuntimeAgent,
				Status: sidebar.SessionStatus{Tone: session.Running},
			},
		}, p.Worktrees[0].Sessions...)
	}
	d.setSelection(s1ID)
	d.reveal(s1ID)
	d.LastEvent.Set(fmt.Sprintf("%s · %s (+3)", navWorkbenchCopy(locale, "EventCreatedBatch"), branch))
}

func (d *navWorkbenchDemo) toggleHibernateByID(locale, id string) bool {
	for pi := range d.Projects {
		p := &d.Projects[pi]
		for si := range p.Sessions {
			if p.Sessions[si].ID == id {
				d.flipSessionHibernate(locale, &p.Sessions[si])
				return true
			}
		}
		for wi := range p.Worktrees {
			for si := range p.Worktrees[wi].Sessions {
				if p.Worktrees[wi].Sessions[si].ID == id {
					d.flipSessionHibernate(locale, &p.Worktrees[wi].Sessions[si])
					return true
				}
			}
		}
	}
	return false
}

func (d *navWorkbenchDemo) toggleHibernateSelected(locale string) {
	if !d.toggleHibernateByID(locale, d.SelectedID) {
		d.LastEvent.Set(navWorkbenchCopy(locale, "EventNoSessionSelected"))
	}
}

func (d *navWorkbenchDemo) flipSessionHibernate(locale string, s *sidebar.WorkspaceSession) {
	defer d.Filter.Invalidate()
	if s.Status.Tone == session.Hibernated {
		s.Status.Tone = session.Running
		d.LastEvent.Set(fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventResumed"), s.Title))
	} else {
		s.Status.Tone = session.Hibernated
		s.Status.QueuePaused = false
		d.LastEvent.Set(fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventHibernated"), s.Title))
	}
}

func (d *navWorkbenchDemo) disposeSessionState(id string) {
	if st := d.Archives[id]; st != nil {
		st.Reset()
		delete(d.Archives, id)
	}
	delete(d.Archived, id)
	if m := d.SessionMenus[id]; m != nil {
		m.Dismiss()
	}
	delete(d.SessionMenus, id)
	delete(d.SessionMeta, id)
}

func workspaceSessionIndex(sessions []sidebar.WorkspaceSession, id string) int {
	for i, s := range sessions {
		if s.ID == id {
			return i
		}
	}
	return -1
}

func removeWorkspaceSessionAt(sessions []sidebar.WorkspaceSession, idx int) []sidebar.WorkspaceSession {
	copy(sessions[idx:], sessions[idx+1:])
	clear(sessions[len(sessions)-1:])
	return sessions[:len(sessions)-1]
}

func (d *navWorkbenchDemo) removeSessionByID(locale, id string) bool {
	for pi := range d.Projects {
		p := &d.Projects[pi]
		if idx := workspaceSessionIndex(p.Sessions, id); idx >= 0 {
			removed := p.Sessions[idx]
			d.disposeSessionState(removed.ID)
			p.Sessions = removeWorkspaceSessionAt(p.Sessions, idx)
			if d.SelectedID == id {
				d.selectFallback()
			}
			d.LastEvent.Set(fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventRemovedSession"), removed.Title))
			d.structureChanged()
			return true
		}
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			if idx := workspaceSessionIndex(w.Sessions, id); idx >= 0 {
				removed := w.Sessions[idx]
				d.disposeSessionState(removed.ID)
				w.Sessions = removeWorkspaceSessionAt(w.Sessions, idx)
				if d.SelectedID == id {
					d.selectFallback()
				}
				d.LastEvent.Set(fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventRemovedSession"), removed.Title))
				d.structureChanged()
				return true
			}
		}
	}
	return false
}

func (d *navWorkbenchDemo) removeSelectedSession(locale string) {
	if !d.removeSessionByID(locale, d.SelectedID) {
		d.LastEvent.Set(navWorkbenchCopy(locale, "EventNoSessionSelected"))
	}
}

// removeWorktreeByID deletes a standalone worktree; when guarded is true
// (context-menu action path), it revalidates lock, running sessions, dirty
// files, and unmerged commits against the authoritative model.
func (d *navWorkbenchDemo) removeWorktreeByID(locale, wtID string, guarded bool) bool {
	for pi := range d.Projects {
		p := &d.Projects[pi]
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			if w.ID != wtID {
				continue
			}
			if w.Primary {
				d.LastEvent.Set(navWorkbenchCopy(locale, "EventProtectPrimary"))
				return false
			}
			if guarded && !d.canSafelyRemoveWorktree(w, d.ensureWorktreeMeta(*w)) {
				return false
			}
			branch := w.Branch
			selInside := d.SelectedID == w.ID
			for _, s := range w.Sessions {
				if d.SelectedID == s.ID {
					selInside = true
				}
				d.disposeSessionState(s.ID)
			}
			if m := d.WorktreeMenus[w.ID]; m != nil {
				m.Dismiss()
			}
			delete(d.WorktreeMenus, w.ID)
			delete(d.WorktreeMeta, w.ID)
			copy(p.Worktrees[wi:], p.Worktrees[wi+1:])
			clear(p.Worktrees[len(p.Worktrees)-1:])
			p.Worktrees = p.Worktrees[:len(p.Worktrees)-1]
			if selInside {
				d.selectFallback()
			}
			d.LastEvent.Set(fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventRemovedWorktree"), branch))
			d.structureChanged()
			return true
		}
	}
	return false
}

// removeSelectedWorktree is the lab stress-test helper that removes the
// selected standalone fixture worktree without waiting for idle/clean state.
func (d *navWorkbenchDemo) removeSelectedWorktree(locale string) {
	_, wtID := d.targetProjectAndWorktree()
	if !d.removeWorktreeByID(locale, wtID, false) {
		d.LastEvent.Set(navWorkbenchCopy(locale, "EventProtectPrimary"))
	}
}

func (d *navWorkbenchDemo) selectFallback() {
	for pi := range d.Projects {
		p := &d.Projects[pi]
		for wi := range p.Worktrees {
			for si := range p.Worktrees[wi].Sessions {
				s := p.Worktrees[wi].Sessions[si]
				if !d.Archived[s.ID] && !s.Exiting {
					d.setSelection(s.ID)
					return
				}
			}
		}
		for si := range p.Sessions {
			s := p.Sessions[si]
			if !d.Archived[s.ID] && !s.Exiting {
				d.setSelection(s.ID)
				return
			}
		}
	}
	d.setSelection("")
}

func (d *navWorkbenchDemo) pruneSettledArchives() {
	if len(d.Archived) == 0 {
		return
	}
	isSettled := func(s sidebar.WorkspaceSession) bool {
		if !d.Archived[s.ID] {
			return false
		}
		st := d.Archives[s.ID]
		return st == nil || st.Phase() != undobutton.Succeeded || st.Settled()
	}
	prunedSelected := false
	prune := func(sessions []sidebar.WorkspaceSession) []sidebar.WorkspaceSession {
		kept := sessions[:0]
		for _, s := range sessions {
			if isSettled(s) {
				if d.SelectedID == s.ID {
					prunedSelected = true
				}
				d.disposeSessionState(s.ID)
				continue
			}
			kept = append(kept, s)
		}
		clear(sessions[len(kept):])
		return kept
	}
	for pi := range d.Projects {
		p := &d.Projects[pi]
		p.Sessions = prune(p.Sessions)
		for si := range p.Sessions {
			p.Sessions[si].Exiting = d.Archived[p.Sessions[si].ID]
		}
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			w.Sessions = prune(w.Sessions)
			for si := range w.Sessions {
				w.Sessions[si].Exiting = d.Archived[w.Sessions[si].ID]
			}
		}
	}
	if prunedSelected {
		d.selectFallback()
	}
}

func clearSessionUnread(st *sidebar.SessionStatus) {
	st.Unread = false
	if st.Tone == session.Unread {
		st.Tone = session.Idle
	}
}

func (d *navWorkbenchDemo) markSessionRead(sessionID string) {
	for pi := range d.Projects {
		p := &d.Projects[pi]
		for si := range p.Sessions {
			if p.Sessions[si].ID == sessionID {
				clearSessionUnread(&p.Sessions[si].Status)
				return
			}
		}
		for wi := range p.Worktrees {
			for si := range p.Worktrees[wi].Sessions {
				if p.Worktrees[wi].Sessions[si].ID == sessionID {
					clearSessionUnread(&p.Worktrees[wi].Sessions[si].Status)
					return
				}
			}
		}
	}
}

func (d *navWorkbenchDemo) handleWorktreeAction(locale, projID string, wt sidebar.WorkspaceWorktree, action sidebar.WorktreeMenuActionID) {
	defer d.Filter.Invalidate()
	orig := d.findWorktreeByID(wt.ID)
	if orig == nil {
		return
	}
	meta := d.ensureWorktreeMeta(*orig)
	switch action {
	case sidebar.WorktreeActionOpenWorkspace:
		d.setSelection(orig.ID)
		d.LastEvent.Set(fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventOpenedWorktree"), orig.Branch))
	case sidebar.WorktreeActionNewSession:
		d.createSessionInTarget(locale, projID, orig.ID)
	case sidebar.WorktreeActionCommit:
		meta.DirtyFiles = 0
		meta.Ahead++
		meta.UnmergedCommits++
		d.LastEvent.Set(fmt.Sprintf("%s · %s", worktreeMenuCopy(locale, "ActionCommit"), orig.Branch))
	case sidebar.WorktreeActionMergeToBase:
		meta.UnmergedCommits = 0
		d.LastEvent.Set(fmt.Sprintf("%s · %s (%s)", navWorkbenchCopy(locale, "EventWorktreeMenu"), orig.Branch, string(action)))
	case sidebar.WorktreeActionPublishBranch:
		meta.HasUpstream = true
		meta.Ahead = 0
		d.LastEvent.Set(fmt.Sprintf("%s · %s", worktreeMenuCopy(locale, "ActionPublish"), orig.Branch))
	case sidebar.WorktreeActionPush:
		meta.Ahead = 0
		d.LastEvent.Set(fmt.Sprintf("%s · %s", worktreeMenuCopy(locale, "ActionPush"), orig.Branch))
	case sidebar.WorktreeActionSyncBase:
		meta.Behind = 0
		d.LastEvent.Set(fmt.Sprintf("%s · %s", worktreeMenuCopy(locale, "ActionSync"), orig.Branch))
	case sidebar.WorktreeActionRemove:
		d.removeWorktreeByID(locale, orig.ID, true)
	default:
		d.LastEvent.Set(fmt.Sprintf("%s · %s (%s)", navWorkbenchCopy(locale, "EventWorktreeMenu"), orig.Branch, string(action)))
	}
}

func (d *navWorkbenchDemo) handleSessionAction(locale, projID, wtID string, sess sidebar.WorkspaceSession, action sidebar.SessionMenuActionID) {
	defer d.Filter.Invalidate()
	switch action {
	case sidebar.SessionActionDetails:
		d.openSession(sess.ID)
		d.LastEvent.Set(fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventOpenedSession"), sess.Title))
	case sidebar.SessionActionFork:
		d.createSessionInTarget(locale, projID, wtID)
	case sidebar.SessionActionQuit, sidebar.SessionActionResume:
		if (action == sidebar.SessionActionResume) == (sess.Status.Tone == session.Hibernated) {
			d.toggleHibernateByID(locale, sess.ID)
		} else {
			d.LastEvent.Set(action.CommandLabel() + " · " + sess.Title)
		}
	case sidebar.SessionActionArchive, sidebar.SessionActionDelete:
		d.removeSessionByID(locale, sess.ID)
	default:
		d.LastEvent.Set(action.CommandLabel() + " · " + sess.Title)
	}
}

func (d *navWorkbenchDemo) hierarchyModifiedCount() int {
	d.Filter.Track()
	n := 0
	if !d.Prefs.ShowWorktrees() {
		n++
	}
	if !d.Prefs.ShowWorktreeGuides() {
		n++
	}
	if !d.Prefs.ShowWorktreeNodes() {
		n++
	}
	if d.Prefs.Sort == sidebar.WorkspaceSortName || d.Prefs.Sort == sidebar.WorkspaceSortStatus {
		n++
	}
	return n
}

func (d *navWorkbenchDemo) resetHierarchy() {
	defer d.Filter.Invalidate()
	d.Prefs.HideWorktrees = false
	d.Prefs.HideWorktreeGuides = false
	d.Prefs.HideWorktreeNodes = false
	d.Prefs.Sort = ""
}

func (d *navWorkbenchDemo) badgesModifiedCount() int {
	d.Filter.Track()
	n := 0
	if !d.Prefs.ShowWorkerBadges() {
		n++
	}
	if d.runtimeTagMode() != sidebar.RuntimeTagHover {
		n++
	}
	if d.BadgeTint.Get().IsSet() {
		n++
	}
	return n
}

func (d *navWorkbenchDemo) resetBadges() {
	defer d.Filter.Invalidate()
	d.Prefs.HideWorkerBadges = false
	d.Prefs.HideRuntimeTag = false
	d.AlwaysShowRuntimeTag.Set(false)
	d.BadgeTint.Set(theme.Tint{})
}

func (d *navWorkbenchDemo) dotsModifiedCount() int {
	n := 0
	if d.DotSemantics.Get() != "" && d.DotSemantics.Get() != "full" {
		n++
	}
	if d.DotSaturation.Get() != "" && d.DotSaturation.Get() != "standard" {
		n++
	}
	return n
}

func (d *navWorkbenchDemo) resetDots() {
	d.DotSemantics.Set("full")
	d.DotSaturation.Set("standard")
}

func (d *navWorkbenchDemo) hoverFieldsDefault() bool {
	return *d.HoverFields.Get() == defaultSessionHoverFields()
}

func (d *navWorkbenchDemo) hoverModifiedCount() int {
	d.Filter.Track()
	n := 0
	if !d.Prefs.HoverEnabled() {
		n++
	}
	if d.HoverWarmMode.Get() != "" && d.HoverWarmMode.Get() != "calm" {
		n++
	}
	if !d.hoverFieldsDefault() {
		n++
	}
	return n
}

func (d *navWorkbenchDemo) resetHover() {
	defer d.Filter.Invalidate()
	d.Prefs.DisableHoverCard = false
	d.HoverWarmMode.Set("calm")
	d.HoverFieldOrder.Cancel()
	d.HoverFields.Set(new(defaultSessionHoverFields()))
}

func (d *navWorkbenchDemo) spotlightModifiedCount() int {
	n := 0
	if !d.JumpEnabled.Get() {
		n++
	}
	if d.JumpModifier.Get() != "" && d.JumpModifier.Get() != "alt" {
		n++
	}
	if !d.WorktreePeekEnabled.Get() {
		n++
	}
	if d.WorktreePeekModifier.Get() != "" && d.WorktreePeekModifier.Get() != "alt-shift" {
		n++
	}
	return n
}

func (d *navWorkbenchDemo) resetSpotlight() {
	d.JumpEnabled.Set(true)
	d.JumpModifier.Set("alt")
	d.JumpSimulated.Set(false)
	d.WorktreePeekEnabled.Set(true)
	d.WorktreePeekModifier.Set("alt-shift")
	d.WorktreePeekSimulated.Set(false)
}

func (d *navWorkbenchDemo) isPrefsDefault() bool {
	return d.hierarchyModifiedCount() == 0 &&
		d.badgesModifiedCount() == 0 &&
		d.dotsModifiedCount() == 0 &&
		d.hoverModifiedCount() == 0 &&
		d.spotlightModifiedCount() == 0
}

func (d *navWorkbenchDemo) resetPrefs() {
	d.resetHierarchy()
	d.resetBadges()
	d.resetDots()
	d.resetHover()
	d.resetSpotlight()
	d.SettingsUI.resetFocus()
}

func (d *navWorkbenchDemo) summaryLine(locale string) string {
	d.Filter.Track()
	tree := navWorkbenchCopy(locale, "SummaryWorktrees")
	if !d.Prefs.ShowWorktrees() {
		tree = navWorkbenchCopy(locale, "SummaryFlattened")
	}
	dot := navWorkbenchCopy(locale, "DotSemFull")
	if d.dotSemantics() == session.DotMinimal {
		dot = navWorkbenchCopy(locale, "DotSemMinimal")
	}
	tint := navWorkbenchTintReadout(locale, d.BadgeTintEdit.PreviewTint(d.BadgeTint.Get()))
	return tree + " · " + dot + " · " + tint
}
