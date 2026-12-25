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

// Box wraps target without changing target's layout dimensions and anchors
// a corner count, dot or presence badge over it. Pass a negative n (such as -1)
// for count-free overlays (dot, icon, presence, or o.Text). Toggling Invisible
// (or n dropping to zero without ShowZero) scales the badge smoothly around its
// corner anchor and omits the overlay node once settled at zero. The overlay
// leaves pointer input to the target.
func Box[N prop.IntValue](n N, o Options, target func()) ui.Element {
	readCount, countLive := normalizeInt(n)
	return mountBadgeBox(readCount, countLive, o, target)
}

func badgeWrapper() ui.Element {
	return ui.Row().Style(
		s.Direction(s.Horizontal),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
}

func mountBadgeBox(readCount func() int, countLive bool, o Options, target func()) ui.Element {
	c := ui.Current()
	cutoutScope := captureCutoutColor(c)
	alive := true
	ui.OnCleanup(func() { alive = false })

	wrap := badgeWrapper()

	tokens := paintutil.ObserveTheme(wrap)
	disabled := paintutil.EffectiveDisabled(wrap)
	dirSig := mount.WatchDirection(c, wrap)

	readItem := func() Item {
		item := resolveItem(readCount(), nil, o)
		item.Offset[0] = badgeOffset(item.Offset[0])
		item.Offset[1] = badgeOffset(item.Offset[1])
		return item
	}
	var initItem Item
	readers.Untrack(func() { initItem = readItem() })
	initVisible := Visible(initItem)
	initSnap := badgeExitSnapshot{}
	initScale := float32(0)
	if initVisible {
		initSnap = badgeExitSnapshot{item: initItem, text: DisplayText(initItem)}
		initScale = 1
	}

	curSnap := initSnap
	snapRev := ui.NewSignal[uint64](0).OwnedWrite()
	setSnap := func(next badgeExitSnapshot) {
		if curSnap != next {
			curSnap = next
			snapRev.Set(snapRev.Peek() + 1)
		}
	}
	scaleAnim := ui.NewAnimated(initScale, badgeEnterAnim)
	inView := wrap.InView(ui.InViewOptions{})
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	reduced := motion.Reduced()

	type badgeBoxEnv struct {
		item                                                     Item
		visible, reduced, disabled, winHidden, winActive, inView bool
	}
	var nextEnv, prevEnv badgeBoxEnv
	hasPrev := false
	readers.Watch(func() bool {
		item := readItem()
		nextEnv = badgeBoxEnv{
			item:      item,
			visible:   Visible(item),
			reduced:   reduced.Get(),
			disabled:  disabled.Get(),
			winHidden: winHidden.Get(),
			winActive: winActive.Get(),
			inView:    inView.Get(),
		}
		return hasPrev && nextEnv == prevEnv
	}, func() {
		first := !hasPrev
		next := nextEnv
		prevEnv = nextEnv
		hasPrev = true
		if !alive {
			return
		}
		targetScale := float32(0)
		if next.visible {
			targetScale = 1
			setSnap(badgeExitSnapshot{item: next.item, text: DisplayText(next.item)})
		}
		instant := next.reduced || next.disabled || next.winHidden || !next.winActive || !next.inView
		if first || instant {
			paintutil.Snap(scaleAnim, targetScale)
			if !next.visible {
				setSnap(badgeExitSnapshot{})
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
		var cur Item
		readers.Untrack(func() { cur = readItem() })
		if scaleAnim.Peek() <= 0.01 && !Visible(cur) {
			setSnap(badgeExitSnapshot{})
		}
	})

	_ = countLive
	wrap.Children(func() {
		if target != nil {
			target()
		}

		ui.Show(func() bool { return scaleAnim.Get() > 0.01 }, func() {
			readOverlayEnv := func() indicatorEnv {
				_ = snapRev.Get()
				snap := curSnap
				renderItem := snap.item
				// The outgoing glyph is paint-only while it scales away.
				renderItem.Decorative = renderItem.Decorative || !Visible(readItem())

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
					if renderItem.Size == Small {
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
					_ = snapRev.Get()
					snap := curSnap
					renderItem := snap.item
					anchor := cornerAnchor(renderItem)
					insetPct := float32(0)
					if renderItem.Overlap == Circular {
						insetPct = badgeCircularInsetPct
					}
					x := s.InsetStart(s.Percent(insetPct))
					if anchor == TopEnd || anchor == BottomEnd {
						x = s.InsetEnd(s.Percent(insetPct))
					}
					y := s.Top(s.Percent(insetPct))
					if anchor == BottomEnd || anchor == BottomStart {
						y = s.Bottom(s.Percent(insetPct))
					}
					return s.Of(x, y)
				}),
				ui.LivePose(func() s.Transform {
					_ = snapRev.Get()
					snap := curSnap
					renderItem := snap.item
					anchor := cornerAnchor(renderItem)
					rtl := dirSig.Get() == ui.RightToLeft
					onRight := (anchor == TopEnd || anchor == BottomEnd) != rtl
					onBottom := anchor == BottomEnd || anchor == BottomStart

					overhang := float32(50)
					if renderItem.Size == Small && renderItem.Overlap == Rectangular {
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
	if v == 0 {
		return 0
	}
	if v >= -math.MaxFloat32 && v <= math.MaxFloat32 {
		return v
	}
	return 0
}

func cornerAnchor(v Item) BadgeAnchor {
	if v.Anchor != AnchorAuto {
		return v.Anchor
	}
	if v.Presence != PresenceNone {
		return BottomEnd
	}
	return TopEnd
}
