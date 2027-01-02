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

const (
	popupSearchRowHeight     float32 = 32
	popupSearchDividerMargin float32 = 4
	popupSearchHeaderHeight          = popupSearchRowHeight + 2*popupSearchDividerMargin + 1
)

type popupSearchCtrl struct {
	c              *ui.Context
	single         *ui.Signal[string]
	multiple       *ui.Signal[[]string]
	multi          bool
	writable       bool
	snapMemo       *ui.Memo[*selectSnapshot]
	readRaw        func() []SelectOption
	ro             *resolvedSelectOpts
	dis            *pickerDisabled
	tokens         optionVisuals
	dirReader      ui.Reader[ui.Direction]
	frame          ui.Element
	escape         mount.EscapePress
	trigger        ui.Element
	panel          ui.Element
	searchIn       *ui.TextInputElement
	rowEls         map[string]ui.Element
	openSig        *ui.Signal[bool]
	activeID       *ui.Signal[string]
	core           pickercore.PopupSearchState
	ps             pickerScratch
	available      func() bool
	alive          bool
	anchorLay      *overlay.AnchorLayout
	winSize        ui.Reader[ui.Size]
	maxHeight      *ui.Memo[float32]
	hoveredOptID   string
	vscroll        *popupScroll
	deferInit      bool
	deferInitQuery string
	toggle         popupTriggerToggle
}

func (st *popupSearchCtrl) clearQuery() {
	if st.ro.query != nil && st.ro.query.Peek() != "" {
		st.ro.query.Set("")
	}
}

func (st *popupSearchCtrl) openPopup() {
	st.toggle.cancelDeferred()
	if !st.alive || !st.writable || st.dis.Peek() || st.dis.syncNow() || st.c.WindowHidden().Peek() {
		return
	}
	qText := ""
	if st.ro.query != nil {
		qText = st.ro.query.Peek()
	}

	st.hoveredOptID = ""
	var cat pickercore.OptionCatalog
	var unique []int
	var singleID string
	if !st.ro.hasStatusPeek() {
		if st.single != nil {
			singleID = st.single.Peek()
		}
		snap := st.snapMemo.Peek()
		cat = snap.index.Catalog
		unique = snap.popupIndices(&st.ps)
	}
	if st.core.Open(cat, unique, singleID, qText) {
		id := st.core.ActiveID()
		st.deferInit = st.single != nil && id == ""
		st.deferInitQuery = qText
		st.activeID.Set(id)
		st.openSig.Set(true)
	}
}

func (st *popupSearchCtrl) closePopup(returnFocus bool) bool {
	return st.dismiss(returnFocus, false)
}

// A synchronous disable during activation preserves the host's pending query.
func (st *popupSearchCtrl) closePopupKeepQuery() {
	st.dismiss(false, true)
}

func (st *popupSearchCtrl) dismiss(returnFocus, keepQuery bool) bool {
	st.toggle.cancelDeferred()
	st.hoveredOptID = ""
	st.deferInit = false
	st.deferInitQuery = ""
	if st.core.Close() {
		st.openSig.Set(false)
		st.activeID.Set("")
		st.vscroll.reset()
		if !keepQuery {
			st.clearQuery()
		}
		st.ps.releasePopup()
		if returnFocus {
			return finishPopupReturnFocus(st.c, st.trigger, st.dis)
		}
		retiringFrame := false
		if st.frame.Valid() && ui.Untrack(st.frame.FocusWithin) {
			disabled := st.dis.Peek() || (keepQuery && st.dis.syncNow())
			a := st.dis.gate.Peek()
			retiringFrame = disabled || a.Hidden || !a.InView
		}
		inPanel := st.panel.Valid() && ui.Untrack(st.panel.FocusWithin)
		releasePopupFocus(st.c, inPanel || retiringFrame)
	}
	return false
}

