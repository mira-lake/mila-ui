package tabs

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tabscore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
type TabSearchOptions struct {
	Label           string
	Placeholder     string
	ShortcutHint    string
	EnableShortcut  bool
	RecentlyClosed  []TabSearchEntry
	OnRestoreClosed func(id string)
}

type tabSearchHost struct {
	core    tabscore.SearchState
	trigger *ui.Handle
	input   *ui.Handle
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

func openTabSearch(local *tabsLocal) {
	local.search.core.OpenPopover()
}

func closeTabSearch(c *ui.Context, local *tabsLocal, focusTrigger bool) {
	local.search.core.ClosePopover()
	if focusTrigger && local.search.trigger != nil {
		local.search.trigger.Focus(c)
	}
}

func toggleTabSearch(local *tabsLocal) {
	local.search.core.TogglePopover()
}

func resetTabSearch(local *tabsLocal) {
	local.search.core.Reset()
}

func tabSearchLabel(c *ui.Context, so *TabSearchOptions) string {
	if so != nil && so.Label != "" {
		return so.Label
	}
	return i18n.Text(c, "tabsSearchLabel", nil)
}

func tabSearchPlaceholder(c *ui.Context, so *TabSearchOptions) string {
	if so != nil && so.Placeholder != "" {
		return so.Placeholder
	}
	return i18n.Text(c, "tabsSearchPlaceholder", nil)
}

func renderTabSearchTrigger(c *ui.Context, local *tabsLocal, o Options, rtl bool) ui.Element {
	size := button.Small
	if o.Compact {
		size = button.Compact
	}
	label := tabSearchLabel(c, o.Search)
	c.Key("tab-search-trigger")
	btn := button.IconButton(c, label, icons.ChevronDown(), button.Style{
		Variant:      button.Quiet,
		Size:         size,
		Selected:     local.search.core.Open,
		ReduceMotion: true,
	}).Bind(local.search.trigger).
		Shrink(0).
		HasPopup(ui.PopupDialog).
		Expanded(local.search.core.Open).
		OnClick(func() { toggleTabSearch(local) })
	if o.Search.EnableShortcut {
		btn.KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyA)
	}
	if !o.Compact {
		if rtl {
			btn.Margin(0, 4, 0, 0)
		} else {
			btn.Margin(0, 0, 0, 4)
		}
	}
	if o.Variant != Deck {
		btn.FocusRingOffset(-2)
	}
	return btn
}

func bindTabSearchShortcut(scope ui.Element, fn func()) {
	scope.OnShortcut(ui.Ctrl|ui.Shift, ui.KeyA, fn).
		OnShortcut(ui.Super|ui.Shift, ui.KeyA, fn)
}

// tabSearchActionEnv is allocated once per open popover frame so row closures
// capture only an immutable string ID and re-validate live items, live search
// options (RecentlyClosed and OnRestoreClosed), and the active search query on
// dispatch.
type tabSearchActionEnv struct {
	local      *tabsLocal
	selectedID *string
	items      []Item
	search     *TabSearchOptions
	disabled   bool
	onSelect   func(string)
	onClose    func(string)
}

func (e *tabSearchActionEnv) selectOpen(id string) {
	if !tabscore.CanSelectSearchOpen(&e.local.search.core, tabItemList(e.items), id, e.disabled) {
		return
	}
	*e.selectedID = id
	e.local.stripState.MarkRevealForID(id, true)
	e.local.search.core.RecordFocusSelected(id)
	e.local.search.core.ClosePopover()
	if e.onSelect != nil {
		e.onSelect(id)
	}
}

func (e *tabSearchActionEnv) closeOpen(id string, refocus bool) {
	if !tabscore.CanCloseSearchOpen(&e.local.search.core, tabItemList(e.items), id, e.disabled, e.onClose != nil) {
		return
	}
	e.local.search.core.RecordCloseAttempt(id, refocus)
	e.onClose(id)
}

func (e *tabSearchActionEnv) restoreRecent(id string) {
	if e.search == nil {
		return
	}
	restore := e.search.OnRestoreClosed
	if !tabscore.CanRestoreSearchRecent(&e.local.search.core, recentEntryList(e.search.RecentlyClosed), id, e.disabled, restore != nil) {
		return
	}
	e.local.search.core.ClosePopover()
	restore(id)
}

