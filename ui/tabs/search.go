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
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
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
	ID, Label, Subtitle string
	Icon                *ui.SVG
}

// TabSearchOptions configures the leading tab search trigger and anchored
// search popover on Tabs. A nil Options.Search omits the trigger and shortcut.
// Optional *Func fields override their static counterparts reactively when non-nil.
type TabSearchOptions struct {
	Label               string
	LabelFunc           func() string
	Placeholder         string
	PlaceholderFunc     func() string
	ShortcutHint        string
	ShortcutHintFunc    func() string
	EnableShortcut      bool
	EnableShortcutFunc  func() bool
	RecentlyClosed      []TabSearchEntry
	RecentlyClosedFunc  func() []TabSearchEntry
	OnRestoreClosed     func(id string)
	OnRestoreClosedFunc func() func(id string)
}

func resolveSearchLabel(c *ui.Context, so *TabSearchOptions) string {
	if so != nil {
		if so.LabelFunc != nil {
			if v := so.LabelFunc(); v != "" {
				return v
			}
		} else if so.Label != "" {
			return so.Label
		}
	}
	return i18n.TextFor(i18n.ResolveLocaleIn(c), "tabsSearchLabel", nil)
}

func resolveSearchPlaceholder(c *ui.Context, so *TabSearchOptions) string {
	if so != nil {
		if so.PlaceholderFunc != nil {
			if v := so.PlaceholderFunc(); v != "" {
				return v
			}
		} else if so.Placeholder != "" {
			return so.Placeholder
		}
	}
	return i18n.TextFor(i18n.ResolveLocaleIn(c), "tabsSearchPlaceholder", nil)
}

func resolveSearchShortcutHint(so *TabSearchOptions) string {
	if so == nil {
		return ""
	}
	if so.ShortcutHintFunc != nil {
		return so.ShortcutHintFunc()
	}
	return so.ShortcutHint
}

func resolveSearchEnableShortcut(so *TabSearchOptions) bool {
	if so == nil {
		return false
	}
	if so.EnableShortcutFunc != nil {
		return so.EnableShortcutFunc()
	}
	return so.EnableShortcut
}

func resolveSearchRecent(so *TabSearchOptions) []TabSearchEntry {
	if so == nil {
		return nil
	}
	if so.RecentlyClosedFunc != nil {
		return so.RecentlyClosedFunc()
	}
	return so.RecentlyClosed
}

func resolveSearchRestore(so *TabSearchOptions) func(id string) {
	if so == nil {
		return nil
	}
	if so.OnRestoreClosedFunc != nil {
		return so.OnRestoreClosedFunc()
	}
	return so.OnRestoreClosed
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
	core         tabscore.SearchState
	openSig      *ui.Signal[bool]
	querySig     *ui.Signal[string]
	recentExpSig *ui.Signal[bool]
	triggerSig   *ui.Signal[ui.Element]
	inputEl      *ui.TextInputElement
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
	h.inputEl = nil
}

func (h *tabSearchHost) syncCoreOpenQuery() {
	h.core.Open = h.openSig.Peek()
	h.core.Query = h.querySig.Peek()
}

func (h *tabSearchHost) open(st *tabsState) {
	if st == nil || !st.alive || st.isDisabledPeek() || st.c.WindowHidden().Peek() {
		return
	}
	if ui.Untrack(st.readSearch) == nil {
		return
	}
	h.core.OpenPopover()
	if h.querySig.Peek() != "" {
		h.querySig.Set("")
	}
	if !h.openSig.Peek() {
		h.openSig.Set(true)
	}
	if h.inputEl != nil && h.inputEl.Valid() {
		h.inputEl.Focus(ui.FocusOptions{PreventScroll: true})
	}
}

func (h *tabSearchHost) close(st *tabsState, focusTrigger bool) {
	h.core.ClosePopover()
	if h.querySig.Peek() != "" {
		h.querySig.Set("")
	}
	if h.openSig.Peek() {
		h.openSig.Set(false)
	}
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
	h.inputEl = nil
}

