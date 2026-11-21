package calendar

import (
	"fmt"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"time"
)

// DatePickerOptions describes a date field. Zero time means no selection.
// Day, Week, Month, Quarter and Year are supported units. Confirm keeps picks
// local until Apply. ReadOnly allows inspection but blocks changes and clear.
type DatePickerOptions struct {
	// OnChange runs after a valid pick, Apply or Clear, including same-value adoption.
	OnChange                               func(time.Time)
	Label, Placeholder                     string
	Mode                                   CalendarMode
	Constraints                            DateConstraints
	Today                                  time.Time
	WeekStartsOn                           *time.Weekday
	Disabled, ReadOnly, Clearable, Confirm bool

	// ShowToday adds a current-day/unit pick. Confirm keeps it in the draft;
	// otherwise it adopts and closes. DateRangePicker uses navigation only.
	ShowToday bool
}

// DateRangePreset is a caller-labelled, inclusive range. The host computes
// relative dates using its own timezone and clock when refreshing its data.
type DateRangePreset struct {
	ID, Label string
	Range     DateRange
}

// DateRangePickerOptions adds shortcuts and an optional two-month view.
// Two months collapse to one in windows narrower than 700 DIP.
type DateRangePickerOptions struct {
	// OnChange is the range adoption callback, not the embedded single-date callback.
	OnChange func(DateRange)
	DatePickerOptions
	Presets []DateRangePreset
	Months  int
}

func dateDisplay(c *ui.Context, d time.Time, mode CalendarMode) string {
	if d.IsZero() {
		return ""
	}
	switch mode {
	case CalendarQuarter:
		return fmt.Sprintf("%d Q%d", d.Year(), (int(d.Month())-1)/3+1)
	case CalendarWeek:
		r := dateUnit(d, CalendarWeek, calendarFirst(c, nil))
		return dateDisplay(c, r.Start, CalendarDay) + " – " + dateDisplay(c, r.End, CalendarDay)
	case CalendarMonth:
		return i18n.FormatDate(c.Locale(), d, i18n.DateOptions{Skeleton: "yMMMM"})
	case CalendarYear:
		return i18n.FormatDate(c.Locale(), d, i18n.DateOptions{Skeleton: "y"})
	default:
		return i18n.FormatDate(c.Locale(), d, i18n.DateOptions{Skeleton: "yMd"})
	}
}

// DatePicker binds the caller's date only on a valid pick or explicit Apply or
// Clear. Navigation never changes value. Returned Element is the native trigger.
// Selecting a unit returns its first civil day; no time-of-day is retained.
func DatePicker(c *ui.Context, s *DateFieldState, value *time.Time, o DatePickerOptions) ui.Element {
	if o.Mode == CalendarMultiple || o.Mode == CalendarRange {
		o.Mode = CalendarDay
	}
	v := CalendarValue{DateRange: dateUnit(*value, o.Mode, calendarFirst(c, o.WeekStartsOn))}
	if value.IsZero() {
		v = CalendarValue{}
	}
	return dateField(c, s, v, o, nil, 1, func(v CalendarValue) {
		*value = v.Start
		if o.OnChange != nil {
			o.OnChange(*value)
		}
	})
}

// DateRangePicker binds inclusive endpoints only on Apply or explicit Clear.
// Missing/reversed/blocked/overlong candidates cannot be applied. Picking an
// earlier endpoint orders the two selected days; a third pick starts a new range.
func DateRangePicker(c *ui.Context, s *DateFieldState, value *DateRange, o DateRangePickerOptions) ui.Element {
	opts := o.DatePickerOptions
	opts.Mode = CalendarRange
	opts.Confirm = true
	return dateField(c, s, CalendarValue{DateRange: *value}, opts, o.Presets, o.Months, func(v CalendarValue) {
		*value = DateRange{civil(v.Start), civil(v.End)}
		if o.OnChange != nil {
			o.OnChange(*value)
		}
	})
}

