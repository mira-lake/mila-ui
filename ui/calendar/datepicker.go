package calendar

import (
	"fmt"
	"math"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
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
// An empty ID identifies a preset by its position in Presets. Repeated
// nonempty IDs identify presets by their occurrence order within that ID.
type DateRangePreset struct {
	ID, Label string
	Range     DateRange
}

// DateRangePickerOptions adds shortcuts and an optional two-month view.
// Two months collapse to one in windows narrower than 700 DIP.
type DateRangePickerOptions struct {
	// OnChange runs after Apply or Clear, including same-value adoption.
	OnChange                      func(DateRange)
	Label, Placeholder            string
	Constraints                   DateConstraints
	Today                         time.Time
	WeekStartsOn                  *time.Weekday
	Disabled, ReadOnly, Clearable bool
	// ShowToday navigates to today without adopting a range.
	ShowToday bool
	Presets   []DateRangePreset
	Months    int
}

func dateDisplay(c *ui.Context, d time.Time, mode CalendarMode) string {
	if d.IsZero() {
		return ""
	}
	switch mode {
	case CalendarQuarter:
		return fmt.Sprintf("%d Q%d", d.Year(), (int(d.Month())-1)/3+1)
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
	if s == nil || value == nil {
		return ui.Element{}
	}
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
	if s == nil || value == nil {
		return ui.Element{}
	}
	opts := DatePickerOptions{
		Label: o.Label, Placeholder: o.Placeholder, Constraints: o.Constraints,
		Today: o.Today, WeekStartsOn: o.WeekStartsOn, ShowToday: o.ShowToday,
		Disabled: o.Disabled, ReadOnly: o.ReadOnly, Clearable: o.Clearable,
		Mode: CalendarRange, Confirm: true,
	}
	return dateField(c, s, CalendarValue{DateRange: *value}, opts, o.Presets, o.Months, func(v CalendarValue) {
		*value = DateRange{civil(v.Start), civil(v.End)}
		if o.OnChange != nil {
			o.OnChange(*value)
		}
	})
}

func dateField(c *ui.Context, s *DateFieldState, value CalendarValue, o DatePickerOptions, presets []DateRangePreset, months int, adopt func(CalendarValue)) ui.Element {
	styleTokens := theme.TokensOf(c)
	today := calendarToday(c, o.Today)
	var text string
	if (o.Mode == CalendarWeek || o.Mode == CalendarRange) && !value.Start.IsZero() {
		text = dateDisplay(c, value.Start, CalendarDay) + " – " + dateDisplay(c, value.End, CalendarDay)
	} else {
		text = dateDisplay(c, value.Start, o.Mode)
	}
	isPlaceholder := text == ""
	if isPlaceholder {
		text = o.Placeholder
		if text == "" {
			text = calendarText(c, "Placeholder")
		}
	}
	var anchor ui.Element
	root := ui.Column(c).MinWidth(0).Gap(theme.SpaceMicro)
	mount.Bind(c, root, "date-field", s, (*DateFieldState).dismiss)
	root.Children(func() {
		var caption ui.Element
		if o.Label != "" {
			caption = ui.Text(c, o.Label).FontSize(styleTokens.Typography.Body).FontWeight(500)
		}
		showClear := o.Clearable && !value.Start.IsZero() && !o.Disabled && !root.IsDisabled()
		clearInset := c.Theme().Space(3) + theme.IconDefault + 4
		ui.Row(c).AlignSelf(ui.Start).MinWidth(0).AlignItems(ui.Center).Children(func() {
			c.Key("trigger")
			anchor = button.StyleButton(c, ui.ButtonBase(c), button.Style{Disabled: o.Disabled}).Role(ui.RolePopUpButton).Expanded(false).Label(o.Label).MinWidth(220).MaxWidth(356).Justify(ui.Start)
			anchor.Children(func() {
				ui.Icon(c, icons.Calendar()).Size(theme.IconDefault, theme.IconDefault).Shrink(0).AccessHidden(true)
				displayText := ui.Text(c, text).SingleLine().Ellipsis("…").MinWidth(0).Grow(1)
				if isPlaceholder && !anchor.IsDisabled() {
					displayText.TextColor(styleTokens.Text.Muted)
				}
				if showClear {
					ui.Box(c).Size(24, 1).Shrink(0).AccessHidden(true)
				}
				ui.Icon(c, icons.ChevronDown()).Size(theme.IconDefault, theme.IconDefault).Shrink(0).AccessHidden(true)
			})
			if caption.Valid() {
				anchor.LabelledBy(caption)
			}
			anchor.OnClick(func() {
				if s.Open {
					s.dismiss()
				} else {
					s.Open = true
				}
			})
			if showClear {
				attachInlineClearButton(c, styleTokens.Radius.Small, clearInset, calendarText(c, "Clear"), o.Disabled || o.ReadOnly, func() {
					s.dismiss()
					adopt(CalendarValue{})
				})
			}
		})
		if !s.Open {
			s.dismiss()
			return
		}
		act := overlay.WatchAnchor(c, anchor, &s.Open, s.dismiss)
		if act == nil {
			return
		}
		anchor.Expanded(true)
		if !s.presented {
			s.beginDraft(value, today, o.Mode)
		}
		edit := func() bool { return act() && !o.ReadOnly }
		anchorRect := anchor.Bounds()
		_ = overlay.WatchAnchorLayout(c, root, anchor, &anchorRect)
		ui.PopoverBase(c.Key(datePopupKey(root, "calendar-popup-", anchor.ID(), s)), anchor, &s.Open, func(panel ui.Element) {
			w, h := c.Size()
			edge := min(float32(12), max(0, min(w, h)/4))
			const gap = float32(6)
			width := calendarMonthWidth + 2*theme.SpaceGroup + 8
			if months == 2 && w >= 700 && !s.calendar.zoom && o.Mode < CalendarMonth {
				width = 2*calendarMonthWidth + theme.SpaceSection + 2*theme.SpaceGroup + 8
			}
			panelW := min(width, max(0, w-2*edge))
			wideFooter := o.Confirm && panelW >= 420
			padH := min(theme.SpaceGroup, max(0, (panelW-2-32)/2))
			innerW := max(1, panelW-2-2*padH)
			presetsH := float32(0)
			if len(presets) > 0 {
				if s.presetsHeight > 0 {
					presetsH = s.presetsHeight
				} else {
					presetsH = estimateDatePresetsHeight(presets, innerW)
				}
			}
			naturalH := datePopoverNaturalHeight(o, presetsH, wideFooter, s.calendar.zoom)
			openAbove, room := chooseDatePopoverPlacement(h, anchorRect, edge, gap, naturalH)
			padV := min(theme.SpaceControl, max(0, (room-2-32)/2))
			tok := theme.TokensOf(c)
			tok.ApplyFloating(panel).Column().MinWidth(0).AttachEdgeMargin(edge).
				Width(panelW).MaxHeight(room).Padding(padV, padH).Gap(theme.SpaceTight).Label(o.Label)
			if openAbove {
				panel.AttachTo(anchor, ui.AnchorTopStart, ui.AnchorBottomStart).Margin(0, 0, gap, 0)
			} else {
				panel.AttachTo(anchor, ui.AnchorBottomStart, ui.AnchorTopStart).Margin(gap, 0, 0, 0)
			}
			stickyBg := tok.Surface.Overlay
			stickyBg.A = 255
			services := c.Services()
			if len(presets) > 0 {
				avail := max(0, room-2-2*padV-datePopoverFooterHeight(o, wideFooter))
				presetsCap := min(datePresetsMaxHeight, max(theme.ControlHeightSmall, avail/3))
				presetsCap = min(presetsCap, max(0, avail-theme.SpaceTight))
				presetsScroll := ui.Scroll(c.Key("presets-scroll")).FillWidth().MinWidth(0).MinHeight(0).MaxHeight(presetsCap).Shrink(0).Clip()
				if presetsH > presetsCap {
					presetsScroll.KeepScrollbars(true)
				}
				presetsScroll.Children(func() {
					presetsRow := ui.Row(c.Key("presets")).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceMicro)
					presetsRow.DrawOver(func(_ *ui.Painter, r ui.Rect) {
						if r.H > 0 && math.Abs(float64(r.H-s.presetsHeight)) > 0.5 {
							s.presetsHeight = r.H
							nextNaturalH := datePopoverNaturalHeight(o, r.H, wideFooter, s.calendar.zoom)
							nextAbove, nextRoom := chooseDatePopoverPlacement(h, anchorRect, edge, gap, nextNaturalH)
							if nextAbove != openAbove || nextRoom != room {
								services.Invalidate()
							}
						}
					})
					presetsRow.Children(func() {
						seen := make(presetOccurrences, len(presets))
						for i, p := range presets {
							c.Key(seen.key(p.ID, i))
							button.Button(c, p.Label, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small, Disabled: o.ReadOnly || !o.Constraints.AllowsRange(p.Range)}}).OnClick(func() {
								if edit() {
									s.draft = CalendarValue{DateRange: p.Range}
								}
							})
						}
					})
				})
			} else {
				s.presetsHeight = 0
			}
			ui.Scroll(c.Key("calendar-scroll")).FillWidth().MinHeight(0).MinWidth(0).Shrink(1).Clip().KeepScrollbars(true).Children(func() {
				c.Key("calendar")
				calendarView(c, &s.calendar, Options{Label: o.Label, Value: s.draft, Mode: o.Mode, Constraints: o.Constraints, Today: today, WeekStartsOn: o.WeekStartsOn, Months: months, ReadOnly: o.ReadOnly, ShowToday: o.ShowToday,
					OnChange: func(v CalendarValue) {
						if !edit() {
							return
						}
						if o.Confirm {
							s.draft = v
						} else {
							s.dismiss()
							adopt(v)
						}
					},
				}, stickyBg)
			})
			if o.Confirm {
				ui.Column(c.Key("footer")).FillWidth().Shrink(0).Gap(theme.SpaceTight).Children(func() {
					divider.Divider(c, divider.Options{Hairline: true, Decorative: true})
					summary := ""
					if o.Mode == CalendarRange && !s.draft.Start.IsZero() {
						summary = dateDisplay(c, s.draft.Start, CalendarDay) + " – " + calendarText(c, "End")
						if !s.draft.End.IsZero() {
							summary = dateDisplay(c, s.draft.Start, CalendarDay) + " – " + dateDisplay(c, s.draft.End, CalendarDay)
						}
					}
					actions := func() {
						button.ActionGroup(c).Justify(ui.End).Children(func() {
							c.Key("cancel")
							button.Button(c, calendarText(c, "Cancel"), button.Options{Style: button.Style{Variant: button.Quiet}}).OnClick(s.dismiss)
							c.Key("apply")
							button.Button(c, calendarText(c, "Apply"), button.Options{Style: button.Style{Variant: button.Primary, Disabled: o.ReadOnly || !o.Constraints.AllowsRange(s.draft.DateRange)}}).OnClick(func() {
								if edit() {
									v := s.draft
									s.dismiss()
									adopt(v)
								}
							})
						})
					}
					if wideFooter {
						ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(theme.SpaceControl).Children(func() {
							if summary != "" {
								ui.Text(c, summary).Grow(1).MinWidth(0).SingleLine().FontSize(styleTokens.Typography.Caption).FontFeatures("tnum").TextColor(tok.Text.Muted)
							} else {
								ui.Box(c).Grow(1).MinWidth(0)
							}
							actions()
						})
					} else {
						if summary != "" {
							ui.Text(c, summary).FontSize(styleTokens.Typography.Caption).FontFeatures("tnum").TextColor(tok.Text.Muted)
						}
						ui.Row(c).FillWidth().Justify(ui.End).Children(actions)
					}
				})
			}
		})
		if !s.Open {
			s.dismiss()
		}
	})
	return anchor
}

