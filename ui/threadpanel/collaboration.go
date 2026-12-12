package threadpanel

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/navrow"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/tag"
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
// Each row keeps main-line chrome minimal: leading alignment slot,
// theme.IconSmall provider icon (with semantic fallback and zero unread
// tinting), single-line title with optional Parent pill, worktree badge, and
// (+N) pill, plus right-aligned running-only elapsed time and a fixed 28-DIP
// trailing status slot (quiet icons.CircleCheck for settled non-error rows;
// status.SessionStatusDot with ReservePauseSlot otherwise). Filter segment
// counts equal the exact item totals summed across the active sections
// (Context + Child Sessions + Subagents) and across all sections including
// Completed.
//
// Secondary details—role, binary CollabSubscription and CollabDeliveryMode
// (Immediate vs Queued), spawn CollabOrigin (Fork / Relay), runtime kind,
// worktree branch, total execution duration, relative completion/update time,
// and summary—open in a slow left-anchored hovercard.HoverCard (StartStart) on
// pointer dwell or keyboard focus. The header tag button toggles
// CollaborationPrefs.ShowRuntimeTags (default false) to reveal inline
// Agent/CLI/Exec tags on non-subagent rows; native subagents are always
// subscribed and never carry external runtime tags. Unwatched child sessions
// remain inside Child Sessions without expanding descendants, collapsed
// subscribed parents bubble highest-priority monitored status, and hovering
// the list area freezes dispatched row order so live updates do not shift
// targets under the pointer.
//
// Supply a retained, non-nil state per mounted instance and window;
// CollaborationPanel panics if state is nil. It performs no I/O and starts no
// goroutines or timers; callers supply immutable snapshots and handle all
// intents via callbacks.
func CollaborationPanel(state *CollaborationState, data CollaborationData, o CollaborationOptions) ui.Element {
	if state == nil {
		panic("threadpanel: CollaborationPanel requires a non-nil *CollaborationState")
	}
	mount.Bind(state, func(st *CollaborationState) {
		st.overList = false
		st.Close()
	})
	root := panelFrame().Ref(&state.viewportHandle)
	size := root.Size()
	ui.Watch(size.Get, func(next, old ui.Size) {
		if next.Height > 0 && old != next {
			state.Refresh()
		}
	})
	return root.Children(func() {
		mountSnapshot(&state.panelUpdates, data, o, o.Snapshot, func(d CollaborationData, options CollaborationOptions) { renderCollaborationPanel(state, d, options) })
	})
}

func renderCollaborationPanel(state *CollaborationState, data CollaborationData, o CollaborationOptions) ui.Element {
	c := ui.Current()

	state.ensureDefaults()

	tok := *theme.TokensOf().Peek()
	reduced := motion.Reduced(o.ReduceMotion).Peek()
	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}
	activeFilter := prefs.EffectiveFilter()
	label := o.Label
	if label == "" {
		label = panelText("threadPanelCollabTitle", nil)
	}

	plan := buildCollabPlan(&state.planner, data)
	state.pruneStopHolds(plan)
	query := fieldSignal(&state.Query)

	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Background(tok.Surface.Canvas)).
		Role(ui.RoleRegion).Label(label)

	return root.Children(func() {
		activeTotal := len(plan.Context) + plan.ActiveCount
		allTotal := activeTotal + len(plan.Completed)
		renderCollabHeader(state, prefs, activeTotal, allTotal, reduced, o)
		if state.SearchOpen {
			renderCollabSearchStrip(state, query, reduced)
		}

		ui.DynamicOn(query.Get, func(q string) {
			filtered, searching := state.planner.Filter(plan, q)
			syncCollabSearchDisclosures(state, searching, q)
			if plan.TotalRaw == 0 {
				state.planner.ClearSplit()
				state.orderHold.Release()
				state.orderHold.ClearLast()
				renderEmptyPanelState(icons.Network(), panelText("threadPanelCollabEmpty", nil), "")
				return
			}

			showCompleted := len(filtered.Completed) > 0 && (activeFilter == CollabFilterAll || searching)
			if searching && len(filtered.Context) == 0 && len(filtered.Dispatched) == 0 && !showCompleted {
				state.planner.ClearSplit()
				state.orderHold.Release()
				renderEmptyPanelState(icons.Search(), panelText("threadPanelCollabNoMatches", nil), "")
				return
			}
			if !searching && len(filtered.Context) == 0 && len(filtered.Dispatched) == 0 && !showCompleted {
				state.orderHold.Release()
				renderEmptyPanelState(icons.Network(), panelText("threadPanelCollabNoActive", nil), "")
				return
			}

			scroll := ui.ScrollView().Key("body-scroll").TrackScroll(scrollState(&state.Scroll)).
				Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0))
			scroll.Children(func() {
				listArea := ui.Column().Key("list-area").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Style(s.Padding(theme.SpaceTight, theme.SpaceTight, theme.SpaceControl))

				// Only a snapshot built under the pointer can have a held order.
				// Release it inside the list so moving to a header control leaves
				// its hit target in place for the following press.
				holding := ui.NewSignal(!c.WindowHidden().Peek() && state.overList)
				scroll.OnHover(func(over bool) {
					state.overList = over
					if !over {
						holding.Set(false)
					}
				})
				renderRows := func(hovered bool) {
					held := state.orderHold.Apply(hovered, filtered.CurrentID, filtered.Dispatched)
					childSessions, subagents := state.planner.SplitDispatched(held)
					cols := threadcore.ComputeCollabColumns(filtered, childSessions, subagents, showCompleted, prefs.ShowRuntimeTags, data.Now, collabElapsedShortW, collabElapsedLongW)

					fit := o.FitViewport && !searching
					if fit {
						applyCollabViewportFit(state, filtered.Context, childSessions, subagents, showCompleted)
					} else {
						state.autoContextLimit = 0
						state.autoChildLimit = 0
						state.autoSubagentLimit = 0
					}

					if len(filtered.Context) > 0 {
						renderCollabContextSection(state, data.Members, filtered.Context, filtered.CurrentID, data.Now, cols, fit, reduced, o)
					}
					if len(childSessions) > 0 {
						renderCollabChildSessionsSection(state, data.Members, childSessions, filtered.CurrentID, data.Now, cols, searching, fit, reduced, o)
					}
					if len(subagents) > 0 {
						renderCollabSubagentsSection(state, data.Members, subagents, filtered.CurrentID, data.Now, cols, fit, reduced, o)
					}
					if showCompleted {
						renderCollabCompletedSection(state, data.Members, filtered.Completed, filtered.CurrentID, data.Now, cols, searching, reduced, o)
					}
				}
				listArea.Children(func() { ui.DynamicOn(holding.Get, renderRows) })
			})
		})
	})
}

