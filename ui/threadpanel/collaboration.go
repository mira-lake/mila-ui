package threadpanel

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	collabHeaderHeight     float32 = 36
	collabRowHeight        float32 = 30
	collabSectionHeaderH   float32 = 22
	collabLeadingSlotWidth float32 = 16
	collabProviderIconSize float32 = theme.IconSmall // 14 DIP, matching sidebar workspace rows
	collabTailSlotWidth    float32 = 28              // fixed rightmost status dot slot (ReservePauseSlot)
	collabRowPadX          float32 = theme.SpaceTight
	collabRowGap           float32 = theme.SpaceInline
	// Layer-2 provider icon starts at padX + slotW + gap (6 + 16 + 6 = 28 DIP)
	// and Layer-2 title starts at 28 + iconW + gap (48 DIP). Layer-3 child
	// provider icon aligns cleanly with its parent's title column (48 DIP), and
	// the vertical tree guide drops straight down from the center of the parent
	// icon (35 DIP).
	collabLayer3StartPad  float32 = collabRowPadX + collabLeadingSlotWidth + collabRowGap + collabProviderIconSize + collabRowGap
	collabTreeGuideOffset float32 = collabRowPadX + collabLeadingSlotWidth + collabRowGap + collabProviderIconSize/2
	collabTreeGuideTickW  float32 = 9
	collabMicroPillHeight float32 = 18
	collabRuntimeColWidth float32 = 48
	collabElapsedShortW   float32 = 30
	collabElapsedLongW    float32 = 46
)

type collabPanelColumns struct {
	hasRuntime   bool
	elapsedWidth float32
}

type collabRowSection uint8

const (
	collabSecContext collabRowSection = iota
	collabSecChildSession
	collabSecChildLayer3
	collabSecSubagent
	collabSecCompleted
)

// CollaborationPanel renders a desktop session lineage and subscription tree
// inspector panel capped strictly at three layers across up to three active
// sections (any empty section renders 0 px): flat Context (parent, current,
// sibling), Child Sessions (Layer-2 child sessions with fixed 16-DIP disclosure
// slots and subscribed Layer-3 expansion), and Subagents (flat directly
// dispatched subagents), plus a default-collapsed Completed section in All mode.
//
// Each row mirrors the workspace session-list grammar: leading alignment slot,
// theme.IconSmall provider icon (with semantic fallback and unread tinting),
// single-line title with optional worktree badge and (+N) pill, and right-aligned
// metadata ending in a fixed 28-DIP status dot slot (ReservePauseSlot). Filter
// segment counts equal the exact item totals summed across the active sections
// (Context + Child Sessions + Subagents) and across all sections including
// Completed. Relation names stay in tooltips and accessibility descriptions
// instead of cluttering row tails.
//
// Subscription is strictly binary (CollabSubscriptionSubscribed vs
// CollabSubscriptionUnwatched) and orthogonal to spawn CollabOrigin (Fresh,
// Fork, CrossModelFork). The header bell button toggles
// CollaborationState.HideSubscriptionBadges for inline Watched/Unwatched pills.
// Unwatched child sessions remain inside Child Sessions without expanding
// descendants, collapsed subscribed parents bubble highest-priority monitored
// status, and hovering the list area freezes dispatched row order so live
// updates do not shift targets under the pointer.
//
// Supply a retained, non-nil state per mounted instance and window;
// CollaborationPanel panics if state is nil. It performs no I/O and starts no
// goroutines or timers; callers supply immutable snapshots and handle all
// intents via callbacks.
func CollaborationPanel(c *ui.Context, state *CollaborationState, data CollaborationData, o CollaborationOptions) ui.Element {
	if state == nil {
		panic("threadpanel: a retained CollaborationState is required")
	}
	state.ensureDefaults()

	tok := theme.TokensOf(c)
	reduced := motion.Reduced(c, o.ReduceMotion)
	label := o.Label
	if label == "" {
		label = panelText(c, "threadPanelCollabTitle", nil)
	}

	plan := buildCollabPlan(data)
	state.pruneStopHolds(plan)
	filtered, searching := filterCollabPlan(plan, state.Query)
	syncCollabSearchDisclosures(c, state, searching)

	root := ui.Column(c).Fill().MinWidth(0).MinHeight(0).Bind(&state.viewportHandle).
		Background(tok.Surface.Canvas).Role(ui.RoleRegion).Label(label)
	mount.Bind(c, root, "collaboration-panel-mount", state, (*CollaborationState).Close)

	return root.Children(func() {
		activeTotal := len(plan.context) + plan.activeCount
		allTotal := activeTotal + len(plan.completed)
		renderCollabHeader(c, state, activeTotal, allTotal, reduced, o)
		if state.SearchOpen {
			renderCollabSearchStrip(c, state, reduced)
		}

		if plan.totalRaw == 0 {
			state.orderHold.release()
			renderEmptyPanelState(c, icons.Network(), panelText(c, "threadPanelCollabEmpty", nil), "")
			return
		}

		showCompleted := len(filtered.completed) > 0 && (state.Filter == CollabFilterAll || searching)
		if searching && len(filtered.context) == 0 && len(filtered.dispatched) == 0 && !showCompleted {
			state.orderHold.release()
			renderEmptyPanelState(c, icons.Search(), panelText(c, "threadPanelCollabNoMatches", nil), "")
			return
		}
		if !searching && len(filtered.context) == 0 && len(filtered.dispatched) == 0 && !showCompleted {
			state.orderHold.release()
			renderEmptyPanelState(c, icons.Network(), panelText(c, "threadPanelCollabNoActive", nil), "")
			return
		}

		scroll := ui.Scroll(c.Key("body-scroll")).TrackScroll(&state.Scroll).
			FillWidth().Grow(1).MinWidth(0).MinHeight(0)
		scroll.Children(func() {
			listArea := ui.Column(c.Key("list-area")).FillWidth().MinWidth(0).
				Padding(theme.SpaceTight, theme.SpaceTight, theme.SpaceControl).
				Gap(theme.SpaceTight)
			hovered := !c.WindowHidden() && (scroll.Hovered() || listArea.Hovered())
			held := state.orderHold.apply(hovered, filtered.currentID, filtered.dispatched)
			childSessions, subagents := splitCollabDispatched(held)
			cols := computeCollabColumns(filtered, childSessions, subagents, showCompleted, data.Now)

			if o.FitViewport && !searching {
				applyCollabViewportFit(c, state, filtered.context, childSessions, subagents, showCompleted)
			} else {
				state.autoContextLimit = 0
				state.autoChildLimit = 0
				state.autoSubagentLimit = 0
			}

			listArea.Children(func() {
				if len(filtered.context) > 0 {
					renderCollabContextSection(c, state, filtered.context, filtered.currentID, data.Now, cols, o.FitViewport && !searching, reduced, o)
				}
				if len(childSessions) > 0 {
					renderCollabChildSessionsSection(c, state, childSessions, filtered.currentID, data.Now, cols, searching, o.FitViewport && !searching, reduced, o)
				}
				if len(subagents) > 0 {
					renderCollabSubagentsSection(c, state, subagents, filtered.currentID, data.Now, cols, o.FitViewport && !searching, reduced, o)
				}
				if showCompleted {
					renderCollabCompletedSection(c, state, filtered.completed, filtered.currentID, data.Now, cols, searching, reduced, o)
				}
			})
		})
	})
}

