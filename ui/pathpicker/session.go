package pathpicker

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
)

type resolvedTarget = pathcore.ResolvedTarget

type pickerSession struct {
	style       pathcore.Style
	parts       pathcore.InputParts
	items       []rankedItem
	hiddenCount int
	activeIdx   int
	target      resolvedTarget
	buildText   string
}

func (sess *pickerSession) resolveEditorEdit(ed ui.Element, state *State, o Options, inline, allowDrill bool) {
	if state.inputText == state.lastInputText {
		return
	}
	start, end := ed.TextSelection()
	if allowDrill && start == end &&
		end == utf8.RuneCountInString(state.inputText) &&
		(sess.parts.Query != "" || state.activeRowManual) {
		if _, ok := pathcore.DetectInsertedDrillChar(sess.buildText, state.inputText, len(state.inputText), sess.style, true); ok {
			if folder := sess.activeFolder(); folder != "" {
				state.navigateTo(folder, sess.style, true, false, o.OnLoadDirectory)
				return
			}
		}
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

func prepareSession(state *State, o Options, isInlineInput bool) pickerSession {
	style := state.ensureInitialized(o, isInlineInput)

	state.resolveLiteralEdit(isInlineInput)

	// Preserve the base directory anchored at the start of a relative path edit so
	// repeated builds resolve "sub/a" and "sub/" idempotently without drifting.
	splitBase := state.currentDir
	if strings.TrimSpace(state.inputText) != "" && !pathcore.IsAbsolute(state.inputText, style) {
		if state.relativeBaseDir == "" {
			state.relativeBaseDir = state.currentDir
		}
		splitBase = state.relativeBaseDir
	} else {
		state.relativeBaseDir = ""
	}

	parts := pathcore.SplitInput(state.inputText, splitBase, style)
	if parts.Style != style {
		style = parts.Style
		state.style = style
	}

	// Keep state.currentDir aligned with the parsed base directory.
	if parts.Dir != "" && !pathcore.EqualPath(parts.Dir, state.currentDir, style) {
		state.pendingReturnPath, state.pendingReturnDir = "", ""
		state.currentDir = parts.Dir
		state.activeRowPath = ""
		state.activeRowManual = false
		state.invalidateCreate(true)
		state.listScroll = ui.ScrollState{Handle: state.listScroll.Handle}
		state.popupScroll = ui.ScrollState{Handle: state.popupScroll.Handle}
	}

	// Request directory load when the browsed directory is unloaded or when hidden
	// visibility upgrades past a remote snapshot fetched with IncludeHidden: false.
	needHidden := pathcore.ShouldRevealHidden(state.showHidden, parts.Query)
	if o.OnLoadDirectory != nil && state.dir.NeedsLoad(parts.Dir, style, needHidden) {
		state.requestDirectory(parts.Dir, style, needHidden, false, o.OnLoadDirectory)
	}

	if entries := state.cache.Entries(); len(entries) > 0 && state.cache.EntryStyle() != style {
		state.setEntries(entries, style)
	}

	var items []rankedItem
	hiddenCount := 0
	if state.dir.Status == pathcore.LoadReady && pathcore.EqualPath(state.dir.LoadedDir, parts.Dir, style) {
		items, hiddenCount = state.filterEntries(parts.Query, o, style)
		if state.pendingReturnPath != "" && pathcore.EqualPath(state.pendingReturnDir, parts.Dir, style) {
			if parts.Query == "" {
				if idx := state.findCachedItemByPath(items, state.pendingReturnPath, style); idx >= 0 && items[idx].Selectable {
					state.activeRowPath = items[idx].Entry.Path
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
	// 3. When query is empty and nothing is manually highlighted, leave activeIdx = -1
	//    in ModeDirectory so Enter targets the current directory itself.
	activeIdx := -1
	if idx := state.findCachedItemByPath(items, state.activeRowPath, style); idx >= 0 && items[idx].Selectable {
		activeIdx = idx
	} else {
		state.activeRowPath = ""
		state.activeRowManual = false
		if parts.Query != "" {
			if first := firstSelectableIndex(items); first >= 0 {
				activeIdx = first
				state.activeRowPath = items[first].Entry.Path
			}
		}
	}

	target := resolveTarget(state, o, style, parts, items, activeIdx)
	return pickerSession{
		style:       style,
		parts:       parts,
		items:       items,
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
	items []rankedItem,
	activeIdx int,
) resolvedTarget {
	in := pathcore.TargetInput{
		Status:       state.dir.Status,
		FileMode:     o.Mode == ModeFile,
		CreatePolicy: o.CreatePolicy.toCore(),
		Style:        style,
		Parts:        parts,
	}
	if activeIdx >= 0 && activeIdx < len(items) {
		it := items[activeIdx]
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

func confirmItem(state *State, o Options, style pathcore.Style, targetPath string, isDir bool, willCreate bool, isInlineInput bool) {
	norm := pathcore.Normalize(targetPath, style)
	if norm == "" {
		return
	}
	state.relativeBaseDir = ""
	if isInlineInput {
		state.inputText = norm
		state.lastInputText = norm
		state.popupOpen = false
		state.popupWasOpen = false
		state.popupDismissed = true
		state.dismissedText = norm
	} else if state.currentDir != "" {
		next := pathcore.WithTrailingSep(state.currentDir, style)
		state.inputText = next
		state.lastInputText = next
		state.setCaretToEnd(next)
	}
	if o.OnConfirm != nil {
		o.OnConfirm(ConfirmEvent{
			Path:       norm,
			Name:       pathcore.BaseName(norm, style),
			IsDir:      isDir,
			WillCreate: willCreate,
		})
	}
}
