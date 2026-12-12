package list

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options separates inspection selection, activation and local expansion.
// SelectedID is caller-controlled. Native row clicks and keyboard navigation
// request OnSelect; title clicks, Enter and native double-click submission
// request OnActivate. In Timeline mode, clicking a row title also requests
// OnSelect so the clicked timeline entry shows selection state. Merely focusing
// a list never activates an object.
// An absent SelectedID renders no selection without rewriting caller data.
// Limit <= 0 shows all supplied items; a positive Limit shows a finite window
// while Expanded is false. Empty MoreLabel and LessLabel use localized hidden
// counts and collapse text; nonempty labels are displayed verbatim. The
// independent expansion button counts only supplied items. The window is not
// a loading, pagination or virtualization API.
type Options struct {
	Label            string
	LabelFunc        func() string
	SelectedID       string
	SelectedIDFunc   func() string
	EmptyMessage     string
	EmptyMessageFunc func() string
	Disabled         bool
	DisabledFunc     func() bool
	Timeline         bool
	TimelineFunc     func() bool
	// Bordered frames standalone lists in a quiet container; ignored when Flush is true.
	Bordered     bool
	BorderedFunc func() bool
	// Flush leaves row and expansion-control horizontal insets to the host.
	Flush     bool
	FlushFunc func() bool
	// RevealActions reveals reserved action slots on row hover or keyboard focus.
	// Focus inside an action keeps it visible independently of the pointer.
	RevealActions    bool
	Limit            int
	LimitFunc        func() int
	Expanded         bool
	ExpandedFunc     func() bool
	MoreLabel        string
	MoreLabelFunc    func() string
	LessLabel        string
	LessLabelFunc    func() string
	TrailingWidth    float32
	ActionsWidth     float32
	OnSelect         func(string)
	OnActivate       func(string)
	OnExpandedChange func(bool)
}

type listStore struct {
	items    []Item
	ids      []string
	count    int
	index    map[string]int
	movedIDs map[string]struct{}
}

func (st *listStore) set(items []Item, count int) {
	if count == 0 {
		st.items = nil
		st.ids = nil
		st.count = 0
		st.index = nil
		st.movedIDs = nil
		return
	}
	prevIDs := st.ids
	st.items = items
	st.count = count
	st.index = nil
	ids := make([]string, count)
	for i := range count {
		ids[i] = items[i].ID
	}
	st.ids = ids
	if len(prevIDs) > 0 && count <= 512 && len(prevIDs) <= 512 {
		var moved map[string]struct{}
		for i, id := range ids {
			if i < len(prevIDs) && prevIDs[i] == id {
				continue
			}
			for j, oldID := range prevIDs {
				if oldID == id && j != i {
					if moved == nil {
						moved = make(map[string]struct{}, 4)
					}
					moved[id] = struct{}{}
					break
				}
			}
		}
		st.movedIDs = moved
	} else {
		st.movedIDs = nil
	}
}

func (st *listStore) wasMoved(id string) bool {
	if st == nil || len(st.movedIDs) == 0 {
		return false
	}
	_, ok := st.movedIDs[id]
	return ok
}

func (st *listStore) lookup(id string, hint int) (Item, bool) {
	if hint >= 0 && hint < st.count && hint < len(st.items) && st.items[hint].ID == id {
		return st.items[hint], true
	}
	return st.find(id)
}

func (st *listStore) find(id string) (Item, bool) {
	if st.count == 0 || len(st.items) == 0 {
		return Item{}, false
	}
	if st.count <= 32 {
		for i := range st.count {
			if st.items[i].ID == id {
				return st.items[i], true
			}
		}
		return Item{}, false
	}
	if st.index == nil {
		st.index = make(map[string]int, st.count)
		for i := range st.count {
			st.index[st.items[i].ID] = i
		}
	}
	if idx, ok := st.index[id]; ok && idx < len(st.items) {
		return st.items[idx], true
	}
	return Item{}, false
}

func (st *listStore) indexInAll(id string) int {
	if id == "" || len(st.items) == 0 {
		return -1
	}
	for i := range st.items {
		if st.items[i].ID == id {
			return i
		}
	}
	return -1
}

