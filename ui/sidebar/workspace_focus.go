package sidebar

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash/fnv"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

type workspaceDragKind uint8

const (
	workspaceDragNone workspaceDragKind = iota
	workspaceDragProject
	workspaceDragWorktree
	workspaceDragSession
)

// workspaceNodeID identifies a project, worktree, or session row by its full
// container path so duplicate item IDs across different worktrees or projects
// never collide in focus tracking, drag polling, virtual pinning, or settles,
// and an empty worktree ID never aliases a direct project session.
type workspaceNodeID struct {
	kind        workspaceDragKind
	projectID   string
	worktreeID  string
	hasWorktree bool
	itemID      string
}

func (id workspaceNodeID) valid() bool {
	return id.kind != workspaceDragNone
}

func workspaceProjectNodeID(projectID string) workspaceNodeID {
	return workspaceNodeID{
		kind:      workspaceDragProject,
		projectID: projectID,
		itemID:    projectID,
	}
}

func workspaceWorktreeNodeID(projectID, worktreeID string) workspaceNodeID {
	return workspaceNodeID{
		kind:        workspaceDragWorktree,
		projectID:   projectID,
		worktreeID:  worktreeID,
		hasWorktree: true,
		itemID:      worktreeID,
	}
}

func workspaceSessionNodeID(projectID, worktreeID string, hasWorktree bool, sessionID string) workspaceNodeID {
	return workspaceNodeID{
		kind:        workspaceDragSession,
		projectID:   projectID,
		worktreeID:  worktreeID,
		hasWorktree: hasWorktree,
		itemID:      sessionID,
	}
}

func (id workspaceNodeID) rowKey() string {
	switch id.kind {
	case workspaceDragProject:
		return workspaceProjectKey(id.projectID)
	case workspaceDragWorktree:
		return workspaceWorktreeKey(id.projectID, id.worktreeID)
	case workspaceDragSession:
		return workspaceSessionKey(id.projectID, id.worktreeID, id.hasWorktree, id.itemID)
	default:
		return ""
	}
}

type workspaceNavMove uint8

const (
	workspaceNavNone workspaceNavMove = iota
	workspaceNavNext
	workspaceNavPrev
	workspaceNavFirst
	workspaceNavLast
	workspaceNavForth
	workspaceNavBack
)

type workspaceFocusSlot struct {
	handle    *ui.Handle
	key       workspaceNodeID
	parentKey workspaceNodeID
	rowIdx    int
}

type workspaceFocusState struct {
	pool            *handlepool.Pool
	slots           []workspaceFocusSlot
	boundCount      int
	key             workspaceNodeID
	parentKey       workspaceNodeID
	lastRowIdx      int
	inChildAction   bool
	hadFocusWithin  bool
	keyboardVisible bool
	// pendingKey bridges multi-pass builds within one frame: a newly mounted
	// row focused in pass 1 does not yet have its committed parent pointer in
	// pass 2, so treeRoot.FocusWithin() transiently reports false until commit.
	pendingKey    workspaceNodeID
	pendingReveal bool
}

// Close returns pooled row handles when the workspace tree unmounts.
func (f *workspaceFocusState) Close() error {
	for i := range f.slots {
		if f.slots[i].handle != nil {
			f.pool.Put(*f.slots[i].handle)
		}
	}
	clear(f.slots)
	f.slots = nil
	f.boundCount = 0
	return nil
}

func (f *workspaceFocusState) syncFromPreviousFrame(c *ui.Context, treeFocusWithin bool) {
	if !treeFocusWithin {
		f.inChildAction = false
		f.boundCount = 0
		return
	}
	for i := 0; i < f.boundCount; i++ {
		s := &f.slots[i]
		if s.handle == nil {
			continue
		}
		if s.handle.Focused(c) {
			f.key = s.key
			f.parentKey = s.parentKey
			f.lastRowIdx = s.rowIdx
			f.inChildAction = false
			break
		}
		if s.handle.FocusWithin(c) {
			f.key = s.key
			f.parentKey = s.parentKey
			f.lastRowIdx = s.rowIdx
			f.inChildAction = true
			break
		}
	}
	f.boundCount = 0
}

