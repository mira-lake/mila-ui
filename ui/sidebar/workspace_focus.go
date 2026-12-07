package sidebar

import (
	"fmt"
	"hash/fnv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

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
	key       string
	parentKey string
	rowIdx    int
}

type workspaceFocusState struct {
	pool            *handlepool.Pool
	slots           []workspaceFocusSlot
	boundCount      int
	key             string
	parentKey       string
	lastRowIdx      int
	inChildAction   bool
	hadFocusWithin  bool
	keyboardVisible bool
	// pendingKey bridges multi-pass builds within one frame: a newly mounted
	// row focused in pass 1 does not yet have its committed parent pointer in
	// pass 2, so treeRoot.FocusWithin() transiently reports false until commit.
	pendingKey    string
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

func (f *workspaceFocusState) bind(c *ui.Context, row ui.Element, key, parentKey string, rowIdx int) {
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
	virtual           bool
	navPos            int
	totalNavigable    int
	rowIdx            int
	parentKey         string
	wantFocusKey      string
	wantFocusReveal   bool
	focus             *workspaceFocusState
	navMove           workspaceNavMove
	prevFocusKey      string
	hadFocusWithin    bool
	pendingRowFocused *bool
}

func workspaceSessionInteractive(parentDisabled bool, sess *WorkspaceSession) bool {
	return !parentDisabled && !sess.Disabled && !sess.Exiting
}

func workspaceSafeKey(prefix, raw string) string {
	clean := len(raw) > 0 && len(raw) <= 48 && !strings.ContainsAny(raw, "\x00\r\n{}")
	if clean {
		for i := range len(raw) {
			if raw[i] < 0x20 || raw[i] == 0x7f {
				clean = false
				break
			}
		}
	}
	if clean {
		return prefix + "k-" + raw
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(raw))
	return fmt.Sprintf("%sh-%016x", prefix, h.Sum64())
}

func workspaceProjectKey(id string) string  { return workspaceSafeKey("p:", id) }
func workspaceWorktreeKey(id string) string { return workspaceSafeKey("w:", id) }
func workspaceSessionKey(id string) string  { return workspaceSafeKey("s:", id) }

func attachWorkspaceNavigableRow(
	c *ui.Context,
	tree ui.TreeParts,
	rb *workspaceRowBuild,
	key string,
	open *bool,
	isBranch bool,
) (part ui.TreeItemParts, row ui.Element, focusVisible bool) {
	c.Key(key)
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
		rb.focus.bind(c, row, key, rb.parentKey, rb.rowIdx)
		if rb.wantFocusKey == key {
			if rb.wantFocusReveal {
				row.Focus()
			} else {
				row.Focus(ui.FocusOptions{PreventScroll: true})
			}
		}
		if row.Focused() {
			rb.focus.key = key
			rb.focus.parentKey = rb.parentKey
			rb.focus.lastRowIdx = rb.rowIdx
			rb.focus.inChildAction = false
			if rb.pendingRowFocused != nil && rb.focus.pendingKey == key {
				*rb.pendingRowFocused = true
			}
			switch {
			case rb.navMove != workspaceNavNone || row.FocusVisible():
				rb.focus.keyboardVisible = true
			case row.Pressed() || !rb.hadFocusWithin || rb.prevFocusKey != key:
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

func workspaceFirstNavigableSession(sessions []WorkspaceSession, parentDisabled bool) (string, bool) {
	if parentDisabled {
		return "", false
	}
	for si := range sessions {
		if workspaceSessionInteractive(false, &sessions[si]) {
			return workspaceSessionKey(sessions[si].ID), true
		}
	}
	return "", false
}

func workspaceLastNavigableSession(sessions []WorkspaceSession, parentDisabled bool) (string, bool) {
	if parentDisabled {
		return "", false
	}
	for si := len(sessions) - 1; si >= 0; si-- {
		if workspaceSessionInteractive(false, &sessions[si]) {
			return workspaceSessionKey(sessions[si].ID), true
		}
	}
	return "", false
}

func workspaceFirstNavigableKey(projects []WorkspaceProject, treeDisabled bool, o WorkspaceTreeOptions) (string, bool) {
	for pi := range projects {
		proj := &projects[pi]
		projDisabled := treeDisabled || proj.Disabled
		if !projDisabled {
			return workspaceProjectKey(proj.ID), true
		}
		if !*workspaceProjectOpen(proj) {
			continue
		}
		// Disabled projects disable all descendants.
	}
	return "", false
}

func workspaceLastNavigableKey(projects []WorkspaceProject, treeDisabled bool, o WorkspaceTreeOptions) (string, bool) {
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
						if k, ok := workspaceLastNavigableSession(wt.Sessions, false); ok {
							return k, true
						}
					}
					return workspaceWorktreeKey(wt.ID), true
				}
			} else if len(proj.Worktrees) > 0 {
				for wi := len(proj.Worktrees) - 1; wi >= 0; wi-- {
					wt := &proj.Worktrees[wi]
					if k, ok := workspaceLastNavigableSession(wt.Sessions, wt.Disabled); ok {
						return k, true
					}
				}
			} else if k, ok := workspaceLastNavigableSession(proj.Sessions, false); ok {
				return k, true
			}
		}
		return workspaceProjectKey(proj.ID), true
	}
	return "", false
}

