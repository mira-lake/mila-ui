package sidebar

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/selectionbar"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

// ArchivedSession describes one host-owned archived session record rendered in
// ArchivedSessionsView.
type ArchivedSession struct {
	ID              string
	Title           string
	ProjectID       string
	ProjectLabel    string
	WorktreeID      string
	Worktree        string
	Node            string
	ProviderIcon    *ui.SVG
	ArchivedAtLabel string
	// ArchivedAtOrder orders sessions by archive recency (larger = newer).
	ArchivedAtOrder int64
}

const (
	defaultArchivedMaxWidth float32 = 1040
)

// ArchivedSessionsOptions configures ArchivedSessionsView presentation and host
// callbacks. The host owns persistence, restore placement, and deletion.
type ArchivedSessionsOptions struct {
	Title string
	// MaxWidth caps the centered content width in DIPs (defaults to 1040 when
	// zero; pass a negative value to expand across the available width).
	MaxWidth     float32
	RestoreUndo  time.Duration
	DeleteHold   time.Duration
	Disabled     bool
	ReduceMotion bool
	// OnRestore runs with one or more session IDs when the user restores a
	// single session, a project/worktree group, or a batch selection.
	OnRestore func(ids []string)
	// OnDelete runs with one or more session IDs after a single-row hold
	// confirmation or bulk AlertDialog confirmation.
	OnDelete func(ids []string)
	// OnClose optionally mounts a close/return button in the header.
	OnClose func()
}

type archivedRowKind uint8

const (
	archivedRowProject archivedRowKind = iota + 1
	archivedRowWorktree
	archivedRowSession
)

type archivedRowMeta struct {
	kind       archivedRowKind
	label      string
	node       string
	branch     string
	timeLabel  string
	order      int64
	count      int
	sessionIDs []string
	session    ArchivedSession
}

// ArchivedSessionsState retains search, batch-selection, tree disclosure,
// delete-hold flags, and bulk-delete dialog state for one mounted
// ArchivedSessionsView. Always call Close when retiring the state.
// Hosts that reuse session IDs across distinct data sources should own a
// separate ArchivedSessionsState per source or call DismissTransient when
// switching sources.
type ArchivedSessionsState struct {
	Query     string
	BatchMode bool

	closed               bool
	tree                 *treetable.State
	rows                 map[string]archivedRowMeta
	liveEntries          map[string]ArchivedSession
	restoreUndos         map[string]*button.UndoButtonState
	restoreTargets       map[string][]ArchivedSession
	deleteHolds          map[string]*bool
	confirmDeleteOpen    bool
	pendingDeleteTargets []ArchivedSession

	cachedQuery   string
	cachedEntries []ArchivedSession
	visibleLeaves int
	expandedOnce  bool
}

// Close releases retained TreeTable resources and clears transient confirmation
// state.
func (s *ArchivedSessionsState) Close() {
	if s == nil || s.closed {
		return
	}
	if s.tree != nil {
		s.tree.Close()
	}
	for _, st := range s.restoreUndos {
		if st != nil {
			st.Close()
		}
	}
	*s = ArchivedSessionsState{closed: true}
}

// DismissTransient closes any open bulk-delete confirmation dialog and cancels
// in-flight restore countdowns without discarding search text or tree
// expansion state.
func (s *ArchivedSessionsState) DismissTransient() {
	if s == nil {
		return
	}
	s.confirmDeleteOpen = false
	s.pendingDeleteTargets = nil
	for _, st := range s.restoreUndos {
		if st != nil && st.Phase() == button.UndoPending {
			st.Reset()
		}
	}
	clear(s.restoreTargets)
}

func (s *ArchivedSessionsState) deleteHoldFlag(sessionID string) *bool {
	if s.deleteHolds == nil {
		s.deleteHolds = make(map[string]*bool)
	}
	flag := s.deleteHolds[sessionID]
	if flag == nil {
		flag = new(bool)
		s.deleteHolds[sessionID] = flag
	}
	return flag
}

func (s *ArchivedSessionsState) restoreUndoState(rowID string) *button.UndoButtonState {
	if s.restoreUndos == nil {
		s.restoreUndos = make(map[string]*button.UndoButtonState)
	}
	st := s.restoreUndos[rowID]
	if st == nil {
		st = new(button.UndoButtonState)
		s.restoreUndos[rowID] = st
	}
	return st
}

