package sidebar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var guideAnimation = ui.Animation{Duration: theme.DurationSlow, Ease: ui.CubicBezier(.23, 1, .32, 1)}
var rowTransition = ui.Transition{Animation: ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseOut}, Position: true, Colors: true, Opacity: true, ExitDuration: theme.DurationFast}
var accordionRowTransition = ui.Transition{Animation: motion.DisclosureReveal(), Colors: true, Opacity: true}

func rowMotion(enabled func() bool) s.Attr {
	return s.Dynamic(func() s.Attr {
		if !enabled() {
			return s.Attr{}
		}
		return s.Of(ui.Animate(&rowTransition), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
	})
}

func accordionRowMotion(enabled func() bool) s.Attr {
	return s.Dynamic(func() s.Attr {
		if !enabled() {
			return s.Attr{}
		}
		return s.Of(ui.Animate(&accordionRowTransition), s.Enter(s.Collapse(true), s.Opacity(0)), s.Exit(s.Collapse(true), s.Opacity(0)))
	})
}

func chevron(open func() bool, reduced, rtl ui.Reader[bool], size float32, ink func() s.Color) {
	chevronWith(open, reduced.Get, rtl, size, motion.DisclosureTurn(), ink)
}

func chevronWith(open, instant func() bool, rtl ui.Reader[bool], size float32, anim ui.Animation, ink func() s.Color) {
	angle := ui.NewAnimated(0, anim)
	first := true
	readers.WatchInt(func() int {
		bits := 0
		if open() {
			bits |= 1
		}
		if instant() {
			bits |= 2
		}
		return bits
	}, func(state, _ int) {
		target := float32(-90)
		if state&1 != 0 {
			target = 0
		}
		if state&2 != 0 || first {
			angle.Jump(target)
		} else {
			angle.Set(target)
		}
		first = false
	})
	ui.Icon(icons.ChevronDown()).Style(s.Width(size), s.Height(size), s.NoShrink(true), s.TextColor(ink), s.Rotate(func() float32 {
		if rtl.Get() {
			return -angle.Get()
		}
		return angle.Get()
	})).IgnoreInput(true).AccessHidden(true)
}

type guideTarget struct {
	childID string
	stop    float32
}

type guideAnimState struct {
	trunk         guideTarget
	elbow, marker float32
	instant       bool
}

func (v *navView) animateGuides(row *navRow, item func() navItem) {
	row.trunk = ui.NewAnimated(0, guideAnimation)
	row.elbow = ui.NewAnimated(0, guideAnimation)
	row.marker = ui.NewAnimated(0, guideAnimation)
	first := true
	sample := func() guideAnimState {
		i := item()
		guides := v.model.Get().guides
		if i.guide < 0 || i.guide >= len(guides) {
			return guideAnimState{instant: true}
		}
		g := guides[i.guide]
		t := guideAnimState{trunk: g.target, instant: v.reduced.Get()}
		if g.current {
			t.elbow = 1
		}
		if i.depth == 0 && i.selected || i.active && !i.open {
			t.marker = 1
		}
		return t
	}
	var t, prevSt guideAnimState
	readers.Watch(func() bool {
		t = sample()
		return t == prevSt
	}, func() {
		if first || t.instant || (t.trunk.childID == prevSt.trunk.childID && t.trunk.stop != prevSt.trunk.stop) {
			row.trunk.Jump(t.trunk.stop)
		} else {
			row.trunk.Set(t.trunk.stop)
		}
		if first || t.instant {
			row.elbow.Jump(t.elbow)
			row.marker.Jump(t.marker)
		} else {
			row.elbow.Set(t.elbow)
			row.marker.Set(t.marker)
		}
		first = false
		prevSt = t
	})
	ui.Effect(func() { row.elbow.Get(); row.trunk.Get(); row.marker.Get(); v.tree.Repaint() })
}
