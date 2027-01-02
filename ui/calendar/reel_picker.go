package calendar

import (
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// DateReelPickerOptions configures a trigger button and popover hosting a DateReel.
// Opening initializes a fresh popover draft from value; Cancel, Escape, outside
// click, and SetOpen(false) close and detach the popover session (reopening
// re-seeds from value), while unavailability discards the draft immediately.
// DateReelPicker exclusively owns its popover reel state inside DateReelFieldState.
type DateReelPickerOptions struct {
	DateReelOptions
	// Placeholder is shown on the trigger when value is zero.
	Placeholder prop.Text
	// Clearable adds an explicit clear action when value is non-zero.
	Clearable bool
	// OnChange runs after explicit Confirm or Clear updates value.
	OnChange func(time.Time)
}

// DateReelFieldState retains popover open state and uncommitted reel state for
// one DateReelPicker instance. The zero value is ready. Do not share across
// instances or windows.
type DateReelFieldState struct {
	wasOpen       bool
	reel          DateReelState
	openSig       *ui.Signal[bool]
	closeEpoch    uint64
	closeWriteSeq uint64
	owner         any
}

func (st *DateReelFieldState) ensureSignals() {
	if st.openSig == nil {
		st.openSig = ui.NewSignalFunc(false, func(prev, next bool) bool {
			if !next {
				st.closeWriteSeq++
			}
			if prev == next {
				return true
			}
			if prev && !next {
				st.closeEpoch++
			}
			return false
		}).OwnedWrite()
	}
}

// Open reports reactively whether the reel picker popover is open.
func (st *DateReelFieldState) Open() bool {
	if st == nil {
		return false
	}
	st.ensureSignals()
	return st.openSig.Get()
}

func (st *DateReelFieldState) openPeek() bool {
	if st == nil || st.openSig == nil {
		return false
	}
	return st.openSig.Peek()
}

// OpenSignal returns the reactive signal backing the popover's open state.
// Prefer SetOpen for imperative open and close operations; direct batched
// close-then-reopen writes through OpenSignal also begin a fresh draft session.
func (st *DateReelFieldState) OpenSignal() *ui.Signal[bool] {
	if st == nil {
		return nil
	}
	st.ensureSignals()
	return st.openSig
}

// SetOpen opens or closes the reel picker popover. Closing via SetOpen(false)
// ends and detaches the active popover session without mutating value; Draft
// retains the last edited moment until the next open re-seeds from value or
// unavailability discards it to zero. Calling SetOpen(true) while already open
// is a no-op.
func (st *DateReelFieldState) SetOpen(open bool) {
	if st == nil {
		return
	}
	if !open {
		st.closePopup()
		return
	}
	st.ensureSignals()
	if st.openSig.Peek() {
		return
	}
	st.openSig.Set(true)
}

// Draft returns the candidate held by the popover reactively. It is zero before
// the first open and immediately after the popup is discarded due to
// unavailability or binding swap; ordinary dismissal (Cancel, Escape, outside
// click, or SetOpen(false)) detaches the session and retains the last edited
// moment until the next open re-seeds from value.
func (st *DateReelFieldState) Draft() time.Time {
	if st == nil {
		return time.Time{}
	}
	return st.reel.Draft()
}

func (st *DateReelFieldState) closePopup() {
	if st == nil {
		return
	}
	st.wasOpen = false
	if st.openSig != nil {
		st.openSig.Set(false)
	}
	st.reel.detach()
}

func (st *DateReelFieldState) discardPopup() {
	if st == nil {
		return
	}
	st.wasOpen = false
	if st.openSig != nil {
		st.openSig.Set(false)
	}
	st.reel.core = calendarcore.ReelState{}
	st.reel.publishDraft()
}

var reelPickerTriggerBase = s.Of(
	s.MinWidth(240),
	s.MaxWidth(380),
	s.Justify(s.Start),
)

// DateReelPicker renders a native popup trigger button paired with a PopoverBase
// hosting DateReel. Opening seeds the draft from value. Cancel and Escape
// dismiss the popup and refocus the trigger. An outside press can focus its
// target. All three dismissals leave value unchanged.
// A nil state uses component-local fallback state scoped to the mounted picker.
// A nil value uses component-local committed state scoped to the mounted picker
// so callback-only usage retains confirmed moments.
func DateReelPicker(state *DateReelFieldState, value *ui.Signal[time.Time], o DateReelPickerOptions) ui.Element {
	c := ui.Current()
	ctx := weak.Make(c)
	if state == nil {
		state = &DateReelFieldState{}
	}
	if value == nil {
		value = ui.NewSignal(time.Time{}).OwnedWrite()
	}
	state.ensureSignals()

	ownerToken := new(int)
	if state.owner != nil && state.owner != ownerToken {
		state.discardPopup()
	}
	state.owner = ownerToken
	ui.OnCleanup(func() {
		if state.owner == ownerToken {
			state.owner = nil
			state.discardPopup()
		}
	})

	root := ui.Column().BaseStyle(dateFieldRootBase)
	currentValue := value.Get
	groupLabel := func() string {
		if l := prop.ReadText(o.Label); l != "" {
			return l
		}
		if curCtx := ctx.Value(); curCtx != nil {
			return reelModeText(curCtx, o.Layout, "Label")
		}
		return ""
	}
	displayMemo := ui.NewMemoFunc(func() *fieldDisplay {
		curCtx := ctx.Value()
		if curCtx == nil {
			return &fieldDisplay{}
		}
		cur := currentValue()
		var disp string
		if !cur.IsZero() {
			twentyFour := resolveTwentyFourHour(curCtx, o.Clock)
			if o.Layout == DateReelTime {
				disp = formatReelTime(curCtx, cur, twentyFour)
			} else {
				disp = formatReelFieldText(curCtx, cur, twentyFour)
			}
		}
		isPh := disp == ""
		if isPh {
			disp = prop.ReadText(o.Placeholder)
			if disp == "" {
				disp = reelModeText(curCtx, o.Layout, "Placeholder")
			}
		}
		return &fieldDisplay{text: disp, placeholder: isPh}
	}, func(a, b *fieldDisplay) bool { return *a == *b })

	var leadingIcon func() *ui.SVG
	if o.Layout == DateReelTime {
		leadingIcon = icons.Clock
	}

	trig := mountDateTrigger(
		root,
		triggerOptions{
			session:      func() (bool, uint64) { return state.openPeek(), state.closeEpoch },
			label:        o.Label,
			buttonLabel:  groupLabel,
			leadingIcon:  leadingIcon,
			triggerStyle: reelPickerTriggerBase,
			textAttr:     s.FontFeatures("tnum"),
			clearLabel: func() string {
				if curCtx := ctx.Value(); curCtx != nil {
					return reelModeText(curCtx, o.Layout, "Clear")
				}
				return ""
			},
			clearable: o.Clearable,
			hasValue:  func() bool { return !currentValue().IsZero() },
			captureClear: func() func() bool {
				snap := value.Peek()
				wasOpen := state.openPeek()
				closed := state.closeEpoch
				return func() bool {
					return value.Peek() == snap &&
						state.openPeek() == wasOpen &&
						state.closeEpoch == closed
				}
			},
			readOnly: o.ReadOnly,
		},
		displayMemo,
		func() {
			if !state.openPeek() {
				state.reel.core.RequestFocus = true
				state.SetOpen(true)
			} else {
				state.closePopup()
			}
		},
		func() {
			state.closePopup()
			value.Set(time.Time{})
			if o.OnChange != nil {
				o.OnChange(time.Time{})
			}
		},
	)

	pop := bindDatePopup(trig.anchor, trig.disabled, popupLifecycle{
		openSig:     state.openSig,
		closeEpoch:  func() uint64 { return state.closeEpoch },
		isPresented: func() bool { return state.wasOpen },
		triggerRow:  trig.row,
		onBegin: func() {
			reqFocus := state.reel.core.RequestFocus
			state.reel.core = calendarcore.ReelState{RequestFocus: reqFocus}
			state.reel.bump()
			state.wasOpen = true
		},
		onClose: func() {
			if state.openPeek() || state.wasOpen {
				state.closePopup()
			}
		},
		onDiscard: func() {
			state.discardPopup()
		},
	})

	initSize := c.Size().Peek()
	initEdge := min(float32(12), max(0, min(initSize.Width, initSize.Height)/4))

	pop.panel(func(panel ui.Element) {
		type reelPopMetrics struct {
			panelW, room float32
		}
		metricsMemo := readers.MemoFunc(func() reelPopMetrics {
			curCtx := ctx.Value()
			if curCtx == nil {
				return reelPopMetrics{}
			}
			ws := curCtx.Size().Get()
			aRect := pop.anchorLayout.Bounds().Get()
			if aRect.W <= 0 && aRect.H <= 0 && trig.anchor.Valid() {
				aRect = trig.anchor.Bounds()
			}
			panelW, _, room := calendarcore.PickerPopoverMetrics(calendarcore.ReelLayout(o.Layout), ws.Width, ws.Height, toCoreRect(aRect))
			return reelPopMetrics{panelW: panelW, room: room}
		}, func(a, b reelPopMetrics) bool { return a == b })

		panel.Label(groupLabel)
		panel.MaterialFunc(func() ui.Material {
			return trig.tokens.Get().FloatingMaterial()
		})
		panel.Style(s.Dynamic(func() s.Attr {
			tok := trig.tokens.Get()
			pm := metricsMemo.Get()
			return s.Of(
				tok.FloatingStyle(),
				s.Direction(s.Vertical),
				s.MinWidth(0),
				s.Padding(0),
				s.Width(pm.panelW),
			)
		}))

		mount.Session(func() (uint64, bool) {
			gen := pop.sessionSig.Get()
			return gen, gen != 0
		}, func(gen uint64) {
			innerOpts := o.DateReelOptions
			innerOpts.ShowCancel = true
			if innerOpts.CancelLabel == nil {
				innerOpts.CancelLabel = func() string {
					if curCtx := ctx.Value(); curCtx != nil {
						return calendarTextFor(curCtx, "Cancel")
					}
					return ""
				}
			}
			userConfirm := innerOpts.OnConfirm
			userCancel := innerOpts.OnCancel
			innerOpts.OnConfirm = func(confirmed time.Time) {
				if userConfirm != nil {
					userConfirm(confirmed)
				}
				if o.OnChange != nil {
					o.OnChange(confirmed)
				}
			}
			innerOpts.OnCancel = func() {
				state.closePopup()
				if userCancel != nil {
					userCancel()
				}
			}
			sameSession := func() bool {
				return state.owner == ownerToken && pop.current(gen)
			}
			popupLive := func() bool {
				return sameSession() &&
					!trig.disabled.Peek()
			}
			popupGuard := func() bool {
				return popupLive() &&
					pop.act()
			}
			popupCommit := func(confirmed time.Time, prepare func() bool, apply func()) bool {
				if !popupGuard() {
					return false
				}
				hadPanelFocus := pop.hasFocus()
				if !verifyAnchorLive(c, trig.anchor, trig.disabled) {
					if sameSession() {
						state.discardPopup()
					}
					return false
				}
				if !popupGuard() || !prepare() {
					return false
				}
				beforeVal := value.Peek()
				state.closePopup()
				closedWriteSeq := state.closeWriteSeq
				closedEpoch := state.closeEpoch
				stillValid := func() bool {
					return state.owner == ownerToken &&
						state.closeWriteSeq == closedWriteSeq &&
						state.closeEpoch == closedEpoch &&
						!state.openPeek() &&
						!readers.PeekBool(o.ReadOnly) &&
						value.Peek() == beforeVal
				}
				if !finishPopupClose(c, trig.anchor, trig.disabled, hadPanelFocus, stillValid) {
					return false
				}
				if o.Layout != DateReelTime {
					d := calendarcore.Civil(confirmed)
					if !peekConstraints(o.Constraints).AllowsRange(DateRange{Start: d, End: d}) {
						return false
					}
				}
				apply()
				return true
			}
			ui.ScrollView().Style(s.Dynamic(func() s.Attr {
				pm := metricsMemo.Get()
				return s.Of(s.MaxHeight(pm.room), s.MinHeight(0), s.MinWidth(0))
			})).Children(func() {
				dateReelCard(&state.reel, value, innerOpts, readers.Func[float32](func() float32 {
					return metricsMemo.Get().panelW
				}), popupLive, popupGuard, popupCommit)
			})
		})
	}, ui.Placement{
		Side:       ui.SideBottom,
		Align:      s.Start,
		Offset:     6,
		EdgeMargin: initEdge,
	})

	return trig.anchor
}
