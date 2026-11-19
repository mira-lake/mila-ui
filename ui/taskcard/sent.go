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
	root := ui.Column(c).FillWidth().MinWidth(0).AlignSelf(ui.Start).Radius(6).Border(1, t.Border.Alpha(.68)).Role(ui.RoleGroup)
	if o.MaxWidth > 0 {
		root.MaxWidth(o.MaxWidth)
	}
	var expanded *bool
	if state != nil {
		expanded = &state.Expanded
	}
	open := expanded == nil || *expanded
	return root.Children(func() {
		row := ui.Row(c.Key("head")).FillWidth().MinWidth(0).AlignItems(ui.Center)
		if state != nil {
			state.signal.paint(c, row, o)
		}
		row.Children(func() {
			phase := o.Observation.Phase
			heading := card.ToolCallOptions{Name: o.ToolName, NameWidth: o.NameWidth, Summary: o.Attempt.Title, Icon: icons.Send(), Status: phaseLabel(o.Observation, l)}
			if o.Attempt.Target != "" {
				heading.ExpandedSummary = l.To + " " + o.Attempt.Target
			}
			switch phase {
			case Dispatched, Queued:
				heading.StatusColor = t.TextMuted
			case Running:
				heading.Busy = !o.ReduceMotion
				heading.StatusColor = t.Focus
			case Returned:
				heading.Succeeded = true
			case Failed:
				heading.Failed = true
			case Interrupted:
				heading.StatusIcon = icons.Pause()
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
				ui.Box(c.Key("divider")).Width(1).Height(12).Background(t.Border.Alpha(.7))
				jump := ui.ButtonBase(c.Key("destination")).Size(30, 28).Shrink(0).Center().Radius(5).Cursor(ui.CursorPointer).
					FocusRingOffset(-3).Label(o.Actions.Session).Description(o.Attempt.Target).Tooltip(l.To + " " + o.Attempt.Target)
				ink := t.Focus.Mix(t.TextMuted, .52)
				if jump.Hovered() || jump.FocusVisible() {
					jump.Background(t.Focus.Alpha(.08))
					ink = t.Focus
				}
				jump.Children(func() { ui.Icon(c, icons.ArrowUpRight()).Size(15, 15).TextColor(ink).AccessHidden(true) })
				jump.OnClick(func() {
					o.Actions.OnIntent(Intent{TaskID: o.Attempt.TaskID, AttemptID: o.Attempt.ID, Kind: OpenSession})
				})
			}
		})
		ui.Column(c.Key("body")).FillWidth().MinWidth(0).Hidden(!open).Padding(6, 12, 8).Gap(6).Children(func() {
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
