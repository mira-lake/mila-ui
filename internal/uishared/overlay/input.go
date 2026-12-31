package overlay

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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

func unwrapTextField(field any) (ui.Element, composingReader) {
	switch x := field.(type) {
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
	if width < theme.BorderWidthStrong {
		width = theme.BorderWidthStrong
	}
	rad := radius
	if rad <= 0 {
		if pt.Radius > 0 {
			rad = pt.Radius
		} else if fallback != nil {
			rad = fallback.Radius.Control
		}
	}
	// Framed search rows use a single-ring focus border flush on the row edge.
	p.Border(box, ring, width, rad)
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
	var focused bool
	var cue ui.Element

	row.Children(func() {
		cue = ui.Box().
			Style(s.Position(s.Absolute), s.Insets(0)).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
		cue.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if !focused || !row.Valid() || !cue.Valid() {
				return
			}
			box := row.LayoutBounds()
			if box.W <= 0 || box.H <= 0 {
				return
			}
			// DrawOver may run in an offscreen group. Preserve the row's
			// border offset relative to the cue in that painter's space.
			origin := cue.LayoutBounds()
			box.X += r.X - origin.X
			box.Y += r.Y - origin.Y
			tok := tokReader.Peek()
			if pt := p.Theme(); pt != nil && !nativeThemeMatchesTokens(pt, tok) {
				paintNativeThemeFocusRing(p, box, pt, tok, radius)
				return
			}
			if tok == nil {
				return
			}
			rad := radius
			if rad <= 0 {
				rad = tok.Radius.Control
			}
			width := max(tok.Focus.Width, theme.BorderWidthStrong)
			p.Border(box, tok.Focus.Ring, width, rad)
		})
	})

	paintInit := false
	ui.Effect(func() {
		focused = row.FocusWithin()
		if focused {
			_ = tokReader.Get()
		}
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
	return kernelbase.PointerMoved(x, y, previousX, previousY, tolerance)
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

// TrackPreedit attaches native composition tracking and non-clobbering input
// observation via hub to field. Pass an InputHub mounted around field via
// hub.Wrap(...) (or wired explicitly via host.ObserveInput(hub.Dispatch)) so
// native ObserveInput callbacks on enclosing containers are never clobbered.
func TrackPreedit[F TextField](field F, hub *InputHub) *PreeditTracker {
	return TrackPreeditOn(field, hub, nil)
}

// TrackPreeditOn tracks IME composition on field while observing input events
// through hub without overwriting any caller ObserveInput slot. If supplied,
// after receives events while field is focused, with the updated marked state.
// Pointer-down capture precedes focus. Observe the field's local hub directly
// for the press that first focuses it.
func TrackPreeditOn[F TextField](field F, hub *InputHub, after func(ui.InputEvent, bool)) *PreeditTracker {
	el, cr := unwrapTextField(field)
	return trackPreeditOn(el, cr, hub, nil, func(ev ui.InputEvent, _, marked bool) {
		if after != nil {
			after(ev, marked)
		}
	})
}

func trackPreeditOn(el ui.Element, cr composingReader, hub *InputHub, state *editSourceState, after func(ui.InputEvent, bool, bool)) *PreeditTracker {
	if !el.Valid() {
		return &PreeditTracker{markedSig: ui.NewSignal(false)}
	}
	c := ui.Current()
	initMarked := cr != nil && ui.Untrack(func() bool { return cr.Composing() })
	markedSig := ui.NewSignal(initMarked)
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

	ui.OnCleanup(func() {
		p.alive = false
		p.fieldEl = ui.Element{}
		p.composer = nil
		if state != nil {
			*state = editSourceState{}
		}
		p.setMarked(false)
	})

	const (
		preeditFocused = 1 << iota
		preeditDisabled
		preeditComposing
	)
	readers.WatchInt(func() int {
		var bits int
		if el.Focused() {
			bits |= preeditFocused
		}
		if paintDisSig.Get() {
			bits |= preeditDisabled
		}
		if cr != nil && cr.Composing() {
			bits |= preeditComposing
		}
		return bits
	}, func(next, prev int) {
		if !p.alive {
			return
		}
		nextFocused := next&preeditFocused != 0
		nextDisabled := next&preeditDisabled != 0
		nextComposing := next&preeditComposing != 0
		prevFocused := prev&preeditFocused != 0
		prevComposing := prev&preeditComposing != 0
		if state != nil && (nextComposing || !nextFocused || nextDisabled) {
			state.endedCompose = false
		}
		if !nextFocused || nextDisabled {
			if state != nil {
				state.typed, state.pasted = false, false
			}
			p.setMarked(false)
			return
		}
		if cr != nil && (!prevFocused || nextComposing != prevComposing) {
			p.setMarked(nextComposing)
		}
	})

	if hub != nil {
		hub.Observe(func(ev ui.InputEvent) {
			if !p.alive {
				return
			}
			// A hub may enclose several editors. Only the focused one
			// receives the native edit following this capture event.
			if !el.Valid() || !ui.Untrack(el.Focused) {
				p.setMarked(false)
				return
			}
			previous := p.marked
			switch ev.Kind {
			case ui.InputCompose:
				// Native editors can reject the event. Their Composing
				// signal publishes accepted changes after capture.
				if cr != nil {
					after(ev, previous, ev.Text != "")
					return
				}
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
			after(ev, previous, p.marked)
		})
	}

	// Suppress coalesced Enter submits while IME composition is active: native
	// textEdit.key skips OnTextKey when composing != "" and falls through to
	// editKey, which would otherwise invoke OnSubmit on Enter.
	registerScopeKey(c, el, func(k ui.KeyEvent) bool {
		mods := k.Mods &^ ui.Shift
		if !p.alive || k.Key != ui.KeyEnter || (mods != 0 && mods != ui.Cmd) {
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
	if p == nil || !p.alive || !p.fieldEl.Valid() {
		return false
	}
	if p.composer != nil {
		return ui.Untrack(func() bool { return p.composer.Composing() })
	}
	return p.marked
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
		if !p.fieldEl.Valid() || !ui.Untrack(p.fieldEl.Focused) {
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
	preedit := trackPreeditOn(el, cr, hub, state, func(ev ui.InputEvent, marked, nextMarked bool) {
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
			state.typed, state.endedCompose = false, false
			state.pasted = state.pasted || (ev.Mods == ui.Cmd && ev.Key == ui.KeyV)
		case ui.InputPointerDown:
			*state = editSourceState{}
		case ui.InputCompose:
			// On Linux a cancellation followed by bare text can look exactly
			// like an IME commit if no key or pointer press intervenes.
			state.endedCompose = !nextMarked && (marked || state.endedCompose)
			state.typed = false
		}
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

// ScrollBodyKey routes vertical navigation from a focused trigger or footer
// outside the scrolling body. Keep the outer page still at both ends.
func ScrollBodyKey(k ui.KeyEvent, body ui.Element, scroll *ui.ScrollState) bool {
	if k.Mods != 0 || !body.Valid() || scroll == nil || scroll.MaxY() <= 0 {
		return false
	}
	const line = 40
	x, y, pending := scroll.Target()
	if !pending {
		x, y = scroll.X(), scroll.Y()
	}
	switch k.Key {
	case ui.KeyUp:
		y -= line
	case ui.KeyDown:
		y += line
	case ui.KeyPageUp, ui.KeyPageDown:
		h := body.Bounds().H
		page := max(h-line, h/2)
		if k.Key == ui.KeyPageUp {
			y -= page
		} else {
			y += page
		}
	case ui.KeyHome:
		y = 0
	case ui.KeyEnd:
		y = scroll.MaxY()
	default:
		return false
	}
	scroll.ScrollTo(x, max(0, min(y, scroll.MaxY())))
	return true
}