func archivedSessionEqual(a, b ArchivedSession) bool {
	return a.ID == b.ID &&
		a.Title == b.Title &&
		a.ProjectID == b.ProjectID &&
		a.ProjectLabel == b.ProjectLabel &&
		a.WorktreeID == b.WorktreeID &&
		a.Worktree == b.Worktree &&
		a.Node == b.Node &&
		a.ArchivedAtLabel == b.ArchivedAtLabel &&
		a.ArchivedAtOrder == b.ArchivedAtOrder &&
		a.ProviderIcon == b.ProviderIcon
}

func archivedEntriesEqual(a, b []ArchivedSession) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !archivedSessionEqual(a[i], b[i]) {
			return false
		}
	}
	return true
}

func (s *ArchivedSessionsState) snapshotSessionIDs(ids []string) []ArchivedSession {
	if len(ids) == 0 || len(s.liveEntries) == 0 {
		return nil
	}
	out := make([]ArchivedSession, 0, len(ids))
	for _, id := range ids {
		rec, ok := s.liveEntries[id]
		if !ok {
			return nil
		}
		out = append(out, rec)
	}
	return out
}

func (s *ArchivedSessionsState) matchesRestoreTarget(rowID string, target []ArchivedSession) bool {
	if len(target) == 0 {
		return false
	}
	meta, ok := s.rows[rowID]
	if !ok || len(meta.sessionIDs) != len(target) {
		return false
	}
	for i, want := range target {
		if meta.sessionIDs[i] != want.ID {
			return false
		}
		cur, ok := s.liveEntries[want.ID]
		if !ok || !archivedSessionEqual(cur, want) {
			return false
		}
	}
	return true
}

func (s *ArchivedSessionsState) pendingDeleteValid() bool {
	if len(s.pendingDeleteTargets) == 0 || len(s.liveEntries) == 0 {
		return false
	}
	for _, want := range s.pendingDeleteTargets {
		cur, ok := s.liveEntries[want.ID]
		if !ok || !archivedSessionEqual(cur, want) {
			return false
		}
	}
	return true
}

func matchesArchivedQuery(e ArchivedSession, q string) bool {
	if q == "" {
		return true
	}
	return strings.Contains(strings.ToLower(e.Title), q) ||
		strings.Contains(strings.ToLower(e.ProjectLabel), q) ||
		strings.Contains(strings.ToLower(e.Worktree), q) ||
		strings.Contains(strings.ToLower(e.Node), q)
}

