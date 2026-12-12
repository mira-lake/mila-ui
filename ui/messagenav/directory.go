package messagenav

import (
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/messagenavcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	rowHoverAnim       = ui.Animation{Duration: 110 * time.Millisecond, Ease: ui.EaseOut}
	rowHoverTransition = &ui.Transition{Animation: rowHoverAnim, Colors: true}
)

// DirectoryOptions configures the textual navigator. Search filters only the
// supplied entries, literally and case-insensitively, including Detail and Meta.
// Incomplete labels that scope explicitly; no server search is implied.
// ChaptersOnly changes presentation without changing the original anchor IDs.
// Paired *Func fields override their static counterparts reactively when non-nil.
type DirectoryOptions struct {
	Options
	Search           bool
	SearchFunc       func() bool
	ChaptersOnly     bool
	ChaptersOnlyFunc func() bool
	Incomplete       bool
	IncompleteFunc   func() bool
	// Numbered displays source prompts with original turn numbers and supports
	// exact numeric queries (optionally prefixed by #).
	Numbered     bool
	NumberedFunc func() bool
	// Summary replaces the local result count with a host-supplied index summary.
	Summary     string
	SummaryFunc func() string
	// OnDismiss replaces result-to-query Escape behavior in an anchored panel.
	OnDismiss     func()
	OnDismissFunc func() func()
}

// String returns the compact key shown in the automation tree.
func (k entryRowKey) String() string {
	if !k.valid {
		return "message-entry-none"
	}
	return keyutil.HashKey("message-entry-", k.id)
}

type dirRowItem struct {
	entry Entry
}

type dirMountConfig struct {
	src           railViewSource
	fillHeight    bool
	focusOnMount  bool
	extGuard      func() bool
	onEditorMount func(ui.Element)
}

// Directory renders a virtual, bounded turn/chapter index with optional local
// search. Typing never navigates. Click or native arrows navigate; Enter repeats
// the inspected anchor. Escape returns focus from results to the query editor.
// Passing a nil state without StateFunc returns an empty element.
func Directory[V ui.ListValue[Entry]](s *State, entries V, o DirectoryOptions) ui.Element {
	if s == nil && o.StateFunc == nil {
		return ui.Element{}
	}
	readEntries, entriesDyn, _ := readers.InitialList[Entry](entries)
	src := railViewSource{
		readView: func() entryView {
			return entryView{entries: readEntries()}
		},
		dynamic: entriesDyn,
	}
	cfg := dirMountConfig{src: src}
	if o.StateFunc != nil {
		stateMemo := ui.NewMemo(o.StateFunc)
		host := ui.Column().Style(sAttrFillWidth)
		host.Children(func() {
			ui.DynamicOn(stateMemo.Get, func(cur *State) {
				if cur == nil {
					return
				}
				mountDirectory(cur, o, cfg)
			})
		})
		return host
	}
	return mountDirectory(s, o, cfg)
}

var sAttrFillWidth = s.Of(s.Width(s.Fill), s.MinWidth(0))

