package threadpanel

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/segmented"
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
	query         string
	base          *collabPlanSnap
	filtered      threadcore.CollabPlan
	locale        string
	searching     bool
	showCompleted bool
	mode          int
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
// session.StatusDot with ReservePauseSlot otherwise). Filter segment
// counts equal the exact item totals summed across the active sections
// (Context + Child Sessions + Subagents) and across all sections including
// Completed.
//
// Secondary details—role, binary session.CollabSubscription and
// session.CollabDeliveryMode (Immediate vs Queued), spawn session.CollabOrigin
// (Fork / Relay), runtime kind,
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
	reduced := motion.Reduced()
	state.ensureDefaults()
	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}

	mount.Bind(state, func(st *CollaborationState) {
		st.overList = false
		st.viewportHandle, st.searchInput, st.searchButton = ui.Element{}, ui.Element{}, ui.Element{}
		st.Reset()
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

	normalizedQuery := ui.NewMemo(func() string { return threadcore.NormalizeQuery(query.Get()) })
	filterSnap := ui.NewMemo(func() *collabFilterSnap {
		base := planSnap.Get()
		q := normalizedQuery.Get()
		activeFilter := filterSig.Get()
		locale := i18n.ResolveLocaleIn(c)
		filtered, searching := state.planner.Filter(base.plan, q)
		syncCollabSearchDisclosures(locale, state, searching, q)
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
			query:         q,
			filtered:      filtered,
			locale:        locale,
			searching:     searching,
			showCompleted: showCompleted,
			mode:          mode,
		}
	})

	bumpSection := func() {
		sectionRev.Set(sectionRev.Peek() + 1)
	}

	root := panelFrame().Ref(&state.viewportHandle).
		Style(s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas }))).
		Role(ui.RoleRegion).
		Label(propTextOrI18n(c, o.Label, "threadPanelCollabTitle"))

	gate := overlay.TrackAvailability(root, nil, nil)
	readers.WatchBool(func() bool { return gate.Get().Hidden }, func(hidden, _ bool) {
		if hidden && holdActive {
			holdActive = false
			holdReleaseRev.Set(holdReleaseRev.Peek() + 1)
		}
	})

	if o.FitViewport {
		var lastSize ui.Size
		mount.WatchSize(root, &lastSize, func(_, heightChanged bool) {
			if !heightChanged {
				return
			}
			fitRev.Set(fitRev.Peek() + 1)
		})
	}

	return root.Children(func() {
		renderCollabHeader(state, prefs, planSnap, filterSig, showTagsSig, searchOpen, query, o)
		ui.Show(searchOpen.Get, func() {
			renderCollabSearchStrip(state, searchOpen, query)
		})

		mount.KeyedInt(func() int { return filterSnap.Get().mode }, func(mode int) {
			if mode != 0 {
				holdActive = false
				state.clearAutoLimits()
				state.planner.ClearSplit()
				state.orderHold.Release()
			}
			switch mode {
			case 1:
				state.orderHold.ClearLast()
				renderEmptyPanelState(icons.Network(), i18n.Live(c, "threadPanelCollabEmpty"), nil)
				return
			case 2:
				renderEmptyPanelState(icons.Search(), i18n.Live(c, "threadPanelCollabNoMatches"), nil)
				return
			case 3:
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
					liveMemo := ui.NewMemoFunc(func() *collabListLive {
						f := filterSnap.Get()
						showTags := showTagsSig.Get()
						_ = sectionRev.Get()
						_ = holdReleaseRev.Get()
						if o.FitViewport {
							_ = fitRev.Get()
							_ = searchOpen.Get()
						}
						if f.mode != 0 {
							return &collabListLive{locale: f.locale}
						}
						holdActive = state.overList && !gate.Peek().Hidden
						return buildCollabListLive(state, f, showTags, holdActive, o)
					}, nil)

					structMemo := ui.NewMemoFunc(func() *collabListStruct {
						lv := liveMemo.Get()
						return &collabListStruct{
							resetGeneration:  state.resetGeneration,
							locale:           lv.locale,
							currentID:        lv.currentID,
							searching:        lv.searching,
							searchFilterKey:  lv.searchFilterKey,
							showCompleted:    lv.showCompleted,
							completedOpen:    lv.completedOpen,
							fit:              lv.fit,
							contextHidden:    lv.contextHidden,
							contextShowLess:  lv.contextShowLess,
							childHidden:      lv.childHidden,
							childShowLess:    lv.childShowLess,
							subagentHidden:   lv.subagentHidden,
							subagentShowLess: lv.subagentShowLess,
							contextRows:      lv.contextRows,
							childGroups:      lv.childGroups,
							subagentRows:     lv.subagentRows,
						}
					}, sameCollabListStruct)

					focusReg := newCollabFocusRegistry(state)
					mount.Keyed(structMemo.Get, func(st *collabListStruct) {
						focusReg.syncSession(st.resetGeneration, st.currentID)
						if len(st.contextRows) > 0 {
							renderCollabContextSection(state, st, liveMemo, focusReg, bumpSection, o)
						}
						if len(st.childGroups) > 0 {
							renderCollabChildSessionsSection(state, st, liveMemo, focusReg, reduced, bumpSection, o)
						}
						if len(st.subagentRows) > 0 {
							renderCollabSubagentsSection(state, st, liveMemo, focusReg, bumpSection, o)
						}
						if st.showCompleted {
							renderCollabCompletedSection(state, st, liveMemo, focusReg, reduced, bumpSection, o)
						}
					})
				})
			})
		})
	})
}

