package picker

import (
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type selectMode uint8

const (
	selectModeNative selectMode = iota
	selectModeInlineCombo
	selectModePopupSearch
)

// Select edits a single caller-owned ID signal. Without Query it opens a
// single-choice listbox popup; with Query it uses an inline combobox editor
// unless PopupSearch is set, which keeps a non-editable trigger and hosts
// search in the floating popup header. Arrows highlight, Enter confirms, and
// Escape dismisses. Empty ID means no choice. Passing a nil selected signal
// renders safely disabled without mutating host state.
func Select[V ui.ListValue[SelectOption]](selected *ui.Signal[string], choices V, o SelectOptions) ui.Element {
	ro := resolveSelectOpts(o)
	snapMemo, readRaw := newSelectSnapshotMemo(choices)
	writable := selected != nil

	modeOf := func() selectMode {
		if ro.readQuery() == nil {
			return selectModeNative
		}
		if ro.readPopupSearch() {
			return selectModePopupSearch
		}
		return selectModeInlineCombo
	}

	if o.QueryFunc == nil && o.PopupSearchFunc == nil {
		switch modeOf() {
		case selectModePopupSearch:
			return selectPopupSearch(selected, nil, snapMemo, readRaw, &ro, constFalse, writable)
		case selectModeInlineCombo:
			return selectCombo(selected, nil, snapMemo, readRaw, &ro, constFalse, writable)
		default:
			return selectNative(selected, snapMemo, readRaw, &ro, writable)
		}
	}

	host := ui.Box().Style(s.MinWidth(0), s.Width(s.Fill))
	modeMemo := ui.NewMemo(modeOf)
	host.Children(func() {
		ui.DynamicOn(modeMemo.Get, func(m selectMode) {
			switch m {
			case selectModePopupSearch:
				selectPopupSearch(selected, nil, snapMemo, readRaw, &ro, constFalse, writable)
			case selectModeInlineCombo:
				selectCombo(selected, nil, snapMemo, readRaw, &ro, constFalse, writable)
			default:
				selectNative(selected, snapMemo, readRaw, &ro, writable)
			}
		})
	})
	return host
}

func selectNative(
	selected *ui.Signal[string],
	snapMemo *ui.Memo[selectSnapshot],
	readRaw func() []SelectOption,
	ro *resolvedSelectOpts,
	writable bool,
) ui.Element {
	c := ui.Current()
	winSize := c.Size()
	alive := true

	readSelected := constEmptyString
	peekSelected := constEmptyString
	if selected != nil {
		readSelected = selected.Get
		peekSelected = selected.Peek
	}

	openSig := ui.NewSignal(false).OwnedWrite()
	activeIDSig := ui.NewSignal("").OwnedWrite()
	ps := &pickerScratch{}
	ui.OnCleanup(func() {
		alive = false
		ps.close()
	})

	return selectFieldMount(ro, writable, openSig, func(outer, frame ui.Element, probe *disabledProbe, tokens ui.Reader[*theme.Tokens]) {
		dirReader := watchElementDirection(c, frame)
		disReader := boolReaderFunc{
			get:  func() bool { return !writable || ro.readDisabled() || probe.Get() },
			peek: func() bool { return !writable || ui.Untrack(ro.readDisabled) || probe.Peek() },
		}
		anchorLayout := overlay.WatchAnchorLayoutWith(ui.NewSignal(frame), disReader)

		var trigger ui.Element
		var panelEl ui.Element
		var rowEls map[string]ui.Element
		var pressedIn bool
		var hoveredOptID string
		var lastPtrX, lastPtrY float32
		var hasPtr, ptrMoved bool
		var typePrefix string
		var typeLast time.Time
		var available func() bool

		frame.ObserveInput(func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputPointerDown:
				pressedIn = true
			case ui.InputPointerUp:
				c.Post(func() { pressedIn = false })
			}
		})

		closePopup := func(returnFocus bool) {
			wasOpen := openSig.Peek()
			hoveredOptID = ""
			ptrMoved = false
			hasPtr = false
			typePrefix = ""
			if wasOpen {
				openSig.Set(false)
				activeIDSig.Set("")
				ps.releasePopup()
				if !returnFocus {
					retiring := frame.Valid() && ui.Untrack(frame.FocusWithin) && (disReader.Peek() || !frame.InView(ui.InViewOptions{}).Peek())
					panelFocus := panelEl.Valid() && ui.Untrack(panelEl.FocusWithin)
					releasePopupFocus(c, panelFocus || retiring)
				}
			}
			if returnFocus && trigger.Valid() && !disReader.Peek() {
				trigger.Focus()
			}
		}

		openPopup := func() {
			if !alive || !writable || disReader.Peek() || probe.IsDisabledSync() || c.WindowHidden().Peek() {
				return
			}
			hoveredOptID = ""
			ptrMoved = false
			hasPtr = false
			typePrefix = ""
			if !ui.Untrack(ro.readLoading) && ui.Untrack(ro.readError) == "" {
				snap := snapMemo.Peek()
				cat := ps.bind(snap.list)
				unique := pickercore.UniqueIndices(cat, &ps.scratch)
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

		confirmID := func(optID string) {
			if !alive || !writable || !openSig.Peek() {
				return
			}
			ui.Flush()
			if c.WindowHidden().Peek() || disReader.Peek() || probe.IsDisabledSync() || ui.Untrack(ro.readLoading) || ui.Untrack(ro.readError) != "" {
				closePopup(false)
				return
			}
			if available != nil && !available() {
				closePopup(false)
				return
			}
			live := ui.Untrack(readRaw)
			cat := selectOptionCatalog(live)
			cur := peekSelected()
			next, changed := pickercore.ValidateSingleChoice(cat, cur, optID)
			closePopup(true)
			if changed {
				selected.Set(next)
				ro.notifyChange()
			}
		}

		valueMemo := ui.NewMemo(func() selectValueLabel {
			snap := snapMemo.Get()
			cat := selectOptionCatalog(snap.list)
			txt, glyph := selectLabel(readSelected(), snap.list, cat, nil, ro.readMissing())
			return selectValueLabel{text: txt, icon: glyph}
		})

		hasSelection := ui.NewMemo(func() bool {
			return readSelected() != ""
		})

		frame.Children(func() {
			trigger = ui.ButtonBase().
				Role(ui.RolePopUpButton).
				HasPopup(ui.PopupListBox).
				Expanded(openSig).
				DimDisabled(false).
				FocusRing(false)
			if ro.labelDyn {
				trigger.Label(ro.readLabel)
			} else if ro.initLabel != "" {
				trigger.Label(ro.initLabel)
			}
			trigger.
				Value(func() string { return valueMemo.Get().text }).
				Tooltip(func() string { return valueMemo.Get().text }).
				Invalid(ro.effectiveInvalid).
				Busy(ro.readLoading)
			if !writable {
				trigger.Disabled(true)
			} else if ro.disabledDyn {
				trigger.Disabled(ro.readDisabled)
			} else if ro.initDisabled {
				trigger.Disabled(true)
			}

			trigger.Style(s.Dynamic(func() s.Attr {
				tok := *tokens.Get()
				variant := ro.readVariant()
				height := button.Medium.Height() - 2
				insetStart, insetEnd, gap := float32(12), float32(12), float32(6)
				fontSize := tok.Typography.Body
				if variant == SelectMinimal {
					height, insetStart, insetEnd, gap = 24, 8, 6, 6
					if ro.readFlushLeading() {
						insetStart = 0
					}
					fontSize = tok.Typography.Label
				}
				return s.Of(
					s.Direction(s.Horizontal),
					s.MinWidth(0),
					s.Grow(1),
					s.Height(height),
					s.Padding(0),
					s.PaddingStart(insetStart),
					s.PaddingEnd(insetEnd),
					s.Gap(gap),
					s.Align(s.Center),
					s.FontSize(fontSize),
					s.TextColor(tok.Text.Primary),
					s.Disabled(s.TextColor(tok.Disabled.Text)),
				)
			}))

			triggerGuard := attachPressReleaseGuard(trigger, probe, func() bool { return disReader.Peek() })
			togglePopup := func() {
				if !alive || disReader.Peek() {
					return
				}
				if openSig.Peek() {
					closePopup(true)
				} else {
					openPopup()
				}
			}
			trigger.OnClick(func() {
				if !triggerGuard.AllowClick() {
					return
				}
				togglePopup()
			})
			trigger.OnKey(func(k ui.KeyEvent) bool {
				if !alive || disReader.Peek() || k.Mods != 0 {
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

			trigger.Children(func() {
				hasGlyph := ui.NewMemo(func() bool { return valueMemo.Get().icon != nil })
				ui.Show(hasGlyph, func() {
					ui.Icon(func() *ui.SVG { return valueMemo.Get().icon }).
						Style(s.Dynamic(func() s.Attr {
							sz := float32(16)
							if ro.readVariant() == SelectMinimal {
								sz = 14
							}
							return s.Of(s.Size(s.Px(sz), s.Px(sz)), s.NoShrink(true))
						})).
						AccessHidden(true)
				})

				ui.Text(func() string {
					if readSelected() == "" {
						return ro.placeholder(c)
					}
					return valueMemo.Get().text
				}).Style(s.Dynamic(func() s.Attr {
					tok := *tokens.Get()
					col := tok.Text.Primary
					if readSelected() == "" {
						col = tok.Text.Muted
					}
					return s.Of(
						s.Grow(1),
						s.MinWidth(0),
						s.SingleLine(true),
						s.Ellipsis("…"),
						s.TextColor(col),
						s.Disabled(s.TextColor(tok.Disabled.Text)),
					)
				})).AccessHidden(true)
			})

			mountSelectClear(c, frame, ro, writable, probe, tokens, hasSelection, func() {
				if writable {
					selected.Set("")
				}
				closePopup(false)
			})

			selectAction(
				func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectOpen", nil) },
				func() *ui.SVG { return selectDiscloseIcon(openSig.Get()) },
				func() bool { return !writable || ro.readDisabled() },
				ro.readVariant,
				tokens,
				probe,
				togglePopup,
			).TabStop(false)
		})

		maxHeightMemo := selectPopupMaxHeightMemo(frame, ro, anchorLayout, winSize)

		mountPopup := func(pl SelectPlacement) {
			ui.Show(openSig, func() {
				available = overlay.WatchAnchorWith(frame, overlay.WatchAnchorOptions{
					Open:     openSig,
					Disabled: disReader,
					Discard: func() {
						closePopup(false)
					},
				})
				ui.OnCleanup(func() { available = nil })

				ui.AttachTo(frame, selectPlacementToUI(pl), func(panel ui.Element) {
					panelEl = panel
					rowEls = make(map[string]ui.Element)
					ui.OnCleanup(func() {
						if panelEl == panel {
							panelEl = ui.Element{}
						}
						rowEls = nil
					})

					panel.Role(ui.RoleListBox).Focusable().TabStop(false)
					if ro.labelDyn {
						panel.Label(ro.readLabel)
					} else if ro.initLabel != "" {
						panel.Label(ro.initLabel)
					}
					styleSelectPopupPanel(panel, frame, ro, tokens, dirReader, anchorLayout, winSize)

					type nativeRowsSnap struct {
						rows        []popupDisplayRow
						enabledIDs  []string
						reserveIcon bool
					}
					rowsSnapMemo := ui.NewMemoFunc(func() nativeRowsSnap {
						if ro.readLoading() || ro.readError() != "" {
							return nativeRowsSnap{}
						}
						snap := snapMemo.Get()
						cat := ps.bind(snap.list)
						unique := pickercore.UniqueIndices(cat, &ps.scratch)
						rows := buildPopupDisplayRows(snap.list, unique)
						enabled := make([]string, 0, len(unique))
						for _, idx := range unique {
							if !snap.list[idx].Disabled {
								enabled = append(enabled, snap.list[idx].ID)
							}
						}
						return nativeRowsSnap{
							rows:        rows,
							enabledIDs:  enabled,
							reserveIcon: hasAnySelectIcon(snap.list, unique),
						}
					}, func(a, b nativeRowsSnap) bool {
						return a.reserveIcon == b.reserveIcon &&
							slices.Equal(a.enabledIDs, b.enabledIDs) &&
							popupDisplayRowsEqual(a.rows, b.rows)
					})

					focusRow := func(id string) {
						if id == "" || rowEls == nil {
							return
						}
						if row, ok := rowEls[id]; ok && row.Valid() {
							row.Focus()
							row.ScrollIntoView(ui.ScrollIntoViewOptions{})
						}
					}

					moveActive := func(nextID string) {
						if nextID == "" {
							return
						}
						activeIDSig.Set(nextID)
						focusRow(nextID)
					}

					panel.OnPointerMove(func(x, y float32) {
						moved := !hasPtr || overlay.PointerMoved(x, y, lastPtrX, lastPtrY, 0)
						lastPtrX, lastPtrY = x, y
						hasPtr = true
						if moved {
							ptrMoved = true
							if id := hoveredOptID; id != "" && alive {
								snap := snapMemo.Peek()
								if idx, ok := snap.byID[id]; ok && idx >= 0 && idx < len(snap.list) && !snap.list[idx].Disabled {
									if activeIDSig.Peek() != id {
										moveActive(id)
									}
								}
							}
						}
					})

					panel.OnPressOutside(func() {
						if alive && openSig.Peek() && !pressedIn {
							closePopup(false)
						}
					})

					panel.OnFocusLeave(func() {
						if alive && openSig.Peek() && !pressedIn {
							closePopup(false)
						}
					})

					panel.OverlayShortcut(0, ui.KeyEscape, func() {
						if alive && openSig.Peek() {
							ret := available == nil || available()
							closePopup(ret)
						}
					})
					panel.OverlayShortcut(0, ui.KeyEnter, func() {
						if alive && openSig.Peek() && (ui.Untrack(ro.readLoading) || ui.Untrack(ro.readError) != "") {
							closePopup(true)
						}
					})

					panel.OnKey(func(k ui.KeyEvent) bool {
						if !alive || !openSig.Peek() {
							return false
						}
						if k.Key == ui.KeyTab {
							closePopup(false)
							return false
						}
						if ui.Untrack(ro.readLoading) || ui.Untrack(ro.readError) != "" {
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
						curPos := slices.Index(rs.enabledIDs, cur)
						switch k.Key {
						case ui.KeyDown:
							ptrMoved = false
							next := 0
							if curPos >= 0 {
								next = min(curPos+1, len(rs.enabledIDs)-1)
							}
							moveActive(rs.enabledIDs[next])
							return true
						case ui.KeyUp:
							ptrMoved = false
							next := len(rs.enabledIDs) - 1
							if curPos >= 0 {
								next = max(curPos-1, 0)
							}
							moveActive(rs.enabledIDs[next])
							return true
						case ui.KeyHome:
							ptrMoved = false
							moveActive(rs.enabledIDs[0])
							return true
						case ui.KeyEnd:
							ptrMoved = false
							moveActive(rs.enabledIDs[len(rs.enabledIDs)-1])
							return true
						case ui.KeyEnter, ui.KeySpace:
							if cur != "" {
								confirmID(cur)
								return true
							}
						default:
							if r := typeaheadRune(k.Key); r != 0 {
								now := time.Now()
								if now.Sub(typeLast) > 700*time.Millisecond {
									typePrefix = ""
								}
								typeLast = now
								typePrefix += string(r)
								snap := snapMemo.Peek()
								start := 0
								if curPos >= 0 && len(typePrefix) == 1 {
									start = (curPos + 1) % len(rs.enabledIDs)
								}
								for off := range rs.enabledIDs {
									id := rs.enabledIDs[(start+off)%len(rs.enabledIDs)]
									if idx, ok := snap.byID[id]; ok && strings.HasPrefix(strings.ToLower(snap.list[idx].Label), typePrefix) {
										ptrMoved = false
										moveActive(id)
										return true
									}
								}
							}
						}
						return false
					})

					rowsOnlyMemo := ui.NewMemoFunc(func() []popupDisplayRow {
						return rowsSnapMemo.Get().rows
					}, popupDisplayRowsEqual)

					panel.Children(func() {
						ui.ScrollView().Style(s.Dynamic(func() s.Attr {
							return s.Of(s.Width(s.Fill), s.MaxHeight(maxHeightMemo.Get()))
						})).Children(func() {
							showStatus := ui.NewMemo(func() bool {
								return ro.readLoading() || ro.readError() != ""
							})
							ui.DynamicOn(showStatus.Get, func(hasStatus bool) {
								if hasStatus {
									mountSelectStatus(c, ro, tokens)
									if panel.Valid() {
										panel.Focus()
									}
									return
								}
								ui.For(rowsOnlyMemo, func(r popupDisplayRow) string { return r.key }, func(r popupDisplayRow) {
									if r.isHeading {
										mountSelectHeading(r.heading, tokens)
										return
									}
									optID := r.id
									readChoice := func() SelectOption {
										snap := snapMemo.Get()
										if idx, ok := snap.byID[optID]; ok && idx >= 0 && idx < len(snap.list) {
											return snap.list[idx]
										}
										return SelectOption{ID: optID, Disabled: true}
									}
									isDisabledMemo := ui.NewMemo(func() bool { return readChoice().Disabled })
									ui.DynamicOn(isDisabledMemo.Get, func(dis bool) {
										var item ui.Element
										if dis {
											item = ui.Row().Role(ui.RoleOption)
										} else {
											item = ui.ButtonBase().Role(ui.RoleOption)
										}
										isSelected := func() bool { return readSelected() == optID }
										isHighlighted := func() bool { return !dis && activeIDSig.Get() == optID }
										item.Checked(isSelected).AccessSelected(isSelected)

										rowGuard := styleSelectOptionRow(
											item,
											readChoice,
											isSelected,
											false,
											func() bool { return ro.readVariant() == SelectMinimal },
											isHighlighted,
											func() bool { return rowsSnapMemo.Get().reserveIcon },
											func() pickercore.Query { return pickercore.Query{} },
											tokens,
											probe,
											nil,
											nil,
										)

										if !dis {
											item.TabStop(activeIDSig.Peek() == optID)
											ui.Watch(activeIDSig.Get, func(cur, _ string) {
												if item.Valid() {
													item.TabStop(cur == optID)
												}
											})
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
												if !in || !alive || !ptrMoved {
													return
												}
												if activeIDSig.Peek() != optID {
													moveActive(optID)
												}
											})
											item.OnClick(func() {
												if !rowGuard.AllowClick() {
													if probe.IsDisabledSync() {
														closePopup(false)
													}
													return
												}
												confirmID(optID)
											})
										}
									})
								})

								isEmpty := ui.NewMemo(func() bool { return len(rowsOnlyMemo.Get()) == 0 })
								ui.Show(isEmpty, func() {
									ui.Text(func() string {
										return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectEmpty", nil)
									}).Style(s.Dynamic(func() s.Attr {
										return s.Of(s.Padding(8, 12), s.TextColor(tokens.Get().Text.Muted))
									}))
								})
							})
						})
					})

					c.Post(func() {
						if !alive || !openSig.Peek() || !panel.Valid() {
							return
						}
						if id := activeIDSig.Peek(); id != "" {
							if row, ok := rowEls[id]; ok && row.Valid() {
								row.Focus()
								row.ScrollIntoView(ui.ScrollIntoViewOptions{})
								return
							}
						}
						panel.Focus()
					})
				})
			})
		}

		if ro.placeDyn {
			ui.DynamicOn(ro.readPlacement, mountPopup)
		} else {
			mountPopup(ui.Untrack(ro.readPlacement))
		}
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
