package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

type collaborationReceipt struct {
	key, id string
}

type threadInfoCollaborationModel struct {
	State           threadpanel.CollaborationState
	Prefs           threadpanel.CollaborationPrefs
	Wide            *ui.Signal[bool]
	SimulateWaiting *ui.Signal[bool]
	Stopped         map[string]time.Time
	elapsed         time.Duration
	Subscriptions   map[string]session.CollabSubscription
	Feedback        *ui.Signal[collaborationReceipt]
	snapshot        *ui.Signal[*threadpanel.CollaborationData]
	changed         *ui.Signal[bool]
	rev             *ui.Signal[uint64]
	Now             time.Time
	inited          bool
}

func (m *threadInfoCollaborationModel) close() {
	if m == nil {
		return
	}
	m.State.Reset()
}

func (m *threadInfoCollaborationModel) init() {
	if m.inited {
		return
	}
	m.inited = true
	m.Now = threadInfoSampleNow()
	m.Wide = ui.NewSignal(false)
	m.Feedback = ui.NewSignal(collaborationReceipt{})
	m.snapshot = ui.NewSignal[*threadpanel.CollaborationData](nil)
	m.SimulateWaiting = ui.NewSignal(false)
	m.changed = ui.NewSignal(false)
	m.rev = ui.NewSignal(uint64(0))
	m.Stopped = make(map[string]time.Time)
	m.Subscriptions = make(map[string]session.CollabSubscription)
}

func (m *threadInfoCollaborationModel) reset() {
	clear(m.Stopped)
	m.elapsed = 0
	clear(m.Subscriptions)
	m.SimulateWaiting.Set(false)
	m.Prefs = threadpanel.CollaborationPrefs{}
	m.setFilesOpen(true)
	m.Feedback.Set(collaborationReceipt{})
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

func (m *threadInfoCollaborationModel) subFor(id string, fallback session.CollabSubscription) session.CollabSubscription {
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
		m.Feedback.Set(collaborationReceipt{key: "CollabFeedbackSimulated"})
	} else {
		m.Feedback.Set(collaborationReceipt{key: "CollabFeedbackCleared"})
	}
	m.changed.Set(len(m.Stopped) > 0 || len(m.Subscriptions) > 0)
	m.SimulateWaiting.Set(waiting)
}

