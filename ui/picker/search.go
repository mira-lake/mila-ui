package picker

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SearchOption is a local directory entry. ID must be nonempty and unique;
// labels may repeat. Contiguous Group values get a nonselectable heading.
type SearchOption struct{ ID, Label, Group string }

// SearchOptions describes availability independently from the current value.
// Loading and Error suppress candidates unless RetainOptions is explicit;
// neither changes the selection. OnSelect receives the confirmed option ID on
// explicit confirmation; query remains owned by the host.
// Optional *Func fields override their static counterparts reactively when non-nil.
type SearchOptions struct {
	Label             string
	LabelFunc         func() string
	Disabled          bool
	DisabledFunc      func() bool
	Loading           bool
	LoadingFunc       func() bool
	Error             string
	ErrorFunc         func() string
	Placeholder       string
	PlaceholderFunc   func() string
	LoadingText       string
	LoadingTextFunc   func() string
	ErrorPrefix       string
	ErrorPrefixFunc   func() string
	EmptyText         string
	EmptyTextFunc     func() string
	RetainOptions     bool
	RetainOptionsFunc func() bool
	Detail            map[string]string
	DetailFunc        func() map[string]string
	BlockedReason     map[string]string
	BlockedReasonFunc func() map[string]string
	// QueryFunc optionally swaps the bound query *ui.Signal[string] reactively.
	QueryFunc func() *ui.Signal[string]
	// OnSelect runs when the user explicitly confirms an enabled option.
	OnSelect func(id string)
}

type searchOptionCatalog struct {
	options []SearchOption
	detail  map[string]string
	blocked map[string]string
}

// OptionCount returns the number of search options in the slice.
func (c searchOptionCatalog) OptionCount() int { return len(c.options) }

// OptionAt returns the pure option metadata for search option i.
func (c searchOptionCatalog) OptionAt(i int) pickercore.Option {
	opt := &c.options[i]
	return pickercore.Option{
		ID:          opt.ID,
		Label:       opt.Label,
		Group:       opt.Group,
		Description: c.detail[opt.ID],
		Disabled:    c.blocked[opt.ID] != "",
	}
}

type searchScratch struct {
	scratch    pickercore.IndexScratch
	catalog    searchOptionCatalog
	queryCache pickercore.QueryCache
}

func (ss *searchScratch) releasePopup() {
	ss.scratch.ReleasePopup()
	ss.queryCache.Clear()
}

func (ss *searchScratch) close() {
	ss.scratch.Reset()
	ss.queryCache.Clear()
	ss.catalog = searchOptionCatalog{}
}

