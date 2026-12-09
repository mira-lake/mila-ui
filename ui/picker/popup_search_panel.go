package picker

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderPopupSearchPanel(c *ui.Context, frame ui.Element, st *popupSearchState, choices []SelectOption, ids []string, multiple *[]string, query *string, o SelectOptions, available func() bool, confirm func(SelectOption), closePopup func(bool)) ui.Element {
	multi := multiple != nil
	var panel ui.Element
	w, h := c.Size()
	r := frame.Bounds()
	overlay.Owner(c, "picker-search-overlay-"+strconv.FormatUint(frame.ID(), 10)).Children(func() {
		panel = ui.Box(c).Bind(st.popup).Role(ui.RolePopup).KeepFocus().OnClick(func() {})
		track := selectPopupTrack{size: [2]float32{w, h}, bounds: r}
		previous := ui.Local(panel, "select-popup-geometry", func() selectPopupTrack { return selectPopupTrack{} })
		if *previous != track {
			*previous = track
			c.Invalidate()
		}
		selectPopupStyle(c, panel, frame, o, w)
		room := selectPopupRoom(h, r, o)
		listRoom := max(float32(1), room-popupSearchHeaderHeight)
		_, _, hasPtr := panel.PointerPosition()
		wx, wy, inWindow := c.Root().PointerPosition()
		ptrMoved := hasPtr && inWindow && st.hasPointer && overlay.PointerMoved(wx, wy, st.pointer[0], st.pointer[1], 1e-3)
		if inWindow {
			st.pointer, st.hasPointer = [2]float32{wx, wy}, true
		}
		var escape bool
		panel.Children(func() {
			searchInput := renderPopupSearchHeader(c, st, query, choices, o, available)

			matchQuery := searchmatch.Compile(*query, searchmatch.ModeSubstring)
			filtered := choices
			if !matchQuery.Empty() {
				filtered = nil
				for _, choice := range choices {
					if matchOptionQuery(choice, matchQuery) {
						filtered = append(filtered, choice)
					}
				}
			}
			if *query != st.lastQuery {
				st.lastQuery = *query
				st.activeID = popupSearchFirstEnabledID(filtered)
				st.scrollToHL = true
			}
			hlIdx := popupSearchIndexByID(filtered, st.activeID)
			if hlIdx < 0 {
				st.activeID = ""
			}

			keys := overlay.TrackPreedit(searchInput)
			searchInput.OnTextKey(func(k ui.TextKey) bool {
				return k.Key == ui.KeyEnter && keys.Composing(k)
			})
			escape = keys.Shortcut(searchInput, 0, ui.KeyEscape)
			step := 0
			if keys.Shortcut(searchInput, 0, ui.KeyDown) {
				step = 1
			}
			if keys.Shortcut(searchInput, 0, ui.KeyUp) {
				step = -1
			}
			if step != 0 && !o.Loading && o.Error == "" {
				if next := popupSearchStep(filtered, hlIdx, step); next >= 0 {
					hlIdx = next
					st.activeID = filtered[next].ID
					st.scrollToHL = true
				}
			}
			if hlIdx >= 0 {
				choice := filtered[hlIdx]
				searchInput.OnSubmit(func() { confirm(choice) })
			}

			c.Key("options")
			ui.Scroll(c).FillWidth().MaxHeight(listRoom).Role(ui.RoleListBox).Multiselectable(multi).Label(o.Label).Children(func() {
				if selectStatus(c, o) {
					return
				}
				renderUnavailableSelectedChips(c, panel, ids, multiple, choices, o, func() bool {
					return st.open && available() && !o.Loading && o.Error == ""
				}, func() {
					st.input.Focus(c)
				})
				selectedSet := populateSelectedSet(panel, ids)
				if selectedSet != nil {
					defer clear(selectedSet)
				}
				reserveIcon := hasAnySelectIcon(choices)
				group := ""
				for i, choice := range filtered {
					if choice.Group != group {
						group = choice.Group
						if group != "" {
							selectHeading(c, group)
						}
					}
					c.Key(pickerSafeKey("", choice.ID))
					item := ui.Row(c).Role(ui.RoleOption).KeepFocus()
					if !choice.Disabled {
						choiceCopy := choice
						item.OnClick(func() { confirm(choiceCopy) })
						if ptrMoved && item.Hovered() && st.activeID != choice.ID {
							st.activeID = choice.ID
							hlIdx = i
							c.Invalidate()
						}
					}
					isHL := !choice.Disabled && i == hlIdx
					selected := isSelectedID(ids, selectedSet, choice.ID)
					item.AccessSelected(selected)
					selectOptionFaceState(c, item, choice, selected, multi, o.Variant == SelectMinimal, isHL, reserveIcon, matchQuery, nil, nil)
					if isHL {
						searchInput.ActiveDescendant(item)
						if st.scrollToHL {
							item.ScrollIntoView()
						}
					}
				}
				if len(filtered) == 0 {
					ui.Text(c, i18n.Text(c, "selectEmpty", nil)).Padding(8, 12).TextColor(theme.TokensOf(c).Text.Muted)
				}
			})
			st.scrollToHL = false
		})
		if st.open {
			if panel.OverlayShortcut(0, ui.KeyEscape) || escape {
				closePopup(available())
			} else if panel.PressedOutside() && frame.PressedOutside() {
				closePopup(false)
			}
		}
	})
	return panel
}

func renderPopupSearchHeader(c *ui.Context, st *popupSearchState, query *string, choices []SelectOption, o SelectOptions, available func() bool) ui.Element {
	var searchInput ui.Element
	placeholder := o.SearchPlaceholder
	if placeholder == "" {
		placeholder = i18n.Text(c, "searchResultsSearch", nil)
	}
	tok := theme.TokensOf(c)
	c.Key("search-header")
	searchRow := overlay.SearchRow(c, 32, 6).FillWidth().MinWidth(0).Padding(0, 8)
	overlay.ApplySearchRowFocus(tok, searchRow, tok.Radius.Control)
	searchRow.Children(func() {
		// The popup owns Escape dismissal and Tab exit; the separate non-TabStop
		// clear action keeps editor focus without becoming an extra Tab stop.
		searchInput = input.Input(c.Key(st.key), query, input.Options{
			Size: button.Small, Appearance: input.Borderless,
			Icon: icons.Search(), Label: placeholder, Placeholder: placeholder,
			Disabled: o.Disabled,
		}).Bind(st.input).AutoFocus().FontSize(tok.Typography.Label)
		if *query != "" {
			c.Key("clear-query")
			button.IconButton(c, i18n.Text(c, "selectClear", nil), icons.X(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Mini,
				Disabled:     o.Disabled,
				ReduceMotion: o.ReduceMotion,
			}).TabStop(false).KeepFocus().OnClick(func() {
				if !st.open || !available() {
					return
				}
				*query = ""
				st.lastQuery = ""
				st.activeID = popupSearchFirstEnabledID(choices)
			})
		}
	})
	divider.Divider(c, divider.Options{Hairline: true, Decorative: true}).Margin(4, 0)
	return searchInput
}
