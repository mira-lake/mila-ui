package picker

import (
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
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
	// Cascade toggles and summarizes all enabled selectable leaves under a branch without storing branch IDs.
	Cascade bool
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
	snapMemo, readRaw := newTreeSnapshotMemo(readers.SplitList[TreeSelectNode](nodes))
	ro := resolveSelectOpts(treeSelectOptsToSelect(o.TreeSelectOptions))
	return mountTreeSelect(nil, selected, state, snapMemo, readRaw, &ro, o.Cascade, selected != nil)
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

type treeMultiTagNav struct {
	region   ui.Element
	onTabOut func(backward bool) bool
}

func mountTreeMultiPopupBody(
	c *ui.Context,
	selected *ui.Signal[[]string],
	source *ui.Memo[*treeSnapshot],
	popupSnapMemo *ui.Memo[*treePopupSnap],
	ro *resolvedSelectOpts,
	tokens ui.Reader[*theme.Tokens],
	dis *pickerDisabled,
	roomMemo *ui.Memo[float32],
	tagNav *treeMultiTagNav,
	available func() bool,
	onRemoved func(byKey bool),
	treeBody func(setMultiple func([]string), height func() float32),
) {
	const regionGap float32 = 6

	type budgetSnap struct {
		room         float32
		minTagHeight float32
		maxTagHeight float32
		fitsBoth     bool
	}
	col := ui.Column()
	width := ui.NewMemo(func() float32 { return col.Size().Get().Width })
	budgetMemo := ui.NewMemo(func() budgetSnap {
		_ = width.Get()
		_ = tokens.Get()
		_ = source.Get()
		_ = ro.readMissing()
		ids := selected.Get()
		room := roomMemo.Get()
		// An empty selection shows its count in one chip row.
		maxTagH, fitsBoth := pickercore.TreeMultiPopupBudget(
			max(1, len(ids)), room, selectRowMinHeight, treeMultiChipHeight, treeMultiTagGap, treeMultiTagPad, regionGap, theme.BorderWidthBase,
		)
		return budgetSnap{
			room:         room,
			minTagHeight: pickercore.TreeMultiTagHeight(1, treeMultiChipHeight, treeMultiTagGap, treeMultiTagPad),
			maxTagHeight: maxTagH,
			fitsBoth:     fitsBoth,
		}
	})

	col.Style(s.Dynamic(func() s.Attr {
		b := budgetMemo.Get()
		base := s.Of(s.Width(s.Fill), s.MinWidth(0), s.Gap(regionGap))
		if b.fitsBoth {
			return s.Of(base, s.MaxHeight(b.room))
		}
		return base
	}))

	col.Children(func() {
		tags := ui.ScrollView().Style(
			s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true),
			s.MinHeight(func() float32 { return budgetMemo.Get().minTagHeight }),
			s.MaxHeight(func() float32 { return budgetMemo.Get().maxTagHeight }),
		)
		if tagNav != nil {
			tagNav.region = tags
			ui.OnCleanup(func() {
				if tagNav.region == tags {
					tagNav.region = ui.Element{}
				}
			})
		}
		setMultiple := func(ids []string) {
			// Keep the actual wrapped height across local edits. External selection,
			// source or room changes invalidate the override and measure afresh.
			b := budgetMemo.Peek()
			h := tags.LayoutBounds().H
			selected.Set(ids)
			// Layout may still describe the larger viewport before a resize.
			if h >= b.minTagHeight && h <= b.maxTagHeight {
				b.minTagHeight, b.maxTagHeight = h, h
				budgetMemo.Set(b)
			}
		}
		tags.Children(func() {
			mountTreeMultiTags(c, selected, popupSnapMemo, ro, tokens, dis, tagNav, setMultiple, available, onRemoved)
		})
		divider.Divider(divider.Options{Hairline: true, Decorative: true})

		treeScroll := ui.ScrollView()
		treeScroll.Style(s.Dynamic(func() s.Attr {
			b := budgetMemo.Get()
			base := s.Of(s.Width(s.Fill), s.MinWidth(0))
			if b.fitsBoth {
				return s.Of(base, s.MinHeight(0), s.Shrink(1))
			}
			return s.Of(base, s.MaxHeight(selectRowMinHeight), s.NoShrink(true))
		}))
		treeScroll.Children(func() {
			treeBody(setMultiple, func() float32 {
				b := budgetMemo.Get()
				if !b.fitsBoth {
					return selectRowMinHeight
				}
				tagHeight := min(b.maxTagHeight, max(b.minTagHeight, tags.Size().Get().Height))
				return b.room - tagHeight - 2*regionGap - theme.BorderWidthBase
			})
		})
	})
}

