package calendar

import (
	"fmt"
	"slices"
	"time"
	"weak"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// DatePickerOptions describes a date field. Zero time means no selection.
// Day, Week, Month, Quarter and Year are supported units. Confirm keeps picks
// local until Apply. ReadOnly allows inspection but blocks changes and clear.
// Disable the picker via native Element.Disabled on the returned trigger or an
// ancestor container.
type DatePickerOptions struct {
	// OnChange runs after a valid pick, Apply or Clear, including same-value adoption.
	OnChange func(time.Time)
	// Label displays an optional caption above the trigger and names the trigger and popup.
	Label prop.Text
	// Placeholder overrides the empty-value trigger text.
	Placeholder prop.Text
	// Mode selects Day, Week, Month, Quarter, or Year selection.
	Mode CalendarMode
	// Constraints dynamically restricts selectable dates.
	Constraints func() DateConstraints
	// Today optionally supplies a deterministic local-day reference.
	Today func() time.Time
	// WeekStartsOn overrides the first weekday when non-nil; nil follows Context.Region.
	WeekStartsOn *time.Weekday
	// ReadOnly allows opening and navigating without modifying value.
	ReadOnly prop.Bool
	// Clearable adds an inline clear button when a value is present.
	Clearable bool
	// Confirm keeps picks in a local draft until Apply is activated.
	Confirm bool
	// ShowToday adds a current-day/unit pick. Confirm keeps it in the draft;
	// otherwise it adopts and closes. DateRangePicker uses navigation only.
	ShowToday bool
}

// DateRangePreset is a caller-labelled, inclusive range. The host computes
// relative dates using its own timezone and clock when refreshing its data.
// An empty ID identifies a preset by its position in Presets. Repeated
// nonempty IDs identify presets by their occurrence order within that ID.
type DateRangePreset struct {
	// ID stably identifies the preset; empty falls back to slice position.
	ID string
	// Label is the caller-localized button text shown for the preset.
	Label string
	// Range is the inclusive civil date range adopted when the preset is chosen.
	Range DateRange
}

// DateRangePickerOptions adds shortcuts and an optional two-month view.
// Two months collapse to one in windows narrower than 700 DIP.
// Disable the picker via native Element.Disabled on the returned trigger or an
// ancestor container.
type DateRangePickerOptions struct {
	// OnChange runs after Apply or Clear, including same-value adoption.
	OnChange func(DateRange)
	// Label displays an optional caption above the trigger and names the trigger and popup.
	Label prop.Text
	// Placeholder overrides the empty-value trigger text.
	Placeholder prop.Text
	// Constraints dynamically restricts selectable ranges and preset availability.
	Constraints func() DateConstraints
	// Today optionally supplies a deterministic local-day reference.
	Today func() time.Time
	// WeekStartsOn overrides the first weekday when non-nil; nil follows Context.Region.
	WeekStartsOn *time.Weekday
	// ReadOnly allows opening and navigating without modifying value.
	ReadOnly prop.Bool
	// Clearable adds an inline clear button when a range is present.
	Clearable bool
	// ShowToday navigates to today without adopting a range.
	ShowToday bool
	// Presets dynamically supplies optional quick-pick ranges above the calendar.
	Presets func() []DateRangePreset
	// Months chooses 1 or 2 visible months (2 collapses to 1 below 700 DIP).
	Months int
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
	case Quarter:
		return fmt.Sprintf("%d Q%d", d.Year(), calendarcore.QuarterNumber(d))
	case Month:
		return i18n.FormatDate(locale, d, i18n.DateOptions{Skeleton: "yMMMM"})
	case Year:
		return i18n.FormatDate(locale, d, i18n.DateOptions{Skeleton: "y"})
	default:
		return i18n.FormatDate(locale, d, i18n.DateOptions{Skeleton: "yMd"})
	}
}

func formatDateRangeDisplay(c *ui.Context, r DateRange) string {
	switch {
	case r.Start.IsZero() && r.End.IsZero():
		return ""
	case !r.Start.IsZero() && !r.End.IsZero():
		return dateDisplay(c, r.Start, Day) + " – " + dateDisplay(c, r.End, Day)
	case !r.Start.IsZero():
		return dateDisplay(c, r.Start, Day) + " – " + calendarTextFor(c, "End")
	default:
		return calendarTextFor(c, "Placeholder") + " – " + dateDisplay(c, r.End, Day)
	}
}