func mountDirectory(st *State, o DirectoryOptions, cfg dirMountConfig) ui.Element {
	c := ui.Current()
	readLabel, _, _ := readers.InitialString(o.Label, o.LabelFunc)
	readActiveID, activeDyn, _ := readers.InitialString(o.ActiveID, o.ActiveIDFunc)
	readPendingID, _, _ := readers.InitialString(o.PendingID, o.PendingIDFunc)
	readHeight, _, _ := readers.Initial(o.Height, o.HeightFunc)
	readSearch, searchDyn, _ := readers.InitialBool(o.Search, o.SearchFunc)
	readChapters, chaptersDyn, _ := readers.InitialBool(o.ChaptersOnly, o.ChaptersOnlyFunc)
	readIncomplete, _, _ := readers.InitialBool(o.Incomplete, o.IncompleteFunc)
	readNumbered, numberedDyn, _ := readers.InitialBool(o.Numbered, o.NumberedFunc)
	readSummary, _, _ := readers.InitialString(o.Summary, o.SummaryFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	readOnNavigate := func() func(string) {
		if o.OnNavigateFunc != nil {
			return o.OnNavigateFunc()
		}
		return o.OnNavigate
	}
	readOnDismiss := func() func() {
		if o.OnDismissFunc != nil {
			return o.OnDismissFunc()
		}
		return o.OnDismiss
	}

	querySig := st.ensureQuery()
	viewport := st.ensureViewport()

	st.core.BeginDirectoryMount(ui.Untrack(readNumbered))

	snapshotView := func(raw entryView) entryView {
		cp := raw
		cp.entries = cloneEntries(raw.entries)
		if raw.indices != nil {
			cp.indices = append([]int(nil), raw.indices...)
		}
		return cp
	}

	var sourceSnap entryView
	var display directoryDisplay
	var indexMap map[string]int
	var currentQuery string

	itemsSig := ui.NewSignalFunc([]dirRowItem(nil), nil).OwnedWrite()
	dataVer := ui.NewSignal[uint64](0).OwnedWrite()
	visibleCountSig := ui.NewSignal(0).OwnedWrite()
	maxRoundSig := ui.NewSignal(0).OwnedWrite()
	normQuerySig := ui.NewSignal("").OwnedWrite()
	selectedKeySig := ui.NewSignal(entryRowKey{}).OwnedWrite()
	searchFocusedSig := ui.NewSignal(false).OwnedWrite()

	var list *ui.ListElement[dirRowItem, entryRowKey]
	var editorEl ui.Element
	alive := true
	var lastSyncedKey entryRowKey
	var suppressPointerSelect bool

	root := ui.Column().
		Role(ui.RoleNavigation).
		Label(readLabel).
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Dynamic(func() s.Attr {
				if cfg.fillHeight {
					return s.Of(s.Height(s.Fill), s.MinHeight(0))
				}
				return s.Height(messagenavcore.DefaultHeight(readHeight()))
			}),
		)

	probe := attachDisabledProbe(root, true, nil, nil)
	tokens := probe.Tokens()
	rtlReader := watchElementRTL(c, root)
	isDisabledNow := func() bool { return probe.DisabledNow() }

	project := func(rawView entryView, rawQuery string, searchOn, numbered, chapters bool) (queryChanged bool, scrollCmd messagenavcore.ScrollCommand, activeIdx int) {
		sourceSnap = snapshotView(rawView)
		var query string
		query, queryChanged = st.core.SyncQuery(searchOn, rawQuery)
		currentQuery = query
		filtered, maxRound := st.core.Directory.Apply(&sourceSnap, query, numbered, chapters)
		display = directoryDisplay{
			projection: &st.core.Directory,
			source:     &sourceSnap,
			filtered:   filtered,
		}
		n := display.EntryCount()
		items := make([]dirRowItem, n)
		idxMap := make(map[string]int, n)
		for i := range n {
			e := display.entryAt(i)
			items[i] = dirRowItem{entry: e}
			idxMap[e.ID] = i
		}
		indexMap = idxMap
		activeIdx, scrollCmd = st.core.Inspect(&display, ui.Untrack(readActiveID))

		itemsSig.Set(items)
		visibleCountSig.Set(n)
		maxRoundSig.Set(maxRound)
		normQuerySig.Set(query)

		var nextKey entryRowKey
		if st.core.Cursor >= 0 && st.core.Cursor < n {
			nextKey = makeRowKey(display.entryAt(st.core.Cursor).ID)
		}
		lastSyncedKey = nextKey
		selectedKeySig.Set(nextKey)
		if list != nil && list.Valid() && numbered && (queryChanged || n == 0) {
			minH := messagenavcore.DirectoryMinRowHeight(ui.Untrack(c.Preferences).Pointer == ui.PointerCoarse)
			if listH := list.Size().Peek().Height; listH <= 0 || float32(n)*minH <= listH {
				list.Mask()
			}
		}
		return queryChanged, scrollCmd, activeIdx
	}

	applyScroll := func(queryChanged bool, scrollCmd messagenavcore.ScrollCommand, activeIdx int) {
		if list == nil || !list.Valid() {
			return
		}
		if queryChanged && currentQuery != "" && display.EntryCount() > 0 {
			list.ScrollTo(0, 0)
			return
		}
		if activeIdx >= 0 {
			switch scrollCmd {
			case messagenavcore.ScrollCenter:
				list.ScrollTo(activeIdx, s.Center)
			case messagenavcore.ScrollIntoView:
				list.ScrollTo(activeIdx, 0)
			}
		}
	}

	// Initial projection synchronously before building children.
	initQueryChanged, initScrollCmd, initActiveIdx := project(
		ui.Untrack(cfg.src.readView),
		querySig.Peek(),
		ui.Untrack(readSearch),
		ui.Untrack(readNumbered),
		ui.Untrack(readChapters),
	)

	allowAction := func() bool {
		if !alive || isDisabledNow() {
			return false
		}
		if cfg.extGuard != nil && !cfg.extGuard() {
			return false
		}
		return true
	}

	chooseCursor := func() {
		if !allowAction() {
			return
		}
		live := ui.Untrack(cfg.src.readView)
		full := entryCatalog(live.entries)
		numbered := ui.Untrack(readNumbered)
		chapters := ui.Untrack(readChapters)
		if navID, ok := st.core.ChooseCursor(&display, &full, currentQuery, numbered, chapters, live.excludeReverted); ok {
			if fn := ui.Untrack(readOnNavigate); fn != nil {
				fn(navID)
			}
		}
	}

	clickEntryID := func(id string) {
		if !allowAction() {
			return
		}
		live := ui.Untrack(cfg.src.readView)
		full := entryCatalog(live.entries)
		numbered := ui.Untrack(readNumbered)
		chapters := ui.Untrack(readChapters)
		if navID, ok := st.core.SelectMatchingByID(&full, id, currentQuery, numbered, chapters, live.excludeReverted); ok {
			if st.core.Cursor >= 0 && st.core.Cursor < display.EntryCount() {
				nextKey := makeRowKey(display.entryAt(st.core.Cursor).ID)
				lastSyncedKey = nextKey
				selectedKeySig.Set(nextKey)
			}
			if list != nil && list.Valid() {
				list.Focus()
			}
			if fn := ui.Untrack(readOnNavigate); fn != nil {
				fn(navID)
			}
		}
	}

	searchEnter := func() {
		if !allowAction() {
			return
		}
		live := ui.Untrack(cfg.src.readView)
		full := entryCatalog(live.entries)
		numbered := ui.Untrack(readNumbered)
		chapters := ui.Untrack(readChapters)
		navID, cursor, ok := st.core.SearchEnter(&display, &full, currentQuery, numbered, chapters, live.excludeReverted)
		if !ok {
			return
		}
		if cursor >= 0 && cursor < display.EntryCount() {
			nextKey := makeRowKey(display.entryAt(cursor).ID)
			lastSyncedKey = nextKey
			selectedKeySig.Set(nextKey)
		}
		if list != nil && list.Valid() {
			list.ScrollTo(cursor, 0)
			list.Focus()
		}
		if fn := ui.Untrack(readOnNavigate); fn != nil {
			fn(navID)
		}
	}

	numberWidthMemo := ui.NewMemo(func() float32 {
		if !readNumbered() {
			return 0
		}
		return turnNumberWidth(c, tokens.Get(), maxRoundSig.Get())
	})

	lookupRow := func(id string) (int, Entry, bool) {
		idx, ok := indexMap[id]
		if !ok || idx < 0 || idx >= display.EntryCount() {
			return -1, Entry{}, false
		}
		return idx, display.entryAt(idx), true
	}

	root.Children(func() {
		// Search input (wrapped in dedicated InputHub so caller ObserveInput on
		// Directory's returned root never clobbers IME composition tracking).
		buildSearch := func() {
			hub := overlay.NewInputHub()
			hub.Wrap(func() {
				editor := input.Input(querySig, input.Options{
					LabelFunc: func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "messageNavSearch", nil)
					},
					PlaceholderFunc: func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "messageNavPlaceholder", nil)
					},
					Icon: icons.Search(),
				})
				editorEl = editor.Element
				if cfg.onEditorMount != nil {
					cfg.onEditorMount(editorEl)
				}
				ui.OnCleanup(func() {
					if editorEl == editor.Element {
						editorEl = ui.Element{}
					}
					searchFocusedSig.Set(false)
				})

				ui.Watch(editor.Focused, func(foc, _ bool) {
					if alive {
						searchFocusedSig.Set(foc)
					}
				})

				keys := overlay.TrackPreedit(editor, hub)
				editor.OnTextKey(func(k ui.TextKey) bool {
					return k.Key == ui.KeyEnter && keys.Composing(k)
				})
				editor.OnSubmit(func() {
					if keys.Marked() {
						return
					}
					searchEnter()
				})
				keys.OnShortcut(editor.Element, 0, ui.KeyDown, searchEnter)
				keys.OnShortcut(editor.Element, 0, ui.KeyEscape, func() {
					if fn := ui.Untrack(readOnDismiss); fn != nil {
						fn()
					}
				})

				if cfg.focusOnMount {
					editor.Focus()
				}
			}).Style(s.Width(s.Fill), s.MinWidth(0))
		}
		if searchDyn {
			ui.Show(readSearch, buildSearch)
		} else if ui.Untrack(readSearch) {
			buildSearch()
		}

		// Summary or count/partial status header.
		hasSummaryHeader := ui.NewMemo(func() bool {
			return readSummary() != ""
		})
		hasCountHeader := ui.NewMemo(func() bool {
			return readSummary() == "" && (readSearch() || readIncomplete())
		})

		ui.Show(hasSummaryHeader, func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(28),
				s.NoShrink(true),
				s.Padding(6, 2, 4, 2),
				s.Gap(8),
				s.Align(s.Center),
			).Children(func() {
				ui.Text(readSummary).
					Role(ui.RoleStatus).
					Style(
						s.Grow(1),
						s.MinWidth(0),
						s.SingleLine(true),
						s.Ellipsis("…"),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
						}),
					)
				ui.Show(func() bool { return normQuerySig.Get() != "" }, func() {
					tag.Tag(func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "messageNavMatches", map[string]any{"count": visibleCountSig.Get()})
					}, tag.Options{
						Size:       tag.TagMicro,
						Borderless: true,
					}).Role(ui.RoleStatus).Style(s.FontFeatures("tnum"))
				})
			})
		})

		ui.Show(hasCountHeader, func() {
			ui.Text(func() string {
				key := "messageNavCount"
				if readIncomplete() {
					key = "messageNavPartial"
				}
				return i18n.TextFor(i18n.ResolveLocaleIn(c), key, map[string]any{"count": visibleCountSig.Get()})
			}).Role(ui.RoleStatus).Style(
				s.Height(28),
				s.Padding(6, 2, 4, 2),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
				}),
			)
		})

		// Empty / no-matches state with optional Clear search button.
		ui.Show(func() bool { return visibleCountSig.Get() == 0 }, func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.Padding(16, 4),
				s.Gap(8),
			).Children(func() {
				ui.Text(func() string {
					key := "messageNavEmpty"
					if normQuerySig.Get() != "" {
						key = "messageNavNoMatches"
					}
					return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
				}).Role(ui.RoleStatus).Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Label), s.TextColor(tok.Text.Muted))
				}))

				ui.Show(func() bool { return normQuerySig.Get() != "" }, func() {
					clearBtn := button.Button(func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "messageNavClearSearch", nil)
					}, button.Options{
						Style: button.Style{
							Variant:          button.Quiet,
							Size:             button.Small,
							ReduceMotionFunc: reduced.Get,
						},
					}).Style(s.AlignSelf(s.Start))
					clearBlocked := attachSelfReleaseGuard(clearBtn, probe)
					clearBtn.OnClick(func() {
						if clearBlocked() || !allowAction() {
							return
						}
						querySig.Set("")
						if editorEl.Valid() {
							editorEl.Focus()
						}
					})
				})
			})
		})

		// Virtualized entry list.
		list = ui.List(itemsSig, func(it dirRowItem) entryRowKey {
			return makeRowKey(it.entry.ID)
		}, func(it dirRowItem, _ ui.ListRow) {
			entryID := it.entry.ID
			readRow := func() (int, Entry, bool) {
				_ = dataVer.Get()
				return lookupRow(entryID)
			}

			isCurrent := func() bool {
				aid := readActiveID()
				return aid != "" && entryID == aid
			}
			isSelected := func() bool {
				rowIdx, _, ok := readRow()
				if !ok {
					return false
				}
				previewTarget := normQuerySig.Get() != "" && rowIdx == 0 && searchFocusedSig.Get()
				listSelected := selectedKeySig.Get() == makeRowKey(entryID) && list != nil && list.Valid() && list.Focused()
				return listSelected || previewTarget
			}

			b := ui.ButtonBase().
				TabStop(false).
				KeepFocus().
				Label(func() string {
					_, e, _ := readRow()
					return e.Label
				}).
				Description(func() string {
					_, e, _ := readRow()
					revertedText := ""
					if e.Reverted {
						revertedText = i18n.TextFor(i18n.ResolveLocaleIn(c), "messageNavReverted", nil)
					}
					return messagenavcore.RowDescription(e.Meta, e.Detail, revertedText, e.Reverted)
				}).
				Selected(isSelected).
				Busy(func() bool {
					pid := readPendingID()
					return pid != "" && entryID == pid
				}).
				Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						num := readNumbered()
						cur := isCurrent()
						sel := isSelected()
						red := reduced.Get()
						rtl := rtlReader.Get()

						attrs := []s.Attr{s.Radius(tok.Radius.Control)}
						if num {
							coarse := c.Preferences().Pointer == ui.PointerCoarse
							padRight, padLeft := float32(10), float32(9)
							if rtl {
								padRight, padLeft = 9, 10
							}
							attrs = append(attrs,
								s.MinHeight(messagenavcore.DirectoryMinRowHeight(coarse)),
								s.Padding(8, padRight, 8, padLeft),
							)
						} else {
							attrs = append(attrs,
								s.Height(76),
								s.Padding(8, 10),
							)
						}

						if cur || sel {
							attrs = append(attrs,
								s.Background(tok.Selection.Surface),
								s.BorderWidth(theme.BorderWidthBase),
								s.BorderColor(tok.Selection.Border),
								s.Hover(s.Background(tok.Selection.SurfaceHover)),
								s.Pressed(s.Background(tok.Selection.SurfacePressed)),
							)
						} else if tok.Traits.StrokeElevation {
							attrs = append(attrs,
								s.Background(tok.Surface.Base),
								s.BorderWidth(theme.BorderWidthBase),
								s.BorderColor(s.Transparent),
								s.Hover(s.BorderColor(tok.Action.GhostBorderHover)),
								s.Pressed(s.BorderColor(tok.Action.GhostBorderPressed)),
							)
						} else {
							attrs = append(attrs,
								s.Background(s.Transparent),
								s.Hover(s.Background(tok.Action.GhostHover)),
								s.Pressed(s.Background(tok.Action.GhostPressed)),
							)
						}
						if !red {
							attrs = append(attrs, ui.Animate(rowHoverTransition))
						}
						return s.Of(attrs...)
					}),
				)

			if activeDyn {
				ui.Watch(isCurrent, func(cur, _ bool) {
					if !b.Valid() {
						return
					}
					if cur {
						b.Current(ui.CurrentLocation)
					} else {
						b.Current(ui.CurrentNone)
					}
				})
			} else if ui.Untrack(isCurrent) {
				b.Current(ui.CurrentLocation)
			}

			b.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if !ui.Untrack(isCurrent) {
					return
				}
				tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
				marker := paintutil.Color(p.Theme(), tok.Selection.Mark)
				x, y, w, h := messagenavcore.ActiveMarkerRect(r.X, r.Y, r.W, r.H, rtlReader.Peek())
				p.Fill(ui.Rect{X: x, Y: y, W: w, H: h}, marker, 1.25)
			})

			rowBlocked := attachSelfReleaseGuard(b, probe)
			b.OnPointer(func(ev ui.PointerEvent) {
				switch ev.Kind {
				case ui.PointerPress:
					if ev.Button == 0 {
						suppressPointerSelect = true
					}
				case ui.PointerRelease, ui.PointerCancel:
					if ev.Kind == ui.PointerCancel || ev.Button == 0 {
						suppressPointerSelect = false
					}
				}
			})
			b.OnClick(func() {
				if rowBlocked() {
					return
				}
				clickEntryID(entryID)
			})

			b.Children(func() {
				buildNumbered := func() {
					renderSourceRow(c, &st.core.TextScratch, tokens, readRow, normQuerySig.Get, isCurrent, numberWidthMemo.Get)
				}
				buildFull := func() {
					ui.Column().Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.Gap(4),
					).Children(func() {
						ui.Row().Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.Gap(6),
							s.Align(s.Center),
						).Children(func() {
							ui.Show(func() bool {
								_, e, _ := readRow()
								return e.Kind == Chapter
							}, func() {
								ui.Box().Style(
									s.Size(s.Px(5), s.Px(5)),
									s.NoShrink(true),
									s.Dynamic(func() s.Attr {
										tok := tokens.Get()
										return s.Of(s.Radius(tok.Radius.Micro), s.Background(tok.Action.InlineText))
									}),
								)
							})
							highlightSpans(&st.core.TextScratch, tokens, func() string {
								_, e, _ := readRow()
								return e.Meta
							}, normQuerySig.Get, false).Style(
								s.Grow(1),
								s.MinWidth(0),
								s.SingleLine(true),
								s.Ellipsis("…"),
								s.Dynamic(func() s.Attr {
									tok := tokens.Get()
									return s.Of(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Muted))
								}),
							)
						})

						highlightSpans(&st.core.TextScratch, tokens, func() string {
							_, e, _ := readRow()
							return e.Label
						}, normQuerySig.Get, true).Style(
							s.FontWeight(s.Medium),
							s.Width(s.Fill),
							s.MinWidth(0),
							s.SingleLine(true),
							s.Ellipsis("…"),
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								return s.Of(s.FontSize(tok.Typography.Label), s.TextColor(tok.Text.Primary))
							}),
						)

						highlightSpans(&st.core.TextScratch, tokens, func() string {
							_, e, _ := readRow()
							return e.Detail
						}, normQuerySig.Get, true).Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.SingleLine(true),
							s.Ellipsis("…"),
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
							}),
						)
					})
				}

				if numberedDyn {
					ui.DynamicOn(readNumbered, func(num bool) {
						if num {
							buildNumbered()
						} else {
							buildFull()
						}
					})
				} else if ui.Untrack(readNumbered) {
					buildNumbered()
				} else {
					buildFull()
				}
			})
		})

		list.Select(selectedKeySig).
			SelectionColor(s.Transparent).
			SelectionTextColor(s.Palette.Text).
			RowStyle(s.Of(s.Hover(s.Background(s.Transparent)), s.Pressed(s.Background(s.Transparent)))).
			RowLabel(func(it dirRowItem) string {
				return messagenavcore.RowLabel(it.entry.Meta, it.entry.Label)
			}).
			TrackScroll(viewport).
			Label(readLabel).
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Grow(1),
				s.MinHeight(0),
				s.Background(s.Transparent),
			)

		// Apply or clear top/bottom scroll edge fade mask reactively.
		ui.Watch(func() [5]any {
			return [5]any{
				readNumbered(),
				math.Float32bits(viewport.Y()),
				math.Float32bits(viewport.MaxY()),
				math.Float32bits(list.Size().Get().Height),
				tokens.Get().Border.Control,
			}
		}, func(_, _ [5]any) {
			if !alive || list == nil || !list.Valid() {
				return
			}
			applySourceEdges(list.Element, ui.Untrack(readNumbered), viewport, list.Size().Peek().Height, tokens.Peek().Border.Control)
		})

		list.OnKey(func(ev ui.KeyEvent) bool {
			if !alive || isDisabledNow() {
				return false
			}
			if ev.Mods == 0 && ev.Key == ui.KeyEscape && ui.Untrack(readSearch) {
				if fn := ui.Untrack(readOnDismiss); fn != nil {
					fn()
				} else if editorEl.Valid() {
					editorEl.Focus()
				}
				return true
			}
			return false
		})

		list.OnActivate(func(_ dirRowItem) {
			if !alive || !ui.Untrack(list.Focused) {
				return
			}
			chooseCursor()
		})

		readers.WatchSnapshot(selectedKeySig.Get, func(next, prev entryRowKey) {
			if !alive || next == lastSyncedKey {
				return
			}
			lastSyncedKey = next
			if suppressPointerSelect || !next.valid {
				return
			}
			if idx, ok := indexMap[next.id]; ok {
				st.core.Cursor = idx
				st.core.Inspected = next.id
				chooseCursor()
			}
		})

		applyScroll(initQueryChanged, initScrollCmd, initActiveIdx)
	})

	// Reactively re-project when entries, query, or filtering options change.
	hasReactiveDir := cfg.src.dynamic || searchDyn || numberedDyn || chaptersDyn || activeDyn || true
	if hasReactiveDir {
		type dirSnap struct {
			view     entryView
			rawQuery string
			search   bool
			numbered bool
			chapters bool
			activeID string
		}
		firstDir := true
		ui.WatchFunc(func() dirSnap {
			return dirSnap{
				view:     cfg.src.readView(),
				rawQuery: querySig.Get(),
				search:   readSearch(),
				numbered: readNumbered(),
				chapters: readChapters(),
				activeID: readActiveID(),
			}
		}, func(next, _ dirSnap) {
			if !alive {
				return
			}
			if firstDir {
				firstDir = false
				return
			}
			queryChanged, scrollCmd, activeIdx := project(next.view, next.rawQuery, next.search, next.numbered, next.chapters)
			dataVer.Set(dataVer.Peek() + 1)
			applyScroll(queryChanged, scrollCmd, activeIdx)
		}, nil)
	}

	ui.OnCleanup(func() {
		alive = false
		sourceSnap = entryView{}
		display = directoryDisplay{}
		indexMap = nil
		itemsSig.Set(nil)
		st.core.ResetDirectory()
	})

	return root
}

