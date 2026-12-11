package badge

import (
	"math"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type badgeExitSnapshot struct {
	opts Options
	text string
}

type cutoutEntry struct {
	c    *ui.Context
	read func() s.Color
}

var (
	cutoutMu    sync.Mutex
	cutoutStack []cutoutEntry
)

func colorSource[C s.ColorValue](v C) func() s.Color {
	switch x := any(v).(type) {
	case s.Color:
		return func() s.Color { return x }
	case func() s.Color:
		if x == nil {
			return func() s.Color { return s.Color{} }
		}
		return x
	case *ui.Signal[s.Color]:
		if x == nil {
			return func() s.Color { return s.Color{} }
		}
		return x.Get
	case *ui.Memo[s.Color]:
		if x == nil {
			return func() s.Color { return s.Color{} }
		}
		return x.Get
	default:
		return func() s.Color { return s.Color{} }
	}
}

func captureCutoutColor(c *ui.Context) func() s.Color {
	cutoutMu.Lock()
	defer cutoutMu.Unlock()
	for i := len(cutoutStack) - 1; i >= 0; i-- {
		if cutoutStack[i].c == c {
			return cutoutStack[i].read
		}
	}
	return nil
}

// WithCutoutColor supplies the painted backdrop for corner badges built
// synchronously inside build. Use it inside a card or panel's Children callback.
// A nested scope can supply a different backdrop. A zero color restores the
// theme canvas fallback. Explicit badge colors and NoCutout still take precedence.
func WithCutoutColor[C s.ColorValue](color C, build func()) {
	if build == nil {
		return
	}
	c := ui.Current()
	read := colorSource(color)
	cutoutMu.Lock()
	cutoutStack = append(cutoutStack, cutoutEntry{c: c, read: read})
	idx := len(cutoutStack) - 1
	cutoutMu.Unlock()
	defer func() {
		cutoutMu.Lock()
		// Pop the matching entry from top (LIFO on same goroutine; scan for safety),
		// zeroing the vacated tail slot so closed windows and closures can be GC'd.
		popIdx := -1
		if idx < len(cutoutStack) && cutoutStack[idx].c == c {
			popIdx = idx
		} else {
			for i := len(cutoutStack) - 1; i >= 0; i-- {
				if cutoutStack[i].c == c {
					popIdx = i
					break
				}
			}
		}
		if popIdx >= 0 {
			copy(cutoutStack[popIdx:], cutoutStack[popIdx+1:])
			cutoutStack[len(cutoutStack)-1] = cutoutEntry{}
			cutoutStack = cutoutStack[:len(cutoutStack)-1]
			if len(cutoutStack) == 0 {
				cutoutStack = nil
			}
		}
		cutoutMu.Unlock()
	}()
	build()
}

var (
	badgeEnterAnim = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationNormal, Bounce: .12}}
	badgeExitAnim  = ui.Animation{Duration: theme.DurationFast, Ease: ui.EaseIn}
)