func splitCollabDispatched(nodes []collabTreeNode) (childSessions []collabTreeNode, subagents []collabTreeNode) {
	for _, n := range nodes {
		if n.entry.relation == CollabRelationSubagent {
			subagents = append(subagents, n)
		} else {
			childSessions = append(childSessions, n)
		}
	}
	return childSessions, subagents
}

func computeCollabColumns(filtered collabPlan, childSessions, subagents []collabTreeNode, showCompleted bool, now time.Time) collabPanelColumns {
	var cols collabPanelColumns
	visit := func(entry collabEntry, tone status.SessionTone) {
		if entry.member.Runtime != "" {
			cols.hasRuntime = true
		}
		if elapsed := formatCollabElapsed(entry, tone, now); elapsed != "" {
			if strings.Contains(elapsed, " ") {
				cols.elapsedWidth = collabElapsedLongW
			} else if cols.elapsedWidth < collabElapsedShortW {
				cols.elapsedWidth = collabElapsedShortW
			}
		}
	}
	for _, item := range filtered.context {
		visit(item, ownCollabStatus(item.member).tone)
	}
	for _, node := range childSessions {
		visit(node.entry, node.ownStatus.tone)
		if len(node.children) > 0 {
			visit(node.entry, node.bubbledStatus.tone)
		}
		for _, child := range node.children {
			tone := child.ownStatus.tone
			if child.hiddenDescendants > 0 {
				tone = child.bubbledStatus.tone
			}
			visit(child.entry, tone)
		}
	}
	for _, node := range subagents {
		visit(node.entry, node.ownStatus.tone)
	}
	if showCompleted {
		for _, item := range filtered.completed {
			visit(item, ownCollabStatus(item.member).tone)
		}
	}
	return cols
}

func hasMixedLayer3Relations(children []collabTreeNode) bool {
	var sawChildSession, sawSubagent bool
	for _, ch := range children {
		if ch.entry.relation == CollabRelationSubagent {
			sawSubagent = true
		} else {
			sawChildSession = true
		}
		if sawChildSession && sawSubagent {
			return true
		}
	}
	return false
}

func syncCollabSearchDisclosures(c *ui.Context, state *CollaborationState, searching bool) {
	if !searching {
		state.filterKey = ""
		state.filterExpanded = nil
		state.filterCompletedOpen = nil
		return
	}
	key := c.Locale() + ":" + strings.ToLower(strings.TrimSpace(state.Query))
	if state.filterKey != key {
		state.filterKey = key
		state.filterExpanded = make(map[string]*bool)
		state.filterCompletedOpen = nil
	}
}

func renderCollabHeader(c *ui.Context, state *CollaborationState, activeTotal, allTotal int, reduced bool, o CollaborationOptions) {
	tok := theme.TokensOf(c)
	activeLabel := panelText(c, "threadPanelCollabFilterActive", nil)
	allLabel := panelText(c, "threadPanelCollabFilterAll", nil)
	var activeDesc, allDesc string
	if allTotal > 0 {
		activeLabel = panelText(c, "threadPanelCollabFilterActiveCount", map[string]any{"count": activeTotal})
		allLabel = panelText(c, "threadPanelCollabFilterAllCount", map[string]any{"count": allTotal})
		activeDesc = panelText(c, "threadPanelCollabFilterActiveDesc", map[string]any{"count": activeTotal})
		allDesc = panelText(c, "threadPanelCollabFilterAllDesc", map[string]any{"count": allTotal})
	}
	filterLabel := panelText(c, "threadPanelCollabFilterLabel", nil)

	options := []segmented.SegmentOption{
		{ID: string(CollabFilterActive), Label: activeLabel, Description: activeDesc},
		{ID: string(CollabFilterAll), Label: allLabel, Description: allDesc},
	}

	ui.Row(c.Key("header")).FillWidth().MinWidth(0).Height(collabHeaderHeight).Shrink(0).
		Padding(0, theme.SpaceTight).AlignItems(ui.Center).Gap(theme.SpaceMicro).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seamColor(tok)).
		Children(func() {
			c.Key("filter")
			segmented.Segmented(c, &state.Filter, options, segmented.Options{
				Label:        filterLabel,
				Size:         button.Compact,
				ReduceMotion: reduced,
			}).AlignSelf(ui.Center).Shrink(0)

			ui.Box(c.Key("spacer")).Grow(1).MinWidth(0)

			if o.Actions != nil {
				ui.Row(c.Key("header-actions")).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
					o.Actions(c)
				})
			}

			subToggleLabel := panelText(c, "threadPanelCollabToggleSubBadges", nil)
			button.IconButton(c.Key("sub-badges-toggle"), subToggleLabel, icons.Bell(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				Selected:     !state.HideSubscriptionBadges,
				ReduceMotion: reduced,
			}).Tooltip(subToggleLabel).OnClick(func() {
				state.HideSubscriptionBadges = !state.HideSubscriptionBadges
			})

			glyph := icons.Search()
			searchLabel := panelText(c, "threadPanelCollabSearch", nil)
			if state.SearchOpen {
				glyph = icons.X()
				searchLabel = panelText(c, "threadPanelCollabCloseSearch", nil)
			}
			button.IconButton(c.Key("search-toggle"), searchLabel, glyph, button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				Selected:     state.SearchOpen,
				ReduceMotion: reduced,
			}).Bind(&state.searchButton).OnClick(func() {
				state.SearchOpen = !state.SearchOpen
				if state.SearchOpen {
					state.searchInput.Focus(c)
				} else {
					state.Query = ""
					state.filterKey = ""
					state.filterExpanded = nil
					state.filterCompletedOpen = nil
				}
			})
		})
}

