package threadpanel

import (
	"fmt"
	"strings"
	"time"

	"github.com/mira-lake/mila-ui/ui/status"
)

type collabEntry struct {
	key          string
	member       CollabMember
	relation     CollabRelation
	subscription CollabSubscription
}

type collabStatusSummary struct {
	tone        status.SessionTone
	queuePaused bool
}

type collabTreeNode struct {
	entry             collabEntry
	children          []collabTreeNode
	matchedChildren   bool
	hiddenDescendants int
	ownStatus         collabStatusSummary
	bubbledStatus     collabStatusSummary
}

type collabPlan struct {
	currentID   string
	totalRaw    int
	activeCount int
	context     []collabEntry
	dispatched  []collabTreeNode
	completed   []collabEntry
}

// collabOrderHold freezes Section 2 active item order while the pointer hovers
// inside the list region so live status or timestamp updates never reshuffle
// rows under the cursor. Removed IDs drop in place and newly arrived IDs append
// at the tail; leaving hover restores natural snapshot order.
type collabOrderHold struct {
	active        bool
	lastCurrentID string
	rootIDs       []string
	scratchKeys   []string
	childIDs      map[string][]string
	lastRootIDs   []string
	lastChildIDs  map[string][]string
}

func (h *collabOrderHold) reset() {
	h.active = false
	h.lastCurrentID = ""
	h.rootIDs = nil
	h.scratchKeys = nil
	h.childIDs = nil
	h.lastRootIDs = nil
	h.lastChildIDs = nil
}

func (h *collabOrderHold) release() {
	h.active = false
	h.rootIDs = h.rootIDs[:0]
	clear(h.childIDs)
}

func (h *collabOrderHold) apply(hovered bool, currentID string, nodes []collabTreeNode) []collabTreeNode {
	if h.lastCurrentID != currentID {
		h.reset()
		h.lastCurrentID = currentID
	}
	if !hovered {
		h.release()
		h.recordLast(nodes)
		return nodes
	}
	if !h.active {
		h.active = true
		if len(h.lastRootIDs) > 0 {
			h.rootIDs = append(h.rootIDs[:0], h.lastRootIDs...)
		} else {
			h.rootIDs = collectNodeKeysInto(h.rootIDs, nodes)
		}
		if h.childIDs == nil {
			if len(h.lastChildIDs) > 0 {
				h.childIDs = make(map[string][]string, len(h.lastChildIDs))
			}
		} else {
			clear(h.childIDs)
		}
		for k, v := range h.lastChildIDs {
			h.childIDs[k] = append([]string(nil), v...)
		}
	}

	ordered, nextRootIDs := reorderCollabNodesInto(nodes, h.rootIDs, h.scratchKeys)
	h.rootIDs, h.scratchKeys = nextRootIDs, h.rootIDs

	if h.childIDs == nil {
		h.childIDs = make(map[string][]string, len(ordered))
	}
	liveParents := 0
	for i := range ordered {
		parentKey := ordered[i].entry.key
		if len(ordered[i].children) == 0 {
			delete(h.childIDs, parentKey)
			continue
		}
		liveParents++
		heldChildren, exists := h.childIDs[parentKey]
		if !exists {
			heldChildren = h.lastChildIDs[parentKey]
		}
		reorderedKids, nextKids := reorderCollabNodesInto(ordered[i].children, heldChildren, nil)
		ordered[i].children = reorderedKids
		h.childIDs[parentKey] = nextKids
	}
	if len(h.childIDs) > liveParents {
		liveSet := make(map[string]bool, liveParents)
		for i := range ordered {
			if len(ordered[i].children) > 0 {
				liveSet[ordered[i].entry.key] = true
			}
		}
		for k := range h.childIDs {
			if !liveSet[k] {
				delete(h.childIDs, k)
			}
		}
	}
	h.recordLast(ordered)
	return ordered
}

