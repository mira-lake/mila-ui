package picker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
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
	probe        *paintutil.ControlProbe
	disReader    ui.Reader[bool]
	tokens       optionVisuals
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
	cat := snap.index.Catalog
	u := snap.popupIndices(&st.ps)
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
		st.ps.releasePopup()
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

	return selectFieldMount(ro, writable, st.openSig, func(outer, frame ui.Element, probe *paintutil.ControlProbe, tokens ui.Reader[*theme.Tokens]) {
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
		st.dirReader = mount.WatchDirection(c, frame)
		st.disReader = readers.Pair[bool]{
			Read:   func() bool { return !writable || ro.readDisabled() || probe.Get() },
			Sample: func() bool { return !writable || ui.Untrack(ro.readDisabled) || probe.Peek() },
		}
		st.tokens = newOptionVisuals(tokens, ro, st.disReader, snapMemo, st.multi)
		st.anchorLay = overlay.WatchAnchorLayoutWith(ui.NewSignal(frame), st.disReader)
		st.maxHeight = selectPopupMaxHeightMemo(frame, ro, st.anchorLay, st.winSize)

		summaryMemo, hasSelection := newSelectSummary(single, multiple, snapMemo, ro, readRemovable, st.openSig)

		bindTrigger := func(trigger ui.Element) {
			st.trigger = trigger
			// A replacement trigger must also stay out of the tab order while open.
			ui.Watch(st.openSig.Get, func(open, _ bool) {
				if trigger.Valid() {
					trigger.TabStop(!open)
				}
			})
			trigGuard := attachPressReleaseGuard(trigger, probe, func() bool { return st.disReader.Peek() })
			trigger.OnClick(func() {
				if !trigGuard.AllowClick() {
					return
				}
				st.togglePopup()
			})
			trigger.OnShortcut(0, ui.KeyDown, func() { st.openPopup() })
			trigger.OnShortcut(0, ui.KeyUp, func() { st.openPopup() })
		}

		frame.Children(func() {
			ui.DynamicOn(func() bool {
				return st.multi && readRemovable()
			}, func(removableChips bool) {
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
						mountSelectedChips(summaryMemo, snapMemo, ro, tokens, st)

						trigger := selectTrigger(ro, st.openSig, ui.PopupListBox, tokens, func() {
							noSel := ui.NewMemo(func() bool { return !hasSelection.Get() })
							ui.Show(noSel, func() {
								ui.Text(func() string { return ro.placeholder(c) }).
									Style(s.Dynamic(func() s.Attr {
										return s.Of(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.TextColor(tokens.Get().Text.Muted))
									})).
									AccessHidden(true)
							})
						})
						trigger.Value(func() string { return summaryMemo.Get().value.text })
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
						bindTrigger(trigger)
					})
					return
				}

				trigger := selectValueTrigger(ro, st.openSig, tokens, hasSelection, func() selectValueLabel {
					return summaryMemo.Get().value
				})
				bindTrigger(trigger)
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

			mountSelectDisclosure(ro, st.openSig, writable, tokens, probe, st.togglePopup)
		})

		if ro.placeDyn {
			mount.Keyed(ro.readPlacement, func(pl SelectPlacement) {
				mountPopupSearchOverlay(st, pl)
			})
		} else {
			mountPopupSearchOverlay(st, ui.Untrack(ro.readPlacement))
		}
	})
}