func dateField(c *ui.Context, s *DateFieldState, value CalendarValue, o DatePickerOptions, presets []DateRangePreset, months int, adopt func(CalendarValue)) ui.Element {
	today := calendarToday(c, o.Today)
	if o.Disabled {
		s.Open = false
	}
	text := dateDisplay(c, value.Start, o.Mode)
	if o.Mode == CalendarWeek && !value.Start.IsZero() {
		r := dateUnit(value.Start, o.Mode, calendarFirst(c, o.WeekStartsOn))
		text = dateDisplay(c, r.Start, CalendarDay) + " – " + dateDisplay(c, r.End, CalendarDay)
	}
	if o.Mode == CalendarRange && !value.Start.IsZero() {
		text = dateDisplay(c, value.Start, CalendarDay) + " – " + dateDisplay(c, value.End, CalendarDay)
	}
	if text == "" {
		text = o.Placeholder
		if text == "" {
			text = calendarText(c, "Placeholder")
		}
	}
	var anchor ui.Element
	ui.Column(c).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
		var caption ui.Element
		if o.Label != "" {
			caption = ui.Text(c, o.Label).FontSize(theme.FontBody).FontWeight(500)
		}
		ui.Row(c).Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(func() {
			c.Key("trigger")
			anchor = button.StyleButton(c, ui.ButtonBase(c), button.ButtonStyle{Disabled: o.Disabled}).Role(ui.RolePopUpButton).Expanded(s.Open).Label(o.Label).MinWidth(220).MaxWidth(330).Justify(ui.Start)
			anchor.Children(func() {
				ui.Icon(c, icons.Calendar()).Size(theme.IconDefault, theme.IconDefault).Shrink(0).AccessHidden(true)
				ui.Text(c, text).SingleLine().Grow(1)
				ui.Icon(c, icons.ChevronDown()).Size(theme.IconDefault, theme.IconDefault).Shrink(0).AccessHidden(true)
			})
			if caption.Valid() {
				anchor.LabelledBy(caption)
			}
			anchor.OnClick(func() {
				if !s.Open {
					s.draft = value
					// Reset the visible date and draft while reusing the window's
					// bound focus slots across popup lifetimes.
					s.calendar.month = time.Time{}
					s.calendar.sync(value, today, o.Mode)
					s.calendar.unitFocus = false
					s.calendar.focus = true
				}
				s.Open = !s.Open
			})
			if o.Clearable && !value.Start.IsZero() {
				c.Key("clear")
				button.Button(c, calendarText(c, "Clear"), button.ButtonOptions{Icon: icons.X(), Style: button.ButtonStyle{Variant: button.Quiet, IconOnly: true, Disabled: o.Disabled || o.ReadOnly}}).Tooltip(calendarText(c, "Clear")).OnClick(func() { s.Open = false; adopt(CalendarValue{}) })
			}
		})
		if !s.Open {
			return
		}
		ui.PopoverBase(c.Key(overlay.AnchorKey(anchor.ID())), anchor, &s.Open, func(panel ui.Element) {
			width := float32(320)
			w, h := c.Size()
			if months == 2 && w >= 700 && !s.calendar.zoom {
				width = 624
			}
			surface.StylePopover(c, panel).Width(min(width, w-24)).Label(o.Label)
			r := anchor.Bounds()
			room := max(r.Y, h-r.Y-r.H) - 62
			if o.Confirm {
				// Bound the whole composition so draft updates cannot push its
				// fixed actions beyond the attached popup's visible height.
				panel.MaxHeight(max(80, room))
			}
			ui.Scroll(c).MaxHeight(max(80, room)).MinHeight(0).MinWidth(0).Shrink(1).Clip().Gap(theme.SpaceControl).Children(func() {
				if len(presets) > 0 {
					ui.Row(c).Wrap().Gap(theme.SpaceMicro).Children(func() {
						for _, p := range presets {
							c.Key(p.ID)
							button.Button(c, p.Label, button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: o.ReadOnly || !o.Constraints.AllowsRange(p.Range)}}).OnClick(func() { s.draft = CalendarValue{DateRange: p.Range} })
						}
					})
				}
				c.Key("calendar")
				Calendar(c, &s.calendar, CalendarOptions{Label: o.Label, Value: s.draft, Mode: o.Mode, Constraints: o.Constraints, Today: today, WeekStartsOn: o.WeekStartsOn, Months: months, ReadOnly: o.ReadOnly, ShowToday: o.ShowToday,
					OnChange: func(v CalendarValue) {
						s.draft = v
						if !o.Confirm {
							adopt(v)
							s.Open = false
						}
					},
				})
			})
			if o.Confirm {
				ui.Column(c.Key("footer")).FillWidth().Shrink(0).Gap(theme.SpaceControl).Children(func() {
					ui.Box(c).FillWidth().Height(1).Shrink(0).Background(c.Theme().Border)
					if o.Mode == CalendarRange && !s.draft.Start.IsZero() {
						summary := dateDisplay(c, s.draft.Start, CalendarDay) + " – " + calendarText(c, "End")
						if !s.draft.End.IsZero() {
							summary = dateDisplay(c, s.draft.Start, CalendarDay) + " – " + dateDisplay(c, s.draft.End, CalendarDay)
						}
						ui.Text(c, summary).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
					}
					button.ActionGroup(c).FillWidth().Justify(ui.End).Children(func() {
						c.Key("cancel")
						button.Button(c, calendarText(c, "Cancel"), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet}}).OnClick(func() { s.Open = false })
						c.Key("apply")
						button.Button(c, calendarText(c, "Apply"), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Primary, Disabled: o.ReadOnly || !o.Constraints.AllowsRange(s.draft.DateRange)}}).OnClick(func() { adopt(s.draft); s.Open = false })
					})
				})
			}
		})
	})
	return anchor
}