func attachInlineClearButton(c *ui.Context, radius, clearInset float32, label string, disabled bool, onClick func()) {
	c.Key("clear")
	clearBtn := button.StyleButton(c, ui.ButtonBase(c), button.Style{
		Variant:  button.Quiet,
		Size:     button.Small,
		IconOnly: true,
		Disabled: disabled,
	}).Size(22, 22).Radius(radius).Label(label).Tooltip(label).
		Attach(ui.AnchorEnd, ui.AnchorEnd).
		End(clearInset)
	clearBtn.Children(func() {
		ui.Icon(c, icons.X()).Size(theme.IconSmall, theme.IconSmall).AccessHidden(true)
	})
	clearBtn.OnClick(onClick)
}

const datePresetsMaxHeight float32 = 120

func datePopoverFooterHeight(o DatePickerOptions, wideFooter bool) float32 {
	if !o.Confirm {
		return 0
	}
	h := theme.SpaceTight + 1 + theme.SpaceTight + theme.ControlHeightMedium
	if o.Mode == CalendarRange && !wideFooter {
		h += 20 + theme.SpaceTight
	}
	return h
}

func estimateDatePresetsHeight(presets []DateRangePreset, innerW float32) float32 {
	if len(presets) == 0 {
		return 0
	}
	rows := 1
	rowW := float32(0)
	for _, p := range presets {
		itemW := max(float32(36), 16+float32(utf8.RuneCountInString(p.Label))*7.5)
		if rowW > 0 && rowW+theme.SpaceMicro+itemW > innerW {
			rows++
			rowW = itemW
		} else if rowW > 0 {
			rowW += theme.SpaceMicro + itemW
		} else {
			rowW = itemW
		}
	}
	return float32(rows)*theme.ControlHeightSmall + float32(rows-1)*theme.SpaceMicro
}

func datePopoverNaturalHeight(o DatePickerOptions, presetsH float32, wideFooter, zoom bool) float32 {
	h := float32(2 + 2*theme.SpaceControl)
	if presetsH > 0 {
		h += min(presetsH, datePresetsMaxHeight) + theme.SpaceTight
	}
	h += calendarContentHeight(o.Mode, zoom)
	h += datePopoverFooterHeight(o, wideFooter)
	return h
}

func chooseDatePopoverPlacement(vh float32, anchor ui.Rect, edge, gap, naturalH float32) (openAbove bool, room float32) {
	fallback := max(0, vh-2*edge)
	if anchor.W <= 0 && anchor.H <= 0 {
		return false, fallback
	}
	above, below := overlay.VerticalRoom(vh, anchor, edge, gap)
	if below >= naturalH || below >= above {
		return false, min(fallback, below)
	}
	return true, min(fallback, above)
}
