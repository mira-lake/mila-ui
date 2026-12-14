package threadpanel

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ChangesPanel renders the continuous multi-file diff review inspector panel.
// Changed files start collapsed as a compact single-line list with sticky
// 34-DIP file headers; clicking a row or jumping via the index or Quick Jump
// expands its diff inline. Diff layout defaults to Unified at all widths and
// switches to Split only when the user explicitly selects Split (falling back
// temporarily to Unified while narrower than 520 DIP without losing the choice).
// At widths >= 620 DIP, a resizable file index (default 220 DIP, right or left
// via ChangesPrefs.IndexPosition) docks beside the stream unless closed via
// ChangesPrefs.IndexClosed; below 620 DIP, the docked index and its toggle
// button hide while the collapsed list and Quick Jump popover handle navigation.
// Embedded diff viewers support dual-track zero-footprint annotations: 1-click
// attach-to-chat from file menus or line selections, plus optional inline review
// notes via gutter '+' buttons and a bottom tray that occupies 0 px when empty.
// All state is caller-owned via state; ChangesPanel panics if state is nil.
func ChangesPanel(state *ChangesState, data ChangesData, o ChangesOptions) ui.Element {
	if state == nil {
		panic("threadpanel: ChangesPanel requires a non-nil *ChangesState")
	}
	mount.Bind(state, func(s *ChangesState) {
		s.jumpOpen = false
		s.jumpJustOpened = false
		s.scopeMenuOpen = false
		s.optionsMenuOpen = false
	})
	root := panelFrame()
	return root.Children(func() {
		mountSnapshot(&state.panelUpdates, ui.Current().Size(), data, o, o.Snapshot, func(d ChangesData, options ChangesOptions) { renderChangesPanel(state, d, options) })
	})
}

