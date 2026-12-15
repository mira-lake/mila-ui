package quotapool

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (card *detail) refreshPaint(el ui.Element, draw func(*ui.Painter, ui.Rect, *theme.Tokens, s.Color, bool)) {
	alive := mount.Alive()
	pacer := mount.NewFramePacer(card.c, el)
	pace := motion.PaceOf(motion.CadenceAmbient)
	view := el.InView(ui.InViewOptions{})
	running := ui.NewMemo(func() bool { return card.pool.Get().Refreshing && !card.still.Get() && view.Get() })
	ui.OnCleanup(func() {
		el = ui.Element{}
	})
	ui.Effect(func() {
		card.pool.Get()
		_ = paintutil.TokenStamp(card.host.tokens.Get())
		if !running.Get() {
			pacer.Cancel()
		}
		if *alive && el.Valid() && view.Get() {
			el.Repaint()
		}
	})
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !*alive {
			return
		}
		pool := card.pool.Peek()
		if !pool.Refreshing || !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		animate := running.Peek() && !p.Disabled()
		tok := card.host.paintTokens(p)
		ink := refreshAccentTone(tok, p.Theme().Resolve(pool.Color))
		draw(p, r, tok, ink, animate)
		if animate {
			pacer.Request(p, pace.Peek())
		}
	})
}

func (card *detail) sweep(root ui.Element) {
	root.Children(func() {
		strip := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Height(2)).
			PassThrough(true).IgnoreInput(true).AccessHidden(true)
		card.refreshPaint(strip, func(p *ui.Painter, r ui.Rect, tok *theme.Tokens, ink s.Color, on bool) {
			if !on || !root.Valid() {
				return
			}
			lb := root.LayoutBounds()
			if lb.H <= 0 {
				return
			}
			prog := float32(metercore.CyclePhase(p.Now(), 950*time.Millisecond))
			box := r
			box.H = lb.H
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

func (card *detail) refreshButton() {
	busy := func() bool { return card.pool.Get().Refreshing }
	label := i18n.Live(card.c, "quotaPoolRefreshDetail")
	btn := button.Button(label, button.Options{
		Icon: func() *ui.SVG {
			if busy() {
				return nil
			}
			return icons.RefreshCw()
		},
		Style: button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true},
	}).Key("quotapool-card-refresh").KeepFocus().Busy(busy)
	card.tooltip(btn, label)
	btn.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
		return s.Of(tok.Recipes.MutedAction, s.Pressed(s.TextColor(tok.Text.Primary)))
	}))
	if card.onRefresh != nil {
		bindAction(btn, func() cardAction { return card.owner() }, func() bool { return card.available() }, func(bool) {
			card.onRefresh()
		})
	}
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