func applySourceEdges(list ui.Element, numbered bool, viewport *ui.ScrollState, listH float32, opaque s.Color) {
	if !numbered {
		list.Mask()
		return
	}
	topFade, bottomFade, edge, active := messagenavcore.ScrollEdgeStops(ui.Untrack(viewport.Y), ui.Untrack(viewport.MaxY), listH)
	if !active {
		list.Mask()
		return
	}
	top, bottom := opaque, opaque
	if topFade {
		top = s.Transparent
	}
	if bottomFade {
		bottom = s.Transparent
	}
	list.Mask(ui.Mask{
		Image: ui.LinearGradient{
			Angle: 180,
			Stops: []ui.GradientStop{
				{Color: top, At: 0},
				{Color: opaque, At: edge},
				{Color: opaque, At: 1 - edge},
				{Color: bottom, At: 1},
			},
		},
	})
}

func turnNumberWidth(c *ui.Context, tok *theme.Tokens, maxRound int) float32 {
	digits := messagenavcore.TurnNumberDigits(maxRound)
	if digits == 0 {
		return 16
	}
	sample := strings.Repeat("8", digits)
	regular := c.ShapeText(sample, s.Of(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Micro)), 0).Width
	bold := c.ShapeText(sample, s.Of(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Micro), s.FontWeight(s.Semibold)), 0).Width
	return max(float32(16), regular, bold) + 1
}

