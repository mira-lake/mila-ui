package picker

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const popupSearchHeaderHeight float32 = 41

type popupSearchCtrl struct {
	c            *ui.Context
	single       *ui.Signal[string]
	multiple     *ui.Signal[[]string]
	multi        bool
	writable     bool
	snapMemo     *ui.Memo[selectSnapshot]
	readRaw      func() []SelectOption
	ro           *resolvedSelectOpts
	probe        *disabledProbe
	disReader    ui.Reader[bool]
	tokens       ui.Reader[*theme.Tokens]
	dirReader    ui.Reader[ui.Direction]
	frame        ui.Element
	pressedIn    bool
	trigger      ui.Element
	panel        ui.Element
	searchIn     *ui.TextInputElement
	rowEls       map[string]ui.Element
	openSig      *ui.Signal[bool]
	activeID     *ui.Signal[string]
	core         pickercore.PopupSearchState
	ps           pickerScratch
	available    func() bool
	alive        bool
	lastQuery    *ui.Signal[string]
	anchorLay    *overlay.AnchorLayout
	winSize      ui.Reader[ui.Size]
	maxHeight    *ui.Memo[float32]
	lastPtrX     float32
	lastPtrY     float32
	hasPtr       bool
	ptrMoved     bool
	hoveredOptID string
}

func (st *popupSearchCtrl) activeQuery() *ui.Signal[string] {
	return ui.Untrack(st.ro.readQuery)
}

func (st *popupSearchCtrl) activeQueryTracked() *ui.Signal[string] {
	return st.ro.readQuery()
}

func (st *popupSearchCtrl) clearQuery(q *ui.Signal[string]) {
	if q != nil && q.Peek() != "" {
		q.Set("")
	}
}

func (st *popupSearchCtrl) openPopup() {
	if !st.alive || !st.writable || st.disReader.Peek() || st.probe.IsDisabledSync() || st.c.WindowHidden().Peek() {
		return
	}
	snap := st.snapMemo.Peek()
	cat := st.ps.bind(snap.list)
	u := pickercore.UniqueIndices(cat, &st.ps.scratch)
	singleID := ""
	if st.single != nil {
		singleID = st.single.Peek()
	}
	qText := ""
	q := st.activeQuery()
	st.lastQuery = q
	if q != nil {
		qText = q.Peek()
	}
	st.ptrMoved = false
	st.hasPtr = false
	st.hoveredOptID = ""
	if st.core.Open(cat, u, singleID, qText, false, 0, 0) {
		st.activeID.Set(st.core.ActiveID())
		st.openSig.Set(true)
	}
}

func (st *popupSearchCtrl) closePopup(returnFocus bool) {
	st.hoveredOptID = ""
	st.ptrMoved = false
	st.hasPtr = false
	if st.core.Close() {
		st.openSig.Set(false)
		st.activeID.Set("")
		st.clearQuery(st.lastQuery)
		st.ps.releasePopup()
		if !returnFocus {
			retiringFrame := st.frame.Valid() && ui.Untrack(st.frame.FocusWithin) && (st.disReader.Peek() || st.c.WindowHidden().Peek() || !st.frame.InView(ui.InViewOptions{}).Peek())
			inPanel := st.panel.Valid() && ui.Untrack(st.panel.FocusWithin)
			releasePopupFocus(st.c, inPanel || retiringFrame)
		}
	}
	if returnFocus && st.trigger.Valid() && !st.disReader.Peek() {
		st.trigger.Focus()
	}
}

func (st *popupSearchCtrl) closePopupKeepQuery() {
	st.hoveredOptID = ""
	st.ptrMoved = false
	st.hasPtr = false
	if st.core.Close() {
		st.openSig.Set(false)
		st.activeID.Set("")
		st.ps.releasePopup()
		retiringFrame := st.frame.Valid() && ui.Untrack(st.frame.FocusWithin) && (st.disReader.Peek() || st.probe.IsDisabledSync() || st.c.WindowHidden().Peek() || !st.frame.InView(ui.InViewOptions{}).Peek())
		inPanel := st.panel.Valid() && ui.Untrack(st.panel.FocusWithin)
		releasePopupFocus(st.c, inPanel || retiringFrame)
	}
}

