package overlay

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TextField constrains the concrete mounted text-editor elements accepted by
// TrackPreedit, TrackPreeditOn, and TrackEditSourceOn. Tightening this to
// concrete SDK element types ensures custom wrappers cannot compile and
// silently drop IME events.
type TextField interface {
	ui.Element | *ui.TextInputElement | *ui.TextAreaElement
}

type composingReader interface {
	Composing() bool
}

func unwrapTextField[F TextField](field F) (ui.Element, composingReader) {
	switch x := any(field).(type) {
	case ui.Element:
		if !x.Valid() {
			return ui.Element{}, nil
		}
		return x, nil
	case *ui.TextInputElement:
		if x == nil || !x.Valid() {
			return ui.Element{}, nil
		}
		return x.Element, x
	case *ui.TextAreaElement:
		if x == nil || !x.Valid() {
			return ui.Element{}, nil
		}
		return x.Element, x
	default:
		return ui.Element{}, nil
	}
}

type searchRowFocusSnap struct {
	focused bool
	tok     *theme.Tokens
}

func nativeThemeMatchesTokens(pt *ui.Theme, tok *theme.Tokens) bool {
	if pt == nil || tok == nil || tok.Native == nil {
		return false
	}
	nt := tok.Native
	return pt.Dark == nt.Dark &&
		pt.Background == nt.Background &&
		pt.Focus == nt.Focus &&
		pt.FocusRingWidth == nt.FocusRingWidth &&
		pt.FocusRingOffset == nt.FocusRingOffset &&
		pt.Radius == nt.Radius
}

func paintNativeThemeFocusRing(p *ui.Painter, box ui.Rect, pt *ui.Theme, fallback *theme.Tokens, radius float32) {
	ring := pt.Focus
	if ring == (s.Color{}) {
		ring = pt.Accent
	}
	if ring == (s.Color{}) && fallback != nil {
		ring = fallback.Focus.Ring
	}
	ring = pt.Resolve(ring)
	width := pt.FocusRingWidth
	if width <= 0 {
		width = theme.BorderWidthStrong
	}
	offset := pt.FocusRingOffset
	if offset == 0 && pt.FocusRingWidth == 0 {
		offset = 1
	}
	rad := radius
	if rad <= 0 {
		if pt.Radius > 0 {
			rad = pt.Radius
		} else if fallback != nil {
			rad = fallback.Radius.Control
		}
	}
	// Pure-black dark native themes draw crisp on-edge focus borders.
	if theme.TraitsFor(theme.ModeOf(pt), false).StrokeElevation {
		p.Border(box, ring, width, rad)
		return
	}
	expand := offset + width
	outer := ui.Rect{
		X: box.X - expand,
		Y: box.Y - expand,
		W: box.W + 2*expand,
		H: box.H + 2*expand,
	}
	p.Border(outer, ring, width, max(0, rad+expand))
}

// ApplySearchRowFocus paints a reactive focus cue around a popup search row
// while a descendant holds focus, following theme.TokensOf() for adopted and
// WithTokens/WithAppearance scopes and falling back to live p.Theme() when a
// dynamic native ui.Themed subtree switches themes. Apply it once at mount time
// to the row containing the input with its own focus ring disabled. Row borders,
// layout dimensions, and caller Draw/DrawOver callbacks stay intact. Passing a
// non-positive radius uses the active theme's control radius.
func ApplySearchRowFocus(row ui.Element, radius float32) ui.Element {
	if !row.Valid() {
		return row
	}
	tokReader := theme.TokensOf()
	var snap searchRowFocusSnap
	var cue ui.Element

	row.Children(func() {
		cue = ui.Box().
			Style(s.Position(s.Absolute), s.Insets(0)).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
		cue.DrawOver(func(p *ui.Painter, _ ui.Rect) {
			if !snap.focused || !row.Valid() {
				return
			}
			box := row.LayoutBounds()
			if box.W <= 0 || box.H <= 0 {
				return
			}
			if pt := p.Theme(); pt != nil && !nativeThemeMatchesTokens(pt, snap.tok) {
				paintNativeThemeFocusRing(p, box, pt, snap.tok, radius)
				return
			}
			if snap.tok == nil {
				return
			}
			rad := radius
			if rad <= 0 {
				rad = snap.tok.Radius.Control
			}
			if snap.tok.Traits.StrokeElevation {
				p.Border(box, snap.tok.Focus.Ring, snap.tok.Focus.Width, rad)
				return
			}
			snap.tok.PaintFocusRing(p, box, rad, false)
		})
	})

	paintInit := false
	ui.Watch(func() searchRowFocusSnap {
		foc := row.FocusWithin()
		tok := tokReader.Get()
		return searchRowFocusSnap{focused: foc, tok: tok}
	}, func(next, _ searchRowFocusSnap) {
		snap = next
		if paintInit {
			cue.Repaint()
		}
		paintInit = true
	})

	return row
}

