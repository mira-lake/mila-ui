package picker

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func mountTreeSelect(
	single *ui.Signal[string],
	multiple *ui.Signal[[]string],
	state *TreeSelectState,
	snapMemo *ui.Memo[*treeSnapshot],
	readRaw func() []TreeSelectNode,
	ro *resolvedSelectOpts,
	cascade bool,
	writable bool,
) ui.Element {
	c := ui.Current()
	state.ensureVer()
	winSize := c.Size()
	multi := multiple != nil
	alive := true

	openSig := ui.NewSignal(false).OwnedWrite()
	activeIDSig := ui.NewSignal("").OwnedWrite()
	var triggerEl ui.Element
	var panelEl ui.Element
	var rowEls map[string]ui.Element

	releasePopup := func() {
		rowEls = nil
	}

	ui.OnCleanup(func() {
		alive = false
		releasePopup()
	})

	readFirstSelected := func() string {
		if multi {
			if ids := multiple.Get(); len(ids) > 0 {
				return ids[0]
			}
			return ""
		}
		if single != nil {
			return single.Get()
		}
		return ""
	}
	peekFirstSelected := func() string {
		if multi {
			if ids := multiple.Peek(); len(ids) > 0 {
				return ids[0]
			}
			return ""
		}
		if single != nil {
			return single.Peek()
		}
		return ""
	}

	isExpandedPeek := func(id string) bool { return state.expandedPeek(id) }

	return pickerField(ro, writable, openSig, func(frame ui.Element, dis *pickerDisabled, tokens ui.Reader[*theme.Tokens]) {
		dirReader := mount.WatchDirection(c, frame)
		anchorLayout := overlay.WatchAnchorLayoutWith(ui.NewSignal(frame), dis)

		closePopup := func(returnFocus bool) {
			if !openSig.Peek() {
				return
			}
			inPanel := panelEl.Valid() && ui.Untrack(panelEl.FocusWithin)
			inFrame := frame.Valid() && ui.Untrack(frame.FocusWithin)
			openSig.Set(false)
			releasePopup()
			if returnFocus && triggerEl.Valid() && !dis.Peek() {
				triggerEl.Focus()
			} else if !returnFocus {
				releasePopupFocus(c, inPanel || inFrame)
			}
		}

		var available func() bool
		keyHighlightSig := ui.NewSignal(false).OwnedWrite()

		// Keep popup tree snapshot only while open so closed tree pickers retain
		// zero catalog strings, icons, or tag label maps.
		popupSnapMemo := ui.NewMemoFunc(func() *treePopupSnap {
			if !openSig.Get() {
				return nil
			}
			if v := state.ensureVer(); v != nil {
				_ = v.Get()
			}
			ts := snapMemo.Get()
			return buildTreePopupSnap(ts.nodes, isExpandedPeek)
		}, func(_, _ *treePopupSnap) bool {
			return false
		})

		type treeSummarySnap struct {
			label         string
			firstLabel    string
			overflowBadge string
			glyph         *ui.SVG
			hasSelection  bool
		}
		summaryMemo := ui.NewMemoFunc(func() *treeSummarySnap {
			ts := snapMemo.Get()
			missing := ro.readMissing()
			first := readFirstSelected()
			var lbl string
			var glyph *ui.SVG
			if openSig.Get() {
				if sn := popupSnapMemo.Get(); sn != nil {
					var flatIdx int
					lbl, flatIdx = sn.index.FindLabel(first, missing)
					if flatIdx >= 0 && flatIdx < len(sn.icons) {
						glyph = sn.icons[flatIdx]
					}
				}
			} else {
				var found *TreeSelectNode
				lbl, found = pickercore.FindRawTreeLabel(ts.nodes, first, missing, inspectTreeSelectNode)
				if found != nil {
					glyph = found.Icon
				}
			}
			firstLbl := lbl
			badge := ""
			count := 0
			if multi {
				count = len(multiple.Get())
				lbl, badge = pickercore.TreeSummaryLabel(firstLbl, count)
			} else if first != "" {
				count = 1
			}
			return &treeSummarySnap{
				label:         lbl,
				firstLabel:    firstLbl,
				overflowBadge: badge,
				glyph:         glyph,
				hasSelection:  count > 0,
			}
		}, func(a, b *treeSummarySnap) bool {
			return *a == *b
		})

		hasSelection := ui.NewMemo(func() bool {
			return summaryMemo.Get().hasSelection
		})

		openPopup := func(byKey bool) {
			if !alive || !writable || dis.Peek() || dis.syncNow() || c.WindowHidden().Peek() {
				return
			}
			keyHighlightSig.Set(byKey)
			openSig.Set(true)
		}

		togglePopup := func() {
			if openSig.Peek() {
				closePopup(true)
			} else {
				openPopup(multi && !dis.pressedIn())
			}
		}

		// A pointer edit may hit a partially visible row or remove a tag
		// after the focused row has been scrolled away.
		focusAfterPointerEdit := func(id string) {
			if row := rowEls[id]; row.Valid() {
				keyHighlightSig.Set(false)
				row.Focus(ui.FocusOptions{PreventScroll: true, NoRing: true})
			}
		}

		confirmTreeID := func(id string, setMultiple func([]string), byKey bool) {
			if !alive || !writable || id == "" {
				return
			}
			if dis.syncNow() {
				closePopup(false)
				return
			}
			if !openSig.Peek() || c.WindowHidden().Peek() || dis.Peek() || ro.hasStatusPeek() {
				return
			}
			if available != nil && !available() {
				return
			}
			nodes := readers.UntrackValue(readRaw)
			if multi {
				if updated, changed := pickercore.ToggleLiveTree(nodes, multiple.Peek(), id, cascade, inspectTreeSelectNode); changed {
					if !byKey {
						focusAfterPointerEdit(id)
					}
					setMultiple(updated)
					ro.notifyChange()
				}
				return
			}
			info := pickercore.LookupLiveTreeNode(nodes, id, inspectTreeSelectNode)
			if !info.Found || info.Blocked || !info.Selectable {
				return
			}
			closePopup(true)
			if single != nil && single.Peek() != id {
				single.Set(id)
				ro.notifyChange()
			}
		}

		focusRow := func(id string, focusVisible bool) {
			if id == "" || rowEls == nil {
				return
			}
			if el, ok := rowEls[id]; ok && el.Valid() {
				activeIDSig.Set(id)
				if multi {
					keyHighlightSig.Set(focusVisible)
				}
				el.Focus(ui.FocusOptions{FocusVisible: focusVisible, NoRing: multi && !focusVisible})
				el.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
		}

		toggleExpandWith := func(id string, keepFocus, focusVisible bool) {
			if !alive || !writable || dis.Peek() || dis.syncNow() || (available != nil && !available()) {
				if dis.syncNow() {
					closePopup(false)
				}
				return
			}
			nodes := readers.UntrackValue(readRaw)
			info := pickercore.LookupLiveTreeNode(nodes, id, inspectTreeSelectNode)
			if !info.Found || info.Blocked || !info.HasChildren {
				return
			}
			// Move focus before folding a keyboard-focused descendant away.
			if multi && keepFocus && !focusVisible {
				focusAfterPointerEdit(id)
				keepFocus = false
			}
			state.Toggle(id)
			if keepFocus {
				c.Post(func() {
					if alive && openSig.Peek() {
						focusRow(id, focusVisible)
					}
				})
			}
		}
		toggleExpand := func(id string, keepFocus bool) {
			toggleExpandWith(id, keepFocus, false)
		}

		ui.Watch(openSig.Get, func(open, prev bool) {
			if !alive {
				return
			}
			if prev && !open {
				releasePopup()
			}
		})

		var getClearEl func() ui.Element
		frame.Children(func() {
			renderValueContent := func() {
				ui.Show(func() bool { return summaryMemo.Get().glyph != nil }, func() {
					ui.Icon(func() *ui.SVG { return summaryMemo.Get().glyph }).
						Style(s.Size(16, 16), s.NoShrink(true)).
						AccessHidden(true)
				})
				ui.Text(func() string {
					ss := summaryMemo.Get()
					if !ss.hasSelection {
						return ro.placeholderText(c)
					}
					if multi {
						return ss.firstLabel
					}
					return ss.label
				}).Style(
					s.Grow(1),
					s.MinWidth(0),
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.TextColor(func() s.Color {
						tok := tokens.Get()
						if !writable || dis.Get() {
							return tok.Disabled.Text
						}
						if !summaryMemo.Get().hasSelection {
							return tok.Text.Muted
						}
						return tok.Text.Primary
					}),
				).AccessHidden(true)

				ui.Show(func() bool { return summaryMemo.Get().overflowBadge != "" }, func() {
					ui.Text(func() string { return summaryMemo.Get().overflowBadge }).
						Style(s.FontFeatures("tnum"), paintutil.SecondaryText(tokens), s.NoShrink(true)).
						AccessHidden(true)
				})
			}

			trigger := selectTrigger(ro, writable, openSig, ui.PopupTree, tokens, func() {
				ui.DynamicOn(func() bool { return multi && hasSelection.Get() }, func(hasChip bool) {
					if hasChip {
						chip := ui.Row().Style(
							s.MinWidth(0),
							s.Grow(1),
							s.Height(26),
							s.Padding(0, 8),
							s.Gap(8),
							s.Align(s.Center),
							s.Radius(func() float32 { return tokens.Get().Radius.Small }),
						)
						styleSelectChip(chip, tokens).Children(renderValueContent)
						return
					}
					renderValueContent()
				})
			})

			triggerEl = trigger
			trigger.Value(func() string { return summaryMemo.Get().label })
			trigger.Style(
				s.Direction(s.Horizontal),
				s.MinWidth(0),
				s.Grow(1),
				s.Height(button.Medium.Height()-2),
				s.Align(s.Center),
				s.TextColor(func() s.Color {
					tok := tokens.Get()
					if !writable || dis.Get() {
						return tok.Disabled.Text
					}
					return tok.Text.Primary
				}),
				s.Dynamic(func() s.Attr {
					if multi && hasSelection.Get() {
						return s.Of(s.Padding(3, 0, 3, 0), s.PaddingStart(4), s.PaddingEnd(2))
					}
					return s.Of(s.Padding(0, 12), s.Gap(8))
				}),
			)

			bindPickerClick(trigger, dis, true, nil, func() {
				togglePopup()
				if trigger.Valid() && !openSig.Peek() {
					trigger.Focus()
				}
			})
			trigger.OnFocus(func(on bool) {
				if !alive || on || !openSig.Peek() || dis.pressedIn() {
					return
				}
				if panelEl.Valid() && ui.Untrack(panelEl.FocusWithin) {
					return
				}
				closePopup(false)
			})
			trigger.OnShortcut(0, ui.KeyDown, func() { openPopup(true) })
			trigger.OnShortcut(0, ui.KeyUp, func() { openPopup(true) })

			getClearEl = mountSelectClear(c, frame, ro, writable, dis, tokens, hasSelection, func() {
				if multi {
					updated, _ := pickercore.ClearIDs(multiple.Peek())
					multiple.Set(updated)
				} else if single != nil {
					single.Set("")
				}
				closePopup(true)
			})

			mountSelectDisclosure(ro, openSig, writable, tokens, dis, togglePopup)
		})

		ui.Show(openSig, func() {
			available = overlay.WatchAnchorWith(frame, overlay.WatchAnchorOptions{
				Open:     openSig,
				Disabled: dis,
				Discard: func() {
					closePopup(false)
				},
			})
			ui.OnCleanup(func() { available = nil })

			ui.AttachTo(frame, ui.Placement{
				Side:       ui.SideBottom,
				Align:      s.Start,
				Offset:     selectPopupGap,
				EdgeMargin: treePopupEdge,
			}, func(panel ui.Element) {
				panelEl = panel
				rowEls = make(map[string]ui.Element)
				ui.OnCleanup(func() {
					if panelEl == panel {
						panelEl = ui.Element{}
					}
					rowEls = nil
				})

				panel.Role(ui.RolePopup).KeepFocus()
				mount.MirrorDirection(panel, dirReader)
				paintutil.FloatingSurface(panel, tokens)
				panel.Style(
					s.MinWidth(0),
					s.Padding(selectPopupPadding),
					s.Width(func() float32 {
						sz := winSize.Get()
						r := anchorLayout.Bounds().Get()
						if r.W == 0 && r.H == 0 && frame.Valid() {
							r = frame.Bounds()
						}
						return pickercore.PopupWidth(sz.Width, r.W, ro.popupWidth, 160, selectPopupEdge)
					}),
				)

				roomMemo := ui.NewMemo(func() float32 {
					sz := winSize.Get()
					r := anchorLayout.Bounds().Get()
					if r.W == 0 && r.H == 0 && triggerEl.Valid() {
						r = triggerEl.Bounds()
					}
					return pickercore.TreePopupRoom(sz.Height, r.Y, r.H, treePopupEdge, treePopupGap, selectPopupPadding, selectPopupBorder, selectPopupMaxHeight)
				})

				panel.OverlayShortcut(0, ui.KeyEscape, func() {
					if !alive || !openSig.Peek() {
						return
					}
					ret := available == nil || available()
					closePopup(ret)
				})

				panel.OnKey(func(k ui.KeyEvent) bool {
					if !alive || !openSig.Peek() || k.Key != ui.KeyTab {
						return false
					}
					if k.Mods == ui.Shift {
						closePopup(true)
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
				})

				panel.OnPressOutside(func() {
					if alive && openSig.Peek() && !dis.pressedIn() {
						closePopup(false)
					}
				})

				panel.OnFocusLeave(func() {
					if !alive || !openSig.Peek() || dis.pressedIn() {
						return
					}
					// Keep popup open if focus moved to trigger while status/empty is shown.
					if (ro.hasStatusPeek() || func() bool {
						sn := popupSnapMemo.Peek()
						return sn == nil || len(sn.navigable) == 0
					}()) && triggerEl.Valid() && ui.Untrack(triggerEl.Focused) {
						return
					}
					openSig.Set(false)
					releasePopup()
				})

				// Reconcile tree focus whenever the popup opens, status changes, or
				// collapsing a branch hides the currently focused row.
				type treeFocusSnap struct {
					showStatus bool
					snap       *treePopupSnap
					ver        uint64
				}
				focusInitialized := false
				readers.WatchAny(func() any {
					var ver uint64
					if v := state.ensureVer(); v != nil {
						ver = v.Get()
					}
					return treeFocusSnap{
						showStatus: ro.hasStatus(),
						snap:       popupSnapMemo.Get(),
						ver:        ver,
					}
				}, func(nextRaw, _ any) {
					if !alive || !openSig.Peek() {
						return
					}
					cur := nextRaw.(treeFocusSnap)
					wasInit := focusInitialized
					focusInitialized = true
					if cur.showStatus || cur.snap == nil || len(cur.snap.navigable) == 0 {
						if multi {
							focusInitialized = false
						}
						// Keep popup readable while returning vanished row focus to trigger.
						if wasInit && triggerEl.Valid() && !dis.Peek() {
							c.Post(func() {
								if alive && openSig.Peek() && triggerEl.Valid() {
									triggerEl.Focus()
								}
							})
						}
						return
					}
					target, visible := cur.snap.index.ResolveFocus(isExpandedPeek, activeIDSig.Peek(), peekFirstSelected())
					if target == "" {
						return
					}
					if !wasInit || !visible {
						activeIDSig.Set(target)
						focusVisible := keyHighlightSig.Peek()
						c.Post(func() {
							if alive && openSig.Peek() {
								focusRow(target, focusVisible)
							}
						})
					}
				})

				readShowStatus := func() bool {
					return ro.hasStatus()
				}

				treeBody := func(setMultiple func([]string)) {
					confirmID := func(id string) { confirmTreeID(id, setMultiple, false) }
					treeRoot := ui.Column().
						Role(ui.RoleTree).
						Multiselectable(multi).
						Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(2, 4, 6, 4))
					mount.BindLabel(treeRoot, ro.label)
					if triggerEl.Valid() {
						triggerEl.Controls(treeRoot)
					}

					treeRoot.OnKey(func(k ui.KeyEvent) bool {
						if !alive || !openSig.Peek() || k.Mods != 0 {
							return false
						}
						if dis.syncNow() || (available != nil && !available()) {
							closePopup(false)
							return true
						}
						sn := popupSnapMemo.Peek()
						if sn == nil || len(sn.navigable) == 0 {
							return false
						}
						curID := ""
						for _, id := range sn.navigable {
							if el, ok := rowEls[id]; ok && el.Valid() && ui.Untrack(el.Focused) {
								curID = id
								break
							}
						}
						if curID == "" {
							curID = activeIDSig.Peek()
						}
						at := slices.Index(sn.navigable, curID)
						rtl := dirReader.Peek() == ui.RightToLeft
						expandKey, collapseKey := ui.KeyRight, ui.KeyLeft
						if rtl {
							expandKey, collapseKey = ui.KeyLeft, ui.KeyRight
						}

						switch k.Key {
						case ui.KeyDown:
							keyHighlightSig.Set(true)
							if at < 0 {
								focusRow(sn.navigable[0], true)
							} else if at+1 < len(sn.navigable) {
								focusRow(sn.navigable[at+1], true)
							}
							return true
						case ui.KeyUp:
							keyHighlightSig.Set(true)
							if at < 0 {
								focusRow(sn.navigable[len(sn.navigable)-1], true)
							} else if at-1 >= 0 {
								focusRow(sn.navigable[at-1], true)
							}
							return true
						case ui.KeyHome:
							keyHighlightSig.Set(true)
							focusRow(sn.navigable[0], true)
							return true
						case ui.KeyEnd:
							keyHighlightSig.Set(true)
							focusRow(sn.navigable[len(sn.navigable)-1], true)
							return true
						case expandKey:
							keyHighlightSig.Set(true)
							if curID == "" {
								return true
							}
							idx, ok := sn.visibleIdx[curID]
							if !ok {
								return true
							}
							nd := &sn.index.Nodes[idx]
							if nd.HasChildren {
								if !state.expandedPeek(curID) {
									toggleExpandWith(curID, true, true)
								} else if first, ok := sn.firstChild[curID]; ok {
									focusRow(first, true)
								}
							}
							return true
						case collapseKey:
							keyHighlightSig.Set(true)
							if curID == "" {
								return true
							}
							idx, ok := sn.visibleIdx[curID]
							if !ok {
								return true
							}
							nd := &sn.index.Nodes[idx]
							if nd.HasChildren && state.expandedPeek(curID) {
								toggleExpandWith(curID, true, true)
							} else if parentID := sn.parentOf[curID]; parentID != "" {
								focusRow(parentID, true)
							}
							return true
						case ui.KeyEnter, ui.KeySpace:
							if curID == "" {
								return true
							}
							if multi {
								focusRow(curID, true)
								confirmTreeID(curID, setMultiple, true)
								return true
							}
							nodes := readers.UntrackValue(readRaw)
							info := pickercore.LookupLiveTreeNode(nodes, curID, inspectTreeSelectNode)
							if !info.Found || info.Blocked {
								return true
							}
							if info.Selectable {
								confirmID(curID)
							} else if info.HasChildren {
								toggleExpandWith(curID, true, true)
							}
							return true
						}
						return false
					})

					visibleIDsMemo := ui.NewMemoFunc(func() []string {
						sn := popupSnapMemo.Get()
						if sn == nil {
							return nil
						}
						return sn.visibleIDs
					}, slices.Equal)

					var countsMemo ui.Reader[[]pickercore.TreeCounts]
					var branchCheckboxMemo *ui.Memo[bool]
					var reduceChecks ui.Reader[bool]
					if multi {
						reduceChecks = treeCheckReduced(ro.reduced, snapMemo)
						countsMemo = ui.NewMemoFunc(func() []pickercore.TreeCounts {
							sn := popupSnapMemo.Get()
							if sn == nil {
								return nil
							}
							return slices.Clone(sn.index.ComputeCounts(multiple.Get(), cascade))
						}, slices.Equal)
						branchCheckboxMemo = ui.NewMemo(func() bool {
							sn := popupSnapMemo.Get()
							if sn == nil {
								return false
							}
							return sn.index.HasBranchCheckbox(countsMemo.Get())
						})
					}

					treeRoot.Children(func() {
						mount.ForStrings(visibleIDsMemo.Get, func(nodeID string) {
							if !multi {
								mountSingleTreeRow(
									nodeID,
									state,
									popupSnapMemo,
									readRaw,
									single,
									tokens,
									dis,
									dirReader,
									rowEls,
									activeIDSig,
									keyHighlightSig,
									available,
									confirmID,
									toggleExpand,
								)
								return
							}
							mountMultiTreeRow(
								c,
								nodeID,
								state,
								popupSnapMemo,
								countsMemo,
								branchCheckboxMemo,
								reduceChecks,
								readRaw,
								tokens,
								dis,
								dirReader,
								rowEls,
								activeIDSig,
								keyHighlightSig,
								available,
								confirmID,
								toggleExpand,
							)
						})

						ui.Show(func() bool {
							sn := popupSnapMemo.Get()
							return sn == nil || len(sn.index.Nodes) == 0
						}, func() {
							ui.Text(i18n.Live(c, "selectEmpty")).Style(s.Padding(8, 12), paintutil.MutedText(tokens))
						})
					})
				}

				ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(roomMemo.Get)).Children(func() {
					ui.DynamicOn(readShowStatus, func(hasStatus bool) {
						if hasStatus {
							mountSelectStatus(c, ro, tokens)
							return
						}
						if !multi {
							treeBody(nil)
							return
						}
						mountTreeMultiPopupBody(
							c,
							multiple,
							snapMemo,
							popupSnapMemo,
							ro,
							tokens,
							dis,
							roomMemo,
							func() bool {
								if available != nil && !available() {
									return false
								}
								if dis.syncNow() {
									closePopup(false)
									return false
								}
								return true
							},
							func(byKey bool) {
								if sn := popupSnapMemo.Peek(); sn != nil {
									target, _ := sn.index.ResolveFocus(isExpandedPeek, activeIDSig.Peek(), peekFirstSelected())
									if byKey {
										focusRow(target, true)
									} else {
										focusAfterPointerEdit(target)
									}
								}
							},
							treeBody,
						)
					})
				})
			})
		})
	})
}
