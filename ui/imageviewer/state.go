package imageviewer

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/imagecore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

// Origin identifies one original image occurrence in a specific window
// incarnation. Callers must distinguish repeated appearances of the same asset
// so focus return, flight geometry, and invalidation never cross-wire slots.
type Origin struct {
	// Window identifies the window incarnation hosting the image trigger.
	Window string
	// Source identifies the logical view, document, or feed containing the image.
	Source string
	// Item identifies the specific image occurrence within Source.
	Item string
}

// Request freezes one opening incarnation so late asynchronous image updates
// are rejected after close, replacement, or occurrence invalidation.
type Request struct {
	// Origin identifies the image occurrence that initiated this viewer opening.
	Origin Origin
	// Generation is the monotonically increasing opening counter used to reject stale async updates.
	Generation uint64
}

// Trigger tracks a live native trigger control for continuous open/close flight
// geometry and focus return on dismissal. Its zero value is ready to use on the
// UI thread and clears automatically when the bound control unmounts.
type Trigger struct {
	slot   handlepool.Slot
	el     ui.Element
	owners int
	gen    uint64
}

// Bind attaches el to t for the active reactive owner's lifetime and returns el.
func (t *Trigger) Bind(el ui.Element) ui.Element {
	if t == nil {
		return el
	}
	if !el.Valid() {
		return t.slot.Bind(el)
	}
	if t.el != el {
		t.gen++
		t.el = el
		t.owners = 0
		t.slot.Release()
	}
	t.slot.Bind(el)
	t.owners++
	gen := t.gen
	ui.OnCleanup(func() {
		if t.gen != gen || t.el != el {
			return
		}
		t.owners--
		if t.owners <= 0 {
			t.owners = 0
			t.el = ui.Element{}
			t.slot.Release()
		}
	})
	return el
}

// Valid reports whether t currently holds a mounted element.
func (t *Trigger) Valid() bool {
	return t.element().Valid()
}

// Bounds returns the visual window bounds of the bound element, or the zero
// rect when unbound.
func (t *Trigger) Bounds() ui.Rect {
	if t == nil {
		return ui.Rect{}
	}
	if t.slot.Valid() {
		return t.slot.Bounds()
	}
	if el := t.element(); el.Valid() {
		return el.Bounds()
	}
	return ui.Rect{}
}

// Release detaches the bound element and cancels any pending focus request.
func (t *Trigger) Release() {
	if t == nil {
		return
	}
	t.gen++
	t.owners = 0
	t.el = ui.Element{}
	t.slot.Release()
}

func (t *Trigger) releaseIf(el ui.Element) {
	if t == nil {
		return
	}
	if t.element() == el {
		t.Release()
	}
}

func (t *Trigger) element() ui.Element {
	if t == nil {
		return ui.Element{}
	}
	if el := t.slot.Element(); el.Valid() {
		return el
	}
	if t.owners > 0 && t.el.Valid() {
		return t.el
	}
	if t.el != (ui.Element{}) {
		t.el = ui.Element{}
		t.owners = 0
	}
	return ui.Element{}
}

func (t *Trigger) focusedNow() bool {
	el := t.element()
	return el.Valid() && ui.Untrack(el.FocusWithin)
}

func (t *Trigger) focusLive() bool {
	if t == nil {
		return false
	}
	opts := ui.FocusOptions{PreventScroll: true}
	if t.slot.Valid() {
		return t.slot.Focus(opts)
	}
	if el := t.element(); el.Valid() {
		el.Focus(opts)
		return ui.Untrack(el.Focused) || ui.Untrack(el.FocusWithin)
	}
	return false
}

// Item describes caller-owned decoded image content and optional readable
// metadata for one occurrence. Image accepts *ui.Bitmap or *ui.SVG; Trigger
// optionally points to a live *Trigger bound to the activating control so open
// and close transitions align with its current window bounds.
type Item struct {
	// Origin uniquely identifies this image occurrence for focus return, flight geometry, and invalidation.
	Origin Origin
	// Image holds the caller-owned decoded image (*ui.Bitmap or *ui.SVG) to display.
	Image ui.ImageSource
	// Trigger optionally references the live trigger handle for shared-bounds flight and focus return.
	Trigger *Trigger
	// Title names the image in the viewer header and dialog accessible label.
	Title string
	// Caption provides optional descriptive text shown in the bottom caption bar.
	Caption string
	// Metadata provides optional technical details (such as dimensions or format) shown alongside Caption.
	Metadata string
	// Loading reports whether a higher-resolution asset or image load is still in flight.
	Loading bool
	// Error reports a caller-localized load error message when image loading failed.
	Error string
}

