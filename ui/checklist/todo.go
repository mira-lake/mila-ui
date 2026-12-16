package checklist

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TodoStatus describes a supplied plan item, independently of tool results.
// Unrecognized values display an unknown state and never count as complete.
type TodoStatus uint8

const (
	// TodoPending means the plan item has not started. It is the zero value.
	TodoPending TodoStatus = iota
	// TodoInProgress means the agent is working on the plan item.
	TodoInProgress
	// TodoCompleted means the host reports the plan item complete.
	TodoCompleted
)

// TodoItem is a caller-owned plan fact with a stable, unique ID. ActiveTitle
// optionally replaces Title while in progress; Detail is optional supporting text.
type TodoItem struct {
	// ID uniquely identifies this plan item across list updates.
	ID string
	// Title is the default caller-localized plan item label.
	Title string
	// ActiveTitle optionally replaces Title while Status is TodoInProgress.
	ActiveTitle string
	// Detail provides optional supporting text below the item title.
	Detail string
	// Status reports whether the plan item is pending, in progress, or completed.
	Status TodoStatus
}

// TodoState retains one window's popup visibility and scroll position. Use a
// separate state for each plan/window; it owns no tasks. A zero-value TodoState
// is ready to use and lazily initializes its reactive signals on first use.
type TodoState struct {
	// Open tracks whether the TodoPopover popup is currently visible.
	Open   *ui.Signal[bool]
	scroll *ui.ScrollState
}

// NewTodoState constructs a TodoState with initialized Open and scroll state.
func NewTodoState() *TodoState {
	return &TodoState{
		Open:   ui.NewSignal(false),
		scroll: ui.NewScrollState(),
	}
}

func (st *TodoState) ensureOpen() *ui.Signal[bool] {
	if st == nil {
		return nil
	}
	if st.Open == nil {
		st.Open = ui.NewSignal(false)
	}
	return st.Open
}

func (st *TodoState) ensureScroll() *ui.ScrollState {
	if st == nil {
		return nil
	}
	if st.scroll == nil {
		st.scroll = ui.NewScrollState()
	}
	return st.scroll
}

// IsOpen reports whether the popover is open, subscribing the caller when read
// inside a reactive scope. Returns false when st is nil.
func (st *TodoState) IsOpen() bool {
	if st == nil {
		return false
	}
	return st.ensureOpen().Get()
}

// SetOpen sets the popover visibility signal. Safe on nil or zero-value state.
func (st *TodoState) SetOpen(open bool) {
	if st == nil {
		return
	}
	st.ensureOpen().Set(open)
}

// Dismiss closes the popover if currently open while keeping the state
// reusable. Safe on a nil or zero-value receiver and idempotent.
func (st *TodoState) Dismiss() {
	if st == nil || st.Open == nil {
		return
	}
	if st.Open.Peek() {
		st.Open.Set(false)
	}
}

// TodoOptions configures an external plan popup or inline list. The host
// supplies current items in display order and replaces them on plan updates.
// Loading means a plan update is arriving, not that every task is running;
// existing items remain readable. Title defaults to Todos (All done when a
// nonempty list is complete). Disable controls by chaining .Disabled(...) on
// the returned element or an ancestor container, and configure reduced motion
// via theme.WithReducedMotion or motion.Adopt.
type TodoOptions struct {
	// Title overrides the default popover/list heading (defaults to Todos or All done).
	Title prop.Text
	// Loading indicates an in-flight plan refresh while keeping existing items readable.
	Loading prop.Bool
	// HideCount renders a compact 24x24 icon-only trigger in TodoPopover
	// (progress ring or empty checklist glyph) while keeping the full count in
	// tooltip and accessibility semantics.
	HideCount bool
}

type todoSnapshot struct {
	keys   []string
	byKey  map[string]TodoItem
	done   int
	active int
	total  int
}

func todoData(src readers.List[TodoItem]) *ui.Memo[*todoSnapshot] {
	readItems := src.Getter()
	return ui.NewMemoFunc(func() *todoSnapshot {
		return makeTodoSnapshot(readItems())
	}, nil)
}

func makeTodoSnapshot(items []TodoItem) *todoSnapshot {
	keys := make([]string, len(items))
	byKey := make(map[string]TodoItem, len(items))
	counts := make(map[string]int, len(items))
	done, active := 0, 0
	for i, it := range items {
		keys[i] = itemKey(counts, it.ID)
		byKey[keys[i]] = it
		switch it.Status {
		case TodoCompleted:
			done++
		case TodoInProgress:
			active++
		}
	}
	return &todoSnapshot{
		keys:   keys,
		byKey:  byKey,
		done:   done,
		active: active,
		total:  len(items),
	}
}