func syncCollabSearchDisclosures(state *CollaborationState, searching bool, query string) {
	c := ui.Current()
	if !searching {
		state.filterKey = ""
		state.filterExpanded = nil
		state.filterCompletedOpen = nil
		return
	}
	key := threadcore.EncodeCompositeKey(c.Locale(), threadcore.NormalizeQuery(query))
	if state.filterKey != key {
		state.filterKey = key
		state.filterExpanded = make(map[string]*bool)
		state.filterCompletedOpen = nil
	}
}

func renderCollabHeader(state *CollaborationState, prefs *CollaborationPrefs, activeTotal, allTotal int, reduced bool, o CollaborationOptions) {
	tok := *theme.TokensOf().Peek()
	activeLabel := panelText("threadPanelCollabFilterActive", nil)
	allLabel := panelText("threadPanelCollabFilterAll", nil)
	var activeDesc, allDesc string
	if allTotal > 0 {
		activeLabel = panelText("threadPanelCollabFilterActiveCount", map[string]any{"count": activeTotal})
		allLabel = panelText("threadPanelCollabFilterAllCount", map[string]any{"count": allTotal})
		activeDesc = panelText("threadPanelCollabFilterActiveDesc", map[string]any{"count": activeTotal})
		allDesc = panelText("threadPanelCollabFilterAllDesc", map[string]any{"count": allTotal})
	}
	filterLabel := panelText("threadPanelCollabFilterLabel", nil)

	options := []segmented.SegmentOption{
		{ID: string(CollabFilterActive), Label: activeLabel, Description: activeDesc},
		{ID: string(CollabFilterAll), Label: allLabel, Description: allDesc},
	}

	state.filterSel = prefs.EffectiveFilter()
	ui.Row().Key("header").Style(s.Width(s.Fill), s.MinWidth(0), s.Height(collabHeaderHeight), s.NoShrink(true), s.Padding(0, theme.SpaceTight), s.Align(s.Center), s.Gap(theme.SpaceMicro), s.BorderColor(seamColor(tok)), s.BorderWidth(0, 0, theme.BorderWidthBase, 0)).
		Children(func() {
			segmented.Segmented(ui.NewSignal(state.filterSel), options, segmented.Options{
				Label:        filterLabel,
				Size:         button.Compact,
				ReduceMotion: reduced,
				OnChange: func(id string) {
					defer state.Refresh()
					next := normalizeCollabFilter(CollabFilter(id))
					if prefs.EffectiveFilter() != next {
						prefs.Filter = next
						notifyCollabPrefsChange(o.OnPrefsChange, prefs)
					}
				},
			}).Key("filter").Style(s.AlignSelf(s.Center)).Style(s.NoShrink(true))

			ui.Box().Key("spacer").Style(s.Grow(1), s.MinWidth(0))

			if o.Actions != nil {
				ui.Row().Key("header-actions").Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
					o.Actions()
				})
			}

			runtimeToggleLabel := panelText("threadPanelCollabToggleRuntimeTags", nil)
			onPanelClick(button.IconButton(runtimeToggleLabel, icons.Tag(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				Selected:     prefs.ShowRuntimeTags,
				ReduceMotion: reduced,
			}).Key("runtime-tags-toggle").Tooltip(runtimeToggleLabel), func() {
				defer state.Refresh()
				prefs.ShowRuntimeTags = !prefs.ShowRuntimeTags
				notifyCollabPrefsChange(o.OnPrefsChange, prefs)
			})

			glyph := icons.Search()
			searchLabel := panelText("threadPanelCollabSearch", nil)
			if state.SearchOpen {
				glyph = icons.X()
				searchLabel = panelText("threadPanelCollabCloseSearch", nil)
			}
			onPanelClick(button.IconButton(searchLabel, glyph, button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				Selected:     state.SearchOpen,
				ReduceMotion: reduced,
			}).Key("search-toggle").Ref(&state.searchButton), func() {
				defer state.Refresh()
				state.hoverScope.Close()
				state.SearchOpen = !state.SearchOpen
				if !state.SearchOpen {
					state.Query = ""
					state.filterKey = ""
					state.filterExpanded = nil
					state.filterCompletedOpen = nil
				}
			})
		})
}

