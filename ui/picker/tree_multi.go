package picker

import (
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	treeMultiChipHeight float32 = 24
	treeMultiTagPad     float32 = 4
	treeMultiTagGap     float32 = 4
)

// TreeMultiSelectOptions configures a finite tree multiple picker.
// Cascade aggregates enabled selectable leaves; branch IDs are never added.
// Without Cascade, each explicitly Selectable node is independent.
type TreeMultiSelectOptions struct {
	TreeSelectOptions
	Cascade     bool
	CascadeFunc func() bool
}

// TreeMultiSelect edits an ordered unique set of caller-owned IDs, retaining
// the popup after every toggle. Keep state outside the view (or pass nil for a
// local state). In Cascade mode branches summarize enabled selectable leaves
// only; disabled branches are excluded. Existing unknown, disabled, and branch
// IDs are preserved until explicit removal or clear.
func TreeMultiSelect[V ui.ListValue[TreeSelectNode]](
	selected *ui.Signal[[]string],
	state *TreeSelectState,
	nodes V,
	o TreeMultiSelectOptions,
) ui.Element {
	if state == nil {
		state = &TreeSelectState{}
	}
	snapMemo, readRaw := newTreeSnapshotMemo(nodes)
	ro := resolveSelectOpts(treeSelectOptsToSelect(o.TreeSelectOptions))
	readCascade, _, _ := readers.InitialBool(o.Cascade, o.CascadeFunc)
	return mountTreeSelect(nil, selected, state, snapMemo, readRaw, &ro, readCascade, selected != nil)
}

func treeCheckStateToUI(state pickercore.CheckState) ui.CheckState {
	switch state {
	case pickercore.CheckOn:
		return ui.CheckOn
	case pickercore.CheckMixed:
		return ui.CheckMixed
	default:
		return ui.CheckOff
	}
}

func mountTreeMultiPopupBody(
	c *ui.Context,
	selected *ui.Signal[[]string],
	popupSnapMemo *ui.Memo[*treePopupSnap],
	ro *resolvedSelectOpts,
	tokens ui.Reader[*theme.Tokens],
	probe *paintutil.ControlProbe,
	roomMemo *ui.Memo[float32],
	available func() bool,
	onRemoved func(),
	treeBody func(),
) {
	const regionGap float32 = 6

	type budgetSnap struct {
		count        int
		room         float32
		maxTagHeight float32
		fitsBoth     bool
	}
	budgetMemo := ui.NewMemo(func() budgetSnap {
		ids := selected.Get()
		room := roomMemo.Get()
		maxTagH, fitsBoth := pickercore.TreeMultiPopupBudget(
			len(ids), room, selectRowMinHeight, treeMultiChipHeight, treeMultiTagGap, treeMultiTagPad, regionGap, theme.BorderWidthBase,
		)
		return budgetSnap{
			count:        len(ids),
			room:         room,
			maxTagHeight: maxTagH,
			fitsBoth:     fitsBoth,
		}
	})

	col := ui.Column()
	col.Style(s.Dynamic(func() s.Attr {
		b := budgetMemo.Get()
		base := s.Of(s.Width(s.Fill), s.MinWidth(0), s.Gap(regionGap))
		if b.count > 0 && b.fitsBoth {
			return s.Of(base, s.MaxHeight(b.room))
		}
		return base
	}))

	col.Children(func() {
		hasSelected := ui.NewMemo(func() bool { return len(selected.Get()) > 0 })
		ui.Show(hasSelected, func() {
			mountTreeMultiTags(
				c,
				selected,
				popupSnapMemo,
				ro,
				tokens,
				probe,
				func() float32 { return budgetMemo.Get().maxTagHeight },
				available,
				onRemoved,
			)
			divider.Divider(divider.Options{Hairline: true, Decorative: true})
		})

		treeScroll := ui.ScrollView()
		treeScroll.Style(s.Dynamic(func() s.Attr {
			b := budgetMemo.Get()
			base := s.Of(s.Width(s.Fill), s.MinWidth(0))
			switch {
			case b.count == 0:
				return s.Of(base, s.MaxHeight(max(selectRowMinHeight, b.room)), s.NoShrink(true))
			case b.fitsBoth:
				return s.Of(base, s.MinHeight(0), s.Shrink(1))
			default:
				return s.Of(base, s.MaxHeight(selectRowMinHeight), s.NoShrink(true))
			}
		}))
		treeScroll.Children(treeBody)
	})
}

