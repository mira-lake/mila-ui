package badge

import (
	"math"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type badgeExitSnapshot struct {
	item Item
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

func colorSource(value any) func() s.Color {
	switch v := value.(type) {
	case s.Color:
		return readers.Fixed(v)
	case func() s.Color:
		if v != nil {
			return v
		}
	case ui.Reader[s.Color]:
		if !readers.IsNil(v) {
			return v.Get
		}
	}
	return readers.Fixed(s.Color{})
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
	mountCutout(color, build)
}

func mountCutout(color any, build func()) {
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
// a corner count, dot or presence badge over it. Pass a negative n (such as -1)
// for count-free overlays (dot, icon, presence, or o.Text). Toggling Invisible
// (or n dropping to zero without ShowZero) scales the badge smoothly around its
// corner anchor and omits the overlay node once settled at zero. The overlay
// leaves pointer input to the target.
func BadgeBox[N prop.IntValue](n N, o Options, target func()) ui.Element {
	readCount, countLive := normalizeInt(n)
	return mountBadgeBox(readCount, countLive, o, target)
}

func mountBadgeBox(readCount func() int, countLive bool, o Options, target func()) ui.Element {
	c := ui.Current()
	cutoutScope := captureCutoutColor(c)
	alive := true
	ui.OnCleanup(func() { alive = false })

	wrap := ui.Row().Style(
		s.Direction(s.Horizontal),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
	)

	tokens := paintutil.ObserveTheme(wrap)
	disabled := paintutil.EffectiveDisabled(wrap)
	dirSig := mount.WatchDirection(c, wrap)

	readItem := func() Item {
		return resolveItem(readCount(), nil, o)
	}
	initItem := ui.Untrack(readItem)
	initVisible := BadgeVisible(initItem)
	initSnap := badgeExitSnapshot{}
	initScale := float32(0)
	if initVisible {
		initSnap = badgeExitSnapshot{item: initItem, text: BadgeDisplayText(initItem)}
		initScale = 1
	}

	lastSnap := ui.NewSignal(initSnap).OwnedWrite()
	scaleAnim := ui.NewAnimated(initScale, badgeEnterAnim)
	inView := wrap.InView(ui.InViewOptions{})
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	reduced := motion.Reduced(false)

	initialized := false
	var (
		prevItem                                                                 Item
		prevVisible, prevReduced, prevDisabled, prevHidden, prevActive, prevView bool
	)
	ui.Effect(func() {
		item := readItem()
		vis := BadgeVisible(item)
		isRed := reduced.Get()
		isDis := disabled.Get()
		isHidden := winHidden.Get()
		isActive := winActive.Get()
		isInView := inView.Get()
		if !alive {
			return
		}
		if initialized &&
			item == prevItem &&
			vis == prevVisible &&
			isRed == prevReduced &&
			isDis == prevDisabled &&
			isHidden == prevHidden &&
			isActive == prevActive &&
			isInView == prevView {
			return
		}
		prevItem = item
		prevVisible = vis
		prevReduced = isRed
		prevDisabled = isDis
		prevHidden = isHidden
		prevActive = isActive
		prevView = isInView

		targetScale := float32(0)
		if vis {
			targetScale = 1
			lastSnap.Set(badgeExitSnapshot{item: item, text: BadgeDisplayText(item)})
		}
		instant := isRed || isDis || isHidden || !isActive || !isInView
		if !initialized || instant {
			initialized = true
			paintutil.Snap(scaleAnim, targetScale)
			if !vis {
				lastSnap.Set(badgeExitSnapshot{})
			}
			return
		}
		if scaleAnim.Target() != targetScale || scaleAnim.Peek() != targetScale {
			anim := badgeExitAnim
			if vis {
				anim = badgeEnterAnim
			}
			scaleAnim.Animate(targetScale, anim)
		}
	})

	ui.Watch(scaleAnim.Settled, func(settled, _ bool) {
		if !alive || !settled {
			return
		}
		if scaleAnim.Peek() <= 0.01 && !BadgeVisible(ui.Untrack(readItem)) {
			lastSnap.Set(badgeExitSnapshot{})
		}
	})

	_ = countLive
	wrap.Children(func() {
		if target != nil {
			target()
		}

		ui.Show(func() bool { return scaleAnim.Get() > 0.01 }, func() {
			readOverlayEnv := func() indicatorEnv {
				snap := lastSnap.Get()
				renderItem := snap.item
				// The outgoing glyph is paint-only while it scales away.
				renderItem.Decorative = renderItem.Decorative || !BadgeVisible(readItem())

				tok := tokens.Get()
				cutout := paintutil.TokenColor(tok, renderItem.CutoutColor)
				if !renderItem.NoCutout && cutout.A == 0 {
					if cutoutScope != nil {
						cutout = paintutil.TokenColor(tok, cutoutScope())
					}
					if cutout.A == 0 {
						cutout = tok.Surface.Canvas
					}
				}
				ringWidth := float32(0)
				if !renderItem.NoCutout && cutout.A != 0 {
					ringWidth = 2
					if renderItem.Size == BadgeSmall {
						ringWidth = 1.5
					}
				}
				return indicatorEnv{
					item:      renderItem,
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
					renderItem := snap.item
					anchor := cornerAnchor(renderItem)
					insetPct := float32(0)
					if renderItem.Overlap == BadgeCircular {
						insetPct = badgeCircularInsetPct
					}
					x := s.InsetStart(s.Percent(insetPct))
					if anchor == BadgeTopEnd || anchor == BadgeBottomEnd {
						x = s.InsetEnd(s.Percent(insetPct))
					}
					y := s.Top(s.Percent(insetPct))
					if anchor == BadgeBottomEnd || anchor == BadgeBottomStart {
						y = s.Bottom(s.Percent(insetPct))
					}
					return s.Of(x, y)
				}),
				ui.LivePose(func() s.Transform {
					snap := lastSnap.Get()
					renderItem := snap.item
					anchor := cornerAnchor(renderItem)
					rtl := dirSig.Get() == ui.RightToLeft
					onRight := (anchor == BadgeTopEnd || anchor == BadgeBottomEnd) != rtl
					onBottom := anchor == BadgeBottomEnd || anchor == BadgeBottomStart

					overhang := float32(50)
					if renderItem.Size == BadgeSmall && renderItem.Overlap == BadgeRectangular {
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
						X:        badgeOffset(renderItem.Offset[0]),
						Y:        badgeOffset(renderItem.Offset[1]),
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
				renderIndicator(c, tokens, disabled, readOverlayEnv, true, cutoutScope, true)
			})
		})
	})

	return wrap
}

func badgeOffset(v float32) float32 {
	if v >= -math.MaxFloat32 && v <= math.MaxFloat32 {
		return v
	}
	return 0
}

func cornerAnchor(v Item) BadgeAnchor {
	if v.Anchor != BadgeAnchorAuto {
		return v.Anchor
	}
	if v.Presence != PresenceNone {
		return BadgeBottomEnd
	}
	return BadgeTopEnd
}