func (st *popupSearchCtrl) confirmID(id string) {
	if !st.alive || !st.writable || id == "" || st.maxHeight.Peek() < selectRowMinHeight {
		return
	}
	if st.dis.syncNow() {
		st.closePopupKeepQuery()
		return
	}
	a := st.dis.gate.Peek()
	if !st.openSig.Peek() || !st.core.IsOpen() || a.Hidden || st.dis.Peek() || st.ro.hasStatusPeek() {
		return
	}
	if st.available != nil && !st.available() {
		return
	}
	if st.frame.Valid() && !a.InView {
		return
	}
	live := readers.UntrackValue(st.readRaw)
	cat := selectOptionCatalog(live)
	if _, ok := pickercore.ValidateEnabledChoice(cat, id); !ok {
		return
	}
	if st.multi {
		expandResults := st.ro.query.Peek() != ""
		st.multiple.Set(pickercore.ToggleID(st.multiple.Peek(), id))
		st.clearQuery()
		st.ps.queryCache.Clear()
		st.core.ConfirmMulti(id)
		st.activeID.Set(st.core.ActiveID())
		if expandResults {
			st.vscroll.request(st.core.ActiveID())
		}
		if st.searchIn != nil && st.searchIn.Valid() {
			st.searchIn.Focus()
		}
		st.ro.notifyChange()
		return
	}
	beforeGen := st.snapMemo.Peek().gen
	if !st.closePopup(true) || !st.alive || !st.writable || st.dis.Peek() || st.c.WindowHidden().Peek() || st.ro.hasStatusPeek() {
		return
	}
	if snap := st.snapMemo.Peek(); snap.gen != beforeGen {
		if _, ok := pickercore.ValidateEnabledChoice(selectOptionCatalog(snap.list), id); !ok {
			return
		}
	}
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
	st.vscroll = newPopupScroll()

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
		st.toggle = popupTriggerToggle{
			c:         c,
			alive:     func() bool { return st.alive },
			openSig:   st.openSig,
			dis:       dis,
			trigger:   func() ui.Element { return st.trigger },
			openPopup: func(pickerClickSource) { st.openPopup() },
			close:     func() { st.closePopup(true) },
		}
		st.dirReader = mount.WatchDirection(c, frame)
		st.tokens = newOptionVisuals(tokens, ro, dis, snapMemo, st.multi)
		st.anchorLay = overlay.WatchAnchorLayoutWith(ui.NewSignal(frame), dis)
		st.maxHeight = selectPopupMaxHeightMemo(frame, ro, st.anchorLay, st.winSize)

		summaryMemo, hasSelection := newSelectSummary(single, multiple, snapMemo, ro, removable, st.openSig)

		bindTrigger := func(trigger ui.Element) {
			st.trigger = trigger
			st.escape.Bind(trigger)
			// A replacement trigger must also stay out of the tab order while open.
			ui.Watch(st.openSig.Get, func(open, _ bool) {
				if trigger.Valid() {
					trigger.TabStop(!open)
				}
			})
			bindPickerClickSource(trigger, dis, true, nil, func(src pickerClickSource) {
				st.toggle.handle(trigger, false, src)
			})
			trigger.OnKey(mount.RepeatActivation).OnShortcut(0, ui.KeyDown, func() { st.openPopup() })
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

			mountSelectClear(c, ro, writable, dis, tokens, hasSelection, st.openSig, func(focused, focusVisible bool) {
				if st.multi {
					updated, _ := pickercore.ClearIDs(multiple.Peek())
					multiple.Set(updated)
				} else if single != nil {
					single.Set("")
				}
				if st.openSig.Peek() {
					st.closePopup(true)
				} else if focused && st.trigger.Valid() && !dis.Peek() {
					st.trigger.Focus(ui.FocusOptions{FocusVisible: focusVisible})
				}
			})

			mountPopupDisclosure(ro, st.openSig, writable, tokens, dis, &st.toggle)
		})

		mountPopupSearchOverlay(st, ro.placement)
	})
}
