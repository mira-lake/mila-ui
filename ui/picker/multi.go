package picker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/input"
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
	if selected != nil {
		ro.virtualList = &multiListHooks
		ro.mountUnavailable = mountUnavailableChips
	}
	if o.Removable {
		ro.mountChips = mountSelectedChips
	}
	snapMemo, readRaw := newSelectSnapshotMemo(choices)
	writable := selected != nil

	if ro.query != nil && ro.popupSearch {
		return selectPopupSearch(nil, selected, snapMemo, readRaw, &ro, writable)
	}
	return selectCombo(nil, selected, snapMemo, readRaw, &ro, writable)
}

func selectCombo(
	single *ui.Signal[string],
	multiple *ui.Signal[[]string],
	snapMemo *ui.Memo[*selectSnapshot],
	readRaw func() []SelectOption,
	ro *resolvedSelectOpts,
	writable bool,
) ui.Element {
	c := ui.Current()
	winSize := c.Size()
	multi := multiple != nil
	removable := ro.mountChips != nil
	minimal := ro.variant == SelectMinimal

	var readSelected func() string
	if !multi && single != nil {
		readSelected = single.Peek
	}
	nav := newComboNav(c, writable, readSelected)
	if ro.virtualList != nil {
		nav.vscroll = ro.virtualList.newScroll()
	}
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
			if !nav.openSig.Get() {
				return &popupSnapshot{}
			}
			if ro.hasStatus() {
				// Preserve the query at suspension to distinguish restoration
				// from a new query issued while the list was hidden.
				out := &popupSnapshot{suppressed: true}
				if ro.query != nil {
					out.query = ps.queryCache.Compile(ro.query.Peek())
				}
				return out
			}
			snap := snapMemo.Get()
			cat := snap.index.Catalog
			unique := snap.popupIndices(ps)
			var q pickercore.Query
			var qt string
			if ro.query != nil {
				qt = ro.query.Get()
				q = ps.queryCache.Compile(qt)
			} else {
				ps.queryCache.Clear()
			}
			filtered := pickercore.FilterOptions(cat, unique, q, &ps.scratch)
			out := buildPopupSnapshot(cat, filtered, q, qt)
			out.uniqueCount = len(unique)
			return out
		}, samePopupSnapshot)
		nav.dis, nav.filtered = dis, filteredMemo

		canCommit := func() bool {
			if !nav.alive || !writable {
				return false
			}
			if dis.syncNow() {
				if nav.alive {
					closeKeepQuery()
				}
				return false
			}
			a := dis.gate.Peek()
			return nav.alive && nav.openSig.Peek() && !a.Hidden && !dis.Peek() && !ro.hasStatusPeek() && (available == nil || available()) && frame.Valid() && a.InView
		}
		confirmID := func(id string, source ui.Element) {
			if id == "" || !canCommit() {
				return
			}
			if source.Valid() && source == nav.panel && ui.Untrack(source.FocusWithin) && nav.in != nil && nav.in.Valid() {
				nav.in.Focus()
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
			expandResults := ro.query != nil && ro.query.Peek() != ""
			clearQuery()
			nav.filterActive.Set(false)
			ps.queryCache.Clear()
			if multi {
				multiple.Set(pickercore.ToggleID(multiple.Peek(), id))
				// Preserve the pointer baseline for the first move after confirmation.
				nav.skipNextMove = false
				nav.activeID.Set(id)
				if expandResults {
					nav.requestScroll(id)
				}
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
			inlineSearch := ro.query != nil && !removable
			inlineMultiSearch := multi && inlineSearch
			openSearch := ui.NewMemo(func() bool {
				return inlineSearch && (nav.openSig.Get() || composingSig.Get())
			})
			var selectedCountMemo *ui.Memo[int]
			if inlineMultiSearch {
				selectedCountMemo = ui.NewMemo(func() int {
					return len(multiple.Get())
				})
			}
			showOpenCount := ui.NewMemo(func() bool {
				return inlineMultiSearch && openSearch.Get() && selectedCountMemo.Get() > 0
			})
			compactEditorMemo := ui.NewMemo(func() bool {
				if !minimal || !hasSelection.Get() || readQueryText() != "" || openSearch.Get() {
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
					s.Dynamic(func() s.Attr {
						insetStart, insetEnd := float32(8), float32(6)
						if removable && hasSelection.Get() {
							insetStart = 4
						}
						if ro.flushLeading {
							insetStart = 0
						}
						if showOpenCount.Get() {
							insetEnd = 4
						} else if !multi && compactEditorMemo.Get() && !composingSig.Get() {
							insetEnd = 0
						}
						return s.Of(
							s.PaddingStart(insetStart),
							s.PaddingEnd(insetEnd),
							s.Wrap(multi && !showOpenCount.Get()),
						)
					}),
				)
			} else {
				values.Style(
					s.MinWidth(0),
					s.Grow(1),
					s.Gap(6),
					s.Padding(4, 0, 4, 0),
					s.PaddingStart(12),
					s.Align(s.Center),
					s.Dynamic(func() s.Attr {
						if showOpenCount.Get() {
							return s.Of(s.PaddingEnd(0), s.Wrap(false))
						}
						return s.Of(s.PaddingEnd(12), s.Wrap(true))
					}),
				)
			}
			values.Children(func() {
				// Selected chips (when Removable) or inline summary text.
				if removable {
					ro.mountChips(summaryMemo, snapMemo, ro, tokens, nil)
				} else {
					ui.Show(func() bool {
						if !hasSelection.Get() || readQueryText() != "" || openSearch.Get() {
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
									KeepFocus().
									AccessHidden(true)
							})
						}
						fontSizeAttr := paintutil.BodySize(tokens)
						if minimal {
							fontSizeAttr = paintutil.LabelSize(tokens)
						}
						summaryText := ui.Text(func() string { return summaryMemo.Get().value.text }).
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
							KeepFocus().
							AccessHidden(true)
						if minimal && !multi {
							summaryText.TooltipTruncated()
						}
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
				mount.ObserveInput(ownerBox, func(ev ui.InputEvent) {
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
					if !hasSelection.Get() {
						return ro.placeholderText(c)
					}
					if openSearch.Get() {
						if !multi {
							return summaryMemo.Get().value.text
						}
						return ro.searchPlaceholderText(c)
					}
					return ""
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
					ownerBox.Style(
						s.MinWidth(0),
						s.MaxWidth(s.Percent(100)),
						s.Dynamic(func() s.Attr {
							if compactEditorMemo.Get() && !composingSig.Get() {
								return s.NoShrink(true)
							}
							return s.Shrink(1)
						}),
					)
					var widthMeasure, floorMeasure textmeasure.Single
					in.Style(
						s.Height(24),
						s.Padding(0),
						paintutil.LabelSize(tokens),
						paintutil.EditorInk(tokens),
						s.MinWidth(0),
						s.MaxWidth(s.Percent(100)),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							composing := preedit.MarkedReader().Get()
							if compactEditorMemo.Get() && !composing {
								widthMeasure = textmeasure.Single{}
								floorMeasure = textmeasure.Single{}
								return s.Of(s.Width(2), s.NoShrink(true), s.CaretWidth(-1))
							}
							q := readQueryText()
							display := q
							if display == "" && !composing {
								switch {
								case !hasSelection.Get():
									display = ro.placeholderText(c)
								case !multi && openSearch.Get():
									display = summaryMemo.Get().value.text
								case inlineMultiSearch && openSearch.Get():
									display = ro.searchPlaceholderText(c)
								}
							}
							tw := widthMeasure.MeasureIn(c, textmeasure.Key{
								Font: tok.Typography.UIFont,
								Size: tok.Typography.Label,
								Text: display,
							})
							// Keep the same fractional advance as the resting summary.
							target := tw + 2
							if composing || q != "" || (multi && frame.FocusWithin()) {
								floor := float32(72)
								if !multi && openSearch.Get() && hasSelection.Get() {
									pw := floorMeasure.MeasureIn(c, textmeasure.Key{
										Font: tok.Typography.UIFont,
										Size: tok.Typography.Label,
										Text: summaryMemo.Get().value.text,
									})
									summaryFloor := pw + 2
									if composing {
										floor = max(floor, summaryFloor)
									} else {
										floor = summaryFloor
									}
								}
								target = max(tw+6, floor)
							}
							return s.Of(s.Width(target), s.CaretWidth(0))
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

				if inlineMultiSearch {
					ui.Show(showOpenCount, func() {
						ui.Text(func() string {
							count := selectedCountMemo.Get()
							if count <= 0 {
								return ""
							}
							return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectSelectedCount", map[string]any{"count": count})
						}).Style(
							paintutil.CaptionSize(tokens),
							s.FontWeight(s.Medium),
							s.FontFeatures("tnum"),
							s.SingleLine(true),
							s.Ellipsis("…"),
							s.MinWidth(0),
							// Only the minimal editor sizes itself to the full query.
							// Let it shrink first while reserving space for typing.
							s.NoShrink(minimal),
							s.MaxWidth(s.Percent(60)),
							s.TextColor(func() s.Color {
								tok := tokens.Get()
								if !writable || dis.Get() {
									return tok.Disabled.Text
								}
								return selectRowSupportingInk(tok, tok.Selection.Surface)
							}),
						).KeepFocus().AccessHidden(true)
					})
				}

				in.Element.OnClick(func() {
					if !nav.alive || !writable || dis.Peek() || dis.syncNow() {
						return
					}
					if !ui.Untrack(in.Element.Focused) {
						in.Element.Focus()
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
						if dis.deferBlur(nav.panel, func() {
							if !nav.alive || !nav.openSig.Peek() {
								return
							}
							if nav.in != nil && nav.in.Valid() && ui.Untrack(nav.in.Element.Focused) {
								return
							}
							if nav.panel.Valid() && ui.Untrack(nav.panel.FocusWithin) {
								return
							}
							closeAndDiscard()
						}) {
							return
						}
						closeAndDiscard()
					}
				})

				nav.bindKeys(closeAndDiscard, func(id string) { confirmID(id, ui.Element{}) })
			})

			var getClearEl func() ui.Element
			getClearEl = mountSelectClear(c, ro, writable, dis, tokens, hasSelection, nav.openSig, func() {
				var wasFocused, focusVis bool
				if getClearEl != nil {
					if clr := getClearEl(); clr.Valid() {
						wasFocused = ui.Untrack(clr.Focused)
						focusVis = ui.Untrack(clr.FocusVisible)
					}
				}
				if multi {
					updated, _ := pickercore.ClearIDs(multiple.Peek())
					multiple.Set(updated)
				} else if single != nil {
					single.Set("")
				}
				clearQuery()
				closeKeepQuery()
				if wasFocused && nav.in != nil && nav.in.Valid() && !dis.Peek() {
					nav.in.Element.Focus(ui.FocusOptions{FocusVisible: focusVis})
				}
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

		frame.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerPress && ev.Button == 0 && nav.alive && writable && !dis.Peek() && nav.openSig.Peek() && nav.in != nil && nav.in.Valid() {
				nav.in.Focus()
			}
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
				nav.bindPanel(panel, func(id string) bool {
					choice, ok := snapMemo.Peek().option(id)
					return ok && !choice.Disabled
				})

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
					if dis.deferBlur(panel, func() {
						if !nav.alive || nav.panel != panel || !nav.openSig.Peek() {
							return
						}
						if nav.in != nil && nav.in.Valid() && ui.Untrack(nav.in.Element.Focused) {
							return
						}
						if frame.Valid() && ui.Untrack(frame.FocusWithin) {
							return
						}
						closeAndDiscard()
					}) {
						return
					}
					closeAndDiscard()
				})

				rowHost := popupListHost{
					single:   single,
					multiple: multiple,
					snapMemo: snapMemo,
					readSnap: filteredMemo.Get,
					ro:       ro,
					dis:      dis,
					visuals:  visuals,
					activeID: nav.activeID,
					bindRow:  func(id string, item ui.Element) { nav.bindRow(id, item) },
					onClick: func(optID string, readChoice func() SelectOption, allowClick func() bool) {
						if !nav.alive || readers.UntrackValue(readChoice).Disabled || !allowClick() {
							return
						}
						confirmID(optID, panel)
					},
					canActUnavail: canCommit,
					onUnavailRemoved: func() {
						nav.openSig.Set(true)
						if nav.in != nil && nav.in.Valid() {
							nav.in.Focus()
						}
					},
				}

				var sess multiPopupSession
				ui.DynamicOn(func() uint8 {
					return sess.contentKind(ro, filteredMemo.Get, nav.activeID.Peek(), nav.rowEls)
				}, func(kind uint8) {
					if kind == popupContentVirtual {
						ro.virtualList.mount(&rowHost, &sess, nav.vscroll, maxHeightMemo.Get)
						return
					}

					sv := ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(maxHeightMemo.Get))
					if kind == popupContentEager {
						sess.bindEager(sv, filteredMemo.Peek().query)
					}
					sv.Children(func() {
						if kind == popupContentStatus {
							mountSelectStatus(c, ro, tokens)
							return
						}
						rowHost.mountEagerRows()
					})
				})
			})
		})
	})
}
