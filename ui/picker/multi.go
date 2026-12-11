package picker

import (
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/divider"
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
	ro := resolveSelectOpts(o.SelectOptions)
	readRemovable, _, _ := boolOpt(o.Removable, o.RemovableFunc)
	snapMemo, readRaw := newSelectSnapshotMemo(choices)
	writable := selected != nil

	usePopupSearch := func() bool {
		return ro.readQuery() != nil && ro.readPopupSearch()
	}

	if o.QueryFunc == nil && o.PopupSearchFunc == nil {
		if usePopupSearch() {
			return selectPopupSearch(nil, selected, snapMemo, readRaw, &ro, readRemovable, writable)
		}
		return selectCombo(nil, selected, snapMemo, readRaw, &ro, readRemovable, writable)
	}

	host := ui.Box().Style(s.MinWidth(0), s.Width(s.Fill))
	popupMode := ui.NewMemo(usePopupSearch)
	host.Children(func() {
		ui.DynamicOn(popupMode.Get, func(popup bool) {
			if popup {
				selectPopupSearch(nil, selected, snapMemo, readRaw, &ro, readRemovable, writable)
				return
			}
			selectCombo(nil, selected, snapMemo, readRaw, &ro, readRemovable, writable)
		})
	})
	return host
}

func selectCombo(
	single *ui.Signal[string],
	multiple *ui.Signal[[]string],
	snapMemo *ui.Memo[selectSnapshot],
	readRaw func() []SelectOption,
	ro *resolvedSelectOpts,
	readRemovable func() bool,
	writable bool,
) ui.Element {
	c := ui.Current()
	winSize := c.Size()
	multi := multiple != nil
	alive := true

	readIDs := func() []string {
		if multiple != nil {
			return multiple.Get()
		}
		if single != nil {
			if id := single.Get(); id != "" {
				return []string{id}
			}
		}
		return nil
	}

	openSig := ui.NewSignal(false).OwnedWrite()
	filterActiveSig := ui.NewSignal(false).OwnedWrite()
	activeIDSig := ui.NewSignal("").OwnedWrite()
	ps := &pickerScratch{}

	var editor *swappableQueryEditor
	var panelEl ui.Element
	var rowEls map[string]ui.Element
	var ptrMoved bool
	var lastPtrX, lastPtrY float32
	var hasPtrSample bool

	closeAndDiscard := func() {
		wasOpen := openSig.Peek()
		openSig.Set(false)
		filterActiveSig.Set(false)
		activeIDSig.Set("")
		ps.releasePopup()
		if wasOpen && editor != nil {
			editor.ClearBoundOwner()
		}
	}

	ui.OnCleanup(func() {
		alive = false
		if openSig.Peek() && editor != nil {
			editor.ClearBoundOwner()
		}
		ps.close()
		rowEls = nil
	})

	return selectFieldMount(ro, writable, openSig, func(outer, frame ui.Element, probe *disabledProbe, tokens ui.Reader[*theme.Tokens]) {
		dirReader := watchElementDirection(c, frame)
		disReader := boolReaderFunc{
			get:  func() bool { return !writable || ro.readDisabled() || probe.Get() },
			peek: func() bool { return !writable || ui.Untrack(ro.readDisabled) || probe.Peek() },
		}
		anchorLayout := overlay.WatchAnchorLayoutWith(ui.NewSignal(frame), disReader)
		var available func() bool
		composingSig := ui.NewSignal(false).OwnedWrite()
		readQueryText := func() string {
			if q := ro.readQuery(); q != nil {
				return q.Get()
			}
			return ""
		}

		type summarySnap struct {
			summary selectValueLabel
			tags    []pickercore.SummaryItem
			ids     []string
		}
		summaryMemo := ui.NewMemoFunc(func() summarySnap {
			snap := snapMemo.Get()
			ids := readIDs()
			var scratch pickercore.IndexScratch
			cat := selectOptionCatalog(snap.list)
			sum, tags := selectSummary(ids, snap.list, cat, nil, ro.readMissing(), readRemovable(), &scratch)
			return summarySnap{
				summary: sum,
				tags:    slices.Clone(tags),
				ids:     slices.Clone(ids),
			}
		}, func(a, b summarySnap) bool {
			return a.summary == b.summary &&
				slices.Equal(a.ids, b.ids) &&
				slices.Equal(a.tags, b.tags)
		})

		hasSelection := ui.NewMemo(func() bool {
			return len(summaryMemo.Get().ids) > 0
		})

		type filteredSnap struct {
			rows        []popupDisplayRow
			enabledIDs  []string
			reserveIcon bool
			query       pickercore.Query
		}
		filteredMemo := ui.NewMemoFunc(func() filteredSnap {
			if !openSig.Get() || ro.readLoading() || ro.readError() != "" {
				return filteredSnap{}
			}
			snap := snapMemo.Get()
			cat := ps.bind(snap.list)
			unique := pickercore.UniqueIndices(cat, &ps.scratch)
			var q pickercore.Query
			if filterActiveSig.Get() && editor != nil {
				q = ps.queryCache.Compile(editor.Text())
			} else {
				ps.queryCache.Clear()
			}
			filtered := pickercore.FilterOptions(cat, unique, q, &ps.scratch)
			enabled := make([]string, 0, len(filtered))
			for _, idx := range filtered {
				if !snap.list[idx].Disabled {
					enabled = append(enabled, snap.list[idx].ID)
				}
			}
			return filteredSnap{
				rows:        buildPopupDisplayRows(snap.list, filtered),
				enabledIDs:  enabled,
				reserveIcon: hasAnySelectIcon(snap.list, unique),
				query:       q,
			}
		}, func(a, b filteredSnap) bool {
			return a.reserveIcon == b.reserveIcon &&
				a.query.Empty() == b.query.Empty() &&
				slices.Equal(a.enabledIDs, b.enabledIDs) &&
				popupDisplayRowsEqual(a.rows, b.rows)
		})

		pickInitialHighlight := func(dir int) string {
			fs := filteredMemo.Peek()
			if len(fs.enabledIDs) == 0 {
				return ""
			}
			if dir == 0 {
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
			if !alive || !writable || disReader.Peek() || c.WindowHidden().Peek() {
				return
			}
			filterActiveSig.Set(filtering)
			ptrMoved = false
			hasPtrSample = false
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
			ptrMoved = false
			hasPtrSample = false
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
			if !openSig.Peek() || c.WindowHidden().Peek() || disReader.Peek() || probe.IsDisabledSync() || ui.Untrack(ro.readLoading) || ui.Untrack(ro.readError) != "" {
				if probe.IsDisabledSync() {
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
			if editor != nil && editor.input != nil && !checkFocusedEnabled(editor.input.Element, probe) {
				closeAndDiscard()
				return
			}
			live := ui.Untrack(readRaw)
			cat := selectOptionCatalog(live)
			if _, ok := pickercore.ValidateEnabledChoice(cat, id); !ok {
				return
			}
			if editor != nil {
				editor.ClearBoundOwner()
			}
			filterActiveSig.Set(false)
			ps.queryCache.Clear()
			if multi {
				multiple.Set(pickercore.ToggleID(multiple.Peek(), id))
				// Pin highlight on the toggled row until pointer moves or user arrows away.
				ptrMoved = false
				hasPtrSample = false
				activeIDSig.Set(id)
				openSig.Set(true)
				if editor != nil && editor.input != nil && editor.input.Valid() {
					editor.input.Focus()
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
		ui.WatchFunc(func() []string {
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
				if ro.readVariant() != SelectMinimal {
					return false
				}
				hasSel := hasSelection.Get()
				if !hasSel {
					return false
				}
				if readQueryText() != "" {
					return false
				}
				if !multi {
					return true
				}
				return !frame.FocusWithin()
			})

			values := ui.Row()
			values.Style(s.Dynamic(func() s.Attr {
				variant := ro.readVariant()
				vertical, insetStart, insetEnd, gap := float32(4), float32(12), float32(12), float32(6)
				composing := composingSig.Get()
				compactSingle := variant == SelectMinimal && !multi && hasSelection.Get() && readQueryText() == ""
				if variant == SelectMinimal {
					vertical, insetStart, insetEnd = 0, 8, 6
					if readRemovable() && hasSelection.Get() {
						insetStart = 4
					}
					if ro.readFlushLeading() {
						insetStart = 0
					}
					if compactSingle && !composing {
						insetEnd = 0
					}
				}
				wrap := variant != SelectMinimal || multi
				return s.Of(
					s.MinWidth(0),
					s.Grow(1),
					s.Gap(gap),
					s.Padding(vertical, 0, vertical, 0),
					s.PaddingStart(insetStart),
					s.PaddingEnd(insetEnd),
					s.Align(s.Center),
					s.Wrap(wrap),
				)
			}))
			values.Tooltip(func() string {
				if ro.readVariant() == SelectMinimal && !multi && readQueryText() == "" && !composingSig.Get() {
					return summaryMemo.Get().summary.text
				}
				return ""
			})

			values.Children(func() {
				// Selected chips (when Removable) or inline summary text.
				chipMode := ui.NewMemo(func() int {
					if readRemovable() {
						return 1
					}
					return 2
				})
				ui.DynamicOn(chipMode.Get, func(mode int) {
					if mode == 1 {
						tagIDs := ui.NewMemoFunc(func() []string {
							tags := summaryMemo.Get().tags
							out := make([]string, 0, len(tags))
							for i := range tags {
								if tags[i].Label != "" {
									out = append(out, tags[i].ID)
								}
							}
							return out
						}, slices.Equal)
						ui.For(tagIDs, func(id string) string { return id }, func(id string) {
							readItem := func() (pickercore.SummaryItem, *ui.SVG) {
								ss := summaryMemo.Get()
								snap := snapMemo.Get()
								for i := range ss.tags {
									if ss.tags[i].ID == id {
										var glyph *ui.SVG
										if idx := ss.tags[i].Index; idx >= 0 && idx < len(snap.list) {
											glyph = snap.list[idx].Icon
										}
										return ss.tags[i], glyph
									}
								}
								return pickercore.SummaryItem{ID: id}, nil
							}
							chip := tag.Tag(func() string {
								it, _ := readItem()
								return it.Label
							}, tag.Options{
								IconFunc: func() *ui.SVG {
									_, g := readItem()
									return g
								},
								Borderless: true,
							})
							chip.Style(s.Dynamic(func() s.Attr {
								h := float32(28)
								if ro.readVariant() == SelectMinimal {
									h = 24
								}
								return s.Of(s.MinHeight(h), s.Padding(0, 8))
							}))
							styleSelectChip(chip, tokens)
						})
						return
					}

					showSummary := ui.NewMemo(func() bool {
						if !hasSelection.Get() {
							return false
						}
						if readQueryText() != "" {
							return false
						}
						if ro.readVariant() == SelectMinimal && !multi && composingSig.Get() {
							return false
						}
						return true
					})
					ui.Show(showSummary, func() {
						if !multi {
							hasIcon := ui.NewMemo(func() bool { return summaryMemo.Get().summary.icon != nil })
							ui.Show(hasIcon, func() {
								ui.Icon(func() *ui.SVG { return summaryMemo.Get().summary.icon }).
									Style(s.Dynamic(func() s.Attr {
										sz := float32(16)
										if ro.readVariant() == SelectMinimal {
											sz = 14
										}
										return s.Of(s.Size(s.Px(sz), s.Px(sz)), s.NoShrink(true))
									})).
									AccessHidden(true)
							})
						}
						ui.Text(func() string { return summaryMemo.Get().summary.text }).
							Style(s.Dynamic(func() s.Attr {
								tok := *tokens.Get()
								fontSize := tok.Typography.Body
								if ro.readVariant() == SelectMinimal {
									fontSize = tok.Typography.Label
								}
								maxW := float32(75)
								if compactEditorMemo.Get() {
									maxW = 100
								}
								return s.Of(
									s.FontSize(fontSize),
									s.SingleLine(true),
									s.Ellipsis("…"),
									s.MinWidth(0),
									s.MaxWidth(s.Percent(maxW)),
									s.Shrink(1),
									s.TextColor(tok.Text.Primary),
									s.Disabled(s.TextColor(tok.Disabled.Text)),
								)
							})).
							AccessHidden(true)
					})
				})

				editor = mountSwappableQueryEditor(
					ro.readQuery,
					func(text string) {
						if !alive || !writable || disReader.Peek() || probe.IsDisabledSync() {
							return
						}
						if editor != nil && editor.input != nil && ui.Untrack(editor.input.Element.Focused) {
							openWith(true, 1)
						}
					},
					func(prev *ui.Signal[string]) {
						wasOpen := openSig.Peek()
						openSig.Set(false)
						filterActiveSig.Set(false)
						activeIDSig.Set("")
						ps.releasePopup()
						if wasOpen && prev != nil && prev.Peek() != "" {
							prev.Set("")
						}
					},
					nil,
				)
				ui.Watch(editor.ComposingReader().Get, func(on, _ bool) {
					if alive && composingSig.Peek() != on {
						composingSig.Set(on)
					}
				})

				in := editor.input
				in.AutoComplete(ui.AutoCompleteList)
				in.Placeholder(func() string {
					if hasSelection.Get() {
						return ""
					}
					return ro.placeholder(c)
				})
				in.ReadOnly(func() bool { return ro.readQuery() == nil })
				in.Role(ui.RoleComboBox).
					Expanded(openSig).
					DimDisabled(false).
					FocusRing(false)
				if ro.labelDyn {
					in.Label(ro.readLabel)
				} else if ro.initLabel != "" {
					in.Label(ro.initLabel)
				}
				in.Description(func() string { return summaryMemo.Get().summary.text }).
					Busy(ro.readLoading).
					Invalid(ro.effectiveInvalid)

				editor.ownerBox.Style(s.Dynamic(func() s.Attr {
					if ro.readVariant() == SelectMinimal {
						return s.Of(s.MinWidth(0), s.NoShrink(true))
					}
					return s.Of(s.MinWidth(36), s.Grow(1))
				}))

				var widthMeasure textmeasure.Single
				in.Style(s.Dynamic(func() s.Attr {
					tok := *tokens.Get()
					variant := ro.readVariant()
					fontSize := tok.Typography.Body
					h := float32(28)
					if variant == SelectMinimal {
						fontSize = tok.Typography.Label
						h = 24
					}
					base := s.Of(
						s.Height(h),
						s.Padding(0),
						s.FontSize(fontSize),
						s.TextColor(tok.Text.Primary),
						s.Disabled(s.TextColor(tok.Disabled.Text)),
					)
					if variant != SelectMinimal {
						return s.Of(base, s.MinWidth(36), s.Width(s.Fill), s.Grow(1))
					}
					composing := editor.ComposingReader().Get()
					compact := compactEditorMemo.Get()
					if compact && !composing {
						return s.Of(base, s.MinWidth(0), s.Width(2), s.NoShrink(true))
					}
					q := editor.Text()
					display := q
					if display == "" && !hasSelection.Get() && !composing {
						display = ro.placeholder(c)
					}
					tw := widthMeasure.MeasureIn(c, textmeasure.Key{
						Font: tok.Typography.UIFont,
						Size: fontSize,
						Text: display,
					})
					target := float32(math.Ceil(float64(tw))) + 2
					if composing || q != "" || (multi && frame.FocusWithin()) {
						target = max(float32(math.Ceil(float64(tw)))+6, 72)
					}
					return s.Of(base, s.MinWidth(0), s.Width(target))
				}))

				in.Element.OnClick(func() {
					if !alive || !writable || disReader.Peek() {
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
					if !alive || !writable || disReader.Peek() {
						return false
					}
					composing := editor.ComposingNow()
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

			mountSelectClear(c, frame, ro, writable, probe, tokens, hasSelection, func() {
				if multi {
					updated, _ := pickercore.ClearIDs(multiple.Peek())
					multiple.Set(updated)
				} else if single != nil {
					single.Set("")
				}
				if editor != nil && ui.Untrack(ro.readQuery) != nil {
					editor.SetQuiet("")
				}
				openSig.Set(false)
				filterActiveSig.Set(false)
				activeIDSig.Set("")
				ps.releasePopup()
			})

			selectAction(
				func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectOpen", nil) },
				func() *ui.SVG { return selectDiscloseIcon(openSig.Get()) },
				func() bool { return !writable || ro.readDisabled() },
				ro.readVariant,
				tokens,
				probe,
				func() {
					if !alive || !writable || disReader.Peek() {
						return
					}
					if openSig.Peek() {
						closeAndDiscard()
					} else {
						openWith(false, 0)
					}
					if editor != nil && editor.input != nil && editor.input.Valid() {
						editor.input.Focus()
					}
				},
			).TabStop(false)
		})

		var pressedInFrame bool
		frame.OnPressInside(func() {
			pressedInFrame = true
			c.Post(func() { pressedInFrame = false })
		})

		frame.OnClick(func() {
			if !alive || !writable || disReader.Peek() {
				return
			}
			if editor != nil && editor.input != nil && editor.input.Valid() {
				editor.input.Focus()
			}
			if !openSig.Peek() {
				openWith(false, 0)
			}
		})

		// Sync ARIA ActiveDescendant onto the combobox input.
		ui.Effect(func() {
			id := activeIDSig.Get()
			open := openSig.Get()
			if editor == nil || editor.input == nil || !editor.input.Valid() {
				return
			}
			if open && id != "" {
				if row, ok := rowEls[id]; ok && row.Valid() {
					editor.input.ActiveDescendant(row)
					return
				}
			}
			editor.input.ActiveDescendant(ui.Element{})
		})

		maxHeightMemo := selectPopupMaxHeightMemo(frame, ro, anchorLayout, winSize)

		mountComboPopup := func(pl SelectPlacement) {
			ui.Show(openSig, func() {
				available = overlay.WatchAnchorWith(frame, overlay.WatchAnchorOptions{
					Open:     openSig,
					Disabled: disReader,
					Discard: func() {
						openSig.Set(false)
						filterActiveSig.Set(false)
						activeIDSig.Set("")
						ps.releasePopup()
						if editor != nil && ui.Untrack(ro.readQuery) != nil {
							editor.SetQuiet("")
						}
						releasePopupFocus(c, ui.Untrack(frame.FocusWithin) || (panelEl.Valid() && ui.Untrack(panelEl.FocusWithin)))
					},
				})
				ui.OnCleanup(func() { available = nil })

				ui.AttachTo(frame, selectPlacementToUI(pl), func(panel ui.Element) {
					panelEl = panel
					rowEls = make(map[string]ui.Element)
					if editor != nil && editor.input != nil && editor.input.Valid() {
						editor.input.Controls(panel)
					}
					ui.OnCleanup(func() {
						if panelEl == panel {
							panelEl = ui.Element{}
						}
						rowEls = nil
						if editor != nil && editor.input != nil && editor.input.Valid() {
							editor.input.ActiveDescendant(ui.Element{})
						}
					})

					panel.Role(ui.RoleListBox).
						Multiselectable(multi).
						KeepFocus()
					if ro.labelDyn {
						panel.Label(ro.readLabel)
					} else if ro.initLabel != "" {
						panel.Label(ro.initLabel)
					}
					styleSelectPopupPanel(panel, frame, ro, tokens, dirReader, anchorLayout, winSize)

					panel.OnPointerMove(func(x, y float32) {
						if !hasPtrSample {
							lastPtrX, lastPtrY = x, y
							hasPtrSample = true
							return
						}
						if overlay.PointerMoved(x, y, lastPtrX, lastPtrY, 0) {
							lastPtrX, lastPtrY = x, y
							ptrMoved = true
						}
					})

					panel.OnPressOutside(func() {
						if alive && openSig.Peek() && !pressedInFrame {
							closeAndDiscard()
						}
					})

					panel.OverlayShortcut(0, ui.KeyEscape, func() {
						if !alive || !openSig.Peek() {
							return
						}
						if editor != nil && editor.ComposingNow() {
							return
						}
						closeAndDiscard()
						if editor != nil && editor.input != nil && editor.input.Valid() {
							editor.input.Focus()
						}
					})

					panel.OnFocusLeave(func() {
						if !alive || !openSig.Peek() {
							return
						}
						if editor != nil && editor.input != nil && editor.input.Valid() && ui.Untrack(editor.input.Element.Focused) {
							return
						}
						if frame.Valid() && ui.Untrack(frame.FocusWithin) {
							return
						}
						closeAndDiscard()
					})

					ui.ScrollView().Style(s.Dynamic(func() s.Attr {
						return s.Of(s.Width(s.Fill), s.MaxHeight(maxHeightMemo.Get()))
					})).Children(func() {
						showStatus := ui.NewMemo(func() bool {
							return ro.readLoading() || ro.readError() != ""
						})
						ui.DynamicOn(showStatus.Get, func(hasStatus bool) {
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
									probe,
									func() bool {
										if !alive || !writable || !openSig.Peek() || c.WindowHidden().Peek() || disReader.Peek() || ui.Untrack(ro.readLoading) || ui.Untrack(ro.readError) != "" {
											return false
										}
										if available != nil && !available() {
											return false
										}
										if frame.Valid() && !frame.InView(ui.InViewOptions{}).Peek() {
											return false
										}
										if probe.IsDisabledSync() {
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
										if editor != nil && editor.input != nil && editor.input.Valid() {
											editor.input.Focus()
										}
									},
								)
							}

							rowsReader := ui.NewMemoFunc(func() []popupDisplayRow {
								return filteredMemo.Get().rows
							}, popupDisplayRowsEqual)

							ui.For(rowsReader, func(r popupDisplayRow) string { return r.key }, func(r popupDisplayRow) {
								if r.isHeading {
									mountSelectHeading(r.heading, tokens)
									return
								}
								optID := r.id
								readChoice := func() SelectOption {
									snap := snapMemo.Get()
									if idx, ok := snap.byID[optID]; ok && idx >= 0 && idx < len(snap.list) {
										return snap.list[idx]
									}
									return SelectOption{ID: optID, Disabled: true}
								}
								readSelected := func() bool {
									if multi {
										return slices.Contains(multiple.Get(), optID)
									}
									return single != nil && single.Get() == optID
								}
								readHighlighted := func() bool {
									return !readChoice().Disabled && activeIDSig.Get() == optID
								}

								item := ui.Row().Role(ui.RoleOption).KeepFocus()
								item.Checked(readSelected)
								item.AccessSelected(readSelected)

								rowEls[optID] = item
								if activeIDSig.Peek() == optID && editor != nil && editor.input != nil && editor.input.Valid() {
									editor.input.ActiveDescendant(item)
								}
								ui.OnCleanup(func() {
									if rowEls != nil && rowEls[optID] == item {
										delete(rowEls, optID)
									}
								})

								rowGuard := styleSelectOptionRow(
									item,
									readChoice,
									readSelected,
									multi,
									func() bool { return ro.readVariant() == SelectMinimal },
									readHighlighted,
									func() bool { return filteredMemo.Get().reserveIcon },
									func() pickercore.Query { return filteredMemo.Get().query },
									tokens,
									probe,
									nil,
									nil,
								)

								item.OnHover(func(in bool) {
									if !in || !alive || !ptrMoved {
										return
									}
									if !ui.Untrack(readChoice).Disabled && activeIDSig.Peek() != optID {
										activeIDSig.Set(optID)
									}
								})

								item.OnClick(func() {
									if !alive || ui.Untrack(readChoice).Disabled {
										return
									}
									if !rowGuard.AllowClick() {
										if probe.IsDisabledSync() {
											openSig.Set(false)
											filterActiveSig.Set(false)
											activeIDSig.Set("")
											ps.releasePopup()
										}
										return
									}
									confirmID(optID)
								})
							})

							isEmpty := ui.NewMemo(func() bool {
								return len(filteredMemo.Get().rows) == 0
							})
							ui.Show(isEmpty, func() {
								ui.Text(func() string {
									return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectEmpty", nil)
								}).Style(s.Dynamic(func() s.Attr {
									return s.Of(s.Padding(8, 12), s.TextColor(tokens.Get().Text.Muted))
								}))
							})
						})
					})
				})
			})
		}

		if ro.placeDyn {
			ui.DynamicOn(ro.readPlacement, mountComboPopup)
		} else {
			mountComboPopup(ui.Untrack(ro.readPlacement))
		}
	})
}

func mountUnavailableSelectedChips(
	c *ui.Context,
	multiple *ui.Signal[[]string],
	snapMemo *ui.Memo[selectSnapshot],
	ro *resolvedSelectOpts,
	tokens ui.Reader[*theme.Tokens],
	probe *disabledProbe,
	canAct func() bool,
	onRemoved func(),
) {
	if multiple == nil {
		return
	}
	unavailMemo := ui.NewMemoFunc(func() []pickercore.UnavailableItem {
		snap := snapMemo.Get()
		var scratch pickercore.IndexScratch
		cat := selectOptionCatalog(snap.list)
		unique := pickercore.UniqueIndices(cat, &scratch)
		indexed := &pickercore.IndexedCatalog{Catalog: cat, Indices: unique}
		return slices.Clone(pickercore.UnavailableSelected(indexed, multiple.Get(), ro.readMissing(), &scratch))
	}, slices.Equal)

	hasUnavail := ui.NewMemo(func() bool { return len(unavailMemo.Get()) > 0 })
	ui.Show(hasUnavail, func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
			ui.Row().
				Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(4), s.Padding(4, 8), s.Align(s.Center)).
				Children(func() {
					tagIDs := ui.NewMemoFunc(func() []string {
						tags := unavailMemo.Get()
						out := make([]string, len(tags))
						for i := range tags {
							out[i] = tags[i].ID
						}
						return out
					}, slices.Equal)
					ui.For(tagIDs, func(id string) string { return id }, func(id string) {
						readLabel := func() string {
							for _, item := range unavailMemo.Get() {
								if item.ID == id {
									return item.Label
								}
							}
							return id
						}
						chip := tag.Tag(readLabel, tag.Options{
							Borderless:   true,
							DisabledFunc: func() bool { return ro.readDisabled() || ro.readLoading() || ro.readError() != "" || probe.Get() },
							ReduceMotionFunc: func() bool {
								return ro.reduced.Get()
							},
							CloseLabelFunc: func() string {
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
						})
						chip.Style(s.Height(treeMultiChipHeight)).Tooltip(readLabel)
						styleSelectChip(chip, tokens)
					})
				})
			divider.Divider(divider.Options{Hairline: true, Decorative: true}).Style(s.Margin(2, 0, 4, 0))
		})
	})
}
