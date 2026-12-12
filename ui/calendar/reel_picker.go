package calendar

import (
	"fmt"
	"hash/maphash"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// DateReelPickerOptions configures a trigger button and popover hosting a DateReel.
// Opening initializes a fresh popover draft from value; Cancel, Escape, outside
// click, and SetOpen(false) close and detach the popover session (reopening
// re-seeds from value), while unavailability discards the draft immediately.
// DateReelPicker exclusively owns its popover reel state inside DateReelFieldState;
// the embedded DateReelOptions.StateFunc field is ignored so Draft, reopen reset,
// and unavailability cleanup remain unified.
// Optional *Func fields override their static counterparts reactively when non-nil.
type DateReelPickerOptions struct {
	DateReelOptions
	// Placeholder is shown on the trigger when value is zero.
	Placeholder     string
	PlaceholderFunc func() string
	// Clearable adds an explicit clear action when value is non-zero.
	Clearable     bool
	ClearableFunc func() bool
	// FieldStateFunc optionally supplies a reactive *DateReelFieldState overriding state.
	FieldStateFunc func() *DateReelFieldState
	// OnChange runs after explicit Confirm or Clear updates value.
	OnChange func(time.Time)
}

// DateReelFieldState retains popover open state and uncommitted reel state for
// one DateReelPicker instance. The zero value is ready. Do not share across
// instances or windows.
type DateReelFieldState struct {
	open    bool
	wasOpen bool
	reel    DateReelState
	openSig *ui.Signal[bool]
	openSeq *ui.Signal[uint64]
}

func (st *DateReelFieldState) ensureSignals() {
	if st.openSig == nil {
		st.openSig = ui.NewSignal(st.open).OwnedWrite()
		st.openSeq = ui.NewSignal(uint64(0)).OwnedWrite()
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
	if st == nil {
		return false
	}
	if st.openSig != nil {
		return st.openSig.Peek()
	}
	return st.open
}

// OpenSignal returns the reactive signal backing the popover's open state.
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
// unavailability discards it to zero.
func (st *DateReelFieldState) SetOpen(open bool) {
	if st == nil {
		return
	}
	if !open {
		st.closePopup()
		return
	}
	st.open = true
	st.ensureSignals()
	st.openSig.Set(true)
	st.openSeq.Set(st.openSeq.Peek() + 1)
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
	st.open = false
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
	st.open = false
	st.wasOpen = false
	if st.openSig != nil {
		st.openSig.Set(false)
	}
	st.reel.core = calendarcore.ReelState{}
	st.reel.publishDraft()
}

type reelPickerSession struct {
	st     *DateReelFieldState
	valSig *ui.Signal[time.Time]
	gen    uint64
}

// String returns the compact key shown in the automation tree.
func (k reelPickerSession) String() string {
	return fmt.Sprintf("date-reel-%016x", maphash.Comparable(pickerSessionSeed, k))
}

var reelPickerTriggerBase = s.Of(
	s.MinWidth(240),
	s.MaxWidth(380),
	s.Justify(s.Start),
)

// DateReelPicker renders a native popup trigger button paired with a PopoverBase
// hosting DateReel. Opening seeds the draft from value; Cancel, Escape, and
// outside clicks close without mutating value and restore focus to the trigger.
// A nil state uses component-local fallback state scoped to the mounted picker.
func DateReelPicker(state *DateReelFieldState, value *ui.Signal[time.Time], o DateReelPickerOptions) ui.Element {
	c := ui.Current()

	var localState *DateReelFieldState
	fallbackState := func() *DateReelFieldState {
		if localState == nil {
			localState = &DateReelFieldState{}
		}
		return localState
	}

	readStateRaw, _ := resolveOptionReader(state, o.FieldStateFunc)
	stateMemo := ui.NewMemo(func() *DateReelFieldState {
		if st := readStateRaw(); st != nil {
			return st
		}
		return fallbackState()
	})
	readValSig, _ := resolveOptionReader(value, o.ValueFunc)
	valSigMemo := ui.NewMemo(readValSig)
	readLabel, labelDyn := resolveOptionReader(o.Label, o.LabelFunc)
	readPlaceholder, _ := resolveOptionReader(o.Placeholder, o.PlaceholderFunc)
	readLayout, _ := resolveOptionReader(o.Layout, o.LayoutFunc)
	readClock, _ := resolveOptionReader(o.Clock, o.ClockFunc)
	readOwnDis, ownDisDyn := resolveOptionReader(o.Disabled, o.DisabledFunc)
	readReadOnly, _ := resolveOptionReader(o.ReadOnly, o.ReadOnlyFunc)
	readClearable, _ := resolveOptionReader(o.Clearable, o.ClearableFunc)

	mount.BindReader(stateMemo, (*DateReelFieldState).discardPopup)

	root := ui.Column().BaseStyle(dateFieldRootBase)
	rootProbe := attachDisabledProbe(root, true, readers.False, nil)
	tokens := rootProbe.Tokens()

	captionSig := ui.NewSignal(ui.Element{}).OwnedWrite()
	popupOpenSig := ui.NewSignal(false).OwnedWrite()

	activeSessionSig := ui.NewSignal(reelPickerSession{}).OwnedWrite()
	var activeSession reelPickerSession
	var sessionSeq uint64

	var anchor ui.Element
	var anchorProbe *disabledProbe

	currentValue := func() time.Time {
		if sig := valSigMemo.Get(); sig != nil {
			return sig.Get()
		}
		return time.Time{}
	}

	groupLabel := func() string {
		if l := readLabel(); l != "" {
			return l
		}
		return reelModeText(c, readLayout(), "Label")
	}

	root.Children(func() {
		if labelDyn {
			hasLabel := ui.NewMemo(func() bool { return readLabel() != "" })
			ui.Show(hasLabel, func() {
				el := ui.Text(readLabel).Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Body), s.FontWeight(s.Medium))
				}))
				captionSig.Set(el)
				ui.OnCleanup(func() {
					if captionSig.Peek() == el {
						captionSig.Set(ui.Element{})
					}
				})
			})
		} else if o.Label != "" {
			el := ui.Text(o.Label).Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Body), s.FontWeight(s.Medium))
			}))
			captionSig.Set(el)
		}

		effDis := func() bool {
			return readOwnDis() || rootProbe.Get() || anchorProbe.Get()
		}
		showClearMemo := ui.NewMemo(func() bool {
			return readClearable() && !currentValue().IsZero() && !effDis()
		})

		displayMemo := ui.NewMemo(func() struct {
			text        string
			placeholder bool
		} {
			cur := currentValue()
			layout := readLayout()
			twentyFour := resolveTwentyFourHour(c, readClock())
			disp := formatReelFieldText(c, cur, twentyFour)
			if layout == DateReelTime && !cur.IsZero() {
				disp = formatReelTime(c, cur, twentyFour)
			}
			isPh := disp == ""
			if isPh {
				disp = readPlaceholder()
				if disp == "" {
					disp = reelModeText(c, layout, "Placeholder")
				}
			}
			return struct {
				text        string
				placeholder bool
			}{text: disp, placeholder: isPh}
		})

		ui.Row().BaseStyle(dateFieldTriggerRowBase).Children(func() {
			btnStyle := button.Style{}
			if ownDisDyn {
				btnStyle.DisabledFunc = readOwnDis
			} else if o.Disabled {
				btnStyle.Disabled = true
			}
			anchor = button.Button(groupLabel, button.Options{
				Style: btnStyle,
				Content: func() {
					ui.Icon(func() *ui.SVG {
						if readLayout() == DateReelTime {
							return icons.Clock()
						}
						return icons.Calendar()
					}).BaseStyle(dateFieldIconBase).AccessHidden(true)
					ui.Text(func() string { return displayMemo.Get().text }).
						BaseStyle(dateFieldTextBase).
						Style(s.Dynamic(func() s.Attr {
							dm := displayMemo.Get()
							base := s.FontFeatures("tnum")
							if dm.placeholder && !effDis() {
								return s.Of(base, s.TextColor(tokens.Get().Text.Muted))
							}
							return base
						}))
					ui.Show(showClearMemo, func() {
						ui.Box().BaseStyle(dateFieldClearSpacerBase).AccessHidden(true)
					})
					ui.Icon(icons.ChevronDown()).BaseStyle(dateFieldIconBase).AccessHidden(true)
				},
			}).Role(ui.RolePopUpButton).Style(reelPickerTriggerBase)

			anchorProbe = attachDisabledProbe(anchor, true, readOwnDis, nil)
			tokens = anchorProbe.Tokens()
			anchorReleaseBlocked := bindAnchorReleaseGuard(anchor)

			ui.Watch(captionSig.Get, func(capEl, _ ui.Element) {
				if anchor.Valid() && capEl.Valid() {
					anchor.LabelledBy(capEl)
				}
			})

			anchor.OnClick(func() {
				if anchorReleaseBlocked() {
					return
				}
				st := stateMemo.Peek()
				if st == nil || ui.Untrack(effDis) {
					return
				}
				if !st.openPeek() {
					st.reel.core.RequestFocus = true
					st.SetOpen(true)
				} else {
					st.closePopup()
				}
			})

			ui.Show(showClearMemo, func() {
				attachInlineClearButton(
					tokens,
					func() string { return reelModeText(c, readLayout(), "Clear") },
					func() bool { return readOwnDis() || readReadOnly() || rootProbe.Get() || anchorProbe.Get() },
					func() any { return reelPickerSession{st: stateMemo.Peek(), valSig: valSigMemo.Peek()} },
					func(pressKey any) {
						st := stateMemo.Peek()
						sig := valSigMemo.Peek()
						if pk, ok := pressKey.(reelPickerSession); ok && (pk.st != st || pk.valSig != sig) {
							return
						}
						if ui.Untrack(readOwnDis) || ui.Untrack(readReadOnly) || rootProbe.Peek() || anchorProbe.Peek() {
							return
						}
						if st != nil {
							st.closePopup()
						}
						if sig != nil {
							sig.Set(time.Time{})
						}
						if o.OnChange != nil {
							o.OnChange(time.Time{})
						}
					},
				)
			})
		})
	})

	type fieldOpenSnap struct {
		st     *DateReelFieldState
		valSig *ui.Signal[time.Time]
		open   bool
		seq    uint64
	}
	fieldWatchInit := false
	readers.WatchSnapshot(func() fieldOpenSnap {
		st := stateMemo.Get()
		sig := valSigMemo.Get()
		if st == nil {
			return fieldOpenSnap{valSig: sig}
		}
		st.ensureSignals()
		return fieldOpenSnap{
			st:     st,
			valSig: sig,
			open:   st.openSig.Get(),
			seq:    st.openSeq.Get(),
		}
	}, func(next, prev fieldOpenSnap) {
		swapped := fieldWatchInit && (next.st != prev.st || next.valSig != prev.valSig)
		fieldWatchInit = true

		if swapped {
			blurElement(root)
			if prev.st != nil && prev.st != next.st && (prev.st.openPeek() || prev.st.wasOpen) {
				prev.st.discardPopup()
			}
			// If value signal swapped under the same field state while open, discard
			// the prior draft immediately so A's edits cannot commit into B.
			if next.st != nil && next.st == prev.st && (next.st.openPeek() || next.st.wasOpen) {
				next.st.discardPopup()
				activeSession = reelPickerSession{}
				activeSessionSig.Set(reelPickerSession{})
				popupOpenSig.Set(false)
				return
			}
		}

		if next.st == nil || !next.open {
			if next.st != nil && next.st.wasOpen {
				next.st.closePopup()
			}
			activeSession = reelPickerSession{}
			if swapped || next.st == nil {
				activeSessionSig.Set(reelPickerSession{})
			}
			popupOpenSig.Set(false)
			return
		}
		if ui.Untrack(readOwnDis) || anchorProbe.Peek() || rootProbe.Peek() {
			next.st.discardPopup()
			activeSession = reelPickerSession{}
			activeSessionSig.Set(reelPickerSession{})
			popupOpenSig.Set(false)
			return
		}
		if !next.st.wasOpen || activeSession.st != next.st || activeSession.valSig != next.valSig {
			sessionSeq++
			reqFocus := next.st.reel.core.RequestFocus
			next.st.reel.core = calendarcore.ReelState{RequestFocus: reqFocus}
			next.st.reel.bump()
			next.st.wasOpen = true
			activeSession = reelPickerSession{st: next.st, valSig: next.valSig, gen: sessionSeq}
			activeSessionSig.Set(activeSession)
		}
		popupOpenSig.Set(true)
	})

	ui.Watch(popupOpenSig.Get, func(open, prev bool) {
		if !open && prev {
			activeSession = reelPickerSession{}
			if st := stateMemo.Peek(); st != nil && (st.openPeek() || st.wasOpen) {
				st.closePopup()
			}
		}
	})

	ownDisReader := readers.Pair[bool]{
		Read:   func() bool { return readOwnDis() || anchorProbe.Get() || rootProbe.Get() },
		Sample: func() bool { return ui.Untrack(readOwnDis) || anchorProbe.Peek() || rootProbe.Peek() },
	}
	act := overlay.WatchAnchorWith(anchor, overlay.WatchAnchorOptions{
		Open:     popupOpenSig,
		Disabled: ownDisReader,
		Discard: func() {
			activeSession = reelPickerSession{}
			activeSessionSig.Set(reelPickerSession{})
			if st := stateMemo.Peek(); st != nil {
				st.discardPopup()
			}
		},
	})
	anchorLayout := overlay.WatchAnchorLayoutWith(ui.NewSignal(anchor), ownDisReader)

	initSize := ui.Untrack(c.Size().Get)
	initEdge := min(float32(12), max(0, min(initSize.Width, initSize.Height)/4))

	ui.PopoverBase(anchor, popupOpenSig, func(panel ui.Element) {
		type reelPopMetrics struct {
			panelW, edge, room float32
		}
		metricsMemo := ui.NewMemo(func() reelPopMetrics {
			ws := c.Size().Get()
			aRect := anchorLayout.Bounds().Get()
			if aRect.W <= 0 && aRect.H <= 0 && anchor.Valid() {
				aRect = anchor.Bounds()
			}
			panelW, edge, room := calendarcore.PickerPopoverMetrics(calendarcore.ReelLayout(readLayout()), ws.Width, ws.Height, toCoreRect(aRect))
			return reelPopMetrics{panelW: panelW, edge: edge, room: room}
		})

		panel.Label(groupLabel)
		panel.MaterialFunc(func() ui.Material {
			return tokens.Get().FloatingMaterial()
		})
		panel.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			pm := metricsMemo.Get()
			var darkBorder s.Attr
			if tok.Mode == theme.AppearanceDark {
				darkBorder = s.BorderColor(tok.Border.Control)
			}
			return s.Of(
				tok.FloatingStyle(),
				darkBorder,
				s.Direction(s.Vertical),
				s.MinWidth(0),
				s.Padding(0),
				s.Width(pm.panelW),
			)
		}))

		panelSessions := ui.NewMemoFunc(func() []reelPickerSession {
			sess := activeSessionSig.Get()
			if sess.st == nil {
				return nil
			}
			return []reelPickerSession{sess}
		}, func(a, b []reelPickerSession) bool {
			if len(a) != len(b) {
				return false
			}
			for i := range a {
				if a[i] != b[i] {
					return false
				}
			}
			return true
		})

		ui.For(panelSessions, func(sess reelPickerSession) reelPickerSession { return sess }, func(opened reelPickerSession) {
			openedState := opened.st
			innerOpts := o.DateReelOptions
			// DateReelFieldState exclusively owns the popover's reel state and
			// DateReelPicker owns session-keyed value signal identity.
			innerOpts.StateFunc = nil
			innerOpts.ValueFunc = nil
			innerOpts.ShowCancel = true
			innerOpts.ShowCancelFunc = nil
			if innerOpts.CancelLabel == "" && innerOpts.CancelLabelFunc == nil {
				innerOpts.CancelLabelFunc = func() string { return calendarTextFor(c, "Cancel") }
			}
			userConfirm := innerOpts.OnConfirm
			userCancel := innerOpts.OnCancel
			innerOpts.OnConfirm = func(confirmed time.Time) {
				openedState.closePopup()
				if userConfirm != nil {
					userConfirm(confirmed)
				}
				if o.OnChange != nil {
					o.OnChange(confirmed)
				}
			}
			innerOpts.OnCancel = func() {
				openedState.closePopup()
				if userCancel != nil {
					userCancel()
				}
			}
			popupGuard := func() bool {
				return opened == activeSession &&
					openedState == stateMemo.Peek() &&
					opened.valSig == valSigMemo.Peek() &&
					openedState.openPeek() &&
					act() &&
					!ui.Untrack(readOwnDis) &&
					!rootProbe.Peek() &&
					!anchorProbe.Peek()
			}
			popupCommit := func() bool {
				if !popupGuard() {
					return false
				}
				if !verifyAnchorLiveForClose(anchor) {
					openedState.discardPopup()
					return false
				}
				return true
			}
			ui.ScrollView().Style(s.Dynamic(func() s.Attr {
				pm := metricsMemo.Get()
				return s.Of(s.MaxHeight(pm.room), s.MinHeight(0), s.MinWidth(0))
			})).Children(func() {
				pm := metricsMemo.Peek()
				dateReelCard(&openedState.reel, opened.valSig, innerOpts, pm.panelW, popupGuard, popupCommit)
			})
		})
	}, ui.Placement{
		Side:       ui.SideBottom,
		Align:      s.Start,
		Offset:     6,
		EdgeMargin: initEdge,
	})

	return anchor
}
