package sidebar

import (
	"slices"
	"strings"
	"time"
	"weak"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/holdbutton"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/selectionbar"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/treetable"
	"github.com/mira-lake/mila-ui/ui/undobutton"
)

// ArchivedSession describes one host-owned archived session record rendered in
// ArchivedSessionsView.
type ArchivedSession struct {
	// ID uniquely identifies the archived session record.
	ID string
	// Title is the session title shown in the archived list row.
	Title string
	// ProjectID identifies the owning project for grouping archived sessions.
	ProjectID string
	// ProjectLabel is the display label for the owning project group.
	ProjectLabel string
	// WorktreeID identifies the owning worktree group within the project, if any.
	WorktreeID string
	// Worktree is the branch or worktree display label.
	Worktree string
	// Node is an optional host or server short label for the archived worktree.
	Node string
	// ProviderIcon optionally renders the session provider glyph.
	ProviderIcon *ui.SVG
	// ArchivedAtLabel is the caller-formatted relative or absolute archive timestamp text.
	ArchivedAtLabel string
	// ArchivedAtOrder orders sessions by archive recency (larger = newer).
	ArchivedAtOrder int64
}

const (
	defaultArchivedMaxWidth float32 = 1040
)

// ArchivedSessionsOptions configures ArchivedSessionsView presentation and host
// callbacks. The host owns persistence, restore placement, and deletion.
// Disable the view by chaining Element.Disabled on the returned element or an
// ancestor.
type ArchivedSessionsOptions struct {
	// Title optionally overrides the default localized heading of the archived sessions view.
	Title prop.Text
	// MaxWidth caps the centered content width in DIPs (defaults to 1040 when
	// zero; pass a negative value to expand across the available width).
	MaxWidth float32
	// RestoreUndo sets the undo window duration for single-row and group restore actions; <= 0 uses the default.
	RestoreUndo time.Duration
	// DeleteHold sets the continuous hold duration required to confirm single-row deletion; <= 0 uses the default.
	DeleteHold time.Duration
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
	// Query holds the active search filter text applied to archived sessions; call Invalidate after programmatic edits.
	Query string
	// BatchMode reports whether multi-select batch toolbar mode is active; call Invalidate after programmatic edits.
	BatchMode bool

	closed               bool
	tree                 *treetable.State
	rows                 map[string]sidebarcore.ArchivedRowMeta
	liveIndices          map[string]int
	restoreUndos         map[string]*undobutton.State
	restoreTargets       map[string][]ArchivedSession
	deleteHolds          map[string]*ui.Signal[bool]
	revision             *ui.Signal[uint64]
	confirmDeleteOpen    *ui.Signal[bool]
	pendingDeleteTargets []ArchivedSession

	cachedQuery   string
	cachedEntries []ArchivedSession
	visibleLeaves int
	expandedOnce  bool
}

// Invalidate publishes programmatic edits to Query and BatchMode.
func (s *ArchivedSessionsState) Invalidate() {
	if s != nil && !s.closed {
		bumpRev(s.revision)
	}
}

// Close permanently disposes retained TreeTable resources and undo states and
// clears transient confirmation state; a closed ArchivedSessionsState cannot
// be reused and subsequent mounts return an empty element. Safe on a nil
// receiver and idempotent.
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
			st.Reset()
		}
	}
	*s = ArchivedSessionsState{closed: true}
}

