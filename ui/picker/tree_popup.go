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
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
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

	var escape mount.EscapePress
	openSig := ui.NewSignal(false).OwnedWrite()
	activeIDSig := ui.NewSignal("").OwnedWrite()
	scroll := newPopupScroll()
	var triggerEl ui.Element
	var panelEl ui.Element
	var rowEls map[string]ui.Element
	var focusGen uint64
	var cancelFocusLayout func()
	var readPopupSnapPeek func() *treePopupSnap

	releasePopup := func() {
		focusGen++
		stopCancel(&cancelFocusLayout)
		if alive {
			scroll.reset()
			activeIDSig.Set("")
		}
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
		var openedFromTrigger bool
		var toggle popupTriggerToggle

		closePopup := func(returnFocus bool) bool {
			toggle.cancelDeferred()
			if !openSig.Peek() {
				return false
			}
			inPanel := panelEl.Valid() && ui.Untrack(panelEl.FocusWithin)
			inFrame := frame.Valid() && ui.Untrack(frame.FocusWithin)
			openSig.Set(false)
			releasePopup()
			if returnFocus {
				return finishPopupReturnFocus(c, triggerEl, dis)
			}
			releasePopupFocus(c, inPanel || inFrame)
			return false
		}

		var available func() bool
		keyHighlightSig := ui.NewSignal(false).OwnedWrite()

		// Keep popup tree snapshot only while open so closed tree pickers retain
		// zero catalog strings, icons, or tag label maps.
		catalogMemo := readers.Memo(func() *treeCatalog {
			if !openSig.Get() {
				return nil
			}
			return indexTree(snapMemo.Get().nodes)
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
				if sn := catalogMemo.Get(); sn != nil {
					var flatIdx int
					lbl, flatIdx = sn.index.FindLabel(first, missing)
					if flatIdx >= 0 && flatIdx < len(sn.icons) {
						glyph = sn.icons[flatIdx]
					}
				}
			} else {
				// Closed summaries search raw nodes, including descendants of
				// invalid IDs that the open popup prunes during indexing.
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
			toggle.cancelDeferred()
			if !alive || !writable || dis.Peek() || dis.syncNow() || c.WindowHidden().Peek() {
				return
			}
			openedFromTrigger = triggerEl.Valid() && ui.Untrack(triggerEl.Focused)
			keyHighlightSig.Set(byKey)
			openSig.Set(true)
		}

		toggle = popupTriggerToggle{
			c:         c,
			alive:     func() bool { return alive },
			openSig:   openSig,
			dis:       dis,
			trigger:   func() ui.Element { return triggerEl },
			openPopup: func(src pickerClickSource) { openPopup(src == clickKeyboardOrAccess) },
			close:     func() { closePopup(true) },
		}

		// A pointer edit may hit a partially visible row or remove a tag
		// after the focused row has been scrolled away.
		focusAfterPointerEdit := func(id string) {
			focusGen++
			stopCancel(&cancelFocusLayout)
			if row := rowEls[id]; row.Valid() {
				keyHighlightSig.Set(false)
				row.Focus(ui.FocusOptions{PreventScroll: true, NoRing: true})
			}
		}

		focusRowWhen := func(id string, focusVisible bool, allowed func() bool) {
			if id == "" || rowEls == nil {
				return
			}
			focusGen++
			stopCancel(&cancelFocusLayout)
			if multi {
				keyHighlightSig.Set(focusVisible)
			}
			activeIDSig.Set(id)
			scroll.request(id)
			if el := rowEls[id]; !el.Valid() {
				panel := panelEl
				gen := focusGen
				cancelFocusLayout = mount.AfterFirstLayout(func() {
					cancelFocusLayout = nil
					if alive && panel.Valid() && panelEl == panel && openSig.Peek() && focusGen == gen && activeIDSig.Peek() == id {
						if row := rowEls[id]; row.Valid() && (allowed == nil || allowed()) {
							row.Focus(ui.FocusOptions{FocusVisible: focusVisible, NoRing: multi && !focusVisible})
						}
					}
				})
				return
			} else {
				el.Focus(ui.FocusOptions{FocusVisible: focusVisible, NoRing: multi && !focusVisible})
				el.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
		}
		focusRow := func(id string, focusVisible bool) {
			focusRowWhen(id, focusVisible, nil)
		}

		var click overlay.RowClick
		toggleLiveBranch := func(id string, keepFocus, focusVisible bool) {
			// Move focus before folding a keyboard-focused descendant away.
			if multi && keepFocus && !focusVisible {
				focusAfterPointerEdit(id)
				keepFocus = false
			}
			panel := panelEl
			gen := focusGen
			state.Toggle(id)
			if !focusVisible {
				click.Displace(id)
			}
			if keepFocus {
				c.Post(func() {
					if !alive || !openSig.Peek() || panelEl != panel || focusGen != gen {
						return
					}
					if readPopupSnapPeek == nil {
						return
					}
					sn := readPopupSnapPeek()
					if sn == nil {
						return
					}
					if _, ok := sn.navPos[id]; !ok {
						return
					}
					focusRow(id, focusVisible)
				})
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
			if !info.Found || info.Blocked {
				return
			}
			if !info.Selectable {
				if info.HasChildren {
					toggleLiveBranch(id, true, byKey)
				}
				return
			}
			beforeGen := snapMemo.Peek().gen
			if !closePopup(true) || !alive || !writable || dis.Peek() || c.WindowHidden().Peek() || ro.hasStatusPeek() {
				return
			}
			if snap := snapMemo.Peek(); snap.gen != beforeGen {
				info = pickercore.LookupLiveTreeNode(snap.nodes, id, inspectTreeSelectNode)
				if !info.Found || info.Blocked || !info.Selectable {
					return
				}
			}
			if single != nil && single.Peek() != id {
				single.Set(id)
				ro.notifyChange()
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
			toggleLiveBranch(id, keepFocus, focusVisible)
		}

		ui.Watch(openSig.Get, func(open, prev bool) {
			if !alive {
				return
			}
			if prev && !open {
				releasePopup()
				// Refresh the lazy memo while closed so it releases its cached treeCatalog.
				_ = catalogMemo.Peek()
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
					s.Dynamic(func() s.Attr {
						if multi && hasSelection.Get() {
							// Selected summaries inherit both inks from the chip.
							return s.Attr{}
						}
						tok := tokens.Get()
						if !writable || dis.Get() {
							return s.TextColor(tok.Disabled.Text)
						}
						if !summaryMemo.Get().hasSelection {
							return s.TextColor(tok.Text.Muted)
						}
						return s.TextColor(tok.Text.Primary)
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
						)
						// Keep the summary's full text width by painting the stroke
						// inside its bounds without reserving a layout border.
						styleSelectChip(chip, tokens).Style(s.BorderWidth(0)).DrawOver(func(p *ui.Painter, r ui.Rect) {
							tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
							edge := themerecipe.ChipBorder(tok, p.Disabled())
							p.Border(r, edge.Color, edge.Width, edge.Radius)
						}).Children(renderValueContent)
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

			bindPickerClickSource(trigger, dis, true, nil, func(src pickerClickSource) {
				toggle.handle(trigger, false, src)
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
			trigger.OnKey(func(k ui.KeyEvent) bool { return escape.Handle(k) || mount.RepeatActivation(k) }).OnShortcut(0, ui.KeyDown, func() { openPopup(true) })
			trigger.OnShortcut(0, ui.KeyUp, func() { openPopup(true) })

			var hideClearTab ui.Reader[bool]
			if multi && ro.clearable {
				hideClearTab = ui.NewMemo(func() bool {
					return openSig.Get() && !ro.hasStatus()
				})
			}
			getClearEl = mountSelectClear(c, ro, writable, dis, tokens, hasSelection, hideClearTab, func(focused, focusVisible bool) {
				if multi {
					updated, _ := pickercore.ClearIDs(multiple.Peek())
					multiple.Set(updated)
				} else if single != nil {
					single.Set("")
				}
				if openSig.Peek() {
					closePopup(true)
				} else if focused && triggerEl.Valid() && !dis.Peek() {
					triggerEl.Focus(ui.FocusOptions{FocusVisible: focusVisible})
				}
			})

			mountPopupDisclosure(ro, openSig, writable, tokens, dis, &toggle)
		})

		register := overlay.CardPanelRegistration()
		ui.Show(openSig, func() {
			popupSnapMemo := ui.NewMemo(func() *treePopupSnap {
				catalog := catalogMemo.Get()
				if catalog != nil {
					_ = state.ver.Get()
				}
				return catalog.visible(isExpandedPeek)
			})
			readPopupSnapPeek = popupSnapMemo.Peek
			available = overlay.WatchAnchorWith(frame, overlay.WatchAnchorOptions{
				Open:     openSig,
				Disabled: dis,
				Discard: func() {
					closePopup(false)
				},
			})
			ui.OnCleanup(func() {
				available = nil
				readPopupSnapPeek = nil
			})

			ui.AttachTo(frame, ui.Placement{
				Side:       ui.SideBottom,
				Align:      s.Start,
				Offset:     selectPopupGap,
				EdgeMargin: treePopupEdge,
			}, func(panel ui.Element) {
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

				panel.Role(ui.RolePopup).Focusable().TabStop(false).KeepFocus()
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
						return pickercore.PopupWidth(sz.Width, r.W, ro.popupWidth, 160, treePopupEdge)
					}),
				)

				roomMemo := ui.NewMemo(func() float32 {
					sz := winSize.Get()
					r := anchorLayout.Bounds().Get()
					if r.W == 0 && r.H == 0 && triggerEl.Valid() {
						r = triggerEl.Bounds()
					}
					return pickercore.TreePopupRoom(sz.Height, r.Y, r.H, treePopupEdge, selectPopupGap, selectPopupPadding, selectPopupBorder, selectPopupMaxHeight)
				})

				panel.OverlayShortcut(0, ui.KeyEscape, func() {
					if !alive || !openSig.Peek() {
						return
					}
					escape.Take()
					ret := available == nil || available()
					closePopup(ret)
				})

				var tagNav treeMultiTagNav
				tagNav.onTabOut = func(backward bool) bool {
					if !alive || !openSig.Peek() {
						return false
					}
					if backward {
						closePopup(false)
						if triggerEl.Valid() && !dis.Peek() {
							triggerEl.Focus(ui.FocusOptions{FocusVisible: true})
						}
						return true
					}
					sn := popupSnapMemo.Peek()
					if sn != nil && len(sn.navigable) > 0 {
						keyHighlightSig.Set(true)
						return false
					}
					if getClearEl != nil {
						if clr := getClearEl(); clr.Valid() && !dis.Peek() && !readers.PeekBool(ro.loading) {
							closePopup(false)
							clr.Focus(ui.FocusOptions{FocusVisible: true})
							return true
						}
					}
					return false
				}
				panel.OnKey(func(k ui.KeyEvent) bool {
					if !alive || !openSig.Peek() || k.Key != ui.KeyTab {
						return false
					}
					if multi && tagNav.region.Valid() && ui.Untrack(tagNav.region.FocusWithin) {
						return false
					}
					if k.Mods == ui.Shift {
						if multi && !ro.hasStatusPeek() && !dis.Peek() && len(multiple.Peek()) > 0 {
							return false
						}
						closePopup(false)
						if triggerEl.Valid() && !dis.Peek() {
							triggerEl.Focus(ui.FocusOptions{FocusVisible: true})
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
						if !triggerEl.Valid() || !ui.Untrack(triggerEl.Focused) || dis.Peek() {
							closePopup(false)
							return
						}
						if !ro.hasStatusPeek() {
							focusRow(activeIDSig.Peek(), false)
						}
					}) {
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
				}
				var treeRoot ui.Element
				focusInitialized := false
				readers.WatchAny(func() any {
					return treeFocusSnap{
						showStatus: ro.hasStatus(),
						snap:       popupSnapMemo.Get(),
					}
				}, func(nextRaw, prevRaw any) {
					if !alive || !openSig.Peek() {
						return
					}
					cur := nextRaw.(treeFocusSnap)
					wasInit := focusInitialized
					focusInitialized = true
					if cur.showStatus || cur.snap == nil || len(cur.snap.navigable) == 0 {
						focusInitialized = false
						if wasInit {
							focusTreeUnavailable(c, &alive, &focusInitialized, openSig, openedFromTrigger, multi, ro, dis, panel, triggerEl, &tagNav)
						}
						return
					}
					selected := peekFirstSelected()
					// A keyboard-opened empty multi-select can start on an actionable
					// choice even when the first visible row is a grouping label.
					if multi && !wasInit && selected == "" && keyHighlightSig.Peek() {
						for _, id := range cur.snap.navigable {
							if cur.snap.index.Nodes[cur.snap.index.ByID[id]].Selectable {
								selected = id
								break
							}
						}
					}
					target, visible := cur.snap.resolveFocus(isExpandedPeek, activeIDSig.Peek(), selected)
					if target == "" {
						return
					}
					// Changing the mounting strategy replaces even surviving rows.
					// Restore a lost focus, but leave a focused tag alone.
					replaced := wasInit && visible
					if replaced {
						prev := prevRaw.(treeFocusSnap)
						if (len(prev.snap.visibleIDs) > multiVirtualThreshold) == (len(cur.snap.visibleIDs) > multiVirtualThreshold) {
							if prev.snap.visibleIdx[target] != cur.snap.visibleIdx[target] {
								if row := rowEls[target]; row.Valid() && ui.Untrack(row.Focused) && ui.Untrack(row.FocusVisible) && !row.Shown().Empty() {
									if len(cur.snap.visibleIDs) > multiVirtualThreshold {
										scroll.request(target)
									} else {
										row.ScrollIntoView(ui.ScrollIntoViewOptions{})
									}
								}
							}
							return
						}
						if !treeRoot.Valid() || dis.pressedIn() || (ui.Untrack(panel.FocusWithin) && !ui.Untrack(treeRoot.FocusWithin)) {
							return
						}
						// Keep focus inside the tree until the replacement row exists.
						// Otherwise the window can focus a different row during layout.
						treeRoot.Focus(ui.FocusOptions{PreventScroll: true, NoRing: true})
					}
					focusGen++
					gen := focusGen
					stopCancel(&cancelFocusLayout)
					activeIDSig.Set(target)
					canRestore := func() bool {
						if multi && tagNav.region.Valid() && ui.Untrack(tagNav.region.FocusWithin) {
							return false
						}
						return !replaced || (!dis.pressedIn() && treeRoot.Valid() && ui.Untrack(treeRoot.Focused))
					}
					restoreFocus := func() {
						if !alive || !panel.Valid() || panelEl != panel || !openSig.Peek() || !focusInitialized || focusGen != gen || activeIDSig.Peek() != target {
							return
						}
						if canRestore() {
							focusRowWhen(target, keyHighlightSig.Peek(), canRestore)
						}
					}
					// The snapshot watch can rerun before layout. Let focusRow
					// wait for a virtual row outside this watch's lifetime.
					c.Post(restoreFocus)
				})

				readShowStatus := func() bool {
					return ro.hasStatus()
				}

				click.Watch(panel)
				treeBody := func(setMultiple func([]string), height func() float32) {
					const padTop, padBottom = 2, 6
					confirmID := func(id string) {
						if click.Allows(id) {
							confirmTreeID(id, setMultiple, false)
						}
					}
					toggleExpand := func(id string, keepFocus bool) {
						if click.Allows(id) {
							toggleExpandWith(id, keepFocus, false)
						}
					}
					treeRoot = ui.Column().
						Role(ui.RoleTree).Focusable().TabStop(false).
						Multiselectable(multi).
						Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(padTop, 4, padBottom, 4))
					mount.BindLabel(treeRoot, ro.label)
					if triggerEl.Valid() {
						triggerEl.Controls(treeRoot)
					}

					treeRoot.OnKey(func(k ui.KeyEvent) bool {
						if mount.RepeatActivation(k) {
							return true
						}
						switch k.Key {
						case ui.KeyUp, ui.KeyDown, ui.KeyLeft, ui.KeyRight, ui.KeyHome, ui.KeyEnd, ui.KeyEnter, ui.KeySpace:
						default:
							return false
						}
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
						curID := activeIDSig.Peek()
						at, ok := sn.navPos[curID]
						if !ok {
							at = -1
						}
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
							idx, ok := sn.index.ByID[curID]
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
							idx, ok := sn.index.ByID[curID]
							if !ok {
								return true
							}
							nd := &sn.index.Nodes[idx]
							if nd.HasChildren && state.expandedPeek(curID) {
								toggleExpandWith(curID, true, true)
							} else if nd.Parent >= 0 {
								focusRow(sn.index.Nodes[nd.Parent].ID, true)
							}
							return true
						case ui.KeyEnter, ui.KeySpace:
							if curID == "" {
								return true
							}
							if multi {
								focusRow(curID, true)
							}
							confirmTreeID(curID, setMultiple, true)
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
							sn := catalogMemo.Get()
							if sn == nil {
								return nil
							}
							return slices.Clone(sn.index.ComputeCounts(multiple.Get(), cascade))
						}, slices.Equal)
						branchCheckboxMemo = ui.NewMemo(func() bool {
							sn := catalogMemo.Get()
							if sn == nil {
								return false
							}
							return sn.index.HasBranchCheckbox(countsMemo.Get())
						})
					}

					treeRoot.Children(func() {
						mountPickerRows(visibleIDsMemo.Get, activeIDSig, scroll, func(id string) (int, bool) {
							sn := popupSnapMemo.Peek()
							if sn == nil {
								return -1, false
							}
							idx, ok := sn.visibleIdx[id]
							return idx, ok
						}, func() float32 {
							return max(selectRowMinHeight, height()-padTop-padBottom)
						}, func(nodeID string) {
							if !multi {
								mountSingleTreeRow(
									nodeID,
									state,
									popupSnapMemo,
									single,
									tokens,
									dis,
									dirReader,
									rowEls,
									activeIDSig,
									keyHighlightSig,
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
							treeBody(nil, roomMemo.Get)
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
							&tagNav,
							func() bool {
								if available != nil && !available() {
									return false
								}
								if dis.syncNow() {
									closePopup(false)
									return false
								}
								return !ro.hasStatusPeek()
							},
							func(byKey bool) {
								if !alive || !openSig.Peek() || !panel.Valid() || panelEl != panel || dis.Peek() {
									return
								}
								if !ro.hasStatusPeek() {
									if sn := popupSnapMemo.Peek(); sn != nil {
										target, _ := sn.resolveFocus(isExpandedPeek, activeIDSig.Peek(), peekFirstSelected())
										if target != "" {
											if byKey {
												focusRow(target, true)
											} else {
												focusAfterPointerEdit(target)
											}
											return
										}
									}
								}
								focusTreeTagFallback(openedFromTrigger, byKey, dis, panel, triggerEl)
							},
							treeBody,
						)
					})
				})
			})
		})
	})
}