func renderCollabSearchStrip(state *CollaborationState, query *ui.Signal[string], reduced bool) {
	tok := *theme.TokensOf().Peek()
	searchLabel := panelText("threadPanelCollabSearch", nil)
	ui.Row().Key("search-strip").Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Padding(theme.SpaceMicro, theme.SpaceTight), s.Align(s.Center), s.BorderColor(seamColor(tok)), s.BorderWidth(0, 0, theme.BorderWidthBase, 0)).
		Children(func() {
			ed := input.SearchInput(query, input.SearchOptions{
				Label:        searchLabel,
				Placeholder:  searchLabel,
				Size:         button.Compact,
				ReduceMotion: reduced,
			})
			ed.Key("search-input").AutoFocus().Ref(&state.searchInput).Style(s.Grow(1)).Style(s.MinWidth(0))
			onEmptySearchEscape(ed, query, func() {
				defer state.Refresh()
				state.SearchOpen = false
				state.Query = ""
				state.filterKey = ""
				state.filterExpanded = nil
				state.filterCompletedOpen = nil
				state.searchButton.Focus()
			})
		})
}

func renderCollabSectionHeader(key, title string, count int) {
	tok := *theme.TokensOf().Peek()
	ui.Row().Key(key).Style(s.Width(s.Fill), s.MinWidth(0), s.Height(collabSectionHeaderH), s.NoShrink(true), s.Padding(0, collabRowPadX), s.Align(s.Center), s.Gap(theme.SpaceInline)).
		Children(func() {
			ui.Text(title).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(600), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
			if count > 0 {
				ui.Text(fmt.Sprint(count)).Style(s.FontSize(tok.Typography.Caption), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.NoShrink(true))
			}
		})
}

func renderCollabContextSection(state *CollaborationState, members []CollabMember, items []threadcore.CollabEntry, currentID string, now time.Time, cols threadcore.CollabColumnMetrics, fitViewport, reduced bool, o CollaborationOptions) {
	title := panelText("threadPanelCollabSectionContext", nil)
	total := len(items)
	shown := items
	hidden := 0
	if fitViewport && !state.SectionExpanded["context"] && state.autoContextLimit > 0 && state.autoContextLimit < total {
		shown = items[:state.autoContextLimit]
		hidden = total - len(shown)
	}
	ui.Column().Key("section-context").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
		renderCollabSectionHeader("context-header", title, total)
		tree := ui.Column().Key("context-tree").Role(ui.RoleTree).FocusGroup(ui.Vertical)
		tree.Label(title).Style(s.Width(s.Fill)).Style(s.MinWidth(0)).Style(s.Gap(theme.SpaceHairline)).Children(func() {
			rows := make(sessionRows, len(shown))
			for i, item := range shown {
				m := members[item.Index]
				isCurrent := CollabRelation(item.Relation) == CollabRelationCurrent || (currentID != "" && m.ID == currentID)
				renderCollabRow(state, collabRowSpec{rows: &rows, index: i,
					entry:          item,
					member:         m,
					section:        collabSecContext,
					status:         ownCollabStatus(m),
					selected:       isCurrent,
					emphasizeTitle: isCurrent,
					leadingKind:    collabLeadingNone,
					now:            now,
					cols:           cols,
					reduced:        reduced,
				}, o)
			}
		})
		renderCollabSectionToggleRow(state, "context", hidden, fitViewport && state.SectionExpanded["context"] && state.autoContextLimit > 0 && state.autoContextLimit < total, reduced)
	})
}