func renderCollabSearchStrip(c *ui.Context, state *CollaborationState, reduced bool) {
	tok := theme.TokensOf(c)
	searchLabel := panelText(c, "threadPanelCollabSearch", nil)
	ui.Row(c.Key("search-strip")).FillWidth().MinWidth(0).Shrink(0).
		Padding(theme.SpaceMicro, theme.SpaceTight).AlignItems(ui.Center).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seamColor(tok)).
		Children(func() {
			ed := input.SearchInput(c.Key("search-input"), &state.Query, input.SearchOptions{
				Label:        searchLabel,
				Placeholder:  searchLabel,
				Size:         button.Compact,
				ReduceMotion: reduced,
			}).Bind(&state.searchInput).Grow(1).MinWidth(0)
			if state.Query == "" {
				ed.OnShortcut(0, ui.KeyEscape, func() {
					state.SearchOpen = false
					state.Query = ""
					state.filterKey = ""
					state.filterExpanded = nil
					state.filterCompletedOpen = nil
					state.searchButton.Focus(c)
				})
			}
		})
}

func renderCollabSectionHeader(c *ui.Context, key, title string, count int) {
	tok := theme.TokensOf(c)
	ui.Row(c.Key(key)).FillWidth().MinWidth(0).Height(collabSectionHeaderH).Shrink(0).
		Padding(0, collabRowPadX).AlignItems(ui.Center).Gap(theme.SpaceInline).
		Children(func() {
			ui.Text(c, title).FontSize(tok.Typography.Caption).FontWeight(600).
				TextColor(tok.Text.Muted).SingleLine().Ellipsis("…").MinWidth(0)
			if count > 0 {
				ui.Text(c, fmt.Sprint(count)).FontSize(tok.Typography.Caption).
					FontFeatures("tnum").TextColor(tok.Text.Muted).Shrink(0)
			}
		})
}

func renderCollabContextSection(c *ui.Context, state *CollaborationState, items []collabEntry, currentID string, now time.Time, cols collabPanelColumns, fitViewport, reduced bool, o CollaborationOptions) {
	title := panelText(c, "threadPanelCollabSectionContext", nil)
	total := len(items)
	shown := items
	hidden := 0
	if fitViewport && !state.SectionExpanded["context"] && state.autoContextLimit > 0 && state.autoContextLimit < total {
		shown = items[:state.autoContextLimit]
		hidden = total - len(shown)
	}
	ui.Column(c.Key("section-context")).FillWidth().MinWidth(0).Gap(theme.SpaceHairline).Children(func() {
		renderCollabSectionHeader(c, "context-header", title, total)
		tree := ui.TreeBase(c.Key("context-tree"))
		tree.Root.Label(title).FillWidth().MinWidth(0).Gap(theme.SpaceHairline).Children(func() {
			for _, item := range shown {
				c.Key(threadPanelSafeKey("cm-", item.key))
				isCurrent := item.relation == CollabRelationCurrent || (currentID != "" && item.member.ID == currentID)
				renderCollabRow(c, tree, state, collabRowSpec{
					entry:          item,
					section:        collabSecContext,
					status:         ownCollabStatus(item.member),
					selected:       isCurrent,
					emphasizeTitle: isCurrent,
					leadingKind:    collabLeadingNone,
					now:            now,
					cols:           cols,
					reduced:        reduced,
				}, o)
			}
		})
		renderCollabSectionToggleRow(c, state, "context", hidden, fitViewport && state.SectionExpanded["context"] && state.autoContextLimit > 0 && state.autoContextLimit < total, reduced)
	})
}

