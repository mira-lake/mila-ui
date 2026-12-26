package filter

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/filtercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	// cascadeSubmenuInset bridges the parent popover's inner padding and border.
	cascadeSubmenuInset = filterPopoverPad + theme.BorderWidthBase
	// cascadeSubmenuLeadGap separates the child popover from the parent card.
	cascadeSubmenuLeadGap = cascadeSubmenuInset + theme.SpaceMicro
)

var cascadeEnterTransition = &ui.Transition{
	Animation: ui.Animation{Duration: theme.DurationFast, Ease: ui.EaseOut},
	Opacity:   true,
	Pose:      true,
	Flip:      true,
}

type cascadeFieldRow struct {
	row   filtercore.Row
	hint  string
	icon  *ui.SVG
	valid bool
}

type cascadeFieldsSnap struct {
	ids      []string
	coreRows []filtercore.Row
	rows     []cascadeFieldRow
	byID     map[string]cascadeFieldRow
}

func cascadeFieldsSnapEqual(a, b *cascadeFieldsSnap) bool {
	if a == nil || b == nil {
		return a == b
	}
	return slices.Equal(a.rows, b.rows)
}

type cascadeOptRow struct {
	row   filtercore.Row
	icon  *ui.SVG
	valid bool
}

type cascadeSubSnap struct {
	fieldLabel string
	ids        []string
	coreRows   []filtercore.Row
	rows       []cascadeOptRow
	byID       map[string]cascadeOptRow
}

func cascadeSubSnapEqual(a, b *cascadeSubSnap) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.fieldLabel == b.fieldLabel && slices.Equal(a.rows, b.rows)
}

