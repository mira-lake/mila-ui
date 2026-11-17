package checklist

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/spinner"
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
	ReduceMotion      bool
	Appearance        *theme.Appearance
}

type todoMount struct{ state *TodoState }

// Close dismisses the popup when its owning trigger unmounts.
func (m *todoMount) Close() error {
	m.state.Open = false
	return nil
}

type todoCountState struct {
	initialized bool
	lastDone    int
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
	trigger := button.StyleButton(c, ui.Button(c, ""), button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: o.Disabled, ReduceMotion: o.ReduceMotion}).
		Bind(&s.trigger).FontFeatures("tnum").Label(title).Description(summary).HasPopup(ui.PopupDialog).Expanded(s.Open)
	countState := ui.Local(trigger, "todo-count", func() todoCountState { return todoCountState{} })
	down := countState.initialized && done < countState.lastDone
	countState.initialized, countState.lastDone = true, done
	if len(o.Items) > 0 {
		trigger.Gap(6)
	}
	trigger.Children(func() {
		if len(o.Items) > 0 {
			c.Key("ring")
			progressring.Ring(c, progressring.Options{
				Total:        len(o.Items),
				Completed:    done,
				InProgress:   active,
				Size:         18,
				ReduceMotion: o.ReduceMotion,
			}).AccessHidden(true)
		} else {
			c.Key("button-icon")
			size := button.Small.IconSize()
			ui.Icon(c, icons.ListTodo()).Size(size, size).AccessHidden(true)
		}
		txt := ui.Text(c, count).SingleLine().FontFeatures("tnum")
		if len(o.Items) > 0 && !reduced {
			txt.ContentTransition(ui.ContentTransition{Numeric: true, Down: down})
		}
	})
	trigger.OnClick(func() { s.Open = !s.Open })
	ui.Local(trigger, "todo-mount", func() todoMount { return todoMount{s} })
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
	panel := ui.PopoverBase(c, trigger, &s.Open, func(panel ui.Element) {
		panel.Column().Width(panelWidth).MaxHeight(max(1, min(480, room))).MinWidth(0).
			Padding(0).Gap(0).Radius(theme.RadiusPanel).AttachEdgeMargin(12).Margin(8, 0, 0, 0).
			AttachTo(trigger, ui.AnchorTopEnd, ui.AnchorBottomEnd).Label(title)
		surface.StyleFloating(c, panel, []*theme.Appearance{o.Appearance}).Border(1, c.Theme().Border.Alpha(.65))
		ui.Column(c).FillWidth().Shrink(0).Padding(14, 18, 12, 18).
			BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border.Alpha(.35)).Children(func() {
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
				cnt := ui.Text(c, count).FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(c.Theme().TextMuted).Description(summary)
				if len(o.Items) > 0 && !reduced {
					cnt.ContentTransition(ui.ContentTransition{Numeric: true, Down: down})
				}
				button.IconButton(c, i18n.Text(c, "todoClose", nil), icons.X(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small, ReduceMotion: o.ReduceMotion}).Size(24, 24).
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
	return row.Children(func() {
		for _, item := range o.Items {
			c.Key(item.ID)
			segment := ui.Box(c).Width(0).Grow(1).MinWidth(0).Height(2).Radius(1)
			alpha := float32(.10)
			if item.Status == TodoCompleted {
				alpha = .72
			} else if item.Status == TodoInProgress {
				alpha = .32
			}
			if !o.ReduceMotion && !c.Preferences().ReduceMotion {
				alpha = segment.AnimateTo("item-status", alpha, ui.Animation{Duration: 180 * time.Millisecond})
			}
			segment.Background(c.Theme().Text.Alpha(alpha))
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
		marker := ui.Box(c).Size(16, 16).Margin(3, 0, 0, 0).Shrink(0).Radius(8).Center().AccessHidden(true)
		todoMarker(c, marker, item.Status, reduced || c.Preferences().ReduceMotion)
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

func todoMarker(c *ui.Context, marker ui.Element, state TodoStatus, reduced bool) {
	ink := c.Theme().Text
	previous := ui.Local(marker, "previous-status", func() TodoStatus { return state })
	progress := float32(1)
	if state == TodoCompleted {
		if *previous != TodoCompleted {
			marker.Jump("check", 0)
		}
		if reduced {
			marker.Jump("check", 1)
		} else {
			progress = marker.AnimateTo("check", 1, ui.Animation{Duration: 180 * time.Millisecond})
		}
		marker.Background(ink)
		paper := theme.OverlaySurfaceColor(c.Theme())
		marker.DrawOver(func(p *ui.Painter, r ui.Rect) {
			// Draw the check's two segments at a uniform speed.
			points := [3][2]float32{{r.X + 4, r.Y + 8}, {r.X + 7, r.Y + 11}, {r.X + 12, r.Y + 5}}
			if progress < .36 {
				points[1] = [2]float32{points[0][0] + 3*progress/.36, points[0][1] + 3*progress/.36}
				p.StrokePolyline(points[:2], 1.6, paper)
			} else {
				part := (progress - .36) / .64
				points[2] = [2]float32{points[1][0] + 5*part, points[1][1] - 6*part}
				p.StrokePolyline(points[:], 1.6, paper)
			}
		})
	} else if state == TodoInProgress {
		marker.Children(func() {
			spinner.Spinner(c, spinner.Options{Size: spinner.Small, Color: ink, ReduceMotion: reduced}).AccessHidden(true)
		})
	} else {
		marker.Border(1.25, ink.Alpha(.3))
	}
	*previous = state
}
