// Package readoutsexamples contains canonical, compilable Mila UI inline readout usage examples
// for diff change statistics and relative event timestamps.
package readoutsexamples

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

// DiffStats01 demonstrates exact numeric addition and deletion counts.
//
//mila:example DiffStats-01
func DiffStats01() {
	diffviewer.DiffStats(diffviewer.DiffCounts{
		Added:   1280,
		Deleted: 340,
		Status:  diffviewer.StatsComplete,
	}, diffviewer.DiffStatsOptions{
		Variant: diffviewer.StatsNumbers,
	})
}

// DiffStats02 demonstrates the five-cell proportional bar overview with exact detail disclosure.
//
//mila:example DiffStats-02
func DiffStats02() {
	diffviewer.DiffStats(diffviewer.DiffCounts{
		Added:   1280,
		Deleted: 340,
		Status:  diffviewer.StatsComplete,
	}, diffviewer.DiffStatsOptions{
		Variant: diffviewer.StatsBar,
	})
}

// DiffStats03 demonstrates compact abbreviated change counts with exact detail disclosure.
//
//mila:example DiffStats-03
func DiffStats03() {
	diffviewer.DiffStats(diffviewer.DiffCounts{
		Added:   1280,
		Deleted: 340,
		Status:  diffviewer.StatsComplete,
	}, diffviewer.DiffStatsOptions{
		Variant: diffviewer.StatsCompact,
	})
}

// RelativeTime01 demonstrates a relative event timestamp bound to a host-controlled clock signal.
//
//mila:example RelativeTime-01
func RelativeTime01(event time.Time, now *ui.Signal[time.Time]) {
	// Keep the original event timestamp and update now (*ui.Signal[time.Time]) only while visible.
	timer.RelativeTime(
		func() time.Time { return event },
		now.Get,
		timer.RelativeTimeOptions{},
	)
}

// RelativeTime02 demonstrates comparing relative timestamps immediately before, at, and after a boundary.
//
//mila:example RelativeTime-02
func RelativeTime02(event time.Time, now *ui.Signal[time.Time]) {
	// Keep the original boundary event and update now (*ui.Signal[time.Time]) only while visible.
	ui.Row().Style(style.Gap(theme.SpaceControl)).Children(func() {
		for _, delta := range []time.Duration{time.Second, 0, -time.Second} {
			timer.RelativeTime(
				func() time.Time { return event.Add(delta) },
				now.Get,
				timer.RelativeTimeOptions{},
			).Key(delta)
		}
	})
}