// mountCascadingPopup delegates hover, pointer ownership, menu dismissal, and
// submenu keyboard navigation to native MenuBase while keeping fields and
// values reactively synchronized with live host sources.
func mountCascadingPopup(env *filterEnv, m *ui.MenuParts) {
	c := env.c
	winSize := c.Size()

	stylePanel := func(panel ui.Element, width float32, submenu bool) {
		surface.StylePopover(panel).
			FocusRing(false).
			Disabled(func() bool { return env.isDisabled() })
		panel.Style(s.Dynamic(func() s.Attr {
			tok := env.tokens.Get()
			sz := winSize.Get()
			attrs := []s.Attr{
				s.Width(width),
				s.MaxHeight(min(float32(320), max(0, sz.Height*.55))),
				s.Padding(filterPopoverPad),
				s.Gap(2),
				s.Radius(tok.Radius.Panel),
				s.Overflow(s.Scroll),
			}
			if submenu {
				attrs = append(attrs, s.Pose(s.Transform{Y: -cascadeSubmenuInset}))
			}
			if !env.reduced.Get() {
				attrs = append(attrs,
					ui.Animate(cascadeEnterTransition),
					s.Enter(s.Opacity(0), s.Scale(0.98)),
				)
			}
			return s.Of(attrs...)
		}))
	}

	readers.WatchBool(env.readNarrow, func(narrow, _ bool) {
		parentAlign := s.End
		if narrow {
			parentAlign = s.Start
		}
		parentPlace := ui.Placement{
			Side:       ui.SideBottom,
			Align:      parentAlign,
			Offset:     4,
			EdgeMargin: 12,
		}

		m.Popup(func(panel ui.Element) {
			stylePanel(panel, 248, false)
			panel.Label(func() string { return env.label(env.labels.Add, "filterAddCondition") })
			panel.Direction(directionForRTL(env.rtl.Peek()))
			ui.Watch(env.rtl.Get, func(rtl, _ bool) {
				if panel.Valid() {
					panel.Direction(directionForRTL(rtl))
				}
			})

			facetMenuHeader(env.tokens, func() string { return env.label(env.labels.Add, "filterAddCondition") })

			panelAlive := true
			fieldEls := make(map[string]ui.Element)
			var (
				activeSub       *ui.MenuParts
				parentScratch   filtercore.Scratch
				focusedBranchID string
			)
			panel.OnFocus(func(in bool) {
				if in {
					focusedBranchID = ""
				}
			})
			parentKBGuard := attachCascadeKBRevealGuard(panel)

			var fieldsSnap *cascadeFieldsSnap
			fieldsVer := readers.VersionMemo(func() bool {
				_ = env.dataVer.Get()
				dis := env.isDisabled()
				loc := env.locale()
				unavailableText := localizedIssue(loc, filtercore.IssueUnavailableValue)
				fc := fieldCatalog(env.fieldsSnap)
				cc := conditionCatalog(env.condsSnap)
				projected := filtercore.ProjectFieldRows(&fc, &cc, dis, unavailableText, &parentScratch)
				snap := &cascadeFieldsSnap{
					ids:      make([]string, len(projected)),
					coreRows: make([]filtercore.Row, len(projected)),
					rows:     make([]cascadeFieldRow, len(projected)),
					byID:     make(map[string]cascadeFieldRow, len(projected)),
				}
				for i, r := range projected {
					var icon *ui.SVG
					if r.SourceIndex >= 0 && r.SourceIndex < len(env.fieldsSnap) {
						icon = env.fieldsSnap[r.SourceIndex].Icon
					}
					item := cascadeFieldRow{
						row:   r,
						hint:  rowHintText(loc, r),
						icon:  icon,
						valid: true,
					}
					snap.ids[i] = r.ID
					snap.coreRows[i] = r
					snap.rows[i] = item
					snap.byID[r.ID] = item
				}
				if cascadeFieldsSnapEqual(fieldsSnap, snap) {
					return false
				}
				fieldsSnap = snap
				return true
			})
			readFieldsSnap := func() *cascadeFieldsSnap {
				_ = fieldsVer.Get()
				return fieldsSnap
			}
			peekFieldsSnap := func() *cascadeFieldsSnap {
				_ = fieldsVer.Peek()
				return fieldsSnap
			}

			var curFieldIDs []string
			fieldIDsVer := readers.VersionMemo(func() bool {
				next := readFieldsSnap().ids
				if slices.Equal(curFieldIDs, next) {
					return false
				}
				curFieldIDs = next
				return true
			})
			fieldIDs := func() []string {
				_ = fieldIDsVer.Get()
				return curFieldIDs
			}

			focusNearestField := func(preferredIdx int) {
				if !panelAlive || !panel.Valid() || !env.alive || !env.openSig.Peek() {
					return
				}
				snap := peekFieldsSnap()
				if targetIdx := filtercore.NearestEnabled(snap.coreRows, preferredIdx); targetIdx >= 0 {
					targetID := snap.ids[targetIdx]
					if el, ok := fieldEls[targetID]; ok && el.Valid() {
						el.Focus(ui.FocusOptions{FocusVisible: true})
						return
					}
				}
				panel.Focus()
			}

			ui.For(fieldIDs, func(fieldID string) string {
				return "field:" + fieldID
			}, func(fieldID string) {
				var curFieldRow cascadeFieldRow
				var hasFieldRow bool
				fieldRowVer := readers.VersionMemo(func() bool {
					next, ok := readFieldsSnap().byID[fieldID]
					if !ok {
						next = cascadeFieldRow{row: filtercore.Row{ID: fieldID, Label: fieldID, Disabled: true}}
					}
					if hasFieldRow && next == curFieldRow {
						return false
					}
					curFieldRow = next
					hasFieldRow = true
					return true
				})
				readFieldRow := func() cascadeFieldRow {
					_ = fieldRowVer.Get()
					return curFieldRow
				}
				peekFieldRow := func() cascadeFieldRow {
					_ = fieldRowVer.Peek()
					return curFieldRow
				}

				var (
					lastFieldIdx  = peekFieldRow().row.SourceIndex
					restoreOptID  string
					hasRestoreOpt bool
				)

				// Registered before Submenu so LIFO cleanup runs AFTER both the
				// submenu popup and trigger node are removed, restoring keyboard
				// focus ONLY when this removed branch actually held focus.
				ui.OnCleanup(func() {
					if cur, ok := fieldEls[fieldID]; ok && !cur.Valid() {
						delete(fieldEls, fieldID)
					}
					if !panelAlive || !panel.Valid() || !env.alive || !env.openSig.Peek() {
						return
					}
					if focusedBranchID != fieldID {
						return
					}
					focusedBranchID = ""
					focusNearestField(lastFieldIdx)
				})

				sub := m.Submenu()
				parentKBGuard.watchItem(sub.Trigger)
				fieldEls[fieldID] = sub.Trigger
				ui.OnCleanup(func() {
					if cur, ok := fieldEls[fieldID]; ok && cur == sub.Trigger {
						delete(fieldEls, fieldID)
					}
				})

				sub.Trigger.OnFocus(func(in bool) {
					if in {
						focusedBranchID = fieldID
					}
				})

				itemDisabledMemo := ui.NewMemo(func() bool {
					r := readFieldRow()
					if r.valid {
						lastFieldIdx = r.row.SourceIndex
					}
					return !r.valid || r.row.Disabled
				})

				sub.Trigger.
					Disabled(itemDisabledMemo.Get).
					Label(func() string { return readFieldRow().row.Label }).
					Description(fieldID).
					Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.Height(filterRowHeight),
						s.NoShrink(true),
						s.Padding(0, 8),
						s.Gap(8),
						s.Align(s.Center),
					)

				styleFilterRow(sub.Trigger, env.tokens, readers.False, nil, itemDisabledMemo.Get, true)

				sub.Trigger.Children(func() {
					var (
						initRow    bool
						curLabel   string
						curHint    string
						curIcon    *ui.SVG
						curDis     bool
						rowContent uint64
					)
					mount.KeyedUint64(func() uint64 {
						r := readFieldRow()
						l, h, ic, d := r.row.Label, r.hint, r.icon, !r.valid || r.row.Disabled
						if !initRow || l != curLabel || h != curHint || ic != curIcon || d != curDis {
							initRow = true
							curLabel, curHint, curIcon, curDis = l, h, ic, d
							rowContent++
						}
						return rowContent
					}, func(_ uint64) {
						facetRowChildren(env.tokens, env.rtl, curLabel, curHint, curIcon, true, false, curDis)
					})
				})

				readers.WatchBool(env.rtl.Get, func(rtl, _ bool) {
					subSide := ui.SideRight
					if rtl {
						subSide = ui.SideLeft
					}
					subPlace := ui.Placement{
						Side:       subSide,
						Align:      s.Start,
						Offset:     cascadeSubmenuLeadGap,
						EdgeMargin: 12,
					}

					sub.Popup(func(child ui.Element) {
						if activeSub != nil && activeSub != sub {
							activeSub.Close()
						}
						activeSub = sub

						stylePanel(child, 220, true)
						child.Direction(directionForRTL(rtl))
						child.Label(func() string { return readFieldRow().row.Label })
						child.OnFocus(func(in bool) {
							if in {
								focusedBranchID = fieldID
							}
						})

						subAlive := true
						optEls := make(map[string]ui.Element)
						subKBGuard := attachCascadeKBRevealGuard(child)
						var (
							subScratch       filtercore.Scratch
							lastFocusedOptID string
							hasFocusedOpt    bool
							subSnap          *cascadeSubSnap
						)

						subVer := readers.VersionMemo(func() bool {
							_ = env.dataVer.Get()
							dis := env.isDisabled()
							loc := env.locale()
							fc := fieldCatalog(env.fieldsSnap)
							cc := conditionCatalog(env.condsSnap)
							fi := filtercore.FindFieldIndex(&fc, fieldID)
							var snap *cascadeSubSnap
							if fi < 0 {
								snap = &cascadeSubSnap{fieldLabel: fieldID}
							} else {
								f := &env.fieldsSnap[fi]
								hintInfo := filtercore.ComputeFieldHint(&fc, fi, &cc, localizedIssue(loc, filtercore.IssueUnavailableValue), &subScratch)
								parentDis := dis || hintInfo.Disabled || !env.canChange()
								projected := filtercore.ProjectValueRows(&fc, fi, &cc, parentDis, &subScratch)
								snap = &cascadeSubSnap{
									fieldLabel: f.Label,
									ids:        make([]string, len(projected)),
									coreRows:   make([]filtercore.Row, len(projected)),
									rows:       make([]cascadeOptRow, len(projected)),
									byID:       make(map[string]cascadeOptRow, len(projected)),
								}
								for i, r := range projected {
									var icon *ui.SVG
									if r.SourceIndex >= 0 && r.SourceIndex < len(f.Options) {
										icon = f.Options[r.SourceIndex].Icon
									}
									item := cascadeOptRow{
										row:   r,
										icon:  icon,
										valid: true,
									}
									snap.ids[i] = r.ID
									snap.coreRows[i] = r
									snap.rows[i] = item
									snap.byID[r.ID] = item
								}
							}
							if cascadeSubSnapEqual(subSnap, snap) {
								return false
							}
							subSnap = snap
							return true
						})
						readSubSnap := func() *cascadeSubSnap {
							_ = subVer.Get()
							return subSnap
						}
						peekSubSnap := func() *cascadeSubSnap {
							_ = subVer.Peek()
							return subSnap
						}

						var curOptionIDs []string
						optionIDsVer := readers.VersionMemo(func() bool {
							next := readSubSnap().ids
							if slices.Equal(curOptionIDs, next) {
								return false
							}
							curOptionIDs = next
							return true
						})
						optionIDs := func() []string {
							_ = optionIDsVer.Get()
							return curOptionIDs
						}

						recoverSubmenuFocus := func(preferredIdx int) {
							if !subAlive || !child.Valid() || !env.alive || !env.openSig.Peek() {
								return
							}
							snap := peekSubSnap()
							if targetIdx := filtercore.NearestEnabled(snap.coreRows, preferredIdx); targetIdx >= 0 {
								targetID := snap.ids[targetIdx]
								if el, ok := optEls[targetID]; ok && el.Valid() {
									el.Focus(ui.FocusOptions{FocusVisible: true})
									return
								}
								c.Post(func() {
									if !subAlive || !child.Valid() || !env.alive || !env.openSig.Peek() || ui.Untrack(child.FocusWithin) {
										return
									}
									if el, ok := optEls[targetID]; ok && el.Valid() {
										el.Focus(ui.FocusOptions{FocusVisible: true})
									}
								})
								return
							}
							if sub.Trigger.Valid() && !peekFieldRow().row.Disabled {
								sub.Trigger.Focus(ui.FocusOptions{FocusVisible: true})
							} else if panel.Valid() {
								panel.Focus(ui.FocusOptions{FocusVisible: true})
							}
						}

						ui.Show(func() bool { return len(optionIDs()) == 0 }, func() {
							ui.Text(func() string {
								return i18n.TextFor(env.locale(), "filterNoValues", nil)
							}).Style(
								s.Padding(8),
								paintutil.LabelSize(env.tokens),
								paintutil.MutedText(env.tokens),
							)
						})

						ui.For(optionIDs, func(optionID string) string {
							return "choice:" + fieldID + ":" + optionID
						}, func(optionID string) {
							var curOptRow cascadeOptRow
							var hasOptRow bool
							optRowVer := readers.VersionMemo(func() bool {
								next, ok := readSubSnap().byID[optionID]
								if !ok {
									next = cascadeOptRow{row: filtercore.Row{ID: optionID, Disabled: true}}
								}
								if hasOptRow && next == curOptRow {
									return false
								}
								curOptRow = next
								hasOptRow = true
								return true
							})
							readOptRow := func() cascadeOptRow {
								_ = optRowVer.Get()
								return curOptRow
							}
							peekOptRow := func() cascadeOptRow {
								_ = optRowVer.Peek()
								return curOptRow
							}

							optDisabled := ui.NewMemo(func() bool {
								r := readOptRow()
								return !r.valid || r.row.Disabled
							})
							optSelected := ui.NewMemo(func() bool {
								r := readOptRow()
								return r.valid && r.row.Selected
							})

							var (
								leafFocused bool
								lastOptIdx  = peekOptRow().row.SourceIndex
							)

							leaf := sub.Item().
								Role(ui.RoleMenuItemRadio).
								Checked(optSelected.Get).
								Disabled(optDisabled.Get).
								Label(func() string {
									r := readOptRow()
									if r.valid {
										lastOptIdx = r.row.SourceIndex
									}
									return r.row.Label
								}).
								Description(optionID).
								Style(
									s.Width(s.Fill),
									s.MinWidth(0),
									s.Height(filterRowHeight),
									s.NoShrink(true),
									s.Padding(0, 8),
									s.Gap(8),
									s.Align(s.Center),
								)

							optEls[optionID] = leaf
							subKBGuard.watchItem(leaf)
							leaf.OnFocus(func(in bool) {
								leafFocused = in
								if in {
									focusedBranchID = fieldID
									lastFocusedOptID = optionID
									hasFocusedOpt = true
								}
							})

							ui.Watch(optDisabled.Get, func(dis, prev bool) {
								if dis && !prev && subAlive && (leafFocused || (hasFocusedOpt && lastFocusedOptID == optionID && !ui.Untrack(child.FocusWithin))) {
									leafFocused = false
									recoverSubmenuFocus(lastOptIdx)
								}
							})

							ui.OnCleanup(func() {
								if cur, ok := optEls[optionID]; ok && cur == leaf {
									delete(optEls, optionID)
								}
								if leafFocused && subAlive {
									leafFocused = false
									recoverSubmenuFocus(lastOptIdx)
								}
							})

							styleFilterRow(leaf, env.tokens, optSelected.Get, nil, optDisabled.Get, true)

							leaf.Children(func() {
								var (
									initLeaf  bool
									curLabel  string
									curHint   string
									curIcon   *ui.SVG
									curSel    bool
									curDis    bool
									leafState uint64
								)
								mount.KeyedUint64(func() uint64 {
									r := readOptRow()
									l, h, ic, sel, dis := r.row.Label, r.row.Hint, r.icon, r.valid && r.row.Selected, !r.valid || r.row.Disabled
									if !initLeaf || l != curLabel || h != curHint || ic != curIcon || sel != curSel || dis != curDis {
										initLeaf = true
										curLabel, curHint, curIcon, curSel, curDis = l, h, ic, sel, dis
										leafState++
									}
									return leafState
								}, func(_ uint64) {
									facetRowChildren(env.tokens, env.rtl, curLabel, curHint, curIcon, false, curSel, curDis)
								})
							})

							leafBlocked := mount.GuardTargetRelease(leaf, func() func() bool { return env.captureConditions() })
							leaf.OnClick(func() {
								if leafBlocked() || !env.menuConditionsMatch() || !env.addSlot.Peek().Valid() || env.isDisabledNow() || ui.Untrack(env.readHidden) || !env.canChange() {
									return
								}
								env.chooseValueByID(fieldID, optionID, env.menuOpenStamp)
							})
						})

						if hasRestoreOpt {
							targetID := restoreOptID
							hasRestoreOpt = false
							if el, ok := optEls[targetID]; ok && el.Valid() {
								el.Focus(ui.FocusOptions{FocusVisible: true})
							} else {
								recoverSubmenuFocus(0)
							}
						}

						// Registered AFTER ui.For(optionIDs) so LIFO cleanup runs FIRST
						// when the submenu closes, preserving the focused option across
						// RTL remounts while avoiding stale focus recovery on normal close.
						ui.OnCleanup(func() {
							if env.rtl.Peek() != rtl && child.Valid() && ui.Untrack(child.FocusWithin) && hasFocusedOpt {
								restoreOptID = lastFocusedOptID
								hasRestoreOpt = true
							}
							subAlive = false
							subScratch = filtercore.Scratch{}
							if activeSub == sub {
								activeSub = nil
							}
						})
					}, subPlace)
				})
			})

			// Registered AFTER ui.For(fieldIDs) so LIFO cleanup marks panelAlive=false
			// before individual field branch cleanups run on menu close.
			ui.OnCleanup(func() {
				panelAlive = false
				parentScratch = filtercore.Scratch{}
				activeSub = nil
			})
		}, parentPlace)
	})
}