// BadgeBox wraps target without changing target's layout dimensions and anchors
// a corner count, dot or presence badge over it. Toggling Invisible (or Count
// dropping to zero without ShowZero) scales the badge smoothly around its
// corner anchor and omits the overlay node once settled at zero. The overlay
// leaves pointer input to the target.
func BadgeBox[V OptionsValue](o V, target func()) ui.Element {
	c := ui.Current()
	baseTokens := theme.TokensOf()
	readOpts, optsDyn, initOpts := optionsSource(o)
	cutoutScope := captureCutoutColor(c)

	alive := true
	ui.OnCleanup(func() { alive = false })

	overrideTheme := ui.NewSignal[*ui.Theme](nil).OwnedWrite()
	tokens := ui.NewMemo(func() *theme.Tokens {
		if nt := overrideTheme.Get(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
		return baseTokens.Get()
	})
	ancestorDisabled := ui.NewSignal(false).OwnedWrite()

	wrap := ui.Row().Style(
		s.Direction(s.Horizontal),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	if optsDyn {
		wrap.Disabled(func() bool { return readOpts().Disabled })
	} else if initOpts.Disabled {
		wrap.Disabled(true)
	}

	dirSig := ui.NewSignal(ui.Untrack(c.Direction)).OwnedWrite()
	ui.Effect(func() {
		dir := c.Direction()
		if alive && wrap.Valid() {
			wrap.Children(func() { dir = ui.Untrack(c.Direction) })
		}
		dirSig.Set(dir)
	})

	initVisible := BadgeVisible(initOpts)
	initSnap := badgeExitSnapshot{}
	initScale := float32(0)
	if initVisible {
		initSnap = badgeExitSnapshot{opts: initOpts, text: BadgeDisplayText(initOpts)}
		initScale = 1
	}

	lastSnap := ui.NewSignal(initSnap).OwnedWrite()
	scaleAnim := ui.NewAnimated(initScale, badgeEnterAnim)
	inView := wrap.InView(ui.InViewOptions{})
	winHidden := c.WindowHidden()
	reduced := motion.Reduced(func() bool { return readOpts().ReduceMotion })

	type boxEnv struct {
		opts      Options
		visible   bool
		reduced   bool
		disabled  bool
		winHidden bool
		inView    bool
	}
	initialized := false
	ui.Watch(func() boxEnv {
		opts := readOpts()
		return boxEnv{
			opts:      opts,
			visible:   BadgeVisible(opts),
			reduced:   reduced.Get(),
			disabled:  opts.Disabled || ancestorDisabled.Get(),
			winHidden: winHidden.Get(),
			inView:    inView.Get(),
		}
	}, func(next, _ boxEnv) {
		targetScale := float32(0)
		if next.visible {
			targetScale = 1
			lastSnap.Set(badgeExitSnapshot{opts: next.opts, text: BadgeDisplayText(next.opts)})
		}
		instant := next.reduced || next.disabled || next.winHidden || !next.inView
		if !initialized {
			initialized = true
			snapAnimated(scaleAnim, targetScale)
			if !next.visible {
				lastSnap.Set(badgeExitSnapshot{})
			}
			return
		}
		if instant {
			snapAnimated(scaleAnim, targetScale)
			if !next.visible {
				lastSnap.Set(badgeExitSnapshot{})
			}
			return
		}
		if scaleAnim.Target() != targetScale || scaleAnim.Peek() != targetScale {
			anim := badgeExitAnim
			if next.visible {
				anim = badgeEnterAnim
			}
			scaleAnim.Animate(targetScale, anim)
		}
	})

	ui.Watch(scaleAnim.Settled, func(settled, _ bool) {
		if !alive || !settled {
			return
		}
		if scaleAnim.Peek() <= 0.01 && !BadgeVisible(ui.Untrack(readOpts)) {
			lastSnap.Set(badgeExitSnapshot{})
		}
	})

	showIndicator := ui.NewMemo(func() bool {
		return scaleAnim.Get() > 0.01
	})

	wrap.Children(func() {
		// Invisible 1x1 probe tracks ancestor Disabled and dynamic raw
		// ui.Themed(signal) updates without clobbering caller Draw/DrawOver.
		ui.Box().Style(
			s.Position(s.Absolute),
			s.Top(0), s.Left(0),
			s.Width(1), s.Height(1),
		).PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false).Draw(func(p *ui.Painter, _ ui.Rect) {
			if !alive {
				return
			}
			ownDis := ui.Untrack(func() bool { return readOpts().Disabled })
			if d := p.Disabled() && !ownDis; d != ancestorDisabled.Peek() {
				c.Post(func() {
					if alive {
						ancestorDisabled.Set(d)
					}
				})
			}
			base := baseTokens.Peek()
			nt := p.Theme()
			if resolvePaintTokens(base, nt) != base && nt != nil {
				if prev := overrideTheme.Peek(); prev == nil || *prev != *nt {
					cp := *nt
					c.Post(func() {
						if alive {
							overrideTheme.Set(&cp)
						}
					})
				}
			} else if overrideTheme.Peek() != nil {
				c.Post(func() {
					if alive {
						overrideTheme.Set(nil)
					}
				})
			}
		})

		if target != nil {
			target()
		}

		ui.Show(showIndicator, func() {
			readOverlayEnv := func() indicatorEnv {
				snap := lastSnap.Get()
				renderOpts := snap.opts
				// The outgoing glyph is paint-only while it scales away.
				renderOpts.Decorative = renderOpts.Decorative || !BadgeVisible(readOpts())

				tok := tokens.Get()
				cutout := resolveSymbolicColor(tok, renderOpts.CutoutColor)
				if !renderOpts.NoCutout && cutout.A == 0 {
					if cutoutScope != nil {
						cutout = resolveSymbolicColor(tok, cutoutScope())
					}
					if cutout.A == 0 {
						cutout = tok.Surface.Canvas
					}
				}
				ringWidth := float32(0)
				if !renderOpts.NoCutout && cutout.A != 0 {
					ringWidth = 2
					if renderOpts.Size == BadgeSmall {
						ringWidth = 1.5
					}
				}
				return indicatorEnv{
					opts:      renderOpts,
					text:      snap.text,
					cutout:    cutout,
					ringWidth: ringWidth,
				}
			}

			overlayWrap := ui.Box().IgnoreInput(true).Style(
				s.Position(s.Absolute),
				s.ZIndex(1),
				s.Dynamic(func() s.Attr {
					snap := lastSnap.Get()
					renderOpts := snap.opts
					anchor := renderOpts.Anchor
					if anchor == BadgeAnchorAuto {
						if renderOpts.Presence != PresenceNone {
							anchor = BadgeBottomEnd
						} else {
							anchor = BadgeTopEnd
						}
					}
					insetPct := float32(0)
					if renderOpts.Overlap == BadgeCircular {
						insetPct = badgeCircularInsetPct
					}
					rtl := dirSig.Get() == ui.RightToLeft
					onRight := (anchor == BadgeTopEnd || anchor == BadgeBottomEnd) != rtl
					onBottom := anchor == BadgeBottomEnd || anchor == BadgeBottomStart

					var attrs [4]s.Attr
					n := 0
					if onRight {
						attrs[n] = s.Right(s.Percent(insetPct))
						n++
					} else {
						attrs[n] = s.Left(s.Percent(insetPct))
						n++
					}
					if onBottom {
						attrs[n] = s.Bottom(s.Percent(insetPct))
						n++
					} else {
						attrs[n] = s.Top(s.Percent(insetPct))
						n++
					}
					return s.Of(attrs[:n]...)
				}),
				ui.LivePose(func() s.Transform {
					snap := lastSnap.Get()
					renderOpts := snap.opts
					anchor := renderOpts.Anchor
					if anchor == BadgeAnchorAuto {
						if renderOpts.Presence != PresenceNone {
							anchor = BadgeBottomEnd
						} else {
							anchor = BadgeTopEnd
						}
					}
					rtl := dirSig.Get() == ui.RightToLeft
					onRight := (anchor == BadgeTopEnd || anchor == BadgeBottomEnd) != rtl
					onBottom := anchor == BadgeBottomEnd || anchor == BadgeBottomStart

					overhang := float32(50)
					if renderOpts.Size == BadgeSmall && renderOpts.Overlap == BadgeRectangular {
						overhang = 34
					}
					tx, ty := -overhang, -overhang
					if onRight {
						tx = overhang
					}
					if onBottom {
						ty = overhang
					}
					sc := scaleAnim.Get()
					tr := s.Transform{
						X:        badgeOffset(renderOpts.Offset[0]),
						Y:        badgeOffset(renderOpts.Offset[1]),
						XPercent: tx,
						YPercent: ty,
					}
					if sc < .999 || sc > 1.001 {
						tr.Scale = sc
					}
					return tr
				}),
			)
			overlayWrap.Children(func() {
				renderIndicator(c, tokens, readOverlayEnv, true, cutoutScope, ancestorDisabled, true)
			})
		})
	})

	return wrap
}

func snapAnimated(x *ui.Animated, v float32) {
	if x == nil {
		return
	}
	if x.Peek() != v || !ui.Untrack(x.Settled) || x.Velocity() != 0 {
		x.Jump(v)
		x.Stop()
	}
}

func badgeOffset(v float32) float32 {
	if v >= -math.MaxFloat32 && v <= math.MaxFloat32 {
		return v
	}
	return 0
}