// DatePicker binds the caller's date signal only on a valid pick or explicit
// Apply or Clear. Navigation never changes value. Returned Element is the
// native trigger. Selecting a unit returns its first civil day; no time-of-day
// is retained. Passing a nil state or nil value returns an empty element.
func DatePicker(state *DateFieldState, value *ui.Signal[time.Time], o DatePickerOptions) ui.Element {
	if state == nil || value == nil {
		return ui.Element{}
	}
	c := ui.Current()
	ctx := weak.Make(c)
	mode := CalendarMode(calendarcore.NormalizePickerMode(calendarcore.Mode(o.Mode)))
	fixedFirst := copyWeekdayPtr(o.WeekStartsOn)

	readCalValue := func() CalendarValue {
		d := value.Get()
		if d.IsZero() {
			return CalendarValue{}
		}
		return CalendarValue{
			DateRange: fromCoreRange(calendarcore.DateUnit(d, calendarcore.Mode(mode), calendarFirst(ctx.Value(), fixedFirst))),
		}
	}

	cfg := dateFieldConfig{
		label:        o.Label,
		placeholder:  o.Placeholder,
		mode:         mode,
		constraints:  o.Constraints,
		today:        o.Today,
		weekStartsOn: fixedFirst,
		readOnly:     o.ReadOnly,
		clearable:    o.Clearable,
		confirm:      o.Confirm,
		showToday:    o.ShowToday,
		months:       1,
		seedAnchor:   func() time.Time { return calendarcore.Civil(value.Peek()) },
		captureBinding: func() func() bool {
			before := value.Peek()
			return func() bool {
				return value.Peek() == before
			}
		},
	}
	return dateField(state, readCalValue, cfg, func(v CalendarValue) {
		value.Set(v.Start)
		if o.OnChange != nil {
			o.OnChange(v.Start)
		}
	})
}

// DateRangePicker binds inclusive endpoints only on Apply or explicit Clear.
// Missing/reversed/blocked/overlong candidates cannot be applied. Picking an
// earlier endpoint orders the two selected days; a third pick starts a new range.
// Passing a nil state or nil value returns an empty element.
func DateRangePicker(state *DateFieldState, value *ui.Signal[DateRange], o DateRangePickerOptions) ui.Element {
	if state == nil || value == nil {
		return ui.Element{}
	}
	readCalValue := func() CalendarValue {
		return CalendarValue{DateRange: value.Get()}
	}
	cfg := dateFieldConfig{
		label:        o.Label,
		placeholder:  o.Placeholder,
		mode:         Range,
		constraints:  o.Constraints,
		today:        o.Today,
		weekStartsOn: copyWeekdayPtr(o.WeekStartsOn),
		readOnly:     o.ReadOnly,
		clearable:    o.Clearable,
		confirm:      true,
		showToday:    o.ShowToday,
		presets:      o.Presets,
		months:       o.Months,
		seedAnchor:   func() time.Time { return calendarcore.Civil(value.Peek().Start) },
		captureBinding: func() func() bool {
			before := value.Peek()
			return func() bool { return value.Peek() == before }
		},
	}
	return dateField(state, readCalValue, cfg, func(v CalendarValue) {
		r := DateRange{calendarcore.Civil(v.Start), calendarcore.Civil(v.End)}
		value.Set(r)
		if o.OnChange != nil {
			o.OnChange(r)
		}
	})
}

type dateFieldConfig struct {
	label          prop.Text
	placeholder    prop.Text
	mode           CalendarMode
	constraints    func() DateConstraints
	today          func() time.Time
	weekStartsOn   *time.Weekday
	readOnly       prop.Bool
	clearable      bool
	confirm        bool
	showToday      bool
	presets        func() []DateRangePreset
	months         int
	seedAnchor     func() time.Time
	captureBinding func() func() bool
}

type datePresetIndex struct {
	keys  []string
	byKey map[string]DateRangePreset
}

// A complete draft identifies a preset only when its civil dates are unique.
func (idx *datePresetIndex) match(draft DateRange) string {
	start, end := calendarcore.DateNumber(draft.Start), calendarcore.DateNumber(draft.End)
	if draft.Start.IsZero() || draft.End.IsZero() || start > end {
		return ""
	}
	var match string
	for key, p := range idx.byKey {
		if calendarcore.DateNumber(p.Range.Start) != start || calendarcore.DateNumber(p.Range.End) != end {
			continue
		}
		if match != "" {
			return ""
		}
		match = key
	}
	return match
}