// PointerMoved compares two window-space samples with a per-axis tolerance.
// Callers decide when layout permits recording a sample and who owns hover.
func PointerMoved(x, y, previousX, previousY float32, tolerance float64) bool {
	if tolerance == 0 {
		return x != previousX || y != previousY
	}
	return math.Abs(float64(x-previousX)) > tolerance || math.Abs(float64(y-previousY)) > tolerance
}

// PointerMotionGate suppresses hover-focus stealing when a list scrolls,
// filters, or opens underneath a stationary cursor. The zero value is ready to
// use; call Reset whenever the overlay opens or keyboard focus moves, then pass
// pointer samples to Move, MoveWithin, or Record before honoring hover updates.
type PointerMotionGate struct {
	has   bool
	moved bool
	x, y  float32
}

// Reset clears any previously recorded pointer position and movement flag so
// hover remains gated until the pointer moves again.
func (g *PointerMotionGate) Reset() {
	if g == nil {
		return
	}
	g.has = false
	g.moved = false
	g.x = 0
	g.y = 0
}

// Move records pointer coordinates (x, y) using the default 1-DIP stationary
// tolerance and reports whether pointer motion has passed the gate since the
// last Reset.
func (g *PointerMotionGate) Move(x, y float32) bool {
	return g.MoveWithin(x, y, 1)
}

// MoveWithin records pointer coordinates (x, y) using per-axis tolerance and
// reports whether pointer motion has passed the gate since the last Reset. A
// negative tolerance defaults to 1 DIP; tolerance == 0 triggers on any change.
func (g *PointerMotionGate) MoveWithin(x, y float32, tolerance float64) bool {
	if g == nil {
		return false
	}
	if tolerance < 0 {
		tolerance = 1
	}
	if !g.has {
		g.has = true
		g.x, g.y = x, y
		return false
	}
	if PointerMoved(x, y, g.x, g.y, tolerance) {
		g.x, g.y = x, y
		g.moved = true
	}
	return g.moved
}

// Record inspects a pointer InputEvent and reports whether pointer coordinates
// have exceeded the 1-DIP stationary tolerance since the last Reset. Non-pointer
// input events leave the gate unchanged and return Moved().
func (g *PointerMotionGate) Record(ev ui.InputEvent) bool {
	if g == nil {
		return false
	}
	if ev.Kind != ui.InputPointerDown && ev.Kind != ui.InputPointerUp {
		return g.moved
	}
	return g.Move(ev.X, ev.Y)
}

// Moved reports whether pointer motion has passed the gate since the last Reset.
func (g *PointerMotionGate) Moved() bool {
	return g != nil && g.moved
}

// TextKeyComposing reads IME state inside the originating editor's active OnTextKey callback.
// When the SDK does not expose a live composing probe on TextKey, it uses snapshot.
func TextKeyComposing(k ui.TextKey, snapshot bool) bool {
	marked, _ := TextKeyComposingState(k, snapshot)
	return marked
}

