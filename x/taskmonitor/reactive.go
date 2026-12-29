package taskmonitor

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type monitor struct {
	Options
	state         *State
	locale        func() string
	rawTasks      func() []Task
	tasks         func() []Task
	counts        ui.Reader[*taskCounts]
	title         ui.Reader[string]
	tokens        ui.Reader[*theme.Tokens]
	reduced       ui.Reader[bool]
	focusFallback mount.HandoffOnRemoval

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
	}
	if split.Live != nil {
		m.tasks = readers.MemoFunc(split.Live, nil).Get
	}
	m.counts = readers.MemoFunc(func() *taskCounts {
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
	allow := func() bool {
		return el.Valid() && available()
	}
	if isRoot {
		mount.BindRootGuardedClick(el, allow, action)
	} else {
		mount.BindGuardedClick(el, allow, action)
	}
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

// The synchronous probe also catches inherited changes between paints.
func trackBlocked(el ui.Element) func() bool {
	sentinel := paintutil.DisabledProbe(el)
	gate := overlay.TrackAvailability(el, readers.Func[bool](func() bool {
		return paintutil.DisabledNow(el, sentinel)
	}), nil)
	ui.OnCleanup(func() { sentinel = ui.Element{} })
	return func() bool {
		ui.Flush()
		a := gate.Peek()
		return !el.Valid() || a.Disabled || a.Hidden
	}
}
