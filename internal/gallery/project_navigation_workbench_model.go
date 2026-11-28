package gallery

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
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

type navWorkbenchCodeKey struct {
	showWorktrees       bool
	showWorktreeGuides  bool
	showWorkerBadges    bool
	badgeTint           int
	runtimeMode         sidebar.RuntimeTagMode
	dotSemantics        status.SessionDotSemantics
	dotSaturation       status.SessionDotSaturation
	hoverEnabled        bool
	jumpEnabled         bool
	jumpModifier        string
	worktreePeekEnabled bool
	worktreePeekMod     string
	reduced             bool
}

type navWorkbenchDemo struct {
	Projects     []sidebar.WorkspaceProject
	SelectedID   string
	WorktreeMeta map[string]*navWorkbenchWorktreeMeta
	SessionMeta  map[string]*navWorkbenchSessionMeta

	// Orthogonal display and interaction preferences (shared by ProjectNavigation-04 and -05).
	ShowWorktrees         bool
	ShowWorktreeGuides    bool
	SortMode              string
	ShowWorkerBadges      bool
	BadgeTint             float64
	ShowRuntimeTag        bool
	AlwaysShowRuntimeTag  bool
	DotSemantics          string
	DotSaturation         string
	HoverEnabled          bool
	HoverWarmMode         string
	HoverFields           []sessionHoverFieldSetting
	HoverFieldOrder       reorderlist.State
	JumpEnabled           bool
	JumpModifier          string
	JumpSimulated         bool
	WorktreePeekEnabled   bool
	WorktreePeekModifier  string
	WorktreePeekSimulated bool
	Reduced               bool

	// Top-bar quick search and composable view/filter control menu state.
	SearchOpen           bool
	SearchQuery          string
	ViewMenuOpen         bool
	HideHibernated       bool
	HideEmptyWorktrees   bool
	FilterStatRunning    bool
	FilterStatWaiting    bool
	FilterStatIdle       bool
	FilterStatHibernated bool
	FilterTypeAgent      bool
	FilterTypeCLI        bool
	FilterUnreadYes      bool
	FilterUnreadNo       bool
	FilterWorkersYes     bool
	FilterWorkersNo      bool
	ProjectVisible       map[string]*bool

	// Retained interactive states (disposed in close).
	HoverScope    hovercard.Scope
	WorktreeMenus map[string]*menu.ActionMenuState
	SessionMenus  map[string]*menu.ActionMenuState
	Archives      map[string]*button.UndoButtonState
	Archived      map[string]bool

	Scroll      ui.ScrollState
	RevealID    string
	RevealSeq   uint64
	LastEvent   string
	NextSeq     int
	locale      string
	initialized bool
	code        exampleCodeCache[navWorkbenchCodeKey]
}

type navWorkbenchFamily struct{ Form, Module, Preview navWorkbenchDemo }

func (f *navWorkbenchFamily) close() {
	f.Form.close()
	f.Module.close()
	f.Preview.close()
}