func (item Item) stageInput(w, h float32) imagecore.StageInput {
	return imagecore.StageInput{
		ImageW:      w,
		ImageH:      h,
		HasImage:    imagecore.ValidImageSize(w, h),
		HasTitle:    item.Title != "",
		HasCaption:  item.Caption != "",
		HasMetadata: item.Metadata != "",
		Loading:     item.Loading,
		HasError:    item.Error != "",
	}
}

// The painted opening shares this target with Apply even when dismissal
// clears the item before the next frame.
type focusReturn struct {
	openerEl           ui.Element
	trigger            *Trigger
	preservePriorFocus bool
	triggerFocused     bool
	returnToTrigger    bool
	resolved           bool
}

func (f *focusReturn) restoreLive() {
	if f != nil && f.returnToTrigger && f.trigger != nil {
		f.trigger.focusLive()
	}
}

// State owns single-image viewer presentation and viewport state for one
// window. Retain State on the caller's window model; never store Elements or
// Contexts in it. Mutate on the UI thread.
type State struct {
	escape     mount.EscapePress
	core       imagecore.State
	item       Item
	focus      *focusReturn
	committedW float32
	committedH float32
	contentRev uint64
	rev        *ui.Signal[uint64]
	liftedRev  *ui.Signal[uint64]
}

func (s *State) signal() *ui.Signal[uint64] {
	if s.rev == nil {
		s.rev = ui.NewSignal[uint64](0).OwnedWrite()
	}
	return s.rev
}

func (s *State) liftedSignal() *ui.Signal[uint64] {
	if s.liftedRev == nil {
		s.liftedRev = ui.NewSignal[uint64](0).OwnedWrite()
	}
	return s.liftedRev
}

func (s *State) bumpLifted() {
	if s == nil || s.liftedRev == nil {
		return
	}
	s.liftedRev.Set(s.liftedRev.Peek() + 1)
}

func (s *State) bump() {
	if s == nil || s.rev == nil {
		return
	}
	s.rev.Set(s.rev.Peek() + 1)
}