func renderChangesPanel(state *ChangesState, data ChangesData, o ChangesOptions) ui.Element {
	c := ui.Current()

	state.ensureDefaults()
	data.Files = dedupeChangeFiles(data.Files, data.AllowStaging)

	activeScope := changesActiveScope(data)
	if state.hasLastScope && state.lastScope != activeScope {
		closeQuickJump(state)
	}
	state.lastScope = activeScope
	state.hasLastScope = true
	if len(data.Files) == 0 || c.WindowHidden().Peek() {
		closeQuickJump(state)
	}

	tok := *theme.TokensOf().Peek()
	reduced := motion.Reduced(o.ReduceMotion).Peek()
	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}
	panelWidth := resolveChangesWidth(state, o.Width)
	canDockIndex := panelWidth >= changesDockedIndexThreshold
	indexDocked := canDockIndex && !prefs.IndexClosed
	shownIndexW, minIndexW, maxIndexW := resolveChangesIndexWidth(prefs, panelWidth)
	streamWidth := panelWidth
	if indexDocked {
		streamWidth = max(0, panelWidth-shownIndexW)
	}
	diffLayout := resolveChangesDiffLayout(streamWidth, prefs.SplitMode)
	state.DiffState.Layout = diffLayout

	dupPaths := duplicateStagedPaths(data.Files, data.AllowStaging)
	// A unique path follows moves between staging groups. If both versions
	// are present, the last explicit selection still identifies the side.
	if data.AllowStaging && state.hasSelectedStaged && !dupPaths[state.SelectedPath] {
		if file, ok := findChangeFile(data.Files, state.SelectedPath, false, false); ok {
			state.selectedStaged = file.Staged
		}
	}
	validateInlineDraft(state, data, dupPaths)
	state.syncRevisions(data.Files, data.AllowStaging, dupPaths)

	label := o.Label
	if label == "" {
		label = panelText("threadPanelChangesTitle", nil)
	}

	root := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0), style.Background(tok.Surface.Canvas)).Ref(&state.rootHandle).
		Role(ui.RoleGroup).Label(label)

	if isFinitePositive(o.Width) {
		root.Style(style.Width(o.Width))
	} else {
		readers.WatchSnapshot(root.Size().Get, func(v, _ ui.Size) {
			if isFinitePositive(v.Width) && math.Abs(float64(v.Width-state.lastPanelW)) > 0.5 {
				state.lastPanelW = v.Width
				state.Refresh()
			}
		})
	}
	if len(data.Files) > 0 {
		openJump := func() {
			defer state.Refresh()
			openQuickJump(state)
		}
		root.OnShortcut(ui.Cmd, ui.KeyP, openJump)
		if ui.Ctrl != ui.Cmd {
			root.OnShortcut(ui.Ctrl, ui.KeyP, openJump)
		}
	}

	query := fieldSignal(&state.FilterQuery)
	filtered := ui.NewMemoFunc(func() *[]ChangeFile {
		files := filterChangeFiles(data.Files, prefs.HideTests, query.Get())
		return &files
	}, nil)
	palette := icons.NewFileTypePalette(tok, tok.Text.Muted)
	parentDir := readers.UntrackValue(c.Direction)

	return root.Children(func() {
		mountBody := func() {
			ui.DynamicOn(query.Get, func(_ string) {
				renderChangesTopBar(state, prefs, data, o, activeScope, *filtered.Peek(), dupPaths, palette, panelWidth, streamWidth, canDockIndex, indexDocked, diffLayout, reduced)
			})

			if len(data.Files) == 0 {
				state.pruneSnapshotState(nil, data.AllowStaging, nil, nil)
				ui.Column().Key("empty-body").Style(style.Width(style.Fill), style.Grow(1), style.MinWidth(0), style.MinHeight(0)).Children(func() {
					renderEmptyPanelState(icons.FileDiff(), panelText("threadPanelChangesEmpty", nil), "")
				})
				if len(data.Notes) > 0 {
					renderChangesNotesTray(state, prefs, data, o, dupPaths, panelWidth >= WideSplitThreshold, reduced)
				}
				return
			}

			// Continuous collapsed-by-default stream with optional wide draggable index.
			renderStream := func() {
				ui.DynamicOn(query.Get, func(_ string) {
					activeExpanded := make(map[threadcore.ChangeEntryKey]bool)
					renderChangesStream(state, prefs, data, o, *filtered.Peek(), dupPaths, activeExpanded, palette, diffLayout, reduced)
					state.pruneSnapshotState(data.Files, data.AllowStaging, dupPaths, activeExpanded)
				})
			}
			ui.Box().Key("body-stage").Style(style.Width(style.Fill), style.Grow(1), style.MinWidth(0), style.MinHeight(0), style.Overflow(style.Clip)).Children(func() {
				if !indexDocked {
					ui.Row().Key("body-row").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
						renderStream()
					})
					return
				}

				indexOnLeft := prefs.EffectiveIndexPosition() == FilesTreeLeft
				preview, commitWidth := state.paneWidth(&prefs.IndexWidth)
				initial := prefs.IndexWidth
				shownWidth := func() float32 {
					v := preview.Get()
					if v == initial || !isFinitePositive(v) {
						return shownIndexW
					}
					return min(maxIndexW, max(minIndexW, v))
				}
				ui.Row().Key("body-row").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Direction(ui.LeftToRight).Children(func() {
					renderStreamCol := func() {
						ui.Row().Key("stream-column").Style(style.Grow(1), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Direction(parentDir).Children(func() {
							renderStream()
						})
					}
					renderIndexCol := func() {
						ui.Column().Key("index-docked").Style(style.Width(shownWidth), style.Height(style.Fill), style.NoShrink(true), style.MinWidth(0), style.MinHeight(0), style.Background(tok.Surface.Canvas)).Direction(parentDir).Children(func() {
							renderChangesIndexPane(state, prefs, data, o, query, filtered, dupPaths, palette, reduced)
						})
					}
					if indexOnLeft {
						renderIndexCol()
						renderStreamCol()
					} else {
						renderStreamCol()
						renderIndexCol()
					}
				})

				sign := float32(-1)
				if indexOnLeft {
					sign = 1
				}
				splitLabel := panelText("threadPanelChangesSplitterLabel", nil)
				seamdivider.Render(seamdivider.Options{
					Key: "changes-index-splitter",
					Ref: &state.indexDividerHandle,
					Read: func() seamdivider.Spec {
						shown := shownWidth()
						seamX := panelWidth - shown
						if sign > 0 {
							seamX = shown
						}
						return seamdivider.Spec{
							Label:        splitLabel,
							Visible:      true,
							Physical:     true,
							SeamX:        seamX,
							Sign:         sign,
							Width:        preview,
							Shown:        shown,
							Reset:        changesIndexWidth,
							DefaultWidth: changesIndexWidth,
							DragMin:      minIndexW,
							DragMax:      maxIndexW,
							MinBound:     minIndexW,
							StaticMax:    changesIndexMaxWidth,
							OnCommit: func(v float32) {
								commitWidth(v)
								state.Refresh()
								notifyChangesPrefsChange(o.OnPrefsChange, prefs)
							}}
					},
				})
			})

			if len(data.Notes) > 0 {
				renderChangesNotesTray(state, prefs, data, o, dupPaths, panelWidth >= WideSplitThreshold, reduced)
			}
		}
		if reduced {
			theme.WithReducedMotion(readers.FlagOf(prop.True), mountBody).Style(
				style.Direction(style.Vertical),
				style.Width(style.Fill),
				style.Grow(1),
				style.MinWidth(0),
				style.MinHeight(0),
			)
		} else {
			mountBody()
		}
	})
}