// TextKeyComposingState reads the active editor callback's IME state and
// reports whether the SDK supplied a live value.
func TextKeyComposingState(k ui.TextKey, snapshot bool) (marked, live bool) {
	if probe, ok := any(k).(interface{ Composing() bool }); ok {
		return probe.Composing(), true
	}
	return snapshot, false
}

// PreeditTracker follows one text field's IME composition state and gates
// scoped shortcuts against active compositions. Mount it once via TrackPreedit
// or TrackPreeditOn.
type PreeditTracker struct {
	fieldEl   ui.Element
	composer  composingReader
	marked    bool
	markedSig *ui.Signal[bool]
	alive     bool
}

type preeditWatchSnap struct {
	focused   bool
	disabled  bool
	composing bool
}

// TrackPreedit attaches native composition tracking and non-clobbering input
// observation via hub to field. Pass an InputHub mounted around field via
// hub.Wrap(...) (or wired explicitly via host.ObserveInput(hub.Dispatch)) so
// native ObserveInput callbacks on enclosing containers are never clobbered.
func TrackPreedit[F TextField](field F, hub *InputHub) *PreeditTracker {
	return TrackPreeditOn(field, hub, nil)
}

// TrackPreeditOn tracks IME composition on field while observing input events
// through hub without overwriting any caller ObserveInput slot. If supplied,
// after receives each event with the updated marked state for that event.
func TrackPreeditOn[F TextField](field F, hub *InputHub, after func(ui.InputEvent, bool)) *PreeditTracker {
	el, cr := unwrapTextField(field)
	return trackPreeditOn(el, cr, hub, after)
}

func trackPreeditOn(el ui.Element, cr composingReader, hub *InputHub, after func(ui.InputEvent, bool)) *PreeditTracker {
	markedSig := ui.NewSignal(false)
	if !el.Valid() {
		return &PreeditTracker{markedSig: markedSig}
	}
	c := ui.Current()
	initMarked := cr != nil && ui.Untrack(func() bool { return cr.Composing() })
	markedSig = ui.NewSignal(initMarked)
	p := &PreeditTracker{
		fieldEl:   el,
		composer:  cr,
		marked:    initMarked,
		markedSig: markedSig,
		alive:     true,
	}

	probe := ensureAnchorProbe(c, el)
	paintDisSig := ui.NewSignal(probe != nil && probe.disabled)
	if probe != nil {
		unlisten := probe.listen(c, func(d bool) {
			if !p.alive || d == paintDisSig.Peek() {
				return
			}
			c.Post(func() {
				if p.alive {
					paintDisSig.Set(d)
				}
			})
		})
		ui.OnCleanup(unlisten)
	}

	ui.OnCleanup(func() { p.alive = false })

	ui.Watch(func() preeditWatchSnap {
		foc := el.Focused()
		dis := paintDisSig.Get()
		comp := false
		if cr != nil {
			comp = cr.Composing()
		}
		return preeditWatchSnap{focused: foc, disabled: dis, composing: comp}
	}, func(next, prev preeditWatchSnap) {
		if !p.alive {
			return
		}
		if !next.focused || next.disabled {
			p.setMarked(false)
			return
		}
		if cr != nil && next.composing != prev.composing {
			p.setMarked(next.composing)
		}
	})

	if hub != nil {
		hub.Observe(func(ev ui.InputEvent) {
			if !p.alive {
				return
			}
			switch ev.Kind {
			case ui.InputCompose:
				p.setMarked(ev.Text != "")
			case ui.InputText:
				p.setMarked(false)
			case ui.InputCommand:
				// Native editors clear composition via Composing() when a command
				// actually terminates preedit; custom clients without Composing()
				// clear optimistically here.
				if cr == nil {
					p.setMarked(false)
				}
			}
			if after != nil {
				after(ev, p.marked)
			}
		})
	}

	// Suppress coalesced Enter submits while IME composition is active: native
	// textEdit.key skips OnTextKey when composing != "" and falls through to
	// editKey, which would otherwise invoke OnSubmit on Enter.
	registerScopeKey(c, el, func(k ui.KeyEvent) bool {
		if !p.alive || k.Key != ui.KeyEnter || (k.Mods != 0 && k.Mods != ui.Cmd) {
			return false
		}
		return p.isMarkedNow()
	})

	return p
}

