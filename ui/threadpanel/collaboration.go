package threadpanel

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/navrow"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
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

type collabPlanSnap struct {
	data        CollaborationData
	plan        threadcore.CollabPlan
	activeTotal int
	allTotal    int
}

type collabFilterSnap struct {
	base          *collabPlanSnap
	filtered      threadcore.CollabPlan
	locale        string
	searching     bool
	showCompleted bool
	mode          int
}

type collabListSnap struct {
	filter *collabFilterSnap
}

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
// CollaborationPanel panics if state is nil. Pass a caller-owned
// *ui.Signal[*CollaborationData] for live updates; nil reads an empty snapshot.
// It performs no I/O and starts no goroutines or timers; callers supply
// immutable snapshots and handle all intents via callbacks.
func CollaborationPanel(state *CollaborationState, data *ui.Signal[*CollaborationData], o CollaborationOptions) ui.Element {
	if state == nil {
		panic("threadpanel: CollaborationPanel requires a non-nil *CollaborationState")
	}
	c := ui.Current()
	reduced := motion.Reduced(false)
	state.ensureDefaults()
	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}

	mount.Bind(state, func(st *CollaborationState) {
		st.overList = false
		st.Close()
	})

	searchOpen := state.bindBool(&state.SearchOpen)
	query := state.bindString(&state.Query)
	filterSig := ui.NewSignal(prefs.EffectiveFilter())
	showTagsSig := ui.NewSignal(prefs.ShowRuntimeTags)
	fitRev := ui.NewSignal(uint64(0))
	sectionRev := ui.NewSignal(uint64(0))
	holdReleaseRev := ui.NewSignal(uint64(0))
	holdActive := false

	readers.WatchUint64(func() uint64 { return state.changes() }, func(_, _ uint64) {
		filterSig.Set(prefs.EffectiveFilter())
		showTagsSig.Set(prefs.ShowRuntimeTags)
		searchOpen.Set(state.SearchOpen)
		query.Set(state.Query)
	})

	readers.WatchBool(c.WindowHidden().Get, func(hidden, _ bool) {
		if hidden && holdActive {
			holdActive = false
			holdReleaseRev.Set(holdReleaseRev.Peek() + 1)
		}
	})

	planSnap := ui.NewMemo(func() *collabPlanSnap {
		_ = state.changes()
		var d CollaborationData
		if ptr := readPtr(data); ptr != nil {
			d = *ptr
		}
		plan := buildCollabPlan(&state.planner, d)
		state.pruneStopHolds(plan)
		activeTotal := len(plan.Context) + plan.ActiveCount
		allTotal := activeTotal + len(plan.Completed)
		return &collabPlanSnap{
			data:        d,
			plan:        plan,
			activeTotal: activeTotal,
			allTotal:    allTotal,
		}
	})

	filterSnap := ui.NewMemo(func() *collabFilterSnap {
		base := planSnap.Get()
		q := query.Get()
		activeFilter := filterSig.Get()
		locale := i18n.ResolveLocaleIn(c)
		filtered, searching := state.planner.Filter(base.plan, q)
		syncCollabSearchDisclosures(c, state, searching, q)
		mode := 0
		showCompleted := len(filtered.Completed) > 0 && (activeFilter == CollabFilterAll || searching)
		switch {
		case base.plan.TotalRaw == 0:
			mode = 1
		case searching && len(filtered.Context) == 0 && len(filtered.Dispatched) == 0 && !showCompleted:
			mode = 2
		case !searching && len(filtered.Context) == 0 && len(filtered.Dispatched) == 0 && !showCompleted:
			mode = 3
		}
		return &collabFilterSnap{
			base:          base,
			filtered:      filtered,
			locale:        locale,
			searching:     searching,
			showCompleted: showCompleted,
			mode:          mode,
		}
	})

	listSnap := ui.NewMemo(func() *collabListSnap {
		f := filterSnap.Get()
		_ = showTagsSig.Get()
		_ = c.Direction()
		_ = sectionRev.Get()
		_ = holdReleaseRev.Get()
		if o.FitViewport {
			_ = fitRev.Get()
			_ = searchOpen.Get()
		}
		return &collabListSnap{filter: f}
	})

	bumpSection := func() {
		sectionRev.Set(sectionRev.Peek() + 1)
	}

	root := panelFrame().Ref(&state.viewportHandle).
		Style(s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas }))).
		Role(ui.RoleRegion).
		Label(propTextOrI18n(c, o.Label, "threadPanelCollabTitle"))

	if o.FitViewport {
		var lastSize ui.Size
		mount.WatchSize(root, &lastSize, func(_, _ bool) {
			fitRev.Set(fitRev.Peek() + 1)
		})
	}

	return root.Children(func() {
		renderCollabHeader(state, prefs, planSnap, filterSig, showTagsSig, searchOpen, query, o)
		ui.Show(searchOpen.Get, func() {
			renderCollabSearchStrip(state, searchOpen, query)
		})

		mount.KeyedInt(func() int { return filterSnap.Get().mode }, func(mode int) {
			switch mode {
			case 1:
				holdActive = false
				state.planner.ClearSplit()
				state.orderHold.Release()
				state.orderHold.ClearLast()
				renderEmptyPanelState(icons.Network(), i18n.Live(c, "threadPanelCollabEmpty"), nil)
				return
			case 2:
				holdActive = false
				state.planner.ClearSplit()
				state.orderHold.Release()
				renderEmptyPanelState(icons.Search(), i18n.Live(c, "threadPanelCollabNoMatches"), nil)
				return
			case 3:
				holdActive = false
				state.orderHold.Release()
				renderEmptyPanelState(icons.Network(), i18n.Live(c, "threadPanelCollabNoActive"), nil)
				return
			}

			scroll := ui.ScrollView().Key("body-scroll").TrackScroll(scrollState(&state.Scroll)).
				Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0))
			// Only a snapshot built under the pointer can have a held order.
			// Release it inside the list so moving to a header control leaves
			// its hit target in place for the following press.
			scroll.OnHover(func(over bool) {
				state.overList = over
				if !over && holdActive {
					holdActive = false
					holdReleaseRev.Set(holdReleaseRev.Peek() + 1)
				}
			})
			scroll.Children(func() {
				listArea := ui.Column().Key("list-area").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight), s.Padding(theme.SpaceTight, theme.SpaceTight, theme.SpaceControl))
				listArea.Children(func() {
					ui.DynamicOn(listSnap.Get, func(snap *collabListSnap) {
						f := snap.filter
						d := f.base.data
						filtered := f.filtered
						searching := f.searching
						showCompleted := f.showCompleted
						showTags := showTagsSig.Peek()

						hovered := !c.WindowHidden().Peek() && state.overList
						holdActive = hovered
						held := state.orderHold.Apply(hovered, filtered.CurrentID, filtered.Dispatched)
						childSessions, subagents := state.planner.SplitDispatched(held)
						cols := threadcore.ComputeCollabColumns(filtered, childSessions, subagents, showCompleted, showTags, d.Now, collabElapsedShortW, collabElapsedLongW)

						fit := o.FitViewport && !searching
						if fit {
							applyCollabViewportFit(state, filtered.Context, childSessions, subagents, showCompleted)
						} else {
							state.autoContextLimit = 0
							state.autoChildLimit = 0
							state.autoSubagentLimit = 0
						}

						if len(filtered.Context) > 0 {
							renderCollabContextSection(state, d.Members, filtered.Context, filtered.CurrentID, d.Now, f.locale, cols, fit, bumpSection, o)
						}
						if len(childSessions) > 0 {
							renderCollabChildSessionsSection(state, d.Members, childSessions, filtered.CurrentID, d.Now, f.locale, cols, searching, fit, reduced, bumpSection, o)
						}
						if len(subagents) > 0 {
							renderCollabSubagentsSection(state, d.Members, subagents, filtered.CurrentID, d.Now, f.locale, cols, fit, bumpSection, o)
						}
						if showCompleted {
							renderCollabCompletedSection(state, d.Members, filtered.Completed, filtered.CurrentID, d.Now, f.locale, cols, searching, reduced, o)
						}
					})
				})
			})
		})
	})
}

