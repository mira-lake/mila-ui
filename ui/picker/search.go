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
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SearchOption is a local directory entry. ID must be nonempty and unique;
// labels may repeat. Contiguous Group values get a nonselectable heading.
type SearchOption struct {
	// ID uniquely identifies this search entry and is passed to SearchOptions.OnSelect.
	ID string
	// Label is the primary visible text of the search entry.
	Label string
	// Group optionally assigns a section heading shared by contiguous entries with the same value.
	Group string
}

// SearchOptions describes availability independently from the current value.
// Loading and Error suppress candidates unless RetainOptions is explicit;
// neither changes the selection. OnSelect receives the confirmed option ID on
// explicit confirmation; query remains owned by the host. Disable a search
// picker by chaining Disabled on the returned *ui.TextInputElement or an ancestor.
type SearchOptions struct {
	// Label sets the accessible name of the search input and candidate list.
	Label prop.Text
	// Loading indicates host search work is in progress and suppresses candidates unless RetainOptions is true.
	Loading prop.Bool
	// Error displays an error banner and suppresses candidates when non-empty unless RetainOptions is true.
	Error prop.Text
	// Placeholder sets the empty-query placeholder copy for the search input.
	Placeholder prop.Text
	// LoadingText overrides the localized loading status copy while Loading is true.
	LoadingText prop.Text
	// ErrorPrefix overrides the localized prefix prepended to Error copy.
	ErrorPrefix prop.Text
	// EmptyText overrides the localized empty-results copy when no options match.
	EmptyText prop.Text
	// RetainOptions keeps existing candidate rows visible during background Loading or Error states.
	RetainOptions bool
	// Detail supplies optional secondary description copy keyed by SearchOption.ID.
	Detail func() map[string]string
	// BlockedReason supplies per-ID unavailability explanations that block confirmation while keeping rows readable.
	BlockedReason func() map[string]string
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
	read, _, _ := readers.MemoString(selectedID)
	return mountSearchSelect(query, read, readers.ListOf[SearchOption](options), o)
}

