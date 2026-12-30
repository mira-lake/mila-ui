package tabs

import (
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tabscore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	tabSearchPopoverWidth     float32 = 320
	tabSearchPopoverMaxHeight float32 = 440
	tabSearchRowHeight        float32 = 30
	tabSearchRowDetailHeight  float32 = 42
)

// TabSearchEntry describes an entry listed under the recently closed section of
// the tab search popover.
type TabSearchEntry struct {
	// ID is the host identifier passed to TabSearchOptions.OnRestoreClosed.
	ID string
	// Label is the primary display text shown in the recently closed list.
	Label string
	// Subtitle supplies optional secondary context shown under Label.
	Subtitle string
	// Icon optionally renders a leading vector icon beside Label.
	Icon *ui.SVG
}

// TabSearchOptions configures the leading tab search trigger and anchored
// search popover on Tabs. A nil Options.Search omits the trigger and shortcut.
type TabSearchOptions struct {
	// Label overrides the search button and dialog accessible label.
	Label prop.Text
	// Placeholder overrides the search input placeholder copy.
	Placeholder prop.Text
	// ShortcutHint renders a decorative keyboard shortcut badge beside the input.
	ShortcutHint prop.Text
	// EnableShortcut binds Ctrl/Super+Shift+A inside the tabs subtree.
	EnableShortcut bool
	// RecentlyClosed supplies live recently closed entries shown below open tabs.
	RecentlyClosed func() []TabSearchEntry
	// OnRestoreClosed runs when the user selects a recently closed entry.
	OnRestoreClosed func(id string)
}

func resolveSearchLabel(c *ui.Context, so *TabSearchOptions) string {
	if so != nil {
		if v := prop.ReadText(so.Label); v != "" {
			return v
		}
	}
	return i18n.TextFor(i18n.ResolveLocaleIn(c), "tabsSearchLabel", nil)
}

func resolveSearchPlaceholder(c *ui.Context, so *TabSearchOptions) string {
	if so != nil {
		if v := prop.ReadText(so.Placeholder); v != "" {
			return v
		}
	}
	return i18n.TextFor(i18n.ResolveLocaleIn(c), "tabsSearchPlaceholder", nil)
}

func resolveSearchShortcutHint(so *TabSearchOptions) string {
	if so == nil {
		return ""
	}
	return prop.ReadText(so.ShortcutHint)
}

func resolveSearchRecent(so *TabSearchOptions) []TabSearchEntry {
	if so == nil || so.RecentlyClosed == nil {
		return nil
	}
	return so.RecentlyClosed()
}

type recentEntryList []TabSearchEntry

// Len returns the number of recently closed entries in the slice.
func (l recentEntryList) Len() int { return len(l) }

// EntryAt projects the i-th recently closed entry into UI-independent metadata.
func (l recentEntryList) EntryAt(i int) tabscore.SearchEntryMeta {
	e := &l[i]
	return tabscore.SearchEntryMeta{
		ID:       e.ID,
		Label:    e.Label,
		Subtitle: e.Subtitle,
		HasIcon:  e.Icon != nil,
	}
}

type tabSearchHost struct {
	core          tabscore.SearchState
	escape        mount.EscapePress
	openView      tabItemList
	recentView    recentEntryList
	openSig       *ui.Signal[bool]
	querySig      *ui.Signal[string]
	recentExpSig  *ui.Signal[bool]
	triggerSig    *ui.Signal[ui.Element]
	triggerInView ui.Reader[bool]
	closeRowEl    ui.Element
	inputEl       *ui.TextInputElement
}

func newTabSearchHost() tabSearchHost {
	return tabSearchHost{
		core:         tabscore.NewSearchState(),
		openSig:      ui.NewSignal(false).OwnedWrite(),
		querySig:     ui.NewSignal("").OwnedWrite(),
		recentExpSig: ui.NewSignal(true).OwnedWrite(),
		triggerSig:   ui.NewSignal(ui.Element{}).OwnedWrite(),
	}
}

func (h *tabSearchHost) dispose() {
	h.core.Reset()
	h.closeRowEl = ui.Element{}
	h.inputEl = nil
}

func (h *tabSearchHost) syncCoreOpenQuery() {
	h.core.Open = h.openSig.Peek()
	h.core.Query = h.querySig.Peek()
}

