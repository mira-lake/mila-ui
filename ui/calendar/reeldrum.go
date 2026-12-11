package calendar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type reelStage struct {
	*reelCard
	focusInk                                            ui.Color
	unavailable                                         bool
	specs                                               []calendarcore.ReelColSpec
	rowH, height, radius, fontSize, dateTimeGap, colonW float32
	rtl                                                 bool
}

type reelDrum struct {
	*reelStage
	index int
	spec  calendarcore.ReelColSpec
	col   *calendarcore.ReelColumnState
}

func (p *reelStage) render(c *ui.Context, availableWidth float32, compact, shortViewport bool, tok *theme.Tokens) (moving bool) {
	p.rowH, p.fontSize, p.height, p.radius = calendarcore.StageMetrics(compact, shortViewport)
	p.specs, p.fontSize, p.dateTimeGap, p.colonW = p.state.metrics.measureColumns(c, p.domain, availableWidth, p.fontSize)
	p.rtl = c.Direction() == ui.RightToLeft

	stage := ui.Box(c).FillWidth().Height(p.height).Clip()
	drawReelLens(stage, p.rowH, tok)
	stage.Children(func() {
		ui.Row(c.Key("reels")).Fill().Justify(ui.Center).AlignItems(ui.Center).Gap(0).Children(func() {
			for i, spec := range p.specs {
				if spec.Kind == calendarcore.ReelColHour && i > 0 && p.dateTimeGap > 0 {
					c.Key("date-time-gap")
					ui.Box(c).Size(p.dateTimeGap, p.rowH).Shrink(0).AccessHidden(true)
				}
				d := reelDrum{reelStage: p, index: i, spec: spec, col: &p.state.core.Cols[i]}
				if d.build(c.Key(spec.Key), tok) {
					moving = true
				}
				if spec.Kind == calendarcore.ReelColHour && i+1 < len(p.specs) && p.specs[i+1].Kind == calendarcore.ReelColMinute && p.colonW > 0 {
					c.Key("time-colon")
					colonColor := tok.Text.Primary
					if p.options.Disabled {
						colonColor = tok.Disabled.Text
					}
					ui.Box(c).Size(p.colonW, p.rowH).Shrink(0).Center().AccessHidden(true).Children(func() {
						ui.Text(c, ":").FontSize(p.fontSize).FontWeight(500).FontFeatures("tnum").TextColor(colonColor).SingleLine()
					})
				}
			}
		})
	})
	return moving
}

func (d reelDrum) build(c *ui.Context, tok *theme.Tokens) bool {
	styleTokens := theme.TokensOf(c)
	s, sp := d.state, d.spec
	idx := d.domain.IndexFor(s.core.Draft, sp.Kind)
	value, _ := d.entry(c, idx)
	lo, hi := calendarcore.ColumnBoundsRange(sp, s.core.Draft)
	e := ui.Box(c).Size(sp.Width, d.height).Shrink(0).
		Radius(styleTokens.Radius.Control).Focusable().FocusRing(false).
		Role(ui.RoleStepper).Label(sp.Label).Value(value).
		Range(float64(lo), float64(hi), float64(idx)).Step(1).
		Disabled(d.options.Disabled).ReadOnly(d.options.ReadOnly).Bind(&s.handles[d.index])

	if !d.unavailable && !d.options.ReadOnly {
		e.Cursor(ui.CursorPointer)
	}
	if s.core.RequestFocus && s.core.FocusCol == d.index && !d.unavailable {
		s.handles[d.index].Focus(c)
		s.core.RequestFocus = false
	}
	d.trackDrag(e)
	d.bindInput(c, e)
	moving := d.position(e)
	d.paint(c, e, tok)
	return moving
}
