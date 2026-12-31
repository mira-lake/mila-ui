package filetree

import (
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/filetreecore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
)

// Item freezes a host ID and its original source/path, independently of
// translated names and compact folder labels. IDs must be stable within a source.
type Item struct {
	// Ref identifies the item's originating source and literal path.
	Ref FileRef
	// ID is the item's stable host identifier within Ref.
	ID string
}

// String formats a compact, readable identifier for automation and diagnostics.
func (i Item) String() string {
	if i.ID != "" {
		return "ft:" + i.ID
	}
	if i.Ref.Root != "" {
		return "ft:" + i.Ref.Root + "/" + i.Ref.Path
	}
	return "ft:" + i.Ref.Path
}

// FileTreeStatusTone is supplied by the host, independently of the status text.
type FileTreeStatusTone uint8

const (
	// FileTreeStatusNormal renders status text in quiet muted foreground ink.
	FileTreeStatusNormal FileTreeStatusTone = iota
	// FileTreeStatusSuccess renders status text in semantic success ink.
	FileTreeStatusSuccess
	// FileTreeStatusWarning renders status text in semantic warning ink.
	FileTreeStatusWarning
	// FileTreeStatusDanger renders status text in semantic danger ink.
	FileTreeStatusDanger
)

// FileTreeAction names an intended host filesystem operation. The host owns
// execution and publishes authoritative nodes before acknowledging success.
type FileTreeAction string

const (
	// FileTreeNewFile requests creating a new file inside the target directory.
	FileTreeNewFile FileTreeAction = "new-file"
	// FileTreeNewDirectory requests creating a new subdirectory inside the target directory.
	FileTreeNewDirectory FileTreeAction = "new-directory"
	// FileTreeRename requests renaming the target file or directory.
	FileTreeRename FileTreeAction = "rename"
	// FileTreeDelete requests deleting the selected items.
	FileTreeDelete FileTreeAction = "delete"
	// FileTreeMove requests moving the selected items into the target directory.
	FileTreeMove FileTreeAction = "move"
)

// FileTreeActionRequest is an intent, not a filesystem result. Target is the
// original object, or destination directory for creation/moving. Items are the
// original, top-level selected objects. The host publishes its authoritative
// nodes before resolving success; unknown outcomes remain pending.
type FileTreeActionRequest struct {
	// Ref identifies the originating source for this action intent.
	Ref FileRef
	// Request is the monotonic token matched by State.ResolveAction.
	Request uint64
	// Action names the requested filesystem operation.
	Action FileTreeAction
	// Target identifies the acted-on item or destination directory for creation and moves.
	Target Item
	// Items lists the top-level selected items affected by delete or move actions.
	Items []Item
	// Name carries the requested file or folder name for creation and rename actions.
	Name string
}

func copyItems(items []Item) []Item {
	if items == nil {
		return nil
	}
	out := make([]Item, len(items))
	copy(out, items)
	return out
}

type fileTreeRow = filetreecore.Row

func fileTreeSource(ref FileRef) FileRef {
	return FileRef(filetreecore.Ref(ref).Origin())
}

type dirClickCandidate struct {
	key   string
	owner *treeRuntime
}

type fileTreeModel struct {
	instanceID    uint64
	ref           FileRef
	rootsInput    []*FileNode
	structure     structureSnapshot
	projectionRev uint64
	dirty         bool
	keys          itemKeyTable
	filetreecore.Tree
	prunedChildren  map[*FileNode][]*FileNode
	query           string
	compiledQuery   searchmatch.Query
	compact         bool
	initialCompact  []string
	sort            FileTreeSort
	hideIgnored     bool
	hideDotFiles    bool
	projectionDirty bool
	open            stringSet
	chosen          stringSet
	cursor          string
	mounted         bool
	pendingSelect   bool
	hiddenSelection string
	reveal          Item
	scrollRevealKey string
	restoreKey      string
	lastLocateSeq   uint64
	locateKey       string
	locateHighlight bool
	activeDir       string
	Edit            Item
	editAction      FileTreeAction
	Name            string
	draft           *ui.Signal[string]
	invalidName     bool
	errorText       string
	errorAtDraft    bool
	focusEdit       bool
	focusView       *treeRuntime
	pending         *FileTreeActionRequest
	pendingEditGen  uint64
	views           []*treeRuntime
	resumeCtx       weak.Pointer[ui.Context]
	resumeTopKey    string
	editGen         uint64
	visibleDraft    uint64
	drag            *rowDragSource
	dirPress        *dirClickCandidate
}