func syncCollabSearchDisclosures(c *ui.Context, state *CollaborationState, searching bool, query string) {
	if !searching {
		state.filterKey = ""
		state.filterExpanded = nil
		state.filterCompletedOpen = nil
		return
	}
	key := threadcore.EncodeCompositeKey(i18n.ResolveLocaleIn(c), threadcore.NormalizeQuery(query))
	if state.filterKey != key {
		state.filterKey = key
		state.filterExpanded = make(map[string]*bool)
		state.filterCompletedOpen = nil
	}
}

func renderCollabHeader(
	state *CollaborationState,
	prefs *CollaborationPrefs,
	planSnap ui.Reader[*collabPlanSnap],
	filterSig *ui.Signal[CollabFilter],
	showTagsSig *ui.Signal[bool],
	searchOpen *ui.Signal[bool],
	query *ui.Signal[string],
	o CollaborationOptions,
) {
	c := ui.Current()
	tokens := theme.TokensOf()
	state.filterSel = filterSig.Peek()

	options := func() []segmented.SegmentOption {
		_ = c.Locale()
		snap := planSnap.Get()
		activeLabel := panelTextIn(c, "threadPanelCollabFilterActive", nil)
		allLabel := panelTextIn(c, "threadPanelCollabFilterAll", nil)
		var activeDesc, allDesc string
		if snap.allTotal > 0 {
			activeLabel = panelTextIn(c, "threadPanelCollabFilterActiveCount", map[string]any{"count": snap.activeTotal})
			allLabel = panelTextIn(c, "threadPanelCollabFilterAllCount", map[string]any{"count": snap.allTotal})
			activeDesc = panelTextIn(c, "threadPanelCollabFilterActiveDesc", map[string]any{"count": snap.activeTotal})
			allDesc = panelTextIn(c, "threadPanelCollabFilterAllDesc", map[string]any{"count": snap.allTotal})
		}
		return []segmented.SegmentOption{
			{ID: string(CollabFilterActive), Label: activeLabel, Description: activeDesc},
			{ID: string(CollabFilterAll), Label: allLabel, Description: allDesc},
		}
	}

	ui.Row().Key("header").Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Height(collabHeaderHeight),
		s.NoShrink(true),
		s.Padding(0, theme.SpaceTight),
		s.Align(s.Center),
		s.Gap(theme.SpaceMicro),
		seamBorderColor(tokens),
		s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
	).Children(func() {
		segmented.Segmented(filterSig, options, segmented.Options{
			Label: i18n.Live(c, "threadPanelCollabFilterLabel"),
			Size:  button.Compact,
			OnChange: func(id string) {
				next := normalizeCollabFilter(CollabFilter(id))
				state.filterSel = next
				filterSig.Set(next)
				if prefs.EffectiveFilter() != next {
					prefs.Filter = next
					notifyCollabPrefsChange(o.OnPrefsChange, prefs)
				}
			},
		}).Key("filter").Style(s.AlignSelf(s.Center), s.NoShrink(true))

		ui.Box().Key("spacer").Style(s.Grow(1), s.MinWidth(0))

		if o.Actions != nil {
			ui.Row().Key("header-actions").Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
				o.Actions()
			})
		}

		bindPanelClick(button.Button(i18n.Live(c, "threadPanelCollabToggleRuntimeTags"), button.Options{
			Icon: icons.Tag,
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				IconOnly: true,
				Selected: showTagsSig.Get,
			},
		}).Key("runtime-tags-toggle"), func() {
			prefs.ShowRuntimeTags = !prefs.ShowRuntimeTags
			showTagsSig.Set(prefs.ShowRuntimeTags)
			notifyCollabPrefsChange(o.OnPrefsChange, prefs)
		})

		bindPanelClick(button.Button(func() string {
			if searchOpen.Get() {
				return panelTextIn(c, "threadPanelCollabCloseSearch", nil)
			}
			return panelTextIn(c, "threadPanelCollabSearch", nil)
		}, button.Options{
			Icon: func() *ui.SVG {
				if searchOpen.Get() {
					return icons.X()
				}
				return icons.Search()
			},
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				IconOnly: true,
				Selected: searchOpen.Get,
			},
		}).Key("search-toggle").Ref(&state.searchButton), func() {
			state.hoverScope.Close()
			nextOpen := !searchOpen.Peek()
			searchOpen.Set(nextOpen)
			if !nextOpen {
				query.Set("")
				state.filterKey = ""
				state.filterExpanded = nil
				state.filterCompletedOpen = nil
			}
		})
	})
}