func (h *tabSearchHost) selectOpen(st *tabsState, id string) {
	if st == nil || !st.alive {
		return
	}
	if st.probe.IsDisabledSync() {
		h.reset()
		return
	}
	h.syncCoreOpenQuery()
	items := st.liveItemsPeek()
	if !tabscore.CanSelectSearchOpen(&h.core, tabItemList(items), id, st.isDisabledPeek()) {
		return
	}
	st.stripState.MarkRevealForID(id, true)
	h.core.RecordFocusSelected(id)
	h.close(st, false)
	st.activateUserSelection(id, true)
}

func (h *tabSearchHost) closeOpen(st *tabsState, id string, refocus bool) {
	if st == nil || !st.alive {
		return
	}
	if st.probe.IsDisabledSync() {
		h.reset()
		return
	}
	h.syncCoreOpenQuery()
	items := st.liveItemsPeek()
	if !tabscore.CanCloseSearchOpen(&h.core, tabItemList(items), id, st.isDisabledPeek(), st.onClose != nil) {
		return
	}
	h.core.RecordCloseAttempt(id, refocus)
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
		if h.inputEl != nil && h.inputEl.Valid() {
			h.inputEl.Focus(ui.FocusOptions{PreventScroll: true})
		}
	}
}

func (h *tabSearchHost) restoreRecent(st *tabsState, id string) {
	if st == nil || !st.alive {
		return
	}
	if st.probe.IsDisabledSync() {
		h.reset()
		return
	}
	so := ui.Untrack(st.readSearch)
	if so == nil {
		return
	}
	recent := ui.Untrack(func() []TabSearchEntry { return resolveSearchRecent(so) })
	restore := ui.Untrack(func() func(string) { return resolveSearchRestore(so) })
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
	if st.probe.IsDisabledSync() {
		h.reset()
		return
	}
	so := ui.Untrack(st.readSearch)
	var recent []TabSearchEntry
	hasRestore := false
	if so != nil {
		recent = ui.Untrack(func() []TabSearchEntry { return resolveSearchRecent(so) })
		hasRestore = ui.Untrack(func() func(string) { return resolveSearchRestore(so) }) != nil
	}
	h.syncCoreOpenQuery()
	items := st.liveItemsPeek()
	kind, id := tabscore.ResolveSearchSubmit(&h.core, tabItemList(items), recentEntryList(recent), st.isDisabledPeek(), hasRestore)
	switch kind {
	case tabscore.SearchSubmitOpen:
		h.selectOpen(st, id)
	case tabscore.SearchSubmitRecent:
		h.restoreRecent(st, id)
	}
}

func renderTabSearchTrigger(st *tabsState) {
	labelFn := func() string {
		return resolveSearchLabel(st.c, st.readSearch())
	}

	mountTrigger := func(compact, shortcut bool) {
		size := button.Small
		if compact {
			size = button.Compact
		}
		btn := button.Button(labelFn, button.Options{
			Icon: icons.ChevronDown(),
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         size,
				IconOnly:     true,
				SelectedFunc: st.search.openSig.Get,
				DisabledFunc: st.isDisabled,
				ReduceMotion: true,
			},
		}).HasPopup(ui.PopupDialog).Expanded(st.search.openSig)

		btn.Style(s.NoShrink(true), s.Dynamic(func() s.Attr {
			if st.readCompact() {
				return s.Margin(0)
			}
			if st.dirReader.Get() == ui.RightToLeft {
				return s.Margin(0, 4, 0, 0)
			}
			return s.Margin(0, 0, 0, 4)
		}))

		applyFocusRing := func(v Variant) {
			if !btn.Valid() {
				return
			}
			if v != Deck {
				btn.FocusRingOffset(-2)
			} else {
				btn.FocusRingOffset(st.tokens.Peek().Focus.Offset)
			}
		}
		applyFocusRing(ui.Untrack(st.readVariant))
		if st.variantDyn {
			readers.WatchSnapshot(st.readVariant, func(next, _ Variant) {
				applyFocusRing(next)
			})
		}

		if shortcut && btn.Valid() {
			btn.KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyA)
		}

		guard := attachPressReleaseGuard(btn, st.probe, st.isDisabledPeek)
		btn.OnClick(func() {
			if !guard.AllowClick() {
				return
			}
			st.search.toggle(st)
		})

		st.searchTriggerEl = btn
		st.search.triggerSig.Set(btn)
		ui.OnCleanup(func() {
			if st.searchTriggerEl == btn {
				st.searchTriggerEl = ui.Element{}
			}
			if st.search.triggerSig.Peek() == btn {
				st.search.triggerSig.Set(ui.Element{})
			}
		})
	}

	soInit := ui.Untrack(st.readSearch)
	shortcutDyn := st.searchDyn || (soInit != nil && soInit.EnableShortcutFunc != nil)
	if st.compactDyn || shortcutDyn {
		type triggerKey struct {
			compact  bool
			shortcut bool
		}
		mount.Keyed(func() triggerKey {
			return triggerKey{
				compact:  st.readCompact(),
				shortcut: resolveSearchEnableShortcut(st.readSearch()),
			}
		}, func(k triggerKey) {
			mountTrigger(k.compact, k.shortcut)
		})
	} else {
		mountTrigger(st.initCompact, resolveSearchEnableShortcut(soInit))
	}
}

