package picker

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	treePopupEdge float32 = 4
	treePopupGap  float32 = 5
	treeIndent    float32 = 16
	treeMaxIndent float32 = 64
)

// TreeSelectNode is a caller-owned local choice with a stable, nonempty ID,
// unique across the whole tree. Labels may repeat. Selectable explicitly allows
// confirmation, including on branches; its zero value makes a category only.
// Disabled makes this node and its descendants unavailable. Children is finite
// local data, with no loading or file-system semantics.
type TreeSelectNode struct {
	ID, Label, Description string
	Icon                   *ui.SVG
	Selectable, Disabled   bool
	Children               []TreeSelectNode
}

// TreeSelectOptions styles a tree picker using the ordinary Select frame and
// popup. MissingLabels supplies names for IDs temporarily absent from the tree data.
// OnChange reports changed values from confirmation or explicit clear only.
// Disabled, Loading and Error prevent confirmation without discarding the value.
// ReduceMotion disables loading indicator motion in addition to system settings.
// Optional *Func fields override their static counterparts reactively when non-nil.
type TreeSelectOptions struct {
	OnChange          func()
	Label             string
	LabelFunc         func() string
	Placeholder       string
	PlaceholderFunc   func() string
	Clearable         bool
	ClearableFunc     func() bool
	Disabled          bool
	DisabledFunc      func() bool
	Invalid           bool
	InvalidFunc       func() bool
	Loading           bool
	LoadingFunc       func() bool
	ReduceMotion      bool
	ReduceMotionFunc  func() bool
	Error             string
	ErrorFunc         func() string
	MissingLabels     map[string]string
	MissingLabelsFunc func() map[string]string
}

// TreeSelectState retains caller-owned branch expansion state across open/close
// cycles. It is zero-value ready and nil-receiver safe; call Expanded and
// SetExpanded on the UI thread (or sequentially outside a mounted window).
// Popup-only catalogs, icons, and focus identity live on the mounted control
// and are released automatically when the popup closes or unmounts.
type TreeSelectState struct {
	expanded map[string]bool
	ver      *ui.Signal[uint64]
}

func (st *TreeSelectState) ensureVer() *ui.Signal[uint64] {
	if st == nil {
		return nil
	}
	if st.ver == nil {
		st.ver = ui.NewSignal[uint64](0).OwnedWrite()
	}
	return st.ver
}

// Expanded reports retained branch expansion (tracked when called inside a
// reactive computation), even while the popup is closed. Calling Expanded on a
// zero-value TreeSelectState initializes its reactive version signal so later
// SetExpanded calls notify subscribers created before the first write.
func (st *TreeSelectState) Expanded(id string) bool {
	if st == nil {
		return false
	}
	if v := st.ensureVer(); v != nil {
		_ = v.Get()
	}
	return st.expanded[id]
}

func (st *TreeSelectState) expandedPeek(id string) bool {
	if st == nil {
		return false
	}
	return st.expanded[id]
}

// SetExpanded changes branch expansion reactively without changing the selected
// ID. When a focused descendant becomes hidden, focus returns to its visible
// ancestor.
func (st *TreeSelectState) SetExpanded(id string, expanded bool) {
	if st == nil || id == "" {
		return
	}
	cur := st.expanded[id]
	if cur == expanded {
		return
	}
	if !expanded {
		delete(st.expanded, id)
	} else {
		if st.expanded == nil {
			st.expanded = make(map[string]bool)
		}
		st.expanded[id] = true
	}
	if v := st.ensureVer(); v != nil {
		v.Set(v.Peek() + 1)
	}
}

func inspectTreeSelectNode(n *TreeSelectNode) (pickercore.TreeNodeMeta, []TreeSelectNode) {
	return pickercore.TreeNodeMeta{
		ID:          n.ID,
		Label:       n.Label,
		Description: n.Description,
		Selectable:  n.Selectable,
		Disabled:    n.Disabled,
	}, n.Children
}