func (h *collabOrderHold) recordLast(nodes []collabTreeNode) {
	h.lastRootIDs = collectNodeKeysInto(h.lastRootIDs, nodes)
	if len(nodes) == 0 {
		clear(h.lastChildIDs)
		return
	}
	liveParents := 0
	for _, n := range nodes {
		if len(n.children) > 0 {
			if h.lastChildIDs == nil {
				h.lastChildIDs = make(map[string][]string, len(nodes))
			}
			h.lastChildIDs[n.entry.key] = collectNodeKeysInto(h.lastChildIDs[n.entry.key], n.children)
			liveParents++
		}
	}
	if liveParents == 0 {
		clear(h.lastChildIDs)
		return
	}
	if len(h.lastChildIDs) > liveParents {
		liveSet := make(map[string]bool, liveParents)
		for _, n := range nodes {
			if len(n.children) > 0 {
				liveSet[n.entry.key] = true
			}
		}
		for k := range h.lastChildIDs {
			if !liveSet[k] {
				delete(h.lastChildIDs, k)
			}
		}
	}
}

func collectNodeKeysInto(dst []string, nodes []collabTreeNode) []string {
	dst = dst[:0]
	for _, n := range nodes {
		dst = append(dst, n.entry.key)
	}
	return dst
}

func reorderCollabNodesInto(natural []collabTreeNode, held, dstKeys []string) ([]collabTreeNode, []string) {
	if len(natural) == 0 {
		return nil, dstKeys[:0]
	}
	if len(held) == 0 {
		return natural, collectNodeKeysInto(dstKeys, natural)
	}
	byKey := make(map[string]collabTreeNode, len(natural))
	for _, n := range natural {
		byKey[n.entry.key] = n
	}
	ordered := make([]collabTreeNode, 0, len(natural))
	nextKeys := dstKeys[:0]
	if cap(nextKeys) < len(natural) {
		nextKeys = make([]string, 0, len(natural))
	}
	emitted := make(map[string]bool, len(natural))
	for _, key := range held {
		if n, ok := byKey[key]; ok && !emitted[key] {
			ordered = append(ordered, n)
			nextKeys = append(nextKeys, key)
			emitted[key] = true
		}
	}
	for _, n := range natural {
		if !emitted[n.entry.key] {
			ordered = append(ordered, n)
			nextKeys = append(nextKeys, n.entry.key)
			emitted[n.entry.key] = true
		}
	}
	return ordered, nextKeys
}

