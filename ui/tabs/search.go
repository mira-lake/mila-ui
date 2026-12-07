package tabs

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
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

type tabSearchState struct {
	trigger         *ui.Handle
	input           *ui.Handle
	open            bool
	justOpened      bool
	recentExpanded  bool
	query           string
	closedID        string
	refocusOnClose  bool
	focusSelectedID string
}

func tabSearchRecentDupKey(id string, index int) string {
	return "tab-recent-" + strconv.Itoa(index) + "-" + id
}

func openTabSearch(local *tabsLocal) {
	if !local.search.open {
		local.search.open = true
		local.search.justOpened = true
		local.search.query = ""
	} else {
		local.search.justOpened = true
	}
}

func closeTabSearch(c *ui.Context, local *tabsLocal, focusTrigger bool) {
	local.search.open = false
	local.search.justOpened = false
	local.search.query = ""
	local.search.closedID = ""
	local.search.refocusOnClose = false
	if focusTrigger && local.search.trigger != nil {
		local.search.trigger.Focus(c)
	}
}

func toggleTabSearch(c *ui.Context, local *tabsLocal) {
	if local.search.open {
		closeTabSearch(c, local, false)
		return
	}
	openTabSearch(local)
}

func resetTabSearch(local *tabsLocal) {
	local.search.open = false
	local.search.justOpened = false
	local.search.query = ""
	local.search.closedID = ""
	local.search.refocusOnClose = false
	local.search.focusSelectedID = ""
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

func matchesTabSearch(query, label, subtitle string) bool {
	if query == "" {
		return true
	}
	return strings.Contains(strings.ToLower(label), query) ||
		strings.Contains(strings.ToLower(subtitle), query)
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
		Selected:     local.search.open,
		ReduceMotion: true,
	}).Bind(local.search.trigger).
		Shrink(0).
		HasPopup(ui.PopupDialog).
		Expanded(local.search.open).
		OnClick(func() { toggleTabSearch(c, local) })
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
	if o.Variant != TabsDeck {
		btn.FocusRingOffset(-2)
	}
	return btn
}

func bindTabSearchShortcut(scope ui.Element, fn func()) {
	scope.OnShortcut(ui.Ctrl|ui.Shift, ui.KeyA, fn).
		OnShortcut(ui.Super|ui.Shift, ui.KeyA, fn)
}