func (s *ArchivedSessionsState) syncTree(entries []ArchivedSession) {
	q := strings.ToLower(strings.TrimSpace(s.Query))
	queryChanged := q != s.cachedQuery
	if s.tree != nil && !queryChanged && archivedEntriesEqual(entries, s.cachedEntries) {
		return
	}

	type wtGroup struct {
		key      string
		branch   string
		node     string
		sessions []ArchivedSession
	}
	type projGroup struct {
		id       string
		label    string
		wtOrder  []string
		wtByKey  map[string]*wtGroup
		sessions []ArchivedSession
	}

	var projOrder []string
	projByID := make(map[string]*projGroup)
	matchedCount := 0
	liveEntries := make(map[string]ArchivedSession, len(entries))

	for _, e := range entries {
		if e.ID == "" {
			continue
		}
		// Keep the first occurrence when callers supply duplicate session IDs.
		if _, dup := liveEntries[e.ID]; dup {
			continue
		}
		liveEntries[e.ID] = e
		if !matchesArchivedQuery(e, q) {
			continue
		}
		matchedCount++
		pid := e.ProjectID
		if pid == "" {
			pid = e.ProjectLabel
		}
		if pid == "" {
			pid = "default"
		}
		plabel := e.ProjectLabel
		if plabel == "" {
			plabel = pid
		}
		pg := projByID[pid]
		if pg == nil {
			pg = &projGroup{id: pid, label: plabel, wtByKey: make(map[string]*wtGroup)}
			projByID[pid] = pg
			projOrder = append(projOrder, pid)
		}
		if e.WorktreeID != "" || e.Worktree != "" {
			wkey := e.WorktreeID
			if wkey == "" {
				wkey = e.Worktree
			}
			wg := pg.wtByKey[wkey]
			if wg == nil {
				branch := e.Worktree
				if branch == "" {
					branch = wkey
				}
				wg = &wtGroup{key: wkey, branch: branch, node: e.Node}
				pg.wtByKey[wkey] = wg
				pg.wtOrder = append(pg.wtOrder, wkey)
			}
			wg.sessions = append(wg.sessions, e)
		} else {
			pg.sessions = append(pg.sessions, e)
		}
	}

	rowsMeta := make(map[string]archivedRowMeta, matchedCount+len(projOrder)*2)
	treeRows := make([]treetable.TreeTableRow, 0, len(projOrder))

	for _, pid := range projOrder {
		pg := projByID[pid]
		projRowID := "proj:" + pid
		projMeta := archivedRowMeta{
			kind:  archivedRowProject,
			label: pg.label,
		}
		projChildren := make([]treetable.TreeTableRow, 0, len(pg.wtOrder)+len(pg.sessions))

		for _, wkey := range pg.wtOrder {
			wg := pg.wtByKey[wkey]
			wtRowID := fmt.Sprintf("wt:%d:%s:%s", len(pid), pid, wkey)
			wtMeta := archivedRowMeta{
				kind:   archivedRowWorktree,
				label:  wg.branch,
				node:   wg.node,
				branch: wg.branch,
			}
			wtChildren := make([]treetable.TreeTableRow, 0, len(wg.sessions))
			for _, sess := range wg.sessions {
				sessRowID := "sess:" + sess.ID
				rowsMeta[sessRowID] = archivedRowMeta{
					kind:       archivedRowSession,
					label:      sess.Title,
					timeLabel:  sess.ArchivedAtLabel,
					order:      sess.ArchivedAtOrder,
					count:      1,
					sessionIDs: []string{sess.ID},
					session:    sess,
				}
				wtChildren = append(wtChildren, treetable.TreeTableRow{
					ID:       sessRowID,
					Label:    sess.Title,
					Children: []treetable.TreeTableRow{},
				})
				wtMeta.count++
				wtMeta.sessionIDs = append(wtMeta.sessionIDs, sess.ID)
				if wtMeta.timeLabel == "" || sess.ArchivedAtOrder > wtMeta.order {
					wtMeta.order = sess.ArchivedAtOrder
					wtMeta.timeLabel = sess.ArchivedAtLabel
				}
			}
			rowsMeta[wtRowID] = wtMeta
			projChildren = append(projChildren, treetable.TreeTableRow{
				ID:       wtRowID,
				Label:    wg.branch,
				Children: wtChildren,
			})
			projMeta.count += wtMeta.count
			projMeta.sessionIDs = append(projMeta.sessionIDs, wtMeta.sessionIDs...)
			if projMeta.timeLabel == "" || wtMeta.order > projMeta.order {
				projMeta.order = wtMeta.order
				projMeta.timeLabel = wtMeta.timeLabel
			}
		}

		for _, sess := range pg.sessions {
			sessRowID := "sess:" + sess.ID
			rowsMeta[sessRowID] = archivedRowMeta{
				kind:       archivedRowSession,
				label:      sess.Title,
				timeLabel:  sess.ArchivedAtLabel,
				order:      sess.ArchivedAtOrder,
				count:      1,
				sessionIDs: []string{sess.ID},
				session:    sess,
			}
			projChildren = append(projChildren, treetable.TreeTableRow{
				ID:       sessRowID,
				Label:    sess.Title,
				Children: []treetable.TreeTableRow{},
			})
			projMeta.count++
			projMeta.sessionIDs = append(projMeta.sessionIDs, sess.ID)
			if projMeta.timeLabel == "" || sess.ArchivedAtOrder > projMeta.order {
				projMeta.order = sess.ArchivedAtOrder
				projMeta.timeLabel = sess.ArchivedAtLabel
			}
		}

		rowsMeta[projRowID] = projMeta
		treeRows = append(treeRows, treetable.TreeTableRow{
			ID:       projRowID,
			Label:    pg.label,
			Children: projChildren,
		})
	}

	if s.tree == nil {
		st, err := treetable.NewTreeTableState(treeRows)
		if err != nil {
			return
		}
		st.Sort = ui.SortOrder{Column: "archivedAt", Descending: true}
		st.ExpandLoaded()
		s.tree = st
		s.expandedOnce = true
	} else {
		if err := s.tree.ReplaceRows(treeRows); err != nil {
			return
		}
		if !s.expandedOnce || queryChanged {
			s.tree.ExpandLoaded()
			s.expandedOnce = true
		} else {
			for rowID, meta := range rowsMeta {
				if meta.kind == archivedRowSession {
					continue
				}
				if _, existed := s.rows[rowID]; !existed {
					s.tree.SetExpanded(rowID, true)
				}
			}
		}
	}

	// Publish metadata and caches only after s.tree accepts treeRows so cache
	// and presentation never diverge on invalid updates.
	s.rows = rowsMeta
	s.liveEntries = liveEntries
	s.visibleLeaves = matchedCount
	s.cachedQuery = q
	s.cachedEntries = slices.Clone(entries)

	for id := range s.deleteHolds {
		if _, ok := liveEntries[id]; !ok {
			delete(s.deleteHolds, id)
		}
	}
	for rowID, st := range s.restoreUndos {
		if _, ok := rowsMeta[rowID]; !ok {
			if st != nil {
				st.Close()
			}
			delete(s.restoreUndos, rowID)
			delete(s.restoreTargets, rowID)
			continue
		}
		if st != nil && st.Phase() == button.UndoPending {
			if target, ok := s.restoreTargets[rowID]; !ok || !s.matchesRestoreTarget(rowID, target) {
				st.Reset()
				delete(s.restoreTargets, rowID)
			}
		} else {
			delete(s.restoreTargets, rowID)
		}
	}
	if len(liveEntries) == 0 && s.BatchMode {
		s.BatchMode = false
		s.tree.SetAllChecked(false)
	}
}

