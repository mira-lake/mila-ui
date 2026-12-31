package filter

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/filtercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var clickMenuTransition = &ui.Transition{
	Animation:    ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseOut},
	ExitDuration: overlay.ExitDuration,
	ExitEase:     ui.EaseIn,
	Opacity:      true,
	Pose:         true,
	Size:         true,
	Flip:         true,
}

// clickRowKeyPrefix namespaces list keys so an empty option ID ("row:") is
// distinct from the empty string sentinel ("") representing no active row.
const clickRowKeyPrefix = "row:"

func clickRowKeyFor(id string) string {
	return clickRowKeyPrefix + id
}

func clickRowIDFromKey(key string) (string, bool) {
	return strings.CutPrefix(key, clickRowKeyPrefix)
}

type clickSnapshot struct {
	ids                  []string
	byID                 map[string]clickRowItem
	fieldIndex           int
	sourceOptions        []Option
	sourceCond           Condition
	sourceParentDisabled bool
}

type clickRowItem struct {
	data     filtercore.Row
	icon     *ui.SVG
	hint     string
	isValues bool
}

func clickRowRenderEqual(a, b clickRowItem) bool {
	return a.data.ID == b.data.ID &&
		a.data.Label == b.data.Label &&
		a.data.Disabled == b.data.Disabled &&
		a.data.Selected == b.data.Selected &&
		a.icon == b.icon &&
		a.hint == b.hint &&
		a.isValues == b.isValues
}

func packClickPlaceKey(rtl bool, align s.Alignment) uint64 {
	k := uint64(1)
	if rtl {
		k |= 1 << 1
	}
	k |= uint64(align) << 2
	return k
}

