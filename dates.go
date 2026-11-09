package mila

import (
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// DateFilterMode distinguishes unknown state from an intentionally absent filter.
type DateFilterMode uint8

const (
	// DateUnknown means the caller cannot yet describe the filter.
	DateUnknown DateFilterMode = iota
	// DateUnfiltered means the caller explicitly supplied no date constraint.
	DateUnfiltered
	// DateSelected means Day is an actual selected calendar date.
	DateSelected
)

// DateFilterValue describes a calendar day, not an instant or a query interval.
// Day is meaningful only for DateSelected and must then be nonzero.
type DateFilterValue struct {
	Mode DateFilterMode
	Day  time.Time
}

// DatePickerState is window-local presentation state, separate from adoption.
// Do not share it between targets. The caller supplies browseStart to DateFilter on open.
type DatePickerState struct {
	Open     bool
	Draft    time.Time
	calendar ui.Handle
}

// DateFilterLabels contains caller-localized visible text and the trigger name.
// Selected dates themselves follow the Context's regional date format.
type DateFilterLabels struct {
	Unknown, Unfiltered, Open    string
	Browsing, BrowseHelp         string
	Adopt, Cancel, Clear, NoSeed string
}

// DateFilter composes a native browsing Calendar and shared Popover/buttons.
// It returns a proposed value only on explicit adoption or clear. The caller
// owns the authoritative value and any query. browseStart must be nonzero; it
// supplies a browsing seed for unknown/unfiltered values, never a selection.
// Key before calling. Escape/outside dismiss without adoption. Calendar keeps
// its native same-day Changed semantics; explicit adoption also accepts that day.
func DateFilter(c *ui.Context, s *DatePickerState, value DateFilterValue, browseStart time.Time, labels DateFilterLabels) (DateFilterValue, bool) {
	next, changed := value, false
	seed := browseStart
	if value.Mode == DateSelected && !value.Day.IsZero() {
		seed = value.Day
	}
	ui.Column(c).Gap(8).MinWidth(0).Children(func() {
		label := labels.Unknown
		if value.Mode == DateUnfiltered {
			label = labels.Unfiltered
		}
		if value.Mode == DateSelected && !value.Day.IsZero() {
			label = i18n.FormatDate(c.Region().Locale, value.Day, i18n.DateOptions{Skeleton: "yMd"})
		}
		c.Key("date-open")
		anchor := StyleButton(c, ui.Button(c, label), ButtonStyle{}).Label(labels.Open).Disabled(seed.IsZero())
		anchor.OnClick(func() {
			s.Open = !s.Open
			if s.Open {
				s.calendar.Focus(c)
				s.Draft = seed
			}
		})
		Popover(c, anchor, &s.Open, func() {
			ui.Text(c, labels.Browsing).FontWeight(600)
			ui.Text(c, labels.BrowseHelp).TextColor(c.Theme().TextMuted)
			c.Key("date-calendar")
			if !s.Draft.IsZero() {
				ui.Calendar(c, &s.Draft).Browse().Bind(&s.calendar)
			}
			ActionGroup(c).Children(func() {
				c.Key("date-adopt")
				if StyleButton(c, ui.Button(c, labels.Adopt), ButtonStyle{Variant: Primary}).Disabled(s.Draft.IsZero()).Clicked() {
					next, changed, s.Open = DateFilterValue{Mode: DateSelected, Day: s.Draft}, true, false
				}
				c.Key("date-cancel")
				if StyleButton(c, ui.Button(c, labels.Cancel), ButtonStyle{Variant: Quiet}).Clicked() {
					s.Open = false
				}
			})
		})
		if seed.IsZero() {
			ui.Text(c, labels.NoSeed).TextColor(c.Theme().TextMuted)
		}
		if value.Mode == DateSelected {
			c.Key("date-clear")
			if StyleButton(c, ui.Button(c, labels.Clear), ButtonStyle{Variant: Quiet}).Clicked() {
				next, changed, s.Open = DateFilterValue{Mode: DateUnfiltered}, true, false
			}
		}
	})
	return next, changed
}

// ReportPeriod is caller-provided identity and presentation, with explicit
// neighbor IDs (empty means unavailable). Labels may repeat; IDs must be unique.
// Detail includes actual bounds, zone, boundary convention, status and coverage.
// It is never inferred from the label or the order of this directory.
type ReportPeriod struct{ ID, Label, Detail, PreviousID, NextID string }

// PeriodLabels contains caller-localized picker and adjacent-period action text.
type PeriodLabels struct{ Select, Previous, Next string }

// PeriodSelect emits only explicit local selection intent. query is a persistent
// search draft, independent from selectedID. currentDetail remains visible even
// if the current period is absent from periods. Unresolved neighbors are disabled;
// the caller explains unknown/boundary conditions in currentDetail. It performs
// no collection, time arithmetic, persistence or subscription calculations.
func PeriodSelect(c *ui.Context, query *string, selectedID, currentDetail string, periods []ReportPeriod, labels PeriodLabels) (string, bool) {
	next, chosen := selectedID, false
	ui.Column(c).Gap(SpaceControl).MinWidth(0).Children(func() {
		options := make([]SearchOption, 0, len(periods))
		var current ReportPeriod
		known := make(map[string]bool, len(periods))
		for _, p := range periods {
			caption := p.Label
			if p.Detail != "" {
				caption += " · " + p.Detail
			}
			options = append(options, SearchOption{ID: p.ID, Label: caption})
			known[p.ID] = true
			if p.ID == selectedID {
				current = p
			}
		}
		ui.Text(c, currentDetail).LineHeight(1.55)
		c.Key("period-search")
		_, id, ok := SearchSelect(c, query, selectedID, options, SearchOptions{Label: labels.Select})
		if ok {
			next, chosen = id, true
		}
		ActionGroup(c).Children(func() {
			for _, n := range []struct{ key, label, id string }{{"previous", labels.Previous, current.PreviousID}, {"next", labels.Next, current.NextID}} {
				c.Key(n.key)
				if StyleButton(c, ui.Button(c, n.label), ButtonStyle{}).Disabled(n.id == "" || !known[n.id]).Clicked() {
					next, chosen = n.id, true
				}
			}
		})
	})
	return next, chosen
}
