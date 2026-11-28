package pathpicker

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
)

type resolvedTarget struct {
	path        string
	name        string
	isDir       bool
	canConfirm  bool
	willCreate  bool
	notFound    bool
	enterDrills bool
	drillPath   string
}

type pickerSession struct {
	style       pathcore.Style
	parts       pathcore.InputParts
	items       []rankedItem
	hiddenCount int
	activeIdx   int
	target      resolvedTarget
	buildText   string
}

func (state *State) resolveEdit(style pathcore.Style, isInlineInput bool, load func(LoadRequest)) {
	if state.inputText == state.lastInputText {
		return
	}
	// Detect character-level slash drill-down (e.g. typing '/' after filtering a folder).
	typedSep := strings.HasSuffix(state.inputText, "/") || (style == pathcore.StyleWindows && strings.HasSuffix(state.inputText, `\`))
	if typedSep && len(state.inputText) == len(state.lastInputText)+1 &&
		strings.HasPrefix(state.inputText, state.lastInputText) &&
		state.lastActiveFolderPath != "" &&
		(state.lastQuery != "" || state.lastHadManualActive) {
		next := pathcore.WithTrailingSep(state.lastActiveFolderPath, style)
		state.inputText = next
		state.lastInputText = next
		state.setCaretToEnd(next)
		state.navigateTo(state.lastActiveFolderPath, style, false, false, load)
	} else {
		state.lastInputText = state.inputText
		if isInlineInput {
			state.popupDismissed = false
			state.dismissedText = ""
		}
	}
}

func prepareSession(state *State, o Options, isInlineInput bool) pickerSession {
	style := state.ensureInitialized(o, isInlineInput)

	state.resolveEdit(style, isInlineInput, o.OnLoadDirectory)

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
	if parts.Dir != "" && o.OnLoadDirectory != nil {
		sameLoaded := pathcore.EqualPath(parts.Dir, state.loadedDir, style)
		loadedCovers := sameLoaded && state.status != LoadIdle &&
			(state.status != LoadReady || !needHidden || state.loadedIncludeHidden)
		inFlightCovers := state.activeLoadReq != 0 &&
			pathcore.EqualPath(parts.Dir, state.requestedDir, style) &&
			(!needHidden || state.requestedIncludeHidden)
		if !loadedCovers && !inFlightCovers {
			state.requestDirectory(parts.Dir, style, needHidden, false, o.OnLoadDirectory)
		}
	}

	if len(state.entries) > 0 && state.entryStyle != style {
		state.setEntries(state.entries, style)
	}

	var items []rankedItem
	hiddenCount := 0
	if state.status == LoadReady && pathcore.EqualPath(state.loadedDir, parts.Dir, style) {
		items, hiddenCount = state.filterEntries(parts.Query, o, style)
		if state.pendingReturnPath != "" {
			if parts.Query == "" {
				if idx := state.findCachedItemByPath(items, state.pendingReturnPath, style); idx >= 0 && items[idx].selectable {
					state.activeRowPath = items[idx].entry.Path
					state.activeRowManual = true
					state.scrollToActive = true
				}
			}
			state.pendingReturnPath = ""
		}
	} else if state.status != LoadIdle && state.status != LoadLoading {
		state.pendingReturnPath = ""
	}

	// Resolve active highlight index deterministically:
	// 1. Keep manual selection if still present and selectable.
	// 2. When filtering with a non-empty query, auto-highlight the top selectable match
	//    so Tab drills into it and Enter confirms it immediately.
	// 3. When query is empty and nothing is manually highlighted, leave activeIdx = -1
	//    in ModeDirectory so Enter targets the current directory itself.
	activeIdx := -1
	if idx := state.findCachedItemByPath(items, state.activeRowPath, style); idx >= 0 && items[idx].selectable {
		activeIdx = idx
	} else {
		state.activeRowPath = ""
		state.activeRowManual = false
		if parts.Query != "" {
			if first := firstSelectableIndex(items); first >= 0 {
				activeIdx = first
				state.activeRowPath = items[first].entry.Path
			}
		}
	}

	// Snapshot active folder for character-typed '/' drill-down on the next input delta.
	state.lastQuery = parts.Query
	state.lastHadManualActive = state.activeRowManual
	if activeIdx >= 0 && items[activeIdx].entry.IsDir {
		state.lastActiveFolderPath = items[activeIdx].entry.Path
	} else {
		state.lastActiveFolderPath = ""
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
	// Blocked while loading or on permission/load errors.
	switch state.status {
	case LoadLoading, LoadPermissionDenied, LoadError:
		return resolvedTarget{
			path:       parts.FullTarget,
			name:       pathcore.BaseName(parts.FullTarget, style),
			isDir:      o.Mode == ModeDirectory,
			canConfirm: false,
		}
	case LoadNotFound:
		name := pathcore.BaseName(parts.FullTarget, style)
		if o.Mode == ModeDirectory && o.CreatePolicy == CreateAuto && parts.FullTarget != "" &&
			pathcore.ValidateEntryName(name, nil, style) == pathcore.NameOK {
			return resolvedTarget{
				path:       parts.FullTarget,
				name:       name,
				isDir:      true,
				canConfirm: true,
				willCreate: true,
			}
		}
		return resolvedTarget{
			path:       parts.FullTarget,
			name:       name,
			isDir:      o.Mode == ModeDirectory,
			canConfirm: false,
			notFound:   true,
		}
	}

	// Active highlighted row takes priority.
	if activeIdx >= 0 && activeIdx < len(items) {
		it := items[activeIdx]
		if o.Mode == ModeDirectory {
			return resolvedTarget{
				path:       it.entry.Path,
				name:       it.entry.Name,
				isDir:      true,
				canConfirm: it.selectable,
			}
		}
		// ModeFile: files confirm directly; folders drill in on Enter/Tab.
		if it.entry.IsDir {
			return resolvedTarget{
				path:        it.entry.Path,
				name:        it.entry.Name,
				isDir:       true,
				canConfirm:  false,
				enterDrills: true,
				drillPath:   it.entry.Path,
			}
		}
		return resolvedTarget{
			path:       it.entry.Path,
			name:       it.entry.Name,
			isDir:      false,
			canConfirm: it.selectable,
		}
	}

	// Empty query with no child highlighted targets the current directory in ModeDirectory.
	if parts.Query == "" {
		if o.Mode == ModeDirectory && parts.Dir != "" {
			return resolvedTarget{
				path:       parts.Dir,
				name:       pathcore.BaseName(parts.Dir, style),
				isDir:      true,
				canConfirm: state.status == LoadReady || state.status == LoadIdle,
			}
		}
		return resolvedTarget{
			path:       parts.Dir,
			name:       pathcore.BaseName(parts.Dir, style),
			isDir:      false,
			canConfirm: false,
		}
	}

	// Check the complete unfiltered sibling set before marking a typed name as
	// creatable so an existing file or disabled directory never triggers WillCreate.
	query := parts.Query
	if style == pathcore.StyleWindows {
		query = strings.TrimSpace(query)
	}
	if existing, exists := state.findExistingSibling(query, parts.Dir, style); exists {
		return resolvedTarget{
			path:       parts.FullTarget,
			name:       existing.Name,
			isDir:      existing.IsDir,
			canConfirm: false,
			willCreate: false,
			notFound:   false,
		}
	}

	if o.Mode == ModeDirectory && o.CreatePolicy == CreateAuto && pathcore.ValidateEntryName(query, nil, style) == pathcore.NameOK {
		return resolvedTarget{
			path:       parts.FullTarget,
			name:       query,
			isDir:      true,
			canConfirm: true,
			willCreate: true,
		}
	}
	return resolvedTarget{
		path:       parts.FullTarget,
		name:       query,
		isDir:      o.Mode == ModeDirectory,
		canConfirm: false,
		notFound:   true,
	}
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
