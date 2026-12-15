package workbench

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

// A control edits its own signal. Presets and edits elsewhere update that
// same signal without replacing the control or firing its user callback.
func settingsControl(read func() string) *ui.Signal[string] {
	value := ui.NewSignal(ui.Untrack(read))
	ui.Watch(read, func(next, _ string) { value.Set(next) })
	return value
}

type settingsSwitch struct {
	key, title, description, label string
	defaultOn                      bool
	leading                        func()
	disabled                       func() bool
	read                           func() bool
	change                         func(bool)
}

func (sw settingsSwitch) mount(sc *settings.Scope, reduced bool) ui.Element {
	value := ui.NewSignal(ui.Untrack(sw.read))
	ui.Watch(sw.read, func(next, _ bool) { value.Set(next) })
	label := sw.label
	if label == "" {
		label = sw.title
	}
	row := sc.Row(settings.RowOptions{
		Title: prop.Str(sw.title), Description: prop.Str(sw.description), Leading: sw.leading,
		Modified: func() bool { return value.Get() != sw.defaultOn },
	}, func() {
		wbWithReduced(reduced, func() {
			el := toggle.Switch(value, toggle.SwitchOptions{
				Label: prop.Str(label),
			}).Key("sw-" + sw.key).OnChange(func() {
				sw.change(value.Peek())
				// A synchronous host callback may restore the previous preference.
				// The projection then compares equal and the watch will not fire.
				if committed := sw.read(); committed != value.Peek() {
					value.Set(committed)
				}
			})
			if sw.disabled != nil {
				el.Disabled(sw.disabled)
			}
		})
	}).Key("row-" + sw.key)
	if sw.disabled != nil {
		row.Disabled(sw.disabled)
	}
	return row
}

const (
	ifaceMicroDemoDuration = 2400 * time.Millisecond
	settingsDragDuration   = ifaceMicroDemoDuration * 55 / 100
)

// The preview only needs discrete changes. The moving divider runs on
// the paint clock separately, so the tree never tracks animation frames.
type settingsDemo struct {
	run *ui.Signal[*settingsPlayback]
}

type settingsPlayback struct {
	started         time.Time
	pulse, released *ui.Signal[bool]
}

func (d *settingsDemo) init() {
	d.run = ui.NewSignal[*settingsPlayback](nil)
}

func (d *settingsDemo) stop() {
	if d.run != nil && d.run.Peek() != nil {
		d.run.Set(nil)
	}
}

func (d *settingsDemo) play(reduced bool) {
	c := ui.Current()
	if reduced || c.WindowHidden().Peek() {
		d.stop()
		return
	}
	d.run.Set(&settingsPlayback{started: c.Now(), pulse: ui.NewSignal(false), released: ui.NewSignal(false)})
}

func (d *settingsDemo) bind(reduced bool, sidebar bool) {
	c := ui.Current()
	hidden, reduce := c.WindowHidden(), reducedReader(reduced)
	ui.OnCleanup(d.stop)
	ui.Watch(func() bool { return hidden.Get() || reduce.Get() }, func(blocked, _ bool) {
		if blocked {
			d.stop()
		}
	})
	ui.Watch(d.run.Get, func(run, _ *settingsPlayback) {
		if run == nil {
			return
		}
		if hidden.Peek() || reduce.Peek() {
			d.stop()
			return
		}
		after := func(delay time.Duration, apply func()) {
			cancel := c.After(max(0, run.started.Add(delay).Sub(c.Now())), func() {
				if d.run.Peek() == run {
					apply()
				}
			})
			ui.OnCleanup(cancel)
		}
		if sidebar {
			after(ifaceMicroDemoDuration*16/100, func() { run.pulse.Set(true) })
			after(settingsDragDuration, func() { run.released.Set(true) })
			after(ifaceMicroDemoDuration*84/100, func() { run.pulse.Set(false) })
		}
		after(ifaceMicroDemoDuration, d.stop)
	})
}

const settingsDragStart float32 = 136

func settingsDragWidth(collapse ui.Reader[bool], demo *settingsDemo) *ui.Animated {
	const minWidth float32 = 92
	c := ui.Current()
	width := ui.NewAnimated(minWidth, ui.Animation{Duration: settingsDragDuration, Ease: ui.Linear})
	var curRun, prevRun *settingsPlayback
	var curCollapse, prevCollapse, hasPrev bool
	wbWatchWhen(func() bool {
		run := demo.run.Get()
		if run != nil && run.released.Get() {
			run = nil
		}
		col := collapse.Get()
		if !hasPrev || run != prevRun || col != prevCollapse {
			hasPrev = true
			prevRun, prevCollapse = run, col
			curRun, curCollapse = run, col
			return true
		}
		return false
	}, func() {
		if curRun == nil {
			if curCollapse {
				width.Jump(0)
			} else {
				width.Jump(minWidth)
			}
			return
		}
		target := minWidth
		if curCollapse {
			target -= 30
		}
		elapsed := max(0, c.Now().Sub(curRun.started))
		if elapsed >= settingsDragDuration {
			width.Jump(target)
			return
		}
		width.Jump(settingsDragStart + (target-settingsDragStart)*float32(elapsed)/float32(settingsDragDuration))
		width.Animate(target, ui.Animation{Duration: settingsDragDuration - elapsed, Ease: ui.Linear})
	})
	return width
}