func (e *tabSearchActionEnv) submit() {
	var recent []TabSearchEntry
	hasRestore := false
	if e.search != nil {
		recent = e.search.RecentlyClosed
		hasRestore = e.search.OnRestoreClosed != nil
	}
	kind, id := tabscore.ResolveSearchSubmit(&e.local.search.core, tabItemList(e.items), recentEntryList(recent), e.disabled, hasRestore)
	switch kind {
	case tabscore.SearchSubmitOpen:
		e.selectOpen(id)
	case tabscore.SearchSubmitRecent:
		e.restoreRecent(id)
	}
}

func renderTabSearchPopover(
	c *ui.Context,
	anchor ui.Element,
	local *tabsLocal,
	selectedID *string,
	activeID string,
	items []Item,
	o Options,
	tok theme.Tokens,
	mark ui.Color,
	rtl bool,
) {
	if o.Search == nil {
		return
	}
	so := o.Search
	wasOpen := local.search.core.Open
	searchLabel := tabSearchLabel(c, so)
	placeholder := tabSearchPlaceholder(c, so)

	panel := surface.PopoverWith(c.Key("tab-search-popover"), anchor, &local.search.core.Open, surface.PopoverOptions{
		Placement: surface.PlacementAuto,
		Width:     tabSearchPopoverWidth,
		MaxHeight: tabSearchPopoverMaxHeight,
		Padding:   theme.SpaceTight,
		Gap:       theme.SpaceTight,
	}, func() {
		// Handle Escape on an inner body element (distinct ID from panel) so
		// PopoverBase's OverlayShortcut does not consume Escape before we can
		// clear a non-empty query or restore focus to the search trigger.
		c.Key("search-body")
		body := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight)
		body.OnShortcut(0, ui.KeyEscape, func() {
			if local.search.core.HandleEscape() {
				local.search.input.Focus(c)
				return
			}
			if local.search.trigger != nil {
				local.search.trigger.Focus(c)
			}
		})
		if so.EnableShortcut {
			bindTabSearchShortcut(body, func() {
				closeTabSearch(c, local, true)
			})
		}

		itemList := tabItemList(items)
		recentList := recentEntryList(so.RecentlyClosed)
		openMatches, openHasIcon := tabscore.FilterOpenTabs(&local.search.core, itemList)
		recentMatches, recentHasIcon := tabscore.FilterRecentEntries(&local.search.core, recentList)

		env := &tabSearchActionEnv{
			local:      local,
			selectedID: selectedID,
			items:      items,
			search:     so,
			disabled:   o.Disabled,
			onSelect:   o.OnSelect,
			onClose:    o.OnClose,
		}

		body.Children(func() {
			c.Key("search-header")
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
				c.Key("search-field")
				ui.Box(c).Grow(1).MinWidth(0).Children(func() {
					c.Key("search-input")
					ed := input.SearchInput(c, &local.search.core.Query, input.SearchOptions{
						Label:        searchLabel,
						Placeholder:  placeholder,
						Size:         button.Small,
						Disabled:     o.Disabled,
						ReduceMotion: true,
					}).Bind(local.search.input).AutoFocus().OnSubmit(env.submit)
					if local.search.core.ConsumeJustOpened() {
						ed.Focus()
					}
				})
				if so.ShortcutHint != "" {
					c.Key("shortcut-hint")
					ui.Box(c).Shrink(0).Padding(theme.SpaceHairline, theme.SpaceInline).
						Radius(tok.Radius.Small).Background(tok.Surface.Inset).
						Border(theme.BorderWidthBase, tok.Border.Subtle).
						AccessHidden(true).Children(func() {
						ui.Text(c, so.ShortcutHint).FontSize(tok.Typography.Micro).
							TextColor(tok.Text.Muted).SingleLine()
					})
				}
			})

			if len(openMatches) == 0 && len(recentMatches) == 0 {
				c.Key("search-empty")
				ui.Box(c).FillWidth().Padding(theme.SpaceGroup, theme.SpaceTight).Center().Children(func() {
					ui.Text(c, i18n.Text(c, "tabsSearchNoMatches", nil)).
						FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).
						Role(ui.RoleStatus)
				})
				return
			}

			if len(openMatches) > 0 {
				c.Key("open-section")
				ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
					c.Key("open-heading")
					ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).
						Padding(theme.SpaceHairline, theme.SpaceInline).Gap(theme.SpaceInline).Children(func() {
						ui.Text(c, i18n.Text(c, "tabsSearchOpen", nil)).
							FontSize(tok.Typography.Caption).FontWeight(600).
							TextColor(tok.Text.Muted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
						ui.Text(c, strconv.Itoa(len(openMatches))).
							FontSize(tok.Typography.Micro).FontFeatures("tnum").
							TextColor(tok.Text.Muted).Shrink(0).SingleLine().AccessHidden(true)
					})
					c.Key("open-list")
					ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceHairline).Children(func() {
						for _, idx := range openMatches {
							item := items[idx]
							isActive := activeID != "" && item.ID == activeID && !item.Disabled
							renderTabSearchOpenRow(c, item, isActive, openHasIcon, o, tok, mark, env)
						}
					})
				})
			}

			if len(openMatches) > 0 && len(recentMatches) > 0 {
				c.Key("section-divider")
				divider.Divider(c, divider.Options{Hairline: true, Decorative: true})
			}

			if len(recentMatches) > 0 {
				c.Key("recent-section")
				ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
					recentTitle := i18n.Text(c, "tabsSearchRecentlyClosed", nil)
					expanded := local.search.core.RecentExpanded()
					chevron := icons.ChevronRight()
					if rtl {
						chevron = icons.ChevronLeft()
					}
					if expanded {
						chevron = icons.ChevronDown()
					}
					c.Key("recent-toggle")
					button.Button(c, recentTitle, button.Options{
						Style: button.Style{
							Variant:      button.Quiet,
							Size:         button.Compact,
							ReduceMotion: true,
						},
						Content: func() {
							ui.Icon(c, chevron).Size(theme.IconMicro, theme.IconMicro).
								TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
							ui.Text(c, recentTitle).FontSize(tok.Typography.Caption).FontWeight(600).
								TextColor(tok.Text.Muted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").AccessHidden(true)
							ui.Text(c, strconv.Itoa(len(recentMatches))).
								FontSize(tok.Typography.Micro).FontFeatures("tnum").
								TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
						},
					}).FillWidth().MinWidth(0).Justify(ui.Start).Padding(0, theme.SpaceInline).
						Expanded(expanded).
						OnClick(func() { local.search.core.ToggleRecentExpanded() })

					if expanded {
						c.Key("recent-list")
						recentDisabled := o.Disabled || so.OnRestoreClosed == nil
						ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceHairline).Children(func() {
							local.search.core.PrepareRecentKeys(len(recentMatches))
							for pos, idx := range recentMatches {
								c.Key(tabscore.RecentRowKey(&local.search.core, recentList, recentMatches, pos))
								renderTabSearchRecentRow(c, so.RecentlyClosed[idx], recentHasIcon, recentDisabled, tok, env)
							}
							local.search.core.FinishRecentKeys()
						})
					}
				})
			}
		})

		if tabscore.ReconcileSearchCloseFocus(&local.search.core, itemList) {
			local.search.input.Focus(c)
		}
	})

	if panel.Valid() {
		panel.Role(ui.RoleDialog).Label(searchLabel)
	}
	if wasOpen && !local.search.core.Open {
		dismissedByKey := panel.Valid() && panel.Dismissed() && !panel.PressedOutside()
		closeTabSearch(c, local, dismissedByKey)
	} else {
		local.search.core.ClearQueryIfClosed()
	}
}