func openQuickJump(state *ChangesState) {
	state.jumpOpen = true
	state.jumpQuery = ""
	state.jumpSelectedID = ""
	state.jumpJustOpened = true
}

func closeQuickJump(state *ChangesState) {
	state.jumpOpen = false
	state.jumpJustOpened = false
}

func isFinitePositive(v float32) bool {
	return threadcore.IsFinitePositive(v)
}

func resolveChangesWidth(state *ChangesState, explicit float32) float32 {
	c := ui.Current()
	if isFinitePositive(explicit) {
		return explicit
	}
	boundsW := state.rootHandle.Bounds().W
	if isFinitePositive(boundsW) {
		return boundsW
	}
	if isFinitePositive(state.lastPanelW) {
		return state.lastPanelW
	}
	winW, _ := c.Size().Peek().Width, c.Size().Peek().Height
	return threadcore.ResolvePanelWidth(explicit, boundsW, state.lastPanelW, winW)
}

func resolveChangesDiffLayout(streamWidth float32, pref DiffSplitPreference) editor.DiffLayout {
	if normalizeDiffSplitPreference(pref) == DiffSplitSideBySide && streamWidth >= changesSplitMinStreamWidth {
		return editor.DiffSplit
	}
	return editor.DiffUnified
}

func renderChangesTopBar(
	state *ChangesState,
	prefs *ChangesPrefs,
	data ChangesData,
	o ChangesOptions,
	activeScope ChangeScope,
	filtered []ChangeFile,
	dupPaths map[string]bool,
	palette icons.FileTypePalette,
	panelWidth, streamWidth float32,
	canDockIndex, indexVisible bool,
	diffLayout editor.DiffLayout,
	reduced bool,
) {
	tok := *theme.TokensOf().Peek()
	scopeTriggerLabel := changesScopeTriggerText(data, activeScope)

	scopeGroups := func() []menu.MenuGroup { return buildChangesScopeMenuGroups(data, activeScope) }

	total := len(data.Files)
	reviewed := state.ReviewedCount(data.Files)
	reviewedTooltip := panelText("threadPanelChangesReviewedCount", map[string]any{
		"reviewed": reviewed,
		"total":    total,
	})
	reviewedInk := tok.Text.Muted
	if total > 0 && reviewed == total {
		reviewedInk = tok.Status.Success.Text
	}

	splitDisabled := streamWidth < changesSplitMinStreamWidth

	optionGroups := func() []menu.MenuGroup {
		return buildChangesOptionMenuGroups(state, prefs, filtered, diffLayout, splitDisabled)
	}

	ui.Row().Key("top-bar").Style(style.Width(style.Fill), style.Height(changesTopBarHeight), style.NoShrink(true), style.MinWidth(0), style.Padding(0, theme.SpaceTight), style.Gap(theme.SpaceMicro), style.Align(style.Center), style.BorderColor(seamColor(tok)), style.BorderWidth(0, 0, theme.BorderWidthBase, 0)).Children(func() {
		menu.DropdownMenu(fieldSignal(&state.scopeMenuOpen), scopeGroups, menu.Options{
			Label: prop.Str(scopeTriggerLabel),
			Trigger: button.Options{
				EndIcon: icons.ChevronDown,
				Style: button.Style{
					Variant: button.Quiet,
					Size:    button.Compact,
				},
			},
			OnAction: func(id string) {
				if o.OnScopeChange != nil {
					o.OnScopeChange(ChangeScope(id))
				}
			},
		}).Key("scope-menu").Style(style.Shrink(1)).Style(style.MinWidth(0)).Tooltip(panelText("threadPanelChangesScope", nil))

		if total > 0 {
			ui.Textf("%d/%d", reviewed, total).Key("reviewed-count").
				Style(style.FontSize(tok.Typography.Caption), style.FontFeatures("tnum"), style.TextColor(reviewedInk), style.SingleLine(true), style.NoShrink(true)).
				Tooltip(reviewedTooltip).Label(reviewedTooltip)
		}

		ui.Box().Style(style.Grow(1), style.MinWidth(0)).AccessHidden(true)

		jumpLabel := panelText("threadPanelChangesJumpToFile", nil)
		searchBtn := onPanelClick(button.IconButton(jumpLabel, icons.Search(), button.Style{
			Variant:  button.Quiet,
			Size:     button.Compact,
			Selected: prop.Flag(state.jumpOpen),
		}).Disabled(total == 0).Key("jump-trigger").Expanded(state.jumpOpen), func() {
			defer state.Refresh()
			if !state.jumpOpen {
				openQuickJump(state)
			} else {
				closeQuickJump(state)
			}
		})
		renderChangesJumpPopover(searchBtn, state, prefs, data, o, dupPaths, palette, panelWidth, reduced)

		if canDockIndex {
			indexLabel := panelText("threadPanelChangesToggleTree", nil)
			onPanelClick(button.IconButton(indexLabel, icons.ListTree(), button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				Selected: prop.Flag(indexVisible),
			}).Disabled(total == 0).Key("index-toggle").Ref(&state.indexToggleHandle).Expanded(indexVisible).Tooltip(indexLabel), func() {
				defer state.Refresh()
				prefs.IndexClosed = !prefs.IndexClosed
				notifyChangesPrefsChange(o.OnPrefsChange, prefs)
			})
		}

		menu.DropdownMenu(fieldSignal(&state.optionsMenuOpen), optionGroups, menu.Options{
			Label:     panelTextLive("threadPanelChangesOptions", nil),
			Placement: menu.MenuBelowEnd,
			MaxHeight: 600,
			Trigger: button.Options{
				Icon: icons.Ellipsis,
				Style: button.Style{
					Variant:  button.Quiet,
					Size:     button.Compact,
					IconOnly: true,
				},
			},
			OnAction: func(id string) {
				defer state.Refresh()
				switch id {
				case "ignore-ws", "wrap-lines", "hide-tests", "separate-noise", "group-by-folder":
					state.optionsMenuOpen = true
				default:
					state.optionsMenuOpen = false
				}
				switch id {
				case "unified":
					if prefs.EffectiveSplitMode() != DiffSplitUnified {
						prefs.SplitMode = DiffSplitUnified
						notifyChangesPrefsChange(o.OnPrefsChange, prefs)
					}
				case "split":
					if !splitDisabled && prefs.EffectiveSplitMode() != DiffSplitSideBySide {
						prefs.SplitMode = DiffSplitSideBySide
						notifyChangesPrefsChange(o.OnPrefsChange, prefs)
					}
				case "ignore-ws", "wrap-lines", "hide-tests":
					switch id {
					case "ignore-ws":
						prefs.IgnoreWhitespace = !prefs.IgnoreWhitespace
					case "wrap-lines":
						prefs.WrapLines = !prefs.WrapLines
					case "hide-tests":
						prefs.HideTests = !prefs.HideTests
					}
					notifyChangesPrefsChange(o.OnPrefsChange, prefs)
				case "separate-noise":
					prefs.DisableNoiseGrouping = state.separateNoiseChecked
					notifyChangesPrefsChange(o.OnPrefsChange, prefs)
				case "expand-all":
					state.ExpandAll(filtered)
				case "collapse-all":
					state.CollapseAll(filtered)
				case "index-pos-right":
					if prefs.EffectiveIndexPosition() != FilesTreeRight {
						prefs.IndexPosition = FilesTreeRight
						notifyChangesPrefsChange(o.OnPrefsChange, prefs)
					}
				case "index-pos-left":
					if prefs.EffectiveIndexPosition() != FilesTreeLeft {
						prefs.IndexPosition = FilesTreeLeft
						notifyChangesPrefsChange(o.OnPrefsChange, prefs)
					}
				case "group-by-folder":
					prefs.ListMode = state.groupByFolderChecked
					notifyChangesPrefsChange(o.OnPrefsChange, prefs)
				}
			},
		}).Key("options-menu")

		if o.OnToggleExpand != nil {
			expLabel := panelText("threadPanelChangesExpandPanel", nil)
			expIcon := icons.Maximize2()
			if o.Expanded {
				expLabel = panelText("threadPanelChangesCollapsePanel", nil)
				expIcon = icons.Minimize2()
			}
			onPanelClick(button.IconButton(expLabel, expIcon, button.Style{
				Variant: button.Quiet,
				Size:    button.Compact,
			}).Key("expand-panel"), func() { o.OnToggleExpand(); state.Refresh() })
		}
	})
}