func (f *workspaceFocusState) bind(c *ui.Context, row ui.Element, key, parentKey workspaceNodeID, rowIdx int) {
	idx := f.boundCount
	if idx == len(f.slots) {
		h := handlepool.For(c).Take()
		f.slots = append(f.slots, workspaceFocusSlot{handle: &h})
	}
	s := &f.slots[idx]
	s.key = key
	s.parentKey = parentKey
	s.rowIdx = rowIdx
	row.Bind(s.handle)
	f.boundCount = idx + 1
}

type workspaceRowBuild struct {
	virtual              bool
	navPos               int
	totalNavigable       int
	rowIdx               int
	projectIdx           int
	worktreeIdx          int
	sessionIdx           int
	staticY              float32
	parentKey            workspaceNodeID
	wantFocusKey         workspaceNodeID
	wantFocusReveal      bool
	focus                *workspaceFocusState
	navMove              workspaceNavMove
	prevFocusKey         workspaceNodeID
	hadFocusWithin       bool
	pendingRowFocused    *bool
	drag                 *workspaceDragFrame
	recordProjectToggle  func(projectID string, expanded bool)
	recordWorktreeToggle func(projectID, worktreeID string, expanded bool)
}

func workspaceSessionInteractive(parentDisabled bool, sess *WorkspaceSession) bool {
	return !parentDisabled && !sess.Disabled && !sess.Exiting
}

func workspaceCleanKeyPart(raw string) bool {
	if len(raw) > 48 || strings.ContainsAny(raw, "\x00\r\n{}") {
		return false
	}
	for i := range len(raw) {
		if raw[i] < 0x20 || raw[i] == 0x7f {
			return false
		}
	}
	return true
}

func workspaceHashParts(prefix string, parts ...string) string {
	h := fnv.New128a()
	var lenBuf [8]byte
	for _, part := range parts {
		binary.LittleEndian.PutUint64(lenBuf[:], uint64(len(part)))
		_, _ = h.Write(lenBuf[:])
		_, _ = h.Write([]byte(part))
	}
	var sum [16]byte
	return prefix + hex.EncodeToString(h.Sum(sum[:0]))
}

func workspaceSafeKey(prefix, raw string) string {
	if len(raw) > 0 && workspaceCleanKeyPart(raw) {
		return prefix + "k-" + raw
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(raw))
	return fmt.Sprintf("%sh-%016x", prefix, h.Sum64())
}

func workspaceProjectKey(id string) string {
	return workspaceSafeKey("p:", id)
}

func workspaceWorktreeKey(projectID, worktreeID string) string {
	if workspaceCleanKeyPart(projectID) && workspaceCleanKeyPart(worktreeID) {
		return "w:k-" + strconv.Itoa(len(projectID)) + ":" + projectID + "/" + worktreeID
	}
	return workspaceHashParts("w:h-", projectID, worktreeID)
}

func workspaceSessionKey(projectID, worktreeID string, hasWorktree bool, sessionID string) string {
	if !hasWorktree {
		if workspaceCleanKeyPart(projectID) && workspaceCleanKeyPart(sessionID) {
			return "s:d-" + strconv.Itoa(len(projectID)) + ":" + projectID + "/" + sessionID
		}
		return workspaceHashParts("s:dh-", projectID, sessionID)
	}
	if workspaceCleanKeyPart(projectID) && workspaceCleanKeyPart(worktreeID) && workspaceCleanKeyPart(sessionID) {
		return "s:w-" + strconv.Itoa(len(projectID)) + ":" + projectID + "/" + strconv.Itoa(len(worktreeID)) + ":" + worktreeID + "/" + sessionID
	}
	return workspaceHashParts("s:wh-", projectID, worktreeID, sessionID)
}

