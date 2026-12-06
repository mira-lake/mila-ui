package threadpanel

import (
	"fmt"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	changesSplitDiffThreshold float32 = 760
	changesSidebarWidth       float32 = 240
	changesInlineActionsWidth float32 = 310
	changesDiffHeaderSingleW  float32 = 560
	changesBarMinHeight       float32 = 36
	changesTreeFitMaxHeight   float32 = 4000
	changesMinDiffHeight      float32 = 180
	changesDefaultDiffHeight  float32 = 320
	changesDiffChromeReserve  float32 = 46
	changesNotesMaxHeight     float32 = 160
	changesStatsSlotWidth     float32 = 46
	changesViewedSlotWidth    float32 = 22
	changesActionButtonSize   float32 = theme.ControlHeightMini
	changesMaxLookaheadLines          = 20000
	changesLookaheadWindow            = 32
	changesDirIDPrefix                = "dir:"
)

var defaultChangeScopes = []ChangeScope{
	ChangeScopeUncommitted,
	ChangeScopeBranch,
	ChangeScopeTurn,
	ChangeScopeCommit,
}

// ChangesPanel renders the desktop changes and diff review inspector panel.
// Below WideSplitThreshold it presents a list-first layout with single-file Unified
// diff drill-down; at or above WideSplitThreshold it presents a collapsible file
// sidebar beside a live diffviewer.DiffViewer (switching automatically to Split at
// 760 DIP and above unless overridden by ChangesState.SplitModeOverride).
// All state is caller-owned via state; ChangesPanel panics if state is nil.
func ChangesPanel(c *ui.Context, state *ChangesState, data ChangesData, o ChangesOptions) ui.Element {
	if state == nil {
		panic("threadpanel: a retained ChangesState is required")
	}
	ensureChangesGroupFlags(state)

	tok := theme.TokensOf(c)
	reduced := motion.Reduced(c, o.ReduceMotion)
	panelWidth := resolveChangesWidth(c, state, o.Width)
	wide := panelWidth >= WideSplitThreshold
	label := o.Label
	if label == "" {
		label = panelText(c, "threadPanelChangesTitle", nil)
	}

	root := ui.Column(c).Fill().MinWidth(0).MinHeight(0).Bind(&state.rootHandle).
		Background(tok.Surface.Canvas).Role(ui.RoleGroup).Label(label)
	if isFinitePositive(o.Width) {
		root.Width(o.Width)
	}

	selected, hasSelected := findSelectedChangeFile(data.Files, state.SelectedPath, state.selectedStaged, state.hasSelectedStaged)
	if hasSelected {
		// Sync resolved group identity so moving a file between Staged and
		// Changes keeps tree and flat-list highlights aligned with the diff pane.
		state.selectedStaged = selected.Staged
		state.hasSelectedStaged = true
	}

	return root.Children(func() {
		if len(data.Files) == 0 {
			renderChangesTopBar(c, state, data, o, wide, false, reduced)
			ui.Column(c.Key("empty-body")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Children(func() {
				renderEmptyPanelState(c, icons.FileDiff(), panelText(c, "threadPanelChangesEmpty", nil), "")
			})
			if len(data.Notes) > 0 {
				renderChangesNotesShelf(c, state, data, o, wide, reduced)
			}
			return
		}

		if !wide && state.DetailOpen {
			renderChangesNarrowDetail(c, state, data, o, selected, hasSelected, panelWidth, reduced)
		} else if !wide {
			filtered := filterChangeFiles(data.Files, state.HideTests, state.FilterQuery)
			staged, unstaged := partitionChangeFiles(filtered)
			renderChangesTopBar(c, state, data, o, false, false, reduced)
			renderChangesFilterBar(c, state, reduced)
			renderChangesFilePane(c, state, data, o, filtered, staged, unstaged, false, panelWidth, reduced)
		} else {
			renderChangesTopBar(c, state, data, o, true, true, reduced)
			diffPaneWidth := panelWidth
			if !state.TreeCollapsed {
				diffPaneWidth = max(0, panelWidth-changesSidebarWidth)
			}
			ui.Row(c.Key("split-body")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Children(func() {
				if !state.TreeCollapsed {
					filtered := filterChangeFiles(data.Files, state.HideTests, state.FilterQuery)
					staged, unstaged := partitionChangeFiles(filtered)
					sidebarCol := ui.Column(c.Key("sidebar")).Width(changesSidebarWidth).FillHeight().Shrink(0).MinWidth(0).MinHeight(0)
					applyLeadingPaneDivider(c, tok, sidebarCol).Children(func() {
						renderChangesFilterBar(c, state, reduced)
						renderChangesFilePane(c, state, data, o, filtered, staged, unstaged, true, changesSidebarWidth, reduced)
					})
				}
				renderChangesDiffPane(c, state, data, o, selected, hasSelected, true, panelWidth, diffPaneWidth, reduced)
			})
		}

		if len(data.Notes) > 0 {
			renderChangesNotesShelf(c, state, data, o, wide, reduced)
		}
	})
}

func ensureChangesGroupFlags(state *ChangesState) {
	if state.StagedOpen == nil {
		open := true
		state.StagedOpen = &open
	}
	if state.UnstagedOpen == nil {
		open := true
		state.UnstagedOpen = &open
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

func renderChangesTopBar(c *ui.Context, state *ChangesState, data ChangesData, o ChangesOptions, wide, showTreeToggle, reduced bool) {
	tok := theme.TokensOf(c)
	choices, activeScope := changesScopeChoices(c, data)
	selectedScope := string(activeScope)
	added, deleted := aggregateChangeStats(data.Files)
	reviewed := state.ReviewedCount(data.Files)
	total := len(data.Files)
	reviewedText := panelText(c, "threadPanelChangesReviewedCount", map[string]any{
		"reviewed": reviewed,
		"total":    total,
	})
	reviewedInk := tok.Text.Muted
	if total > 0 && reviewed == total {
		reviewedInk = tok.Status.Success.Text
	}
	hideTestsLabel := panelText(c, "threadPanelChangesHideTests", nil)
	modeLabel := panelText(c, "threadPanelChangesListMode", nil)
	modeIcon := icons.List()
	if state.ListMode {
		modeLabel = panelText(c, "threadPanelChangesTreeMode", nil)
		modeIcon = icons.FolderTree()
	}

	bar := ui.Column(c.Key("top-bar")).FillWidth().Shrink(0).MinWidth(0).
		Padding(theme.SpaceMicro, theme.SpaceTight).Gap(theme.SpaceMicro).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seamColor(tok))

	renderToggles := func() {
		button.IconButton(c.Key("hide-tests"), hideTestsLabel, icons.FlaskConical(), button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			Selected:     state.HideTests,
			ReduceMotion: reduced,
		}).OnClick(func() {
			state.HideTests = !state.HideTests
		})
		button.IconButton(c.Key("view-mode"), modeLabel, modeIcon, button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			ReduceMotion: reduced,
		}).OnClick(func() {
			state.ListMode = !state.ListMode
		})
	}

	bar.Children(func() {
		if wide {
			ui.Row(c.Key("top-row")).FillWidth().MinHeight(changesBarMinHeight - 2*theme.SpaceMicro).
				MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
				if showTreeToggle {
					toggleLabel := panelText(c, "threadPanelChangesToggleTree", nil)
					toggleIcon := icons.PanelLeftClose()
					if state.TreeCollapsed {
						toggleIcon = icons.PanelLeftOpen()
					}
					button.IconButton(c.Key("toggle-tree"), toggleLabel, toggleIcon, button.Style{
						Variant:      button.Quiet,
						Size:         button.Compact,
						ReduceMotion: reduced,
					}).Expanded(!state.TreeCollapsed).OnClick(func() {
						state.TreeCollapsed = !state.TreeCollapsed
					})
				}
				picker.Select(c.Key("scope"), &selectedScope, choices, picker.SelectOptions{
					Variant: picker.SelectMinimal,
					Label:   panelText(c, "threadPanelChangesScope", nil),
					OnChange: func() {
						if o.OnScopeChange != nil {
							o.OnScopeChange(ChangeScope(selectedScope))
						}
					},
				}).Shrink(1).MaxWidth(210)
				if activeScope == ChangeScopeBranch && data.BaseLabel != "" {
					ui.Text(c.Key("base-label"), data.BaseLabel).Font(tok.Typography.MonoFont).
						FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).
						SingleLine().Ellipsis("…").MaxWidth(120)
				}
				if total > 0 {
					diffviewer.DiffStats(c.Key("aggregate-stats"), diffviewer.DiffStatsOptions{
						Added:   added,
						Deleted: deleted,
						Status:  diffviewer.StatsComplete,
						Variant: diffviewer.StatsNumbers,
					}).Shrink(0)
				}
				ui.Box(c).Grow(1).MinWidth(0).AccessHidden(true)
				if total > 0 {
					ui.Text(c.Key("reviewed-count"), reviewedText).
						FontSize(tok.Typography.Caption).FontFeatures("tnum").
						TextColor(reviewedInk).SingleLine().Shrink(0)
				}
				renderToggles()
			})
			return
		}

		ui.Row(c.Key("top-row-primary")).FillWidth().MinHeight(theme.ControlHeightCompact).
			MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
			picker.Select(c.Key("scope"), &selectedScope, choices, picker.SelectOptions{
				Variant: picker.SelectMinimal,
				Label:   panelText(c, "threadPanelChangesScope", nil),
				OnChange: func() {
					if o.OnScopeChange != nil {
						o.OnScopeChange(ChangeScope(selectedScope))
					}
				},
			}).MinWidth(0).Shrink(1).MaxWidth(220)
			if activeScope == ChangeScopeBranch && data.BaseLabel != "" {
				ui.Text(c.Key("base-label"), data.BaseLabel).Font(tok.Typography.MonoFont).
					FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).
					SingleLine().Ellipsis("…").MinWidth(0).Shrink(1)
			}
			ui.Box(c).Grow(1).MinWidth(0).AccessHidden(true)
			renderToggles()
		})
		if total > 0 {
			ui.Row(c.Key("top-row-meta")).FillWidth().MinWidth(0).
				AlignItems(ui.Center).Gap(theme.SpaceTight).Padding(0, theme.SpaceHairline).Children(func() {
				diffviewer.DiffStats(c.Key("aggregate-stats"), diffviewer.DiffStatsOptions{
					Added:   added,
					Deleted: deleted,
					Status:  diffviewer.StatsComplete,
					Variant: diffviewer.StatsNumbers,
				}).Shrink(0)
				ui.Box(c).Grow(1).MinWidth(0).AccessHidden(true)
				ui.Text(c.Key("reviewed-count"), reviewedText).
					FontSize(tok.Typography.Caption).FontFeatures("tnum").
					TextColor(reviewedInk).SingleLine().Shrink(0)
			})
		}
	})
}