func buildChangesScopeMenuGroups(data ChangesData, activeScope ChangeScope) []menu.MenuGroup {
	scopes, _ := changesScopeList(data)
	scopeItems := make([]menu.Entry, 0, len(scopes))
	for _, sc := range scopes {
		sel := sc == activeScope
		entry := menu.Entry{
			ID:       string(sc),
			Label:    changesScopeLabel(sc),
			Selected: ui.NewSignal(sel),
		}
		if sc == ChangeScopeBranch && data.BaseLabel != "" {
			entry.Value = data.BaseLabel
		}
		scopeItems = append(scopeItems, entry)
	}
	return []menu.MenuGroup{
		{ID: "scopes", Items: scopeItems},
	}
}

func buildChangesOptionMenuGroups(
	state *ChangesState,
	prefs *ChangesPrefs,
	filtered []ChangeFile,
	diffLayout editor.DiffLayout,
	splitDisabled bool,
) []menu.MenuGroup {
	isUnified := diffLayout == editor.DiffUnified
	isSplit := diffLayout == editor.DiffSplit

	state.groupByFolderChecked = !prefs.ListMode
	state.separateNoiseChecked = prefs.SeparateNoiseFiles()
	idxPosLeft := prefs.EffectiveIndexPosition() == FilesTreeLeft
	idxPosRight := !idxPosLeft
	idxPosValue := panelText("threadPanelFilesMenuPosRight", nil)
	if idxPosLeft {
		idxPosValue = panelText("threadPanelFilesMenuPosLeft", nil)
	}

	return []menu.MenuGroup{
		{
			ID:    "layout",
			Label: panelText("threadPanelChangesGroupLayout", nil),
			Items: []menu.Entry{
				{
					ID:       "unified",
					Label:    panelText("threadPanelChangesUnified", nil),
					Selected: ui.NewSignal(isUnified),
				},
				{
					ID:       "split",
					Label:    panelText("threadPanelChangesSplit", nil),
					Selected: ui.NewSignal(isSplit),
					Disabled: splitDisabled,
				},
				{
					ID:      "ignore-ws",
					Label:   panelText("threadPanelChangesIgnoreWhitespace", nil),
					Control: menu.MenuControlSwitch,
					Checked: ui.NewSignal(prefs.IgnoreWhitespace),
				},
				{
					ID:      "wrap-lines",
					Label:   panelText("threadPanelChangesWrapLines", nil),
					Control: menu.MenuControlSwitch,
					Checked: ui.NewSignal(prefs.WrapLines),
				},
			},
		},
		{
			ID:    "files",
			Label: panelText("threadPanelChangesGroupFiles", nil),
			Items: []menu.Entry{
				{
					ID:      "hide-tests",
					Label:   panelText("threadPanelChangesHideTests", nil),
					Control: menu.MenuControlSwitch,
					Checked: ui.NewSignal(prefs.HideTests),
				},
				{
					ID:      "separate-noise",
					Label:   panelText("threadPanelChangesSeparateNoise", nil),
					Control: menu.MenuControlSwitch,
					Checked: ui.NewSignal(state.separateNoiseChecked),
				},
				{
					ID:       "expand-all",
					Label:    panelText("threadPanelChangesExpandAll", nil),
					Disabled: len(filtered) == 0,
				},
				{
					ID:       "collapse-all",
					Label:    panelText("threadPanelChangesCollapseAll", nil),
					Disabled: len(filtered) == 0,
				},
			},
		},
		{
			ID:    "index",
			Label: panelText("threadPanelChangesGroupIndex", nil),
			Items: []menu.Entry{
				{
					ID:    "index-position",
					Label: panelText("threadPanelChangesIndexPosition", nil),
					Value: idxPosValue,
					Children: []menu.MenuGroup{
						{
							ID: "index-position-options",
							Items: []menu.Entry{
								{
									ID:       "index-pos-right",
									Label:    panelText("threadPanelFilesMenuPosRight", nil),
									Selected: ui.NewSignal(idxPosRight),
								},
								{
									ID:       "index-pos-left",
									Label:    panelText("threadPanelFilesMenuPosLeft", nil),
									Selected: ui.NewSignal(idxPosLeft),
								},
							},
						},
					},
				},
				{
					ID:      "group-by-folder",
					Label:   panelText("threadPanelChangesGroupByFolder", nil),
					Control: menu.MenuControlSwitch,
					Checked: ui.NewSignal(state.groupByFolderChecked),
				},
			},
		},
	}
}

