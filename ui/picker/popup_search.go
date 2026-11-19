package picker

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const popupSearchHeaderHeight float32 = 41

type popupSearchOverlayKey uint64

type popupSearchState struct {
	open          bool
	wasOpen       bool
	hadPopupFocus bool
	highlight     int
	lastQuery     string
	pointer       [2]float32
	hasPointer    bool
	scrollToHL    bool
	trigger       ui.Handle
	popup         ui.Handle
	input         ui.Handle
}

func selectPopupSearch(c *ui.Context, single *string, multiple *[]string, choices []SelectOption, o SelectOptions, removable bool) ui.Element {
	return selectField(c, o, func(frame ui.Element) {
		disabled := frame.IsDisabled()
		query := o.Query
		st := ui.Local(frame, "popup-search", func() popupSearchState { return popupSearchState{highlight: -1} })
		ids := []string(nil)
		if multiple != nil {
			ids = *multiple
		} else if *single != "" {
			ids = []string{*single}
		}
		summary := selectSummary(c, ids, choices, o)
		panelFocused := st.popup.FocusWithin(c)
		if st.open && st.wasOpen && st.hadPopupFocus && !panelFocused && !frame.PressedInside() {
			st.open = false
			*query = ""
			st.lastQuery = ""
			st.highlight = -1
		}
		if disabled && st.open {
			st.open = false
			*query = ""
			st.lastQuery = ""
			st.highlight = -1
		}

		openPopup := func() {
			if disabled {
				return
			}
			if !st.open {
				st.open = true
				st.lastQuery = *query
				st.highlight = popupSearchInitialHighlight(choices, single, *query)
				st.scrollToHL = true
				st.hasPointer = false
			}
		}
		closePopup := func(returnFocus bool) {
			if st.open {
				st.open = false
				*query = ""
				st.lastQuery = ""
				st.highlight = -1
				c.Invalidate()
			}
			if returnFocus {
				st.trigger.Focus(c)
			}
		}

		var trigger ui.Element
		frame.Children(func() {
			height, insetStart, insetEnd, gap, iconSize := button.Medium.Height()-2, float32(12), float32(12), float32(6), float32(16)
			font, chipHeight := theme.FontBody, float32(28)
			if o.Variant == SelectMinimal {
				height, insetStart, insetEnd, gap, iconSize = 24, 8, 6, 6, 14
				font, chipHeight = 13, 24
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
					for _, id := range ids {
						c.Key("tag:" + id)
						label, glyph := selectLabel(c, id, choices, o)
						ui.Row(c).MaxWidthPercent(100).MinWidth(0).MinHeight(chipHeight).Gap(4).PaddingStart(8).Radius(4).Background(c.Theme().SurfacePressed).AlignItems(ui.Center).Children(func() {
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
					trigger = ui.ButtonBase(c).Bind(&st.trigger).Role(ui.RolePopUpButton).HasPopup(ui.PopupListBox).Expanded(st.open).
						MinWidth(0).Grow(1).Height(height).Padding(0).Label(o.Label).Value(summary).Tooltip(summary).
						Disabled(o.Disabled).Invalid(o.Invalid || o.Error != "").Busy(o.Loading).FocusRing(false)
					if o.Variant == SelectMinimal {
						trigger.FontSize(13)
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
				trigger = ui.ButtonBase(c).Bind(&st.trigger).Role(ui.RolePopUpButton).HasPopup(ui.PopupListBox).Expanded(st.open)
				if o.Variant == SelectMinimal {
					trigger.FontSize(13)
				}
				var glyph *ui.SVG
				if single != nil {
					_, glyph = selectLabel(c, *single, choices, o)
				}
				trigger.MinWidth(0).Grow(1).Height(height).Padding(0).PaddingStart(insetStart).PaddingEnd(insetEnd).Gap(gap).
					Label(o.Label).Value(summary).Tooltip(summary).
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
					text := summary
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

		confirm := func(choice SelectOption) {
			if disabled || o.Loading || o.Error != "" || choice.Disabled {
				return
			}
			if multiple != nil {
				selectToggle(multiple, choice.ID)
				*query = ""
				st.lastQuery = ""
				st.highlight = popupSearchFirstEnabled(choices)
				st.input.Focus(c)
				selectChanged(o)
				return
			}
			if *single != choice.ID {
				*single = choice.ID
				selectChanged(o)
			}
			closePopup(true)
		}

		var panel ui.Element
		if st.open {
			w, h := c.Size()
			r := frame.Bounds()
			ui.Overlay(c, func() {
				c.Key(popupSearchOverlayKey(frame.ID()))
				panel = ui.Box(c).Bind(&st.popup).Role(ui.RolePopup).KeepFocus().OnClick(func() {})
				track := selectPopupTrack{size: [2]float32{w, h}, bounds: r}
				previous := ui.Local(panel, "select-popup-geometry", func() selectPopupTrack { return selectPopupTrack{} })
				if *previous != track {
					*previous = track
					c.Invalidate()
				}
				selectPopupStyle(c, panel, frame, o, w)
				room := selectPopupRoom(h, r, o)
				listRoom := max(float32(1), room-popupSearchHeaderHeight)
				px, py, hasPtr := panel.PointerPosition()
				ptrMoved := hasPtr && (!st.hasPointer || px != st.pointer[0] || py != st.pointer[1])
				if hasPtr {
					st.pointer, st.hasPointer = [2]float32{px, py}, true
				}
				var searchInput ui.Element
				panel.Children(func() {
					placeholder := o.SearchPlaceholder
					if placeholder == "" {
						placeholder = i18n.Text(c, "searchResultsSearch", nil)
					}
					c.Key("search-header")
					ui.Row(c).FillWidth().MinWidth(0).Height(32).Padding(0, 8).Gap(6).AlignItems(ui.Center).Children(func() {
						ui.Icon(c, icons.Search()).Size(14, 14).Shrink(0).TextColor(c.Theme().TextMuted).AccessHidden(true)
						c.Key("search-input")
						searchInput = ui.TextInputBase(c, query).Bind(&st.input).AutoFocus().
							MinWidth(0).Grow(1).Height(28).Padding(0).FontSize(13).
							Placeholder(placeholder).Label(placeholder).FocusRing(false)
						if *query != "" {
							c.Key("clear-query")
							selectAction(c, i18n.Text(c, "selectClear", nil), icons.X(), o.Disabled, SelectMinimal).
								TabStop(false).KeepFocus().OnClick(func() {
								*query = ""
								st.lastQuery = ""
								st.highlight = popupSearchFirstEnabled(choices)
							})
						}
					})
					ui.Box(c).FillWidth().Height(1).Margin(4, 0).Background(c.Theme().Border.Alpha(.55))

					needle := strings.ToLower(strings.TrimSpace(*query))
					filtered := make([]SelectOption, 0, len(choices))
					for _, choice := range choices {
						if MatchOption(choice, needle) {
							filtered = append(filtered, choice)
						}
					}
					if *query != st.lastQuery {
						st.lastQuery = *query
						st.highlight = popupSearchFirstEnabled(filtered)
						st.scrollToHL = true
					} else if st.highlight < 0 || st.highlight >= len(filtered) || filtered[st.highlight].Disabled {
						st.highlight = popupSearchFirstEnabled(filtered)
					}

					if !o.Loading && o.Error == "" && len(filtered) > 0 {
						if searchInput.Shortcut(0, ui.KeyDown) {
							if next := popupSearchStep(filtered, st.highlight, 1); next >= 0 {
								st.highlight = next
								st.scrollToHL = true
							}
						} else if searchInput.Shortcut(0, ui.KeyUp) {
							if prev := popupSearchStep(filtered, st.highlight, -1); prev >= 0 {
								st.highlight = prev
								st.scrollToHL = true
							}
						}
					}
					if searchInput.Submitted() {
						if st.highlight >= 0 && st.highlight < len(filtered) {
							confirm(filtered[st.highlight])
						}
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
								if ptrMoved && item.Hovered() {
									st.highlight = i
								}
							}
							isHL := !choice.Disabled && i == st.highlight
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
					if searchInput.Shortcut(0, ui.KeyEscape) || panel.OverlayShortcut(0, ui.KeyEscape) {
						closePopup(true)
					} else if panel.PressedOutside() && frame.PressedOutside() {
						closePopup(false)
					}
				}
			})
		}

		st.hadPopupFocus = st.open && panel.Valid() && panel.FocusWithin()
		st.wasOpen = st.open
		trigger.Expanded(st.open)
		selectFrameState(c, frame, o, st.open)
	})
}

func popupSearchInitialHighlight(choices []SelectOption, single *string, query string) int {
	needle := strings.ToLower(strings.TrimSpace(query))
	first := -1
	idx := 0
	for _, choice := range choices {
		if !MatchOption(choice, needle) {
			continue
		}
		if !choice.Disabled {
			if first < 0 {
				first = idx
			}
			if single != nil && *single != "" && choice.ID == *single {
				return idx
			}
		}
		idx++
	}
	return first
}

func popupSearchFirstEnabled(choices []SelectOption) int {
	for i, choice := range choices {
		if !choice.Disabled {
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
