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
	snapMemo     *ui.Memo[*selectSnapshot]
	readRaw      func() []SelectOption
	ro           *resolvedSelectOpts
	dis          *pickerDisabled
	tokens       optionVisuals
	dirReader    ui.Reader[ui.Direction]
	frame        ui.Element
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
	anchorLay    *overlay.AnchorLayout
	winSize      ui.Reader[ui.Size]
	maxHeight    *ui.Memo[float32]
	lastPtrX     float32
	lastPtrY     float32
	hasPtr       bool
	ptrMoved     bool
	hoveredOptID string
	vscroll      *popupScroll
}

func (st *popupSearchCtrl) clearQuery() {
	if st.ro.query != nil && st.ro.query.Peek() != "" {
		st.ro.query.Set("")
	}
}

func (st *popupSearchCtrl) openPopup() {
	if !st.alive || !st.writable || st.dis.Peek() || st.dis.syncNow() || st.c.WindowHidden().Peek() {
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
	if st.ro.query != nil {
		qText = st.ro.query.Peek()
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
		st.vscroll.reset()
		st.clearQuery()
		st.ps.releasePopup()
		if !returnFocus {
			retiringFrame := st.frame.Valid() && ui.Untrack(st.frame.FocusWithin) && (st.dis.Peek() || st.c.WindowHidden().Peek() || !st.frame.InView(ui.InViewOptions{}).Peek())
			inPanel := st.panel.Valid() && ui.Untrack(st.panel.FocusWithin)
			releasePopupFocus(st.c, inPanel || retiringFrame)
		}
	}
	if returnFocus && st.trigger.Valid() && !st.dis.Peek() {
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
		st.vscroll.reset()
		st.ps.releasePopup()
		retiringFrame := st.frame.Valid() && ui.Untrack(st.frame.FocusWithin) && (st.dis.Peek() || st.dis.syncNow() || st.c.WindowHidden().Peek() || !st.frame.InView(ui.InViewOptions{}).Peek())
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
	if st.dis.syncNow() {
		st.closePopupKeepQuery()
		return
	}
	if !st.openSig.Peek() || !st.core.IsOpen() || st.c.WindowHidden().Peek() || st.dis.Peek() || st.ro.hasStatusPeek() {
		return
	}
	if st.available != nil && !st.available() {
		return
	}
	if st.frame.Valid() && !st.frame.InView(ui.InViewOptions{}).Peek() {
		return
	}
	live := readers.UntrackValue(st.readRaw)
	cat := selectOptionCatalog(live)
	if _, ok := pickercore.ValidateEnabledChoice(cat, id); !ok {
		return
	}
	if st.multi {
		st.multiple.Set(pickercore.ToggleID(st.multiple.Peek(), id))
		st.clearQuery()
		st.ps.queryCache.Clear()
		st.core.ConfirmMulti(id)
		st.ptrMoved = false
		st.hasPtr = false
		st.activeID.Set(st.core.ActiveID())
		st.vscroll.request(st.core.ActiveID())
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
	snapMemo *ui.Memo[*selectSnapshot],
	readRaw func() []SelectOption,
	ro *resolvedSelectOpts,
	writable bool,
) ui.Element {
	c := ui.Current()
	removable := ro.mountChips != nil
	minimal := ro.variant == SelectMinimal
	st := &popupSearchCtrl{
		c:        c,
		single:   single,
		multiple: multiple,
		multi:    multiple != nil,
		writable: writable,
		snapMemo: snapMemo,
		readRaw:  readRaw,
		ro:       ro,
		openSig:  ui.NewSignal(false).OwnedWrite(),
		activeID: ui.NewSignal("").OwnedWrite(),
		alive:    true,
		winSize:  c.Size(),
	}
	if ro.virtualList != nil {
		st.vscroll = ro.virtualList.newScroll()
	}

	ui.OnCleanup(func() {
		st.alive = false
		if st.core.Close() {
			st.clearQuery()
		}
		st.ps.releasePopup()
		st.rowEls = nil
	})

	return pickerField(ro, writable, st.openSig, func(frame ui.Element, dis *pickerDisabled, tokens ui.Reader[*theme.Tokens]) {
		st.frame = frame
		st.dis = dis
		st.dirReader = mount.WatchDirection(c, frame)
		st.tokens = newOptionVisuals(tokens, ro, dis, snapMemo, st.multi)
		st.anchorLay = overlay.WatchAnchorLayoutWith(ui.NewSignal(frame), dis)
		st.maxHeight = selectPopupMaxHeightMemo(frame, ro, st.anchorLay, st.winSize)

		summaryMemo, hasSelection := newSelectSummary(single, multiple, snapMemo, ro, removable, st.openSig)

		bindTrigger := func(trigger ui.Element) {
			st.trigger = trigger
			// A replacement trigger must also stay out of the tab order while open.
			ui.Watch(st.openSig.Get, func(open, _ bool) {
				if trigger.Valid() {
					trigger.TabStop(!open)
				}
			})
			bindPickerClick(trigger, dis, true, nil, func() { st.togglePopup() })
			trigger.OnShortcut(0, ui.KeyDown, func() { st.openPopup() })
			trigger.OnShortcut(0, ui.KeyUp, func() { st.openPopup() })
		}

		frame.Children(func() {
			if st.multi && removable {
				chipRow := ui.Row()
				dis.trackPress(chipRow)
				if minimal {
					chipRow.Style(
						s.MinWidth(0),
						s.Grow(1),
						s.Wrap(true),
						s.Gap(6),
						s.PaddingEnd(6),
						s.Align(s.Center),
						s.PaddingStart(func() float32 {
							if ro.flushLeading {
								return 0
							}
							if hasSelection.Get() {
								return 4
							}
							return 8
						}),
					)
				} else {
					chipRow.Style(
						s.MinWidth(0),
						s.Grow(1),
						s.Wrap(true),
						s.Gap(6),
						s.Padding(4, 0, 4, 0),
						s.PaddingStart(12),
						s.PaddingEnd(12),
						s.Align(s.Center),
					)
				}
				chipRow.Children(func() {
					ro.mountChips(summaryMemo, snapMemo, ro, tokens, st)

					trigger := selectTrigger(ro, writable, st.openSig, ui.PopupListBox, tokens, func() {
						ui.Show(func() bool { return !hasSelection.Get() }, func() {
							ui.Text(func() string { return ro.placeholderText(c) }).
								Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), paintutil.MutedText(tokens)).
								AccessHidden(true)
						})
					})
					trigger.Value(func() string { return summaryMemo.Get().value.text })
					h := button.Medium.Height() - 2
					fontSizeAttr := paintutil.BodySize(tokens)
					if minimal {
						h = 24
						fontSizeAttr = paintutil.LabelSize(tokens)
					}
					trigger.Style(
						s.MinWidth(0),
						s.Grow(1),
						s.Height(h),
						s.Padding(0),
						s.Align(s.Center),
						fontSizeAttr,
					)
					bindTrigger(trigger)
				})
			} else {
				trigger := selectValueTrigger(ro, writable, dis, st.openSig, tokens, hasSelection, func() selectValueLabel {
					return summaryMemo.Get().value
				})
				bindTrigger(trigger)
			}

			mountSelectClear(c, frame, ro, writable, dis, tokens, hasSelection, func() {
				if st.multi {
					updated, _ := pickercore.ClearIDs(multiple.Peek())
					multiple.Set(updated)
				} else if single != nil {
					single.Set("")
				}
				st.closePopup(true)
			})

			mountSelectDisclosure(ro, st.openSig, writable, tokens, dis, func() { st.togglePopup() })
		})

		mountPopupSearchOverlay(st, ro.placement)
	})
}
