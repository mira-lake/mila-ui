package sidebar

import (
	"math"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	// SourceID identifies the owner of delayed callbacks across data changes.
	SourceID string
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
	deleteHolds          map[string]*ui.Signal[bool]
	revision             *ui.Signal[struct{}]
	confirmDeleteOpen    *ui.Signal[bool]
	pendingDeleteTargets []ArchivedSession

	cachedQuery   string
	cachedEntries []ArchivedSession
	visibleLeaves int
	expandedOnce  bool
}

// Invalidate publishes programmatic edits to Query and BatchMode.
func (s *ArchivedSessionsState) Invalidate() {
	if s != nil && s.revision != nil {
		s.revision.Notify()
	}
}

// Close releases retained TreeTable resources and clears transient confirmation
// state.
func (s *ArchivedSessionsState) Close() {
	if s == nil || s.closed {
		return
	}
	s.DismissTransient()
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
	if s.confirmDeleteOpen != nil {
		s.confirmDeleteOpen.Set(false)
	}
	s.pendingDeleteTargets = nil
	for _, st := range s.restoreUndos {
		if st != nil && readers.UntrackValue(st.Phase) == button.UndoPending {
			st.Reset()
		}
	}
	clear(s.restoreTargets)
}

func (s *ArchivedSessionsState) deleteHoldFlag(sessionID string) *ui.Signal[bool] {
	if s.deleteHolds == nil {
		s.deleteHolds = make(map[string]*ui.Signal[bool])
	}
	flag := s.deleteHolds[sessionID]
	if flag == nil {
		flag = ui.NewSignal(false).OwnedWrite()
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
		st.SetSort(ui.SortOrder{Column: "archivedAt", Descending: true})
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
		if st != nil && readers.UntrackValue(st.Phase) == button.UndoPending {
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
// Call state.Close() when discarding state. Passing a nil
// state or a closed state returns an empty element.
func ArchivedSessionsView(s *ArchivedSessionsState, entries []ArchivedSession, o ArchivedSessionsOptions) ui.Element {
	return ArchivedSessionsViewFunc(s, func() ([]ArchivedSession, ArchivedSessionsOptions) { return entries, o })
}

type archiveSource struct {
	entries []ArchivedSession
	o       ArchivedSessionsOptions
}

type archiveView struct {
	state    *ArchivedSessionsState
	src      *ui.Memo[*archiveSource]
	batch    *ui.Signal[bool]
	query    *ui.Signal[string]
	changed  *ui.Signal[struct{}]
	open     *ui.Signal[bool]
	blocked  func() bool
	sourceID string
}

// ArchivedSessionsViewFunc tracks the host collection and options. Change
// SourceID when moving to a different owner, even if session IDs coincide.
// A nil state, a closed state, or a nil source returns an empty element.
func ArchivedSessionsViewFunc(s *ArchivedSessionsState, source func() ([]ArchivedSession, ArchivedSessionsOptions)) ui.Element {
	if s == nil || s.closed || source == nil {
		return ui.Element{}
	}
	if s.revision == nil {
		s.revision = ui.NewSignal(struct{}{}).OwnedWrite()
	}
	src := ui.NewMemo(func() *archiveSource { s.revision.Get(); entries, o := source(); return &archiveSource{entries, o} })
	root := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0))
	probe := paintutil.DisabledProbe(root)
	blocked := func() bool { return !probe.Valid() || paintutil.DisabledNow(root, probe) }
	root.Children(func() {
		ui.DynamicOn(func() string { return src.Get().o.SourceID }, func(id string) {
			v := &archiveView{state: s, src: src, sourceID: id, blocked: blocked, batch: ui.NewSignal(s.BatchMode).OwnedWrite(), query: ui.NewSignal(s.Query).OwnedWrite(), changed: ui.NewSignal(struct{}{}).OwnedWrite(), open: ui.NewSignal(false).OwnedWrite()}
			s.confirmDeleteOpen = v.open
			ui.OnCleanup(func() {
				if s.confirmDeleteOpen == v.open {
					s.DismissTransient()
					s.confirmDeleteOpen = nil
				}
			})
			v.mount()
		})
	})
	return root
}

func (v *archiveView) disabled() bool { return v.src.Get().o.Disabled }
func (v *archiveView) unavailable() bool {
	s := v.state
	if s.closed || v.open != s.confirmDeleteOpen || v.blocked() {
		return true
	}
	src := v.src.Peek()
	return src.o.Disabled || src.o.SourceID != v.sourceID || !archivedEntriesEqual(src.entries, s.cachedEntries)
}

func (v *archiveView) mount() {
	s := v.state
	ui.Watch(v.src.Get, func(src, _ *archiveSource) {
		if s.closed || src.o.SourceID != v.sourceID {
			return
		}
		v.query.Set(s.Query)
		v.batch.Set(s.BatchMode)
		s.syncTree(src.entries)
		v.batch.Set(s.BatchMode)
		if src.o.Disabled || !s.BatchMode || src.o.OnDelete == nil || !s.pendingDeleteValid() {
			v.open.Set(false)
			s.pendingDeleteTargets = nil
		}
		v.changed.Notify()
	})
	ui.Watch(v.query.Get, func(q, _ string) {
		if s.closed || q == s.Query {
			return
		}
		s.Query = q
		s.syncTree(v.src.Peek().entries)
		v.changed.Notify()
	})
	ui.Watch(v.batch.Get, func(b, _ bool) {
		if s.closed {
			return
		}
		s.BatchMode = b
		if b {
			clear(s.restoreTargets)
		} else {
			v.open.Set(false)
			s.pendingDeleteTargets = nil
		}
	})
	ui.Watch(v.open.Get, func(b, _ bool) {
		if !b {
			s.pendingDeleteTargets = nil
		}
	})
	if s.tree == nil {
		return
	}
	title := func() string {
		if t := v.src.Get().o.Title; t != "" {
			return t
		}
		return i18n.Text("archivedSessionsTitle", nil)
	}
	live := func() int { v.changed.Get(); return len(s.liveIndices) }
	noMatch := func() bool { return live() > 0 && strings.TrimSpace(v.query.Get()) != "" }
	columns := func() []ui.TableColumn {
		return []ui.TableColumn{
			{ID: "name", Title: i18n.Text("archivedSessionsColName", nil), MinWidth: 220, Sortable: true},
			{ID: "archivedAt", Title: i18n.Text("archivedSessionsColArchivedAt", nil), Width: 136, Align: style.End, Sortable: true},
			{ID: "actions", Title: i18n.Text("archivedSessionsColActions", nil), Width: 96, Align: style.End},
		}
	}
	reduce := func() bool { return v.src.Get().o.ReduceMotion }
	disFn := func() bool { return v.disabled() }
	theme.WithReducedMotion(readers.Func[bool](reduce), func() {
		ui.DynamicOn(func() uint32 {
			m := v.src.Get().o.MaxWidth
			if m == 0 {
				return math.Float32bits(defaultArchivedMaxWidth)
			}
			return math.Float32bits(max(0, m))
		}, func(bits uint32) {
			treetable.CollectionView(s.tree, columns, v.cell, treetable.CollectionOptions{
				Title: title, Subtitle: func() string {
					if n := live(); n > 0 {
						return i18n.Text("archivedSessionsCount", map[string]any{"count": n})
					}
					return ""
				},
				MaxWidth:          math.Float32frombits(bits),
				Query:             v.query,
				SearchPlaceholder: localized("archivedSessionsSearchPlaceholder"),
				SearchLabel:       localized("archivedSessionsSearchPlaceholder"),
				BatchMode:         v.batch,
				BatchDisabled:     func() bool { return live() == 0 },
				HeaderActions: func() {
					ui.Show(func() bool { return v.src.Get().o.OnClose != nil }, func() {
						label := localized("archivedSessionsClose")
						button.IconButton(label, icons.X(), button.Style{Variant: button.Quiet, Size: button.Small}).Disabled(disFn).Tooltip(label).OnClick(func() {
							if fn := v.src.Peek().o.OnClose; fn != nil && !v.unavailable() {
								fn()
							}
						})
					})
				},
				Tree: treetable.Options{
					RetainCells: true,
					Label:       title,
					Compare:     func(col, a, b string) int { return sidebarcore.CompareArchivedRows(s.rows, col, a, b) },
				},
				TotalLeaves: live, BulkNoun: localized("archivedSessionsNoun"), BulkNounPlural: localized("archivedSessionsNounPlural"), BulkActions: func() []selectionbar.Action { return v.bulkActions() },
				Empty: func() bool { v.changed.Get(); return s.visibleLeaves == 0 }, EmptyIcon: func() *ui.SVG { return icons.Archive() },
				EmptyTitle: func() string {
					if noMatch() {
						return i18n.Text("archivedSessionsNoMatchTitle", nil)
					}
					return i18n.Text("archivedSessionsEmptyTitle", nil)
				},
				EmptyDetail: func() string {
					if noMatch() {
						return i18n.Text("archivedSessionsNoMatchDetail", nil)
					}
					return i18n.Text("archivedSessionsEmptyDetail", nil)
				},
				EmptyActionLabel: func() string {
					if noMatch() {
						return i18n.Text("inputSearchClear", nil)
					}
					return ""
				}, OnEmptyAction: func() { v.query.Set("") },
			}).Disabled(disFn)
		})
	}).Style(style.Width(style.Fill), style.Grow(1), style.MinWidth(0), style.MinHeight(0))
	count := func(key string) func() string {
		return func() string {
			v.open.Get()
			return i18n.Text(key, map[string]any{"count": len(s.pendingDeleteTargets)})
		}
	}
	paintutil.InertOwner().Disabled(disFn).Children(func() {
		surface.AlertDialog(v.open, surface.DialogOptions{Title: count("archivedSessionsBulkDeleteTitle"), Description: localized("archivedSessionsBulkDeleteDesc"), Icon: icons.Trash2()}, nil, func() {
			button.Button(localized("archivedSessionsCancel"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).AutoFocus().OnClick(func() { v.open.Set(false) })
			button.Button(count("archivedSessionsDeleteConfirm"), button.Options{Icon: icons.Trash2, Style: button.Style{Variant: button.Danger, Size: button.Small}}).Disabled(disFn).OnClick(func() {
				fn := v.src.Peek().o.OnDelete
				if !v.open.Peek() || !v.batch.Peek() || v.unavailable() || fn == nil || !s.pendingDeleteValid() {
					v.open.Set(false)
					return
				}
				ids := archivedIDs(s.pendingDeleteTargets)
				v.open.Set(false)
				s.tree.SetAllChecked(false)
				fn(ids)
			})
		}, nil)
	})
}

func archivedIDs(targets []ArchivedSession) []string {
	ids := make([]string, len(targets))
	for i, t := range targets {
		ids[i] = t.ID
	}
	return ids
}

func (v *archiveView) bulkActions() []selectionbar.Action {
	o := v.src.Get().o
	s := v.state
	var actions []selectionbar.Action
	if o.OnRestore != nil {
		actions = append(actions, selectionbar.Action{ID: "restore", Label: i18n.Text("archivedSessionsRestore", nil), Icon: icons.RotateCcw(), Disabled: o.Disabled, OnClick: func() {
			fn := v.src.Peek().o.OnRestore
			if v.unavailable() || !v.batch.Peek() || fn == nil {
				return
			}
			if ids := s.checkedSessionIDs(); len(ids) > 0 {
				s.tree.SetAllChecked(false)
				fn(ids)
			}
		}})
	}
	if o.OnDelete != nil {
		actions = append(actions, selectionbar.Action{ID: "delete", Label: i18n.Text("archivedSessionsDeletePermanent", nil), Icon: icons.Trash2(), Destructive: true, Disabled: o.Disabled, OnClick: func() {
			if v.unavailable() || !v.batch.Peek() || v.src.Peek().o.OnDelete == nil {
				return
			}
			if target := s.snapshotSessionIDs(s.checkedSessionIDs()); len(target) > 0 {
				s.pendingDeleteTargets = target
				v.open.Set(true)
			}
		}})
	}
	return actions
}

func (v *archiveView) cell(id string, col int) {
	s := v.state
	tok := theme.TokensOf()
	switch col {
	case 0:
		ui.Dynamic(func() {
			v.changed.Get()
			meta, ok := s.rows[id]
			if !ok {
				return
			}
			var icon *ui.SVG
			if meta.EntryIndex >= 0 && meta.EntryIndex < len(s.cachedEntries) {
				icon = s.cachedEntries[meta.EntryIndex].ProviderIcon
			}
			renderArchivedNameCell(*tok.Get(), meta, icon)
		})
	case 1:
		ui.Text(func() string { v.changed.Get(); return s.rows[id].TimeLabel }).Style(paintutil.CaptionSize(tok), style.FontFeatures("tnum"), style.TextColor(func() style.Color {
			v.changed.Get()
			if s.rows[id].Kind != sidebarcore.ArchivedRowSession {
				return tok.Get().Text.Tertiary
			}
			return tok.Get().Text.Muted
		}), style.SingleLine(true))
	case 2:
		type actionKey struct {
			restore, remove bool
			entry           ArchivedSession
			hold, undo      time.Duration
		}
		mount.Keyed(func() actionKey {
			v.changed.Get()
			m, ok := s.rows[id]
			if !ok || v.batch.Get() {
				return actionKey{}
			}
			o := v.src.Get().o
			key := actionKey{restore: o.OnRestore != nil && len(m.SessionIDs) > 0, remove: o.OnDelete != nil, hold: o.DeleteHold, undo: o.RestoreUndo}
			if m.Kind == sidebarcore.ArchivedRowSession {
				key.entry, _ = s.liveEntry(m.Record.ID)
			}
			return key
		}, func(key actionKey) {
			if !key.restore && !key.remove {
				return
			}
			ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(theme.SpaceMicro)).Children(func() {
				if key.restore {
					v.restoreButton(id, key.undo)
				}
				if !key.remove {
					return
				}
				if key.entry.ID == "" {
					ui.Box().Style(style.Width(theme.ControlHeightSmall), style.Height(theme.ControlHeightSmall), style.NoShrink(true)).AccessHidden(true)
					return
				}
				duration := key.hold
				if duration <= 0 {
					duration = DefaultSessionDeleteHoldDuration
				}
				flag := s.deleteHoldFlag(key.entry.ID)
				button.HoldButton(flag, localized("archivedSessionsDeleteHold"), button.HoldButtonOptions{Icon: icons.Trash2, Duration: duration, ConfirmedLabel: localized("archivedSessionsDeleted"), Style: button.Style{Variant: button.Danger, Size: button.Small, IconOnly: true}, OnConfirm: func() {
					flag.Set(false)
					cur, ok := s.liveEntry(key.entry.ID)
					fn := v.src.Peek().o.OnDelete
					if ok && cur == key.entry && !v.batch.Peek() && !v.unavailable() && fn != nil {
						fn([]string{cur.ID})
					}
				}}).Disabled(v.disabled)
			})
		})
	}
}

func (v *archiveView) restoreButton(id string, duration time.Duration) {
	s := v.state
	st := s.restoreUndoState(id)
	label := func() string {
		v.changed.Get()
		if s.rows[id].Kind == sidebarcore.ArchivedRowSession {
			return i18n.Text("archivedSessionsRestore", nil)
		}
		return i18n.Text("archivedSessionsRestoreGroup", nil)
	}
	feedback := func(key string) func() string {
		return func() string { v.changed.Get(); return i18n.Text(key, nil) + " · " + s.rows[id].Label }
	}
	readers.WatchSnapshot(st.Phase, func(phase, _ button.UndoButtonPhase) {
		switch phase {
		case button.UndoPending:
			if s.restoreTargets == nil {
				s.restoreTargets = make(map[string][]ArchivedSession)
			}
			s.restoreTargets[id] = s.snapshotSessionIDs(s.rows[id].SessionIDs)
		case button.UndoIdle, button.UndoFailed:
			delete(s.restoreTargets, id)
		}
	})
	button.UndoButton(st, label, button.UndoButtonOptions{Icon: icons.RotateCcw, Duration: duration, UndoLabel: feedback("archivedSessionsRestoreUndo"), SuccessLabel: feedback("archivedSessionsRestored"), Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true}, OnCommit: func(ticket uint64) {
		fn := v.src.Peek().o.OnRestore
		targets := s.restoreTargets[id]
		if v.unavailable() || v.batch.Peek() || fn == nil || !s.matchesRestoreTarget(id, targets) {
			st.Reset()
			delete(s.restoreTargets, id)
			return
		}
		if st.Complete(ticket, nil) {
			delete(s.restoreTargets, id)
			fn(archivedIDs(targets))
		}
	}}).Disabled(v.disabled)
}