func changesScopeChoices(c *ui.Context, data ChangesData) ([]picker.SelectOption, ChangeScope) {
	scopes := data.ScopeOptions
	if len(scopes) == 0 {
		scopes = defaultChangeScopes
	}
	active := data.Scope
	if active == "" {
		active = scopes[0]
	}
	seen := make(map[ChangeScope]bool, len(scopes)+1)
	choices := make([]picker.SelectOption, 0, len(scopes)+1)
	add := func(scope ChangeScope) {
		if scope == "" || seen[scope] {
			return
		}
		seen[scope] = true
		opt := picker.SelectOption{
			ID:    string(scope),
			Label: changesScopeLabel(c, scope),
		}
		if scope == ChangeScopeBranch && data.BaseLabel != "" {
			opt.Meta = data.BaseLabel
		}
		choices = append(choices, opt)
	}
	for _, scope := range scopes {
		add(scope)
	}
	add(active)
	return choices, active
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

func renderChangesFilterBar(c *ui.Context, state *ChangesState, reduced bool) {
	filterLabel := panelText(c, "threadPanelChangesFilter", nil)
	ui.Column(c.Key("filter-bar")).FillWidth().Shrink(0).MinWidth(0).
		Padding(theme.SpaceTight, theme.SpaceTight, theme.SpaceMicro, theme.SpaceTight).Children(func() {
		input.SearchInput(c.Key("filter"), &state.FilterQuery, input.SearchOptions{
			Label:        filterLabel,
			Placeholder:  filterLabel,
			Size:         button.Compact,
			ReduceMotion: reduced,
		})
	})
}

func renderChangesFilePane(
	c *ui.Context,
	state *ChangesState,
	data ChangesData,
	o ChangesOptions,
	filtered, staged, unstaged []ChangeFile,
	wide bool,
	paneWidth float32,
	reduced bool,
) {
	if len(filtered) == 0 {
		ui.Column(c.Key("filtered-empty")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Children(func() {
			renderEmptyPanelState(c, icons.Filter(), panelText(c, "threadPanelChangesEmpty", nil), "")
		})
		return
	}

	ui.Scroll(c.Key("file-list-scroll")).TrackScroll(&state.ListScroll).
		FillWidth().Grow(1).MinWidth(0).MinHeight(0).Children(func() {
		ui.Column(c.Key("file-list-content")).FillWidth().MinWidth(0).Padding(theme.SpaceMicro, 0).Children(func() {
			if data.AllowStaging && len(staged) > 0 {
				renderChangesGroup(c, state, data, o, "staged", panelText(c, "threadPanelChangesStaged", nil),
					state.StagedOpen, staged, &state.stagedTree, &state.stagedList, wide, paneWidth, len(unstaged) == 0, reduced)
				if len(unstaged) > 0 {
					renderChangesGroup(c, state, data, o, "unstaged", panelText(c, "threadPanelChangesUnstaged", nil),
						state.UnstagedOpen, unstaged, &state.unstagedTree, &state.unstagedList, wide, paneWidth, true, reduced)
				}
				return
			}
			// Keep the flat/single group on unstagedTree/unstagedList and clear staged cache state when hidden.
			if state.stagedTree.initialized && len(state.stagedTree.snapshot) > 0 {
				state.stagedTree.sync("staged", nil)
			}
			renderChangesCollection(c, state, data, o, "unstaged", panelText(c, "threadPanelChangesTitle", nil),
				filtered, &state.unstagedTree, &state.unstagedList, wide, paneWidth, false, reduced)
		})
	})
}

func renderChangesGroup(
	c *ui.Context,
	state *ChangesState,
	data ChangesData,
	o ChangesOptions,
	groupID, title string,
	open *bool,
	files []ChangeFile,
	tree *changesFileTree,
	listState *list.State,
	wide bool,
	paneWidth float32,
	isLast, reduced bool,
) {
	tok := theme.TokensOf(c)
	countText := strconv.Itoa(len(files))
	section := card.ExpandableCard(c.Key("group-"+groupID), open, card.ExpandableCardOptions{
		Title:             title,
		Flat:              true,
		LeadingDisclosure: true,
		Summary: func() {
			ui.Text(c, countText).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextColor(tok.Text.Muted)
		},
	}, func() {
		ui.Column(c).MinWidth(0).Margin(0, -theme.SpaceTight).Children(func() {
			renderChangesCollection(c, state, data, o, groupID, title, files, tree, listState, wide, paneWidth, true, reduced)
		})
	})
	if isLast {
		section.BorderWidth(0)
	}
}

func renderChangesCollection(
	c *ui.Context,
	state *ChangesState,
	data ChangesData,
	o ChangesOptions,
	groupID, label string,
	files []ChangeFile,
	tree *changesFileTree,
	listState *list.State,
	wide bool,
	paneWidth float32,
	inGroup, reduced bool,
) {
	if state.ListMode {
		renderChangesFlatList(c, state, data, o, groupID, label, files, listState, wide, inGroup, reduced)
		return
	}
	renderChangesTree(c, state, data, o, groupID, label, files, tree, wide, paneWidth, reduced)
}

func changesRowActionCount(data ChangesData, o ChangesOptions, files []ChangeFile) int {
	maxCount := 0
	for i := range files {
		count := 0
		if data.AllowStaging {
			if files[i].Staged && o.OnUnstageFile != nil {
				count++
			} else if !files[i].Staged && o.OnStageFile != nil {
				count++
			}
		}
		if o.OnRevertFile != nil {
			count++
		}
		if count > maxCount {
			maxCount = count
		}
	}
	return maxCount
}

func renderChangesTree(
	c *ui.Context,
	state *ChangesState,
	data ChangesData,
	o ChangesOptions,
	groupID, label string,
	files []ChangeFile,
	tree *changesFileTree,
	wide bool,
	paneWidth float32,
	reduced bool,
) {
	tree.sync(groupID, files)
	outerTok := theme.TokensOf(c)
	var viewedColor ui.Color
	if outerTok.Mode != theme.AppearanceBlack {
		viewedColor = outerTok.Action.Primary
	}

	var activeItem filetree.Item
	if file, ok := tree.files[state.SelectedPath]; ok && (!state.hasSelectedStaged || !data.AllowStaging || file.Staged == state.selectedStaged) {
		activeItem = filetree.Item{
			Ref: filetree.FileRef{Source: "changes", Window: groupID, Path: file.Path},
			ID:  file.Path,
		}
		if wide {
			tree.state.Selected = file.Path
		} else {
			// Clear native row selection while browsing in narrow mode so
			// re-clicking the previously inspected file fires Activate again.
			tree.state.Selected = ""
		}
	} else {
		tree.state.Selected = ""
	}

	maxActions := changesRowActionCount(data, o, files)
	inlineActions := paneWidth >= changesInlineActionsWidth && maxActions > 0
	actionSlotW := float32(maxActions)*changesActionButtonSize + float32(max(0, maxActions-1))*theme.SpaceHairline
	trailingW := changesStatsSlotWidth + theme.SpaceMicro + changesViewedSlotWidth
	if inlineActions {
		trailingW += theme.SpaceMicro + actionSlotW
	} else if maxActions > 0 {
		trailingW = max(changesStatsSlotWidth, actionSlotW) + theme.SpaceMicro + changesViewedSlotWidth
	}

	filetree.FileTree(c.Key("tree-"+groupID), &tree.state, filetree.Options{
		Label:         label,
		HideHeader:    true,
		FitContent:    true,
		Height:        changesTreeFitMaxHeight,
		Compact:       true,
		ReadOnly:      true,
		Active:        activeItem,
		TrailingWidth: trailingW,
		Activate: func(item filetree.Item, _ bool) {
			if file, ok := tree.files[item.ID]; ok {
				selectChangeFile(state, file.Path, file.Staged, !wide, o.OnSelectFile)
			}
		},
		Trailing: func(c *ui.Context, item filetree.Item) {
			if file, ok := tree.files[item.ID]; ok {
				renderChangesTreeTrailing(c, state, data, o, file, viewedColor, maxActions, actionSlotW, inlineActions, reduced)
				return
			}
			if count, ok := tree.counts[item.ID]; ok {
				rowTok := theme.TokensOf(c)
				ui.Text(c, strconv.Itoa(count)).FontSize(rowTok.Typography.Caption).
					FontFeatures("tnum").TextColor(rowTok.Text.Muted).SingleLine()
			}
		},
	}).BorderWidth(0).Radius(0)
}

func renderChangesTreeTrailing(
	c *ui.Context,
	state *ChangesState,
	data ChangesData,
	o ChangesOptions,
	file ChangeFile,
	viewedColor ui.Color,
	maxActions int,
	actionSlotW float32,
	inlineActions, reduced bool,
) {
	hasActions := changesFileHasActions(data, o, file)
	slot := ui.Row(c.Key("trailing-slot")).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.End).Gap(theme.SpaceMicro)
	slot.Children(func() {
		if inlineActions {
			diffviewer.DiffStats(c.Key("stats"), diffviewer.DiffStatsOptions{
				Added:   file.Added,
				Deleted: file.Deleted,
				Status:  diffviewer.StatsComplete,
				Variant: diffviewer.StatsNumbers,
			}).Shrink(0)
			if maxActions > 0 {
				actions := ui.Row(c.Key("actions")).Width(actionSlotW).Shrink(0).AlignItems(ui.Center).Justify(ui.End).Gap(theme.SpaceHairline)
				actions.Children(func() {
					if hasActions {
						renderChangesRowActions(c, data, o, file, reduced)
					}
				})
				if hasActions {
					overlay.ApplyActionReveal(c, slot, actions, overlay.ActionRevealOptions{
						ReduceMotion: reduced,
					})
				}
			}
		} else {
			boxW := changesStatsSlotWidth
			if maxActions > 0 {
				boxW = max(boxW, actionSlotW)
			}
			box := ui.Box(c.Key("stats-or-actions")).Width(boxW).Height(changesActionButtonSize).Shrink(0).AlignItems(ui.Center)
			box.Children(func() {
				statsRow := ui.Row(c.Key("stats-wrap")).Absolute().Left(0).Right(0).Top(0).Bottom(0).
					AlignItems(ui.Center).Justify(ui.End).PassThrough()
				statsRow.Children(func() {
					diffviewer.DiffStats(c.Key("stats"), diffviewer.DiffStatsOptions{
						Added:   file.Added,
						Deleted: file.Deleted,
						Status:  diffviewer.StatsComplete,
						Variant: diffviewer.StatsNumbers,
					}).Shrink(0)
				})
				if hasActions {
					actions := ui.Row(c.Key("actions")).Absolute().Left(0).Right(0).Top(0).Bottom(0).
						AlignItems(ui.Center).Justify(ui.End).Gap(theme.SpaceHairline)
					actions.Children(func() {
						renderChangesRowActions(c, data, o, file, reduced)
					})
					revealed := overlay.ApplyActionReveal(c, slot, actions, overlay.ActionRevealOptions{
						ReduceMotion: reduced,
					})
					if revealed {
						statsRow.Opacity(0)
					}
				}
			})
		}
		renderRowViewedCheckbox(c, state, file, viewedColor, o.OnViewedChange)
	})
}

func renderChangesFlatList(
	c *ui.Context,
	state *ChangesState,
	data ChangesData,
	o ChangesOptions,
	groupID, label string,
	files []ChangeFile,
	listState *list.State,
	wide, inGroup, reduced bool,
) {
	items := make([]list.Item, 0, len(files))
	seen := make(map[string]bool, len(files))
	fileByPath := make(map[string]ChangeFile, len(files))
	for _, f := range files {
		if f.Path == "" || seen[f.Path] {
			continue
		}
		seen[f.Path] = true
		fileByPath[f.Path] = f
		file := f
		dir := pathcore.LiteralDir(file.Path)
		title := pathcore.LiteralBase(file.Path)
		context := ""
		if dir != "." {
			context = dir
		}
		var actionsFn func(*ui.Context)
		if changesFileHasActions(data, o, file) {
			actionsFn = func(c *ui.Context) {
				ui.Row(c.Key("actions")).AlignItems(ui.Center).Gap(theme.SpaceHairline).Children(func() {
					renderChangesRowActions(c, data, o, file, reduced)
				})
			}
		}
		items = append(items, list.Item{
			ID:      file.Path,
			Title:   title,
			Context: context,
			Icon:    icons.File(),
			Trailing: func(c *ui.Context) {
				ui.Row(c.Key("trailing")).AlignItems(ui.Center).Justify(ui.End).Gap(theme.SpaceMicro).Children(func() {
					diffviewer.DiffStats(c.Key("stats"), diffviewer.DiffStatsOptions{
						Added:   file.Added,
						Deleted: file.Deleted,
						Status:  diffviewer.StatsComplete,
						Variant: diffviewer.StatsNumbers,
					}).Shrink(0)
					renderRowViewedCheckbox(c, state, file, ui.Color{}, o.OnViewedChange)
				})
			},
			Actions: actionsFn,
		})
	}

	selectedID := ""
	if f, ok := fileByPath[state.SelectedPath]; ok && (!state.hasSelectedStaged || !data.AllowStaging || f.Staged == state.selectedStaged) {
		selectedID = f.Path
	}
	maxActions := changesRowActionCount(data, o, files)
	actionsW := float32(0)
	if maxActions > 0 {
		actionsW = float32(maxActions)*changesActionButtonSize + float32(max(0, maxActions-1))*theme.SpaceHairline
	}
	trailingW := changesStatsSlotWidth + theme.SpaceMicro + changesViewedSlotWidth

	selectOnly := func(id string) {
		if f, ok := fileByPath[id]; ok {
			selectChangeFile(state, f.Path, f.Staged, false, o.OnSelectFile)
		}
	}
	activate := func(id string) {
		if f, ok := fileByPath[id]; ok {
			selectChangeFile(state, f.Path, f.Staged, !wide, o.OnSelectFile)
		}
	}

	padX := theme.SpaceMicro
	if inGroup {
		padX = 0
	}
	ui.Column(c.Key("list-wrap-"+groupID)).FillWidth().MinWidth(0).Padding(0, padX).Children(func() {
		list.List(c.Key("list-"+groupID), listState, items, list.Options{
			Label:         label,
			SelectedID:    selectedID,
			EmptyMessage:  panelText(c, "threadPanelChangesEmpty", nil),
			RevealActions: true,
			TrailingWidth: trailingW,
			ActionsWidth:  actionsW,
			OnSelect:      selectOnly,
			OnActivate:    activate,
		})
	})
}

func changesFileHasActions(data ChangesData, o ChangesOptions, file ChangeFile) bool {
	if data.AllowStaging {
		if file.Staged && o.OnUnstageFile != nil {
			return true
		}
		if !file.Staged && o.OnStageFile != nil {
			return true
		}
	}
	return o.OnRevertFile != nil
}

func renderChangesRowActions(c *ui.Context, data ChangesData, o ChangesOptions, file ChangeFile, reduced bool) {
	if data.AllowStaging {
		if file.Staged && o.OnUnstageFile != nil {
			tip := panelText(c, "threadPanelChangesUnstage", nil)
			path := file.Path
			onUnstage := o.OnUnstageFile
			button.IconButton(c.Key("unstage"), tip, icons.Minus(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Mini,
				ReduceMotion: reduced,
			}).Label(tip + ": " + path).OnClick(func() {
				onUnstage(path)
			})
		} else if !file.Staged && o.OnStageFile != nil {
			tip := panelText(c, "threadPanelChangesStage", nil)
			path := file.Path
			onStage := o.OnStageFile
			button.IconButton(c.Key("stage"), tip, icons.Plus(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Mini,
				ReduceMotion: reduced,
			}).Label(tip + ": " + path).OnClick(func() {
				onStage(path)
			})
		}
	}
	if o.OnRevertFile != nil {
		tip := panelText(c, "threadPanelChangesRevert", nil)
		path := file.Path
		onRevert := o.OnRevertFile
		button.IconButton(c.Key("revert"), tip, icons.Undo2(), button.Style{
			Variant:      button.Quiet,
			Size:         button.Mini,
			ReduceMotion: reduced,
		}).Label(tip + ": " + path).OnClick(func() {
			onRevert(path)
		})
	}
}

func renderRowViewedCheckbox(c *ui.Context, state *ChangesState, file ChangeFile, color ui.Color, onChange func(path, revision string, viewed bool)) {
	viewedLabel := panelText(c, "threadPanelChangesViewed", nil)
	checked := state.isFileViewed(file)
	captured := file
	checkbox.Checkbox(c.Key("viewed"), &checked, checkbox.Options{
		Label:     viewedLabel + ": " + captured.Path,
		Color:     color,
		HideLabel: true,
	}).Size(changesViewedSlotWidth, changesViewedSlotWidth).Tooltip(viewedLabel).OnClick(func() {
		state.setFileViewed(captured, checked)
		if onChange != nil {
			onChange(captured.Path, captured.Revision, checked)
		}
	})
}

func renderChangesNarrowDetail(
	c *ui.Context,
	state *ChangesState,
	data ChangesData,
	o ChangesOptions,
	selected ChangeFile,
	hasSelected bool,
	panelWidth float32,
	reduced bool,
) {
	title := panelText(c, "threadPanelChangesTitle", nil)
	if hasSelected {
		title = pathcore.LiteralBase(selected.Path)
	} else if state.SelectedPath != "" {
		title = pathcore.LiteralBase(state.SelectedPath)
	}
	renderDrillBackBar(c, title, func() {
		state.DetailOpen = false
		state.stagedTree.state.Selected = ""
		state.unstagedTree.state.Selected = ""
	}, func() {
		if !hasSelected {
			return
		}
		ui.Row(c.Key("narrow-trailing")).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceHairline).Children(func() {
			diffviewer.DiffStats(c.Key("file-stats"), diffviewer.DiffStatsOptions{
				Added:   selected.Added,
				Deleted: selected.Deleted,
				Status:  diffviewer.StatsComplete,
				Variant: diffviewer.StatsNumbers,
			}).Shrink(0)
			if o.OnOpenInWorkspace != nil {
				openLabel := panelText(c, "threadPanelOpenInWorkspace", nil)
				filePath := selected.Path
				onOpen := o.OnOpenInWorkspace
				button.IconButton(c.Key("open-workspace"), openLabel, icons.ExternalLink(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: reduced,
				}).OnClick(func() {
					onOpen(filePath)
				})
			}
		})
	}, reduced)

	if !hasSelected {
		ui.Column(c.Key("detail-empty")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Children(func() {
			renderEmptyPanelState(c, icons.FileDiff(), panelText(c, "threadPanelChangesSelectFile", nil), "")
		})
		return
	}

	renderChangesDiffPane(c, state, data, o, selected, true, false, panelWidth, panelWidth, reduced)
}

func renderChangesDiffPane(
	c *ui.Context,
	state *ChangesState,
	data ChangesData,
	o ChangesOptions,
	selected ChangeFile,
	hasSelected, wide bool,
	panelWidth, diffPaneWidth float32,
	reduced bool,
) {
	ui.Column(c.Key("diff-pane")).Grow(1).FillHeight().MinWidth(0).MinHeight(0).Children(func() {
		if !hasSelected {
			renderEmptyPanelState(c, icons.FileDiff(), panelText(c, "threadPanelChangesSelectFile", nil), "")
			return
		}
		renderChangesDiffHeader(c, state, data, o, selected, wide, diffPaneWidth, reduced)
		syncChangesDiffState(state, selected, wide, panelWidth)

		ui.Column(c.Key("diff-body")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Bind(&state.diffViewport).Children(func() {
			diffH := resolveDiffHeight(c, state)
			ui.Scroll(c.Key("diff-scroll")).TrackScroll(&state.Scroll).Fill().MinWidth(0).MinHeight(0).Children(func() {
				ui.Column(c.Key("diff-inset")).FillWidth().MinWidth(0).Padding(theme.SpaceTight).Children(func() {
					diffviewer.DiffViewer(c.Key("diff-viewer"), &state.DiffState, diffviewer.Options{
						Title:      selected.Path,
						Height:     diffH,
						HideHeader: true,
						HideStatus: false,
					})
				})
			})
		})

		if state.pendingScroll && state.pendingScrollPath == selected.Path && state.pendingScrollLine > 0 && !state.DiffState.Comparing() {
			top := state.DiffState.LineTop(editor.DiffNew, state.pendingScrollLine-1)
			if top >= 0 {
				state.DiffState.SetScrollY(top)
			}
			state.pendingScroll = false
		}
	})
}

func renderChangesDiffHeader(
	c *ui.Context,
	state *ChangesState,
	data ChangesData,
	o ChangesOptions,
	file ChangeFile,
	wide bool,
	diffPaneWidth float32,
	reduced bool,
) {
	tok := theme.TokensOf(c)
	viewedLabel := panelText(c, "threadPanelChangesViewed", nil)
	wsLabel := panelText(c, "threadPanelChangesIgnoreWhitespace", nil)
	copyLabel := panelText(c, "threadPanelCopyPath", nil)
	openLabel := panelText(c, "threadPanelOpenInWorkspace", nil)

	renderControls := func(includeOpen, includeCopy bool) {
		if len(data.Notes) > 0 {
			renderChangesCommentsNav(c, state, data, o, !wide, reduced)
		}
		button.IconButton(c.Key("ignore-ws"), wsLabel, icons.Space(), button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			Selected:     state.IgnoreWhitespace,
			ReduceMotion: reduced,
		}).OnClick(func() {
			state.IgnoreWhitespace = !state.IgnoreWhitespace
		})
		if includeCopy {
			button.CopyButton(c.Key("copy-path"), copyLabel, file.Path, button.CopyButtonOptions{
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					IconOnly:     true,
					ReduceMotion: reduced,
				},
			}).AlignSelf(ui.Center)
		}
		checked := state.isFileViewed(file)
		capturedFile := file
		filePath := file.Path
		onViewed := o.OnViewedChange
		checkbox.Checkbox(c.Key("header-viewed"), &checked, checkbox.Options{
			Label: viewedLabel,
		}).Shrink(0).OnClick(func() {
			state.setFileViewed(capturedFile, checked)
			if onViewed != nil {
				onViewed(capturedFile.Path, capturedFile.Revision, checked)
			}
		})
		if includeOpen && o.OnOpenInWorkspace != nil {
			onOpen := o.OnOpenInWorkspace
			button.IconButton(c.Key("open-workspace"), openLabel, icons.ExternalLink(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				ReduceMotion: reduced,
			}).OnClick(func() {
				onOpen(filePath)
			})
		}
	}

	header := ui.Column(c.Key("diff-header")).FillWidth().Shrink(0).MinWidth(0).
		Padding(theme.SpaceMicro, theme.SpaceTight).Gap(theme.SpaceHairline).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seamColor(tok)).
		Background(tok.Surface.Subtle)

	header.Children(func() {
		if !wide {
			// Narrow drill-down already displays the filename, stats, and open action in renderDrillBackBar.
			ui.Row(c.Key("narrow-controls")).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Wrap().Children(func() {
				renderControls(false, true)
			})
			return
		}

		renderTitleRow := func(trailing func()) {
			ui.Row(c.Key("wide-title-row")).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
				ui.Icon(c, icons.FileDiff()).Size(theme.IconSmall, theme.IconSmall).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
				ui.Text(c, file.Path).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).
					FontWeight(500).TextColor(tok.Text.Primary).SingleLine().Ellipsis("…").
					Tooltip(file.Path).MinWidth(48).Grow(1)
				diffviewer.DiffStats(c.Key("file-stats"), diffviewer.DiffStatsOptions{
					Added:   file.Added,
					Deleted: file.Deleted,
					Status:  diffviewer.StatsComplete,
					Variant: diffviewer.StatsNumbers,
				}).Shrink(0)
				if trailing != nil {
					trailing()
				}
			})
		}

		if diffPaneWidth >= changesDiffHeaderSingleW {
			renderTitleRow(func() {
				renderControls(true, true)
			})
			return
		}

		renderTitleRow(func() {
			button.CopyButton(c.Key("copy-path"), copyLabel, file.Path, button.CopyButtonOptions{
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					IconOnly:     true,
					ReduceMotion: reduced,
				},
			}).AlignSelf(ui.Center)
			if o.OnOpenInWorkspace != nil {
				filePath := file.Path
				onOpen := o.OnOpenInWorkspace
				button.IconButton(c.Key("open-workspace"), openLabel, icons.ExternalLink(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: reduced,
				}).OnClick(func() {
					onOpen(filePath)
				})
			}
		})
		ui.Row(c.Key("wide-controls-row")).FillWidth().MinWidth(0).AlignItems(ui.Center).
			Justify(ui.End).Gap(theme.SpaceMicro).Wrap().Children(func() {
			renderControls(false, false)
		})
	})
}

