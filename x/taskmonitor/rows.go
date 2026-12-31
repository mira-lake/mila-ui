package taskmonitor

import (
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	rowActionSize = 22
	rowActionFade = 14
)

type taskAction string

const (
	openTask    taskAction = "open"
	stopTask    taskAction = "stop"
	dismissTask taskAction = "dismiss"
)

func (a taskAction) callback(task Task, opts Options) func(string) {
	switch {
	case a == openTask && task.CanOpen:
		return opts.OnOpen
	case a == stopTask && task.CanStop && (task.Status == TaskRunning || (!opts.ProcessMode && task.Status == TaskWaiting)):
		return opts.OnStop
	case a == dismissTask && task.CanDismiss && task.Status.isFinished():
		return opts.OnDismiss
	}
	return nil
}

func paintRowActionFade(p *ui.Painter, r ui.Rect, fadeW float32, fill s.Color, rtl bool) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	fw := min(fadeW, r.W)
	const steps = 6
	stepW := fw / float32(steps)
	solidX, fadeStartX := r.X+fw, r.X
	if rtl {
		solidX, fadeStartX = r.X, r.X+r.W-fw
	}
	if r.W > fw {
		p.Fill(ui.Rect{X: solidX, Y: r.Y, W: r.W - fw, H: r.H}, fill, 0)
	}
	for i := range steps {
		step := i + 1
		if rtl {
			step = steps - i
		}
		ratio := float32(step) / float32(steps)
		p.Fill(ui.Rect{X: fadeStartX + float32(i)*stepW, Y: r.Y, W: stepW + 0.5, H: r.H}, fill.Alpha(ratio), 0)
	}
}

type taskClick struct {
	action taskAction
	task   taskFingerprint
}

type taskClicks struct {
	mount.RowClicks[taskClick]
	holdOrder *ui.Signal[bool]
	stopped   *ui.Signal[*taskActionTarget]
	button    ui.Rect
}

func (g *taskClicks) watch(list, owner ui.Element, scroll *ui.ScrollState) {
	g.holdOrder = ui.NewSignal(false)
	g.stopped = ui.NewSignal[*taskActionTarget](nil)
	release := func() {
		g.holdOrder.Set(false)
		g.stopped.Set(nil)
	}
	list.OnHover(func(in bool) {
		if !in {
			release()
		}
	})
	ui.Watch(scroll.Y, func(_, _ float32) { release() })
	mount.ObserveInput(owner, func(ev ui.InputEvent) {
		if ev.Kind == ui.InputKeyDown {
			release()
		}
	})
	// Hosts may remove a stopped task altogether. Keep replacement actions
	// concealed until the pointer leaves the old button, even with slight jitter.
	list.OnPointerMove(func(x, y float32) {
		if g.stopped.Peek() != nil {
			x, y = list.LocalToWindow(x, y)
			if !g.button.Contains(ui.Point{X: x, Y: y}) {
				g.stopped.Set(nil)
			}
		}
	})
}

type rowData struct {
	task   Task
	target taskActionTarget
}

// String returns the compact key shown in the automation tree.
func (k taskRowKey) String() string {
	return keyutil.HashKey("task-row-", k.id, strconv.Itoa(k.occurrence))
}

type taskList struct {
	held  bool
	order []string
	byKey map[string]int
	rows  []*rowData
}

// update keeps immutable row snapshots in host order. A host can publish
// the same backing slice after an edit, so never compare against that slice.
func (l *taskList) update(tasks []Task, hold bool) bool {
	restore := l.held && !hold
	l.held = hold
	if !restore && len(tasks) == len(l.rows) {
		changed := false
		for i, t := range tasks {
			old := l.rows[i]
			if old.task == t {
				continue
			}
			if old.target.nonUnique || old.task.ID != t.ID || old.task.Status != t.Status {
				l.rebuild(tasks)
				return true
			}
			l.rows[i] = &rowData{t, old.target}
			changed = true
		}
		return changed
	}
	l.rebuild(tasks)
	return true
}

func (l *taskList) rebuild(tasks []Task) {
	previous, known := l.order, l.byKey
	l.order = make([]string, 0, len(tasks))
	l.byKey = make(map[string]int, len(tasks))
	l.rows = make([]*rowData, len(tasks))
	visitTaskRows(tasks, func(i int, key taskRowKey, target taskActionTarget) {
		id := key.String()
		l.order = append(l.order, id)
		l.byKey[id] = i
		l.rows[i] = &rowData{tasks[i], target}
	})
	if l.held {
		// Preserve only the positions of surviving rows. New tasks still
		// appear in priority order after them, with all task facts live.
		order := make([]string, 0, len(tasks))
		for _, k := range previous {
			if _, ok := l.byKey[k]; ok {
				order = append(order, k)
			}
		}
		for _, k := range l.order {
			if _, ok := known[k]; !ok {
				order = append(order, k)
			}
		}
		l.order = order
	}
}