func mountTreeMultiTags(
	c *ui.Context,
	selected *ui.Signal[[]string],
	popupSnapMemo *ui.Memo[*treePopupSnap],
	ro *resolvedSelectOpts,
	tokens ui.Reader[*theme.Tokens],
	dis *pickerDisabled,
	tagNav *treeMultiTagNav,
	setMultiple func([]string),
	available func() bool,
	onRemoved func(byKey bool),
) {
	idsMemo := ui.NewMemoFunc(func() []string {
		return slices.Clone(selected.Get())
	}, slices.Equal)

	if tagNav != nil && onRemoved != nil {
		readers.WatchFunc(idsMemo.Get, func(_, _ []string) {
			if !tagNav.region.Valid() || !ui.Untrack(tagNav.region.FocusWithin) {
				return
			}
			c.Post(func() {
				if !c.FocusInOverlay() && !ui.Untrack(c.Root().FocusWithin) {
					onRemoved(true)
				}
			})
		}, slices.Equal)
	}

	ui.Show(func() bool { return len(idsMemo.Get()) == 0 }, func() {
		ui.Row().Style(s.Height(treeMultiChipHeight+2*treeMultiTagPad), s.Padding(0, 12), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return treeMultiCountText(c, 0) }).
				Style(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), paintutil.MutedText(tokens))
		})
	}, func() {
		lastKey := false
		tagRow := ui.Row().
			Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(treeMultiTagGap), s.Padding(treeMultiTagPad), s.Align(s.Center))
		mount.ObserveInput(tagRow, func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputPointerDown:
				lastKey = false
			case ui.InputKeyDown:
				lastKey = true
			}
		})
		tagRow.Children(func() {
			mount.ForStrings(idsMemo.Get, func(tagID string) {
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
					CloseLabel: func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectRemove", map[string]any{"label": readLabel()})
					},
					OnClose: func() {
						if available != nil && !available() {
							return
						}
						if updated, removed := pickercore.RemoveID(selected.Peek(), tagID); removed {
							byKey := lastKey
							setMultiple(updated)
							if onRemoved != nil {
								onRemoved(byKey)
							}
							ro.notifyChange()
						}
					},
				}).Disabled(func() bool {
					return dis.Get() || ro.hasStatus()
				})
				chip.Style(s.Height(treeMultiChipHeight)).Tooltip(readLabel)
				if tagNav != nil && tagNav.onTabOut != nil {
					chip.OnKey(func(k ui.KeyEvent) bool {
						if k.Key != ui.KeyTab {
							return false
						}
						ids := selected.Peek()
						if len(ids) == 0 {
							return false
						}
						if k.Mods == ui.Shift && ids[0] == tagID {
							return tagNav.onTabOut(true)
						}
						if k.Mods == 0 && ids[len(ids)-1] == tagID {
							return tagNav.onTabOut(false)
						}
						return false
					})
				}
				styleSelectChip(chip, tokens)
			})
		})
	})
}