func (h *tabSearchHost) open(st *tabsState) bool {
	if st == nil || !st.alive || st.searchOpts == nil || st.isDisabledPeek() || st.dis.syncNow() || st.c.WindowHidden().Peek() || h.triggerInView == nil || !h.triggerInView.Peek() {
		return false
	}
	h.core.OpenPopover()
	h.closeRowEl = ui.Element{}
	if h.querySig.Peek() != "" {
		h.querySig.Set("")
	}
	if !h.openSig.Peek() {
		h.openSig.Set(true)
	}
	if h.inputEl != nil && h.inputEl.Valid() {
		h.inputEl.Focus(ui.FocusOptions{PreventScroll: true})
	}
	return true
}

func (h *tabSearchHost) close(st *tabsState, focusTrigger bool) {
	h.core.ClosePopover()
	if h.querySig.Peek() != "" {
		h.querySig.Set("")
	}
	if h.openSig.Peek() {
		h.openSig.Set(false)
	}
	h.closeRowEl = ui.Element{}
	h.inputEl = nil
	if focusTrigger && st != nil && st.alive && !st.isDisabledPeek() && !st.c.WindowHidden().Peek() {
		if trig := h.triggerSig.Peek(); trig.Valid() {
			trig.Focus(ui.FocusOptions{PreventScroll: true})
		}
	}
}

func (h *tabSearchHost) toggle(st *tabsState) {
	if h.openSig.Peek() {
		h.close(st, false)
	} else {
		h.open(st)
	}
}

func (h *tabSearchHost) reset() {
	h.core.Reset()
	if h.querySig.Peek() != "" {
		h.querySig.Set("")
	}
	if h.openSig.Peek() {
		h.openSig.Set(false)
	}
	h.closeRowEl = ui.Element{}
	h.inputEl = nil
}

func (h *tabSearchHost) selectOpen(st *tabsState, id string, focusVisible bool) {
	if st == nil || !st.alive {
		return
	}
	if st.dis.syncNow() {
		h.reset()
		return
	}
	h.syncCoreOpenQuery()
	items := st.liveItemsPeek()
	if !tabscore.CanSelectSearchOpen(&h.core, tabItemList(items), id, st.isDisabledPeek()) {
		return
	}
	h.activateOpen(st, id, focusVisible)
}

func (h *tabSearchHost) activateOpen(st *tabsState, id string, focusVisible bool) {
	st.stripState.MarkRevealForID(id, true)
	h.close(st, false)
	st.selectTab(id, true, focusVisible, false)
}

func (h *tabSearchHost) closeOpen(st *tabsState, id string, refocus bool, originRow ui.Element) {
	if st == nil || !st.alive {
		return
	}
	if st.dis.syncNow() {
		h.reset()
		return
	}
	h.syncCoreOpenQuery()
	items := st.liveItemsPeek()
	if !tabscore.CanCloseSearchOpen(&h.core, tabItemList(items), id, st.isDisabledPeek(), st.onClose != nil) {
		return
	}
	h.core.RecordCloseAttempt(id, refocus)
	if refocus {
		h.closeRowEl = originRow
	} else {
		h.closeRowEl = ui.Element{}
	}
	st.onClose(id)
	ui.Flush()
	h.reconcileCloseFocus(st)
}

func (h *tabSearchHost) reconcileCloseFocus(st *tabsState) {
	if st == nil || !st.alive || !h.openSig.Peek() {
		return
	}
	items := st.liveItemsPeek()
	if tabscore.ReconcileSearchCloseFocus(&h.core, tabItemList(items)) {
		originRow := h.closeRowEl
		h.closeRowEl = ui.Element{}
		origin := originRow.Valid() && ui.Untrack(originRow.FocusWithin)
		if h.inputEl != nil && h.inputEl.Valid() && st.canRecoverFocus(origin) {
			h.inputEl.Focus(ui.FocusOptions{PreventScroll: true})
		}
	}
}

