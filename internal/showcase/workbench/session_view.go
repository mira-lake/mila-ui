package workbench

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/messagenav"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/meter"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

const (
	sessionReadingMaxWidth float32 = 780
	sessionExpandedHeight  float32 = 360
)

// sessionViewState owns retained per-session scroll, composer, attachment,
// execution selector, context capacity, and voice dictation state for one
// mounted session view. Call close when retiring the owning session tab.
type sessionViewState struct {
	progress    func()
	canvas      threadpanel.SessionCanvasState
	msgNav      messagenav.NavigatorState
	msgNavPrefs *ui.Signal[messagenav.NavigatorPrefs]
	activeID    *ui.Signal[string]
	landing     outlineLanding
	composer    composer.State
	files       *dropzone.State
	context     *meter.ContextCapacityState
	exec        sessionExecutionState

	executionRevision *ui.Signal[uint64]
	mounted           *sessionMount

	contextLocale   string
	compaction      *ui.Signal[*meter.ContextCompaction]
	compactSeq      int
	compactStartRef meter.ContextRef
	compactReqID    string
	compactDue      time.Time
	compactNext     meter.ContextSnapshot
	compactReleased float64
	voice           *ui.Signal[*sessionVoice]

	b2               b2SessionState
	fallbackB2Prefs  threadpanel.CompanionPrefs
	cachePolicyState threadpanel.CachePolicyState
	cachePolicyMode  threadpanel.CachePolicyMode
	script           *replyScript
	queuePaused      *ui.Signal[bool]
	working          sessionWorkingState
	transcript       sessionTranscriptState
}

func (s *sessionViewState) ensureReady(locale string) {
	s.exec.ensureSeeded()
	s.b2.ensureInitialized()
	s.transcript.ensureInitialized()
	if s.files == nil {
		s.queuePaused = ui.NewSignal(false)
		turn := initialSessionTurn()
		if s.transcript.fresh {
			turn = sessionTurn{}
		}
		if n := len(s.transcript.extraMsgs); n > 0 {
			turn.round = s.transcript.extraMsgs[n-1].round
		} else if s.transcript.saved.count > 0 {
			turn.round = s.transcript.saved.count + 2
		}
		s.working.ensureSeeded(locale, turn)
		s.files = dropzone.NewState()
		s.context = newSessionContextState(locale, s.exec.activeModelShortLabel(), s.exec.activeModelIcon())
		s.contextLocale = locale
		s.compaction = ui.NewSignal(&meter.ContextCompaction{})
		s.voice = ui.NewSignalFunc(&sessionVoice{}, func(a, b *sessionVoice) bool { return *a == *b })
		s.msgNavPrefs = ui.NewSignal(messagenav.NavigatorPrefs{})
		s.activeID = ui.NewSignal("")
		s.executionRevision = ui.NewSignal(uint64(0))
	}
}

func (s *sessionViewState) dismissTransient() {
	if s == nil || s.files == nil {
		return
	}
	s.canvas.DismissTransient()
	s.cachePolicyState.DismissTransient()
	s.msgNav.SetOpen(false)
	s.working.dismissTransient()
	s.transcript.t1Group.Dismiss()
	s.context.Dismiss()
}

func (s *sessionViewState) close() {
	if s == nil || s.transcript.retired {
		return
	}
	if m := s.mounted; m != nil {
		s.mounted = nil
		m.stopClock()
		if m.cancelVoice != nil {
			m.cancelVoice()
		}
	}
	s.dismissTransient()
	s.progress = nil
	s.script = nil
	s.transcript.close()
	if s.files == nil {
		return
	}
	s.composer.Close()
	s.files.Close()
	s.files = nil
	s.context = nil
}

// sessionEnvFooterData supplies the host-resolved context rendered in the
// subtle single-line footer strip beneath the session composer.
type sessionEnvFooterData struct {
	Visible           bool
	VisibleFunc       func() bool
	Node              string
	ProjectLabel      string
	Branch            string
	IsPrimaryWorktree bool
	HasWorktree       bool
	OnHide            func()
}

// sessionViewOptions configures the reusable two-zone session layout built on
// threadpanel.SessionCanvas: a full-width scrollable transcript column with a
// far-right scrollbar, synchronized bottom-docked composer, top-left
// turn rail, and true-floating dual-mode companion pane.
type sessionViewOptions struct {
	Locale             string
	Placeholder        string
	ReduceMotion       bool
	WorkspaceFiles     []string
	WorkspaceFilesFunc func() []string
	OnPrefsChange      func()
	ProviderRemaining  func(providerID string) (float64, bool)
	B2Prefs            *threadpanel.CompanionPrefs
	B2Data             b2Data
	EnvFooter          *sessionEnvFooterData
	WorkingMinimal     bool
	WorkingHideAct     bool
	PlanTint           bool
	HideUsageBorder    bool
	OnOpenChanges      func(path string)
	OnOpenFile         func(path string)
}

