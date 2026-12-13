package quotapool

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (card *detail) refreshPaint(el ui.Element, draw func(*ui.Painter, ui.Rect, *theme.Tokens, s.Color, bool)) {
	clock := newPaintClock(el, motion.CadenceAmbient)
	view := el.InView(ui.InViewOptions{})
	running := ui.NewMemo(func() bool { return card.pool.Get().Refreshing && !card.still.Get() && view.Get() })
	ui.Effect(func() {
		card.pool.Get()
		card.host.tokens.Get()
		if !running.Get() {
			clock.stop()
		}
		if view.Get() {
			el.Repaint()
		}
	})
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		pool := card.pool.Peek()
		if !pool.Refreshing || !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		animate := running.Peek() && !p.Disabled()
		tok := card.host.paintTokens(p)
		ink := refreshAccentTone(tok, p.Theme().Resolve(pool.Color))
		draw(p, r, tok, ink, animate)
		if animate {
			clock.request(p)
		}
	})
}

func (card *detail) sweep(root ui.Element) {
	root.Children(func() {
		strip := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Height(2)).
			PassThrough(true).IgnoreInput(true).AccessHidden(true)
		card.refreshPaint(strip, func(p *ui.Painter, r ui.Rect, tok *theme.Tokens, ink s.Color, on bool) {
			if !on {
				return
			}
			prog := float32(metercore.CyclePhase(p.Now(), 950*time.Millisecond))
			box := r
			box.H = root.LayoutBounds().H
			p.Clip(box, tok.Radius.Panel, func() {
				width := r.W * 0.38
				bar := ui.Rect{X: r.X - width + (r.W+width)*prog, Y: r.Y, W: width, H: r.H}
				p.FillGradient(bar, ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
					{At: 0, Color: s.Transparent}, {At: 0.5, Color: ink}, {At: 1, Color: s.Transparent},
				}}, 1)
			})
		})
	})
}

func peekAction(read func() func()) (fn func()) {
	readers.Untrack(func() { fn = read() })
	return fn
}

func (card *detail) refreshButton(action func() func()) {
	busy := func() bool { return card.pool.Get().Refreshing }
	label := func() string { return i18n.TextFor(i18n.ResolveLocaleIn(card.c), "quotaPoolRefreshDetail", nil) }
	btn := button.Button(label, button.Options{
		IconFunc: func() *ui.SVG {
			if busy() {
				return nil
			}
			return icons.RefreshCw()
		},
		Style: button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true, ReduceMotionFunc: card.still.Get},
	}).Key("quotapool-card-refresh").KeepFocus().Busy(busy)
	card.tooltip(btn, label)
	btn.Style(s.Dynamic(func() s.Attr {
		tok := card.host.tokens.Get()
		return s.Of(s.TextColor(tok.Text.Muted), s.Hover(s.TextColor(tok.Text.Primary)), s.Pressed(s.TextColor(tok.Text.Primary)))
	}))
	bindAction(btn, card.host.HostProbe, card.owner, card.available, func(bool) {
		if fn := peekAction(action); fn != nil {
			fn()
		}
	})
	card.refreshPaint(btn, func(p *ui.Painter, r ui.Rect, tok *theme.Tokens, ink s.Color, on bool) {
		const size = float32(spinner.XSmall)
		arc := ui.Rect{X: r.X + (r.W-size)/2, Y: r.Y + (r.H-size)/2, W: size, H: size}
		head := -math.Pi / 2
		if on {
			head += metercore.CyclePhase(p.Now(), 720*time.Millisecond) * 2 * math.Pi
		}
		spinnerpaint.PaintArc(p, arc, ink, tok.Border.Hairline, head)
	})
}