func attachWorkspaceNavigableRow(
	c *ui.Context,
	tree ui.TreeParts,
	rb *workspaceRowBuild,
	nodeID workspaceNodeID,
	rowKey string,
	open *bool,
	isBranch bool,
) (part ui.TreeItemParts, row ui.Element, focusVisible bool) {
	c.Key(rowKey)
	if rb.virtual {
		row = ui.ButtonBase(c).Role(ui.RoleTreeItem).Justify(ui.Start)
		if isBranch && open != nil {
			row.Expanded(*open)
		}
		if rb.navPos > 0 && rb.totalNavigable > 0 {
			row.PositionInSet(rb.navPos, rb.totalNavigable)
		}
	} else {
		part = tree.Item(open)
		row = part.Row
	}
	if rb.focus != nil {
		rb.focus.bind(c, row, nodeID, rb.parentKey, rb.rowIdx)
		if rb.wantFocusKey == nodeID {
			if rb.wantFocusReveal {
				row.Focus()
			} else {
				row.Focus(ui.FocusOptions{PreventScroll: true})
			}
		}
		if row.Focused() {
			rb.focus.key = nodeID
			rb.focus.parentKey = rb.parentKey
			rb.focus.lastRowIdx = rb.rowIdx
			rb.focus.inChildAction = false
			if rb.pendingRowFocused != nil && rb.focus.pendingKey == nodeID {
				*rb.pendingRowFocused = true
			}
			switch {
			case rb.navMove != workspaceNavNone || row.FocusVisible():
				rb.focus.keyboardVisible = true
			case row.Pressed() || !rb.hadFocusWithin || rb.prevFocusKey != nodeID:
				rb.focus.keyboardVisible = false
			}
		}
		focusVisible = row.FocusVisible() || (row.Focused() && rb.focus.keyboardVisible)
	} else {
		focusVisible = row.FocusVisible()
	}
	return part, row, focusVisible
}

func workspacePollVirtualNavMove(treeRoot ui.Element, rtl, disabled bool) workspaceNavMove {
	if disabled {
		return workspaceNavNone
	}
	backKey, forthKey := ui.KeyLeft, ui.KeyRight
	if rtl {
		backKey, forthKey = ui.KeyRight, ui.KeyLeft
	}
	// Register every shortcut unconditionally so no frame ever drops a
	// registration when another key fired in the same build.
	hitDown := treeRoot.Shortcut(0, ui.KeyDown)
	hitUp := treeRoot.Shortcut(0, ui.KeyUp)
	hitHome := treeRoot.Shortcut(0, ui.KeyHome)
	hitEnd := treeRoot.Shortcut(0, ui.KeyEnd)
	hitForth := treeRoot.Shortcut(0, forthKey)
	hitBack := treeRoot.Shortcut(0, backKey)
	switch {
	case hitDown:
		return workspaceNavNext
	case hitUp:
		return workspaceNavPrev
	case hitHome:
		return workspaceNavFirst
	case hitEnd:
		return workspaceNavLast
	case hitForth:
		return workspaceNavForth
	case hitBack:
		return workspaceNavBack
	default:
		return workspaceNavNone
	}
}

func workspaceFirstNavigableSession(projectID, worktreeID string, hasWorktree bool, sessions []WorkspaceSession, parentDisabled bool) (workspaceNodeID, bool) {
	if parentDisabled {
		return workspaceNodeID{}, false
	}
	for si := range sessions {
		if workspaceSessionInteractive(false, &sessions[si]) {
			return workspaceSessionNodeID(projectID, worktreeID, hasWorktree, sessions[si].ID), true
		}
	}
	return workspaceNodeID{}, false
}

func workspaceLastNavigableSession(projectID, worktreeID string, hasWorktree bool, sessions []WorkspaceSession, parentDisabled bool) (workspaceNodeID, bool) {
	if parentDisabled {
		return workspaceNodeID{}, false
	}
	for si := len(sessions) - 1; si >= 0; si-- {
		if workspaceSessionInteractive(false, &sessions[si]) {
			return workspaceSessionNodeID(projectID, worktreeID, hasWorktree, sessions[si].ID), true
		}
	}
	return workspaceNodeID{}, false
}

