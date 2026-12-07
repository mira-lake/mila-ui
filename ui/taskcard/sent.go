package taskcard

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type dispatchSignal struct {
	seen  bool
	phase Phase
	start time.Time
}

func sentCall(c *ui.Context, state *State, o Options) ui.Element {
	t, l := c.Theme(), defaults(c, o.Labels)
	tok := theme.TokensOf(c)
	var expanded *bool
	if state != nil {
		expanded = &state.Expanded
	}
	phase := o.Observation.Phase
	reduced := motion.Reduced(c, o.ReduceMotion)
	heading := card.ToolCallOptions{
		Name:         o.ToolName,
		NameWidth:    o.NameWidth,
		Summary:      o.Attempt.Title,
		Icon:         icons.Send(),
		IconColor:    o.IconColor,
		Status:       phaseLabel(o.Observation, l),
		ReduceMotion: reduced,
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
			heading.StatusColor = tok.Status.Info.Mark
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
	heading.Style = o.Style
	heading.Attention = o.Observation.Attention && !heading.Failed
	if o.Observation.Attention || o.Observation.Unread {
		heading.HeaderMetadata = func() {
			if o.Observation.Attention {
				renderAttentionChip(c.Key("attention"), l.Waiting, tok).MarginEnd(4)
			}
			if o.Observation.Unread {
				ui.Box(c.Key("unread")).Size(12, 14).Shrink(0).Center().Role(ui.RoleStatus).Label(l.Unread).Tooltip(l.Unread).Children(func() {
					ui.Box(c).Size(5, 5).Radius(theme.RadiusPill).Background(status.SessionUnreadColor(t))
				})
			}
		}
	}
	if o.Attempt.TargetID != "" && o.Actions.Session != "" && o.Actions.OnIntent != nil {
		heading.TrailingAction = &card.ToolCallAction{Icon: icons.ArrowUpRight(), Label: o.Actions.Session, Description: o.Attempt.Target, OnClick: func() {
			o.Actions.OnIntent(Intent{TaskID: o.Attempt.TaskID, AttemptID: o.Attempt.ID, Kind: OpenSession})
		}}
	}
	heading.Detail = func() {
		if o.Attempt.Title != "" {
			ui.Text(c, o.Attempt.Title).FillWidth().MinWidth(0).FontSize(tok.Typography.Body).FontWeight(500)
		}
		dispatchBody(c, state, o, l, tok.Text.Muted)
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, l.Instruction).Grow(1).MinWidth(0).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
			button.CopyButton(c, l.Copy, o.Attempt.Instruction, button.CopyButtonOptions{Style: button.Style{ReduceMotion: o.ReduceMotion, Size: button.Small, Variant: button.Quiet, IconOnly: true}})
			action(c, o, OpenDetails, o.Actions.Details)
		})
	}
	root := card.ToolCall(c, expanded, heading).AlignSelf(ui.Start)
	if o.MaxWidth > 0 && !math.IsInf(float64(o.MaxWidth), 0) {
		root.MaxWidth(o.MaxWidth)
	}
	if state != nil {
		state.signal.paint(c, root, o, tok.Status.Info.Mark)
	}
	return root
}

// A single short trace travels away from the dispatch icon when delivery is
// observed. Reading, opening a session and unrelated updates do not restart it.
func (s *dispatchSignal) paint(c *ui.Context, row ui.Element, o Options, ink ui.Color) {
	interactivePace := motion.PaceOf(c, motion.CadenceInteractive)
	phase := o.Observation.Phase
	if !s.seen || s.phase != phase {
		s.seen, s.phase, s.start = true, phase, time.Time{}
		if phase == Dispatched {
			s.start = c.Now()
		}
	}
	const duration = 740 * time.Millisecond
	if s.start.IsZero() || c.Now().Sub(s.start) >= duration || motion.Reduced(c, o.ReduceMotion) || !c.WindowActive() || c.WindowHidden() {
		return
	}
	rtl := c.Direction() == ui.RightToLeft
	start := s.start
	row.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !row.Valid() || row.IsDisabled() {
			return
		}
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
				if rtl {
					x = r.X + r.W - (x - r.X) - 3
				}
				p.Fill(ui.Rect{X: x, Y: r.Y + 1, W: 3, H: 1}, ink.Alpha(float32(math.Sin(math.Pi*f))*.42*(1-float32(i)/4)), .5)
			}
		}
		motion.RequestFrame(p, interactivePace)
	})
}
