package taskmonitor

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type monitor struct {
	Options
	locale          func() string
	owner           ui.Reader[*State]
	ownerGeneration func() uint64
	tasks           func() []Task
	counts          ui.Reader[*taskCounts]
	title           ui.Reader[string]
	reduced         ui.Reader[bool]
	hidden          ui.Reader[bool]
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
	m.ownerGeneration = mount.OwnerGeneration(m.owner.Get)
	m.tasks = readers.Fixed(o.Tasks)
	if o.TasksFunc != nil {
		tasks := ui.NewMemoFunc(func() *[]Task {
			v := o.TasksFunc()
			return &v
		}, nil)
		m.tasks = func() []Task { return *tasks.Get() }
	}
	m.counts = ui.NewMemoFunc(func() *taskCounts {
		value := countTasks(m.tasks())
		return &value
	}, func(a, b *taskCounts) bool { return *a == *b })
	m.title = ui.NewMemo(func() string { return m.resolveTitle(o) })
	m.reduced = motion.Reduced(func() bool { return readers.Resolve(o.ReduceMotion, o.ReduceMotionFunc) })
	return m
}

func (m *monitor) small() button.Style {
	return button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotionFunc: m.reduced.Get}
}

func (m *monitor) click(el ui.Element, available func() bool, action func()) {
	guard := mount.GuardPress(el, nil, m.ownerGeneration, func() bool {
		return !el.Valid() || m.hidden.Peek() || m.owner.Peek() == nil || !available()
	})
	el.OnClick(func() {
		if guard.AllowClick() {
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

func rightToLeft(host ui.Element) ui.Reader[bool] {
	return mount.WatchRTL(ui.Current(), host)
}