func renderCollabChildSessionsSection(state *CollaborationState, members []CollabMember, nodes []threadcore.CollabTreeNode, currentID string, now time.Time, cols threadcore.CollabColumnMetrics, searching, fitViewport, reduced bool, o CollaborationOptions) {
	c := ui.Current()
	tok := *theme.TokensOf().Peek()
	title := panelText("threadPanelCollabSectionChildSessions", nil)
	count := 0
	visibleTotal := 0
	for _, n := range nodes {
		count += 1 + len(n.Children)
		visibleTotal++
		if len(n.Children) > 0 {
			open := state.disclosure(n.Entry.Meta.ID, n.Entry.Meta.DefaultOpen, searching, n.MatchedChildren)
			if *open {
				visibleTotal += len(n.Children)
			}
		}
	}
	rowBudget := -1
	if fitViewport && !state.SectionExpanded["child-sessions"] && state.autoChildLimit > 0 && state.autoChildLimit < visibleTotal {
		rowBudget = state.autoChildLimit
	}
	shownRows := 0
	ui.Column().Key("section-child-sessions").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
		renderCollabSectionHeader("child-sessions-header", title, count)
		treeKey := "child-sessions-tree"
		if searching {
			treeKey = "child-sessions-tree-search"
		}
		tree := ui.Column().Key(treeKey).Role(ui.RoleTree).FocusGroup(ui.Vertical)
		tree.Label(title).Style(s.Width(s.Fill)).Style(s.MinWidth(0)).Style(s.Gap(theme.SpaceHairline)).Children(func() {
			guideColor := tok.Border.Hairline
			if tok.Mode == theme.AppearanceLight {
				guideColor = tok.Border.Subtle
			}
			rtl := ui.Untrack(c.Direction) == ui.RightToLeft
			var rows sessionRows
			for _, node := range nodes {
				if rowBudget >= 0 && shownRows >= rowBudget {
					break
				}
				m := members[node.Entry.Index]
				var open *bool
				leading := collabLeadingSpacer
				if len(node.Children) > 0 {
					open = state.disclosure(m.ID, m.DefaultOpen, searching, node.MatchedChildren)
					leading = collabLeadingDisclosure
				}
				index := rows.reserve(1 + len(node.Children))
				expanded := ui.NewSignal(open != nil && *open)
				changed := func() {
					if fitViewport {
						state.Refresh()
					} else {
						expanded.Set(*open)
					}
				}
				ui.DynamicOn(expanded.Get, func(isOpen bool) {
					rowStatus := node.OwnStatus
					if open != nil && !isOpen {
						rowStatus = node.BubbledStatus
					}
					isSelected := currentID != "" && m.ID == currentID
					renderCollabRow(state, collabRowSpec{
						rows: &rows, index: index,
						entry:   node.Entry,
						member:  m,
						section: collabSecChildSession,
						open:    open, disclosureChanged: changed,
						status:         rowStatus,
						selected:       isSelected,
						emphasizeTitle: isSelected,
						leadingKind:    leading,
						now:            now,
						cols:           cols,
						reduced:        reduced,
					}, o)
				})
				shownRows++

				if len(node.Children) == 0 {
					continue
				}
				visibleKids := node.Children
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
				mixedKids := threadcore.HasMixedLayer3Relations(node.Children)
				childCount := len(visibleKids)
				if childCount == 0 && open != nil && *open {
					continue
				}
				ui.Show(expanded.Get, func() {
					group := ui.Column().Children(func() {
						for i, child := range visibleKids {
							cm := members[child.Entry.Index]
							childStatus := child.OwnStatus
							if child.HiddenDescendants > 0 {
								childStatus = child.BubbledStatus
							}
							childSelected := currentID != "" && cm.ID == currentID
							renderCollabRow(state, collabRowSpec{
								rows: &rows, index: index + 1 + i,
								entry:             child.Entry,
								member:            cm,
								section:           collabSecChildLayer3,
								mixedLayer3:       mixedKids,
								status:            childStatus,
								hiddenDescendants: child.HiddenDescendants,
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
						group.Style(s.Width(s.Fill)).Style(s.MinWidth(0)).Style(s.Gap(theme.SpaceHairline)).
							Style(panelGroupTransition(reduced)).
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
				})
			}
		})
		hidden := max(0, visibleTotal-shownRows)
		renderCollabSectionToggleRow(state, "child-sessions", hidden, fitViewport && state.SectionExpanded["child-sessions"] && state.autoChildLimit > 0 && state.autoChildLimit < visibleTotal, reduced)
	})
}

func renderCollabSubagentsSection(state *CollaborationState, members []CollabMember, nodes []threadcore.CollabTreeNode, currentID string, now time.Time, cols threadcore.CollabColumnMetrics, fitViewport, reduced bool, o CollaborationOptions) {
	title := panelText("threadPanelCollabSectionSubagents", nil)
	total := len(nodes)
	shown := nodes
	hidden := 0
	if fitViewport && !state.SectionExpanded["subagents"] && state.autoSubagentLimit > 0 && state.autoSubagentLimit < total {
		shown = nodes[:state.autoSubagentLimit]
		hidden = total - len(shown)
	}
	ui.Column().Key("section-subagents").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
		renderCollabSectionHeader("subagents-header", title, total)
		tree := ui.Column().Key("subagents-tree").Role(ui.RoleTree).FocusGroup(ui.Vertical)
		tree.Label(title).Style(s.Width(s.Fill)).Style(s.MinWidth(0)).Style(s.Gap(theme.SpaceHairline)).Children(func() {
			rows := make(sessionRows, len(shown))
			for i, node := range shown {
				m := members[node.Entry.Index]
				isSelected := currentID != "" && m.ID == currentID
				renderCollabRow(state, collabRowSpec{rows: &rows, index: i,
					entry:          node.Entry,
					member:         m,
					section:        collabSecSubagent,
					status:         node.OwnStatus,
					selected:       isSelected,
					emphasizeTitle: isSelected,
					leadingKind:    collabLeadingNone,
					now:            now,
					cols:           cols,
					reduced:        reduced,
				}, o)
			}
		})
		renderCollabSectionToggleRow(state, "subagents", hidden, fitViewport && state.SectionExpanded["subagents"] && state.autoSubagentLimit > 0 && state.autoSubagentLimit < total, reduced)
	})
}

func renderCollabSectionToggleRow(state *CollaborationState, sectionID string, hidden int, showLess, reduced bool) {
	if hidden <= 0 && !showLess {
		return
	}
	tok := *theme.TokensOf().Peek()
	label := panelText("threadPanelLessItems", nil)
	icon := icons.ChevronUp()
	nextExpanded := false
	if hidden > 0 {
		label = panelText("threadPanelMoreItems", map[string]any{"count": hidden})
		icon = icons.ChevronDown()
		nextExpanded = true
	}
	ui.Row().Key("toggle-more-"+sectionID).Style(s.Width(s.Fill), s.MinWidth(0), s.Height(28), s.NoShrink(true), s.Align(s.Center)).Children(func() {
		onPanelClick(button.Button(label, button.Options{
			Icon: icon,
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				ReduceMotion: reduced,
			},
		}).Key("btn").Style(s.Width(s.Fill)).Style(s.Justify(s.Start)).Style(s.TextColor(tok.Text.Muted)), func() {
			defer state.Refresh()
			state.SectionExpanded[sectionID] = nextExpanded
		})
	})
}