func (d *navWorkbenchDemo) close() {
	d.HoverScope.Close()
	for _, st := range d.Archives {
		if st != nil {
			st.Close()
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
	if !d.ShowRuntimeTag {
		return sidebar.RuntimeTagHidden
	}
	if d.AlwaysShowRuntimeTag {
		return sidebar.RuntimeTagAlways
	}
	return sidebar.RuntimeTagHover
}

func (d *navWorkbenchDemo) dotSemantics() status.SessionDotSemantics {
	if d.DotSemantics == "focused" {
		return status.SessionDotFocused
	}
	return status.SessionDotFull
}

func (d *navWorkbenchDemo) dotSaturation() status.SessionDotSaturation {
	switch d.DotSaturation {
	case "soft":
		return status.SessionDotSoft
	case "mono":
		return status.SessionDotMonochrome
	default:
		return status.SessionDotStandard
	}
}

func (d *navWorkbenchDemo) hoverWarmDelay() time.Duration {
	if d.HoverWarmMode == "instant" {
		return -1
	}
	return hovercard.SlowWarmDelay
}

func (d *navWorkbenchDemo) jumpModifier() ui.Modifiers {
	switch d.JumpModifier {
	case "ctrl":
		return ui.Ctrl
	case "ctrl-alt":
		return ui.Ctrl | ui.Alt
	default:
		return ui.Alt
	}
}

func (d *navWorkbenchDemo) worktreePeekModifier() ui.Modifiers {
	switch d.WorktreePeekModifier {
	case "ctrl-shift":
		return ui.Ctrl | ui.Shift
	default:
		return ui.Alt | ui.Shift
	}
}

func (d *navWorkbenchDemo) applyDefaultPrefs() {
	d.ShowWorktrees = true
	d.ShowWorktreeGuides = true
	d.SortMode = "recent"
	d.ShowWorkerBadges = true
	d.BadgeTint = float64(sidebar.DefaultWorkspaceBadgeTint * 100)
	d.ShowRuntimeTag = true
	d.AlwaysShowRuntimeTag = false
	d.DotSemantics = "full"
	d.DotSaturation = "standard"
	d.HoverEnabled = true
	d.HoverWarmMode = "calm"
	d.HoverFields = defaultSessionHoverFields()
	d.JumpEnabled = true
	d.JumpModifier = "alt"
	d.JumpSimulated = false
	d.WorktreePeekEnabled = true
	d.WorktreePeekModifier = "alt-shift"
	d.WorktreePeekSimulated = false
	d.Reduced = false
}

func (d *navWorkbenchDemo) applyDefaultFilters() {
	d.HideHibernated = false
	d.HideEmptyWorktrees = false
	d.FilterStatRunning = true
	d.FilterStatWaiting = true
	d.FilterStatIdle = true
	d.FilterStatHibernated = true
	d.FilterTypeAgent = true
	d.FilterTypeCLI = true
	d.FilterUnreadYes = true
	d.FilterUnreadNo = true
	d.FilterWorkersYes = true
	d.FilterWorkersNo = true
	for _, ptr := range d.ProjectVisible {
		if ptr != nil {
			*ptr = true
		}
	}
}

func (d *navWorkbenchDemo) init(locale string) {
	if !d.initialized {
		d.applyDefaultPrefs()
		d.ProjectVisible = make(map[string]*bool)
		d.applyDefaultFilters()
		d.WorktreeMenus = make(map[string]*menu.ActionMenuState)
		d.SessionMenus = make(map[string]*menu.ActionMenuState)
		d.Archives = make(map[string]*button.UndoButtonState)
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
	d.close()
	d.applyDefaultPrefs()
	d.SearchOpen = false
	d.SearchQuery = ""
	d.ViewMenuOpen = false
	clear(d.ProjectVisible)
	d.applyDefaultFilters()
	d.Scroll = ui.ScrollState{}
	d.RevealID = ""
	d.LastEvent = ""
	d.NextSeq = 0
	clear(d.Archived)
	d.seedData(locale)
	d.locale = locale
}

func (d *navWorkbenchDemo) seedData(locale string) {
	d.Projects = initialWorkbenchProjects(locale)
	d.WorktreeMeta = initialWorkbenchWorktreeMeta()
	d.SessionMeta = initialWorkbenchSessionMeta(locale)
	d.SelectedID = "wb-sess-routing"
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

func initialWorkbenchWorktreeMeta() map[string]*navWorkbenchWorktreeMeta {
	return map[string]*navWorkbenchWorktreeMeta{
		"wb-wt-mila-main": {
			BaseRef: "origin/main", Ahead: 1, HasRemote: true, HasUpstream: true,
			Node: "node-west-01", Path: "/srv/workspaces/mila-ui",
		},
		"wb-wt-mila-nav": {
			BaseRef: "main", Ahead: 3, Behind: 1, DirtyFiles: 4, HasRemote: true, HasUpstream: true,
			Node: "node-west-01", Path: "/srv/worktrees/mila-ui/session-nav",
			ActiveShellNames: []string{"zsh"}, PRURL: "PR #142",
		},
		"wb-wt-mila-clip": {
			BaseRef: "main", Ahead: 2, HasRemote: true, HasUpstream: false,
			Node: "node-west-01", Path: "/srv/worktrees/mila-ui/scroll-clip",
		},
		"wb-wt-mila-empty": {
			BaseRef: "main", HasRemote: true, HasUpstream: true,
			Node: "node-west-01", Path: "/srv/worktrees/mila-ui/sandbox",
		},
		"wb-wt-docs-main": {
			BaseRef: "origin/main", HasRemote: true, HasUpstream: true,
			Node: "node-west-01", Path: "/srv/workspaces/docs-site",
		},
	}
}

func initialWorkbenchSessionMeta(locale string) map[string]*navWorkbenchSessionMeta {
	return map[string]*navWorkbenchSessionMeta{
		"wb-sess-audit": {
			Program: "Gemini", FamilyWorkers: 2,
			Values: map[string]string{
				"node": "node-west-01", "worktree": "main", "git": "+38 / -12 · 2 files",
				"model": "Gemini 2.5 Pro", "activity": "6m ago", "context": "34% · 68k / 200k",
			},
			Workers: []sidebar.SessionHoverWorker{
				{ID: "a1", Title: navHoverCopy(locale, "WorkerReview"), Runtime: status.RuntimeExec, Tone: status.SessionRunning, Detail: "1m 10s"},
			},
		},
		"wb-sess-routing": {
			Program: "Codex", FamilyWorkers: 12,
			Values: map[string]string{
				"node": "node-west-01", "worktree": "feat/session-nav", "git": "+184 / -42 · 4 files",
				"queue": navHoverCopy(locale, "QueuePausedDetail"), "model": "Sol · medium",
				"activity": navHoverCopy(locale, "ActivityActive"), "context": "68% · 136k / 200k",
				"plan": navHoverCopy(locale, "PlanProgress"),
			},
			Workers: []sidebar.SessionHoverWorker{
				{ID: "w1", Title: navHoverCopy(locale, "WorkerReview"), Runtime: status.RuntimeExec, Tone: status.SessionRunning, Detail: "2m 14s"},
				{ID: "w2", Title: navHoverCopy(locale, "WorkerTests"), Runtime: status.RuntimeExec, Tone: status.SessionRunning, Detail: "48s"},
				{ID: "w3", Title: navHoverCopy(locale, "WorkerDiff"), Runtime: status.RuntimeAgent, Tone: status.SessionWaiting, Detail: "5m 02s"},
			},
		},
		"wb-sess-cli": {
			Program: "Claude",
			Values: map[string]string{
				"node": "node-west-01", "worktree": "feat/session-nav", "git": "+184 / -42 · 4 files",
				"model": "Claude Code", "activity": "24m ago", "context": "19% · 38k / 200k",
			},
		},
		"wb-sess-clip": {
			Program: "Codex",
			Values: map[string]string{
				"node": "node-west-01", "worktree": "fix/scroll-clip", "git": "+24 / -8 · 1 file",
				"model": "Sol · high", "activity": "3m ago", "context": "41% · 82k / 200k",
			},
		},
		"wb-sess-guide": {
			Program: "Claude",
			Values: map[string]string{
				"node": "node-west-01", "worktree": "main", "git": navWorkbenchCopy(locale, "HoverCleanTree"),
				"model": "Claude Sonnet", "activity": "1h ago", "context": "22% · 44k / 200k",
			},
		},
		"wb-sess-checklist": {
			Program: "Gemini",
			Values: map[string]string{
				"node": "local-desktop", "activity": "4m ago", "model": "Gemini 2.5 Pro",
				"plan": navHoverCopy(locale, "PlanProgress"),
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
	freshMeta := initialWorkbenchSessionMeta(locale)
	for id, m := range freshMeta {
		if existing := d.SessionMeta[id]; existing != nil {
			existing.Values = m.Values
			existing.Workers = m.Workers
		}
	}
}

func (d *navWorkbenchDemo) ensureWorktreeMeta(wt sidebar.WorkspaceWorktree) *navWorkbenchWorktreeMeta {
	if d.WorktreeMeta == nil {
		d.WorktreeMeta = make(map[string]*navWorkbenchWorktreeMeta)
	}
	if m := d.WorktreeMeta[wt.ID]; m != nil {
		return m
	}
	base := "main"
	if wt.Primary {
		base = "origin/main"
	}
	m := &navWorkbenchWorktreeMeta{
		BaseRef: base, HasRemote: true, HasUpstream: wt.Primary,
		Node: "node-west-01", Path: "/srv/worktrees/mila-ui/" + strings.ReplaceAll(wt.Branch, "/", "-"),
	}
	d.WorktreeMeta[wt.ID] = m
	return m
}

func (d *navWorkbenchDemo) ensureSessionMeta(sess sidebar.WorkspaceSession, wt *sidebar.WorkspaceWorktree) *navWorkbenchSessionMeta {
	if d.SessionMeta == nil {
		d.SessionMeta = make(map[string]*navWorkbenchSessionMeta)
	}
	if m := d.SessionMeta[sess.ID]; m != nil {
		return m
	}
	vals := map[string]string{"node": "node-west-01"}
	if wt != nil && wt.Branch != "" {
		vals["worktree"] = wt.Branch
	}
	m := &navWorkbenchSessionMeta{Program: "Codex", Values: vals}
	d.SessionMeta[sess.ID] = m
	return m
}

func (d *navWorkbenchDemo) worktreeMenuState(id string) *menu.ActionMenuState {
	if d.WorktreeMenus == nil {
		d.WorktreeMenus = make(map[string]*menu.ActionMenuState)
	}
	st := d.WorktreeMenus[id]
	if st == nil {
		st = new(menu.ActionMenuState)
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
		st = new(menu.ActionMenuState)
		d.SessionMenus[id] = st
	}
	return st
}

func (d *navWorkbenchDemo) buildHoverFields(locale string, values map[string]string) []sidebar.SessionHoverField {
	if len(values) == 0 {
		return nil
	}
	fields := make([]sidebar.SessionHoverField, 0, len(d.HoverFields))
	for _, setting := range d.HoverFields {
		if !setting.visible {
			continue
		}
		val := values[setting.id]
		if val == "" {
			continue
		}
		var icon *ui.SVG
		mono := false
		switch setting.id {
		case "worktree":
			icon, mono = icons.GitBranch(), true
		case "node":
			icon, mono = icons.Server(), true
		case "model":
			icon = icons.Cpu()
		case "activity":
			icon = icons.Clock()
		case "git":
			icon, mono = icons.FileDiff(), true
		case "queue":
			icon = icons.ListOrdered()
		case "context":
			icon, mono = icons.Gauge(), true
		case "plan":
			icon = icons.ListChecks()
		}
		fields = append(fields, sidebar.SessionHoverField{
			ID:        setting.id,
			Label:     navHoverCopy(locale, "Field_"+setting.id),
			Value:     val,
			Icon:      icon,
			Monospace: mono,
		})
	}
	return fields
}

func (d *navWorkbenchDemo) reveal(id string) {
	d.RevealID = id
	d.RevealSeq++
}

func (d *navWorkbenchDemo) createProject(locale string) {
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
				ID: wtID, Branch: "main", Primary: true, Expanded: true,
				Sessions: []sidebar.WorkspaceSession{
					{
						ID: sessID, Title: title, ProviderIcon: brands.OpenAI(), Runtime: status.RuntimeAgent,
						Status: status.SessionStatusOptions{Tone: status.SessionRunning},
					},
				},
			},
		},
	})
	d.SelectedID = sessID
	d.reveal(sessID)
	d.LastEvent = fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventCreatedProject"), label)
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
		d.LastEvent = navWorkbenchCopy(locale, "EventNoSessionSelected")
	}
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

func (d *navWorkbenchDemo) disposeSessionState(id string) {
	if st := d.Archives[id]; st != nil {
		st.Close()
		delete(d.Archives, id)
	}
	delete(d.Archived, id)
	delete(d.SessionMenus, id)
	delete(d.SessionMeta, id)
}

func (d *navWorkbenchDemo) removeSessionByID(locale, id string) bool {
	for pi := range d.Projects {
		p := &d.Projects[pi]
		if idx := slices.IndexFunc(p.Sessions, func(s sidebar.WorkspaceSession) bool { return s.ID == id }); idx >= 0 {
			removed := p.Sessions[idx]
			d.disposeSessionState(removed.ID)
			p.Sessions = slices.Delete(p.Sessions, idx, idx+1)
			if d.SelectedID == id {
				d.selectFallback()
			}
			d.LastEvent = fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventRemovedSession"), removed.Title)
			return true
		}
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			if idx := slices.IndexFunc(w.Sessions, func(s sidebar.WorkspaceSession) bool { return s.ID == id }); idx >= 0 {
				removed := w.Sessions[idx]
				d.disposeSessionState(removed.ID)
				w.Sessions = slices.Delete(w.Sessions, idx, idx+1)
				if d.SelectedID == id {
					d.selectFallback()
				}
				d.LastEvent = fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventRemovedSession"), removed.Title)
				return true
			}
		}
	}
	return false
}

func (d *navWorkbenchDemo) removeSelectedSession(locale string) {
	if !d.removeSessionByID(locale, d.SelectedID) {
		d.LastEvent = navWorkbenchCopy(locale, "EventNoSessionSelected")
	}
}

func (d *navWorkbenchDemo) removeWorktreeByID(locale, wtID string) bool {
	for pi := range d.Projects {
		p := &d.Projects[pi]
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			if w.ID != wtID {
				continue
			}
			if w.Primary {
				d.LastEvent = navWorkbenchCopy(locale, "EventProtectPrimary")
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
			delete(d.WorktreeMenus, w.ID)
			delete(d.WorktreeMeta, w.ID)
			p.Worktrees = slices.Delete(p.Worktrees, wi, wi+1)
			if selInside {
				d.selectFallback()
			}
			d.LastEvent = fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventRemovedWorktree"), branch)
			return true
		}
	}
	return false
}

func (d *navWorkbenchDemo) removeSelectedWorktree(locale string) {
	_, wtID := d.targetProjectAndWorktree()
	if !d.removeWorktreeByID(locale, wtID) {
		d.LastEvent = navWorkbenchCopy(locale, "EventProtectPrimary")
	}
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
				d.disposeSessionState(s.ID)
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
					d.disposeSessionState(s.ID)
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

func (d *navWorkbenchDemo) handleWorktreeAction(locale, projID string, wt sidebar.WorkspaceWorktree, action sidebar.WorktreeMenuActionID) {
	meta := d.ensureWorktreeMeta(wt)
	switch action {
	case sidebar.WorktreeActionOpenWorkspace:
		d.SelectedID = wt.ID
		d.LastEvent = fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventOpenedWorktree"), wt.Branch)
	case sidebar.WorktreeActionNewSession:
		d.createSessionInTarget(locale, projID, wt.ID)
	case sidebar.WorktreeActionCommit:
		meta.DirtyFiles = 0
		meta.Ahead++
		d.LastEvent = fmt.Sprintf("%s · %s", worktreeMenuCopy(locale, "EventCommitted"), wt.Branch)
	case sidebar.WorktreeActionPublishBranch:
		meta.HasUpstream = true
		meta.Ahead = 0
		d.LastEvent = fmt.Sprintf("%s · %s", worktreeMenuCopy(locale, "EventPublished"), wt.Branch)
	case sidebar.WorktreeActionPush:
		meta.Ahead = 0
		d.LastEvent = fmt.Sprintf("%s · %s", worktreeMenuCopy(locale, "EventPushed"), wt.Branch)
	case sidebar.WorktreeActionSyncBase:
		meta.Behind = 0
		d.LastEvent = fmt.Sprintf("%s · %s", worktreeMenuCopy(locale, "EventSynced"), wt.Branch)
	case sidebar.WorktreeActionRemove:
		d.removeWorktreeByID(locale, wt.ID)
	default:
		d.LastEvent = fmt.Sprintf("%s · %s (%s)", navWorkbenchCopy(locale, "EventWorktreeMenu"), wt.Branch, string(action))
	}
}

func (d *navWorkbenchDemo) handleSessionAction(locale, projID, wtID string, sess sidebar.WorkspaceSession, actionID string) {
	switch actionID {
	case "open":
		d.SelectedID = sess.ID
		d.markSessionRead(sess.ID)
		d.LastEvent = fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventOpenedSession"), sess.Title)
	case "fork":
		d.createSessionInTarget(locale, projID, wtID)
	case "hibernate":
		d.toggleHibernateByID(locale, sess.ID)
	case "mark-read":
		d.markSessionRead(sess.ID)
		d.LastEvent = fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventMarkedRead"), sess.Title)
	case "archive", "delete":
		d.removeSessionByID(locale, sess.ID)
	}
}

func (d *navWorkbenchDemo) sortLabel(locale string) string {
	switch d.SortMode {
	case "name":
		return navWorkbenchCopy(locale, "SortName")
	case "status":
		return navWorkbenchCopy(locale, "SortStatus")
	default:
		return navWorkbenchCopy(locale, "SortRecent")
	}
}

func (d *navWorkbenchDemo) projectVisiblePtr(projectID string) *bool {
	if d.ProjectVisible == nil {
		d.ProjectVisible = make(map[string]*bool)
	}
	ptr := d.ProjectVisible[projectID]
	if ptr == nil {
		v := true
		ptr = &v
		d.ProjectVisible[projectID] = ptr
	}
	return ptr
}

func (d *navWorkbenchDemo) isProjectVisible(projectID string) bool {
	if d.ProjectVisible == nil {
		return true
	}
	if ptr := d.ProjectVisible[projectID]; ptr != nil {
		return *ptr
	}
	return true
}

func (d *navWorkbenchDemo) hiddenProjectCount() int {
	n := 0
	for i := range d.Projects {
		if !d.isProjectVisible(d.Projects[i].ID) {
			n++
		}
	}
	return n
}

func (d *navWorkbenchDemo) showAllProjects() {
	for i := range d.Projects {
		*d.projectVisiblePtr(d.Projects[i].ID) = true
	}
}

func (d *navWorkbenchDemo) visibleDisplayPropCount() int {
	n := 0
	for _, on := range []bool{d.ShowWorktreeGuides, d.ShowWorkerBadges, d.ShowRuntimeTag, d.HoverEnabled} {
		if on {
			n++
		}
	}
	return n
}

func (d *navWorkbenchDemo) showAllDisplayProps() {
	d.ShowWorktreeGuides = true
	d.ShowWorkerBadges = true
	d.ShowRuntimeTag = true
	d.HoverEnabled = true
}

func (d *navWorkbenchDemo) activeFacetCount() int {
	n := 0
	if !d.FilterStatRunning || !d.FilterStatWaiting || !d.FilterStatIdle || !d.FilterStatHibernated {
		n++
	}
	if !d.FilterTypeAgent || !d.FilterTypeCLI {
		n++
	}
	if !d.FilterUnreadYes || !d.FilterUnreadNo {
		n++
	}
	if !d.FilterWorkersYes || !d.FilterWorkersNo {
		n++
	}
	return n
}

func (d *navWorkbenchDemo) activeViewFilterCount() int {
	n := d.activeFacetCount()
	if d.HideHibernated {
		n++
	}
	if d.HideEmptyWorktrees && d.ShowWorktrees {
		n++
	}
	if d.hiddenProjectCount() > 0 {
		n++
	}
	return n
}

func (d *navWorkbenchDemo) isViewMenuModified() bool {
	return (d.SortMode != "" && d.SortMode != "recent") ||
		d.activeViewFilterCount() > 0 ||
		!d.ShowWorktrees || d.visibleDisplayPropCount() < 4
}

func (d *navWorkbenchDemo) resetViewMenu(locale string) {
	d.SortMode = "recent"
	d.ShowWorktrees = true
	d.showAllDisplayProps()
	d.applyDefaultFilters()
	d.LastEvent = navWorkbenchCopy(locale, "EventViewReset")
}

func (d *navWorkbenchDemo) clearFilters() {
	d.SearchQuery = ""
	d.SearchOpen = false
	d.applyDefaultFilters()
}

func (d *navWorkbenchDemo) expandAllWorktrees(locale string) {
	for pi := range d.Projects {
		d.Projects[pi].Expanded = true
		for wi := range d.Projects[pi].Worktrees {
			d.Projects[pi].Worktrees[wi].Expanded = true
		}
	}
	d.LastEvent = navWorkbenchCopy(locale, "EventExpandedAll")
}

func (d *navWorkbenchDemo) hasUnreadSessions() bool {
	for pi := range d.Projects {
		for _, s := range d.Projects[pi].Sessions {
			if status.SessionHasUnread(s.Status.Tone, s.Status.Unread) {
				return true
			}
		}
		for wi := range d.Projects[pi].Worktrees {
			for _, s := range d.Projects[pi].Worktrees[wi].Sessions {
				if status.SessionHasUnread(s.Status.Tone, s.Status.Unread) {
					return true
				}
			}
		}
	}
	return false
}

func (d *navWorkbenchDemo) markAllSessionsRead(locale string) {
	for pi := range d.Projects {
		for si := range d.Projects[pi].Sessions {
			d.Projects[pi].Sessions[si].Status.Unread = false
		}
		for wi := range d.Projects[pi].Worktrees {
			for si := range d.Projects[pi].Worktrees[wi].Sessions {
				d.Projects[pi].Worktrees[wi].Sessions[si].Status.Unread = false
			}
		}
	}
	d.LastEvent = navWorkbenchCopy(locale, "EventMarkedAllRead")
}

func (d *navWorkbenchDemo) sessionMatches(sess sidebar.WorkspaceSession, projLabel, branch, query string) bool {
	if query != "" {
		hit := strings.Contains(strings.ToLower(sess.Title), query) ||
			strings.Contains(strings.ToLower(branch), query) ||
			strings.Contains(strings.ToLower(projLabel), query)
		if !hit {
			return false
		}
	}
	if d.HideHibernated && sess.Status.Tone == status.SessionHibernated {
		return false
	}
	switch sess.Status.Tone {
	case status.SessionRunning:
		if !d.FilterStatRunning {
			return false
		}
	case status.SessionWaiting, status.SessionInterrupting:
		if !d.FilterStatWaiting {
			return false
		}
	case status.SessionIdle, status.SessionUnread:
		if !d.FilterStatIdle {
			return false
		}
	case status.SessionHibernated:
		if !d.FilterStatHibernated {
			return false
		}
	default:
		if !d.FilterStatRunning && !d.FilterStatWaiting && !d.FilterStatIdle && !d.FilterStatHibernated {
			return false
		}
	}
	if sess.Runtime == status.RuntimeCLI {
		if !d.FilterTypeCLI {
			return false
		}
	} else if !d.FilterTypeAgent {
		return false
	}
	unread := status.SessionHasUnread(sess.Status.Tone, sess.Status.Unread)
	if unread && !d.FilterUnreadYes {
		return false
	}
	if !unread && !d.FilterUnreadNo {
		return false
	}
	hasWorkers := sess.ActiveWorkers > 0
	if hasWorkers && !d.FilterWorkersYes {
		return false
	}
	if !hasWorkers && !d.FilterWorkersNo {
		return false
	}
	return true
}

func workbenchSessionToneRank(tone status.SessionTone, unread bool) int {
	switch tone {
	case status.SessionError:
		return 0
	case status.SessionWaiting, status.SessionInterrupting:
		return 1
	case status.SessionRunning:
		return 2
	case status.SessionAgents:
		return 3
	case status.SessionUnread:
		return 4
	case status.SessionIdle:
		if unread {
			return 4
		}
		return 5
	case status.SessionHibernated:
		return 6
	default:
		return 7
	}
}

func sortWorkbenchSessions(sessions []sidebar.WorkspaceSession, mode string) []sidebar.WorkspaceSession {
	if mode == "" || mode == "recent" || len(sessions) <= 1 {
		return sessions
	}
	out := slices.Clone(sessions)
	slices.SortStableFunc(out, func(a, b sidebar.WorkspaceSession) int {
		switch mode {
		case "name":
			return cmp.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
		case "status":
			ra := workbenchSessionToneRank(a.Status.Tone, a.Status.Unread)
			rb := workbenchSessionToneRank(b.Status.Tone, b.Status.Unread)
			if ra != rb {
				return cmp.Compare(ra, rb)
			}
			return cmp.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
		default:
			return 0
		}
	})
	return out
}

// visibleProjects projects d.Projects through active search, filter, visibility,
// and sort criteria while binding every projected project and worktree Open
// pointer back to the authoritative model so disclosure toggles are never lost.
func (d *navWorkbenchDemo) visibleProjects() ([]sidebar.WorkspaceProject, bool) {
	query := strings.ToLower(strings.TrimSpace(d.SearchQuery))
	revealMatches := query != "" || d.activeFacetCount() > 0
	sessionFilter := revealMatches || d.HideHibernated
	hideEmpty := d.HideEmptyWorktrees && d.ShowWorktrees
	projectHidden := d.hiddenProjectCount() > 0
	filtering := sessionFilter || hideEmpty || projectHidden
	if !filtering && (d.SortMode == "" || d.SortMode == "recent") {
		return d.Projects, false
	}
	out := make([]sidebar.WorkspaceProject, 0, len(d.Projects))
	for pi := range d.Projects {
		origP := &d.Projects[pi]
		if !d.isProjectVisible(origP.ID) {
			continue
		}
		proj := *origP
		proj.Open = &origP.Expanded
		if len(origP.Worktrees) > 0 {
			proj.Worktrees = nil
			for wi := range origP.Worktrees {
				origW := &origP.Worktrees[wi]
				if hideEmpty && len(origW.Sessions) == 0 {
					continue
				}
				wt := *origW
				wt.Open = &origW.Expanded
				wtBranchMatch := query != "" && d.activeFacetCount() == 0 && !d.HideHibernated &&
					strings.Contains(strings.ToLower(origW.Branch), query)
				var matched []sidebar.WorkspaceSession
				for _, s := range origW.Sessions {
					if !sessionFilter || wtBranchMatch || d.sessionMatches(s, origP.Label, origW.Branch, query) {
						matched = append(matched, s)
					}
				}
				if hideEmpty && len(matched) == 0 {
					continue
				}
				if !revealMatches || wtBranchMatch || len(matched) > 0 {
					wt.Sessions = sortWorkbenchSessions(matched, d.SortMode)
					if revealMatches && len(wt.Sessions) > 0 {
						forceOpen := true
						wt.Open = &forceOpen
					}
					proj.Worktrees = append(proj.Worktrees, wt)
				}
			}
			if !filtering || len(proj.Worktrees) > 0 {
				if revealMatches {
					forceOpen := true
					proj.Open = &forceOpen
				}
				out = append(out, proj)
			}
			continue
		}
		var matched []sidebar.WorkspaceSession
		for _, s := range origP.Sessions {
			if !sessionFilter || d.sessionMatches(s, origP.Label, "", query) {
				matched = append(matched, s)
			}
		}
		if !sessionFilter || len(matched) > 0 {
			proj.Sessions = sortWorkbenchSessions(matched, d.SortMode)
			if revealMatches {
				forceOpen := true
				proj.Open = &forceOpen
			}
			out = append(out, proj)
		}
	}
	return out, filtering
}

func workbenchWorktreeRunningCount(wt sidebar.WorkspaceWorktree) int {
	n := 0
	for _, s := range wt.Sessions {
		if !s.Exiting && (s.Status.Tone == status.SessionRunning || s.Status.Tone == status.SessionInterrupting) {
			n++
		}
	}
	return n
}

func (d *navWorkbenchDemo) hierarchyModifiedCount() int {
	n := 0
	if !d.ShowWorktrees {
		n++
	}
	if !d.ShowWorktreeGuides {
		n++
	}
	if d.SortMode != "" && d.SortMode != "recent" {
		n++
	}
	return n
}

func (d *navWorkbenchDemo) resetHierarchy() {
	d.ShowWorktrees = true
	d.ShowWorktreeGuides = true
	d.SortMode = "recent"
}

func defaultWorkbenchBadgeTintPct() int {
	return int(math.Round(float64(sidebar.DefaultWorkspaceBadgeTint) * 100))
}

func (d *navWorkbenchDemo) badgesModifiedCount() int {
	n := 0
	if !d.ShowWorkerBadges {
		n++
	}
	if d.runtimeTagMode() != sidebar.RuntimeTagHover {
		n++
	}
	if int(math.Round(d.BadgeTint)) != defaultWorkbenchBadgeTintPct() {
		n++
	}
	return n
}

func (d *navWorkbenchDemo) resetBadges() {
	d.ShowWorkerBadges = true
	d.ShowRuntimeTag = true
	d.AlwaysShowRuntimeTag = false
	d.BadgeTint = float64(defaultWorkbenchBadgeTintPct())
}

func (d *navWorkbenchDemo) dotsModifiedCount() int {
	n := 0
	if d.DotSemantics != "" && d.DotSemantics != "full" {
		n++
	}
	if d.DotSaturation != "" && d.DotSaturation != "standard" {
		n++
	}
	return n
}

func (d *navWorkbenchDemo) resetDots() {
	d.DotSemantics = "full"
	d.DotSaturation = "standard"
}

func (d *navWorkbenchDemo) hoverFieldsDefault() bool {
	def := defaultSessionHoverFields()
	if len(d.HoverFields) != len(def) {
		return false
	}
	for i := range def {
		if d.HoverFields[i] != def[i] {
			return false
		}
	}
	return true
}

func (d *navWorkbenchDemo) hoverModifiedCount() int {
	n := 0
	if !d.HoverEnabled {
		n++
	}
	if d.HoverWarmMode != "" && d.HoverWarmMode != "calm" {
		n++
	}
	if !d.hoverFieldsDefault() {
		n++
	}
	return n
}

func (d *navWorkbenchDemo) resetHover() {
	d.HoverEnabled = true
	d.HoverWarmMode = "calm"
	d.HoverFields = defaultSessionHoverFields()
}

func (d *navWorkbenchDemo) spotlightModifiedCount() int {
	n := 0
	if !d.JumpEnabled {
		n++
	}
	if d.JumpModifier != "" && d.JumpModifier != "alt" {
		n++
	}
	if !d.WorktreePeekEnabled {
		n++
	}
	if d.WorktreePeekModifier != "" && d.WorktreePeekModifier != "alt-shift" {
		n++
	}
	return n
}

func (d *navWorkbenchDemo) resetSpotlight() {
	d.JumpEnabled = true
	d.JumpModifier = "alt"
	d.JumpSimulated = false
	d.WorktreePeekEnabled = true
	d.WorktreePeekModifier = "alt-shift"
	d.WorktreePeekSimulated = false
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
}

func (d *navWorkbenchDemo) summaryLine(locale string) string {
	tree := navWorkbenchCopy(locale, "SummaryWorktrees")
	if !d.ShowWorktrees {
		tree = navWorkbenchCopy(locale, "SummaryFlattened")
	}
	dot := navWorkbenchCopy(locale, "DotSemFull")
	if d.DotSemantics == "focused" {
		dot = navWorkbenchCopy(locale, "DotSemFocused")
	}
	tint := navWorkbenchTintReadout(locale, d.BadgeTint)
	return tree + " · " + dot + " · " + tint
}