func directionForRTL(rtl bool) ui.Direction {
	if rtl {
		return ui.RightToLeft
	}
	return ui.LeftToRight
}

// cascadeKBRevealGuard prevents scroll-induced synthetic rehover under a
// stationary pointer from stealing focus after a keyboard navigation step.
type cascadeKBRevealGuard struct {
	panel    ui.Element
	probe    ui.Element
	kbTarget ui.Element
	armed    bool
}

func attachCascadeKBRevealGuard(panel ui.Element) *cascadeKBRevealGuard {
	g := &cascadeKBRevealGuard{panel: panel}
	if !panel.Valid() {
		return g
	}
	panel.Children(func() {
		g.probe = ui.Box().
			Style(s.Position(s.Absolute), s.Width(1), s.Height(1)).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false).
			Draw(func(_ *ui.Painter, _ ui.Rect) {
				g.armed = false
				g.kbTarget = ui.Element{}
			})
	})
	panel.OnPointerMove(func(_, _ float32) {
		g.armed = false
		g.kbTarget = ui.Element{}
	})
	panel.OnKey(func(k ui.KeyEvent) bool {
		g.kbTarget = ui.Element{}
		switch k.Key {
		case ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown:
			g.armed = k.Mods == 0
		default:
			if k.Mods == 0 && ((k.Key >= ui.KeyA && k.Key <= ui.KeyZ) || (k.Key >= ui.Key0 && k.Key <= ui.Key9)) {
				g.armed = true
			} else {
				g.armed = false
			}
		}
		return false
	})
	return g
}

func (g *cascadeKBRevealGuard) watchItem(item ui.Element) {
	if g == nil || !item.Valid() {
		return
	}
	alive := true
	ui.OnCleanup(func() {
		alive = false
		if g.kbTarget == item {
			g.kbTarget = ui.Element{}
		}
	})
	readers.WatchInt(func() int {
		bits := 0
		if item.Focused() {
			bits |= 1
		}
		if item.FocusVisible() {
			bits |= 2
		}
		return bits
	}, func(cur, prev int) {
		if !alive {
			return
		}
		if cur == 3 && g.armed {
			g.kbTarget = item
			g.armed = false
			if g.probe.Valid() {
				g.probe.Repaint()
			}
			return
		}
		if prev == 3 && cur == 0 && g.kbTarget == item {
			g.kbTarget = ui.Element{}
			if item.Valid() && g.panel.Valid() && ui.Untrack(g.panel.FocusWithin) {
				item.Focus(ui.FocusOptions{FocusVisible: true, PreventScroll: true})
			}
		}
	})
}