func renderArchivedNameCell(tok theme.Tokens, meta sidebarcore.ArchivedRowMeta, providerIcon *ui.SVG) {
	ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceTight)).Children(func() {
		switch meta.Kind {
		case sidebarcore.ArchivedRowProject:
			ui.Icon(icons.Folder()).Style(style.Width(theme.IconSmall), style.Height(theme.IconSmall), style.NoShrink(true), style.TextColor(tok.Text.Secondary)).AccessHidden(true)
			ui.Text(meta.Label).Style(style.FontSize(tok.Typography.Label), style.FontWeight(600), style.TextColor(tok.Text.Primary), style.SingleLine(true), style.Ellipsis("…"))
			ui.Textf("%d", meta.Count).
				Style(style.FontSize(tok.Typography.Micro), style.FontFeatures("tnum"), style.TextColor(tok.Text.Muted), style.SingleLine(true), style.NoShrink(true))
		case sidebarcore.ArchivedRowWorktree:
			ui.Icon(icons.GitBranch()).Style(style.Width(13), style.Height(13), style.NoShrink(true), style.TextColor(tok.Text.Muted)).AccessHidden(true)
			if meta.Node != "" {
				ui.Box().Style(style.Padding(1, 5), style.Radius(tok.Radius.Small), style.Background(tok.Surface.Subtle), style.NoShrink(true)).Children(func() {
					ui.Text(meta.Node).Style(style.Font(tok.Typography.MonoFont), style.FontSize(tok.Typography.Micro), style.TextColor(tok.Text.Muted), style.SingleLine(true))
				})
			}
			ui.Text(meta.Branch).Style(style.Font(tok.Typography.MonoFont), style.FontSize(tok.Typography.Caption), style.FontWeight(500), style.TextColor(tok.Text.Secondary), style.SingleLine(true), style.Ellipsis("…"))
			ui.Textf("%d", meta.Count).
				Style(style.FontSize(tok.Typography.Micro), style.FontFeatures("tnum"), style.TextColor(tok.Text.Tertiary), style.SingleLine(true), style.NoShrink(true))
		case sidebarcore.ArchivedRowSession:
			icon := providerIcon
			if icon == nil {
				icon = icons.MessageSquare()
			}
			ui.Icon(icon).Style(style.Width(theme.IconSmall), style.Height(theme.IconSmall), style.NoShrink(true), style.TextColor(tok.Text.Secondary)).AccessHidden(true)
			ui.Text(meta.Label).Style(style.Grow(1), style.MinWidth(0), style.FontSize(tok.Typography.Label), style.FontWeight(500), style.TextColor(tok.Text.Primary), style.SingleLine(true), style.Ellipsis("…"))
		}
	})
}