func mountTreeMultiTags(
	c *ui.Context,
	selected *ui.Signal[[]string],
	popupSnapMemo *ui.Memo[*treePopupSnap],
	ro *resolvedSelectOpts,
	tokens ui.Reader[*theme.Tokens],
	probe *paintutil.ControlProbe,
	readMaxHeight func() float32,
	available func() bool,
	onRemoved func(),
) {
	idsMemo := ui.NewMemoFunc(func() []string {
		return slices.Clone(selected.Get())
	}, slices.Equal)

	scroll := ui.ScrollView()
	scroll.Style(s.Dynamic(func() s.Attr {
		return s.Of(s.Width(s.Fill), s.MinWidth(0), s.MaxHeight(readMaxHeight()), s.NoShrink(true))
	}))
	scroll.Children(func() {
		ui.Row().
			Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(treeMultiTagGap), s.Padding(treeMultiTagPad), s.Align(s.Center)).
			Children(func() {
				ui.For(idsMemo, func(id string) string { return id }, func(tagID string) {
					readLabel := func() string {
						missing := ro.readMissing()
						if sn := popupSnapMemo.Get(); sn != nil {
							lbl, _ := sn.index.FindLabel(tagID, missing)
							return lbl
						}
						return pickercore.ResolveLabel(tagID, false, "", missing)
					}
					chip := tag.Tag(readLabel, tag.Options{
						Borderless: true,
						DisabledFunc: func() bool {
							return ro.readDisabled() || ro.readLoading() || ro.readError() != "" || probe.Get()
						},
						ReduceMotionFunc: ro.reduced.Get,
						CloseLabelFunc: func() string {
							return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectRemove", map[string]any{"label": readLabel()})
						},
						OnClose: func() {
							if available != nil && !available() {
								return
							}
							if updated, removed := pickercore.RemoveID(selected.Peek(), tagID); removed {
								selected.Set(updated)
								if onRemoved != nil {
									onRemoved()
								}
								ro.notifyChange()
							}
						},
					})
					chip.Style(s.Height(treeMultiChipHeight)).Tooltip(readLabel)
					styleSelectChip(chip, tokens)
				})
			})
	})
}

func treeMultiCollapsedCountText(c *ui.Context, count int) string {
	loc := i18n.ResolveLocaleIn(c)
	nounKey := "selectionBarItems"
	if count == 1 {
		nounKey = "selectionBarItem"
	}
	return i18n.TextFor(loc, "selectionBarAnnounce", map[string]any{
		"count": count,
		"noun":  i18n.TextFor(loc, nounKey, nil),
	})
}

