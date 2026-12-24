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
	label        prop.Text
	placeholder  prop.Text
	mode         CalendarMode
	constraints  func() DateConstraints
	today        func() time.Time
	weekStartsOn *time.Weekday
	readOnly     prop.Bool
	clearable    bool
	confirm      bool
	showToday    bool
	presets      func() []DateRangePreset
	months       int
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
	edge, panelW, padH, padV, innerW, presetsCap float32
	wideFooter                                   bool
	room                                         float32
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
		if (cfg.mode == Week || cfg.mode == Range) && !val.Start.IsZero() {
			txt = dateDisplay(cNow, val.Start, Day) + " – " + dateDisplay(cNow, val.End, Day)
		} else {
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

	trig := mountDateTrigger(
		root,
		triggerOptions{
			label:        cfg.label,
			triggerStyle: dateFieldTriggerBase,
			clearLabel:   func() string { return calendarTextFor(ctx.Value(), "Clear") },
			clearable:    cfg.clearable,
			hasValue:     func() bool { return !valueMemo.Get().Start.IsZero() },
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

	pop := bindDatePopup(trig.anchor, trig.disabled, popupLifecycle{
		openSig:     state.openSig,
		openSeq:     state.openSeq,
		isPresented: func() bool { return state.presented },
		onBegin: func() {
			state.beginDraft(*valueMemo.Peek(), calendarToday(ctx.Value(), peekToday(cfg.today)), cfg.mode)
		},
		onClose: func() {
			if state.openPeek() || state.presented {
				state.dismiss()
			}
		},
		onDiscard: func() {
			if state.openPeek() || state.presented {
				state.dismiss()
			}
		},
	})

	ui.OnCleanup(func() {
		if state.owner == ownerToken {
			state.owner = nil
			state.dismiss()
		}
	})

	initSize := c.Size().Peek()
	initEdge := min(float32(12), max(0, min(initSize.Width, initSize.Height)/4))

	ui.PopoverBase(trig.anchor, pop.openSig, func(panel ui.Element) {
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
			edit := func() bool {
				if openedGen == 0 || openedGen != pop.activeGen() || !state.openPeek() {
					return false
				}
				return pop.act() && !readers.PeekBool(cfg.readOnly) && !trig.disabled.Peek()
			}
			commitClose := func(v CalendarValue) {
				if !edit() {
					return
				}
				if !verifyAnchorLiveForClose(trig.anchor) {
					state.dismiss()
					return
				}
				state.dismiss()
				adopt(v)
			}

			if presetsSource != nil {
				mountDateRangePresets(state, presetsSource, panelLayoutMemo, cfg, edit)
			}

			ui.ScrollView().
				BaseStyle(dateCalendarScrollBase).
				KeepScrollbars(true).
				Children(func() {
					cal := calendarView(&state.calendar, func() CalendarValue { return state.draftGet() }, Options{
						Mode:         cfg.mode,
						Constraints:  cfg.constraints,
						Today:        func() time.Time { return calendarToday(ctx.Value(), readToday(cfg.today)) },
						WeekStartsOn: cfg.weekStartsOn,
						Months:       cfg.months,
						ReadOnly:     cfg.readOnly,
						ShowToday:    cfg.showToday,
					}, true, func(v CalendarValue) {
						if !edit() {
							return
						}
						if cfg.confirm {
							state.setDraft(v)
						} else {
							commitClose(v)
						}
					})
					mount.BindLabel(cal, cfg.label)
				})

			if cfg.confirm {
				mountDateFieldFooter(ctx, trig.tokens, state, panelLayoutMemo, cfg, openedGen, pop.activeGen, edit, commitClose)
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
) *ui.Memo[*datePanelLayoutSnap] {
	return ui.NewMemoFunc(func() *datePanelLayoutSnap {
		c := ctx.Value()
		if c == nil {
			return &datePanelLayoutSnap{}
		}
		ws := c.Size().Get()
		_ = state.calendar.version()
		zoom := state.calendar.nav.Zoom
		metrics := calendarLayoutMetrics()
		mode := calendarcore.Mode(cfg.mode)
		edge, panelW, padH, innerW, wideFooter := calendarcore.DatePopoverPanelMetrics(
			ws.Width, ws.Height, cfg.months, mode, zoom, cfg.confirm, metrics,
		)
		aRect := anchorLayout.Bounds().Get()
		if aRect.W <= 0 && aRect.H <= 0 && anchor.Valid() {
			aRect = anchor.Bounds()
		}
		const gap = float32(6)
		above, below := overlay.VerticalRoom(ws.Height, aRect, edge, gap)
		presetsH := float32(0)
		if presetsSource != nil {
			presets := *presetsSource.Get()
			if len(presets) > 0 {
				presetsH = calendarcore.EstimateDatePresetsHeight(len(presets), func(i int) string { return presets[i].Label }, innerW, metrics)
			}
		}
		naturalH := calendarcore.DatePopoverNaturalHeight(cfg.confirm, mode, presetsH, wideFooter, zoom, metrics)
		_, room := calendarcore.ChooseDatePopoverPlacement(ws.Height, toCoreRect(aRect), above, below, edge, naturalH)
		padV := calendarcore.DatePopoverVerticalPadding(room, metrics)
		presetsCap := calendarcore.DatePopoverPresetsCap(room, padV, cfg.confirm, mode, wideFooter, metrics)
		return &datePanelLayoutSnap{
			edge:       edge,
			panelW:     panelW,
			padH:       padH,
			padV:       padV,
			innerW:     innerW,
			presetsCap: presetsCap,
			wideFooter: wideFooter,
			room:       room,
		}
	}, func(a, b *datePanelLayoutSnap) bool { return *a == *b })
}

func mountDateRangePresets(
	state *DateFieldState,
	presetsSource *ui.Memo[*[]DateRangePreset],
	panelLayoutMemo ui.Reader[*datePanelLayoutSnap],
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
					s.Overflow(s.Clip),
				)
			})).
			Children(func() {
				ui.Row().BaseStyle(datePresetsRowBase).Children(func() {
					mount.ForStrings(func() []string { return presetIndexMemo.Get().keys }, func(key string) {
						isMatchedMemo := ui.NewMemo(func() bool { return matchedKey.Get() == key })
						presetBtn := button.Button(
							func() string { return presetIndexMemo.Get().byKey[key].Label },
							button.Options{
								Style: button.Style{
									Variant:  button.Quiet,
									Size:     button.Small,
									Selected: isMatchedMemo.Get,
								},
							},
						).Disabled(func() bool {
							p, ok := presetIndexMemo.Get().byKey[key]
							if !ok {
								return true
							}
							return prop.ReadBool(cfg.readOnly) || !readConstraints(cfg.constraints).AllowsRange(p.Range)
						})
						mount.BindGuardedClick(presetBtn, nil, func() {
							if !edit() {
								return
							}
							if p, ok := presetIndexMemo.Peek().byKey[key]; ok {
								if !peekConstraints(cfg.constraints).AllowsRange(p.Range) {
									return
								}
								state.setDraft(CalendarValue{DateRange: p.Range})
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
	panelLayoutMemo ui.Reader[*datePanelLayoutSnap],
	cfg dateFieldConfig,
	openedGen uint64,
	activeGen func() uint64,
	edit func() bool,
	commitClose func(CalendarValue),
) {
	summaryText := func() string {
		if cfg.mode != Range {
			return ""
		}
		d := state.draftGet()
		if d.Start.IsZero() {
			return ""
		}
		c := ctx.Value()
		if !d.End.IsZero() {
			return dateDisplay(c, d.Start, Day) + " – " + dateDisplay(c, d.End, Day)
		}
		return dateDisplay(c, d.Start, Day) + " – " + calendarTextFor(c, "End")
	}
	hasSummary := ui.NewMemo(func() bool { return summaryText() != "" })
	wideFooterMemo := ui.NewMemo(func() bool { return panelLayoutMemo.Get().wideFooter })

	renderActions := func() {
		button.ActionGroup().Style(s.Justify(s.End)).Children(func() {
			cancelBtn := button.Button(
				func() string { return calendarTextFor(ctx.Value(), "Cancel") },
				button.Options{Style: button.Style{Variant: button.Quiet}},
			)
			mount.BindGuardedClick(cancelBtn, nil, func() {
				if openedGen == activeGen() {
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
				return prop.ReadBool(cfg.readOnly) || !readConstraints(cfg.constraints).AllowsRange(state.draftGet().DateRange)
			})
			mount.BindGuardedClick(applyBtn, nil, func() {
				if !edit() {
					return
				}
				v := state.draft
				if !peekConstraints(cfg.constraints).AllowsRange(v.DateRange) {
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
					ui.Text(summaryText).Style(
						s.Grow(1),
						s.MinWidth(0),
						s.SingleLine(true),
						s.FontFeatures("tnum"),
						paintutil.MutedCaption(tokens),
					)
				}, func() {
					ui.Box().Style(s.Grow(1), s.MinWidth(0))
				})
				renderActions()
			})
		}, func() {
			ui.Show(hasSummary, func() {
				ui.Text(summaryText).Style(
					s.FontFeatures("tnum"),
					paintutil.MutedCaption(tokens),
				)
			})
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(renderActions)
		})
	})
}
