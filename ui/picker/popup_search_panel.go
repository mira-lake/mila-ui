package picker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
)

func mountPopupSearchOverlay(st *popupSearchCtrl, pl SelectPlacement) {
	c := st.c
	minimal := st.ro.variant == SelectMinimal
	ui.Show(st.openSig, func() {
		st.available = overlay.WatchAnchorWith(st.frame, overlay.WatchAnchorOptions{
			Open:     st.openSig,
			Disabled: st.dis,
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
						if idx, ok := snap.index.Position(id, true); ok && !snap.list[idx].Disabled {
							if st.core.Hover(id) {
								st.activeID.Set(id)
							}
						}
					}
				}
			})

			panel.OnPressOutside(func() {
				if st.alive && st.openSig.Peek() && !st.dis.pressedIn() {
					st.closePopup(false)
				}
			})

			panel.OnFocusLeave(func() {
				if !st.alive || !st.openSig.Peek() || st.dis.pressedIn() {
					return
				}
				st.closePopup(false)
			})

			readQueryText := func() string {
				if st.ro.query != nil {
					return st.ro.query.Get()
				}
				return ""
			}

			type popupFilteredSnap struct {
				*popupSnapshot
				filtered  []int
				queryText string
			}
			filteredMemo := ui.NewMemo(func() *popupFilteredSnap {
				snap := st.snapMemo.Get()
				cat := snap.index.Catalog
				unique := snap.popupIndices(&st.ps)
				qt := readQueryText()
				q := st.ps.queryCache.Compile(qt)
				filtered := pickercore.FilterOptions(cat, unique, q, &st.ps.scratch)
				return &popupFilteredSnap{
					popupSnapshot: buildPopupSnapshot(cat, filtered, q, qt),
					filtered:      filtered,
					queryText:     qt,
				}
			})

			// The filter borrows popup scratch. Publish every catalog or query
			// change, including disabled-state changes at unchanged positions.
			ui.Watch(filteredMemo.Get, func(fs, _ *popupFilteredSnap) {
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
			})

			var keys *overlay.PreeditTracker

			panel.Children(func() {
				placeholder := func() string {
					return st.ro.searchPlaceholderText(c)
				}

				searchRow := overlay.SearchRow(32, 6).Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(0, 8))
				overlay.ApplySearchRowFocus(searchRow, st.tokens.Peek().Radius.Control)
				searchRow.Children(func() {
					hub := overlay.NewInputHub()
					hub.Wrap(func() {
						searchIn := input.Input(st.ro.query, input.Options{
							Size:        button.Small,
							Appearance:  input.Borderless,
							Icon:        icons.Search,
							Label:       placeholder,
							Placeholder: placeholder,
						})
						searchIn.Disabled(func() bool { return st.dis.Get() })
						st.searchIn = searchIn
						ui.OnCleanup(func() {
							if st.searchIn == searchIn {
								st.searchIn = nil
							}
						})
						searchIn.AutoFocus()
						searchIn.Style(paintutil.LabelSize(st.tokens))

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
							if !st.alive || !st.openSig.Peek() || st.ro.hasStatusPeek() {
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
							if st.dis.syncNow() {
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
							i18n.Live(c, "selectClear"),
							icons.X(),
							button.Style{
								Variant: button.Quiet,
								Size:    button.Mini,
							},
						).Disabled(func() bool { return st.dis.Get() }).TabStop(false).KeepFocus()
						bindPickerClick(clearBtn, st.dis, false, func() bool {
							if st.dis.syncNow() {
								st.closePopupKeepQuery()
								return false
							}
							return st.openSig.Peek() && (st.available == nil || st.available())
						}, func() {
							st.clearQuery()
							st.ps.queryCache.Clear()
							snap := st.snapMemo.Peek()
							cat := selectOptionCatalog(snap.list)
							st.core.ResetAfterClearQuery(cat, snap.popupIndices(&st.ps))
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
				mount.BindLabel(listBox, st.ro.label)
				if st.searchIn != nil && st.searchIn.Valid() {
					st.searchIn.Controls(listBox)
				}
				listBox.Style(
					s.Width(s.Fill),
					s.MaxHeight(func() float32 {
						return max(float32(1), st.maxHeight.Get()-popupSearchHeaderHeight)
					}),
				)

				listBox.Children(func() {
					ui.DynamicOn(func() bool {
						return st.ro.hasStatus()
					}, func(hasStatus bool) {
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
								st.dis,
								func() bool {
									if !st.alive || !st.writable || !st.openSig.Peek() || c.WindowHidden().Peek() || st.dis.Peek() || st.ro.hasStatusPeek() {
										return false
									}
									if st.available != nil && !st.available() {
										return false
									}
									if st.dis.syncNow() {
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

						isSelected := selectionReader(st.single, st.multiple)
						forPopupRows(func() *popupSnapshot { return filteredMemo.Get().popupSnapshot }, func(r popupDisplayRow) {
							if r.heading != "" {
								mountSelectHeading(r.heading, st.tokens)
								return
							}
							optID := r.id
							readChoice := selectRowChoice(st.snapMemo, optID)
							readSelected := isSelected(optID)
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

							allowClick := styleSelectOptionRow(
								item,
								readChoice,
								readSelected,
								st.multi,
								minimal,
								readHighlighted,
								func() bool { return st.snapMemo.Get().index.ReserveIcon },
								func() searchmatch.Query { return filteredMemo.Get().smQuery },
								st.tokens,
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
								if !readers.UntrackValue(readChoice).Disabled && st.core.Hover(optID) {
									st.activeID.Set(optID)
								}
							})

							item.OnClick(func() {
								if !st.alive || readers.UntrackValue(readChoice).Disabled || !allowClick() {
									return
								}
								if st.dis.syncNow() {
									st.closePopupKeepQuery()
									return
								}
								st.confirmID(optID)
							})
						})

						ui.Show(func() bool { return len(filteredMemo.Get().keys) == 0 }, func() {
							ui.Text(i18n.Live(c, "selectEmpty")).Style(s.Padding(8, 12), paintutil.MutedText(st.tokens))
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