func (h *tabSearchHost) restoreRecent(st *tabsState, id string) {
	if st == nil || !st.alive || st.searchOpts == nil {
		return
	}
	if st.dis.syncNow() {
		h.reset()
		return
	}
	recent := readers.UntrackValue(func() []TabSearchEntry { return resolveSearchRecent(st.searchOpts) })
	restore := st.searchOpts.OnRestoreClosed
	h.syncCoreOpenQuery()
	if !tabscore.CanRestoreSearchRecent(&h.core, recentEntryList(recent), id, st.isDisabledPeek(), restore != nil) {
		return
	}
	h.close(st, false)
	restore(id)
}

func (h *tabSearchHost) submit(st *tabsState) {
	if st == nil || !st.alive {
		return
	}
	if st.dis.syncNow() {
		h.reset()
		return
	}
	if !st.alive {
		return
	}
	h.syncCoreOpenQuery()
	kind, id := tabscore.ResolveSearchSubmit(&h.core, tabItemList(st.liveItemsPeek()), nil, st.isDisabledPeek(), false)
	if kind == tabscore.SearchSubmitOpen {
		h.activateOpen(st, id, true)
		return
	}
	if !h.core.RecentExpanded() || st.searchOpts == nil || st.searchOpts.OnRestoreClosed == nil {
		return
	}
	recent := readers.UntrackValue(func() []TabSearchEntry { return resolveSearchRecent(st.searchOpts) })
	if !st.alive || st.searchOpts == nil {
		return
	}
	restore := st.searchOpts.OnRestoreClosed
	h.syncCoreOpenQuery()
	kind, id = tabscore.ResolveSearchSubmit(&h.core, nil, recentEntryList(recent), st.isDisabledPeek(), restore != nil)
	if kind == tabscore.SearchSubmitRecent {
		h.close(st, false)
		restore(id)
	}
}

func renderTabSearchTrigger(st *tabsState) {
	labelFn := func() string {
		return resolveSearchLabel(st.c, st.searchOpts)
	}
	size := button.Small
	if st.compact {
		size = button.Compact
	}
	btn := button.Button(labelFn, button.Options{
		Icon: icons.ChevronDown,
		Style: button.Style{
			Variant:  button.Quiet,
			Size:     size,
			IconOnly: true,
			Selected: st.search.openSig.Get,
		},
	}).HasPopup(ui.PopupDialog)

	if st.compact {
		btn.Style(s.NoShrink(true), s.Margin(0))
	} else {
		btn.Style(s.NoShrink(true), s.Dynamic(func() s.Attr {
			if st.dirReader.Get() == ui.RightToLeft {
				return s.Margin(0, 4, 0, 0)
			}
			return s.Margin(0, 0, 0, 4)
		}))
	}

	if st.variant != Deck {
		btn.FocusRingOffset(-2)
	}
	if st.searchOpts != nil && st.searchOpts.EnableShortcut && btn.Valid() {
		btn.KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyA)
	}

	st.search.escape.Bind(btn)
	st.bindButtonClick(btn, func() bool { return st.isDisabledPeek() }, func() { st.search.toggle(st) })

	st.searchTriggerEl = btn
	st.search.triggerInView = btn.InView(ui.InViewOptions{})
	st.search.triggerSig.Set(btn)
	// A suspended popover would autofocus again when the strip returns.
	readers.WatchBool(st.search.triggerInView.Get, func(visible, _ bool) {
		if !visible && st.searchTriggerEl == btn && st.search.openSig.Peek() {
			st.search.reset()
		}
	})
	ui.OnCleanup(func() {
		if st.searchTriggerEl == btn {
			st.searchTriggerEl = ui.Element{}
			st.search.triggerInView = nil
		}
		if st.search.triggerSig.Peek() == btn {
			st.search.triggerSig.Set(ui.Element{})
		}
	})
}

type searchFilteredSnap struct {
	openRows       []Item
	openByID       map[string]int
	openHasIcon    bool
	recentCount    int
	recentRows     []searchRecentRow
	recentByKey    map[string]int
	recentHasIcon  bool
	recentDisabled bool
}

type searchRecentRow struct {
	key   string
	entry TabSearchEntry
}

func searchFilteredEqual(a, b *searchFilteredSnap) bool {
	return a.openHasIcon == b.openHasIcon &&
		a.recentCount == b.recentCount && a.recentHasIcon == b.recentHasIcon && a.recentDisabled == b.recentDisabled &&
		slices.EqualFunc(a.openRows, b.openRows, sameTabMetadata) && slices.Equal(a.recentRows, b.recentRows)
}