func (s *ArchivedSessionsState) checkedSessionIDs() []string {
	if s == nil || s.tree == nil {
		return nil
	}
	leaves := s.tree.CheckedLeafIDs()
	out := make([]string, 0, len(leaves))
	for _, leafID := range leaves {
		if id, ok := strings.CutPrefix(leafID, "sess:"); ok && id != "" {
			out = append(out, id)
		}
	}
	return out
}

// ArchivedSessionsView composes a full-height archived-sessions management view
// strictly from mila-ui components (treetable.CollectionView, button.UndoButton,
// button.IconButton, button.HoldButton, selectionbar.Bar, and surface.AlertDialog).
// Key before calling; call state.Close() when discarding state. Passing a nil
// state or a closed state returns an empty element.
func ArchivedSessionsView(c *ui.Context, s *ArchivedSessionsState, entries []ArchivedSession, o ArchivedSessionsOptions) ui.Element {
	if s == nil || s.closed {
		return ui.Element{}
	}
	tok := theme.TokensOf(c)
	s.syncTree(entries)
	if s.BatchMode && len(s.restoreTargets) > 0 {
		clear(s.restoreTargets)
	}

	liveCount := len(s.liveEntries)
	title := o.Title
	if title == "" {
		title = i18n.Text(c, "archivedSessionsTitle", nil)
	}
	subtitle := ""
	if liveCount > 0 {
		subtitle = i18n.Text(c, "archivedSessionsCount", map[string]any{"count": liveCount})
	}
	holdDuration := o.DeleteHold
	if holdDuration <= 0 {
		holdDuration = DefaultSessionDeleteHoldDuration
	}

	columns := []ui.TableColumn{
		{ID: "name", Title: i18n.Text(c, "archivedSessionsColName", nil), MinWidth: 220, Sortable: true},
		{ID: "archivedAt", Title: i18n.Text(c, "archivedSessionsColArchivedAt", nil), Width: 136, Align: ui.End, Sortable: true},
		{ID: "actions", Title: i18n.Text(c, "archivedSessionsColActions", nil), Width: 96, Align: ui.End},
	}

	var bulkActions []selectionbar.Action
	if o.OnRestore != nil {
		bulkActions = append(bulkActions, selectionbar.Action{
			ID:       "restore",
			Label:    i18n.Text(c, "archivedSessionsRestore", nil),
			Icon:     icons.RotateCcw(),
			Disabled: o.Disabled,
			OnClick: func() {
				if o.Disabled || o.OnRestore == nil {
					return
				}
				ids := s.checkedSessionIDs()
				if len(ids) == 0 {
					return
				}
				s.tree.SetAllChecked(false)
				o.OnRestore(ids)
			},
		})
	}
	if o.OnDelete != nil {
		bulkActions = append(bulkActions, selectionbar.Action{
			ID:          "delete",
			Label:       i18n.Text(c, "archivedSessionsDeletePermanent", nil),
			Icon:        icons.Trash2(),
			Destructive: true,
			Disabled:    o.Disabled,
			OnClick: func() {
				if o.Disabled || o.OnDelete == nil {
					return
				}
				targets := s.snapshotSessionIDs(s.checkedSessionIDs())
				if len(targets) == 0 {
					return
				}
				s.pendingDeleteTargets = targets
				s.confirmDeleteOpen = true
			},
		})
	}

	var headerActions func()
	if o.OnClose != nil {
		closeLabel := i18n.Text(c, "archivedSessionsClose", nil)
		headerActions = func() {
			c.Key("archived-close")
			button.IconButton(c, closeLabel, icons.X(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				Disabled:     o.Disabled,
				ReduceMotion: o.ReduceMotion,
			}).Tooltip(closeLabel).OnClick(o.OnClose)
		}
	}

	empty := s.visibleLeaves == 0
	emptyTitle := i18n.Text(c, "archivedSessionsEmptyTitle", nil)
	emptyDetail := i18n.Text(c, "archivedSessionsEmptyDetail", nil)
	emptyActionLabel := ""
	var onEmptyAction func()
	if empty && liveCount > 0 && strings.TrimSpace(s.Query) != "" {
		emptyTitle = i18n.Text(c, "archivedSessionsNoMatchTitle", nil)
		emptyDetail = i18n.Text(c, "archivedSessionsNoMatchDetail", nil)
		emptyActionLabel = i18n.Text(c, "inputSearchClear", nil)
		onEmptyAction = func() { s.Query = "" }
	}

	restoreLabel := i18n.Text(c, "archivedSessionsRestore", nil)
	restoreGroupLabel := i18n.Text(c, "archivedSessionsRestoreGroup", nil)
	restoreUndoLabel := i18n.Text(c, "archivedSessionsRestoreUndo", nil)
	restoredLabel := i18n.Text(c, "archivedSessionsRestored", nil)
	deleteHoldLabel := i18n.Text(c, "archivedSessionsDeleteHold", nil)
	deletedLabel := i18n.Text(c, "archivedSessionsDeleted", nil)

	maxWidth := o.MaxWidth
	if maxWidth == 0 {
		maxWidth = defaultArchivedMaxWidth
	} else if maxWidth < 0 {
		maxWidth = 0
	}

	view := treetable.CollectionView(c, s.tree, columns, func(id string, col int) {
		meta, ok := s.rows[id]
		if !ok {
			return
		}
		switch col {
		case 0:
			renderArchivedNameCell(c, tok, meta)
		case 1:
			timeCol := tok.Text.Muted
			if meta.kind != archivedRowSession {
				timeCol = tok.Text.Tertiary
			}
			ui.Text(c, meta.timeLabel).
				FontSize(tok.Typography.Caption).FontFeatures("tnum").
				TextColor(timeCol).SingleLine()
		case 2:
			if s.BatchMode {
				return
			}
			renderArchivedActionsCell(c, s, id, meta, o, holdDuration, restoreLabel, restoreGroupLabel, restoreUndoLabel, restoredLabel, deleteHoldLabel, deletedLabel)
		}
	}, treetable.CollectionOptions{
		Title:             title,
		Subtitle:          subtitle,
		MaxWidth:          maxWidth,
		Query:             &s.Query,
		SearchPlaceholder: i18n.Text(c, "archivedSessionsSearchPlaceholder", nil),
		SearchLabel:       i18n.Text(c, "archivedSessionsSearchPlaceholder", nil),
		BatchMode:         &s.BatchMode,
		BatchDisabled:     liveCount == 0,
		HeaderActions:     headerActions,
		Tree: treetable.Options{
			Label:        title,
			Disabled:     o.Disabled,
			ReduceMotion: o.ReduceMotion,
			Compare: func(col, a, b string) int {
				ma, mb := s.rows[a], s.rows[b]
				switch col {
				case "archivedAt":
					switch {
					case ma.order < mb.order:
						return -1
					case ma.order > mb.order:
						return 1
					}
				}
				return strings.Compare(strings.ToLower(ma.label), strings.ToLower(mb.label))
			},
		},
		TotalLeaves:      liveCount,
		BulkNoun:         i18n.Text(c, "archivedSessionsNoun", nil),
		BulkNounPlural:   i18n.Text(c, "archivedSessionsNounPlural", nil),
		BulkActions:      bulkActions,
		Empty:            empty,
		EmptyIcon:        icons.Archive(),
		EmptyTitle:       emptyTitle,
		EmptyDetail:      emptyDetail,
		EmptyActionLabel: emptyActionLabel,
		OnEmptyAction:    onEmptyAction,
	})

	// Bulk permanent delete confirmation dialog (native AlertDialog with safe
	// Cancel AutoFocus). Automatically closes and releases its target snapshot
	// if disabled, if batch mode exits, or if any pending target changes or
	// disappears in entries.
	effectiveDisabled := o.Disabled || view.IsDisabled()
	if !s.confirmDeleteOpen || effectiveDisabled || o.OnDelete == nil || !s.BatchMode || !s.pendingDeleteValid() {
		s.confirmDeleteOpen = false
		s.pendingDeleteTargets = nil
	}
	if s.confirmDeleteOpen {
		count := len(s.pendingDeleteTargets)
		c.Key("archived-bulk-delete-dialog")
		surface.AlertDialog(c, &s.confirmDeleteOpen, surface.DialogOptions{
			Title:       i18n.Text(c, "archivedSessionsBulkDeleteTitle", map[string]any{"count": count}),
			Description: i18n.Text(c, "archivedSessionsBulkDeleteDesc", nil),
			Icon:        icons.Trash2(),
		}, nil, func() {
			c.Key("cancel-delete")
			button.Button(c, i18n.Text(c, "archivedSessionsCancel", nil), button.Options{
				Style: button.Style{
					Variant:      button.Neutral,
					Size:         button.Small,
					ReduceMotion: o.ReduceMotion,
				},
			}).AutoFocus().OnClick(func() {
				s.confirmDeleteOpen = false
				s.pendingDeleteTargets = nil
			})

			c.Key("confirm-delete")
			button.Button(c, i18n.Text(c, "archivedSessionsDeleteConfirm", map[string]any{"count": count}), button.Options{
				Icon: icons.Trash2(),
				Style: button.Style{
					Variant:      button.Danger,
					Size:         button.Small,
					Disabled:     effectiveDisabled,
					ReduceMotion: o.ReduceMotion,
				},
			}).OnClick(func() {
				if effectiveDisabled || o.OnDelete == nil || !s.pendingDeleteValid() {
					s.confirmDeleteOpen = false
					s.pendingDeleteTargets = nil
					return
				}
				confirmIDs := make([]string, len(s.pendingDeleteTargets))
				for i, rec := range s.pendingDeleteTargets {
					confirmIDs[i] = rec.ID
				}
				s.confirmDeleteOpen = false
				s.pendingDeleteTargets = nil
				if s.tree != nil {
					s.tree.SetAllChecked(false)
				}
				o.OnDelete(confirmIDs)
			})
		}, nil)
	}

	return view
}