func renderCollabChildSessionsSection(c *ui.Context, state *CollaborationState, nodes []collabTreeNode, currentID string, now time.Time, cols collabPanelColumns, searching, fitViewport, reduced bool, o CollaborationOptions) {
	tok := theme.TokensOf(c)
	title := panelText(c, "threadPanelCollabSectionChildSessions", nil)
	count := 0
	visibleTotal := 0
	for _, n := range nodes {
		count += 1 + len(n.children)
		visibleTotal++
		if len(n.children) > 0 {
			open := state.disclosure(n.entry.key, n.entry.member.DefaultOpen, searching, n.matchedChildren)
			if *open {
				visibleTotal += len(n.children)
			}
		}
	}
	rowBudget := -1
	if fitViewport && !state.SectionExpanded["child-sessions"] && state.autoChildLimit > 0 && state.autoChildLimit < visibleTotal {
		rowBudget = state.autoChildLimit
	}
	shownRows := 0
	ui.Column(c.Key("section-child-sessions")).FillWidth().MinWidth(0).Gap(theme.SpaceHairline).Children(func() {
		renderCollabSectionHeader(c, "child-sessions-header", title, count)
		treeKey := "child-sessions-tree"
		if searching {
			treeKey = "child-sessions-tree-search"
		}
		tree := ui.TreeBase(c.Key(treeKey))
		tree.Root.Label(title).FillWidth().MinWidth(0).Gap(theme.SpaceHairline).Children(func() {
			guideColor := tok.Border.Hairline
			if tok.Mode == theme.AppearanceLight {
				guideColor = tok.Border.Subtle
			}
			rtl := c.Direction() == ui.RightToLeft
			for _, node := range nodes {
				if rowBudget >= 0 && shownRows >= rowBudget {
					break
				}
				c.Key(threadPanelSafeKey("cm-", node.entry.key))
				var open *bool
				leading := collabLeadingSpacer
				if len(node.children) > 0 {
					open = state.disclosure(node.entry.key, node.entry.member.DefaultOpen, searching, node.matchedChildren)
					leading = collabLeadingDisclosure
				}
				rowStatus := node.ownStatus
				if open != nil && !*open {
					rowStatus = node.bubbledStatus
				}
				isSelected := currentID != "" && node.entry.member.ID == currentID
				part := renderCollabRow(c, tree, state, collabRowSpec{
					entry:          node.entry,
					section:        collabSecChildSession,
					open:           open,
					status:         rowStatus,
					selected:       isSelected,
					emphasizeTitle: isSelected,
					leadingKind:    leading,
					now:            now,
					cols:           cols,
					reduced:        reduced,
				}, o)
				shownRows++

				if len(node.children) == 0 {
					continue
				}
				visibleKids := node.children
				if open != nil && *open {
					if rowBudget >= 0 {
						rem := rowBudget - shownRows
						if rem <= 0 {
							visibleKids = nil
						} else if rem < len(visibleKids) {
							visibleKids = visibleKids[:rem]
						}
					}
					shownRows += len(visibleKids)
				}
				mixedKids := hasMixedLayer3Relations(node.children)
				childCount := len(visibleKids)
				if childCount == 0 && open != nil && *open {
					continue
				}
				group := part.Group(func() {
					for _, child := range visibleKids {
						c.Key(threadPanelSafeKey("cm-", child.entry.key))
						childStatus := child.ownStatus
						if child.hiddenDescendants > 0 {
							childStatus = child.bubbledStatus
						}
						childSelected := currentID != "" && child.entry.member.ID == currentID
						renderCollabRow(c, tree, state, collabRowSpec{
							entry:             child.entry,
							section:           collabSecChildLayer3,
							mixedLayer3:       mixedKids,
							status:            childStatus,
							hiddenDescendants: child.hiddenDescendants,
							selected:          childSelected,
							emphasizeTitle:    childSelected,
							leadingKind:       collabLeadingNone,
							now:               now,
							cols:              cols,
							reduced:           reduced,
						}, o)
					}
				})
				if group.Valid() {
					group.FillWidth().MinWidth(0).Gap(theme.SpaceHairline).
						Transition(panelGroupTransition(c, reduced)).
						DrawOver(func(p *ui.Painter, r ui.Rect) {
							if r.H <= 0 || childCount <= 0 {
								return
							}
							x := r.X + collabTreeGuideOffset - theme.BorderWidthBase/2
							if rtl {
								x = r.X + r.W - collabTreeGuideOffset - theme.BorderWidthBase/2
							}
							step := collabRowHeight + theme.SpaceHairline
							fullLastMidY := r.Y + float32(childCount-1)*step + collabRowHeight/2
							lastMidY := min(fullLastMidY, r.Y+r.H)
							if lastMidY > r.Y {
								lineH := min(r.H, lastMidY-r.Y+theme.BorderWidthBase)
								p.Fill(ui.Rect{
									X: x,
									Y: r.Y,
									W: theme.BorderWidthBase,
									H: lineH,
								}, guideColor, 0)
							}
							for i := range childCount {
								midY := r.Y + float32(i)*step + collabRowHeight/2
								if midY > r.Y+r.H {
									break
								}
								tickX := x + theme.BorderWidthBase
								if rtl {
									tickX = x - collabTreeGuideTickW
								}
								p.Fill(ui.Rect{
									X: tickX,
									Y: midY,
									W: collabTreeGuideTickW,
									H: theme.BorderWidthBase,
								}, guideColor, 0)
							}
						})
				}
			}
		})
		hidden := max(0, visibleTotal-shownRows)
		renderCollabSectionToggleRow(c, state, "child-sessions", hidden, fitViewport && state.SectionExpanded["child-sessions"] && state.autoChildLimit > 0 && state.autoChildLimit < visibleTotal, reduced)
	})
}

func renderCollabSubagentsSection(c *ui.Context, state *CollaborationState, nodes []collabTreeNode, currentID string, now time.Time, cols collabPanelColumns, fitViewport, reduced bool, o CollaborationOptions) {
	title := panelText(c, "threadPanelCollabSectionSubagents", nil)
	total := len(nodes)
	shown := nodes
	hidden := 0
	if fitViewport && !state.SectionExpanded["subagents"] && state.autoSubagentLimit > 0 && state.autoSubagentLimit < total {
		shown = nodes[:state.autoSubagentLimit]
		hidden = total - len(shown)
	}
	ui.Column(c.Key("section-subagents")).FillWidth().MinWidth(0).Gap(theme.SpaceHairline).Children(func() {
		renderCollabSectionHeader(c, "subagents-header", title, total)
		tree := ui.TreeBase(c.Key("subagents-tree"))
		tree.Root.Label(title).FillWidth().MinWidth(0).Gap(theme.SpaceHairline).Children(func() {
			for _, node := range shown {
				c.Key(threadPanelSafeKey("cm-", node.entry.key))
				isSelected := currentID != "" && node.entry.member.ID == currentID
				renderCollabRow(c, tree, state, collabRowSpec{
					entry:          node.entry,
					section:        collabSecSubagent,
					status:         node.ownStatus,
					selected:       isSelected,
					emphasizeTitle: isSelected,
					leadingKind:    collabLeadingNone,
					now:            now,
					cols:           cols,
					reduced:        reduced,
				}, o)
			}
		})
		renderCollabSectionToggleRow(c, state, "subagents", hidden, fitViewport && state.SectionExpanded["subagents"] && state.autoSubagentLimit > 0 && state.autoSubagentLimit < total, reduced)
	})
}

func renderCollabSectionToggleRow(c *ui.Context, state *CollaborationState, sectionID string, hidden int, showLess, reduced bool) {
	if hidden <= 0 && !showLess {
		return
	}
	tok := theme.TokensOf(c)
	label := panelText(c, "threadPanelLessItems", nil)
	icon := icons.ChevronUp()
	nextExpanded := false
	if hidden > 0 {
		label = panelText(c, "threadPanelMoreItems", map[string]any{"count": hidden})
		icon = icons.ChevronDown()
		nextExpanded = true
	}
	ui.Row(c.Key("toggle-more-" + sectionID)).FillWidth().MinWidth(0).Height(28).Shrink(0).
		AlignItems(ui.Center).Children(func() {
		button.Button(c.Key("btn"), label, button.Options{
			Icon: icon,
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				ReduceMotion: reduced,
			},
		}).FillWidth().Justify(ui.Start).TextColor(tok.Text.Muted).OnClick(func() {
			state.SectionExpanded[sectionID] = nextExpanded
		})
	})
}

