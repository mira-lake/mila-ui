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
	visual indicatorVisual
	icon   *ui.SVG
	label  string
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

// Box wraps target in a layout container sized to target's intrinsic or explicit
// dimensions and anchors a corner count, dot, or presence badge over it. Place
// flex or percentage sizing (such as style.Grow or style.Width(style.Percent))
// on the returned Box element rather than inside target; Box stretches a
// flexible child to fill its width. Pass a negative n (such as -1) for
// count-free overlays (dot, icon, presence, or o.Text). Toggling Invisible (or
// n dropping to zero without ShowZero) scales the badge smoothly around its
// corner anchor and omits the overlay node once settled at zero. The overlay
// leaves pointer input to the target.
func Box[N prop.IntValue](n N, o Options, target func()) ui.Element {
	readCount, _ := normalizeInt(n)
	return mountBadgeBox(readCount, o, target)
}

func badgeWrapper() ui.Element {
	return ui.Box().BaseStyle(
		s.Align(s.Stretch),
		s.Justify(s.Center),
		s.Shrink(0),
	)
}

func mountBadgeBox(readCount func() int, o Options, target func()) ui.Element {
	c := ui.Current()
	cutoutScope := captureCutoutColor(c)
	overflowText := overflowCapLabel(o.Max)
	offsetX := badgeOffset(o.Offset[0])
	offsetY := badgeOffset(o.Offset[1])

	wrap := badgeWrapper()

	tokens := paintutil.ObserveTheme(wrap)
	disabled := paintutil.EffectiveDisabled(wrap)
	dirSig := mount.WatchDirection(c, wrap)

	readSnap := func() badgeExitSnapshot {
		v, icon := resolveIndicatorVisual(readCount, nil, o, overflowText, true)
		if !v.visible {
			return badgeExitSnapshot{}
		}
		return badgeExitSnapshot{
			visual: v,
			icon:   icon,
			label:  prop.ReadText(o.Label),
		}
	}

	var initSnap badgeExitSnapshot
	readers.Untrack(func() { initSnap = readSnap() })
	initVisible := initSnap.visual.visible
	initScale := float32(0)
	if initVisible {
		initScale = 1
	}

	curSnap := initSnap
	visualRev := ui.NewSignal[uint64](0).OwnedWrite()
	iconRev := ui.NewSignal[uint64](0).OwnedWrite()
	labelSig := ui.NewSignal(initSnap.label).OwnedWrite()
	liveVisible := ui.NewSignal(initVisible).OwnedWrite()

	setSnap := func(next badgeExitSnapshot) {
		if curSnap.visual != next.visual {
			curSnap.visual = next.visual
			visualRev.Set(visualRev.Peek() + 1)
		}
		if curSnap.icon != next.icon {
			curSnap.icon = next.icon
			iconRev.Set(iconRev.Peek() + 1)
		}
		if curSnap.label != next.label {
			curSnap.label = next.label
			labelSig.Set(next.label)
		}
	}

	scaleAnim := ui.NewAnimated(initScale, badgeEnterAnim)
	inView := wrap.InView(ui.InViewOptions{})
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	reduced := motion.Reduced()

	type badgeBoxEnv struct {
		snap                                                     badgeExitSnapshot
		visible, reduced, disabled, winHidden, winActive, inView bool
	}
	var nextEnv, prevEnv badgeBoxEnv
	hasPrev := false
	alive := true
	ui.OnCleanup(func() {
		alive = false
		curSnap = badgeExitSnapshot{}
		nextEnv = badgeBoxEnv{}
		prevEnv = badgeBoxEnv{}
	})

	readers.Watch(func() bool {
		snap := readSnap()
		nextEnv = badgeBoxEnv{
			snap:      snap,
			visible:   snap.visual.visible,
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
		liveVisible.Set(next.visible)
		targetScale := float32(0)
		if next.visible {
			targetScale = 1
			setSnap(next.snap)
		}
		instant := next.reduced || next.disabled || next.winHidden || !next.winActive || !next.inView || c.Instant()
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
			if !next.visible && ui.Untrack(scaleAnim.Settled) && scaleAnim.Peek() <= 0.01 {
				setSnap(badgeExitSnapshot{})
			}
		}
	})

	ui.Watch(scaleAnim.Settled, func(settled, _ bool) {
		if !alive || !settled {
			return
		}
		if scaleAnim.Peek() <= 0.01 && !liveVisible.Peek() {
			setSnap(badgeExitSnapshot{})
		}
	})

	readVisual := func() indicatorVisual {
		_ = visualRev.Get()
		return curSnap.visual
	}
	var readIcon func() *ui.SVG
	if o.Icon != nil {
		readIcon = func() *ui.SVG {
			_ = iconRev.Get()
			return curSnap.icon
		}
	}
	var readLabel func() string
	if o.Label != nil {
		readLabel = labelSig.Get
	}
	readDecorative := func() bool {
		// The outgoing glyph is paint-only while it scales away.
		return o.Decorative || !liveVisible.Get()
	}

	wrap.Children(func() {
		if target != nil {
			target()
		}

		ui.Show(func() bool { return scaleAnim.Get() > 0.01 }, func() {
			overlaySrc := indicatorSource{
				visual:     readVisual,
				icon:       readIcon,
				label:      readLabel,
				decorative: readDecorative,
			}

			overlayWrap := ui.Box().IgnoreInput(true).Style(
				s.Position(s.Absolute),
				s.ZIndex(1),
				s.Dynamic(func() s.Attr {
					v := readVisual()
					anchor := cornerAnchor(v)
					insetPct := float32(0)
					if v.overlap == Circular {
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
					v := readVisual()
					anchor := cornerAnchor(v)
					rtl := dirSig.Get() == ui.RightToLeft
					onRight := (anchor == TopEnd || anchor == BottomEnd) != rtl
					onBottom := anchor == BottomEnd || anchor == BottomStart

					overhang := float32(50)
					if v.size == Small && v.overlap == Rectangular {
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
						X:        offsetX,
						Y:        offsetY,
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
				renderIndicator(c, tokens, disabled, overlaySrc, true, cutoutScope, true)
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

func cornerAnchor(v indicatorVisual) BadgeAnchor {
	if v.anchor != AnchorAuto {
		return v.anchor
	}
	if classifyVisual(v)&shapeDot != 0 && v.presence != PresenceNone {
		return BottomEnd
	}
	return TopEnd
}
