package picker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type optionVisuals struct {
	ui.Reader[*theme.Tokens]
	checks ui.Reader[checkEnvironment]
}

type checkEnvironment struct {
	generation uint64
	enabled    bool
}

func newOptionVisuals(tokens ui.Reader[*theme.Tokens], ro *resolvedSelectOpts, disabled ui.Reader[bool], choices *ui.Memo[*selectSnapshot], multi bool) optionVisuals {
	v := optionVisuals{Reader: tokens}
	if multi {
		c := ui.Current()
		v.checks = readers.Memo(func() checkEnvironment {
			return checkEnvironment{
				generation: choices.Get().gen,
				enabled:    c.WindowActive().Get() && !c.WindowHidden().Get() && !disabled.Get() && !ro.reduced.Get(),
			}
		})
	}
	return v
}

func mountSelectionMark(v optionVisuals, selected, highlighted, disabled func() bool) {
	mark := ui.Box().AccessHidden(true).DimDisabled(false)
	mark.Style(s.Size(16, 16), s.NoShrink(true), s.BorderWidth(theme.BorderWidthBase), s.Dynamic(func() s.Attr {
		tok := v.Get()
		border := tok.Border.Control
		bg := s.Transparent
		if selected() {
			border = tok.Selection.Border
			bg, _ = tok.CheckFill()
		} else if highlighted() && !disabled() {
			border = tok.Border.Strong
		}
		return s.Of(s.Radius(tok.Radius.Small), s.BorderColor(border), s.Background(bg))
	}))

	visible := mark.InView(ui.InViewOptions{})
	type state struct {
		checkEnvironment
		on bool
	}
	var on bool
	var progress float32
	set := func(next float32) {
		if next != progress {
			progress = next
			mark.Repaint()
		}
	}
	// Watch owns the spring only for a changed, visible choice. Leaving the
	// viewport, replacing the source or retiring the row drops it entirely.
	readers.WatchSnapshot(func() state {
		env := v.checks.Get()
		env.enabled = env.enabled && visible.Get() && !disabled()
		return state{env, selected()}
	}, func(next, prev state) {
		on = next.on
		target, spring := float32(0), choiceface.MarkStrokeExitSpring
		if next.on {
			target, spring = 1, choiceface.MarkStrokeEnterSpring
		}
		if !next.enabled || next.checkEnvironment != prev.checkEnvironment || next.on == prev.on {
			set(target)
			return
		}
		// Give immediate confirmation through the short leg, then trace
		// the longer upstroke. A reversal keeps the current stroke length.
		if next.on && progress == 0 {
			set(1.0 / 3)
		}
		stroke := ui.NewAnimated(progress, spring)
		ui.Effect(func() { set(stroke.Get()) })
		stroke.Set(target)
	})

	mark.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if progress <= 0 {
			return
		}
		tok := paintutil.PaintTokens(v.Peek(), p.Theme())
		fill, ink := tok.CheckFill()
		if !on {
			// Keep a contrasting ground beneath the retracting stroke.
			alpha := min(1, progress*2)
			p.Fill(r, paintutil.Color(p.Theme(), fill).Alpha(alpha), tok.Radius.Small)
			p.Border(r, paintutil.Color(p.Theme(), tok.Selection.Border).Alpha(alpha), theme.BorderWidthBase, tok.Radius.Small)
			ink = paintutil.Color(p.Theme(), ink).Alpha(alpha)
		}
		box := ui.Rect{X: r.X + (r.W-12)/2, Y: r.Y + (r.H-12)/2, W: 12, H: 12}
		// This smaller check has a thinner stroke than the square checkbox.
		// Its two diagonals advance equally in x, from 3 to 21 including
		// the round caps in the 24-unit view box.
		if progress < 1 {
			clip := box
			clip.W *= (3 + 18*progress) / 24
			p.Clip(clip, 0, func() { p.Icon(icons.Check(), box, ink) })
			return
		}
		p.Icon(icons.Check(), box, ink)
	})
}

// A replacement subtree can change a parent's derived check without a
// toggle. All rows share one gate until the new counts have propagated.
func treeCheckReduced(reduced ui.Reader[bool], nodes *ui.Memo[*treeSnapshot], cascade func() bool) ui.Reader[bool] {
	type source struct {
		generation uint64
		cascade    bool
	}
	current := readers.Memo(func() source { return source{nodes.Get().gen, cascade()} })
	stable := ui.NewSignal(current.Peek()).OwnedWrite()
	c := ui.Current()
	alive, queued := true, false
	ui.OnCleanup(func() { alive = false })
	readers.WatchSnapshot(current.Get, func(next, _ source) {
		if queued || next == stable.Peek() {
			return
		}
		queued = true
		c.Post(func() {
			queued = false
			if alive {
				stable.Set(current.Peek())
			}
		})
	})
	return ui.NewMemo(func() bool {
		return current.Get() != stable.Get() || reduced.Get()
	})
}