func mountTabSearchPopover(st *tabsState) {
	labelFn := func() string {
		return resolveSearchLabel(st.c, st.searchOpts)
	}
	placeholderFn := func() string {
		return resolveSearchPlaceholder(st.c, st.searchOpts)
	}

	var preedit *overlay.PreeditTracker

	paintutil.InertOwner().Disabled(func() bool {
		return st.isDisabled() || st.c.WindowHidden().Get()
	}).Children(func() {
		surface.PopoverWith(ui.Element{}, st.search.openSig, surface.PopoverOptions{
			Placement:    surface.PlacementAuto,
			Width:        tabSearchPopoverWidth,
			MaxHeight:    tabSearchPopoverMaxHeight,
			Padding:      theme.SpaceTight,
			Gap:          theme.SpaceTight,
			Role:         ui.RoleDialog,
			Label:        labelFn,
			AnchorReader: st.search.triggerSig,
			Configure: func(panel ui.Element) {
				panel.TabStop(false).FocusRing(false)
				panel.OnKey(func(k ui.KeyEvent) bool {
					if k.Key == ui.KeyEscape && k.Mods == 0 {
						if (preedit != nil && preedit.Marked()) || (st.search.inputEl != nil && st.search.inputEl.Valid() && ui.Untrack(st.search.inputEl.Composing)) {
							return true
						}
						if k.Repeat {
							return true
						}
						st.search.syncCoreOpenQuery()
						if st.search.core.HandleEscape() {
							st.search.querySig.Set("")
							if st.search.inputEl != nil && st.search.inputEl.Valid() {
								st.search.inputEl.Focus(ui.FocusOptions{PreventScroll: true})
							}
							return true
						}
						st.search.escape.Take()
						st.search.close(st, true)
						return true
					}
					if k.Key == ui.KeyA && (k.Mods == ui.Ctrl|ui.Shift || k.Mods == ui.Super|ui.Shift) {
						if !st.c.FocusTakesText() && st.searchOpts != nil && st.searchOpts.EnableShortcut {
							st.search.close(st, true)
							return true
						}
					}
					return false
				})
			},
			OnDismiss: func() {
				// Outside click / window dismiss closes the popover and clears
				// transient search state without stealing focus from an outside target.
				st.search.close(st, false)
			},
		}, func() {
			filteredMemo := ui.NewMemoFunc(func() *searchFilteredSnap {
				snap := st.snapMemo.Get()
				q := st.search.querySig.Get()
				dis := st.isDisabled()
				recent := resolveSearchRecent(st.searchOpts)
				hasRestore := st.searchOpts != nil && st.searchOpts.OnRestoreClosed != nil
				st.search.core.Open = true
				st.search.core.Query = q
				st.search.openView = snap.list
				st.search.recentView = recent
				openIdx, _ := tabscore.FilterOpenTabs(&st.search.core, &st.search.openView)
				recentIdx, recentHasIcon := tabscore.FilterRecentEntries(&st.search.core, &st.search.recentView)

				var (
					openRows    []Item
					openByID    map[string]int
					openHasIcon bool
				)
				if len(openIdx) > 0 {
					openRows = make([]Item, 0, len(openIdx))
					openByID = make(map[string]int, len(openIdx))
					for _, idx := range openIdx {
						it := snap.list[idx]
						if it.ID == "" || snap.byID[it.ID] != idx {
							continue
						}
						it.Content = nil
						openByID[it.ID] = len(openRows)
						openRows = append(openRows, it)
						if it.Icon != nil {
							openHasIcon = true
						}
					}
				}
				var (
					recentRows  []searchRecentRow
					recentByKey map[string]int
				)
				if st.search.recentExpSig.Get() && len(recentIdx) > 0 {
					st.search.core.PrepareRecentKeys(len(recentIdx))
					recentRows = make([]searchRecentRow, len(recentIdx))
					recentByKey = make(map[string]int, len(recentIdx))
					for pos, idx := range recentIdx {
						key := tabscore.RecentRowKey(&st.search.core, &st.search.recentView, recentIdx, pos)
						recentRows[pos] = searchRecentRow{
							key:   key,
							entry: recent[idx],
						}
						if _, exists := recentByKey[key]; !exists {
							recentByKey[key] = pos
						}
					}
					st.search.core.FinishRecentKeys()
				}
				st.search.openView = nil
				st.search.recentView = nil
				return &searchFilteredSnap{
					openRows:       openRows,
					openByID:       openByID,
					openHasIcon:    openHasIcon,
					recentCount:    len(recentIdx),
					recentRows:     recentRows,
					recentByKey:    recentByKey,
					recentHasIcon:  recentHasIcon,
					recentDisabled: dis || !hasRestore,
				}
			}, searchFilteredEqual)
			var reveal mount.FocusReveal
			handoff := mount.HandoffOnRemoval{PreventScroll: true}
			readers.WatchChange(func() any { return filteredMemo.Get() }, func() { reveal.Refresh() })

			if st.itemsDyn {
				readers.WatchUint64(func() uint64 {
					return st.snapMemo.Get().gen
				}, func(_, _ uint64) {
					st.search.reconcileCloseFocus(st)
				})
			}

			body := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight))

			body.Children(func() {
				// Header row: search input + optional shortcut hint badge.
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceInline)).Children(func() {
					ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						hub := overlay.NewInputHub()
						hub.Wrap(func() {
							ed := input.SearchInput(st.search.querySig, input.SearchOptions{
								Label:              labelFn,
								Placeholder:        placeholderFn,
								Size:               button.Small,
								DisableEscapeClear: true,
							})
							ed.Disabled(func() bool { return st.isDisabled() })
							st.search.inputEl = ed
							handoff.Bind(ed.Element)
							ui.OnCleanup(func() {
								if st.search.inputEl == ed {
									st.search.inputEl = nil
									preedit = nil
								}
							})
							preedit = overlay.TrackPreedit(ed, hub)
							ed.OnTextKey(func(k ui.TextKey) bool {
								if preedit.Composing(k) {
									return k.Key == ui.KeyEnter || k.Key == ui.KeyEscape || k.Key == ui.KeyDown || k.Key == ui.KeyUp
								}
								return false
							})
							ed.AutoFocus(ui.FocusOptions{PreventScroll: true})
							ed.OnSubmit(func() {
								if (preedit != nil && preedit.Marked()) || (ed.Valid() && ui.Untrack(ed.Composing)) {
									return
								}
								// Peek retains the previous rows when a new source suspends.
								var ready bool
								ui.IsPending(func() { ready = filteredMemo.Get() != nil })
								if ready {
									st.search.submit(st)
								}
							})
							if st.search.core.ConsumeJustOpened() {
								ed.Focus(ui.FocusOptions{PreventScroll: true})
							}
						})
					})

					if st.searchOpts != nil && st.searchOpts.ShortcutHint != nil {
						ui.Show(func() bool { return resolveSearchShortcutHint(st.searchOpts) != "" }, func() {
							ui.Box().Style(
								s.MaxWidth(tabSearchPopoverWidth/3), s.MinWidth(0),
								s.Padding(theme.SpaceHairline, theme.SpaceInline),
								s.BorderWidth(theme.BorderWidthBase),
								s.Radius(func() float32 { return st.tokens.Get().Radius.Small }),
								paintutil.SurfaceInset(st.tokens),
								paintutil.BorderSubtle(st.tokens),
							).AccessHidden(true).Children(func() {
								ui.Text(func() string {
									return resolveSearchShortcutHint(st.searchOpts)
								}).Style(
									s.SingleLine(true), s.MinWidth(0), s.Ellipsis("…"),
									paintutil.MicroCaption(st.tokens),
								)
							})
						})
					}
				})

				// Empty state when neither open tabs nor recently closed entries match.
				ui.Show(func() bool {
					fs := filteredMemo.Get()
					return len(fs.openRows) == 0 && fs.recentCount == 0
				}, func() {
					ui.Box().Style(
						s.Width(s.Fill),
						s.Padding(theme.SpaceGroup, theme.SpaceTight),
						s.Align(s.Center),
						s.Justify(s.Center),
					).Children(func() {
						ui.Text(i18n.Live(st.c, "tabsSearchNoMatches")).
							Role(ui.RoleStatus).
							Style(paintutil.Caption(st.tokens))
					})
				})

				// Open tabs section.
				openIDs := readers.MemoFunc(func() []string {
					rows := filteredMemo.Get().openRows
					ids := make([]string, len(rows))
					for i, it := range rows {
						ids[i] = it.ID
					}
					return ids
				}, slices.Equal)

				ui.Show(func() bool {
					return len(filteredMemo.Get().openRows) > 0
				}, func() {
					ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(func() {
						ui.Row().Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.Align(s.Center),
							s.Padding(theme.SpaceHairline, theme.SpaceInline),
							s.Gap(theme.SpaceInline),
						).Children(func() {
							ui.Text(i18n.Live(st.c, "tabsSearchOpen")).Style(
								s.Grow(1),
								s.MinWidth(0),
								s.SingleLine(true),
								s.Ellipsis("…"),
								s.FontWeight(s.Semibold),
								paintutil.Caption(st.tokens),
							)
							ui.Text(func() string {
								return strconv.Itoa(len(filteredMemo.Get().openRows))
							}).Style(
								s.NoShrink(true),
								s.SingleLine(true),
								s.FontFeatures("tnum"),
								paintutil.MicroCaption(st.tokens),
							).AccessHidden(true)
						})

						ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
							ui.For(openIDs.Get, func(id string) string { return id }, func(id string) {
								renderTabSearchOpenRow(st, &reveal, &handoff, filteredMemo, id)
							})
						})
					})
				})

				// Section divider between open tabs and recently closed.
				ui.Show(func() bool {
					fs := filteredMemo.Get()
					return len(fs.openRows) > 0 && fs.recentCount > 0
				}, func() {
					divider.Divider(divider.Options{Hairline: true, Decorative: true})
				})

				// Recently closed section.
				recentKeys := readers.MemoFunc(func() []string {
					rows := filteredMemo.Get().recentRows
					keys := make([]string, len(rows))
					for i, r := range rows {
						keys[i] = r.key
					}
					return keys
				}, slices.Equal)

				ui.Show(func() bool {
					return filteredMemo.Get().recentCount > 0
				}, func() {
					ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(func() {
						recentTitleFn := i18n.Live(st.c, "tabsSearchRecentlyClosed")
						toggleBtn := button.Button(recentTitleFn, button.Options{
							Style: button.Style{
								Variant: button.Quiet,
								Size:    button.Compact,
							},
							Content: func() {
								ui.DynamicOn(func() uint8 {
									var k uint8
									if st.search.recentExpSig.Get() {
										k |= 1
									}
									if st.dirReader.Get() == ui.RightToLeft {
										k |= 2
									}
									return k
								}, func(k uint8) {
									chevron := icons.ChevronRight()
									if k&2 != 0 {
										chevron = icons.ChevronLeft()
									}
									if k&1 != 0 {
										chevron = icons.ChevronDown()
									}
									ui.Icon(chevron).Style(
										s.Width(theme.IconMicro),
										s.Height(theme.IconMicro),
										s.NoShrink(true),
										paintutil.MutedText(st.tokens),
									).AccessHidden(true)
								})
								ui.Text(recentTitleFn).Style(
									s.Grow(1),
									s.MinWidth(0),
									s.SingleLine(true),
									s.Ellipsis("…"),
									s.FontWeight(s.Semibold),
									paintutil.Caption(st.tokens),
								).AccessHidden(true)
								ui.Text(func() string {
									return strconv.Itoa(filteredMemo.Get().recentCount)
								}).Style(
									s.NoShrink(true),
									s.FontFeatures("tnum"),
									paintutil.MicroCaption(st.tokens),
								).AccessHidden(true)
							},
						}).Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.Justify(s.Start),
							s.Padding(0, theme.SpaceInline),
						).Expanded(st.search.recentExpSig)

						reveal.Track(toggleBtn)
						handoff.Watch(toggleBtn)
						st.bindButtonClick(toggleBtn, func() bool { return st.isDisabledPeek() }, func() {
							st.search.core.ToggleRecentExpanded()
							st.search.recentExpSig.Set(st.search.core.RecentExpanded())
						})

						ui.Show(st.search.recentExpSig, func() {
							ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
								ui.For(recentKeys.Get, func(k string) string { return k }, func(rowKey string) {
									renderTabSearchRecentRow(st, &reveal, &handoff, filteredMemo, rowKey)
								})
							})
						})
					})
				})
			})
		})
	})
}