func renderChangesCommentsNav(c *ui.Context, state *ChangesState, data ChangesData, o ChangesOptions, openDetail, reduced bool) {
	total := len(data.Notes)
	if total == 0 {
		return
	}
	tok := theme.TokensOf(c)
	activeIdx := clampNoteIndex(state.ActiveNoteIndex, total)
	navText := panelText(c, "threadPanelChangesCommentsNav", map[string]any{
		"current": activeIdx + 1,
		"total":   total,
	})
	notesBase := panelText(c, "threadPanelChangesNotes", map[string]any{"count": total})
	disabled := total <= 1

	ui.Row(c.Key("comments-nav")).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceHairline).Children(func() {
		button.IconButton(c.Key("note-prev"), notesBase+" ↑", icons.ChevronUp(), button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			Disabled:     disabled,
			ReduceMotion: reduced,
		}).OnClick(func() {
			stepReviewNote(state, data, -1, openDetail, o.OnSelectFile)
		})
		ui.Text(c.Key("note-counter"), navText).FontSize(tok.Typography.Caption).
			FontFeatures("tnum").TextColor(tok.Text.Secondary).SingleLine()
		button.IconButton(c.Key("note-next"), notesBase+" ↓", icons.ChevronDown(), button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			Disabled:     disabled,
			ReduceMotion: reduced,
		}).OnClick(func() {
			stepReviewNote(state, data, 1, openDetail, o.OnSelectFile)
		})
	})
}