func normalizeItemsSource[V ui.ListValue[Item]](items V) func() []Item {
	switch x := any(items).(type) {
	case []Item:
		return func() []Item { return x }
	case func() []Item:
		if x == nil {
			return func() []Item { return nil }
		}
		return x
	case *ui.Signal[[]Item]:
		if x == nil {
			return func() []Item { return nil }
		}
		return x.Get
	case *ui.Memo[[]Item]:
		if x == nil {
			return func() []Item { return nil }
		}
		return x.Get
	case *ui.Async[[]Item]:
		if x == nil {
			return func() []Item { return nil }
		}
		return x.Get
	default:
		return func() []Item { return nil }
	}
}

// List composes compact rows in a native MyGo List with stable original keys.
// Supply a retained State for each instance. List panics if state is nil.
// The default height fits the visible rows; set Height on the returned element
// for a bounded scrolling viewport.
func List[V ui.ListValue[Item]](state *State, items V, o Options) ui.Element {
	if state == nil {
		panic("list: List requires a non-nil *State")
	}
	state.ensureSignals()
	return mountList(ui.Current(), state, normalizeItemsSource(items), o)
}

func mountList(c *ui.Context, state *State, readItems func() []Item, o Options) ui.Element {
	winHidden := c.WindowHidden()
	tokReader := theme.TokensOf()

	readLabel := func() string {
		if o.LabelFunc != nil {
			return o.LabelFunc()
		}
		return o.Label
	}
	readSelectedID := func() string {
		if o.SelectedIDFunc != nil {
			return o.SelectedIDFunc()
		}
		return o.SelectedID
	}
	readEmptyMessage := func() string {
		if o.EmptyMessageFunc != nil {
			return o.EmptyMessageFunc()
		}
		return o.EmptyMessage
	}
	readOptDisabled := func() bool {
		if o.DisabledFunc != nil {
			return o.DisabledFunc()
		}
		return o.Disabled
	}
	readTimeline := func() bool {
		if o.TimelineFunc != nil {
			return o.TimelineFunc()
		}
		return o.Timeline
	}
	readBordered := func() bool {
		if o.BorderedFunc != nil {
			return o.BorderedFunc()
		}
		return o.Bordered
	}
	readFlush := func() bool {
		if o.FlushFunc != nil {
			return o.FlushFunc()
		}
		return o.Flush
	}
	readLimit := func() int {
		if o.LimitFunc != nil {
			return o.LimitFunc()
		}
		return o.Limit
	}
	readExpanded := func() bool {
		if o.ExpandedFunc != nil {
			return o.ExpandedFunc()
		}
		return o.Expanded
	}
	readMoreLabel := func() string {
		if o.MoreLabelFunc != nil {
			return o.MoreLabelFunc()
		}
		return o.MoreLabel
	}
	readLessLabel := func() string {
		if o.LessLabelFunc != nil {
			return o.LessLabelFunc()
		}
		return o.LessLabel
	}

	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	probe := attachScopeProbe(c, root, tokReader)
	// Row bindings must see re-enablement before the first key is sent.
	var sentinel ui.Element
	root.Children(func() {
		sentinel = ui.Box().Style(s.Position(s.Absolute), s.Size(0),
			s.Disabled(s.Width(1), s.Pose(s.Transform{SkewX: 45, SkewY: 45}))).
			PassThrough(true).IgnoreInput(true).AccessHidden(true)
	})
	disabledSize := sentinel.Size()
	const focusScrollMargin = float32(1e9)
	rootInFocusView := root.InView(ui.InViewOptions{Margin: s.Pad(focusScrollMargin)})

	activeTok := ui.NewMemo(func() *theme.Tokens {
		base := tokReader.Get()
		if ov := probe.overrideTheme.Get(); ov != nil {
			return theme.TokensPtrFor(ov)
		}
		return base
	})
	isUnavailable := func() bool {
		return readOptDisabled() || disabledSize.Get().Width > 0 || winHidden.Get()
	}

	store := &listStore{}
	alive := true
	var rejectRelease bool
	canActivate := func() bool {
		if !alive || rejectRelease || !sentinel.Valid() || winHidden.Peek() || ui.Untrack(readOptDisabled) {
			return false
		}
		_, _, ok := sentinel.WindowToLocal(0, 0)
		return ok
	}
	ui.OnCleanup(func() {
		alive = false
		store.set(nil, 0)
		state.listSlot.Release()
	})

	type outerWindow struct {
		active bool
		start  int
		end    int
	}
	const outerWindowThreshold = 2048

	visibleIDs := ui.NewSignalFunc([]string(nil), nil).OwnedWrite()
	outerWinSig := ui.NewSignal(outerWindow{}).OwnedWrite()
	outerStartSig := ui.NewSignal(0).OwnedWrite()
	countSig := ui.NewSignal(0).OwnedWrite()
	totalSig := ui.NewSignal(0).OwnedWrite()
	leadingSig := ui.NewSignal(false).OwnedWrite()
	itemsRevSig := ui.NewSignal(uint64(0)).OwnedWrite()
	revealAnchorSig := ui.NewSignal(-1).OwnedWrite()

	syncNativeWindow := func() {
		count := store.count
		if count == 0 {
			if outerWinSig.Peek().active {
				outerWinSig.Set(outerWindow{})
			}
			if outerStartSig.Peek() != 0 {
				outerStartSig.Set(0)
			}
			if visibleIDs.Peek() != nil {
				visibleIDs.Set(nil)
			}
			return
		}
		ow := outerWinSig.Peek()
		if ow.active && count > outerWindowThreshold {
			start := max(0, min(ow.start, count-1))
			end := max(start+1, min(ow.end, count))
			if start != ow.start || end != ow.end {
				ow.start, ow.end = start, end
				outerWinSig.Set(ow)
			}
			if outerStartSig.Peek() != start {
				outerStartSig.Set(start)
			}
			visibleIDs.Set(store.ids[start:end])
			return
		}
		if ow.active {
			outerWinSig.Set(outerWindow{})
		}
		if outerStartSig.Peek() != 0 {
			outerStartSig.Set(0)
		}
		visibleIDs.Set(store.ids)
	}

	syncItems := func(all []Item, limit int, expanded, timeline bool) {
		total := len(all)
		count := total
		if limit > 0 && !expanded {
			count = min(count, limit)
		}
		canExpand := limit > 0 && total > limit
		leading := timeline || canExpand
		if !leading {
			for i := range all {
				if all[i].Icon != nil || all[i].Leading != nil {
					leading = true
					break
				}
			}
		}
		store.set(all, count)
		syncNativeWindow()
		if countSig.Peek() != count {
			countSig.Set(count)
		}
		if totalSig.Peek() != total {
			totalSig.Set(total)
		}
		if leadingSig.Peek() != leading {
			leadingSig.Set(leading)
		}
		itemsRevSig.Set(itemsRevSig.Peek() + 1)
	}

	// Seed initial items synchronously via ui.Untrack so Frame 1 mounts populated
	// rows with zero flash and zero Untracked reads.
	ui.Untrack(func() struct{} {
		syncItems(readItems(), readLimit(), readExpanded(), readTimeline())
		return struct{}{}
	})

	// Track items/window inputs via a revision counter so Watch never retains an
	// old []Item slice in its previous value and never writes signals inside compute.
	var (
		pendingItems []Item
		pendingLim   int
		pendingExp   bool
		pendingTL    bool
		itemsGen     uint64
	)
	ui.Watch(func() uint64 {
		_ = winHidden.Get()
		pendingItems = readItems()
		pendingLim = readLimit()
		pendingExp = readExpanded()
		pendingTL = readTimeline()
		itemsGen++
		return itemsGen
	}, func(_, _ uint64) {
		all := pendingItems
		pendingItems = nil
		if !alive {
			return
		}
		syncItems(all, pendingLim, pendingExp, pendingTL)
	})

	initSel := ui.Untrack(readSelectedID)
	selSig := ui.NewSignal(initSel).OwnedWrite()
	hostKnownSel := initSel
	selWatchMounted := false

	ui.Watch(func() string {
		_ = itemsRevSig.Get()
		return readSelectedID()
	}, func(next, _ string) {
		if !alive {
			return
		}
		hostKnownSel = next
		if selSig.Peek() != next {
			selSig.Set(next)
		}
	})

	ui.Watch(selSig.Get, func(next, _ string) {
		if !selWatchMounted {
			selWatchMounted = true
			return
		}
		if !alive || next == hostKnownSel {
			return
		}
		if next != "" && o.OnSelect != nil && canActivate() {
			o.OnSelect(next)
		}
		hostSel := ui.Untrack(readSelectedID)
		hostKnownSel = hostSel
		if selSig.Peek() != hostSel {
			selSig.Set(hostSel)
		}
	})

	var activeNative *ui.ListElement[string, string]
	var nativeInView ui.Reader[bool]
	var nativeSize ui.Reader[ui.Size]
	var outerScrolled bool
	var outerVisFirst, outerVisLast int

	shared := &rowSharedEnv{
		tok:      activeTok,
		hostDis:  isUnavailable,
		rtl:      probe.rtlSig,
		slotRev:  itemsRevSig.Get,
		rowMoved: store.wasMoved,
	}

	canExpandFn := func() bool {
		lim := readLimit()
		return lim > 0 && totalSig.Get() > lim
	}

	root.Children(func() {
		frame := ui.Column().
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Grow(1),
				s.MinHeight(0),
				s.Dynamic(func() s.Attr {
					if readBordered() && !readFlush() {
						return s.Of(activeTok.Get().PanelStyle(), s.Padding(4))
					}
					return s.Of(s.BorderWidth(0), s.Padding(0), s.Background(s.Transparent))
				}),
			).
			Disabled(func() bool { return readOptDisabled() || winHidden.Get() })

		// Capture transfers can deliver a primary release to another row.
		var secondaryPress bool
		frame.ObserveInput(func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputPointerDown:
				secondaryPress = ev.Button != 0
				rejectRelease = false
			case ui.InputPointerUp:
				rejectRelease = secondaryPress && ev.Button == 0
				secondaryPress = false
				if rejectRelease {
					c.Post(func() { rejectRelease = false })
				}
			case ui.InputKeyDown:
				rejectRelease = false
			}
		})
		frame.Children(func() {
			ui.Show(func() bool { return countSig.Get() == 0 }, func() {
				ui.Text(readEmptyMessage).
					Style(
						s.Dynamic(func() s.Attr {
							tok := activeTok.Get()
							padX := float32(6)
							if readFlush() {
								padX = 0
							}
							return s.Of(
								s.FontSize(tok.Typography.Caption),
								s.TextColor(tok.Text.Muted),
								s.Padding(8, padX),
							)
						}),
					).
					Role(ui.RoleStatus)
			})

			ui.Show(func() bool { return countSig.Get() > 0 }, func() {
				var native *ui.ListElement[string, string]
				listHost := ui.Box().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.MinHeight(0),
					s.Grow(1),
					s.Dynamic(func() s.Attr {
						return s.Height(float32(countSig.Get()) * rowHeight)
					}),
				)

				listHost.Children(func() {
					// Passive clip observer detects unbounded embedding inside an outer
					// ScrollView and maintains a sliding row window when item counts
					// exceed native MadeWhileShown's per-pass scan ceiling.
					clipProbe := ui.Box().
						Style(s.Position(s.Absolute), s.Insets(0), s.MinWidth(1), s.MinHeight(1)).
						PassThrough(true).
						IgnoreInput(true).
						AccessHidden(true).
						DimDisabled(false)
					clipProbe.Draw(func(pr *ui.Painter, r ui.Rect) {
						if !alive {
							return
						}
						count := store.count
						if count <= 0 || r.H <= 0 {
							outerScrolled = false
							return
						}
						totalH := float32(count) * rowHeight
						vis := pr.Visible()
						isOuter := r.H >= totalH-1 && vis.H > 0 && vis.H < r.H-rowHeight
						outerScrolled = isOuter
						if !isOuter {
							outerVisFirst, outerVisLast = 0, count
							if outerWinSig.Peek().active {
								c.Post(func() {
									if alive && outerWinSig.Peek().active {
										outerWinSig.Set(outerWindow{})
										syncNativeWindow()
									}
								})
							}
							return
						}
						visTop := max(float32(0), vis.Y-r.Y)
						visBot := max(visTop, vis.Y+vis.H-r.Y)
						firstVis := max(0, min(count-1, int(visTop/rowHeight)))
						lastVis := max(firstVis+1, min(count, int((visBot+rowHeight-1)/rowHeight)+1))
						outerVisFirst, outerVisLast = firstVis, lastVis
						if count <= outerWindowThreshold {
							return
						}
						visRows := max(1, lastVis-firstVis)
						pad := max(32, visRows*2)
						cur := outerWinSig.Peek()
						needShift := !cur.active ||
							(firstVis < cur.start+pad/4 && cur.start > 0) ||
							(lastVis > cur.end-pad/4 && cur.end < count)
						if needShift {
							nextStart := max(0, firstVis-pad)
							nextEnd := min(count, lastVis+pad)
							nextWin := outerWindow{active: true, start: nextStart, end: nextEnd}
							if nextWin != cur {
								c.Post(func() {
									if alive {
										outerWinSig.Set(nextWin)
										syncNativeWindow()
									}
								})
							}
						}
					})

					native = ui.List(visibleIDs, func(id string) string { return id }, func(id string, r ui.ListRow) {
						readRowItem := func() Item {
							_ = itemsRevSig.Get()
							idx := outerStartSig.Peek() + r.Index()
							if it, ok := store.lookup(id, idx); ok {
								return it
							}
							return Item{ID: id}
						}
						var activate func()
						if o.OnActivate != nil {
							activate = func() {
								if !canActivate() || activeNative != native {
									return
								}
								it := ui.Untrack(readRowItem)
								if it.Disabled {
									return
								}
								if ui.Untrack(readTimeline) && o.OnSelect != nil && ui.Untrack(readSelectedID) != id {
									o.OnSelect(id)
								}
								o.OnActivate(id)
							}
						}
						renderRow(readRowItem, RowOptions{
							DisabledFunc:       isUnavailable,
							TimelineFunc:       readTimeline,
							FirstFunc:          func() bool { return outerStartSig.Get()+r.Index() == 0 },
							LastFunc:           func() bool { return outerStartSig.Get()+r.Index() == countSig.Get()-1 },
							ReserveLeadingFunc: leadingSig.Get,
							FlushFunc:          readFlush,
							SelectedFunc:       func() bool { return readSelectedID() == id },
							RevealActions:      o.RevealActions,
							ActionsRevealedFunc: func() bool {
								return readSelectedID() == id && native != nil && native.Element.Focused()
							},
							TrailingWidth: o.TrailingWidth,
							ActionsWidth:  o.ActionsWidth,
							OnActivate:    activate,
						}, true, shared)
					}).
						RowHeight(rowHeight).
						MadeWhileShown(func(string) bool { return true }).
						SelectionColor(s.Transparent).
						SelectionTextColor(s.Palette.Text).
						Select(selSig).
						RowLabel(func(id string) string {
							if it, ok := store.find(id); ok {
								return it.Title
							}
							return ""
						}).
						OnActivate(func(id string) {
							if !canActivate() || activeNative != native || !native.Element.Valid() || !ui.Untrack(native.Element.Focused) || o.OnActivate == nil {
								return
							}
							it, ok := store.find(id)
							if !ok || it.Disabled {
								return
							}
							o.OnActivate(id)
						}).
						Label(readLabel).
						Style(
							s.Dynamic(func() s.Attr {
								ow := outerWinSig.Get()
								if ow.active {
									return s.Of(
										s.Position(s.Absolute),
										s.Left(0),
										s.Right(0),
										s.Top(float32(ow.start)*rowHeight),
										s.Height(float32(max(0, ow.end-ow.start))*rowHeight),
									)
								}
								return s.Of(s.Size(s.Fill), s.MinWidth(0), s.MinHeight(0))
							}),
						)

					// Temporary outer-scroll anchor used only when Reveal targets a row
					// inside an unbounded list embedded in an outer ScrollView.
					ui.DynamicOn(revealAnchorSig.Get, func(idx int) {
						if idx < 0 {
							return
						}
						anchor := ui.Box().
							Style(
								s.Position(s.Absolute),
								s.InsetStart(0),
								s.Top(float32(idx)*rowHeight),
								s.Width(1),
								s.Height(rowHeight),
							).
							PassThrough(true).
							IgnoreInput(true).
							AccessHidden(true)
						c.Post(func() {
							if alive && anchor.Valid() {
								anchor.ScrollIntoView(ui.ScrollIntoViewOptions{})
							}
						})
					})
				})

				activeNative = native
				nativeInView = listHost.InView(ui.InViewOptions{})
				nativeSize = listHost.Size()
				state.listSlot.Bind(native.Element)
				ui.OnCleanup(func() {
					if activeNative == native {
						activeNative = nil
						nativeInView = nil
						nativeSize = nil
					}
					if revealAnchorSig.Peek() >= 0 {
						revealAnchorSig.Set(-1)
					}
				})

				// A reload below the fold needs scrolling in this layout pass.
				// Leave focus pending until the new mount reports visibility.
				if state.focusPending && rootInFocusView.Peek() && !ui.Untrack(isUnavailable) && native.Element.Valid() {
					native.Element.ScrollIntoView(ui.ScrollIntoViewOptions{})
				}

				// Observe native viewport visibility/size changes so reveal requests
				// wait across hidden/collapsed states and issue scrolling cleanly.
				ui.Watch(func() struct {
					inView bool
					size   ui.Size
					rev    uint64
					req    uint64
				} {
					return struct {
						inView bool
						size   ui.Size
						rev    uint64
						req    uint64
					}{
						inView: nativeInView.Get(),
						size:   nativeSize.Get(),
						rev:    itemsRevSig.Get(),
						req:    state.revSig.Get(),
					}
				}, func(next, _ struct {
					inView bool
					size   ui.Size
					rev    uint64
					req    uint64
				}) {
					if !alive || !state.revealPending || activeNative != native {
						return
					}
					count := store.count
					first, last := native.Visible()
					if outerScrolled {
						first, last = outerVisFirst, outerVisLast
					}
					if state.revealIssued && next.inView && !winHidden.Peek() && next.size.Width > 0 && next.size.Height > 0 {
						if i := state.revealIndex; i >= 0 && i < count && i < len(store.items) &&
							store.items[i].ID == state.reveal && i >= first && i < last {
							state.clearReveal()
							if revealAnchorSig.Peek() >= 0 {
								revealAnchorSig.Set(-1)
							}
							return
						}
					}
					idx := store.indexInAll(state.reveal)
					if idx < 0 || idx >= count {
						if state.revealIssued {
							if !outerScrolled {
								native.ScrollTo(state.revealBase, s.Start)
							}
							state.revealIndex = -1
							state.setRevealIssued(false)
							if revealAnchorSig.Peek() >= 0 {
								revealAnchorSig.Set(-1)
							}
						}
						if idx < 0 {
							state.clearReveal()
						}
						return
					}
					if !state.revealIssued {
						state.revealBase = first
					}
					state.revealIndex = idx
					state.setRevealIssued(true)
					if outerScrolled {
						if count > outerWindowThreshold {
							pad := 48
							outerWinSig.Set(outerWindow{
								active: true,
								start:  max(0, idx-pad),
								end:    min(count, idx+pad),
							})
							syncNativeWindow()
						}
						revealAnchorSig.Set(idx)
					} else {
						native.ScrollTo(idx, 0)
					}
				})

				// Short-lived post-paint probe mounted strictly while a Reveal scroll
				// is awaiting visual commit. Clears the pending request immediately on
				// the frame that paints the target row so later data updates never
				// re-steal the user's manual scroll position.
				ui.Show(state.revealIssuedSig.Get, func() {
					reqGen := state.revealGen
					revealProbe := ui.Box().
						Style(s.Position(s.Absolute), s.Insets(0), s.MinWidth(1), s.MinHeight(1)).
						PassThrough(true).
						IgnoreInput(true).
						AccessHidden(true).
						DimDisabled(false)
					revealProbe.Draw(func(_ *ui.Painter, _ ui.Rect) {
						if !alive || !state.revealPending || !state.revealIssued || state.revealGen != reqGen || activeNative != native {
							return
						}
						if winHidden.Peek() {
							return
						}
						count := store.count
						idx := state.revealIndex
						if idx < 0 || idx >= count || idx >= len(store.items) || store.items[idx].ID != state.reveal {
							return
						}
						first, last := native.Visible()
						if outerScrolled {
							first, last = outerVisFirst, outerVisLast
						}
						if idx >= first && idx < last {
							snapRev := itemsRevSig.Peek()
							c.Post(func() {
								if alive && state.revealPending && state.revealGen == reqGen && itemsRevSig.Peek() == snapRev {
									state.clearReveal()
									if revealAnchorSig.Peek() >= 0 {
										revealAnchorSig.Set(-1)
									}
								}
							})
						}
					})
				})

				// Mount a short-lived focus probe only while Focus() is pending so
				// focus delivery waits for committed layout (respecting same-turn
				// Hidden/Invisible changes) and tears down immediately once delivered.
				ui.Show(state.focusPendingSig.Get, func() {
					focusProbe := ui.Box().
						Style(s.Position(s.Absolute), s.Size(1), s.Disabled(s.Size(0))).
						PassThrough(true).
						IgnoreInput(true).
						AccessHidden(true).
						DimDisabled(false)
					probeInView := focusProbe.InView(ui.InViewOptions{Margin: s.Pad(focusScrollMargin)})
					// An Invisible change alone moves no boxes. Register the
					// unexpanded viewport on first paint to refresh visibility
					// even when the scroll-margin observer last saw a hidden list.
					focusProbe.Draw(func(pr *ui.Painter, _ ui.Rect) {
						if !pr.Disabled() && focusProbe.Valid() && !probeInView.Peek() {
							focusProbe.InView(ui.InViewOptions{})
						}
					})
					// InView publishes after paint, before the next input event.
					// A disabled probe has no area and wakes again on enable.
					ui.Watch(func() uint64 {
						if !probeInView.Get() || winHidden.Get() || readOptDisabled() {
							return 0
						}
						return state.focusSig.Get()
					}, func(req, _ uint64) {
						if req == 0 || !alive || !state.focusPending || state.focusSig.Peek() != req ||
							activeNative != native || !native.Element.Valid() || state.listSlot.Element() != native.Element {
							return
						}
						if !ui.Untrack(native.Element.Focused) {
							native.Element.Focus()
						}
						// Blur handlers may replace the list or issue another request.
						if alive && activeNative == native && state.focusSig.Peek() == req &&
							native.Element.Valid() && ui.Untrack(native.Element.Focused) {
							state.clearFocusPending()
						}
					})
				})
			})

			ui.Show(canExpandFn, func() {
				ui.Show(func() bool { return readBordered() && !readFlush() && countSig.Get() > 0 }, func() {
					ui.Column().Style(s.Margin(s.Pad(3, 4, 2, 4)), s.Shrink(0)).Children(func() {
						divider.Divider(divider.Options{Hairline: true, Decorative: true})
					})
				})

				expLabel := func() string {
					if readExpanded() {
						if lbl := readLessLabel(); lbl != "" {
							return lbl
						}
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "listLess", nil)
					}
					if lbl := readMoreLabel(); lbl != "" {
						return lbl
					}
					hidden := max(0, totalSig.Get()-countSig.Get())
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "listMore", map[string]any{"count": hidden})
				}
				expDesc := func() string {
					if readExpanded() {
						return ""
					}
					if readMoreLabel() == "" {
						return ""
					}
					hidden := max(0, totalSig.Get()-countSig.Get())
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "listMore", map[string]any{"count": hidden})
				}

				control := button.Button(expLabel, button.Options{
					Style: button.Style{
						Size:    button.Compact,
						Variant: button.Quiet,
						DisabledFunc: func() bool {
							return o.OnExpandedChange == nil || isUnavailable()
						},
					},
					IconFunc: func() *ui.SVG {
						if readExpanded() {
							return icons.ChevronUp()
						}
						return icons.ChevronDown()
					},
				}).
					Description(expDesc).
					Expanded(readExpanded).
					FocusRingOffset(0).
					Style(
						s.Height(26),
						s.AlignSelf(s.Start),
						s.MinWidth(0),
						s.MaxWidth(s.Percent(100)),
						s.Shrink(0),
						s.Gap(7),
						s.Justify(s.Start),
						s.FontFeatures("tnum"),
						s.Dynamic(func() s.Attr {
							tok := activeTok.Get()
							flush := readFlush()
							bordered := readBordered()
							pad := s.Padding(s.Pad(0, 8, 0, 7).Logical())
							if flush {
								pad = s.Padding(s.Pad(0, 6, 0, 1).Logical())
							}
							margin := s.Margin(0)
							if !bordered || flush {
								margin = s.Margin(s.Pad(2, 0, 0, 0))
							}
							return s.Of(
								pad,
								margin,
								s.TextColor(tok.Text.Muted),
								s.Hover(s.TextColor(tok.Text.Primary)),
								s.Pressed(s.TextColor(tok.Text.Primary)),
								s.FocusVisible(s.TextColor(tok.Text.Primary)),
							)
						}),
					)
				if o.OnExpandedChange != nil {
					expBlocked := attachReleaseGuard(control)
					control.OnClick(func() {
						if !expBlocked() && canActivate() {
							o.OnExpandedChange(!ui.Untrack(readExpanded))
						}
					})
				}
			})
		})
	})

	// Clear pending reveal when the list becomes empty.
	ui.Watch(countSig.Get, func(count, _ int) {
		if !alive {
			return
		}
		if count == 0 {
			state.clearReveal()
		}
	})

	return root
}