func (m *monitor) list(owner ui.Element, pop bool, available func() bool) {
	list := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(2), s.NoShrink(true)).Role(ui.RoleList).Label(m.title.Get)
	if pop {
		list.Style(s.Padding(6, 8, 8, 8))
	} else {
		// The scrollbar hit area extends beyond its painted thumb.
		list.Style(s.Dynamic(func() s.Attr {
			if m.state.panelScroll.MaxY() > 0 {
				return s.PaddingEnd(theme.SpaceTight)
			}
			return s.Attr{}
		}))
	}
	list.Children(func() {
		var data taskList
		var clicks taskClicks
		scroll := m.state.panelScroll
		if pop {
			scroll = m.state.scroll
		}
		clicks.watch(list, owner, scroll)
		version := readers.VersionMemo(func() bool { return data.update(m.tasks(), clicks.holdOrder.Get()) })
		order := readers.MemoFunc(func() []string { version.Get(); return data.order }, slices.Equal[[]string])
		ui.Show(func() bool { return len(order.Get()) == 0 }, func() {
			ui.Text(func() string { return m.emptyLabel() }).Style(s.Padding(12, 6), paintutil.MutedCaption(m.tokens))
		})
		mount.ForStrings(order.Get, func(k string) {
			row := readers.MemoFunc(func() *rowData {
				version.Get()
				if i, ok := data.byKey[k]; ok {
					return data.rows[i]
				}
				return &rowData{}
			}, func(a, b *rowData) bool { return a == b || *a == *b })
			m.row(row, pop, available, &clicks)
		})
	})
}

func (m *monitor) row(data ui.Reader[*rowData], pop bool, available func() bool, clicks *taskClicks) {
	task := func() Task { return data.Get().task }
	label := func() string {
		t := task()
		return i18n.TextFor(m.locale(), "taskMonitorRowAccessible", map[string]any{"title": t.Title, "kind": m.kindLabel(t.Kind), "status": m.statusLabel(t.Status)})
	}
	summary := func() string { return task().Summary }
	row := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.MinHeight(32), s.Padding(4, 8), s.Gap(6), s.Align(s.Center), m.transition()).Role(ui.RoleListItem).Label(label).Tooltip(summary)
	row.Style(theme.Style(func(t *theme.Tokens) s.Attr {
		bg := s.Transparent
		if row.FocusWithin() {
			bg = t.Surface.Hover
		}
		return s.Of(s.Radius(t.Radius.Control), s.Background(bg), s.Hover(s.Background(t.Surface.Hover)), s.Disabled(s.Background(s.Transparent)))
	}))
	over := ui.NewSignal(false).OwnedWrite()
	row.OnHover(over.Set)
	hover := ui.NewMemo(func() bool {
		if !over.Get() {
			return false
		}
		stopped := clicks.stopped.Get()
		return stopped == nil || *stopped == data.Get().target
	})
	row.Children(func() {
		mount.KeyedInt(func() int { return int(task().Status) }, func(raw int) {
			m.mark(TaskStatus(raw))
			if !pop && TaskStatus(raw) == TaskFailed {
				// Count only failures the panel actually shows. The watch owns
				// its contribution until the row scrolls out or changes state.
				visible := row.InView(ui.InViewOptions{Amount: .75})
				ui.Watch(visible.Get, func(shown, _ bool) {
					if shown {
						n := m.visibleFailures
						n.Set(n.Peek() + 1)
						ui.OnCleanup(func() { n.Set(n.Peek() - 1) })
					}
				})
			}
		})
		kind := func() string { return m.kindLabel(task().Kind) }
		ui.Box().Style(s.Size(16), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Role(ui.RoleImage).Label(kind).Tooltip(kind).Children(func() {
			ui.Icon(func() *ui.SVG {
				switch task().Kind {
				case TaskBuild:
					return icons.Hammer()
				case TaskSchedule:
					return icons.Clock()
				}
				return icons.Terminal()
			}).Style(s.Size(12), theme.Style(func(t *theme.Tokens) s.Attr {
				if task().Kind == TaskBuild {
					return s.TextColor(t.Text.Secondary)
				}
				return s.TextColor(t.Text.Muted)
			})).AccessHidden(true)
		})
		ui.Text(func() string { return task().Title }).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), theme.Style(func(t *theme.Tokens) s.Attr {
			ink := t.Text.Muted
			weight := s.Regular
			switch task().Status {
			case TaskFailed:
				ink = t.Status.Danger.Text
				weight = s.Medium
			case TaskRunning, TaskWaiting:
				ink = t.Text.Primary
				weight = s.Medium
			case TaskUnknown:
				ink = t.Text.Secondary
				weight = s.Medium
			}
			return s.Of(s.FontSize(t.Typography.Label), s.FontWeight(weight), s.TextColor(ink))
		})).AccessHidden(true)
		trailing := func() string {
			t := task()
			if t.Status == TaskUnknown {
				return m.statusLabel(TaskUnknown)
			}
			return t.Elapsed
		}
		ui.Text(trailing).Tooltip(trailing).Hidden(func() bool { return trailing() == "" }).Style(s.Dynamic(func() s.Attr {
			// Unknown tasks keep their status next to the single output action.
			if task().Status == TaskUnknown && !data.Get().target.ambiguous && openTask.callback(task(), m.Options) != nil && (hover.Get() || row.FocusWithin()) {
				return s.Of(s.MarginEnd(rowActionSize+rowActionFade), s.NoShrink(true))
			}
			return s.Attr{}
		}), s.FontFeatures("tnum"), s.MaxWidth(s.Percent(35)), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), paintutil.MutedCaption(m.tokens)).AccessHidden(true)
		// A changed fingerprint can replace every action on the same row.
		var buttons [3]ui.Element
		mount.KeyedAny(func() any { return data.Get().target }, func(raw any) {
			target := raw.(taskActionTarget)
			if target.ambiguous {
				return
			}
			enabled := func(a taskAction) bool { return a.callback(task(), m.Options) != nil }
			ui.Show(func() bool { return enabled(openTask) || enabled(stopTask) || enabled(dismissTask) }, func() {
				m.rowActions(row, hover, pop, target, task, enabled, available, &buttons, clicks)
			})
		})
	})
}