func toCoreScopes(scopes []ChangeScope) []threadcore.ChangeScope {
	if len(scopes) == 0 {
		return nil
	}
	out := make([]threadcore.ChangeScope, len(scopes))
	for i, sc := range scopes {
		out[i] = threadcore.ChangeScope(sc)
	}
	return out
}

func changesActiveScope(data ChangesData) ChangeScope {
	return ChangeScope(threadcore.ActiveChangeScope(threadcore.ChangeScope(data.Scope), toCoreScopes(data.ScopeOptions)))
}

func changesScopeList(data ChangesData) ([]ChangeScope, ChangeScope) {
	coreList, active := threadcore.ResolveChangeScopes(threadcore.ChangeScope(data.Scope), toCoreScopes(data.ScopeOptions))
	out := make([]ChangeScope, len(coreList))
	for i, sc := range coreList {
		out[i] = ChangeScope(sc)
	}
	return out, ChangeScope(active)
}

func changesScopeTriggerText(data ChangesData, active ChangeScope) string {
	if data.BaseLabel != "" && data.HeadLabel != "" {
		return data.BaseLabel + " → " + data.HeadLabel
	}
	label := changesScopeLabel(active)
	if active == ChangeScopeBranch && data.BaseLabel != "" {
		return label + " · " + data.BaseLabel
	}
	return label
}

