package picker

import (
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// MultiSelect edits an ordered caller-owned signal of unique IDs. Inline
// combobox editing (or a popup-hosted search header when Query != nil and
// PopupSearch is set) keeps arrow navigation, highlight, focus, and dismissal;
// explicit confirmation toggles one ID and retains the popup for further
// choices. Passing a nil selected signal renders safely disabled without
// mutating host state.
func MultiSelect[V ui.ListValue[SelectOption]](selected *ui.Signal[[]string], choices V, o MultiSelectOptions) ui.Element {
	return mountMultiSelect(selected, readers.ListOf[SelectOption](choices), o)
}

func mountMultiSelect(selected *ui.Signal[[]string], choices readers.List[SelectOption], o MultiSelectOptions) ui.Element {
	ro := resolveSelectOpts(o.SelectOptions)
	snapMemo, readRaw := newSelectSnapshotMemo(choices)
	writable := selected != nil

	if ro.query != nil && ro.popupSearch {
		return selectPopupSearch(nil, selected, snapMemo, readRaw, &ro, o.Removable, writable)
	}
	return selectCombo(nil, selected, snapMemo, readRaw, &ro, o.Removable, writable)
}

func selectCombo(
	single *ui.Signal[string],
	multiple *ui.Signal[[]string],
	snapMemo *ui.Memo[*selectSnapshot],
	readRaw func() []SelectOption,
	ro *resolvedSelectOpts,
	removable bool,
	writable bool,
) ui.Element {
	c := ui.Current()
	winSize := c.Size()
	multi := multiple != nil
	minimal := ro.variant == SelectMinimal
	alive := true

	openSig := ui.NewSignal(false).OwnedWrite()
	filterActiveSig := ui.NewSignal(false).OwnedWrite()
	activeIDSig := ui.NewSignal("").OwnedWrite()
	ps := &pickerScratch{}

	var in *ui.TextInputElement
	var preedit *overlay.PreeditTracker
	var panelEl ui.Element
	var rowEls map[string]ui.Element
	var ptrGate overlay.PointerMotionGate

	clearQuery := func() {
		if ro.query != nil && ro.query.Peek() != "" {
			ro.query.Set("")
		}
	}

	closeAndDiscard := func() {
		wasOpen := openSig.Peek()
		openSig.Set(false)
		filterActiveSig.Set(false)
		activeIDSig.Set("")
		ps.releasePopup()
		if wasOpen {
			clearQuery()
		}
	}

	ui.OnCleanup(func() {
		alive = false
		if openSig.Peek() {
			clearQuery()
		}
		ps.releasePopup()
		rowEls = nil
	})

	return pickerField(ro, writable, openSig, func(frame ui.Element, dis *pickerDisabled, tokens ui.Reader[*theme.Tokens]) {
		dirReader := mount.WatchDirection(c, frame)
		visuals := newOptionVisuals(tokens, ro, dis, snapMemo, multi)
		anchorLayout := overlay.WatchAnchorLayoutWith(ui.NewSignal(frame), dis)
		var available func() bool
		composingSig := ui.NewSignal(false).OwnedWrite()
		readQueryText := func() string {
			if ro.query != nil {
				return ro.query.Get()
			}
			return ""
		}

		summaryMemo, hasSelection := newSelectSummary(single, multiple, snapMemo, ro, removable, nil)

		filteredMemo := ui.NewMemoFunc(func() *popupSnapshot {
			if !openSig.Get() || ro.hasStatus() {
				return &popupSnapshot{}
			}
			snap := snapMemo.Get()
			cat := snap.index.Catalog
			unique := snap.popupIndices(ps)
			var q pickercore.Query
			var qt string
			if filterActiveSig.Get() && ro.query != nil {
				qt = ro.query.Get()
				q = ps.queryCache.Compile(qt)
			} else {
				ps.queryCache.Clear()
			}
			filtered := pickercore.FilterOptions(cat, unique, q, &ps.scratch)
			return buildPopupSnapshot(cat, filtered, q, qt)
		}, samePopupSnapshot)

		pickInitialHighlight := func(dir int) string {
			fs := filteredMemo.Peek()
			if len(fs.enabledIDs) == 0 || dir == 0 {
				return ""
			}
			if dir < 0 {
				return fs.enabledIDs[len(fs.enabledIDs)-1]
			}
			if !multi && single != nil && !filterActiveSig.Peek() {
				cur := single.Peek()
				if cur != "" && slices.Contains(fs.enabledIDs, cur) {
					return cur
				}
			}
			return fs.enabledIDs[0]
		}

		openWith := func(filtering bool, dir int) {
			if !alive || !writable || dis.Peek() || c.WindowHidden().Peek() {
				return
			}
			filterActiveSig.Set(filtering)
			ptrGate.Reset()
			openSig.Set(true)
			activeIDSig.Set(pickInitialHighlight(dir))
		}

		stepHighlight := func(dir int) {
			if !openSig.Peek() {
				openWith(false, dir)
				return
			}
			fs := filteredMemo.Peek()
			if len(fs.enabledIDs) == 0 {
				activeIDSig.Set("")
				return
			}
			cur := activeIDSig.Peek()
			at := slices.Index(fs.enabledIDs, cur)
			var next int
			switch {
			case at < 0 && dir > 0:
				next = 0
			case at < 0:
				next = len(fs.enabledIDs) - 1
			default:
				next = min(max(at+dir, 0), len(fs.enabledIDs)-1)
			}
			id := fs.enabledIDs[next]
			ptrGate.Reset()
			activeIDSig.Set(id)
			if row, ok := rowEls[id]; ok && row.Valid() {
				row.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
		}

		confirmID := func(id string) {
			if !alive || !writable || id == "" {
				return
			}
			ui.Flush()
			if !openSig.Peek() || c.WindowHidden().Peek() || dis.Peek() || dis.syncNow() || ro.hasStatusPeek() {
				if dis.syncNow() {
					openSig.Set(false)
					filterActiveSig.Set(false)
					activeIDSig.Set("")
					ps.releasePopup()
				}
				return
			}
			if available != nil && !available() {
				return
			}
			if frame.Valid() && !frame.InView(ui.InViewOptions{}).Peek() {
				return
			}
			if in != nil && !mount.FocusedEnabled(in.Element, dis) {
				closeAndDiscard()
				return
			}
			live := readers.UntrackValue(readRaw)
			cat := selectOptionCatalog(live)
			if _, ok := pickercore.ValidateEnabledChoice(cat, id); !ok {
				return
			}
			clearQuery()
			filterActiveSig.Set(false)
			ps.queryCache.Clear()
			if multi {
				multiple.Set(pickercore.ToggleID(multiple.Peek(), id))
				// Pin highlight on the toggled row until pointer moves or user arrows away.
				ptrGate.Reset()
				activeIDSig.Set(id)
				openSig.Set(true)
				if in != nil && in.Valid() {
					in.Focus()
				}
				ro.notifyChange()
				return
			}
			openSig.Set(false)
			activeIDSig.Set("")
			ps.releasePopup()
			if single.Peek() != id {
				single.Set(id)
				ro.notifyChange()
			}
		}

		// Reconcile active highlight whenever filtered options change while open.
		readers.WatchFunc(func() []string {
			if !openSig.Get() {
				return nil
			}
			return filteredMemo.Get().enabledIDs
		}, func(enabled, _ []string) {
			if !alive || !openSig.Peek() {
				return
			}
			cur := activeIDSig.Peek()
			if len(enabled) == 0 {
				if cur != "" {
					activeIDSig.Set("")
				}
				return
			}
			if filterActiveSig.Peek() {
				activeIDSig.Set(enabled[0])
			} else if cur != "" && !slices.Contains(enabled, cur) {
				activeIDSig.Set("")
			}
		}, slices.Equal)

		frame.Children(func() {
			compactEditorMemo := ui.NewMemo(func() bool {
				if !minimal || !hasSelection.Get() || readQueryText() != "" {
					return false
				}
				if !multi {
					return true
				}
				return !frame.FocusWithin()
			})

			values := ui.Row()
			dis.trackPress(values)
			if minimal {
				values.Style(
					s.MinWidth(0),
					s.Grow(1),
					s.Gap(6),
					s.Align(s.Center),
					s.Wrap(multi),
					s.Dynamic(func() s.Attr {
						insetStart, insetEnd := float32(8), float32(6)
						if removable && hasSelection.Get() {
							insetStart = 4
						}
						if ro.flushLeading {
							insetStart = 0
						}
						if !multi && hasSelection.Get() && readQueryText() == "" && !composingSig.Get() {
							insetEnd = 0
						}
						return s.Of(s.PaddingStart(insetStart), s.PaddingEnd(insetEnd))
					}),
				)
			} else {
				values.Style(
					s.MinWidth(0),
					s.Grow(1),
					s.Gap(6),
					s.Padding(4, 0, 4, 0),
					s.PaddingStart(12),
					s.PaddingEnd(12),
					s.Align(s.Center),
					s.Wrap(true),
				)
			}
			if minimal && !multi {
				values.Tooltip(func() string {
					if readQueryText() == "" && !composingSig.Get() {
						return summaryMemo.Get().value.text
					}
					return ""
				})
			}

			values.Children(func() {
				// Selected chips (when Removable) or inline summary text.
				if removable {
					mountSelectedChips(summaryMemo, snapMemo, ro, tokens, nil)
				} else {
					ui.Show(func() bool {
						if !hasSelection.Get() || readQueryText() != "" {
							return false
						}
						if minimal && !multi && composingSig.Get() {
							return false
						}
						return true
					}, func() {
						if !multi {
							iconSz := float32(16)
							if minimal {
								iconSz = 14
							}
							ui.Show(func() bool { return summaryMemo.Get().value.icon != nil }, func() {
								ui.Icon(func() *ui.SVG { return summaryMemo.Get().value.icon }).
									Style(s.Size(s.Px(iconSz), s.Px(iconSz)), s.NoShrink(true)).
									AccessHidden(true)
							})
						}
						fontSizeAttr := paintutil.BodySize(tokens)
						if minimal {
							fontSizeAttr = paintutil.LabelSize(tokens)
						}
						ui.Text(func() string { return summaryMemo.Get().value.text }).
							Style(
								fontSizeAttr,
								s.SingleLine(true),
								s.Ellipsis("…"),
								s.MinWidth(0),
								s.MaxWidth(func() s.Length {
									if compactEditorMemo.Get() {
										return s.Percent(100)
									}
									return s.Percent(75)
								}),
								s.Shrink(1),
								s.TextColor(func() s.Color {
									tok := tokens.Get()
									if !writable || dis.Get() {
										return tok.Disabled.Text
									}
									return tok.Text.Primary
								}),
							).
							AccessHidden(true)
					})
				}

				var ownerBox ui.Element
				ownerBox, in = input.QueryEditor(ro.query, input.QueryOptions{
					OnEdit: func(_ string) {
						if !alive || !writable || dis.Peek() || dis.syncNow() {
							return
						}
						if in != nil && in.Valid() && ui.Untrack(in.Element.Focused) {
							openWith(true, 1)
						}
					},
				})
				hub := overlay.NewInputHub()
				ownerBox.ObserveInput(func(ev ui.InputEvent) {
					hub.Dispatch(ev)
				})
				preedit = overlay.TrackPreeditOn(in, hub, nil)
				composingNow := func() bool {
					return (preedit != nil && preedit.Marked()) || (in != nil && in.Valid() && ui.Untrack(in.Composing))
				}
				ui.Watch(preedit.MarkedReader().Get, func(on, _ bool) {
					if alive && composingSig.Peek() != on {
						composingSig.Set(on)
					}
				})

				in.AutoComplete(ui.AutoCompleteList)
				in.Placeholder(func() string {
					if hasSelection.Get() {
						return ""
					}
					return ro.placeholderText(c)
				})
				if !writable {
					in.Disabled(true)
				}
				if ro.query == nil {
					in.ReadOnly(true)
				}
				in.Role(ui.RoleComboBox).
					Expanded(openSig).
					DimDisabled(false).
					FocusRing(false)
				mount.BindLabel(in.Element, ro.label)
				in.Description(func() string { return summaryMemo.Get().value.text })
				if ro.loading != nil {
					in.Busy(ro.loading)
				}
				if ro.invalid != nil || ro.errText != nil {
					in.Invalid(func() bool { return ro.isInvalid() })
				}

				if minimal {
					ownerBox.Style(s.MinWidth(0), s.NoShrink(true))
					var widthMeasure textmeasure.Single
					in.Style(
						s.Height(24),
						s.Padding(0),
						paintutil.LabelSize(tokens),
						paintutil.EditorInk(tokens),
						s.MinWidth(0),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							composing := preedit.MarkedReader().Get()
							if compactEditorMemo.Get() && !composing {
								return s.Of(s.Width(2), s.NoShrink(true))
							}
							q := readQueryText()
							display := q
							if display == "" && !hasSelection.Get() && !composing {
								display = ro.placeholderText(c)
							}
							tw := widthMeasure.MeasureIn(c, textmeasure.Key{
								Font: tok.Typography.UIFont,
								Size: tok.Typography.Label,
								Text: display,
							})
							target := float32(math.Ceil(float64(tw))) + 2
							if composing || q != "" || (multi && frame.FocusWithin()) {
								target = max(float32(math.Ceil(float64(tw)))+6, 72)
							}
							return s.Width(target)
						}),
					)
				} else {
					ownerBox.Style(s.MinWidth(36), s.Grow(1))
					in.Style(
						s.Height(28),
						s.Padding(0),
						paintutil.BodySize(tokens),
						paintutil.EditorInk(tokens),
						s.MinWidth(36),
						s.Width(s.Fill),
						s.Grow(1),
					)
				}

				in.Element.OnClick(func() {
					if !alive || !writable || dis.Peek() || dis.syncNow() {
						return
					}
					if !openSig.Peek() {
						openWith(false, 0)
					}
				})

				in.Element.OnFocus(func(on bool) {
					if !alive || on {
						return
					}
					if openSig.Peek() {
						// Keep popup open if focus moved to an element inside the popup
						// (e.g., an unavailable-selected chip's remove button).
						if panelEl.Valid() && ui.Untrack(panelEl.FocusWithin) {
							return
						}
						closeAndDiscard()
					}
				})

				in.Element.OnKey(func(k ui.KeyEvent) bool {
					if !alive || !writable || dis.Peek() {
						return false
					}
					composing := composingNow()
					switch k.Key {
					case ui.KeyDown:
						if k.Mods != 0 || composing {
							return false
						}
						stepHighlight(1)
						return true
					case ui.KeyUp:
						if k.Mods != 0 || composing {
							return false
						}
						stepHighlight(-1)
						return true
					case ui.KeyEscape:
						if k.Mods != 0 || composing {
							return false
						}
						if openSig.Peek() {
							closeAndDiscard()
							return true
						}
						return false
					case ui.KeyEnter:
						if k.Mods&^ui.Shift != 0 {
							return false
						}
						if composing {
							return true
						}
						if !openSig.Peek() {
							return false
						}
						id := activeIDSig.Peek()
						if id == "" && filterActiveSig.Peek() {
							fs := filteredMemo.Peek()
							if len(fs.enabledIDs) > 0 {
								id = fs.enabledIDs[0]
							}
						}
						if id != "" {
							confirmID(id)
						}
						return true
					}
					return false
				})
			})

			mountSelectClear(c, frame, ro, writable, dis, tokens, hasSelection, func() {
				if multi {
					updated, _ := pickercore.ClearIDs(multiple.Peek())
					multiple.Set(updated)
				} else if single != nil {
					single.Set("")
				}
				clearQuery()
				openSig.Set(false)
				filterActiveSig.Set(false)
				activeIDSig.Set("")
				ps.releasePopup()
			})

			mountSelectDisclosure(ro, openSig, writable, tokens, dis, func() {
				if !alive || !writable || dis.Peek() {
					return
				}
				if openSig.Peek() {
					closeAndDiscard()
				} else {
					openWith(false, 0)
				}
				if in != nil && in.Valid() {
					in.Focus()
				}
			})
		})

		frame.OnClick(func() {
			if !alive || !writable || dis.Peek() || dis.syncNow() {
				return
			}
			if in != nil && in.Valid() {
				in.Focus()
			}
			if !openSig.Peek() {
				openWith(false, 0)
			}
		})

		// Sync ARIA ActiveDescendant onto the combobox input.
		ui.Effect(func() {
			id := activeIDSig.Get()
			open := openSig.Get()
			if in == nil || !in.Valid() {
				return
			}
			if open && id != "" {
				if row, ok := rowEls[id]; ok && row.Valid() {
					in.ActiveDescendant(row)
					return
				}
			}
			in.ActiveDescendant(ui.Element{})
		})

		maxHeightMemo := selectPopupMaxHeightMemo(frame, ro, anchorLayout, winSize)

		ui.Show(openSig, func() {
			available = overlay.WatchAnchorWith(frame, overlay.WatchAnchorOptions{
				Open:     openSig,
				Disabled: dis,
				Discard: func() {
					openSig.Set(false)
					filterActiveSig.Set(false)
					activeIDSig.Set("")
					ps.releasePopup()
					clearQuery()
					releasePopupFocus(c, ui.Untrack(frame.FocusWithin) || (panelEl.Valid() && ui.Untrack(panelEl.FocusWithin)))
				},
			})
			ui.OnCleanup(func() { available = nil })

			ui.AttachTo(frame, selectPlacementToUI(ro.placement), func(panel ui.Element) {
				panelEl = panel
				rowEls = make(map[string]ui.Element)
				if in != nil && in.Valid() {
					in.Controls(panel)
				}
				ui.OnCleanup(func() {
					if panelEl == panel {
						panelEl = ui.Element{}
					}
					rowEls = nil
					if in != nil && in.Valid() {
						in.ActiveDescendant(ui.Element{})
					}
				})

				panel.Role(ui.RoleListBox).
					Multiselectable(multi).
					KeepFocus()
				mount.BindLabel(panel, ro.label)
				styleSelectPopupPanel(panel, frame, ro, tokens, dirReader, anchorLayout, winSize)

				panel.OnPointerMove(func(x, y float32) {
					ptrGate.MoveWithin(x, y, 0)
				})

				panel.OnPressOutside(func() {
					if alive && openSig.Peek() && !dis.pressedIn() {
						closeAndDiscard()
					}
				})

				panel.OverlayShortcut(0, ui.KeyEscape, func() {
					if !alive || !openSig.Peek() {
						return
					}
					if (preedit != nil && preedit.Marked()) || (in != nil && in.Valid() && ui.Untrack(in.Composing)) {
						return
					}
					closeAndDiscard()
					if in != nil && in.Valid() {
						in.Focus()
					}
				})

				panel.OnFocusLeave(func() {
					if !alive || !openSig.Peek() {
						return
					}
					if in != nil && in.Valid() && ui.Untrack(in.Element.Focused) {
						return
					}
					if frame.Valid() && ui.Untrack(frame.FocusWithin) {
						return
					}
					closeAndDiscard()
				})

				ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(maxHeightMemo.Get)).Children(func() {
					ui.DynamicOn(func() bool {
						return ro.hasStatus()
					}, func(hasStatus bool) {
						if hasStatus {
							mountSelectStatus(c, ro, tokens)
							return
						}

						if multi {
							mountUnavailableSelectedChips(
								c,
								multiple,
								snapMemo,
								ro,
								tokens,
								dis,
								func() bool {
									if !alive || !writable || !openSig.Peek() || c.WindowHidden().Peek() || dis.Peek() || ro.hasStatusPeek() {
										return false
									}
									if available != nil && !available() {
										return false
									}
									if frame.Valid() && !frame.InView(ui.InViewOptions{}).Peek() {
										return false
									}
									if dis.syncNow() {
										openSig.Set(false)
										filterActiveSig.Set(false)
										activeIDSig.Set("")
										ps.releasePopup()
										return false
									}
									return true
								},
								func() {
									openSig.Set(true)
									if in != nil && in.Valid() {
										in.Focus()
									}
								},
							)
						}

						isSelected := selectionReader(single, multiple)
						forPopupRows(filteredMemo.Get, func(r popupDisplayRow) {
							if r.heading != "" {
								mountSelectHeading(r.heading, tokens)
								return
							}
							optID := r.id
							readChoice := selectRowChoice(snapMemo, optID)
							readSelected := isSelected(optID)
							readHighlighted := func() bool {
								return !readChoice().Disabled && activeIDSig.Get() == optID
							}

							item := ui.Row().Role(ui.RoleOption).KeepFocus()
							item.Checked(readSelected)
							item.AccessSelected(readSelected)

							rowEls[optID] = item
							if activeIDSig.Peek() == optID && in != nil && in.Valid() {
								in.ActiveDescendant(item)
							}
							ui.OnCleanup(func() {
								if rowEls != nil && rowEls[optID] == item {
									delete(rowEls, optID)
								}
							})

							allowClick := styleSelectOptionRow(
								item,
								readChoice,
								readSelected,
								multi,
								minimal,
								readHighlighted,
								func() bool { return snapMemo.Get().index.ReserveIcon },
								func() searchmatch.Query { return filteredMemo.Get().smQuery },
								visuals,
								nil,
								nil,
							)

							item.OnHover(func(inHover bool) {
								if !inHover || !alive || !ptrGate.Moved() {
									return
								}
								if !readers.UntrackValue(readChoice).Disabled && activeIDSig.Peek() != optID {
									activeIDSig.Set(optID)
								}
							})

							item.OnClick(func() {
								if !alive || readers.UntrackValue(readChoice).Disabled || !allowClick() {
									return
								}
								if dis.syncNow() {
									openSig.Set(false)
									filterActiveSig.Set(false)
									activeIDSig.Set("")
									ps.releasePopup()
									return
								}
								confirmID(optID)
							})
						})

						ui.Show(func() bool { return len(filteredMemo.Get().keys) == 0 }, func() {
							ui.Text(i18n.Live(c, "selectEmpty")).Style(s.Padding(8, 12), paintutil.MutedText(tokens))
						})
					})
				})
			})
		})
	})
}

