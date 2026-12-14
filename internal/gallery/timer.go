package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

var timerIDs = []string{"timer-basic", "timer-appearance", "timer-sizes", "timer-formats", "timer-states", "timer-countdown", "timer-controls"}

func timerIndex(id string) int              { return slices.Index(timerIDs, id) }
func timerCopy(language, key string) string { return galleryText(language, "timer"+key) }

type timerCodeKey struct {
	Index    int
	Language string
	Total    time.Duration
	Disabled bool
}
type timerDemo struct {
	Disabled *ui.Signal[bool]
	Total    *ui.Signal[time.Duration]
	clock    *ui.Signal[*timerClock]
	code     exampleCodeCache
}
type timerFamily struct{ Forms, Modules, Previews [7]timerDemo }

// The clock belongs to the demo. Its display and pending wakeup belong to a mount.
type timerClock struct {
	Elapsed time.Duration
	Started time.Time
	Phase   timer.Status
}

func (d *timerDemo) ensure() {
	if d.clock == nil {
		d.clock = ui.NewSignalFunc(&timerClock{}, func(a, b *timerClock) bool { return *a == *b })
		d.Total = ui.NewSignal(15 * time.Second)
		d.Disabled = ui.NewSignal(false)
	}
}

func (clock timerClock) elapsed(now time.Time) time.Duration {
	if clock.Phase == timer.Running {
		return clock.Elapsed + max(0, now.Sub(clock.Started))
	}
	return clock.Elapsed
}

type timerReading struct {
	Duration time.Duration
	Status   timer.Status
}

func (clock timerClock) reading(now time.Time, countdown bool, total time.Duration) timerReading {
	elapsed := clock.elapsed(now)
	if !countdown {
		return timerReading{elapsed, clock.Phase}
	}
	if elapsed >= total {
		return timerReading{0, timer.Finished}
	}
	remaining := total - elapsed
	if clock.Phase == timer.Running && remaining <= 5*time.Second {
		return timerReading{remaining, timer.Ending}
	}
	return timerReading{remaining, clock.Phase}
}

type timerSample struct {
	duration time.Duration
	format   timer.Format
	variant  timer.Variant
	size     timer.Size
	status   timer.Status
	label    string
	caption  string
}

func (s timerSample) options() timer.Options {
	st := s.status
	return timer.Options{
		Format:  s.format,
		Variant: s.variant,
		Size:    s.size,
		Label:   prop.Str(s.label),
		Caption: prop.Str(s.caption),
		Status:  func() timer.Status { return st },
	}
}

func timerSamples(index int, language string) []timerSample {
	base := timerSample{duration: 12800 * time.Millisecond, format: timer.Decimal, label: timerCopy(language, "Label")}
	switch index {
	case 1:
		a, b, c := base, base, base
		a.variant, b.variant, c.variant = timer.Soft, timer.Outline, timer.Plain
		return []timerSample{a, b, c}
	case 2:
		a, b, c := base, base, base
		a.size, b.size, c.size = timer.Small, timer.Medium, timer.Large
		return []timerSample{a, b, c}
	case 3:
		a, b, c := base, base, base
		a.duration, b.duration, c.duration = 3723*time.Second, 3723*time.Second, 3723*time.Second
		a.format, b.format, c.format = timer.Clock, timer.Decimal, timer.Hours
		return []timerSample{a, b, c}
	case 4:
		out := make([]timerSample, len(timerStates))
		for i, sample := range timerStates {
			out[i] = base
			out[i].status = sample.status
			out[i].caption = timerCopy(language, sample.captionKey)
			switch sample.status {
			case timer.Ending:
				out[i].duration = 4 * time.Second
			case timer.Finished:
				out[i].duration = 0
			}
		}
		return out
	default:
		return []timerSample{base}
	}
}

var timerStates = [...]struct {
	status     timer.Status
	captionKey string
}{
	{timer.Idle, "State0"},
	{timer.Running, "State1"},
	{timer.Paused, "State2"},
	{timer.Ending, "State3"},
	{timer.Finished, "State4"},
	{timer.Overdue, "State5"},
	{timer.Unknown, "State6"},
}