func (s *searchFilteredSnap) openItem(id string) (Item, bool) {
	if i, ok := s.openByID[id]; ok {
		return s.openRows[i], true
	}
	return Item{}, false
}

func (s *searchFilteredSnap) recentEntry(key string) (TabSearchEntry, bool) {
	if i, ok := s.recentByKey[key]; ok {
		return s.recentRows[i].entry, true
	}
	return TabSearchEntry{}, false
}

func renderTabSearchOpenRow(st *tabsState, reveal *mount.FocusReveal, handoff *mount.HandoffOnRemoval, filteredMemo ui.Reader[*searchFilteredSnap], id string) {
	itemMemo := ui.NewMemoFunc(func() *Item {
		it, _ := filteredMemo.Get().openItem(id)
		return &it
	}, func(a, b *Item) bool {
		return sameTabMetadata(*a, *b)
	})

	isActiveMemo := ui.NewMemo(func() bool {
		it := itemMemo.Get()
		activeID := st.selMemo.Get().id
		return activeID != "" && it.ID == activeID && !it.Disabled
	})
	isDisMemo := ui.NewMemo(func() bool {
		return itemMemo.Get().Disabled || st.isDisabled()
	})
	reserveIcon := func() bool { return filteredMemo.Get().openHasIcon }

	var rowBtn ui.Element

	row := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro))
	row.OnFocusLeave(func() {
		if st.alive {
			if _, present := st.peekSnapshot().byID[id]; present {
				st.search.core.RecordCloseAttempt("", false)
				st.search.closeRowEl = ui.Element{}
			}
		}
	})
	row.Children(func() {
		labelFn := func() string { return itemMemo.Get().Label }
		rowBtn = button.Button(labelFn, button.Options{
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Small,
				Selected: isActiveMemo.Get,
			},
			Content: func() {
				renderTabSearchLeadingIcon(func() *ui.SVG { return itemMemo.Get().Icon }, reserveIcon, func() s.Color {
					tok := st.tokens.Get()
					if isDisMemo.Get() {
						return tok.Disabled.Icon
					}
					if isActiveMemo.Get() {
						return tabMarkColor(tok, st.accent)
					}
					return tok.Text.Secondary
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHairline)).AccessHidden(true).Children(func() {
					ui.Text(labelFn).Style(
						s.SingleLine(true),
						s.Ellipsis("…"),
						paintutil.LabelSize(st.tokens),
						s.Dynamic(func() s.Attr {
							if isActiveMemo.Get() {
								return s.FontWeight(s.Semibold)
							}
							return s.FontWeight(s.Medium)
						}),
					)
					ui.Show(func() bool { return itemMemo.Get().Subtitle != "" }, func() {
						ui.Text(func() string { return itemMemo.Get().Subtitle }).Style(
							s.SingleLine(true),
							s.Ellipsis("…"),
							paintutil.CaptionSize(st.tokens),
							s.TextColor(func() s.Color {
								tok := st.tokens.Get()
								if isDisMemo.Get() {
									return tok.Disabled.Text
								}
								return tok.Text.Muted
							}),
						)
					})
				})
				ui.Show(isActiveMemo, func() {
					ui.Icon(icons.Check()).Style(
						s.Width(theme.IconSmall),
						s.Height(theme.IconSmall),
						s.NoShrink(true),
						s.TextColor(func() s.Color {
							return tabMarkColor(st.tokens.Get(), st.accent)
						}),
					).AccessHidden(true)
				})
			},
		}).Disabled(isDisMemo.Get).Style(
			s.Grow(1),
			s.Shrink(1),
			s.MinWidth(0),
			s.Justify(s.Start),
			s.Padding(theme.SpaceMicro, theme.SpaceTight),
			s.Height(func() float32 {
				if itemMemo.Get().Subtitle != "" {
					return tabSearchRowDetailHeight
				}
				return tabSearchRowHeight
			}),
		).Description(func() string {
			it := itemMemo.Get()
			return tabscore.RowDescription(it.Subtitle, it.Attention)
		})

		reveal.Track(rowBtn)
		handoff.Watch(rowBtn)
		st.bindButtonClick(rowBtn, func() bool { return isDisMemo.Peek() }, func() {
			focusVis := rowBtn.Valid() && ui.Untrack(rowBtn.FocusVisible)
			st.search.selectOpen(st, id, focusVis)
		})

		ui.Show(func() bool {
			return st.onClose != nil && itemMemo.Get().Closable
		}, func() {
			closeLabelFn := func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(st.c), "tabsClose", map[string]any{"label": itemMemo.Get().Label})
			}
			closeBtn := button.IconButton(closeLabelFn, icons.X(), button.Style{
				Variant: button.Quiet,
				Size:    button.Compact,
			}).Disabled(isDisMemo.Get).KeepFocus()
			reveal.Track(closeBtn)
			handoff.Watch(closeBtn)
			st.bindButtonClick(closeBtn, func() bool { return isDisMemo.Peek() }, func() {
				refocus := (closeBtn.Valid() && ui.Untrack(closeBtn.Focused)) ||
					(rowBtn.Valid() && ui.Untrack(rowBtn.Focused))
				st.search.closeOpen(st, id, refocus, row)
			})
		})
	})
}

