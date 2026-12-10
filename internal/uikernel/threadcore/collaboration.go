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
	RuntimeShell RuntimeKind = "shell"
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

// CollabTreeNode represents one Layer-2 or Layer-3 node in the collaboration
// lineage tree.
type CollabTreeNode struct {
	Entry             CollabEntry
	Children          []CollabTreeNode
	MatchedChildren   bool
	HiddenDescendants int
	OwnStatus         CollabStatusSummary
	BubbledStatus     CollabStatusSummary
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

// FormatCollabElapsed formats the concise active elapsed readout shown on main
// collaboration rows ("12s", "5m", "2h", "2h 15m"), or empty when inactive.
func FormatCollabElapsed(completed bool, startedAt time.Time, effectiveTone SessionTone, now time.Time) string {
	if completed || startedAt.IsZero() || now.IsZero() || !IsCollabActiveTone(effectiveTone) {
		return ""
	}
	d := max(0, now.Sub(startedAt))
	totalSeconds := int64(d / time.Second)
	if totalSeconds < 60 {
		return strconv.FormatInt(totalSeconds, 10) + "s"
	}
	totalMinutes := totalSeconds / 60
	if totalMinutes < 60 {
		return strconv.FormatInt(totalMinutes, 10) + "m"
	}
	hours := totalMinutes / 60
	mins := totalMinutes % 60
	if mins == 0 {
		return strconv.FormatInt(hours, 10) + "h"
	}
	return strconv.FormatInt(hours, 10) + "h " + strconv.FormatInt(mins, 10) + "m"
}

// FormatCollabDuration formats a duration for hover-card metadata, preserving
// minute-and-second precision under one hour.
func FormatCollabDuration(d time.Duration) string {
	d = max(0, d)
	totalSeconds := int64(d / time.Second)
	if totalSeconds < 60 {
		return strconv.FormatInt(totalSeconds, 10) + "s"
	}
	totalMinutes := totalSeconds / 60
	secs := totalSeconds % 60
	if totalMinutes < 60 {
		if secs == 0 {
			return strconv.FormatInt(totalMinutes, 10) + "m"
		}
		return strconv.FormatInt(totalMinutes, 10) + "m " + strconv.FormatInt(secs, 10) + "s"
	}
	hours := totalMinutes / 60
	mins := totalMinutes % 60
	if mins == 0 {
		return strconv.FormatInt(hours, 10) + "h"
	}
	return strconv.FormatInt(hours, 10) + "h " + strconv.FormatInt(mins, 10) + "m"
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

// MatchesCollabQuery reports whether Title, Worktree, or Summary contains
// lowerNeedle (already normalized via NormalizeQuery).
func MatchesCollabQuery(m CollabMemberMeta, lowerNeedle string) bool {
	if ContainsFold(m.Title, lowerNeedle) {
		return true
	}
	if m.Worktree != "" && ContainsFold(m.Worktree, lowerNeedle) {
		return true
	}
	if m.Summary != "" && ContainsFold(m.Summary, lowerNeedle) {
		return true
	}
	return false
}

// SplitCollabDispatchedInto partitions Layer-2 dispatched nodes into child
// sessions and subagents using caller-provided scratch slices, clearing shrunk
// tails to release references.
func SplitCollabDispatchedInto(nodes, dstChild, dstSub []CollabTreeNode) (childSessions, subagents []CollabTreeNode) {
	oldChildLen := len(dstChild)
	oldSubLen := len(dstSub)
	childSessions = dstChild[:0]
	subagents = dstSub[:0]
	for _, n := range nodes {
		if n.Entry.Relation == CollabRelationSubagent {
			subagents = append(subagents, n)
		} else {
			childSessions = append(childSessions, n)
		}
	}
	if len(childSessions) < oldChildLen {
		clear(dstChild[len(childSessions):oldChildLen])
	}
	if len(subagents) < oldSubLen {
		clear(dstSub[len(subagents):oldSubLen])
	}
	return childSessions, subagents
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

type collabChildSpan struct {
	start int
	end   int
}

func resetSliceClearingTail[T any](old []T, newLen int) []T {
	if newLen < len(old) {
		clear(old[newLen:])
	}
	return old[:newLen]
}

func ensureIntSlice(buf []int, n, fill int) []int {
	if cap(buf) < n {
		buf = make([]int, n)
	} else {
		buf = buf[:n]
	}
	for i := range buf {
		buf[i] = fill
	}
	return buf
}

func ensureUint32Slice(buf []uint32, n int) []uint32 {
	if cap(buf) < n {
		return make([]uint32, n)
	}
	return buf[:n]
}

func nextEpoch(gen *uint32, marks []uint32) uint32 {
	*gen++
	if *gen == 0 {
		clear(marks)
		*gen = 1
	}
	return *gen
}

// CollabPlanner builds and filters 3-layer-capped collaboration plans while
// reusing internal scratch buffers for zero steady-state heap allocations. Its
// zero value is ready to use; do not share across goroutines.
type CollabPlanner struct {
	entries       []CollabEntry
	byID          map[string]int
	parents       []int
	currents      []int
	siblings      []int
	rootDisp      []int
	promoted      []int
	allRoots      []int
	childrenHead  []int
	childrenTail  []int
	childrenNext  []int
	walkMarks     []uint32
	walkGen       uint32
	completedMark []uint32
	completedGen  uint32
	activeMarks   []uint32
	activeGen     uint32
	hiddenAll     []uint32
	hiddenActive  []uint32
	hiddenGen     uint32

	contextBuf         []CollabEntry
	dispatchedBuf      []CollabTreeNode
	childNodesBuf      []CollabTreeNode
	childSpans         []collabChildSpan
	completedBuf       []CollabEntry
	filteredContext    []CollabEntry
	filteredDispatched []CollabTreeNode
	filteredChildren   []CollabTreeNode
	filteredSpans      []collabChildSpan
	filteredCompleted  []CollabEntry
	splitChildBuf      []CollabTreeNode
	splitSubBuf        []CollabTreeNode
}

// Reset discards retained scratch slices and maps.
func (p *CollabPlanner) Reset() {
	if p == nil {
		return
	}
	*p = CollabPlanner{}
}

// Build constructs a 3-layer-capped CollabPlan from count members read via
// metaAt. The slices inside the returned CollabPlan alias internal buffers of p
// and remain valid until the next Build or Reset call.
func (p *CollabPlanner) Build(count int, currentID string, metaAt func(int) CollabMemberMeta) CollabPlan {
	if p == nil {
		var tmp CollabPlanner
		return tmp.Build(count, currentID, metaAt)
	}
	if currentID == "" {
		for i := range count {
			m := metaAt(i)
			if m.ID != "" && m.Relation == CollabRelationCurrent {
				currentID = m.ID
				break
			}
		}
	}

	oldEntriesLen := len(p.entries)
	entries := p.entries[:0]
	if p.byID == nil && count > 0 {
		p.byID = make(map[string]int, count)
	} else {
		clear(p.byID)
	}
	for i := range count {
		m := metaAt(i)
		var key CollabKey
		if m.ID != "" {
			if _, dup := p.byID[m.ID]; dup {
				continue
			}
			key = CollabKey{ID: m.ID}
		} else {
			key = CollabKey{AnonIdx: i, IsAnon: true}
		}
		rel := NormalizeCollabRelation(m.Relation, m.ID, currentID)
		sub := EffectiveCollabSubscription(rel, m.Subscription)
		idx := len(entries)
		entries = append(entries, CollabEntry{
			Index:        i,
			Key:          key,
			Meta:         m,
			Relation:     rel,
			Subscription: sub,
		})
		if m.ID != "" {
			p.byID[m.ID] = idx
		}
	}
	if len(entries) < oldEntriesLen {
		clear(p.entries[len(entries):oldEntriesLen])
	}
	p.entries = entries

	n := len(entries)
	if n == 0 {
		p.ClearSplit()
	}
	p.parents = p.parents[:0]
	p.currents = p.currents[:0]
	p.siblings = p.siblings[:0]
	p.rootDisp = p.rootDisp[:0]
	p.promoted = p.promoted[:0]
	p.allRoots = p.allRoots[:0]

	p.childrenHead = ensureIntSlice(p.childrenHead, n, -1)
	p.childrenTail = ensureIntSlice(p.childrenTail, n, -1)
	p.childrenNext = ensureIntSlice(p.childrenNext, n, -1)

	for i := range n {
		entry := &entries[i]
		if IsCollabContextRelation(entry.Relation) {
			switch entry.Relation {
			case CollabRelationParent:
				p.parents = append(p.parents, i)
			case CollabRelationCurrent:
				p.currents = append(p.currents, i)
			default:
				p.siblings = append(p.siblings, i)
			}
			continue
		}

		pid := entry.Meta.ParentID
		if pid == "" || (currentID != "" && pid == currentID) {
			p.rootDisp = append(p.rootDisp, i)
			continue
		}
		parentIdx, exists := p.byID[pid]
		if !exists {
			p.rootDisp = append(p.rootDisp, i)
			continue
		}
		parentRel := entries[parentIdx].Relation
		if parentRel == CollabRelationCurrent {
			p.rootDisp = append(p.rootDisp, i)
			continue
		}
		if IsCollabContextRelation(parentRel) {
			// Parent and Sibling rows stay strictly flat; never expand their
			// descendants or promote them into the current session's tree.
			continue
		}
		if p.childrenHead[parentIdx] < 0 {
			p.childrenHead[parentIdx] = i
		} else {
			p.childrenNext[p.childrenTail[parentIdx]] = i
		}
		p.childrenTail[parentIdx] = i
	}

	oldCtxLen := len(p.contextBuf)
	ctx := p.contextBuf[:0]
	for _, idx := range p.parents {
		ctx = append(ctx, entries[idx])
	}
	for _, idx := range p.currents {
		ctx = append(ctx, entries[idx])
	}
	for _, idx := range p.siblings {
		ctx = append(ctx, entries[idx])
	}
	if len(ctx) < oldCtxLen {
		clear(p.contextBuf[len(ctx):oldCtxLen])
	}
	p.contextBuf = ctx

	p.walkMarks = ensureUint32Slice(p.walkMarks, n)
	p.completedMark = ensureUint32Slice(p.completedMark, n)
	p.activeMarks = ensureUint32Slice(p.activeMarks, n)
	p.hiddenAll = ensureUint32Slice(p.hiddenAll, n)
	p.hiddenActive = ensureUint32Slice(p.hiddenActive, n)

	walkGen := nextEpoch(&p.walkGen, p.walkMarks)
	compGen := nextEpoch(&p.completedGen, p.completedMark)
	actGen := nextEpoch(&p.activeGen, p.activeMarks)

	var collectFromCompleted func(idx int)
	collectFromCompleted = func(idx int) {
		if p.walkMarks[idx] == walkGen {
			return
		}
		p.walkMarks[idx] = walkGen
		entry := &entries[idx]
		if entry.Meta.Completed {
			p.completedMark[idx] = compGen
		}
		if entry.Meta.ID == "" || entry.Relation != CollabRelationChildSession || entry.Subscription != CollabSubscriptionSubscribed {
			return
		}
		for ch := p.childrenHead[idx]; ch >= 0; ch = p.childrenNext[ch] {
			if p.walkMarks[ch] == walkGen {
				continue
			}
			if entries[ch].Meta.Completed {
				collectFromCompleted(ch)
			} else {
				p.promoted = append(p.promoted, ch)
			}
		}
	}

	for _, rootIdx := range p.rootDisp {
		if entries[rootIdx].Meta.Completed {
			collectFromCompleted(rootIdx)
		}
	}
	for _, rootIdx := range p.rootDisp {
		if !entries[rootIdx].Meta.Completed {
			p.allRoots = append(p.allRoots, rootIdx)
		}
	}
	p.allRoots = append(p.allRoots, p.promoted...)

	var collectHidden func(parentIdx int, hGen uint32, summary *CollabStatusSummary) int
	collectHidden = func(parentIdx int, hGen uint32, summary *CollabStatusSummary) int {
		if parentIdx < 0 || entries[parentIdx].Meta.ID == "" {
			return 0
		}
		total := 0
		for ch := p.childrenHead[parentIdx]; ch >= 0; ch = p.childrenNext[ch] {
			if p.hiddenAll[ch] == hGen {
				continue
			}
			p.hiddenAll[ch] = hGen
			child := &entries[ch]
			if child.Meta.Completed {
				p.completedMark[ch] = compGen
				if child.Subscription == CollabSubscriptionSubscribed {
					total += collectHidden(ch, hGen, summary)
				}
				continue
			}
			if p.hiddenActive[ch] != hGen {
				p.hiddenActive[ch] = hGen
				total++
			}
			if child.Subscription == CollabSubscriptionSubscribed {
				*summary = MergeCollabStatus(*summary, OwnCollabStatus(child.Meta.Tone, child.Meta.QueuePaused))
				total += collectHidden(ch, hGen, summary)
			}
		}
		return total
	}

	oldDispLen := len(p.dispatchedBuf)
	oldChildLen := len(p.childNodesBuf)
	dispatched := p.dispatchedBuf[:0]
	childNodes := p.childNodesBuf[:0]
	spans := p.childSpans[:0]

	activeCount := 0
	for _, rootIdx := range p.allRoots {
		if p.activeMarks[rootIdx] == actGen || entries[rootIdx].Meta.Completed {
			continue
		}
		p.activeMarks[rootIdx] = actGen
		activeCount++

		root := entries[rootIdx]
		own := OwnCollabStatus(root.Meta.Tone, root.Meta.QueuePaused)
		node := CollabTreeNode{
			Entry:         root,
			OwnStatus:     own,
			BubbledStatus: own,
		}
		spanStart := len(childNodes)

		// Strictly expand ONLY Layer-2 Subscribed ChildSession nodes.
		if root.Relation == CollabRelationChildSession && root.Subscription == CollabSubscriptionSubscribed && root.Meta.ID != "" {
			for ch := p.childrenHead[rootIdx]; ch >= 0; ch = p.childrenNext[ch] {
				if ch == rootIdx || p.activeMarks[ch] == actGen {
					continue
				}
				child := entries[ch]
				if child.Meta.Completed {
					p.completedMark[ch] = compGen
					if child.Subscription == CollabSubscriptionSubscribed {
						hGen := nextEpoch(&p.hiddenGen, p.hiddenAll)
						if hGen == 1 {
							clear(p.hiddenActive)
						}
						p.hiddenAll[rootIdx] = hGen
						p.hiddenAll[ch] = hGen
						p.hiddenActive[rootIdx] = hGen
						var dummy CollabStatusSummary
						_ = collectHidden(ch, hGen, &dummy)
					}
					continue
				}
				p.activeMarks[ch] = actGen
				activeCount++

				childOwn := OwnCollabStatus(child.Meta.Tone, child.Meta.QueuePaused)
				childBubbled := childOwn
				hidden := 0
				if child.Subscription == CollabSubscriptionSubscribed && child.Meta.ID != "" {
					hGen := nextEpoch(&p.hiddenGen, p.hiddenAll)
					if hGen == 1 {
						clear(p.hiddenActive)
					}
					p.hiddenAll[rootIdx] = hGen
					p.hiddenAll[ch] = hGen
					p.hiddenActive[rootIdx] = hGen
					p.hiddenActive[ch] = hGen
					hidden = collectHidden(ch, hGen, &childBubbled)
				}
				childNodes = append(childNodes, CollabTreeNode{
					Entry:             child,
					HiddenDescendants: hidden,
					OwnStatus:         childOwn,
					BubbledStatus:     childBubbled,
				})
				if child.Subscription == CollabSubscriptionSubscribed {
					node.BubbledStatus = MergeCollabStatus(node.BubbledStatus, childBubbled)
				}
			}
		}

		spans = append(spans, collabChildSpan{start: spanStart, end: len(childNodes)})
		dispatched = append(dispatched, node)
	}

	if len(childNodes) < oldChildLen {
		clear(p.childNodesBuf[len(childNodes):oldChildLen])
	}
	for i := range dispatched {
		sp := spans[i]
		if sp.end > sp.start {
			dispatched[i].Children = childNodes[sp.start:sp.end:sp.end]
		}
	}
	if len(dispatched) < oldDispLen {
		clear(p.dispatchedBuf[len(dispatched):oldDispLen])
	}
	p.childNodesBuf = childNodes
	p.childSpans = spans
	p.dispatchedBuf = dispatched

	oldCompLen := len(p.completedBuf)
	completed := p.completedBuf[:0]
	for i := range n {
		if p.completedMark[i] == compGen {
			completed = append(completed, entries[i])
		}
	}
	if len(completed) < oldCompLen {
		clear(p.completedBuf[len(completed):oldCompLen])
	}
	p.completedBuf = completed

	return CollabPlan{
		CurrentID:   currentID,
		TotalRaw:    n,
		ActiveCount: activeCount,
		Context:     p.contextBuf,
		Dispatched:  p.dispatchedBuf,
		Completed:   p.completedBuf,
	}
}

// ClearFiltered clears retained filter scratch buffers while preserving
// capacity so clearing a search query releases previous snapshot references.
func (p *CollabPlanner) ClearFiltered() {
	if p == nil {
		return
	}
	p.filteredContext = resetSliceClearingTail(p.filteredContext, 0)
	p.filteredDispatched = resetSliceClearingTail(p.filteredDispatched, 0)
	p.filteredChildren = resetSliceClearingTail(p.filteredChildren, 0)
	p.filteredSpans = p.filteredSpans[:0]
	p.filteredCompleted = resetSliceClearingTail(p.filteredCompleted, 0)
}

// ClearSplit clears retained dispatched-split scratch buffers while preserving
// capacity so empty-plan early returns do not pin previous tree nodes.
func (p *CollabPlanner) ClearSplit() {
	if p == nil {
		return
	}
	p.splitChildBuf = resetSliceClearingTail(p.splitChildBuf, 0)
	p.splitSubBuf = resetSliceClearingTail(p.splitSubBuf, 0)
}

// Filter filters plan by case-insensitive substring query across Title,
// Worktree, and Summary, reusing scratch slices on p for zero steady-state
// allocations.
func (p *CollabPlanner) Filter(plan CollabPlan, query string) (CollabPlan, bool) {
	needle := NormalizeQuery(query)
	if needle == "" {
		if p != nil {
			p.ClearFiltered()
		}
		return plan, false
	}
	if p == nil {
		var tmp CollabPlanner
		return tmp.Filter(plan, query)
	}

	oldCtxLen := len(p.filteredContext)
	fCtx := p.filteredContext[:0]
	for _, item := range plan.Context {
		if MatchesCollabQuery(item.Meta, needle) {
			fCtx = append(fCtx, item)
		}
	}
	if len(fCtx) < oldCtxLen {
		clear(p.filteredContext[len(fCtx):oldCtxLen])
	}
	p.filteredContext = fCtx

	oldDispLen := len(p.filteredDispatched)
	oldKidLen := len(p.filteredChildren)
	fDisp := p.filteredDispatched[:0]
	fKids := p.filteredChildren[:0]
	fSpans := p.filteredSpans[:0]

	for _, node := range plan.Dispatched {
		parentMatch := MatchesCollabQuery(node.Entry.Meta, needle)
		spanStart := len(fKids)
		for _, child := range node.Children {
			if MatchesCollabQuery(child.Entry.Meta, needle) {
				fKids = append(fKids, child)
			}
		}
		spanEnd := len(fKids)
		if spanEnd > spanStart {
			copyNode := node
			copyNode.Children = nil
			copyNode.MatchedChildren = true
			fDisp = append(fDisp, copyNode)
			fSpans = append(fSpans, collabChildSpan{start: spanStart, end: spanEnd})
		} else if parentMatch {
			fDisp = append(fDisp, node)
			fSpans = append(fSpans, collabChildSpan{start: -1, end: -1})
		}
	}
	if len(fKids) < oldKidLen {
		clear(p.filteredChildren[len(fKids):oldKidLen])
	}
	for i := range fDisp {
		sp := fSpans[i]
		if sp.start >= 0 {
			fDisp[i].Children = fKids[sp.start:sp.end:sp.end]
		}
	}
	if len(fDisp) < oldDispLen {
		clear(p.filteredDispatched[len(fDisp):oldDispLen])
	}
	p.filteredChildren = fKids
	p.filteredSpans = fSpans
	p.filteredDispatched = fDisp

	oldCompLen := len(p.filteredCompleted)
	fComp := p.filteredCompleted[:0]
	for _, item := range plan.Completed {
		if MatchesCollabQuery(item.Meta, needle) {
			fComp = append(fComp, item)
		}
	}
	if len(fComp) < oldCompLen {
		clear(p.filteredCompleted[len(fComp):oldCompLen])
	}
	p.filteredCompleted = fComp

	return CollabPlan{
		CurrentID:   plan.CurrentID,
		TotalRaw:    plan.TotalRaw,
		ActiveCount: plan.ActiveCount,
		Context:     p.filteredContext,
		Dispatched:  p.filteredDispatched,
		Completed:   p.filteredCompleted,
	}, true
}

// SplitDispatched partitions nodes into child sessions and subagents using p's
// reusable scratch buffers.
func (p *CollabPlanner) SplitDispatched(nodes []CollabTreeNode) (childSessions, subagents []CollabTreeNode) {
	if p == nil {
		return SplitCollabDispatchedInto(nodes, nil, nil)
	}
	childSessions, subagents = SplitCollabDispatchedInto(nodes, p.splitChildBuf, p.splitSubBuf)
	p.splitChildBuf = childSessions
	p.splitSubBuf = subagents
	return childSessions, subagents
}

// CollabOrderHold freezes Section 2 active item order while the pointer hovers
// inside the list region so live status or timestamp updates never reshuffle
// rows under the cursor. Removed IDs drop in place and newly arrived IDs append
// at the tail; leaving hover restores natural snapshot order. Anonymous entries
// (empty ID) are never frozen by slice index so structural shifts cannot
// transfer state across unrelated rows.
type CollabOrderHold struct {
	active        bool
	lastCurrentID string
	rootKeys      []CollabKey
	scratchKeys   []CollabKey
	childKeys     map[CollabKey][]CollabKey
	lastRootKeys  []CollabKey
	lastChildKeys map[CollabKey][]CollabKey

	byKey         map[CollabKey]int
	emitted       []uint32
	emitGen       uint32
	liveParents   map[CollabKey]struct{}
	rootOrderBuf  []CollabTreeNode
	childOrderBuf []CollabTreeNode
	childSpans    []collabChildSpan
}

// Reset discards all hover-hold state and scratch buffers.
func (h *CollabOrderHold) Reset() {
	if h == nil {
		return
	}
	*h = CollabOrderHold{}
}

// Release ends an active hover hold and clears all active reordering buffers
// while keeping retained capacities clean.
func (h *CollabOrderHold) Release() {
	if h == nil {
		return
	}
	h.active = false
	h.rootKeys = resetSliceClearingTail(h.rootKeys, 0)
	h.scratchKeys = resetSliceClearingTail(h.scratchKeys, 0)
	clear(h.childKeys)
	clear(h.byKey)
	clear(h.liveParents)
	h.rootOrderBuf = resetSliceClearingTail(h.rootOrderBuf, 0)
	h.childOrderBuf = resetSliceClearingTail(h.childOrderBuf, 0)
	h.childSpans = h.childSpans[:0]
}

// ClearLast releases the recorded last-seen order snapshots while keeping
// retained capacities clean (used on empty-plan early returns).
func (h *CollabOrderHold) ClearLast() {
	if h == nil {
		return
	}
	h.lastRootKeys = resetSliceClearingTail(h.lastRootKeys, 0)
	clear(h.lastChildKeys)
}

func collectNamedNodeKeysInto(dst []CollabKey, nodes []CollabTreeNode) []CollabKey {
	oldLen := len(dst)
	out := dst[:0]
	for _, n := range nodes {
		if !n.Entry.Key.IsAnon {
			out = append(out, n.Entry.Key)
		}
	}
	if len(out) < oldLen {
		clear(dst[len(out):oldLen])
	}
	return out
}

func (h *CollabOrderHold) reorderInto(natural []CollabTreeNode, held, dstKeys []CollabKey, dstNodes []CollabTreeNode) ([]CollabTreeNode, []CollabKey) {
	oldKeysLen := len(dstKeys)
	if len(natural) == 0 {
		return resetSliceClearingTail(dstNodes, 0), resetSliceClearingTail(dstKeys, 0)
	}
	if len(held) == 0 {
		outNodes := dstNodes[:0]
		outNodes = append(outNodes, natural...)
		if len(outNodes) < len(dstNodes) {
			clear(dstNodes[len(outNodes):])
		}
		return outNodes, collectNamedNodeKeysInto(dstKeys, natural)
	}

	if h.byKey == nil {
		h.byKey = make(map[CollabKey]int, len(natural))
	} else {
		clear(h.byKey)
	}
	for i := range natural {
		if !natural[i].Entry.Key.IsAnon {
			h.byKey[natural[i].Entry.Key] = i
		}
	}
	h.emitted = ensureUint32Slice(h.emitted, len(natural))
	gen := nextEpoch(&h.emitGen, h.emitted)

	oldNodesLen := len(dstNodes)
	ordered := dstNodes[:0]
	nextKeys := dstKeys[:0]

	for _, key := range held {
		if key.IsAnon {
			continue
		}
		if idx, ok := h.byKey[key]; ok && h.emitted[idx] != gen {
			ordered = append(ordered, natural[idx])
			nextKeys = append(nextKeys, key)
			h.emitted[idx] = gen
		}
	}
	for i := range natural {
		if h.emitted[i] != gen {
			ordered = append(ordered, natural[i])
			if !natural[i].Entry.Key.IsAnon {
				nextKeys = append(nextKeys, natural[i].Entry.Key)
			}
			h.emitted[i] = gen
		}
	}
	if len(ordered) < oldNodesLen {
		clear(dstNodes[len(ordered):oldNodesLen])
	}
	if len(nextKeys) < oldKeysLen {
		clear(dstKeys[len(nextKeys):oldKeysLen])
	}
	return ordered, nextKeys
}

// Apply freezes or releases dispatched node ordering according to hovered and
// currentID. In steady state it allocates zero heap memory.
func (h *CollabOrderHold) Apply(hovered bool, currentID string, nodes []CollabTreeNode) []CollabTreeNode {
	if h == nil {
		return nodes
	}
	if h.lastCurrentID != currentID {
		h.Reset()
		h.lastCurrentID = currentID
	}
	if !hovered {
		h.Release()
		h.recordLast(nodes)
		return nodes
	}
	if !h.active {
		h.active = true
		if len(h.lastRootKeys) > 0 {
			oldLen := len(h.rootKeys)
			h.rootKeys = append(h.rootKeys[:0], h.lastRootKeys...)
			if len(h.rootKeys) < oldLen {
				clear(h.rootKeys[len(h.rootKeys):oldLen])
			}
		} else {
			h.rootKeys = collectNamedNodeKeysInto(h.rootKeys, nodes)
		}
		if h.childKeys == nil {
			if len(h.lastChildKeys) > 0 {
				h.childKeys = make(map[CollabKey][]CollabKey, len(h.lastChildKeys))
			}
		} else {
			clear(h.childKeys)
		}
		for k, v := range h.lastChildKeys {
			h.childKeys[k] = append([]CollabKey(nil), v...)
		}
	}

	ordered, nextRootKeys := h.reorderInto(nodes, h.rootKeys, h.scratchKeys, h.rootOrderBuf)
	h.rootOrderBuf = ordered
	h.rootKeys, h.scratchKeys = nextRootKeys, h.rootKeys

	oldChildBufLen := len(h.childOrderBuf)
	childBuf := h.childOrderBuf[:0]
	spans := h.childSpans[:0]

	liveParents := 0
	for i := range ordered {
		parentKey := ordered[i].Entry.Key
		if len(ordered[i].Children) == 0 || parentKey.IsAnon {
			delete(h.childKeys, parentKey)
			spans = append(spans, collabChildSpan{start: -1, end: -1})
			continue
		}
		if h.childKeys == nil {
			h.childKeys = make(map[CollabKey][]CollabKey, len(ordered))
		}
		liveParents++
		heldChildren, exists := h.childKeys[parentKey]
		if !exists {
			heldChildren = h.lastChildKeys[parentKey]
		}
		spanStart := len(childBuf)
		// Reuse scratchKeys temporarily only for root; for children pass scratch nil/slice from map.
		reordered, nextKids := h.reorderChildrenAppend(ordered[i].Children, heldChildren, childBuf, h.childKeys[parentKey])
		childBuf = reordered
		h.childKeys[parentKey] = nextKids
		spans = append(spans, collabChildSpan{start: spanStart, end: len(childBuf)})
	}
	if len(childBuf) < oldChildBufLen {
		clear(h.childOrderBuf[len(childBuf):oldChildBufLen])
	}
	for i := range ordered {
		sp := spans[i]
		if sp.start >= 0 {
			ordered[i].Children = childBuf[sp.start:sp.end:sp.end]
		}
	}
	h.childOrderBuf = childBuf
	h.childSpans = spans

	if len(h.childKeys) > liveParents {
		h.pruneParentMap(h.childKeys, ordered, liveParents)
	}
	h.recordLast(ordered)
	return ordered
}

func (h *CollabOrderHold) reorderChildrenAppend(natural []CollabTreeNode, held []CollabKey, dstNodes []CollabTreeNode, dstKeys []CollabKey) ([]CollabTreeNode, []CollabKey) {
	if len(natural) == 0 {
		return dstNodes, resetSliceClearingTail(dstKeys, 0)
	}
	if len(held) == 0 {
		dstNodes = append(dstNodes, natural...)
		return dstNodes, collectNamedNodeKeysInto(dstKeys, natural)
	}
	if h.byKey == nil {
		h.byKey = make(map[CollabKey]int, len(natural))
	} else {
		clear(h.byKey)
	}
	for i := range natural {
		if !natural[i].Entry.Key.IsAnon {
			h.byKey[natural[i].Entry.Key] = i
		}
	}
	h.emitted = ensureUint32Slice(h.emitted, len(natural))
	gen := nextEpoch(&h.emitGen, h.emitted)

	// In-place compaction: copy kept held keys into scratch, then append new keys.
	// Since held may alias dstKeys, write into h.scratchKeys first, then copy back.
	oldScratchLen := len(h.scratchKeys)
	tmpKeys := h.scratchKeys[:0]
	for _, key := range held {
		if key.IsAnon {
			continue
		}
		if idx, ok := h.byKey[key]; ok && h.emitted[idx] != gen {
			dstNodes = append(dstNodes, natural[idx])
			tmpKeys = append(tmpKeys, key)
			h.emitted[idx] = gen
		}
	}
	for i := range natural {
		if h.emitted[i] != gen {
			dstNodes = append(dstNodes, natural[i])
			if !natural[i].Entry.Key.IsAnon {
				tmpKeys = append(tmpKeys, natural[i].Entry.Key)
			}
			h.emitted[i] = gen
		}
	}
	if len(tmpKeys) < oldScratchLen {
		clear(h.scratchKeys[len(tmpKeys):oldScratchLen])
	}
	h.scratchKeys = tmpKeys

	oldDstLen := len(dstKeys)
	dstKeys = append(dstKeys[:0], tmpKeys...)
	if len(dstKeys) < oldDstLen {
		clear(dstKeys[len(dstKeys):oldDstLen])
	}
	return dstNodes, dstKeys
}

func (h *CollabOrderHold) pruneParentMap(m map[CollabKey][]CollabKey, nodes []CollabTreeNode, liveParents int) {
	if h.liveParents == nil {
		h.liveParents = make(map[CollabKey]struct{}, liveParents)
	} else {
		clear(h.liveParents)
	}
	for i := range nodes {
		if len(nodes[i].Children) > 0 && !nodes[i].Entry.Key.IsAnon {
			h.liveParents[nodes[i].Entry.Key] = struct{}{}
		}
	}
	for k := range m {
		if _, ok := h.liveParents[k]; !ok {
			delete(m, k)
		}
	}
}

func (h *CollabOrderHold) recordLast(nodes []CollabTreeNode) {
	h.lastRootKeys = collectNamedNodeKeysInto(h.lastRootKeys, nodes)
	if len(nodes) == 0 {
		clear(h.lastChildKeys)
		return
	}
	liveParents := 0
	for _, n := range nodes {
		if len(n.Children) > 0 && !n.Entry.Key.IsAnon {
			if h.lastChildKeys == nil {
				h.lastChildKeys = make(map[CollabKey][]CollabKey, len(nodes))
			}
			h.lastChildKeys[n.Entry.Key] = collectNamedNodeKeysInto(h.lastChildKeys[n.Entry.Key], n.Children)
			liveParents++
		}
	}
	if liveParents == 0 {
		clear(h.lastChildKeys)
		return
	}
	if len(h.lastChildKeys) > liveParents {
		h.pruneParentMap(h.lastChildKeys, nodes, liveParents)
	}
}

// OverviewCollabMeta holds the UI-free identity and hierarchy fields of an
// overview collaborator row.
type OverviewCollabMeta struct {
	ID       string
	ParentID string
	Title    string
}

// OverviewCollabIndex stores indexed parent-child adjacency and cycle-safe
// descendant counts for Overview's collaboration tree.
type OverviewCollabIndex struct {
	IndexByID   map[string]int
	Children    map[string][]string
	Descendants map[string]int
}

// BuildOverviewCollabIndex indexes collaborators by non-empty unique ID (first
// occurrence wins) and computes cycle-safe descendant counts.
func BuildOverviewCollabIndex(count int, metaAt func(int) OverviewCollabMeta) OverviewCollabIndex {
	idx := OverviewCollabIndex{
		IndexByID:   make(map[string]int, count),
		Children:    make(map[string][]string, count+1),
		Descendants: make(map[string]int, count),
	}
	orderedIDs := make([]string, 0, count)
	for i := range count {
		m := metaAt(i)
		if m.ID == "" {
			continue
		}
		if _, exists := idx.IndexByID[m.ID]; exists {
			continue
		}
		idx.IndexByID[m.ID] = i
		orderedIDs = append(orderedIDs, m.ID)
		idx.Children[m.ParentID] = append(idx.Children[m.ParentID], m.ID)
	}
	state := make(map[string]uint8, len(orderedIDs)) // 1=visiting, 2=done
	var countDesc func(id string) int
	countDesc = func(id string) int {
		if state[id] == 2 {
			return idx.Descendants[id]
		}
		if state[id] == 1 {
			return 0
		}
		state[id] = 1
		total := 0
		for _, child := range idx.Children[id] {
			if state[child] == 1 {
				continue
			}
			total += 1 + countDesc(child)
		}
		state[id] = 2
		idx.Descendants[id] = total
		return total
	}
	for _, id := range orderedIDs {
		countDesc(id)
	}
	return idx
}

// CountVisibleOverviewCollabs returns the number of expanded rows visible in
// idx starting from the root bucket (""), guarding against cycles.
func CountVisibleOverviewCollabs(idx OverviewCollabIndex, isOpen func(id string) bool) int {
	visiting := make(map[string]bool)
	var count func(parent string) int
	count = func(parent string) int {
		total := 0
		for _, id := range idx.Children[parent] {
			if visiting[id] {
				continue
			}
			visiting[id] = true
			total++
			if isOpen != nil && isOpen(id) {
				total += count(id)
			}
			delete(visiting, id)
		}
		return total
	}
	return count("")
}

// ProjectOverviewCollab filters idx by case-insensitive substring query on
// titles, returning matching root IDs and a child-projection map preserving
// ancestor chains for matched descendants.
func ProjectOverviewCollab(idx OverviewCollabIndex, query string, titleByID func(id string) string) (roots []string, children map[string][]string) {
	needle := NormalizeQuery(query)
	if needle == "" {
		return idx.Children[""], idx.Children
	}
	projection := make(map[string][]string)
	visiting := make(map[string]bool)
	var project func(string) bool
	project = func(id string) bool {
		if visiting[id] {
			return false
		}
		visiting[id] = true
		defer delete(visiting, id)
		for _, child := range idx.Children[id] {
			if project(child) {
				projection[id] = append(projection[id], child)
			}
		}
		return ContainsFold(titleByID(id), needle) || len(projection[id]) > 0
	}
	for _, root := range idx.Children[""] {
		if project(root) {
			roots = append(roots, root)
		}
	}
	return roots, projection
}

// OverviewCollabAncestors returns the cycle-safe ancestor ID chain of targetID
// (excluding targetID itself) from immediate parent outward in O(count + depth).
func OverviewCollabAncestors(count int, metaAt func(int) OverviewCollabMeta, targetID string) []string {
	if targetID == "" || count == 0 {
		return nil
	}
	parentByID := make(map[string]string, count)
	for i := range count {
		m := metaAt(i)
		if m.ID == "" {
			continue
		}
		if _, exists := parentByID[m.ID]; !exists {
			parentByID[m.ID] = m.ParentID
		}
	}
	var ancestors []string
	visited := map[string]bool{targetID: true}
	for parent := parentByID[targetID]; parent != "" && !visited[parent]; parent = parentByID[parent] {
		visited[parent] = true
		ancestors = append(ancestors, parent)
	}
	return ancestors
}

// FindOverviewCollaboratorIndex locates ref first by exact ID match, then by
// exact Title match, returning -1 when absent or ref is empty.
func FindOverviewCollaboratorIndex(count int, metaAt func(int) OverviewCollabMeta, ref string) int {
	if ref == "" {
		return -1
	}
	titleMatch := -1
	for i := range count {
		m := metaAt(i)
		if m.ID == ref {
			return i
		}
		if titleMatch < 0 && m.Title == ref {
			titleMatch = i
		}
	}
	return titleMatch
}
