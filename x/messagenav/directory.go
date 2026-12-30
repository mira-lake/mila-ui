package messagenav

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/mira-lake/mila-ui/internal/uikernel/messagenavcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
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
type DirectoryOptions struct {
	Options
	// Search enables local case-insensitive filtering over the supplied entries.
	Search bool
	// ChaptersOnly filters presentation to Chapter entries without changing anchor IDs.
	ChaptersOnly bool
	// Incomplete reactively indicates that only a partial subset of conversation history is loaded.
	Incomplete prop.Bool
	// Numbered displays source prompts with original turn numbers and supports
	// exact numeric queries (optionally prefixed by #).
	Numbered bool
	// Summary replaces the local result count with a host-supplied index summary.
	Summary prop.Text
	// OnDismiss replaces result-to-query Escape behavior in an anchored panel.
	OnDismiss func()
}

type dirMountConfig struct {
	src               entrySource
	fillHeight        bool
	preserveMount     bool
	listRef, clearRef *ui.Element
	floating          bool
	extGuard          func() bool
	onEditorMount     func(*ui.TextInputElement)
}

type dirResults struct {
	base     *entrySnapshot
	rows     *entrySnapshot
	query    string
	maxRound int
}

// Directory renders a virtual, bounded turn/chapter index with optional local
// search. Typing never navigates. Click or native arrows navigate; Enter repeats
// the inspected anchor. Escape returns focus from results to the query editor.
// Passing a nil state returns an empty element.
func Directory[V ui.ListValue[Entry]](s *State, entries V, o DirectoryOptions) ui.Element {
	if s == nil {
		return ui.Element{}
	}
	return mountDirectory(s, o, dirMountConfig{src: listSource(entries)})
}