// SearchSelect builds a combobox editing query and invoking SearchOptions.OnSelect
// only on explicit confirmation of an enabled option. The caller owns selectedID
// and query: Escape or blur dismisses candidates without committing or clearing
// query. Passing a nil query signal renders safely disabled without panicking.
func SearchSelect[S ui.StringValue, V ui.ListValue[SearchOption]](
	query *ui.Signal[string],
	selectedID S,
	options V,
	o SearchOptions,
) *ui.TextInputElement {
	c := ui.Current()
	winSize := c.Size()
	alive := true

	readQuerySig, _, _ := readers.Initial(query, o.QueryFunc)
	readSelectedID, _, _ := readers.MemoString(selectedID)
	snapMemo, readRaw := newSearchSnapshotMemo(options)

	readLabel, labelDyn, initLabel := readers.InitialString(o.Label, o.LabelFunc)
	readDisabled, disDyn, initDis := readers.InitialBool(o.Disabled, o.DisabledFunc)
	readLoading, _, _ := readers.InitialBool(o.Loading, o.LoadingFunc)
	readError, _, _ := readers.InitialString(o.Error, o.ErrorFunc)
	readPlaceholder, _, _ := readers.InitialString(o.Placeholder, o.PlaceholderFunc)
	readLoadingText, _, _ := readers.InitialString(o.LoadingText, o.LoadingTextFunc)
	readErrorPrefix, _, _ := readers.InitialString(o.ErrorPrefix, o.ErrorPrefixFunc)
	readEmptyText, _, _ := readers.InitialString(o.EmptyText, o.EmptyTextFunc)
	readRetain, _, _ := readers.InitialBool(o.RetainOptions, o.RetainOptionsFunc)
	readDetail, _ := mapOpt(o.Detail, o.DetailFunc)
	readBlocked, _ := mapOpt(o.BlockedReason, o.BlockedReasonFunc)

	copyOr := func(read func() string, key string) string {
		if txt := read(); txt != "" {
			return txt
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
	}

	openSig := ui.NewSignal(false).OwnedWrite()
	filterActiveSig := ui.NewSignal(false).OwnedWrite()
	activeIDSig := ui.NewSignal("").OwnedWrite()
	ss := &searchScratch{}

	var editor *swappableQueryEditor
	var rowEls map[string]ui.Element
	var ptrMoved bool
	var lastPtrX, lastPtrY float32
	var hasPtrSample bool

	closePopup := func() {
		openSig.Set(false)
		filterActiveSig.Set(false)
		activeIDSig.Set("")
		ss.releasePopup()
	}

	ui.OnCleanup(func() {
		alive = false
		ss.close()
		rowEls = nil
	})

	isWritable := func() bool {
		return readQuerySig() != nil
	}
	isWritablePeek := func() bool {
		return ui.Untrack(readQuerySig) != nil
	}

	var in *ui.TextInputElement
	var probe *paintutil.ControlProbe
	var tokens ui.Reader[*theme.Tokens]
	var disReader readers.Pair[bool]

	editor = mountSwappableQueryEditor(
		readQuerySig,
		func(_ string) {
			if !alive || !isWritablePeek() || disReader.Peek() || probe.IsDisabledSync() {
				return
			}
			if in != nil && in.Valid() && ui.Untrack(in.Element.Focused) {
				filterActiveSig.Set(true)
				ptrMoved = false
				hasPtrSample = false
				openSig.Set(true)
			}
		},
		func(_ *ui.Signal[string]) {
			closePopup()
		},
		nil,
	)

	in = editor.input
	input.StyleInput(in)

	// Place internal disabling on editor.ownerBox so caller-chained
	// in.Disabled(...) stays completely independent of internal DisabledFunc
	// and QueryFunc nil transitions.
	editor.ownerBox.DimDisabled(false)
	if o.QueryFunc == nil && query == nil {
		editor.ownerBox.Disabled(true)
	} else if o.QueryFunc != nil || disDyn {
		editor.ownerBox.Disabled(func() bool {
			return !isWritable() || readDisabled()
		})
	} else if initDis {
		editor.ownerBox.Disabled(true)
	}

	in.AutoComplete(ui.AutoCompleteList)
	in.Placeholder(func() string {
		return copyOr(readPlaceholder, "searchSelectPlaceholder")
	})
	in.Role(ui.RoleComboBox).
		Expanded(openSig).
		Busy(readLoading).
		DimDisabled(false)
	if labelDyn {
		in.Label(readLabel)
	} else if initLabel != "" {
		in.Label(initLabel)
	}

	probe = paintutil.ObserveControl(in.Element, in.Element, true, func() bool {
		return !isWritable() || readDisabled()
	})
	tokens = probe.Tokens()
	dirReader := mount.WatchDirection(c, in.Element)
	disReader = readers.Pair[bool]{
		Read:   func() bool { return !isWritable() || readDisabled() || probe.Get() },
		Sample: func() bool { return !isWritablePeek() || ui.Untrack(readDisabled) || probe.Peek() },
	}

	var available func() bool

	type searchFilteredSnap struct {
		rows       []popupDisplayRow
		enabledIDs []string
		query      pickercore.Query
		suppressed bool
	}
	filteredMemo := ui.NewMemoFunc(func() searchFilteredSnap {
		if !openSig.Get() {
			return searchFilteredSnap{}
		}
		loading := readLoading()
		errText := readError()
		retain := readRetain()
		if (loading || errText != "") && !retain {
			return searchFilteredSnap{suppressed: true}
		}
		snap := snapMemo.Get()
		detail := readDetail()
		blocked := readBlocked()
		ss.catalog = searchOptionCatalog{options: snap.list, detail: detail, blocked: blocked}
		var cat pickercore.OptionCatalog = &ss.catalog
		unique := pickercore.UniqueIndices(cat, &ss.scratch)
		var q pickercore.Query
		if filterActiveSig.Get() {
			q = ss.queryCache.Compile(editor.Text())
		} else {
			ss.queryCache.Clear()
		}
		filtered := pickercore.FilterOptions(cat, unique, q, &ss.scratch)

		rows := make([]popupDisplayRow, 0, len(filtered)+4)
		enabled := make([]string, 0, len(filtered))
		var groups pickercore.GroupTracker
		headingSeq := 0
		for _, optIdx := range filtered {
			opt := &snap.list[optIdx]
			if heading, ok := groups.Heading(opt.Group); ok {
				headingSeq++
				rows = append(rows, popupDisplayRow{
					key:       pickerSafeKey("h:"+string(rune('0'+headingSeq%10))+":", heading),
					isHeading: true,
					heading:   heading,
				})
			}
			rows = append(rows, popupDisplayRow{
				key: pickerSafeKey("o:", opt.ID),
				id:  opt.ID,
			})
			if blocked[opt.ID] == "" {
				enabled = append(enabled, opt.ID)
			}
		}
		return searchFilteredSnap{
			rows:       rows,
			enabledIDs: enabled,
			query:      q,
		}
	}, func(a, b searchFilteredSnap) bool {
		return a.suppressed == b.suppressed &&
			a.query.Empty() == b.query.Empty() &&
			slices.Equal(a.enabledIDs, b.enabledIDs) &&
			popupDisplayRowsEqual(a.rows, b.rows)
	})

	openWith := func(filtering bool, dir int) {
		if !alive || !isWritablePeek() || disReader.Peek() || c.WindowHidden().Peek() {
			return
		}
		filterActiveSig.Set(filtering)
		ptrMoved = false
		hasPtrSample = false
		openSig.Set(true)
		fs := filteredMemo.Peek()
		if len(fs.enabledIDs) == 0 || dir == 0 {
			activeIDSig.Set("")
			return
		}
		if dir < 0 {
			activeIDSig.Set(fs.enabledIDs[len(fs.enabledIDs)-1])
			return
		}
		if !filtering {
			cur := ui.Untrack(readSelectedID)
			if cur != "" && slices.Contains(fs.enabledIDs, cur) {
				activeIDSig.Set(cur)
				return
			}
		}
		activeIDSig.Set(fs.enabledIDs[0])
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
		if !alive || !isWritablePeek() || id == "" {
			return
		}
		ui.Flush()
		if !openSig.Peek() || c.WindowHidden().Peek() || disReader.Peek() || probe.IsDisabledSync() {
			if probe.IsDisabledSync() {
				closePopup()
			}
			return
		}
		if available != nil && !available() {
			return
		}
		if in.Valid() && !in.InView(ui.InViewOptions{}).Peek() {
			return
		}
		if !mount.FocusedEnabled(in.Element, probe) {
			closePopup()
			return
		}
		loading := ui.Untrack(readLoading)
		errText := ui.Untrack(readError)
		retain := ui.Untrack(readRetain)
		if (loading || errText != "") && !retain {
			return
		}
		live := ui.Untrack(readRaw)
		cat := searchOptionCatalog{
			options: live,
			detail:  ui.Untrack(readDetail),
			blocked: ui.Untrack(readBlocked),
		}
		if _, ok := pickercore.ValidateEnabledChoice(&cat, id); !ok {
			return
		}
		closePopup()
		if o.OnSelect != nil {
			o.OnSelect(id)
		}
	}

	// Keep highlight synchronized whenever filtered results update while open.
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

	in.Element.OnClick(func() {
		if !alive || !isWritablePeek() || disReader.Peek() || probe.IsDisabledSync() {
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
			closePopup()
		}
	})

	in.Element.OnKey(func(k ui.KeyEvent) bool {
		if !alive || !isWritablePeek() || disReader.Peek() {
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
				closePopup()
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

	// Sync ARIA ActiveDescendant.
	ui.Effect(func() {
		id := activeIDSig.Get()
		open := openSig.Get()
		if !in.Valid() {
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

	ui.Show(openSig, func() {
		available = overlay.WatchAnchorWith(in.Element, overlay.WatchAnchorOptions{
			Open:     openSig,
			Disabled: disReader,
			Discard: func() {
				closePopup()
				releasePopupFocus(c, in != nil && in.Valid() && ui.Untrack(in.Element.Focused))
			},
		})
		ui.OnCleanup(func() { available = nil })

		ui.AttachTo(in.Element, ui.Placement{
			Side:       ui.SideBottom,
			Align:      s.Start,
			Offset:     selectPopupGap,
			EdgeMargin: selectPopupEdge,
		}, func(panel ui.Element) {
			rowEls = make(map[string]ui.Element)
			in.Controls(panel)
			ui.OnCleanup(func() {
				rowEls = nil
				if in.Valid() {
					in.ActiveDescendant(ui.Element{})
				}
			})

			panel.Role(ui.RoleListBox).KeepFocus()
			if labelDyn {
				panel.Label(readLabel)
			} else if initLabel != "" {
				panel.Label(initLabel)
			}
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
				return s.Of(
					tok.FloatingStyle(),
					s.MinWidth(0),
					s.Width(min(float32(480), max(float32(0), sz.Width-40))),
					s.Padding(4),
				)
			}))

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
				if alive && openSig.Peek() {
					closePopup()
				}
			})

			panel.OverlayShortcut(0, ui.KeyEscape, func() {
				if !alive || !openSig.Peek() || editor.ComposingNow() {
					return
				}
				closePopup()
			})

			ui.ScrollView().Style(s.Dynamic(func() s.Attr {
				sz := winSize.Get()
				return s.Of(s.Width(s.Fill), s.MaxHeight(min(float32(280), max(float32(0), sz.Height-24))))
			})).Children(func() {
				ui.Show(readLoading, func() {
					ui.Text(func() string {
						return copyOr(readLoadingText, "searchSelectLoading")
					}).Style(s.Dynamic(func() s.Attr {
						return s.Of(s.Padding(8, 12), s.TextColor(tokens.Get().Text.Muted))
					}))
				})

				hasErr := ui.NewMemo(func() bool { return readError() != "" })
				ui.Show(hasErr, func() {
					ui.Text(func() string {
						errText := readError()
						if pref := readErrorPrefix(); pref != "" {
							return pref + errText
						}
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "searchSelectError", map[string]any{"error": errText})
					}).Style(s.Dynamic(func() s.Attr {
						return s.Of(s.Padding(8, 12), s.TextColor(tokens.Get().Status.Danger.Text))
					}))
				})

				showRows := ui.NewMemo(func() bool {
					return !filteredMemo.Get().suppressed
				})
				ui.Show(showRows, func() {
					rowsReader := ui.NewMemoFunc(func() []popupDisplayRow {
						return filteredMemo.Get().rows
					}, popupDisplayRowsEqual)

					ui.For(rowsReader, func(r popupDisplayRow) string { return r.key }, func(r popupDisplayRow) {
						if r.isHeading {
							ui.Text(r.heading).Style(s.Dynamic(func() s.Attr {
								tok := *tokens.Get()
								return s.Of(s.Padding(6, 12), s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
							}))
							return
						}
						optID := r.id
						readOpt := func() SearchOption {
							snap := snapMemo.Get()
							if idx, ok := snap.byID[optID]; ok && idx >= 0 && idx < len(snap.list) {
								return snap.list[idx]
							}
							return SearchOption{ID: optID}
						}
						readReason := func() string {
							return readBlocked()[optID]
						}
						readOptDetail := func() string {
							return readDetail()[optID]
						}

						ui.DynamicOn(func() bool { return readReason() != "" }, func(blocked bool) {
							if blocked {
								ui.Column().Style(s.Padding(8, 12), s.Gap(theme.SpaceMicro)).Children(func() {
									mountMatchText(
										tokens,
										func() string { return readOpt().Label },
										func() pickercore.Query { return filteredMemo.Get().query },
										func(tok theme.Tokens) float32 { return tok.Typography.Body },
										func(tok theme.Tokens) s.Color { return tok.Text.Muted },
										func(tok theme.Tokens) s.Color { return tok.Text.Primary },
										readers.True,
										true,
										0,
									)
									hasDetail := ui.NewMemo(func() bool { return readOptDetail() != "" })
									ui.Show(hasDetail, func() {
										mountMatchText(
											tokens,
											readOptDetail,
											func() pickercore.Query { return filteredMemo.Get().query },
											func(tok theme.Tokens) float32 { return tok.Typography.Caption },
											func(tok theme.Tokens) s.Color { return tok.Text.Muted },
											func(tok theme.Tokens) s.Color { return tok.Text.Primary },
											readers.True,
											true,
											0,
										)
									})
									ui.Text(readReason).Style(s.Dynamic(func() s.Attr {
										tok := *tokens.Get()
										return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
									}))
								})
								return
							}

							readSelected := func() bool { return readSelectedID() == optID }
							readHighlighted := func() bool { return activeIDSig.Get() == optID }

							item := ui.Row().
								Role(ui.RoleOption).
								KeepFocus().
								Label(func() string { return readOpt().Label }).
								Checked(readHighlighted).
								AccessSelected(readHighlighted)

							rowEls[optID] = item
							ui.OnCleanup(func() {
								if rowEls != nil && rowEls[optID] == item {
									delete(rowEls, optID)
								}
							})

							rowFillMemo := ui.NewMemo(func() s.Color {
								tok := *tokens.Get()
								return tok.InteractiveSurface(readSelected(), readHighlighted(), false)
							})

							item.Style(s.Dynamic(func() s.Attr {
								tok := *tokens.Get()
								sel := readSelected()
								hl := readHighlighted()
								return s.Of(
									s.Direction(s.Horizontal),
									s.Padding(8, 12),
									s.Radius(tok.Radius.Control),
									s.Width(s.Fill),
									s.MinWidth(0),
									s.Align(s.Center),
									s.Gap(theme.SpaceControl),
									s.Background(tok.InteractiveSurface(sel, hl, false)),
									s.TextColor(tok.Text.Primary),
									s.Pressed(s.Background(tok.InteractiveSurface(sel, hl, true))),
								)
							}))

							attachStrongHighlightBorder(
								item,
								tokens,
								readHighlighted,
								readers.False,
								func() float32 { return tokens.Get().Radius.Control },
							)

							rowGuard := attachOptionPressGuard(item, probe, func() bool {
								return disReader.Peek()
							}, nil)

							item.OnHover(func(in bool) {
								if !in || !alive || !ptrMoved {
									return
								}
								if activeIDSig.Peek() != optID {
									activeIDSig.Set(optID)
								}
							})

							item.OnClick(func() {
								if !alive {
									return
								}
								if !rowGuard.AllowClick() {
									if probe.IsDisabledSync() {
										closePopup()
									}
									return
								}
								confirmID(optID)
							})

							weightOnly := func() bool { return readSelected() || readHighlighted() }
							supporting := func(tok theme.Tokens) s.Color {
								return selectRowSupportingInk(tok, rowFillMemo.Get())
							}
							primary := func(tok theme.Tokens) s.Color { return tok.Text.Primary }

							item.Children(func() {
								ui.Column().Style(s.MinWidth(0), s.Grow(1), s.Gap(theme.SpaceMicro)).Children(func() {
									mountMatchText(
										tokens,
										func() string { return readOpt().Label },
										func() pickercore.Query { return filteredMemo.Get().query },
										func(tok theme.Tokens) float32 { return tok.Typography.Body },
										primary,
										primary,
										weightOnly,
										true,
										0,
									)
									hasDetail := ui.NewMemo(func() bool { return readOptDetail() != "" })
									ui.Show(hasDetail, func() {
										mountMatchText(
											tokens,
											readOptDetail,
											func() pickercore.Query { return filteredMemo.Get().query },
											func(tok theme.Tokens) float32 { return tok.Typography.Caption },
											supporting,
											primary,
											weightOnly,
											true,
											0,
										)
									})
								})
								ui.Show(readSelected, func() {
									ui.Text("✓").Style(s.Dynamic(func() s.Attr {
										return s.Of(s.TextColor(tokens.Get().Selection.Mark), s.NoShrink(true))
									}))
								})
							})
						})
					})

					isEmpty := ui.NewMemo(func() bool {
						return len(filteredMemo.Get().rows) == 0
					})
					ui.Show(isEmpty, func() {
						ui.Text(func() string {
							return copyOr(readEmptyText, "searchSelectEmpty")
						}).Style(s.Dynamic(func() s.Attr {
							return s.Of(s.Padding(8, 12), s.TextColor(tokens.Get().Text.Muted))
						}))
					})
				})
			})
		})
	})

	return in
}
