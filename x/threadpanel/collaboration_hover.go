package threadpanel

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/ui/timer"
	"github.com/mira-lake/mila-ui/x/session"
)

func collabHoverTimeFooter(locale string, m CollabMember, now time.Time) string {
	if now.IsZero() {
		return ""
	}
	var labelKey string
	var ts time.Time
	switch {
	case m.Completed && !m.FinishedAt.IsZero():
		labelKey, ts = "threadPanelCollabFieldFinished", m.FinishedAt
	case !m.UpdatedAt.IsZero():
		labelKey, ts = "threadPanelCollabFieldUpdated", m.UpdatedAt
	case !m.Completed && !m.StartedAt.IsZero():
		labelKey, ts = "threadPanelCollabFieldStarted", m.StartedAt
	default:
		return ""
	}
	rel := timer.FormatRelativeTime(ts, now, locale)
	if rel == "" || rel == "—" {
		return ""
	}
	return panelTextFor(locale, labelKey, nil) + " · " + rel
}

func renderCollabMemberHoverCardLive(
	readLive func() collabRowLive,
	readStatus func() threadcore.CollabStatusSummary,
) {
	session.CollabHoverCard(func() session.CollabHoverData {
		lv := readLive()
		st := readStatus()
		m := lv.member
		rel := session.CollabRelation(lv.entry.Relation)
		statusTone := session.Tone(st.Tone)
		completedCheck := m.Completed && statusTone != session.Error
		statusText := ui.Untrack(func() string { return session.StatusText(statusTone) })
		if completedCheck {
			statusText = panelTextFor(lv.locale, "threadPanelCollabStatusCompleted", nil)
		}
		runtimeKind := effectiveCollabRuntime(rel, m.Runtime)
		leadIcon := m.ProviderIcon
		if leadIcon == nil {
			leadIcon = collabFallbackIcon(rel, runtimeKind)
		}
		return session.CollabHoverData{
			Locale:       lv.locale,
			Icon:         leadIcon,
			Title:        collabDisplayTitle(m),
			StatusText:   statusText,
			Completed:    completedCheck,
			Tone:         statusTone,
			QueuePaused:  st.QueuePaused,
			Summary:      strings.TrimSpace(m.Summary),
			Relation:     rel,
			Subscription: collabSubscriptionSummary(lv.locale, lv.entry),
			Origin:       m.Origin,
			RuntimeText:  session.RuntimeText(runtimeKind, ""),
			Worktree:     m.Worktree,
			Duration:     collabHoverDuration(lv.entry, statusTone, lv.now),
			Footer:       collabHoverTimeFooter(lv.locale, m, lv.now),
		}
	})
}