func renderArchivedNameCell(c *ui.Context, tok theme.Tokens, meta archivedRowMeta) {
	ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
		switch meta.kind {
		case archivedRowProject:
			ui.Icon(c, icons.Folder()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(tok.Text.Secondary).AccessHidden(true)
			ui.Text(c, meta.label).FontSize(tok.Typography.Label).FontWeight(600).
				TextColor(tok.Text.Primary).SingleLine().Ellipsis("…")
			ui.Text(c, fmt.Sprintf("%d", meta.count)).
				FontSize(tok.Typography.Micro).FontFeatures("tnum").
				TextColor(tok.Text.Muted).SingleLine().Shrink(0)
		case archivedRowWorktree:
			ui.Icon(c, icons.GitBranch()).Size(13, 13).Shrink(0).TextColor(tok.Text.Muted).AccessHidden(true)
			if meta.node != "" {
				ui.Box(c).Padding(1, 5).Radius(tok.Radius.Small).Background(tok.Surface.Subtle).Shrink(0).Children(func() {
					ui.Text(c, meta.node).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).
						TextColor(tok.Text.Muted).SingleLine()
				})
			}
			ui.Text(c, meta.branch).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).FontWeight(500).
				TextColor(tok.Text.Secondary).SingleLine().Ellipsis("…")
			ui.Text(c, fmt.Sprintf("%d", meta.count)).
				FontSize(tok.Typography.Micro).FontFeatures("tnum").
				TextColor(tok.Text.Tertiary).SingleLine().Shrink(0)
		case archivedRowSession:
			icon := meta.session.ProviderIcon
			if icon == nil {
				icon = icons.MessageSquare()
			}
			ui.Icon(c, icon).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(tok.Text.Secondary).AccessHidden(true)
			ui.Text(c, meta.label).Grow(1).MinWidth(0).
				FontSize(tok.Typography.Label).FontWeight(500).
				TextColor(tok.Text.Primary).SingleLine().Ellipsis("…")
		}
	})
}

