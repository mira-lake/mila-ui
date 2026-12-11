package menu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/hold"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type menuHoldMotion struct {
	retract hold.RetractTracker
	pressed bool
}

func menuPureBlack(tok *theme.Tokens) ui.Color {
	return tok.ToneFromSeed(tok.Status.Danger.OnFill).OnFill
}

func holdPalette(tok *theme.Tokens) menucore.HoldPalette[ui.Color] {
	return menucore.HoldPalette[ui.Color]{
		EntryVisualPalette:         entryVisualPalette(tok),
		StatusDangerSurfacePressed: tok.Status.Danger.SurfacePressed,
		FocusRing:                  tok.Focus.Ring,
		ActionInlineHover:          tok.Action.InlineHover,
		BorderHairline:             tok.Border.Hairline,
		SelectionSurfacePressed:    tok.Selection.SurfacePressed,
		StatusInfoFill:             tok.Status.Info.Fill,
		StatusDangerFill:           tok.Status.Danger.Fill,
	}
}

// The row remains a native menu item. KeepOpen prevents short clicks from
// dismissing it; the focused panel retains arrows, typeahead, Tab and Escape.
func holdMenuItem(c *ui.Context, item, panel ui.Element, a ActionItem, tok *theme.Tokens, reduceMotion bool) bool {
	hint := i18n.Text(c, "holdHint", map[string]any{"seconds": a.HoldDuration.Seconds()})
	if a.Reason != "" {
		hint = a.Reason + "\n" + hint
	}
	item.KeepOpen().Description(hint)
	active := item.Highlighted() && panel.Focused()
	fired := hold.Input(c, item, panel, active, a.HoldDuration)
	m := ui.Local(item, "mila-menu-hold-motion", func() menuHoldMotion { return menuHoldMotion{} })
	pace := motion.PaceOf(c, motion.CadenceInteractive)
	reduced := motion.Reduced(c, reduceMotion)
	radius := tok.Radius.Control
	start := hold.Start(item)
	if start.IsZero() {
		allow := !reduced && !item.IsDisabled() && item.InView() && !c.WindowHidden()
		if !m.retract.Sync(c.Now(), allow, fired, hold.DefaultRetractBase, hold.DefaultRetractExtra) {
			return fired
		}
	} else {
		m.retract.TrackActive(start, a.HoldDuration)
		m.pressed = item.Pressed() && !item.IsDisabled()
	}
	spec := menucore.HoldColorSpec[ui.Color]{
		Danger:  a.Danger,
		Pressed: m.pressed,
	}
	if a.Highlight != nil {
		spec.HasHighlight = true
		spec.HighlightBg = a.Highlight.Background
		spec.HighlightText = a.Highlight.Text
	}
	pal := holdPalette(tok)
	colors := menucore.ResolveHoldColors(&uiColorOps, &pal, spec,
		func() ui.Color { return menuPureBlack(tok) },
		func(seed ui.Color) ui.Color { return tok.ToneFromSeed(seed).FillPressed },
	)
	fill, edge, edgeBack := colors.Fill, colors.Edge, colors.EdgeBack
	if !start.IsZero() {
		item.Draw(func(p *ui.Painter, bounds ui.Rect) {
			fraction := min(max(float32(p.Now().Sub(start))/float32(a.HoldDuration), 0), 1)
			hold.PaintFill(p, bounds, radius, fraction, fill, edge, edgeBack, fraction < 1, !reduced)
			if fraction < 1 {
				motion.RequestFrame(p, pace)
			}
		})
	} else {
		retractStart, retractDur, retractFrom := m.retract.RetractTiming()
		item.Draw(func(p *ui.Painter, bounds ui.Rect) {
			t := min(max(float32(p.Now().Sub(retractStart))/float32(retractDur), 0), 1)
			if t >= 1 {
				return
			}
			fraction, fillFade, edgeFade := hold.RetractSample(retractFrom, t)
			hold.PaintFill(
				p, bounds, radius, fraction,
				theme.ScaleAlpha(fill, fillFade),
				theme.ScaleAlpha(edge, edgeFade),
				theme.ScaleAlpha(edgeBack, edgeFade),
				true,
				true,
			)
			motion.RequestFrame(p, pace)
		})
	}
	return fired
}
