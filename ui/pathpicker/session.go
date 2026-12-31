package pathpicker

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
)

func (v *view) pathMissing() bool {
	return !v.sess.offerCreate && v.sess.target.NotFound && strings.TrimSpace(v.sess.buildText) != ""
}

func (v *view) creationHint() bool {
	return v.sess.target.WillCreate || v.sess.offerCreate && v.sess.target.Path != ""
}

func relativeBaseFor(path string, style pathcore.Style) string {
	if strings.TrimSpace(path) != "" && !pathcore.IsAbsolute(path, style) {
		return "."
	}
	return ""
}

type resolvedTarget = pathcore.ResolvedTarget

var emptyListing = listing{firstSelectable: -1}

type pickerSession struct {
	style pathcore.Style
	parts pathcore.InputParts
	*listing
	hiddenCount int
	activeIdx   int
	target      resolvedTarget
	buildText   string
	offerCreate bool
}

func (sess *pickerSession) resolveEditorEdit(ed *ui.TextInputElement, h *binding, inline, allowDrill bool) {
	state := h.state
	if state.inputText == state.lastInputText {
		return
	}
	start, end := ed.TextSelection()
	if allowDrill && state.canActivate() && sess.listing == state.listing && start == end &&
		end == utf8.RuneCountInString(state.inputText) &&
		(sess.parts.Query != "" || state.activeRowManual) {
		if _, ok := pathcore.DetectInsertedDrillChar(sess.buildText, state.inputText, len(state.inputText), sess.style, true); ok {
			if folder := sess.activeFolder(); folder != "" {
				h.jump(folder, sess.style)
				return
			}
		}
	}
	// Replacing a relative edit with an absolute path also changes its base.
	if state.relativeBaseDir != "" && pathcore.IsAbsolute(state.inputText, sess.style) {
		h.undoText, h.undoBase, h.undoJump = sess.buildText, state.relativeBaseDir, state.inputText
	}
	state.resolveLiteralEdit(inline)
}

func (state *State) resolveLiteralEdit(inline bool) {
	if state.inputText != state.lastInputText {
		state.lastInputText = state.inputText
		if inline {
			state.popupDismissed = false
			state.dismissedText = ""
		}
	}
}

func prepareSession(state *State, o Options, homePath string, shortcuts, favs []Place, isInlineInput bool) pickerSession {
	style := state.ensureInitialized(o, homePath, shortcuts, isInlineInput)

	state.resolveLiteralEdit(isInlineInput)

	// Preserve the base directory anchored at the start of a relative path edit so
	// repeated builds resolve "sub/a" and "sub/" idempotently without drifting.
	splitBase := state.currentDir
	if strings.TrimSpace(state.inputText) != "" && !pathcore.IsAbsolute(state.inputText, style) {
		if state.relativeBaseDir == "" {
			if isInlineInput || !strings.HasPrefix(state.inputText, pathcore.WithTrailingSep(state.currentDir, style)) {
				state.relativeBaseDir = state.currentDir
			} else {
				state.relativeBaseDir = "."
			}
		}
		splitBase = state.relativeBaseDir
	} else {
		state.relativeBaseDir = ""
	}

	parts := pathcore.SplitInput(state.inputText, splitBase, style)
	// A dialog confirmation may already have updated currentDir without
	// changing the owner of the listing or its last error.
	if parts.Dir != "" {
		state.discardOtherDirectory(parts.Dir, style)
		if !pathcore.EqualPath(parts.Dir, state.currentDir, style) {
			state.currentDir = parts.Dir
			state.resetSelection()
			state.invalidateCreate(true)
		}
	}

	// Request directory load when the browsed directory is unloaded or when hidden
	// visibility upgrades past a remote snapshot fetched with IncludeHidden: false.
	needHidden := pathcore.ShouldRevealHidden(state.showHidden, parts.Query)
	if o.OnLoadDirectory != nil && state.dir.NeedsLoad(parts.Dir, style, needHidden) {
		state.requestDirectory(parts.Dir, style, needHidden, false, o.OnLoadDirectory)
	}

	if len(state.entries) > 0 && state.cache.EntryStyle() != style {
		state.setEntries(state.entries, style)
	}

	if state.createdHiddenPath != state.activeRowPath || state.showHidden {
		state.createdHiddenPath = ""
	}
	rows := &emptyListing
	hiddenCount := 0
	if state.dir.Status == pathcore.LoadReady && pathcore.EqualPath(state.dir.LoadedDir, parts.Dir, style) {
		rows, hiddenCount = state.filterEntries(parts.Query, o, favs, style)
		if state.pendingReturnPath != "" && pathcore.EqualPath(state.pendingReturnDir, parts.Dir, style) {
			if parts.Query == "" {
				if idx := state.findSelectableItemByPath(rows, state.pendingReturnPath, style); idx >= 0 {
					state.activeRowPath = rows.itemAt(idx).Entry.Path
					state.activeRowKey = rows.rowKeys[idx]
					state.activeListing = rows
					state.activeRowManual = true
					state.scrollToActive = true
				}
			}
			state.pendingReturnPath, state.pendingReturnDir = "", ""
		}
	}

	// Resolve active highlight index deterministically:
	// 1. Keep manual selection if still present and selectable.
	// 2. When filtering with a non-empty query, auto-highlight the top selectable match
	//    so Tab drills into it and Enter confirms it immediately.
	// 3. Clearing the filter also clears its automatic choice.
	resolveActive := func() int {
		if state.activeRowKey != "" && rows == state.activeListing {
			if _, idx, ok := rows.itemByKey(state.activeRowKey); ok && rows.items[idx].Selectable {
				return idx
			}
		}
		return state.findSelectableItemByPath(rows, state.activeRowPath, style)
	}
	activeIdx := -1
	if state.dir.Status == pathcore.LoadLoading && state.dir.RetainedListing && state.activeRowManual {
		// Revalidate the previous selection when the refreshed listing is ready.
	} else if idx := resolveActive(); state.activeRowManual && idx >= 0 {
		activeIdx = idx
		state.activeRowPath = rows.itemAt(idx).Entry.Path
		state.activeRowKey = rows.rowKeys[idx]
		state.activeListing = rows
	} else {
		state.activeRowPath = ""
		state.activeRowKey = ""
		state.activeListing = nil
		state.activeRowManual = false
		if parts.Query != "" {
			first := state.findSelectableItemByPath(rows, parts.FullTarget, style)
			if first < 0 {
				first = rows.firstSelectable
			}
			if first >= 0 {
				activeIdx = first
				state.activeRowPath = rows.itemAt(first).Entry.Path
				state.activeRowKey = rows.rowKeys[first]
				state.activeListing = rows
			}
		}
	}

	targetIdx := activeIdx
	if isInlineInput && state.popupDismissed && state.dismissedText == state.inputText {
		// A dismissed suggestion cannot override the path still in the editor.
		targetIdx = state.findSelectableItemByPath(rows, parts.FullTarget, style)
	}
	target := resolveTarget(state, o, style, parts, rows, targetIdx)
	return pickerSession{
		style:       style,
		parts:       parts,
		listing:     rows,
		hiddenCount: hiddenCount,
		activeIdx:   activeIdx,
		target:      target,
		buildText:   state.inputText,
	}
}

