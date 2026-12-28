package threadcore

import (
	"strconv"
	"strings"
	"time"
)

// CollabRelation classifies a session's lineage relationship to the focal
// session inspected by CollaborationPanel.
type CollabRelation string

// Canonical collaboration lineage relations.
const (
	CollabRelationParent       CollabRelation = "parent"
	CollabRelationCurrent      CollabRelation = "current"
	CollabRelationSibling      CollabRelation = "sibling"
	CollabRelationChildSession CollabRelation = "child-session"
	CollabRelationSubagent     CollabRelation = "subagent"
)

// CollabSubscription is the strictly binary monitoring state for a session.
type CollabSubscription string

// Canonical collaboration subscription states.
const (
	CollabSubscriptionSubscribed CollabSubscription = "subscribed"
	CollabSubscriptionUnwatched  CollabSubscription = "unwatched"
)

// CollabDeliveryMode selects how updates from a subscribed member are delivered
// back to the focal session.
type CollabDeliveryMode string

// Canonical collaboration update delivery modes.
const (
	CollabDeliveryQueued    CollabDeliveryMode = "queued"
	CollabDeliveryImmediate CollabDeliveryMode = "immediate"
)

// SessionTone identifies the primary host-observed status tone of a session.
type SessionTone string

// Canonical session tone identifiers matching the status vocabulary.
const (
	SessionToneIdle         SessionTone = "idle"
	SessionToneRunning      SessionTone = "running"
	SessionToneWaiting      SessionTone = "waiting"
	SessionToneInterrupting SessionTone = "interrupting"
	SessionToneAgents       SessionTone = "agents"
	SessionToneUnread       SessionTone = "unread"
	SessionToneHibernated   SessionTone = "hibernated"
	SessionToneOffline      SessionTone = "offline"
	SessionToneUnknown      SessionTone = "unknown"
	SessionToneError        SessionTone = "error"
)

// RuntimeKind identifies the execution runtime of a collaborating session.
type RuntimeKind string

// Canonical runtime kind identifiers.
const (
	RuntimeAgent RuntimeKind = "agent"
	RuntimeCLI   RuntimeKind = "cli"
	RuntimeExec  RuntimeKind = "exec"
	runtimeShell RuntimeKind = "shell"
)

// CollabKey uniquely identifies a collaboration entry within a snapshot while
// isolating anonymous entries (empty ID) from named IDs without string
// concatenation or prefix collisions.
type CollabKey struct {
	ID      string
	AnonIdx int
	IsAnon  bool
}

// ElementKey formats a collision-free string identifier suitable for UI element
// keying and hover-card scopes.
func (k CollabKey) ElementKey() string {
	if k.IsAnon {
		return "anon:" + strconv.Itoa(k.AnonIdx)
	}
	return "id:" + k.ID
}

// CollabMemberMeta holds the UI-free metadata projected from one collaboration
// member entry.
type CollabMemberMeta struct {
	ID           string
	ParentID     string
	Title        string
	Relation     CollabRelation
	Subscription CollabSubscription
	DeliveryMode CollabDeliveryMode
	Runtime      RuntimeKind
	Tone         SessionTone
	QueuePaused  bool
	Worktree     string
	Summary      string
	StartedAt    time.Time
	FinishedAt   time.Time
	Duration     time.Duration
	UpdatedAt    time.Time
	Completed    bool
	CanStop      bool
	DefaultOpen  bool
}

// CollabEntry pairs a normalized collaboration member with its original index
// in the caller's slice and its collision-free CollabKey.
type CollabEntry struct {
	Index        int
	Key          CollabKey
	Meta         CollabMemberMeta
	Relation     CollabRelation
	Subscription CollabSubscription
}

// CollabStatusSummary holds an effective status tone and orthogonal queue-pause
// flag used for collapsed-parent status priority bubbling.
type CollabStatusSummary struct {
	Tone        SessionTone
	QueuePaused bool
}

// CollabAlertGroup keeps a bounded, comparable snapshot independent of planner
// scratch. Count includes monitored descendants beyond the displayed names.
type CollabAlertGroup struct {
	Count   int
	Sources [2]CollabKey
	Titles  [2]string
}

func (g *CollabAlertGroup) add(e *CollabEntry) {
	if g.Count < len(g.Sources) {
		g.Sources[g.Count] = e.Key
		g.Titles[g.Count] = CollabDisplayTitle(e.Meta.Title, e.Meta.ID)
	}
	g.Count++
}