type datePanelLayoutSnap struct {
	panelW, padH, padV, presetsCap float32
	wideFooter                     bool
}

func dateField(
	state *DateFieldState,
	readValue func() CalendarValue,
	cfg dateFieldConfig,
	adopt func(CalendarValue),
) ui.Element {
	c := ui.Current()
	ctx := weak.Make(c)
	state.ensureSignals()

	ownerToken := new(int)
	if state.owner != nil {
		// Replacing an already-mounted binding sharing state discards the prior
		// draft so an in-flight session can never commit into the new binding.
		state.dismiss()
	}
	state.owner = ownerToken

	valueMemo := calendarValueMemo(readValue)
	var presetsSource *ui.Memo[*[]DateRangePreset]
	if cfg.presets != nil {
		presetsSource = ui.NewMemoFunc(func() *[]DateRangePreset {
			return new(slices.Clone(cfg.presets()))
		}, nil)
	}

	root := ui.Column().BaseStyle(dateFieldRootBase)

	displayMemo := ui.NewMemoFunc(func() *fieldDisplay {
		val := valueMemo.Get()
		cNow := ctx.Value()
		var txt string
		switch cfg.mode {
		case Range:
			txt = formatDateRangeDisplay(cNow, val.DateRange)
		case Week:
			if !val.Start.IsZero() {
				txt = dateDisplay(cNow, val.Start, Day) + " – " + dateDisplay(cNow, val.End, Day)
			}
		default:
			txt = dateDisplay(cNow, val.Start, cfg.mode)
		}
		isPh := txt == ""
		if isPh {
			txt = prop.ReadText(cfg.placeholder)
			if txt == "" {
				txt = calendarTextFor(cNow, "Placeholder")
			}
		}
		return &fieldDisplay{text: txt, placeholder: isPh}
	}, func(a, b *fieldDisplay) bool { return *a == *b })

	hasValue := func() bool {
		val := valueMemo.Get()
		if cfg.mode == Range {
			return !val.Start.IsZero() || !val.End.IsZero()
		}
		return !val.Start.IsZero()
	}
	captureClear := func() func() bool {
		snap := *valueMemo.Peek()
		startNum, endNum := calendarcore.DateNumber(snap.Start), calendarcore.DateNumber(snap.End)
		wasOpen := state.openPeek()
		closed := state.closeEpoch
		rawCheck := cfg.captureBinding()
		return func() bool {
			if state.openPeek() != wasOpen || state.closeEpoch != closed {
				return false
			}
			cur := *valueMemo.Peek()
			if calendarcore.DateNumber(cur.Start) != startNum || calendarcore.DateNumber(cur.End) != endNum {
				return false
			}
			return rawCheck()
		}
	}

	trig := mountDateTrigger(
		root,
		triggerOptions{
			session:      func() (bool, uint64) { return state.openPeek(), state.closeEpoch },
			label:        cfg.label,
			triggerStyle: dateFieldTriggerBase,
			clearLabel:   func() string { return calendarTextFor(ctx.Value(), "Clear") },
			clearable:    cfg.clearable,
			hasValue:     hasValue,
			captureClear: captureClear,
			readOnly:     cfg.readOnly,
		},
		displayMemo,
		func() {
			if state.openPeek() {
				state.dismiss()
			} else {
				state.SetOpen(true)
			}
		},
		func() {
			state.dismiss()
			adopt(CalendarValue{})
		},
	)

	closeIfOpen := func() {
		if state.openPeek() || state.presented {
			state.dismiss()
		}
	}
	pop := bindDatePopup(trig.anchor, trig.disabled, popupLifecycle{
		openSig:     state.openSig,
		closeEpoch:  func() uint64 { return state.closeEpoch },
		isPresented: func() bool { return state.presented },
		triggerRow:  trig.row,
		onBegin: func() {
			var anchor time.Time
			if cfg.seedAnchor != nil {
				anchor = cfg.seedAnchor()
			}
			state.beginDraft(*valueMemo.Peek(), anchor, calendarToday(ctx.Value(), peekToday(cfg.today)), cfg.mode)
		},
		onClose:   closeIfOpen,
		onDiscard: closeIfOpen,
	})

	ui.OnCleanup(func() {
		if state.owner == ownerToken {
			state.owner = nil
			state.dismiss()
		}
	})

	initSize := c.Size().Peek()
	initEdge := min(float32(12), max(0, min(initSize.Width, initSize.Height)/4))

	pop.panel(func(panel ui.Element) {
		panel.OnKey(state.calendar.escapeZoom)
		panelLayoutMemo := buildDatePanelLayoutMemo(ctx, state, trig.anchor, pop.anchorLayout, presetsSource, cfg)
		mount.BindLabel(panel, cfg.label)
		panel.MaterialFunc(func() ui.Material {
			return trig.tokens.Get().FloatingMaterial()
		})
		panel.Style(s.Dynamic(func() s.Attr {
			tok := trig.tokens.Get()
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

		mount.Session(func() (uint64, bool) {
			gen := pop.sessionSig.Get()
			return gen, gen != 0
		}, func(openedGen uint64) {
			sameSession := func() bool {
				return state.owner == ownerToken && pop.current(openedGen)
			}
			edit := func() bool {
				if !sameSession() {
					return false
				}
				return pop.act() && !readers.PeekBool(cfg.readOnly) && !trig.disabled.Peek()
			}
			resolveDraft := func() CalendarValue {
				if cfg.mode == Week {
					anchor := state.draftAnchorGet()
					if anchor.IsZero() {
						return CalendarValue{}
					}
					return CalendarValue{
						DateRange: fromCoreRange(calendarcore.DateUnit(anchor, calendarcore.ModeWeek, calendarFirst(ctx.Value(), cfg.weekStartsOn))),
					}
				}
				return state.draftGet()
			}
			peekResolvedDraft := func() CalendarValue {
				if cfg.mode == Week {
					anchor := state.draftAnchor
					if anchor.IsZero() {
						return CalendarValue{}
					}
					first := calendarcore.FirstWeekday(cfg.weekStartsOn, time.Sunday)
					if cur := ctx.Value(); cur != nil {
						first = calendarcore.FirstWeekday(cfg.weekStartsOn, cur.Region().Peek().FirstWeekday)
					}
					return CalendarValue{
						DateRange: fromCoreRange(calendarcore.DateUnit(anchor, calendarcore.ModeWeek, first)),
					}
				}
				return state.draft
			}
			commitClose := func(resolve func() (CalendarValue, bool)) {
				if !edit() {
					return
				}
				if _, ok := resolve(); !ok {
					return
				}
				bindingUnchanged := cfg.captureBinding()
				beforeVal := *valueMemo.Peek()
				hadPanelFocus := pop.hasFocus()
				if !verifyAnchorLive(c, trig.anchor, trig.disabled) {
					if sameSession() {
						state.dismiss()
					}
					return
				}
				if !sameSession() || !edit() || !bindingUnchanged() || !calendarValueEqual(*valueMemo.Peek(), beforeVal) {
					return
				}
				v, ok := resolve()
				if !ok || !sameSession() {
					return
				}
				state.dismiss()
				closedWriteSeq := state.closeWriteSeq
				closedEpoch := state.closeEpoch
				stillValid := func() bool {
					return state.owner == ownerToken &&
						state.closeWriteSeq == closedWriteSeq &&
						state.closeEpoch == closedEpoch &&
						!state.openPeek() &&
						!readers.PeekBool(cfg.readOnly) &&
						bindingUnchanged() &&
						calendarValueEqual(*valueMemo.Peek(), beforeVal)
				}
				if !finishPopupClose(c, trig.anchor, trig.disabled, hadPanelFocus, stillValid) {
					return
				}
				if !peekConstraints(cfg.constraints).AllowsRange(v.DateRange) {
					return
				}
				adopt(v)
			}

			if presetsSource != nil {
				mountDateRangePresets(state, presetsSource, panelLayoutMemo, cfg, edit)
			}

			var preview ui.Reader[calendarcore.PreviewState]
			var keyPick, focusApply bool
			ui.ScrollView().
				BaseStyle(dateCalendarScrollBase).
				KeepScrollbars(true).
				Children(func() {
					var cal ui.Element
					cal, preview = calendarView(&state.calendar, resolveDraft, Options{
						Mode:         cfg.mode,
						Constraints:  cfg.constraints,
						Today:        cfg.today,
						WeekStartsOn: cfg.weekStartsOn,
						Months:       cfg.months,
						ReadOnly:     cfg.readOnly,
						ShowToday:    cfg.showToday,
					}, true, func(v CalendarValue, pickedDay time.Time) bool {
						if !edit() {
							return false
						}
						if cfg.confirm {
							focusApply = cfg.mode == Range && state.draft.End.IsZero() && !v.End.IsZero() && keyPick
							keyPick = false
							state.setDraftWithAnchor(v, pickedDay)
							return sameSession()
						}
						day := calendarcore.Civil(pickedDay)
						commitClose(func() (CalendarValue, bool) {
							first := calendarcore.FirstWeekday(cfg.weekStartsOn, time.Sunday)
							if cur := ctx.Value(); cur != nil {
								first = calendarcore.FirstWeekday(cfg.weekStartsOn, cur.Region().Peek().FirstWeekday)
							}
							r := fromCoreRange(calendarcore.DateUnit(day, calendarcore.Mode(cfg.mode), first))
							if !peekConstraints(cfg.constraints).AllowsRange(r) {
								return CalendarValue{}, false
							}
							return CalendarValue{DateRange: r}, true
						})
						return false
					})
					mount.BindLabel(cal, cfg.label)
					if cfg.confirm && cfg.mode == Range {
						clearKeyPick := func() { keyPick = false }
						mount.ObserveInput(cal, func(ev ui.InputEvent) {
							keyPick = ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEnter && ev.Mods == 0 && !ev.Repeat || ev.Kind == ui.InputKeyUp && ev.Key == ui.KeySpace
							if cur := ctx.Value(); keyPick && cur != nil {
								cur.Post(clearKeyPick)
							}
						})
					}
				})

			if cfg.confirm {
				mountDateFieldFooter(ctx, trig.tokens, state, preview, panelLayoutMemo, cfg, sameSession, edit, resolveDraft, peekResolvedDraft, commitClose, &focusApply)
			}
		})
	}, ui.Placement{
		Side:       ui.SideBottom,
		Align:      s.Start,
		Offset:     6,
		EdgeMargin: initEdge,
	})

	return trig.anchor
}

func buildDatePanelLayoutMemo(
	ctx weak.Pointer[ui.Context],
	state *DateFieldState,
	anchor ui.Element,
	anchorLayout *overlay.AnchorLayout,
	presetsSource *ui.Memo[*[]DateRangePreset],
	cfg dateFieldConfig,
) ui.Reader[datePanelLayoutSnap] {
	type panelWidthMetrics struct {
		edge, panelW, padH, innerW float32
		wideFooter                 bool
		zoom                       bool
		vh                         float32
	}
	widthMemo := readers.MemoFunc(func() panelWidthMetrics {
		c := ctx.Value()
		if c == nil {
			return panelWidthMetrics{}
		}
		ws := c.Size().Get()
		metrics := calendarLayoutMetrics()
		mode := calendarcore.Mode(cfg.mode)
		edge, panelW, padH, innerW, wideFooter := calendarcore.DatePopoverPanelMetrics(
			ws.Width, ws.Height, cfg.months, mode, cfg.confirm, metrics,
		)
		return panelWidthMetrics{
			edge:       edge,
			panelW:     panelW,
			padH:       padH,
			innerW:     innerW,
			wideFooter: wideFooter,
			zoom:       calendarcore.VisibleMonths(cfg.months, ws.Width, mode) == 1 && state.calendar.zoom(),
			vh:         ws.Height,
		}
	}, func(a, b panelWidthMetrics) bool { return a == b })

	var presetsHeightMemo *ui.Memo[float32]
	if presetsSource != nil {
		presetsHeightMemo = ui.NewMemo(func() float32 {
			presets := *presetsSource.Get()
			if len(presets) == 0 {
				return 0
			}
			wm := widthMemo.Get()
			return calendarcore.EstimateDatePresetsHeight(len(presets), func(i int) string { return presets[i].Label }, wm.innerW, calendarLayoutMetrics())
		})
	}

	return readers.MemoFunc(func() datePanelLayoutSnap {
		wm := widthMemo.Get()
		if wm.panelW <= 0 {
			return datePanelLayoutSnap{}
		}
		metrics := calendarLayoutMetrics()
		mode := calendarcore.Mode(cfg.mode)
		aRect := anchorLayout.Bounds().Get()
		if aRect.W <= 0 && aRect.H <= 0 && anchor.Valid() {
			aRect = anchor.Bounds()
		}
		const gap = float32(6)
		above, below := overlay.VerticalRoom(wm.vh, aRect, wm.edge, gap)
		presetsH := float32(0)
		if presetsHeightMemo != nil {
			presetsH = presetsHeightMemo.Get()
		}
		naturalH := calendarcore.DatePopoverNaturalHeight(cfg.confirm, mode, presetsH, wm.wideFooter, wm.zoom, metrics)
		_, room := calendarcore.ChooseDatePopoverPlacement(wm.vh, toCoreRect(aRect), above, below, wm.edge, naturalH)
		padV := calendarcore.DatePopoverVerticalPadding(room, metrics)
		presetsCap := calendarcore.DatePopoverPresetsCap(room, padV, cfg.confirm, mode, wm.wideFooter, metrics)
		return datePanelLayoutSnap{
			panelW:     wm.panelW,
			padH:       wm.padH,
			padV:       padV,
			presetsCap: presetsCap,
			wideFooter: wm.wideFooter,
		}
	}, func(a, b datePanelLayoutSnap) bool { return a == b })
}

func mountDateRangePresets(
	state *DateFieldState,
	presetsSource *ui.Memo[*[]DateRangePreset],
	panelLayoutMemo ui.Reader[datePanelLayoutSnap],
	cfg dateFieldConfig,
	edit func() bool,
) {
	presetIndexMemo := ui.NewMemoFunc(func() *datePresetIndex {
		ps := *presetsSource.Get()
		if len(ps) == 0 {
			return &datePresetIndex{}
		}
		seen := make(presetOccurrences, len(ps))
		keys := make([]string, len(ps))
		byKey := make(map[string]DateRangePreset, len(ps))
		for i, p := range ps {
			k := seen.key(p.ID, i)
			keys[i] = k
			byKey[k] = p
		}
		return &datePresetIndex{keys: keys, byKey: byKey}
	}, nil)

	matchedKey := ui.NewMemo(func() string {
		return presetIndexMemo.Get().match(state.draftGet().DateRange)
	})
	hasPresets := ui.NewMemo(func() bool {
		return len(presetIndexMemo.Get().keys) > 0
	})
	ui.Show(hasPresets, func() {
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
				)
			})).
			Children(func() {
				ui.Row().BaseStyle(datePresetsRowBase).Children(func() {
					mount.ForStrings(func() []string { return presetIndexMemo.Get().keys }, func(key string) {
						isMatchedMemo := ui.NewMemo(func() bool { return matchedKey.Get() == key })
						presetBtn := buttonface.LiveButton(
							func() string { return presetIndexMemo.Get().byKey[key].Label },
							buttonface.ContentOptions{
								Style: buttonface.Style{
									Variant:  buttonface.Quiet,
									Size:     buttonface.Small,
									Selected: isMatchedMemo.Get,
								},
							},
							buttonface.StyleOpts{InsetFocusRing: true},
						).Disabled(func() bool {
							p, ok := presetIndexMemo.Get().byKey[key]
							if !ok {
								return true
							}
							return prop.ReadBool(cfg.readOnly) || !readConstraints(cfg.constraints).AllowsRange(p.Range)
						})
						presetBlocked := mount.GuardTargetRelease(presetBtn, func() func() bool {
							if !edit() {
								return func() bool { return false }
							}
							p, ok := presetIndexMemo.Peek().byKey[key]
							if !ok || !peekConstraints(cfg.constraints).AllowsRange(p.Range) {
								return func() bool { return false }
							}
							label := p.Label
							return func() bool {
								if !edit() {
									return false
								}
								cur, ok := presetIndexMemo.Peek().byKey[key]
								return ok && cur.Label == label &&
									peekConstraints(cfg.constraints).AllowsRange(cur.Range)
							}
						})
						presetBtn.OnClick(func() {
							if presetBlocked() || !edit() {
								return
							}
							if p, ok := presetIndexMemo.Peek().byKey[key]; ok {
								if !peekConstraints(cfg.constraints).AllowsRange(p.Range) {
									return
								}
								state.applyPresetRange(p.Range)
							}
						})
					})
				})
			})
	})
}

