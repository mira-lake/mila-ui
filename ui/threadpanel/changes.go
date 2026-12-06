package threadpanel

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ChangesPanel renders the continuous multi-file diff review inspector panel.
// It always presents a scrollable accordion diff stream with sticky 34-DIP file
// headers (no narrow drill-down mode). At widths >= 620 DIP, a 220-DIP file
// index docks on the trailing side unless closed via ChangesState.IndexDockedClosed;
// below 620 DIP, the index opens as a dismissible in-panel overlay drawer.
// Embedded diff viewers support dual-track zero-footprint annotations: 1-click
// attach-to-chat from file menus or line selections, plus optional inline review
// notes via gutter '+' buttons and a bottom tray that occupies 0 px when empty.
// All state is caller-owned via state; ChangesPanel panics if state is nil.
func ChangesPanel(c *ui.Context, state *ChangesState, data ChangesData, o ChangesOptions) ui.Element {
	if state == nil {
		panic("threadpanel: a retained ChangesState is required")
	}
	state.ensureDefaults()
	data.Files = dedupeChangeFiles(data.Files, data.AllowStaging)

	_, activeScope := changesScopeList(data)
	if state.hasLastScope && state.lastScope != activeScope {
		closeQuickJump(state)
	}
	state.lastScope = activeScope
	state.hasLastScope = true
	if len(data.Files) == 0 || c.WindowHidden() {
		closeQuickJump(state)
	}
	if len(data.Files) == 0 {
		state.IndexDrawerOpen = false
		state.drawerJustOpened = false
	}

	tok := theme.TokensOf(c)
	reduced := motion.Reduced(c, o.ReduceMotion)
	panelWidth := resolveChangesWidth(c, state, o.Width)
	canDockIndex := panelWidth >= changesDockedIndexThreshold
	if canDockIndex {
		state.drawerJustOpened = false
	}
	indexDocked := canDockIndex && !state.IndexDockedClosed
	indexDrawer := !canDockIndex && state.IndexDrawerOpen
	streamWidth := panelWidth
	if indexDocked {
		streamWidth = max(0, panelWidth-changesIndexWidth)
	}
	diffLayout := resolveChangesDiffLayout(streamWidth, state.SplitModeOverride)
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
		s.IndexDrawerOpen = false
		s.drawerJustOpened = false
		s.indexFocusPending = false
	})
	if isFinitePositive(o.Width) {
		root.Width(o.Width)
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
	if indexDrawer && !state.jumpOpen && !state.scopeMenuOpen && !state.optionsMenuOpen {
		root.OnShortcut(0, ui.KeyEscape, func() {
			closeIndexDrawer(c, state, true)
		})
	}

	filtered := filterChangeFiles(data.Files, state.HideTests, state.FilterQuery)
	palette := icons.NewFileTypePalette(tok, tok.Text.Muted)

	return root.Children(func() {
		renderChangesTopBar(c, state, data, o, filtered, dupPaths, palette, panelWidth, streamWidth, canDockIndex, indexDocked || indexDrawer, diffLayout, reduced)

		if len(data.Files) == 0 {
			state.pruneSnapshotState(nil, data.AllowStaging, nil, nil)
			ui.Column(c.Key("empty-body")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Children(func() {
				renderEmptyPanelState(c, icons.FileDiff(), panelText(c, "threadPanelChangesEmpty", nil), "")
			})
			if len(data.Notes) > 0 {
				renderChangesNotesTray(c, state, data, o, dupPaths, panelWidth >= WideSplitThreshold, reduced)
			}
			return
		}

		// Continuous stream with wide docked trailing index or narrow overlay drawer.
		activeExpanded := make(map[string]bool)
		ui.Box(c.Key("body-stage")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Children(func() {
			bodyRow := ui.Row(c.Key("body-row")).Fill().MinWidth(0).MinHeight(0)
			if indexDrawer {
				bodyRow.Disabled(true).DimDisabled(false).AccessHidden(true)
			}
			bodyRow.Children(func() {
				renderChangesStream(c, state, data, o, filtered, dupPaths, activeExpanded, palette, diffLayout, reduced)
				if indexDocked {
					docked := ui.Column(c.Key("index-docked")).Width(changesIndexWidth).FillHeight().Shrink(0).MinWidth(0).MinHeight(0).
						Background(tok.Surface.Canvas)
					applyTrailingPaneDivider(c, tok, docked).Children(func() {
						renderChangesIndexPane(c, state, data, o, filtered, dupPaths, palette, false, reduced)
					})
				}
			})
			if indexDrawer {
				renderChangesIndexDrawer(c, state, data, o, filtered, dupPaths, palette, panelWidth, reduced)
			}
		})
		state.pruneSnapshotState(data.Files, data.AllowStaging, dupPaths, activeExpanded)

		if len(data.Notes) > 0 {
			renderChangesNotesTray(c, state, data, o, dupPaths, panelWidth >= WideSplitThreshold, reduced)
		}
	})
}

func openQuickJump(state *ChangesState) {
	state.jumpOpen = true
	state.jumpQuery = ""
	state.jumpSelectedID = ""
	state.jumpJustOpened = true
	state.IndexDrawerOpen = false
	state.drawerJustOpened = false
}

func closeQuickJump(state *ChangesState) {
	state.jumpOpen = false
	state.jumpJustOpened = false
}

func closeIndexDrawer(c *ui.Context, state *ChangesState, restoreFocus bool) {
	state.IndexDrawerOpen = false
	state.drawerJustOpened = false
	if restoreFocus {
		state.indexFocusPending = true
		if c != nil {
			state.indexToggleHandle.Focus(c)
		}
	}
}

func isFinitePositive(v float32) bool {
	return v > 0 && !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

func resolveChangesWidth(c *ui.Context, state *ChangesState, explicit float32) float32 {
	if isFinitePositive(explicit) {
		return explicit
	}
	if b := state.rootHandle.Bounds(c); isFinitePositive(b.W) {
		return b.W
	}
	if winW, _ := c.Size(); isFinitePositive(winW) {
		return winW
	}
	return 0
}

func resolveChangesDiffLayout(streamWidth float32, override int) editor.DiffLayout {
	switch override {
	case 1:
		return editor.DiffUnified
	case 2:
		if streamWidth >= changesSplitMinStreamWidth {
			return editor.DiffSplit
		}
		return editor.DiffUnified
	default:
		if streamWidth >= changesSplitDiffThreshold {
			return editor.DiffSplit
		}
		return editor.DiffUnified
	}
}

func applyTrailingPaneDivider(c *ui.Context, tok theme.Tokens, el ui.Element) ui.Element {
	if c.Direction() == ui.RightToLeft {
		return el.BorderWidth(0, theme.BorderWidthBase, 0, 0).BorderColor(seamColor(tok))
	}
	return el.BorderWidth(0, 0, 0, theme.BorderWidthBase).BorderColor(seamColor(tok))
}

func renderChangesTopBar(
	c *ui.Context,
	state *ChangesState,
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
	scopes, activeScope := changesScopeList(data)
	scopeTriggerLabel := changesScopeTriggerText(c, data, activeScope)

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

	isUnified := diffLayout == editor.DiffUnified
	isSplit := diffLayout == editor.DiffSplit
	splitDisabled := streamWidth < changesSplitMinStreamWidth

	optionGroups := []menu.MenuGroup{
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
					Checked: &state.IgnoreWhitespace,
				},
				{
					ID:      "wrap-lines",
					Label:   panelText(c, "threadPanelChangesWrapLines", nil),
					Control: menu.MenuControlSwitch,
					Checked: &state.WrapLines,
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
					Checked: &state.HideTests,
				},
				{
					ID:      "separate-noise",
					Label:   panelText(c, "threadPanelChangesSeparateNoise", nil),
					Control: menu.MenuControlSwitch,
					Checked: state.SeparateNoiseFiles,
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
					ID:      "flat-list",
					Label:   panelText(c, "threadPanelChangesFlatList", nil),
					Control: menu.MenuControlSwitch,
					Checked: &state.ListMode,
				},
			},
		},
	}

	ui.Row(c.Key("top-bar")).FillWidth().Height(changesTopBarHeight).Shrink(0).MinWidth(0).
		Padding(0, theme.SpaceTight).Gap(theme.SpaceMicro).AlignItems(ui.Center).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seamColor(tok)).Children(func() {
		menu.DropdownMenu(c.Key("scope-menu"), &state.scopeMenuOpen, []menu.MenuGroup{
			{ID: "scopes", Items: scopeItems},
		}, menu.Options{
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
		renderChangesJumpPopover(c, searchBtn, state, data, o, dupPaths, palette, panelWidth, reduced)

		indexLabel := panelText(c, "threadPanelChangesToggleTree", nil)
		indexBtn := button.IconButton(c.Key("index-toggle"), indexLabel, icons.ListTree(), button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			Selected:     indexVisible,
			Disabled:     total == 0,
			ReduceMotion: reduced,
		}).Bind(&state.indexToggleHandle).Expanded(indexVisible).OnClick(func() {
			if canDockIndex {
				state.IndexDockedClosed = !state.IndexDockedClosed
			} else if !state.IndexDrawerOpen {
				state.IndexDrawerOpen = true
				state.drawerJustOpened = true
				closeQuickJump(state)
			} else {
				closeIndexDrawer(c, state, true)
			}
		})
		if state.indexFocusPending {
			state.indexFocusPending = false
			if total > 0 {
				indexBtn.Focus(ui.FocusOptions{PreventScroll: true})
			}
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
					state.SplitModeOverride = 1
				case "split":
					if !splitDisabled {
						state.SplitModeOverride = 2
					}
				case "expand-all":
					state.ExpandAll(filtered)
				case "collapse-all":
					state.CollapseAll(filtered)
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

func jumpToChangeFile(state *ChangesState, file ChangeFile, allowStaging bool, dupPaths map[string]bool, closeDrawer bool, onSelect func(string)) {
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
	if state.separateNoiseEnabled() && isNoiseChangeFile(file) {
		state.NoiseGroupOpen = true
	}
	state.setEntryExpanded(fileKey, file.Path, true, false)
	state.pendingJumpKey = fileKey
	if closeDrawer {
		state.IndexDrawerOpen = false
		state.drawerJustOpened = false
	}
	if onSelect != nil {
		onSelect(file.Path)
	}
}