func changesScopeLabel(scope ChangeScope) string {
	switch scope {
	case ChangeScopeUncommitted:
		return panelText("threadPanelChangesScopeUncommitted", nil)
	case ChangeScopeBranch:
		return panelText("threadPanelChangesScopeBranch", nil)
	case ChangeScopeTurn:
		return panelText("threadPanelChangesScopeTurn", nil)
	case ChangeScopeCommit:
		return panelText("threadPanelChangesScopeCommit", nil)
	default:
		return string(scope)
	}
}

func filterChangeFiles(files []ChangeFile, hideTests bool, query string) []ChangeFile {
	indices, all := threadcore.FilterChangeFileIndices(len(files), hideTests, query, func(i int) (string, bool) {
		return files[i].Path, files[i].IsTest
	})
	if all {
		return files
	}
	out := make([]ChangeFile, len(indices))
	for i, idx := range indices {
		out[i] = files[idx]
	}
	return out
}

func splitNoiseChangeFiles(files []ChangeFile, separate bool) (normal, noise []ChangeFile) {
	normalIdx, noiseIdx, unsplit := threadcore.SplitNoiseChangeFileIndices(len(files), separate, func(i int) (string, string, bool) {
		baseName, _ := pathcore.SplitDisplayPath(files[i].Path)
		return files[i].Path, baseName, files[i].IsGenerated
	})
	if unsplit {
		return files, nil
	}
	normal = make([]ChangeFile, len(normalIdx))
	for i, idx := range normalIdx {
		normal[i] = files[idx]
	}
	if len(noiseIdx) > 0 {
		noise = make([]ChangeFile, len(noiseIdx))
		for i, idx := range noiseIdx {
			noise[i] = files[idx]
		}
	}
	return normal, noise
}

