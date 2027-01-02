package picker

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Select edits a single caller-owned ID signal. Without Query it opens a
// single-choice listbox popup; with Query it uses an inline combobox editor
// unless PopupSearch is set, which keeps a non-editable trigger and hosts
// search in the floating popup header. Arrows highlight, Enter confirms, and
// Escape dismisses. Empty ID means no choice. Passing a nil selected signal
// renders safely disabled without mutating host state.
func Select[V ui.ListValue[SelectOption]](selected *ui.Signal[string], choices V, o SelectOptions) ui.Element {
	return mountSelect(selected, readers.ListOf[SelectOption](choices), o)
}

func mountSelect(selected *ui.Signal[string], choices readers.List[SelectOption], o SelectOptions) ui.Element {
	ro := resolveSelectOpts(o)
	snapMemo, readRaw := newSelectSnapshotMemo(choices)
	writable := selected != nil

	if ro.query == nil {
		return selectNative(selected, snapMemo, readRaw, &ro, writable)
	}
	if ro.popupSearch {
		return selectPopupSearch(selected, nil, snapMemo, readRaw, &ro, writable)
	}
	return selectCombo(selected, nil, snapMemo, readRaw, &ro, writable)
}

func selectNative(
	selected *ui.Signal[string],
	snapMemo *ui.Memo[*selectSnapshot],
	readRaw func() []SelectOption,
	ro *resolvedSelectOpts,
	writable bool,
) ui.Element {
	c := ui.Current()
	winSize := c.Size()
	alive := true

	readSelected := readers.Empty
	peekSelected := readers.Empty
	if selected != nil {
		readSelected = selected.Get
		peekSelected = selected.Peek
	}

	openSig := ui.NewSignal(false).OwnedWrite()
	activeIDSig := ui.NewSignal("").OwnedWrite()
	ps := &pickerScratch{}
	ui.OnCleanup(func() {
		alive = false
		ps.releasePopup()
	})

	return pickerField(ro, writable, openSig, func(frame ui.Element, dis *pickerDisabled, tokens ui.Reader[*theme.Tokens]) {
		dirReader := mount.WatchDirection(c, frame)
		anchorLayout := overlay.WatchAnchorLayoutWith(ui.NewSignal(frame), dis)

		var escape mount.EscapePress
		var trigger ui.Element
		var panelEl ui.Element
		var rowEls map[string]ui.Element
		var hoveredOptID string
		var typeahead motion.Typeahead
		var available func() bool
		var toggle popupTriggerToggle

		closePopup := func(returnFocus bool) bool {
			toggle.cancelDeferred()
			wasOpen := openSig.Peek()
			hoveredOptID = ""
			typeahead = motion.Typeahead{}
			if wasOpen {
				openSig.Set(false)
				activeIDSig.Set("")
				ps.releasePopup()
				if returnFocus {
					return finishPopupReturnFocus(c, trigger, dis)
				}
				retiring := frame.Valid() && ui.Untrack(frame.FocusWithin) && (dis.Peek() || !dis.gate.Peek().InView)
				panelFocus := panelEl.Valid() && ui.Untrack(panelEl.FocusWithin)
				releasePopupFocus(c, panelFocus || retiring)
			}
			return false
		}

		openPopup := func() {
			toggle.cancelDeferred()
			if !alive || !writable || dis.Peek() || dis.syncNow() || c.WindowHidden().Peek() {
				return
			}
			hoveredOptID = ""
			typeahead = motion.Typeahead{}
			if !ro.hasStatusPeek() {
				snap := snapMemo.Peek()
				unique := snap.popupIndices(ps)
				cur := peekSelected()
				initID := ""
				for _, idx := range unique {
					if !snap.list[idx].Disabled {
						if initID == "" {
							initID = snap.list[idx].ID
						}
						if snap.list[idx].ID == cur {
							initID = cur
							break
						}
					}
				}
				activeIDSig.Set(initID)
			} else {
				activeIDSig.Set("")
			}
			openSig.Set(true)
		}

		toggle = popupTriggerToggle{
			c:         c,
			alive:     func() bool { return alive },
			openSig:   openSig,
			dis:       dis,
			trigger:   func() ui.Element { return trigger },
			openPopup: func(pickerClickSource) { openPopup() },
			close:     func() { closePopup(true) },
		}

		confirmID := func(optID string) {
			if !alive || !writable || !openSig.Peek() {
				return
			}
			if dis.syncNow() || c.WindowHidden().Peek() || dis.Peek() || ro.hasStatusPeek() {
				closePopup(false)
				return
			}
			if available != nil && !available() {
				closePopup(false)
				return
			}
			if !closePopup(true) || !alive || !writable || dis.Peek() || c.WindowHidden().Peek() || ro.hasStatusPeek() {
				return
			}
			live := readers.UntrackValue(readRaw)
			cat := selectOptionCatalog(live)
			if next, changed := pickercore.ValidateSingleChoice(cat, peekSelected(), optID); changed {
				selected.Set(next)
				ro.notifyChange()
			}
		}

		valueMemo := ui.NewMemoFunc(func() *selectValueLabel {
			v := selectLabel(snapMemo.Get(), readSelected(), ro.readMissing(), false)
			return &v
		}, func(a, b *selectValueLabel) bool {
			return *a == *b
		})

		hasSelection := ui.NewMemo(func() bool {
			return readSelected() != ""
		})

		var getClearEl func() ui.Element
		frame.Children(func() {
			trigger = selectValueTrigger(ro, writable, dis, openSig, tokens, hasSelection, func() selectValueLabel {
				return *valueMemo.Get()
			})
			bindPickerClickSource(trigger, dis, true, nil, func(src pickerClickSource) {
				toggle.handle(trigger, false, src)
			})
			trigger.OnKey(func(k ui.KeyEvent) bool {
				if escape.Handle(k) || mount.RepeatActivation(k) {
					return true
				}
				if !alive || dis.Peek() || k.Mods != 0 {
					return false
				}
				if k.Key == ui.KeyDown || k.Key == ui.KeyUp {
					if !openSig.Peek() {
						openPopup()
					}
					return true
				}
				return false
			})

			getClearEl = mountSelectClear(c, ro, writable, dis, tokens, hasSelection, nil, func(wasFocused, focusVis bool) {
				if writable {
					selected.Set("")
				}
				closePopup(false)
				if wasFocused && trigger.Valid() && !dis.Peek() {
					trigger.Focus(ui.FocusOptions{FocusVisible: focusVis})
				}
			})

			mountPopupDisclosure(ro, openSig, writable, tokens, dis, &toggle)
		})

		maxHeightMemo := selectPopupMaxHeightMemo(frame, ro, anchorLayout, winSize)

		register := overlay.CardPanelRegistration()
		ui.Show(openSig, func() {
			available = overlay.WatchAnchorWith(frame, overlay.WatchAnchorOptions{
				Open:     openSig,
				Disabled: dis,
				Discard: func() {
					closePopup(false)
				},
			})
			ui.OnCleanup(func() { available = nil })

			ui.AttachTo(frame, selectPlacementToUI(ro.placement), func(panel ui.Element) {
				if register != nil {
					register(panel)
				}
				panelEl = panel
				rowEls = make(map[string]ui.Element)
				trackRowTabStop(activeIDSig, rowEls)
				ui.OnCleanup(func() {
					if panelEl == panel {
						panelEl = ui.Element{}
					}
					rowEls = nil
				})

				panel.Role(ui.RoleListBox).Focusable().TabStop(false)
				mount.BindLabel(panel, ro.label)
				styleSelectPopupPanel(panel, frame, ro, tokens, dirReader, anchorLayout, winSize)

				rowsSnapMemo := ui.NewMemoFunc(func() *popupSnapshot {
					if ro.hasStatus() {
						return &popupSnapshot{}
					}
					snap := snapMemo.Get()
					return buildPopupSnapshot(snap.index.Catalog, snap.popupIndices(ps), pickercore.Query{}, "")
				}, samePopupSnapshot)

				focusRow := func(id string, focusVisible bool) {
					if id == "" || rowEls == nil {
						return
					}
					if row, ok := rowEls[id]; ok && row.Valid() {
						row.Focus(ui.FocusOptions{FocusVisible: focusVisible})
						row.ScrollIntoView(ui.ScrollIntoViewOptions{})
					} else {
						mount.AfterFirstLayout(func() {
							if alive && panel.Valid() && openSig.Peek() && activeIDSig.Peek() == id {
								if row := rowEls[id]; row.Valid() {
									row.Focus(ui.FocusOptions{FocusVisible: focusVisible})
									row.ScrollIntoView(ui.ScrollIntoViewOptions{})
								}
							}
						})
					}
				}

				moveActive := func(nextID string, focusVisible bool) {
					if nextID == "" {
						return
					}
					activeIDSig.Set(nextID)
					focusRow(nextID, focusVisible)
				}

				bindPopupPointer(c, panel, func() {
					if id := hoveredOptID; id != "" && alive {
						snap := snapMemo.Peek()
						if idx, ok := snap.index.Position(id, true); ok && !snap.list[idx].Disabled {
							if activeIDSig.Peek() != id {
								moveActive(id, false)
							}
						}
					}
				})

				panel.OnPressOutside(func() {
					if alive && openSig.Peek() && !dis.pressedIn() {
						closePopup(false)
					}
				})

				panel.OnFocusLeave(func() {
					if !alive || !openSig.Peek() || dis.deferBlur(panel, func() {
						if !alive || panelEl != panel || !openSig.Peek() {
							return
						}
						if !trigger.Valid() || !ui.Untrack(trigger.Focused) || dis.Peek() {
							closePopup(false)
						} else if id := activeIDSig.Peek(); id != "" && !ro.hasStatusPeek() {
							focusRow(id, false)
						} else {
							panel.Focus()
						}
					}) {
						return
					}
					closePopup(false)
				})

				panel.OverlayShortcut(0, ui.KeyEscape, func() {
					if alive && openSig.Peek() {
						escape.Take()
						ret := available == nil || available()
						closePopup(ret)
					}
				})
				panel.OverlayShortcut(0, ui.KeyEnter, func() {
					if alive && openSig.Peek() && ro.hasStatusPeek() {
						closePopup(true)
					}
				})

				panel.OnKey(func(k ui.KeyEvent) bool {
					if mount.RepeatActivation(k) {
						return true
					}
					if !alive || !openSig.Peek() {
						return false
					}
					if k.Key == ui.KeyTab {
						if k.Mods == ui.Shift {
							closePopup(false)
							if trigger.Valid() && !dis.Peek() {
								trigger.Focus(ui.FocusOptions{FocusVisible: true})
							}
							return true
						}
						if k.Mods == 0 && getClearEl != nil {
							if clr := getClearEl(); clr.Valid() && !dis.Peek() && !readers.PeekBool(ro.loading) {
								closePopup(false)
								clr.Focus(ui.FocusOptions{FocusVisible: true})
								return true
							}
						}
						return false
					}
					if ro.hasStatusPeek() {
						if k.Mods == 0 && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace) {
							closePopup(true)
							return true
						}
						return false
					}
					if k.Mods != 0 {
						return false
					}
					rs := rowsSnapMemo.Peek()
					if len(rs.enabledIDs) == 0 {
						return false
					}
					cur := activeIDSig.Peek()
					curPos := rs.enabledIndex(cur)
					switch k.Key {
					case ui.KeyDown:
						next := 0
						if curPos >= 0 {
							next = min(curPos+1, len(rs.enabledIDs)-1)
						}
						moveActive(rs.enabledIDs[next], true)
						return true
					case ui.KeyUp:
						next := len(rs.enabledIDs) - 1
						if curPos >= 0 {
							next = max(curPos-1, 0)
						}
						moveActive(rs.enabledIDs[next], true)
						return true
					case ui.KeyHome:
						moveActive(rs.enabledIDs[0], true)
						return true
					case ui.KeyEnd:
						moveActive(rs.enabledIDs[len(rs.enabledIDs)-1], true)
						return true
					case ui.KeyEnter, ui.KeySpace:
						if cur != "" {
							confirmID(cur)
							return true
						}
					default:
						if r := typeaheadRune(k.Key); r != 0 {
							typePrefix := typeahead.Append(c.Now(), r)
							snap := snapMemo.Peek()
							start := 0
							if curPos >= 0 && len(typePrefix) == 1 {
								start = (curPos + 1) % len(rs.enabledIDs)
							}
							for off := range rs.enabledIDs {
								id := rs.enabledIDs[(start+off)%len(rs.enabledIDs)]
								if idx, ok := snap.index.Position(id, true); ok && strings.HasPrefix(strings.ToLower(snap.list[idx].Label), typePrefix) {

									moveActive(id, true)
									return true
								}
							}
						}
					}
					return false
				})

				panel.Children(func() {
					ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(maxHeightMemo.Get)).Children(func() {
						ui.DynamicOn(func() bool {
							return ro.hasStatus()
						}, func(hasStatus bool) {
							if hasStatus {
								mountSelectStatus(c, ro, tokens)
								if panel.Valid() {
									panel.Focus()
								}
								return
							}
							selectedRow := selectionReader(selected, nil)
							minimal := ro.variant == SelectMinimal
							highlight := ui.NewSelector(activeIDSig)
							mountFlatRows(rowsSnapMemo.Get, activeIDSig, func(r popupDisplayRow) {
								if r.heading != "" {
									mountSelectHeading(r.heading, tokens)
									return
								}
								optID := r.id
								readChoice := selectRowChoice(snapMemo, optID)
								ui.DynamicOn(func() bool { return readChoice().Disabled }, func(optDis bool) {
									var item ui.Element
									if optDis {
										item = ui.Row().Role(ui.RoleOption)
									} else {
										item = ui.ButtonBase().Role(ui.RoleOption)
									}
									bindOptionPosition(item, optID, rowsSnapMemo.Get)
									isSelected := selectedRow(optID)
									isHighlighted := func() bool { return !optDis && highlight.Is(optID) }
									item.Checked(isSelected).AccessSelected(isSelected)

									allowClick := styleSelectOptionRow(
										item,
										readChoice,
										isSelected,
										false,
										minimal,
										isHighlighted,
										func() bool { return snapMemo.Get().index.ReserveIcon },
										func() searchmatch.Query { return searchmatch.Query{} },
										optionVisuals{Reader: tokens},
										nil,
										nil,
									)

									if !optDis {
										item.TabStop(activeIDSig.Peek() == optID)
										rowEls[optID] = item
										ui.OnCleanup(func() {
											if rowEls != nil && rowEls[optID] == item {
												delete(rowEls, optID)
											}
										})
										item.OnFocus(func(on bool) {
											if on && activeIDSig.Peek() != optID {
												activeIDSig.Set(optID)
											}
										})
										item.OnHover(func(in bool) {
											if in {
												hoveredOptID = optID
											} else if hoveredOptID == optID {
												hoveredOptID = ""
											}
										})
										item.OnClick(func() {
											if !allowClick() {
												return
											}
											if dis.syncNow() {
												closePopup(false)
												return
											}
											confirmID(optID)
										})
									}
								})
							})

							ui.Show(func() bool { return len(rowsSnapMemo.Get().keys) == 0 }, func() {
								ui.Text(i18n.Live(c, "selectEmpty")).Style(s.Padding(8, 12), paintutil.MutedText(tokens))
							})
						})
					})
				})

				var suspendedID string
				ui.Watch(rowsSnapMemo.Get, func(next, prev *popupSnapshot) {
					if !alive || !openSig.Peek() {
						return
					}
					id := activeIDSig.Peek()
					restore := prev == nil
					if next.enabledIndex(id) < 0 {
						restore = true
						switch {
						case len(next.enabledIDs) == 0:
							if id != "" {
								suspendedID = id
							}
							id = ""
						case prev == nil || len(prev.enabledIDs) == 0:
							id = suspendedID
							suspendedID = ""
							if next.enabledIndex(id) < 0 {
								id = peekSelected()
							}
							if next.enabledIndex(id) < 0 {
								id = next.enabledIDs[0]
							}
						default:
							at := max(0, prev.enabledIndex(id))
							id = next.enabledIDs[min(at, len(next.enabledIDs)-1)]
						}
						activeIDSig.Set(id)
					} else if prev != nil {
						before, _ := prev.rowIndex(id)
						after, _ := next.rowIndex(id)
						row := rowEls[id]
						restore = before != after && row.Valid() && !row.Shown().Empty()
					}
					c.Post(func() {
						if !alive || !openSig.Peek() || !panel.Valid() || activeIDSig.Peek() != id {
							return
						}
						if row := rowEls[id]; row.Valid() {
							if !ui.Untrack(row.Focused) {
								row.Focus()
							} else if !restore {
								return
							}
							row.ScrollIntoView(ui.ScrollIntoViewOptions{})
						} else {
							panel.Focus()
						}
					})
				})
			})
		})
	})
}

func typeaheadRune(k ui.Key) rune {
	switch {
	case k >= ui.KeyA && k <= ui.KeyZ:
		return 'a' + rune(k-ui.KeyA)
	case k >= ui.Key0 && k <= ui.Key9:
		return '0' + rune(k-ui.Key0)
	default:
		return 0
	}
}
