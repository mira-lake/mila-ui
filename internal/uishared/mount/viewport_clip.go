package mount

import (
	"runtime"
	"slices"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// ViewportClipRegion describes an enclosing horizontal clip split managed by a
// dual-viewport container so interactive descendants can exclude themselves
// from focus traversal when completely clipped out.
type ViewportClipRegion struct {
	Root          ui.Element
	RootSize      ui.Reader[ui.Size]
	ReadShown     func() float32
	RTL           ui.Reader[bool]
	Leading       bool
	LayerOccluded func() bool
	OnFocusLost   func()
}

// WithViewportClip installs region on the current window context while fn
// mounts descendants, supporting nested clipped viewports.
func WithViewportClip(region *ViewportClipRegion, fn func()) {
	if fn == nil {
		return
	}
	if region == nil {
		fn()
		return
	}
	c := CurrentOrNil()
	if c == nil {
		fn()
		return
	}
	wp := weak.Make(c)
	windowsMu.Lock()
	wo := getOrCreateWindowOwnersLocked(c, wp)
	wo.viewportClips = append(wo.viewportClips, region)
	windowsMu.Unlock()
	defer func() {
		var cleanup runtime.Cleanup
		windowsMu.Lock()
		if cur := lookupWindowOwnersLocked(wp); cur == wo {
			if n := len(wo.viewportClips); n > 0 {
				wo.viewportClips[n-1] = nil
				wo.viewportClips = wo.viewportClips[:n-1]
			}
			cleanup = pruneWindowOwnersLocked(wp, wo)
		}
		windowsMu.Unlock()
		cleanup.Stop()
	}()
	fn()
}

func currentViewportClips(c *ui.Context) []*ViewportClipRegion {
	wp := weak.Make(c)
	windowsMu.Lock()
	var out []*ViewportClipRegion
	if wo := lookupWindowOwnersLocked(wp); wo != nil && len(wo.viewportClips) > 0 {
		out = slices.Clone(wo.viewportClips)
	}
	windowsMu.Unlock()
	return out
}

func regionClipsElement(sc *ViewportClipRegion, el ui.Element, elSize ui.Reader[ui.Size]) bool {
	if sc == nil {
		return false
	}
	if sc.LayerOccluded != nil && sc.LayerOccluded() {
		return true
	}
	shown := sc.ReadShown()
	rtl := sc.RTL.Get()
	_ = sc.RootSize.Get()
	_ = elSize.Get()

	if sc.Leading && shown <= 0 {
		return true
	}
	if !sc.Leading && shown >= 1 {
		return true
	}
	if !sc.Root.Valid() || !el.Valid() {
		return false
	}
	rb := sc.Root.Bounds()
	eb := el.Bounds()
	if rb.W <= 0 || eb.W <= 0 {
		return false
	}
	s := min(max(shown, float32(0)), float32(1))
	divX := rb.X + s*rb.W
	if rtl {
		divX = rb.X + (1-s)*rb.W
	}
	var visMinX, visMaxX float32
	if sc.Leading != rtl {
		visMinX = rb.X
		visMaxX = divX
	} else {
		visMinX = divX
		visMaxX = rb.X + rb.W
	}
	return min(eb.X+eb.W, visMaxX)-max(eb.X, visMinX) <= 0
}

// BindViewportClip keeps an interactive element's input and focus eligibility
// synchronized with any enclosing ViewportClipRegion using the divider's own
// geometry. Outside clipped viewports it returns immediately with zero cost.
func BindViewportClip(el ui.Element) {
	if !el.Valid() {
		return
	}
	c := CurrentOrNil()
	if c == nil {
		return
	}
	scopes := currentViewportClips(c)
	if len(scopes) == 0 {
		return
	}
	elSize := el.Size()
	alive := Alive()
	readers.WatchBool(func() bool {
		if !*alive || !el.Valid() {
			return false
		}
		clipped := false
		for _, sc := range scopes {
			if regionClipsElement(sc, el, elSize) {
				clipped = true
			}
		}
		return clipped
	}, func(clipped, _ bool) {
		if !*alive || !el.Valid() {
			return
		}
		wasFocused := clipped && ui.Untrack(el.FocusWithin)
		el.IgnoreInput(clipped)
		if wasFocused {
			Blur(el)
			for i := len(scopes) - 1; i >= 0; i-- {
				if scopes[i].OnFocusLost != nil {
					scopes[i].OnFocusLost()
					return
				}
			}
		}
	})
}