func renderCollabSearchStrip(state *CollaborationState, searchOpen *ui.Signal[bool], query *ui.Signal[string]) {
	c := ui.Current()
	tokens := theme.TokensOf()
	searchLabel := i18n.Live(c, "threadPanelCollabSearch")
	ui.Row().Key("search-strip").Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.NoShrink(true),
		s.Padding(theme.SpaceMicro, theme.SpaceTight),
		s.Align(s.Center),
		seamBorderColor(tokens),
		s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
	).Children(func() {
		ed := input.SearchInput(query, input.SearchOptions{
			Label:       searchLabel,
			Placeholder: searchLabel,
			Size:        button.Compact,
		})
		ed.Key("search-input").AutoFocus().Ref(&state.searchInput).Style(s.Grow(1), s.MinWidth(0))
		onEmptySearchEscape(ed, query, func() {
			searchOpen.Set(false)
			query.Set("")
			state.filterKey = ""
			state.filterExpanded = nil
			state.filterCompletedOpen = nil
			state.searchButton.Focus()
		})
	})
}

func renderCollabSectionHeader(key, title string, count int) {
	tokens := theme.TokensOf()
	ui.Row().Key(key).Style(s.Width(s.Fill), s.MinWidth(0), s.Height(collabSectionHeaderH), s.NoShrink(true), s.Padding(0, collabRowPadX), s.Align(s.Center), s.Gap(theme.SpaceInline)).
		Children(func() {
			ui.Text(title).Style(paintutil.MutedCaption(tokens), s.FontWeight(600), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
			if count > 0 {
				ui.Text(fmt.Sprint(count)).Style(paintutil.MutedCaption(tokens), s.FontFeatures("tnum"), s.NoShrink(true))
			}
		})
}

func renderCollabContextSection(state *CollaborationState, members []CollabMember, items []threadcore.CollabEntry, currentID string, now time.Time, locale string, cols threadcore.CollabColumnMetrics, fitViewport bool, bumpSection func(), o CollaborationOptions) {
	title := panelTextFor(locale, "threadPanelCollabSectionContext", nil)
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
		tree.Label(title).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
			rows := make(sessionRows, len(shown))
			for i, item := range shown {
				m := members[item.Index]
				isCurrent := CollabRelation(item.Relation) == CollabRelationCurrent || (currentID != "" && m.ID == currentID)
				renderCollabRow(state, collabRowSpec{
					rows: &rows, index: i,
					entry:          item,
					member:         m,
					section:        collabSecContext,
					status:         ownCollabStatus(m),
					selected:       isCurrent,
					emphasizeTitle: isCurrent,
					leadingKind:    collabLeadingNone,
					now:            now,
					locale:         locale,
					cols:           cols,
				}, o)
			}
		})
		renderCollabSectionToggleRow(state, "context", locale, hidden, fitViewport && state.SectionExpanded["context"] && state.autoContextLimit > 0 && state.autoContextLimit < total, bumpSection)
	})
}