func todoTitleMemo(c *ui.Context, title prop.Text, snapMemo *ui.Memo[*todoSnapshot]) *ui.Memo[string] {
	return ui.NewMemo(func() string {
		if t := prop.ReadText(title); t != "" {
			return t
		}
		sn := snapMemo.Get()
		key := "todoTitle"
		if sn.total > 0 && sn.done == sn.total {
			key = "todoAllDone"
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
	})
}

func todoTaskState(st TodoStatus) status.State {
	switch st {
	case TodoPending:
		return status.Pending
	case TodoInProgress:
		return status.Running
	case TodoCompleted:
		return status.Done
	default:
		return status.Unknown
	}
}

// TodoList builds a read-only inline Todo list using the shared monochrome
// markers, optional active titles, details, loading announcement and empty
// state. The host owns items, order and execution.
func TodoList[V ui.ListValue[TodoItem]](items V, o TodoOptions) ui.Element {
	return mountTodoList(readers.SplitList[TodoItem](items), o)
}

func mountTodoList(src readers.List[TodoItem], o TodoOptions) ui.Element {
	c := ui.Current()
	snapMemo := todoData(src)
	titleMemo := todoTitleMemo(c, o.Title, snapMemo)
	return buildTodoListWithTokens(c, snapMemo, titleMemo.Get, o.Loading, nil, 6)
}

func buildTodoListWithTokens(
	c *ui.Context,
	snapMemo *ui.Memo[*todoSnapshot],
	readTitle func() string,
	loading prop.Bool,
	overrideTokens ui.Reader[*theme.Tokens],
	rowPad float32,
) ui.Element {
	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(4),
	)
	tokens := overrideTokens
	if tokens == nil {
		tokens = paintutil.ObserveTheme(root)
	}

	root.Children(func() {
		if loading != nil {
			showLoading := ui.NewMemo(loading)
			ui.Show(showLoading, func() {
				ui.Text(i18n.Live(c, "todoUpdating")).Style(
					s.PaddingTop(4),
					s.PaddingBottom(8),
					paintutil.Caption(tokens),
				).Role(ui.RoleStatus)
			})
		}

		ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
		).Role(ui.RoleList).Label(readTitle).Children(func() {
			ui.Show(func() bool {
				return snapMemo.Get().total == 0 && !prop.ReadBool(loading)
			}, func() {
				ui.Text(i18n.Live(c, "todoEmpty")).Style(
					s.PaddingY(12),
					paintutil.MutedBody(tokens),
				)
			})

			mount.ForStrings(func() []string { return snapMemo.Get().keys }, func(rowKey string) {
				readItem := ui.NewMemoFunc(func() *TodoItem {
					value := snapMemo.Get().byKey[rowKey]
					return &value
				}, func(a, b *TodoItem) bool { return *a == *b })
				todoRow(c, readItem, tokens, rowPad)
			})
		})
	})

	return root
}

func todoRow(
	c *ui.Context,
	readItem *ui.Memo[*TodoItem],
	tokens ui.Reader[*theme.Tokens],
	rowPad float32,
) {
	readText := ui.NewMemo(func() string {
		it := readItem.Get()
		if it.Status == TodoInProgress && it.ActiveTitle != "" {
			return it.ActiveTitle
		}
		return it.Title
	})
	readName := func() string {
		it := readItem.Get()
		text := readText.Get()
		key := "todoUnknown"
		switch it.Status {
		case TodoPending:
			key = "todoPending"
		case TodoInProgress:
			key = "todoRunning"
		case TodoCompleted:
			key = "todoCompleted"
		}
		loc := i18n.ResolveLocaleIn(c)
		return i18n.TextFor(loc, "todoItem", map[string]any{
			"title":  text,
			"status": i18n.TextFor(loc, key, nil),
		})
	}
	readDetail := ui.NewMemo(func() string { return readItem.Get().Detail })

	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.PaddingY(rowPad),
		s.Gap(12),
		s.Align(s.Start),
	).Role(ui.RoleListItem).Label(readName).Description(readDetail.Get).Children(func() {
		status.TaskMarker(func() status.State {
			return todoTaskState(readItem.Get().Status)
		}, status.TaskMarkerOptions{}).Style(s.MarginTop(3), s.NoShrink(true))

		ui.Column().Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Gap(3),
		).AccessHidden(true).Children(func() {
			ui.Text(readText.Get).Style(
				s.LineHeight(1.55),
				s.MinWidth(0),
				s.Dynamic(func() s.Attr {
					return taskTitleStyle(tokens.Get(), todoTaskState(readItem.Get().Status))
				}),
			)
			ui.Show(func() bool { return readDetail.Get() != "" }, func() {
				ui.Text(readDetail.Get).Style(
					s.LineHeight(1.55),
					paintutil.Caption(tokens),
				)
			})
		})
	})
}
