package picker

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type popupSearchRowEnv struct {
	confirmID func(string)
}

func renderPopupSearchPanel(c *ui.Context, frame ui.Element, st *popupSearchState, choices []SelectOption, rawCatalog, openCatalog pickercore.OptionCatalog, unique []int, ids []string, multiple *[]string, query *string, o SelectOptions, available func() bool, confirmID func(string), closePopup func(bool)) ui.Element {
	multi := multiple != nil
	rowEnv := &popupSearchRowEnv{confirmID: confirmID}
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
		ptrMoved := st.core.TrackPointer(hasPtr, inWindow, wx, wy)
		var escape bool
		panel.Children(func() {
			searchInput := renderPopupSearchHeader(c, st, query, rawCatalog, unique, o, available)

			coreQuery := st.scratch.queryCache.Compile(*query)
			filtered := pickercore.FilterOptions(rawCatalog, unique, coreQuery, &st.scratch.scratch)
			hlIdx := st.core.SyncFilter(rawCatalog, filtered, *query)

			keys := overlay.TrackPreedit(searchInput)
			searchInput.OnTextKey(func(k ui.TextKey) bool {
				return k.Key == ui.KeyEnter && keys.Composing(k)
			})
			escape = keys.Shortcut(searchInput, 0, ui.KeyEscape)
			var navAction pickercore.NavAction
			navTriggered := false
			if keys.Shortcut(searchInput, 0, ui.KeyDown) {
				navAction, navTriggered = pickercore.NavNext, true
			}
			if keys.Shortcut(searchInput, 0, ui.KeyUp) {
				navAction, navTriggered = pickercore.NavPrev, true
			}
			if navTriggered && !o.Loading && o.Error == "" {
				hlIdx = st.core.Step(rawCatalog, filtered, hlIdx, navAction, 1)
			}
			if hlIdx >= 0 && hlIdx < len(filtered) {
				hlID := choices[filtered[hlIdx]].ID
				searchInput.OnSubmit(func() { rowEnv.confirmID(hlID) })
			}

			c.Key("options")
			ui.Scroll(c).FillWidth().MaxHeight(listRoom).Role(ui.RoleListBox).Multiselectable(multi).Label(o.Label).Children(func() {
				if selectStatus(c, o) {
					return
				}
				renderUnavailableSelectedChips(c, panel, ids, multiple, openCatalog, o, &st.scratch.scratch, func() bool {
					return st.core.IsOpen() && available() && !o.Loading && o.Error == ""
				}, func() {
					st.input.Focus(c)
				})
				selectedLookup := pickercore.NewSelectedLookup(ids, &st.scratch.scratch)
				defer selectedLookup.Release()
				reserveIcon := hasAnySelectIcon(choices, unique)
				scrollToHL := st.core.ScrollToHighlight()
				var groups pickercore.GroupTracker
				for _, optIdx := range filtered {
					choice := &choices[optIdx]
					if heading, ok := groups.Heading(choice.Group); ok {
						selectHeading(c, heading)
					}
					c.Key(pickerSafeKey("", choice.ID))
					item := ui.Row(c).Role(ui.RoleOption).KeepFocus()
					if !choice.Disabled {
						choiceID := choice.ID
						item.OnClick(func() { rowEnv.confirmID(choiceID) })
						if ptrMoved && item.Hovered() && st.core.Hover(choiceID) {
							c.Invalidate()
						}
					}
					isHL := !choice.Disabled && choice.ID == st.core.ActiveID()
					selected := selectedLookup.Contains(choice.ID)
					item.AccessSelected(selected)
					selectOptionFaceState(c, item, choice, selected, multi, o.Variant == SelectMinimal, isHL, reserveIcon, coreQuery, nil, nil)
					if isHL {
						searchInput.ActiveDescendant(item)
						if scrollToHL {
							item.ScrollIntoView()
						}
					}
				}
				if len(filtered) == 0 {
					ui.Text(c, i18n.Text(c, "selectEmpty", nil)).Padding(8, 12).TextColor(theme.TokensOf(c).Text.Muted)
				}
			})
			st.core.ClearScrollToHighlight()
		})
		if st.core.IsOpen() {
			if panel.OverlayShortcut(0, ui.KeyEscape) || escape {
				closePopup(available())
			} else if panel.PressedOutside() && frame.PressedOutside() {
				closePopup(false)
			}
		}
	})
	return panel
}

func renderPopupSearchHeader(c *ui.Context, st *popupSearchState, query *string, catalog pickercore.OptionCatalog, unique []int, o SelectOptions, available func() bool) ui.Element {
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
				if !st.core.IsOpen() || !available() {
					return
				}
				*query = ""
				st.scratch.queryCache.Clear()
				st.core.ResetAfterClearQuery(catalog, unique)
			})
		}
	})
	divider.Divider(c, divider.Options{Hairline: true, Decorative: true}).Margin(4, 0)
	return searchInput
}
