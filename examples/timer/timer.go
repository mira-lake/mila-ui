// Package timerexamples contains canonical, compilable Mila UI timer usage examples.
package timerexamples

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

// Timer01 demonstrates a basic decimal duration readout.
//
//mila:example Timer-01
func Timer01() {
	ui.Row().Style(style.Gap(theme.SpaceMicro), style.Align(style.Center)).Children(func() {
		timer.Timer(func() time.Duration { return 12800 * time.Millisecond }, timer.Options{
			Label:   prop.Str("Elapsed time"),
			Format:  timer.Decimal,
			Variant: timer.Soft,
			Size:    timer.Medium,
			Status:  func() timer.Status { return timer.Idle },
		})
		ui.Text("s").Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
	})
}

// Timer02 demonstrates soft, outline, and plain timer surface variants.
//
//mila:example Timer-02
func Timer02() {
	ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl), style.Align(style.Center)).Children(func() {
		for _, variant := range []timer.Variant{timer.Soft, timer.Outline, timer.Plain} {
			ui.Row().Key(variant).Style(style.Gap(theme.SpaceMicro), style.Align(style.Center)).Children(func() {
				timer.Timer(func() time.Duration { return 12800 * time.Millisecond }, timer.Options{
					Label:   prop.Str("Elapsed time"),
					Format:  timer.Decimal,
					Variant: variant,
					Size:    timer.Medium,
					Status:  func() timer.Status { return timer.Idle },
				})
				ui.Text("s").Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
			})
		}
	})
}

// Timer03 demonstrates small, medium, and large timer sizes.
//
//mila:example Timer-03
func Timer03() {
	ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl), style.Align(style.Center)).Children(func() {
		for _, size := range []timer.Size{timer.Small, timer.Medium, timer.Large} {
			ui.Row().Key(size).Style(style.Gap(theme.SpaceMicro), style.Align(style.Center)).Children(func() {
				timer.Timer(func() time.Duration { return 12800 * time.Millisecond }, timer.Options{
					Label:   prop.Str("Elapsed time"),
					Format:  timer.Decimal,
					Variant: timer.Soft,
					Size:    size,
					Status:  func() timer.Status { return timer.Idle },
				})
				ui.Text("s").Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
			})
		}
	})
}

// Timer04 demonstrates clock, decimal, hours, and compact duration formats.
//
//mila:example Timer-04
func Timer04() {
	ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl), style.Align(style.Center)).Children(func() {
		for _, format := range []timer.Format{timer.Clock, timer.Decimal, timer.Hours, timer.Compact} {
			ui.Row().Key(format).Style(style.Gap(theme.SpaceMicro), style.Align(style.Center)).Children(func() {
				timer.Timer(func() time.Duration { return 3723 * time.Second }, timer.Options{
					Label:   prop.Str("Elapsed time"),
					Format:  format,
					Variant: timer.Soft,
					Size:    timer.Medium,
					Status:  func() timer.Status { return timer.Idle },
				})
				if format == timer.Decimal {
					ui.Text("s").Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
				}
			})
		}
	})
}

// Timer05 demonstrates all seven semantic timer states with captions.
//
//mila:example Timer-05
func Timer05() {
	ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl), style.Align(style.Center)).Children(func() {
		for _, sample := range []struct {
			key      string
			duration time.Duration
			status   timer.Status
			caption  string
		}{
			{"idle", 12800 * time.Millisecond, timer.Idle, "Ready"},
			{"running", 12800 * time.Millisecond, timer.Running, "Running"},
			{"paused", 12800 * time.Millisecond, timer.Paused, "Paused"},
			{"ending", 4 * time.Second, timer.Ending, "Ending"},
			{"finished", 0, timer.Finished, "Finished"},
			{"overdue", 12800 * time.Millisecond, timer.Overdue, "Overdue"},
			{"unknown", 12800 * time.Millisecond, timer.Unknown, "Unavailable"},
		} {
			dur, st := sample.duration, sample.status
			ui.Row().Key(sample.key).Style(style.Gap(theme.SpaceMicro), style.Align(style.Center)).Children(func() {
				timer.Timer(func() time.Duration { return dur }, timer.Options{
					Label:   prop.Str("Elapsed time"),
					Format:  timer.Decimal,
					Variant: timer.Soft,
					Size:    timer.Medium,
					Status:  func() timer.Status { return st },
					Caption: prop.Str(sample.caption),
				})
				if st < timer.Unknown {
					ui.Text("s").Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
				}
			})
		}
	})
}