func applyCollabViewportFit(
	c *ui.Context,
	state *CollaborationState,
	contextItems []collabEntry,
	childSessions []collabTreeNode,
	subagents []collabTreeNode,
	showCompleted bool,
) {
	state.autoContextLimit = 0
	state.autoChildLimit = 0
	state.autoSubagentLimit = 0

	availH := state.viewportHandle.Bounds(c).H
	if availH <= 0 {
		_, availH = c.Size()
	}
	if availH <= 0 {
		return
	}

	const (
		rowStepH   float32 = collabRowHeight + theme.SpaceHairline
		moreRowH   float32 = 28
		scrollPadH float32 = theme.SpaceTight + theme.SpaceControl + 8
		searchBarH float32 = 38
		completedH float32 = 34
	)

	used := collabHeaderHeight + scrollPadH
	if state.SearchOpen {
		used += searchBarH
	}
	if showCompleted {
		used += completedH + theme.SpaceTight
	}

	childVisible := 0
	for _, n := range childSessions {
		childVisible++
		if len(n.children) > 0 {
			open := state.disclosure(n.entry.key, n.entry.member.DefaultOpen, false, n.matchedChildren)
			if *open {
				childVisible += len(n.children)
			}
		}
	}

	type secQuota struct {
		id    string
		total int
		limit *int
	}
	var present []secQuota
	if len(contextItems) > 0 {
		present = append(present, secQuota{"context", len(contextItems), &state.autoContextLimit})
	}
	if childVisible > 0 {
		present = append(present, secQuota{"child-sessions", childVisible, &state.autoChildLimit})
	}
	if len(subagents) > 0 {
		present = append(present, secQuota{"subagents", len(subagents), &state.autoSubagentLimit})
	}
	if len(present) == 0 {
		return
	}

	// Reserve every present section's header and inter-section gap so all sections remain visible.
	used += float32(len(present)) * (collabSectionHeaderH + theme.SpaceHairline)
	if len(present) > 1 {
		used += float32(len(present)-1) * theme.SpaceTight
	}
	remaining := availH - used

	sectionCost := func(total, quota int, showLess bool) float32 {
		shown := total
		truncated := false
		if quota > 0 && quota < total {
			shown = quota
			truncated = true
		}
		cost := float32(shown) * rowStepH
		if truncated || showLess {
			cost += moreRowH
		}
		return cost
	}

	// Compute the steady baseline balanced quota across all present sections so
	// manually expanding one section scrolls naturally without shrinking or
	// jumping sibling sections above the user's cursor.
	maxTotal := 0
	for _, sec := range present {
		if sec.total > maxTotal {
			maxTotal = sec.total
		}
	}

	// Tier 0: all sections fit completely within one viewport.
	var fullSum float32
	for _, sec := range present {
		fullSum += sectionCost(sec.total, 0, false)
	}
	if remaining >= fullSum {
		return
	}

	// Tier 1: synchronized equal row quota (k >= 2) so all sections share the viewport evenly.
	// Cap the search start with remaining/rowStepH so large datasets stay O(1) per frame.
	maxK := maxTotal - 1
	if remaining > 0 {
		if bound := int(remaining/rowStepH) + 1; bound < maxK {
			maxK = bound
		}
	} else {
		maxK = 1
	}
	for k := maxK; k >= 2; k-- {
		var sum float32
		for _, sec := range present {
			sum += sectionCost(sec.total, k, false)
		}
		if sum <= remaining {
			for _, sec := range present {
				if k < sec.total {
					*sec.limit = k
				}
			}
			return
		}
	}

	// Tier 2: very short viewport fallback — keep at least 2 rows for context
	// (Parent + Current) and 1 row for other sections.
	for _, sec := range present {
		minKeep := 1
		if sec.id == "context" {
			minKeep = 2
		}
		if sec.total > minKeep {
			*sec.limit = minKeep
		}
	}
}

func renderCollabCompletedSection(c *ui.Context, state *CollaborationState, items []collabEntry, currentID string, now time.Time, cols collabPanelColumns, searching, reduced bool, o CollaborationOptions) {
	tok := theme.TokensOf(c)
	open := state.completedDisclosure(searching)
	headerText := panelText(c, "threadPanelCollabSectionCompleted", map[string]any{"count": len(items)})
	chevron := icons.ChevronRight()
	if c.Direction() == ui.RightToLeft {
		chevron = icons.ChevronLeft()
	}
	if *open {
		chevron = icons.ChevronDown()
	}

	ui.Column(c.Key("section-completed")).FillWidth().MinWidth(0).Gap(theme.SpaceHairline).
		Padding(theme.SpaceMicro, 0, 0).
		BorderWidth(theme.BorderWidthBase, 0, 0, 0).BorderColor(seamColor(tok)).
		Children(func() {
			c.Key("completed-toggle")
			button.Button(c, headerText, button.Options{
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: reduced,
				},
				Content: func() {
					ui.Icon(c, chevron).Size(theme.IconMicro, theme.IconMicro).
						TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
					ui.Text(c, headerText).FontSize(tok.Typography.Caption).FontWeight(600).
						FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine().Ellipsis("…").
						Grow(1).MinWidth(0).AccessHidden(true)
				},
			}).FillWidth().MinWidth(0).Justify(ui.Start).Padding(0, collabRowPadX).
				Expanded(*open).OnClick(func() {
				*open = !*open
			})

			if !*open {
				return
			}
			tree := ui.TreeBase(c.Key("completed-tree"))
			tree.Root.Label(headerText).FillWidth().MinWidth(0).Gap(theme.SpaceHairline).
				Transition(panelGroupTransition(c, reduced)).
				Children(func() {
					for _, item := range items {
						c.Key(threadPanelSafeKey("cm-", item.key))
						isSelected := currentID != "" && item.member.ID == currentID
						renderCollabRow(c, tree, state, collabRowSpec{
							entry:       item,
							section:     collabSecCompleted,
							status:      ownCollabStatus(item.member),
							selected:    isSelected,
							muted:       true,
							leadingKind: collabLeadingNone,
							now:         now,
							cols:        cols,
							reduced:     reduced,
						}, o)
					}
				})
		})
}