func renderArchivedRestoreUndo(
	c *ui.Context,
	s *ArchivedSessionsState,
	rowID, key, primaryLabel string,
	meta archivedRowMeta,
	o ArchivedSessionsOptions,
	restoreUndoLabel, restoredLabel string,
) {
	st := s.restoreUndoState(rowID)
	if st.Phase() == button.UndoPending {
		if target, ok := s.restoreTargets[rowID]; !ok || !s.matchesRestoreTarget(rowID, target) {
			st.Reset()
			delete(s.restoreTargets, rowID)
		}
	}
	c.Key(key)
	button.UndoButton(c, st, primaryLabel, button.UndoButtonOptions{
		Icon:         icons.RotateCcw(),
		Duration:     o.RestoreUndo,
		UndoLabel:    restoreUndoLabel + " · " + meta.label,
		SuccessLabel: restoredLabel + " · " + meta.label,
		Style: button.Style{
			Variant:      button.Quiet,
			Size:         button.Small,
			IconOnly:     true,
			Disabled:     o.Disabled,
			ReduceMotion: o.ReduceMotion,
		},
		OnCommit: func(ticket uint64) {
			if o.Disabled || o.OnRestore == nil {
				st.Reset()
				delete(s.restoreTargets, rowID)
				return
			}
			target := s.restoreTargets[rowID]
			if !s.matchesRestoreTarget(rowID, target) {
				st.Reset()
				delete(s.restoreTargets, rowID)
				return
			}
			if st.Complete(ticket, nil) {
				ids := make([]string, len(target))
				for i, rec := range target {
					ids[i] = rec.ID
				}
				delete(s.restoreTargets, rowID)
				o.OnRestore(ids)
			}
		},
	})
	switch st.Phase() {
	case button.UndoPending:
		if _, ok := s.restoreTargets[rowID]; !ok {
			if snap := s.snapshotSessionIDs(meta.sessionIDs); len(snap) > 0 {
				if s.restoreTargets == nil {
					s.restoreTargets = make(map[string][]ArchivedSession)
				}
				s.restoreTargets[rowID] = snap
			}
		}
	case button.UndoIdle, button.UndoFailed:
		delete(s.restoreTargets, rowID)
	}
}

