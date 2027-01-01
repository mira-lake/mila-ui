package sidebar

import (
	"slices"
	"strconv"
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
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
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
	// ID uniquely identifies this version of the record. Assign a new ID
	// when replacing or revising a record.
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
	// ArchivedAtLabel is the host-formatted archive or recycle bin timestamp.
	ArchivedAtLabel string
	// ArchivedAtOrder orders sessions by the displayed event (larger = newer).
	ArchivedAtOrder int64
}

const (
	defaultArchivedMaxWidth float32 = 1040
)

// ArchivedSessionsMode selects the collection and the meaning of OnDelete.
type ArchivedSessionsMode uint8

const (
	// ArchivedSessionsDefault shows archived sessions with optional permanent deletion.
	ArchivedSessionsDefault ArchivedSessionsMode = iota
	// ArchivedSessionsMoveToRecycleBin shows archived sessions with reversible removal.
	ArchivedSessionsMoveToRecycleBin
	// ArchivedSessionsRecycleBin shows sessions moved to the recycle bin.
	// Omit OnDelete to offer no permanent deletion.
	ArchivedSessionsRecycleBin
)

// ArchivedSessionsOptions configures ArchivedSessionsView presentation and host
// callbacks. The host owns persistence, restore placement, and deletion.
// Disable the view by chaining Element.Disabled on the returned element or an
// ancestor.
type ArchivedSessionsOptions struct {
	// Mode selects the localized collection and removal action at mount.
	Mode ArchivedSessionsMode
	// Title optionally overrides the default localized heading of the archived sessions view.
	Title prop.Text
	// MaxWidth caps the centered content width in DIPs (defaults to 1040 when
	// zero; pass a negative value to expand across the available width).
	MaxWidth float32
	// RestoreUndo sets the undo window duration for single-row and group restore actions; <= 0 uses the default.
	RestoreUndo time.Duration
	// DeleteHold sets the continuous hold duration required to confirm single-row removal; <= 0 uses the default.
	DeleteHold time.Duration
	// OnRestore requests a row, group or batch restore. Call complete once on
	// the UI thread, passing nil only if all IDs succeeded and an error for
	// rejection, cancellation or partial failure. Publish updated entries
	// even for partial results. Row and group buttons wait for the receipt.
	// A pending restore keeps the callback and IDs from activation even if
	// the view unmounts. Validate those IDs against the original source
	// before restoring them. An absent view cannot check for changed entries.
	OnRestore func(ids []string, complete func(error))
	// OnDelete requests permanent deletion or, in ArchivedSessionsMoveToRecycleBin
	// mode, a move to the recycle bin after a row hold or bulk confirmation.
	// Publish the resulting entries to reflect the outcome.
	OnDelete func(ids []string)
	// OnClose optionally mounts a close/return button in the header.
	OnClose func()
}

// ArchivedSessionsState retains search, batch-selection, tree disclosure,
// restore attempts, and bulk confirmation across mounts of one view.
// Always call Close when retiring the state.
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
	restores             map[string]*archiveRestore
	restoreEpoch         uint64
	restoreRev           *ui.Signal[uint64]
	activeView           *archiveView
	actionEpoch          *ui.Signal[uint64]
	revision             *ui.Signal[uint64]
	confirmDeleteOpen    *ui.Signal[bool]
	pendingDeleteTargets []ArchivedSession

	cachedQuery   string
	cachedEntries []ArchivedSession
	visibleLeaves int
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
	// Retire the held button without installing a replacement under the pointer.
	s.closed = true
	s.cancelActions()
	if s.tree != nil {
		s.tree.Close()
	}
	*s = ArchivedSessionsState{closed: true}
}

// DismissTransient clears the selection, closes bulk confirmation, cancels
// gestures and countdowns, and invalidates restore receipts. Search, expansion,
// batch mode and submitted host work survive.
func (s *ArchivedSessionsState) DismissTransient() {
	if s == nil || s.closed {
		return
	}
	s.tree.SetAllChecked(false)
	s.cancelActions()
}

func (s *ArchivedSessionsState) cancelActions() {
	if s.confirmDeleteOpen != nil {
		s.confirmDeleteOpen.Set(false)
	}
	s.pendingDeleteTargets = nil
	s.restoreEpoch++
	bumpRev(s.actionEpoch)
	for id, restore := range s.restores {
		s.invalidateRestore(id, restore)
	}
}

type archiveRestore struct {
	undo    undobutton.State
	targets []ArchivedSession
	epoch   uint64
	mounts  int
}