func renderTabSearchRecentRow(st *tabsState, reveal *mount.FocusReveal, handoff *mount.HandoffOnRemoval, filteredMemo ui.Reader[*searchFilteredSnap], rowKey string) {
	entryMemo := ui.NewMemoFunc(func() *TabSearchEntry {
		e, _ := filteredMemo.Get().recentEntry(rowKey)
		return &e
	}, func(a, b *TabSearchEntry) bool {
		return *a == *b
	})
	isDisMemo := ui.NewMemo(func() bool {
		return filteredMemo.Get().recentDisabled
	})
	reserveIcon := func() bool { return filteredMemo.Get().recentHasIcon }

	labelFn := func() string { return entryMemo.Get().Label }
	rowBtn := button.Button(labelFn, button.Options{
		Style: button.Style{
			Variant: button.Quiet,
			Size:    button.Small,
		},
		Content: func() {
			renderTabSearchLeadingIcon(func() *ui.SVG { return entryMemo.Get().Icon }, reserveIcon, func() s.Color {
				tok := st.tokens.Get()
				if isDisMemo.Get() {
					return tok.Disabled.Icon
				}
				return tok.Text.Muted
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHairline)).AccessHidden(true).Children(func() {
				ui.Text(labelFn).Style(
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.FontWeight(s.Medium),
					paintutil.LabelSize(st.tokens),
				)
				ui.Show(func() bool { return entryMemo.Get().Subtitle != "" }, func() {
					ui.Text(func() string { return entryMemo.Get().Subtitle }).Style(
						s.SingleLine(true),
						s.Ellipsis("…"),
						paintutil.CaptionSize(st.tokens),
						s.TextColor(func() s.Color {
							tok := st.tokens.Get()
							if isDisMemo.Get() {
								return tok.Disabled.Text
							}
							return tok.Text.Muted
						}),
					)
				})
			})
		},
	}).Disabled(isDisMemo.Get).Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Justify(s.Start),
		s.Padding(theme.SpaceMicro, theme.SpaceTight),
		s.Height(func() float32 {
			if entryMemo.Get().Subtitle != "" {
				return tabSearchRowDetailHeight
			}
			return tabSearchRowHeight
		}),
	).Description(func() string {
		return entryMemo.Get().Subtitle
	})

	reveal.Track(rowBtn)
	handoff.Watch(rowBtn)
	st.bindButtonClick(rowBtn, func() bool { return isDisMemo.Peek() }, func() {
		st.search.restoreRecent(st, entryMemo.Peek().ID)
	})
}

func renderTabSearchLeadingIcon(readIcon func() *ui.SVG, readReserve func() bool, readInk func() s.Color) {
	ui.Show(func() bool {
		return readIcon() != nil || readReserve()
	}, func() {
		ui.Box().Style(
			s.Width(theme.IconSmall),
			s.Height(theme.IconSmall),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
		).AccessHidden(true).Children(func() {
			ui.DynamicOn(readIcon, func(svg *ui.SVG) {
				if svg == nil {
					return
				}
				ui.Icon(svg).Style(
					s.Width(theme.IconSmall),
					s.Height(theme.IconSmall),
					s.TextColor(readInk),
				).AccessHidden(true)
			})
		})
	})
}