func (s *State) bumpAll() {
	s.bump()
	s.bumpLifted()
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

func (s *State) hasLiveImage() bool {
	return s != nil && hasValidImage(s.item.Image)
}

// Open freezes item's occurrence identity, increments the request generation,
// resets zoom and pan to the initial fitted view, and opens the viewer.
func (s *State) Open(item Item) Request {
	if s == nil {
		return Request{}
	}
	wasOpen := s.core.IsOpen()
	req := s.core.Open(toCoreOrigin(item.Origin))
	s.item = item
	if !wasOpen || s.focus == nil {
		openerEl := item.Trigger.element()
		preserve := overlay.PreservesPriorFocus(openerEl)
		s.focus = &focusReturn{
			openerEl:           openerEl,
			trigger:            item.Trigger,
			preservePriorFocus: preserve,
			triggerFocused:     preserve && item.Trigger.focusedNow(),
		}
	} else {
		if !s.focus.openerEl.Valid() {
			s.focus.openerEl = item.Trigger.element()
		}
		s.focus.trigger = item.Trigger
	}
	s.committedW, s.committedH = ui.ImageSize(item.Image)
	s.contentRev++
	s.bumpAll()
	return fromCoreRequest(req)
}

// Dismiss closes the viewer overlay, advances the request generation so late
// Apply updates fail, and releases references to the opened item and trigger
// handle while keeping the viewer state reusable via Open. Safe on a nil
// receiver and idempotent.
func (s *State) Dismiss() {
	if s == nil {
		return
	}
	wasActive := s.core.IsOpen() || s.core.Request().Origin != (imagecore.Origin{}) || s.item != (Item{})
	s.core.Dismiss()
	s.item = Item{}
	s.focus = nil
	s.committedW, s.committedH = 0, 0
	if wasActive {
		s.bumpAll()
	}
}

// Invalidate closes the viewer and rejects pending updates only when the
// currently open occurrence matches origin. It reports whether it closed.
func (s *State) Invalidate(origin Origin) bool {
	if s == nil || !s.core.Invalidate(toCoreOrigin(origin)) {
		return false
	}
	s.item = Item{}
	s.focus = nil
	s.committedW, s.committedH = 0, 0
	s.bumpAll()
	return true
}

// Apply accepts replacements within one opening in call order. Callers
// loading multiple versions concurrently must discard stale results.
// Apply updates the active item only while req matches the live opening and
// item.Origin matches req.Origin. If a higher-resolution image replaces an
// earlier preview while zoomed manually, Apply preserves the on-screen DIP
// scale so the viewport does not jump unexpectedly.
func (s *State) Apply(req Request, item Item) bool {
	if s == nil {
		return false
	}
	oldW, oldH := s.committedW, s.committedH
	newW, newH := ui.ImageSize(item.Image)
	if !s.core.ApplyUpgrade(toCoreRequest(req), toCoreOrigin(item.Origin), oldW, oldH, newW, newH) {
		return false
	}
	s.core.UpdateFooter(item.stageInput(newW, newH))
	if item.Trigger == nil {
		item.Trigger = s.item.Trigger
	}
	s.item = item
	if s.focus != nil {
		s.focus.trigger = item.Trigger
	}
	s.committedW, s.committedH = newW, newH
	s.contentRev++
	s.bumpAll()
	return true
}

// reconcileLiveImageSize reconciles an in-place Bitmap.Update dimension change
// against committedW/committedH before executing a viewport command or layout
// pass so upgrade scaling runs once against the prior viewport state.
func (s *State) reconcileLiveImageSize() bool {
	if s == nil || !s.core.IsOpen() {
		return false
	}
	newW, newH := ui.ImageSize(s.item.Image)
	if newW == s.committedW && newH == s.committedH {
		return false
	}
	req := s.core.Request()
	if !s.core.ApplyUpgrade(req, req.Origin, s.committedW, s.committedH, newW, newH) {
		return false
	}
	s.core.UpdateFooter(s.item.stageInput(newW, newH))
	s.committedW, s.committedH = newW, newH
	s.contentRev++
	return true
}

// syncCommittedImageSize reconciles an in-place Bitmap.Update dimension change
// detected during painting and publishes an update when dimensions changed.
func (s *State) syncCommittedImageSize(src ui.ImageSource) bool {
	if s == nil || !s.core.IsOpen() || s.item.Image != src {
		return false
	}
	if !s.reconcileLiveImageSize() {
		return false
	}
	s.bumpAll()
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

// EffectiveScale returns the manual target scale when set. In fit mode it
// returns the last resolved scale until layout runs again, or 1 before layout.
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

// Fit returns the image to the available stage bounds and centers the viewport
// while preserving the current image and request.
func (s *State) Fit() {
	if s == nil {
		return
	}
	s.reconcileLiveImageSize()
	s.core.Fit()
	s.bump()
}

// ActualSize sets zoom to 1:1 (one source pixel or SVG unit per DIP) and
// centers or clamps the viewport on the next layout pass.
func (s *State) ActualSize() {
	if s == nil {
		return
	}
	s.reconcileLiveImageSize()
	s.core.ActualSize()
	s.bump()
}

// ZoomIn steps magnification up around the stage center without reversing when
// the fitted scale lies outside manual limits.
func (s *State) ZoomIn() {
	if s == nil {
		return
	}
	s.reconcileLiveImageSize()
	s.core.ZoomIn()
	s.bump()
}

// ZoomOut steps magnification down around the stage center toward the manual
// floor (min(0.1, current scale)) without reversing when already below 10%.
// Call Fit to return directly to a sub-10% fitted scale.
func (s *State) ZoomOut() {
	if s == nil {
		return
	}
	s.reconcileLiveImageSize()
	s.core.ZoomOut()
	s.bump()
}