func renderChangesNotesShelf(c *ui.Context, state *ChangesState, data ChangesData, o ChangesOptions, wide, reduced bool) {
	tok := theme.TokensOf(c)
	title := panelText(c, "threadPanelChangesNotes", map[string]any{"count": len(data.Notes)})
	copyLabel := panelText(c, "threadPanelChangesCopyNotes", nil)
	sendLabel := panelText(c, "threadPanelChangesSendNotes", nil)
	formatted := formatReviewNotes(data.Notes)
	activeIdx := clampNoteIndex(state.ActiveNoteIndex, len(data.Notes))

	ui.Column(c.Key("notes-shelf")).FillWidth().Shrink(0).MinWidth(0).
		Background(tok.Surface.Subtle).
		BorderWidth(theme.BorderWidthBase, 0, 0, 0).BorderColor(seamColor(tok)).Children(func() {
		card.ExpandableCard(c.Key("review-notes"), &state.NotesOpen, card.ExpandableCardOptions{
			Title:             title,
			Flat:              true,
			LeadingDisclosure: true,
			Actions: func() {
				button.CopyButton(c.Key("copy-notes"), copyLabel, formatted, button.CopyButtonOptions{
					Style: button.Style{
						Variant:      button.Quiet,
						Size:         button.Compact,
						IconOnly:     !wide,
						ReduceMotion: reduced,
					},
				}).AlignSelf(ui.Center)
				button.Button(c.Key("send-notes"), sendLabel, button.Options{
					Icon: icons.Send(),
					Style: button.Style{
						Variant:      button.Primary,
						Size:         button.Compact,
						Disabled:     o.OnSendNotes == nil,
						ReduceMotion: reduced,
					},
				}).OnClick(func() {
					if o.OnSendNotes != nil {
						o.OnSendNotes(slices.Clone(data.Notes))
					}
				})
			},
		}, func() {
			ui.Scroll(c.Key("notes-scroll")).TrackScroll(&state.notesScroll).
				FillWidth().MaxHeight(changesNotesMaxHeight).MinWidth(0).Children(func() {
				ui.Column(c.Key("notes-items")).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
					seenIDs := make(map[string]int, len(data.Notes))
					for i, note := range data.Notes {
						base := fmt.Sprintf("idx:%d", i)
						if note.ID != "" {
							base = "id:" + note.ID
						}
						key := base
						if n := seenIDs[base]; n > 0 {
							key = fmt.Sprintf("%s#%d", base, n)
						}
						seenIDs[base]++

						idx := i
						current := note
						isActive := idx == activeIdx
						row := ui.Column(c.Key(key)).FillWidth().MinWidth(0).
							Padding(theme.SpaceMicro, theme.SpaceTight).Gap(theme.SpaceHairline).
							Radius(tok.Radius.Control)
						if isActive {
							row.Background(tok.Selection.Surface).Border(theme.BorderWidthBase, tok.Selection.Border)
						} else {
							row.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, seamColor(tok))
						}
						row.Children(func() {
							loc := formatNoteLocation(current)
							if loc != "" {
								button.Button(c.Key("jump"), loc, button.Options{
									Icon: icons.MessageSquare(),
									Style: button.Style{
										Variant:      button.Quiet,
										Size:         button.Mini,
										ReduceMotion: reduced,
									},
								}).AlignSelf(ui.Start).Padding(0, theme.SpaceHairline).Font(tok.Typography.MonoFont).OnClick(func() {
									jumpToReviewNote(state, data, idx, !wide, o.OnSelectFile)
								})
							}
							if current.Body != "" {
								ui.Text(c, current.Body).FontSize(tok.Typography.Caption).
									TextColor(tok.Text.Primary).FillWidth().MinWidth(0)
							}
						})
					}
				})
			})
		}).BorderWidth(0)
	})
}