func renderSessionView(state *sessionViewState, o sessionViewOptions) ui.Element {
	if state == nil || state.transcript.retired {
		return ui.Box().Style(style.Size(style.Fill))
	}
	locale := o.Locale
	if locale == "" {
		locale = ui.Current().Locale()
	}
	state.ensureReady(locale)
	owner := state.mountSession(locale)
	if state.contextLocale != locale {
		ui.Current().Post(func() {
			if state.mounted == owner {
				state.localizeContext(locale)
			}
		})
	}
	prefs := o.B2Prefs
	if prefs == nil {
		prefs = &state.fallbackB2Prefs
	}
	notify := func() {
		if state.mounted == owner && o.OnPrefsChange != nil {
			o.OnPrefsChange()
		}
	}
	policy := ui.NewSignal(string(state.cachePolicyMode))
	buildCanvas := func() ui.Element {
		renderRow := func(key uint64) {
			renderSessionRow(&state.transcript, state.transcript.rowIndex(key), locale, o.ReduceMotion, sessionTranscriptActions{
				OnOpenChanges: o.OnOpenChanges,
				OnOpenFile:    o.OnOpenFile,
				OnApplyB2Mode: func(showPlan bool) {
					if state.mounted != owner || prefs.IsVisible(b2CardPlanID) == showPlan {
						return
					}
					prefs.SetVisible(b2CardPlanID, showPlan)
					state.canvas.Companion.Refresh()
					notify()
				},
			})
		}
		return threadpanel.SessionListCanvas(&state.canvas, state.transcript.rows, state.transcript.rowIndex, renderRow, threadpanel.SessionCanvasOptions{
			Label:    wbProp(locale, "会话画布", "Session canvas"),
			MaxWidth: sessionReadingMaxWidth,
			LatestLabel: func() string {
				if state.transcript.messageCount.Get() == 0 {
					return ""
				}
				return wbText(locale, "回到最新", "Jump to latest")
			},
			BottomDock: func() {
				renderSessionComposer(state, o, locale)
				renderSessionEnvFooter(o.EnvFooter, locale, o.ReduceMotion)
			},
			LeftRail: func() { state.renderOutline(locale, o.ReduceMotion) },
			Companion: threadpanel.CompanionOptions{
				Prefs:         prefs,
				OnPrefsChange: func(threadpanel.CompanionPrefs) { notify() },
				Cards:         sessionB2CompanionCards(state, o.B2Data, locale, o.ReduceMotion),
				LeadingActions: func() {
					threadpanel.CachePolicyControl(&state.cachePolicyState, threadpanel.CachePolicyOptions{
						Mode:   func() threadpanel.CachePolicyMode { return threadpanel.CachePolicyMode(policy.Get()) },
						Labels: sessionCachePolicyLabels(locale),
						OnChange: func(next threadpanel.CachePolicyMode) {
							if state.mounted == owner {
								state.cachePolicyMode = next
								policy.Set(string(next))
							}
						},
					}).Key("session-cache-policy")
				},
				Labels: sessionB2CompanionLabels(locale),
			},
		}).Key("session-view")
	}
	build := buildCanvas
	if demo := state.transcript.paging; demo != nil {
		build = func() ui.Element {
			return ui.Column().Style(style.Size(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
				demo.render(state, locale, owner)
				buildCanvas().Style(style.Height(0), style.Grow(1))
			})
		}
	}
	if o.ReduceMotion {
		return theme.WithReducedMotion(ui.NewSignal(true), func() {
			build()
		}).Style(style.Size(style.Fill), style.MinWidth(0), style.MinHeight(0))
	}
	return build()
}

func renderSessionEnvFooter(data *sessionEnvFooterData, locale string, reduced bool) {
	if data == nil || data.VisibleFunc == nil && !data.Visible {
		return
	}
	projIcon := icons.Folder()
	projText := data.ProjectLabel
	branch := ""
	if data.HasWorktree {
		projIcon = icons.FolderGit2()
		if data.IsPrimaryWorktree && projText != "" {
			projText = projText + " · " + wbText(locale, "主 Worktree", "main Worktree")
		}
		branch = data.Branch
	}
	render := func() {
		threadpanel.SessionEnvFooter(threadpanel.SessionEnvFooterOptions{
			Label:       wbProp(locale, "底部环境条", "Bottom environment bar"),
			Node:        prop.Str(data.Node),
			NodeIcon:    func() *ui.SVG { return nodeHostIcon(data.Node) },
			Project:     prop.Str(projText),
			ProjectIcon: func() *ui.SVG { return projIcon },
			Branch:      prop.Str(branch),
			HideLabel:   wbProp(locale, "隐藏底部环境条", "Hide environment bar"),
			OnHide:      data.OnHide,
		}).Key("session-env-footer")
	}
	if data.VisibleFunc != nil {
		ui.Show(data.VisibleFunc, render)
	} else {
		render()
	}
}