func applyCollabViewportFit(
	state *CollaborationState,
	contextItems []threadcore.CollabEntry,
	childSessions []threadcore.CollabTreeNode,
	subagents []threadcore.CollabTreeNode,
	showCompleted bool,
) {
	availH := resolveViewportFitHeight(state.viewportHandle)
	childVisible := 0
	for _, n := range childSessions {
		childVisible++
		if len(n.Children) > 0 {
			open := state.disclosure(n.Entry.Meta.ID, n.Entry.Meta.DefaultOpen, false, n.MatchedChildren)
			if *open {
				childVisible += len(n.Children)
			}
		}
	}
	limits := threadcore.ComputeCollabAutoLimits(threadcore.CollabViewportFitInput{
		AvailH:          availH,
		HeaderH:         collabHeaderHeight,
		RowStepH:        collabRowHeight + theme.SpaceHairline,
		SectionHeaderH:  collabSectionHeaderH + theme.SpaceHairline,
		SectionGapH:     theme.SpaceTight,
		ScrollPadH:      theme.SpaceTight + theme.SpaceControl + 8,
		SearchOpen:      state.SearchOpen,
		ShowCompleted:   showCompleted,
		ContextCount:    len(contextItems),
		ChildRowCount:   childVisible,
		SubagentCount:   len(subagents),
		CompletedHeight: 34,
		SearchBarHeight: 38,
		MoreRowHeight:   28,
	})
	state.autoContextLimit = limits.Context
	state.autoChildLimit = limits.Child
	state.autoSubagentLimit = limits.Subagent
}

