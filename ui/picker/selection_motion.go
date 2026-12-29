package picker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	checksEnabled uint64 = 1
	markEnabled   uint64 = 2
	markSelected  uint64 = 1
)

type optionVisuals struct {
	ui.Reader[*theme.Tokens]
	// checks encodes (generation << 1) | enabledBit without a named struct memo.
	checks *ui.Memo[uint64]
}

func newOptionVisuals(tokens ui.Reader[*theme.Tokens], ro *resolvedSelectOpts, disabled ui.Reader[bool], choices *ui.Memo[*selectSnapshot], multi bool) optionVisuals {
	v := optionVisuals{Reader: tokens}
	if multi {
		c := ui.Current()
		v.checks = ui.NewMemo(func() uint64 {
			bits := choices.Get().gen << 1
			if c.WindowActive().Get() && !c.WindowHidden().Get() && !disabled.Get() && !ro.reduced.Get() {
				bits |= checksEnabled
			}
			return bits
		})
	}
	return v
}

func mountSelectionMark(v optionVisuals, selected, highlighted, pressed, disabled func() bool) {
	mark := ui.Box().AccessHidden(true).DimDisabled(false)
	mark.Style(s.Size(16, 16), s.NoShrink(true), s.BorderWidth(theme.BorderWidthBase), s.Dynamic(func() s.Attr {
		tok := v.Get()
		border := tok.Border.Control
		bg := s.Transparent
		if selected() {
			border = tok.Selection.Border
			bg, _ = tok.CheckFill()
		} else if highlighted() && !disabled() {
			border = themerecipe.MenuCheckboxBorder(tok, pressed())
		}
		return s.Of(s.Radius(tok.Radius.Small), s.BorderColor(border), s.Background(bg))
	}))

	visible := mark.InView(ui.InViewOptions{})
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
	// Encode (gen << 2) | (enabled << 1) | onBit on a scalar uint64 watch.
	readers.WatchUint64(func() uint64 {
		env := v.checks.Get()
		gen := env >> 1
		enabled := (env&checksEnabled != 0) && visible.Get() && !disabled()
		bits := gen << 2
		if enabled {
			bits |= markEnabled
		}
		if selected() {
			bits |= markSelected
		}
		return bits
	}, func(next, prev uint64) {
		nextOn := next&markSelected != 0
		prevOn := prev&markSelected != 0
		nextEnabled := next&markEnabled != 0
		on = nextOn
		target, spring := float32(0), choiceface.MarkStrokeExitSpring
		if nextOn {
			target, spring = 1, choiceface.MarkStrokeEnterSpring
		}
		if !nextEnabled || next&^markSelected != prev&^markSelected || nextOn == prevOn {
			set(target)
			return
		}
		// Give immediate confirmation through the short leg, then trace
		// the longer upstroke. A reversal keeps the current stroke length.
		if nextOn && progress == 0 {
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
func treeCheckReduced(reduced ui.Reader[bool], nodes *ui.Memo[*treeSnapshot]) ui.Reader[bool] {
	current := ui.NewMemo(func() uint64 { return nodes.Get().gen })
	stable := ui.NewSignal(current.Peek()).OwnedWrite()
	c := ui.Current()
	alive, queued := true, false
	ui.OnCleanup(func() { alive = false })
	readers.WatchUint64(current.Get, func(next, _ uint64) {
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