func workspaceFirstNavigableKey(projects []WorkspaceProject, treeDisabled bool, o WorkspaceTreeOptions) (workspaceNodeID, bool) {
	for pi := range projects {
		proj := &projects[pi]
		projDisabled := treeDisabled || proj.Disabled
		if !projDisabled {
			return workspaceProjectNodeID(proj.ID), true
		}
		if !*workspaceProjectOpen(proj) {
			continue
		}
		// Disabled projects disable all descendants.
	}
	return workspaceNodeID{}, false
}

func workspaceLastNavigableKey(projects []WorkspaceProject, treeDisabled bool, o WorkspaceTreeOptions) (workspaceNodeID, bool) {
	for pi := len(projects) - 1; pi >= 0; pi-- {
		proj := &projects[pi]
		projDisabled := treeDisabled || proj.Disabled
		if projDisabled {
			continue
		}
		if *workspaceProjectOpen(proj) {
			if o.ShowWorktrees && len(proj.Worktrees) > 0 {
				for wi := len(proj.Worktrees) - 1; wi >= 0; wi-- {
					wt := &proj.Worktrees[wi]
					if wt.Disabled {
						continue
					}
					if len(wt.Sessions) > 0 && *workspaceWorktreeOpen(wt) {
						if k, ok := workspaceLastNavigableSession(proj.ID, wt.ID, true, wt.Sessions, false); ok {
							return k, true
						}
					}
					return workspaceWorktreeNodeID(proj.ID, wt.ID), true
				}
			} else if len(proj.Worktrees) > 0 {
				for wi := len(proj.Worktrees) - 1; wi >= 0; wi-- {
					wt := &proj.Worktrees[wi]
					if k, ok := workspaceLastNavigableSession(proj.ID, wt.ID, true, wt.Sessions, wt.Disabled); ok {
						return k, true
					}
				}
			} else if k, ok := workspaceLastNavigableSession(proj.ID, "", false, proj.Sessions, false); ok {
				return k, true
			}
		}
		return workspaceProjectNodeID(proj.ID), true
	}
	return workspaceNodeID{}, false
}