func renderCollabCompletedSection(state *CollaborationState, members []CollabMember, items []threadcore.CollabEntry, currentID string, now time.Time, cols threadcore.CollabColumnMetrics, searching, reduced bool, o CollaborationOptions) {
	c := ui.Current()
	tok := *theme.TokensOf().Peek()
	open := state.completedDisclosure(searching)
	headerText := panelText("threadPanelCollabSectionCompleted", map[string]any{"count": len(items)})
	chevron := icons.ChevronRight()
	if ui.Untrack(c.Direction) == ui.RightToLeft {
		chevron = icons.ChevronLeft()
	}
	expanded := fieldSignal(open)
	ui.Column().Key("section-completed").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceHairline), s.BorderColor(seamColor(tok)), s.BorderWidth(theme.BorderWidthBase, 0, 0, 0)).Style(s.Padding(theme.SpaceMicro, 0, 0)).
		Children(func() {
			onPanelClick(button.Button(headerText, button.Options{
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: reduced,
				},
				Content: func() {
					ui.DynamicOn(expanded.Get, func(on bool) {
						glyph := chevron
						if on {
							glyph = icons.ChevronDown()
						}
						ui.Icon(glyph).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Text.Muted })), s.NoShrink(true)).AccessHidden(true)
					})
					ui.Text(headerText).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0)).AccessHidden(true)
				},
			}).Key("completed-toggle").Style(s.Width(s.Fill)).Style(s.MinWidth(0)).Style(s.Justify(s.Start)).Style(s.Padding(0, collabRowPadX)).
				Expanded(expanded), func() { state.hoverScope.Close(); expanded.Set(!expanded.Peek()) })
			ui.Show(expanded.Get, func() {
				tree := ui.Column().Key("completed-tree").Role(ui.RoleTree).FocusGroup(ui.Vertical)
				tree.Label(headerText).Style(s.Width(s.Fill)).Style(s.MinWidth(0)).Style(s.Gap(theme.SpaceHairline)).
					Style(panelGroupTransition(reduced)).
					Children(func() {
						rows := make(sessionRows, len(items))
						for i, item := range items {
							m := members[item.Index]
							isSelected := currentID != "" && m.ID == currentID
							renderCollabRow(state, collabRowSpec{rows: &rows, index: i,
								entry:       item,
								member:      m,
								section:     collabSecCompleted,
								status:      ownCollabStatus(m),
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
		})
}

type collabLeadingKind uint8

const (
	collabLeadingNone collabLeadingKind = iota
	collabLeadingSpacer
	collabLeadingDisclosure
)

type collabRowSpec struct {
	rows              *sessionRows
	index             int
	disclosureChanged func()
	entry             threadcore.CollabEntry
	member            CollabMember
	section           collabRowSection
	mixedLayer3       bool
	open              *bool
	status            threadcore.CollabStatusSummary
	hiddenDescendants int
	selected          bool
	emphasizeTitle    bool
	muted             bool
	leadingKind       collabLeadingKind
	now               time.Time
	cols              threadcore.CollabColumnMetrics
	reduced           bool
}

func renderCollabRow(state *CollaborationState, spec collabRowSpec, o CollaborationOptions) ui.Element {
	tok := *theme.TokensOf().Peek()
	m := spec.member
	id := m.ID
	title := collabDisplayTitle(m)
	relationText := collabRelationTag(spec.entry, spec.section, spec.mixedLayer3)
	originText := collabOriginLabel(m.Origin)
	subSummary := collabSubscriptionSummary(spec.entry)
	statusTone := status.SessionTone(spec.status.Tone)
	completedCheck := m.Completed && statusTone != status.SessionError
	statusText := status.SessionStatusText(statusTone)
	if completedCheck {
		statusText = panelText("threadPanelCollabStatusCompleted", nil)
	}
	runtimeKind := effectiveCollabRuntime(CollabRelation(spec.entry.Relation), m.Runtime)
	runtimeText := status.SessionRuntimeText(runtimeKind, "")
	elapsed := formatCollabElapsed(spec.entry, statusTone, spec.now)
	moreText := ""
	moreTip := ""
	if spec.hiddenDescendants > 0 {
		moreText = fmt.Sprintf("(+%d)", spec.hiddenDescendants)
		moreTip = panelText("threadPanelCollabMoreDescendants", map[string]any{"count": spec.hiddenDescendants})
	}
	description := buildCollabDescription(statusText, relationText, originText, subSummary, runtimeText, m.Worktree, elapsed, moreText)

	depth := 0
	if spec.section == collabSecChildLayer3 {
		depth = 1
	}
	base := spec.rows.row(spec.index, spec.entry.Key.ElementKey(), depth, spec.open, spec.disclosureChanged)
	startPad := collabRowPadX
	if spec.section == collabSecChildLayer3 {
		startPad = collabLayer3StartPad
	}
	row := navrow.StyleNavigationRow(base, 0, spec.selected).Style(s.Height(collabRowHeight)).Style(s.Padding(0, collabRowPadX)).Style(s.PaddingStart(startPad)).Style(s.Gap(collabRowGap)).
		Label(title).
		Description(description)
	hasID := id != ""
	if hasID && o.OnOpen != nil {
		row.Style(s.Cursor(s.CursorPointer))
	}
	if hasID {
		onPanelClick(row, func() {
			defer state.Refresh()
			state.SelectedID = id
			if o.OnOpen != nil {
				o.OnOpen(id)
			}
		})
	}
	row.OnFocus(func(on bool) {
		if on && hasID {
			state.SelectedID = id
		}
	})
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

	hovered := hoverOf(row)
	row.Children(func() {
		renderCollabRowLeading(state, m, spec, hovered, tok)
		renderCollabRowTitleAndTags(m, spec, title, titleColor, titleWeight, moreText, moreTip, tok)
		renderCollabRowTrailing(row, state, spec, id, title, statusText, completedCheck, runtimeKind, elapsed, hasID, hovered, tok, o)
	})

	hovercard.HoverCard(row, hovercard.Options{
		ID:           spec.entry.Key.ElementKey(),
		Scope:        &state.hoverScope,
		Placement:    hovercard.StartStart,
		Width:        276,
		OpenDelay:    hovercard.SlowOpenDelay,
		WarmDelay:    hovercard.SlowWarmDelay,
		ReduceMotion: spec.reduced,
	}, func() {
		renderCollabMemberHoverCard(spec, title, statusText, completedCheck, runtimeKind, subSummary, originText)
	})
	return row
}

func renderCollabRowLeading(state *CollaborationState, m CollabMember, spec collabRowSpec, hovered ui.Reader[bool], tok theme.Tokens) {
	renderCollabLeadingSlot(state, spec.leadingKind, spec.open, tok, spec.disclosureChanged)
	src := m.ProviderIcon
	if src == nil {
		rel := CollabRelation(spec.entry.Relation)
		src = collabFallbackIcon(rel, effectiveCollabRuntime(rel, m.Runtime))
	}
	renderCollabProviderIcon(src, hovered, spec.selected, spec.muted)
}

func renderCollabRowTitleAndTags(
	m CollabMember,
	spec collabRowSpec,
	title string,
	titleColor s.Color,
	titleWeight int,
	moreText, moreTip string,
	tok theme.Tokens,
) {
	ui.Row().Key("title-wrap").Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
		ui.Text(title).Key("title").
			Style(s.FontSize(tok.Typography.Label), s.FontWeight(s.Weight(titleWeight)), s.TextColor(titleColor), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
		if CollabRelation(spec.entry.Relation) == CollabRelationParent {
			renderCollabMicroPill("parent-role", panelText("threadPanelCollabRelationParent", nil), "", false, tok.Status.Neutral, tok)
		}
		if m.Worktree != "" {
			status.SessionWorktreeBadge(status.SessionWorktreeOptions{Branch: m.Worktree}).Key("worktree")
		}
		if moreText != "" {
			renderCollabMicroPill("more", moreText, moreTip, true, tok.Status.Neutral, tok)
		}
	})
}

func renderCollabRowTrailing(
	row ui.Element,
	state *CollaborationState,
	spec collabRowSpec,
	id, title, statusText string,
	completedCheck bool,
	runtimeKind status.SessionRuntimeKind,
	elapsed string,
	hasID bool, hovered ui.Reader[bool],
	tok theme.Tokens,
	o CollaborationOptions,
) {
	showOpenTab := hasID && o.OnOpenInTab != nil
	showToggleSub := canToggleCollabSubscription(spec.entry, o)
	showStop := canStopCollabMember(spec.entry, o)
	hasActions := showOpenTab || showToggleSub || showStop
	reveal := func() bool {
		return hasActions && (hovered.Get() || row.FocusVisible() || (row.FocusWithin() && !row.Focused()))
	}

	meta := ui.Row().Key("meta").Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceMicro))
	meta.Style(ui.LiveOpacity(func() float32 {
		if reveal() {
			return 0
		}
		return 1
	})).IgnoreInput(reveal)
	meta.Children(func() {
		if spec.cols.ShowRuntimeTags && spec.cols.HasRuntime {
			if runtimeKind != "" {
				status.SessionRuntimeTag(status.SessionRuntimeOptions{
					Kind: runtimeKind,
				}).Key("runtime").Style(s.MinWidth(collabRuntimeColWidth))
			} else {
				ui.Box().Key("runtime-spacer").Style(s.Width(collabRuntimeColWidth), s.NoShrink(true)).AccessHidden(true)
			}
		}
		if spec.cols.ElapsedWidth > 0 {
			ui.Row().Key("elapsed-slot").Style(s.Width(spec.cols.ElapsedWidth), s.NoShrink(true), s.Align(s.Center), s.Justify(s.End)).Children(func() {
				if elapsed != "" {
					ui.Text(elapsed).Key("elapsed").
						Style(s.FontSize(tok.Typography.Caption), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.NoShrink(true))
				}
			})
		}
		ui.Box().Key("status-slot").Style(s.Width(collabTailSlotWidth), s.Height(collabRowHeight), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			if completedCheck {
				ui.Box().Key("status-completed").Style(s.Width(collabTailSlotWidth), s.Height(14), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).
					Role(ui.RoleStatus).Label(statusText).Children(func() {
					ui.Icon(icons.CircleCheck()).Style(s.Width(13), s.Height(13), s.TextColor(tok.Text.Muted)).AccessHidden(true)
				})
				return
			}
			status.SessionStatusDot(status.SessionStatusOptions{
				Tone:             status.SessionTone(spec.status.Tone),
				Unread:           false,
				QueuePaused:      spec.status.QueuePaused,
				ReservePauseSlot: true,
				ReduceMotion:     spec.reduced,
			}).Key("status")
		})
	})

	if !hasActions {
		return
	}

	actions := ui.Row().Key("actions").Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Align(s.Center), s.Gap(theme.SpaceHairline), s.Padding(0, theme.SpaceHairline), s.Radius(tok.Radius.Control))
	actions.Style(s.InsetEnd(collabRowPadX))
	actions.Style(s.Background(collabRowOverlayBg(tok, spec.selected, true, false)), ui.LiveOpacity(func() float32 {
		if reveal() {
			return 1
		}
		return 0
	})).IgnoreInput(func() bool { return !reveal() })
	var actionBtns []ui.Element
	actions.Children(func() {
		if showOpenTab {
			openLabel := panelText("threadPanelCollabOpenInTab", nil)
			btn := onPanelClick(button.IconButton(openLabel+": "+title, icons.SquareArrowOutUpLeft(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				ReduceMotion: spec.reduced,
			}).Key("open-tab").Tooltip(openLabel), func() {
				state.hoverScope.Close()
				o.OnOpenInTab(id)
			})
			btn.IgnoreInput(func() bool { return !reveal() })
			actionBtns = append(actionBtns, btn)
		}
		if showToggleSub {
			currentlySub := CollabSubscription(spec.entry.Subscription) == CollabSubscriptionSubscribed
			nextSub := !currentlySub
			subLabel := panelText("threadPanelCollabSubscribe", nil)
			subIcon := icons.Bell()
			if currentlySub {
				subLabel = panelText("threadPanelCollabUnsubscribe", nil)
				subIcon = icons.BellOff()
			}
			btn := onPanelClick(button.IconButton(subLabel+": "+title, subIcon, button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				ReduceMotion: spec.reduced,
			}).Key("toggle-sub").Tooltip(subLabel), func() {
				state.hoverScope.Close()
				o.OnToggleSubscription(id, nextSub)
			})
			btn.IgnoreInput(func() bool { return !reveal() })
			actionBtns = append(actionBtns, btn)
		}
		if showStop {
			stopLabel := panelText("threadPanelCollabStop", nil)
			flag := state.stopHoldFlag(spec.entry.Key)
			confirmed := fieldSignal(flag)
			btn := button.HoldButton(confirmed, stopLabel+": "+title, button.HoldButtonOptions{
				Icon: icons.Square(),
				Style: button.Style{
					Variant:      button.Danger,
					Size:         button.Compact,
					IconOnly:     true,
					ReduceMotion: spec.reduced,
				},
				OnConfirm: func() {
					confirmed.Set(false)
					*flag = false
					state.hoverScope.Close()
					if o.OnStop != nil {
						o.OnStop(id)
					}
				},
			}).Key("stop").Tooltip(stopLabel)
			btn.IgnoreInput(func() bool { return !reveal() })
			actionBtns = append(actionBtns, btn)
		}
	})

	wireCollabRowActionFocus(row, actions, actionBtns)
}