// DismissTransient closes any open bulk-delete confirmation dialog and cancels
// in-flight restore countdowns without discarding search text or tree
// expansion state.
func (s *ArchivedSessionsState) DismissTransient() {
	if s == nil || s.closed {
		return
	}
	if s.confirmDeleteOpen != nil {
		s.confirmDeleteOpen.Set(false)
	}
	s.pendingDeleteTargets = nil
	for _, st := range s.restoreUndos {
		if st != nil && readers.UntrackValue(func() undobutton.Phase { return st.Phase() }) == undobutton.Pending {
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

func (s *ArchivedSessionsState) restoreUndoState(rowID string) *undobutton.State {
	if s.restoreUndos == nil {
		s.restoreUndos = make(map[string]*undobutton.State)
	}
	st := s.restoreUndos[rowID]
	if st == nil {
		st = new(undobutton.State)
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

func matchesEntries(s *ArchivedSessionsState, targets []ArchivedSession) bool {
	for _, want := range targets {
		cur, ok := s.liveEntry(want.ID)
		if !ok || cur != want {
			return false
		}
	}
	return true
}

func (s *ArchivedSessionsState) matchesRestoreTarget(rowID string, target []ArchivedSession) bool {
	if !sidebarcore.MatchesArchivedRowOrder(s.rows, s.liveIndices, rowID, len(target), func(i int) string {
		return target[i].ID
	}) {
		return false
	}
	return matchesEntries(s, target)
}

func (s *ArchivedSessionsState) pendingDeleteValid() bool {
	return len(s.pendingDeleteTargets) > 0 && matchesEntries(s, s.pendingDeleteTargets)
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
				st.Reset()
			}
			delete(s.restoreUndos, rowID)
			delete(s.restoreTargets, rowID)
			continue
		}
		if st != nil && readers.UntrackValue(func() undobutton.Phase { return st.Phase() }) == undobutton.Pending {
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
// from mila-ui components (treetable.CollectionView, undobutton.Button,
// button.IconButton, holdbutton.Button, selectionbar.Bar, and
// surface.AlertDialog). Call state.Close() when discarding state. Passing a nil
// state or a closed state returns an empty element.
func ArchivedSessionsView[V ui.ListValue[ArchivedSession]](state *ArchivedSessionsState, entries V, o ArchivedSessionsOptions) ui.Element {
	if state == nil || state.closed {
		return ui.Element{}
	}
	list := readers.SplitList[ArchivedSession](entries)
	return mountArchivedSessionsView(state, list.Getter(), o)
}

type archiveEntriesSnap struct {
	entries []ArchivedSession
}

type archiveView struct {
	c       weak.Pointer[ui.Context]
	state   *ArchivedSessionsState
	o       ArchivedSessionsOptions
	entries *ui.Memo[*archiveEntriesSnap]
	batch   *ui.Signal[bool]
	query   *ui.Signal[string]
	changed *ui.Signal[uint64]
	open    *ui.Signal[bool]
	tokens  ui.Reader[*theme.Tokens]
	disRead ui.Reader[bool]
	blocked func() bool
	alive   bool
}

func (v *archiveView) tr(key string, args map[string]any) string {
	return i18n.TextFor(i18n.ResolveLocaleIn(v.c.Value()), key, args)
}

func mountArchivedSessionsView(s *ArchivedSessionsState, readEntries func() []ArchivedSession, o ArchivedSessionsOptions) ui.Element {
	if s.revision == nil {
		s.revision = ui.NewSignal[uint64](0).OwnedWrite()
	}
	entriesMemo := ui.NewMemo(func() *archiveEntriesSnap {
		if s.closed {
			return &archiveEntriesSnap{}
		}
		s.revision.Get()
		return &archiveEntriesSnap{entries: readEntries()}
	})
	root := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0))
	tokens := paintutil.ObserveTheme(root)
	disRead, blocked := observeHostDisabled(root)
	v := &archiveView{
		c:       weak.Make(ui.Current()),
		state:   s,
		o:       o,
		entries: entriesMemo,
		batch:   ui.NewSignal(s.BatchMode).OwnedWrite(),
		query:   ui.NewSignal(s.Query).OwnedWrite(),
		changed: ui.NewSignal[uint64](0).OwnedWrite(),
		open:    ui.NewSignal(false).OwnedWrite(),
		tokens:  tokens,
		disRead: disRead,
		blocked: blocked,
		alive:   true,
	}
	s.confirmDeleteOpen = v.open
	ui.OnCleanup(func() {
		v.alive = false
		v.c = weak.Pointer[ui.Context]{}
		if s.confirmDeleteOpen == v.open {
			s.DismissTransient()
			s.confirmDeleteOpen = nil
		}
	})
	root.Children(func() {
		v.mount()
	})
	return root
}

func (v *archiveView) unavailable() bool {
	s := v.state
	if !v.alive || s.closed || v.open != s.confirmDeleteOpen || v.blocked() {
		return true
	}
	return !archivedEntriesEqual(v.entries.Peek().entries, s.cachedEntries)
}

func (v *archiveView) mount() {
	s := v.state
	ui.Watch(v.entries.Get, func(snap, _ *archiveEntriesSnap) {
		if !v.alive || s.closed {
			return
		}
		v.query.Set(s.Query)
		s.syncTree(snap.entries)
		v.batch.Set(s.BatchMode)
		if v.disRead.Peek() || !s.BatchMode || v.o.OnDelete == nil || !s.pendingDeleteValid() {
			v.open.Set(false)
			s.pendingDeleteTargets = nil
		}
		bumpRev(v.changed)
	})
	ui.Watch(v.disRead.Get, func(dis, _ bool) {
		if dis && v.alive && !s.closed {
			s.DismissTransient()
		}
	})
	ui.Watch(v.query.Get, func(q, _ string) {
		if !v.alive || s.closed || q == s.Query {
			return
		}
		s.Query = q
		s.syncTree(v.entries.Peek().entries)
		bumpRev(v.changed)
	})
	ui.Watch(v.batch.Get, func(b, _ bool) {
		if !v.alive || s.closed {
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
		if t := prop.ReadText(v.o.Title); t != "" {
			return t
		}
		return v.tr("archivedSessionsTitle", nil)
	}
	live := func() int { v.changed.Get(); return len(s.liveIndices) }
	noMatch := func() bool { return live() > 0 && strings.TrimSpace(v.query.Get()) != "" }
	columns := func() []ui.TableColumn {
		return []ui.TableColumn{
			{ID: "name", Title: v.tr("archivedSessionsColName", nil), MinWidth: 220, Sortable: true},
			{ID: "archivedAt", Title: v.tr("archivedSessionsColArchivedAt", nil), Width: 136, Align: style.End, Sortable: true},
			{ID: "actions", Title: v.tr("archivedSessionsColActions", nil), Width: 96, Align: style.End},
		}
	}
	maxWidth := v.o.MaxWidth
	if maxWidth == 0 {
		maxWidth = defaultArchivedMaxWidth
	} else if maxWidth < 0 {
		maxWidth = 0
	}
	treetable.CollectionView(s.tree, columns, func(id string, col int) { v.cell(id, col) }, treetable.CollectionOptions{
		Title: title,
		Subtitle: func() string {
			if n := live(); n > 0 {
				return v.tr("archivedSessionsCount", map[string]any{"count": n})
			}
			return ""
		},
		MaxWidth:          maxWidth,
		Query:             v.query,
		SearchPlaceholder: localized("archivedSessionsSearchPlaceholder"),
		SearchLabel:       localized("archivedSessionsSearchPlaceholder"),
		BatchMode:         v.batch,
		BatchDisabled:     func() bool { return live() == 0 },
		HeaderActions: func() {
			if v.o.OnClose != nil {
				label := localized("archivedSessionsClose")
				closeBtn := button.IconButton(label, icons.X(), button.Style{Variant: button.Quiet, Size: button.Small}).Tooltip(label)
				mount.BindGuardedClick(closeBtn, func() bool { return !v.unavailable() }, v.o.OnClose)
			}
		},
		Tree: treetable.Options{
			RetainCells: true,
			Label:       title,
			Compare:     func(col, a, b string) int { return sidebarcore.CompareArchivedRows(s.rows, col, a, b) },
		},
		TotalLeaves:    live,
		BulkNoun:       localized("archivedSessionsNoun"),
		BulkNounPlural: localized("archivedSessionsNounPlural"),
		BulkActions:    func() []selectionbar.Action { return v.bulkActions() },
		Empty:          func() bool { v.changed.Get(); return s.visibleLeaves == 0 },
		EmptyIcon:      func() *ui.SVG { return icons.Archive() },
		EmptyTitle: func() string {
			if noMatch() {
				return v.tr("archivedSessionsNoMatchTitle", nil)
			}
			return v.tr("archivedSessionsEmptyTitle", nil)
		},
		EmptyDetail: func() string {
			if noMatch() {
				return v.tr("archivedSessionsNoMatchDetail", nil)
			}
			return v.tr("archivedSessionsEmptyDetail", nil)
		},
		EmptyActionLabel: func() string {
			if noMatch() {
				return v.tr("inputSearchClear", nil)
			}
			return ""
		},
		OnEmptyAction: func() { v.query.Set("") },
	})
	v.mountDeleteDialog()
}

func (v *archiveView) mountDeleteDialog() {
	s := v.state
	count := func(key string) func() string {
		return func() string {
			v.open.Get()
			return v.tr(key, map[string]any{"count": len(s.pendingDeleteTargets)})
		}
	}
	paintutil.InertOwner().Children(func() {
		surface.AlertDialog(v.open, surface.DialogOptions{
			Title:       count("archivedSessionsBulkDeleteTitle"),
			Description: localized("archivedSessionsBulkDeleteDesc"),
			Icon:        icons.Trash2(),
		}, nil, func() {
			cancelBtn := button.Button(localized("archivedSessionsCancel"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).AutoFocus()
			cancelBlocked := mount.GuardSelfRelease(cancelBtn)
			cancelBtn.OnClick(func() {
				if cancelBlocked() {
					return
				}
				v.open.Set(false)
			})
			confirmBtn := button.Button(count("archivedSessionsDeleteConfirm"), button.Options{Icon: icons.Trash2, Style: button.Style{Variant: button.Danger, Size: button.Small}}).Disabled(v.disRead.Get)
			confirmBlocked := mount.GuardSelfRelease(confirmBtn)
			confirmBtn.OnClick(func() {
				if confirmBlocked() {
					return
				}
				if !v.open.Peek() || !v.batch.Peek() || v.unavailable() || v.o.OnDelete == nil || !s.pendingDeleteValid() {
					v.open.Set(false)
					return
				}
				ids := archivedIDs(s.pendingDeleteTargets)
				v.open.Set(false)
				s.tree.SetAllChecked(false)
				v.o.OnDelete(ids)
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
	s := v.state
	dis := v.disRead.Get()
	var actions []selectionbar.Action
	if v.o.OnRestore != nil {
		actions = append(actions, selectionbar.Action{
			ID:       "restore",
			Label:    v.tr("archivedSessionsRestore", nil),
			Icon:     icons.RotateCcw(),
			Disabled: dis,
			OnClick: func() {
				if v.unavailable() || !v.batch.Peek() {
					return
				}
				if ids := s.checkedSessionIDs(); len(ids) > 0 {
					s.tree.SetAllChecked(false)
					v.o.OnRestore(ids)
				}
			},
		})
	}
	if v.o.OnDelete != nil {
		actions = append(actions, selectionbar.Action{
			ID:          "delete",
			Label:       v.tr("archivedSessionsDeletePermanent", nil),
			Icon:        icons.Trash2(),
			Destructive: true,
			Disabled:    dis,
			OnClick: func() {
				if v.unavailable() || !v.batch.Peek() {
					return
				}
				if target := s.snapshotSessionIDs(s.checkedSessionIDs()); len(target) > 0 {
					s.pendingDeleteTargets = target
					v.open.Set(true)
				}
			},
		})
	}
	return actions
}

func (v *archiveView) cell(id string, col int) {
	s := v.state
	tok := v.tokens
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
		}
		mount.KeyedAny(func() any {
			v.changed.Get()
			m, ok := s.rows[id]
			if !ok || v.batch.Get() {
				return actionKey{}
			}
			key := actionKey{restore: v.o.OnRestore != nil && len(m.SessionIDs) > 0, remove: v.o.OnDelete != nil}
			if m.Kind == sidebarcore.ArchivedRowSession {
				key.entry, _ = s.liveEntry(m.Record.ID)
			}
			return key
		}, func(raw any) {
			key := raw.(actionKey)
			if !key.restore && !key.remove {
				return
			}
			ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(theme.SpaceMicro)).Children(func() {
				if key.restore {
					v.restoreButton(id, v.o.RestoreUndo)
				}
				if !key.remove {
					return
				}
				if key.entry.ID == "" {
					ui.Box().Style(style.Width(theme.ControlHeightSmall), style.Height(theme.ControlHeightSmall), style.NoShrink(true)).AccessHidden(true)
					return
				}
				duration := v.o.DeleteHold
				if duration <= 0 {
					duration = DefaultSessionDeleteHoldDuration
				}
				flag := s.deleteHoldFlag(key.entry.ID)
				holdbutton.Button(flag, localized("archivedSessionsDeleteHold"), holdbutton.Options{
					Icon:           icons.Trash2,
					Duration:       duration,
					ConfirmedLabel: localized("archivedSessionsDeleted"),
					Style:          button.Style{Variant: button.Danger, Size: button.Small, IconOnly: true},
					OnConfirm: func() {
						flag.Set(false)
						cur, ok := s.liveEntry(key.entry.ID)
						if ok && cur == key.entry && !v.batch.Peek() && !v.unavailable() && v.o.OnDelete != nil {
							v.o.OnDelete([]string{cur.ID})
						}
					},
				})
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
			return v.tr("archivedSessionsRestore", nil)
		}
		return v.tr("archivedSessionsRestoreGroup", nil)
	}
	feedback := func(key string) func() string {
		return func() string { v.changed.Get(); return v.tr(key, nil) + " · " + s.rows[id].Label }
	}
	readers.WatchInt(func() int { return int(st.Phase()) }, func(rawPhase, _ int) {
		if !v.alive || s.closed {
			return
		}
		switch undobutton.Phase(rawPhase) {
		case undobutton.Pending:
			if s.restoreTargets == nil {
				s.restoreTargets = make(map[string][]ArchivedSession)
			}
			s.restoreTargets[id] = s.snapshotSessionIDs(s.rows[id].SessionIDs)
		case undobutton.Idle, undobutton.Failed:
			delete(s.restoreTargets, id)
		}
	})
	undobutton.Button(st, label, undobutton.Options{
		Icon:         icons.RotateCcw,
		Duration:     duration,
		UndoLabel:    feedback("archivedSessionsRestoreUndo"),
		SuccessLabel: feedback("archivedSessionsRestored"),
		Style:        button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
		OnCommit: func(ticket uint64) {
			targets := s.restoreTargets[id]
			if v.unavailable() || v.batch.Peek() || v.o.OnRestore == nil || !s.matchesRestoreTarget(id, targets) {
				st.Reset()
				delete(s.restoreTargets, id)
				return
			}
			if st.Complete(ticket, nil) {
				delete(s.restoreTargets, id)
				v.o.OnRestore(archivedIDs(targets))
			}
		},
	})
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
