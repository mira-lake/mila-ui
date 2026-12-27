package quotapool

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type refreshColor struct {
	version   *ui.Memo[uint64]
	seed, ink s.Color
}

// Only the derived ink is shared. A painter with a local theme override
// still resolves its own accent on the first frame of a theme change.
func (card *detail) bindRefreshColor() {
	var busy bool
	var color s.Color
	source := readers.VersionMemo(func() bool {
		p := card.pool.Get()
		if busy == p.Refreshing && (!busy || color == p.Color) {
			return false
		}
		busy, color = p.Refreshing, p.Color
		return true
	})
	card.accent.version = readers.VersionMemo(func() bool {
		source.Get()
		if busy {
			tok := card.host.tokens.Get()
			card.accent.seed = tok.Native.Resolve(color)
			card.accent.ink = refreshAccentTone(tok, card.accent.seed)
		}
		return true
	})
}

func (card *detail) refreshPaint(el ui.Element, animatedOnly bool, draw func(*ui.Painter, ui.Rect, *theme.Tokens, s.Color, bool)) {
	alive := mount.Alive()
	pacer := mount.NewFramePacer(card.c, el)
	pace := motion.PaceOf(motion.CadenceAmbient)
	gate := overlay.TrackAvailability(el, nil, nil)
	view := ui.NewMemo(func() bool { return gate.Get().InView })
	running := ui.NewMemo(func() bool { return card.pool.Get().Refreshing && !card.still.Get() && view.Get() })
	ui.OnCleanup(func() {
		el = ui.Element{}
	})
	ui.Effect(func() {
		card.accent.version.Get()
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
		if animatedOnly && !animate {
			return
		}
		tok := card.host.paintTokens(p)
		card.accent.version.Peek()
		seed := p.Theme().Resolve(pool.Color)
		ink := card.accent.ink
		if tok != card.host.tokens.Peek() || seed != card.accent.seed {
			ink = refreshAccentTone(tok, seed)
		}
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
		card.refreshPaint(strip, true, func(p *ui.Painter, r ui.Rect, tok *theme.Tokens, ink s.Color, on bool) {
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
				clear := paintutil.TransparentOf(ink)
				stops := [3]ui.GradientStop{
					{At: 0, Color: clear},
					{At: 0.5, Color: ink},
					{At: 1, Color: clear},
				}
				p.FillGradient(bar, ui.LinearGradient{Angle: 90, Stops: stops[:]}, 1)
			})
		})
	})
}

func (card *detail) refreshButton() {
	busy := func() bool { return card.pool.Get().Refreshing }
	interactive := card.onRefresh != nil
	label := i18n.Live(card.c, "quotaPoolRefreshDetail")
	btn := button.Button(label, button.Options{
		Icon: func() *ui.SVG {
			if busy() {
				return nil
			}
			return icons.RefreshCw()
		},
		Style: button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true, NoTabStop: !interactive},
	}).Key("quotapool-card-refresh").KeepFocus().Busy(busy)
	if interactive {
		refreshing := i18n.Live(card.c, "quotaPoolRefreshing")
		status := func() string {
			if busy() {
				return refreshing()
			}
			return label()
		}
		card.tooltip(btn, status)
	} else {
		btn.Tooltip("").Style(s.Cursor(s.CursorDefault))
	}
	btn.Style(tokensStyle(card.host.tokens, func(tok *theme.Tokens) s.Attr {
		if !interactive {
			return s.Of(s.Background(s.Transparent), s.BorderColor(s.Transparent), s.TextColor(tok.Text.Muted))
		}
		return s.Of(tok.Recipes.MutedAction, s.Pressed(s.TextColor(tok.Text.Primary)))
	}))
	if interactive {
		bindAction(btn, func() cardAction { return card.owner() }, func() bool { return card.available() && !card.pool.Peek().Refreshing }, func(bool) {
			card.onRefresh()
		})
	}
	card.refreshPaint(btn, false, func(p *ui.Painter, r ui.Rect, tok *theme.Tokens, ink s.Color, on bool) {
		const size = float32(spinner.XSmall)
		arc := ui.Rect{X: r.X + (r.W-size)/2, Y: r.Y + (r.H-size)/2, W: size, H: size}
		head := -math.Pi / 2
		if on {
			head += metercore.CyclePhase(p.Now(), 720*time.Millisecond) * 2 * math.Pi
		}
		spinnerpaint.PaintArc(p, arc, ink, tok.Border.Hairline, head)
	})
}
