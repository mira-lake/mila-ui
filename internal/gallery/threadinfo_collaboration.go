package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

type threadInfoCollaborationModel struct {
	State           threadpanel.CollaborationState
	Prefs           threadpanel.CollaborationPrefs
	Wide            *ui.Signal[bool]
	SimulateWaiting *ui.Signal[bool]
	Stopped         map[string]bool
	Subscriptions   map[string]threadpanel.CollabSubscription
	Feedback        *ui.Signal[string]
	changed         *ui.Signal[bool]
	rev             *ui.Signal[uint64]
	Now             time.Time
	inited          bool
}

func (m *threadInfoCollaborationModel) close() {
	if m == nil {
		return
	}
	m.State.Close()
}

func (m *threadInfoCollaborationModel) init() {
	if m.inited {
		return
	}
	m.inited = true
	m.Now = threadInfoSampleNow()
	m.Wide = ui.NewSignal(false)
	m.Feedback = ui.NewSignal("")
	m.SimulateWaiting = ui.NewSignal(false)
	m.changed = ui.NewSignal(false)
	m.rev = ui.NewSignal(uint64(0))
	m.Stopped = make(map[string]bool)
	m.Subscriptions = make(map[string]threadpanel.CollabSubscription)
}

func (m *threadInfoCollaborationModel) reset() {
	clear(m.Stopped)
	clear(m.Subscriptions)
	m.SimulateWaiting.Set(false)
	m.Prefs = threadpanel.CollaborationPrefs{}
	m.setFilesOpen(true)
	m.Feedback.Set("")
	m.changed.Set(false)
	if m.rev != nil {
		m.rev.Set(m.rev.Peek() + 1)
	}
	m.State.Refresh()
}

func (m *threadInfoCollaborationModel) setFilesOpen(open bool) {
	if m.State.Expanded == nil {
		m.State.Expanded = make(map[string]*bool)
	}
	m.State.Expanded["wt-files"] = &open
}

func (m *threadInfoCollaborationModel) subFor(id string, fallback threadpanel.CollabSubscription) threadpanel.CollabSubscription {
	if sub, ok := m.Subscriptions[id]; ok {
		return sub
	}
	return fallback
}

func (m *threadInfoCollaborationModel) toggleSimulateWaiting() {
	waiting := !m.SimulateWaiting.Peek()
	m.setFilesOpen(!waiting)
	if waiting {
		delete(m.Stopped, "wt-files")
		delete(m.Stopped, "sub-arch")
		delete(m.Subscriptions, "wt-files")
		m.Feedback.Set("CollabFeedbackSimulated")
	} else {
		m.Feedback.Set("CollabFeedbackCleared")
	}
	m.changed.Set(len(m.Stopped) > 0 || len(m.Subscriptions) > 0)
	m.SimulateWaiting.Set(waiting)
}