func (s *ArchivedSessionsState) invalidateRestore(id string, restore *archiveRestore) {
	restore.targets = nil
	restore.undo.Reset()
	if restore.mounts <= 0 && s.restores[id] == restore {
		delete(s.restores, id)
	}
}

func (s *ArchivedSessionsState) pruneSettledRestores() {
	for id, restore := range s.restores {
		if ui.Untrack(restore.undo.Settled) {
			s.invalidateRestore(id, restore)
		}
	}
}

func (s *ArchivedSessionsState) commitRestore(id string, restore *archiveRestore, ticket uint64, onRestore func([]string, func(error))) {
	if s == nil || s.closed || s.restores[id] != restore || restore.epoch != s.restoreEpoch || len(restore.targets) == 0 {
		s.invalidateRestore(id, restore)
		return
	}
	if v := s.activeView; v != nil && v.alive && !archivedEntriesEqual(v.entries.Peek().entries, s.cachedEntries) {
		s.invalidateRestore(id, restore)
		return
	}
	if !matchesEntries(s, restore.targets) {
		s.invalidateRestore(id, restore)
		return
	}
	epoch := s.restoreEpoch
	ids := archivedIDs(restore.targets)
	onRestore(ids, func(err error) {
		s.completeRestore(id, restore, epoch, ticket, err)
	})
}

