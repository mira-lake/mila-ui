package calendar

import (
	"fmt"
	"hash/maphash"
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// DatePickerOptions describes a date field. Zero time means no selection.
// Day, Week, Month, Quarter and Year are supported units. Confirm keeps picks
// local until Apply. ReadOnly allows inspection but blocks changes and clear.
// Optional *Func fields override their static counterparts reactively when non-nil.
type DatePickerOptions struct {
	// OnChange runs after a valid pick, Apply or Clear, including same-value adoption.
	OnChange         func(time.Time)
	Label            string
	LabelFunc        func() string
	Placeholder      string
	PlaceholderFunc  func() string
	Mode             CalendarMode
	ModeFunc         func() CalendarMode
	Constraints      DateConstraints
	ConstraintsFunc  func() DateConstraints
	Today            time.Time
	TodayFunc        func() time.Time
	WeekStartsOn     *time.Weekday
	WeekStartsOnFunc func() *time.Weekday
	Disabled         bool
	DisabledFunc     func() bool
	ReadOnly         bool
	ReadOnlyFunc     func() bool
	Clearable        bool
	ClearableFunc    func() bool
	Confirm          bool
	ConfirmFunc      func() bool

	// ShowToday adds a current-day/unit pick. Confirm keeps it in the draft;
	// otherwise it adopts and closes. DateRangePicker uses navigation only.
	ShowToday     bool
	ShowTodayFunc func() bool

	// StateFunc optionally supplies a reactive *DateFieldState overriding state.
	StateFunc func() *DateFieldState
	// ValueFunc optionally supplies a reactive *ui.Signal[time.Time] overriding value.
	ValueFunc func() *ui.Signal[time.Time]
}

// DateRangePreset is a caller-labelled, inclusive range. The host computes
// relative dates using its own timezone and clock when refreshing its data.
// An empty ID identifies a preset by its position in Presets. Repeated
// nonempty IDs identify presets by their occurrence order within that ID.
type DateRangePreset struct {
	ID, Label string
	Range     DateRange
}

// DateRangePickerOptions adds shortcuts and an optional two-month view.
// Two months collapse to one in windows narrower than 700 DIP.
// Optional *Func fields override their static counterparts reactively when non-nil.
type DateRangePickerOptions struct {
	// OnChange runs after Apply or Clear, including same-value adoption.
	OnChange         func(DateRange)
	Label            string
	LabelFunc        func() string
	Placeholder      string
	PlaceholderFunc  func() string
	Constraints      DateConstraints
	ConstraintsFunc  func() DateConstraints
	Today            time.Time
	TodayFunc        func() time.Time
	WeekStartsOn     *time.Weekday
	WeekStartsOnFunc func() *time.Weekday
	Disabled         bool
	DisabledFunc     func() bool
	ReadOnly         bool
	ReadOnlyFunc     func() bool
	Clearable        bool
	ClearableFunc    func() bool
	// ShowToday navigates to today without adopting a range.
	ShowToday     bool
	ShowTodayFunc func() bool
	Presets       []DateRangePreset
	PresetsFunc   func() []DateRangePreset
	Months        int
	MonthsFunc    func() int

	// StateFunc optionally supplies a reactive *DateFieldState overriding state.
	StateFunc func() *DateFieldState
	// ValueFunc optionally supplies a reactive *ui.Signal[DateRange] overriding value.
	ValueFunc func() *ui.Signal[DateRange]
}

var (
	dateFieldRootBase = s.Of(
		s.MinWidth(0),
		s.Gap(theme.SpaceMicro),
	)
	dateFieldTriggerRowBase = s.Of(
		s.Direction(s.Horizontal),
		s.AlignSelf(s.Start),
		s.MinWidth(0),
		s.Align(s.Center),
		s.Position(s.Relative),
	)
	dateFieldIconBase = s.Of(
		s.Width(theme.IconDefault),
		s.Height(theme.IconDefault),
		s.NoShrink(true),
	)
	dateFieldTextBase = s.Of(
		s.SingleLine(true),
		s.Ellipsis("…"),
		s.MinWidth(0),
		s.Grow(1),
	)
	dateFieldClearSpacerBase = s.Of(
		s.Width(24),
		s.Height(1),
		s.NoShrink(true),
	)
	dateFieldTriggerBase = s.Of(
		s.MinWidth(220),
		s.MaxWidth(356),
		s.Justify(s.Start),
	)
	dateFieldClearWrapBase = s.Of(
		s.Position(s.Absolute),
		s.Top(0),
		s.Bottom(0),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	datePresetsRowBase = s.Of(
		s.Direction(s.Horizontal),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Wrap(true),
		s.Gap(theme.SpaceMicro),
	)
	dateCalendarScrollBase = s.Of(
		s.Overflow(s.Scroll),
		s.Width(s.Fill),
		s.MinHeight(0),
		s.MinWidth(0),
		s.Shrink(1),
	)
	dateFooterColBase = s.Of(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Gap(theme.SpaceTight),
	)
)

func dateDisplay(c *ui.Context, d time.Time, mode CalendarMode) string {
	if d.IsZero() {
		return ""
	}
	locale := c.Locale()
	switch mode {
	case CalendarQuarter:
		return fmt.Sprintf("%d Q%d", d.Year(), calendarcore.QuarterNumber(d))
	case CalendarMonth:
		return i18n.FormatDate(locale, d, i18n.DateOptions{Skeleton: "yMMMM"})
	case CalendarYear:
		return i18n.FormatDate(locale, d, i18n.DateOptions{Skeleton: "y"})
	default:
		return i18n.FormatDate(locale, d, i18n.DateOptions{Skeleton: "yMd"})
	}
}

// DatePicker binds the caller's date signal only on a valid pick or explicit
// Apply or Clear. Navigation never changes value. Returned Element is the
// native trigger. Selecting a unit returns its first civil day; no time-of-day
// is retained. Passing a nil state (with nil StateFunc) or nil value (with nil
// ValueFunc) returns an empty element.
func DatePicker(state *DateFieldState, value *ui.Signal[time.Time], o DatePickerOptions) ui.Element {
	if (state == nil && o.StateFunc == nil) || (value == nil && o.ValueFunc == nil) {
		return ui.Element{}
	}
	c := ui.Current()
	readValSig, valDyn := resolveOptionReader(value, o.ValueFunc)
	readValID := func() any {
		if sig := readValSig(); sig != nil {
			return sig
		}
		return nil
	}
	readModeRaw, _ := resolveOptionReader(o.Mode, o.ModeFunc)
	readFirst, _ := resolveOptionReader(o.WeekStartsOn, o.WeekStartsOnFunc)

	normMode := func() CalendarMode {
		return CalendarMode(calendarcore.NormalizePickerMode(calendarcore.Mode(readModeRaw())))
	}
	readCalValue := func() CalendarValue {
		sig := readValSig()
		if sig == nil {
			return CalendarValue{}
		}
		d := sig.Get()
		if d.IsZero() {
			return CalendarValue{}
		}
		return CalendarValue{
			DateRange: fromCoreRange(calendarcore.DateUnit(d, calendarcore.Mode(normMode()), calendarFirst(c, readFirst()))),
		}
	}

	fieldOpts := o
	fieldOpts.ModeFunc = normMode
	return dateField(state, readValID, valDyn, readCalValue, fieldOpts, nil, nil, 1, nil, func(targetValID any, v CalendarValue) {
		sig, ok := targetValID.(*ui.Signal[time.Time])
		if !ok || sig == nil || sig != ui.Untrack(readValSig) {
			return
		}
		sig.Set(v.Start)
		if o.OnChange != nil {
			o.OnChange(v.Start)
		}
	})
}

// DateRangePicker binds inclusive endpoints only on Apply or explicit Clear.
// Missing/reversed/blocked/overlong candidates cannot be applied. Picking an
// earlier endpoint orders the two selected days; a third pick starts a new range.
// Passing a nil state (with nil StateFunc) or nil value (with nil ValueFunc)
// returns an empty element.
func DateRangePicker(state *DateFieldState, value *ui.Signal[DateRange], o DateRangePickerOptions) ui.Element {
	if (state == nil && o.StateFunc == nil) || (value == nil && o.ValueFunc == nil) {
		return ui.Element{}
	}
	readValSig, valDyn := resolveOptionReader(value, o.ValueFunc)
	readValID := func() any {
		if sig := readValSig(); sig != nil {
			return sig
		}
		return nil
	}
	readCalValue := func() CalendarValue {
		sig := readValSig()
		if sig == nil {
			return CalendarValue{}
		}
		return CalendarValue{DateRange: sig.Get()}
	}
	opts := DatePickerOptions{
		Label:            o.Label,
		LabelFunc:        o.LabelFunc,
		Placeholder:      o.Placeholder,
		PlaceholderFunc:  o.PlaceholderFunc,
		Constraints:      o.Constraints,
		ConstraintsFunc:  o.ConstraintsFunc,
		Today:            o.Today,
		TodayFunc:        o.TodayFunc,
		WeekStartsOn:     o.WeekStartsOn,
		WeekStartsOnFunc: o.WeekStartsOnFunc,
		Disabled:         o.Disabled,
		DisabledFunc:     o.DisabledFunc,
		ReadOnly:         o.ReadOnly,
		ReadOnlyFunc:     o.ReadOnlyFunc,
		Clearable:        o.Clearable,
		ClearableFunc:    o.ClearableFunc,
		ShowToday:        o.ShowToday,
		ShowTodayFunc:    o.ShowTodayFunc,
		StateFunc:        o.StateFunc,
		Mode:             CalendarRange,
		Confirm:          true,
	}
	return dateField(state, readValID, valDyn, readCalValue, opts, o.Presets, o.PresetsFunc, o.Months, o.MonthsFunc, func(targetValID any, v CalendarValue) {
		sig, ok := targetValID.(*ui.Signal[DateRange])
		if !ok || sig == nil || sig != ui.Untrack(readValSig) {
			return
		}
		r := DateRange{calendarcore.Civil(v.Start), calendarcore.Civil(v.End)}
		sig.Set(r)
		if o.OnChange != nil {
			o.OnChange(r)
		}
	})
}

type datePresetIndex struct {
	keys  []string
	byKey map[string]DateRangePreset
}

type dateFieldSession struct {
	st    *DateFieldState
	valID any
	gen   uint64
}

// Session keys contain state and signal pointers. A process-local seed
// distinguishes live bindings without printing or retaining their addresses.
var pickerSessionSeed = maphash.MakeSeed()

// String returns the compact key shown in the automation tree.
func (k dateFieldSession) String() string {
	return fmt.Sprintf("date-field-%016x", maphash.Comparable(pickerSessionSeed, k))
}

func dateField(
	state *DateFieldState,
	readValID func() any,
	valDyn bool,
	readValue func() CalendarValue,
	o DatePickerOptions,
	staticPresets []DateRangePreset,
	presetsFunc func() []DateRangePreset,
	staticMonths int,
	monthsFunc func() int,
	adopt func(targetValID any, v CalendarValue),
) ui.Element {
	c := ui.Current()

	readState, _ := resolveOptionReader(state, o.StateFunc)
	stateMemo := ui.NewMemo(readState)
	valIDMemo := ui.NewMemo(readValID)
	readLabel, labelDyn := resolveOptionReader(o.Label, o.LabelFunc)
	readPlaceholder, _ := resolveOptionReader(o.Placeholder, o.PlaceholderFunc)
	readMode, _ := resolveOptionReader(o.Mode, o.ModeFunc)
	readConstraints, _ := resolveOptionReaderFunc(o.Constraints, o.ConstraintsFunc, nil)
	readToday, _ := resolveOptionReader(o.Today, o.TodayFunc)
	readWeekStartsOn, _ := resolveOptionReader(o.WeekStartsOn, o.WeekStartsOnFunc)
	readOwnDis, ownDisDyn := resolveOptionReader(o.Disabled, o.DisabledFunc)
	readReadOnly, _ := resolveOptionReader(o.ReadOnly, o.ReadOnlyFunc)
	readClearable, _ := resolveOptionReader(o.Clearable, o.ClearableFunc)
	readConfirm, confirmDyn := resolveOptionReader(o.Confirm, o.ConfirmFunc)
	readShowToday, _ := resolveOptionReader(o.ShowToday, o.ShowTodayFunc)
	readPresets, _ := resolveOptionReaderFunc(staticPresets, presetsFunc, nil)
	readMonths, _ := resolveOptionReader(staticMonths, monthsFunc)

	valueMemo := ui.NewMemoFunc(readValue, calendarValueEqual)

	mount.BindReader(stateMemo, (*DateFieldState).dismiss)

	var anchor ui.Element
	var anchorProbe *disabledProbe
	var tokens ui.Reader[*theme.Tokens]

	root := ui.Column().BaseStyle(dateFieldRootBase)
	rootProbe := attachDisabledProbe(root, true, readers.False, nil)
	tokens = rootProbe.Tokens()

	captionSig := ui.NewSignal(ui.Element{}).OwnedWrite()

	popupOpenSig := ui.NewSignal(false).OwnedWrite()
	activeSessionSig := ui.NewSignal(dateFieldSession{}).OwnedWrite()
	var activeSession dateFieldSession
	var sessionSeq uint64

	missingBinding := func() bool {
		return stateMemo.Get() == nil || valIDMemo.Get() == nil
	}
	missingBindingPeek := func() bool {
		return stateMemo.Peek() == nil || valIDMemo.Peek() == nil
	}
	ownOrMissingDis := func() bool {
		return readOwnDis() || missingBinding()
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
			return ownOrMissingDis() || rootProbe.Get() || anchorProbe.Get()
		}
		showClearMemo := ui.NewMemo(func() bool {
			return readClearable() && !valueMemo.Get().Start.IsZero() && !effDis()
		})

		displayMemo := ui.NewMemo(func() struct {
			text        string
			placeholder bool
		} {
			val := valueMemo.Get()
			mode := readMode()
			var txt string
			if (mode == CalendarWeek || mode == CalendarRange) && !val.Start.IsZero() {
				txt = dateDisplay(c, val.Start, CalendarDay) + " – " + dateDisplay(c, val.End, CalendarDay)
			} else {
				txt = dateDisplay(c, val.Start, mode)
			}
			isPh := txt == ""
			if isPh {
				txt = readPlaceholder()
				if txt == "" {
					txt = calendarTextFor(c, "Placeholder")
				}
			}
			return struct {
				text        string
				placeholder bool
			}{text: txt, placeholder: isPh}
		})

		ui.Row().BaseStyle(dateFieldTriggerRowBase).Children(func() {
			btnStyle := button.Style{}
			if ownDisDyn || valDyn || o.StateFunc != nil {
				btnStyle.DisabledFunc = ownOrMissingDis
			} else if o.Disabled {
				btnStyle.Disabled = true
			}
			var labelArg any = o.Label
			if labelDyn {
				labelArg = readLabel
			}
			buildTrigger := func() ui.Element {
				opts := button.Options{
					Style: btnStyle,
					Content: func() {
						ui.Icon(icons.Calendar()).BaseStyle(dateFieldIconBase).AccessHidden(true)
						ui.Text(func() string { return displayMemo.Get().text }).
							BaseStyle(dateFieldTextBase).
							Style(s.Dynamic(func() s.Attr {
								dm := displayMemo.Get()
								if dm.placeholder && !effDis() {
									return s.TextColor(tokens.Get().Text.Muted)
								}
								return s.Attr{}
							}))
						ui.Show(showClearMemo, func() {
							ui.Box().BaseStyle(dateFieldClearSpacerBase).AccessHidden(true)
						})
						ui.Icon(icons.ChevronDown()).BaseStyle(dateFieldIconBase).AccessHidden(true)
					},
				}
				if fn, ok := labelArg.(func() string); ok {
					return button.Button(fn, opts)
				}
				return button.Button(o.Label, opts)
			}
			anchor = buildTrigger().
				Role(ui.RolePopUpButton).
				Style(dateFieldTriggerBase)

			anchorProbe = attachDisabledProbe(anchor, true, ownOrMissingDis, nil)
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
				if st == nil || valIDMemo.Peek() == nil || ui.Untrack(effDis) {
					return
				}
				if st.openPeek() {
					st.dismiss()
				} else {
					st.SetOpen(true)
				}
			})

			ui.Show(showClearMemo, func() {
				attachInlineClearButton(
					tokens,
					func() string { return calendarTextFor(c, "Clear") },
					func() bool { return ownOrMissingDis() || readReadOnly() || rootProbe.Get() || anchorProbe.Get() },
					func() any { return dateFieldSession{st: stateMemo.Peek(), valID: valIDMemo.Peek()} },
					func(pressKey any) {
						st := stateMemo.Peek()
						valID := valIDMemo.Peek()
						if st == nil || valID == nil {
							return
						}
						if pk, ok := pressKey.(dateFieldSession); ok && (pk.st != st || pk.valID != valID) {
							return
						}
						if ui.Untrack(readOwnDis) || ui.Untrack(readReadOnly) || rootProbe.Peek() || anchorProbe.Peek() {
							return
						}
						st.dismiss()
						adopt(valID, CalendarValue{})
					},
				)
			})
		})
	})

	// Synchronize caller-owned (DateFieldState, valueSignal) session identity with popupOpenSig.
	type stateOpenSnap struct {
		st    *DateFieldState
		valID any
		open  bool
		seq   uint64
	}
	initialized := false
	readers.WatchSnapshot(func() stateOpenSnap {
		st := stateMemo.Get()
		valID := valIDMemo.Get()
		if st == nil {
			return stateOpenSnap{valID: valID}
		}
		st.ensureSignals()
		return stateOpenSnap{
			st:    st,
			valID: valID,
			open:  st.openSig.Get(),
			seq:   st.openSeq.Get(),
		}
	}, func(next, prev stateOpenSnap) {
		swapped := initialized && (next.st != prev.st || next.valID != prev.valID)
		initialized = true

		if swapped {
			mount.Blur(root)
			if prev.st != nil && prev.st != next.st && (prev.st.openPeek() || prev.st.presented) {
				prev.st.dismiss()
			}
			// If value signal swapped while the same field state was open, discard the
			// prior binding's draft immediately so A's edits can never apply into B.
			if next.st != nil && next.st == prev.st && (next.st.openPeek() || next.st.presented) {
				next.st.dismiss()
				activeSession = dateFieldSession{}
				activeSessionSig.Set(dateFieldSession{})
				popupOpenSig.Set(false)
				return
			}
		}

		if next.st == nil || next.valID == nil || !next.open {
			if next.st != nil && (next.st.presented || next.st.openPeek()) {
				next.st.dismiss()
			}
			activeSession = dateFieldSession{}
			if swapped || next.st == nil || next.valID == nil {
				activeSessionSig.Set(dateFieldSession{})
			}
			popupOpenSig.Set(false)
			return
		}
		if ui.Untrack(readOwnDis) || anchorProbe.Peek() || rootProbe.Peek() {
			next.st.dismiss()
			activeSession = dateFieldSession{}
			activeSessionSig.Set(dateFieldSession{})
			popupOpenSig.Set(false)
			return
		}
		if !next.st.presented || activeSession.st != next.st || activeSession.valID != next.valID {
			sessionSeq++
			next.st.beginDraft(
				ui.Untrack(valueMemo.Get),
				calendarToday(c, ui.Untrack(readToday)),
				ui.Untrack(readMode),
			)
			activeSession = dateFieldSession{st: next.st, valID: next.valID, gen: sessionSeq}
			activeSessionSig.Set(activeSession)
		}
		popupOpenSig.Set(true)
	})

	// Mirror PopoverBase-initiated dismissal (Escape / outside press) back to DateFieldState.
	ui.Watch(popupOpenSig.Get, func(open, prev bool) {
		if !open && prev {
			activeSession = dateFieldSession{}
			if st := stateMemo.Peek(); st != nil && (st.openPeek() || st.presented) {
				st.dismiss()
			}
		}
	})

	ownDisReader := readers.Pair[bool]{
		Read: func() bool { return readOwnDis() || missingBinding() || anchorProbe.Get() || rootProbe.Get() },
		Sample: func() bool {
			return ui.Untrack(readOwnDis) || missingBindingPeek() || anchorProbe.Peek() || rootProbe.Peek()
		},
	}
	act := overlay.WatchAnchorWith(anchor, overlay.WatchAnchorOptions{
		Open:     popupOpenSig,
		Disabled: ownDisReader,
		Discard: func() {
			activeSession = dateFieldSession{}
			activeSessionSig.Set(dateFieldSession{})
			if st := stateMemo.Peek(); st != nil {
				st.dismiss()
			}
		},
	})
	anchorLayout := overlay.WatchAnchorLayoutWith(ui.NewSignal(anchor), ownDisReader)

	initSize := ui.Untrack(c.Size().Get)
	initEdge := min(float32(12), max(0, min(initSize.Width, initSize.Height)/4))

	ui.PopoverBase(anchor, popupOpenSig, func(panel ui.Element) {
		type panelLayoutSnap struct {
			edge, panelW, padH, padV, innerW, presetsCap float32
			wideFooter                                   bool
			room                                         float32
		}
		panelLayoutMemo := ui.NewMemo(func() panelLayoutSnap {
			ws := c.Size().Get()
			st := stateMemo.Get()
			zoom := false
			if st != nil {
				_ = st.calendar.version()
				zoom = st.calendar.nav.Zoom
			}
			metrics := calendarLayoutMetrics()
			mode := calendarcore.Mode(readMode())
			confirm := readConfirm()
			months := readMonths()
			edge, panelW, padH, innerW, wideFooter := calendarcore.DatePopoverPanelMetrics(
				ws.Width, ws.Height, months, mode, zoom, confirm, metrics,
			)
			aRect := anchorLayout.Bounds().Get()
			if aRect.W <= 0 && aRect.H <= 0 && anchor.Valid() {
				aRect = anchor.Bounds()
			}
			const gap = float32(6)
			above, below := overlay.VerticalRoom(ws.Height, aRect, edge, gap)
			presets := readPresets()
			presetsH := float32(0)
			if len(presets) > 0 {
				presetsH = calendarcore.EstimateDatePresetsHeight(len(presets), func(i int) string { return presets[i].Label }, innerW, metrics)
			}
			naturalH := calendarcore.DatePopoverNaturalHeight(confirm, mode, presetsH, wideFooter, zoom, metrics)
			_, room := calendarcore.ChooseDatePopoverPlacement(ws.Height, toCoreRect(aRect), above, below, edge, naturalH)
			padV := calendarcore.DatePopoverVerticalPadding(room, metrics)
			presetsCap := calendarcore.DatePopoverPresetsCap(room, padV, confirm, mode, wideFooter, metrics)
			return panelLayoutSnap{
				edge:       edge,
				panelW:     panelW,
				padH:       padH,
				padV:       padV,
				innerW:     innerW,
				presetsCap: presetsCap,
				wideFooter: wideFooter,
				room:       room,
			}
		})

		if labelDyn {
			panel.Label(readLabel)
		} else if o.Label != "" {
			panel.Label(o.Label)
		}
		panel.MaterialFunc(func() ui.Material {
			return tokens.Get().FloatingMaterial()
		})
		panel.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			pl := panelLayoutMemo.Get()
			return s.Of(
				tok.FloatingStyle(),
				s.Direction(s.Vertical),
				s.MinWidth(0),
				s.Width(pl.panelW),
				s.Padding(pl.padV, pl.padH),
				s.Gap(theme.SpaceTight),
			)
		}))

		// Key the popup content jointly by (DateFieldState, valueSignal, sessionGen)
		// so swapping either state or value signal while open immediately unmounts
		// the superseded session's buttons and discards any in-flight press.
		panelSessions := ui.NewMemoFunc(func() []dateFieldSession {
			sess := activeSessionSig.Get()
			if sess.st == nil || sess.valID == nil {
				return nil
			}
			return []dateFieldSession{sess}
		}, func(a, b []dateFieldSession) bool {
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

		ui.For(panelSessions, func(sess dateFieldSession) dateFieldSession { return sess }, func(opened dateFieldSession) {
			openedState := opened.st
			edit := func() bool {
				if opened.st == nil || opened.valID == nil || opened != activeSession ||
					opened.st != stateMemo.Peek() || opened.valID != valIDMemo.Peek() || !opened.st.openPeek() {
					return false
				}
				return act() && !ui.Untrack(readReadOnly) && !ui.Untrack(readOwnDis) && !rootProbe.Peek() && !anchorProbe.Peek()
			}
			commitClose := func(v CalendarValue) {
				if !edit() {
					return
				}
				if !verifyAnchorLiveForClose(anchor) {
					openedState.dismiss()
					return
				}
				openedState.dismiss()
				adopt(opened.valID, v)
			}

			presetIndexMemo := ui.NewMemoFunc(func() datePresetIndex {
				ps := readPresets()
				if len(ps) == 0 {
					return datePresetIndex{}
				}
				seen := make(presetOccurrences, len(ps))
				keys := make([]string, len(ps))
				byKey := make(map[string]DateRangePreset, len(ps))
				for i, p := range ps {
					k := seen.key(p.ID, i)
					keys[i] = k
					byKey[k] = p
				}
				return datePresetIndex{keys: keys, byKey: byKey}
			}, nil)

			renderPresets := func() {
				presetKeys := ui.NewMemoFunc(func() []string {
					return presetIndexMemo.Get().keys
				}, nil)
				ui.ScrollView().
					KeepScrollbars(true).
					Style(s.Dynamic(func() s.Attr {
						pl := panelLayoutMemo.Get()
						return s.Of(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.MinHeight(0),
							s.MaxHeight(pl.presetsCap),
							s.NoShrink(true),
							s.Overflow(s.Clip),
						)
					})).
					Children(func() {
						ui.Row().BaseStyle(datePresetsRowBase).Children(func() {
							ui.For(presetKeys, func(k string) string { return k }, func(k string) {
								key := k
								presetBtn := button.Button(
									func() string { return presetIndexMemo.Get().byKey[key].Label },
									button.Options{
										Style: button.Style{
											Variant: button.Quiet,
											Size:    button.Small,
											DisabledFunc: func() bool {
												p, ok := presetIndexMemo.Get().byKey[key]
												if !ok {
													return true
												}
												return readReadOnly() || !readConstraints().AllowsRange(p.Range)
											},
										},
									},
								)
								mount.BindGuardedClick(presetBtn, nil, func() {
									if !edit() {
										return
									}
									if p, ok := presetIndexMemo.Peek().byKey[key]; ok {
										if !ui.Untrack(readConstraints).AllowsRange(p.Range) {
											return
										}
										openedState.setDraft(CalendarValue{DateRange: p.Range})
									}
								})
							})
						})
					})
			}

			if presetsFunc != nil {
				hasPresets := ui.NewMemo(func() bool {
					return len(presetIndexMemo.Get().keys) > 0
				})
				ui.Show(hasPresets, renderPresets)
			} else if len(staticPresets) > 0 {
				renderPresets()
			}

			ui.ScrollView().
				BaseStyle(dateCalendarScrollBase).
				KeepScrollbars(true).
				Children(func() {
					calendarView(&openedState.calendar, Options{
						LabelFunc:        readLabel,
						ValueFunc:        func() CalendarValue { return openedState.draftGet() },
						ModeFunc:         readMode,
						ConstraintsFunc:  readConstraints,
						TodayFunc:        func() time.Time { return calendarToday(c, readToday()) },
						WeekStartsOnFunc: readWeekStartsOn,
						MonthsFunc:       readMonths,
						ReadOnlyFunc:     readReadOnly,
						ShowTodayFunc:    readShowToday,
						OnChange: func(v CalendarValue) {
							if !edit() {
								return
							}
							if ui.Untrack(readConfirm) {
								openedState.setDraft(v)
							} else {
								commitClose(v)
							}
						},
					}, func(tok *theme.Tokens) s.Color {
						return theme.WithAlpha8(tok.Surface.Overlay, 255)
					})
				})

			renderFooter := func() {
				summaryText := func() string {
					if readMode() != CalendarRange {
						return ""
					}
					d := openedState.draftGet()
					if d.Start.IsZero() {
						return ""
					}
					if !d.End.IsZero() {
						return dateDisplay(c, d.Start, CalendarDay) + " – " + dateDisplay(c, d.End, CalendarDay)
					}
					return dateDisplay(c, d.Start, CalendarDay) + " – " + calendarTextFor(c, "End")
				}
				hasSummary := ui.NewMemo(func() bool { return summaryText() != "" })
				wideFooterMemo := ui.NewMemo(func() bool { return panelLayoutMemo.Get().wideFooter })

				renderActions := func() {
					button.ActionGroup().Style(s.Justify(s.End)).Children(func() {
						cancelBtn := button.Button(
							func() string { return calendarTextFor(c, "Cancel") },
							button.Options{Style: button.Style{Variant: button.Quiet}},
						)
						mount.BindGuardedClick(cancelBtn, nil, func() {
							if opened == activeSession && openedState == stateMemo.Peek() {
								openedState.dismiss()
							}
						})
						applyBtn := button.Button(
							func() string { return calendarTextFor(c, "Apply") },
							button.Options{
								Style: button.Style{
									Variant: button.Primary,
									DisabledFunc: func() bool {
										return readReadOnly() || !readConstraints().AllowsRange(openedState.draftGet().DateRange)
									},
								},
							},
						)
						mount.BindGuardedClick(applyBtn, nil, func() {
							if !edit() {
								return
							}
							v := openedState.draft
							if !ui.Untrack(readConstraints).AllowsRange(v.DateRange) {
								return
							}
							commitClose(v)
						})
					})
				}

				ui.Column().BaseStyle(dateFooterColBase).Children(func() {
					divider.Divider(divider.Options{Hairline: true, Decorative: true})
					ui.Show(wideFooterMemo, func() {
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.SpaceControl)).Children(func() {
							ui.Show(hasSummary, func() {
								ui.Text(summaryText).Style(s.Dynamic(func() s.Attr {
									tok := tokens.Get()
									return s.Of(
										s.Grow(1),
										s.MinWidth(0),
										s.SingleLine(true),
										s.FontSize(tok.Typography.Caption),
										s.FontFeatures("tnum"),
										s.TextColor(tok.Text.Muted),
									)
								}))
							}, func() {
								ui.Box().Style(s.Grow(1), s.MinWidth(0))
							})
							renderActions()
						})
					}, func() {
						ui.Show(hasSummary, func() {
							ui.Text(summaryText).Style(s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								return s.Of(
									s.FontSize(tok.Typography.Caption),
									s.FontFeatures("tnum"),
									s.TextColor(tok.Text.Muted),
								)
							}))
						})
						ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(renderActions)
					})
				})
			}

			if confirmDyn {
				ui.Show(readConfirm, renderFooter)
			} else if o.Confirm {
				renderFooter()
			}
		})
	}, ui.Placement{
		Side:       ui.SideBottom,
		Align:      s.Start,
		Offset:     6,
		EdgeMargin: initEdge,
	})

	return anchor
}