func (t *changesFileTree) sync(groupID string, files []ChangeFile) {
	// Fast path: when already initialized and the unique file signatures match
	// in-place, refresh retained ChangeFile metadata without reallocating maps
	// or rebuilding the FileTree node hierarchy.
	if t.initialized && changesFilesMatchSnapshot(t.snapshot, files) {
		for _, f := range files {
			if f.Path != "" {
				t.files[f.Path] = f
			}
		}
		return
	}
	sig := make([]changesTreeSig, 0, len(files))
	seen := make(map[string]bool, len(files))
	nextFiles := make(map[string]ChangeFile, len(files))
	for _, f := range files {
		if f.Path == "" || seen[f.Path] {
			continue
		}
		seen[f.Path] = true
		nextFiles[f.Path] = f
		sig = append(sig, changesTreeSig{path: f.Path, added: f.Added, deleted: f.Deleted})
	}
	if !t.initialized {
		t.initialized = true
		t.state = filetree.State{
			Ref: filetree.FileRef{Source: "changes", Window: groupID},
		}
		nodes, counts := buildChangesTreeNodes(files)
		t.state.Nodes = nodes
		t.files = nextFiles
		t.counts = counts
		t.snapshot = sig
		return
	}
	t.files = nextFiles
	if slices.Equal(t.snapshot, sig) {
		return
	}
	nodes, counts := buildChangesTreeNodes(files)
	t.state.Replace(nodes)
	t.counts = counts
	t.snapshot = sig
}

