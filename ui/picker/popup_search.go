package picker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const popupSearchHeaderHeight float32 = 41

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
	tok := theme.TokensOf(c)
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
		if st.query != query || st.key == "" {
			closePopup(false)
			st.query = query
			st.key = nextPickerKey("picker-search-")
		}
		if st.hadPopupFocus && !st.popup.FocusWithin(c) && !frame.PressedInside() {
			closePopup(false)
		}
		var trigger ui.Element
		frame.Children(func() {
			height, insetStart, insetEnd, gap, iconSize := button.Medium.Height()-2, float32(12), float32(12), float32(6), float32(16)
			font, chipHeight := tok.Typography.Body, float32(28)
			if o.Variant == SelectMinimal {
				height, insetStart, insetEnd, gap, iconSize = 24, 8, 6, 6, 14
				if o.FlushLeading {
					insetStart = 0
				}
				font, chipHeight = tok.Typography.Label, 24
			}
			if removable && multiple != nil {
				vertical := float32(4)
				if o.Variant == SelectMinimal {
					vertical = 0
					if len(ids) > 0 && !o.FlushLeading {
						insetStart = 4
					}
				}
				ui.Row(c).MinWidth(0).Grow(1).Wrap().Gap(gap).Padding(vertical, 0).PaddingStart(insetStart).PaddingEnd(insetEnd).AlignItems(ui.Center).Children(func() {
					togglePopup := func() {
						if st.open {
							closePopup(true)
						} else {
							openPopup()
						}
					}
					renderSelectedChips(c, ids, tags, font, chipHeight, togglePopup)
					c.Key("trigger")
					// The dropdown trigger owns the popup independently of the chip strip.
					trigger = ui.ButtonBase(c).Bind(st.trigger).Role(ui.RolePopUpButton).HasPopup(ui.PopupListBox).Expanded(st.open).
						MinWidth(0).Grow(1).Height(height).Padding(0).Label(o.Label).Value(summary.text).Tooltip(summary.text).
						Disabled(o.Disabled).Invalid(o.Invalid || o.Error != "").Busy(o.Loading).FocusRing(false)
					if o.Variant == SelectMinimal {
						trigger.FontSize(tok.Typography.Label)
					}
					trigger.OnClick(togglePopup)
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
				// The dropdown trigger hosts the value and disclosure as one focus target.
				trigger = ui.ButtonBase(c).Bind(st.trigger).Role(ui.RolePopUpButton).HasPopup(ui.PopupListBox).Expanded(st.open)
				if o.Variant == SelectMinimal {
					trigger.FontSize(tok.Typography.Label)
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
				st.activeID = choice.ID
				st.scrollToHL = true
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
			panel = renderPopupSearchPanel(c, frame, st, choices, ids, multiple, query, o, available, confirm, closePopup)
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
	q := searchmatch.Compile(query, searchmatch.ModeSubstring)
	first := ""
	for _, choice := range choices {
		if !matchOptionQuery(choice, q) {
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