func mountUnavailableSelectedChips(
	c *ui.Context,
	multiple *ui.Signal[[]string],
	snapMemo *ui.Memo[*selectSnapshot],
	ro *resolvedSelectOpts,
	tokens ui.Reader[*theme.Tokens],
	dis *pickerDisabled,
	canAct func() bool,
	onRemoved func(),
) {
	if multiple == nil {
		return
	}
	var scratch pickercore.IndexScratch
	unavailMemo := ui.NewMemo(func() *[]string {
		snap := snapMemo.Get()
		ids := snap.index.UnavailableSelected(multiple.Get(), &scratch)
		return &ids
	})

	ui.Show(func() bool { return len(*unavailMemo.Get()) > 0 }, func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
			ui.Row().
				Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(4), s.Padding(4, 8), s.Align(s.Center)).
				Children(func() {
					mount.ForStrings(func() []string { return *unavailMemo.Get() }, func(id string) {
						readLabel := func() string {
							return selectLabel(snapMemo.Get(), id, ro.readMissing(), true).text
						}
						chip := tag.Tag(readLabel, tag.Options{
							Borderless: true,
							CloseLabel: func() string {
								return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectRemove", map[string]any{"label": readLabel()})
							},
							OnClose: func() {
								if canAct == nil || !canAct() {
									return
								}
								if updated, removed := pickercore.RemoveID(multiple.Peek(), id); removed {
									multiple.Set(updated)
									if onRemoved != nil {
										onRemoved()
									}
									ro.notifyChange()
								}
							},
						}).Disabled(func() bool { return dis.Get() || ro.hasStatus() })
						chip.Style(s.Height(treeMultiChipHeight)).Tooltip(readLabel)
						styleSelectChip(chip, tokens)
					})
				})
			divider.Divider(divider.Options{Hairline: true, Decorative: true}).Style(s.Margin(2, 0, 4, 0))
		})
	})
}