func partitionChangeFiles(files []ChangeFile) (staged, unstaged []ChangeFile) {
	stagedIdx, unstagedIdx := threadcore.PartitionChangeFileIndices(len(files), func(i int) (string, bool) {
		return files[i].Path, files[i].Staged
	})
	if len(stagedIdx) > 0 {
		staged = make([]ChangeFile, len(stagedIdx))
		for i, idx := range stagedIdx {
			staged[i] = files[idx]
		}
	}
	if len(unstagedIdx) > 0 {
		unstaged = make([]ChangeFile, len(unstagedIdx))
		for i, idx := range unstagedIdx {
			unstaged[i] = files[idx]
		}
	}
	return staged, unstaged
}

func findChangeFile(files []ChangeFile, targetPath string, preferStaged, hasPrefer bool) (ChangeFile, bool) {
	idx := threadcore.FindChangeFileIndex(len(files), targetPath, preferStaged, hasPrefer, func(i int) (string, bool) {
		return files[i].Path, files[i].Staged
	})
	if idx < 0 {
		return ChangeFile{}, false
	}
	return files[idx], true
}

func jumpToChangeFile(state *ChangesState, prefs *ChangesPrefs, file ChangeFile, allowStaging bool, dupPaths map[string]bool, onSelect func(string)) {
	if file.Path == "" {
		return
	}
	fileKey := changeFileKey(file, allowStaging, dupPaths)
	state.SelectedPath = file.Path
	state.selectedStaged = file.Staged
	state.hasSelectedStaged = true
	if needle := threadcore.NormalizeQuery(state.FilterQuery); needle != "" && !threadcore.ContainsFold(file.Path, needle) {
		state.FilterQuery = ""
	}
	if (prefs == nil || prefs.SeparateNoiseFiles()) && isNoiseChangeFile(file) {
		state.NoiseGroupOpen = true
	}
	state.setEntryExpanded(fileKey, true, false)
	state.pendingJumpKey = fileKey
	if onSelect != nil {
		onSelect(file.Path)
	}
}