func buildCollabPlan(data CollaborationData) collabPlan {
	currentID := data.CurrentID
	if currentID == "" {
		for _, m := range data.Members {
			if m.ID != "" && m.Relation == CollabRelationCurrent {
				currentID = m.ID
				break
			}
		}
	}

	entries := make([]collabEntry, 0, len(data.Members))
	byID := make(map[string]collabEntry, len(data.Members))
	seenID := make(map[string]bool, len(data.Members))
	for i, m := range data.Members {
		var key string
		if m.ID != "" {
			if seenID[m.ID] {
				continue
			}
			seenID[m.ID] = true
			key = "id:" + m.ID
		} else {
			key = fmt.Sprintf("anon:%d", i)
		}
		rel := normalizeCollabRelation(m.Relation, m.ID, currentID)
		sub := effectiveCollabSubscription(rel, m.Subscription)
		entry := collabEntry{
			key:          key,
			member:       m,
			relation:     rel,
			subscription: sub,
		}
		entries = append(entries, entry)
		if m.ID != "" {
			byID[m.ID] = entry
		}
	}

	var parents, currents, siblings []collabEntry
	childrenByParent := make(map[string][]collabEntry, len(entries))
	var rootDispatched []collabEntry

	for _, entry := range entries {
		if isCollabContextRelation(entry.relation) {
			switch entry.relation {
			case CollabRelationParent:
				parents = append(parents, entry)
			case CollabRelationCurrent:
				currents = append(currents, entry)
			default:
				siblings = append(siblings, entry)
			}
			continue
		}

		pid := entry.member.ParentID
		if pid == "" || (currentID != "" && pid == currentID) {
			rootDispatched = append(rootDispatched, entry)
			continue
		}
		parent, exists := byID[pid]
		if !exists {
			// Parent omitted from snapshot: attach as a top-level dispatched root.
			rootDispatched = append(rootDispatched, entry)
			continue
		}
		if parent.relation == CollabRelationCurrent {
			rootDispatched = append(rootDispatched, entry)
			continue
		}
		if isCollabContextRelation(parent.relation) {
			// Parent and Sibling rows stay strictly flat; never expand their
			// descendants or promote them into the current session's tree.
			continue
		}
		childrenByParent[pid] = append(childrenByParent[pid], entry)
	}

	contextItems := make([]collabEntry, 0, len(parents)+len(currents)+len(siblings))
	contextItems = append(contextItems, parents...)
	contextItems = append(contextItems, currents...)
	contextItems = append(contextItems, siblings...)

	completedKeys := make(map[string]bool)
	visitedActive := make(map[string]bool)
	var dispatched []collabTreeNode

	// collectCompletedSubtree walks subscribed descendants of a completed
	// dispatched item: completed descendants enter Section 3, while any still-active
	// child is promoted to a Layer-2 root so live work is never silently lost.
	var promotedRoots []collabEntry
	var collectFromCompleted func(entry collabEntry, seen map[string]bool)
	collectFromCompleted = func(entry collabEntry, seen map[string]bool) {
		if seen[entry.key] {
			return
		}
		seen[entry.key] = true
		if entry.member.Completed {
			completedKeys[entry.key] = true
		}
		if entry.member.ID == "" || entry.relation != CollabRelationChildSession || entry.subscription != CollabSubscriptionSubscribed {
			return
		}
		for _, child := range childrenByParent[entry.member.ID] {
			if seen[child.key] {
				continue
			}
			if child.member.Completed {
				collectFromCompleted(child, seen)
			} else {
				promotedRoots = append(promotedRoots, child)
			}
		}
	}

	seenWalk := make(map[string]bool, len(entries))
	for _, root := range rootDispatched {
		if root.member.Completed {
			collectFromCompleted(root, seenWalk)
		}
	}

	allRoots := make([]collabEntry, 0, len(rootDispatched)+len(promotedRoots))
	for _, root := range rootDispatched {
		if !root.member.Completed {
			allRoots = append(allRoots, root)
		}
	}
	allRoots = append(allRoots, promotedRoots...)

	// collectHiddenDescendants counts unique non-completed descendants below a
	// Layer-3 subscribed node (respecting the 3-layer hard ceiling), bubbles their
	// monitored status summary, and registers settled items for Section 3.
	var collectHidden func(parentID string, activeSeen, allSeen map[string]bool, summary *collabStatusSummary) int
	collectHidden = func(parentID string, activeSeen, allSeen map[string]bool, summary *collabStatusSummary) int {
		if parentID == "" {
			return 0
		}
		count := 0
		for _, child := range childrenByParent[parentID] {
			if allSeen[child.key] {
				continue
			}
			allSeen[child.key] = true
			if child.member.Completed {
				completedKeys[child.key] = true
				if child.subscription == CollabSubscriptionSubscribed {
					count += collectHidden(child.member.ID, activeSeen, allSeen, summary)
				}
				continue
			}
			if !activeSeen[child.key] {
				activeSeen[child.key] = true
				count++
			}
			if child.subscription == CollabSubscriptionSubscribed {
				*summary = mergeCollabStatus(*summary, ownCollabStatus(child.member))
				count += collectHidden(child.member.ID, activeSeen, allSeen, summary)
			}
		}
		return count
	}

	activeCount := 0
	for _, root := range allRoots {
		if visitedActive[root.key] || root.member.Completed {
			continue
		}
		visitedActive[root.key] = true
		activeCount++

		own := ownCollabStatus(root.member)
		node := collabTreeNode{
			entry:         root,
			ownStatus:     own,
			bubbledStatus: own,
		}

		// Strictly expand ONLY Layer-2 Subscribed ChildSession nodes.
		// Unwatched and Subagent rows remain single-line leaves and never
		// monitor or expand descendants.
		if root.relation == CollabRelationChildSession && root.subscription == CollabSubscriptionSubscribed && root.member.ID != "" {
			for _, child := range childrenByParent[root.member.ID] {
				if child.key == root.key || visitedActive[child.key] {
					continue
				}
				if child.member.Completed {
					completedKeys[child.key] = true
					if child.subscription == CollabSubscriptionSubscribed {
						allSeen := map[string]bool{root.key: true, child.key: true}
						activeSeen := map[string]bool{root.key: true}
						var dummy collabStatusSummary
						_ = collectHidden(child.member.ID, activeSeen, allSeen, &dummy)
					}
					continue
				}
				visitedActive[child.key] = true
				activeCount++

				childOwn := ownCollabStatus(child.member)
				childBubbled := childOwn
				hidden := 0
				// Layer 3 is the hard depth ceiling. For subscribed Layer-3 nodes, do not
				// expand a 4th layer; count hidden active descendants for the (+N) pill
				// and bubble their status priority onto the Layer-3 node.
				if child.subscription == CollabSubscriptionSubscribed && child.member.ID != "" {
					activeSeen := map[string]bool{root.key: true, child.key: true}
					allSeen := map[string]bool{root.key: true, child.key: true}
					hidden = collectHidden(child.member.ID, activeSeen, allSeen, &childBubbled)
				}
				childNode := collabTreeNode{
					entry:             child,
					hiddenDescendants: hidden,
					ownStatus:         childOwn,
					bubbledStatus:     childBubbled,
				}
				node.children = append(node.children, childNode)
				if child.subscription == CollabSubscriptionSubscribed {
					node.bubbledStatus = mergeCollabStatus(node.bubbledStatus, childBubbled)
				}
			}
		}

		dispatched = append(dispatched, node)
	}

	var completed []collabEntry
	for _, entry := range entries {
		if completedKeys[entry.key] {
			completed = append(completed, entry)
		}
	}

	return collabPlan{
		currentID:   currentID,
		totalRaw:    len(entries),
		activeCount: activeCount,
		context:     contextItems,
		dispatched:  dispatched,
		completed:   completed,
	}
}