func renderArchivedActionsCell(
	c *ui.Context,
	s *ArchivedSessionsState,
	rowID string,
	meta archivedRowMeta,
	o ArchivedSessionsOptions,
	holdDuration time.Duration,
	restoreLabel, restoreGroupLabel, restoreUndoLabel, restoredLabel, deleteHoldLabel, deletedLabel string,
) {
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
		switch meta.kind {
		case archivedRowProject, archivedRowWorktree:
			if o.OnRestore != nil && len(meta.sessionIDs) > 0 {
				renderArchivedRestoreUndo(c, s, rowID, "restore-group", restoreGroupLabel, meta, o, restoreUndoLabel, restoredLabel)
				if o.OnDelete != nil {
					c.Key("delete-spacer")
					ui.Box(c).Size(theme.ControlHeightSmall, theme.ControlHeightSmall).Shrink(0).AccessHidden(true)
				}
			}
		case archivedRowSession:
			sessID := meta.session.ID
			if o.OnRestore != nil {
				renderArchivedRestoreUndo(c, s, rowID, "restore-session", restoreLabel, meta, o, restoreUndoLabel, restoredLabel)
			}
			if o.OnDelete != nil {
				flag := s.deleteHoldFlag(sessID)
				c.Key("delete-session")
				button.HoldButton(c, flag, deleteHoldLabel, button.HoldButtonOptions{
					Icon:           icons.Trash2(),
					Duration:       holdDuration,
					ConfirmedLabel: deletedLabel,
					Style: button.Style{
						Variant:      button.Danger,
						Size:         button.Small,
						IconOnly:     true,
						Disabled:     o.Disabled,
						ReduceMotion: o.ReduceMotion,
					},
					OnConfirm: func() {
						*flag = false
						if !o.Disabled && o.OnDelete != nil {
							o.OnDelete([]string{sessID})
						}
					},
				})
			}
		}
	})
}
