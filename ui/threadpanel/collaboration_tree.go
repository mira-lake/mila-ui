package threadpanel

import (
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/ui/status"
)

func collabMemberMeta(m CollabMember) threadcore.CollabMemberMeta {
	return threadcore.CollabMemberMeta{
		ID:           m.ID,
		ParentID:     m.ParentID,
		Title:        m.Title,
		Relation:     threadcore.CollabRelation(m.Relation),
		Subscription: threadcore.CollabSubscription(m.Subscription),
		DeliveryMode: threadcore.CollabDeliveryMode(m.DeliveryMode),
		Runtime:      threadcore.RuntimeKind(m.Runtime),
		Tone:         threadcore.SessionTone(m.Tone),
		QueuePaused:  m.QueuePaused,
		Worktree:     m.Worktree,
		Summary:      m.Summary,
		StartedAt:    m.StartedAt,
		FinishedAt:   m.FinishedAt,
		Duration:     m.Duration,
		UpdatedAt:    m.UpdatedAt,
		Completed:    m.Completed,
		CanStop:      m.CanStop,
		DefaultOpen:  m.DefaultOpen,
	}
}

func buildCollabPlan(planner *threadcore.CollabPlanner, data CollaborationData) threadcore.CollabPlan {
	return planner.Build(len(data.Members), data.CurrentID, func(i int) threadcore.CollabMemberMeta {
		return collabMemberMeta(data.Members[i])
	})
}

func collabDisplayTitle(m CollabMember) string {
	return threadcore.CollabDisplayTitle(m.Title, m.ID)
}

func ownCollabStatus(m CollabMember) threadcore.CollabStatusSummary {
	return threadcore.OwnCollabStatus(threadcore.SessionTone(m.Tone), m.QueuePaused)
}

func collabEffectiveTone(tone status.SessionTone) status.SessionTone {
	return status.SessionTone(threadcore.CollabEffectiveTone(threadcore.SessionTone(tone)))
}

func formatCollabElapsed(entry threadcore.CollabEntry, effectiveTone status.SessionTone, now time.Time) string {
	return threadcore.FormatCollabElapsed(entry.Meta.Completed, entry.Meta.StartedAt, threadcore.SessionTone(effectiveTone), now)
}

func collabHoverDuration(entry threadcore.CollabEntry, effectiveTone status.SessionTone, now time.Time) string {
	return threadcore.CollabHoverDuration(entry.Meta, threadcore.SessionTone(effectiveTone), now)
}
