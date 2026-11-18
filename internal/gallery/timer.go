package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

var timerIDs = []string{"timer-basic", "timer-appearance", "timer-sizes", "timer-formats", "timer-states", "timer-countdown", "timer-controls"}

func timerIndex(id string) int              { return slices.Index(timerIDs, id) }
func timerCopy(language, key string) string { return galleryText(language, "timer"+key) }

type timerCodeKey struct {
	Language string
	Total    time.Duration
	Disabled bool
}
type timerDemo struct {
	Disabled       bool
	Total, Elapsed time.Duration
	Started        time.Time
	Phase          timer.Status
	code           exampleCodeCache[timerCodeKey]
}
type timerFamily struct{ Forms, Modules, Previews [7]timerDemo }

func (d *timerDemo) ensure() {
	if d.Total == 0 {
		d.Total = 15 * time.Second
	}
}
func (d *timerDemo) elapsed(now time.Time) time.Duration {
	if d.Phase == timer.Running {
		return d.Elapsed + max(0, now.Sub(d.Started))
	}
	return d.Elapsed
}
func (d *timerDemo) options(index int, now time.Time, language string) timer.TimerOptions {
	d.ensure()
	elapsed := d.elapsed(now)
	o := timer.TimerOptions{Label: timerCopy(language, "Label"), Duration: elapsed, Status: d.Phase, Variant: timer.Outline, Disabled: d.Disabled}
	if index == 5 {
		o.Countdown = true
		o.Caption = timerCopy(language, "Remaining")
		o.Duration = max(0, d.Total-elapsed)
		if elapsed >= d.Total {
			o.Status = timer.Finished
		} else if d.Phase == timer.Running && o.Duration <= 5*time.Second {
			o.Status = timer.Ending
		}
	} else {
		o.Format = timer.Decimal
	}
	return o
}
func timerSamples(index int, language string) []timer.TimerOptions {
	base := timer.TimerOptions{Duration: 12800 * time.Millisecond, Format: timer.Decimal, Label: timerCopy(language, "Label")}
	switch index {
	case 1:
		a, b, c := base, base, base
		a.Variant, b.Variant, c.Variant = timer.Soft, timer.Outline, timer.Plain
		return []timer.TimerOptions{a, b, c}
	case 2:
		a, b, c := base, base, base
		a.Size, b.Size, c.Size = timer.Small, timer.Medium, timer.Large
		return []timer.TimerOptions{a, b, c}
	case 3:
		a, b, c := base, base, base
		a.Duration, b.Duration, c.Duration = 3723*time.Second, 3723*time.Second, 3723*time.Second
		a.Format, b.Format, c.Format = timer.Clock, timer.Decimal, timer.Hours
		return []timer.TimerOptions{a, b, c}
	case 4:
		out := make([]timer.TimerOptions, len(timerStates))
		for i, sample := range timerStates {
			out[i] = base
			out[i].Status = sample.status
			out[i].Caption = timerCopy(language, sample.captionKey)
			switch sample.status {
			case timer.Ending:
				out[i].Duration = 4 * time.Second
			case timer.Finished:
				out[i].Duration = 0
			}
		}
		return out
	default:
		return []timer.TimerOptions{base}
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

func renderTimer(c *ui.Context, index int, d *timerDemo, compact, visible bool) {
	d.ensure()
	if index >= 5 {
		now := c.Now()
		o := d.options(index, now, c.Locale())
		controls := timer.Controls(c, o, timer.ControlOptions{
			OnStart: func() {
				if index == 5 && d.elapsed(now) >= d.Total {
					d.Elapsed = 0
				}
				d.Started = now
				d.Phase = timer.Running
			},
			OnPause: func() { d.Elapsed = d.elapsed(now); d.Phase = timer.Paused },
			OnReset: func() { d.Elapsed = 0; d.Phase = timer.Idle },
		})
		interval := 50 * time.Millisecond
		if index == 5 {
			interval = o.Duration % time.Second
			if interval == 0 {
				interval = time.Second
			}
		}
		refreshTimer(c, controls, visible && d.Phase == timer.Running && o.Status != timer.Finished, interval)
		return
	}
	samples := timerSamples(index, c.Locale())
	if compact && index == 4 {
		samples = samples[1:4]
	}
	ui.Row(c).Wrap().Gap(theme.SpaceControl).AlignItems(ui.Center).Children(func() {
		for i, o := range samples {
			c.Key(i)
			o.Disabled = d.Disabled
			timer.Timer(c, o)
		}
	})
}

type timerViewport struct {
	active        bool
	width, height float32
	locale        string
}

func refreshTimer(c *ui.Context, controls ui.Element, active bool, interval time.Duration) {
	w, h := c.Size()
	viewport := timerViewport{active && !c.WindowHidden(), w, h, c.Locale()}
	last := ui.Local(controls, "timer-viewport", func() timerViewport { return timerViewport{} })
	// InView reads committed geometry. Bootstrap once after mounting/reactivating
	// or reflow; document scrolling already supplies its own settling frame.
	if viewport.active && *last != viewport {
		c.After(0)
	}
	*last = viewport
	if viewport.active && controls.InView() {
		c.After(interval)
	}
}
func timerOptionsSource(o timer.TimerOptions) string {
	return fmt.Sprintf("timer.TimerOptions{\n    Label: %q, Duration: %d*time.Millisecond,\n    Format: timer.%s, Variant: timer.%s, Size: timer.%s,\n    Status: timer.%s, Caption: %q, Disabled: %t,\n}", o.Label, o.Duration/time.Millisecond,
		[...]string{"Clock", "Decimal", "Hours"}[o.Format], [...]string{"Soft", "Outline", "Plain"}[o.Variant], [...]string{"Medium", "Small", "Large"}[o.Size],
		[...]string{"Idle", "Running", "Paused", "Ending", "Finished", "Overdue", "Unknown"}[o.Status], o.Caption, o.Disabled)
}
func (d *timerDemo) source(index int, language string) string {
	d.ensure()
	return d.code.get(timerCodeKey{language, d.Total, d.Disabled}, func() string {
		if index >= 5 {
			return timerControlSource(index, language, d.Total, d.Disabled)
		}
		var b strings.Builder
		b.WriteString("ui.Row(c).Wrap().Gap(theme.SpaceControl).AlignItems(ui.Center).Children(func() {\n")
		for i, o := range timerSamples(index, language) {
			o.Disabled = d.Disabled
			fmt.Fprintf(&b, "    c.Key(%d)\n    timer.Timer(c, %s)\n", i, strings.ReplaceAll(timerOptionsSource(o), "\n", "\n    "))
		}
		b.WriteString("})")
		return b.String()
	})
}
func (s *State) timerSections(index int) []documentSection {
	d := &s.Timers.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Timers.Modules[index]
	}
	d.ensure()
	return []documentSection{{ID: "usage", Title: timerCopy(s.locale, fmt.Sprintf("Title%d", index)), Body: func(c *ui.Context, width float32) {
		if !s.Browser.ModuleStageOnly {
			ui.Text(c, timerCopy(c.Locale(), fmt.Sprintf("Purpose%d", index))).FontSize(theme.FontBody).LineHeight(1.6).TextColor(c.Theme().TextMuted)
		}
		s.documentExample(c, documentExampleOptions{ID: timerIDs[index], Label: timerCopy(c.Locale(), fmt.Sprintf("Title%d", index)), Code: d.source(index, c.Locale()), Preview: func() { renderTimer(c, index, d, false, s.Mode == "" || s.Browser.ModuleStageOnly) }, Settings: func() {
			ui.Column(c).Gap(theme.SpaceControl).Children(func() {
				checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: timerCopy(c.Locale(), "Disabled")})
				if index == 5 {
					ui.Row(c).Gap(theme.SpaceInline).Children(func() {
						for _, seconds := range []int{15, 60} {
							c.Key(seconds)
							button.Button(c, fmt.Sprintf("%d s", seconds), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small}}).OnClick(func() { d.Total = time.Duration(seconds) * time.Second; d.Elapsed = 0; d.Phase = timer.Idle })
						}
					})
				}
			})
		}})
	}}, {ID: "contract", Title: timerCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, timerCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
	}}}
}
func timerCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 395 + index, ID: timerIDs[index], Name: timerCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: timerCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: timerCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "基础控件", NavigationModule: "计时器", Category: "数据展示", Doc: "docs/components/timer.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.timerSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.timerSections(index) }}
}