func mountSearchSelect(query *ui.Signal[string], readSelectedID func() string, options readers.List[SearchOption], o SearchOptions) *ui.TextInputElement {
	c := ui.Current()
	winSize := c.Size()
	alive := true
	writable := query != nil

	snapMemo, readRaw := newOptionSnapshot(options, func(items []SearchOption) pickercore.OptionCatalog { return searchOptionCatalog{options: items} })
	readDetail := mapOpt(o.Detail)
	readBlocked := mapOpt(o.BlockedReason)

	copyOr := func(read prop.Text, key string) string {
		if txt := prop.ReadText(read); txt != "" {
			return txt
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
	}

	openSig := ui.NewSignal(false).OwnedWrite()
	filterActiveSig := ui.NewSignal(false).OwnedWrite()
	activeIDSig := ui.NewSignal("").OwnedWrite()
	ss := &pickerScratch{}

	var in *ui.TextInputElement
	var preedit *overlay.PreeditTracker
	var dis *pickerDisabled
	var rowEls map[string]ui.Element
	var ptrGate overlay.PointerMotionGate

	closePopup := func() {
		openSig.Set(false)
		filterActiveSig.Set(false)
		activeIDSig.Set("")
		ss.releasePopup()
	}

	ui.OnCleanup(func() {
		alive = false
		ss.releasePopup()
		rowEls = nil
	})

	ownerBox, in := input.QueryEditor(query, input.QueryOptions{
		OnEdit: func(_ string) {
			if !alive || !writable || dis.Peek() || dis.syncNow() {
				return
			}
			if in != nil && in.Valid() && ui.Untrack(in.Element.Focused) {
				filterActiveSig.Set(true)
				ptrGate.Reset()
				openSig.Set(true)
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

	input.StyleInput(in)

	// Place nil-query fallback disabling on ownerBox (an ancestor of returned in)
	// so caller-chained in.Disabled(...) stays completely independent.
	ownerBox.DimDisabled(false)
	if !writable {
		ownerBox.Disabled(true)
	}

	in.AutoComplete(ui.AutoCompleteList)
	in.Placeholder(func() string {
		return copyOr(o.Placeholder, "searchSelectPlaceholder")
	})
	in.Role(ui.RoleComboBox).
		Expanded(openSig).
		DimDisabled(false)
	if o.Loading != nil {
		in.Busy(o.Loading)
	}
	mount.BindLabel(in.Element, o.Label)

	tokens := paintutil.ObserveTheme(in.Element)
	dis = newPickerDisabled(in.Element, writable)
	dirReader := mount.WatchDirection(c, in.Element)

	var available func() bool

	filteredMemo := ui.NewMemoFunc(func() *popupSnapshot {
		if !openSig.Get() {
			return &popupSnapshot{}
		}
		loading := prop.ReadBool(o.Loading)
		errText := prop.ReadText(o.Error)
		if (loading || errText != "") && !o.RetainOptions {
			return &popupSnapshot{suppressed: true}
		}
		snap := snapMemo.Get()
		detail := readDetail()
		blocked := readBlocked()
		cat := searchOptionCatalog{options: snap.list, detail: detail, blocked: blocked}
		unique := snap.popupIndices(ss)
		var q pickercore.Query
		var qt string
		if filterActiveSig.Get() && query != nil {
			qt = query.Get()
			q = ss.queryCache.Compile(qt)
		} else {
			ss.queryCache.Clear()
		}
		filtered := pickercore.FilterOptions(&cat, unique, q, &ss.scratch)
		return buildPopupSnapshot(&cat, filtered, q, qt)
	}, samePopupSnapshot)

	openWith := func(filtering bool, dir int) {
		if !alive || !writable || dis.Peek() || c.WindowHidden().Peek() {
			return
		}
		filterActiveSig.Set(filtering)
		ptrGate.Reset()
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
		if dis.syncNow() {
			closePopup()
			return
		}
		if !openSig.Peek() || c.WindowHidden().Peek() || dis.Peek() {
			return
		}
		if available != nil && !available() {
			return
		}
		if in.Valid() && !in.InView(ui.InViewOptions{}).Peek() {
			return
		}
		if !mount.FocusedEnabled(in.Element, dis) {
			closePopup()
			return
		}
		if (readers.PeekBool(o.Loading) || readers.PeekText(o.Error) != "") && !o.RetainOptions {
			return
		}
		live := readers.UntrackValue(readRaw)
		cat := searchOptionCatalog{
			options: live,
			detail:  readers.UntrackValue(readDetail),
			blocked: readers.UntrackValue(readBlocked),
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
			closePopup()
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
			Disabled: dis,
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
			mount.BindLabel(panel, o.Label)
			mount.MirrorDirection(panel, dirReader)
			paintutil.FloatingSurface(panel, tokens)
			panel.Style(
				s.MinWidth(0),
				s.Width(func() float32 {
					return min(float32(480), max(float32(0), winSize.Get().Width-40))
				}),
				s.Padding(4),
			)

			panel.OnPointerMove(func(x, y float32) {
				ptrGate.MoveWithin(x, y, 0)
			})

			panel.OnPressOutside(func() {
				if alive && openSig.Peek() {
					closePopup()
				}
			})

			panel.OverlayShortcut(0, ui.KeyEscape, func() {
				if !alive || !openSig.Peek() || composingNow() {
					return
				}
				closePopup()
			})

			ui.ScrollView().Style(
				s.Width(s.Fill),
				s.MaxHeight(func() float32 {
					return min(float32(280), max(float32(0), winSize.Get().Height-24))
				}),
			).Children(func() {
				if o.Loading != nil {
					ui.Show(o.Loading, func() {
						ui.Text(func() string {
							return copyOr(o.LoadingText, "searchSelectLoading")
						}).Style(s.Padding(8, 12), paintutil.MutedText(tokens))
					})
				}

				if o.Error != nil {
					hasErr := ui.NewMemo(func() bool { return o.Error() != "" })
					ui.Show(hasErr, func() {
						ui.Text(func() string {
							errText := o.Error()
							if pref := prop.ReadText(o.ErrorPrefix); pref != "" {
								return pref + errText
							}
							return i18n.TextFor(i18n.ResolveLocaleIn(c), "searchSelectError", map[string]any{"error": errText})
						}).Style(s.Padding(8, 12), paintutil.DangerText(tokens))
					})
				}

				ui.Show(func() bool { return !filteredMemo.Get().suppressed }, func() {
					selected := ui.NewSelector(ui.NewMemo(readSelectedID))
					forPopupRows(filteredMemo.Get, func(r popupDisplayRow) {
						if r.heading != "" {
							ui.Text(r.heading).Style(s.Padding(6, 12), paintutil.MutedCaption(tokens))
							return
						}
						optID := r.id
						readOpt := func() SearchOption {
							if option, ok := snapMemo.Get().option(optID); ok {
								return option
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
										func() searchmatch.Query { return filteredMemo.Get().smQuery },
										func(tok *theme.Tokens) float32 { return tok.Typography.Body },
										func(tok *theme.Tokens) s.Color { return tok.Text.Muted },
										func(tok *theme.Tokens) s.Color { return tok.Text.Primary },
										readers.True,
										true,
										0,
									)
									hasDetail := ui.NewMemo(func() bool { return readOptDetail() != "" })
									ui.Show(hasDetail, func() {
										mountMatchText(
											tokens,
											readOptDetail,
											func() searchmatch.Query { return filteredMemo.Get().smQuery },
											func(tok *theme.Tokens) float32 { return tok.Typography.Caption },
											func(tok *theme.Tokens) s.Color { return tok.Text.Muted },
											func(tok *theme.Tokens) s.Color { return tok.Text.Primary },
											readers.True,
											true,
											0,
										)
									})
									ui.Text(readReason).Style(paintutil.MutedCaption(tokens))
								})
								return
							}

							readSelected := func() bool { return selected.Is(optID) }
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

							item.Style(
								s.Direction(s.Horizontal),
								s.Padding(8, 12),
								s.Width(s.Fill),
								s.MinWidth(0),
								s.Align(s.Center),
								s.Gap(theme.SpaceControl),
								s.Dynamic(func() s.Attr {
									tok := tokens.Get()
									sel := readSelected()
									hl := readHighlighted()
									return s.Of(
										s.Radius(tok.Radius.Control),
										s.Background(tok.InteractiveSurface(sel, hl, false)),
										s.TextColor(tok.Text.Primary),
										s.Pressed(s.Background(tok.InteractiveSurface(sel, hl, true))),
									)
								}),
							)

							attachStrongHighlightBorder(item, tokens, readHighlighted, readers.False)

							var (
								primaryPressed bool
								blockClick     bool
							)
							rowAlive := mount.Alive()
							item.OnPointer(func(ev ui.PointerEvent) {
								switch ev.Kind {
								case ui.PointerPress:
									if ev.Button == 0 {
										primaryPressed = true
										blockClick = false
									}
								case ui.PointerRelease:
									if ev.Button == 0 {
										if !primaryPressed {
											blockClick = true
											c.Post(func() {
												if *rowAlive {
													blockClick = false
												}
											})
										}
										primaryPressed = false
									}
								case ui.PointerCancel:
									primaryPressed = false
									blockClick = false
								}
							})

							item.OnHover(func(inHover bool) {
								if !inHover || !alive || !ptrGate.Moved() {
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
								if blockClick {
									blockClick = false
									return
								}
								if dis.syncNow() {
									closePopup()
									return
								}
								confirmID(optID)
							})

							weightOnly := func() bool { return readSelected() || readHighlighted() }
							supporting := func(tok *theme.Tokens) s.Color {
								fill := tok.InteractiveSurface(readSelected(), readHighlighted(), false)
								return selectRowSupportingInk(tok, fill)
							}
							primary := func(tok *theme.Tokens) s.Color { return tok.Text.Primary }

							item.Children(func() {
								ui.Column().Style(s.MinWidth(0), s.Grow(1), s.Gap(theme.SpaceMicro)).Children(func() {
									mountMatchText(
										tokens,
										func() string { return readOpt().Label },
										func() searchmatch.Query { return filteredMemo.Get().smQuery },
										func(tok *theme.Tokens) float32 { return tok.Typography.Body },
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
											func() searchmatch.Query { return filteredMemo.Get().smQuery },
											func(tok *theme.Tokens) float32 { return tok.Typography.Caption },
											supporting,
											primary,
											weightOnly,
											true,
											0,
										)
									})
								})
								ui.Show(readSelected, func() {
									ui.Text("✓").Style(
										s.TextColor(func() s.Color { return tokens.Get().Selection.Mark }),
										s.NoShrink(true),
									)
								})
							})
						})
					})

					ui.Show(func() bool { return len(filteredMemo.Get().keys) == 0 }, func() {
						ui.Text(func() string {
							return copyOr(o.EmptyText, "searchSelectEmpty")
						}).Style(s.Padding(8, 12), paintutil.MutedText(tokens))
					})
				})
			})
		})
	})

	return in
}