// CollabAlerts separates the three independent reasons to inspect a branch.
type CollabAlerts struct {
	Waiting, Errors, Paused CollabAlertGroup
}

func (a *CollabAlerts) add(e *CollabEntry) {
	switch e.Meta.Tone {
	case SessionToneWaiting:
		a.Waiting.add(e)
	case SessionToneError:
		a.Errors.add(e)
	}
	if e.Meta.QueuePaused {
		a.Paused.add(e)
	}
}

// CollabTreeNode represents one Layer-2 or Layer-3 node in the collaboration
// lineage tree.
type CollabTreeNode struct {
	Entry             CollabEntry
	Children          []CollabTreeNode
	MatchedChildren   bool
	HiddenDescendants int
	OwnStatus         CollabStatusSummary
	BubbledStatus     CollabStatusSummary
	Alerts            CollabAlerts
}

// CollabPlan holds the partitioned, 3-layer-capped lineage plan produced by
// CollabPlanner.Build or CollabPlanner.Filter.
type CollabPlan struct {
	CurrentID   string
	TotalRaw    int
	ActiveCount int
	Context     []CollabEntry
	Dispatched  []CollabTreeNode
	Completed   []CollabEntry
}

// CollabColumnMetrics summarizes aligned trailing column widths computed across
// all visible collaboration rows.
type CollabColumnMetrics struct {
	ShowRuntimeTags bool
	HasRuntime      bool
	ElapsedWidth    float32
}

// NormalizeCollabRelation resolves unrecognized or empty relations to
// CollabRelationCurrent when id matches non-empty currentID, and
// CollabRelationChildSession otherwise.
func NormalizeCollabRelation(rel CollabRelation, id, currentID string) CollabRelation {
	switch rel {
	case CollabRelationParent,
		CollabRelationCurrent,
		CollabRelationSibling,
		CollabRelationChildSession,
		CollabRelationSubagent:
		return rel
	default:
		if currentID != "" && id == currentID {
			return CollabRelationCurrent
		}
		return CollabRelationChildSession
	}
}

// EffectiveCollabSubscription resolves the binary monitoring state allowed for rel.
func EffectiveCollabSubscription(rel CollabRelation, sub CollabSubscription) CollabSubscription {
	switch rel {
	case CollabRelationSubagent:
		return CollabSubscriptionSubscribed
	case CollabRelationChildSession:
		if sub == CollabSubscriptionUnwatched {
			return CollabSubscriptionUnwatched
		}
		return CollabSubscriptionSubscribed
	case CollabRelationSibling:
		if sub == CollabSubscriptionSubscribed {
			return CollabSubscriptionSubscribed
		}
		return CollabSubscriptionUnwatched
	default:
		return CollabSubscriptionUnwatched
	}
}

// EffectiveCollabDeliveryMode resolves the default delivery mode for rel when
// mode is empty or unrecognized.
func EffectiveCollabDeliveryMode(rel CollabRelation, mode CollabDeliveryMode) CollabDeliveryMode {
	switch mode {
	case CollabDeliveryImmediate, CollabDeliveryQueued:
		return mode
	default:
		if rel == CollabRelationSubagent {
			return CollabDeliveryImmediate
		}
		return CollabDeliveryQueued
	}
}

// EffectiveCollabRuntime filters out shell runtimes and suppresses runtime tags
// on native subagents.
func EffectiveCollabRuntime(rel CollabRelation, rt RuntimeKind) RuntimeKind {
	if rel == CollabRelationSubagent {
		return ""
	}
	switch rt {
	case RuntimeAgent, RuntimeCLI, RuntimeExec:
		return rt
	default:
		return ""
	}
}

// IsCollabContextRelation reports whether rel belongs to the flat Context section.
func IsCollabContextRelation(rel CollabRelation) bool {
	return rel == CollabRelationParent || rel == CollabRelationCurrent || rel == CollabRelationSibling
}

// IsCollabDispatchedRelation reports whether rel belongs to dispatched work
// (ChildSession or Subagent).
func IsCollabDispatchedRelation(rel CollabRelation) bool {
	return rel == CollabRelationChildSession || rel == CollabRelationSubagent
}

// CanToggleCollabSubscription reports whether a row may show the subscription
// toggle action.
func CanToggleCollabSubscription(id string, completed bool, rel CollabRelation, hasCallback bool) bool {
	if id == "" || !hasCallback || completed {
		return false
	}
	return rel == CollabRelationSibling || rel == CollabRelationChildSession
}