func renderTabSearchOpenRow(
	c *ui.Context,
	item Item,
	isActive, reserveIcon bool,
	o Options,
	tok theme.Tokens,
	mark ui.Color,
	env *tabSearchActionEnv,
) {
	disabled := item.Disabled || o.Disabled
	rowH := tabSearchRowHeight
	if item.Subtitle != "" {
		rowH = tabSearchRowDetailHeight
	}
	iconInk := tok.Text.Secondary
	subInk := tok.Text.Muted
	weight := 500
	if isActive {
		iconInk = mark
		weight = 600
	}
	if disabled {
		iconInk = tok.Disabled.Icon
		subInk = tok.Disabled.Text
	}
	desc := tabscore.RowDescription(item.Subtitle, item.Attention)

	c.Key(item.ID)
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
		c.Key("select")
		rowBtn := button.Button(c, item.Label, button.Options{
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				Selected:     isActive,
				Disabled:     disabled,
				ReduceMotion: true,
			},
			Content: func() {
				renderTabSearchLeadingIcon(c, item.Icon, reserveIcon, iconInk)
				ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceHairline).AccessHidden(true).Children(func() {
					ui.Text(c, item.Label).FontSize(tok.Typography.Label).FontWeight(weight).
						SingleLine().Ellipsis("…")
					if item.Subtitle != "" {
						ui.Text(c, item.Subtitle).FontSize(tok.Typography.Caption).
							TextColor(subInk).SingleLine().Ellipsis("…")
					}
				})
				if isActive {
					ui.Icon(c, icons.Check()).Size(theme.IconSmall, theme.IconSmall).
						TextColor(mark).Shrink(0).AccessHidden(true)
				}
			},
		}).Grow(1).Shrink(1).MinWidth(0).Height(rowH).Justify(ui.Start).
			Padding(theme.SpaceMicro, theme.SpaceTight)
		if desc != "" {
			rowBtn.Description(desc)
		}
		rowFocused := rowBtn.Focused()
		id := item.ID
		if !disabled {
			rowBtn.OnClick(func() { env.selectOpen(id) })
		}

		if item.Closable && o.OnClose != nil {
			closeLabel := i18n.Text(c, "tabsClose", map[string]any{"label": item.Label})
			c.Key("close")
			closeBtn := button.IconButton(c, closeLabel, icons.X(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				Disabled:     disabled,
				ReduceMotion: true,
			}).KeepFocus()
			closeFocused := closeBtn.Focused()
			if !disabled {
				refocus := closeFocused || rowFocused
				closeBtn.OnClick(func() { env.closeOpen(id, refocus) })
			}
		}
	})
}