func treeMultiCountText(c *ui.Context, count int) string {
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
	countsMemo ui.Reader[[]pickercore.TreeCounts],
	branchCheckboxMemo *ui.Memo[bool],
	reduced ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
	dis *pickerDisabled,
	dirReader ui.Reader[ui.Direction],
	rowEls map[string]ui.Element,
	activeIDSig *ui.Signal[string],
	keyHighlightSig *ui.Signal[bool],
	available func() bool,
	confirmID func(string),
	toggleExpand func(id string, keepFocus bool),
) {
	readNode := func() (pickercore.IndexedTreeNode, *ui.SVG, pickercore.TreeCounts, bool) {
		sn := popupSnapMemo.Get()
		nd, glyph, i := sn.node(nodeID)
		var cnt pickercore.TreeCounts
		if counts := countsMemo.Get(); i >= 0 && i < len(counts) {
			cnt = counts[i]
		}
		return nd, glyph, cnt, sn != nil && sn.reserveIcon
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

		hoveredSig := bindTreeRow(row, nodeID, blocked, state, popupSnapMemo, rowEls, activeIDSig)
		readCheck := func() ui.CheckState {
			nd, _, cnt, _ := readNode()
			return treeCheckStateToUI(cnt.EffectiveState(nd.Blocked))
		}
		checkSig := ui.NewSignal(readers.UntrackValue(readCheck)).OwnedWrite()
		readers.WatchInt(func() int {
			return int(readCheck())
		}, func(next, _ int) {
			v := ui.CheckState(next)
			if checkSig.Peek() != v {
				checkSig.Set(v)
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

		allowClick := styleSelectOptionRow(
			row,
			readChoice,
			readers.False,
			false,
			false,
			readHighlighted,
			func() bool {
				_, _, _, res := readNode()
				return res
			},
			func() searchmatch.Query { return searchmatch.Query{} },
			optionVisuals{Reader: tokens},
			func() {
				showCheck := ui.NewMemo(func() bool {
					nd, _, cnt, _ := readNode()
					return cnt.Total > 0 || nd.Blocked
				})
				ui.Show(func() bool {
					nd, _, _, _ := readNode()
					return nd.HasChildren || branchCheckboxMemo.Get() || !showCheck.Get()
				}, func() {
					arrow := ui.Box().AccessHidden(true).Style(
						s.Size(20, 20),
						s.NoShrink(true),
						s.Align(s.Center),
						s.Justify(s.Center),
					)
					arrow.Children(func() {
						ui.Show(func() bool {
							nd, _, _, _ := readNode()
							return nd.HasChildren
						}, func() {
							arrowHovered := ui.NewSignal(false).OwnedWrite()
							hit := ui.Box().AccessHidden(true).Style(
								s.Size(s.Fill),
								s.Align(s.Center),
								s.Justify(s.Center),
								s.Radius(func() float32 { return tokens.Get().Radius.Small }),
								s.Background(func() s.Color {
									if !blocked && arrowHovered.Get() {
										return tokens.Get().Surface.Hover
									}
									return s.Transparent
								}),
							)
							if !blocked {
								hit.OnHover(func(in bool) { arrowHovered.Set(in) })
								bindPickerClick(hit, dis, false, nil, func() {
									toggleExpand(nodeID, true)
								})
							}
							hit.Children(func() {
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
						var cb ui.Element
						theme.WithReducedMotion(reduced, func() {
							cb = checkbox.TriState(checkSig, checkbox.Options{
								Label:     func() string { nd, _, _, _ := readNode(); return nd.Label },
								HideLabel: true,
								Color:     func() s.Color { return tokens.Get().Selection.Mark },
							}).Disabled(blocked)
							cb.Style(s.Width(20), s.Height(s.Px(selectRowMinHeight))).TabStop(false)
						}).Style(s.NoShrink(true))
						if !blocked {
							bindPickerClick(cb, dis, false, func() bool {
								if dis.syncNow() || (available != nil && !available()) {
									if cb.Valid() && row.Valid() {
										checkSig.Set(readers.UntrackValue(readCheck))
									}
									return false
								}
								return true
							}, func() {
								confirmID(nodeID)
								if cb.Valid() && row.Valid() {
									checkSig.Set(readers.UntrackValue(readCheck))
								}
							})
						}
					case 2:
						ui.Box().Style(s.Size(20, 20), s.NoShrink(true)).AccessHidden(true)
					}
				})
			},
			func() {
				ui.Show(func() bool { return readFoldedCount() > 0 }, func() {
					badge := ui.Row().AccessHidden(true)
					badge.Style(
						s.Height(18),
						s.MinWidth(18),
						s.Padding(0, 6),
						s.Gap(4),
						s.Radius(theme.RadiusPill),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.NoShrink(true),
						s.Background(func() s.Color { return tokens.Get().Selection.Surface }),
						s.BorderWidth(func() float32 {
							if tokens.Get().Selection.Outline.A > 0 {
								return theme.BorderWidthBase
							}
							return 0
						}),
						s.BorderColor(func() s.Color {
							return tokens.Get().Selection.Outline
						}),
					)
					badge.Children(func() {
						ui.Box().Style(
							s.Size(4, 4),
							s.Radius(theme.RadiusPill),
							s.Background(func() s.Color {
								tok := tokens.Get()
								if blocked {
									return tok.Disabled.Icon
								}
								return tok.Selection.Mark
							}),
							s.NoShrink(true),
						).AccessHidden(true)
						ui.Text(func() string {
							return strconv.Itoa(readFoldedCount())
						}).Style(
							paintutil.MicroSize(tokens),
							s.FontWeight(s.Semibold),
							s.FontFeatures("tnum"),
							s.TextColor(func() s.Color {
								tok := tokens.Get()
								if blocked {
									return tok.Disabled.Text
								}
								return tok.Text.Secondary
							}),
							s.SingleLine(true),
						).AccessHidden(true)
					})
				})
			},
		)

		row.Description(func() string {
			nd, _, _, _ := readNode()
			desc := nd.Description
			if fc := readFoldedCount(); fc > 0 {
				badgeText := treeMultiCountText(c, fc)
				if desc != "" {
					return desc + " · " + badgeText
				}
				return badgeText
			}
			return desc
		})

		row.Checked(func() bool { return readCheck() == ui.CheckOn }).
			AccessMixed(func() bool { return readCheck() == ui.CheckMixed })

		row.Style(
			s.Padding(0, 12),
			s.PaddingStart(func() float32 {
				nd, _, _, _ := readNode()
				return pickercore.TreeRowIndent(nd.Depth, 12, treeIndent, treeMaxIndent)
			}),
		)

		if !blocked {
			row.OnClick(func() {
				if allowClick() {
					confirmID(nodeID)
				}
			})
		}
	})
}