func renderSourceRow(
	c *ui.Context,
	scratch *messagenavcore.TextScratch,
	tokens ui.Reader[*theme.Tokens],
	readRow func() (int, Entry, bool),
	readQuery func() string,
	isCurrent func() bool,
	readNumWidth func() float32,
) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(8),
		s.Align(s.Start),
	).Children(func() {
		ui.Text(func() string {
			_, e, _ := readRow()
			return messagenavcore.TurnNumberText(e.Round)
		}).Style(
			s.TextAlign(s.End),
			s.Padding(3, 0, 0, 0),
			s.SingleLine(true),
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				_, e, _ := readRow()
				cur := isCurrent()
				numColor := tok.Text.Muted
				numWeight := s.Regular
				if cur {
					numColor = tok.Text.Secondary
					numWeight = s.Semibold
					if e.Kind == Chapter {
						numColor = tok.Action.InlineText
					}
				}
				return s.Of(
					s.Font(tok.Typography.MonoFont),
					s.FontSize(tok.Typography.Micro),
					s.FontWeight(numWeight),
					s.TextColor(numColor),
					s.Width(readNumWidth()),
				)
			}),
		)

		ui.Show(func() bool {
			_, e, _ := readRow()
			return e.Kind == Chapter
		}, func() {
			ui.Box().Style(
				s.Size(s.Px(5), s.Px(5)),
				s.Margin(6.5, 0, 0, 0),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.Radius(tok.Radius.Micro), s.Background(tok.Action.InlineText))
				}),
			)
		})

		highlightSpans(scratch, tokens, func() string {
			_, e, _ := readRow()
			return messagenavcore.SourceText(e.Label, e.Detail, readQuery())
		}, readQuery, true).Style(
			s.LineHeight(1.46),
			s.Grow(1),
			s.MinWidth(0),
			s.MaxLines(2),
			s.Ellipsis("…"),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				_, e, _ := readRow()
				cur := isCurrent()
				ink := tok.Text.Primary
				weight := s.Regular
				if cur {
					weight = s.Medium
				}
				if e.Kind == Chapter {
					ink = tok.Action.InlineText
					if cur {
						weight = s.Semibold
					}
				}
				if e.Reverted {
					ink = tok.Text.Muted
					weight = s.Regular
				}
				return s.Of(
					s.FontSize(tok.Typography.Label),
					s.FontWeight(weight),
					s.TextColor(ink),
				)
			}),
		)

		ui.Show(func() bool {
			_, e, _ := readRow()
			return e.Reverted
		}, func() {
			ui.Box().Style(
				s.Padding(1, 5),
				s.Margin(2, 0, 0, 0),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.Radius(tok.Radius.Control), s.Background(tok.Surface.Subtle))
				}),
			).Children(func() {
				ui.Text(func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "messageNavReverted", nil)
				}).Style(
					s.SingleLine(true),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Muted))
					}),
				)
			})
		})
	})
}