// CanStopCollabMember reports whether a row may show the hold-to-stop action.
func CanStopCollabMember(id string, canStop, completed bool, rel CollabRelation, sub CollabSubscription, hasCallback bool) bool {
	return id != "" &&
		hasCallback &&
		canStop &&
		!completed &&
		IsCollabDispatchedRelation(rel) &&
		sub == CollabSubscriptionSubscribed
}

// CollabDisplayTitle returns Title when non-blank, falling back to ID.
func CollabDisplayTitle(title, id string) string {
	if strings.TrimSpace(title) != "" {
		return title
	}
	return id
}

// CollabEffectiveTone normalizes empty and unread tones to SessionToneIdle and
// unrecognized values to SessionToneUnknown.
func CollabEffectiveTone(tone SessionTone) SessionTone {
	switch tone {
	case "", SessionToneIdle, SessionToneUnread:
		return SessionToneIdle
	case SessionToneWaiting,
		SessionToneError,
		SessionToneInterrupting,
		SessionToneRunning,
		SessionToneAgents,
		SessionToneUnknown,
		SessionToneHibernated,
		SessionToneOffline:
		return tone
	default:
		return SessionToneUnknown
	}
}

// OwnCollabStatus builds the normalized CollabStatusSummary for a member.
func OwnCollabStatus(tone SessionTone, queuePaused bool) CollabStatusSummary {
	return CollabStatusSummary{
		Tone:        CollabEffectiveTone(tone),
		QueuePaused: queuePaused,
	}
}

// CollabTonePriority ranks session tones so collapsed parents always surface
// the highest-priority monitored state:
// Waiting > Error > Interrupting > Running > Agents > Unknown > Idle > Hibernated > Offline.
func CollabTonePriority(tone SessionTone) int {
	switch tone {
	case SessionToneWaiting:
		return 0
	case SessionToneError:
		return 1
	case SessionToneInterrupting:
		return 2
	case SessionToneRunning:
		return 3
	case SessionToneAgents:
		return 4
	case SessionToneUnknown:
		return 5
	case SessionToneIdle, SessionToneUnread:
		return 6
	case SessionToneHibernated:
		return 7
	case SessionToneOffline:
		return 8
	default:
		return 5
	}
}

// MergeCollabStatus combines two summaries keeping the higher-priority tone and
// OR-ing QueuePaused.
func MergeCollabStatus(a, b CollabStatusSummary) CollabStatusSummary {
	out := a
	if CollabTonePriority(b.Tone) < CollabTonePriority(out.Tone) {
		out.Tone = b.Tone
	}
	out.QueuePaused = out.QueuePaused || b.QueuePaused
	return out
}

// IsCollabActiveTone reports whether tone represents active execution that
// displays an elapsed duration readout.
func IsCollabActiveTone(tone SessionTone) bool {
	switch tone {
	case SessionToneRunning,
		SessionToneWaiting,
		SessionToneInterrupting,
		SessionToneAgents,
		SessionToneUnknown:
		return true
	default:
		return false
	}
}

// CollabElapsedWidth returns shortW or longW depending on whether the active
// elapsed duration formats with both hours and minutes, or 0 when inactive.
func CollabElapsedWidth(completed bool, startedAt time.Time, effectiveTone SessionTone, now time.Time, shortW, longW float32) float32 {
	if completed || startedAt.IsZero() || now.IsZero() || !IsCollabActiveTone(effectiveTone) {
		return 0
	}
	d := max(0, now.Sub(startedAt))
	totalMinutes := int64(d / time.Minute)
	if totalMinutes >= 60 && totalMinutes%60 != 0 {
		return longW
	}
	return shortW
}

func formatCollabDuration(d time.Duration, includeSubHourSeconds bool) string {
	d = max(0, d)
	totalSeconds := int64(d / time.Second)
	if totalSeconds < 60 {
		return strconv.FormatInt(totalSeconds, 10) + "s"
	}
	totalMinutes := totalSeconds / 60
	if totalMinutes < 60 {
		if includeSubHourSeconds {
			if secs := totalSeconds % 60; secs != 0 {
				return strconv.FormatInt(totalMinutes, 10) + "m " + strconv.FormatInt(secs, 10) + "s"
			}
		}
		return strconv.FormatInt(totalMinutes, 10) + "m"
	}
	hours := totalMinutes / 60
	mins := totalMinutes % 60
	if mins == 0 {
		return strconv.FormatInt(hours, 10) + "h"
	}
	return strconv.FormatInt(hours, 10) + "h " + strconv.FormatInt(mins, 10) + "m"
}