type searchFilteredSnap struct {
	openRows       []Item
	openHasIcon    bool
	recentRows     []searchRecentRow
	recentHasIcon  bool
	recentDisabled bool
	query          string
}

type searchRecentRow struct {
	key   string
	entry TabSearchEntry
}

func searchFilteredEqual(a, b searchFilteredSnap) bool {
	if a.query != b.query ||
		a.openHasIcon != b.openHasIcon ||
		a.recentHasIcon != b.recentHasIcon ||
		a.recentDisabled != b.recentDisabled ||
		len(a.openRows) != len(b.openRows) ||
		len(a.recentRows) != len(b.recentRows) {
		return false
	}
	for i := range a.openRows {
		if a.openRows[i].ID != b.openRows[i].ID ||
			a.openRows[i].Label != b.openRows[i].Label ||
			a.openRows[i].Subtitle != b.openRows[i].Subtitle ||
			a.openRows[i].Icon != b.openRows[i].Icon ||
			a.openRows[i].Disabled != b.openRows[i].Disabled ||
			a.openRows[i].Closable != b.openRows[i].Closable ||
			a.openRows[i].Attention != b.openRows[i].Attention {
			return false
		}
	}
	for i := range a.recentRows {
		if a.recentRows[i] != b.recentRows[i] {
			return false
		}
	}
	return true
}

