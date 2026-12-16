package picker

import (
	"math"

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

	var readSelected func() string
	if !multi && single != nil {
		readSelected = single.Peek
	}
	nav := newComboNav(c, writable, readSelected)
	ps := &pickerScratch{}

	clearQuery := func() {
		if ro.query != nil && ro.query.Peek() != "" {
			ro.query.Set("")
		}
	}

	closeKeepQuery := func() bool {
		wasOpen := nav.close()
		ps.releasePopup()
		return wasOpen
	}

	closeAndDiscard := func() {
		if closeKeepQuery() {
			clearQuery()
		}
	}

	ui.OnCleanup(func() {
		wasOpen := nav.openSig.Peek()
		nav.cleanup()
		if wasOpen {
			clearQuery()
		}
		ps.releasePopup()
	})

	return pickerField(ro, writable, nav.openSig, func(frame ui.Element, dis *pickerDisabled, tokens ui.Reader[*theme.Tokens]) {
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
			if !nav.openSig.Get() || ro.hasStatus() {
				return &popupSnapshot{}
			}
			snap := snapMemo.Get()
			cat := snap.index.Catalog
			unique := snap.popupIndices(ps)
			var q pickercore.Query
			var qt string
			if nav.filterActive.Get() && ro.query != nil {
				qt = ro.query.Get()
				q = ps.queryCache.Compile(qt)
			} else {
				ps.queryCache.Clear()
			}
			filtered := pickercore.FilterOptions(cat, unique, q, &ps.scratch)
			return buildPopupSnapshot(cat, filtered, q, qt)
		}, samePopupSnapshot)
		nav.dis, nav.filtered = dis, filteredMemo

		confirmID := func(id string) {
			if !nav.alive || !writable || id == "" {
				return
			}
			if dis.syncNow() {
				closeKeepQuery()
				return
			}
			if !nav.openSig.Peek() || c.WindowHidden().Peek() || dis.Peek() || ro.hasStatusPeek() {
				return
			}
			if available != nil && !available() {
				return
			}
			if frame.Valid() && !frame.InView(ui.InViewOptions{}).Peek() {
				return
			}
			if nav.in != nil && !mount.FocusedEnabled(nav.in.Element, dis) {
				closeAndDiscard()
				return
			}
			live := readers.UntrackValue(readRaw)
			cat := selectOptionCatalog(live)
			if _, ok := pickercore.ValidateEnabledChoice(cat, id); !ok {
				return
			}
			clearQuery()
			nav.filterActive.Set(false)
			ps.queryCache.Clear()
			if multi {
				multiple.Set(pickercore.ToggleID(multiple.Peek(), id))
				// Pin highlight on the toggled row until pointer moves or user arrows away.
				nav.pinActive(id)
				nav.openSig.Set(true)
				if nav.in != nil && nav.in.Valid() {
					nav.in.Focus()
				}
				ro.notifyChange()
				return
			}
			closeKeepQuery()
			if single.Peek() != id {
				single.Set(id)
				ro.notifyChange()
			}
		}

		nav.watchEnabled()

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

				ownerBox, in := input.QueryEditor(ro.query, input.QueryOptions{
					OnEdit: func(_ string) {
						if !nav.alive || !writable || dis.Peek() || dis.syncNow() {
							return
						}
						if nav.in != nil && nav.in.Valid() && ui.Untrack(nav.in.Element.Focused) {
							nav.open(true, 1)
						}
					},
				})
				hub := overlay.NewInputHub()
				ownerBox.ObserveInput(func(ev ui.InputEvent) {
					hub.Dispatch(ev)
				})
				preedit := overlay.TrackPreeditOn(in, hub, nil)
				nav.in, nav.preedit = in, preedit
				ui.Watch(preedit.MarkedReader().Get, func(on, _ bool) {
					if nav.alive && composingSig.Peek() != on {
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
					Expanded(nav.openSig).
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
					if !nav.alive || !writable || dis.Peek() || dis.syncNow() {
						return
					}
					if !nav.openSig.Peek() {
						nav.open(false, 0)
					}
				})

				in.Element.OnFocus(func(on bool) {
					if !nav.alive || on {
						return
					}
					if nav.openSig.Peek() {
						// Keep popup open if focus moved to an element inside the popup
						// (e.g., an unavailable-selected chip's remove button).
						if nav.panel.Valid() && ui.Untrack(nav.panel.FocusWithin) {
							return
						}
						closeAndDiscard()
					}
				})

				nav.bindKeys(closeAndDiscard, confirmID)
			})

			mountSelectClear(c, frame, ro, writable, dis, tokens, hasSelection, func() {
				if multi {
					updated, _ := pickercore.ClearIDs(multiple.Peek())
					multiple.Set(updated)
				} else if single != nil {
					single.Set("")
				}
				clearQuery()
				closeKeepQuery()
			})

			mountSelectDisclosure(ro, nav.openSig, writable, tokens, dis, func() {
				if !nav.alive || !writable || dis.Peek() {
					return
				}
				if nav.openSig.Peek() {
					closeAndDiscard()
				} else {
					nav.open(false, 0)
				}
				if nav.in != nil && nav.in.Valid() {
					nav.in.Focus()
				}
			})
		})

		frame.OnClick(func() {
			if !nav.alive || !writable || dis.Peek() || dis.syncNow() {
				return
			}
			if nav.in != nil && nav.in.Valid() {
				nav.in.Focus()
			}
			if !nav.openSig.Peek() {
				nav.open(false, 0)
			}
		})

		nav.bindActiveDescendant()

		maxHeightMemo := selectPopupMaxHeightMemo(frame, ro, anchorLayout, winSize)

		ui.Show(nav.openSig, func() {
			available = overlay.WatchAnchorWith(frame, overlay.WatchAnchorOptions{
				Open:     nav.openSig,
				Disabled: dis,
				Discard: func() {
					closeKeepQuery()
					clearQuery()
					releasePopupFocus(c, ui.Untrack(frame.FocusWithin) || (nav.panel.Valid() && ui.Untrack(nav.panel.FocusWithin)))
				},
			})
			ui.OnCleanup(func() { available = nil })

			ui.AttachTo(frame, selectPlacementToUI(ro.placement), func(panel ui.Element) {
				nav.bindPanel(panel)

				panel.Role(ui.RoleListBox).
					Multiselectable(multi).
					KeepFocus()
				mount.BindLabel(panel, ro.label)
				styleSelectPopupPanel(panel, frame, ro, tokens, dirReader, anchorLayout, winSize)

				panel.OnPressOutside(func() {
					if nav.alive && nav.openSig.Peek() && !dis.pressedIn() {
						closeAndDiscard()
					}
				})

				panel.OverlayShortcut(0, ui.KeyEscape, func() {
					if !nav.alive || !nav.openSig.Peek() || nav.composing() {
						return
					}
					closeAndDiscard()
					if nav.in != nil && nav.in.Valid() {
						nav.in.Focus()
					}
				})

				panel.OnFocusLeave(func() {
					if !nav.alive || !nav.openSig.Peek() {
						return
					}
					if nav.in != nil && nav.in.Valid() && ui.Untrack(nav.in.Element.Focused) {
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
									if !nav.alive || !writable || !nav.openSig.Peek() || c.WindowHidden().Peek() || dis.Peek() || ro.hasStatusPeek() {
										return false
									}
									if available != nil && !available() {
										return false
									}
									if frame.Valid() && !frame.InView(ui.InViewOptions{}).Peek() {
										return false
									}
									if dis.syncNow() {
										closeKeepQuery()
										return false
									}
									return true
								},
								func() {
									nav.openSig.Set(true)
									if nav.in != nil && nav.in.Valid() {
										nav.in.Focus()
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
								return !readChoice().Disabled && nav.activeID.Get() == optID
							}

							item := ui.Row().Role(ui.RoleOption).KeepFocus()
							item.Checked(readSelected)
							item.AccessSelected(readSelected)
							nav.bindRow(optID, item)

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
								if inHover && nav.canHover() && !readers.UntrackValue(readChoice).Disabled {
									nav.activeID.Set(optID)
								}
							})

							item.OnClick(func() {
								if !nav.alive || readers.UntrackValue(readChoice).Disabled || !allowClick() {
									return
								}
								if dis.syncNow() {
									closeKeepQuery()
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
