package checklist

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/surface"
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
	ID, Title, ActiveTitle, Detail string
	Status                         TodoStatus
}

// TodoState retains one window's popup visibility and scroll position. Use a
// separate state and stable Context key for each plan/window; it owns no tasks.
type TodoState struct {
	Open    bool
	trigger ui.Handle
	scroll  ui.ScrollState
}

// TodoOptions configures an external plan popup. The host supplies current Items
// in display order and replaces them on plan updates. Loading means a plan update
// is arriving, not that every task is running; existing items remain readable.
// Title defaults to Todos (All done when a nonempty list is complete).
type TodoOptions struct {
	Title             string
	Items             []TodoItem
	Loading, Disabled bool
	// HideCount renders a compact 24x24 icon-only trigger (progress ring or
	// empty checklist glyph) while keeping the full count in tooltip and AX.
	HideCount    bool
	ReduceMotion bool
	Appearance   *theme.Appearance
}

type todoCountState struct {
	initialized bool
	lastDone    int
}

type todoRailSegState struct {
	initialized bool
	from        ui.Color
	target      ui.Color
	lastPaint   ui.Color
}

func todoSummary(c *ui.Context, o TodoOptions) (string, int, int) {
	done, active := 0, 0
	for _, item := range o.Items {
		switch item.Status {
		case TodoCompleted:
			done++
		case TodoInProgress:
			active++
		}
	}
	title := o.Title
	if title == "" {
		key := "todoTitle"
		if len(o.Items) > 0 && done == len(o.Items) {
			key = "todoAllDone"
		}
		title = i18n.Text(c, key, nil)
	}
	return title, done, active
}

// TodoRail builds the decorative two-DIP segmented status rail for a finite
// Todo list. Each segment follows the caller's item order and status; empty
// lists build nothing.
func TodoRail(c *ui.Context, o TodoOptions) ui.Element {
	return todoRail(c, o, 0)
}

// TodoList builds a read-only inline Todo list using the shared monochrome
// markers, optional active titles, details, loading announcement and empty
// state. The host owns items, order and execution.
func TodoList(c *ui.Context, o TodoOptions) ui.Element {
	title, _, _ := todoSummary(c, o)
	return todoList(c, o, title, 6).Disabled(o.Disabled)
}

