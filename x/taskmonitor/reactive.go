package taskmonitor

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type monitor struct {
	Options
	state    *State
	locale   func() string
	rawTasks func() []Task
	tasks    func() []Task
	counts   ui.Reader[*taskCounts]
	title    ui.Reader[string]
	tokens   ui.Reader[*theme.Tokens]
	reduced  ui.Reader[bool]
	hidden   ui.Reader[bool]

	visibleFailures *ui.Signal[int]
}

func newMonitor(state *State, split readers.List[Task], o Options) *monitor {
	state.init()
	c := ui.Current()
	m := &monitor{
		Options:  o,
		state:    state,
		locale:   func() string { return i18n.ResolveLocaleIn(c) },
		rawTasks: split.Getter(),
		tasks:    readers.Fixed(split.Static),
		tokens:   theme.TokensOf(),
		reduced:  motion.Reduced(),
		hidden:   c.WindowHidden(),
	}
	if split.Live != nil {
		live := split.Live
		tasks := ui.NewMemoFunc(func() *[]Task {
			v := live()
			return &v
		}, nil)
		m.tasks = func() []Task { return *tasks.Get() }
	}
	m.counts = ui.NewMemoFunc(func() *taskCounts {
		value := countTasks(m.tasks())
		return &value
	}, func(a, b *taskCounts) bool { return *a == *b })
	m.title = ui.NewMemo(func() string { return m.resolveTitle(o) })
	return m
}

func (m *monitor) small() button.Style {
	return button.Style{Variant: button.Quiet, Size: button.Small}
}

func (m *monitor) bindClick(el ui.Element, isRoot bool, available func() bool, action func()) {
	c := ui.Current()
	alive := mount.Alive()
	var (
		primaryPressed bool
		staleRelease   bool
	)
	allow := func() bool {
		if staleRelease {
			staleRelease = false
			return false
		}
		return el.Valid() && !m.hidden.Peek() && (available == nil || available())
	}
	if isRoot {
		mount.BindRootGuardedClick(el, allow, action)
	} else {
		mount.BindGuardedClick(el, allow, action)
	}
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				primaryPressed = true
				staleRelease = false
			}
		case ui.PointerCancel:
			primaryPressed = false
			staleRelease = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			wasPrimary := primaryPressed
			primaryPressed = false
			if !wasPrimary {
				staleRelease = true
				c.Post(func() {
					if *alive {
						staleRelease = false
					}
				})
			}
		}
	})
	el.OnKey(func(ui.KeyEvent) bool {
		staleRelease = false
		return false
	})
}

func (m *monitor) click(el ui.Element, available func() bool, action func()) {
	m.bindClick(el, false, available, action)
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

func rightToLeft(host ui.Element) ui.Reader[bool] {
	return mount.WatchRTL(ui.Current(), host)
}

type syncDisabledReader struct {
	eff   ui.Reader[bool]
	check func() bool
}

// Get returns the reactive effective disabled state for the monitored element.
func (r syncDisabledReader) Get() bool { return r.eff.Get() }

// Peek flushes pending updates and reports the current disabled state.
func (r syncDisabledReader) Peek() bool { return r.check() }

func attachDisabledProbe(el ui.Element) (func() bool, ui.Reader[bool]) {
	eff := paintutil.EffectiveDisabled(el)
	sentinel := paintutil.DisabledProbe(el)
	ui.OnCleanup(func() {
		sentinel = ui.Element{}
	})
	check := func() bool {
		ui.Flush()
		return !el.Valid() || paintutil.DisabledNow(el, sentinel)
	}
	return check, syncDisabledReader{eff: eff, check: check}
}
