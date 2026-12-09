package checklist

import (
	"fmt"
	"math"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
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

var todoStateSeq atomic.Uint64

// TodoState retains one window's popup visibility and scroll position. Use a
// separate state and stable Context key for each plan/window; it owns no tasks.
type TodoState struct {
	Open    bool
	id      uint64
	trigger ui.Handle
	scroll  ui.ScrollState
}

func (s *TodoState) keyID() string {
	if s.id == 0 {
		s.id = todoStateSeq.Add(1)
	}
	return strconv.FormatUint(s.id, 10)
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
// The panel opens below the trigger when comfortable room is available and
// flips above near the bottom edge. Escape, outside presses and the close button
// dismiss it; explicit close and Escape return focus to the trigger. Closed
// popups build no task rows. Passing a nil state returns an empty element.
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
	countVal := math.NaN()
	if len(o.Items) > 0 {
		countVal = float64(done)
	}
	triggerSize := button.Small
	if o.HideCount {
		triggerSize = button.Compact
	}
	trigger := button.Button(c, title, button.Options{
		Style: button.Style{
			Variant:      button.Quiet,
			Size:         triggerSize,
			IconOnly:     o.HideCount,
			Disabled:     o.Disabled,
			ReduceMotion: o.ReduceMotion,
		},
		Content: func() {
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
				motion.NumericText(c, count, countVal, motion.NumericOptions{
					Tempo:        motion.NumericDefault,
					ReduceMotion: o.ReduceMotion,
				}).SingleLine()
			}
		},
	}).Bind(&s.trigger).FontFeatures("tnum").Description(summary).Tooltip(title + " · " + summary).HasPopup(ui.PopupDialog)
	if !o.HideCount && len(o.Items) > 0 {
		trigger.Gap(6)
	}
	trigger.OnClick(func() { s.Open = !s.Open })
	mount.Bind(c, trigger, "todo-mount", s, func(s *TodoState) { s.Open = false })
	available := overlay.WatchAnchor(c, trigger, &s.Open, nil)
	trigger.Expanded(s.Open)
	var openPtr *bool
	var placement surface.Placement
	var scrollMaxH float32
	const (
		todoMaxPanelHeight   float32 = 340
		todoHeaderReserve    float32 = 76
		todoPreferBelowFloor float32 = 260
	)
	if available != nil {
		openPtr = &s.Open
		_, h := c.Size()
		bounds := trigger.Bounds()
		above := max(float32(0), bounds.Y-24)
		below := max(float32(0), h-bounds.Y-bounds.H-24)
		openBelow := below >= todoPreferBelowFloor || below >= above
		room := above
		placement = surface.PlacementAboveEnd
		if openBelow {
			room = below
			placement = surface.PlacementBelowEnd
		}
		panelMaxH := max(float32(1), min(todoMaxPanelHeight, room))
		scrollMaxH = max(float32(1), panelMaxH-todoHeaderReserve)
	}
	tok := theme.TokensOf(c)
	panel := surface.PopoverWith(c.Key("todo-popover-"+s.keyID()), trigger, openPtr, surface.PopoverOptions{
		Placement: placement,
		Width:     388,
		MaxHeight: todoMaxPanelHeight,
		NoPadding: true,
		NoScroll:  true,
	}, func() {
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
				ui.Text(c, title).FontSize(tok.Typography.Body).FontWeight(600).Grow(1).MinWidth(0)
				motion.NumericText(c, count, countVal, motion.NumericOptions{
					Tempo:        motion.NumericDefault,
					ReduceMotion: o.ReduceMotion,
				}).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Description(summary)
				button.IconButton(c, i18n.Text(c, "todoClose", nil), icons.X(), button.Style{Variant: button.Quiet, Size: button.Compact, ReduceMotion: o.ReduceMotion}).
					OnClick(func() {
						if available != nil && available() {
							s.Open = false
							s.trigger.Focus(c)
						}
					})
			})
		})
		ui.Scroll(c).FillWidth().MinHeight(0).MaxHeight(scrollMaxH).TrackScroll(&s.scroll).Scrollbars(true).Children(func() {
			todoList(c, o, title, 9).Padding(8, 18, 18, 18)
		})
	})
	if panel.Valid() {
		panel.Gap(0).Label(title)
		// Outside presses may focus a different control. Return only focus that
		// belonged to this popup, leaving that native outside-press behavior intact.
		if panel.Dismissed() && !panel.PressedOutside() && !trigger.PressedOutside() {
			s.trigger.Focus(c)
		}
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
	tok := theme.TokensOf(c)
	reduced := motion.Reduced(c, o.ReduceMotion)
	breathing := !reduced && !o.Disabled
	const breathPeriod = 1500 * time.Millisecond
	return row.Children(func() {
		for _, item := range o.Items {
			c.Key(item.ID)
			segment := ui.Box(c).Width(0).Grow(1).MinWidth(0).Height(2).Radius(theme.RadiusPill)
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
				progress = segment.AnimateTo("rail-t", 1, ui.Animation{Duration: theme.DurationNormal})
			}
			if item.Status == TodoInProgress && breathing {
				from, active, activeDim := st.from, tok.Progress.Active, tok.Progress.ActiveDim
				watch := paintutil.BindDisabledWatch(c, segment)
				pace := motion.PaceOf(c, motion.CadenceAmbient)
				segment.Draw(func(p *ui.Painter, r ui.Rect) {
					activePaint := active
					if paintutil.PaintActive(c, r, p.Visible()) && !watch.Disabled(c) {
						wave := paintutil.CosinePulse(p.Now(), breathPeriod)
						activePaint = active.Mix(activeDim, wave)
						motion.RequestFrame(p, pace)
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
	tok := theme.TokensOf(c)
	return ui.Column(c).FillWidth().MinWidth(0).Gap(4).Children(func() {
		if o.Loading {
			ui.Text(c, i18n.Text(c, "todoUpdating", nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Role(ui.RoleStatus).Padding(4, 0, 8, 0)
		}
		ui.Column(c).FillWidth().MinWidth(0).Role(ui.RoleList).Label(title).Children(func() {
			if len(o.Items) == 0 && !o.Loading {
				ui.Text(c, i18n.Text(c, "todoEmpty", nil)).FontSize(tok.Typography.Body).TextColor(tok.Text.Muted).Padding(12, 0)
			}
			for _, item := range o.Items {
				c.Key(item.ID)
				todoRow(c, item, o.ReduceMotion, rowPad)
			}
		})
	})
}

func todoRow(c *ui.Context, item TodoItem, reduced bool, rowPad float32) {
	tok := theme.TokensOf(c)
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
			label := ui.Text(c, text).FontSize(tok.Typography.Body).LineHeight(1.55).MinWidth(0)
			switch item.Status {
			case TodoCompleted:
				label.TextColor(tok.Text.Muted).Strikethrough()
			case TodoInProgress:
				label.FontWeight(500)
			default:
				label.TextColor(tok.Text.Muted)
			}
			if item.Detail != "" {
				ui.Text(c, item.Detail).FontSize(tok.Typography.Caption).LineHeight(1.55).TextColor(tok.Text.Muted)
			}
		})
	})
}