func mountDateFieldFooter(
	ctx weak.Pointer[ui.Context],
	tokens ui.Reader[*theme.Tokens],
	state *DateFieldState,
	preview ui.Reader[calendarcore.PreviewState],
	panelLayoutMemo ui.Reader[datePanelLayoutSnap],
	cfg dateFieldConfig,
	sameSession func() bool,
	edit func() bool,
	resolveDraft func() CalendarValue,
	peekResolvedDraft func() CalendarValue,
	commitClose func(func() (CalendarValue, bool)),
	focusApply *bool,
) {
	summaryMemo := ui.NewMemo(func() string {
		if cfg.mode != Range {
			return ""
		}
		if span := preview.Get(); span.PreviewSpan {
			return formatDateRangeDisplay(ctx.Value(), fromCoreRange(span.Range))
		}
		return formatDateRangeDisplay(ctx.Value(), state.draftGet().DateRange)
	})
	hasSummary := ui.NewMemo(func() bool { return summaryMemo.Get() != "" })
	wideFooterMemo := ui.NewMemo(func() bool { return panelLayoutMemo.Get().wideFooter })

	renderActions := func() {
		button.ActionGroup().Style(s.Justify(s.End)).Children(func() {
			cancelBtn := button.Button(
				func() string { return calendarTextFor(ctx.Value(), "Cancel") },
				button.Options{Style: button.Style{Variant: button.Quiet}},
			)
			mount.BindGuardedClick(cancelBtn, nil, func() {
				if sameSession() {
					state.dismiss()
				}
			})
			applyBtn := button.Button(
				func() string { return calendarTextFor(ctx.Value(), "Apply") },
				button.Options{
					Style: button.Style{
						Variant: button.Primary,
					},
				},
			).Disabled(func() bool {
				return prop.ReadBool(cfg.readOnly) || !readConstraints(cfg.constraints).AllowsRange(resolveDraft().DateRange)
			}).OnKey(mount.RepeatActivation)
			ui.Effect(func() {
				if state.draftGet(); *focusApply && sameSession() && applyBtn.Valid() {
					applyBtn.Focus(ui.FocusOptions{FocusVisible: true})
				}
				*focusApply = false
			})
			applyBlocked := mount.GuardTargetRelease(applyBtn, func() func() bool {
				if !edit() {
					return func() bool { return false }
				}
				bindingUnchanged := cfg.captureBinding()
				draft := peekResolvedDraft()
				if !peekConstraints(cfg.constraints).AllowsRange(draft.DateRange) {
					return func() bool { return false }
				}
				startNum, endNum := calendarcore.DateNumber(draft.Start), calendarcore.DateNumber(draft.End)
				return func() bool {
					if !edit() || !bindingUnchanged() {
						return false
					}
					cur := peekResolvedDraft()
					return calendarcore.DateNumber(cur.Start) == startNum &&
						calendarcore.DateNumber(cur.End) == endNum &&
						peekConstraints(cfg.constraints).AllowsRange(cur.DateRange)
				}
			})
			applyBtn.OnClick(func() {
				if applyBlocked() {
					return
				}
				commitClose(func() (CalendarValue, bool) {
					v := peekResolvedDraft()
					if !peekConstraints(cfg.constraints).AllowsRange(v.DateRange) {
						return CalendarValue{}, false
					}
					return v, true
				})
			})
		})
	}

	ui.Column().BaseStyle(dateFooterColBase).Children(func() {
		divider.Divider(divider.Options{Hairline: true, Decorative: true})
		// Keep the focused actions mounted across layout changes.
		ui.Row().Style(s.Width(s.Fill), s.Dynamic(func() s.Attr {
			if wideFooterMemo.Get() {
				return s.Of(s.Align(s.Center), s.Justify(s.End), s.Gap(theme.SpaceControl))
			}
			return s.Of(s.Direction(s.Vertical), s.Align(s.Stretch), s.Gap(theme.SpaceTight))
		})).Children(func() {
			ui.Show(hasSummary, func() {
				ui.Text(summaryMemo.Get).Style(
					s.Dynamic(func() s.Attr {
						if wideFooterMemo.Get() {
							return s.Of(s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						}
						return s.Attr{}
					}),
					s.FontFeatures("tnum"),
					paintutil.MutedCaption(tokens),
				)
			})
			renderActions()
		})
	})
}
