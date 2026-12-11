package picker

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
)

func mountPopupSearchOverlay(st *popupSearchCtrl, pl SelectPlacement) {
	c := st.c
	ui.Show(st.openSig, func() {
		st.available = overlay.WatchAnchorWith(st.frame, overlay.WatchAnchorOptions{
			Open:     st.openSig,
			Disabled: st.disReader,
			Discard: func() {
				st.closePopup(false)
			},
		})
		ui.OnCleanup(func() { st.available = nil })

		ui.AttachTo(st.frame, selectPlacementToUI(pl), func(panel ui.Element) {
			st.panel = panel
			st.rowEls = make(map[string]ui.Element)
			ui.OnCleanup(func() {
				if st.panel == panel {
					st.panel = ui.Element{}
				}
				st.searchIn = nil
				st.rowEls = nil
			})

			panel.Role(ui.RolePopup).KeepFocus()
			styleSelectPopupPanel(panel, st.frame, st.ro, st.tokens, st.dirReader, st.anchorLay, st.winSize)

			panel.OnPointerMove(func(x, y float32) {
				moved := !st.hasPtr || overlay.PointerMoved(x, y, st.lastPtrX, st.lastPtrY, 0)
				st.lastPtrX, st.lastPtrY = x, y
				st.hasPtr = true
				if moved {
					st.ptrMoved = true
					if id := st.hoveredOptID; id != "" && st.alive {
						snap := st.snapMemo.Peek()
						if idx, ok := snap.byID[id]; ok && idx >= 0 && idx < len(snap.list) && !snap.list[idx].Disabled {
							if st.core.Hover(id) {
								st.activeID.Set(id)
							}
						}
					}
				}
			})

			panel.OnPressOutside(func() {
				if st.alive && st.openSig.Peek() && !st.pressedIn {
					st.closePopup(false)
				}
			})

			panel.OnFocusLeave(func() {
				if !st.alive || !st.openSig.Peek() || st.pressedIn {
					return
				}
				st.closePopup(false)
			})

			readQueryText := func() string {
				if q := st.activeQueryTracked(); q != nil {
					return q.Get()
				}
				return ""
			}

			type popupFilteredSnap struct {
				rows        []popupDisplayRow
				filtered    []int
				unique      []int
				reserveIcon bool
				query       pickercore.Query
				queryText   string
			}
			filteredMemo := ui.NewMemoFunc(func() popupFilteredSnap {
				snap := st.snapMemo.Get()
				cat := st.ps.bind(snap.list)
				unique := pickercore.UniqueIndices(cat, &st.ps.scratch)
				qt := readQueryText()
				q := st.ps.queryCache.Compile(qt)
				filtered := pickercore.FilterOptions(cat, unique, q, &st.ps.scratch)
				return popupFilteredSnap{
					rows:        buildPopupDisplayRows(snap.list, filtered),
					filtered:    slices.Clone(filtered),
					unique:      slices.Clone(unique),
					reserveIcon: hasAnySelectIcon(snap.list, unique),
					query:       q,
					queryText:   qt,
				}
			}, func(a, b popupFilteredSnap) bool {
				return a.queryText == b.queryText &&
					a.reserveIcon == b.reserveIcon &&
					slices.Equal(a.filtered, b.filtered) &&
					popupDisplayRowsEqual(a.rows, b.rows)
			})

			// Sync PopupSearchState highlight whenever filter or catalog changes.
			ui.WatchFunc(func() popupFilteredSnap {
				return filteredMemo.Get()
			}, func(fs, _ popupFilteredSnap) {
				if !st.alive || !st.openSig.Peek() {
					return
				}
				snap := st.snapMemo.Peek()
				cat := selectOptionCatalog(snap.list)
				st.core.SyncFilter(cat, fs.filtered, fs.queryText)
				nextID := st.core.ActiveID()
				if st.activeID.Peek() != nextID {
					st.activeID.Set(nextID)
				}
			}, func(a, b popupFilteredSnap) bool {
				return a.queryText == b.queryText && slices.Equal(a.filtered, b.filtered)
			})

			var keys *overlay.PreeditTracker

			panel.Children(func() {
				placeholder := func() string {
					if ph := st.ro.readSearchPlaceholder(); ph != "" {
						return ph
					}
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "searchResultsSearch", nil)
				}

				searchRow := overlay.SearchRow(32, 6).Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(0, 8))
				overlay.ApplySearchRowFocus(searchRow, st.tokens.Peek().Radius.Control)
				searchRow.Children(func() {
					hub := overlay.NewInputHub()
					hub.Wrap(func() {
						var searchIn *ui.TextInputElement
						if st.ro.queryDyn {
							searchIn = input.Input(st.activeQuery(), input.Options{
								Size:            button.Small,
								Appearance:      input.Borderless,
								Icon:            icons.Search(),
								LabelFunc:       placeholder,
								PlaceholderFunc: placeholder,
								DisabledFunc:    st.ro.readDisabled,
								ValueFunc:       st.ro.readQuery,
							})
						} else {
							searchIn = input.Input(st.activeQuery(), input.Options{
								Size:            button.Small,
								Appearance:      input.Borderless,
								Icon:            icons.Search(),
								LabelFunc:       placeholder,
								PlaceholderFunc: placeholder,
								DisabledFunc:    st.ro.readDisabled,
							})
						}
						st.searchIn = searchIn
						searchIn.AutoFocus()
						searchIn.Style(s.Dynamic(func() s.Attr {
							return s.FontSize(st.tokens.Get().Typography.Label)
						}))

						keys = overlay.TrackPreedit(searchIn, hub)

						searchIn.OnTextKey(func(k ui.TextKey) bool {
							if keys.Composing(k) {
								return k.Key == ui.KeyEnter || k.Key == ui.KeyEscape || k.Key == ui.KeyDown || k.Key == ui.KeyUp
							}
							return false
						})

						keys.OnShortcut(searchIn.Element, 0, ui.KeyEscape, func() {
							if st.alive && st.openSig.Peek() {
								ret := st.available == nil || st.available()
								st.closePopup(ret)
							}
						})

						stepNav := func(action pickercore.NavAction) {
							if !st.alive || !st.openSig.Peek() || ui.Untrack(st.ro.readLoading) || ui.Untrack(st.ro.readError) != "" {
								return
							}
							st.ptrMoved = false
							fs := filteredMemo.Peek()
							snap := st.snapMemo.Peek()
							cat := selectOptionCatalog(snap.list)
							curIdx := st.core.SyncFilter(cat, fs.filtered, fs.queryText)
							nextIdx := st.core.Step(cat, fs.filtered, curIdx, action, 1)
							nextID := st.core.ActiveID()
							st.activeID.Set(nextID)
							if nextIdx >= 0 && nextIdx < len(fs.filtered) {
								if row, ok := st.rowEls[nextID]; ok && row.Valid() {
									row.ScrollIntoView(ui.ScrollIntoViewOptions{})
								}
							}
						}

						keys.OnShortcut(searchIn.Element, 0, ui.KeyDown, func() {
							stepNav(pickercore.NavNext)
						})
						keys.OnShortcut(searchIn.Element, 0, ui.KeyUp, func() {
							stepNav(pickercore.NavPrev)
						})

						searchIn.OnSubmit(func() {
							if !st.alive || !st.openSig.Peek() || keys.Marked() || ui.Untrack(searchIn.Composing) {
								return
							}
							if st.probe.IsDisabledSync() {
								st.closePopupKeepQuery()
								return
							}
							if id := st.activeID.Peek(); id != "" {
								st.confirmID(id)
							}
						})
					}).Style(s.Grow(1), s.MinWidth(0))

					hasQueryText := ui.NewMemo(func() bool { return readQueryText() != "" })
					ui.Show(hasQueryText, func() {
						clearBtn := button.IconButton(
							func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectClear", nil) },
							icons.X(),
							button.Style{
								Variant:          button.Quiet,
								Size:             button.Mini,
								DisabledFunc:     st.ro.readDisabled,
								ReduceMotionFunc: st.ro.reduced.Get,
							},
						).TabStop(false).KeepFocus()
						clearGuard := attachPressReleaseGuard(clearBtn, st.probe, func() bool { return st.disReader.Peek() })
						clearBtn.OnClick(func() {
							if st.probe.IsDisabledSync() {
								st.closePopupKeepQuery()
								return
							}
							if !clearGuard.AllowClick() || !st.openSig.Peek() {
								return
							}
							if st.available != nil && !st.available() {
								return
							}
							st.clearQuery(st.activeQuery())
							st.ps.queryCache.Clear()
							snap := st.snapMemo.Peek()
							cat := selectOptionCatalog(snap.list)
							fs := filteredMemo.Peek()
							st.core.ResetAfterClearQuery(cat, fs.unique)
							st.activeID.Set(st.core.ActiveID())
						})
					})
				})

				divider.Divider(divider.Options{Hairline: true, Decorative: true}).Style(s.Margin(4, 0))

				// Sync ARIA ActiveDescendant on the search input.
				ui.Effect(func() {
					id := st.activeID.Get()
					if st.searchIn == nil || !st.searchIn.Valid() {
						return
					}
					if id != "" {
						if row, ok := st.rowEls[id]; ok && row.Valid() {
							st.searchIn.ActiveDescendant(row)
							return
						}
					}
					st.searchIn.ActiveDescendant(ui.Element{})
				})

				listBox := ui.ScrollView().
					Role(ui.RoleListBox).
					Multiselectable(st.multi)
				if st.ro.labelDyn {
					listBox.Label(st.ro.readLabel)
				} else if st.ro.initLabel != "" {
					listBox.Label(st.ro.initLabel)
				}
				if st.searchIn != nil && st.searchIn.Valid() {
					st.searchIn.Controls(listBox)
				}
				listBox.Style(s.Dynamic(func() s.Attr {
					listRoom := max(float32(1), st.maxHeight.Get()-popupSearchHeaderHeight)
					return s.Of(s.Width(s.Fill), s.MaxHeight(listRoom))
				}))

				listBox.Children(func() {
					showStatus := ui.NewMemo(func() bool {
						return st.ro.readLoading() || st.ro.readError() != ""
					})
					ui.DynamicOn(showStatus.Get, func(hasStatus bool) {
						if hasStatus {
							mountSelectStatus(c, st.ro, st.tokens)
							return
						}

						if st.multi {
							mountUnavailableSelectedChips(
								c,
								st.multiple,
								st.snapMemo,
								st.ro,
								st.tokens,
								st.probe,
								func() bool {
									if !st.alive || !st.writable || !st.openSig.Peek() || c.WindowHidden().Peek() || st.disReader.Peek() || ui.Untrack(st.ro.readLoading) || ui.Untrack(st.ro.readError) != "" {
										return false
									}
									if st.available != nil && !st.available() {
										return false
									}
									if st.probe.IsDisabledSync() {
										st.closePopupKeepQuery()
										return false
									}
									return true
								},
								func() {
									if st.searchIn != nil && st.searchIn.Valid() {
										st.searchIn.Focus()
									}
								},
							)
						}

						rowsReader := ui.NewMemoFunc(func() []popupDisplayRow {
							return filteredMemo.Get().rows
						}, popupDisplayRowsEqual)

						ui.For(rowsReader, func(r popupDisplayRow) string { return r.key }, func(r popupDisplayRow) {
							if r.isHeading {
								mountSelectHeading(r.heading, st.tokens)
								return
							}
							optID := r.id
							readChoice := func() SelectOption {
								snap := st.snapMemo.Get()
								if idx, ok := snap.byID[optID]; ok && idx >= 0 && idx < len(snap.list) {
									return snap.list[idx]
								}
								return SelectOption{ID: optID, Disabled: true}
							}
							readSelected := func() bool {
								if st.multi {
									return slices.Contains(st.multiple.Get(), optID)
								}
								return st.single != nil && st.single.Get() == optID
							}
							readHighlighted := func() bool {
								return !readChoice().Disabled && st.activeID.Get() == optID
							}

							item := ui.Row().Role(ui.RoleOption).KeepFocus()
							item.Checked(readSelected)
							item.AccessSelected(readSelected)

							st.rowEls[optID] = item
							if st.activeID.Peek() == optID && st.searchIn != nil && st.searchIn.Valid() {
								st.searchIn.ActiveDescendant(item)
							}
							ui.OnCleanup(func() {
								if st.rowEls != nil && st.rowEls[optID] == item {
									delete(st.rowEls, optID)
								}
							})

							rowGuard := styleSelectOptionRow(
								item,
								readChoice,
								readSelected,
								st.multi,
								func() bool { return st.ro.readVariant() == SelectMinimal },
								readHighlighted,
								func() bool { return filteredMemo.Get().reserveIcon },
								func() pickercore.Query { return filteredMemo.Get().query },
								st.tokens,
								st.probe,
								nil,
								nil,
							)

							item.OnHover(func(in bool) {
								if in {
									st.hoveredOptID = optID
								} else if st.hoveredOptID == optID {
									st.hoveredOptID = ""
								}
								if !in || !st.alive || !st.ptrMoved {
									return
								}
								if !ui.Untrack(readChoice).Disabled && st.core.Hover(optID) {
									st.activeID.Set(optID)
								}
							})

							item.OnClick(func() {
								if !st.alive || ui.Untrack(readChoice).Disabled {
									return
								}
								if st.probe.IsDisabledSync() {
									st.closePopupKeepQuery()
									return
								}
								if !rowGuard.AllowClick() {
									return
								}
								st.confirmID(optID)
							})
						})

						isEmpty := ui.NewMemo(func() bool {
							return len(filteredMemo.Get().rows) == 0
						})
						ui.Show(isEmpty, func() {
							ui.Text(func() string {
								return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectEmpty", nil)
							}).Style(s.Dynamic(func() s.Attr {
								return s.Of(s.Padding(8, 12), s.TextColor(st.tokens.Get().Text.Muted))
							}))
						})
					})
				})
			})

			panel.OverlayShortcut(0, ui.KeyEscape, func() {
				if !st.alive || !st.openSig.Peek() {
					return
				}
				if keys != nil && keys.Marked() {
					return
				}
				ret := st.available == nil || st.available()
				st.closePopup(ret)
			})
		})
	})
}
