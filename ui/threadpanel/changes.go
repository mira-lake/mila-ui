package threadpanel

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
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
func ChangesPanel(c *ui.Context, state *ChangesState, data ChangesData, o ChangesOptions) ui.Element {
	if state == nil {
		panic("threadpanel: ChangesPanel requires a non-nil *ChangesState")
	}
	state.ensureDefaults()
	data.Files = dedupeChangeFiles(data.Files, data.AllowStaging)

	activeScope := changesActiveScope(data)
	if state.hasLastScope && state.lastScope != activeScope {
		closeQuickJump(state)
	}
	state.lastScope = activeScope
	state.hasLastScope = true
	if len(data.Files) == 0 || c.WindowHidden() {
		closeQuickJump(state)
	}

	tok := theme.TokensOf(c)
	reduced := motion.Reduced(c, o.ReduceMotion)
	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}
	panelWidth := resolveChangesWidth(c, state, o.Width)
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
	validateInlineDraft(state, data, dupPaths)
	state.syncRevisions(data.Files, data.AllowStaging, dupPaths)

	label := o.Label
	if label == "" {
		label = panelText(c, "threadPanelChangesTitle", nil)
	}

	root := ui.Column(c).Fill().MinWidth(0).MinHeight(0).Bind(&state.rootHandle).
		Background(tok.Surface.Canvas).Role(ui.RoleGroup).Label(label)
	mount.Bind(c, root, "changes-panel-mount", state, func(s *ChangesState) {
		s.jumpOpen = false
		s.jumpJustOpened = false
		s.scopeMenuOpen = false
		s.optionsMenuOpen = false
	})
	if isFinitePositive(o.Width) {
		root.Width(o.Width)
	} else {
		services := c.Services()
		root.Draw(func(_ *ui.Painter, r ui.Rect) {
			if isFinitePositive(r.W) && math.Abs(float64(r.W-state.lastPanelW)) > 0.5 {
				state.lastPanelW = r.W
				services.Invalidate()
			}
		})
	}
	if len(data.Files) > 0 {
		openJump := func() {
			openQuickJump(state)
		}
		root.OnShortcut(ui.Cmd, ui.KeyP, openJump)
		if ui.Ctrl != ui.Cmd {
			root.OnShortcut(ui.Ctrl, ui.KeyP, openJump)
		}
	}

	filtered := filterChangeFiles(data.Files, prefs.HideTests, state.FilterQuery)
	palette := icons.NewFileTypePalette(tok, tok.Text.Muted)
	parentDir := c.Direction()

	return root.Children(func() {
		renderChangesTopBar(c, state, prefs, data, o, filtered, dupPaths, palette, panelWidth, streamWidth, canDockIndex, indexDocked, diffLayout, reduced)

		if len(data.Files) == 0 {
			state.pruneSnapshotState(nil, data.AllowStaging, nil, nil)
			ui.Column(c.Key("empty-body")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Children(func() {
				renderEmptyPanelState(c, icons.FileDiff(), panelText(c, "threadPanelChangesEmpty", nil), "")
			})
			if len(data.Notes) > 0 {
				renderChangesNotesTray(c, state, prefs, data, o, dupPaths, panelWidth >= WideSplitThreshold, reduced)
			}
			return
		}

		// Continuous collapsed-by-default stream with optional wide draggable index.
		activeExpanded := make(map[string]bool)
		ui.Box(c.Key("body-stage")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Clip().Children(func() {
			if !indexDocked {
				ui.Row(c.Key("body-row")).Fill().MinWidth(0).MinHeight(0).Children(func() {
					renderChangesStream(c, state, prefs, data, o, filtered, dupPaths, activeExpanded, palette, diffLayout, reduced)
				})
				return
			}

			indexOnLeft := prefs.EffectiveIndexPosition() == FilesTreeLeft
			ui.Row(c.Key("body-row")).Fill().MinWidth(0).MinHeight(0).Direction(ui.LeftToRight).Children(func() {
				renderStreamCol := func() {
					ui.Row(c.Key("stream-column")).Grow(1).FillHeight().MinWidth(0).MinHeight(0).Direction(parentDir).Children(func() {
						renderChangesStream(c, state, prefs, data, o, filtered, dupPaths, activeExpanded, palette, diffLayout, reduced)
					})
				}
				renderIndexCol := func() {
					ui.Column(c.Key("index-docked")).Width(shownIndexW).FillHeight().Shrink(0).
						MinWidth(0).MinHeight(0).Direction(parentDir).Background(tok.Surface.Canvas).Children(func() {
						renderChangesIndexPane(c, state, prefs, data, o, filtered, dupPaths, palette, reduced)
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

			seamX := panelWidth - shownIndexW
			sign := float32(-1)
			if indexOnLeft {
				seamX = shownIndexW
				sign = 1
			}
			seamdivider.Render(c, seamdivider.Options{
				Key:          "changes-index-splitter",
				Label:        panelText(c, "threadPanelChangesSplitterLabel", nil),
				Visible:      true,
				Physical:     true,
				SeamX:        seamX,
				Sign:         sign,
				Width:        &prefs.IndexWidth,
				Shown:        shownIndexW,
				Reset:        changesIndexWidth,
				DefaultWidth: changesIndexWidth,
				DragMin:      minIndexW,
				DragMax:      maxIndexW,
				MinBound:     minIndexW,
				StaticMax:    changesIndexMaxWidth,
				FocusHandle:  &state.indexDividerHandle,
				OnCommit: func(float32) {
					notifyChangesPrefsChange(o.OnPrefsChange, prefs)
				},
			})
		})
		state.pruneSnapshotState(data.Files, data.AllowStaging, dupPaths, activeExpanded)

		if len(data.Notes) > 0 {
			renderChangesNotesTray(c, state, prefs, data, o, dupPaths, panelWidth >= WideSplitThreshold, reduced)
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
	return uimath.FinitePositive(v)
}

func resolveChangesWidth(c *ui.Context, state *ChangesState, explicit float32) float32 {
	if isFinitePositive(explicit) {
		return explicit
	}
	if b := state.rootHandle.Bounds(c); isFinitePositive(b.W) {
		return b.W
	}
	if isFinitePositive(state.lastPanelW) {
		return state.lastPanelW
	}
	if winW, _ := c.Size(); isFinitePositive(winW) {
		return winW
	}
	return 0
}

func resolveChangesDiffLayout(streamWidth float32, pref DiffSplitPreference) editor.DiffLayout {
	if normalizeDiffSplitPreference(pref) == DiffSplitSideBySide && streamWidth >= changesSplitMinStreamWidth {
		return editor.DiffSplit
	}
	return editor.DiffUnified
}

func renderChangesTopBar(
	c *ui.Context,
	state *ChangesState,
	prefs *ChangesPrefs,
	data ChangesData,
	o ChangesOptions,
	filtered []ChangeFile,
	dupPaths map[string]bool,
	palette icons.FileTypePalette,
	panelWidth, streamWidth float32,
	canDockIndex, indexVisible bool,
	diffLayout editor.DiffLayout,
	reduced bool,
) {
	tok := theme.TokensOf(c)
	activeScope := changesActiveScope(data)
	scopeTriggerLabel := changesScopeTriggerText(c, data, activeScope)

	var scopeGroups []menu.MenuGroup
	if state.scopeMenuOpen {
		scopeGroups = buildChangesScopeMenuGroups(c, data, activeScope)
	}

	total := len(data.Files)
	reviewed := state.ReviewedCount(data.Files)
	reviewedTooltip := panelText(c, "threadPanelChangesReviewedCount", map[string]any{
		"reviewed": reviewed,
		"total":    total,
	})
	reviewedInk := tok.Text.Muted
	if total > 0 && reviewed == total {
		reviewedInk = tok.Status.Success.Text
	}

	splitDisabled := streamWidth < changesSplitMinStreamWidth

	var optionGroups []menu.MenuGroup
	if state.optionsMenuOpen {
		optionGroups = buildChangesOptionMenuGroups(c, state, prefs, filtered, diffLayout, splitDisabled)
	}

	ui.Row(c.Key("top-bar")).FillWidth().Height(changesTopBarHeight).Shrink(0).MinWidth(0).
		Padding(0, theme.SpaceTight).Gap(theme.SpaceMicro).AlignItems(ui.Center).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seamColor(tok)).Children(func() {
		menu.DropdownMenu(c.Key("scope-menu"), &state.scopeMenuOpen, scopeGroups, menu.Options{
			Label: scopeTriggerLabel,
			Trigger: button.Options{
				EndIcon: icons.ChevronDown(),
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: reduced,
				},
			},
			OnAction: func(id string) {
				if o.OnScopeChange != nil {
					o.OnScopeChange(ChangeScope(id))
				}
			},
		}).Shrink(1).MinWidth(0).Tooltip(panelText(c, "threadPanelChangesScope", nil))

		if total > 0 {
			ui.Text(c.Key("reviewed-count"), fmt.Sprintf("%d/%d", reviewed, total)).
				FontSize(tok.Typography.Caption).FontFeatures("tnum").
				TextColor(reviewedInk).SingleLine().Shrink(0).
				Tooltip(reviewedTooltip).Label(reviewedTooltip)
		}

		ui.Box(c).Grow(1).MinWidth(0).AccessHidden(true)

		jumpLabel := panelText(c, "threadPanelChangesJumpToFile", nil)
		searchBtn := button.IconButton(c.Key("jump-trigger"), jumpLabel, icons.Search(), button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			Selected:     state.jumpOpen,
			Disabled:     total == 0,
			ReduceMotion: reduced,
		}).Expanded(state.jumpOpen).OnClick(func() {
			if !state.jumpOpen {
				openQuickJump(state)
			} else {
				closeQuickJump(state)
			}
		})
		renderChangesJumpPopover(c, searchBtn, state, prefs, data, o, dupPaths, palette, panelWidth, reduced)

		if canDockIndex {
			indexLabel := panelText(c, "threadPanelChangesToggleTree", nil)
			button.IconButton(c.Key("index-toggle"), indexLabel, icons.ListTree(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				Selected:     indexVisible,
				Disabled:     total == 0,
				ReduceMotion: reduced,
			}).Bind(&state.indexToggleHandle).Expanded(indexVisible).Tooltip(indexLabel).OnClick(func() {
				prefs.IndexClosed = !prefs.IndexClosed
				notifyChangesPrefsChange(o.OnPrefsChange, prefs)
			})
		}

		menu.DropdownMenu(c.Key("options-menu"), &state.optionsMenuOpen, optionGroups, menu.Options{
			Label:     panelText(c, "threadPanelChangesOptions", nil),
			Placement: menu.MenuBelowEnd,
			MaxHeight: 600,
			Trigger: button.Options{
				Icon: icons.Ellipsis(),
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					IconOnly:     true,
					ReduceMotion: reduced,
				},
			},
			OnAction: func(id string) {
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
					notifyChangesPrefsChange(o.OnPrefsChange, prefs)
				case "separate-noise":
					prefs.DisableNoiseGrouping = !state.separateNoiseChecked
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
					prefs.ListMode = !state.groupByFolderChecked
					notifyChangesPrefsChange(o.OnPrefsChange, prefs)
				}
			},
		})

		if o.OnToggleExpand != nil {
			expLabel := panelText(c, "threadPanelChangesExpandPanel", nil)
			expIcon := icons.Maximize2()
			if o.Expanded {
				expLabel = panelText(c, "threadPanelChangesCollapsePanel", nil)
				expIcon = icons.Minimize2()
			}
			button.IconButton(c.Key("expand-panel"), expLabel, expIcon, button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				ReduceMotion: reduced,
			}).OnClick(o.OnToggleExpand)
		}
	})
}

func buildChangesScopeMenuGroups(c *ui.Context, data ChangesData, activeScope ChangeScope) []menu.MenuGroup {
	scopes, _ := changesScopeList(data)
	scopeItems := make([]menu.Entry, 0, len(scopes))
	for _, sc := range scopes {
		sel := sc == activeScope
		entry := menu.Entry{
			ID:       string(sc),
			Label:    changesScopeLabel(c, sc),
			Selected: &sel,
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
	c *ui.Context,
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
	idxPosValue := panelText(c, "threadPanelFilesMenuPosRight", nil)
	if idxPosLeft {
		idxPosValue = panelText(c, "threadPanelFilesMenuPosLeft", nil)
	}

	return []menu.MenuGroup{
		{
			ID:    "layout",
			Label: panelText(c, "threadPanelChangesGroupLayout", nil),
			Items: []menu.Entry{
				{
					ID:       "unified",
					Label:    panelText(c, "threadPanelChangesUnified", nil),
					Selected: &isUnified,
				},
				{
					ID:       "split",
					Label:    panelText(c, "threadPanelChangesSplit", nil),
					Selected: &isSplit,
					Disabled: splitDisabled,
				},
				{
					ID:      "ignore-ws",
					Label:   panelText(c, "threadPanelChangesIgnoreWhitespace", nil),
					Control: menu.MenuControlSwitch,
					Checked: &prefs.IgnoreWhitespace,
				},
				{
					ID:      "wrap-lines",
					Label:   panelText(c, "threadPanelChangesWrapLines", nil),
					Control: menu.MenuControlSwitch,
					Checked: &prefs.WrapLines,
				},
			},
		},
		{
			ID:    "files",
			Label: panelText(c, "threadPanelChangesGroupFiles", nil),
			Items: []menu.Entry{
				{
					ID:      "hide-tests",
					Label:   panelText(c, "threadPanelChangesHideTests", nil),
					Control: menu.MenuControlSwitch,
					Checked: &prefs.HideTests,
				},
				{
					ID:      "separate-noise",
					Label:   panelText(c, "threadPanelChangesSeparateNoise", nil),
					Control: menu.MenuControlSwitch,
					Checked: &state.separateNoiseChecked,
				},
				{
					ID:       "expand-all",
					Label:    panelText(c, "threadPanelChangesExpandAll", nil),
					Disabled: len(filtered) == 0,
				},
				{
					ID:       "collapse-all",
					Label:    panelText(c, "threadPanelChangesCollapseAll", nil),
					Disabled: len(filtered) == 0,
				},
			},
		},
		{
			ID:    "index",
			Label: panelText(c, "threadPanelChangesGroupIndex", nil),
			Items: []menu.Entry{
				{
					ID:    "index-position",
					Label: panelText(c, "threadPanelChangesIndexPosition", nil),
					Value: idxPosValue,
					Children: []menu.MenuGroup{
						{
							ID: "index-position-options",
							Items: []menu.Entry{
								{
									ID:       "index-pos-right",
									Label:    panelText(c, "threadPanelFilesMenuPosRight", nil),
									Selected: &idxPosRight,
								},
								{
									ID:       "index-pos-left",
									Label:    panelText(c, "threadPanelFilesMenuPosLeft", nil),
									Selected: &idxPosLeft,
								},
							},
						},
					},
				},
				{
					ID:      "group-by-folder",
					Label:   panelText(c, "threadPanelChangesGroupByFolder", nil),
					Control: menu.MenuControlSwitch,
					Checked: &state.groupByFolderChecked,
				},
			},
		},
	}
}

func changesActiveScope(data ChangesData) ChangeScope {
	if data.Scope != "" {
		return data.Scope
	}
	if len(data.ScopeOptions) > 0 {
		return data.ScopeOptions[0]
	}
	return defaultChangeScopes[0]
}

func changesScopeList(data ChangesData) ([]ChangeScope, ChangeScope) {
	scopes := data.ScopeOptions
	if len(scopes) == 0 {
		scopes = defaultChangeScopes
	}
	active := data.Scope
	if active == "" {
		active = scopes[0]
	}
	seen := make(map[ChangeScope]bool, len(scopes)+1)
	out := make([]ChangeScope, 0, len(scopes)+1)
	add := func(sc ChangeScope) {
		if sc == "" || seen[sc] {
			return
		}
		seen[sc] = true
		out = append(out, sc)
	}
	for _, sc := range scopes {
		add(sc)
	}
	add(active)
	return out, active
}

func changesScopeTriggerText(c *ui.Context, data ChangesData, active ChangeScope) string {
	if data.BaseLabel != "" && data.HeadLabel != "" {
		return data.BaseLabel + " → " + data.HeadLabel
	}
	label := changesScopeLabel(c, active)
	if active == ChangeScopeBranch && data.BaseLabel != "" {
		return label + " · " + data.BaseLabel
	}
	return label
}

func changesScopeLabel(c *ui.Context, scope ChangeScope) string {
	switch scope {
	case ChangeScopeUncommitted:
		return panelText(c, "threadPanelChangesScopeUncommitted", nil)
	case ChangeScopeBranch:
		return panelText(c, "threadPanelChangesScopeBranch", nil)
	case ChangeScopeTurn:
		return panelText(c, "threadPanelChangesScopeTurn", nil)
	case ChangeScopeCommit:
		return panelText(c, "threadPanelChangesScopeCommit", nil)
	default:
		return string(scope)
	}
}

func filterChangeFiles(files []ChangeFile, hideTests bool, query string) []ChangeFile {
	needle := strings.ToLower(strings.TrimSpace(query))
	if !hideTests && needle == "" {
		return files
	}
	out := make([]ChangeFile, 0, len(files))
	for _, f := range files {
		if hideTests && f.IsTest {
			continue
		}
		if needle != "" && !strings.Contains(strings.ToLower(f.Path), needle) {
			continue
		}
		out = append(out, f)
	}
	return out
}

func splitNoiseChangeFiles(files []ChangeFile, separate bool) (normal, noise []ChangeFile) {
	if !separate {
		return files, nil
	}
	normal = make([]ChangeFile, 0, len(files))
	for _, f := range files {
		if f.Path == "" {
			continue
		}
		if isNoiseChangeFile(f) {
			noise = append(noise, f)
		} else {
			normal = append(normal, f)
		}
	}
	return normal, noise
}

func partitionChangeFiles(files []ChangeFile) (staged, unstaged []ChangeFile) {
	for _, f := range files {
		if f.Path == "" {
			continue
		}
		if f.Staged {
			staged = append(staged, f)
		} else {
			unstaged = append(unstaged, f)
		}
	}
	return staged, unstaged
}

func findChangeFile(files []ChangeFile, targetPath string, preferStaged, hasPrefer bool) (ChangeFile, bool) {
	if targetPath == "" {
		return ChangeFile{}, false
	}
	var fallback ChangeFile
	hasFallback := false
	for _, f := range files {
		if f.Path != targetPath {
			continue
		}
		if !hasPrefer || f.Staged == preferStaged {
			return f, true
		}
		if !hasFallback {
			fallback = f
			hasFallback = true
		}
	}
	return fallback, hasFallback
}

func jumpToChangeFile(state *ChangesState, prefs *ChangesPrefs, file ChangeFile, allowStaging bool, dupPaths map[string]bool, onSelect func(string)) {
	if file.Path == "" {
		return
	}
	fileKey := changeFileKey(file, allowStaging, dupPaths)
	state.SelectedPath = file.Path
	state.selectedStaged = file.Staged
	state.hasSelectedStaged = true
	if state.FilterQuery != "" && !strings.Contains(strings.ToLower(file.Path), strings.ToLower(strings.TrimSpace(state.FilterQuery))) {
		state.FilterQuery = ""
	}
	if (prefs == nil || prefs.SeparateNoiseFiles()) && isNoiseChangeFile(file) {
		state.NoiseGroupOpen = true
	}
	state.setEntryExpanded(fileKey, file.Path, true, false)
	state.pendingJumpKey = fileKey
	if onSelect != nil {
		onSelect(file.Path)
	}
}