func (m *threadInfoCollaborationModel) data(locale string) threadpanel.CollaborationData {
	m.init()
	t := func(key string) string { return threadInfoText(locale, key) }

	applyStop := func(member threadpanel.CollabMember) threadpanel.CollabMember {
		if stopped, ok := m.Stopped[member.ID]; ok {
			member.Completed = true
			member.Tone = session.Idle
			member.CanStop = false
			member.FinishedAt = stopped
			member.UpdatedAt = stopped
		}
		return member
	}

	subArchTone := session.Running
	subArchSummary := t("CollabSubArchSummary")
	if m.SimulateWaiting.Get() && m.Stopped["sub-arch"].IsZero() {
		subArchTone = session.Waiting
		subArchSummary = t("CollabSubArchWaiting")
	}

	members := []threadpanel.CollabMember{
		// Section 1 (Context): flat Parent, Current, and varied-length Siblings.
		{
			ID:           "parent",
			Title:        t("CollabParentTitle"),
			ProviderIcon: brands.OpenAI(),
			Relation:     session.CollabRelationParent,
			Runtime:      session.RuntimeAgent,
			Tone:         session.Idle,
			Summary:      t("CollabParentSummary"),
			UpdatedAt:    m.Now.Add(-12 * time.Minute),
		},
		{
			ID:           "current",
			ParentID:     "parent",
			Title:        t("CollabCurrentTitle"),
			ProviderIcon: brands.OpenAI(),
			Relation:     session.CollabRelationCurrent,
			Runtime:      session.RuntimeAgent,
			Tone:         session.Running,
			Summary:      t("CollabCurrentSummary"),
			StartedAt:    m.Now.Add(-22 * time.Minute),
		},
		{
			ID:           "sibling",
			ParentID:     "parent",
			Title:        t("CollabSiblingTitle"),
			ProviderIcon: brands.Gemini(),
			Relation:     session.CollabRelationSibling,
			Subscription: m.subFor("sibling", session.CollabSubscriptionUnwatched),
			DeliveryMode: session.CollabDeliveryQueued,
			Runtime:      session.RuntimeAgent,
			Tone:         session.Idle,
			Summary:      t("CollabSiblingSummary"),
			UpdatedAt:    m.Now.Add(-5 * time.Minute),
		},
		{
			ID:           "sibling-fork",
			ParentID:     "parent",
			Title:        t("CollabSiblingForkTitle"),
			ProviderIcon: brands.Claude(),
			Relation:     session.CollabRelationSibling,
			Subscription: m.subFor("sibling-fork", session.CollabSubscriptionSubscribed),
			DeliveryMode: session.CollabDeliveryQueued,
			Origin:       session.CollabOriginFork,
			Runtime:      session.RuntimeAgent,
			Tone:         session.Running,
			Summary:      t("CollabSiblingForkSummary"),
			StartedAt:    m.Now.Add(-6 * time.Minute),
		},
		{
			ID:           "sibling-cli",
			ParentID:     "parent",
			Title:        t("CollabSiblingCLITitle"),
			ProviderIcon: brands.Kimi(),
			Relation:     session.CollabRelationSibling,
			Subscription: m.subFor("sibling-cli", session.CollabSubscriptionUnwatched),
			Runtime:      session.RuntimeCLI,
			Tone:         session.Hibernated,
			UpdatedAt:    m.Now.Add(-40 * time.Minute),
		},
		// Section 2 (Child Sessions): subscribed child worktree expanding Layer-3 children.
		applyStop(threadpanel.CollabMember{
			ID:           "wt-files",
			ParentID:     "current",
			Title:        "files-and-tabs",
			ProviderIcon: brands.OpenAI(),
			Relation:     session.CollabRelationChildSession,
			Subscription: m.subFor("wt-files", session.CollabSubscriptionSubscribed),
			DeliveryMode: session.CollabDeliveryQueued,
			Runtime:      session.RuntimeCLI,
			Tone:         session.Agents,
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
			Relation:     session.CollabRelationSubagent,
			Subscription: session.CollabSubscriptionSubscribed,
			DeliveryMode: session.CollabDeliveryImmediate,
			Tone:         subArchTone,
			Summary:      subArchSummary,
			StartedAt:    m.Now.Add(-4 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "sub-lint",
			ParentID:     "wt-files",
			Title:        "lint",
			Relation:     session.CollabRelationSubagent,
			Subscription: session.CollabSubscriptionSubscribed,
			DeliveryMode: session.CollabDeliveryImmediate,
			Tone:         session.Idle,
			UpdatedAt:    m.Now.Add(-3 * time.Minute),
			CanStop:      true,
		}),
		// Layer 3 under wt-files: subscribed child session carrying 2 hidden deeper descendants -> (+2).
		applyStop(threadpanel.CollabMember{
			ID:           "child-verify",
			ParentID:     "wt-files",
			Title:        t("CollabVerifyTitle"),
			ProviderIcon: brands.Gemini(),
			Relation:     session.CollabRelationChildSession,
			Subscription: m.subFor("child-verify", session.CollabSubscriptionSubscribed),
			DeliveryMode: session.CollabDeliveryQueued,
			Runtime:      session.RuntimeCLI,
			Tone:         session.Running,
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
			Relation:     session.CollabRelationChildSession,
			Subscription: m.subFor("child-contrast", session.CollabSubscriptionSubscribed),
			DeliveryMode: session.CollabDeliveryQueued,
			Runtime:      session.RuntimeExec,
			Tone:         session.Error,
			UpdatedAt:    m.Now.Add(-2 * time.Minute),
			CanStop:      true,
		}),
		{
			ID:           "deep-pixels",
			ParentID:     "child-verify",
			Title:        t("CollabDeepPixelsTitle"),
			Relation:     session.CollabRelationSubagent,
			Subscription: session.CollabSubscriptionSubscribed,
			DeliveryMode: session.CollabDeliveryImmediate,
			Tone:         session.Running,
		},
		{
			ID:           "deep-focus",
			ParentID:     "child-verify",
			Title:        t("CollabDeepFocusTitle"),
			Relation:     session.CollabRelationSubagent,
			Subscription: session.CollabSubscriptionSubscribed,
			DeliveryMode: session.CollabDeliveryImmediate,
			Tone:         session.Running,
		},
		// Section 2 (Child Sessions): default-collapsed subscribed worktree with nested tasks.
		applyStop(threadpanel.CollabMember{
			ID:           "wt-tokens",
			ParentID:     "current",
			Title:        "design-token-audit",
			ProviderIcon: brands.Qwen(),
			Relation:     session.CollabRelationChildSession,
			Subscription: m.subFor("wt-tokens", session.CollabSubscriptionSubscribed),
			DeliveryMode: session.CollabDeliveryQueued,
			Runtime:      session.RuntimeAgent,
			Tone:         session.Idle,
			Worktree:     "chore/token-audit",
			UpdatedAt:    m.Now.Add(-7 * time.Minute),
			CanStop:      true,
			DefaultOpen:  false,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "tok-oled",
			ParentID:     "wt-tokens",
			Title:        t("CollabOLEDAuditTitle"),
			Relation:     session.CollabRelationSubagent,
			Subscription: session.CollabSubscriptionSubscribed,
			DeliveryMode: session.CollabDeliveryImmediate,
			Tone:         session.Running,
			StartedAt:    m.Now.Add(-5 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "tok-ratchet",
			ParentID:     "wt-tokens",
			Title:        "ratchet",
			Relation:     session.CollabRelationSubagent,
			Subscription: session.CollabSubscriptionSubscribed,
			DeliveryMode: session.CollabDeliveryImmediate,
			Tone:         session.Idle,
			CanStop:      true,
		}),
		// Section 2 (Child Sessions): same-model Fork + Unwatched (stays collapsed/leaf until subscribed).
		applyStop(threadpanel.CollabMember{
			ID:           "fork-style",
			ParentID:     "current",
			Title:        t("CollabForkTitle"),
			ProviderIcon: brands.Claude(),
			Relation:     session.CollabRelationChildSession,
			Subscription: m.subFor("fork-style", session.CollabSubscriptionUnwatched),
			DeliveryMode: session.CollabDeliveryQueued,
			Origin:       session.CollabOriginFork,
			Runtime:      session.RuntimeAgent,
			Tone:         session.Idle,
			Summary:      t("CollabForkSummary"),
			UpdatedAt:    m.Now.Add(-11 * time.Minute),
			CanStop:      true,
		}),
		{
			ID:       "fork-style-child",
			ParentID: "fork-style",
			Title:    t("CollabForkChildTitle"),
			Relation: session.CollabRelationSubagent,
			Tone:     session.Running,
		},
		// Section 2 (Child Sessions): Cross-model Fork + Unwatched.
		applyStop(threadpanel.CollabMember{
			ID:           "cross-bench",
			ParentID:     "current",
			Title:        t("CollabCrossForkTitle"),
			ProviderIcon: brands.Kimi(),
			Relation:     session.CollabRelationChildSession,
			Subscription: m.subFor("cross-bench", session.CollabSubscriptionUnwatched),
			DeliveryMode: session.CollabDeliveryQueued,
			Origin:       session.CollabOriginCrossModelFork,
			Runtime:      session.RuntimeCLI,
			Tone:         session.Running,
			Summary:      t("CollabCrossForkSummary"),
			StartedAt:    m.Now.Add(-8 * time.Minute),
			CanStop:      true,
		}),
		{
			ID:       "cross-bench-child",
			ParentID: "cross-bench",
			Title:    t("CollabCrossForkChildTitle"),
			Relation: session.CollabRelationSubagent,
			Tone:     session.Running,
		},
		// Section 3 (Subagents): directly dispatched native subagents with varied lengths.
		applyStop(threadpanel.CollabMember{
			ID:           "sub-focus",
			ParentID:     "current",
			Title:        t("CollabFocusShortTitle"),
			Relation:     session.CollabRelationSubagent,
			Subscription: session.CollabSubscriptionSubscribed,
			DeliveryMode: session.CollabDeliveryImmediate,
			Tone:         session.Running,
			StartedAt:    m.Now.Add(-38 * time.Second),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "sub-docs",
			ParentID:     "current",
			Title:        t("CollabDocsTitle"),
			Relation:     session.CollabRelationSubagent,
			Subscription: session.CollabSubscriptionSubscribed,
			DeliveryMode: session.CollabDeliveryImmediate,
			Tone:         session.Waiting,
			Summary:      t("CollabDocsSummary"),
			StartedAt:    m.Now.Add(-2 * time.Minute),
			CanStop:      true,
		}),
		applyStop(threadpanel.CollabMember{
			ID:           "sub-scroll",
			ParentID:     "current",
			Title:        t("CollabScrollLongTitle"),
			Relation:     session.CollabRelationSubagent,
			Subscription: session.CollabSubscriptionSubscribed,
			DeliveryMode: session.CollabDeliveryImmediate,
			Tone:         session.Running,
			StartedAt:    m.Now.Add(-7 * time.Minute),
			CanStop:      true,
		}),
		// Section 4 (Completed): folded into default-collapsed Completed · 3 in All mode.
		{
			ID:           "done-tokens",
			ParentID:     "current",
			Title:        t("CollabDoneTokensTitle"),
			Relation:     session.CollabRelationSubagent,
			DeliveryMode: session.CollabDeliveryImmediate,
			Tone:         session.Idle,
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
			Relation:     session.CollabRelationSubagent,
			DeliveryMode: session.CollabDeliveryImmediate,
			Tone:         session.Idle,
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
			Relation:     session.CollabRelationChildSession,
			Subscription: session.CollabSubscriptionSubscribed,
			DeliveryMode: session.CollabDeliveryQueued,
			Runtime:      session.RuntimeExec,
			Tone:         session.Idle,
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
		Now:       m.Now.Add(m.elapsed),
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
			m.snapshot.Set(next)
			if dataSig == nil {
				dataSig = ui.NewSignal(next)
			} else {
				dataSig.Set(next)
			}
		})
		panel := threadpanel.CollaborationPanel(&m.State, dataSig, threadpanel.CollaborationOptions{
			Prefs:         &m.Prefs,
			OnPrefsChange: func(next threadpanel.CollaborationPrefs) { m.Prefs = next },
			OnOpen:        func(id string) { m.Feedback.Set(collaborationReceipt{key: "CollabFeedbackOpen", id: id}) },
			OnOpenInTab:   func(id string) { m.Feedback.Set(collaborationReceipt{key: "CollabFeedbackTab", id: id}) },
			OnToggleSubscription: func(id string, subscribed bool) {
				if subscribed {
					m.Subscriptions[id] = session.CollabSubscriptionSubscribed
					m.Feedback.Set(collaborationReceipt{key: "CollabFeedbackSubscribed", id: id})
				} else {
					m.Subscriptions[id] = session.CollabSubscriptionUnwatched
					m.Feedback.Set(collaborationReceipt{key: "CollabFeedbackUnwatched", id: id})
				}
				m.changed.Set(true)
				m.rev.Set(m.rev.Peek() + 1)
				m.State.Refresh()
			},
			OnStop: func(id string) {
				m.Stopped[id] = m.Now.Add(m.elapsed)
				m.Feedback.Set(collaborationReceipt{key: "CollabFeedbackStopped", id: id})
				m.changed.Set(true)
				m.rev.Set(m.rev.Peek() + 1)
				m.State.Refresh()
			},
		}).Key("thread-collaboration")
		bindElapsedClock(panel, nil, nil, func(steps int) {
			m.elapsed += time.Duration(steps) * time.Second
			next := *dataSig.Peek()
			next.Now = m.Now.Add(m.elapsed)
			dataSig.Set(&next)
		})
	})
}

func (s *State) threadInfoCollaborationDetail() documentDetail {
	return s.threadInfoCollaborationModel().detail(s.locale)
}

func (m *threadInfoCollaborationModel) detail(locale string) documentDetail {
	m.init()
	stage := documentStage{
		ID: "collaboration-panel", Title: threadInfoText(locale, "CollabTitle"),
		HeadingInBody: true,
		DirectStage:   true,
		Preview:       func(available float32) { renderThreadInfoCollaborationPanel(m, available, 580) },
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
			receipt := m.Feedback.Get()
			if receipt.key == "" {
				return ""
			}
			locale := ui.Current().Locale()
			label := threadInfoText(locale, receipt.key)
			if receipt.id == "" {
				return label
			}
			if snapshot := m.snapshot.Get(); snapshot != nil {
				for _, member := range snapshot.Members {
					if member.ID == receipt.id {
						return fmt.Sprintf(label, member.Title)
					}
				}
			}
			return ""
		}),
	}
	return documentDetail{
		Stages: []documentStage{stage},
		Code:   compiledExample("ThreadPanel-04"),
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
	}
}
