package list

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Options separates inspection selection, activation and local expansion.
// SelectedID is caller-controlled. Arrow keys and row clicks request OnSelect.
// Title clicks, Enter and native double-clicks request OnActivate. Timeline
// titles request selection first. With ActivateOnClick, a single click on a
// row or title in any layout requests selection first if the ID changed,
// then activation unless the item is disabled.
// An absent SelectedID renders no selection without rewriting caller data.
// Limit <= 0 (or nil) shows all supplied items; a positive Limit shows a finite
// window while Expanded is false. Empty MoreLabel and LessLabel use localized
// hidden counts and collapse text; nonempty labels are displayed verbatim. The
// independent expansion button counts only supplied items. The window is not
// a loading, pagination or virtualization API.
// Disable the list via native Element.Disabled on the returned element or an
// ancestor container.
type Options struct {
	// Label supplies an optional accessible name for the list.
	Label prop.Text
	// SelectedID holds the caller-controlled ID of the currently selected item.
	SelectedID prop.Text
	// EmptyMessage supplies optional status text when no items are supplied.
	EmptyMessage prop.Text
	// Timeline renders a vertical rail and markers in the leading gutter.
	Timeline bool
	// Bordered frames standalone lists in a quiet container; ignored when Flush is true.
	Bordered bool
	// Flush leaves row and expansion-control horizontal insets to the host.
	Flush bool
	// RevealActions reveals reserved action slots on row hover or keyboard focus.
	// Focus inside an action keeps it visible independently of the pointer.
	RevealActions bool
	// TruncateMiddle keeps both ends of a long title visible when it
	// does not fit. Tooltips and accessibility retain the complete title.
	TruncateMiddle bool
	// FitTrailing lets short custom Item.Trailing content size its own slot.
	// TrailingWidth still applies to plain Item.Time values.
	FitTrailing bool
	// Limit caps the collapsed visible window when positive; zero or nil shows all items.
	Limit prop.Int
	// Expanded controls whether items beyond Limit are shown.
	Expanded prop.Bool
	// MoreLabel overrides the localized expand button label when collapsed.
	MoreLabel prop.Text
	// LessLabel overrides the localized collapse button label when expanded.
	LessLabel prop.Text
	// TrailingWidth reserves the trailing metadata slot width in DIPs (defaults to 44).
	TrailingWidth float32
	// ActionsWidth reserves the trailing actions slot width in DIPs (defaults to 28).
	ActionsWidth float32
	// OnSelect reports an item ID selected via row click or keyboard navigation.
	OnSelect func(string)
	// ActivateOnClick selects before activating a row or title on a single click.
	// Embedded buttons keep their own actions. Arrow keys still only select.
	ActivateOnClick bool
	// OnActivate runs on title click, Enter, double-click, or a single row
	// click when ActivateOnClick is set.
	OnActivate func(string)
	// OnExpandedChange reports user intent to toggle the collapsed Limit window.
	OnExpandedChange func(bool)
}

type listStore struct {
	items []Item
	ids   []string
	count int
	index map[string]int
}

func (st *listStore) set(items []Item, count int) {
	if count == 0 {
		*st = listStore{}
		return
	}

	st.items = items
	st.count = count
	st.index = nil
	ids := make([]string, count)
	for i := range count {
		ids[i] = items[i].ID
	}
	st.ids = ids
}

func (st *listStore) lookup(id string, hint int) (Item, bool) {
	if hint >= 0 && hint < st.count && hint < len(st.items) && st.items[hint].ID == id {
		return st.items[hint], true
	}
	return st.find(id)
}

func (st *listStore) find(id string) (Item, bool) {
	if i := st.position(id); i >= 0 {
		return st.items[i], true
	}
	return Item{}, false
}

