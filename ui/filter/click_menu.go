package filter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/filtercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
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

type clickRowItem struct {
	id       string
	index    int
	data     filtercore.Row
	icon     *ui.SVG
	hint     string
	isValues bool
}

func mountClickMenu(env *filterEnv, add ui.Element, available func() bool) {
	c := env.c
	winSize := c.Size()

	showMenu := ui.NewMemo(func() bool {
		return env.openSig.Get() && !env.readCascade() && !env.isAddDisabled() && !env.readHidden()
	})

	ui.Show(showMenu, func() {
		// Compute anchor & placement cleanly for narrow vs wide toolbars.
		narrow := ui.Untrack(env.readNarrow)
		anchor := add
		align := s.Start
		if narrow {
			anchor = env.root
			align = s.End
		} else {
			sz := winSize.Peek()
			width := filtercore.ClickMenuWidth(sz.Width)
			aBounds, rBounds := add.Bounds(), env.root.Bounds()
			if filtercore.ClickMenuFitsEnd(aBounds.X, aBounds.W, rBounds.X, rBounds.W, width, env.rtl.Peek()) {
				align = s.End
			}
		}
		place := ui.Placement{
			Side:       ui.SideBottom,
			Align:      align,
			Offset:     4,
			EdgeMargin: 12,
		}

		ui.AttachTo(anchor, place, func(panel ui.Element) {
			panelAlive := true
			env.clickPanel = panel
			ui.OnCleanup(func() {
				panelAlive = false
				if env.clickPanel == panel {
					env.clickPanel = ui.Element{}
				}
				env.s.core.ReleaseMenuRows()
			})

			surface.StylePopover(panel).
				Role(ui.RoleDialog).
				Label(func() string { return env.resolvedLabels().Add }).
				FocusRing(false).
				Disabled(env.isDisabled)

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
				if !panelAlive {
					return
				}
				env.closeMenu(false, false)
			})
			panel.OverlayShortcut(0, ui.KeyEscape, func() {
				if !panelAlive || c.FocusTakesText() {
					return
				}
				env.dismissToAdd()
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
					facetMenuHeader(env.tokens, func() string { return env.resolvedLabels().Add })
				} else {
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
							if !env.alive || !stageAlive || !env.openSig.Peek() ||
								env.menuSessionGen != stageSess || env.stageGen != stageID ||
								env.s.core.Field != stageField {
								return
							}
							liveFields := fieldCatalog(ui.Untrack(env.readFields))
							if filtercore.FindFieldIndex(&liveFields, stageField) >= 0 {
								return
							}
							env.s.core.Back()
							env.bumpMenu()
						})
					})

					ui.Row().Style(
						s.Width(s.Fill),
						s.Padding(0, 0, 4, 0),
						s.Margin(0, 0, 2, 0),
						s.BorderWidth(0, 0, 1, 0),
						s.Dynamic(func() s.Attr {
							return s.BorderColor(env.tokens.Get().Border.Hairline)
						}),
					).Children(func() {
						backBtn := button.Button(func() string {
							return i18n.TextFor(env.locale(), "filterBackFields", nil)
						}, button.Options{
							Style: button.Style{
								Size:             button.Small,
								Variant:          button.Quiet,
								DisabledFunc:     env.isDisabled,
								ReduceMotionFunc: env.reduced.Get,
							},
							Content: func() {
								ui.Icon(func() *ui.SVG {
									if env.rtl.Get() {
										return icons.ChevronRight()
									}
									return icons.ChevronLeft()
								}).Style(
									s.Size(s.Px(13), s.Px(13)),
									s.Dynamic(func() s.Attr {
										return s.TextColor(env.tokens.Get().Text.Muted)
									}),
								).AccessHidden(true)
								ui.Show(func() bool {
									f, ok := readStageField()
									return ok && f.Icon != nil
								}, func() {
									ui.Icon(func() *ui.SVG {
										f, _ := readStageField()
										return f.Icon
									}).Style(
										s.Size(s.Px(13), s.Px(13)),
										s.Dynamic(func() s.Attr {
											return s.TextColor(env.tokens.Get().Text.Muted)
										}),
									).AccessHidden(true)
								})
								ui.Text(func() string {
									f, _ := readStageField()
									return f.Label
								}).Style(
									s.FontWeight(s.Medium),
									s.Dynamic(func() s.Attr {
										return s.FontSize(env.tokens.Get().Typography.Label)
									}),
								)
							},
						}).Style(
							s.Width(s.Fill),
							s.Height(28),
							s.Justify(s.Start),
							s.Padding(0, 6),
							s.Gap(5),
							s.Dynamic(func() s.Attr {
								return s.Radius(env.tokens.Get().Radius.Control)
							}),
						)
						backBlocked := mount.GuardSelfRelease(backBtn, env.probe)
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

				computeRows := func() ([]filtercore.Row, []clickRowItem) {
					fc := fieldCatalog(env.fieldsSnap)
					cc := conditionCatalog(env.condsSnap)
					loc := env.locale()
					unavailableText := localizedIssue(loc, filtercore.IssueUnavailableValue)
					var scratch filtercore.Scratch
					var rows []filtercore.Row
					activeFieldIdx := -1
					if stageField == "" {
						rows = filtercore.ProjectFieldRows(&fc, &cc, ui.Untrack(env.isDisabled), unavailableText, &scratch)
					} else {
						activeFieldIdx = filtercore.FindFieldIndex(&fc, stageField)
						if activeFieldIdx >= 0 {
							hintInfo := filtercore.ComputeFieldHint(&fc, activeFieldIdx, &cc, unavailableText, &scratch)
							rows = filtercore.ProjectValueRows(&fc, activeFieldIdx, &cc, hintInfo.Disabled || ui.Untrack(env.isDisabled) || !ui.Untrack(env.canChange), &scratch)
						}
					}
					if len(rows) == 0 {
						return nil, nil
					}
					items := make([]clickRowItem, len(rows))
					for i, r := range rows {
						var icon *ui.SVG
						if stageField == "" {
							if r.SourceIndex >= 0 && r.SourceIndex < len(env.fieldsSnap) {
								icon = env.fieldsSnap[r.SourceIndex].Icon
							}
						} else if activeFieldIdx >= 0 && r.SourceIndex >= 0 && r.SourceIndex < len(env.fieldsSnap[activeFieldIdx].Options) {
							icon = env.fieldsSnap[activeFieldIdx].Options[r.SourceIndex].Icon
						}
						items[i] = clickRowItem{
							id:       r.ID,
							index:    i,
							data:     r,
							icon:     icon,
							hint:     rowHintText(loc, r),
							isValues: stageField != "",
						}
					}
					return rows, items
				}

				initRows, initItems := computeRows()
				env.s.core.ApplyPendingLastItem(initRows)
				activePtr := env.s.core.ActiveIndexPtr()
				filtercore.ReconcileActive(initRows, activePtr)

				rowsSnap := initRows
				itemsSig := ui.NewSignalFunc(initItems, nil).OwnedWrite()

				activeID := ""
				if *activePtr >= 0 && *activePtr < len(initRows) {
					activeID = initRows[*activePtr].ID
				}
				activeIDSig := ui.NewSignal(activeID).OwnedWrite()

				// Track activeID by identity across reorders/refreshes.
				lastActiveID := activeID

				ui.Show(func() bool { return len(itemsSig.Get()) == 0 }, func() {
					ui.Text(func() string {
						return i18n.TextFor(env.locale(), "filterNoValues", nil)
					}).Style(
						s.Padding(8),
						s.Dynamic(func() s.Attr {
							tok := env.tokens.Get()
							return s.Of(s.FontSize(tok.Typography.Label), s.TextColor(tok.Text.Muted))
						}),
					)
				})

				titleFn := func() string {
					if stageField == "" {
						return env.resolvedLabels().Field
					}
					_ = env.dataVer.Get()
					fc := fieldCatalog(env.fieldsSnap)
					if idx := filtercore.FindFieldIndex(&fc, stageField); idx >= 0 {
						return env.fieldsSnap[idx].Label
					}
					return env.resolvedLabels().Field
				}

				var list *ui.ListElement[clickRowItem, string]

				syncActive := func(idx int, scroll bool) {
					*activePtr = idx
					if idx >= 0 && idx < len(rowsSnap) && !rowsSnap[idx].Disabled {
						lastActiveID = rowsSnap[idx].ID
						activeIDSig.Set(lastActiveID)
						if scroll && list != nil && list.Valid() {
							list.ScrollTo(idx, 0)
						}
					} else {
						lastActiveID = ""
						activeIDSig.Set("")
					}
				}

				chooseIndex := func(idx int, stamp sourceStamp, wantConds []Condition, checkSource bool) {
					if !stageAlive || env.isDisabledNow() {
						return
					}
					if available != nil && !available() {
						return
					}
					if checkSource {
						if !env.sourceMatches(stamp) {
							return
						}
						if wantConds != nil && !conditionsEqual(ui.Untrack(env.readConditions), wantConds) {
							return
						}
					} else if !env.sourceMatches(env.menuOpenStamp) {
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
					if !ui.Untrack(env.canChange) {
						return
					}
					env.chooseValueByID(stageField, rowID, stamp)
				}

				list = ui.List(itemsSig, func(it clickRowItem) string {
					return it.id
				}, func(it clickRowItem, r ui.ListRow) {
					rowID := it.id
					role := ui.RoleMenuItem
					if it.isValues {
						role = ui.RoleMenuItemRadio
					}
					isHighlighted := func() bool {
						return !it.data.Disabled && activeIDSig.Get() == rowID
					}
					rowEl := ui.ButtonBase().
						Role(role).
						Label(it.data.Label).
						Description(rowID).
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
						facetRowChildren(env.tokens, env.rtl, it.data.Label, it.hint, it.icon, !it.isValues, it.data.Selected, it.data.Disabled)
					})

					// Keep list ActiveDescendant synced with highlighted row.
					if !it.data.Disabled {
						ui.Watch(isHighlighted, func(hi, _ bool) {
							if hi && list != nil && list.Valid() && rowEl.Valid() {
								list.ActiveDescendant(rowEl)
							}
						})
					}

					rowBlocked := mount.GuardSelfRelease(rowEl, env.probe)
					rowAlive := true
					ui.OnCleanup(func() { rowAlive = false })
					var pressStamp sourceStamp
					var pressConds []Condition
					var pressValid bool
					var clearSeq uint64
					rowEl.OnPointer(func(ev ui.PointerEvent) {
						switch ev.Kind {
						case ui.PointerMove:
							if !it.data.Disabled && env.s.core.TrackPointer(ev.Window.X, ev.Window.Y, true) {
								if idx := filtercore.IndexByEnabledID(rowsSnap, rowID); idx >= 0 && *activePtr != idx {
									syncActive(idx, false)
								}
							}
						case ui.PointerPress:
							clearSeq++
							if ev.Button == 0 && !it.data.Disabled {
								pressStamp = env.captureSource()
								pressConds = cloneConditions(ui.Untrack(env.readConditions))
								pressValid = true
							} else {
								pressValid = false
							}
						case ui.PointerRelease:
							if ev.Button != 0 {
								pressValid = false
								return
							}
							clearSeq++
							seq := clearSeq
							c.Post(func() {
								if rowAlive && clearSeq == seq {
									pressValid = false
								}
							})
						case ui.PointerCancel:
							clearSeq++
							pressValid = false
						}
					})
					rowEl.OnClick(func() {
						valid := pressValid
						stamp := pressStamp
						wantConds := pressConds
						pressValid = false
						clearSeq++
						if rowBlocked() || !valid || it.data.Disabled {
							return
						}
						idx := filtercore.IndexByEnabledID(rowsSnap, rowID)
						if idx < 0 {
							return
						}
						syncActive(idx, false)
						chooseIndex(idx, stamp, wantConds, true)
					})
				})

				list.Role(ui.RoleMenu).
					Label(titleFn).
					Select(activeIDSig).
					RowHeight(filterRowHeight).
					SelectionColor(s.Transparent).
					SelectionTextColor(s.Palette.Text).
					RowLabel(func(it clickRowItem) string {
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
							n := len(itemsSig.Get())
							return s.Height(filtercore.MenuListHeight(n, filterRowHeight, sz.Height))
						}),
					)

				// Sync type-ahead selection changes written directly by ListElement
				// into activeIDSig back into filtercore's active index.
				ui.Watch(activeIDSig.Get, func(id, prev string) {
					if !stageAlive || id == prev {
						return
					}
					if id == "" {
						return
					}
					if idx := filtercore.IndexByEnabledID(rowsSnap, id); idx >= 0 {
						*activePtr = idx
						lastActiveID = id
						env.s.core.Keyboard = true
					}
				})

				// Recompute rows reactively when host conditions/fields/disabled change.
				firstData := true
				ui.Watch(func() [2]uint64 {
					_ = env.isDisabled()
					_ = env.canChange()
					_ = env.locale()
					return [2]uint64{env.dataVer.Get(), env.menuVer.Get()}
				}, func(_, _ [2]uint64) {
					if !stageAlive {
						return
					}
					if firstData {
						firstData = false
						return
					}
					nextRows, nextItems := computeRows()
					rowsSnap = nextRows
					// Preserve active option by immutable ID across reorders.
					// When rows shrink past *activePtr, leave *activePtr out of
					// range so HandleMenuNav seeds Down at first enabled and Up
					// at last enabled.
					if lastActiveID != "" {
						if idx := filtercore.IndexByEnabledID(rowsSnap, lastActiveID); idx >= 0 {
							*activePtr = idx
						}
					}
					if len(rowsSnap) == 0 {
						*activePtr = -1
					} else if *activePtr >= 0 && *activePtr < len(rowsSnap) && rowsSnap[*activePtr].Disabled {
						filtercore.ReconcileActive(rowsSnap, activePtr)
					}
					itemsSig.Set(nextItems)
					syncActive(*activePtr, false)
				})

				// Handle keyboard navigation directly before ListElement's own OnKey.
				list.OnKey(func(ev ui.KeyEvent) bool {
					if !stageAlive || env.isDisabledNow() {
						return false
					}
					if ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
						if len(rowsSnap) == 0 {
							return true
						}
						chooseIndex(*activePtr, env.captureSource(), nil, false)
						return true
					}
					if ev.Key == ui.KeyTab && (ev.Mods == 0 || ev.Mods == ui.Shift) {
						env.s.core.HandleMenuNav(rowsSnap, filtercore.NavDismiss)
						env.dismissToAdd()
						return true
					}
					if ev.Mods != 0 {
						return false
					}
					rtl := env.rtl.Peek()
					into, back := ui.KeyRight, ui.KeyLeft
					if rtl {
						into, back = back, into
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
					case into:
						action = filtercore.NavForward
					case back:
						action = filtercore.NavBackward
					default:
						// Let printable type-ahead keys fall through to ListElement.
						return false
					}
					// Refresh rows from live caller slices before stepping so
					// in-place mutations (such as shrinking options) seed cleanly.
					liveConds := ui.Untrack(env.readConditions)
					liveFields := ui.Untrack(env.readFields)
					env.condsSnap = cloneConditions(liveConds)
					env.fieldsSnap = cloneFields(liveFields)
					rowsSnap, nextItems := computeRows()
					if lastActiveID != "" {
						if idx := filtercore.IndexByEnabledID(rowsSnap, lastActiveID); idx >= 0 {
							*activePtr = idx
						}
					}
					res := env.s.core.HandleMenuNav(rowsSnap, action)
					itemsSig.Set(nextItems)
					switch res {
					case filtercore.NavChooseField:
						chooseIndex(*activePtr, env.captureSource(), nil, false)
						return true
					case filtercore.NavReturnEarly:
						// Back from values to fields or dismiss.
						if !env.s.core.Open {
							env.dismissToAdd()
						} else {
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
				if scrollIdx, ok := env.s.core.ConsumeScrollTarget(); ok && scrollIdx >= 0 && scrollIdx < len(rowsSnap) {
					list.ScrollTo(scrollIdx, 0)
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
		s.Dynamic(func() s.Attr {
			return s.BorderColor(tokens.Get().Border.Hairline)
		}),
	).Children(func() {
		ui.Text(text).Style(
			s.FontWeight(s.Medium),
			s.SingleLine(true),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Secondary))
			}),
		)
	})
}