func renderTabSearchRecentRow(
	c *ui.Context,
	entry TabSearchEntry,
	reserveIcon, disabled bool,
	tok theme.Tokens,
	env *tabSearchActionEnv,
) {
	rowH := tabSearchRowHeight
	if entry.Subtitle != "" {
		rowH = tabSearchRowDetailHeight
	}
	iconInk := tok.Text.Muted
	subInk := tok.Text.Muted
	if disabled {
		iconInk = tok.Disabled.Icon
		subInk = tok.Disabled.Text
	}
	id := entry.ID
	rowBtn := button.Button(c, entry.Label, button.Options{
		Style: button.Style{
			Variant:      button.Quiet,
			Size:         button.Small,
			Disabled:     disabled,
			ReduceMotion: true,
		},
		Content: func() {
			renderTabSearchLeadingIcon(c, entry.Icon, reserveIcon, iconInk)
			ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceHairline).AccessHidden(true).Children(func() {
				ui.Text(c, entry.Label).FontSize(tok.Typography.Label).FontWeight(500).
					SingleLine().Ellipsis("…")
				if entry.Subtitle != "" {
					ui.Text(c, entry.Subtitle).FontSize(tok.Typography.Caption).
						TextColor(subInk).SingleLine().Ellipsis("…")
				}
			})
		},
	}).FillWidth().MinWidth(0).Height(rowH).Justify(ui.Start).
		Padding(theme.SpaceMicro, theme.SpaceTight)
	if entry.Subtitle != "" {
		rowBtn.Description(entry.Subtitle)
	}
	if !disabled {
		rowBtn.OnClick(func() { env.restoreRecent(id) })
	}
}

func renderTabSearchLeadingIcon(c *ui.Context, icon *ui.SVG, reserve bool, ink ui.Color) {
	if icon == nil && !reserve {
		return
	}
	ui.Box(c).Size(theme.IconSmall, theme.IconSmall).Shrink(0).Center().AccessHidden(true).Children(func() {
		if icon != nil {
			ui.Icon(c, icon).Size(theme.IconSmall, theme.IconSmall).TextColor(ink).AccessHidden(true)
		}
	})
}