func renderTimer(index int, d *timerDemo, compact, visible bool) {
	c := ui.Current()
	d.ensure()
	if index < 5 {
		samples := timerSamples(index, c.Locale())
		if compact && index == 4 {
			samples = samples[1:4]
		}
		ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl), style.Align(style.Center)).Children(func() {
			for _, s := range samples {
				dur := s.duration
				timer.Timer(func() time.Duration { return dur }, s.options()).Disabled(d.Disabled.Get)
			}
		})
		return
	}

	countdown := index == 5
	reading := ui.NewSignalFunc(new(d.clock.Peek().reading(c.Now(), countdown, d.Total.Peek())), func(a, b *timerReading) bool { return *a == *b })
	o := timer.Options{
		Label:   prop.Str(timerCopy(c.Locale(), "Label")),
		Variant: timer.Outline,
		Status:  func() timer.Status { return reading.Get().Status },
	}
	if countdown {
		o.Countdown = true
		o.Caption = prop.Str(timerCopy(c.Locale(), "Remaining"))
	} else {
		o.Format = timer.Decimal
	}
	controls := timer.Controls(func() time.Duration { return reading.Get().Duration }, o, timer.ControlOptions{
		OnStart: func() {
			now := c.Now()
			clock := *d.clock.Peek()
			if countdown && clock.elapsed(now) >= d.Total.Peek() {
				clock.Elapsed = 0
			}
			clock.Started, clock.Phase = now, timer.Running
			d.clock.Set(new(clock))
		},
		OnPause: func() {
			d.clock.Set(&timerClock{Elapsed: d.clock.Peek().elapsed(c.Now()), Phase: timer.Paused})
		},
		OnReset: func() { d.clock.Set(&timerClock{}) },
	}).Disabled(d.Disabled.Get)

	inView, hidden, active := controls.InView(ui.InViewOptions{}), c.WindowHidden(), c.WindowActive()
	type schedule struct {
		clock  timerClock
		total  time.Duration
		active bool
	}
	readers.WatchSnapshot(func() schedule {
		return schedule{*d.clock.Get(), d.Total.Get(), visible && active.Get() && !hidden.Get() && inView.Get()}
	}, func(current, _ schedule) {
		var cancel, refresh func()
		refresh = func() {
			r := current.clock.reading(c.Now(), countdown, current.total)
			reading.Set(new(r))
			if !current.active || current.clock.Phase != timer.Running || r.Status == timer.Finished {
				return
			}
			delay := 50 * time.Millisecond
			if countdown {
				// Wake at the next displayed second, including the deadline.
				delay = (r.Duration-1)%time.Second + 1
			}
			cancel = c.After(delay, refresh)
		}
		refresh()
		ui.OnCleanup(func() {
			if cancel != nil {
				cancel()
			}
		})
	})
}

func timerSampleSource(s timerSample, disabled bool) string {
	return fmt.Sprintf("timer.Timer(func() time.Duration { return %d * time.Millisecond }, timer.Options{\n    Label: prop.Str(%q),\n    Format: timer.%s, Variant: timer.%s, Size: timer.%s,\n    Status: func() timer.Status { return timer.%s }, Caption: prop.Str(%q),\n}).Disabled(%t)",
		s.duration/time.Millisecond, s.label,
		[...]string{"Clock", "Decimal", "Hours"}[s.format], [...]string{"Soft", "Outline", "Plain"}[s.variant], [...]string{"Medium", "Small", "Large"}[s.size],
		[...]string{"Idle", "Running", "Paused", "Ending", "Finished", "Overdue", "Unknown"}[s.status], s.caption, disabled)
}
func (d *timerDemo) source(index int, language string) string {
	d.ensure()
	key := timerCodeKey{index, language, d.Total.Get(), d.Disabled.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		if index >= 5 {
			return timerControlSource(index, language, key.Total, key.Disabled)
		}
		var b strings.Builder
		b.WriteString("ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl), style.Align(style.Center)).Children(func() {\n")
		for _, s := range timerSamples(index, language) {
			fmt.Fprintf(&b, "    %s\n", strings.ReplaceAll(timerSampleSource(s, key.Disabled), "\n", "\n    "))
		}
		b.WriteString("})")
		return b.String()
	})
}
func (s *State) timerSections(index int) documentDetail {
	d := &s.Timers.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Timers.Modules[index]
	}
	d.ensure()
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: timerCopy(s.locale, fmt.Sprintf("Title%d", index)),
			Preview: func(_ float32) {
				renderTimer(index, d, false, true)
			},
			Settings: func() {
				c := ui.Current()
				ui.Column().Style(style.Gap(theme.SpaceControl)).Children(func() {
					checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return timerCopy(c.Locale(), "Disabled") }})
					if index == 5 {
						ui.Row().Style(style.Gap(theme.SpaceInline)).Children(func() {
							for _, seconds := range []int{15, 60} {
								button.Button(fmt.Sprintf("%d s", seconds), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() {
									d.Total.Set(time.Duration(seconds) * time.Second)
									d.clock.Set(&timerClock{})
								})
							}
						})
					}
				})
			},
		}},
		BuildCode: func() string { return d.source(index, s.locale) },
	}
}
func timerCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 395 + index, ID: timerIDs[index], Name: timerCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: timerCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: timerCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "基础控件", NavigationModule: "计时器", Category: "数据展示", Topic: "timer", Guide: "timer", sourceFile: "timer.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.timerSections(index), size.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.timerSections(index) }}
}

