package picker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const popupSearchHeaderHeight float32 = 41

type popupSearchState struct {
	selectDraft
	core    pickercore.PopupSearchState
	scratch pickerScratch
	trigger *ui.Handle
	popup   *ui.Handle
	input   *ui.Handle
}

// Close discards the open draft and releases scratch storage when MyGo retires the field.
func (s *popupSearchState) Close() error {
	s.core.Close()
	_ = s.scratch.Close()
	return s.selectDraft.Close()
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
		rawCatalog := st.scratch.bind(choices)
		var unique []int
		activeCatalog := rawCatalog
		var indexMap []int
		if st.core.IsOpen() {
			// While open, feed the same addressable unique catalog (skipping empty
			// and duplicate IDs) to summary and unavailable chips as rendered rows.
			unique = pickercore.UniqueIndices(rawCatalog, &st.scratch.scratch)
			activeCatalog = st.scratch.bindIndexed(rawCatalog, unique)
			indexMap = unique
		}
		ids := []string(nil)
		if multiple != nil {
			ids = *multiple
		} else if *single != "" {
			ids = []string{*single}
		}
		summary, tags := selectSummary(ids, choices, activeCatalog, indexMap, o.MissingLabels, removable, &st.scratch.scratch)
		openPopup := func() {
			if unavailable {
				return
			}
			singleID := ""
			if single != nil {
				singleID = *single
			}
			wx, wy, inWindow := c.Root().PointerPosition()
			u := pickercore.UniqueIndices(rawCatalog, &st.scratch.scratch)
			if st.core.Open(rawCatalog, u, singleID, *query, inWindow, wx, wy) {
				st.selectDraft.open = true
			}
		}
		closePopup := func(returnFocus bool) {
			if st.core.Close() {
				st.discard()
				st.scratch.releasePopup()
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
		if st.core.ShouldDismissOnBlur(st.popup.FocusWithin(c), frame.PressedInside()) {
			closePopup(false)
		}
		var trigger ui.Element
		frame.Children(func() {
			height, insetStart, insetEnd, gap, iconSize := button.Medium.Height()-2, float32(12), float32(12), float32(6), float32(16)
			chipHeight := float32(28)
			if o.Variant == SelectMinimal {
				height, insetStart, insetEnd, gap, iconSize = 24, 8, 6, 6, 14
				if o.FlushLeading {
					insetStart = 0
				}
				chipHeight = 24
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
						if st.core.IsOpen() {
							closePopup(true)
						} else {
							openPopup()
						}
					}
					renderSelectedChips(c, choices, tags, chipHeight, togglePopup)
					c.Key("trigger")
					// The dropdown trigger owns the popup independently of the chip strip.
					trigger = ui.ButtonBase(c).Bind(st.trigger).Role(ui.RolePopUpButton).HasPopup(ui.PopupListBox).Expanded(st.core.IsOpen()).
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
							ui.Text(c, selectPlaceholder(c, o)).Grow(1).MinWidth(0).SingleLine().TextColor(tok.Text.Muted).AccessHidden(true)
						})
					}
				})
			} else {
				c.Key("trigger")
				// The dropdown trigger hosts the value and disclosure as one focus target.
				trigger = ui.ButtonBase(c).Bind(st.trigger).Role(ui.RolePopUpButton).HasPopup(ui.PopupListBox).Expanded(st.core.IsOpen())
				if o.Variant == SelectMinimal {
					trigger.FontSize(tok.Typography.Label)
				}
				var glyph *ui.SVG
				if single != nil {
					glyph = summary.icon
					if len(ids) == 0 {
						_, glyph = selectLabel(*single, choices, activeCatalog, indexMap, o)
					}
				}
				trigger.MinWidth(0).Grow(1).Height(height).Padding(0).PaddingStart(insetStart).PaddingEnd(insetEnd).Gap(gap).
					Label(o.Label).Value(summary.text).Tooltip(summary.text).
					Disabled(o.Disabled).Invalid(o.Invalid || o.Error != "").Busy(o.Loading).FocusRing(false)
				trigger.OnClick(func() {
					if st.core.IsOpen() {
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
						value.TextColor(tok.Text.Muted)
					}
				})
			}
			selectClear(c, frame, o, ids, func() {
				if multiple != nil {
					*multiple, _ = pickercore.ClearIDs(*multiple)
				} else {
					*single = ""
				}
				closePopup(true)
			})
			c.Key("disclose")
			selectAction(c, i18n.Text(c, "selectOpen", nil), selectDiscloseIcon(st.core.IsOpen()), o.Disabled, o.Variant).TabStop(false).OnClick(func() {
				if st.core.IsOpen() {
					closePopup(true)
				} else {
					openPopup()
				}
			})
		})

		var available func() bool
		if st.core.IsOpen() {
			available = overlay.WatchAnchor(c, frame, nil, func() { closePopup(false) })
		}
		confirmID := func(id string) {
			if !st.core.IsOpen() || available == nil || !available() || o.Loading || o.Error != "" {
				return
			}
			// Re-validate the captured ID against the live choices slice so
			// in-place swaps, deletions, or disabling before click/submit never
			// confirm a stale or unavailable option.
			if _, ok := pickercore.ValidateEnabledChoice(rawCatalog, id); !ok {
				return
			}
			if multiple != nil {
				*multiple = pickercore.ToggleID(*multiple, id)
				*query = ""
				st.scratch.queryCache.Clear()
				st.core.ConfirmMulti(id)
				st.input.Focus(c)
				selectChanged(o)
				return
			}
			closePopup(true)
			if *single != id {
				*single = id
				selectChanged(o)
			}
		}

		var panel ui.Element
		if available != nil {
			panel = renderPopupSearchPanel(c, frame, st, choices, rawCatalog, activeCatalog, unique, ids, multiple, query, o, available, confirmID, closePopup)
		}

		// Anchor the overlay in focusOrder at frame (skipping frame and trigger during
		// Tab/Shift+Tab while open) so forward Tab advances to the following control
		// and Shift+Tab moves to the preceding control instead of wrapping the form.
		if st.core.IsOpen() {
			frame.TabStop(false)
			trigger.TabStop(false)
		} else {
			st.scratch.releasePopup()
		}
		st.core.SetHadPopupFocus(st.core.IsOpen() && panel.Valid() && panel.FocusWithin())
		trigger.Expanded(st.core.IsOpen())
		selectFrameState(c, frame, o, st.core.IsOpen())
	})
}