func (st *listStore) position(id string) int {
	if st.count <= 32 {
		for i, key := range st.ids {
			if key == id {
				return i
			}
		}
		return -1
	}
	if st.index == nil {
		st.index = make(map[string]int, st.count)
		for i, key := range st.ids {
			st.index[key] = i
		}
	}
	if i, ok := st.index[id]; ok {
		return i
	}
	return -1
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

// List composes compact rows in a native MyGo List with stable original keys.
// Supply a retained State for each instance. List panics if state is nil.
// The default height fits the visible rows; set Height on the returned element
// for a bounded scrolling viewport.
func List[V ui.ListValue[Item]](state *State, items V, o Options) ui.Element {
	return mountList(state, readers.SplitList[Item](items).Getter(), o)
}

func mountList(state *State, readItems func() []Item, o Options) ui.Element {
	if state == nil {
		panic("list: List requires a non-nil *State")
	}
	state.ensureSignals()
	c := ui.Current()
	winHidden := c.WindowHidden()

	readSelectedID := func() string { return prop.ReadText(o.SelectedID) }
	readEmptyMessage := func() string { return prop.ReadText(o.EmptyMessage) }
	readLimit := func() int { return prop.ReadInt(o.Limit) }
	readExpanded := func() bool { return prop.ReadBool(o.Expanded) }
	readMoreLabel := func() string { return prop.ReadText(o.MoreLabel) }
	readLessLabel := func() string { return prop.ReadText(o.LessLabel) }

	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0))
	effDis := paintutil.EffectiveDisabled(root)
	disProbe := paintutil.DisabledProbe(root)
	activeTok := paintutil.ObserveTheme(root)
	if o.Bordered && !o.Flush {
		root.Style(paintutil.Panel(activeTok), s.Padding(4))
	}

	const focusScrollMargin = float32(1e9)
	rootInFocusView := root.InView(ui.InViewOptions{Margin: s.Pad(focusScrollMargin)})

	isUnavailable := func() bool {
		return effDis.Get() || winHidden.Get()
	}

	store := &listStore{}
	alive := true
	hostDisNow := func() bool {
		return !alive || winHidden.Peek() || isHostDisabledSync(root, disProbe, effDis)
	}
	canActivate := func() bool {
		return alive && root.Valid() && !hostDisNow()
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

	showOuter := func(idx int) {
		if store.count > outerWindowThreshold {
			const pad = 48
			current := outerWinSig.Peek()
			if !current.active || idx < current.start || idx >= current.end {
				outerWinSig.Set(outerWindow{active: true, start: max(0, idx-pad), end: min(store.count, idx+pad+1)})
				syncNativeWindow()
			}
		}
		revealAnchorSig.Set(idx)
	}

	// A window change can reuse the same builders. A source publication
	// must refresh them even if the caller reused the slice and IDs.
	var pending []Item
	data := readers.VersionMemo(func() bool {
		pending = readItems()
		return true
	})
	type inputs struct {
		rev      uint64
		limit    int
		expanded bool
	}
	var hasLeading, leadingKnown bool
	var next, prev inputs
	readers.Watch(func() bool {
		_ = winHidden.Get()
		next = inputs{data.Get(), readLimit(), readExpanded()}
		return next == prev
	}, func() {
		if !alive {
			return
		}
		all := store.items
		if next.rev != prev.rev {
			all = pending
			pending = nil
			leadingKnown = false
		}
		total := len(all)
		leading := o.Timeline || next.limit > 0 && total > next.limit
		if !leading {
			if !leadingKnown {
				leadingKnown = true
				hasLeading = false
				for i := range all {
					if all[i].Icon != nil || all[i].Leading != nil {
						hasLeading = true
						break
					}
				}
			}
			leading = hasLeading
		}
		count := total
		if next.limit > 0 && !next.expanded {
			count = min(count, next.limit)
		}
		if next.rev != prev.rev || count != store.count {
			store.set(all, count)
			syncNativeWindow()
			countSig.Set(count)
			totalSig.Set(total)
			itemsRevSig.Set(next.rev)
		}
		leadingSig.Set(leading)
		prev = next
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

	var activeNative *ui.ListElement[string, string]
	ui.Watch(selSig.Get, func(next, _ string) {
		if !selWatchMounted {
			selWatchMounted = true
			return
		}
		if !alive || next == hostKnownSel {
			return
		}
		if next != "" && o.OnSelect != nil && canActivate() {
			// Type-ahead yields to window shortcuts. Follow only a native
			// selection change, before the host can direct focus elsewhere.
			if activeNative != nil && ui.Untrack(activeNative.Element.FocusWithin) && !ui.Untrack(activeNative.Element.Focused) {
				activeNative.Element.Focus(ui.FocusOptions{PreventScroll: true})
			}
			o.OnSelect(next)
		}
		hostSel := ui.Untrack(readSelectedID)
		hostKnownSel = hostSel
		if selSig.Peek() != hostSel {
			selSig.Set(hostSel)
		}
	})

	var nativeInView ui.Reader[bool]
	var nativeSize ui.Reader[ui.Size]
	shared := &rowSharedEnv{
		tok:        activeTok,
		hostDis:    isUnavailable,
		hostDisNow: hostDisNow,
		rtl:        mount.WatchRTL(c, root),
		slotRev:    itemsRevSig.Get,
		store:      store,
		titleKey: func(k ui.KeyEvent) bool {
			// Give navigation back to the list before the key bubbles to it.
			// Its selection then owns Enter, even when the old title scrolls away.
			if navigatesRows(k) && o.OnSelect != nil && canActivate() && activeNative != nil {
				activeNative.Element.Focus(ui.FocusOptions{PreventScroll: true})
			}
			return false
		},
	}

	canExpandFn := func() bool {
		lim := readLimit()
		return lim > 0 && totalSig.Get() > lim
	}

	emptyPadX := float32(6)
	if o.Flush {
		emptyPadX = 0
	}

	root.Children(func() {
		ui.Show(func() bool { return countSig.Get() == 0 }, func() {
			ui.Text(readEmptyMessage).
				Style(
					paintutil.MutedCaption(activeTok),
					s.Padding(8, emptyPadX),
				).
				Role(ui.RoleStatus)
		})

		ui.Show(func() bool { return countSig.Get() > 0 }, func() {
			outer := &outerViewport{}
			var native *ui.ListElement[string, string]
			listHost := ui.Box().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.MinHeight(0),
				s.Grow(1),
				s.Height(func() float32 {
					return float32(countSig.Get()) * rowHeight
				}),
			)

			listHost.Children(func() {
				// Passive clip observer detects unbounded embedding inside an outer
				// ScrollView and maintains a sliding row window when item counts
				// exceed native MadeWhileShown's per-pass scan ceiling.
				clipProbe := ui.Box().
					Style(paintutil.ProbeStyle).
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
						outer.scrolled = false
						return
					}
					totalH := float32(count) * rowHeight
					vis := pr.Visible()
					isOuter := r.H >= totalH-1 && vis.H > 0 && vis.H < r.H-clipTolerance
					outer.scrolled = isOuter
					if !isOuter {
						outer.first, outer.last = 0, count
						if outerWinSig.Peek().active {
							c.Post(func() {
								if alive && activeNative == native && outerWinSig.Peek().active {
									outerWinSig.Set(outerWindow{})
									syncNativeWindow()
								}
							})
						}
						return
					}
					// A header can leave only a sliver of the first row on screen.
					// Keep the viewport origin even when it precedes the list.
					outer.top, outer.height = vis.Y-r.Y, vis.H
					visTop := max(float32(0), outer.top)
					visBot := max(visTop, outer.top+outer.height)
					firstVis := max(0, min(count-1, int(visTop/rowHeight)))
					lastVis := max(firstVis+1, min(count, int(math.Ceil(float64(visBot)/float64(rowHeight)))))
					outer.first, outer.last = firstVis, lastVis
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
								if alive && activeNative == native && outerWinSig.Peek() == cur {
									outerWinSig.Set(nextWin)
									syncNativeWindow()
								}
							})
						}
					}
				})

				native = ui.List[string, string](visibleIDs, func(id string) string { return id }, func(id string, r ui.ListRow) {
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
						eligible := func() bool {
							if !canActivate() || activeNative != native {
								return false
							}
							it, ok := store.find(id)
							return ok && !it.Disabled
						}
						activate = func() {
							if !eligible() {
								return
							}
							if (o.ActivateOnClick || o.Timeline) && o.OnSelect != nil && ui.Untrack(readSelectedID) != id {
								o.OnSelect(id)
								if !eligible() {
									return
								}
							}
							o.OnActivate(id)
						}
					}
					row := renderRow(readRowItem, RowOptions{
						Timeline:       o.Timeline,
						First:          func() bool { return outerStartSig.Get()+r.Index() == 0 },
						Last:           func() bool { return outerStartSig.Get()+r.Index() == countSig.Get()-1 },
						ReserveLeading: leadingSig.Get,
						Flush:          o.Flush,
						Selected:       func() bool { return readSelectedID() == id },
						RevealActions:  o.RevealActions,
						ActionsRevealed: func() bool {
							return readSelectedID() == id && native != nil && native.Element.Focused()
						},
						TrailingWidth:  o.TrailingWidth,
						TruncateMiddle: o.TruncateMiddle,
						FitTrailing:    o.FitTrailing,
						ActionsWidth:   o.ActionsWidth,
						OnActivate:     activate,
					}, true, shared)
					if o.ActivateOnClick && activate != nil {
						// Let the native list inspect disabled items without activating them.
						row.IgnoreInput(func() bool { return readRowItem().Disabled })
						blocked := mount.GuardPassiveRelease(row)
						row.OnClick(func() {
							if !blocked() {
								activate()
							}
						})
					}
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
				native.Disabled(winHidden.Get)
				if o.Label != nil {
					native.Label(o.Label)
				}

				// The native list only knows its mounted IDs. Resolve keyboard
				// intent against the full sequence and follow an accepted selection.
				native.Element.OnKey(func(k ui.KeyEvent) bool {
					if !outer.scrolled || store.count == 0 {
						return false
					}
					if k.Mods == 0 && k.Key == ui.KeyEnter {
						ow := outerWinSig.Peek()
						if !ow.active || !ui.Untrack(native.Element.Focused) {
							return false
						}
						if k.Repeat {
							return true
						}
						if !canActivate() || activeNative != native || !native.Element.Valid() || o.OnActivate == nil {
							return false
						}
						id := ui.Untrack(readSelectedID)
						pos := store.position(id)
						if id == "" || pos < 0 || (pos >= ow.start && pos < ow.end) {
							return false
						}
						if it, ok := store.lookup(id, pos); !ok || it.Disabled {
							return false
						}
						o.OnActivate(id)
						return true
					}
					if !navigatesRows(k) {
						return false
					}
					// A child has already had its turn. Stop bubbled navigation
					// from reaching the native list's own selection handler.
					if !ui.Untrack(native.Element.Focused) || !canActivate() {
						return true
					}
					current := store.position(ui.Untrack(readSelectedID))
					idx := outerTarget(k.Key, current, store.count, outer.first, min(outer.last, store.count), outer.height)
					id := store.ids[idx]
					if idx != current && o.OnSelect != nil {
						o.OnSelect(id)
					}
					if activeNative == native && canActivate() && ui.Untrack(readSelectedID) == id {
						if pos := store.position(id); pos >= 0 {
							showOuter(pos)
						}
					}
					return true
				})

				// Scroll to a row in the parent without making the anchor focusable.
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
					amount := min(float32(1), outer.height/rowHeight)
					ui.Watch(anchor.InView(ui.InViewOptions{Amount: amount}).Get, func(shown, _ bool) {
						if shown && activeNative == native && revealAnchorSig.Peek() == idx {
							revealAnchorSig.Set(-1)
						}
					})
					c.Post(func() {
						if alive && activeNative == native && anchor.Valid() && revealAnchorSig.Peek() == idx {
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
			if state.focusPending && rootInFocusView.Peek() && !hostDisNow() && native.Element.Valid() {
				native.Element.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}

			// Observe native viewport visibility/size changes so reveal requests
			// wait across hidden/collapsed states and issue scrolling cleanly.
			type revealSnap struct {
				inView bool
				sz     ui.Size
				count  int
				rev    uint64
				req    uint64
			}
			var next, prevReveal revealSnap
			readers.Watch(func() bool {
				next = revealSnap{
					inView: nativeInView.Get(),
					sz:     nativeSize.Get(),
					count:  countSig.Get(),
					rev:    itemsRevSig.Get(),
					req:    state.revSig.Get(),
				}
				return next == prevReveal
			}, func() {
				prevReveal = next
				if !alive || !state.revealPending || activeNative != native {
					return
				}
				count := store.count
				first, last := native.Visible()
				if outer.scrolled {
					first, last = outer.first, outer.last
				}
				if state.revealIssued && next.inView && !winHidden.Peek() && next.sz.Width > 0 && next.sz.Height > 0 {
					if i := state.revealIndex; i >= 0 && i < count && i < len(store.items) &&
						store.items[i].ID == state.reveal && rowRevealed(outer, i, first, last) {
						state.clearReveal()
						if revealAnchorSig.Peek() >= 0 {
							revealAnchorSig.Set(-1)
						}
						return
					}
				}
				idx := state.revealIndex
				if idx < 0 || idx >= len(store.items) || store.items[idx].ID != state.reveal {
					idx = store.indexInAll(state.reveal)
				}
				state.revealIndex = idx
				if idx < 0 || idx >= count {
					if state.revealIssued {
						if !outer.scrolled {
							native.ScrollTo(state.revealBase, s.Start)
						}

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

				state.setRevealIssued(true)
				if outer.scrolled {
					showOuter(idx)
				} else {
					native.ScrollTo(idx, 0)
				}
			})

			// Short-lived post-paint probe mounted strictly while a Reveal scroll
			// is awaiting visual commit. Clears the pending request immediately on
			// the frame that paints the target row so later data updates never
			// re-steal the user's manual scroll position.
			ui.Show(state.revealIssuedSig, func() {

				revealProbe := ui.Box().
					Style(paintutil.ProbeStyle).
					PassThrough(true).
					IgnoreInput(true).
					AccessHidden(true).
					DimDisabled(false)
				revealProbe.Draw(func(_ *ui.Painter, _ ui.Rect) {
					if !alive || !state.revealPending || !state.revealIssued || activeNative != native {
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
					if rowRevealed(outer, idx, first, last) {
						reqGen := state.revealGen
						snapRev := itemsRevSig.Peek()
						c.Post(func() {
							if alive && activeNative == native && state.revealIssued && state.revealIndex == idx &&
								state.revealPending && state.revealGen == reqGen && itemsRevSig.Peek() == snapRev {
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
			ui.Show(state.focusPendingSig, func() {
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
					if !probeInView.Get() || winHidden.Get() {
						return 0
					}
					return state.focusSig.Get()
				}, func(req, _ uint64) {
					if req == 0 || !alive || !state.focusPending || state.focusSig.Peek() != req ||
						activeNative != native || !native.Element.Valid() || state.listSlot.Element() != native.Element {
						return
					}
					if !ui.Untrack(native.Element.Focused) {
						outerRevealAnchored := func() bool {
							return outer.scrolled && state.revealPending && state.revealIssued &&
								state.revealIndex >= 0 && state.revealIndex < store.count &&
								state.revealIndex < len(store.items) &&
								store.items[state.revealIndex].ID == state.reveal &&
								revealAnchorSig.Peek() == state.revealIndex
						}
						wasOffscreen := !nativeInView.Peek()
						if outer.scrolled && (!wasOffscreen || outerRevealAnchored()) {
							native.Element.Focus(ui.FocusOptions{PreventScroll: true})
							if wasOffscreen && alive && activeNative == native && native.Element.Valid() && ui.Untrack(native.Element.Focused) {
								c.Post(func() {
									if alive && activeNative == native && native.Element.Valid() &&
										state.listSlot.Element() == native.Element &&
										ui.Untrack(native.Element.FocusWithin) &&
										!nativeInView.Peek() && !outerRevealAnchored() {
										native.Element.ScrollIntoView(ui.ScrollIntoViewOptions{})
									}
								})
							}
						} else {
							native.Element.Focus()
						}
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
			if o.Bordered && !o.Flush {
				ui.Show(func() bool { return countSig.Get() > 0 }, func() {
					ui.Column().Style(s.Margin(s.Pad(3, 4, 2, 4)), s.Shrink(0)).Children(func() {
						divider.Divider(divider.Options{Hairline: true, Decorative: true})
					})
				})
			}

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

			ctrlPad := s.Padding(s.Pad(0, 8, 0, 7).Logical())
			if o.Flush {
				ctrlPad = s.Padding(s.Pad(0, 6, 0, 1).Logical())
			}
			ctrlMargin := s.Margin(0)
			if !o.Bordered || o.Flush {
				ctrlMargin = s.Margin(s.Pad(2, 0, 0, 0))
			}

			ctrlHovered := ui.NewSignal(false).OwnedWrite()
			control := button.Button(expLabel, button.Options{
				Style: button.Style{
					Size:    button.Compact,
					Variant: button.Quiet,
				},
				Icon: func() *ui.SVG {
					if readExpanded() {
						return icons.ChevronUp()
					}
					return icons.ChevronDown()
				},
			}).
				Description(expDesc).
				Expanded(readExpanded).
				FocusRingOffset(0).
				OnHover(func(in bool) { ctrlHovered.Set(in) })

			if o.OnExpandedChange == nil {
				control.Disabled(true)
			} else {
				control.Disabled(winHidden.Get)
			}

			ctrlPressed := ui.NewSignal(false).OwnedWrite()
			mount.ObservePress(control, ctrlPressed.Set)
			control.Style(
				s.Height(26),
				s.AlignSelf(s.Start),
				s.MinWidth(0),
				s.MaxWidth(s.Percent(100)),
				s.Shrink(0),
				s.Gap(7),
				s.Justify(s.Start),
				s.FontFeatures("tnum"),
				ctrlPad,
				ctrlMargin,
				s.TextColor(func() s.Color {
					tok := activeTok.Get()
					if ctrlHovered.Get() || ctrlPressed.Get() || control.Focused() {
						return tok.Text.Primary
					}
					return tok.Text.Muted
				}),
			)
			if o.OnExpandedChange != nil {
				mount.BindFocusedClick(control, canActivate, func() {
					o.OnExpandedChange(!readers.PeekBool(o.Expanded))
				})
			}
		})
	})

	// Clear pending reveal when the list becomes empty.
	ui.Watch(func() uint64 {
		if countSig.Get() == 0 {
			return state.revSig.Get() + 1
		}
		return 0
	}, func(req, _ uint64) {
		if alive && req != 0 {
			state.clearReveal()
		}
	})

	return root
}