func attachInlineClearButton(
	tokens ui.Reader[*theme.Tokens],
	label func() string,
	disabled func() bool,
	snapshotKey func() any,
	onClick func(pressKey any),
) {
	ui.Box().
		BaseStyle(dateFieldClearWrapBase).
		PassThrough(true).
		Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			clearInset := paintutil.NativeSpace(tok, 3) + theme.IconDefault + 4
			return s.InsetEnd(clearInset)
		})).
		Children(func() {
			clearBtn := button.IconButton(label, icons.X(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				DisabledFunc: disabled,
			}).Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(
					s.Width(22),
					s.Height(22),
					s.Radius(tok.Radius.Small),
				)
			}))
			var hasPressKey bool
			var pressKey any
			clearBtn.OnPointer(func(ev ui.PointerEvent) {
				switch ev.Kind {
				case ui.PointerPress:
					if ev.Button == 0 && snapshotKey != nil {
						hasPressKey = true
						pressKey = snapshotKey()
					}
				case ui.PointerCancel:
					hasPressKey = false
					pressKey = nil
				}
			})
			mount.BindGuardedClick(clearBtn, nil, func() {
				var pk any
				if hasPressKey {
					pk = pressKey
				}
				hasPressKey = false
				pressKey = nil
				onClick(pk)
			})
		})
}