func mountTabSearchPopover(st *tabsState) {
	labelFn := func() string {
		return resolveSearchLabel(st.c, st.readSearch())
	}
	placeholderFn := func() string {
		return resolveSearchPlaceholder(st.c, st.readSearch())
	}

	surface.PopoverWith(ui.Element{}, st.search.openSig, surface.PopoverOptions{
		Placement:    surface.PlacementAuto,
		Width:        tabSearchPopoverWidth,
		MaxHeight:    tabSearchPopoverMaxHeight,
		Padding:      theme.SpaceTight,
		Gap:          theme.SpaceTight,
		Role:         ui.RoleDialog,
		LabelFunc:    labelFn,
		AnchorReader: st.search.triggerSig,
		DisabledFunc: func() bool {
			return st.isDisabled() || st.readSearch() == nil || st.c.WindowHidden().Get()
		},
		OnDismiss: func() {
			// Outside click / window dismiss closes the popover and clears
			// transient search state without stealing focus from an outside target.
			st.search.close(st, false)
		},
	}, func() {
		filteredMemo := ui.NewMemoFunc(func() searchFilteredSnap {
			so := st.readSearch()
			snap := st.snapMemo.Get()
			q := st.search.querySig.Get()
			dis := st.isDisabled()
			var recent []TabSearchEntry
			var hasRestore bool
			if so != nil {
				recent = resolveSearchRecent(so)
				hasRestore = resolveSearchRestore(so) != nil
			}
			st.search.core.Open = true
			st.search.core.Query = q
			openIdx, openHasIcon := tabscore.FilterOpenTabs(&st.search.core, tabItemList(snap.list))
			recentIdx, recentHasIcon := tabscore.FilterRecentEntries(&st.search.core, recentEntryList(recent))

			var openRows []Item
			if len(openIdx) > 0 {
				openRows = make([]Item, len(openIdx))
				for i, idx := range openIdx {
					openRows[i] = snap.list[idx]
				}
			}
			var recentRows []searchRecentRow
			if len(recentIdx) > 0 {
				st.search.core.PrepareRecentKeys(len(recentIdx))
				recentRows = make([]searchRecentRow, len(recentIdx))
				rlist := recentEntryList(recent)
				for pos, idx := range recentIdx {
					recentRows[pos] = searchRecentRow{
						key:   tabscore.RecentRowKey(&st.search.core, rlist, recentIdx, pos),
						entry: recent[idx],
					}
				}
				st.search.core.FinishRecentKeys()
			}
			return searchFilteredSnap{
				openRows:       openRows,
				openHasIcon:    openHasIcon,
				recentRows:     recentRows,
				recentHasIcon:  recentHasIcon,
				recentDisabled: dis || !hasRestore,
				query:          q,
			}
		}, searchFilteredEqual)

		if st.itemsDyn {
			ui.WatchFunc(func() []Item {
				return st.snapMemo.Get().list
			}, func(_, _ []Item) {
				st.search.reconcileCloseFocus(st)
			}, tabItemsEqual)
		}

		var preedit *overlay.PreeditTracker

		body := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight))
		body.OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEscape && k.Mods == 0 {
				if (preedit != nil && preedit.Marked()) || (st.search.inputEl != nil && st.search.inputEl.Valid() && ui.Untrack(st.search.inputEl.Composing)) {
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
				st.search.close(st, true)
				return true
			}
			if k.Key == ui.KeyA && (k.Mods == ui.Ctrl|ui.Shift || k.Mods == ui.Super|ui.Shift) {
				if st.c.FocusTakesText() {
					return false
				}
				so := ui.Untrack(st.readSearch)
				if so != nil && ui.Untrack(func() bool { return resolveSearchEnableShortcut(so) }) {
					st.search.close(st, true)
					return true
				}
			}
			return false
		})

		body.Children(func() {
			// Header row: search input + optional shortcut hint badge.
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceInline)).Children(func() {
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					hub := overlay.NewInputHub()
					hub.Wrap(func() {
						ed := input.SearchInput(st.search.querySig, input.SearchOptions{
							LabelFunc:          labelFn,
							PlaceholderFunc:    placeholderFn,
							Size:               button.Small,
							DisableEscapeClear: true,
							DisabledFunc:       st.isDisabled,
							ReduceMotion:       true,
						})
						st.search.inputEl = ed
						ui.OnCleanup(func() {
							if st.search.inputEl == ed {
								st.search.inputEl = nil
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
							st.search.submit(st)
						})
						if st.search.core.ConsumeJustOpened() {
							ed.Focus(ui.FocusOptions{PreventScroll: true})
						}
					})
				})

				hintMemo := ui.NewMemo(func() string {
					return resolveSearchShortcutHint(st.readSearch())
				})
				ui.Show(func() bool { return hintMemo.Get() != "" }, func() {
					ui.Box().Style(
						s.NoShrink(true),
						s.Padding(theme.SpaceHairline, theme.SpaceInline),
						s.BorderWidth(theme.BorderWidthBase),
						s.Dynamic(func() s.Attr {
							tok := st.tokens.Get()
							return s.Of(
								s.Radius(tok.Radius.Small),
								s.Background(tok.Surface.Inset),
								s.BorderColor(tok.Border.Subtle),
							)
						}),
					).AccessHidden(true).Children(func() {
						ui.Text(hintMemo).Style(
							s.SingleLine(true),
							s.Dynamic(func() s.Attr {
								tok := st.tokens.Get()
								return s.Of(
									s.FontSize(tok.Typography.Micro),
									s.TextColor(tok.Text.Muted),
								)
							}),
						)
					})
				})
			})

			// Empty state when neither open tabs nor recently closed entries match.
			isEmpty := ui.NewMemo(func() bool {
				fs := filteredMemo.Get()
				return len(fs.openRows) == 0 && len(fs.recentRows) == 0
			})
			ui.Show(isEmpty, func() {
				ui.Box().Style(
					s.Width(s.Fill),
					s.Padding(theme.SpaceGroup, theme.SpaceTight),
					s.Align(s.Center),
					s.Justify(s.Center),
				).Children(func() {
					ui.Text(func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(st.c), "tabsSearchNoMatches", nil)
					}).Role(ui.RoleStatus).Style(s.Dynamic(func() s.Attr {
						tok := st.tokens.Get()
						return s.Of(
							s.FontSize(tok.Typography.Caption),
							s.TextColor(tok.Text.Muted),
						)
					}))
				})
			})

			// Open tabs section.
			hasOpen := ui.NewMemo(func() bool {
				return len(filteredMemo.Get().openRows) > 0
			})
			openIDs := ui.NewMemoFunc(func() []string {
				rows := filteredMemo.Get().openRows
				if len(rows) == 0 {
					return nil
				}
				ids := make([]string, len(rows))
				for i, it := range rows {
					ids[i] = it.ID
				}
				return ids
			}, slices.Equal)

			ui.Show(hasOpen, func() {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(func() {
					ui.Row().Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.Align(s.Center),
						s.Padding(theme.SpaceHairline, theme.SpaceInline),
						s.Gap(theme.SpaceInline),
					).Children(func() {
						ui.Text(func() string {
							return i18n.TextFor(i18n.ResolveLocaleIn(st.c), "tabsSearchOpen", nil)
						}).Style(
							s.Grow(1),
							s.MinWidth(0),
							s.SingleLine(true),
							s.Ellipsis("…"),
							s.FontWeight(s.Semibold),
							s.Dynamic(func() s.Attr {
								tok := st.tokens.Get()
								return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
							}),
						)
						ui.Text(func() string {
							return strconv.Itoa(len(filteredMemo.Get().openRows))
						}).Style(
							s.NoShrink(true),
							s.SingleLine(true),
							s.FontFeatures("tnum"),
							s.Dynamic(func() s.Attr {
								tok := st.tokens.Get()
								return s.Of(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Muted))
							}),
						).AccessHidden(true)
					})

					ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
						ui.For(openIDs, func(id string) string { return id }, func(id string) {
							renderTabSearchOpenRow(st, filteredMemo, id)
						})
					})
				})
			})

			// Section divider between open tabs and recently closed.
			bothSections := ui.NewMemo(func() bool {
				fs := filteredMemo.Get()
				return len(fs.openRows) > 0 && len(fs.recentRows) > 0
			})
			ui.Show(bothSections, func() {
				divider.Divider(divider.Options{Hairline: true, Decorative: true})
			})

			// Recently closed section.
			hasRecent := ui.NewMemo(func() bool {
				return len(filteredMemo.Get().recentRows) > 0
			})
			recentKeys := ui.NewMemoFunc(func() []string {
				rows := filteredMemo.Get().recentRows
				if len(rows) == 0 {
					return nil
				}
				keys := make([]string, len(rows))
				for i, r := range rows {
					keys[i] = r.key
				}
				return keys
			}, slices.Equal)

			ui.Show(hasRecent, func() {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(func() {
					recentTitleFn := func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(st.c), "tabsSearchRecentlyClosed", nil)
					}
					toggleBtn := button.Button(recentTitleFn, button.Options{
						Style: button.Style{
							Variant:      button.Quiet,
							Size:         button.Compact,
							ReduceMotion: true,
						},
						Content: func() {
							ui.DynamicOn(func() [2]bool {
								return [2]bool{st.search.recentExpSig.Get(), st.dirReader.Get() == ui.RightToLeft}
							}, func(k [2]bool) {
								chevron := icons.ChevronRight()
								if k[1] {
									chevron = icons.ChevronLeft()
								}
								if k[0] {
									chevron = icons.ChevronDown()
								}
								ui.Icon(chevron).Style(
									s.Width(theme.IconMicro),
									s.Height(theme.IconMicro),
									s.NoShrink(true),
									s.Dynamic(func() s.Attr {
										return s.TextColor(st.tokens.Get().Text.Muted)
									}),
								).AccessHidden(true)
							})
							ui.Text(recentTitleFn).Style(
								s.Grow(1),
								s.MinWidth(0),
								s.SingleLine(true),
								s.Ellipsis("…"),
								s.FontWeight(s.Semibold),
								s.Dynamic(func() s.Attr {
									tok := st.tokens.Get()
									return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
								}),
							).AccessHidden(true)
							ui.Text(func() string {
								return strconv.Itoa(len(filteredMemo.Get().recentRows))
							}).Style(
								s.NoShrink(true),
								s.FontFeatures("tnum"),
								s.Dynamic(func() s.Attr {
									tok := st.tokens.Get()
									return s.Of(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Muted))
								}),
							).AccessHidden(true)
						},
					}).Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.Justify(s.Start),
						s.Padding(0, theme.SpaceInline),
					).Expanded(st.search.recentExpSig)

					toggleBtn.OnClick(func() {
						st.search.core.ToggleRecentExpanded()
						st.search.recentExpSig.Set(st.search.core.RecentExpanded())
					})

					ui.Show(st.search.recentExpSig, func() {
						ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
							ui.For(recentKeys, func(k string) string { return k }, func(rowKey string) {
								renderTabSearchRecentRow(st, filteredMemo, rowKey)
							})
						})
					})
				})
			})
		})
	})
}