func (m *monitor) rowActions(row ui.Element, hover ui.Reader[bool], pop bool, target taskActionTarget, task func() Task, enabled func(taskAction) bool, available func() bool, buttons *[3]ui.Element, clicks *taskClicks) {
	const fadeW = rowActionFade
	rtl := rightToLeft(row)
	actions := ui.Row().Style(s.Position(s.Absolute), s.InsetEnd(0), s.Top(0), s.Bottom(0), s.Align(s.Center), s.Gap(2), s.PaddingStart(fadeW), s.PaddingEnd(4), theme.Style(func(t *theme.Tokens) s.Attr {
		if rtl.Get() {
			return s.Radius(t.Radius.Control, 0, 0, t.Radius.Control)
		}
		return s.Radius(0, t.Radius.Control, t.Radius.Control, 0)
	}))
	actionTokens := paintutil.ObserveTheme(actions)
	paintutil.Bind(func() uint64 { return paintutil.TokenStamp(actionTokens.Get()) }, actions)
	actions.Draw(func(p *ui.Painter, r ui.Rect) {
		tok := paintutil.PainterTokens(p.Theme(), actionTokens.Peek())
		bg := tok.Surface.Subtle
		if pop {
			bg = tok.Surface.Overlay
		} else if m.Flat {
			bg = tok.Surface.Canvas
		}
		paintRowActionFade(p, r, fadeW, paintutil.PainterColor(p, tok, theme.Composite(tok.Surface.Hover, bg)), rtl.Peek())
	})
	actions.Children(func() {
		add := func(i int, a taskAction, icon *ui.SVG) {
			ui.Show(func() bool { return enabled(a) }, func() {
				b := button.IconButton(func() string { return m.actionLabel(a, task().Title) }, icon, m.small()).Style(s.Size(rowActionSize))
				m.trackActionFocus(buttons[:], i, b, available)
				// Scrolling with the keyboard can leave focus on a clipped button.
				visible := b.InView(ui.InViewOptions{Amount: .5})
				invoke := func() bool {
					if !visible.Peek() {
						return false
					}
					current, ok := target.lookup(readers.UntrackValue(m.rawTasks))
					if !ok {
						return false
					}
					fn := a.callback(current, m.Options)
					if fn == nil {
						return false
					}
					if a == stopTask && !b.FocusVisible() {
						clicks.button = b.Bounds()
						clicks.stopped.Set(&target)
						clicks.holdOrder.Set(true)
					}
					fn(current.ID)
					return true
				}
				click := func() { invoke() }
				if a == stopTask || a == dismissTask {
					identity := target.fingerprint
					identity.id = target.key.id
					click = clicks.Guard(b, taskClick{a, identity}, invoke)
				}
				m.click(b, available, click)
			})
		}
		add(0, openTask, icons.ExternalLink())
		add(1, stopTask, icons.Square())
		add(2, dismissTask, icons.X())
	})
	overlay.ApplyActionReveal(row, actions, overlay.ActionRevealOptions{ReduceMotion: true, HoveredReader: hover})
}

