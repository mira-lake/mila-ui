package imageviewer

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/imagecore"
)

// Origin identifies one original image occurrence in a specific window
// incarnation. Callers must distinguish repeated appearances of the same asset
// so focus return, flight geometry, and invalidation never cross-wire slots.
type Origin struct {
	Window string
	Source string
	Item   string
}

// Request freezes one opening incarnation so late asynchronous image updates
// are rejected after close, replacement, or occurrence invalidation.
type Request struct {
	Origin     Origin
	Generation uint64
}

// Item describes caller-owned decoded image content and optional readable
// metadata for one occurrence. Image accepts *ui.Bitmap or *ui.SVG; Trigger
// optionally points to a live ui.Handle bound to the activating control so open
// and close transitions align with its current window bounds.
type Item struct {
	Origin   Origin
	Image    ui.ImageSource
	Trigger  *ui.Handle
	Title    string
	Caption  string
	Metadata string
	Loading  bool
	Error    string
}

// State owns single-image viewer presentation and viewport state for one
// window. Retain State on the caller's window model; never store Elements or
// Contexts in it. Mutate on the UI thread or inside Window.Update.
type State struct {
	core imagecore.State
	item Item
}

func toCoreOrigin(o Origin) imagecore.Origin {
	return imagecore.Origin{Window: o.Window, Source: o.Source, Item: o.Item}
}

func fromCoreOrigin(o imagecore.Origin) Origin {
	return Origin{Window: o.Window, Source: o.Source, Item: o.Item}
}

func toCoreRequest(r Request) imagecore.Request {
	return imagecore.Request{Origin: toCoreOrigin(r.Origin), Generation: r.Generation}
}

func fromCoreRequest(r imagecore.Request) Request {
	return Request{Origin: fromCoreOrigin(r.Origin), Generation: r.Generation}
}

func toCoreRect(r ui.Rect) imagecore.Rect {
	return imagecore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func (s *State) hasLiveImage() bool {
	if s == nil || s.item.Image == nil {
		return false
	}
	iw, ih := ui.ImageSize(s.item.Image)
	return imagecore.ValidImageSize(iw, ih)
}

// Open freezes item's occurrence identity, increments the request generation,
// resets zoom and pan to the initial fitted view, and opens the viewer.
func (s *State) Open(item Item) Request {
	if s == nil {
		return Request{}
	}
	req := s.core.Open(toCoreOrigin(item.Origin))
	s.item = item
	return fromCoreRequest(req)
}

// Close dismisses the viewer, advances the request generation so late updates
// fail, and releases references to the opened item and trigger handle.
func (s *State) Close() {
	if s == nil {
		return
	}
	s.core.Close()
	s.item = Item{}
}

// Invalidate closes the viewer and rejects pending updates only when the
// currently open occurrence matches origin. It reports whether it closed.
func (s *State) Invalidate(origin Origin) bool {
	if s == nil || !s.core.Invalidate(toCoreOrigin(origin)) {
		return false
	}
	s.item = Item{}
	return true
}

// Apply updates the active item only while req matches the live opening and
// item.Origin matches req.Origin. If a higher-resolution image replaces an
// earlier preview while zoomed manually, Apply preserves the on-screen DIP
// scale so the viewport does not jump unexpectedly.
func (s *State) Apply(req Request, item Item) bool {
	if s == nil {
		return false
	}
	oldW, oldH := ui.ImageSize(s.item.Image)
	newW, newH := ui.ImageSize(item.Image)
	if !s.core.ApplyUpgrade(toCoreRequest(req), toCoreOrigin(item.Origin), oldW, oldH, newW, newH) {
		return false
	}
	if item.Trigger == nil {
		item.Trigger = s.item.Trigger
	}
	s.item = item
	return true
}

// IsOpen reports whether the viewer is currently open.
func (s *State) IsOpen() bool { return s != nil && s.core.IsOpen() }

// Request returns the active or most recent request token.
func (s *State) Request() Request {
	if s == nil {
		return Request{}
	}
	return fromCoreRequest(s.core.Request())
}

// Current returns a snapshot of the currently displayed item, or a zero Item
// when closed.
func (s *State) Current() Item {
	if s == nil || !s.core.IsOpen() {
		return Item{}
	}
	return s.item
}

// IsFitted reports whether the viewer is resting in fit-to-stage mode with zero
// pan offset.
func (s *State) IsFitted() bool {
	return s != nil && s.core.IsFitted()
}

// EffectiveScale returns the most recently resolved DIP scale factor, or 1 when
// not yet laid out.
func (s *State) EffectiveScale() float32 {
	if s == nil {
		return 1
	}
	return s.core.EffectiveScale()
}

// Pan returns the current stage center offset in DIPs.
func (s *State) Pan() (x, y float32) {
	if s == nil {
		return 0, 0
	}
	return s.core.Pan()
}

// Fit returns the image to the available stage bounds and centers the viewport.
func (s *State) Fit() {
	if s == nil {
		return
	}
	s.core.Fit()
}

// Reset is an alias for Fit, restoring the fitted stage scale and centered pan.
func (s *State) Reset() { s.Fit() }

// ActualSize sets zoom to 1:1 (one source pixel or SVG unit per DIP) and
// centers or clamps the viewport on the next layout pass.
func (s *State) ActualSize() {
	if s == nil {
		return
	}
	s.core.ActualSize()
}

// ZoomIn steps magnification up around the stage center without reversing when
// the fitted scale lies outside manual limits.
func (s *State) ZoomIn() {
	if s == nil {
		return
	}
	s.core.ZoomIn()
}

// ZoomOut steps magnification down around the stage center without reversing
// when the fitted scale lies outside manual limits.
func (s *State) ZoomOut() {
	if s == nil {
		return
	}
	s.core.ZoomOut()
}
