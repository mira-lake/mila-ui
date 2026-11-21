package taskcard

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type dispatchSignal struct {
	seen  bool
	phase Phase
	start time.Time
}

func sentCall(c *ui.Context, state *State, o Options) ui.Element {
	t, l := c.Theme(), defaults(o.Labels)
	black := theme.ModeOf(t) == theme.AppearanceBlack
	var expanded *bool
	if state != nil {
		expanded = &state.Expanded
	}
	open := expanded == nil || *expanded
	phase := o.Observation.Phase
	failed := phase == Failed
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	busy := phase == Running && !reduced
	var fill, edge ui.Color
	switch o.Style {
	case card.ToolCallSoft:
		if t.Dark {
			fill, edge = t.Text.Alpha(.024), t.Border.Alpha(.26)
		} else {
			fill, edge = t.Text.Alpha(.022), t.Border.Alpha(.30)
		}
	case card.ToolCallOutlined:
		if black {
			edge = t.Border.Alpha(.58)
		} else if t.Dark {
			edge = t.Border.Alpha(.42)
		} else {
			edge = t.Border.Alpha(.48)
		}
	}
	if busy {
		if black {
			edge = t.Border.Alpha(.72)
		} else if t.Dark {
			edge = t.Border.Alpha(.54)
		} else {
			edge = t.Border.Alpha(.58)
		}
	}
	if open {
		if t.Dark {
			fill = t.Surface.Alpha(.50)
		} else {
			fill = t.Surface.Alpha(.64)
		}
		edge = t.Border.Alpha(.84)
		if black {
			edge = t.Border
		}
	}
	if failed {
		if open {
			fill = t.Surface.Mix(t.Danger, .06).Alpha(.68)
			edge = t.Border.Mix(t.Danger, .52)
		} else {
			fill = t.Danger.Alpha(.05)
			edge = t.Border.Mix(t.Danger, .46)
		}
		if black {
			edge = t.Border.Mix(t.Danger, .58)
		}
	}
	if black {
		fill = t.Background
	}
	root := ui.Column(c).FillWidth().MinWidth(0).AlignSelf(ui.Start).Radius(7).Role(ui.RoleGroup)
	if !open && !failed && !busy && expanded != nil && root.Hovered() {
		switch o.Style {
		case card.ToolCallQuiet:
			if black {
				edge = t.Border.Alpha(.52)
			} else {
				edge = t.Border.Alpha(.38)
			}
		case card.ToolCallSoft:
			if black {
				edge = t.Border.Alpha(.68)
			} else {
				edge = t.Border.Alpha(.46)
			}
		case card.ToolCallOutlined:
			if black {
				edge = t.Border.Alpha(.80)
			} else {
				edge = t.Border.Alpha(.60)
			}
		}
	}
	root.Background(fill).Border(1, edge)
	if open && !black {
		shade := float32(.055)
		if t.Dark {
			shade = .14
		}
		root.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, shade))
	}
	if o.MaxWidth > 0 {
		root.MaxWidth(o.MaxWidth)
	}
	detailBg := t.Background.Alpha(.54)
	if t.Dark {
		detailBg = t.Background.Alpha(.46)
	}
	if black {
		detailBg = t.Background
	}
	return root.Children(func() {
		row := ui.Row(c.Key("head")).FillWidth().MinWidth(0).AlignItems(ui.Center)
		if state != nil {
			state.signal.paint(c, row, o)
		}
		row.Children(func() {
			heading := card.ToolCallOptions{
				Name:      o.ToolName,
				NameWidth: o.NameWidth,
				Summary:   o.Attempt.Title,
				Icon:      icons.Send(),
				IconColor: o.IconColor,
				Status:    phaseLabel(o.Observation, l),
			}
			if o.Attempt.Target != "" {
				heading.ExpandedSummary = l.To + " " + o.Attempt.Target
			}
			switch phase {
			case Dispatched:
				heading.StatusIcon = icons.Circle()
			case Queued:
				heading.StatusIcon = icons.Clock()
			case Running:
				heading.HideStatusText = true
				if reduced {
					heading.StatusIcon = icons.LoaderCircle()
					heading.StatusColor = t.Focus
				} else {
					heading.Busy = true
				}
			case Returned:
				heading.Succeeded = true
			case Failed:
				heading.Failed = true
			case Interrupted:
				heading.StatusIcon = icons.CirclePause()
			case Canceled:
				heading.StatusIcon = icons.CircleSlash()
			default:
				heading.StatusIcon = icons.CircleDashed()
			}
			head := card.ToolCallHeader(c.Key("disclosure"), expanded, heading).Basis(0).Grow(1)
			if state != nil {
				head.Bind(&state.trigger)
			}
			if o.Observation.Attention {
				status.SessionStatusDot(c.Key("attention"), status.SessionStatusOptions{Tone: status.SessionWaiting, Label: l.Waiting})
			}
			if o.Observation.Unread {
				ui.Box(c.Key("unread")).Size(12, 14).Shrink(0).Center().Role(ui.RoleStatus).Label(l.Unread).Tooltip(l.Unread).Children(func() {
					ui.Box(c).Size(5, 5).Radius(3).Background(status.SessionUnreadColor(t))
				})
			}
			if o.Attempt.TargetID != "" && o.Actions.Session != "" && o.Actions.OnIntent != nil {
				ui.Box(c.Key("divider")).Width(1).Height(12).Background(t.Border.Alpha(.42))
				ui.Row(c.Key("dest-wrap")).Padding(0, 4, 0, 2).Shrink(0).AlignItems(ui.Center).Children(func() {
					jump := ui.ButtonBase(c.Key("destination")).Size(26, 26).Shrink(0).Center().Radius(5).Cursor(ui.CursorPointer).
						FocusRingOffset(-2).Label(o.Actions.Session).Description(o.Attempt.Target).Tooltip(l.To + " " + o.Attempt.Target)
					ink := t.TextMuted.Mix(t.Text, .18)
					if jump.Hovered() || jump.FocusVisible() {
						if black {
							jump.Border(1, t.Focus)
						} else {
							jump.Background(t.Focus.Alpha(.10))
						}
						ink = t.Focus
					}
					jump.Children(func() { ui.Icon(c, icons.ArrowUpRight()).Size(14, 14).TextColor(ink).AccessHidden(true) })
					jump.OnClick(func() {
						o.Actions.OnIntent(Intent{TaskID: o.Attempt.TaskID, AttemptID: o.Attempt.ID, Kind: OpenSession})
					})
				})
			}
		})
		ui.Column(c.Key("body")).FillWidth().MinWidth(0).Hidden(!open).Background(detailBg).Radius(0, 0, 6, 6).
			BorderWidth(1, 0, 0, 0).BorderColor(t.Border.Alpha(.44)).Padding(10, 12, 10).Gap(8).Children(func() {
			if o.Attempt.Title != "" {
				ui.Text(c, o.Attempt.Title).FillWidth().MinWidth(0).FontSize(theme.FontBody).FontWeight(500)
			}
			dispatchBody(c, state, o, l)
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Text(c, l.Instruction).Grow(1).MinWidth(0).FontSize(theme.FontCaption).TextColor(t.TextMuted)
				button.CopyButton(c, l.Copy, o.Attempt.Instruction, button.CopyButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet, IconOnly: true}})
				action(c, o, OpenDetails, o.Actions.Details)
			})
		})
		if open && state != nil {
			c.OnShortcut(0, ui.KeyEscape, func() { state.Expanded = false; state.trigger.Focus(c) })
		}
	})
}