// FormatCollabElapsed formats the concise active elapsed readout shown on main
// collaboration rows ("12s", "5m", "2h", "2h 15m"), or empty when inactive.
func FormatCollabElapsed(completed bool, startedAt time.Time, effectiveTone SessionTone, now time.Time) string {
	if completed || startedAt.IsZero() || now.IsZero() || !IsCollabActiveTone(effectiveTone) {
		return ""
	}
	return formatCollabDuration(now.Sub(startedAt), false)
}

// FormatCollabDuration formats a duration for hover-card metadata, preserving
// minute-and-second precision under one hour.
func FormatCollabDuration(d time.Duration) string {
	return formatCollabDuration(d, true)
}

// CollabHoverDuration resolves the duration readout shown inside a row hover
// card for completed or active collaboration members.
func CollabHoverDuration(m CollabMemberMeta, effectiveTone SessionTone, now time.Time) string {
	if m.Completed {
		if m.Duration > 0 {
			return FormatCollabDuration(m.Duration)
		}
		if !m.StartedAt.IsZero() {
			if !m.FinishedAt.IsZero() && !m.FinishedAt.Before(m.StartedAt) {
				return FormatCollabDuration(m.FinishedAt.Sub(m.StartedAt))
			}
			if !m.UpdatedAt.IsZero() && !m.UpdatedAt.Before(m.StartedAt) {
				return FormatCollabDuration(m.UpdatedAt.Sub(m.StartedAt))
			}
		}
		return ""
	}
	if IsCollabActiveTone(effectiveTone) && !m.StartedAt.IsZero() && !now.IsZero() {
		return FormatCollabDuration(now.Sub(m.StartedAt))
	}
	return ""
}

// ComputeCollabColumns computes shared runtime-tag presence and elapsed-column
// width across all visible collaboration sections.
func ComputeCollabColumns(
	filtered CollabPlan,
	childSessions, subagents []CollabTreeNode,
	showCompleted, showRuntimeTags bool,
	now time.Time,
	shortW, longW float32,
) CollabColumnMetrics {
	cols := CollabColumnMetrics{ShowRuntimeTags: showRuntimeTags}
	if now.IsZero() && !showRuntimeTags {
		return cols
	}
	done := func() bool {
		return (!showRuntimeTags || cols.HasRuntime) && (now.IsZero() || cols.ElapsedWidth == longW)
	}
	visit := func(entry CollabEntry, tone SessionTone) bool {
		if showRuntimeTags && !cols.HasRuntime && EffectiveCollabRuntime(entry.Relation, entry.Meta.Runtime) != "" {
			cols.HasRuntime = true
		}
		if !now.IsZero() && cols.ElapsedWidth < longW {
			if w := CollabElapsedWidth(entry.Meta.Completed, entry.Meta.StartedAt, tone, now, shortW, longW); w > cols.ElapsedWidth {
				cols.ElapsedWidth = w
			}
		}
		return done()
	}
	for _, item := range filtered.Context {
		if visit(item, OwnCollabStatus(item.Meta.Tone, item.Meta.QueuePaused).Tone) {
			return cols
		}
	}
	for _, node := range childSessions {
		if visit(node.Entry, node.OwnStatus.Tone) {
			return cols
		}
		if len(node.Children) > 0 {
			if visit(node.Entry, node.BubbledStatus.Tone) {
				return cols
			}
		}
		for _, child := range node.Children {
			tone := child.OwnStatus.Tone
			if child.HiddenDescendants > 0 {
				tone = child.BubbledStatus.Tone
			}
			if visit(child.Entry, tone) {
				return cols
			}
		}
	}
	for _, node := range subagents {
		if visit(node.Entry, node.OwnStatus.Tone) {
			return cols
		}
	}
	if showCompleted && showRuntimeTags && !cols.HasRuntime {
		for _, item := range filtered.Completed {
			if EffectiveCollabRuntime(item.Relation, item.Meta.Runtime) != "" {
				cols.HasRuntime = true
				return cols
			}
		}
	}
	return cols
}

// HasMixedLayer3Relations reports whether children contain both subagents and
// child sessions.
func HasMixedLayer3Relations(children []CollabTreeNode) bool {
	var sawChildSession, sawSubagent bool
	for _, ch := range children {
		if ch.Entry.Relation == CollabRelationSubagent {
			sawSubagent = true
		} else {
			sawChildSession = true
		}
		if sawChildSession && sawSubagent {
			return true
		}
	}
	return false
}