func (m *fileTreeModel) node(key string) *FileNode {
	if m == nil || key == "" {
		return nil
	}
	if n, ok := m.Nodes[key].(*FileNode); ok {
		return n
	}
	return nil
}

func (m *fileTreeModel) nodeForItem(item Item) *FileNode {
	if m == nil || item == (Item{}) {
		return nil
	}
	if k, ok := m.keys.lookup(item); ok {
		return m.node(k)
	}
	return nil
}

func (m *fileTreeModel) attachView(rt *treeRuntime) {
	if !m.mounted {
		// A model read can precede initialization of State.Selected.
		m.mounted = true
		if !m.pendingSelect && rt.st.Selected != "" {
			m.pendingSelect = true
			rt.st.bumpRev()
		}
	}
	rt.resumeTopKey = ""
	rt.visibleFirst, rt.visibleLast, rt.visibleTopKey = 0, 0, ""
	rt.scrollRequested = false
	rt.receivedViewport = false
	rt.hasHandoff = false
	if m.resumeCtx.Value() == rt.c {
		rt.resumeTopKey = m.resumeTopKey
	}
	m.resumeTopKey = ""
	m.resumeCtx = weak.Pointer[ui.Context]{}
	m.views = append(m.views, rt)
}

func (m *fileTreeModel) detachView(rt *treeRuntime) {
	if m == nil {
		return
	}
	out := m.views[:0]
	for _, v := range m.views {
		if v != nil && v != rt {
			out = append(out, v)
		}
	}
	for i := len(out); i < len(m.views); i++ {
		m.views[i] = nil
	}
	m.views = out

	if len(m.views) == 0 {
		m.suspend(rt, false)
		m.restoreKey = m.projectedCursor()
		m.cursor = ""
		m.resumeTopKey = rt.visibleTopKey
		m.resumeCtx = weak.Make(rt.c)
		return
	}
	m.releaseGesture(rt)
	rt.clearHover()
	if (rt.editable || m.focusView == rt) && m.discardOrphanDraft(rt) {
		rt.st.bumpRev()
	}

	if rt.alive {
		return
	}
	var handoffSweepKey string
	var handoffSweepSeq uint64
	if rt.revealSweepKey != "" && rt.revealSweepSeq == m.lastLocateSeq && m.locateHighlight {
		active := rt.revealSweepArmed
		if !active {
			_, active = rt.revealSweep.ActiveFor(rt.revealSweepKey, rt.c.Now(), paintutil.RevealSweepDuration)
		}
		if active {
			handoffSweepKey = rt.revealSweepKey
			handoffSweepSeq = rt.revealSweepSeq
		}
	}
	hasViewport := false
	handoffIdx := -1
	handoffAlign := s.Start
	if first, last := rt.visibleFirst, rt.visibleLast; first >= 0 && last > first {
		hasViewport = true
		count := 0
		cursorAtEnd := false
		m.Visible(&m.open, func(k string) bool {
			if count == last-1 && m.cursor != "" && k == m.cursor {
				cursorAtEnd = true
			}
			count++
			return count <= last
		})
		if last >= count || cursorAtEnd {
			handoffIdx, handoffAlign = last-1, s.End
		} else {
			handoffIdx, handoffAlign = first, s.Start
		}
	}
	if !hasViewport && rt.hasHandoff {
		hasViewport = true
		handoffIdx, handoffAlign = rt.handoffIndex, rt.handoffAlign
	}
	if !hasViewport && handoffSweepKey == "" {
		return
	}
	for i := len(m.views) - 1; i >= 0; i-- {
		next := m.views[i]
		if next == nil || next.c != rt.c || next.receivedViewport || next.tr == nil || !next.tr.Valid() {
			continue
		}
		if _, shown := next.tr.Visible(); shown != 0 || next.inViewSeen.Peek() {
			continue
		}
		next.receivedViewport = true
		if handoffSweepKey != "" && next.revealSweepKey == "" {
			next.receiveLocateHandoff(m, handoffSweepKey, handoffSweepSeq)
		} else if hasViewport && !next.scrollRequested {
			next.hasHandoff = true
			next.handoffIndex = handoffIdx
			next.handoffAlign = handoffAlign
			next.tr.ScrollTo(handoffIdx, handoffAlign)
		}
		return
	}
}

