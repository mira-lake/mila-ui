package taskmonitor

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func value[T any](v T, fn func() T) T {
	if fn != nil {
		return fn()
	}
	return v
}

type monitor struct {
	Options
	locale  func() string
	owner   ui.Reader[*State]
	tasks   ui.Reader[[]Task]
	counts  ui.Reader[taskCounts]
	title   ui.Reader[string]
	reduced ui.Reader[bool]
	hidden  ui.Reader[bool]
}

func newMonitor(state *State, o Options) *monitor {
	m := &monitor{Options: o, hidden: ui.Current().WindowHidden()}
	c := ui.Current()
	m.locale = func() string { return i18n.ResolveLocaleIn(c) }
	if o.StateFunc != nil {
		m.owner = ui.NewMemo(o.StateFunc)
	} else {
		m.owner = ui.NewSignal(state)
	}
	if o.TasksFunc != nil {
		m.tasks = ui.NewMemoFunc(o.TasksFunc, nil)
	} else {
		m.tasks = ui.NewSignalFunc(o.Tasks, nil)
	}
	m.counts = ui.NewMemo(func() taskCounts { return countTasks(m.tasks.Get()) })
	m.title = ui.NewMemo(func() string { return m.resolveTitle(o) })
	m.reduced = motion.Reduced(func() bool { return value(o.ReduceMotion, o.ReduceMotionFunc) })
	return m
}

func (m *monitor) small() button.Style {
	return button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotionFunc: m.reduced.Get}
}

// A singular disabled transform exposes effective disabled state synchronously,
// including changes to the trigger's ancestors before the next paint.
func disabledProbe(host ui.Element) func() bool {
	var probe ui.Element
	host.Children(func() {
		probe = ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Size(1), s.Disabled(s.Skew(45, 45))).IgnoreInput(true).AccessHidden(true)
	})
	return func() bool {
		if !probe.Valid() {
			return true
		}
		_, _, ok := probe.WindowToLocal(0, 0)
		return !ok
	}
}

// Only a matching primary press can commit a pointer release. The SDK may
// deliver a primary release to the owner of a later secondary press.
func (m *monitor) click(el ui.Element, available func() bool, action func()) {
	c := ui.Current()
	var pressed *State
	var blocked bool
	alive := true
	ui.OnCleanup(func() { alive = false })
	enabled := func() bool { return alive && el.Valid() && !m.hidden.Peek() && available() }
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pressed = nil
			if ev.Button == 0 && enabled() {
				pressed = m.owner.Peek()
				blocked = false
			}
		case ui.PointerCancel:
			pressed = nil
		case ui.PointerRelease:
			if ev.Button == 0 {
				blocked = pressed == nil || pressed != m.owner.Peek() || !enabled()
				pressed = nil
				if blocked {
					c.Post(func() { blocked = false })
				}
			}
		}
	})
	el.OnFocus(func(in bool) {
		if !in {
			pressed = nil
		}
	})
	el.OnKey(func(ui.KeyEvent) bool { blocked = false; return false })
	el.OnClick(func() {
		if !blocked && enabled() {
			action()
		}
	})
}

func (m *monitor) transition() s.Attr {
	tr := ui.Animate(&ui.Transition{Colors: true, Animation: ui.Animation{Duration: theme.DurationFast}})
	return s.Dynamic(func() s.Attr {
		if m.reduced.Get() {
			return s.Attr{}
		}
		return tr
	})
}

// The window direction can change while a fixed subtree override stays put.
func rightToLeft(host ui.Element) ui.Reader[bool] {
	c := ui.Current()
	return ui.NewMemo(func() bool {
		dir := c.Direction()
		host.Children(func() { dir = ui.Untrack(c.Direction) })
		return dir == ui.RightToLeft
	})
}