func workspaceApplyVirtualNavMove(
	projects []WorkspaceProject,
	treeDisabled bool,
	o WorkspaceTreeOptions,
	currentKey string,
	move workspaceNavMove,
) (targetKey string, moved, toggled bool) {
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
		if currentKey == "" {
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
		prevNav := ""
		visit := func(key string) (done bool, result string) {
			if foundCurrent {
				return true, key
			}
			if key == currentKey {
				if move == workspaceNavPrev {
					if prevNav != "" {
						return true, prevNav
					}
					return true, currentKey
				}
				foundCurrent = true
				return false, ""
			}
			prevNav = key
			return false, ""
		}
		for pi := range projects {
			proj := &projects[pi]
			projDisabled := treeDisabled || proj.Disabled
			if projDisabled {
				continue
			}
			if done, res := visit(workspaceProjectKey(proj.ID)); done {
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
					if done, res := visit(workspaceWorktreeKey(wt.ID)); done {
						return res, res != currentKey, false
					}
					if len(wt.Sessions) == 0 || !*workspaceWorktreeOpen(wt) {
						continue
					}
					for si := range wt.Sessions {
						if !workspaceSessionInteractive(false, &wt.Sessions[si]) {
							continue
						}
						if done, res := visit(workspaceSessionKey(wt.Sessions[si].ID)); done {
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
						if done, res := visit(workspaceSessionKey(wt.Sessions[si].ID)); done {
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
				if done, res := visit(workspaceSessionKey(proj.Sessions[si].ID)); done {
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
			pKey := workspaceProjectKey(proj.ID)
			pOpen := workspaceProjectOpen(proj)
			if currentKey == pKey {
				if !*pOpen {
					*pOpen = true
					return currentKey, false, true
				}
				if o.ShowWorktrees && len(proj.Worktrees) > 0 {
					for wi := range proj.Worktrees {
						if !proj.Worktrees[wi].Disabled {
							return workspaceWorktreeKey(proj.Worktrees[wi].ID), true, false
						}
					}
					return currentKey, false, false
				}
				if len(proj.Worktrees) > 0 {
					for wi := range proj.Worktrees {
						wt := &proj.Worktrees[wi]
						if k, ok := workspaceFirstNavigableSession(wt.Sessions, wt.Disabled); ok {
							return k, true, false
						}
					}
					return currentKey, false, false
				}
				if k, ok := workspaceFirstNavigableSession(proj.Sessions, false); ok {
					return k, true, false
				}
				return currentKey, false, false
			}
			if !*pOpen || !o.ShowWorktrees || len(proj.Worktrees) == 0 {
				continue
			}
			for wi := range proj.Worktrees {
				wt := &proj.Worktrees[wi]
				if wt.Disabled || len(wt.Sessions) == 0 {
					continue
				}
				if currentKey == workspaceWorktreeKey(wt.ID) {
					wOpen := workspaceWorktreeOpen(wt)
					if !*wOpen {
						*wOpen = true
						return currentKey, false, true
					}
					if k, ok := workspaceFirstNavigableSession(wt.Sessions, false); ok {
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
			pKey := workspaceProjectKey(proj.ID)
			pOpen := workspaceProjectOpen(proj)
			if currentKey == pKey {
				if *pOpen {
					*pOpen = false
					return currentKey, false, true
				}
				return currentKey, false, false
			}
			if !*pOpen {
				continue
			}
			if o.ShowWorktrees && len(proj.Worktrees) > 0 {
				for wi := range proj.Worktrees {
					wt := &proj.Worktrees[wi]
					if wt.Disabled {
						continue
					}
					wKey := workspaceWorktreeKey(wt.ID)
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
					for si := range wt.Sessions {
						if workspaceSessionInteractive(false, &wt.Sessions[si]) && currentKey == workspaceSessionKey(wt.Sessions[si].ID) {
							return wKey, true, false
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
						if workspaceSessionInteractive(false, &wt.Sessions[si]) && currentKey == workspaceSessionKey(wt.Sessions[si].ID) {
							return pKey, true, false
						}
					}
				}
				continue
			}
			for si := range proj.Sessions {
				if workspaceSessionInteractive(false, &proj.Sessions[si]) && currentKey == workspaceSessionKey(proj.Sessions[si].ID) {
					return pKey, true, false
				}
			}
		}
		return currentKey, false, false
	}
	return currentKey, false, false
}

func workspaceMatchesKey(prefix, id, key string) bool {
	if strings.HasPrefix(key, prefix+"k-") {
		return id == key[len(prefix)+2:]
	}
	return workspaceSafeKey(prefix, id) == key
}

func workspaceProjectContainsKey(proj *WorkspaceProject, key string) bool {
	if strings.HasPrefix(key, "w:") {
		for wi := range proj.Worktrees {
			if workspaceMatchesKey("w:", proj.Worktrees[wi].ID, key) {
				return true
			}
		}
		return false
	}
	if strings.HasPrefix(key, "s:") {
		for wi := range proj.Worktrees {
			for si := range proj.Worktrees[wi].Sessions {
				if workspaceMatchesKey("s:", proj.Worktrees[wi].Sessions[si].ID, key) {
					return true
				}
			}
		}
		for si := range proj.Sessions {
			if workspaceMatchesKey("s:", proj.Sessions[si].ID, key) {
				return true
			}
		}
	}
	return false
}

func workspaceWorktreeContainsSessionKey(wt *WorkspaceWorktree, key string) bool {
	if !strings.HasPrefix(key, "s:") {
		return false
	}
	for si := range wt.Sessions {
		if workspaceMatchesKey("s:", wt.Sessions[si].ID, key) {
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
	focusKey string,
	lastRowIdx int,
) (resolvedKey string, ok bool) {
	if treeDisabled || focusKey == "" {
		return "", false
	}
	rowIdx := 0
	firstAtOrAfter := ""
	lastBefore := ""
	recordNav := func(key string, idx int) bool {
		if key == focusKey {
			return true
		}
		if idx >= lastRowIdx {
			if firstAtOrAfter == "" {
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
			if recordNav(workspaceProjectKey(proj.ID), rowIdx) {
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
					if recordNav(workspaceWorktreeKey(wt.ID), rowIdx) {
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
							if recordNav(workspaceSessionKey(wt.Sessions[si].ID), rowIdx+si) {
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
							if recordNav(workspaceSessionKey(wt.Sessions[si].ID), rowIdx+si) {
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
					if recordNav(workspaceSessionKey(proj.Sessions[si].ID), rowIdx+si) {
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
			if !projDisabled && workspaceProjectContainsKey(proj, focusKey) {
				return workspaceProjectKey(proj.ID), true
			}
			continue
		}
		if o.ShowWorktrees && len(proj.Worktrees) > 0 {
			for wi := range proj.Worktrees {
				wt := &proj.Worktrees[wi]
				wtDisabled := projDisabled || wt.Disabled
				if len(wt.Sessions) > 0 && !*workspaceWorktreeOpen(wt) {
					if !wtDisabled && workspaceWorktreeContainsSessionKey(wt, focusKey) {
						return workspaceWorktreeKey(wt.ID), true
					}
				}
			}
			continue
		}
		if !o.ShowWorktrees && strings.HasPrefix(focusKey, "w:") && len(proj.Worktrees) > 0 {
			for wi := range proj.Worktrees {
				wt := &proj.Worktrees[wi]
				if workspaceMatchesKey("w:", wt.ID, focusKey) {
					wtDisabled := projDisabled || wt.Disabled
					if k, found := workspaceFirstNavigableSession(wt.Sessions, wtDisabled); found {
						return k, true
					}
					if !projDisabled {
						return workspaceProjectKey(proj.ID), true
					}
				}
			}
		}
	}

	if firstAtOrAfter != "" {
		return firstAtOrAfter, true
	}
	if lastBefore != "" {
		return lastBefore, true
	}
	return "", false
}