func changesFilesMatchSnapshot(snapshot []changesTreeSig, files []ChangeFile) bool {
	if len(snapshot) != len(files) {
		return false
	}
	for i, f := range files {
		if f.Path == "" || snapshot[i].path != f.Path || snapshot[i].added != f.Added || snapshot[i].deleted != f.Deleted {
			return false
		}
	}
	return true
}

func buildChangesTreeNodes(files []ChangeFile) ([]*filetree.FileNode, map[string]int) {
	var roots []*filetree.FileNode
	directories := make(map[string]*filetree.FileNode)
	counts := make(map[string]int)
	seen := make(map[string]bool, len(files))

	var ensureDir func(string) *filetree.FileNode
	ensureDir = func(dirPath string) *filetree.FileNode {
		if dirPath == "" || dirPath == "." || dirPath == "/" {
			return nil
		}
		if node := directories[dirPath]; node != nil {
			return node
		}
		parent := ensureDir(path.Dir(dirPath))
		id := changesDirIDPrefix + dirPath
		node := &filetree.FileNode{
			ID:        id,
			Name:      path.Base(dirPath),
			Path:      dirPath,
			Directory: true,
			Loaded:    true,
			Expanded:  true,
		}
		directories[dirPath] = node
		if parent == nil {
			roots = append(roots, node)
		} else {
			parent.Children = append(parent.Children, node)
		}
		return node
	}

	for _, file := range files {
		if file.Path == "" || seen[file.Path] {
			continue
		}
		seen[file.Path] = true
		slashPath := strings.ReplaceAll(file.Path, "\\", "/")
		cleaned := strings.TrimPrefix(path.Clean(slashPath), "./")
		dir := path.Dir(cleaned)
		parent := ensureDir(dir)
		node := &filetree.FileNode{
			ID:          file.Path,
			Name:        pathcore.LiteralBase(file.Path),
			Path:        file.Path,
			StatusLabel: fmt.Sprintf("+%d −%d", file.Added, file.Deleted),
		}
		if parent == nil {
			roots = append(roots, node)
		} else {
			parent.Children = append(parent.Children, node)
		}
		for cur := dir; cur != "" && cur != "." && cur != "/"; cur = path.Dir(cur) {
			counts[changesDirIDPrefix+cur]++
		}
	}
	for dirPath, node := range directories {
		node.StatusLabel = strconv.Itoa(counts[changesDirIDPrefix+dirPath])
	}
	return roots, counts
}