// TodoPopover builds a progress button and a native anchored popup outside the
// message stream. Opening, closing and animation never edit or complete items.
// The panel prefers the space above the trigger and flips when necessary.
// Escape, outside presses and the close button dismiss it; explicit close and
// Escape return focus to the trigger. Closed popups build no task rows.
func TodoPopover(c *ui.Context, s *TodoState, o TodoOptions) ui.Element {
	if s == nil {
		return ui.Element{}
	}
	title, done, active := todoSummary(c, o)
	count := fmt.Sprintf("%d / %d", done, len(o.Items))
	if len(o.Items) == 0 {
		count = "—"
	}
	summary := i18n.Text(c, "todoCount", map[string]any{"done": done, "total": len(o.Items)})
	if len(o.Items) == 0 {
		summary = i18n.Text(c, "todoEmpty", nil)
		if o.Loading {
			summary = i18n.Text(c, "todoUpdating", nil)
		}
	}
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	trigger := button.StyleButton(c, ui.Button(c, ""), button.Style{Variant: button.Quiet, Size: button.Small, Disabled: o.Disabled, ReduceMotion: o.ReduceMotion}).
		Bind(&s.trigger).FontFeatures("tnum").Label(title).Description(summary).Tooltip(title + " · " + summary).HasPopup(ui.PopupDialog).Expanded(s.Open)
	countState := ui.Local(trigger, "todo-count", func() todoCountState { return todoCountState{} })
	down := countState.initialized && done < countState.lastDone
	countState.initialized, countState.lastDone = true, done
	if o.HideCount {
		trigger.Size(24, 24).MinHeight(24).Padding(0)
	} else if len(o.Items) > 0 {
		trigger.Gap(6)
	}
	trigger.Children(func() {
		ringSize := float32(18)
		if o.HideCount {
			ringSize = 16
		}
		if len(o.Items) > 0 {
			c.Key("ring")
			progressring.Ring(c, progressring.Options{
				Total:        len(o.Items),
				Completed:    done,
				InProgress:   active,
				Size:         ringSize,
				ReduceMotion: o.ReduceMotion,
			}).AccessHidden(true)
		} else {
			c.Key("button-icon")
			size := button.Small.IconSize()
			if o.HideCount {
				size = 13
			}
			ui.Icon(c, icons.ListTodo()).Size(size, size).AccessHidden(true)
		}
		if !o.HideCount {
			txt := ui.Text(c, count).SingleLine().FontFeatures("tnum")
			if len(o.Items) > 0 && !reduced {
				txt.ContentTransition(ui.ContentTransition{Numeric: true, Down: down})
			}
		}
	})
	trigger.OnClick(func() { s.Open = !s.Open })
	mount.Bind(c, trigger, "todo-mount", s, func(s *TodoState) { s.Open = false })
	if trigger.IsDisabled() || c.WindowHidden() {
		s.Open = false
	}
	if !s.Open {
		return trigger
	}
	w, h := c.Size()
	bounds := trigger.Bounds()
	room := max(bounds.Y, h-bounds.Y-bounds.H) - 24
	panelWidth := min(float32(388), max(float32(1), w-24))
	panel := ui.PopoverBase(c.Key(overlay.AnchorKey(trigger.ID())), trigger, &s.Open, func(panel ui.Element) {
		panel.Column().Width(panelWidth).MaxHeight(max(1, min(480, room))).MinWidth(0).
			Padding(0).Gap(0).Radius(theme.RadiusPanel).AttachEdgeMargin(12).Margin(0, 0, 6, 0).
			AttachTo(trigger, ui.AnchorTopEnd, ui.AnchorBottomEnd).Label(title)
		tok := theme.TokensFor(c.Theme())
		borderCol := tok.Border.Floating
		if tok.HighContrast {
			borderCol = tok.Border.Base
		}
		surface.StyleFloating(c, panel, []*theme.Appearance{o.Appearance}).Border(1, borderCol)
		ui.Column(c).FillWidth().Shrink(0).Padding(14, 18, 12, 18).
			BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(10).Children(func() {
				if len(o.Items) > 0 {
					c.Key("ring")
					progressring.Ring(c, progressring.Options{
						Total:        len(o.Items),
						Completed:    done,
						InProgress:   active,
						Size:         progressring.Medium,
						Center:       fmt.Sprint(done),
						ReduceMotion: o.ReduceMotion,
					}).AccessHidden(true)
				}
				ui.Text(c, title).FontSize(theme.FontBody).FontWeight(600).Grow(1).MinWidth(0)
				cnt := ui.Text(c, count).FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(tok.Text.Muted).Description(summary)
				if len(o.Items) > 0 && !reduced {
					cnt.ContentTransition(ui.ContentTransition{Numeric: true, Down: down})
				}
				button.IconButton(c, i18n.Text(c, "todoClose", nil), icons.X(), button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: o.ReduceMotion}).Size(24, 24).
					OnClick(func() { s.Open = false; s.trigger.Focus(c) })
			})
		})
		ui.Scroll(c).FillWidth().MinHeight(0).MaxHeight(max(1, min(380, room-80))).TrackScroll(&s.scroll).Scrollbars(true).Children(func() {
			todoList(c, o, title, 9).Padding(8, 18, 18, 18)
		})
	})
	// Outside presses may focus a different control. Return only focus that
	// belonged to this popup, leaving that native outside-press behavior intact.
	if panel.Dismissed() && !trigger.PressedOutside() {
		s.trigger.Focus(c)
	}
	return trigger
}