func renderCollabChildSessionsSection(state *CollaborationState, members []CollabMember, nodes []threadcore.CollabTreeNode, currentID string, now time.Time, locale string, cols threadcore.CollabColumnMetrics, searching, fitViewport bool, reduced ui.Reader[bool], bumpSection func(), o CollaborationOptions) {
	c := ui.Current()
	title := panelTextFor(locale, "threadPanelCollabSectionChildSessions", nil)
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
		tree.Label(title).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
			rtl := panelRTL(c)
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
						bumpSection()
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
						locale:         locale,
						cols:           cols,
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
								locale:            locale,
								cols:              cols,
							}, o)
						}
					})
					if group.Valid() {
						paintutil.ObserveTheme(group)
						group.Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.Gap(theme.SpaceHairline),
							s.Dynamic(func() s.Attr { return panelGroupTransition(reduced.Get()) }),
						).DrawOver(func(p *ui.Painter, r ui.Rect) {
							if r.W <= 0 || r.H <= 0 || childCount <= 0 {
								return
							}
							tok := theme.TokensPtrFor(p.Theme())
							guideColor := tok.Border.Hairline
							if tok.Mode == theme.AppearanceLight {
								guideColor = tok.Border.Subtle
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
		renderCollabSectionToggleRow(state, "child-sessions", locale, hidden, fitViewport && state.SectionExpanded["child-sessions"] && state.autoChildLimit > 0 && state.autoChildLimit < visibleTotal, bumpSection)
	})
}