func mountDirectory(st *State, o DirectoryOptions, cfg dirMountConfig) ui.Element {
	c := ui.Current()
	reduced := motion.Reduced()

	querySig := st.ensureQuery()
	viewport := st.ensureViewport()

	st.core.BeginDirectoryMount(o.Numbered)

	// Read the projection and active location together for a batched update.
	// A location change alone must not publish an in-place host edit.
	previousQuery := st.core.LastQuery
	rows := ui.NewSignal(&entrySnapshot{}).OwnedWrite()
	project := ui.NewMemoFunc(func() *dirResults {
		view := cfg.src.readView()
		query, _ := st.core.SyncQuery(o.Search, querySig.Get())
		if view.index != nil {
			snap := view.index
			if query != "" {
				snap = view.search(query)
			}
			return &dirResults{base: view.index, rows: snap, query: query, maxRound: snap.index.MaxRound}
		}
		projection := &st.core.Directory
		filtered, maxRound := projection.Apply(&view, query, o.Numbered, o.ChaptersOnly)
		var snap *entrySnapshot
		if filtered {
			snap = snapshotEntries(rows.Peek(), projection.EntryCount(), func(i int) Entry {
				return fromCoreEntry(projection.EntryAt(i))
			})
		} else {
			snap = snapshotView(rows.Peek(), &view)
		}
		return &dirResults{rows: snap, query: query, maxRound: maxRound}
	}, func(a, b *dirResults) bool {
		return a != nil && b != nil && *a == *b
	})

	// Available rows can be shown before an asynchronous active ID arrives.
	initial := project.Peek()
	if initial != nil && initial.rows != nil {
		rows.Set(initial.rows)
	}
	selection := newEntrySelection(&st.core, rows, cfg.src.indexed)
	visibleCount := func() int { return rows.Get().EntryCount() }
	initMaxRound, initQuery := 0, ""
	if initial != nil {
		initMaxRound, initQuery = initial.maxRound, initial.query
	}
	maxRoundSig := ui.NewSignal(initMaxRound).OwnedWrite()
	normQuerySig := ui.NewSignal(initQuery).OwnedWrite()
	searchFocusedSig := ui.NewSignal(false).OwnedWrite()

	var list *entryList
	var editorEl ui.Element
	var clearFocus mount.HandoffOnRemoval
	alive := true

	heightAttr := s.Height(messagenavcore.DefaultHeight(o.Height))
	if cfg.fillHeight {
		heightAttr = s.Of(s.Height(s.Fill), s.MinHeight(0))
	}
	readLabel := func() string { return prop.ReadText(o.Label) }
	root := ui.Column().
		Role(ui.RoleNavigation).
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			heightAttr,
		)
	mount.BindLabel(root, o.Label)

	tokens := paintutil.ObserveTheme(root)
	rootDis := paintutil.DisabledProbe(root)
	isDisabledNow := func() bool { return paintutil.DisabledNow(root, rootDis) }
	rtlReader := mount.WatchRTL(c, root)

	allowAction := func() bool {
		if !alive || isDisabledNow() {
			return false
		}
		if cfg.extGuard != nil && !cfg.extGuard() {
			return false
		}
		return true
	}

	liveCatalog := func() (messagenavcore.EntryCatalog, bool) {
		live := readers.UntrackValue(cfg.src.readView)
		if live.index != nil {
			// Revalidate against the latest query without resampling the
			// index or resolving entries before the target.
			if cur := project.Peek(); cur != nil && cur.base == live.index && cur.rows != nil && (!o.Search || cur.query == kernelbase.NormalizeQuery(querySig.Peek())) {
				return cur.rows, live.excludeReverted
			}
			return &entrySnapshot{}, live.excludeReverted
		}
		return live.catalog(), live.excludeReverted
	}
	chooseCursor := func() {
		if !allowAction() {
			return
		}
		full, exclude := liveCatalog()
		if navID, ok := st.core.ChooseCursor(rows.Peek(), full, normQuerySig.Peek(), o.Numbered, o.ChaptersOnly, exclude); ok {
			selection.syncDisplayedCursor(navID)
			if o.OnNavigate != nil {
				o.OnNavigate(navID)
			}
		}
	}

	clickEntryID := func(id string) {
		if !allowAction() {
			return
		}
		full, exclude := liveCatalog()
		if navID, ok := st.core.SelectMatchingByID(full, id, normQuerySig.Peek(), o.Numbered, o.ChaptersOnly, exclude); ok {
			selection.syncDisplayedCursor(navID)
			if list != nil && list.Valid() {
				list.Focus()
			}
			if o.OnNavigate != nil {
				o.OnNavigate(navID)
			}
		}
	}

	searchEnter := func() {
		if !allowAction() {
			return
		}
		full, exclude := liveCatalog()
		navID, _, ok := st.core.SearchEnter(rows.Peek(), full, normQuerySig.Peek(), o.Numbered, o.ChaptersOnly, exclude)
		if !ok {
			return
		}
		selection.syncDisplayedCursor(navID)
		if list != nil && list.Valid() {
			list.ScrollTo(st.core.Cursor, 0)
			list.Focus()
		}
		if o.OnNavigate != nil {
			o.OnNavigate(navID)
		}
	}

	var (
		numberWidthMemo   ui.Reader[float32]
		revertedWidthMemo ui.Reader[float32]
	)
	if o.Numbered {
		numberWidthMemo = ui.NewMemo(func() float32 {
			return turnNumberWidth(c, tokens.Get(), maxRoundSig.Get())
		})
		revertedWidthMemo = ui.NewMemo(func() float32 {
			tok := tokens.Get()
			label := i18n.TextFor(i18n.ResolveLocaleIn(c), "messageNavReverted", nil)
			return c.ShapeText(label, s.Of(s.Font(tok.Typography.UIFont), s.FontSize(tok.Typography.Micro)), 0).Width + 10
		})
	}
	listWidthSig := ui.NewSignal[float32](0).OwnedWrite()
	activeIDSig := mirrorOptionalText(o.ActiveID)
	pendingIDSig := mirrorOptionalText(o.PendingID)
	var activeSel, pendingSel *ui.Selector[string]
	if activeIDSig != nil {
		activeSel = ui.NewSelector(activeIDSig)
	}
	if pendingIDSig != nil {
		pendingSel = ui.NewSelector(pendingIDSig)
	}
	var selectedSel *ui.Selector[uint64]

	root.Children(func() {
		// Search input (wrapped in dedicated InputHub so caller ObserveInput on
		// Directory's returned root never clobbers IME composition tracking).
		if o.Search {
			hub := overlay.NewInputHub()
			var keys *overlay.PreeditTracker
			searchWrap := hub.Wrap(func() {
				editor := input.Input(querySig, input.Options{
					Label:       i18n.Live(c, "messageNavSearch"),
					Placeholder: i18n.Live(c, "messageNavPlaceholder"),
					Icon:        icons.Search,
				})
				editorEl = editor.Element
				clearFocus.Bind(editorEl)
				if cfg.onEditorMount != nil {
					cfg.onEditorMount(editor)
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

				keys = overlay.TrackPreedit(editor, hub)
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
				if o.OnDismiss != nil {
					keys.OnShortcut(editor.Element, 0, ui.KeyEscape, o.OnDismiss)
				}

			}).Style(s.Width(s.Fill), s.MinWidth(0))
			if o.OnDismiss == nil {
				searchWrap.OnKey(func(k ui.KeyEvent) bool {
					return k.Mods == 0 && k.Key == ui.KeyEscape && keys != nil && keys.Marked()
				})
			}
		}

		// Summary or count/partial status header.
		summary := ui.NewMemo(func() string { return prop.ReadText(o.Summary) })
		ui.Show(func() bool { return summary.Get() != "" }, func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(28),
				s.NoShrink(true),
				s.Padding(6, 2, 4, 2),
				s.Gap(8),
				s.Align(s.Center),
			).Children(func() {
				mount.Text(summary.Get,
					s.Grow(1),
					s.MinWidth(0),
					s.SingleLine(true),
					s.Ellipsis("…"),
					paintutil.Caption(tokens),
				).Role(ui.RoleStatus)
				ui.Show(func() bool { return normQuerySig.Get() != "" }, func() {
					tag.Tag(func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "messageNavMatches", map[string]any{"count": visibleCount()})
					}, tag.Options{
						Size:       tag.Micro,
						Borderless: true,
					}).Role(ui.RoleStatus).Style(s.FontFeatures("tnum"))
				})
			})
		})

		ui.Show(func() bool {
			return summary.Get() == "" && (o.Search || prop.ReadBool(o.Incomplete))
		}, func() {
			ui.Text(func() string {
				key := "messageNavCount"
				if prop.ReadBool(o.Incomplete) {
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
				}).Role(ui.RoleStatus).Style(
					paintutil.LabelSize(tokens),
					paintutil.MutedText(tokens),
				)

				ui.Show(func() bool { return normQuerySig.Get() != "" }, func() {
					clearBtn := button.Button(i18n.Live(c, "messageNavClearSearch"), button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).Style(s.AlignSelf(s.Start))
					clearFocus.Watch(clearBtn)
					if cfg.clearRef != nil {
						clearBtn.Ref(cfg.clearRef)
					}
					blocked := mount.GuardTargetRelease(clearBtn, func() func() bool {
						query := querySig.Peek()
						return func() bool { return querySig.Peek() == query }
					})
					clearBtn.OnClick(func() {
						if blocked() || !allowAction() {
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
		list = selection.list(viewport, readLabel, nil, func(e Entry, key uint64) {
			entryID := e.ID
			isCurrent := func() bool {
				return activeSel != nil && entryID != "" && activeSel.Is(entryID)
			}
			isSelected := func() bool {
				return selectedSel != nil && selectedSel.Is(key)
			}

			b := ui.ButtonBase().
				Key(makeRowKey(entryID).String()).
				TabStop(false).
				KeepFocus().
				Label(e.Label).
				Description(func() string {
					revertedText := ""
					if e.Reverted {
						revertedText = i18n.TextFor(i18n.ResolveLocaleIn(c), "messageNavReverted", nil)
					}
					return messagenavcore.RowDescription(e.Meta, e.Detail, revertedText, e.Reverted)
				}).
				Checked(isSelected).
				Busy(func() bool {
					return pendingSel != nil && entryID != "" && pendingSel.Is(entryID)
				}).
				Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						cur := isCurrent()
						sel := isSelected()
						red := reduced.Get()
						rtl := rtlReader.Get()

						attrs := []s.Attr{s.Radius(tok.Radius.Control)}
						if o.Numbered {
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
						} else if tok.Selection.Outline.A != 0 {
							if bg := tok.RestingSurface(s.Color{}); bg.IsSet() {
								attrs = append(attrs,
									s.Background(bg),
									s.BorderWidth(theme.BorderWidthBase),
									s.BorderColor(s.Transparent),
									s.Hover(
										s.Background(bg),
										s.BorderColor(tok.Action.GhostBorderHover),
									),
									s.Pressed(
										s.Background(bg),
										s.BorderColor(tok.Action.GhostBorderPressed),
									),
								)
							} else {
								attrs = append(attrs,
									s.Background(s.Transparent),
									s.Hover(
										s.Background(tok.Action.GhostHover),
										theme.InsideStrokeStyle(theme.BorderWidthBase, tok.Action.GhostBorderHover),
									),
									s.Pressed(
										s.Background(tok.Action.GhostPressed),
										theme.InsideStrokeStyle(theme.BorderWidthBase, tok.Action.GhostBorderPressed),
									),
								)
							}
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

			if activeSel != nil && entryID != "" {
				ui.Watch(isCurrent, func(cur, _ bool) {
					if !b.Valid() {
						return
					}
					if cur {
						b.Current(ui.CurrentLocation)
					} else {
						b.Current(ui.CurrentNone)
					}
					b.Repaint()
				})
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

			selection.bindPress(b, allowAction, func() {
				clickEntryID(entryID)
			})

			b.Children(func() {
				if o.Numbered {
					renderSourceRow(c, &st.core.TextScratch, tokens, cfg.floating, e, normQuerySig.Get, isCurrent, isSelected, numberWidthMemo.Get, revertedWidthMemo.Get, listWidthSig.Get)
				} else {
					renderFullDirectoryRow(c, &st.core.TextScratch, tokens, cfg.floating, e, normQuerySig.Get, isCurrent, isSelected, listWidthSig.Get)
				}
			})
		})

		if cfg.listRef != nil {
			list.Element.Ref(cfg.listRef)
		}
		selectedSel = ui.NewSelector(ui.NewMemo(func() uint64 {
			if normQuerySig.Get() != "" && searchFocusedSig.Get() {
				if keys := rows.Get().keys; len(keys) > 0 {
					return keys[0]
				}
				return 0
			}
			if list != nil && list.Valid() && list.Focused() {
				return selection.key.Get()
			}
			return 0
		}))

		list.Style(s.MinWidth(0), s.Grow(1)).OnWidth(func(w float32) {
			if alive && w >= 0 && listWidthSig.Peek() != w {
				listWidthSig.Set(w)
			}
		})

		type listFocusRingSnap struct {
			col     s.Color
			offBits uint32
		}
		readers.WatchAny(func() any {
			tok := tokens.Get()
			return listFocusRingSnap{
				col:     tok.Focus.Ring,
				offBits: canonicalFloat32Bits(tok.Focus.Offset),
			}
		}, func(nextRaw, _ any) {
			if !alive || list == nil || !list.Valid() {
				return
			}
			next := nextRaw.(listFocusRingSnap)
			list.FocusRingColor(next.col).FocusRingOffset(tokens.Peek().Focus.Offset)
			list.Repaint()
		})

		// Apply top/bottom scroll edge fade mask reactively for numbered source lists.
		var lastEdgeMask sourceEdgeMask
		if o.Numbered {
			var listSz ui.Size
			listHeightSig := ui.NewSignal[float32](0).OwnedWrite()
			mount.WatchSize(list.Element, &listSz, func(_, hChanged bool) {
				if alive && hChanged && listHeightSig.Peek() != listSz.Height {
					listHeightSig.Set(listSz.Height)
				}
			})
			ui.Effect(func() {
				y, maxY := viewport.Y(), viewport.MaxY()
				h := listHeightSig.Get()
				col := tokens.Get().Border.Control
				readers.Untrack(func() {
					if !alive || list == nil || !list.Valid() {
						return
					}
					top, bottom, edge, active := messagenavcore.ScrollEdgeStops(y, maxY, h)
					next := sourceEdgeMask{}
					if active {
						next = sourceEdgeMask{active: true, topFade: top, bottomFade: bottom, edge: edge, opaque: col}
					}
					lastEdgeMask.apply(list.Element, next)
				})
			})
		}

		list.OnKey(func(ev ui.KeyEvent) bool {
			if !alive || isDisabledNow() {
				return false
			}
			if mount.RepeatEnter(ev) {
				return true
			}
			if ev.Mods == 0 && ev.Key == ui.KeyEscape && o.Search {
				if o.OnDismiss != nil {
					o.OnDismiss()
				} else if editorEl.Valid() {
					editorEl.Focus()
				}
				return true
			}
			return false
		})

		list.OnActivate(func(key uint64) {
			if !alive || !ui.Untrack(list.Focused) || !selection.target(key) {
				return
			}
			chooseCursor()
		})

		selection.watchKeys(list, chooseCursor)

		type dirSyncSnap struct {
			res    *dirResults
			active string
		}
		readers.WatchAny(func() any {
			return dirSyncSnap{
				res:    project.Get(),
				active: readMirroredText(activeIDSig),
			}
		}, func(nextRaw, _ any) {
			next := nextRaw.(dirSyncSnap)
			res, active := next.res, next.active
			if !alive || list == nil || !list.Valid() || res == nil {
				return
			}
			rows.Set(res.rows)
			maxRoundSig.Set(res.maxRound)
			normQuerySig.Set(res.query)
			idx, cmd := selection.inspect(active)
			changed := res.query != previousQuery
			previousQuery = res.query
			if changed && res.query == "" {
				st.core.TextScratch.Reset()
			}
			n := res.rows.EntryCount()
			list.TabStop(n > 0)
			if o.Numbered && (changed || n == 0) {
				minH := messagenavcore.DirectoryMinRowHeight(readers.UntrackValue(c.Preferences).Pointer == ui.PointerCoarse)
				if listH := list.Size().Peek().Height; listH <= 0 || float32(n)*minH <= listH {
					lastEdgeMask.apply(list.Element, sourceEdgeMask{})
				}
			}
			if changed && res.query != "" && n > 0 {
				list.ScrollTo(0, 0)
			} else {
				revealEntry(list, idx, cmd)
			}
		})
	})

	ui.OnCleanup(func() {
		alive = false
		rootDis = ui.Element{}
		editorEl = ui.Element{}
		list = nil
		rows.Set(&entrySnapshot{})
		if !cfg.preserveMount {
			st.core.ResetDirectory()
		}
	})

	return root
}

func directoryRowHostSurface(tok *theme.Tokens, floating bool) s.Color {
	if floating {
		return theme.Composite(tok.Surface.Overlay, tok.Surface.Canvas)
	}
	return tok.Surface.Canvas
}

func directoryRowFill(tok *theme.Tokens, floating, active bool) s.Color {
	if active {
		return tok.Selection.Surface
	}
	return directoryRowHostSurface(tok, floating)
}

func renderFullDirectoryRow(
	c *ui.Context,
	scratch *messagenavcore.TextScratch,
	tokens ui.Reader[*theme.Tokens],
	floating bool,
	e Entry,
	readQuery func() string,
	isCurrent func() bool,
	isSelected func() bool,
	readListWidth func() float32,
) {
	isActive := ui.NewMemo(func() bool { return isCurrent() || isSelected() })
	rowTextWidth := func() float32 {
		lw := readListWidth()
		if lw <= 0 {
			return -1
		}
		return max(float32(1), lw-20-2*theme.BorderWidthBase)
	}
	mutedColors := func(tok *theme.Tokens) (s.Color, s.Color) {
		active := isActive.Get()
		ink := tok.Text.Muted
		if active {
			ink = paintutil.SupportingInk(tok, tok.Selection.Surface, directoryRowHostSurface(tok, floating))
		}
		return ink, directoryRowFill(tok, floating, active)
	}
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
			if e.Kind == Chapter {
				ui.Box().Style(
					s.Size(s.Px(5), s.Px(5)),
					s.NoShrink(true),
					paintutil.MicroRadius(tokens),
					s.Background(func() s.Color { return tokens.Get().Action.InlineText }),
				)
			}
			highlightSpans(c, scratch, tokens, func() string { return e.Meta }, readQuery, spanDisplayConfig{
				readColors: mutedColors,
			}).Style(
				s.Grow(1),
				s.MinWidth(0),
				s.SingleLine(true),
				s.Ellipsis("…"),
				paintutil.MicroSize(tokens),
			)
		})

		highlightSpans(c, scratch, tokens, func() string { return e.Label }, readQuery, spanDisplayConfig{
			excerpt:    true,
			maxLines:   1,
			readAvailW: rowTextWidth,
			readFont: func(tok *theme.Tokens) (string, float32, s.Weight) {
				return tok.Typography.UIFont, tok.Typography.Label, s.Medium
			},
			readColors: func(tok *theme.Tokens) (s.Color, s.Color) {
				active := isActive.Get()
				ink := tok.Text.Primary
				if active {
					ink = tok.Selection.Text
				}
				return ink, directoryRowFill(tok, floating, active)
			},
		}).Style(
			s.FontWeight(s.Medium),
			s.Width(s.Fill),
			s.MinWidth(0),
			s.SingleLine(true),
			s.Ellipsis("…"),
			paintutil.LabelSize(tokens),
		)

		highlightSpans(c, scratch, tokens, func() string { return e.Detail }, readQuery, spanDisplayConfig{
			excerpt:    true,
			maxLines:   1,
			readAvailW: rowTextWidth,
			readFont: func(tok *theme.Tokens) (string, float32, s.Weight) {
				return tok.Typography.UIFont, tok.Typography.Caption, s.Regular
			},
			readColors: mutedColors,
		}).Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.SingleLine(true),
			s.Ellipsis("…"),
			paintutil.CaptionSize(tokens),
		)
	})
}

type sourceEdgeMask struct {
	applied    bool
	active     bool
	topFade    bool
	bottomFade bool
	edge       float32
	opaque     s.Color
}

func (last *sourceEdgeMask) apply(list ui.Element, next sourceEdgeMask) {
	next.applied = true
	if *last == next {
		return
	}
	*last = next
	if !next.active {
		list.Mask()
		return
	}
	opaque := next.opaque
	top, bottom := opaque, opaque
	if next.topFade {
		top = s.Transparent
	}
	if next.bottomFade {
		bottom = s.Transparent
	}
	list.Mask(ui.Mask{
		Image: ui.LinearGradient{
			Angle: 180,
			Stops: []ui.GradientStop{
				{Color: top, At: 0},
				{Color: opaque, At: next.edge},
				{Color: opaque, At: 1 - next.edge},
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
	floating bool,
	e Entry,
	readQuery func() string,
	isCurrent func() bool,
	isSelected func() bool,
	readNumWidth func() float32,
	readRevertedWidth func() float32,
	readListWidth func() float32,
) {
	sourceTextWidth := func() float32 {
		lw := readListWidth()
		if lw <= 0 {
			return -1
		}
		avail := lw - 19 - 2*theme.BorderWidthBase - readNumWidth() - 8
		if e.Kind == Chapter {
			avail -= 5 + 8
		}
		if e.Reverted {
			avail -= readRevertedWidth() + 8
		}
		return max(float32(1), avail)
	}
	sourceWeight := func(cur bool, query string) s.Weight {
		if e.Reverted {
			return s.Regular
		}
		if !cur {
			return s.Regular
		}
		if e.Kind == Chapter && query == "" {
			return s.Semibold
		}
		return s.Medium
	}
	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(8),
		s.Align(s.Start),
	).Children(func() {
		ui.Text(messagenavcore.TurnNumberText(e.Round)).Style(
			s.TextAlign(s.End),
			s.Padding(3, 0, 0, 0),
			s.SingleLine(true),
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				cur := isCurrent()
				sel := isSelected()
				numColor := tok.Text.Muted
				numWeight := s.Regular
				if cur || sel {
					hostBg := directoryRowHostSurface(tok, floating)
					numColor = paintutil.SupportingInk(tok, tok.Selection.Surface, hostBg)
					if cur {
						numWeight = s.Semibold
						if e.Kind == Chapter && !sel {
							numColor = paintutil.FitInk(tok.Action.InlineText, theme.Composite(tok.Selection.Surface, hostBg), theme.ContrastNormalText, tok.Selection.Text)
						}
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

		if e.Kind == Chapter {
			ui.Box().Style(
				s.Size(s.Px(5), s.Px(5)),
				s.Margin(6.5, 0, 0, 0),
				s.NoShrink(true),
				paintutil.MicroRadius(tokens),
				s.Background(func() s.Color { return tokens.Get().Action.InlineText }),
			)
		}

		isActive := ui.NewMemo(func() bool { return isCurrent() || isSelected() })
		textQuery := func() string {
			q := readQuery()
			if _, numeric := messagenavcore.QueryRound(q); numeric {
				return ""
			}
			return q
		}
		highlightSpans(c, scratch, tokens, func() string {
			return messagenavcore.SourceText(e.Label, e.Detail, textQuery())
		}, textQuery, spanDisplayConfig{
			excerpt:    true,
			maxLines:   2,
			lineHeight: 1.46,
			readAvailW: sourceTextWidth,
			readFont: func(tok *theme.Tokens) (string, float32, s.Weight) {
				return tok.Typography.UIFont, tok.Typography.Label, sourceWeight(isCurrent(), textQuery())
			},
			readColors: func(tok *theme.Tokens) (s.Color, s.Color) {
				active := isActive.Get()
				ink := tok.Text.Primary
				if e.Kind == Chapter {
					ink = tok.Action.InlineText
				}
				if active {
					ink = tok.Selection.Text
				}
				if e.Reverted {
					if active {
						ink = paintutil.SupportingInk(tok, tok.Selection.Surface, directoryRowHostSurface(tok, floating))
					} else {
						ink = tok.Text.Muted
					}
				}
				return ink, directoryRowFill(tok, floating, active)
			},
		}).Style(
			s.LineHeight(1.46),
			s.Grow(1),
			s.MinWidth(0),
			s.MaxLines(2),
			s.Ellipsis("…"),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(
					s.FontSize(tok.Typography.Label),
					s.FontWeight(sourceWeight(isCurrent(), textQuery())),
				)
			}),
		)

		if e.Reverted {
			ui.Box().Style(
				s.Padding(1, 5),
				s.Margin(2, 0, 0, 0),
				s.NoShrink(true),
				paintutil.ControlRadius(tokens),
				paintutil.SurfaceSubtle(tokens),
			).Children(func() {
				ui.Text(i18n.Live(c, "messageNavReverted")).Style(
					s.SingleLine(true),
					paintutil.MicroCaption(tokens),
				)
			})
		}
	})
}