func todoRail(c *ui.Context, o TodoOptions, widthHint float32) ui.Element {
	if len(o.Items) == 0 {
		return ui.Element{}
	}
	row := ui.Row(c).FillWidth().MinWidth(0).Height(2).AccessHidden(true)
	width := widthHint
	if width <= 0 {
		width = row.Bounds().W
		if width <= 0 {
			width = 340
		}
	}
	row.Gap(min(4, max(0, width)/float32(len(o.Items))*.18))
	tok := theme.TokensFor(c.Theme())
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	breathing := !reduced && !c.WindowHidden() && c.WindowActive()
	const breathPeriod = 1500 * time.Millisecond
	return row.Children(func() {
		for _, item := range o.Items {
			c.Key(item.ID)
			segment := ui.Box(c).Width(0).Grow(1).MinWidth(0).Height(2).Radius(1)
			st := ui.Local(segment, "rail-state", func() todoRailSegState { return todoRailSegState{} })
			target := tok.Progress.Track
			switch item.Status {
			case TodoCompleted:
				target = tok.Progress.Complete
			case TodoInProgress:
				target = tok.Progress.Active
			}
			if !st.initialized {
				st.initialized = true
				st.from = target
				st.target = target
				st.lastPaint = target
				segment.Jump("rail-t", 1)
			} else if target != st.target {
				st.from = st.lastPaint
				st.target = target
				if reduced {
					st.from = target
					segment.Jump("rail-t", 1)
				} else {
					segment.Jump("rail-t", 0)
				}
			}
			progress := float32(1)
			if reduced {
				segment.Jump("rail-t", 1)
			} else {
				progress = segment.AnimateTo("rail-t", 1, ui.Animation{Duration: 180 * time.Millisecond})
			}
			if item.Status == TodoInProgress && breathing {
				from, active, activeDim := st.from, tok.Progress.Active, tok.Progress.ActiveDim
				segment.Draw(func(p *ui.Painter, r ui.Rect) {
					activePaint := active
					clip := p.Visible()
					if clip.W > 0 && clip.H > 0 &&
						r.X < clip.X+clip.W && r.X+r.W > clip.X &&
						r.Y < clip.Y+clip.H && r.Y+r.H > clip.Y {
						phase := float64(p.Now().UnixNano()%int64(breathPeriod)) / float64(breathPeriod)
						wave := float32((1 - math.Cos(phase*2*math.Pi)) / 2)
						activePaint = active.Mix(activeDim, wave)
						p.AnimationFrameRate(30)
					}
					paint := from.Mix(activePaint, progress)
					st.lastPaint = paint
					p.Fill(r, paint, 1)
				})
			} else {
				paint := st.from.Mix(st.target, progress)
				st.lastPaint = paint
				segment.Background(paint)
			}
		}
	})
}

func todoList(c *ui.Context, o TodoOptions, title string, rowPad float32) ui.Element {
	return ui.Column(c).FillWidth().MinWidth(0).Gap(4).Children(func() {
		if o.Loading {
			ui.Text(c, i18n.Text(c, "todoUpdating", nil)).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus).Padding(4, 0, 8, 0)
		}
		ui.Column(c).FillWidth().MinWidth(0).Role(ui.RoleList).Label(title).Children(func() {
			if len(o.Items) == 0 && !o.Loading {
				ui.Text(c, i18n.Text(c, "todoEmpty", nil)).FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).Padding(12, 0)
			}
			for _, item := range o.Items {
				c.Key(item.ID)
				todoRow(c, item, o.ReduceMotion, rowPad)
			}
		})
	})
}

func todoRow(c *ui.Context, item TodoItem, reduced bool, rowPad float32) {
	text, key := item.Title, "todoUnknown"
	switch item.Status {
	case TodoPending:
		key = "todoPending"
	case TodoInProgress:
		key = "todoRunning"
		if item.ActiveTitle != "" {
			text = item.ActiveTitle
		}
	case TodoCompleted:
		key = "todoCompleted"
	}
	name := i18n.Text(c, "todoItem", map[string]any{"title": text, "status": i18n.Text(c, key, nil)})
	row := ui.Row(c).FillWidth().MinWidth(0).Padding(rowPad, 0).Gap(12).AlignItems(ui.Start).Role(ui.RoleListItem).Label(name).Description(item.Detail)
	row.Children(func() {
		c.Key("marker")
		state := status.StatusUnknown
		switch item.Status {
		case TodoPending:
			state = status.StatusPending
		case TodoInProgress:
			state = status.StatusRunning
		case TodoCompleted:
			state = status.StatusDone
		}
		status.TaskMarker(c, status.TaskMarkerOptions{State: state, ReduceMotion: reduced}).Margin(3, 0, 0, 0)
		ui.Column(c).Grow(1).MinWidth(0).Gap(3).AccessHidden(true).Children(func() {
			label := ui.Text(c, text).FontSize(theme.FontBody).LineHeight(1.55).MinWidth(0)
			switch item.Status {
			case TodoCompleted:
				label.TextColor(c.Theme().TextMuted).Strikethrough()
			case TodoInProgress:
				label.FontWeight(500)
			default:
				label.TextColor(c.Theme().TextMuted)
			}
			if item.Detail != "" {
				ui.Text(c, item.Detail).FontSize(theme.FontCaption).LineHeight(1.55).TextColor(c.Theme().TextMuted)
			}
		})
	})
}