func (p *PreeditTracker) setMarked(on bool) {
	p.marked = on
	if p.markedSig != nil && p.markedSig.Peek() != on {
		p.markedSig.Set(on)
	}
}

func (p *PreeditTracker) isMarkedNow() bool {
	if p == nil {
		return false
	}
	if p.marked {
		return true
	}
	if p.composer != nil && p.fieldEl.Valid() {
		return ui.Untrack(func() bool { return p.composer.Composing() })
	}
	return false
}

// Composing reports the mark at this key in the field's OnTextKey callback.
// Returning true for a marked Enter keeps it out of a coalesced native submit.
func (p *PreeditTracker) Composing(k ui.TextKey) bool {
	if p == nil {
		return TextKeyComposing(k, false)
	}
	return TextKeyComposing(k, p.isMarkedNow())
}

// Marked reports whether an IME composition marked range is currently active
// without subscribing to reactive tracking.
func (p *PreeditTracker) Marked() bool {
	return p.isMarkedNow()
}

// MarkedReader returns a reactive reader of the tracked field's IME composition state.
func (p *PreeditTracker) MarkedReader() ui.Reader[bool] {
	if p == nil || p.markedSig == nil {
		return ui.NewSignal(false)
	}
	return p.markedSig
}

// OnShortcut claims (mods, key) on scope for ordinary presses while the tracked
// field holds focus. While an IME composition is active on the tracked field,
// matching presses are suppressed without invoking fn. Shortcuts share a single
// forwarding key handler per scope so repeated mount/unmount cycles of temporary
// search inputs never grow beforeKey chains or retain closures.
func (p *PreeditTracker) OnShortcut(scope ui.Element, mods ui.Modifiers, key ui.Key, fn func()) (cancel func()) {
	if p == nil || !scope.Valid() || fn == nil {
		return func() {}
	}
	c := ui.Current()
	return registerScopeKey(c, scope, func(k ui.KeyEvent) bool {
		if !p.alive || k.Mods != mods || k.Key != key {
			return false
		}
		if p.fieldEl.Valid() && !ui.Untrack(p.fieldEl.Focused) {
			return false
		}
		if p.isMarkedNow() {
			return true
		}
		fn()
		return true
	})
}

// EditSource follows direct single-character typing versus IME commits and
// paste commands on a text field. Mount it once via TrackEditSourceOn.
type EditSource struct {
	preedit *PreeditTracker
	state   *editSourceState
}

type editSourceState struct {
	typed, pasted bool
	endedCompose  bool
}

// TrackEditSourceOn mounts preedit and edit-source tracking on field through
// hub without overwriting any caller ObserveInput slot, forwarding each event
// to after when non-nil. The directChar argument to after is true only for an
// InputText event carrying a single non-composed byte (not preceded by an IME
// composition commit).
func TrackEditSourceOn[F TextField](field F, hub *InputHub, after func(ev ui.InputEvent, marked, directChar bool)) *EditSource {
	el, cr := unwrapTextField(field)
	return trackEditSourceOn(el, cr, hub, after)
}