func (st *popupSearchCtrl) togglePopup() {
	if st.openSig.Peek() {
		st.closePopup(true)
	} else {
		st.openPopup()
	}
}

func (st *popupSearchCtrl) confirmID(id string) {
	if !st.alive || !st.writable || id == "" {
		return
	}
	ui.Flush()
	if !st.openSig.Peek() || !st.core.IsOpen() || st.c.WindowHidden().Peek() || st.disReader.Peek() || st.probe.IsDisabledSync() || ui.Untrack(st.ro.readLoading) || ui.Untrack(st.ro.readError) != "" {
		if st.probe.IsDisabledSync() {
			st.closePopupKeepQuery()
		}
		return
	}
	if st.available != nil && !st.available() {
		return
	}
	if st.frame.Valid() && !st.frame.InView(ui.InViewOptions{}).Peek() {
		return
	}
	live := ui.Untrack(st.readRaw)
	cat := selectOptionCatalog(live)
	if _, ok := pickercore.ValidateEnabledChoice(cat, id); !ok {
		return
	}
	if st.multi {
		st.multiple.Set(pickercore.ToggleID(st.multiple.Peek(), id))
		st.clearQuery(st.activeQuery())
		st.ps.queryCache.Clear()
		st.core.ConfirmMulti(id)
		st.ptrMoved = false
		st.hasPtr = false
		st.activeID.Set(st.core.ActiveID())
		if st.searchIn != nil && st.searchIn.Valid() {
			st.searchIn.Focus()
		}
		st.ro.notifyChange()
		return
	}
	st.closePopup(true)
	if st.single != nil && st.single.Peek() != id {
		st.single.Set(id)
		st.ro.notifyChange()
	}
}