func filterCollabPlan(plan collabPlan, query string) (collabPlan, bool) {
	needle := strings.ToLower(strings.TrimSpace(query))
	if needle == "" {
		return plan, false
	}

	out := collabPlan{
		currentID:   plan.currentID,
		totalRaw:    plan.totalRaw,
		activeCount: plan.activeCount,
	}
	for _, item := range plan.context {
		if matchesCollabQuery(item.member, needle) {
			out.context = append(out.context, item)
		}
	}
	for _, node := range plan.dispatched {
		parentMatch := matchesCollabQuery(node.entry.member, needle)
		var matchingKids []collabTreeNode
		for _, child := range node.children {
			if matchesCollabQuery(child.entry.member, needle) {
				matchingKids = append(matchingKids, child)
			}
		}
		if len(matchingKids) > 0 {
			copyNode := node
			copyNode.children = matchingKids
			copyNode.matchedChildren = true
			out.dispatched = append(out.dispatched, copyNode)
		} else if parentMatch {
			out.dispatched = append(out.dispatched, node)
		}
	}
	for _, item := range plan.completed {
		if matchesCollabQuery(item.member, needle) {
			out.completed = append(out.completed, item)
		}
	}
	return out, true
}

func matchesCollabQuery(m CollabMember, needle string) bool {
	if strings.Contains(strings.ToLower(m.Title), needle) {
		return true
	}
	if m.Worktree != "" && strings.Contains(strings.ToLower(m.Worktree), needle) {
		return true
	}
	if m.Summary != "" && strings.Contains(strings.ToLower(m.Summary), needle) {
		return true
	}
	return false
}

func collabDisplayTitle(m CollabMember) string {
	if strings.TrimSpace(m.Title) != "" {
		return m.Title
	}
	return m.ID
}

func ownCollabStatus(m CollabMember) collabStatusSummary {
	return collabStatusSummary{
		tone:        collabEffectiveTone(m.Tone),
		queuePaused: m.QueuePaused,
	}
}

func collabEffectiveTone(tone status.SessionTone) status.SessionTone {
	switch tone {
	case "", status.SessionIdle, status.SessionUnread:
		return status.SessionIdle
	case status.SessionWaiting,
		status.SessionError,
		status.SessionInterrupting,
		status.SessionRunning,
		status.SessionAgents,
		status.SessionUnknown,
		status.SessionHibernated,
		status.SessionOffline:
		return tone
	default:
		return status.SessionUnknown
	}
}