func (m *fileTreeModel) clearPointerInput() {
	m.dirPress = nil
}

func (m *fileTreeModel) cancelPress(rt *treeRuntime) {
	if m.dirPress != nil && m.dirPress.owner == rt {
		m.dirPress = nil
	}
	if d := m.drag; d != nil && d.rt == rt {
		d.active, d.pressed = false, false
	}
}

func (m *fileTreeModel) releaseGesture(rt *treeRuntime) {
	m.cancelPress(rt)
	if m.drag != nil && m.drag.rt == rt {
		m.drag = nil
	}
}

func (m *fileTreeModel) suspend(rt *treeRuntime, keepRename bool) bool {
	if m == nil {
		return false
	}
	changed := m.drag != nil && m.drag.rt == rt
	m.releaseGesture(rt)
	rt.clearHover()
	rt.clearRevealSweep()
	if keepRename && len(m.views) == 1 {
		m.focusEdit, m.focusView = false, nil
		return changed
	}
	return m.discardOrphanDraft(rt) || changed
}

// A sibling can take over the draft only while it can edit. A newly mounted
// editor checks its own availability after its first layout.
func (m *fileTreeModel) discardOrphanDraft(leaving *treeRuntime) bool {
	handoff := m.focusEdit && m.focusView == leaving
	if handoff {
		m.focusView = nil
		// Losing the opener can clear focus. A deliberate move elsewhere
		// supersedes the pending request, including on later refreshes.
		if !ui.Untrack(leaving.root.FocusWithin) && (leaving.c.FocusInOverlay() || ui.Untrack(leaving.c.Root().FocusWithin)) {
			m.focusEdit = false
		}
	}
	// A submitted draft belongs to the request until its result arrives.
	if m.Edit == (Item{}) || (m.pending != nil && m.pendingEditGen == m.editGen) {
		return false
	}
	for _, v := range m.views {
		if v != leaving && v.alive && v.canWrite() && (v.availableMemo.Peek() || v.cancelFirstLayout != nil) {
			return handoff && m.focusEdit
		}
	}
	m.clearEdit()
	m.errorText = ""
	return true
}

// IsDirectory reports whether item refers to a directory in the current
// snapshot. A nil receiver or unknown item returns false.
func (s *State) IsDirectory(item Item) bool {
	if s == nil || item == (Item{}) {
		return false
	}
	s.trackRev()
	m := s.prepare()
	n := m.nodeForItem(item)
	return n != nil && n.Directory
}

// Item returns a node's original source, stable ID and literal path. A zero node
// Ref inherits the tree source; no filesystem normalization is performed.
func (s *State) Item(n *FileNode) Item {
	if s == nil || n == nil {
		return Item{}
	}
	return fileNodeItem(n, s.observeRef())
}

func fileNodeItem(n *FileNode, source FileRef) Item {
	if n == nil {
		return Item{}
	}
	ref := filetreecore.Ref(n.Ref).At(filetreecore.Ref(source), n.Path)
	return Item{Ref: FileRef(ref), ID: n.ID}
}

func (s *State) model() *fileTreeModel {
	if s == nil {
		return nil
	}
	ref := s.observeRef()
	if s.view == nil || s.view.ref != ref {
		if s.view != nil && fileTreeSource(ref) != fileTreeSource(s.view.ref) {
			s.Selected = ""
		}
		s.nextModelID++
		m := &fileTreeModel{
			instanceID:    s.nextModelID,
			ref:           ref,
			dirty:         true,
			pendingSelect: s.Selected != "",
		}
		m.keys.init(ref)
		m.Tree = filetreecore.New(m)
		s.view = m
	}
	return s.view
}

func (s *State) invalidateView() {
	if s != nil && s.view != nil {
		s.model().dirty = true
	}
}