func (m *monitor) trackActionFocus(buttons []ui.Element, i int, b ui.Element, available func() bool) {
	if buttons != nil {
		buttons[i] = b
		ui.OnCleanup(func() {
			if buttons[i] == b {
				buttons[i] = ui.Element{}
			}
		})
	}
	// A popup can close and reopen before the posted focus update runs.
	fallback := m.focusFallback.Target
	handoff := mount.HandoffOnRemoval{Candidates: func() []ui.Element {
		if !fallback.Valid() || !available() {
			return nil
		}
		return append(buttons, fallback)
	}}
	mount.IgnoreInheritedRepeat(b)
	handoff.Watch(b)
}

func (m *monitor) spinner() {
	spinner.Spinner(spinner.Options{Size: spinner.XSmall, Color: theme.Color(func(t *theme.Tokens) s.Color { return t.Status.Info.Mark })}).AccessHidden(true)
}

func (m *monitor) mark(status TaskStatus) {
	ui.Box().Style(s.Size(16), s.NoShrink(true), s.Radius(theme.RadiusPill), s.Align(s.Center), s.Justify(s.Center), theme.Style(func(t *theme.Tokens) s.Attr {
		switch status {
		case TaskRunning, TaskUnknown:
			return s.Attr{}
		case TaskWaiting:
			return s.Background(t.Status.Warning.Surface)
		case TaskFailed:
			return s.Background(t.Status.Danger.Surface)
		case TaskCompleted:
			return s.Background(t.Status.Success.Surface)
		default:
			return s.Background(t.Surface.Subtle)
		}
	})).AccessHidden(true).Children(func() {
		switch status {
		case TaskRunning:
			m.spinner()
		case TaskWaiting:
			statusDot(func(t *theme.Tokens) s.Color { return t.Status.Warning.Mark })
		case TaskUnknown:
			ui.Icon(icons.CircleHelp()).Style(s.Size(14), s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Status.Neutral.Mark })))
		case TaskFailed:
			ui.Icon(icons.X()).Style(s.Size(11), s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Status.Danger.Mark })))
		case TaskCompleted:
			ui.Icon(icons.Check()).Style(s.Size(11), s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Status.Success.Mark })))
		default:
			ui.Icon(icons.Slash()).Style(s.Size(10), s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Status.Neutral.Mark })))
		}
	})
}

func statusDot(color func(*theme.Tokens) s.Color) {
	ui.Box().Style(s.Size(6), s.NoShrink(true), s.Radius(theme.RadiusPill), s.Background(theme.Color(color))).AccessHidden(true)
}

func (m *monitor) footer(pop bool, available func() bool) {
	if m.OnClearFinished == nil {
		return
	}
	// Keep the cleared footer in this popup so a bottom-anchored list
	// cannot put the last row's Stop button under the pointer.
	cleared := ui.NewSignal(false).OwnedWrite()
	ui.Show(func() bool {
		n := m.counts.Get()
		return n.finished > 0 || cleared.Get() && (n.running > 0 || !m.ProcessMode && n.waiting > 0)
	}, func() {
		footer := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Align(s.Center), s.Gap(8))
		if pop {
			footer.Style(s.Padding(6, 10), s.BorderWidth(1, 0, 0, 0), paintutil.BorderHairline(m.tokens))
		} else {
			footer.Style(s.Padding(4, 2, 0, 2))
		}
		footer.Children(func() {
			ui.Box().Style(s.Grow(1))
			// Retire the focused action when only its disabled placeholder remains.
			mount.KeyedBool(func() bool { return m.counts.Get().finished == 0 }, func(disabled bool) {
				b := button.Button(func() string { return m.clearFinishedLabel() }, button.Options{Style: m.small()}).Style(s.Height(24), s.MinHeight(24))
				b.Disabled(disabled)
				m.trackActionFocus(nil, 0, b, available)
				m.click(b, available, func() {
					if countTasks(readers.UntrackValue(m.rawTasks)).finished > 0 {
						if pop {
							cleared.Set(!b.FocusVisible())
						}
						m.OnClearFinished()
					}
				})
			})
		})
	})
}