func treeSelectOptsToSelect(o TreeSelectOptions) SelectOptions {
	return SelectOptions{
		OnChange:          o.OnChange,
		Label:             o.Label,
		LabelFunc:         o.LabelFunc,
		Placeholder:       o.Placeholder,
		PlaceholderFunc:   o.PlaceholderFunc,
		Clearable:         o.Clearable,
		ClearableFunc:     o.ClearableFunc,
		Disabled:          o.Disabled,
		DisabledFunc:      o.DisabledFunc,
		Invalid:           o.Invalid,
		InvalidFunc:       o.InvalidFunc,
		Loading:           o.Loading,
		LoadingFunc:       o.LoadingFunc,
		ReduceMotion:      o.ReduceMotion,
		ReduceMotionFunc:  o.ReduceMotionFunc,
		Error:             o.Error,
		ErrorFunc:         o.ErrorFunc,
		MissingLabels:     o.MissingLabels,
		MissingLabelsFunc: o.MissingLabelsFunc,
	}
}

// TreeSelect edits one caller-owned ID signal using a hierarchical tree in an
// anchored popover. Empty ID means unselected; unknown or folded selections
// are retained. Arrows navigate/expand without selecting; Enter, Space, or a
// selectable row confirms. Disclosure arrows never confirm. Escape, Tab away,
// and outside presses dismiss without changing the value. Passing a nil
// selected signal renders safely disabled; passing a nil state uses a local
// zero-value state.
func TreeSelect[V ui.ListValue[TreeSelectNode]](
	selected *ui.Signal[string],
	state *TreeSelectState,
	nodes V,
	o TreeSelectOptions,
) ui.Element {
	if state == nil {
		state = &TreeSelectState{}
	}
	snapMemo, readRaw := newTreeSnapshotMemo(nodes)
	ro := resolveSelectOpts(treeSelectOptsToSelect(o))
	return mountTreeSelect(selected, nil, state, snapMemo, readRaw, &ro, constFalse, selected != nil)
}

type treePopupSnap struct {
	index       pickercore.TreeIndex
	icons       []*ui.SVG
	reserveIcon bool
	visibleIDs  []string
	visibleIdx  map[string]int
	navigable   []string
	parentOf    map[string]string
	firstChild  map[string]string
}

func buildTreePopupSnap(nodes []TreeSelectNode, isExpanded func(string) bool) *treePopupSnap {
	sn := &treePopupSnap{
		visibleIdx: make(map[string]int),
		parentOf:   make(map[string]string),
		firstChild: make(map[string]string),
	}
	pickercore.BuildTreeIndex(&sn.index, nodes, inspectTreeSelectNode, func(_ int, n *TreeSelectNode) {
		sn.icons = append(sn.icons, n.Icon)
		if n.Icon != nil {
			sn.reserveIcon = true
		}
	})
	if len(sn.index.Nodes) == 0 {
		return sn
	}
	var walk func(firstIdx int, parentID string)
	walk = func(firstIdx int, parentID string) {
		for idx := firstIdx; idx >= 0; idx = sn.index.Nodes[idx].NextSibling {
			nd := &sn.index.Nodes[idx]
			sn.visibleIDs = append(sn.visibleIDs, nd.ID)
			sn.visibleIdx[nd.ID] = idx
			if parentID != "" {
				sn.parentOf[nd.ID] = parentID
				if _, ok := sn.firstChild[parentID]; !ok && !nd.Blocked {
					sn.firstChild[parentID] = nd.ID
				}
			}
			if !nd.Blocked {
				sn.navigable = append(sn.navigable, nd.ID)
			}
			if nd.HasChildren && nd.FirstChild >= 0 && isExpanded(nd.ID) {
				walk(nd.FirstChild, nd.ID)
			}
		}
	}
	walk(0, "")
	return sn
}