func timerControlSource(index int, language string, total time.Duration, disabled bool) string {
	setup := "Format: timer.Decimal,"
	totalDecl, restart := "", ""
	adjust := "duration, phase := elapsed, clock.Phase"
	delay := "50*time.Millisecond"
	if index == 5 {
		setup = fmt.Sprintf("Countdown: true, Caption: prop.Str(%q),", timerCopy(language, "Remaining"))
		totalDecl = fmt.Sprintf("total := %d*time.Second\n    ", total/time.Second)
		restart = "if clock.elapsed(now) >= total { clock.Elapsed = 0 }\n            "
		adjust = `duration, phase := max(0, total-elapsed), clock.Phase
            if duration == 0 {
                phase = timer.Finished
            } else if phase == timer.Running && duration <= 5*time.Second {
                phase = timer.Ending
            }`
		delay = "(duration-1)%time.Second + 1"
	}
	return fmt.Sprintf(`// Retain one TimerExample per instance/window.
// Imports: time, MyGo ui, and Mila ui/prop, ui/timer.
type TimerExample struct { clock *ui.Signal[timerClock] }

type timerClock struct {
    Elapsed time.Duration
    Started time.Time
    Phase timer.Status
}

func (clock timerClock) elapsed(now time.Time) time.Duration {
    if clock.Phase == timer.Running {
        return clock.Elapsed + max(0, now.Sub(clock.Started))
    }
    return clock.Elapsed
}

func (m *TimerExample) View() {
    c := ui.Current()
    if m.clock == nil { m.clock = ui.NewSignal(timerClock{}) }
    %svalue := ui.NewSignal(time.Duration(0))
    status := ui.NewSignal(timer.Idle)
    controls := timer.Controls(value.Get, timer.Options{
        Label: prop.Str(%q), Variant: timer.Outline,
        Status: status.Get,
        %s
    }, timer.ControlOptions{
        OnStart: func() {
            now := c.Now()
            clock := m.clock.Peek()
            %sclock.Started, clock.Phase = now, timer.Running
            m.clock.Set(clock)
        },
        OnPause: func() {
            m.clock.Set(timerClock{Elapsed: m.clock.Peek().elapsed(c.Now()), Phase: timer.Paused})
        },
        OnReset: func() { m.clock.Set(timerClock{}) },
    }).Disabled(%t)
    inView, hidden, active := controls.InView(ui.InViewOptions{}), c.WindowHidden(), c.WindowActive()
    type schedule struct { clock timerClock; visible bool }
    ui.Watch(func() schedule {
        return schedule{m.clock.Get(), active.Get() && !hidden.Get() && inView.Get()}
    }, func(current, _ schedule) {
        var cancel, refresh func()
        refresh = func() {
            clock := current.clock
            elapsed := clock.elapsed(c.Now())
            %s
            value.Set(duration)
            status.Set(phase)
            if current.visible && clock.Phase == timer.Running && phase != timer.Finished {
                cancel = c.After(%s, refresh)
            }
        }
        refresh()
        ui.OnCleanup(func() { if cancel != nil { cancel() } })
    })
}`, totalDecl, timerCopy(language, "Label"), setup, restart, disabled, adjust, delay)
}