func syncCollabSearchDisclosures(locale string, state *CollaborationState, searching bool, query string) {
	if !searching {
		state.clearSearchDisclosures()
		return
	}
	key := threadcore.EncodeCompositeKey(locale, query)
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
			state.hoverScope.Dismiss()
			nextOpen := !searchOpen.Peek()
			searchOpen.Set(nextOpen)
			if !nextOpen {
				query.Set("")
				state.clearSearchDisclosures()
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
			state.clearSearchDisclosures()
			state.searchButton.Focus()
		})
	})
}

func renderCollabSectionHeader(key, title string, count func() int) {
	tokens := theme.TokensOf()
	hasCount := ui.NewMemo(func() bool { return count() > 0 })
	ui.Row().Key(key).Style(s.Width(s.Fill), s.MinWidth(0), s.Height(collabSectionHeaderH), s.NoShrink(true), s.Padding(0, collabRowPadX), s.Align(s.Center), s.Gap(theme.SpaceInline)).
		Children(func() {
			ui.Text(title).Style(paintutil.MutedCaption(tokens), s.FontWeight(600), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
			ui.Show(hasCount.Get, func() {
				ui.Text(func() string { return fmt.Sprint(count()) }).Style(paintutil.MutedCaption(tokens), s.FontFeatures("tnum"), s.NoShrink(true))
			})
		})
}

func renderCollabContextSection(state *CollaborationState, st *collabListStruct, liveMemo *ui.Memo[*collabListLive], focusReg *collabFocusRegistry, bumpSection func(), o CollaborationOptions) {
	title := panelTextFor(st.locale, "threadPanelCollabSectionContext", nil)
	ui.Column().Key("section-context").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
		renderCollabSectionHeader("context-header", title, func() int { return liveMemo.Get().contextTotal })
		tree := ui.Column().Key("context-tree").Role(ui.RoleTree).FocusGroup(ui.Vertical)
		tree.Label(title).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
			rows := make(sessionRows, len(st.contextRows))
			for i, rk := range st.contextRows {
				readLive, peekLive := bindCollabRowLive(liveMemo, collabRowLookupKey{section: collabSecContext, key: rk.key})
				renderCollabRow(state, collabRowMountSpec{
					rows:      &rows,
					index:     i,
					section:   collabSecContext,
					structKey: rk,
					locale:    st.locale,
					readLive:  readLive,
					peekLive:  peekLive,
					focusReg:  focusReg,
				}, o)
			}
		})
		renderCollabSectionToggleRow(state, "context", st.locale, st.contextHidden, st.contextShowLess, bumpSection)
	})
}

