package taskcard

import (
	"github.com/mira-lake/mila-ui/ui/motion"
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
	t, l := c.Theme(), defaults(c, o.Labels)
	tok := theme.TokensOf(c)
	var expanded *bool
	if state != nil {
		expanded = &state.Expanded
	}
	open := expanded == nil || *expanded
	phase := o.Observation.Phase
	failed := phase == Failed
	attention := o.Observation.Attention
	reduced := motion.Reduced(c, o.ReduceMotion)
	busy := phase == Running && !reduced
	var fill, edge ui.Color
	switch o.Style {
	case card.ToolCallSoft:
		fill, edge = tok.Surface.Subtle, tok.Border.Hairline
	case card.ToolCallOutlined:
		edge = tok.Border.Subtle
	}
	if busy {
		edge = tok.Selection.Border
	}
	if open {
		fill, edge = tok.Surface.Base, tok.Border.Base
	}
	switch {
	case failed:
		edge = tok.Status.Danger.Border
		fill = theme.Composite(tok.Status.Danger.Surface, tok.Surface.Canvas)
		if open {
			fill = theme.Composite(tok.Status.Danger.Surface, tok.Surface.Base)
		}
	case attention:
		edge = tok.Status.Warning.Border
		fill = theme.Composite(tok.Status.Warning.Surface, tok.Surface.Canvas)
		if open {
			fill = theme.Composite(tok.Status.Warning.Surface, tok.Surface.Base)
		}
	}
	if tok.Mode == theme.AppearanceBlack {
		fill = tok.Surface.Canvas
	}
	root := ui.Column(c).FillWidth().MinWidth(0).AlignSelf(ui.Start).Radius(tok.Radius.Card).Role(ui.RoleGroup)
	if !open && !failed && !attention && !busy && expanded != nil && root.Hovered() {
		switch o.Style {
		case card.ToolCallQuiet:
			edge = tok.Border.Subtle
		case card.ToolCallSoft:
			edge = tok.Border.Base
		case card.ToolCallOutlined:
			edge = tok.Border.Strong
		}
	}
	root.Background(fill).Border(1, edge)
	if open {
		tok.Shadow.Subtle.Apply(root)
	}
	if o.MaxWidth > 0 && !math.IsNaN(float64(o.MaxWidth)) && !math.IsInf(float64(o.MaxWidth), 0) {
		root.MaxWidth(o.MaxWidth)
	}
	return root.Children(func() {
		row := ui.Row(c.Key("head")).FillWidth().MinWidth(0).AlignItems(ui.Center)
		if state != nil {
			state.signal.paint(c, row, o, tok.Status.Info.Mark)
		}
		row.Children(func() {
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
			head := card.ToolCallHeader(c.Key("disclosure"), expanded, heading).Basis(0).Grow(1)
			if state != nil {
				head.Bind(&state.trigger)
			}
			if o.Observation.Attention {
				renderAttentionChip(c.Key("attention"), l.Waiting, tok).MarginEnd(4)
			}
			if o.Observation.Unread {
				ui.Box(c.Key("unread")).Size(12, 14).Shrink(0).Center().Role(ui.RoleStatus).Label(l.Unread).Tooltip(l.Unread).Children(func() {
					ui.Box(c).Size(5, 5).Radius(theme.RadiusPill).Background(status.SessionUnreadColor(t))
				})
			}
			if o.Attempt.TargetID != "" && o.Actions.Session != "" && o.Actions.OnIntent != nil {
				ui.Box(c.Key("divider")).Width(1).Height(12).Background(tok.Border.Hairline)
				ui.Row(c.Key("dest-wrap")).Padding(0, 4, 0, 2).Shrink(0).AlignItems(ui.Center).Children(func() {
					jump := ui.ButtonBase(c.Key("destination")).Size(26, 26).Shrink(0).Center().Radius(tok.Radius.Control).Cursor(ui.CursorPointer).
						Label(o.Actions.Session).Description(o.Attempt.Target).Tooltip(l.To + " " + o.Attempt.Target)
					tok.ConfigureFocusRing(jump, false).FocusRingOffset(-2)
					ink := tok.Text.Secondary
					if jump.Hovered() || jump.FocusVisible() {
						jump.Background(tok.Action.GhostHover)
						ink = tok.Action.InlineText
					}
					jump.Children(func() { ui.Icon(c, icons.ArrowUpRight()).Size(14, 14).TextColor(ink).AccessHidden(true) })
					jump.OnClick(func() {
						o.Actions.OnIntent(Intent{TaskID: o.Attempt.TaskID, AttemptID: o.Attempt.ID, Kind: OpenSession})
					})
				})
			}
		})
		innerRadius := theme.NestedRadius(tok.Radius.Card, theme.BorderWidthBase)
		ui.Column(c.Key("body")).FillWidth().MinWidth(0).Hidden(!open).Background(tok.Surface.Inset).Radius(0, 0, innerRadius, innerRadius).
			BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Hairline).Padding(10, 12, 10).Gap(8).Children(func() {
			if o.Attempt.Title != "" {
				ui.Text(c, o.Attempt.Title).FillWidth().MinWidth(0).FontSize(tok.Typography.Body).FontWeight(500)
			}
			dispatchBody(c, state, o, l, tok.Text.Muted)
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Text(c, l.Instruction).Grow(1).MinWidth(0).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
				button.CopyButton(c, l.Copy, o.Attempt.Instruction, button.CopyButtonOptions{Style: button.Style{ReduceMotion: o.ReduceMotion, Size: button.Small, Variant: button.Quiet, IconOnly: true}})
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