func resolveTarget(
	state *State,
	o Options,
	style pathcore.Style,
	parts pathcore.InputParts,
	rows *listing,
	activeIdx int,
) resolvedTarget {
	in := pathcore.TargetInput{
		Status:       state.dir.Status,
		FileMode:     o.Mode == ModeFile,
		CreatePolicy: o.CreatePolicy.toCore(),
		Style:        style,
		Parts:        parts,
	}
	if strings.TrimSpace(state.inputText) == "" {
		// The fallback browsing directory is not a typed creation request.
		in.CreatePolicy = pathcore.CreateForbidden
	}
	if activeIdx >= 0 && activeIdx < len(rows.items) {
		it := rows.itemAt(activeIdx)
		in.HasActive = true
		in.ActivePath = it.Entry.Path
		in.ActiveName = it.Entry.Name
		in.ActiveIsDir = it.Entry.IsDir
		in.ActiveSelectable = it.Selectable
	} else if parts.Query != "" && state.dir.Status != pathcore.LoadLoading &&
		state.dir.Status != pathcore.LoadPermissionDenied &&
		state.dir.Status != pathcore.LoadError &&
		state.dir.Status != pathcore.LoadNotFound {
		// Check the complete unfiltered sibling set before marking a typed name as
		// creatable so an existing file or disabled directory never triggers WillCreate.
		if existing, exists := state.findExistingSibling(parts.Query, parts.Dir, style); exists {
			in.HasExistingSibling = true
			in.ExistingName = existing.Name
			in.ExistingIsDir = existing.IsDir
		}
	}
	return pathcore.ResolveTarget(in)
}

func confirmItem(h *binding, style pathcore.Style, targetPath string, isDir bool, willCreate bool, isInlineInput bool) {
	norm := pathcore.Normalize(targetPath, style)
	if norm == "" || !h.editable() || !h.state.canActivate() {
		return
	}
	state := h.state
	if isInlineInput {
		state.relativeBaseDir = relativeBaseFor(norm, style)
		state.inputText = norm
		state.lastInputText = norm
		state.popupOpen = false
		state.popupDismissed = true
		state.dismissedText = norm
	} else if state.currentDir != "" {
		next := pathcore.WithTrailingSep(state.currentDir, style)
		state.relativeBaseDir = relativeBaseFor(next, style)
		state.inputText = next
		state.lastInputText = next
		state.setCaretToEnd(next)
	}
	if h.onConfirm != nil {
		h.onConfirm(ConfirmEvent{
			Path:       norm,
			Name:       pathcore.BaseName(norm, style),
			IsDir:      isDir,
			WillCreate: willCreate,
		})
	}
}