func syncChangesDiffState(state *ChangesState, file ChangeFile, wide bool, panelWidth float32) {
	key := changesDiffKey{
		path:             file.Path,
		revision:         file.Revision,
		oldText:          file.OldText,
		newText:          file.NewText,
		language:         file.Language,
		ignoreWhitespace: state.IgnoreWhitespace,
	}
	if !state.diffSynced || state.diffKey != key {
		oldSrc, newSrc := file.OldText, file.NewText
		if state.IgnoreWhitespace {
			oldSrc, newSrc = alignIgnoredWhitespace(oldSrc, newSrc)
		}
		oldBuf := editor.NewBuffer(oldSrc)
		newBuf := editor.NewBuffer(newSrc)
		var lang *editor.Language
		if file.Language != "" {
			lang = editor.LanguageNamed(file.Language)
		}
		if lang == nil && file.Path != "" {
			lang = editor.LanguageFor(file.Path)
		}
		if lang != nil {
			oldBuf.SetLanguage(lang)
			newBuf.SetLanguage(lang)
		}
		state.DiffState.Old = oldBuf
		state.DiffState.New = newBuf
		state.DiffState.Editable = false
		state.DiffState.SetScrollY(0)
		state.DiffState.SetSelectedLines(editor.DiffLineRange{}, false)
		state.diffKey = key
		state.diffSynced = true
	}
	state.DiffState.Layout = resolveDiffLayout(wide, panelWidth, state.SplitModeOverride)
}

func resolveDiffLayout(wide bool, panelWidth float32, override int) editor.DiffLayout {
	if !wide {
		return editor.DiffUnified
	}
	switch override {
	case 1:
		return editor.DiffUnified
	case 2:
		return editor.DiffSplit
	default:
		if panelWidth >= changesSplitDiffThreshold {
			return editor.DiffSplit
		}
		return editor.DiffUnified
	}
}

