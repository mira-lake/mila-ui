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
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
)

var suppressedPopupSnap = popupSnapshot{suppressed: true}

func mountPopupSearchOverlay(st *popupSearchCtrl, pl SelectPlacement) {
	c := st.c
	register := overlay.CardPanelRegistration()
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
			if register != nil {
				register(panel)
			}
			st.panel = panel
			st.rowEls = make(map[string]ui.Element)
			ui.OnCleanup(func() {
				if st.panel == panel {
					st.panel = ui.Element{}
					st.searchIn = nil
					st.rowEls = nil
				}
			})

			panel.Role(ui.RolePopup).KeepFocus()
			styleSelectPopupPanel(panel, st.frame, st.ro, st.tokens, st.dirReader, st.anchorLay, st.winSize)

			bindPopupPointer(c, panel, func() {
				if id := st.hoveredOptID; id != "" && st.alive {
					snap := st.snapMemo.Peek()
					if idx, ok := snap.index.Position(id, true); ok && !snap.list[idx].Disabled {
						if st.core.Hover(id) {
							st.activeID.Set(id)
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
				if !st.alive || !st.openSig.Peek() || st.dis.deferBlur(panel, func() {
					if !st.alive || st.panel != panel || !st.openSig.Peek() {
						return
					}
					if st.frame.Valid() && ui.Untrack(st.frame.FocusWithin) && !st.dis.Peek() && st.searchIn != nil && st.searchIn.Valid() {
						st.searchIn.Focus()
					} else {
						st.closePopup(false)
					}
				}) {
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
			var sess multiPopupSession
			lastShownQuery := ""
			if st.ro.query != nil {
				lastShownQuery = st.ro.query.Peek()
			}
			filteredMemo := ui.NewMemo(func() *popupFilteredSnap {
				if st.ro.hasStatus() {
					return &popupFilteredSnap{
						popupSnapshot: &suppressedPopupSnap,
						queryText:     lastShownQuery,
					}
				}
				snap := st.snapMemo.Get()
				cat := snap.index.Catalog
				unique := snap.popupIndices(&st.ps)
				qt := readQueryText()
				lastShownQuery = qt
				q := st.ps.queryCache.Compile(qt)
				filtered := pickercore.FilterOptions(cat, unique, q, &st.ps.scratch)
				ps := buildPopupSnapshot(cat, filtered, q, qt)
				ps.uniqueCount = len(unique)
				return &popupFilteredSnap{
					popupSnapshot: ps,
					filtered:      filtered,
					queryText:     qt,
				}
			})

			// The filter borrows popup scratch. Publish every catalog or query
			// change, including disabled-state changes at unchanged positions.
			ui.Watch(filteredMemo.Get, func(fs, prev *popupFilteredSnap) {
				if !st.alive || !st.openSig.Peek() || fs.suppressed {
					return
				}
				queryChanged := prev == nil || fs.queryText != prev.queryText
				snap := st.snapMemo.Peek()
				cat := selectOptionCatalog(snap.list)
				prevActive := st.activeID.Peek()
				reinit := st.deferInit && fs.queryText == st.deferInitQuery
				// An empty or disabled batch cannot establish the initial selection.
				if !reinit || len(fs.enabledIDs) > 0 {
					st.deferInit, st.deferInitQuery = false, ""
				}
				if reinit {
					st.core.Close()
					st.core.Open(cat, fs.filtered, st.single.Peek(), fs.queryText)
				} else {
					st.core.SyncFilter(cat, fs.filtered, fs.queryText)
				}
				nextID := st.core.ActiveID()
				if prevActive != nextID {
					st.activeID.Set(nextID)
				}
				resetViewport := queryChanged || (prevActive == "" && nextID != "")
				if prev != nil && prev.suppressed && resetViewport {
					sess.dropHandoff = true
				}
				if resetViewport && nextID != "" {
					st.vscroll.request(nextID)
				} else if prev != nil && !prev.suppressed && nextID != "" {
					before, _ := prev.rowIndex(nextID)
					after, _ := fs.rowIndex(nextID)
					if row := st.rowEls[nextID]; before != after && row.Valid() && !row.Shown().Empty() {
						st.vscroll.request(nextID)
					}
				}
			})

			var keys *overlay.PreeditTracker

			panel.Children(func() {
				placeholder := func() string {
					return st.ro.searchPlaceholderText(c)
				}

				searchRow := overlay.SearchRow(popupSearchRowHeight, 6).Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(0, 8))
				overlay.ApplySearchRowFocus(searchRow, 0)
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

						searchIn.Element.OnKey(func(k ui.KeyEvent) bool {
							return mount.RepeatEnter(k) || k.Key == ui.KeyEscape && k.Mods == 0 && (keys.Marked() || k.Repeat)
						})

						stepNav := func(action pickercore.NavAction) {
							if !st.alive || !st.openSig.Peek() || st.ro.hasStatusPeek() {
								return
							}

							fs := filteredMemo.Peek()
							snap := st.snapMemo.Peek()
							cat := selectOptionCatalog(snap.list)
							curIdx := st.core.SyncFilter(cat, fs.filtered, fs.queryText)
							nextIdx := st.core.Step(cat, fs.filtered, curIdx, action, 1)
							nextID := st.core.ActiveID()
							st.activeID.Set(nextID)
							if nextIdx >= 0 && nextIdx < len(fs.filtered) {
								if !st.rowEls[nextID].Valid() {
									st.vscroll.request(nextID)
								} else {
									st.vscroll.scrollRow(nextID, st.rowEls)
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
							if st.ro.hasStatusPeek() {
								return
							}
							snap := st.snapMemo.Peek()
							cat := selectOptionCatalog(snap.list)
							st.core.ResetAfterClearQuery(cat, snap.popupIndices(&st.ps))
							nextID := st.core.ActiveID()
							st.activeID.Set(nextID)
							st.vscroll.request(nextID)
						})
					})
				})

				divider.Divider(divider.Options{Hairline: true, Decorative: true}).Style(s.Margin(popupSearchDividerMargin, 0))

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

				listMaxH := func() float32 {
					return st.maxHeight.Get()
				}
				readSnap := func() *popupSnapshot { return filteredMemo.Get().popupSnapshot }
				rowHost := popupListHost{
					single:   st.single,
					multiple: st.multiple,
					snapMemo: st.snapMemo,
					readSnap: readSnap,
					ro:       st.ro,
					dis:      st.dis,
					visuals:  st.tokens,
					activeID: st.activeID,
					bindRow: func(optID string, item ui.Element) {
						if st.rowEls != nil {
							st.rowEls[optID] = item
						}
						if st.activeID.Peek() == optID && st.searchIn != nil && st.searchIn.Valid() {
							st.searchIn.ActiveDescendant(item)
						}
						ui.OnCleanup(func() {
							if st.rowEls != nil && st.rowEls[optID] == item {
								delete(st.rowEls, optID)
								if st.hoveredOptID == optID {
									st.hoveredOptID = ""
								}
							}
						})
					},
					onHover: func(optID string, in bool, readChoice func() SelectOption) {
						if in {
							st.hoveredOptID = optID
						} else if st.hoveredOptID == optID {
							st.hoveredOptID = ""
						}
					},
					onClick: func(optID string, readChoice func() SelectOption, allowClick func() bool) {
						if !st.alive || readers.UntrackValue(readChoice).Disabled || !allowClick() {
							return
						}
						if st.dis.syncNow() {
							st.closePopupKeepQuery()
							return
						}
						st.confirmID(optID)
					},
					canActUnavail: func() bool {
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
					onUnavailRemoved: func() {
						if st.searchIn != nil && st.searchIn.Valid() {
							st.searchIn.Focus()
						}
					},
				}

				if st.multi {
					rowHost.click.Watch(panel)
				}

				ui.DynamicOn(func() uint8 {
					return sess.contentKind(st.ro, readSnap, st.activeID.Peek(), st.rowEls)
				}, func(kind uint8) {
					if kind == popupContentVirtual {
						listBox := ui.Column().
							Role(ui.RoleListBox).
							Multiselectable(st.multi)
						mount.BindLabel(listBox, st.ro.label)
						if st.searchIn != nil && st.searchIn.Valid() {
							st.searchIn.Controls(listBox)
						}
						listBox.Style(s.Width(s.Fill), s.MinWidth(0))
						listBox.Children(func() {
							st.ro.virtualList.mount(&rowHost, &sess, st.vscroll, listMaxH)
						})
						return
					}

					listBox := ui.ScrollView().
						Role(ui.RoleListBox).
						Multiselectable(st.multi)
					mount.BindLabel(listBox, st.ro.label)
					if st.searchIn != nil && st.searchIn.Valid() {
						st.searchIn.Controls(listBox)
					}
					listBox.Style(s.Width(s.Fill), s.MaxHeight(listMaxH))
					listBox.Children(func() {
						if kind == popupContentStatus {
							mountSelectStatus(c, st.ro, st.tokens)
							return
						}
						drop := sess.dropHandoff
						sess.dropHandoff = false
						restoring := sess.everMount && !drop
						if drop {
							sess.eagerScroll = nil
						}
						sess.bindEager(listBox, filteredMemo.Peek().query)
						rowHost.mountEagerRows()
						ui.Effect(func() {
							req := st.vscroll.req.Get()
							if restoring {
								restoring = false
								return
							}
							if req.id == "" {
								return
							}
							mount.AfterFirstLayout(func() {
								if st.alive && st.openSig.Peek() && st.panel == panel && listBox.Valid() && st.activeID.Peek() == req.id {
									st.vscroll.scrollRow(req.id, st.rowEls)
								}
							})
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
				st.escape.Take()
				ret := st.available == nil || st.available()
				st.closePopup(ret)
			})
		})
	})
}