func mountMultiTreeRow(
	c *ui.Context,
	nodeID string,
	state *TreeSelectState,
	popupSnapMemo *ui.Memo[*treePopupSnap],
	countsMemo *ui.Memo[[]pickercore.TreeCounts],
	branchCheckboxMemo *ui.Memo[bool],
	reduced ui.Reader[bool],
	readRaw func() []TreeSelectNode,
	tokens ui.Reader[*theme.Tokens],
	probe *paintutil.ControlProbe,
	dirReader ui.Reader[ui.Direction],
	rowEls map[string]ui.Element,
	activeIDSig *ui.Signal[string],
	keyHighlightSig *ui.Signal[bool],
	available func() bool,
	confirmID func(string),
	toggleExpand func(id string, keepFocus bool),
	focusRow func(string),
) {
	readNode := func() (pickercore.IndexedTreeNode, *ui.SVG, pickercore.TreeCounts, bool) {
		sn := popupSnapMemo.Get()
		if sn == nil {
			return pickercore.IndexedTreeNode{ID: nodeID, Blocked: true}, nil, pickercore.TreeCounts{}, false
		}
		idx, ok := sn.visibleIdx[nodeID]
		if !ok || idx < 0 || idx >= len(sn.index.Nodes) {
			return pickercore.IndexedTreeNode{ID: nodeID, Blocked: true}, nil, pickercore.TreeCounts{}, false
		}
		var glyph *ui.SVG
		if idx < len(sn.icons) {
			glyph = sn.icons[idx]
		}
		var cnt pickercore.TreeCounts
		if counts := countsMemo.Get(); idx < len(counts) {
			cnt = counts[idx]
		}
		return sn.index.Nodes[idx], glyph, cnt, sn.reserveIcon
	}

	peekNode := func() (pickercore.IndexedTreeNode, *ui.SVG, pickercore.TreeCounts, bool) {
		sn := popupSnapMemo.Peek()
		if sn == nil {
			return pickercore.IndexedTreeNode{ID: nodeID, Blocked: true}, nil, pickercore.TreeCounts{}, false
		}
		idx, ok := sn.visibleIdx[nodeID]
		if !ok || idx < 0 || idx >= len(sn.index.Nodes) {
			return pickercore.IndexedTreeNode{ID: nodeID, Blocked: true}, nil, pickercore.TreeCounts{}, false
		}
		var glyph *ui.SVG
		if idx < len(sn.icons) {
			glyph = sn.icons[idx]
		}
		var cnt pickercore.TreeCounts
		if counts := countsMemo.Peek(); idx < len(counts) {
			cnt = counts[idx]
		}
		return sn.index.Nodes[idx], glyph, cnt, sn.reserveIcon
	}

	ui.DynamicOn(func() bool {
		nd, _, _, _ := readNode()
		return nd.Blocked
	}, func(blocked bool) {
		var row ui.Element
		if blocked {
			row = ui.Row().Role(ui.RoleTreeItem).KeepFocus()
		} else {
			row = ui.ButtonBase().Role(ui.RoleTreeItem)
		}

		ndInit, _, cntInit, _ := peekNode()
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

		readCheck := func() ui.CheckState {
			nd, _, cnt, _ := readNode()
			return treeCheckStateToUI(cnt.EffectiveState(nd.Blocked))
		}
		checkSig := ui.NewSignal(treeCheckStateToUI(cntInit.EffectiveState(ndInit.Blocked))).OwnedWrite()
		ui.Watch(readCheck, func(next, _ ui.CheckState) {
			if checkSig.Peek() != next {
				checkSig.Set(next)
			}
		})

		readChoice := func() SelectOption {
			nd, glyph, _, _ := readNode()
			return SelectOption{
				ID:          nodeID,
				Label:       nd.Label,
				Description: nd.Description,
				Icon:        glyph,
				Disabled:    nd.Blocked,
			}
		}
		readHighlighted := func() bool {
			if blocked {
				return false
			}
			_, _, cnt, _ := readNode()
			return (row.FocusVisible() && keyHighlightSig.Get()) || (cnt.Total > 0 && hoveredSig.Get())
		}
		readFoldedCount := func() int {
			nd, _, cnt, _ := readNode()
			if nd.HasChildren && !state.Expanded(nodeID) && cnt.DescSelected > 0 {
				return cnt.DescSelected
			}
			return 0
		}

		rowGuard := styleSelectOptionRow(
			row,
			readChoice,
			readers.False,
			false,
			readers.False,
			readHighlighted,
			func() bool {
				_, _, _, res := readNode()
				return res
			},
			func() pickercore.Query { return pickercore.Query{} },
			optionVisuals{Reader: tokens},
			probe,
			func() {
				showCheck := ui.NewMemo(func() bool {
					nd, _, cnt, _ := readNode()
					return cnt.Total > 0 || nd.Blocked
				})
				showArrowSlot := ui.NewMemo(func() bool {
					nd, _, _, _ := readNode()
					return nd.HasChildren || branchCheckboxMemo.Get() || !showCheck.Get()
				})
				ui.Show(showArrowSlot, func() {
					arrowHovered := ui.NewSignal(false).OwnedWrite()
					arrow := ui.Box().AccessHidden(true)
					arrow.Style(s.Dynamic(func() s.Attr {
						tok := *tokens.Get()
						bg := s.Transparent
						if !blocked && arrowHovered.Get() {
							bg = tok.Surface.Hover
						}
						return s.Of(
							s.Size(20, 20),
							s.NoShrink(true),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Radius(tok.Radius.Small),
							s.Background(bg),
						)
					}))
					hasKids := ui.NewMemo(func() bool {
						nd, _, _, _ := readNode()
						return nd.HasChildren
					})
					arrow.Children(func() {
						ui.Show(hasKids, func() {
							if !blocked {
								arrow.OnHover(func(in bool) { arrowHovered.Set(in) })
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
				})

				ui.DynamicOn(func() int {
					if showCheck.Get() {
						return 1
					}
					if branchCheckboxMemo.Get() {
						return 2
					}
					return 0
				}, func(kind int) {
					switch kind {
					case 1:
						cb := checkbox.CheckboxState(checkSig, checkbox.Options{
							LabelFunc:        func() string { nd, _, _, _ := readNode(); return nd.Label },
							HideLabel:        true,
							ReduceMotionFunc: reduced.Get,
							DisabledFunc:     func() bool { return blocked },
							ColorFunc:        func() s.Color { return tokens.Get().Selection.Mark },
						})
						cb.Style(s.Width(20), s.Height(s.Px(selectRowMinHeight))).TabStop(false)
						if !blocked {
							cbGuard := attachOptionPressGuard(cb, probe, nil, nil)
							cb.OnClick(func() {
								if !cbGuard.AllowClick() || (available != nil && !available()) {
									checkSig.Set(ui.Untrack(readCheck))
									return
								}
								nodes := ui.Untrack(readRaw)
								info := pickercore.LookupLiveTreeNode(nodes, nodeID, inspectTreeSelectNode)
								if !info.Found || info.Blocked {
									checkSig.Set(ui.Untrack(readCheck))
									return
								}
								focusRow(nodeID)
								confirmID(nodeID)
								checkSig.Set(ui.Untrack(readCheck))
							})
						}
					case 2:
						ui.Box().Style(s.Size(20, 20), s.NoShrink(true)).AccessHidden(true)
					}
				})
			},
			func() {
				hasFolded := ui.NewMemo(func() bool { return readFoldedCount() > 0 })
				ui.Show(hasFolded, func() {
					badge := ui.Row().AccessHidden(true)
					badge.Style(s.Dynamic(func() s.Attr {
						tok := *tokens.Get()
						base := s.Of(
							s.Height(18),
							s.MinWidth(18),
							s.Padding(0, 6),
							s.Gap(4),
							s.Radius(theme.RadiusPill),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.NoShrink(true),
							s.Background(tok.Selection.Surface),
						)
						if tok.Traits.StrongBorders {
							return s.Of(base, s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Selection.Border))
						}
						return base
					}))
					badge.Children(func() {
						ui.Box().Style(s.Dynamic(func() s.Attr {
							tok := *tokens.Get()
							col := tok.Selection.Mark
							if blocked {
								col = tok.Disabled.Icon
							}
							return s.Of(s.Size(4, 4), s.Radius(theme.RadiusPill), s.Background(col), s.NoShrink(true))
						})).AccessHidden(true)
						ui.Text(func() string {
							return strconv.Itoa(readFoldedCount())
						}).Style(s.Dynamic(func() s.Attr {
							tok := *tokens.Get()
							col := tok.Text.Secondary
							if blocked {
								col = tok.Disabled.Text
							}
							return s.Of(
								s.FontSize(tok.Typography.Micro),
								s.FontWeight(s.Semibold),
								s.FontFeatures("tnum"),
								s.TextColor(col),
								s.SingleLine(true),
							)
						})).AccessHidden(true)
					})
				})
			},
		)

		row.Description(func() string {
			nd, _, _, _ := readNode()
			desc := nd.Description
			if fc := readFoldedCount(); fc > 0 {
				badgeText := treeMultiCollapsedCountText(c, fc)
				if desc != "" {
					return desc + " · " + badgeText
				}
				return badgeText
			}
			return desc
		})

		row.Checked(func() bool { return readCheck() == ui.CheckOn }).
			AccessMixed(func() bool { return readCheck() == ui.CheckMixed })

		row.Style(s.Dynamic(func() s.Attr {
			nd, _, _, _ := readNode()
			return s.Of(
				s.Padding(0, 12),
				s.PaddingStart(pickercore.TreeRowIndent(nd.Depth, 12, treeIndent, treeMaxIndent)),
			)
		}))

		if !blocked {
			row.OnClick(func() {
				if !rowGuard.AllowClick() || (available != nil && !available()) {
					return
				}
				nodes := ui.Untrack(readRaw)
				info := pickercore.LookupLiveTreeNode(nodes, nodeID, inspectTreeSelectNode)
				if !info.Found || info.Blocked {
					return
				}
				confirmID(nodeID)
			})
		}
	})
}