// Keep the disclosure and its siblings mounted while its child rows enter or exit.
func mountCollabRows(read func() []collabRowStructKey, render func([]collabRowStructKey)) {
	var keys []collabRowStructKey
	var version uint64
	mount.Keyed(func() uint64 {
		next := read()
		if !slices.Equal(keys, next) {
			keys = next
			version++
		}
		return version
	}, func(uint64) {
		if len(keys) > 0 {
			render(keys)
		}
	})
}

func renderCollabChildSessionsSection(state *CollaborationState, st *collabListStruct, liveMemo *ui.Memo[*collabListLive], focusReg *collabFocusRegistry, reduced ui.Reader[bool], bumpSection func(), o CollaborationOptions) {
	title := panelTextFor(st.locale, "threadPanelCollabSectionChildSessions", nil)
	ui.Column().Key("section-child-sessions").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
		renderCollabSectionHeader("child-sessions-header", title, func() int { return liveMemo.Get().childTotal })
		treeKey := "child-sessions-tree"
		if st.searching {
			treeKey = "child-sessions-tree-search"
		}
		tree := ui.Column().Key(treeKey).Role(ui.RoleTree).FocusGroup(ui.Vertical)
		tree.Label(title).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
			rtl := mount.WatchRTL(ui.Current(), tree)
			var rows sessionRows
			for groupIndex, group := range st.childGroups {
				open := group.open
				index := rows.reserve(1 + group.slots)
				var expanded *ui.Signal[bool]
				if open != nil {
					expanded = ui.NewSignal(*open)
					readers.WatchUint64(func() uint64 { return state.changes() }, func(_, _ uint64) {
						if expanded.Peek() != *open {
							expanded.Set(*open)
						}
					})
				}
				changed := func() {
					if open != nil {
						expanded.Set(*open)
					}
					bumpSection()
				}
				readParent, peekParent := bindCollabRowLive(liveMemo, collabRowLookupKey{section: collabSecChildSession, key: group.parent.key})
				renderCollabRow(state, collabRowMountSpec{
					rows:              &rows,
					index:             index,
					section:           collabSecChildSession,
					structKey:         group.parent,
					rtl:               rtl,
					open:              open,
					expanded:          expanded,
					disclosureChanged: changed,
					locale:            st.locale,
					readLive:          readParent,
					peekLive:          peekParent,
					focusReg:          focusReg,
				}, o)

				if open == nil {
					continue
				}
				mountCollabRows(func() []collabRowStructKey {
					groups := liveMemo.Get().childGroups
					if groupIndex >= len(groups) || groups[groupIndex].parent != group.parent || groups[groupIndex].slots != group.slots {
						return nil
					}
					return groups[groupIndex].children
				}, func(kids []collabRowStructKey) {
					childCount := len(kids)
					groupCol := ui.Column().Children(func() {
						for i, ck := range kids {
							readChild, peekChild := bindCollabRowLive(liveMemo, collabRowLookupKey{section: collabSecChildLayer3, key: ck.key})
							renderCollabRow(state, collabRowMountSpec{
								rows:      &rows,
								index:     index + 1 + i,
								section:   collabSecChildLayer3,
								structKey: ck,
								locale:    st.locale,
								readLive:  readChild,
								peekLive:  peekChild,
								focusReg:  focusReg,
							}, o)
						}
					})
					if groupCol.Valid() {
						groupTokens := paintutil.ObserveTheme(groupCol)
						paintutil.RepaintOn(func() any { return rtl.Get() }, groupCol)
						paintutil.Bind(func() uint64 { return paintutil.TokenStamp(groupTokens.Get()) }, groupCol)
						groupCol.Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.Gap(theme.SpaceHairline),
							s.Dynamic(func() s.Attr { return panelGroupTransition(reduced.Get()) }),
						).DrawOver(func(p *ui.Painter, r ui.Rect) {
							if r.W <= 0 || r.H <= 0 || childCount <= 0 {
								return
							}
							tok := paintutil.PainterTokens(p.Theme(), groupTokens.Peek())
							guideColor := paintutil.PainterColor(p, tok, tok.Border.Separator)
							x := r.X + collabTreeGuideOffset - theme.BorderWidthBase/2
							if rtl.Peek() {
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
								if rtl.Peek() {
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
		renderCollabSectionToggleRow(state, "child-sessions", st.locale, st.childHidden, st.childShowLess, bumpSection)
	})
}

func renderCollabSubagentsSection(state *CollaborationState, st *collabListStruct, liveMemo *ui.Memo[*collabListLive], focusReg *collabFocusRegistry, bumpSection func(), o CollaborationOptions) {
	title := panelTextFor(st.locale, "threadPanelCollabSectionSubagents", nil)
	ui.Column().Key("section-subagents").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
		renderCollabSectionHeader("subagents-header", title, func() int { return liveMemo.Get().subagentTotal })
		tree := ui.Column().Key("subagents-tree").Role(ui.RoleTree).FocusGroup(ui.Vertical)
		tree.Label(title).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
			rows := make(sessionRows, len(st.subagentRows))
			for i, rk := range st.subagentRows {
				readLive, peekLive := bindCollabRowLive(liveMemo, collabRowLookupKey{section: collabSecSubagent, key: rk.key})
				renderCollabRow(state, collabRowMountSpec{
					rows:      &rows,
					index:     i,
					section:   collabSecSubagent,
					structKey: rk,
					locale:    st.locale,
					readLive:  readLive,
					peekLive:  peekLive,
					focusReg:  focusReg,
				}, o)
			}
		})
		renderCollabSectionToggleRow(state, "subagents", st.locale, st.subagentHidden, st.subagentShowLess, bumpSection)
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
			state.ensureDefaults()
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

func renderCollabCompletedSection(state *CollaborationState, st *collabListStruct, liveMemo *ui.Memo[*collabListLive], focusReg *collabFocusRegistry, reduced ui.Reader[bool], bumpSection func(), o CollaborationOptions) {
	tokens := theme.TokensOf()
	open := st.completedOpen
	if open == nil {
		open = state.completedDisclosure(st.searching)
	}
	headerText := func() string {
		return panelTextFor(st.locale, "threadPanelCollabSectionCompleted", map[string]any{"count": liveMemo.Get().completedTotal})
	}
	expanded := state.bindBool(open, bumpSection)
	section := ui.Column().Key("section-completed").Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceHairline),
		seamBorderColor(tokens),
		s.BorderWidth(theme.BorderWidthBase, 0, 0, 0),
		s.Padding(theme.SpaceMicro, 0, 0),
	)
	section.Children(func() {
		rtl := mount.WatchRTL(ui.Current(), section)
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
					if rtl.Get() {
						return icons.ChevronLeft()
					}
					return icons.ChevronRight()
				}).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), paintutil.MutedText(tokens), s.NoShrink(true)).AccessHidden(true)
				ui.Text(headerText).Style(paintutil.MutedCaption(tokens), s.FontWeight(600), s.FontFeatures("tnum"), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0)).AccessHidden(true)
			},
		}).Key("completed-toggle").Style(s.Width(s.Fill), s.MinWidth(0), s.Justify(s.Start), s.Padding(0, collabRowPadX)).
			Expanded(expanded), func() {
			state.hoverScope.Dismiss()
			expanded.Set(!expanded.Peek())
		})
		mountCollabRows(func() []collabRowStructKey { return liveMemo.Get().completedRows }, func(keys []collabRowStructKey) {
			tree := ui.Column().Key("completed-tree").Role(ui.RoleTree).FocusGroup(ui.Vertical)
			tree.Label(headerText).Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Gap(theme.SpaceHairline),
				s.Dynamic(func() s.Attr { return panelGroupTransition(reduced.Get()) }),
			).Children(func() {
				rows := make(sessionRows, len(keys))
				for i, rk := range keys {
					readLive, peekLive := bindCollabRowLive(liveMemo, collabRowLookupKey{section: collabSecCompleted, key: rk.key})
					renderCollabRow(state, collabRowMountSpec{
						rows:      &rows,
						index:     i,
						section:   collabSecCompleted,
						structKey: rk,
						locale:    st.locale,
						readLive:  readLive,
						peekLive:  peekLive,
						focusReg:  focusReg,
					}, o)
				}
			})
		})
	})
}
