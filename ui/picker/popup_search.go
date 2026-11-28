package picker

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const popupSearchHeaderHeight float32 = 41

type popupSearchOverlayKey uint64

type popupSearchState struct {
	selectDraft
	hadPopupFocus bool
	activeID      string
	lastQuery     string
	pointer       [2]float32
	hasPointer    bool
	scrollToHL    bool
	trigger       *ui.Handle
	popup         *ui.Handle
	input         *ui.Handle
}

func selectPopupSearch(c *ui.Context, single *string, multiple *[]string, choices []SelectOption, o SelectOptions, removable bool) ui.Element {
	return selectField(c, o, func(frame ui.Element) {
		unavailable := selectUnavailable(c, frame)
		query := o.Query
		st := ui.Local(frame, "popup-search", func() popupSearchState {
			return popupSearchState{
				trigger: handlepool.Local(c, frame, "search-trigger-handle"),
				popup:   handlepool.Local(c, frame, "search-popup-handle"),
				input:   handlepool.Local(c, frame, "search-input-handle"),
			}
		})
		if st.open {
			choices = uniqueChoices(choices, selectOptionID)
		}
		ids := []string(nil)
		if multiple != nil {
			ids = *multiple
		} else if *single != "" {
			ids = []string{*single}
		}
		summary, tags := selectSummary(frame, ids, choices, o.MissingLabels, removable)
		openPopup := func() {
			if unavailable {
				return
			}
			if !st.open {
				st.open = true
				st.lastQuery = *query
				st.activeID = popupSearchInitialHighlightID(uniqueChoices(choices, selectOptionID), single, *query)
				st.scrollToHL = true
				if wx, wy, ok := c.Root().PointerPosition(); ok {
					st.pointer, st.hasPointer = [2]float32{wx, wy}, true
				} else {
					st.hasPointer = false
				}
			}
		}
		closePopup := func(returnFocus bool) {
			if st.open {
				st.discard()
				st.lastQuery = ""
				st.activeID = ""
				st.hadPopupFocus = false
				st.hasPointer = false
				st.scrollToHL = false
				st.input.CancelFocus(c)
				if !returnFocus {
					retiringFrame := frame.FocusWithin() && (selectUnavailable(c, frame) || !frame.InView())
					releasePopupFocus(c, st.popup.FocusWithin(c) || retiringFrame)
				}
				c.Invalidate()
			}
			if returnFocus {
				st.trigger.Focus(c)
			}
		}
		if st.query != query {
			closePopup(false)
			st.query = query
		}
		if st.hadPopupFocus && !st.popup.FocusWithin(c) && !frame.PressedInside() {
			closePopup(false)
		}
		var trigger ui.Element
		frame.Children(func() {
			height, insetStart, insetEnd, gap, iconSize := button.Medium.Height()-2, float32(12), float32(12), float32(6), float32(16)
			font, chipHeight := theme.FontBody, float32(28)
			if o.Variant == SelectMinimal {
				height, insetStart, insetEnd, gap, iconSize = 24, 8, 6, 6, 14
				font, chipHeight = theme.FontLabel, 24
			}
			if removable && multiple != nil {
				vertical := float32(4)
				if o.Variant == SelectMinimal {
					vertical = 0
					if len(ids) > 0 {
						insetStart = 4
					}
				}
				ui.Row(c).MinWidth(0).Grow(1).Wrap().Gap(gap).Padding(vertical, 0).PaddingStart(insetStart).PaddingEnd(insetEnd).AlignItems(ui.Center).Children(func() {
					for i, id := range ids {
						c.Key("tag:" + id)
						label, glyph := tags[i].text, tags[i].icon
						chip := ui.Row(c).MaxWidthPercent(100).MinWidth(0).MinHeight(chipHeight).Gap(4).PaddingStart(8).Radius(4).AlignItems(ui.Center)
						styleSelectChip(c, chip).Children(func() {
							if glyph != nil {
								ui.Icon(c, glyph).Size(14, 14).Shrink(0).AccessHidden(true)
							}
							ui.Text(c, label).FontSize(font).SingleLine().MinWidth(0).Shrink(1)
							selectAction(c, i18n.Text(c, "selectRemove", map[string]any{"label": label}), icons.X(), o.Disabled || o.Loading, o.Variant).OnClick(func() {
								if i := slices.Index(*multiple, id); i >= 0 {
									*multiple = slices.Delete(*multiple, i, i+1)
									selectChanged(o)
								}
							})
						})
					}
					c.Key("trigger")
					trigger = ui.ButtonBase(c).Bind(st.trigger).Role(ui.RolePopUpButton).HasPopup(ui.PopupListBox).Expanded(st.open).
						MinWidth(0).Grow(1).Height(height).Padding(0).Label(o.Label).Value(summary.text).Tooltip(summary.text).
						Disabled(o.Disabled).Invalid(o.Invalid || o.Error != "").Busy(o.Loading).FocusRing(false)
					if o.Variant == SelectMinimal {
						trigger.FontSize(theme.FontLabel)
					}
					trigger.OnClick(func() {
						if st.open {
							closePopup(true)
						} else {
							openPopup()
						}
					})
					trigger.OnShortcut(0, ui.KeyDown, openPopup)
					trigger.OnShortcut(0, ui.KeyUp, openPopup)
					if len(ids) == 0 {
						trigger.Children(func() {
							ui.Text(c, selectPlaceholder(c, o)).Grow(1).MinWidth(0).SingleLine().TextColor(c.Theme().TextMuted).AccessHidden(true)
						})
					}
				})
			} else {
				c.Key("trigger")
				trigger = ui.ButtonBase(c).Bind(st.trigger).Role(ui.RolePopUpButton).HasPopup(ui.PopupListBox).Expanded(st.open)
				if o.Variant == SelectMinimal {
					trigger.FontSize(theme.FontLabel)
				}
				var glyph *ui.SVG
				if single != nil {
					glyph = summary.icon
					if len(ids) == 0 {
						_, glyph = selectLabel(c, *single, choices, o)
					}
				}
				trigger.MinWidth(0).Grow(1).Height(height).Padding(0).PaddingStart(insetStart).PaddingEnd(insetEnd).Gap(gap).
					Label(o.Label).Value(summary.text).Tooltip(summary.text).
					Disabled(o.Disabled).Invalid(o.Invalid || o.Error != "").Busy(o.Loading).FocusRing(false)
				trigger.OnClick(func() {
					if st.open {
						closePopup(true)
					} else {
						openPopup()
					}
				})
				trigger.OnShortcut(0, ui.KeyDown, openPopup)
				trigger.OnShortcut(0, ui.KeyUp, openPopup)
				trigger.Children(func() {
					if glyph != nil {
						ui.Icon(c, glyph).Size(iconSize, iconSize).Shrink(0).AccessHidden(true)
					}
					text := summary.text
					if len(ids) == 0 {
						text = selectPlaceholder(c, o)
					}
					value := ui.Text(c, text).Grow(1).MinWidth(0).SingleLine().AccessHidden(true)
					if len(ids) == 0 {
						value.TextColor(c.Theme().TextMuted)
					}
				})
			}
			selectClear(c, frame, o, ids, func() {
				if multiple != nil {
					*multiple = nil
				} else {
					*single = ""
				}
				closePopup(true)
			})
			c.Key("disclose")
			selectAction(c, i18n.Text(c, "selectOpen", nil), selectDiscloseIcon(st.open), o.Disabled, o.Variant).TabStop(false).OnClick(func() {
				if st.open {
					closePopup(true)
				} else {
					openPopup()
				}
			})
		})

		var available func() bool
		if st.open {
			available = overlay.WatchAnchor(c, frame, nil, func() { closePopup(false) })
		}
		confirm := func(choice SelectOption) {
			if !st.open || available == nil || !available() || o.Loading || o.Error != "" || choice.Disabled {
				return
			}
			if multiple != nil {
				selectToggle(multiple, choice.ID)
				*query = ""
				st.lastQuery = ""
				st.activeID = popupSearchFirstEnabledID(choices)
				st.input.Focus(c)
				selectChanged(o)
				return
			}
			closePopup(true)
			if *single != choice.ID {
				*single = choice.ID
				selectChanged(o)
			}
		}

		var panel ui.Element
		if available != nil {
			w, h := c.Size()
			r := frame.Bounds()
			overlay.Owner(c, popupSearchOverlayKey(frame.ID())).Children(func() {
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
					var searchInput ui.Element
					placeholder := o.SearchPlaceholder
					if placeholder == "" {
						placeholder = i18n.Text(c, "searchResultsSearch", nil)
					}
					c.Key("search-header")
					overlay.SearchRow(c, 32, 6).FillWidth().MinWidth(0).Padding(0, 8).Children(func() {
						ui.Icon(c, icons.Search()).Size(14, 14).Shrink(0).TextColor(c.Theme().TextMuted).AccessHidden(true)
						c.Key(query)
						searchInput = ui.TextInputBase(c, query).Bind(st.input).AutoFocus().
							MinWidth(0).Grow(1).Height(28).Padding(0).FontSize(theme.FontLabel).
							Placeholder(placeholder).Label(placeholder).FocusRing(false)
						if *query != "" {
							c.Key("clear-query")
							selectAction(c, i18n.Text(c, "selectClear", nil), icons.X(), o.Disabled, SelectMinimal).
								TabStop(false).KeepFocus().OnClick(func() {
								if !st.open || !available() {
									return
								}
								*query = ""
								st.lastQuery = ""
								st.activeID = popupSearchFirstEnabledID(choices)
							})
						}
					})
					ui.Box(c).FillWidth().Height(1).Margin(4, 0).Background(theme.TokensFor(c.Theme()).Border.Hairline)

					needle := strings.ToLower(strings.TrimSpace(*query))
					filtered := choices
					if needle != "" {
						filtered = nil
						for _, choice := range choices {
							if MatchOption(choice, needle) {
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
					ui.Scroll(c).FillWidth().MaxHeight(listRoom).Role(ui.RoleListBox).Multiselectable(multiple != nil).Label(o.Label).Children(func() {
						if selectStatus(c, o) {
							return
						}
						group := ""
						for i, choice := range filtered {
							if choice.Group != group {
								group = choice.Group
								if group != "" {
									selectHeading(c, group)
								}
							}
							c.Key(choice.ID)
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
							selected := slices.Contains(ids, choice.ID)
							item.AccessSelected(selected)
							selectOptionFaceState(c, item, choice, selected, multiple != nil, o.Variant == SelectMinimal, isHL, nil)
							if isHL {
								searchInput.ActiveDescendant(item)
								if st.scrollToHL {
									item.ScrollIntoView()
								}
							}
						}
						if len(filtered) == 0 {
							ui.Text(c, i18n.Text(c, "selectEmpty", nil)).Padding(8, 12).TextColor(c.Theme().TextMuted)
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
		}

		// Anchor the overlay in focusOrder at frame (skipping frame and trigger during
		// Tab/Shift+Tab while open) so forward Tab advances to the following control
		// and Shift+Tab moves to the preceding control instead of wrapping the form.
		if st.open {
			frame.TabStop(false)
			trigger.TabStop(false)
		}
		st.hadPopupFocus = st.open && panel.Valid() && panel.FocusWithin()
		trigger.Expanded(st.open)
		selectFrameState(c, frame, o, st.open)
	})
}

func popupSearchInitialHighlightID(choices []SelectOption, single *string, query string) string {
	needle := strings.ToLower(strings.TrimSpace(query))
	first := ""
	for _, choice := range choices {
		if !MatchOption(choice, needle) {
			continue
		}
		if !choice.Disabled {
			if first == "" {
				first = choice.ID
			}
			if single != nil && *single != "" && choice.ID == *single {
				return choice.ID
			}
		}
	}
	return first
}

func popupSearchFirstEnabledID(choices []SelectOption) string {
	for _, choice := range choices {
		if !choice.Disabled {
			return choice.ID
		}
	}
	return ""
}

func popupSearchIndexByID(choices []SelectOption, id string) int {
	if id == "" {
		return -1
	}
	for i, choice := range choices {
		if choice.ID == id && !choice.Disabled {
			return i
		}
	}
	return -1
}

func popupSearchStep(choices []SelectOption, from, delta int) int {
	if len(choices) == 0 {
		return -1
	}
	start := from + delta
	if from < 0 {
		if delta > 0 {
			start = 0
		} else {
			start = len(choices) - 1
		}
	}
	for i := start; i >= 0 && i < len(choices); i += delta {
		if !choices[i].Disabled {
			return i
		}
	}
	return from
}
