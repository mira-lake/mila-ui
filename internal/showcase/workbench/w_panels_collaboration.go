package workbench

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func (s *State) collaborationData(locale string) threadpanel.CollaborationData {
	s.c1.init()
	ctx := s.resolveActiveB1View()
	return s.collaborationDataForOwner(locale, ctx, s.resolveEffectiveOwner(ctx))
}

func (s *State) collaborationDataForOwner(locale string, ctx b1ViewContext, ownerID string) threadpanel.CollaborationData {
	return s.c1.collaborationSnapshot(locale, s.collaborationContext(locale, ctx, ownerID))
}

// Keep the live workspace projection small. An unrelated navigation change
// must not rebuild the search field or the sample portion of the tree.
func (s *State) collaborationContext(locale string, ctx b1ViewContext, ownerID string) threadpanel.CollaborationData {
	s.c1.init()
	now := s.c1.now

	currentID := ownerID
	currentTitle := wbText(locale, "当前 Workspace 会话", "Current workspace session")
	currentIcon := brands.OpenAI()
	currentRuntime := status.RuntimeAgent
	currentTone := status.SessionRunning
	currentPaused := false
	for _, sess := range ctx.sessions {
		if sess.ID == currentID {
			currentTitle = sess.Title
			if sess.ProviderIcon != nil {
				currentIcon = sess.ProviderIcon
			}
			if sess.Runtime != "" {
				currentRuntime = sess.Runtime
			}
			if sess.Status.Tone != "" {
				currentTone = sess.Status.Tone
			}
			currentPaused = sess.Status.QueuePaused
			break
		}
	}
	if currentID == "" {
		currentID = "collab-current"
		if ctx.branch != "" {
			currentTitle = ctx.branch
		}
	}

	members := []threadpanel.CollabMember{
		{
			ID:           "collab-parent",
			Title:        wbText(locale, "完善变更审阅工作流", "Improve the change review workflow"),
			ProviderIcon: brands.OpenAI(),
			Relation:     threadpanel.CollabRelationParent,
			Runtime:      status.RuntimeAgent,
			Tone:         status.SessionIdle,
			Summary:      wbText(locale, "协调面板架构、拆分子任务并汇总验证结果的上级会话。", "Parent session coordinating panel contracts and subtask integration."),
			UpdatedAt:    now.Add(-15 * time.Minute),
		},
		{
			ID:           currentID,
			ParentID:     "collab-parent",
			Title:        currentTitle,
			ProviderIcon: currentIcon,
			Relation:     threadpanel.CollabRelationCurrent,
			Runtime:      currentRuntime,
			Tone:         currentTone,
			QueuePaused:  currentPaused,
			Summary:      wbText(locale, "当前正在执行审阅与集成的焦点会话。", "Active focal session running review and integration."),
			StartedAt:    now.Add(-18 * time.Minute),
		},
	}

	siblings := ctx.sessions
	if len(siblings) == 0 || len(siblings) == 1 && siblings[0].ID == currentID {
		siblings = s.sameViewSiblingSessions(ctx, currentID)
	}
	for _, sess := range siblings {
		if sess.ID == currentID {
			continue
		}
		members = append(members, threadpanel.CollabMember{
			ID:           sess.ID,
			ParentID:     "collab-parent",
			Title:        sess.Title,
			ProviderIcon: sess.ProviderIcon,
			Relation:     threadpanel.CollabRelationSibling,
			Subscription: threadpanel.CollabSubscriptionUnwatched,
			DeliveryMode: threadpanel.CollabDeliveryQueued,
			Runtime:      sess.Runtime,
			Tone:         sess.Status.Tone,
			QueuePaused:  sess.Status.QueuePaused,
			UpdatedAt:    now.Add(-6 * time.Minute),
		})
	}
	return threadpanel.CollaborationData{
		Members:   members,
		CurrentID: currentID,
		Now:       now,
	}
}

func (p *c1PanelsState) collaborationSnapshot(locale string, context threadpanel.CollaborationData) threadpanel.CollaborationData {
	members := p.appendSiblingSessions(context.Members[:len(context.Members):len(context.Members)], locale)
	members = p.appendChildSessions(members, context.CurrentID, locale)
	members = p.appendActiveAgents(members, context.CurrentID, locale)
	members = p.appendFinishedMembers(members, context.CurrentID, locale)
	for i := range members {
		m := &members[i]
		if sub, ok := p.collabSubs[m.ID]; ok && (m.Relation == threadpanel.CollabRelationSibling || m.Relation == threadpanel.CollabRelationChildSession) {
			m.Subscription = sub
		}
		if m.CanStop && p.collabStopped[m.ID] {
			m.Completed = true
			m.Tone = status.SessionIdle
			m.QueuePaused = false
			m.CanStop = false
			m.FinishedAt = p.now
			m.UpdatedAt = p.now
		}
	}
	context.Members = members
	return context
}

func (s *State) renderCollaborationPanel(locale string, reduced ui.Reader[bool]) {
	p := &s.c1
	context := ui.NewMemoFunc(func() *threadpanel.CollaborationData {
		s.observeWorkspace()
		ctx := s.resolveActiveB1View()
		return new(s.collaborationContext(locale, ctx, s.resolveEffectiveOwner(ctx)))
	}, func(a, b *threadpanel.CollaborationData) bool {
		if a.CurrentID != b.CurrentID || len(a.Members) != len(b.Members) {
			return false
		}
		for i := range a.Members {
			if a.Members[i] != b.Members[i] {
				return false
			}
		}
		return true
	})
	var data *ui.Signal[*threadpanel.CollaborationData]
	type collabKey struct {
		ctx *threadpanel.CollaborationData
		rev uint64
	}
	ui.Watch(func() collabKey {
		return collabKey{context.Get(), p.observeCollab()}
	}, func(v, _ collabKey) {
		next := new(p.collaborationSnapshot(locale, *v.ctx))
		if data == nil {
			data = ui.NewSignal(next)
		} else {
			data.Set(next)
		}
	})
	current := func() bool {
		if s.closed || data == nil {
			return false
		}
		cur := data.Peek()
		return cur != nil && context.Peek().CurrentID == cur.CurrentID
	}
	open := func(id string) {
		if current() {
			s.openCollabMemberInB1Tab(locale, id)
			s.workspaceChanged()
		}
	}
	opts := threadpanel.CollaborationOptions{
		Prefs:         &p.collabPrefs,
		OnPrefsChange: func(next threadpanel.CollaborationPrefs) { p.collabPrefs = next },
		FitViewport:   true,
		OnOpen:        open,
		OnOpenInTab:   open,
		OnToggleSubscription: func(id string, subscribed bool) {
			if !current() {
				return
			}
			next := threadpanel.CollabSubscriptionUnwatched
			if subscribed {
				next = threadpanel.CollabSubscriptionSubscribed
			}
			p.collabSubs[id] = next
			p.collabChanged()
			p.collab.Refresh()
			s.workspaceChanged()
		},
		OnStop: func(id string) {
			if current() {
				p.collabStopped[id] = true
				p.collabChanged()
				p.collab.Refresh()
				s.workspaceChanged()
			}
		},
	}
	render := func() {
		threadpanel.CollaborationPanel(&p.collab, data, opts).Key("wb-c1-collab-panel")
	}
	if reduced != nil {
		theme.WithReducedMotion(reduced, render).Style(style.Size(style.Fill), style.MinWidth(0), style.MinHeight(0))
		return
	}
	render()
}