type collabLeadingKind uint8

const (
	collabLeadingNone collabLeadingKind = iota
	collabLeadingSpacer
	collabLeadingDisclosure
)

type collabRowSpec struct {
	entry             collabEntry
	section           collabRowSection
	mixedLayer3       bool
	open              *bool
	status            collabStatusSummary
	hiddenDescendants int
	selected          bool
	emphasizeTitle    bool
	muted             bool
	leadingKind       collabLeadingKind
	now               time.Time
	cols              collabPanelColumns
	reduced           bool
}

func renderCollabRow(c *ui.Context, tree ui.TreeParts, state *CollaborationState, spec collabRowSpec, o CollaborationOptions) ui.TreeItemParts {
	tok := theme.TokensOf(c)
	m := spec.entry.member
	id := m.ID
	title := collabDisplayTitle(m)
	relationText := collabRelationTag(c, spec.entry, spec.section, spec.mixedLayer3)
	originText := collabOriginLabel(c, m.Origin)
	subText, subInfoTone := collabSubscriptionPill(c, spec.entry, spec.section)
	statusText := status.SessionStatusText(c, spec.status.tone)
	runtimeText := status.SessionRuntimeText(m.Runtime, m.RuntimeLabel)
	elapsed := formatCollabElapsed(spec.entry, spec.status.tone, spec.now)
	moreText := ""
	moreTip := ""
	if spec.hiddenDescendants > 0 {
		moreText = fmt.Sprintf("(+%d)", spec.hiddenDescendants)
		moreTip = panelText(c, "threadPanelCollabMoreDescendants", map[string]any{"count": spec.hiddenDescendants})
	}
	tooltip := buildCollabTooltip(title, relationText, originText, subText, statusText, runtimeText, m.Worktree, elapsed, moreTip, m.Summary)
	description := buildCollabDescription(statusText, relationText, originText, subText, runtimeText, m.Worktree, elapsed, moreText)

	part := tree.Item(spec.open)
	startPad := collabRowPadX
	if spec.section == collabSecChildLayer3 {
		startPad = collabLayer3StartPad
	}
	row := sidebar.StyleNavigationRow(c, part.Row, 0, spec.selected).
		Height(collabRowHeight).
		Padding(0, collabRowPadX).
		PaddingStart(startPad).
		Gap(collabRowGap).
		Label(title).
		Description(description).
		Tooltip(tooltip)
	hasID := id != ""
	if hasID && o.OnOpen != nil {
		row.Cursor(ui.CursorPointer)
	}
	if hasID {
		row.OnClick(func() {
			state.SelectedID = id
			if o.OnOpen != nil {
				o.OnOpen(id)
			}
		})
	}
	if row.Focused() {
		if hasID {
			state.SelectedID = id
		}
		if !row.FocusVisible() {
			ink, radius := tok.Border.Subtle, tok.Radius.Small
			row.DrawOver(func(p *ui.Painter, r ui.Rect) {
				p.Stroke(r, ink, radius, theme.BorderWidthBase)
			})
		}
	}

	titleColor := tok.Text.Primary
	titleWeight := 400
	switch {
	case spec.selected:
		titleColor = tok.Selection.Text
		titleWeight = 500
	case spec.muted:
		titleColor = tok.Text.Secondary
	case spec.emphasizeTitle:
		titleWeight = 500
	}

	showOpenTab := hasID && o.OnOpenInTab != nil
	showToggleSub := canToggleCollabSubscription(spec.entry, o)
	showStop := canStopCollabMember(spec.entry, o)
	hasActions := showOpenTab || showToggleSub || showStop
	reveal := hasActions && (row.Hovered() || row.FocusVisible() || (row.FocusWithin() && !row.Focused()))
	rtl := c.Direction() == ui.RightToLeft

	hovered := row.Hovered()
	row.Children(func() {
		renderCollabLeadingSlot(c, spec.leadingKind, spec.open, tok)
		renderCollabProviderIcon(c, m, spec, hovered, tok)

		ui.Row(c.Key("title-wrap")).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
			ui.Text(c.Key("title"), title).
				FontSize(tok.Typography.Label).FontWeight(titleWeight).
				TextColor(titleColor).SingleLine().Ellipsis("…").
				MinWidth(0).Shrink(1)
			if spec.entry.relation == CollabRelationParent {
				renderCollabMicroPill(c, "parent-role", panelText(c, "threadPanelCollabRelationParent", nil), "", false, tok.Status.Neutral, tok)
			}
			if m.Worktree != "" {
				c.Key("worktree")
				status.SessionWorktreeBadge(c, status.SessionWorktreeOptions{Branch: m.Worktree})
			}
			if moreText != "" {
				renderCollabMicroPill(c, "more", moreText, moreTip, true, tok.Status.Neutral, tok)
			}
		})

		meta := ui.Row(c.Key("meta")).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceMicro)
		if reveal {
			meta.Opacity(0).IgnoreInput(true)
		}
		meta.Children(func() {
			if originText != "" {
				renderCollabMicroPill(c, "origin", originText, "", false, tok.Status.Neutral, tok)
			}
			if !state.HideSubscriptionBadges && subText != "" {
				pillTone := tok.Status.Neutral
				if subInfoTone {
					pillTone = tok.Status.Info
				}
				renderCollabMicroPill(c, "subscription", subText, "", false, pillTone, tok)
			}
			if spec.cols.hasRuntime {
				if m.Runtime != "" {
					c.Key("runtime")
					status.SessionRuntimeTag(c, status.SessionRuntimeOptions{
						Kind:    m.Runtime,
						Profile: m.RuntimeLabel,
					}).MinWidth(collabRuntimeColWidth)
				} else {
					ui.Box(c.Key("runtime-spacer")).Width(collabRuntimeColWidth).Shrink(0).AccessHidden(true)
				}
			}
			if spec.cols.elapsedWidth > 0 {
				ui.Row(c.Key("elapsed-slot")).Width(spec.cols.elapsedWidth).Shrink(0).
					AlignItems(ui.Center).Justify(ui.End).Children(func() {
					if elapsed != "" {
						ui.Text(c.Key("elapsed"), elapsed).
							FontSize(tok.Typography.Caption).FontFeatures("tnum").
							TextColor(tok.Text.Muted).SingleLine().Shrink(0)
					}
				})
			}
			ui.Box(c.Key("status-slot")).Size(collabTailSlotWidth, collabRowHeight).Shrink(0).Center().Children(func() {
				c.Key("status")
				status.SessionStatusDot(c, status.SessionStatusOptions{
					Tone:             spec.status.tone,
					Unread:           spec.status.unread,
					QueuePaused:      spec.status.queuePaused,
					ReservePauseSlot: true,
					ReduceMotion:     spec.reduced,
				})
			})
		})

		if hasActions {
			actions := ui.Row(c.Key("actions")).Absolute().Top(0).Bottom(0).
				AlignItems(ui.Center).Gap(theme.SpaceHairline).
				Padding(0, theme.SpaceHairline).Radius(tok.Radius.Control)
			if rtl {
				actions.Left(collabRowPadX)
			} else {
				actions.Right(collabRowPadX)
			}
			if reveal {
				actions.Background(collabRowOverlayBg(tok, spec.selected, hovered, row.Pressed()))
			} else {
				actions.Opacity(0).IgnoreInput(true)
			}

			var actionBtns []ui.Element
			actions.Children(func() {
				if showOpenTab {
					openLabel := panelText(c, "threadPanelCollabOpenInTab", nil)
					btn := button.IconButton(c.Key("open-tab"), openLabel+": "+title, icons.SquareArrowOutUpLeft(), button.Style{
						Variant:      button.Quiet,
						Size:         button.Compact,
						ReduceMotion: spec.reduced,
					}).Tooltip(openLabel).OnClick(func() {
						o.OnOpenInTab(id)
					})
					if !reveal {
						btn.IgnoreInput(true)
					}
					actionBtns = append(actionBtns, btn)
				}
				if showToggleSub {
					currentlySub := spec.entry.subscription == CollabSubscriptionSubscribed
					nextSub := !currentlySub
					subLabel := panelText(c, "threadPanelCollabSubscribe", nil)
					subIcon := icons.Bell()
					if currentlySub {
						subLabel = panelText(c, "threadPanelCollabUnsubscribe", nil)
						subIcon = icons.BellOff()
					}
					btn := button.IconButton(c.Key("toggle-sub"), subLabel+": "+title, subIcon, button.Style{
						Variant:      button.Quiet,
						Size:         button.Compact,
						ReduceMotion: spec.reduced,
					}).Tooltip(subLabel).OnClick(func() {
						o.OnToggleSubscription(id, nextSub)
					})
					if !reveal {
						btn.IgnoreInput(true)
					}
					actionBtns = append(actionBtns, btn)
				}
				if showStop {
					stopLabel := panelText(c, "threadPanelCollabStop", nil)
					flag := state.stopHoldFlag(spec.entry.key)
					btn := button.HoldButton(c.Key("stop"), flag, stopLabel+": "+title, button.HoldButtonOptions{
						Icon: icons.Square(),
						Style: button.Style{
							Variant:      button.Danger,
							Size:         button.Compact,
							IconOnly:     true,
							ReduceMotion: spec.reduced,
						},
						OnConfirm: func() {
							*flag = false
							if o.OnStop != nil {
								o.OnStop(id)
							}
						},
					}).Tooltip(stopLabel)
					if !reveal {
						btn.IgnoreInput(true)
					}
					actionBtns = append(actionBtns, btn)
				}
			})

			wireCollabRowActionFocus(row, actions, actionBtns)
		}
	})
	return part
}