func workspaceApplyVirtualNavMove(
	projects []WorkspaceProject,
	treeDisabled bool,
	o WorkspaceTreeOptions,
	currentKey workspaceNodeID,
	move workspaceNavMove,
) (targetKey workspaceNodeID, moved, toggled bool) {
	if treeDisabled || move == workspaceNavNone {
		return currentKey, false, false
	}
	switch move {
	case workspaceNavFirst:
		if k, ok := workspaceFirstNavigableKey(projects, treeDisabled, o); ok {
			return k, k != currentKey, false
		}
		return currentKey, false, false
	case workspaceNavLast:
		if k, ok := workspaceLastNavigableKey(projects, treeDisabled, o); ok {
			return k, k != currentKey, false
		}
		return currentKey, false, false
	case workspaceNavNext, workspaceNavPrev:
		if !currentKey.valid() {
			if move == workspaceNavNext {
				if k, ok := workspaceFirstNavigableKey(projects, treeDisabled, o); ok {
					return k, true, false
				}
			} else if k, ok := workspaceLastNavigableKey(projects, treeDisabled, o); ok {
				return k, true, false
			}
			return currentKey, false, false
		}
		foundCurrent := false
		var prevNav workspaceNodeID
		visit := func(key workspaceNodeID) (done bool, result workspaceNodeID) {
			if foundCurrent {
				return true, key
			}
			if key == currentKey {
				if move == workspaceNavPrev {
					if prevNav.valid() {
						return true, prevNav
					}
					return true, currentKey
				}
				foundCurrent = true
				return false, workspaceNodeID{}
			}
			prevNav = key
			return false, workspaceNodeID{}
		}
		for pi := range projects {
			proj := &projects[pi]
			projDisabled := treeDisabled || proj.Disabled
			if projDisabled {
				continue
			}
			if done, res := visit(workspaceProjectNodeID(proj.ID)); done {
				return res, res != currentKey, false
			}
			if !*workspaceProjectOpen(proj) {
				continue
			}
			if o.ShowWorktrees && len(proj.Worktrees) > 0 {
				for wi := range proj.Worktrees {
					wt := &proj.Worktrees[wi]
					if wt.Disabled {
						continue
					}
					if done, res := visit(workspaceWorktreeNodeID(proj.ID, wt.ID)); done {
						return res, res != currentKey, false
					}
					if len(wt.Sessions) == 0 || !*workspaceWorktreeOpen(wt) {
						continue
					}
					for si := range wt.Sessions {
						if !workspaceSessionInteractive(false, &wt.Sessions[si]) {
							continue
						}
						if done, res := visit(workspaceSessionNodeID(proj.ID, wt.ID, true, wt.Sessions[si].ID)); done {
							return res, res != currentKey, false
						}
					}
				}
				continue
			}
			if len(proj.Worktrees) > 0 {
				for wi := range proj.Worktrees {
					wt := &proj.Worktrees[wi]
					if wt.Disabled {
						continue
					}
					for si := range wt.Sessions {
						if !workspaceSessionInteractive(false, &wt.Sessions[si]) {
							continue
						}
						if done, res := visit(workspaceSessionNodeID(proj.ID, wt.ID, true, wt.Sessions[si].ID)); done {
							return res, res != currentKey, false
						}
					}
				}
				continue
			}
			for si := range proj.Sessions {
				if !workspaceSessionInteractive(false, &proj.Sessions[si]) {
					continue
				}
				if done, res := visit(workspaceSessionNodeID(proj.ID, "", false, proj.Sessions[si].ID)); done {
					return res, res != currentKey, false
				}
			}
		}
		return currentKey, false, false

	case workspaceNavForth:
		for pi := range projects {
			proj := &projects[pi]
			if treeDisabled || proj.Disabled {
				continue
			}
			pKey := workspaceProjectNodeID(proj.ID)
			pOpen := workspaceProjectOpen(proj)
			if currentKey == pKey {
				if !*pOpen {
					*pOpen = true
					return currentKey, false, true
				}
				if o.ShowWorktrees && len(proj.Worktrees) > 0 {
					for wi := range proj.Worktrees {
						if !proj.Worktrees[wi].Disabled {
							return workspaceWorktreeNodeID(proj.ID, proj.Worktrees[wi].ID), true, false
						}
					}
					return currentKey, false, false
				}
				if len(proj.Worktrees) > 0 {
					for wi := range proj.Worktrees {
						wt := &proj.Worktrees[wi]
						if k, ok := workspaceFirstNavigableSession(proj.ID, wt.ID, true, wt.Sessions, wt.Disabled); ok {
							return k, true, false
						}
					}
					return currentKey, false, false
				}
				if k, ok := workspaceFirstNavigableSession(proj.ID, "", false, proj.Sessions, false); ok {
					return k, true, false
				}
				return currentKey, false, false
			}
			if !*pOpen || !o.ShowWorktrees || len(proj.Worktrees) == 0 || currentKey.projectID != proj.ID {
				continue
			}
			for wi := range proj.Worktrees {
				wt := &proj.Worktrees[wi]
				if wt.Disabled || len(wt.Sessions) == 0 {
					continue
				}
				if currentKey == workspaceWorktreeNodeID(proj.ID, wt.ID) {
					wOpen := workspaceWorktreeOpen(wt)
					if !*wOpen {
						*wOpen = true
						return currentKey, false, true
					}
					if k, ok := workspaceFirstNavigableSession(proj.ID, wt.ID, true, wt.Sessions, false); ok {
						return k, true, false
					}
					return currentKey, false, false
				}
			}
		}
		return currentKey, false, false

	case workspaceNavBack:
		for pi := range projects {
			proj := &projects[pi]
			if treeDisabled || proj.Disabled {
				continue
			}
			pKey := workspaceProjectNodeID(proj.ID)
			pOpen := workspaceProjectOpen(proj)
			if currentKey == pKey {
				if *pOpen {
					*pOpen = false
					return currentKey, false, true
				}
				return currentKey, false, false
			}
			if !*pOpen || currentKey.projectID != proj.ID {
				continue
			}
			if o.ShowWorktrees && len(proj.Worktrees) > 0 {
				for wi := range proj.Worktrees {
					wt := &proj.Worktrees[wi]
					if wt.Disabled {
						continue
					}
					wKey := workspaceWorktreeNodeID(proj.ID, wt.ID)
					if currentKey == wKey {
						wOpen := workspaceWorktreeOpen(wt)
						if len(wt.Sessions) > 0 && *wOpen {
							*wOpen = false
							return currentKey, false, true
						}
						return pKey, true, false
					}
					if len(wt.Sessions) == 0 || !*workspaceWorktreeOpen(wt) {
						continue
					}
					if !currentKey.hasWorktree || currentKey.worktreeID != wt.ID {
						continue
					}
					for si := range wt.Sessions {
						if workspaceSessionInteractive(false, &wt.Sessions[si]) && currentKey.itemID == wt.Sessions[si].ID {
							return wKey, true, false
						}
					}
				}
				continue
			}
			if len(proj.Worktrees) > 0 {
				for wi := range proj.Worktrees {
					wt := &proj.Worktrees[wi]
					if wt.Disabled || !currentKey.hasWorktree || currentKey.worktreeID != wt.ID {
						continue
					}
					for si := range wt.Sessions {
						if workspaceSessionInteractive(false, &wt.Sessions[si]) && currentKey.itemID == wt.Sessions[si].ID {
							return pKey, true, false
						}
					}
				}
				continue
			}
			if !currentKey.hasWorktree {
				for si := range proj.Sessions {
					if workspaceSessionInteractive(false, &proj.Sessions[si]) && currentKey.itemID == proj.Sessions[si].ID {
						return pKey, true, false
					}
				}
			}
		}
		return currentKey, false, false
	}
	return currentKey, false, false
}