func renderCollabSubagentsSection(state *CollaborationState, members []CollabMember, nodes []threadcore.CollabTreeNode, currentID string, now time.Time, locale string, cols threadcore.CollabColumnMetrics, fitViewport bool, bumpSection func(), o CollaborationOptions) {
	title := panelTextFor(locale, "threadPanelCollabSectionSubagents", nil)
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
		tree.Label(title).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
			rows := make(sessionRows, len(shown))
			for i, node := range shown {
				m := members[node.Entry.Index]
				isSelected := currentID != "" && m.ID == currentID
				renderCollabRow(state, collabRowSpec{
					rows: &rows, index: i,
					entry:          node.Entry,
					member:         m,
					section:        collabSecSubagent,
					status:         node.OwnStatus,
					selected:       isSelected,
					emphasizeTitle: isSelected,
					leadingKind:    collabLeadingNone,
					now:            now,
					locale:         locale,
					cols:           cols,
				}, o)
			}
		})
		renderCollabSectionToggleRow(state, "subagents", locale, hidden, fitViewport && state.SectionExpanded["subagents"] && state.autoSubagentLimit > 0 && state.autoSubagentLimit < total, bumpSection)
	})
}

func renderCollabSectionToggleRow(state *CollaborationState, sectionID, locale string, hidden int, showLess bool, bumpSection func()) {
	if hidden <= 0 && !showLess {
		return
	}
	tokens := theme.TokensOf()
	label := panelTextFor(locale, "threadPanelLessItems", nil)
	icon := icons.ChevronUp()
	nextExpanded := false
	if hidden > 0 {
		label = panelTextFor(locale, "threadPanelMoreItems", map[string]any{"count": hidden})
		icon = icons.ChevronDown()
		nextExpanded = true
	}
	ui.Row().Key("toggle-more-"+sectionID).Style(s.Width(s.Fill), s.MinWidth(0), s.Height(28), s.NoShrink(true), s.Align(s.Center)).Children(func() {
		bindPanelClick(button.Button(label, button.Options{
			Icon: func() *ui.SVG { return icon },
			Style: button.Style{
				Variant: button.Quiet,
				Size:    button.Compact,
			},
		}).Key("btn").Style(s.Width(s.Fill), s.Justify(s.Start), paintutil.MutedText(tokens)), func() {
			state.SectionExpanded[sectionID] = nextExpanded
			bumpSection()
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

func renderCollabCompletedSection(state *CollaborationState, members []CollabMember, items []threadcore.CollabEntry, currentID string, now time.Time, locale string, cols threadcore.CollabColumnMetrics, searching bool, reduced ui.Reader[bool], o CollaborationOptions) {
	c := ui.Current()
	tokens := theme.TokensOf()
	open := state.completedDisclosure(searching)
	headerText := panelTextFor(locale, "threadPanelCollabSectionCompleted", map[string]any{"count": len(items)})
	expanded := state.bindBool(open)
	ui.Column().Key("section-completed").Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceHairline),
		seamBorderColor(tokens),
		s.BorderWidth(theme.BorderWidthBase, 0, 0, 0),
		s.Padding(theme.SpaceMicro, 0, 0),
	).Children(func() {
		bindPanelClick(button.Button(headerText, button.Options{
			Style: button.Style{
				Variant: button.Quiet,
				Size:    button.Compact,
			},
			Content: func() {
				ui.Icon(func() *ui.SVG {
					if expanded.Get() {
						return icons.ChevronDown()
					}
					if panelRTL(c) {
						return icons.ChevronLeft()
					}
					return icons.ChevronRight()
				}).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), paintutil.MutedText(tokens), s.NoShrink(true)).AccessHidden(true)
				ui.Text(headerText).Style(paintutil.MutedCaption(tokens), s.FontWeight(600), s.FontFeatures("tnum"), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0)).AccessHidden(true)
			},
		}).Key("completed-toggle").Style(s.Width(s.Fill), s.MinWidth(0), s.Justify(s.Start), s.Padding(0, collabRowPadX)).
			Expanded(expanded), func() {
			state.hoverScope.Close()
			expanded.Set(!expanded.Peek())
		})
		ui.Show(expanded.Get, func() {
			tree := ui.Column().Key("completed-tree").Role(ui.RoleTree).FocusGroup(ui.Vertical)
			tree.Label(headerText).Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Gap(theme.SpaceHairline),
				s.Dynamic(func() s.Attr { return panelGroupTransition(reduced.Get()) }),
			).Children(func() {
				rows := make(sessionRows, len(items))
				for i, item := range items {
					m := members[item.Index]
					isSelected := currentID != "" && m.ID == currentID
					renderCollabRow(state, collabRowSpec{
						rows: &rows, index: i,
						entry:       item,
						member:      m,
						section:     collabSecCompleted,
						status:      ownCollabStatus(m),
						selected:    isSelected,
						muted:       true,
						leadingKind: collabLeadingNone,
						now:         now,
						locale:      locale,
						cols:        cols,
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
	locale            string
	cols              threadcore.CollabColumnMetrics
}

func renderCollabRow(state *CollaborationState, spec collabRowSpec, o CollaborationOptions) ui.Element {
	c := ui.Current()
	locale := spec.locale
	m := spec.member
	id := m.ID
	title := collabDisplayTitle(m)
	relationText := collabRelationTag(locale, spec.entry, spec.section, spec.mixedLayer3)
	originText := collabOriginLabel(locale, m.Origin)
	subSummary := collabSubscriptionSummary(locale, spec.entry)
	statusTone := status.SessionTone(spec.status.Tone)
	completedCheck := m.Completed && statusTone != status.SessionError
	statusText := ui.Untrack(func() string { return status.SessionStatusTextIn(c, statusTone) })
	if completedCheck {
		statusText = panelTextFor(locale, "threadPanelCollabStatusCompleted", nil)
	}
	runtimeKind := effectiveCollabRuntime(CollabRelation(spec.entry.Relation), m.Runtime)
	runtimeText := status.SessionRuntimeText(runtimeKind, "")
	elapsed := formatCollabElapsed(spec.entry, statusTone, spec.now)
	moreText := ""
	moreTip := ""
	if spec.hiddenDescendants > 0 {
		moreText = fmt.Sprintf("(+%d)", spec.hiddenDescendants)
		moreTip = panelTextFor(locale, "threadPanelCollabMoreDescendants", map[string]any{"count": spec.hiddenDescendants})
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
	row := navrow.StyleNavigationRow(base, 0, spec.selected).Style(s.Height(collabRowHeight), s.Padding(0, collabRowPadX), s.PaddingStart(startPad), s.Gap(collabRowGap)).
		Label(title).
		Description(description)
	hasID := id != ""
	if hasID && o.OnOpen != nil {
		row.Style(s.Cursor(s.CursorPointer))
	}
	if hasID {
		bindPanelClick(row, func() {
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
	titleWeight := 400
	switch {
	case spec.selected, spec.emphasizeTitle:
		titleWeight = 500
	}

	hovered := hoverOf(row)
	row.Children(func() {
		renderCollabRowLeading(state, m, spec, hovered)
		renderCollabRowTitleAndTags(m, spec, title, titleWeight, moreText, moreTip)
		renderCollabRowTrailing(row, state, spec, id, title, statusText, completedCheck, runtimeKind, elapsed, hasID, hovered, o)
	})

	hovercard.HoverCard(row, hovercard.Options{
		ID:        spec.entry.Key.ElementKey(),
		Scope:     &state.hoverScope,
		Placement: hovercard.StartStart,
		Width:     276,
		OpenDelay: hovercard.SlowOpenDelay,
		WarmDelay: hovercard.SlowWarmDelay,
	}, func() {
		renderCollabMemberHoverCard(spec, title, statusText, completedCheck, runtimeKind, subSummary, originText)
	})
	return row
}

func renderCollabRowLeading(state *CollaborationState, m CollabMember, spec collabRowSpec, hovered ui.Reader[bool]) {
	renderCollabLeadingSlot(state, spec.locale, spec.leadingKind, spec.open, spec.disclosureChanged)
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
	titleWeight int,
	moreText, moreTip string,
) {
	tokens := theme.TokensOf()
	titleColor := theme.Color(func(tok *theme.Tokens) s.Color {
		switch {
		case spec.selected:
			return tok.Selection.Text
		case spec.muted:
			return tok.Text.Secondary
		default:
			return tok.Text.Primary
		}
	})
	ui.Row().Key("title-wrap").Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
		ui.Text(title).Key("title").
			Style(paintutil.LabelSize(tokens), s.FontWeight(s.Weight(titleWeight)), s.TextColor(titleColor), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
		if CollabRelation(spec.entry.Relation) == CollabRelationParent {
			renderCollabMicroPill("parent-role", panelTextFor(spec.locale, "threadPanelCollabRelationParent", nil), "", false, nil)
		}
		if m.Worktree != "" {
			status.SessionWorktreeBadge(m.Worktree, status.SessionWorktreeOptions{}).Key("worktree")
		}
		if moreText != "" {
			renderCollabMicroPill("more", moreText, moreTip, true, nil)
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
	o CollaborationOptions,
) {
	tokens := theme.TokensOf()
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
				status.SessionRuntimeTag(func() status.SessionRuntimeKind { return runtimeKind }, status.SessionRuntimeOptions{}).Key("runtime").Style(s.MinWidth(collabRuntimeColWidth))
			} else {
				ui.Box().Key("runtime-spacer").Style(s.Width(collabRuntimeColWidth), s.NoShrink(true)).AccessHidden(true)
			}
		}
		if spec.cols.ElapsedWidth > 0 {
			ui.Row().Key("elapsed-slot").Style(s.Width(spec.cols.ElapsedWidth), s.NoShrink(true), s.Align(s.Center), s.Justify(s.End)).Children(func() {
				if elapsed != "" {
					ui.Text(elapsed).Key("elapsed").
						Style(paintutil.MutedCaption(tokens), s.FontFeatures("tnum"), s.SingleLine(true), s.NoShrink(true))
				}
			})
		}
		ui.Box().Key("status-slot").Style(s.Width(collabTailSlotWidth), s.Height(collabRowHeight), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			if completedCheck {
				ui.Box().Key("status-completed").Style(s.Width(collabTailSlotWidth), s.Height(14), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).
					Role(ui.RoleStatus).Label(statusText).Children(func() {
					ui.Icon(icons.CircleCheck()).Style(s.Width(13), s.Height(13), paintutil.MutedText(tokens)).AccessHidden(true)
				})
				return
			}
			status.SessionStatusDot(func() status.SessionTone { return status.SessionTone(spec.status.Tone) }, status.SessionStatusOptions{
				QueuePaused:      prop.Flag(spec.status.QueuePaused),
				ReservePauseSlot: true,
			}).Key("status")
		})
	})

	if !hasActions {
		return
	}

	actions := ui.Row().Key("actions").Style(
		s.Position(s.Absolute),
		s.Top(0),
		s.Bottom(0),
		s.InsetEnd(collabRowPadX),
		s.Align(s.Center),
		s.Gap(theme.SpaceHairline),
		s.Padding(0, theme.SpaceHairline),
		paintutil.ControlRadius(tokens),
		s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
			return collabRowOverlayBg(*tok, spec.selected, true, false)
		})),
		ui.LiveOpacity(func() float32 {
			if reveal() {
				return 1
			}
			return 0
		}),
	).IgnoreInput(func() bool { return !reveal() })
	var actionBtns []ui.Element
	actions.Children(func() {
		if showOpenTab {
			openLabel := panelTextFor(spec.locale, "threadPanelCollabOpenInTab", nil)
			btn := bindPanelClick(button.IconButton(openLabel+": "+title, icons.SquareArrowOutUpLeft(), button.Style{
				Variant: button.Quiet,
				Size:    button.Compact,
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
			subLabel := panelTextFor(spec.locale, "threadPanelCollabSubscribe", nil)
			subIcon := icons.Bell()
			if currentlySub {
				subLabel = panelTextFor(spec.locale, "threadPanelCollabUnsubscribe", nil)
				subIcon = icons.BellOff()
			}
			btn := bindPanelClick(button.IconButton(subLabel+": "+title, subIcon, button.Style{
				Variant: button.Quiet,
				Size:    button.Compact,
			}).Key("toggle-sub").Tooltip(subLabel), func() {
				state.hoverScope.Close()
				o.OnToggleSubscription(id, nextSub)
			})
			btn.IgnoreInput(func() bool { return !reveal() })
			actionBtns = append(actionBtns, btn)
		}
		if showStop {
			stopLabel := panelTextFor(spec.locale, "threadPanelCollabStop", nil)
			flag := state.stopHoldFlag(spec.entry.Key)
			confirmed := fieldBool(flag)
			btn := button.HoldButton(confirmed, stopLabel+": "+title, button.HoldButtonOptions{
				Icon: icons.Square,
				Style: button.Style{
					Variant:  button.Danger,
					Size:     button.Compact,
					IconOnly: true,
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

func renderCollabLeadingSlot(state *CollaborationState, locale string, kind collabLeadingKind, open *bool, changed func()) {
	c := ui.Current()
	tokens := theme.TokensOf()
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
			if panelRTL(c) {
				glyph = icons.ChevronLeft()
			}
			if *open {
				tipKey = "threadPanelCollabCollapse"
				glyph = icons.ChevronDown()
			}
			bindPanelClick(arrow.Style(s.Cursor(s.CursorPointer)).Tooltip(panelTextFor(locale, tipKey, nil)), func() {
				state.hoverScope.Close()
				*open = !*open
				changed()
			}).Children(func() {
				ui.Icon(glyph).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), paintutil.MutedText(tokens))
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

func renderCollabMicroPill(key, text, tooltip string, tabular bool, toneFn func(*theme.Tokens) theme.Tone) {
	tokens := theme.TokensOf()
	opts := tag.Options{
		Tone: func() tag.Tone { return tag.TagNeutral },
		Size: tag.TagMicro,
	}
	if toneFn != nil {
		opts.Color = func() s.Color {
			tok := tokens.Get()
			tone := toneFn(tok)
			if tone != tok.Status.Neutral && tone.Mark.A != 0 {
				return tone.Mark
			}
			return s.Color{}
		}
	}
	pill := tag.Tag(text, opts).Key(key).Style(s.MinHeight(collabMicroPillHeight), s.Padding(0, theme.SpaceMicro), paintutil.ControlRadius(tokens))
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

func collabRelationLabel(locale string, rel CollabRelation) string {
	switch rel {
	case CollabRelationParent:
		return panelTextFor(locale, "threadPanelCollabRelationParent", nil)
	case CollabRelationCurrent:
		return panelTextFor(locale, "threadPanelCollabRelationCurrent", nil)
	case CollabRelationSibling:
		return panelTextFor(locale, "threadPanelCollabRelationSibling", nil)
	case CollabRelationChildSession:
		return panelTextFor(locale, "threadPanelCollabRelationChildSession", nil)
	case CollabRelationSubagent:
		return panelTextFor(locale, "threadPanelCollabRelationSubagent", nil)
	default:
		return ""
	}
}

// collabRelationTag returns a localized relation label for row accessibility
// descriptions where the section heading does not already imply the row's kind.
func collabRelationTag(locale string, entry threadcore.CollabEntry, section collabRowSection, mixedLayer3 bool) string {
	switch section {
	case collabSecContext:
		return collabRelationLabel(locale, CollabRelation(entry.Relation))
	case collabSecChildLayer3:
		if !mixedLayer3 {
			return ""
		}
		return collabRelationLabel(locale, CollabRelation(entry.Relation))
	case collabSecCompleted:
		return collabRelationLabel(locale, CollabRelation(entry.Relation))
	}
	return ""
}

func collabOriginLabel(locale string, origin CollabOrigin) string {
	switch origin {
	case CollabOriginFork:
		return panelTextFor(locale, "threadPanelCollabOriginFork", nil)
	case CollabOriginCrossModelFork:
		return panelTextFor(locale, "threadPanelCollabOriginCrossModelFork", nil)
	default:
		return ""
	}
}

func collabDeliveryModeLabel(locale string, mode CollabDeliveryMode) string {
	if mode == CollabDeliveryImmediate {
		return panelTextFor(locale, "threadPanelCollabDeliveryImmediate", nil)
	}
	return panelTextFor(locale, "threadPanelCollabDeliveryQueued", nil)
}

func formatCollabSubscriptionSummary(locale string, rel CollabRelation, sub CollabSubscription, delivery CollabDeliveryMode, allowUnclassified bool) string {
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
		return panelTextFor(locale, "threadPanelCollabSubSubscribed", nil) + " · " + collabDeliveryModeLabel(locale, mode)
	}
	return panelTextFor(locale, "threadPanelCollabSubUnwatched", nil)
}

func collabSubscriptionSummary(locale string, entry threadcore.CollabEntry) string {
	return formatCollabSubscriptionSummary(locale, CollabRelation(entry.Relation), CollabSubscription(entry.Subscription), CollabDeliveryMode(entry.Meta.DeliveryMode), false)
}

func buildCollabDescription(statusText, relation, origin, sub, runtimeText, worktree, elapsed, moreText string) string {
	return threadcore.JoinMiddleDot(statusText, relation, origin, sub, runtimeText, worktree, elapsed, moreText)
}