func renderTabSearchPopover(
	c *ui.Context,
	anchor ui.Element,
	local *tabsLocal,
	selectedID *string,
	activeID string,
	items []TabItem,
	o Options,
	tok theme.Tokens,
	mark ui.Color,
	rtl bool,
) {
	if o.Search == nil {
		return
	}
	so := o.Search
	wasOpen := local.search.open
	searchLabel := tabSearchLabel(c, so)
	placeholder := tabSearchPlaceholder(c, so)

	panel := surface.PopoverWith(c.Key("tab-search-popover"), anchor, &local.search.open, surface.PopoverOptions{
		Placement: surface.PopoverAuto,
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
			if local.search.query != "" {
				local.search.query = ""
				local.search.input.Focus(c)
				return
			}
			closeTabSearch(c, local, true)
		})
		if so.EnableShortcut {
			bindTabSearchShortcut(body, func() {
				closeTabSearch(c, local, true)
			})
		}

		query := strings.ToLower(strings.TrimSpace(local.search.query))
		openMatches := make([]TabItem, 0, len(items))
		openHasIcon := false
		for _, item := range items {
			if matchesTabSearch(query, item.Label, item.Subtitle) {
				openMatches = append(openMatches, item)
				if item.Icon != nil {
					openHasIcon = true
				}
			}
		}

		var recentMatches []TabSearchEntry
		recentHasIcon := false
		if len(so.RecentlyClosed) > 0 {
			recentMatches = make([]TabSearchEntry, 0, len(so.RecentlyClosed))
			for _, entry := range so.RecentlyClosed {
				if matchesTabSearch(query, entry.Label, entry.Subtitle) {
					recentMatches = append(recentMatches, entry)
					if entry.Icon != nil {
						recentHasIcon = true
					}
				}
			}
		}

		selectOpen := func(id string) {
			idx := tabIndexByID(items, id)
			if idx < 0 || items[idx].Disabled || o.Disabled {
				return
			}
			*selectedID = id
			local.reveal = true
			local.revealID = id
			local.search.focusSelectedID = id
			closeTabSearch(c, local, false)
			if o.OnSelect != nil {
				o.OnSelect(id)
			}
		}

		restoreRecent := func(id string) {
			if o.Disabled {
				return
			}
			restore := so.OnRestoreClosed
			closeTabSearch(c, local, false)
			if restore != nil {
				restore(id)
			}
		}

		body.Children(func() {
			c.Key("search-header")
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
				c.Key("search-field")
				ui.Box(c).Grow(1).MinWidth(0).Children(func() {
					c.Key("search-input")
					ed := input.SearchInput(c, &local.search.query, input.SearchOptions{
						Label:        searchLabel,
						Placeholder:  placeholder,
						Size:         button.Small,
						Disabled:     o.Disabled,
						ReduceMotion: true,
					}).Bind(local.search.input).AutoFocus().OnSubmit(func() {
						for _, item := range openMatches {
							if !item.Disabled {
								selectOpen(item.ID)
								return
							}
						}
						if local.search.recentExpanded && len(recentMatches) > 0 && so.OnRestoreClosed != nil {
							restoreRecent(recentMatches[0].ID)
						}
					})
					if local.search.justOpened {
						ed.Focus()
						local.search.justOpened = false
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
						for _, item := range openMatches {
							isActive := activeID != "" && item.ID == activeID && !item.Disabled
							renderTabSearchOpenRow(c, local, item, isActive, openHasIcon, o, tok, mark, selectOpen)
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
					chevron := icons.ChevronRight()
					if rtl {
						chevron = icons.ChevronLeft()
					}
					if local.search.recentExpanded {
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
								TextColor(tok.Text.Muted).Shrink(0).SingleLine().AccessHidden(true)
						},
					}).FillWidth().MinWidth(0).Justify(ui.Start).Padding(0, theme.SpaceInline).
						Expanded(local.search.recentExpanded).
						OnClick(func() { local.search.recentExpanded = !local.search.recentExpanded })

					if local.search.recentExpanded {
						c.Key("recent-list")
						ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceHairline).Children(func() {
							seen := make(map[string]bool, len(recentMatches))
							for i, entry := range recentMatches {
								if seen[entry.ID] {
									c.Key(tabSearchRecentDupKey(entry.ID, i))
								} else {
									seen[entry.ID] = true
									c.Key(entry.ID)
								}
								renderTabSearchRecentRow(c, entry, recentHasIcon, o.Disabled, tok, restoreRecent)
							}
						})
					}
				})
			}
		})

		if local.search.closedID != "" {
			removed := tabIndexByID(items, local.search.closedID) < 0
			refocus := local.search.refocusOnClose
			local.search.closedID = ""
			local.search.refocusOnClose = false
			if removed && refocus {
				local.search.input.Focus(c)
			}
		}
	})

	if panel.Valid() {
		panel.Role(ui.RoleDialog).Label(searchLabel)
	}
	if wasOpen && !local.search.open {
		dismissedByKey := panel.Valid() && panel.Dismissed() && !panel.PressedOutside()
		closeTabSearch(c, local, dismissedByKey)
	} else if !local.search.open && local.search.query != "" {
		local.search.query = ""
	}
}

func renderTabSearchOpenRow(
	c *ui.Context,
	local *tabsLocal,
	item TabItem,
	isActive, reserveIcon bool,
	o Options,
	tok theme.Tokens,
	mark ui.Color,
	onSelect func(string),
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
	desc := tabSearchRowDescription(item.Subtitle, item.Attention)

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
			rowBtn.OnClick(func() { onSelect(id) })
		}

		if item.Closable && o.OnClose != nil {
			closeLabel := i18n.Text(c, "tabsClose", map[string]any{"label": item.Label})
			onClose := o.OnClose
			c.Key("close")
			closeBtn := button.IconButton(c, closeLabel, icons.X(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				Disabled:     disabled,
				ReduceMotion: true,
			}).KeepFocus()
			closeFocused := closeBtn.Focused()
			if !disabled {
				closeBtn.OnClick(func() {
					local.search.closedID = id
					local.search.refocusOnClose = closeFocused || rowFocused
					onClose(id)
				})
			}
		}
	})
}

func renderTabSearchRecentRow(
	c *ui.Context,
	entry TabSearchEntry,
	reserveIcon, disabled bool,
	tok theme.Tokens,
	onRestore func(string),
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
		rowBtn.OnClick(func() { onRestore(id) })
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

func tabSearchRowDescription(subtitle, attention string) string {
	switch {
	case subtitle != "" && attention != "":
		return subtitle + " · " + attention
	case subtitle != "":
		return subtitle
	default:
		return attention
	}
}
