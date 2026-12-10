package sidebar

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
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
	rows                 map[string]sidebarcore.ArchivedRowMeta
	liveIndices          map[string]int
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

func archivedRecordOf(e ArchivedSession) sidebarcore.ArchivedRecord {
	return sidebarcore.ArchivedRecord{
		ID:              e.ID,
		Title:           e.Title,
		ProjectID:       e.ProjectID,
		ProjectLabel:    e.ProjectLabel,
		WorktreeID:      e.WorktreeID,
		Worktree:        e.Worktree,
		Node:            e.Node,
		ArchivedAtLabel: e.ArchivedAtLabel,
		ArchivedAtOrder: e.ArchivedAtOrder,
	}
}

func archivedEntriesEqual(a, b []ArchivedSession) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ProviderIcon != b[i].ProviderIcon || !sidebarcore.ArchivedRecordEqual(archivedRecordOf(a[i]), archivedRecordOf(b[i])) {
			return false
		}
	}
	return true
}

func archivedTreeTableRows(nodes []sidebarcore.ArchivedTreeNode) []treetable.TreeTableRow {
	rows := make([]treetable.TreeTableRow, len(nodes))
	for i, n := range nodes {
		var children []treetable.TreeTableRow
		if n.Children != nil {
			children = archivedTreeTableRows(n.Children)
		}
		rows[i] = treetable.TreeTableRow{
			ID:       n.ID,
			Label:    n.Label,
			Children: children,
		}
	}
	return rows
}

func (s *ArchivedSessionsState) liveEntry(id string) (ArchivedSession, bool) {
	if s == nil || id == "" {
		return ArchivedSession{}, false
	}
	idx, ok := s.liveIndices[id]
	if !ok || idx < 0 || idx >= len(s.cachedEntries) {
		return ArchivedSession{}, false
	}
	return s.cachedEntries[idx], true
}

func (s *ArchivedSessionsState) snapshotSessionIDs(ids []string) []ArchivedSession {
	indices := sidebarcore.ResolveArchivedIndices(s.liveIndices, ids)
	if len(indices) == 0 {
		return nil
	}
	out := make([]ArchivedSession, len(indices))
	for i, idx := range indices {
		if idx < 0 || idx >= len(s.cachedEntries) {
			return nil
		}
		out[i] = s.cachedEntries[idx]
	}
	return out
}

func (s *ArchivedSessionsState) matchesRestoreTarget(rowID string, target []ArchivedSession) bool {
	if !sidebarcore.MatchesArchivedRowOrder(s.rows, s.liveIndices, rowID, len(target), func(i int) string {
		return target[i].ID
	}) {
		return false
	}
	for _, want := range target {
		cur, ok := s.liveEntry(want.ID)
		if !ok || cur != want {
			return false
		}
	}
	return true
}

func (s *ArchivedSessionsState) pendingDeleteValid() bool {
	if len(s.pendingDeleteTargets) == 0 {
		return false
	}
	for _, want := range s.pendingDeleteTargets {
		cur, ok := s.liveEntry(want.ID)
		if !ok || cur != want {
			return false
		}
	}
	return true
}

