package messagenav

import (
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/messagenavcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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

type dirMountConfig struct {
	src           entrySource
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
	return mountDirectorySource(s, listSource(entries), o)
}

func mountDirectorySource(s *State, src entrySource, o DirectoryOptions) ui.Element {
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
	readChapters, _, _ := readers.InitialBool(o.ChaptersOnly, o.ChaptersOnlyFunc)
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

	// Read the projection and active location together for a batched update.
	// A location change alone must not publish an in-place host edit.
	type results struct {
		rows     *entrySnapshot
		query    string
		maxRound int
	}
	previousQuery := st.core.LastQuery
	rows := ui.NewSignal(&entrySnapshot{}).OwnedWrite()
	project := readers.Memo(func() results {
		view := cfg.src.readView()
		numbered, chapters := readNumbered(), readChapters()
		query, _ := st.core.SyncQuery(readSearch(), querySig.Get())
		projection := &st.core.Directory
		filtered, maxRound := projection.Apply(&view, query, numbered, chapters)
		n, at := view.EntryCount(), view.entryAt
		if filtered {
			n = projection.EntryCount()
			at = func(i int) Entry { return fromCoreEntry(projection.EntryAt(i)) }
		}
		return results{snapshotEntries(rows.Peek(), n, at), query, maxRound}
	})
	// Available rows can be shown before an asynchronous active ID arrives.
	initial := project.Peek()
	if initial.rows != nil {
		rows.Set(initial.rows)
	}
	selection := newEntrySelection(&st.core, rows)
	visibleCount := func() int { return len(rows.Get().items) }
	maxRoundSig := ui.NewSignal(initial.maxRound).OwnedWrite()
	normQuerySig := ui.NewSignal(initial.query).OwnedWrite()
	searchFocusedSig := ui.NewSignal(false).OwnedWrite()

	var list *entryList
	var editorEl ui.Element
	alive := true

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

	probe := paintutil.ObserveHost(root)
	tokens := probe.Tokens()
	rtlReader := mount.WatchRTL(c, root)
	isDisabledNow := probe.IsDisabledSync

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
		live := readers.UntrackValue(cfg.src.readView)
		full := entryCatalog(live.entries)
		numbered := ui.Untrack(readNumbered)
		chapters := ui.Untrack(readChapters)
		if navID, ok := st.core.ChooseCursor(&rows.Peek().items, &full, normQuerySig.Peek(), numbered, chapters, live.excludeReverted); ok {
			selection.syncDisplayedCursor(navID)
			if fn := readers.UntrackValue(readOnNavigate); fn != nil {
				fn(navID)
			}
		}
	}

	clickEntryID := func(id string) {
		if !allowAction() {
			return
		}
		live := readers.UntrackValue(cfg.src.readView)
		full := entryCatalog(live.entries)
		numbered := ui.Untrack(readNumbered)
		chapters := ui.Untrack(readChapters)
		if navID, ok := st.core.SelectMatchingByID(&full, id, normQuerySig.Peek(), numbered, chapters, live.excludeReverted); ok {
			selection.syncDisplayedCursor(navID)
			if list != nil && list.Valid() {
				list.Focus()
			}
			if fn := readers.UntrackValue(readOnNavigate); fn != nil {
				fn(navID)
			}
		}
	}

	searchEnter := func() {
		if !allowAction() {
			return
		}
		live := readers.UntrackValue(cfg.src.readView)
		full := entryCatalog(live.entries)
		numbered := ui.Untrack(readNumbered)
		chapters := ui.Untrack(readChapters)
		navID, _, ok := st.core.SearchEnter(&rows.Peek().items, &full, normQuerySig.Peek(), numbered, chapters, live.excludeReverted)
		if !ok {
			return
		}
		selection.syncDisplayedCursor(navID)
		if list != nil && list.Valid() {
			list.ScrollTo(st.core.Cursor, 0)
			list.Focus()
		}
		if fn := readers.UntrackValue(readOnNavigate); fn != nil {
			fn(navID)
		}
	}

	numberWidthMemo := ui.NewMemo(func() float32 {
		if !readNumbered() {
			return 0
		}
		return turnNumberWidth(c, tokens.Get(), maxRoundSig.Get())
	})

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
					if fn := readers.UntrackValue(readOnDismiss); fn != nil {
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
						paintutil.Caption(tokens),
					)
				ui.Show(func() bool { return normQuerySig.Get() != "" }, func() {
					tag.Tag(func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "messageNavMatches", map[string]any{"count": visibleCount()})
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
				return i18n.TextFor(i18n.ResolveLocaleIn(c), key, map[string]any{"count": visibleCount()})
			}).Role(ui.RoleStatus).Style(
				s.Height(28),
				s.Padding(6, 2, 4, 2),
				paintutil.Caption(tokens),
			)
		})

		// Empty / no-matches state with optional Clear search button.
		ui.Show(func() bool { return visibleCount() == 0 }, func() {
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
					clearBlocked := mount.GuardSelfRelease(clearBtn, probe)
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
		list = selection.list(viewport, readLabel, func(entryID, key string) {
			readRow := func() (int, Entry, bool) {
				i, e := rows.Get().lookup(entryID)
				return i, e, i >= 0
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
				listSelected := selection.key.Get() == key && list != nil && list.Valid() && list.Focused()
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

			rowBlocked := mount.GuardSelfRelease(b, probe)
			selection.bindPress(b)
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
								paintutil.MicroCaption(tokens),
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
							paintutil.PrimaryLabel(tokens),
						)

						highlightSpans(&st.core.TextScratch, tokens, func() string {
							_, e, _ := readRow()
							return e.Detail
						}, normQuerySig.Get, true).Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.SingleLine(true),
							s.Ellipsis("…"),
							paintutil.Caption(tokens),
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

		list.Style(s.MinWidth(0), s.Grow(1))

		// Apply or clear top/bottom scroll edge fade mask reactively.
		type edges struct {
			numbered        bool
			y, maxY, height uint32
			color           s.Color
		}
		readers.WatchSnapshot(func() edges {
			return edges{
				readNumbered(), math.Float32bits(viewport.Y()), math.Float32bits(viewport.MaxY()),
				math.Float32bits(list.Size().Get().Height), tokens.Get().Border.Control,
			}
		}, func(next, _ edges) {
			if !alive || list == nil || !list.Valid() {
				return
			}
			applySourceEdges(list.Element, next.numbered, viewport, math.Float32frombits(next.height), next.color)
		})

		list.OnKey(func(ev ui.KeyEvent) bool {
			if !alive || isDisabledNow() {
				return false
			}
			if ev.Mods == 0 && ev.Key == ui.KeyEscape && ui.Untrack(readSearch) {
				if fn := readers.UntrackValue(readOnDismiss); fn != nil {
					fn()
				} else if editorEl.Valid() {
					editorEl.Focus()
				}
				return true
			}
			return false
		})

		list.OnActivate(func(_ string) {
			if !alive || !ui.Untrack(list.Focused) {
				return
			}
			chooseCursor()
		})

		selection.watchKeys(list, chooseCursor)

		type inspection struct {
			results
			active string
		}
		readers.WatchSnapshot(func() inspection {
			return inspection{project.Get(), readActiveID()}
		}, func(next, _ inspection) {
			if !alive || !list.Valid() {
				return
			}
			rows.Set(next.rows)
			maxRoundSig.Set(next.maxRound)
			normQuerySig.Set(next.query)
			idx, cmd := selection.inspect(next.active)
			changed := next.query != previousQuery
			previousQuery = next.query
			n := len(next.rows.items)
			if ui.Untrack(readNumbered) && (changed || n == 0) {
				minH := messagenavcore.DirectoryMinRowHeight(readers.UntrackValue(c.Preferences).Pointer == ui.PointerCoarse)
				if listH := list.Size().Peek().Height; listH <= 0 || float32(n)*minH <= listH {
					list.Mask()
				}
			}
			if changed && next.query != "" && n > 0 {
				list.ScrollTo(0, 0)
			} else {
				revealEntry(list, idx, cmd)
			}
		})
	})

	ui.OnCleanup(func() {
		alive = false
		rows.Set(&entrySnapshot{})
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
					paintutil.MicroCaption(tokens),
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