func wireCollabRowActionFocus(row, actions ui.Element, buttons []ui.Element) {
	if len(buttons) == 0 {
		return
	}
	first := buttons[0]
	if row.Focused() && first.Valid() && !first.IsDisabled() {
		row.OnShortcut(0, ui.KeyTab, func() {
			actions.IgnoreInput(false)
			first.IgnoreInput(false).Focus()
		})
	}
	for i, btn := range buttons {
		if !btn.Valid() {
			continue
		}
		if i == 0 {
			btn.OnShortcut(ui.Shift, ui.KeyTab, func() {
				row.Focus()
			})
		} else {
			prev := buttons[i-1]
			btn.OnShortcut(ui.Shift, ui.KeyTab, func() {
				prev.Focus()
			})
		}
		if i+1 < len(buttons) {
			next := buttons[i+1]
			btn.OnShortcut(0, ui.KeyTab, func() {
				next.IgnoreInput(false).Focus()
			})
		}
	}
}

func renderCollabLeadingSlot(c *ui.Context, kind collabLeadingKind, open *bool, tok theme.Tokens) {
	switch kind {
	case collabLeadingNone:
		return
	case collabLeadingSpacer:
		ui.Box(c.Key("leading-spacer")).Size(collabLeadingSlotWidth, collabRowHeight).Shrink(0).AccessHidden(true)
	case collabLeadingDisclosure:
		arrow := ui.Box(c.Key("disclosure")).Size(collabLeadingSlotWidth, collabRowHeight).Shrink(0).Center().AccessHidden(true)
		if open != nil {
			tipKey := "threadPanelCollabExpand"
			glyph := icons.ChevronRight()
			if c.Direction() == ui.RightToLeft {
				glyph = icons.ChevronLeft()
			}
			if *open {
				tipKey = "threadPanelCollabCollapse"
				glyph = icons.ChevronDown()
			}
			arrow.Cursor(ui.CursorPointer).Tooltip(panelText(c, tipKey, nil)).OnClick(func() {
				*open = !*open
			}).Children(func() {
				ui.Icon(c, glyph).Size(theme.IconMicro, theme.IconMicro).TextColor(tok.Text.Muted)
			})
		}
	}
}