func mountClickMenu(env *filterEnv, target menuTarget, available func() bool) {
	anchor := target.anchor
	c := env.c
	winSize := c.Size()

	showMenu := ui.NewMemo(func() bool {
		if env.isAddDisabled() || env.readHidden() {
			return false
		}
		return target.chip() || env.addOpen.Get() && !env.readCascade()
	})

	// Recompute placement only when discrete placement inputs change so pixel
	// resizes that keep the same anchor/alignment never rebuild the popup.
	placeKey := ui.NewMemo(func() uint64 {
		if !showMenu.Get() {
			return 0
		}
		rtl := env.rtl.Get()
		if target.chip() {
			return packClickPlaceKey(rtl, s.Start)
		}
		sz := winSize.Get()
		if env.rootSize != nil {
			_ = env.rootSize.Get()
		}
		align := s.Start
		width := filtercore.ClickMenuWidth(sz.Width)
		aBounds, rBounds := anchor.Bounds(), env.root.Bounds()
		if filtercore.ClickMenuFitsEnd(aBounds.X, aBounds.W, rBounds.X, rBounds.W, width, rtl) {
			align = s.End
		}
		return packClickPlaceKey(rtl, align)
	})

	mount.KeyedUint64(placeKey.Get, func(pk uint64) {
		if pk == 0 {
			return
		}
		rtl := pk&(1<<1) != 0
		align := s.Alignment(pk >> 2)
		place := ui.Placement{
			Side:       ui.SideBottom,
			Align:      align,
			Offset:     4,
			EdgeMargin: 12,
		}

		ui.AttachTo(anchor, place, func(panel ui.Element) {
			panelAlive := true
			if env.clickPanel.Valid() && ui.Untrack(env.clickPanel.FocusWithin) {
				// Re-anchoring an open focused menu: transfer focus to the new
				// list before DynamicOn disposes the previous panel layer.
				env.s.core.FocusList = true
			}
			env.clickPanel = panel
			if rtl {
				panel.Direction(ui.RightToLeft)
			} else {
				panel.Direction(ui.LeftToRight)
			}
			ui.OnCleanup(func() {
				panelAlive = false
				if env.clickPanel == panel {
					env.clickPanel = ui.Element{}
				}
				env.s.core.ReleaseMenuRows()
			})

			surface.StylePopover(panel).
				Role(ui.RoleDialog).
				Label(func() string {
					if target.chip() {
						_ = env.dataVer.Get()
						fc := fieldCatalog(env.fieldsSnap)
						if i := filtercore.FindFieldIndex(&fc, env.s.core.Field); i >= 0 {
							return env.fieldsSnap[i].Label
						}
					}
					return env.label(env.labels.Add, "filterAddCondition")
				}).
				FocusRing(false).
				Disabled(func() bool { return env.isDisabled() })

			panel.Style(s.Dynamic(func() s.Attr {
				tok := env.tokens.Get()
				sz := winSize.Get()
				width := filtercore.ClickMenuWidth(sz.Width)
				attrs := []s.Attr{
					s.Width(width),
					s.Padding(filterPopoverPad),
					s.Gap(2),
					s.Radius(tok.Radius.Panel),
					s.Overflow(s.Clip),
				}
				if !env.reduced.Get() && !env.suppressExitSig.Get() {
					attrs = append(attrs,
						ui.Animate(clickMenuTransition),
						s.Enter(s.Opacity(0), s.Scale(0.97)),
						s.Exit(s.Opacity(0), s.Scale(0.98)),
					)
				}
				return s.Of(attrs...)
			}))

			panel.OnPressOutside(func() {
				if !panelAlive || env.menuOwner() != target {
					return
				}
				restore := target.chip() && !ui.Untrack(c.Root().FocusWithin) && (!c.FocusInOverlay() || env.menuHasFocus())
				env.closeMenu(false, restore)
			})
			panel.OverlayShortcut(0, ui.KeyEscape, func() {
				if !panelAlive || c.FocusTakesText() || c.ShortcutRepeated() {
					return
				}
				env.escape.Take()
				env.closeMenu(false, true)
			})

			// Field and value rows can share a point. Only a continuation
			// of the native click sequence that opened the values is unsafe.
			var fieldClick bool
			mount.ObserveInput(panel, func(ev ui.InputEvent) {
				if ev.Kind == ui.InputKeyDown || ev.Kind == ui.InputPointerDown && ev.Clicks <= 1 {
					fieldClick = false
				}
			})

			// Track active stage + field + projected rows reactively.
			ui.DynamicOn(func() uint64 {
				_ = env.menuVer.Get()
				return env.s.core.Stage
			}, func(_ uint64) {
				stageAlive := true
				env.stageGen++
				stageSess := env.menuSessionGen
				stageID := env.stageGen
				ui.OnCleanup(func() { stageAlive = false })

				stageField := env.s.core.Field

				// Header or Back button for current stage.
				if stageField == "" {
					facetMenuHeader(env.tokens, func() string { return env.label(env.labels.Add, "filterAddCondition") })
				} else if !target.chip() {
					readStageField := func() (Field, bool) {
						_ = env.dataVer.Get()
						fc := fieldCatalog(env.fieldsSnap)
						idx := filtercore.FindFieldIndex(&fc, stageField)
						if idx < 0 {
							return Field{}, false
						}
						return env.fieldsSnap[idx], true
					}
					// If the active field disappears while viewing its options,
					// return to the field list cleanly without emitting. Guard
					// against stale Posts after a reopened session or restored field.
					ui.Watch(func() bool {
						_, ok := readStageField()
						return ok
					}, func(exists, _ bool) {
						if !stageAlive || exists || env.s.core.Field != stageField {
							return
						}
						c.Post(func() {
							if !env.alive || !stageAlive || !ui.Untrack(env.menuOpen) ||
								env.menuSessionGen != stageSess || env.stageGen != stageID ||
								env.s.core.Field != stageField {
								return
							}
							liveFields := fieldCatalog(readers.UntrackValue(env.readFields))
							if filtercore.FindFieldIndex(&liveFields, stageField) >= 0 {
								return
							}
							env.s.core.Back()
							env.s.core.FocusList = env.menuHasFocus()
							env.bumpMenu()
						})
					})

					ui.Row().Style(
						s.Width(s.Fill),
						s.Padding(0, 0, 4, 0),
						s.Margin(0, 0, 2, 0),
						s.BorderWidth(0, 0, 1, 0),
						paintutil.BorderHairline(env.tokens),
					).Children(func() {
						backBtn := button.Button(func() string {
							return i18n.TextFor(env.locale(), "filterBackFields", nil)
						}, button.Options{
							Style: button.Style{
								Size:    button.Small,
								Variant: button.Quiet,
							},
							Content: func() {
								ui.Icon(func() *ui.SVG {
									if env.rtl.Get() {
										return icons.ChevronRight()
									}
									return icons.ChevronLeft()
								}).Style(
									s.Size(s.Px(13), s.Px(13)), s.NoShrink(true),
									paintutil.MutedText(env.tokens),
								).AccessHidden(true)
								ui.Show(func() bool {
									f, ok := readStageField()
									return ok && f.Icon != nil
								}, func() {
									ui.Icon(func() *ui.SVG {
										f, _ := readStageField()
										return f.Icon
									}).Style(
										s.Size(s.Px(13), s.Px(13)), s.NoShrink(true),
										paintutil.MutedText(env.tokens),
									).AccessHidden(true)
								})
								ui.Text(func() string {
									f, _ := readStageField()
									return f.Label
								}).Style(
									s.MinWidth(0), s.Shrink(1), s.SingleLine(true),
									s.FontWeight(s.Medium),
									paintutil.LabelSize(env.tokens),
								)
							},
						}).Disabled(func() bool { return env.isDisabled() }).Style(
							s.Width(s.Fill),
							s.Height(28),
							s.Justify(s.Start),
							s.Padding(0, 6),
							s.Gap(5),
							paintutil.ControlRadius(env.tokens),
						)
						backBlocked := mount.GuardSelfRelease(backBtn)
						backBtn.OnClick(func() {
							if backBlocked() || !stageAlive || env.isDisabledNow() {
								return
							}
							if available != nil && !available() {
								return
							}
							env.s.core.Back()
							env.bumpMenu()
						})
					})
				}

				computeRowsFrom := func(fields []Field, conds []Condition) ([]filtercore.Row, *clickSnapshot) {
					fc := fieldCatalog(fields)
					cc := conditionCatalog(conds)
					loc := readers.UntrackValue(func() string { return env.locale() })
					unavailableText := localizedIssue(loc, filtercore.IssueUnavailableValue)
					var scratch filtercore.Scratch
					var rows []filtercore.Row
					activeFieldIdx := -1
					var (
						srcOpts      []Option
						srcCond      Condition
						srcParentDis bool
					)
					if stageField == "" {
						rows = filtercore.ProjectFieldRows(&fc, &cc, env.isDisabledNow(), unavailableText, &scratch)
					} else {
						activeFieldIdx = filtercore.FindFieldIndex(&fc, stageField)
						if activeFieldIdx >= 0 {
							coreCond, count, editable := target.key.ValueContext(&fc, activeFieldIdx, &cc)
							srcParentDis = !editable || env.isDisabledNow() || !env.canChange()
							selection := coreCond
							if !editable || count != 1 {
								selection = filtercore.Condition{}
							}
							rows = filtercore.ProjectOptions(&fc, activeFieldIdx, selection, srcParentDis, &scratch)
							srcOpts = slices.Clone(fields[activeFieldIdx].Options)
							if count > 0 {
								srcCond = Condition{
									ID:       coreCond.ID,
									Field:    coreCond.Field,
									Operator: coreCond.Operator,
									Text:     coreCond.Text,
									Values:   slices.Clone(coreCond.Values),
								}
							}
						}
					}
					items := &clickSnapshot{
						ids:                  make([]string, len(rows)),
						byID:                 make(map[string]clickRowItem, len(rows)),
						fieldIndex:           activeFieldIdx,
						sourceOptions:        srcOpts,
						sourceCond:           srcCond,
						sourceParentDisabled: srcParentDis,
					}
					for i, r := range rows {
						var icon *ui.SVG
						if stageField == "" {
							if r.SourceIndex >= 0 && r.SourceIndex < len(fields) {
								icon = fields[r.SourceIndex].Icon
							}
						} else if activeFieldIdx >= 0 && r.SourceIndex >= 0 && r.SourceIndex < len(fields[activeFieldIdx].Options) {
							icon = fields[activeFieldIdx].Options[r.SourceIndex].Icon
						}
						key := clickRowKeyFor(r.ID)
						items.ids[i] = key
						items.byID[key] = clickRowItem{
							data:     r,
							icon:     icon,
							hint:     rowHintText(loc, r),
							isValues: stageField != "",
						}
					}
					return rows, items
				}

				var fieldScratch filtercore.Scratch
				// stageMatchesLive verifies whether the current stage's projected rows
				// still match live caller slices without rebuilding list items or cloning options.
				stageMatchesLive := func(rows []filtercore.Row, snap *clickSnapshot, liveFields []Field, liveConds []Condition) bool {
					if stageField != "" {
						fi := snap.fieldIndex
						if fi < 0 || fi >= len(liveFields) || liveFields[fi].ID != stageField {
							fc := fieldCatalog(liveFields)
							fi = filtercore.FindFieldIndex(&fc, stageField)
							if fi < 0 {
								return len(rows) == 0
							}
						}
						f := &liveFields[fi]
						if (f.Options == nil) != (snap.sourceOptions == nil) || !slices.Equal(f.Options, snap.sourceOptions) {
							return false
						}
						fc := fieldCatalog(liveFields)
						cc := conditionCatalog(liveConds)
						coreCond, count, editable := target.key.ValueContext(&fc, fi, &cc)
						if (!editable || env.isDisabledNow() || !env.canChange()) != snap.sourceParentDisabled {
							return false
						}
						var curCond Condition
						if count > 0 {
							curCond = Condition{
								ID:       coreCond.ID,
								Field:    coreCond.Field,
								Operator: coreCond.Operator,
								Text:     coreCond.Text,
								Values:   coreCond.Values,
							}
						}
						return conditionEqual(curCond, snap.sourceCond)
					}
					if len(liveFields) != len(rows) || !conditionsEqual(liveConds, env.condsSnap) {
						return false
					}
					fc := fieldCatalog(liveFields)
					cc := conditionCatalog(liveConds)
					unavailable := localizedIssue(readers.UntrackValue(func() string { return env.locale() }), filtercore.IssueUnavailableValue)
					liveRows := filtercore.ProjectFieldRows(&fc, &cc, env.isDisabledNow(), unavailable, &fieldScratch)
					if !slices.Equal(rows, liveRows) {
						return false
					}
					for i, f := range liveFields {
						if snap.byID[snap.ids[i]].icon != f.Icon {
							return false
						}
					}
					return true
				}

				initRows, initItems := computeRowsFrom(readers.UntrackValue(env.readFields), readers.UntrackValue(env.readConditions))
				env.s.core.ApplyPendingReturnField(initRows)
				env.s.core.ApplyPendingLastItem(initRows)
				activePtr := env.s.core.ActiveIndexPtr()
				// Seed the committed value only when first entering a field stage;
				// same-stage re-anchors keep the user's navigated highlight.
				if stageField != "" && env.s.core.ScrollStage != env.s.core.Stage {
					for i, row := range initRows {
						if row.Selected && !row.Disabled {
							*activePtr = i
							break
						}
					}
				}
				filtercore.ReconcileActive(initRows, activePtr)

				rowsSnap := initRows
				itemsSig := ui.NewSignal(initItems).OwnedWrite()
				ids := func() []string { return itemsSig.Get().ids }

				activeKey := ""
				if *activePtr >= 0 && *activePtr < len(initRows) {
					activeKey = clickRowKeyFor(initRows[*activePtr].ID)
				}
				activeKeySig := ui.NewSignal(activeKey).OwnedWrite()
				activeKeys := ui.NewSelector(activeKeySig)

				// Track active row by identity across reorders/refreshes.
				lastActiveKey := activeKey
				pointerActive := false
				unseen := false

				ui.Show(func() bool { return len(ids()) == 0 }, func() {
					ui.Text(func() string {
						return i18n.TextFor(env.locale(), "filterNoValues", nil)
					}).Style(
						s.Padding(8),
						paintutil.LabelSize(env.tokens),
						paintutil.MutedText(env.tokens),
					)
				})

				titleFn := func() string {
					if stageField == "" {
						return env.label(env.labels.Field, "filterField")
					}
					_ = env.dataVer.Get()
					fc := fieldCatalog(env.fieldsSnap)
					if idx := filtercore.FindFieldIndex(&fc, stageField); idx >= 0 {
						return env.fieldsSnap[idx].Label
					}
					return env.label(env.labels.Field, "filterField")
				}

				var list *ui.ListElement[string, string]
				revealIfUnseen := func() bool {
					if !unseen || list == nil || !list.Valid() || *activePtr < 0 || *activePtr >= len(rowsSnap) {
						return false
					}
					first, end := list.Visible()
					if *activePtr >= first && *activePtr < end {
						unseen = false
						return false
					}
					align := s.Start
					if *activePtr >= end {
						align = s.End
					}
					list.ScrollTo(*activePtr, align)
					return true
				}

				syncActive := func(idx int, scroll bool) {
					*activePtr = idx
					if idx >= 0 && idx < len(rowsSnap) && !rowsSnap[idx].Disabled {
						lastActiveKey = clickRowKeyFor(rowsSnap[idx].ID)
						activeKeySig.Set(lastActiveKey)
						if scroll {
							unseen = false
							pointerActive = false
						}
						if scroll && list != nil && list.Valid() {
							list.ScrollTo(idx, 0)
						}
					} else {
						lastActiveKey = ""
						activeKeySig.Set("")
					}
				}

				refreshLiveIfStale := func() {
					liveConds := readers.UntrackValue(env.readConditions)
					liveFields := readers.UntrackValue(env.readFields)
					if stageMatchesLive(rowsSnap, itemsSig.Peek(), liveFields, liveConds) {
						return
					}
					var nextItems *clickSnapshot
					rowsSnap, nextItems = computeRowsFrom(liveFields, liveConds)
					if lastID, ok := clickRowIDFromKey(lastActiveKey); ok {
						if idx := filtercore.IndexByEnabledID(rowsSnap, lastID); idx >= 0 {
							*activePtr = idx
						}
					}
					itemsSig.Set(nextItems)
				}

				chooseIndex := func(idx int) {
					if !stageAlive || stageSess != env.menuSessionGen || env.isDisabledNow() {
						return
					}
					if available != nil && !available() {
						return
					}
					if !env.menuConditionsMatch() {
						return
					}
					if idx < 0 || idx >= len(rowsSnap) || rowsSnap[idx].Disabled {
						return
					}
					rowID := rowsSnap[idx].ID
					if stageField == "" {
						env.s.core.Enter(rowID)
						env.bumpMenu()
						return
					}
					if !env.canChange() {
						return
					}
					env.chooseValueByID(stageField, rowID, env.captureSource())
				}

				list = ui.List[string, string](ids, func(k string) string { return k }, func(rowKey string, r ui.ListRow) {
					rowID, _ := clickRowIDFromKey(rowKey)
					var (
						initRow  bool
						curItem  clickRowItem
						hasCur   bool
						rowState uint64
					)
					mount.KeyedUint64(func() uint64 {
						next, ok := itemsSig.Get().byID[rowKey]
						if !initRow || ok != hasCur || !clickRowRenderEqual(next, curItem) {
							initRow = true
							hasCur = ok
							curItem = next
							rowState++
						}
						return rowState
					}, func(_ uint64) {
						if !hasCur {
							return
						}
						it := curItem
						role := ui.RoleMenuItem
						if it.isValues {
							role = ui.RoleMenuItemRadio
						}
						isHighlighted := func() bool {
							return !it.data.Disabled && activeKeys.Is(rowKey)
						}
						rowEl := ui.ButtonBase().
							Role(role).
							Label(it.data.Label).
							Description(rowDescription(it.data.Label, it.hint)).
							Disabled(it.data.Disabled).
							KeepFocus().
							TabStop(false).
							FocusRing(false).
							Style(
								s.Width(s.Fill),
								s.MinWidth(0),
								s.Height(filterRowHeight),
								s.Padding(0, 8),
								s.Gap(8),
								s.Align(s.Center),
							)
						if it.isValues {
							rowEl.Checked(it.data.Selected)
						}
						styleFilterRow(rowEl, env.tokens, func() bool { return it.data.Selected }, isHighlighted, func() bool { return it.data.Disabled }, false)

						rowEl.Children(func() {
							facetRowChildren(env, it.data.Label, it.hint, it.icon, !it.isValues, it.data.Selected, it.data.Disabled)
						})

						// Keep list ActiveDescendant synced with highlighted row.
						if !it.data.Disabled {
							ui.Watch(isHighlighted, func(hi, _ bool) {
								if hi && list != nil && list.Valid() && rowEl.Valid() {
									list.ActiveDescendant(rowEl)
								}
							})
						}

						rowBlocked := mount.GuardTargetRelease(rowEl, func() func() bool {
							if it.isValues && fieldClick {
								return readers.False
							}
							return env.captureConditions()
						})
						rowEl.OnPointerMove(func(x, y float32) {
							b := rowEl.Bounds()
							if !it.data.Disabled && env.s.core.TrackPointer(b.X+x, b.Y+y, true) {
								if idx := filtercore.IndexByEnabledID(rowsSnap, rowID); idx >= 0 && *activePtr != idx {
									pointerActive = true
									unseen = false
									syncActive(idx, false)
								}
							}
						})
						rowEl.OnClick(func() {
							if rowBlocked() || it.data.Disabled {
								return
							}
							refreshLiveIfStale()
							idx := filtercore.IndexByEnabledID(rowsSnap, rowID)
							if idx < 0 {
								return
							}
							syncActive(idx, false)
							chooseIndex(idx)
							if stageField == "" && env.s.core.Field != "" {
								fieldClick = true
							}
						})
					})
				})

				list.Role(ui.RoleMenu).
					Label(titleFn).
					Select(activeKeySig).
					RowHeight(filterRowHeight).
					SelectionColor(s.Transparent).
					SelectionTextColor(s.Palette.Text).
					RowLabel(func(k string) string {
						it := itemsSig.Peek().byID[k]
						if it.data.Disabled {
							return ""
						}
						return it.data.Label
					}).
					FocusRing(false).
					Style(
						s.Width(s.Fill),
						s.MinHeight(0),
						s.Dynamic(func() s.Attr {
							sz := winSize.Get()
							n := len(ids())
							return s.Height(filtercore.MenuListHeight(n, filterRowHeight, sz.Height))
						}),
					)

				// Keep native list selection (e.g. type-ahead) synchronized with
				// filtercore's active index; reject disabled or stale selections.
				ui.Watch(activeKeySig.Get, func(key, prev string) {
					if !stageAlive || key == prev {
						return
					}
					rowID, ok := clickRowIDFromKey(key)
					if !ok {
						if *activePtr >= 0 {
							*activePtr = -1
							lastActiveKey = ""
						}
						return
					}
					if idx := filtercore.IndexByEnabledID(rowsSnap, rowID); idx >= 0 {
						if key != lastActiveKey {
							// Native type-ahead moved the selection independently of syncActive.
							pointerActive = false
							unseen = false
						}
						*activePtr = idx
						lastActiveKey = key
						return
					}
					// Native list landed on a disabled or missing row; reconcile.
					if *activePtr >= 0 && *activePtr < len(rowsSnap) && !rowsSnap[*activePtr].Disabled {
						syncActive(*activePtr, false)
					} else {
						syncActive(-1, false)
					}
				})

				// Recompute rows reactively when host conditions/fields/disabled/locale change.
				type menuRefreshKey struct {
					dv  uint64
					mv  uint64
					dis bool
					loc string
				}
				// Several data updates may arrive before Visible reflects ScrollTo.
				pendingReveal := false
				ui.AfterFrame(func() {
					pendingReveal = false
					if unseen && list != nil && list.Valid() {
						if first, end := list.Visible(); *activePtr >= first && *activePtr < end {
							unseen = false
						}
					}
				})
				initData := false
				readers.WatchAny(func() any {
					return menuRefreshKey{
						dv:  env.dataVer.Get(),
						mv:  env.menuVer.Get(),
						dis: env.isDisabled(),
						loc: env.locale(),
					}
				}, func(_, _ any) {
					if !stageAlive {
						return
					}
					if !initData {
						initData = true
						return
					}
					nextRows, nextItems := computeRowsFrom(readers.UntrackValue(env.readFields), readers.UntrackValue(env.readConditions))
					first, end := list.Visible()
					reveal := !pointerActive && ui.Untrack(env.menuOpen) && ui.Untrack(list.FocusWithin) && (pendingReveal || *activePtr >= first && *activePtr < end)
					rowsSnap = nextRows
					// Preserve active option by immutable ID across reorders.
					// When rows shrink past *activePtr, leave *activePtr out of
					// range so HandleMenuNav seeds Down at first enabled and Up
					// at last enabled.
					if lastID, ok := clickRowIDFromKey(lastActiveKey); ok {
						if idx := filtercore.IndexByEnabledID(rowsSnap, lastID); idx >= 0 {
							*activePtr = idx
						}
					}
					if len(rowsSnap) == 0 {
						*activePtr = -1
					} else if *activePtr >= 0 && *activePtr < len(rowsSnap) && rowsSnap[*activePtr].Disabled {
						filtercore.ReconcileActive(rowsSnap, activePtr)
					}
					itemsSig.Set(nextItems)
					previous := lastActiveKey
					pendingReveal = reveal
					syncActive(*activePtr, reveal)
					if lastActiveKey != previous && lastActiveKey != "" {
						unseen = true
					}
				})

				// Handle keyboard navigation directly before ListElement's own OnKey.
				list.OnKey(func(ev ui.KeyEvent) bool {
					if !stageAlive || stageSess != env.menuSessionGen || env.isDisabledNow() {
						return false
					}
					into, back := ui.KeyRight, ui.KeyLeft
					if env.rtl.Peek() {
						into, back = back, into
					}
					if ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace || ev.Key == into) {
						if ev.Key == into && stageField != "" {
							return true
						}
						if ev.Repeat || lastActiveKey == "" {
							return true
						}
						if revealIfUnseen() {
							return true
						}
						target := lastActiveKey
						refreshLiveIfStale()
						if i := *activePtr; i >= 0 && i < len(rowsSnap) && itemsSig.Peek().ids[i] == target && !rowsSnap[i].Disabled {
							chooseIndex(i)
						} else {
							filtercore.ReconcileActive(rowsSnap, activePtr)
							syncActive(*activePtr, true)
						}
						return true
					}
					if ev.Key == ui.KeyTab && (ev.Mods == 0 || ev.Mods == ui.Shift) {
						env.s.core.HandleMenuNav(rowsSnap, filtercore.NavDismiss)
						env.closeMenu(false, true)
						return true
					}
					if ev.Mods != 0 {
						return false
					}
					if (ev.Key == ui.KeyDown || ev.Key == ui.KeyUp) && revealIfUnseen() {
						return true
					}
					if ev.Key == ui.KeyPageDown || ev.Key == ui.KeyPageUp {
						refreshLiveIfStale()
						listH := list.Bounds().H
						if listH <= 0 {
							listH = filtercore.MenuListHeight(len(rowsSnap), filterRowHeight, winSize.Peek().Height)
						}
						pageSize := max(1, int(listH/filterRowHeight))
						dir := 1
						if ev.Key == ui.KeyPageUp {
							dir = -1
						}
						env.s.core.HandleMenuPageNav(rowsSnap, dir, pageSize)
						syncActive(*activePtr, true)
						return true
					}
					action := filtercore.NavNone
					switch ev.Key {
					case ui.KeyDown:
						action = filtercore.NavDown
					case ui.KeyUp:
						action = filtercore.NavUp
					case ui.KeyHome:
						action = filtercore.NavHome
					case ui.KeyEnd:
						action = filtercore.NavEnd
					case back:
						if target.chip() {
							env.closeMenu(false, true)
							return true
						}
						action = filtercore.NavBackward
					default:
						// Let printable type-ahead keys fall through to ListElement.
						return false
					}
					refreshLiveIfStale()
					previousStage := env.s.core.Stage
					res := env.s.core.HandleMenuNav(rowsSnap, action)
					switch res {
					case filtercore.NavReturnEarly:
						// Back from values to fields or dismiss.
						if !env.s.core.Open {
							env.closeMenu(false, true)
						} else if env.s.core.Stage != previousStage {
							env.bumpMenu()
						}
						return true
					default:
						syncActive(*activePtr, true)
						return true
					}
				})

				if env.s.core.FocusList {
					env.s.core.FocusList = false
					list.Focus()
				}
				_, _ = env.s.core.ConsumeScrollTarget()
				if *activePtr >= 0 && *activePtr < len(rowsSnap) {
					list.ScrollTo(*activePtr, 0)
				}
			})
		})
	})
}

func facetMenuHeader(tokens ui.Reader[*theme.Tokens], text func() string) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Padding(4, 8, 6, 8),
		s.Margin(0, 0, 2, 0),
		s.BorderWidth(0, 0, 1, 0),
		paintutil.BorderHairline(tokens),
	).Children(func() {
		ui.Text(text).Style(
			s.FontWeight(s.Medium),
			s.SingleLine(true),
			paintutil.SecondaryCaption(tokens),
		)
	})
}