// Reveal opens loaded ancestors and scrolls to the original item on the next
// update. It does not search or fetch an unloaded filesystem. The host can load
// the missing chain and call Reveal again.
func (s *State) Reveal(item Item) bool {
	if s == nil || item == (Item{}) {
		return false
	}
	m := s.prepare()
	key, ok := m.keys.lookup(item)
	if !ok || !m.Revealable(key) {
		return false
	}
	if m.ExpandAncestors(key) {
		m.structure = nil
	}
	s.Query, s.Selected = "", item.ID
	m.reveal = item
	m.pendingSelect = true
	m.projectionDirty = true
	s.bumpRev()
	return true
}

// Selection returns a detached, source-ordered choice. Hidden filtered items
// remain selected, but permanently removed snapshot items are forgotten.
// An empty selection returns nil.
func (s *State) Selection() []Item {
	if s == nil {
		return nil
	}
	s.trackRev()
	m := s.prepare()
	// An observer can run before the tree has applied the requested cursor.
	if m.pendingSelect {
		if key, i := m.resolveSelection(s.Selected); i >= 0 {
			return []Item{m.keys.item(key)}
		}
		return nil
	}
	keys := m.Tree.Selection(&m.chosen)
	if len(keys) == 0 {
		return nil
	}
	out := make([]Item, len(keys))
	for i, k := range keys {
		out[i] = m.keys.item(k)
	}
	return out
}

// Edit starts a retained name draft for rename or creation. It does not modify
// host nodes. Selection changes never retarget this draft.
func (s *State) Edit(item Item, action FileTreeAction) bool {
	return s.edit(item, action, nil)
}

// A host draft can focus any editable view. A tree command belongs to its opener.
func (m *fileTreeModel) wantsEditFocus(rt *treeRuntime) bool {
	return m.focusEdit && (m.focusView == nil || m.focusView == rt)
}

func (s *State) edit(item Item, action FileTreeAction, opener *treeRuntime) bool {
	if s == nil {
		return false
	}
	m := s.prepare()
	if action != FileTreeRename && action != FileTreeNewFile && action != FileTreeNewDirectory {
		return false
	}
	if !m.canRequest(action, item) {
		return false
	}
	m.editGen++
	m.focusView = opener
	m.draft = nil
	m.invalidName, m.errorAtDraft = false, false
	m.Edit, m.editAction, m.Name, m.errorText, m.focusEdit = item, action, "", "", true
	if action == FileTreeRename {
		m.Name = m.nodeForItem(item).Name
	}
	s.bumpRev()
	return true
}

// CancelEdit leaves a pending operation intact; only an authoritative outcome
// can finish it. Otherwise it drops only this local name draft.
func (s *State) CancelEdit() {
	if s == nil {
		return
	}
	m := s.model()
	if m.pending == nil {
		changed := m.Edit != (Item{}) || m.errorText != ""
		m.clearEdit()
		m.errorText = ""
		if changed {
			s.bumpRev()
		}
	}
}

func (m *fileTreeModel) clearEdit() {
	m.focusView = nil
	m.Edit, m.editAction, m.Name, m.focusEdit = Item{}, "", "", false
	m.draft = nil
	m.invalidName, m.errorAtDraft = false, false
}

func (m *fileTreeModel) canRequest(action FileTreeAction, target Item) bool {
	n := m.nodeForItem(target)
	if m.pending != nil || n == nil || n.ReadOnly {
		return false
	}
	switch action {
	case FileTreeNewFile, FileTreeNewDirectory, FileTreeMove:
		return n.Directory
	case FileTreeRename, FileTreeDelete:
		return true
	}
	return false
}