func mountTreeSelect(
	single *ui.Signal[string],
	multiple *ui.Signal[[]string],
	state *TreeSelectState,
	snapMemo *ui.Memo[treeSnapshot],
	readRaw func() []TreeSelectNode,
	ro *resolvedSelectOpts,
	readCascade func() bool,
	writable bool,
) ui.Element {
	c := ui.Current()
	state.ensureVer()
	winSize := c.Size()
	multi := multiple != nil
	alive := true

	openSig := ui.NewSignal(false).OwnedWrite()
	activeIDSig := ui.NewSignal("").OwnedWrite()
	refocusTree := false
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

	return selectFieldMount(ro, writable, openSig, func(outer, frame ui.Element, probe *disabledProbe, tokens ui.Reader[*theme.Tokens]) {
		dirReader := watchElementDirection(c, frame)
		disReader := boolReaderFunc{
			get:  func() bool { return !writable || ro.readDisabled() || probe.Get() },
			peek: func() bool { return !writable || ui.Untrack(ro.readDisabled) || probe.Peek() },
		}
		anchorLayout := overlay.WatchAnchorLayoutWith(ui.NewSignal(frame), disReader)

		closePopup := func(returnFocus bool) {
			if !openSig.Peek() {
				return
			}
			inPanel := panelEl.Valid() && ui.Untrack(panelEl.FocusWithin)
			inFrame := frame.Valid() && ui.Untrack(frame.FocusWithin)
			openSig.Set(false)
			releasePopup()
			if returnFocus && triggerEl.Valid() && !disReader.Peek() {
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
			return buildTreePopupSnap(ts.nodes, state.expandedPeek)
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
		summaryMemo := ui.NewMemo(func() treeSummarySnap {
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
			return treeSummarySnap{
				label:         lbl,
				firstLabel:    firstLbl,
				overflowBadge: badge,
				glyph:         glyph,
				hasSelection:  count > 0,
			}
		})

		hasSelection := ui.NewMemo(func() bool {
			return summaryMemo.Get().hasSelection
		})

		openPopup := func(byKey bool) {
			if !alive || !writable || disReader.Peek() || probe.IsDisabledSync() || c.WindowHidden().Peek() {
				return
			}
			keyHighlightSig.Set(byKey)
			openSig.Set(true)
		}

		togglePopup := func() {
			if openSig.Peek() {
				closePopup(true)
			} else {
				openPopup(false)
			}
		}

		confirmID := func(id string) {
			if !alive || !writable || id == "" {
				return
			}
			ui.Flush()
			if !openSig.Peek() || c.WindowHidden().Peek() || disReader.Peek() || probe.IsDisabledSync() || ui.Untrack(ro.readLoading) || ui.Untrack(ro.readError) != "" {
				if probe.IsDisabledSync() {
					closePopup(false)
				}
				return
			}
			if available != nil && !available() {
				return
			}
			nodes := ui.Untrack(readRaw)
			if multi {
				if updated, changed := pickercore.ToggleLiveTree(nodes, multiple.Peek(), id, ui.Untrack(readCascade), inspectTreeSelectNode); changed {
					multiple.Set(updated)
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

		focusRow := func(id string) {
			if id == "" || rowEls == nil {
				return
			}
			if el, ok := rowEls[id]; ok && el.Valid() {
				activeIDSig.Set(id)
				el.Focus()
				el.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
		}

		toggleExpand := func(id string, keepFocus bool) {
			if !alive || !writable || disReader.Peek() || probe.IsDisabledSync() || (available != nil && !available()) {
				if probe.IsDisabledSync() {
					closePopup(false)
				}
				return
			}
			nodes := ui.Untrack(readRaw)
			info := pickercore.LookupLiveTreeNode(nodes, id, inspectTreeSelectNode)
			if !info.Found || info.Blocked || !info.HasChildren {
				return
			}
			state.SetExpanded(id, !state.expandedPeek(id))
			if keepFocus {
				c.Post(func() {
					if alive && openSig.Peek() {
						focusRow(id)
					}
				})
			}
		}

		var pressedInFrame bool
		frame.ObserveInput(func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputPointerDown:
				pressedInFrame = true
			case ui.InputPointerUp:
				c.Post(func() { pressedInFrame = false })
			}
		})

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
			trigger := ui.ButtonBase().
				Role(ui.RolePopUpButton).
				HasPopup(ui.PopupTree).
				Expanded(openSig).
				DimDisabled(false).
				FocusRing(false)
			triggerEl = trigger

			if ro.labelDyn {
				trigger.Label(ro.readLabel)
			} else if ro.initLabel != "" {
				trigger.Label(ro.initLabel)
			}
			trigger.Value(func() string { return summaryMemo.Get().label }).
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
				hasChip := multi && hasSelection.Get()
				base := s.Of(
					s.Direction(s.Horizontal),
					s.MinWidth(0),
					s.Grow(1),
					s.Height(button.Medium.Height()-2),
					s.Align(s.Center),
					s.TextColor(tok.Text.Primary),
					s.Disabled(s.TextColor(tok.Disabled.Text)),
				)
				if hasChip {
					return s.Of(base, s.Padding(3, 0, 3, 0), s.PaddingStart(4), s.PaddingEnd(2))
				}
				return s.Of(base, s.Padding(0, 12), s.Gap(8))
			}))

			trigGuard := attachPressReleaseGuard(trigger, probe, func() bool { return disReader.Peek() })
			trigger.OnClick(func() {
				if !trigGuard.AllowClick() {
					return
				}
				togglePopup()
				if trigger.Valid() && !openSig.Peek() {
					trigger.Focus()
				}
			})
			trigger.OnFocus(func(on bool) {
				if !alive || on || !openSig.Peek() || pressedInFrame {
					return
				}
				if panelEl.Valid() && ui.Untrack(panelEl.FocusWithin) {
					return
				}
				closePopup(false)
			})
			trigger.OnShortcut(0, ui.KeyDown, func() { openPopup(true) })
			trigger.OnShortcut(0, ui.KeyUp, func() { openPopup(true) })

			renderValueContent := func() {
				hasGlyph := ui.NewMemo(func() bool { return summaryMemo.Get().glyph != nil })
				ui.Show(hasGlyph, func() {
					ui.Icon(func() *ui.SVG { return summaryMemo.Get().glyph }).
						Style(s.Size(16, 16), s.NoShrink(true)).
						AccessHidden(true)
				})
				ui.Text(func() string {
					ss := summaryMemo.Get()
					if !ss.hasSelection {
						return ro.placeholder(c)
					}
					if multi {
						return ss.firstLabel
					}
					return ss.label
				}).Style(s.Dynamic(func() s.Attr {
					tok := *tokens.Get()
					col := tok.Text.Primary
					if !summaryMemo.Get().hasSelection {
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

				hasBadge := ui.NewMemo(func() bool { return summaryMemo.Get().overflowBadge != "" })
				ui.Show(hasBadge, func() {
					ui.Text(func() string { return summaryMemo.Get().overflowBadge }).
						Style(s.Dynamic(func() s.Attr {
							return s.Of(s.FontFeatures("tnum"), s.TextColor(tokens.Get().Text.Secondary), s.NoShrink(true))
						})).
						AccessHidden(true)
				})
			}

			trigger.Children(func() {
				hasChipMemo := ui.NewMemo(func() bool { return multi && hasSelection.Get() })
				ui.DynamicOn(hasChipMemo.Get, func(hasChip bool) {
					if hasChip {
						chip := ui.Row().Style(s.Dynamic(func() s.Attr {
							tok := *tokens.Get()
							return s.Of(
								s.MinWidth(0),
								s.Grow(1),
								s.Height(26),
								s.Padding(0, 8),
								s.Gap(8),
								s.Align(s.Center),
								s.Radius(tok.Radius.Small),
							)
						}))
						styleSelectChip(chip, tokens).Children(renderValueContent)
						return
					}
					renderValueContent()
				})
			})

			getClearEl = mountSelectClear(c, frame, ro, writable, probe, tokens, hasSelection, func() {
				if multi {
					updated, _ := pickercore.ClearIDs(multiple.Peek())
					multiple.Set(updated)
				} else if single != nil {
					single.Set("")
				}
				closePopup(true)
			})

			selectAction(
				func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectOpen", nil) },
				func() *ui.SVG { return selectDiscloseIcon(openSig.Get()) },
				func() bool { return !writable || ro.readDisabled() },
				ro.readVariant,
				tokens,
				probe,
				func() {
					togglePopup()
				},
			).TabStop(false)
		})

		ui.Show(openSig, func() {
			available = overlay.WatchAnchorWith(frame, overlay.WatchAnchorOptions{
				Open:     openSig,
				Disabled: disReader,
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
				panel.Direction(dirReader.Peek())
				ui.Watch(dirReader.Get, func(next, _ ui.Direction) {
					if panel.Valid() {
						panel.Direction(next)
					}
				})
				panel.MaterialFunc(func() ui.Material {
					return tokens.Get().FloatingMaterial()
				})
				panel.Style(s.Dynamic(func() s.Attr {
					tok := *tokens.Get()
					sz := winSize.Get()
					r := anchorLayout.Bounds().Get()
					if r.W == 0 && r.H == 0 && frame.Valid() {
						r = frame.Bounds()
					}
					panelW := pickercore.PopupWidth(sz.Width, r.W, ro.readPopupWidth(), 160, selectPopupEdge)
					return s.Of(
						tok.FloatingStyle(),
						s.MinWidth(0),
						s.Width(panelW),
						s.Padding(selectPopupPadding),
					)
				}))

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
						if clr := getClearEl(); clr.Valid() && !disReader.Peek() && !ui.Untrack(ro.readLoading) {
							closePopup(false)
							clr.Focus()
							return true
						}
					}
					return false
				})

				panel.OnPressOutside(func() {
					if alive && openSig.Peek() && !pressedInFrame {
						closePopup(false)
					}
				})

				panel.OnFocusLeave(func() {
					if !alive || !openSig.Peek() || pressedInFrame {
						return
					}
					// Keep popup open if focus moved to trigger while status/empty is shown.
					if (ui.Untrack(ro.readLoading) || ui.Untrack(ro.readError) != "" || func() bool {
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
				type focusEnv struct {
					showStatus bool
					sn         *treePopupSnap
					ver        uint64
				}
				focusInitialized := false
				ui.Watch(func() focusEnv {
					var ver uint64
					if v := state.ensureVer(); v != nil {
						ver = v.Get()
					}
					return focusEnv{
						showStatus: ro.readLoading() || ro.readError() != "",
						sn:         popupSnapMemo.Get(),
						ver:        ver,
					}
				}, func(env, _ focusEnv) {
					if !alive || !openSig.Peek() {
						return
					}
					wasInit := focusInitialized
					focusInitialized = true
					if env.showStatus || env.sn == nil || len(env.sn.navigable) == 0 {
						// Keep popup readable while returning vanished row focus to trigger.
						if wasInit && triggerEl.Valid() && !disReader.Peek() {
							c.Post(func() {
								if alive && openSig.Peek() && triggerEl.Valid() {
									triggerEl.Focus()
								}
							})
						}
						return
					}
					target, visible := env.sn.index.ResolveFocus(state.expandedPeek, activeIDSig.Peek(), peekFirstSelected())
					if target == "" {
						return
					}
					needFocus := !wasInit || !visible || refocusTree
					refocusTree = false
					if needFocus {
						activeIDSig.Set(target)
						c.Post(func() {
							if alive && openSig.Peek() {
								focusRow(target)
							}
						})
					}
				})

				showStatusMemo := ui.NewMemo(func() bool {
					return ro.readLoading() || ro.readError() != ""
				})

				treeBody := func() {
					treeRoot := ui.Column().
						Role(ui.RoleTree).
						Multiselectable(multi).
						Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(2, 4, 6, 4))
					if ro.labelDyn {
						treeRoot.Label(ro.readLabel)
					} else if ro.initLabel != "" {
						treeRoot.Label(ro.initLabel)
					}
					if triggerEl.Valid() {
						triggerEl.Controls(treeRoot)
					}

					treeRoot.OnKey(func(k ui.KeyEvent) bool {
						if !alive || !openSig.Peek() || k.Mods != 0 {
							return false
						}
						if probe.IsDisabledSync() || (available != nil && !available()) {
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
								focusRow(sn.navigable[0])
							} else if at+1 < len(sn.navigable) {
								focusRow(sn.navigable[at+1])
							}
							return true
						case ui.KeyUp:
							keyHighlightSig.Set(true)
							if at < 0 {
								focusRow(sn.navigable[len(sn.navigable)-1])
							} else if at-1 >= 0 {
								focusRow(sn.navigable[at-1])
							}
							return true
						case ui.KeyHome:
							keyHighlightSig.Set(true)
							focusRow(sn.navigable[0])
							return true
						case ui.KeyEnd:
							keyHighlightSig.Set(true)
							focusRow(sn.navigable[len(sn.navigable)-1])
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
									toggleExpand(curID, true)
								} else if first, ok := sn.firstChild[curID]; ok {
									focusRow(first)
								}
							}
							return true
						case collapseKey:
							if curID == "" {
								return true
							}
							idx, ok := sn.visibleIdx[curID]
							if !ok {
								return true
							}
							nd := &sn.index.Nodes[idx]
							if nd.HasChildren && state.expandedPeek(curID) {
								toggleExpand(curID, true)
							} else if parentID := sn.parentOf[curID]; parentID != "" {
								focusRow(parentID)
							}
							return true
						case ui.KeyEnter, ui.KeySpace:
							if curID == "" {
								return true
							}
							if multi {
								confirmID(curID)
								return true
							}
							nodes := ui.Untrack(readRaw)
							info := pickercore.LookupLiveTreeNode(nodes, curID, inspectTreeSelectNode)
							if !info.Found || info.Blocked {
								return true
							}
							if info.Selectable {
								confirmID(curID)
							} else if info.HasChildren {
								toggleExpand(curID, true)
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

					var countsMemo *ui.Memo[[]pickercore.TreeCounts]
					var branchCheckboxMemo *ui.Memo[bool]
					if multi {
						countsMemo = ui.NewMemoFunc(func() []pickercore.TreeCounts {
							sn := popupSnapMemo.Get()
							if sn == nil {
								return nil
							}
							return slices.Clone(sn.index.ComputeCounts(multiple.Get(), readCascade()))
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
						ui.For(visibleIDsMemo, func(id string) string { return id }, func(nodeID string) {
							if !multi {
								mountSingleTreeRow(
									nodeID,
									state,
									popupSnapMemo,
									readRaw,
									single,
									tokens,
									probe,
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
								readRaw,
								tokens,
								probe,
								dirReader,
								rowEls,
								activeIDSig,
								keyHighlightSig,
								available,
								confirmID,
								toggleExpand,
								focusRow,
							)
						})

						isEmpty := ui.NewMemo(func() bool {
							sn := popupSnapMemo.Get()
							return sn == nil || len(sn.index.Nodes) == 0
						})
						ui.Show(isEmpty, func() {
							ui.Text(func() string {
								return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectEmpty", nil)
							}).Style(s.Dynamic(func() s.Attr {
								return s.Of(s.Padding(8, 12), s.TextColor(tokens.Get().Text.Muted))
							}))
						})
					})
				}

				ui.ScrollView().Style(s.Dynamic(func() s.Attr {
					return s.Of(s.Width(s.Fill), s.MaxHeight(roomMemo.Get()))
				})).Children(func() {
					ui.DynamicOn(showStatusMemo.Get, func(hasStatus bool) {
						if hasStatus {
							mountSelectStatus(c, ro, tokens)
							return
						}
						if !multi {
							treeBody()
							return
						}
						mountTreeMultiPopupBody(
							c,
							multiple,
							popupSnapMemo,
							ro,
							tokens,
							probe,
							roomMemo,
							func() bool {
								if available != nil && !available() {
									return false
								}
								if probe.IsDisabledSync() {
									closePopup(false)
									return false
								}
								return true
							},
							func() {
								refocusTree = true
								sn := popupSnapMemo.Peek()
								if sn != nil {
									if target, _ := sn.index.ResolveFocus(state.expandedPeek, activeIDSig.Peek(), peekFirstSelected()); target != "" {
										c.Post(func() {
											if alive && openSig.Peek() {
												focusRow(target)
											}
										})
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

func mountSingleTreeRow(
	nodeID string,
	state *TreeSelectState,
	popupSnapMemo *ui.Memo[*treePopupSnap],
	readRaw func() []TreeSelectNode,
	single *ui.Signal[string],
	tokens ui.Reader[*theme.Tokens],
	probe *disabledProbe,
	dirReader ui.Reader[ui.Direction],
	rowEls map[string]ui.Element,
	activeIDSig *ui.Signal[string],
	keyHighlightSig *ui.Signal[bool],
	available func() bool,
	confirmID func(string),
	toggleExpand func(id string, keepFocus bool),
) {
	readNode := func() (pickercore.IndexedTreeNode, *ui.SVG, bool) {
		sn := popupSnapMemo.Get()
		if sn == nil {
			return pickercore.IndexedTreeNode{ID: nodeID, Blocked: true}, nil, false
		}
		idx, ok := sn.visibleIdx[nodeID]
		if !ok || idx < 0 || idx >= len(sn.index.Nodes) {
			return pickercore.IndexedTreeNode{ID: nodeID, Blocked: true}, nil, false
		}
		var glyph *ui.SVG
		if idx < len(sn.icons) {
			glyph = sn.icons[idx]
		}
		return sn.index.Nodes[idx], glyph, sn.reserveIcon
	}

	peekNode := func() (pickercore.IndexedTreeNode, *ui.SVG, bool) {
		sn := popupSnapMemo.Peek()
		if sn == nil {
			return pickercore.IndexedTreeNode{ID: nodeID, Blocked: true}, nil, false
		}
		idx, ok := sn.visibleIdx[nodeID]
		if !ok || idx < 0 || idx >= len(sn.index.Nodes) {
			return pickercore.IndexedTreeNode{ID: nodeID, Blocked: true}, nil, false
		}
		var glyph *ui.SVG
		if idx < len(sn.icons) {
			glyph = sn.icons[idx]
		}
		return sn.index.Nodes[idx], glyph, sn.reserveIcon
	}

	isBlockedMemo := ui.NewMemo(func() bool {
		nd, _, _ := readNode()
		return nd.Blocked
	})

	ui.DynamicOn(isBlockedMemo.Get, func(blocked bool) {
		var row ui.Element
		if blocked {
			row = ui.Row().Role(ui.RoleTreeItem).KeepFocus()
		} else {
			row = ui.ButtonBase().Role(ui.RoleTreeItem)
		}

		ndInit, _, _ := peekNode()
		row.Level(ndInit.Depth + 1)
		if ndInit.HasChildren {
			row.Expanded(func() bool { return state.Expanded(nodeID) })
		}

		hoveredSig := ui.NewSignal(false).OwnedWrite()
		if !blocked {
			row.TabStop(activeIDSig.Peek() == nodeID)
			ui.Watch(activeIDSig.Get, func(cur, _ string) {
				if row.Valid() {
					row.TabStop(cur == nodeID)
				}
			})
			rowEls[nodeID] = row
			ui.OnCleanup(func() {
				if rowEls != nil && rowEls[nodeID] == row {
					delete(rowEls, nodeID)
				}
			})
			row.OnFocus(func(on bool) {
				if on && activeIDSig.Peek() != nodeID {
					activeIDSig.Set(nodeID)
				}
			})
			row.OnHover(func(in bool) {
				hoveredSig.Set(in)
			})
		}

		readChoice := func() SelectOption {
			nd, glyph, _ := readNode()
			return SelectOption{
				ID:          nodeID,
				Label:       nd.Label,
				Description: nd.Description,
				Icon:        glyph,
				Disabled:    nd.Blocked,
			}
		}
		readSelected := func() bool {
			return single != nil && single.Get() == nodeID
		}
		readHighlighted := func() bool {
			return !blocked && (hoveredSig.Get() || (row.FocusVisible() && keyHighlightSig.Get()))
		}
		readReserveIcon := func() bool {
			_, _, res := readNode()
			return res
		}

		row.Checked(readSelected).AccessSelected(readSelected)

		rowGuard := styleSelectOptionRow(
			row,
			readChoice,
			readSelected,
			false,
			constFalse,
			readHighlighted,
			readReserveIcon,
			func() pickercore.Query { return pickercore.Query{} },
			tokens,
			probe,
			func() {
				arrow := ui.Box().
					Style(s.Size(20, 20), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).
					AccessHidden(true)
				hasKids := ui.NewMemo(func() bool {
					nd, _, _ := readNode()
					return nd.HasChildren
				})
				arrow.Children(func() {
					ui.Show(hasKids, func() {
						if !blocked {
							arrowGuard := attachOptionPressGuard(arrow, probe, nil, nil)
							arrow.OnClick(func() {
								if !arrowGuard.AllowClick() {
									return
								}
								toggleExpand(nodeID, true)
							})
						}
						ui.Icon(func() *ui.SVG {
							if state.Expanded(nodeID) {
								return icons.ChevronDown()
							}
							if dirReader.Get() == ui.RightToLeft {
								return icons.ChevronLeft()
							}
							return icons.ChevronRight()
						}).Style(s.Size(14, 14)).AccessHidden(true)
					})
				})
			},
			nil,
		)

		row.Style(s.Dynamic(func() s.Attr {
			nd, _, _ := readNode()
			return s.PaddingStart(pickercore.TreeRowIndent(nd.Depth, 12, treeIndent, treeMaxIndent))
		}))

		if !blocked {
			row.OnClick(func() {
				if !rowGuard.AllowClick() {
					if probe.IsDisabledSync() {
						confirmID(nodeID)
					}
					return
				}
				if available != nil && !available() {
					return
				}
				nodes := ui.Untrack(readRaw)
				info := pickercore.LookupLiveTreeNode(nodes, nodeID, inspectTreeSelectNode)
				if !info.Found || info.Blocked {
					return
				}
				if info.Selectable {
					confirmID(nodeID)
				} else if info.HasChildren {
					toggleExpand(nodeID, true)
				}
			})
		}
	})
}