func wireCollabRowActionFocus(row, actions ui.Element, buttons []ui.Element) {
	if len(buttons) == 0 {
		return
	}
	first := buttons[0]
	if first.Valid() {
		row.OnShortcut(0, ui.KeyTab, func() {
			first.Focus()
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
				next.Focus()
			})
		}
	}
}

func renderCollabLeadingSlot(state *CollaborationState, kind collabLeadingKind, open *bool, tok theme.Tokens, changed func()) {
	c := ui.Current()
	switch kind {
	case collabLeadingNone:
		return
	case collabLeadingSpacer:
		ui.Box().Key("leading-spacer").Style(s.Width(collabLeadingSlotWidth), s.Height(collabRowHeight), s.NoShrink(true)).AccessHidden(true)
	case collabLeadingDisclosure:
		arrow := ui.Box().Key("disclosure").Style(s.Width(collabLeadingSlotWidth), s.Height(collabRowHeight), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true)
		if open != nil {
			tipKey := "threadPanelCollabExpand"
			glyph := icons.ChevronRight()
			if ui.Untrack(c.Direction) == ui.RightToLeft {
				glyph = icons.ChevronLeft()
			}
			if *open {
				tipKey = "threadPanelCollabCollapse"
				glyph = icons.ChevronDown()
			}
			onPanelClick(arrow.Style(s.Cursor(s.CursorPointer)).Tooltip(panelText(tipKey, nil)), func() {
				state.hoverScope.Close()
				*open = !*open
				changed()
			}).Children(func() {
				ui.Icon(glyph).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), s.TextColor(tok.Text.Muted))
			})
		}
	}
}