func trackEditSourceOn(el ui.Element, cr composingReader, hub *InputHub, after func(ev ui.InputEvent, marked, directChar bool)) *EditSource {
	state := &editSourceState{}
	if !el.Valid() {
		return &EditSource{preedit: &PreeditTracker{markedSig: ui.NewSignal(false)}, state: state}
	}
	c := ui.Current()
	marked := false
	if cr != nil {
		marked = ui.Untrack(func() bool { return cr.Composing() })
	}
	alive := true
	ui.OnCleanup(func() { alive = false })

	probe := ensureAnchorProbe(c, el)
	paintDisSig := ui.NewSignal(probe != nil && probe.disabled)
	if probe != nil {
		unlisten := probe.listen(c, func(d bool) {
			if !alive || d == paintDisSig.Peek() {
				return
			}
			c.Post(func() {
				if alive {
					paintDisSig.Set(d)
				}
			})
		})
		ui.OnCleanup(unlisten)
	}

	ui.Watch(func() preeditWatchSnap {
		foc := el.Focused()
		dis := paintDisSig.Get()
		comp := false
		if cr != nil {
			comp = cr.Composing()
		}
		return preeditWatchSnap{focused: foc, disabled: dis, composing: comp}
	}, func(next, prev preeditWatchSnap) {
		if !alive {
			return
		}
		// A pending commit belongs to an unmarked, focused, enabled field.
		// Focus loss, disable, or a new native mark clears it even if the
		// surface observer missed an intermediate composition event.
		if next.composing || !next.focused || next.disabled {
			state.endedCompose = false
		}
		if !next.focused || next.disabled {
			state.typed, state.pasted = false, false
			marked = false
		} else if cr != nil && next.composing != prev.composing {
			marked = next.composing
		}
	})

	preedit := trackPreeditOn(el, cr, hub, func(ev ui.InputEvent, nextMarked bool) {
		directChar := false
		switch ev.Kind {
		case ui.InputText:
			state.pasted = false
			directChar = !marked && !state.endedCompose && len(ev.Text) == 1
			state.typed = directChar
			state.endedCompose = false
		case ui.InputCommand:
			state.endedCompose = false
			state.pasted = ev.Text == "paste" || ev.Text == "pasteAndMatchStyle"
			state.typed = false
		case ui.InputKeyDown:
			state.endedCompose = false
			state.pasted = state.pasted || (ev.Mods == ui.Cmd && ev.Key == ui.KeyV)
		case ui.InputPointerDown:
			state.endedCompose = false
		case ui.InputCompose:
			// On Linux a cancellation followed by bare text can look exactly
			// like an IME commit if no key or pointer press intervenes.
			state.endedCompose = !nextMarked && (marked || state.endedCompose)
			state.typed = false
		}
		marked = nextMarked
		if after != nil {
			after(ev, nextMarked, directChar)
		}
	})
	return &EditSource{preedit: preedit, state: state}
}

// Preedit returns the underlying PreeditTracker bound to the same field and hub.
func (e *EditSource) Preedit() *PreeditTracker {
	if e == nil {
		return nil
	}
	return e.preedit
}

// ConsumeDirectChar reports whether the pending change came from a direct
// single-character keystroke (neither pasted nor composed) and resets the
// recorded source state for the next change.
func (e *EditSource) ConsumeDirectChar() bool {
	if e == nil || e.state == nil {
		return false
	}
	direct := e.state.typed && !e.state.pasted && (e.preedit == nil || !e.preedit.Marked())
	e.state.typed, e.state.pasted = false, false
	return direct
}

// Preedit holds the fallback snapshot for use inside the editor's active OnTextKey callback.
type Preedit bool

// Enter reports whether the key confirms the active composition.
func (p Preedit) Enter(k ui.TextKey) bool {
	return k.Key == ui.KeyEnter && TextKeyComposing(k, bool(p))
}

// Escape reports whether an unmodified Escape belongs to the active composition.
func (p Preedit) Escape(k ui.TextKey) bool {
	return k.Key == ui.KeyEscape && k.Mods == 0 && TextKeyComposing(k, bool(p))
}

// TakePreeditSubmit consumes the previous editor event's submit suppression.
func TakePreeditSubmit(pending *bool) bool {
	if pending == nil {
		return false
	}
	value := *pending
	*pending = false
	return value
}

// SearchRow aligns the editor and adjacent controls in a popup search header.
func SearchRow(height, gap float32) ui.Element {
	return ui.Row().Style(s.Height(height), s.Gap(gap), s.Align(s.Center))
}