func timerControlSource(index int, language string, total time.Duration, disabled bool) string {
	setup := "o.Format = timer.Decimal"
	interval := "50*time.Millisecond"
	restart := ""
	if index == 5 {
		interval = "o.Duration%time.Second; if interval == 0 { interval = time.Second }"
		setup = fmt.Sprintf(`o.Countdown = true
    o.Caption = %q
    total := %d*time.Second
    o.Duration = max(0, total-elapsed)
    if elapsed >= total { o.Status = timer.Finished } else if m.Phase == timer.Running && o.Duration <= 5*time.Second { o.Status = timer.Ending }`, timerCopy(language, "Remaining"), total/time.Second)
		restart = "if elapsed >= total { m.Elapsed = 0 }; "
	}
	return fmt.Sprintf(`// Retain one TimerExample per instance/window.
// Imports: time, MyGo ui, and Mila ui/timer.
type TimerExample struct {
    Elapsed time.Duration
    Started time.Time
    Phase timer.Status
}
func (m *TimerExample) View(c *ui.Context) {
    now := c.Now()
    elapsed := m.Elapsed
    if m.Phase == timer.Running { elapsed += max(0, now.Sub(m.Started)) }
    o := timer.TimerOptions{Label: %q, Duration: elapsed, Status: m.Phase, Variant: timer.Outline, Disabled: %t}
    %s
    controls := timer.Controls(c, o, timer.ControlOptions{
        OnStart: func() { %sm.Started = now; m.Phase = timer.Running },
        OnPause: func() { m.Elapsed = elapsed; m.Phase = timer.Paused },
        OnReset: func() { m.Elapsed = 0; m.Phase = timer.Idle },
    })
    interval := %s
    refreshTimer(c, controls, m.Phase == timer.Running && o.Status != timer.Finished, interval)
}

// The scroll host requests one settling frame after scrolling/reflow.
type timerViewport struct {
    active bool
    width, height float32
    locale string
}
func refreshTimer(c *ui.Context, controls ui.Element, active bool, interval time.Duration) {
    w, h := c.Size()
    viewport := timerViewport{active && !c.WindowHidden(), w, h, c.Locale()}
    last := ui.Local(controls, "timer-viewport", func() timerViewport { return timerViewport{} })
    if viewport.active && *last != viewport { c.After(0) }
    *last = viewport
    if viewport.active && controls.InView() { c.After(interval) }
}`, timerCopy(language, "Label"), disabled, setup, restart, interval)
}