func selectPopupSearch(
	single *ui.Signal[string],
	multiple *ui.Signal[[]string],
	snapMemo *ui.Memo[selectSnapshot],
	readRaw func() []SelectOption,
	ro *resolvedSelectOpts,
	readRemovable func() bool,
	writable bool,
) ui.Element {
	c := ui.Current()
	st := &popupSearchCtrl{
		c:         c,
		single:    single,
		multiple:  multiple,
		multi:     multiple != nil,
		writable:  writable,
		snapMemo:  snapMemo,
		readRaw:   readRaw,
		ro:        ro,
		openSig:   ui.NewSignal(false).OwnedWrite(),
		activeID:  ui.NewSignal("").OwnedWrite(),
		alive:     true,
		lastQuery: ui.Untrack(ro.readQuery),
		winSize:   c.Size(),
	}

	ui.OnCleanup(func() {
		st.alive = false
		if st.core.Close() {
			st.clearQuery(st.lastQuery)
		}
		st.ps.close()
		st.rowEls = nil
	})

	if ro.queryDyn {
		ui.Watch(ro.readQuery, func(next, prev *ui.Signal[string]) {
			if !st.alive || next == st.lastQuery {
				return
			}
			old := st.lastQuery
			st.lastQuery = next
			if st.core.Close() {
				st.openSig.Set(false)
				st.activeID.Set("")
				st.clearQuery(old)
				st.ps.releasePopup()
			}
		})
	}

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

	return selectFieldMount(ro, writable, st.openSig, func(outer, frame ui.Element, probe *disabledProbe, tokens ui.Reader[*theme.Tokens]) {
		st.frame = frame
		frame.ObserveInput(func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputPointerDown:
				st.pressedIn = true
			case ui.InputPointerUp:
				c.Post(func() { st.pressedIn = false })
			}
		})
		st.probe = probe
		st.tokens = tokens
		st.dirReader = watchElementDirection(c, frame)
		st.disReader = boolReaderFunc{
			get:  func() bool { return !writable || ro.readDisabled() || probe.Get() },
			peek: func() bool { return !writable || ui.Untrack(ro.readDisabled) || probe.Peek() },
		}
		st.anchorLay = overlay.WatchAnchorLayoutWith(ui.NewSignal(frame), st.disReader)
		st.maxHeight = selectPopupMaxHeightMemo(frame, ro, st.anchorLay, st.winSize)

		type summarySnap struct {
			summary selectValueLabel
			tags    []pickercore.SummaryItem
			ids     []string
		}
		summaryMemo := ui.NewMemoFunc(func() summarySnap {
			snap := snapMemo.Get()
			ids := readIDs()
			var scratch pickercore.IndexScratch
			rawCat := selectOptionCatalog(snap.list)
			var activeCat pickercore.OptionCatalog = rawCat
			var idxMap []int
			if st.openSig.Get() {
				u := pickercore.UniqueIndices(rawCat, &scratch)
				activeCat = &pickercore.IndexedCatalog{Catalog: rawCat, Indices: u}
				idxMap = u
			}
			sum, tags := selectSummary(ids, snap.list, activeCat, idxMap, ro.readMissing(), readRemovable(), &scratch)
			if !st.multi && len(ids) == 0 && single != nil {
				_, glyph := selectLabel(single.Get(), snap.list, activeCat, idxMap, ro.readMissing())
				sum.icon = glyph
			}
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

		// While the popup is open, remove frame and trigger from Tab order so
		// Tab advances directly past the picker and Shift+Tab moves before it.
		ui.Watch(st.openSig.Get, func(open, _ bool) {
			if !st.alive {
				return
			}
			if st.trigger.Valid() {
				st.trigger.TabStop(!open)
			}
		})

		frame.Children(func() {
			chipMode := ui.NewMemo(func() bool {
				return st.multi && readRemovable()
			})
			ui.DynamicOn(chipMode.Get, func(removableChips bool) {
				if removableChips {
					ui.Row().Style(s.Dynamic(func() s.Attr {
						variant := ro.readVariant()
						vertical, insetStart, insetEnd, gap := float32(4), float32(12), float32(12), float32(6)
						if variant == SelectMinimal {
							vertical, insetStart, insetEnd = 0, 8, 6
							if hasSelection.Get() && !ro.readFlushLeading() {
								insetStart = 4
							}
							if ro.readFlushLeading() {
								insetStart = 0
							}
						}
						return s.Of(
							s.MinWidth(0),
							s.Grow(1),
							s.Wrap(true),
							s.Gap(gap),
							s.Padding(vertical, 0, vertical, 0),
							s.PaddingStart(insetStart),
							s.PaddingEnd(insetEnd),
							s.Align(s.Center),
						)
					})).Children(func() {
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
							chipGuard := attachPressReleaseGuardNoPointer(chip, probe, func() bool { return st.disReader.Peek() })
							chip.OnClick(func() {
								if !chipGuard.AllowClick() {
									return
								}
								st.togglePopup()
							})
							styleSelectChip(chip, tokens)
						})

						trigger := ui.ButtonBase().
							Role(ui.RolePopUpButton).
							HasPopup(ui.PopupListBox).
							Expanded(st.openSig).
							DimDisabled(false).
							FocusRing(false)
						st.trigger = trigger
						if ro.labelDyn {
							trigger.Label(ro.readLabel)
						} else if ro.initLabel != "" {
							trigger.Label(ro.initLabel)
						}
						trigger.Value(func() string { return summaryMemo.Get().summary.text }).
							Invalid(ro.effectiveInvalid).
							Busy(ro.readLoading)
						if !writable {
							trigger.Disabled(true)
						} else if ro.disabledDyn {
							trigger.Disabled(ro.readDisabled)
						} else if ro.initDisabled {
							trigger.Disabled(true)
						}
						trigger.Style(s.Dynamic(func() s.Attr {
							tok := *tokens.Get()
							h := button.Medium.Height() - 2
							fontSize := tok.Typography.Body
							if ro.readVariant() == SelectMinimal {
								h = 24
								fontSize = tok.Typography.Label
							}
							return s.Of(
								s.MinWidth(0),
								s.Grow(1),
								s.Height(h),
								s.Padding(0),
								s.Align(s.Center),
								s.FontSize(fontSize),
							)
						}))
						trigGuard := attachPressReleaseGuard(trigger, probe, func() bool { return st.disReader.Peek() })
						trigger.OnClick(func() {
							if !trigGuard.AllowClick() {
								return
							}
							st.togglePopup()
						})
						trigger.OnShortcut(0, ui.KeyDown, func() { st.openPopup() })
						trigger.OnShortcut(0, ui.KeyUp, func() { st.openPopup() })
						trigger.Children(func() {
							noSel := ui.NewMemo(func() bool { return !hasSelection.Get() })
							ui.Show(noSel, func() {
								ui.Text(func() string { return ro.placeholder(c) }).
									Style(s.Dynamic(func() s.Attr {
										return s.Of(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.TextColor(tokens.Get().Text.Muted))
									})).
									AccessHidden(true)
							})
						})
					})
					return
				}

				trigger := ui.ButtonBase().
					Role(ui.RolePopUpButton).
					HasPopup(ui.PopupListBox).
					Expanded(st.openSig).
					DimDisabled(false).
					FocusRing(false)
				st.trigger = trigger
				if ro.labelDyn {
					trigger.Label(ro.readLabel)
				} else if ro.initLabel != "" {
					trigger.Label(ro.initLabel)
				}
				trigger.Value(func() string { return summaryMemo.Get().summary.text }).
					Tooltip(func() string { return summaryMemo.Get().summary.text }).
					Invalid(ro.effectiveInvalid).
					Busy(ro.readLoading)
				if !writable {
					trigger.Disabled(true)
				} else if ro.disabledDyn {
					trigger.Disabled(ro.readDisabled)
				} else if ro.initDisabled {
					trigger.Disabled(true)
				}
				trigger.Style(s.Dynamic(func() s.Attr {
					tok := *tokens.Get()
					variant := ro.readVariant()
					height := button.Medium.Height() - 2
					insetStart, insetEnd, gap := float32(12), float32(12), float32(6)
					fontSize := tok.Typography.Body
					if variant == SelectMinimal {
						height, insetStart, insetEnd, gap = 24, 8, 6, 6
						if ro.readFlushLeading() {
							insetStart = 0
						}
						fontSize = tok.Typography.Label
					}
					return s.Of(
						s.Direction(s.Horizontal),
						s.MinWidth(0),
						s.Grow(1),
						s.Height(height),
						s.Padding(0),
						s.PaddingStart(insetStart),
						s.PaddingEnd(insetEnd),
						s.Gap(gap),
						s.Align(s.Center),
						s.FontSize(fontSize),
						s.TextColor(tok.Text.Primary),
						s.Disabled(s.TextColor(tok.Disabled.Text)),
					)
				}))
				trigGuard := attachPressReleaseGuard(trigger, probe, func() bool { return st.disReader.Peek() })
				trigger.OnClick(func() {
					if !trigGuard.AllowClick() {
						return
					}
					st.togglePopup()
				})
				trigger.OnShortcut(0, ui.KeyDown, func() { st.openPopup() })
				trigger.OnShortcut(0, ui.KeyUp, func() { st.openPopup() })
				trigger.Children(func() {
					hasGlyph := ui.NewMemo(func() bool { return !st.multi && summaryMemo.Get().summary.icon != nil })
					ui.Show(hasGlyph, func() {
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
					ui.Text(func() string {
						if !hasSelection.Get() {
							return ro.placeholder(c)
						}
						return summaryMemo.Get().summary.text
					}).Style(s.Dynamic(func() s.Attr {
						tok := *tokens.Get()
						col := tok.Text.Primary
						if !hasSelection.Get() {
							col = tok.Text.Muted
						}
						return s.Of(
							s.Grow(1),
							s.MinWidth(0),
							s.SingleLine(true),
							s.Ellipsis("…"),
							s.TextColor(col),
							s.Disabled(s.TextColor(tok.Disabled.Text)),
						)
					})).AccessHidden(true)
				})
			})

			mountSelectClear(c, frame, ro, writable, probe, tokens, hasSelection, func() {
				if st.multi {
					updated, _ := pickercore.ClearIDs(multiple.Peek())
					multiple.Set(updated)
				} else if single != nil {
					single.Set("")
				}
				st.closePopup(true)
			})

			selectAction(
				func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectOpen", nil) },
				func() *ui.SVG { return selectDiscloseIcon(st.openSig.Get()) },
				func() bool { return !writable || ro.readDisabled() },
				ro.readVariant,
				tokens,
				probe,
				func() { st.togglePopup() },
			).TabStop(false)
		})

		if ro.placeDyn {
			ui.DynamicOn(ro.readPlacement, func(pl SelectPlacement) {
				mountPopupSearchOverlay(st, pl)
			})
		} else {
			mountPopupSearchOverlay(st, ui.Untrack(ro.readPlacement))
		}
	})
}