func (m *threadInfoCollaborationModel) data(locale string) threadpanel.CollaborationData {
	m.init()
	t := func(key string) string { return threadInfoText(locale, key) }

	applyStop := func(member threadpanel.CollabMember) threadpanel.CollabMember {
		if m.Stopped[member.ID] {
			member.Completed = true
			member.Tone = status.SessionIdle
			member.CanStop = false
			member.FinishedAt = m.Now
			member.UpdatedAt = m.Now
		}
		return member
	}

	subArchTone := status.SessionRunning
	subArchSummary := t("CollabSubArchSummary")
	if m.SimulateWaiting.Get() && !m.Stopped["sub-arch"] {
		subArchTone = status.SessionWaiting
		subArchSummary = t("CollabSubArchWaiting")
	}

	members := []threadpanel.CollabMember{
		// Section 1 (Context): flat Parent, Current, and varied-length Siblings.
		{
			ID:           "parent",
			Title:        t("CollabParentTitle"),
			ProviderIcon: brands.OpenAI(),
			Relation:     threadpanel.CollabRelationParent,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionIdle,
			Summary:      t("CollabParentSummary"),
			UpdatedAt:    m.Now.Add(-12 * time.Minute),
		},
		{
			ID:           "current",
			ParentID:     "parent",
			Title:        t("CollabCurrentTitle"),
			ProviderIcon: brands.OpenAI(),
			Relation:     threadpanel.CollabRelationCurrent,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionRunning,
			Summary:      t("CollabCurrentSummary"),
			StartedAt:    m.Now.Add(-22 * time.Minute),
		},
		{
			ID:           "sibling",
			ParentID:     "parent",
			Title:        t("CollabSiblingTitle"),
			ProviderIcon: brands.Gemini(),
			Relation:     threadpanel.CollabRelationSibling,
			Subscription: m.subFor("sibling", threadpanel.CollabSubscriptionUnwatched),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionIdle,
			Summary:      t("CollabSiblingSummary"),
			UpdatedAt:    m.Now.Add(-5 * time.Minute),
		},
		{
			ID:           "sibling-fork",
			ParentID:     "parent",
			Title:        t("CollabSiblingForkTitle"),
			ProviderIcon: brands.Claude(),
			Relation:     threadpanel.CollabRelationSibling,
			Subscription: m.subFor("sibling-fork", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Origin:       threadpanel.CollabOriginFork,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionRunning,
			Summary:      t("CollabSiblingForkSummary"),
			StartedAt:    m.Now.Add(-6 * time.Minute),
		},
		{
			ID:           "sibling-cli",
			ParentID:     "parent",
			Title:        t("CollabSiblingCLITitle"),
			ProviderIcon: brands.Kimi(),
			Relation:     threadpanel.CollabRelationSibling,
			Subscription: m.subFor("sibling-cli", threadpanel.CollabSubscriptionUnwatched),
			Runtime:      status.RuntimeCLI,
			Tone:         status.SessionHibernated,
			UpdatedAt:    m.Now.Add(-40 * time.Minute),
		},
		// Section 2 (Child Sessions): subscribed child worktree expanding Layer-3 children.
		applyStop(threadpanel.CollabMember{
			ID:           "wt-files",
			ParentID:     "current",
			Title:        "files-and-tabs",
			ProviderIcon: brands.OpenAI(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: m.subFor("wt-files", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeCLI,
			Tone:         status.SessionAgents,
			Worktree:     "feat/files-and-tabs",
			Summary:      t("CollabWorktreeSummary"),
			StartedAt:    m.Now.Add(-14 * time.Minute),
			CanStop:      true,
			DefaultOpen:  true,
		}),
		// Layer 3 under wt-files: native subagents and child sessions.
		applyStop(threadpanel.CollabMember{
			ID:           "sub-arch",
			ParentID:     "wt-files",
			Title:        t("CollabSubArchTitle"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         subArchTone,
			Summary:      subArchSummary,
			StartedAt:    m.Now.Add(-4 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "sub-lint",
			ParentID:     "wt-files",
			Title:        "lint",
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			UpdatedAt:    m.Now.Add(-3 * time.Minute),
			CanStop:      true,
		}),
		// Layer 3 under wt-files: subscribed child session carrying 2 hidden deeper descendants -> (+2).
		applyStop(threadpanel.CollabMember{
			ID:           "child-verify",
			ParentID:     "wt-files",
			Title:        t("CollabVerifyTitle"),
			ProviderIcon: brands.Gemini(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: m.subFor("child-verify", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeCLI,
			Tone:         status.SessionRunning,
			QueuePaused:  true,
			Summary:      t("CollabVerifySummary"),
			StartedAt:    m.Now.Add(-6 * time.Minute),
			CanStop:      true,
		}),
		// Headless non-interactive exec child session.
		applyStop(threadpanel.CollabMember{
			ID:           "child-contrast",
			ParentID:     "wt-files",
			Title:        t("CollabContrastLongTitle"),
			ProviderIcon: brands.Claude(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: m.subFor("child-contrast", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeExec,
			Tone:         status.SessionError,
			UpdatedAt:    m.Now.Add(-2 * time.Minute),
			CanStop:      true,
		}),
		{
			ID:           "deep-pixels",
			ParentID:     "child-verify",
			Title:        t("CollabDeepPixelsTitle"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionRunning,
		},
		{
			ID:           "deep-focus",
			ParentID:     "child-verify",
			Title:        t("CollabDeepFocusTitle"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionRunning,
		},
		// Section 2 (Child Sessions): default-collapsed subscribed worktree with nested tasks.
		applyStop(threadpanel.CollabMember{
			ID:           "wt-tokens",
			ParentID:     "current",
			Title:        "design-token-audit",
			ProviderIcon: brands.Qwen(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: m.subFor("wt-tokens", threadpanel.CollabSubscriptionSubscribed),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionIdle,
			Worktree:     "chore/token-audit",
			UpdatedAt:    m.Now.Add(-7 * time.Minute),
			CanStop:      true,
			DefaultOpen:  false,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "tok-oled",
			ParentID:     "wt-tokens",
			Title:        t("CollabOLEDAuditTitle"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionRunning,
			StartedAt:    m.Now.Add(-5 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "tok-ratchet",
			ParentID:     "wt-tokens",
			Title:        "ratchet",
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			CanStop:      true,
		}),
		// Section 2 (Child Sessions): same-model Fork + Unwatched (stays collapsed/leaf until subscribed).
		applyStop(threadpanel.CollabMember{
			ID:           "fork-style",
			ParentID:     "current",
			Title:        t("CollabForkTitle"),
			ProviderIcon: brands.Claude(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: m.subFor("fork-style", threadpanel.CollabSubscriptionUnwatched),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Origin:       threadpanel.CollabOriginFork,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionIdle,
			Summary:      t("CollabForkSummary"),
			UpdatedAt:    m.Now.Add(-11 * time.Minute),
			CanStop:      true,
		}),
		{
			ID:       "fork-style-child",
			ParentID: "fork-style",
			Title:    t("CollabForkChildTitle"),
			Relation: threadpanel.CollabRelationSubagent,
			Tone:     status.SessionRunning,
		},
		// Section 2 (Child Sessions): Cross-model Fork + Unwatched.
		applyStop(threadpanel.CollabMember{
			ID:           "cross-bench",
			ParentID:     "current",
			Title:        t("CollabCrossForkTitle"),
			ProviderIcon: brands.Kimi(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: m.subFor("cross-bench", threadpanel.CollabSubscriptionUnwatched),
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Origin:       threadpanel.CollabOriginCrossModelFork,
			Runtime:      status.RuntimeCLI,
			Tone:         status.SessionRunning,
			Summary:      t("CollabCrossForkSummary"),
			StartedAt:    m.Now.Add(-8 * time.Minute),
			CanStop:      true,
		}),
		{
			ID:       "cross-bench-child",
			ParentID: "cross-bench",
			Title:    t("CollabCrossForkChildTitle"),
			Relation: threadpanel.CollabRelationSubagent,
			Tone:     status.SessionRunning,
		},
		// Section 3 (Subagents): directly dispatched native subagents with varied lengths.
		applyStop(threadpanel.CollabMember{
			ID:           "sub-focus",
			ParentID:     "current",
			Title:        t("CollabFocusShortTitle"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionRunning,
			StartedAt:    m.Now.Add(-38 * time.Second),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "sub-docs",
			ParentID:     "current",
			Title:        t("CollabDocsTitle"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionWaiting,
			Summary:      t("CollabDocsSummary"),
			StartedAt:    m.Now.Add(-2 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "sub-scroll",
			ParentID:     "current",
			Title:        t("CollabScrollLongTitle"),
			Relation:     threadpanel.CollabRelationSubagent,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionRunning,
			StartedAt:    m.Now.Add(-7 * time.Minute),
			CanStop:      true,
		}),
		// Section 4 (Completed): folded into default-collapsed Completed · 3 in All mode.
		{
			ID:           "done-tokens",
			ParentID:     "current",
			Title:        t("CollabDoneTokensTitle"),
			Relation:     threadpanel.CollabRelationSubagent,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			Summary:      t("CollabSubArchSummary"),
			StartedAt:    m.Now.Add(-10*time.Minute - 18*time.Second),
			FinishedAt:   m.Now.Add(-9 * time.Minute),
			Duration:     time.Minute + 18*time.Second,
			Completed:    true,
			UpdatedAt:    m.Now.Add(-9 * time.Minute),
		},
		{
			ID:           "done-locales",
			ParentID:     "current",
			Title:        t("CollabDoneLocalesTitle"),
			Relation:     threadpanel.CollabRelationSubagent,
			DeliveryMode: threadpanel.CollabDeliveryImmediate,
			Tone:         status.SessionIdle,
			Summary:      t("CollabDocsSummary"),
			StartedAt:    m.Now.Add(-18*time.Minute - 34*time.Second),
			FinishedAt:   m.Now.Add(-18 * time.Minute),
			Duration:     34 * time.Second,
			Completed:    true,
			UpdatedAt:    m.Now.Add(-18 * time.Minute),
		},
		{
			ID:           "done-vet",
			ParentID:     "current",
			Title:        t("CollabDoneVetTitle"),
			ProviderIcon: brands.OpenAI(),
			Relation:     threadpanel.CollabRelationChildSession,
			Subscription: threadpanel.CollabSubscriptionSubscribed,
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      status.RuntimeExec,
			Tone:         status.SessionIdle,
			Summary:      t("CollabWorktreeSummary"),
			StartedAt:    m.Now.Add(-29 * time.Minute),
			FinishedAt:   m.Now.Add(-27 * time.Minute),
			Duration:     2 * time.Minute,
			Completed:    true,
			UpdatedAt:    m.Now.Add(-27 * time.Minute),
		},
	}

	return threadpanel.CollaborationData{
		Members:   members,
		CurrentID: "current",
		Now:       m.Now,
	}
}

func (s *State) threadInfoCollaborationModel() *threadInfoCollaborationModel {
	if s.Browser.ModuleStageOnly {
		return &s.ThreadInfoCollaborations[1]
	}
	return &s.ThreadInfoCollaborations[0]
}

func (m *threadInfoCollaborationModel) width(available float32) float32 {
	if m.Wide.Get() {
		if available <= 0 {
			return 580
		}
		return min(580, max(380, available-24))
	}
	return 380
}

func renderThreadInfoCollaborationPanel(m *threadInfoCollaborationModel, available, height float32) ui.Element {
	m.init()
	locale := ui.Current().Locale
	return threadInfoFrame(available, height, true, m.width, func(_ func() float32) {
		var dataSig *ui.Signal[*threadpanel.CollaborationData]
		type collabKey struct {
			locale  string
			waiting bool
			rev     uint64
		}
		ui.Watch(func() collabKey {
			return collabKey{locale(), m.SimulateWaiting.Get(), m.rev.Get()}
		}, func(k, _ collabKey) {
			next := new(m.data(k.locale))
			if dataSig == nil {
				dataSig = ui.NewSignal(next)
			} else {
				dataSig.Set(next)
			}
		})
		threadpanel.CollaborationPanel(&m.State, dataSig, threadpanel.CollaborationOptions{
			Prefs:         &m.Prefs,
			OnPrefsChange: func(next threadpanel.CollaborationPrefs) { m.Prefs = next },
			OnOpen:        func(id string) { m.Feedback.Set("open " + id) },
			OnOpenInTab:   func(id string) { m.Feedback.Set("open in tab " + id) },
			OnToggleSubscription: func(id string, subscribed bool) {
				if subscribed {
					m.Subscriptions[id] = threadpanel.CollabSubscriptionSubscribed
					m.Feedback.Set("subscribed " + id)
				} else {
					m.Subscriptions[id] = threadpanel.CollabSubscriptionUnwatched
					m.Feedback.Set("unwatched " + id)
				}
				m.changed.Set(true)
				m.rev.Set(m.rev.Peek() + 1)
				m.State.Refresh()
			},
			OnStop: func(id string) {
				m.Stopped[id] = true
				m.Feedback.Set("stopped " + id)
				m.changed.Set(true)
				m.rev.Set(m.rev.Peek() + 1)
				m.State.Refresh()
			},
		}).Key("thread-collaboration")
	})
}

func (s *State) threadInfoCollaborationDetail() documentDetail {
	return s.threadInfoCollaborationModel().detail(s.locale)
}

func (m *threadInfoCollaborationModel) detail(locale string) documentDetail {
	m.init()
	stage := documentStage{
		ID: "collaboration-panel", Title: threadInfoText(locale, "CollabTitle"),
		Preview: func(available float32) { renderThreadInfoCollaborationPanel(m, available, 500) },
		Settings: func() {
			language := ui.Current().Locale
			ui.Row().Style(style.Wrap(true), style.Gap(12), style.Align(style.Center)).Children(func() {
				threadInfoWideSetting(m.Wide)
				button.Button(func() string {
					if m.SimulateWaiting.Get() {
						return threadInfoText(language(), "CollabClearWaiting")
					}
					return threadInfoText(language(), "CollabSimulateWaiting")
				}, button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small, Selected: m.SimulateWaiting.Get}}).
					Key("collab-sim-waiting").OnClick(m.toggleSimulateWaiting)
				ui.Show(func() bool { return m.SimulateWaiting.Get() || m.changed.Get() }, func() {
					button.Button(threadInfoLabel("CollabReset"), button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).Key("collab-reset").OnClick(m.reset)
				})
			})
		},
		Feedback: threadInfoFeedback("CollabFeedback", func() string {
			text := m.Feedback.Get()
			if text == "CollabFeedbackSimulated" || text == "CollabFeedbackCleared" {
				return threadInfoText(ui.Current().Locale(), text)
			}
			return text
		}),
	}
	return documentDetail{
		Stages: []documentStage{stage},
		BuildCode: func() string {
			return threadInfoPanelCode(m.Wide.Get(), 380, 380, 580, func(_ string) string {
				return fmt.Sprintf(`snapshot := collaborationData(%t) // threadpanel.CollaborationData
data := ui.NewSignal[*threadpanel.CollaborationData](&snapshot)
threadpanel.CollaborationPanel(&state.Collaboration, data, threadpanel.CollaborationOptions{
    Prefs: &prefs.Collaboration,
    OnPrefsChange: saveCollabPrefs,
    OnOpen: focusMember,
    OnOpenInTab: openMemberInMainTab,
    OnToggleSubscription: toggleMemberSubscription,
    OnStop: stopSubscribedWorker,
}).Key("thread-collaboration")`, m.SimulateWaiting.Get())
			})
		},
	}
}

func threadInfoCollaborationCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index: threadInfoCollaborationPage, ID: "thread-info-collaboration",
		Name: threadInfoText("zh-Hans", "CollabTitle"), ShortName: threadInfoText("zh-Hans", "CollabTitle"),
		Purpose:         threadInfoText("zh-Hans", "CollabPurpose"),
		PurposeKey:      "threadInfoCollabPurpose",
		NavigationGroup: "工作台与场景", NavigationModule: "会话面板", Category: "布局与容器",
		Topic: "thread-info", Guide: "thread-info",
		sourceFile: "threadinfo_collaboration.go", Measure: MeasureWide, LivePreview: false, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.threadInfoCollaborationDetail() },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.threadInfoCollaborationDetail(), d.ContentWidth)
		},
	}
}