func resolveDiffHeight(c *ui.Context, state *ChangesState) float32 {
	if b := state.diffViewport.Bounds(c); isFinitePositive(b.H) {
		return max(changesMinDiffHeight, b.H-changesDiffChromeReserve)
	}
	if _, winH := c.Size(); isFinitePositive(winH) {
		return max(changesMinDiffHeight, winH-160)
	}
	return changesDefaultDiffHeight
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

func partitionChangeFiles(files []ChangeFile) (staged, unstaged []ChangeFile) {
	for _, f := range files {
		if f.Staged {
			staged = append(staged, f)
		} else {
			unstaged = append(unstaged, f)
		}
	}
	return staged, unstaged
}

func aggregateChangeStats(files []ChangeFile) (added, deleted uint64) {
	for i := range files {
		added = saturatingAddUint64(added, files[i].Added)
		deleted = saturatingAddUint64(deleted, files[i].Deleted)
	}
	return added, deleted
}

func findSelectedChangeFile(files []ChangeFile, selectedPath string, preferStaged, hasPrefer bool) (ChangeFile, bool) {
	if selectedPath == "" {
		return ChangeFile{}, false
	}
	var fallback ChangeFile
	foundFallback := false
	for _, f := range files {
		if f.Path != selectedPath {
			continue
		}
		if !hasPrefer || f.Staged == preferStaged {
			return f, true
		}
		if !foundFallback {
			fallback = f
			foundFallback = true
		}
	}
	return fallback, foundFallback
}

func selectChangeFile(state *ChangesState, filePath string, staged, openDetail bool, onSelect func(string)) {
	state.SelectedPath = filePath
	state.selectedStaged = staged
	state.hasSelectedStaged = true
	if openDetail {
		state.DetailOpen = true
	}
	if onSelect != nil {
		onSelect(filePath)
	}
}

func clampNoteIndex(index, total int) int {
	if total <= 0 || index < 0 {
		return 0
	}
	if index >= total {
		return total - 1
	}
	return index
}

func stepReviewNote(state *ChangesState, data ChangesData, delta int, openDetail bool, onSelect func(string)) {
	total := len(data.Notes)
	if total <= 1 {
		return
	}
	cur := clampNoteIndex(state.ActiveNoteIndex, total)
	next := (cur + delta%total + total) % total
	jumpToReviewNote(state, data, next, openDetail, onSelect)
}

func jumpToReviewNote(state *ChangesState, data ChangesData, index int, openDetail bool, onSelect func(string)) {
	total := len(data.Notes)
	if total == 0 {
		return
	}
	idx := clampNoteIndex(index, total)
	state.ActiveNoteIndex = idx
	note := data.Notes[idx]
	if note.Path != "" {
		if file, ok := findSelectedChangeFile(data.Files, note.Path, state.selectedStaged, state.hasSelectedStaged); ok {
			selectChangeFile(state, file.Path, file.Staged, openDetail, onSelect)
			if note.Line > 0 {
				state.pendingScroll = true
				state.pendingScrollPath = file.Path
				state.pendingScrollLine = note.Line
			}
		}
	}
}

func formatNoteLocation(note ChangeReviewNote) string {
	switch {
	case note.Path != "" && note.Line > 0:
		return fmt.Sprintf("%s:%d", note.Path, note.Line)
	case note.Path != "":
		return note.Path
	case note.Line > 0:
		return fmt.Sprintf(":%d", note.Line)
	default:
		return ""
	}
}

func formatReviewNotes(notes []ChangeReviewNote) string {
	lines := make([]string, 0, len(notes))
	for _, note := range notes {
		loc := formatNoteLocation(note)
		switch {
		case loc != "" && note.Body != "":
			lines = append(lines, loc+": "+note.Body)
		case loc != "":
			lines = append(lines, loc)
		default:
			lines = append(lines, note.Body)
		}
	}
	return strings.Join(lines, "\n")
}

func splitLinesPreserveEnding(text string) []string {
	lines := strings.SplitAfter(text, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func canonicalDiffLine(line string) string {
	trimmed := strings.Trim(line, " \t\r\n")
	if trimmed == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(trimmed))
	inSpace := false
	for i := 0; i < len(trimmed); i++ {
		ch := trimmed[i]
		if ch == ' ' || ch == '\t' {
			if !inSpace {
				b.WriteByte(' ')
				inSpace = true
			}
			continue
		}
		inSpace = false
		b.WriteByte(ch)
	}
	return b.String()
}

// alignIgnoredWhitespace replaces lines in oldText that match a nearby line in
// newText after trimming and collapsing horizontal whitespace, preserving
// newText verbatim so indentation and syntax highlighting stay readable.
func alignIgnoredWhitespace(oldText, newText string) (string, string) {
	if oldText == "" || newText == "" || oldText == newText {
		return oldText, newText
	}
	oldLines := splitLinesPreserveEnding(oldText)
	newLines := splitLinesPreserveEnding(newText)
	oldKeys := make([]string, len(oldLines))
	for i, line := range oldLines {
		oldKeys[i] = canonicalDiffLine(line)
	}
	newKeys := make([]string, len(newLines))
	for j, line := range newLines {
		newKeys[j] = canonicalDiffLine(line)
	}

	out := slices.Clone(oldLines)
	allowLookahead := len(oldLines) <= changesMaxLookaheadLines && len(newLines) <= changesMaxLookaheadLines
	assignMatched := func(i, j int) {
		replacement := newLines[j]
		if i < len(oldLines)-1 && !strings.HasSuffix(replacement, "\n") {
			replacement += "\n"
		}
		out[i] = replacement
	}

	i, j := 0, 0
	for i < len(oldLines) && j < len(newLines) {
		if oldKeys[i] == newKeys[j] {
			assignMatched(i, j)
			i++
			j++
			continue
		}
		if !allowLookahead {
			i++
			j++
			continue
		}
		bestI, bestJ, bestDist := -1, -1, changesLookaheadWindow*2+1
		maxI := min(len(oldLines), i+changesLookaheadWindow)
		maxJ := min(len(newLines), j+changesLookaheadWindow)
		for di := i; di < maxI; di++ {
			for dj := j; dj < maxJ; dj++ {
				if di == i && dj == j {
					continue
				}
				dist := (di - i) + (dj - j)
				if dist >= bestDist {
					break
				}
				if oldKeys[di] == newKeys[dj] {
					bestI, bestJ, bestDist = di, dj, dist
					break
				}
			}
		}
		if bestI < 0 {
			i++
			j++
			continue
		}
		i, j = bestI, bestJ
	}
	return strings.Join(out, ""), newText
}
