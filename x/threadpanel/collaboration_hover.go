package threadpanel

import (
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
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
	folded func() bool,
) {
	type preview struct {
		alerts                 threadcore.CollabAlerts
		status                 threadcore.CollabStatusSummary
		locale, summary, query string
	}
	content := ui.NewMemo(func() preview {
		lv := readLive()
		p := preview{locale: lv.locale, summary: lv.member.Summary, query: lv.query}
		if lv.alerts != (threadcore.CollabAlerts{}) && folded() {
			p.alerts = lv.alerts
			p.status = lv.ownStatus
		}
		return p
	})
	body := ui.NewMemo(func() string {
		p := content.Get()
		// Deduplicate the original summary before adding descendant lines.
		if p.alerts != (threadcore.CollabAlerts{}) {
			tone := session.Tone(p.status.Tone)
			status := i18n.SessionStatusTextFor(p.locale, string(tone))
			subtitle := panelchrome.CollabHoverSubtitle(p.locale, status, false, p.status.QueuePaused)
			p.summary = panelchrome.CollabHoverBody(p.locale, p.summary, subtitle, status, false, tone == session.Running)
		}
		return collabPreviewBody(p.locale, p.alerts, p.summary, p.query)
	})
	session.CollabHoverCard(func() session.CollabHoverData {
		lv := readLive()
		st := lv.ownStatus
		m := lv.member
		rel := session.CollabRelation(lv.entry.Relation)
		statusTone := session.Tone(st.Tone)
		completedCheck := m.Completed && statusTone != session.Error
		statusText := i18n.SessionStatusTextFor(lv.locale, string(statusTone))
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
			Summary:      body.Get(),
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

// Keep the full, scrollable summary unless a search match needs context.
func collabSummaryExcerpt(summary, query string) string {
	summary = strings.TrimSpace(summary)
	const width = 96
	if query == "" || utf8.RuneCountInString(summary) <= width {
		return summary
	}
	lower := strings.ToLower(summary)
	at := strings.Index(lower, query)
	if at < 0 {
		return summary
	}
	n := utf8.RuneCountInString(query)
	return collabExcerpt(summary, utf8.RuneCountInString(lower[:at])-max(0, width-n)/2, max(width, n))
}

func collabExcerpt(text string, start, limit int) string {
	n := utf8.RuneCountInString(text)
	if n <= limit {
		return text
	}
	start = min(n-limit, max(0, start))
	left, right := 0, len(text)
	pos := 0
	for i := range text {
		if pos == start {
			left = i
		}
		if pos == start+limit {
			right = i
			break
		}
		pos++
	}
	out := text[left:right]
	if left > 0 {
		out = "…" + out
	}
	if right < len(text) {
		out += "…"
	}
	return out
}

// For matching titles show the part of the ID where the sources diverge.
// The same task can appear under multiple alerts without needing a suffix.
func collabSourceName(key threadcore.CollabKey, names map[threadcore.CollabKey]string) string {
	name := names[key]
	first, last := len(key.ID), -1
	for other, label := range names {
		if other == key || label != name {
			continue
		}
		n := 0
		for offset, r := range key.ID {
			if offset >= len(other.ID) {
				break
			}
			next, _ := utf8.DecodeRuneInString(other.ID[offset:])
			if r != next {
				break
			}
			n++
		}
		first = min(first, n)
		last = max(last, n)
	}
	if name != "" && last < 0 {
		return name
	}
	id := key.ID
	if key.IsAnon {
		id = "#" + strconv.Itoa(key.AnonIdx+1)
	} else {
		// When both the region and the job number distinguish similar IDs,
		// preserve the two separate points of divergence.
		if last-first >= 16 {
			head := collabExcerpt(id, first-3, 8)
			tail := collabExcerpt(id, last-3, 8)
			id = head + strings.TrimPrefix(tail, "…")
		} else {
			id = collabExcerpt(id, min(first, last-5), 16)
		}
		id = strings.Join(strings.Fields(id), " ")
	}
	if name == "" {
		return id
	}
	return collabExcerpt(name, 0, 12) + " (" + id + ")"
}

func collabPreviewBody(locale string, a threadcore.CollabAlerts, summary, query string) string {
	summary = collabSummaryExcerpt(summary, query)
	if a == (threadcore.CollabAlerts{}) {
		return summary
	}
	names := make(map[threadcore.CollabKey]string)
	for _, g := range []*threadcore.CollabAlertGroup{&a.Waiting, &a.Errors, &a.Paused} {
		for j := range min(g.Count, len(g.Sources)) {
			names[g.Sources[j]] = collabExcerpt(strings.Join(strings.Fields(g.Titles[j]), " "), 0, 24)
		}
	}
	// At most six visible keys need labels. Resolve even identical excerpts
	// once, in display order, so the same key keeps its label across groups.
	labels := make(map[threadcore.CollabKey]string, len(names))
	used := make(map[string]bool, len(names))
	list := func(g threadcore.CollabAlertGroup) string {
		var items []string
		for j := range min(g.Count, len(g.Sources)) {
			key := g.Sources[j]
			label, ok := labels[key]
			if !ok {
				base := collabSourceName(key, names)
				label = base
				for n := 2; used[label]; n++ {
					label = base + " #" + strconv.Itoa(n)
				}
				labels[key] = label
				used[label] = true
			}
			items = append(items, label)
		}
		text := strings.Join(items, ", ")
		if g.Count > len(items) {
			text += " (+" + strconv.Itoa(g.Count-len(items)) + ")"
		}
		return text
	}
	var lines []string
	if a.Waiting.Count > 0 {
		lines = append(lines, "↳ "+list(a.Waiting)+" · "+panelTextFor(locale, "taskCardWaiting", nil))
	}
	if a.Errors.Count > 0 {
		lines = append(lines, "↳ "+list(a.Errors)+" · "+panelTextFor(locale, "sessionError", nil))
	}
	if a.Paused.Count > 0 {
		lines = append(lines, "↳ "+panelTextFor(locale, "sessionWithQueuePaused", map[string]any{"status": list(a.Paused)}))
	}
	if summary != "" {
		lines = append(lines, "\n"+summary)
	}
	return strings.Join(lines, "\n")
}