func highlightSpans(
	scratch *messagenavcore.TextScratch,
	tokens ui.Reader[*theme.Tokens],
	readText func() string,
	readQuery func() string,
	excerpt bool,
) ui.Element {
	return ui.Spans(func() []ui.Span {
		text := readText()
		query := readQuery()
		tok := tokens.Get()
		var display string
		var hlSpans []messagenavcore.HighlightSpan
		if excerpt {
			display, hlSpans = messagenavcore.ExcerptHighlightSpans(text, query, scratch)
		} else {
			display = text
			hlSpans = messagenavcore.HighlightSpans(text, query, scratch)
		}
		if len(hlSpans) == 0 {
			return []ui.Span{{}}
		}
		if len(hlSpans) == 1 && !hlSpans[0].Matched {
			return []ui.Span{{Text: display}}
		}
		matchStyle := s.Of(
			s.Background(tok.Selection.TextSurface),
			s.TextColor(tok.Text.Primary),
			s.FontWeight(s.Semibold),
		)
		spans := make([]ui.Span, len(hlSpans))
		for i, sp := range hlSpans {
			if sp.Matched {
				spans[i] = ui.Span{Text: display[sp.Start:sp.End], Style: matchStyle}
			} else {
				spans[i] = ui.Span{Text: display[sp.Start:sp.End]}
			}
		}
		return spans
	})
}