func renderCollabProviderIcon(src *ui.SVG, hovered ui.Reader[bool], selected, muted bool) {
	ink := theme.Color(func(t *theme.Tokens) s.Color {
		switch {
		case selected || hovered.Get():
			return t.Text.Primary
		case muted:
			return t.Text.Muted
		default:
			return t.Text.Secondary
		}
	})
	ui.Icon(src).Key("provider-icon").
		Style(s.Width(collabProviderIconSize), s.Height(collabProviderIconSize), s.NoShrink(true), s.TextColor(ink)).AccessHidden(true)
}

func collabFallbackIcon(rel CollabRelation, runtime status.SessionRuntimeKind) *ui.SVG {
	if rel == CollabRelationSubagent {
		return icons.Bot()
	}
	switch runtime {
	case status.RuntimeCLI:
		return icons.Terminal()
	case status.RuntimeExec:
		return icons.Cpu()
	default:
		return icons.Sparkles()
	}
}

func renderCollabMicroPill(key, text, tooltip string, tabular bool, tone theme.Tone, tok theme.Tokens) {
	opts := tag.Options{
		Tone: tag.TagNeutral,
		Size: tag.TagMicro,
	}
	if tone != tok.Status.Neutral && tone.Mark.A != 0 {
		opts.Color = tone.Mark
	}
	pill := tag.Tag(text, opts).Key(key).Style(s.MinHeight(collabMicroPillHeight)).Style(s.Padding(0, theme.SpaceMicro)).Style(s.Radius(tok.Radius.Control))
	if tabular {
		pill.Style(s.FontFeatures("tnum"))
	}
	if tooltip != "" {
		pill.Tooltip(tooltip)
	}
}

func collabRowOverlayBg(tok theme.Tokens, selected, hovered, pressed bool) s.Color {
	if tok.Traits.FlatRestingSurfaces {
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

func collabRelationLabel(rel CollabRelation) string {
	switch rel {
	case CollabRelationParent:
		return panelText("threadPanelCollabRelationParent", nil)
	case CollabRelationCurrent:
		return panelText("threadPanelCollabRelationCurrent", nil)
	case CollabRelationSibling:
		return panelText("threadPanelCollabRelationSibling", nil)
	case CollabRelationChildSession:
		return panelText("threadPanelCollabRelationChildSession", nil)
	case CollabRelationSubagent:
		return panelText("threadPanelCollabRelationSubagent", nil)
	default:
		return ""
	}
}

// collabRelationTag returns a localized relation label for row accessibility
// descriptions where the section heading does not already imply the row's kind.
func collabRelationTag(entry threadcore.CollabEntry, section collabRowSection, mixedLayer3 bool) string {
	switch section {
	case collabSecContext:
		return collabRelationLabel(CollabRelation(entry.Relation))
	case collabSecChildLayer3:
		if !mixedLayer3 {
			return ""
		}
		return collabRelationLabel(CollabRelation(entry.Relation))
	case collabSecCompleted:
		return collabRelationLabel(CollabRelation(entry.Relation))
	}
	return ""
}

func collabOriginLabel(origin CollabOrigin) string {
	switch origin {
	case CollabOriginFork:
		return panelText("threadPanelCollabOriginFork", nil)
	case CollabOriginCrossModelFork:
		return panelText("threadPanelCollabOriginCrossModelFork", nil)
	default:
		return ""
	}
}

func collabDeliveryModeLabel(mode CollabDeliveryMode) string {
	if mode == CollabDeliveryImmediate {
		return panelText("threadPanelCollabDeliveryImmediate", nil)
	}
	return panelText("threadPanelCollabDeliveryQueued", nil)
}

func formatCollabSubscriptionSummary(rel CollabRelation, sub CollabSubscription, delivery CollabDeliveryMode, allowUnclassified bool) string {
	var effectiveSub CollabSubscription
	switch rel {
	case CollabRelationSibling, CollabRelationChildSession, CollabRelationSubagent:
		effectiveSub = effectiveCollabSubscription(rel, sub)
	case "":
		if !allowUnclassified || (sub == "" && delivery == "") {
			return ""
		}
		if sub == CollabSubscriptionUnwatched {
			effectiveSub = CollabSubscriptionUnwatched
		} else {
			effectiveSub = CollabSubscriptionSubscribed
		}
	default:
		return ""
	}
	if effectiveSub == CollabSubscriptionSubscribed {
		mode := effectiveCollabDeliveryMode(rel, delivery)
		return panelText("threadPanelCollabSubSubscribed", nil) + " · " + collabDeliveryModeLabel(mode)
	}
	return panelText("threadPanelCollabSubUnwatched", nil)
}

func collabSubscriptionSummary(entry threadcore.CollabEntry) string {
	return formatCollabSubscriptionSummary(CollabRelation(entry.Relation), CollabSubscription(entry.Subscription), CollabDeliveryMode(entry.Meta.DeliveryMode), false)
}

func buildCollabDescription(statusText, relation, origin, sub, runtimeText, worktree, elapsed, moreText string) string {
	return threadcore.JoinMiddleDot(statusText, relation, origin, sub, runtimeText, worktree, elapsed, moreText)
}