func (s *ArchivedSessionsState) syncTree(entries []ArchivedSession) {
	q := sidebarcore.NormalizeQuery(s.Query)
	queryChanged := q != s.cachedQuery
	if s.tree != nil && !queryChanged && archivedEntriesEqual(entries, s.cachedEntries) {
		return
	}

	proj := sidebarcore.BuildArchivedProjection(len(entries), func(i int) sidebarcore.ArchivedRecord {
		return archivedRecordOf(entries[i])
	}, s.Query)
	treeRows := archivedTreeTableRows(proj.Nodes)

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
			for _, rowID := range sidebarcore.NewArchivedBranchRowIDs(s.rows, proj.Rows, nil) {
				s.tree.SetExpanded(rowID, true)
			}
		}
	}

	// Publish metadata and caches only after s.tree accepts treeRows so cache
	// and presentation never diverge on invalid updates.
	s.rows = proj.Rows
	s.liveIndices = proj.LiveIndices
	s.visibleLeaves = proj.VisibleLeaves
	s.cachedQuery = proj.Query
	s.cachedEntries = slices.Clone(entries)

	for id := range s.deleteHolds {
		if _, ok := s.liveIndices[id]; !ok {
			delete(s.deleteHolds, id)
		}
	}
	for rowID, st := range s.restoreUndos {
		if _, ok := s.rows[rowID]; !ok {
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
	if len(s.liveIndices) == 0 && s.BatchMode {
		s.BatchMode = false
		s.tree.SetAllChecked(false)
	}
}

func (s *ArchivedSessionsState) checkedSessionIDs() []string {
	if s == nil || s.tree == nil {
		return nil
	}
	return sidebarcore.CheckedArchivedSessionIDs(s.tree.CheckedLeafIDs())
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

	liveCount := len(s.liveIndices)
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
			var icon *ui.SVG
			if meta.EntryIndex >= 0 && meta.EntryIndex < len(s.cachedEntries) {
				icon = s.cachedEntries[meta.EntryIndex].ProviderIcon
			}
			renderArchivedNameCell(c, tok, meta, icon)
		case 1:
			timeCol := tok.Text.Muted
			if meta.Kind != sidebarcore.ArchivedRowSession {
				timeCol = tok.Text.Tertiary
			}
			ui.Text(c, meta.TimeLabel).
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
				return sidebarcore.CompareArchivedRows(s.rows, col, a, b)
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

func renderArchivedNameCell(c *ui.Context, tok theme.Tokens, meta sidebarcore.ArchivedRowMeta, providerIcon *ui.SVG) {
	ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
		switch meta.Kind {
		case sidebarcore.ArchivedRowProject:
			ui.Icon(c, icons.Folder()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(tok.Text.Secondary).AccessHidden(true)
			ui.Text(c, meta.Label).FontSize(tok.Typography.Label).FontWeight(600).
				TextColor(tok.Text.Primary).SingleLine().Ellipsis("…")
			ui.Text(c, fmt.Sprintf("%d", meta.Count)).
				FontSize(tok.Typography.Micro).FontFeatures("tnum").
				TextColor(tok.Text.Muted).SingleLine().Shrink(0)
		case sidebarcore.ArchivedRowWorktree:
			ui.Icon(c, icons.GitBranch()).Size(13, 13).Shrink(0).TextColor(tok.Text.Muted).AccessHidden(true)
			if meta.Node != "" {
				ui.Box(c).Padding(1, 5).Radius(tok.Radius.Small).Background(tok.Surface.Subtle).Shrink(0).Children(func() {
					ui.Text(c, meta.Node).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).
						TextColor(tok.Text.Muted).SingleLine()
				})
			}
			ui.Text(c, meta.Branch).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).FontWeight(500).
				TextColor(tok.Text.Secondary).SingleLine().Ellipsis("…")
			ui.Text(c, fmt.Sprintf("%d", meta.Count)).
				FontSize(tok.Typography.Micro).FontFeatures("tnum").
				TextColor(tok.Text.Tertiary).SingleLine().Shrink(0)
		case sidebarcore.ArchivedRowSession:
			icon := providerIcon
			if icon == nil {
				icon = icons.MessageSquare()
			}
			ui.Icon(c, icon).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(tok.Text.Secondary).AccessHidden(true)
			ui.Text(c, meta.Label).Grow(1).MinWidth(0).
				FontSize(tok.Typography.Label).FontWeight(500).
				TextColor(tok.Text.Primary).SingleLine().Ellipsis("…")
		}
	})
}

func renderArchivedRestoreUndo(
	c *ui.Context,
	s *ArchivedSessionsState,
	rowID, key, primaryLabel string,
	meta sidebarcore.ArchivedRowMeta,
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
		UndoLabel:    restoreUndoLabel + " · " + meta.Label,
		SuccessLabel: restoredLabel + " · " + meta.Label,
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
			if snap := s.snapshotSessionIDs(meta.SessionIDs); len(snap) > 0 {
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
	meta sidebarcore.ArchivedRowMeta,
	o ArchivedSessionsOptions,
	holdDuration time.Duration,
	restoreLabel, restoreGroupLabel, restoreUndoLabel, restoredLabel, deleteHoldLabel, deletedLabel string,
) {
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
		switch meta.Kind {
		case sidebarcore.ArchivedRowProject, sidebarcore.ArchivedRowWorktree:
			if o.OnRestore != nil && len(meta.SessionIDs) > 0 {
				renderArchivedRestoreUndo(c, s, rowID, "restore-group", restoreGroupLabel, meta, o, restoreUndoLabel, restoredLabel)
				if o.OnDelete != nil {
					c.Key("delete-spacer")
					ui.Box(c).Size(theme.ControlHeightSmall, theme.ControlHeightSmall).Shrink(0).AccessHidden(true)
				}
			}
		case sidebarcore.ArchivedRowSession:
			sessID := meta.Record.ID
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