// A single short trace travels away from the dispatch icon when delivery is
// observed. Reading, opening a session and unrelated updates do not restart it.
func (s *dispatchSignal) paint(c *ui.Context, row ui.Element, o Options) {
	phase := o.Observation.Phase
	if !s.seen || s.phase != phase {
		s.seen, s.phase, s.start = true, phase, time.Time{}
		if phase == Dispatched {
			s.start = c.Now()
		}
	}
	const duration = 740 * time.Millisecond
	if s.start.IsZero() || c.Now().Sub(s.start) >= duration || o.ReduceMotion || c.Preferences().ReduceMotion || !c.WindowActive() || c.WindowHidden() {
		return
	}
	start, ink := s.start, c.Theme().Focus
	row.DrawOver(func(p *ui.Painter, r ui.Rect) {
		v := p.Visible()
		if max(v.X, r.X) >= min(v.X+v.W, r.X+r.W) || max(v.Y, r.Y) >= min(v.Y+v.H, r.Y+r.H) {
			return
		}
		f := p.Now().Sub(start).Seconds() / duration.Seconds()
		if f < 0 || f >= 1 {
			return
		}
		end := r.X + 10 + float32(f)*min(float32(72), r.W/3)
		for i := range 4 {
			x := end - float32(i*3)
			if x > r.X+5 {
				p.Fill(ui.Rect{X: x, Y: r.Y + 1, W: 3, H: 1}, ink.Alpha(float32(math.Sin(math.Pi*f))*.42*(1-float32(i)/4)), .5)
			}
		}
		p.AnimationFrameRate(30)
	})
}