// Request freezes an operation for an indexed writable target and items. It
// rejects concurrent pending writes and returns detached item slices. It does
// not execute I/O; ResolveAction accepts only a matching authoritative receipt.
// Creation requires a directory target. Call on the owning UI thread.
func (s *State) Request(action FileTreeAction, target Item, items []Item, name string) (FileTreeActionRequest, bool) {
	if s == nil {
		return FileTreeActionRequest{}, false
	}
	m := s.prepare()
	if !m.canRequest(action, target) || (action == FileTreeMove && !s.CanMove(items, target)) {
		return FileTreeActionRequest{}, false
	}
	for _, item := range items {
		if node := m.nodeForItem(item); node == nil || node.ReadOnly {
			return FileTreeActionRequest{}, false
		}
	}
	q := FileTreeActionRequest{Ref: s.Ref, Request: fileTreeAttempts.Add(1), Action: action, Target: target, Items: copyItems(items), Name: name}
	retained := q
	retained.Items = copyItems(q.Items)
	m.pending, m.errorText = &retained, ""
	m.errorAtDraft = false
	s.bumpRev()
	return q, true
}

// ResolveAction consumes a confirmed host result. An empty detail means the
// authoritative snapshot has been published; failure retains the name draft.
// For an unknown result leave it pending and reconcile the same request.
func (s *State) ResolveAction(q FileTreeActionRequest, detail string) bool {
	if s == nil {
		return false
	}
	m := s.model()
	p := m.pending
	if p == nil || q.Ref != s.Ref || q.Request != p.Request || q.Action != p.Action || q.Target != p.Target || q.Name != p.Name || len(q.Items) != len(p.Items) {
		return false
	}
	for i := range q.Items {
		if q.Items[i] != p.Items[i] {
			return false
		}
	}
	m.pending, m.errorText = nil, detail
	matchesDraft := m.Edit != (Item{}) && m.pendingEditGen == m.editGen
	m.pendingEditGen = 0
	m.errorAtDraft = detail != "" && matchesDraft
	if detail == "" && matchesDraft {
		m.clearEdit()
	}
	s.bumpRev()
	return true
}

// CanMove checks current source identity, target permissions, cycles and no-op
// destinations. It does not replace host authorization or execute the move.
// Call on the owning UI thread.
func (s *State) CanMove(items []Item, target Item) bool {
	if s == nil || len(items) == 0 || target == (Item{}) {
		return false
	}
	s.trackRev()
	m := s.prepare()
	if m.pending != nil {
		return false
	}
	targetKey, ok := m.keys.lookup(target)
	if !ok {
		return false
	}
	itemKeys := make([]string, len(items))
	for i, it := range items {
		k, ok := m.keys.lookup(it)
		if !ok {
			return false
		}
		itemKeys[i] = k
	}
	return m.Tree.CanMove(itemKeys, targetKey, func(a, b string) bool {
		return fileTreeSource(m.keys.item(a).Ref) == fileTreeSource(m.keys.item(b).Ref)
	})
}

// CollapseAll closes loaded directories and returns the cursor to its root.
// The host's active document and unsent name draft remain unchanged.
func (s *State) CollapseAll() {
	if s == nil {
		return
	}
	m := s.prepare()
	m.structure = nil
	key := m.Tree.CollapseAll(m.projectedCursor())
	m.open.Clear()
	m.chosen.Clear()
	m.cursor = ""
	s.pendingAutoReveal = Item{}
	if key != "" {
		item := m.keys.item(key)
		m.chosen.Add(key)
		s.Selected = item.ID
		m.reveal = item
	} else {
		s.Selected = ""
		m.reveal = Item{}
	}
	m.pendingSelect = key != ""
	s.Query = ""
	m.projectionDirty = true
	s.bumpRev()
}

func (m *fileTreeModel) projectedCursor() string {
	if m.restoreKey != "" {
		return m.restoreKey
	}
	return m.cursor
}

func (m *fileTreeModel) current() string {
	return m.cursor
}

func (m *fileTreeModel) editKey() string {
	if m == nil || m.Edit == (Item{}) {
		return ""
	}
	k, _ := m.keys.lookup(m.Edit)
	return k
}

func (m *fileTreeModel) inlineEdit() bool {
	if m.editAction != FileTreeRename || m.Edit == (Item{}) {
		return false
	}
	k, ok := m.keys.lookup(m.Edit)
	return ok && k != "" && m.VisibleAncestor(k, &m.open) == k
}

// NaturalCompareFiles compares names by digit-run magnitude without integer
// overflow. Non-digit bytes retain lexical order; equal runs keep stable order.
func NaturalCompareFiles(a, b string) int { return filetreecore.NaturalCompare(a, b) }
