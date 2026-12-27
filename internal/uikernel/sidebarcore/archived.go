package sidebarcore

import (
	"cmp"
	"strconv"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// ArchivedRowKind classifies a row in the archived-sessions tree projection.
type ArchivedRowKind uint8

// ArchivedRowKind values.
const (
	ArchivedRowProject ArchivedRowKind = iota + 1
	ArchivedRowWorktree
	ArchivedRowSession
)

// ArchivedRecord holds the UI-free data fields of one archived session record.
type ArchivedRecord struct {
	ID              string
	Title           string
	ProjectID       string
	ProjectLabel    string
	WorktreeID      string
	Worktree        string
	Node            string
	ArchivedAtLabel string
	ArchivedAtOrder int64
}

// ArchivedRowMeta stores precomputed display, rollup, and member-ID metadata
// for one project, worktree, or session row in the archived tree.
type ArchivedRowMeta struct {
	Kind       ArchivedRowKind
	Label      string
	Node       string
	Branch     string
	TimeLabel  string
	Order      int64
	Count      int
	SessionIDs []string
	// EntryIndex records the original slice index for ArchivedRowSession rows
	// (-1 for project and worktree group rows).
	EntryIndex int
	Record     ArchivedRecord
}

// ArchivedTreeNode is a UI-free tree node produced by BuildArchivedProjection.
type ArchivedTreeNode struct {
	ID       string
	Label    string
	Children []ArchivedTreeNode
}

// ArchivedProjection is the complete filtered, grouped tree and metadata index
// built from a host's archived session slice and search query.
type ArchivedProjection struct {
	Query         string
	Nodes         []ArchivedTreeNode
	Rows          map[string]ArchivedRowMeta
	LiveIndices   map[string]int
	VisibleLeaves int
}

// ArchivedProjectRowID returns the canonical row ID for an archived project group.
func ArchivedProjectRowID(projectID string) string {
	return "proj:" + projectID
}

// ArchivedWorktreeRowID returns a length-framed, unambiguous row ID for a
// (projectID, worktreeKey) pair so embedded delimiters never collide.
func ArchivedWorktreeRowID(projectID, worktreeKey string) string {
	return "wt:" + strconv.Itoa(len(projectID)) + ":" + projectID + ":" + worktreeKey
}

// ArchivedSessionRowID returns the canonical row ID for an archived session leaf.
func ArchivedSessionRowID(sessionID string) string {
	return "sess:" + sessionID
}

// ArchivedRecordEqual reports whether two ArchivedRecord values are identical.
func ArchivedRecordEqual(a, b ArchivedRecord) bool {
	return a == b
}

// ArchivedMatchesQuery reports whether rec matches lowerQuery (assumed trimmed
// and lowercased via NormalizeQuery) across Title, ProjectLabel, Worktree, or
// Node with zero allocations for ASCII inputs.
func ArchivedMatchesQuery(rec ArchivedRecord, lowerQuery string) bool {
	if lowerQuery == "" {
		return true
	}
	return kernelbase.ContainsLower(rec.Title, lowerQuery) ||
		kernelbase.ContainsLower(rec.ProjectLabel, lowerQuery) ||
		kernelbase.ContainsLower(rec.Worktree, lowerQuery) ||
		kernelbase.ContainsLower(rec.Node, lowerQuery)
}

// BuildArchivedProjection deduplicates archived records (keeping the first
// occurrence and skipping empty IDs), filters by rawQuery, groups matches into
// Project -> optional Worktree -> Session hierarchy, and computes row metadata.
func BuildArchivedProjection(count int, recordAt func(int) ArchivedRecord, rawQuery string) ArchivedProjection {
	q := NormalizeQuery(rawQuery)
	if count <= 0 || recordAt == nil {
		return ArchivedProjection{
			Query:       q,
			Nodes:       []ArchivedTreeNode{},
			Rows:        make(map[string]ArchivedRowMeta),
			LiveIndices: make(map[string]int),
		}
	}

	type indexedRecord struct {
		rec ArchivedRecord
		idx int
	}
	// Source tags sit outside the length-framed values in row IDs, so a
	// caller-supplied ID can never impersonate a label or missing project.
	type groupKey struct {
		source string
		value  string
	}
	type wtGroup struct {
		branch   string
		node     string
		sessions []indexedRecord
	}
	type projGroup struct {
		label    string
		wtOrder  []groupKey
		wtByKey  map[groupKey]*wtGroup
		sessions []indexedRecord
	}

	var projOrder []groupKey
	projByKey := make(map[groupKey]*projGroup)
	matchedCount := 0
	liveIndices := make(map[string]int, count)

	for i := range count {
		e := recordAt(i)
		if e.ID == "" {
			continue
		}
		if _, dup := liveIndices[e.ID]; dup {
			continue
		}
		liveIndices[e.ID] = i
		if !ArchivedMatchesQuery(e, q) {
			continue
		}
		matchedCount++
		pid := groupKey{value: e.ProjectID}
		if e.ProjectID == "" {
			pid = groupKey{source: "project-label:", value: e.ProjectLabel}
			if e.ProjectLabel == "" {
				pid = groupKey{source: "unassigned:"}
			}
		}
		pg := projByKey[pid]
		if pg == nil {
			label := cmp.Or(e.ProjectLabel, e.ProjectID, "default")
			pg = &projGroup{label: label, wtByKey: make(map[groupKey]*wtGroup)}
			projByKey[pid] = pg
			projOrder = append(projOrder, pid)
		}
		ir := indexedRecord{rec: e, idx: i}
		if e.WorktreeID != "" || e.Worktree != "" {
			wkey := groupKey{value: e.WorktreeID}
			if e.WorktreeID == "" {
				wkey = groupKey{source: "branch:", value: e.Worktree}
			}
			wg := pg.wtByKey[wkey]
			if wg == nil {
				wg = &wtGroup{branch: cmp.Or(e.Worktree, e.WorktreeID), node: e.Node}
				pg.wtByKey[wkey] = wg
				pg.wtOrder = append(pg.wtOrder, wkey)
			}
			wg.sessions = append(wg.sessions, ir)
		} else {
			pg.sessions = append(pg.sessions, ir)
		}
	}

	rowsMeta := make(map[string]ArchivedRowMeta, matchedCount+len(projOrder)*2)
	treeNodes := make([]ArchivedTreeNode, 0, len(projOrder))

	appendSessions := func(dst []ArchivedTreeNode, parent *ArchivedRowMeta, sessions []indexedRecord) []ArchivedTreeNode {
		for _, ir := range sessions {
			sess := ir.rec
			sessRowID := ArchivedSessionRowID(sess.ID)
			rowsMeta[sessRowID] = ArchivedRowMeta{
				Kind:       ArchivedRowSession,
				Label:      sess.Title,
				TimeLabel:  sess.ArchivedAtLabel,
				Order:      sess.ArchivedAtOrder,
				Count:      1,
				SessionIDs: []string{sess.ID},
				EntryIndex: ir.idx,
				Record:     sess,
			}
			dst = append(dst, ArchivedTreeNode{
				ID:       sessRowID,
				Label:    sess.Title,
				Children: []ArchivedTreeNode{},
			})
			hadEntries := parent.Count > 0
			parent.Count++
			parent.SessionIDs = append(parent.SessionIDs, sess.ID)
			if !hadEntries || sess.ArchivedAtOrder > parent.Order || (sess.ArchivedAtOrder == parent.Order && parent.TimeLabel == "") {
				parent.Order = sess.ArchivedAtOrder
				parent.TimeLabel = sess.ArchivedAtLabel
			}
		}
		return dst
	}

	for _, pid := range projOrder {
		pg := projByKey[pid]
		projRowID := pid.source + ArchivedProjectRowID(pid.value)
		projMeta := ArchivedRowMeta{
			Kind:       ArchivedRowProject,
			Label:      pg.label,
			EntryIndex: -1,
		}
		projChildren := make([]ArchivedTreeNode, 0, len(pg.wtOrder)+len(pg.sessions))

		for _, wkey := range pg.wtOrder {
			wg := pg.wtByKey[wkey]
			wtRowID := pid.source + wkey.source + ArchivedWorktreeRowID(pid.value, wkey.value)
			wtMeta := ArchivedRowMeta{
				Kind:       ArchivedRowWorktree,
				Label:      wg.branch,
				Node:       wg.node,
				Branch:     wg.branch,
				EntryIndex: -1,
			}
			wtChildren := appendSessions(make([]ArchivedTreeNode, 0, len(wg.sessions)), &wtMeta, wg.sessions)
			rowsMeta[wtRowID] = wtMeta
			projChildren = append(projChildren, ArchivedTreeNode{
				ID:       wtRowID,
				Label:    wg.branch,
				Children: wtChildren,
			})
			hadEntries := projMeta.Count > 0
			projMeta.Count += wtMeta.Count
			projMeta.SessionIDs = append(projMeta.SessionIDs, wtMeta.SessionIDs...)
			if wtMeta.Count > 0 && (!hadEntries || wtMeta.Order > projMeta.Order || (wtMeta.Order == projMeta.Order && projMeta.TimeLabel == "")) {
				projMeta.Order = wtMeta.Order
				projMeta.TimeLabel = wtMeta.TimeLabel
			}
		}

		projChildren = appendSessions(projChildren, &projMeta, pg.sessions)

		rowsMeta[projRowID] = projMeta
		treeNodes = append(treeNodes, ArchivedTreeNode{
			ID:       projRowID,
			Label:    pg.label,
			Children: projChildren,
		})
	}

	return ArchivedProjection{
		Query:         q,
		Nodes:         treeNodes,
		Rows:          rowsMeta,
		LiveIndices:   liveIndices,
		VisibleLeaves: matchedCount,
	}
}

// CompareArchivedRows orders two archived tree rows by col ("archivedAt"
// orders by Order ascending, with case-folded Label tie-breaking).
func CompareArchivedRows(rows map[string]ArchivedRowMeta, col, a, b string) int {
	ma, mb := rows[a], rows[b]
	if col == "archivedAt" {
		switch {
		case ma.Order < mb.Order:
			return -1
		case ma.Order > mb.Order:
			return 1
		}
	}
	return kernelbase.CompareLower(ma.Label, mb.Label)
}

// CheckedArchivedSessionIDs extracts non-empty session IDs from checked leaf
// row IDs with the "sess:" prefix.
func CheckedArchivedSessionIDs(leafIDs []string) []string {
	if len(leafIDs) == 0 {
		return nil
	}
	var out []string
	for _, leafID := range leafIDs {
		if id, ok := strings.CutPrefix(leafID, "sess:"); ok && id != "" {
			if out == nil {
				out = make([]string, 0, len(leafIDs))
			}
			out = append(out, id)
		}
	}
	return out
}

// ResolveArchivedIndices resolves each non-empty ID in ids against live,
// returning the corresponding original source slice indices, or nil if ids is
// empty or any ID is empty or missing from live.
func ResolveArchivedIndices(live map[string]int, ids []string) []int {
	if len(ids) == 0 || len(live) == 0 {
		return nil
	}
	out := make([]int, 0, len(ids))
	for _, id := range ids {
		if id == "" {
			return nil
		}
		idx, ok := live[id]
		if !ok {
			return nil
		}
		out = append(out, idx)
	}
	return out
}

// MatchesArchivedRowOrder verifies that rowID still resolves to the exact same
// ordered member IDs (length targetLen, supplied via idAt) and that every ID
// still exists in live.
func MatchesArchivedRowOrder(rows map[string]ArchivedRowMeta, live map[string]int, rowID string, targetLen int, idAt func(int) string) bool {
	if rowID == "" || targetLen <= 0 || idAt == nil {
		return false
	}
	meta, ok := rows[rowID]
	if !ok || len(meta.SessionIDs) != targetLen {
		return false
	}
	for i := range targetLen {
		id := idAt(i)
		if id == "" || meta.SessionIDs[i] != id {
			return false
		}
		if _, ok := live[id]; !ok {
			return false
		}
	}
	return true
}

// NewArchivedBranchRowIDs appends branch (project/worktree) row IDs present in
// next but absent from prev into dst.
func NewArchivedBranchRowIDs(prev, next map[string]ArchivedRowMeta, dst []string) []string {
	for rowID, meta := range next {
		if meta.Kind == ArchivedRowSession {
			continue
		}
		if _, existed := prev[rowID]; !existed {
			dst = append(dst, rowID)
		}
	}
	return dst
}
