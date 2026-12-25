package paintutil

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PassiveCanvas adds a decorative child outside hit testing and accessibility.
func PassiveCanvas(host ui.Element, style s.Attr) (ui.Element, bool) {
	return canvas(host, style, true)
}

// PassiveLeaf avoids changing pointer flags while a host is being built.
// Even setting pass-through on an inert child can recompute hover synchronously.
func PassiveLeaf(host ui.Element, style s.Attr) (ui.Element, bool) {
	return canvas(host, style, false)
}

// NoHit is a pass-through hit-test predicate that lets pointer input fall
// through to underlying elements while still allowing interactive children to
// handle hits.
func NoHit(float32, float32, ui.Rect) bool { return false }

func canvas(host ui.Element, style s.Attr, passThrough bool) (el ui.Element, ok bool) {
	if !host.Valid() {
		return ui.Element{}, false
	}
	// A plain Text can be an anchor, but cannot contain the optional layer.
	// MyGo has no public child-capability query. Let other failures propagate.
	defer func() {
		if r := recover(); r != nil {
			if msg, isText := r.(string); !isText || !strings.HasPrefix(msg, "ui: elements go inside a RichText, not a Text:") {
				panic(r)
			}
			el, ok = ui.Element{}, false
		}
	}()
	host.Children(func() {
		el = ui.Box().Style(style)
		if passThrough {
			// Use HitTest rather than PassThrough/IgnoreInput so mounting an
			// inert canvas inside a view build never triggers a synchronous
			// engine rehover into an owned scope.
			el.HitTest(NoHit)
		}
		el.AccessHidden(true).DimDisabled(false)
	})
	return el, el.Valid()
}

var disabledStyle = s.Of(
	s.Position(s.Absolute), s.Left(0), s.Top(0), s.Size(0),
	s.Disabled(s.Pose(s.Transform{SkewX: 45, SkewY: 45})),
)

// DisabledProbe mounts a zero-size child whose disabled transform is singular.
// It samples inherited state between an input event and the next paint.
func DisabledProbe(host ui.Element) ui.Element {
	el, _ := PassiveLeaf(host, disabledStyle)
	return el
}

// DisabledNow checks a mounted probe while its host is still live.
func DisabledNow(host, probe ui.Element) bool {
	if !host.Valid() || !probe.Valid() {
		return false
	}
	_, _, ok := probe.WindowToLocal(0, 0)
	return !ok
}

// Snap stops a moving animation at value without waking an idle one.
func Snap(x *ui.Animated, value float32) {
	if x != nil && (x.Peek() != value || !ui.Untrack(x.Settled) || x.Velocity() != 0) {
		x.Jump(value)
		x.Stop()
	}
}