func workspaceProjectContainsNode(proj *WorkspaceProject, id workspaceNodeID) bool {
	if id.projectID != proj.ID {
		return false
	}
	switch id.kind {
	case workspaceDragWorktree:
		for wi := range proj.Worktrees {
			if proj.Worktrees[wi].ID == id.worktreeID {
				return true
			}
		}
		return false
	case workspaceDragSession:
		if id.hasWorktree {
			for wi := range proj.Worktrees {
				if proj.Worktrees[wi].ID != id.worktreeID {
					continue
				}
				for si := range proj.Worktrees[wi].Sessions {
					if proj.Worktrees[wi].Sessions[si].ID == id.itemID {
						return true
					}
				}
			}
			return false
		}
		for si := range proj.Sessions {
			if proj.Sessions[si].ID == id.itemID {
				return true
			}
		}
	}
	return false
}

func workspaceWorktreeContainsSessionNode(projID string, wt *WorkspaceWorktree, id workspaceNodeID) bool {
	if id.kind != workspaceDragSession || !id.hasWorktree || id.projectID != projID || id.worktreeID != wt.ID {
		return false
	}
	for si := range wt.Sessions {
		if wt.Sessions[si].ID == id.itemID {
			return true
		}
	}
	return false
}

// workspaceResolveFocusKey verifies that focusKey still identifies a visible,
// navigable row. If it disappeared (collapsed ancestor, deleted, disabled,
// exiting, or switched out of ShowWorktrees), it picks a deterministic
// surviving navigable fallback: the collapsed ancestor first, then an exposed
// worktree's first session, then the nearest navigable row at or after
// lastRowIdx, else before lastRowIdx.
func workspaceResolveFocusKey(
	projects []WorkspaceProject,
	treeDisabled bool,
	o WorkspaceTreeOptions,
	focusKey workspaceNodeID,
	lastRowIdx int,
) (resolvedKey workspaceNodeID, ok bool) {
	if treeDisabled || !focusKey.valid() {
		return workspaceNodeID{}, false
	}
	rowIdx := 0
	var firstAtOrAfter workspaceNodeID
	var lastBefore workspaceNodeID
	recordNav := func(key workspaceNodeID, idx int) bool {
		if key == focusKey {
			return true
		}
		if idx >= lastRowIdx {
			if !firstAtOrAfter.valid() {
				firstAtOrAfter = key
			}
		} else {
			lastBefore = key
		}
		return false
	}

	for pi := range projects {
		proj := &projects[pi]
		projDisabled := treeDisabled || proj.Disabled
		if !projDisabled {
			if recordNav(workspaceProjectNodeID(proj.ID), rowIdx) {
				return focusKey, true
			}
		}
		rowIdx++
		if !*workspaceProjectOpen(proj) {
			continue
		}
		if o.ShowWorktrees && len(proj.Worktrees) > 0 {
			for wi := range proj.Worktrees {
				wt := &proj.Worktrees[wi]
				wtDisabled := projDisabled || wt.Disabled
				if !wtDisabled {
					if recordNav(workspaceWorktreeNodeID(proj.ID, wt.ID), rowIdx) {
						return focusKey, true
					}
				}
				rowIdx++
				if len(wt.Sessions) == 0 || !*workspaceWorktreeOpen(wt) {
					continue
				}
				if !wtDisabled {
					for si := range wt.Sessions {
						if workspaceSessionInteractive(false, &wt.Sessions[si]) {
							if recordNav(workspaceSessionNodeID(proj.ID, wt.ID, true, wt.Sessions[si].ID), rowIdx+si) {
								return focusKey, true
							}
						}
					}
				}
				rowIdx += len(wt.Sessions)
			}
			continue
		}
		if len(proj.Worktrees) > 0 {
			for wi := range proj.Worktrees {
				wt := &proj.Worktrees[wi]
				wtDisabled := projDisabled || wt.Disabled
				if !wtDisabled {
					for si := range wt.Sessions {
						if workspaceSessionInteractive(false, &wt.Sessions[si]) {
							if recordNav(workspaceSessionNodeID(proj.ID, wt.ID, true, wt.Sessions[si].ID), rowIdx+si) {
								return focusKey, true
							}
						}
					}
				}
				rowIdx += len(wt.Sessions)
			}
			continue
		}
		if !projDisabled {
			for si := range proj.Sessions {
				if workspaceSessionInteractive(false, &proj.Sessions[si]) {
					if recordNav(workspaceSessionNodeID(proj.ID, "", false, proj.Sessions[si].ID), rowIdx+si) {
						return focusKey, true
					}
				}
			}
		}
		rowIdx += len(proj.Sessions)
	}

	// Focus target is no longer visible & navigable; check collapsed ancestors first.
	for pi := range projects {
		proj := &projects[pi]
		projDisabled := treeDisabled || proj.Disabled
		if !*workspaceProjectOpen(proj) {
			if !projDisabled && workspaceProjectContainsNode(proj, focusKey) {
				return workspaceProjectNodeID(proj.ID), true
			}
			continue
		}
		if o.ShowWorktrees && len(proj.Worktrees) > 0 {
			for wi := range proj.Worktrees {
				wt := &proj.Worktrees[wi]
				wtDisabled := projDisabled || wt.Disabled
				if len(wt.Sessions) > 0 && !*workspaceWorktreeOpen(wt) {
					if !wtDisabled && workspaceWorktreeContainsSessionNode(proj.ID, wt, focusKey) {
						return workspaceWorktreeNodeID(proj.ID, wt.ID), true
					}
				}
			}
			continue
		}
		if !o.ShowWorktrees && focusKey.kind == workspaceDragWorktree && focusKey.projectID == proj.ID && len(proj.Worktrees) > 0 {
			for wi := range proj.Worktrees {
				wt := &proj.Worktrees[wi]
				if wt.ID == focusKey.worktreeID {
					wtDisabled := projDisabled || wt.Disabled
					if k, found := workspaceFirstNavigableSession(proj.ID, wt.ID, true, wt.Sessions, wtDisabled); found {
						return k, true
					}
					if !projDisabled {
						return workspaceProjectNodeID(proj.ID), true
					}
				}
			}
		}
	}

	if firstAtOrAfter.valid() {
		return firstAtOrAfter, true
	}
	if lastBefore.valid() {
		return lastBefore, true
	}
	return workspaceNodeID{}, false
}