func renderCollabProviderIcon(c *ui.Context, m CollabMember, spec collabRowSpec, hovered bool, tok theme.Tokens) {
	src := m.ProviderIcon
	if src == nil {
		src = collabFallbackIcon(spec.entry.relation, m.Runtime)
	}
	iconColor := tok.Text.Secondary
	if spec.muted {
		iconColor = tok.Text.Muted
	}
	if spec.selected || hovered {
		iconColor = tok.Text.Primary
	}
	if spec.status.unread {
		iconColor = status.SessionUnreadInk(c.Theme(), status.SessionDotStandard)
	}
	ui.Icon(c.Key("provider-icon"), src).
		Size(collabProviderIconSize, collabProviderIconSize).
		Shrink(0).TextColor(iconColor).AccessHidden(true)
}

func collabFallbackIcon(rel CollabRelation, runtime status.SessionRuntimeKind) *ui.SVG {
	if rel == CollabRelationSubagent {
		return icons.Bot()
	}
	switch runtime {
	case status.RuntimeCLI, status.RuntimeShell:
		return icons.Terminal()
	case status.RuntimeExec:
		return icons.Cpu()
	default:
		return icons.Sparkles()
	}
}

func renderCollabMicroPill(c *ui.Context, key, text, tooltip string, tabular bool, tone theme.Tone, tok theme.Tokens) {
	pill := ui.Row(c.Key(key)).MinHeight(collabMicroPillHeight).Shrink(0).
		Padding(0, theme.SpaceMicro).AlignItems(ui.Center).Justify(ui.Center).
		Radius(tok.Radius.Control).Background(tone.Surface).
		Border(theme.BorderWidthBase, tone.Border)
	if tooltip != "" {
		pill.Tooltip(tooltip)
	}
	pill.Children(func() {
		t := ui.Text(c, text).FontSize(tok.Typography.Micro).FontWeight(500).
			TextColor(tone.Text).SingleLine()
		if tabular {
			t.FontFeatures("tnum")
		}
	})
}

func collabRowOverlayBg(tok theme.Tokens, selected, hovered, pressed bool) ui.Color {
	if tok.Mode == theme.AppearanceBlack {
		switch {
		case selected && pressed:
			return tok.Selection.SurfacePressed
		case selected && hovered:
			return tok.Selection.SurfaceHover
		case selected:
			return tok.Selection.Surface
		default:
			return tok.Surface.Canvas
		}
	}
	switch {
	case selected && pressed:
		return tok.Selection.SurfacePressed
	case selected && hovered:
		return tok.Selection.SurfaceHover
	case selected:
		return tok.Selection.Surface
	case pressed:
		return tok.Surface.Pressed
	case hovered:
		return tok.Surface.Hover
	default:
		return tok.Surface.Canvas
	}
}

// collabRelationTag returns a localized relation label for row tooltips and
// accessibility descriptions where the section heading does not already imply
// the row's kind. It is intentionally omitted from visible row trailing tails.
func collabRelationTag(c *ui.Context, entry collabEntry, section collabRowSection, mixedLayer3 bool) string {
	switch section {
	case collabSecContext:
		switch entry.relation {
		case CollabRelationParent:
			return panelText(c, "threadPanelCollabRelationParent", nil)
		case CollabRelationCurrent:
			return panelText(c, "threadPanelCollabRelationCurrent", nil)
		case CollabRelationSibling:
			return panelText(c, "threadPanelCollabRelationSibling", nil)
		}
	case collabSecChildLayer3:
		if !mixedLayer3 {
			return ""
		}
		if entry.relation == CollabRelationSubagent {
			return panelText(c, "threadPanelCollabRelationSubagent", nil)
		}
		return panelText(c, "threadPanelCollabRelationChildSession", nil)
	case collabSecCompleted:
		if entry.relation == CollabRelationSubagent {
			return panelText(c, "threadPanelCollabRelationSubagent", nil)
		}
		return panelText(c, "threadPanelCollabRelationChildSession", nil)
	}
	return ""
}

func collabOriginLabel(c *ui.Context, origin CollabOrigin) string {
	switch origin {
	case CollabOriginFork:
		return panelText(c, "threadPanelCollabOriginFork", nil)
	case CollabOriginCrossModelFork:
		return panelText(c, "threadPanelCollabOriginCrossModelFork", nil)
	default:
		return ""
	}
}

// collabSubscriptionPill returns the binary subscription state badge for active
// independent sessions where subscription is meaningful: both Subscribed and
// Unwatched on Sibling and dispatched ChildSession rows, and explicitly
// Subscribed on Parent rows. Current, Subagent, and Completed rows stay pill-free.
func collabSubscriptionPill(c *ui.Context, entry collabEntry, section collabRowSection) (string, bool) {
	if section == collabSecCompleted || entry.member.Completed {
		return "", false
	}
	switch entry.relation {
	case CollabRelationChildSession, CollabRelationSibling:
		if entry.subscription == CollabSubscriptionSubscribed {
			return panelText(c, "threadPanelCollabSubSubscribed", nil), true
		}
		return panelText(c, "threadPanelCollabSubUnwatched", nil), false
	case CollabRelationParent:
		if entry.subscription == CollabSubscriptionSubscribed {
			return panelText(c, "threadPanelCollabSubSubscribed", nil), true
		}
	}
	return "", false
}

func buildCollabTooltip(title, relation, origin, sub, statusText, runtimeText, worktree, elapsed, moreTip, summary string) string {
	var parts []string
	for _, s := range []string{title, relation, origin, sub, statusText, runtimeText, worktree, elapsed, moreTip} {
		if trimmed := strings.TrimSpace(s); trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	head := strings.Join(parts, " · ")
	if s := strings.TrimSpace(summary); s != "" {
		if head != "" {
			return head + "\n" + s
		}
		return s
	}
	return head
}

func buildCollabDescription(statusText, relation, origin, sub, runtimeText, worktree, elapsed, moreText string) string {
	var parts []string
	for _, s := range []string{statusText, relation, origin, sub, runtimeText, worktree, elapsed, moreText} {
		if trimmed := strings.TrimSpace(s); trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	return strings.Join(parts, " · ")
}