// collabTonePriority ranks session tones so collapsed parents always surface
// the highest-priority monitored state:
// Waiting > Error > Interrupting > Running > Agents > Unknown > Idle > Hibernated > Offline.
func collabTonePriority(tone status.SessionTone) int {
	switch tone {
	case status.SessionWaiting:
		return 0
	case status.SessionError:
		return 1
	case status.SessionInterrupting:
		return 2
	case status.SessionRunning:
		return 3
	case status.SessionAgents:
		return 4
	case status.SessionUnknown:
		return 5
	case status.SessionIdle, status.SessionUnread:
		return 6
	case status.SessionHibernated:
		return 7
	case status.SessionOffline:
		return 8
	default:
		return 5
	}
}

func mergeCollabStatus(a, b collabStatusSummary) collabStatusSummary {
	out := a
	if collabTonePriority(b.tone) < collabTonePriority(out.tone) {
		out.tone = b.tone
	}
	out.queuePaused = out.queuePaused || b.queuePaused
	return out
}

func isCollabActiveTone(tone status.SessionTone) bool {
	switch tone {
	case status.SessionRunning,
		status.SessionWaiting,
		status.SessionInterrupting,
		status.SessionAgents,
		status.SessionUnknown:
		return true
	default:
		return false
	}
}

func collabElapsedWidth(entry collabEntry, effectiveTone status.SessionTone, now time.Time) float32 {
	if entry.member.Completed || entry.member.StartedAt.IsZero() || now.IsZero() {
		return 0
	}
	if !isCollabActiveTone(effectiveTone) {
		return 0
	}
	d := max(0, now.Sub(entry.member.StartedAt))
	totalMinutes := int64(d / time.Minute)
	if totalMinutes >= 60 && totalMinutes%60 != 0 {
		return collabElapsedLongW
	}
	return collabElapsedShortW
}

func formatCollabElapsed(entry collabEntry, effectiveTone status.SessionTone, now time.Time) string {
	if entry.member.Completed || entry.member.StartedAt.IsZero() || now.IsZero() {
		return ""
	}
	if !isCollabActiveTone(effectiveTone) {
		return ""
	}
	d := max(0, now.Sub(entry.member.StartedAt))
	totalSeconds := int64(d / time.Second)
	if totalSeconds < 60 {
		return fmt.Sprintf("%ds", totalSeconds)
	}
	totalMinutes := totalSeconds / 60
	if totalMinutes < 60 {
		return fmt.Sprintf("%dm", totalMinutes)
	}
	hours := totalMinutes / 60
	mins := totalMinutes % 60
	if mins == 0 {
		return fmt.Sprintf("%dh", hours)
	}
	return fmt.Sprintf("%dh %dm", hours, mins)
}

func formatCollabDuration(d time.Duration) string {
	d = max(0, d)
	totalSeconds := int64(d / time.Second)
	if totalSeconds < 60 {
		return fmt.Sprintf("%ds", totalSeconds)
	}
	totalMinutes := totalSeconds / 60
	secs := totalSeconds % 60
	if totalMinutes < 60 {
		if secs == 0 {
			return fmt.Sprintf("%dm", totalMinutes)
		}
		return fmt.Sprintf("%dm %ds", totalMinutes, secs)
	}
	hours := totalMinutes / 60
	mins := totalMinutes % 60
	if mins == 0 {
		return fmt.Sprintf("%dh", hours)
	}
	return fmt.Sprintf("%dh %dm", hours, mins)
}

func collabHoverDuration(entry collabEntry, effectiveTone status.SessionTone, now time.Time) string {
	m := entry.member
	if m.Completed {
		if m.Duration > 0 {
			return formatCollabDuration(m.Duration)
		}
		if !m.StartedAt.IsZero() {
			if !m.FinishedAt.IsZero() && !m.FinishedAt.Before(m.StartedAt) {
				return formatCollabDuration(m.FinishedAt.Sub(m.StartedAt))
			}
			if !m.UpdatedAt.IsZero() && !m.UpdatedAt.Before(m.StartedAt) {
				return formatCollabDuration(m.UpdatedAt.Sub(m.StartedAt))
			}
		}
		return ""
	}
	if isCollabActiveTone(effectiveTone) && !m.StartedAt.IsZero() && !now.IsZero() {
		return formatCollabDuration(now.Sub(m.StartedAt))
	}
	return ""
}