func findOpenSearchItem(rows []Item, id string) (Item, bool) {
	for i := range rows {
		if rows[i].ID == id {
			return rows[i], true
		}
	}
	return Item{}, false
}

func findRecentSearchRow(rows []searchRecentRow, key string) (TabSearchEntry, bool) {
	for i := range rows {
		if rows[i].key == key {
			return rows[i].entry, true
		}
	}
	return TabSearchEntry{}, false
}

func renderTabSearchOpenRow(st *tabsState, filteredMemo *ui.Memo[searchFilteredSnap], id string) {
	itemMemo := ui.NewMemoFunc(func() Item {
		it, _ := findOpenSearchItem(filteredMemo.Get().openRows, id)
		return it
	}, func(a, b Item) bool {
		return a.ID == b.ID &&
			a.Label == b.Label &&
			a.Subtitle == b.Subtitle &&
			a.Icon == b.Icon &&
			a.Disabled == b.Disabled &&
			a.Closable == b.Closable &&
			a.Attention == b.Attention
	})

	isActiveMemo := ui.NewMemo(func() bool {
		it := itemMemo.Get()
		activeID := st.selMemo.Get().id
		return activeID != "" && it.ID == activeID && !it.Disabled
	})
	isDisMemo := ui.NewMemo(func() bool {
		return itemMemo.Get().Disabled || st.isDisabled()
	})
	reserveIconMemo := ui.NewMemo(func() bool {
		return filteredMemo.Get().openHasIcon
	})

	var rowBtn ui.Element

	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
		labelFn := func() string { return itemMemo.Get().Label }
		rowBtn = button.Button(labelFn, button.Options{
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				SelectedFunc: isActiveMemo.Get,
				DisabledFunc: isDisMemo.Get,
				ReduceMotion: true,
			},
			Content: func() {
				renderTabSearchLeadingIcon(st, func() *ui.SVG { return itemMemo.Get().Icon }, reserveIconMemo.Get, func() s.Color {
					tok := st.tokens.Get()
					if isDisMemo.Get() {
						return tok.Disabled.Icon
					}
					if isActiveMemo.Get() {
						return tabMark(*tok, st.readAccent())
					}
					return tok.Text.Secondary
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHairline)).AccessHidden(true).Children(func() {
					ui.Text(labelFn).Style(
						s.SingleLine(true),
						s.Ellipsis("…"),
						s.Dynamic(func() s.Attr {
							tok := st.tokens.Get()
							w := s.Medium
							if isActiveMemo.Get() {
								w = s.Semibold
							}
							return s.Of(s.FontSize(tok.Typography.Label), s.FontWeight(w))
						}),
					)
					ui.Show(func() bool { return itemMemo.Get().Subtitle != "" }, func() {
						ui.Text(func() string { return itemMemo.Get().Subtitle }).Style(
							s.SingleLine(true),
							s.Ellipsis("…"),
							s.Dynamic(func() s.Attr {
								tok := st.tokens.Get()
								ink := tok.Text.Muted
								if isDisMemo.Get() {
									ink = tok.Disabled.Text
								}
								return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(ink))
							}),
						)
					})
				})
				ui.Show(isActiveMemo, func() {
					ui.Icon(icons.Check()).Style(
						s.Width(theme.IconSmall),
						s.Height(theme.IconSmall),
						s.NoShrink(true),
						s.Dynamic(func() s.Attr {
							tok := st.tokens.Get()
							return s.TextColor(tabMark(*tok, st.readAccent()))
						}),
					).AccessHidden(true)
				})
			},
		}).Style(
			s.Grow(1),
			s.Shrink(1),
			s.MinWidth(0),
			s.Justify(s.Start),
			s.Padding(theme.SpaceMicro, theme.SpaceTight),
			s.Dynamic(func() s.Attr {
				if itemMemo.Get().Subtitle != "" {
					return s.Height(tabSearchRowDetailHeight)
				}
				return s.Height(tabSearchRowHeight)
			}),
		).Description(func() string {
			it := itemMemo.Get()
			return tabscore.RowDescription(it.Subtitle, it.Attention)
		})

		rowGuard := attachPressReleaseGuard(rowBtn, st.probe, isDisMemo.Peek)
		rowBtn.OnClick(func() {
			if !rowGuard.AllowClick() {
				return
			}
			st.search.selectOpen(st, id)
		})

		showClose := ui.NewMemo(func() bool {
			return st.onClose != nil && itemMemo.Get().Closable
		})
		ui.Show(showClose, func() {
			closeLabelFn := func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(st.c), "tabsClose", map[string]any{"label": itemMemo.Get().Label})
			}
			closeBtn := button.IconButton(closeLabelFn, icons.X(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				DisabledFunc: isDisMemo.Get,
				ReduceMotion: true,
			}).KeepFocus()
			closeGuard := attachPressReleaseGuard(closeBtn, st.probe, isDisMemo.Peek)
			closeBtn.OnClick(func() {
				if !closeGuard.AllowClick() {
					return
				}
				refocus := (closeBtn.Valid() && ui.Untrack(closeBtn.Focused)) ||
					(rowBtn.Valid() && ui.Untrack(rowBtn.Focused))
				st.search.closeOpen(st, id, refocus)
			})
		})
	})
}