func (s *ArchivedSessionsState) completeRestore(id string, restore *archiveRestore, epoch, ticket uint64, err error) {
	if s == nil || s.closed || s.restores[id] != restore || restore.epoch != epoch {
		return
	}
	if !restore.undo.Complete(ticket, err) {
		return
	}
	if err == nil {
		bumpRev(s.restoreRev)
	}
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

func archivedTreeTableRows(nodes []sidebarcore.ArchivedTreeNode) []treetable.Row {
	rows := make([]treetable.Row, len(nodes))
	for i, n := range nodes {
		var children []treetable.Row
		if n.Children != nil {
			children = archivedTreeTableRows(n.Children)
		}
		rows[i] = treetable.Row{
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

func matchesProjectionEntries(entries []ArchivedSession, live map[string]int, targets []ArchivedSession) bool {
	if len(targets) == 0 {
		return false
	}
	for _, want := range targets {
		idx, ok := live[want.ID]
		if !ok || idx < 0 || idx >= len(entries) || entries[idx] != want {
			return false
		}
	}
	return true
}

func (s *ArchivedSessionsState) pendingDeleteValid() bool {
	return len(s.pendingDeleteTargets) > 0 && matchesEntries(s, s.pendingDeleteTargets)
}

func (s *ArchivedSessionsState) syncTree(entries []ArchivedSession) bool {
	q := sidebarcore.NormalizeQuery(s.Query)
	queryChanged := q != s.cachedQuery
	entriesChanged := !archivedEntriesEqual(entries, s.cachedEntries)
	if s.tree != nil && !queryChanged && !entriesChanged {
		return false
	}

	proj := sidebarcore.BuildArchivedProjection(len(entries), func(i int) sidebarcore.ArchivedRecord {
		return archivedRecordOf(entries[i])
	}, s.Query)
	treeRows := archivedTreeTableRows(proj.Nodes)

	if s.tree == nil {
		st, err := treetable.NewState(treeRows)
		if err != nil {
			return false
		}
		st.SetSort(ui.SortOrder{Column: "archivedAt", Descending: true})
		st.ExpandLoaded()
		s.tree = st
	} else {
		var checked []string
		if s.BatchMode {
			checked = s.checkedSessionIDs()
		}
		if err := s.tree.ReplaceRows(treeRows); err != nil {
			return false
		}
		// A release must still address the records that were under the press.
		// Compare both projections before replacing the owned entry snapshot.
		sameTargets := func(before, after []string) bool {
			if !slices.Equal(before, after) {
				return false
			}
			if !entriesChanged {
				return true
			}
			for _, id := range before {
				old, ok := s.liveEntry(id)
				if !ok || old != entries[proj.LiveIndices[id]] {
					return false
				}
			}
			return true
		}
		for id, restore := range s.restores {
			phase := restore.undo.Phase()
			before, after := s.rows[id].SessionIDs, proj.Rows[id].SessionIDs
			// If search hid the row, match its return against the failed attempt.
			if phase == undobutton.Failed && len(before) == 0 && len(after) > 0 {
				before = archivedIDs(restore.targets)
			}
			if (phase == undobutton.Idle || phase == undobutton.Failed) && !sameTargets(before, after) {
				s.invalidateRestore(id, restore)
				continue
			}
			// Active attempts only depend on their captured records, even as the visible list changes.
			if phase != undobutton.Idle && !matchesProjectionEntries(entries, proj.LiveIndices, restore.targets) {
				s.invalidateRestore(id, restore)
			}
		}
		if len(checked) != 0 && !sameTargets(checked, s.checkedSessionIDs()) {
			bumpRev(s.actionEpoch)
		}
		if queryChanged {
			s.tree.ExpandLoaded()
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
	if entriesChanged {
		s.cachedEntries = slices.Clone(entries)
	}
	if len(s.liveIndices) == 0 && s.BatchMode {
		s.BatchMode = false
		s.tree.SetAllChecked(false)
	}
	return true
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
	if s.restoreRev == nil {
		s.restoreRev = ui.NewSignal[uint64](0).OwnedWrite()
	}
	s.pruneSettledRestores()
	entriesMemo := ui.NewMemo(func() *archiveEntriesSnap {
		if s.closed {
			return &archiveEntriesSnap{}
		}
		s.revision.Get()
		return &archiveEntriesSnap{entries: readEntries()}
	})
	root := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0))
	tokens := paintutil.ObserveTheme(root)
	disRead, blocked := mount.ObserveHostDisabled(root)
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
	if prev := s.activeView; prev != nil {
		prev.open.Set(false)
		s.pendingDeleteTargets = nil
	}
	s.activeView = v
	s.confirmDeleteOpen = v.open
	s.actionEpoch = ui.NewSignal[uint64](0).OwnedWrite()
	ui.OnCleanup(func() {
		v.alive = false
		v.c = weak.Pointer[ui.Context]{}
		if s.activeView == v {
			v.open.Set(false)
			s.pendingDeleteTargets = nil
			s.activeView = nil
			s.confirmDeleteOpen = nil
			s.actionEpoch = nil
		}
	})
	root.Children(func() {
		v.mount()
	})
	return root
}

func (v *archiveView) ownsState() bool {
	return v.alive && !v.state.closed && v.state.activeView == v
}

func (v *archiveView) unavailable() bool {
	return !v.ownsState() || v.blocked() || !archivedEntriesEqual(v.entries.Peek().entries, v.state.cachedEntries)
}

func (v *archiveView) pageKey(archive, bin string) string {
	if v.o.Mode == ArchivedSessionsRecycleBin {
		return bin
	}
	return archive
}

func (v *archiveView) removalKey(permanent, move string) string {
	if v.o.Mode == ArchivedSessionsMoveToRecycleBin {
		return move
	}
	return permanent
}

func (v *archiveView) mount() {
	s := v.state
	ui.Watch(v.entries.Get, func(snap, _ *archiveEntriesSnap) {
		if !v.ownsState() {
			return
		}
		v.query.Set(s.Query)
		if s.syncTree(snap.entries) {
			bumpRev(v.changed)
		}
		v.batch.Set(s.BatchMode)
		if v.disRead.Peek() || !s.BatchMode || v.o.OnDelete == nil || !s.pendingDeleteValid() {
			v.open.Set(false)
			s.pendingDeleteTargets = nil
		}
	})
	ui.Watch(v.disRead.Get, func(dis, _ bool) {
		// Hold buttons cancel on disable, while active restore countdowns and
		// submitted receipts continue independently.
		if dis && v.ownsState() {
			v.open.Set(false)
		}
	})
	ui.Watch(func() bool {
		if !v.ownsState() {
			return false
		}
		s.restoreRev.Get()
		for _, restore := range s.restores {
			if restore.undo.Phase() == undobutton.Succeeded && restore.undo.Settled() {
				return true
			}
		}
		return false
	}, func(settled, _ bool) {
		if !settled || !v.ownsState() {
			return
		}
		s.pruneSettledRestores()
	})
	ui.Watch(v.query.Get, func(q, _ string) {
		if !v.ownsState() || q == s.Query {
			return
		}
		s.Query = q
		if s.syncTree(v.entries.Peek().entries) {
			bumpRev(v.changed)
		}
	})
	ui.Watch(v.batch.Get, func(b, _ bool) {
		if !v.ownsState() {
			return
		}
		s.BatchMode = b
		if !b {
			v.open.Set(false)
			s.pendingDeleteTargets = nil
		}
	})
	ui.Watch(v.open.Get, func(b, _ bool) {
		if !b && v.ownsState() {
			s.pendingDeleteTargets = nil
		}
	})
	if s.tree == nil {
		return
	}
	search := localized(v.pageKey("archivedSessionsSearchPlaceholder", "archivedSessionsBinSearch"))
	title := func() string {
		if t := prop.ReadText(v.o.Title); t != "" {
			return t
		}
		return v.tr(v.pageKey("archivedSessionsTitle", "archivedSessionsBinTitle"), nil)
	}
	live := func() int { v.changed.Get(); return len(s.liveIndices) }
	noMatch := func() bool { return live() > 0 && strings.TrimSpace(v.query.Get()) != "" }
	columns := func() []ui.TableColumn {
		return []ui.TableColumn{
			{ID: "name", Title: v.tr("archivedSessionsColName", nil), MinWidth: 220, Sortable: true},
			{ID: "archivedAt", Title: v.tr(v.pageKey("archivedSessionsColArchivedAt", "archivedSessionsBinTime"), nil), Width: 136, Align: style.End, Sortable: true},
			{ID: "actions", Title: v.tr("archivedSessionsColActions", nil), Width: 96, Align: style.End},
		}
	}
	maxWidth := v.o.MaxWidth
	if !uimath.IsFinite(maxWidth) || maxWidth == 0 {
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
		SearchPlaceholder: search,
		SearchLabel:       search,
		BatchMode:         v.batch,
		BatchDisabled:     func() bool { return live() == 0 },
		HeaderActions: func() {
			if v.o.OnClose != nil {
				label := localized(v.pageKey("archivedSessionsClose", "archivedSessionsBinClose"))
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
		EmptyIcon: func() *ui.SVG {
			if v.o.Mode == ArchivedSessionsRecycleBin {
				return icons.Trash2()
			}
			return icons.Archive()
		},
		EmptyTitle: func() string {
			if noMatch() {
				return v.tr(v.pageKey("archivedSessionsNoMatchTitle", "archivedSessionsBinNoMatchTitle"), nil)
			}
			return v.tr(v.pageKey("archivedSessionsEmptyTitle", "archivedSessionsBinEmptyTitle"), nil)
		},
		EmptyDetail: func() string {
			if noMatch() {
				return v.tr(v.pageKey("archivedSessionsNoMatchDetail", "archivedSessionsBinNoMatchDetail"), nil)
			}
			if v.o.Mode == ArchivedSessionsRecycleBin {
				return v.tr("archivedSessionsBinEmptyDetail", nil)
			}
			if v.o.Mode == ArchivedSessionsMoveToRecycleBin || v.o.OnDelete == nil || !v.canRestore() {
				return v.tr("archivedSessionsArchiveDetail", nil)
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
	if v.o.OnDelete != nil {
		v.mountDeleteDialog()
	}
}

func (v *archiveView) mountDeleteDialog() {
	s := v.state
	title, desc := "archivedSessionsBulkDeleteTitle", "archivedSessionsBulkDeleteDesc"
	switch v.o.Mode {
	case ArchivedSessionsMoveToRecycleBin:
		title, desc = "archivedSessionsBulkMoveTitle", "archivedSessionsBulkMoveDesc"
	case ArchivedSessionsRecycleBin:
		title, desc = "archivedSessionsBinDeleteTitle", "archivedSessionsBinDeleteDesc"
	}
	count := func(key string) func() string {
		return func() string {
			v.open.Get()
			return v.tr(key, map[string]any{"count": len(s.pendingDeleteTargets)})
		}
	}
	paintutil.InertOwner().Children(func() {
		surface.AlertDialog(v.open, surface.DialogOptions{
			Title:       count(title),
			Description: localized(desc),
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
			confirmBtn := button.Button(count(v.removalKey("archivedSessionsDeleteConfirm", "archivedSessionsMoveConfirm")), button.Options{Icon: icons.Trash2, Style: button.Style{Variant: button.Danger, Size: button.Small}}).Disabled(v.disRead.Get)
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

func (v *archiveView) canRestore() bool {
	return v.o.OnRestore != nil
}

func (v *archiveView) bulkActions() []selectionbar.Action {
	s := v.state
	dis := v.disRead.Get()
	if !v.ownsState() {
		return nil
	}
	// SelectionBar retains presses by action ID across live list changes.
	epoch := strconv.FormatUint(s.actionEpoch.Get(), 10)
	var actions []selectionbar.Action
	if v.canRestore() {
		actions = append(actions, selectionbar.Action{
			ID:       "restore:" + epoch,
			Label:    v.tr("archivedSessionsRestore", nil),
			Icon:     icons.RotateCcw(),
			Disabled: dis,
			OnClick: func() {
				if v.unavailable() || !v.batch.Peek() {
					return
				}
				if ids := s.checkedSessionIDs(); len(ids) > 0 {
					s.tree.SetAllChecked(false)
					epoch := s.actionEpoch.Peek()
					done := false
					v.o.OnRestore(ids, func(err error) {
						if done {
							return
						}
						done = true
						// Selection clears on submission. Announce failure even when
						// the host has already removed successful rows.
						if err != nil && v.ownsState() && s.actionEpoch.Peek() == epoch {
							if c := v.c.Value(); c != nil {
								c.Announce(v.tr("archivedSessionsRestoreFailed", nil))
							}
						}
					})
				}
			},
		})
	}
	if v.o.OnDelete != nil {
		actions = append(actions, selectionbar.Action{
			ID:          "delete:" + epoch,
			Label:       v.tr(v.removalKey("archivedSessionsDeletePermanent", "archivedSessionsMove"), nil),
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
		type nameKey struct {
			kind                sidebarcore.ArchivedRowKind
			label, node, branch string
			count               int
			icon                *ui.SVG
			tokens              *theme.Tokens
		}
		mount.KeyedAny(func() any {
			v.changed.Get()
			meta, ok := s.rows[id]
			if !ok {
				return nameKey{}
			}
			var icon *ui.SVG
			if meta.EntryIndex >= 0 && meta.EntryIndex < len(s.cachedEntries) {
				icon = s.cachedEntries[meta.EntryIndex].ProviderIcon
			}
			return nameKey{meta.Kind, meta.Label, meta.Node, meta.Branch, meta.Count, icon, tok.Get()}
		}, func(raw any) {
			key := raw.(nameKey)
			if key.tokens != nil {
				renderArchivedNameCell(*key.tokens, s.rows[id], key.icon)
			}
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
			holdEpoch       uint64
		}
		mount.KeyedAny(func() any {
			v.changed.Get()
			m, ok := s.rows[id]
			if !ok || !v.ownsState() || v.batch.Get() {
				return actionKey{}
			}
			key := actionKey{restore: v.canRestore() && len(m.SessionIDs) > 0, remove: v.o.OnDelete != nil}
			if m.Kind == sidebarcore.ArchivedRowSession {
				key.entry, _ = s.liveEntry(m.Record.ID)
				if key.remove {
					key.holdEpoch = s.actionEpoch.Get()
				}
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
				flag := ui.NewSignal(false).OwnedWrite()
				holdbutton.Button(flag, localized(v.removalKey("archivedSessionsDeleteHold", "archivedSessionsMoveHold")), holdbutton.Options{
					Icon:     icons.Trash2,
					Duration: duration,
					Style:    button.Style{Variant: button.Danger, Size: button.Small, IconOnly: true},
					OnConfirm: func() {
						flag.Set(false)
						cur, ok := s.liveEntry(key.entry.ID)
						if ok && cur == key.entry && !v.batch.Peek() && !v.unavailable() && key.holdEpoch == s.actionEpoch.Peek() {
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
	if s.restores == nil {
		s.restores = make(map[string]*archiveRestore)
	}
	restore := s.restores[id]
	if restore == nil {
		restore = &archiveRestore{}
		s.restores[id] = restore
	}
	restore.mounts++
	ui.OnCleanup(func() {
		restore.mounts--
		if restore.mounts <= 0 && s.restores[id] == restore && restore.undo.Phase() == undobutton.Idle {
			delete(s.restores, id)
		}
	})
	st := &restore.undo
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
	readers.WatchInt(func() int { return int(st.Phase()) }, func(rawPhase, rawPrev int) {
		phase := undobutton.Phase(rawPhase)
		prev := undobutton.Phase(rawPrev)
		switch phase {
		case undobutton.Pending:
			if len(restore.targets) == 0 || prev == undobutton.Failed {
				restore.targets = s.snapshotSessionIDs(s.rows[id].SessionIDs)
				restore.epoch = s.restoreEpoch
			}
		case undobutton.Idle:
			restore.targets = nil
		}
	})
	onRestore := v.o.OnRestore
	undobutton.Button(st, label, undobutton.Options{
		Icon:         icons.RotateCcw,
		Duration:     duration,
		UndoLabel:    feedback("archivedSessionsRestoreUndo"),
		BusyLabel:    feedback("archivedSessionsRestoring"),
		SuccessLabel: feedback("archivedSessionsRestored"),
		FailureLabel: feedback("archivedSessionsRestoreFailed"),
		Style:        button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
		OnCommit: func(ticket uint64) {
			s.commitRestore(id, restore, ticket, onRestore)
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