func renderTabSearchRecentRow(st *tabsState, filteredMemo *ui.Memo[searchFilteredSnap], rowKey string) {
	entryMemo := ui.NewMemo(func() TabSearchEntry {
		e, _ := findRecentSearchRow(filteredMemo.Get().recentRows, rowKey)
		return e
	})
	isDisMemo := ui.NewMemo(func() bool {
		return filteredMemo.Get().recentDisabled
	})
	reserveIconMemo := ui.NewMemo(func() bool {
		return filteredMemo.Get().recentHasIcon
	})

	labelFn := func() string { return entryMemo.Get().Label }
	rowBtn := button.Button(labelFn, button.Options{
		Style: button.Style{
			Variant:      button.Quiet,
			Size:         button.Small,
			DisabledFunc: isDisMemo.Get,
			ReduceMotion: true,
		},
		Content: func() {
			renderTabSearchLeadingIcon(st, func() *ui.SVG { return entryMemo.Get().Icon }, reserveIconMemo.Get, func() s.Color {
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
					s.Dynamic(func() s.Attr {
						return s.FontSize(st.tokens.Get().Typography.Label)
					}),
				)
				ui.Show(func() bool { return entryMemo.Get().Subtitle != "" }, func() {
					ui.Text(func() string { return entryMemo.Get().Subtitle }).Style(
						s.SingleLine(true),
						s.Ellipsis("…"),
						s.Dynamic(func() s.Attr {
							tok := st.tokens.Get()
							ink := tok.Text.Muted
							if isDisMemo.Get() {
								ink = tok.Disabled.Text
							}
							return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(ink))
						}),
					)
				})
			})
		},
	}).Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Justify(s.Start),
		s.Padding(theme.SpaceMicro, theme.SpaceTight),
		s.Dynamic(func() s.Attr {
			if entryMemo.Get().Subtitle != "" {
				return s.Height(tabSearchRowDetailHeight)
			}
			return s.Height(tabSearchRowHeight)
		}),
	).Description(func() string {
		return entryMemo.Get().Subtitle
	})

	rowGuard := attachPressReleaseGuard(rowBtn, st.probe, isDisMemo.Peek)
	rowBtn.OnClick(func() {
		if !rowGuard.AllowClick() {
			return
		}
		st.search.restoreRecent(st, entryMemo.Peek().ID)
	})
}

func renderTabSearchLeadingIcon(st *tabsState, readIcon func() *ui.SVG, readReserve func() bool, readInk func() s.Color) {
	showSlot := ui.NewMemo(func() bool {
		return readIcon() != nil || readReserve()
	})
	ui.Show(showSlot, func() {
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
					s.Dynamic(func() s.Attr {
						return s.TextColor(readInk())
					}),
				).AccessHidden(true)
			})
		})
	})
}
