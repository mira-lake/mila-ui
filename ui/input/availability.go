package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	probeOverlayStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.MinWidth(1),
		s.MinHeight(1),
	)
	fullCanvasStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
	)
	hoverProbeStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.ZIndex(-1),
	)
)

// disabledProbe tracks inherited or caller-chained native Disabled state and
// dynamic native ui.Themed(signal) overrides on a host element through one
// passive child canvas without touching host Draw or DrawOver slots.
//
// Draw only snapshots the painted state and schedules a deduplicated c.Post
// for reactive signal updates so sibling subtrees are never mutated mid-paint.
type disabledProbe struct {
	c             *ui.Context
	probeBox      ui.Element
	disabled      bool
	lastNotified  bool
	postQueued    bool
	disabledEdges uint64
	disSig        *ui.Signal[bool]
	baseTokens    ui.Reader[*theme.Tokens]
	overrideTheme *ui.Signal[*ui.Theme]
	onPaint       func(disabled bool)
	alive         bool
}

func attachDisabledProbe(host ui.Element, withSignal bool, ownDisabled func() bool, onChange func(bool)) *disabledProbe {
	c := ui.Current()
	p := &disabledProbe{
		c:             c,
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		alive:         true,
	}
	if withSignal {
		p.disSig = ui.NewSignal(false).OwnedWrite()
	}
	if !host.Valid() {
		return p
	}
	ui.OnCleanup(func() { p.alive = false })
	probeBox, ok := tryMountPassiveCanvas(host, probeOverlayStyle)
	if !ok {
		return p
	}
	p.probeBox = probeBox
	probeBox.Draw(func(painter *ui.Painter, _ ui.Rect) {
		if !p.alive {
			return
		}
		var nt *ui.Theme
		if probeBox.Valid() {
			probeBox.Children(func() {
				nt = ui.Untrack(c.Theme)
			})
		}
		baseTok := p.baseTokens.Peek()
		if nt != nil && (baseTok == nil || baseTok.Native == nil || *nt != *baseTok.Native) {
			if prev := p.overrideTheme.Peek(); prev == nil || *prev != *nt {
				cp := *nt
				c.Post(func() {
					if p.alive {
						p.overrideTheme.Set(&cp)
					}
				})
			}
		} else if p.overrideTheme.Peek() != nil {
			c.Post(func() {
				if p.alive {
					p.overrideTheme.Set(nil)
				}
			})
		}

		d := painter.Disabled() && (ownDisabled == nil || !ui.Untrack(ownDisabled))
		if d && !p.disabled {
			p.disabledEdges++
		}
		if d != p.disabled {
			p.disabled = d
			if !p.postQueued {
				p.postQueued = true
				c.Post(func() {
					p.postQueued = false
					if !p.alive {
						return
					}
					latest := p.disabled
					if p.disSig != nil && p.disSig.Peek() != latest {
						p.disSig.Set(latest)
					}
					if latest != p.lastNotified {
						p.lastNotified = latest
						if onChange != nil {
							onChange(latest)
						}
					}
				})
			}
		}
		if p.onPaint != nil {
			p.onPaint(d)
		}
	})
	return p
}

func (p *disabledProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return scopedTokensReader{base: p.baseTokens, override: p.overrideTheme}
}

func (p *disabledProbe) Get() bool {
	if p == nil {
		return false
	}
	if p.disSig != nil {
		return p.disSig.Get()
	}
	return p.disabled
}

func (p *disabledProbe) Peek() bool {
	if p == nil {
		return false
	}
	return p.disabled
}

// DisabledEdges returns the monotonic count of observed transitions into the
// ancestor-disabled painted state, updated immediately during Draw.
func (p *disabledProbe) DisabledEdges() uint64 {
	if p == nil {
		return 0
	}
	return p.disabledEdges
}

func (p *disabledProbe) Repaint() {
	if p != nil && p.probeBox.Valid() {
		p.probeBox.Repaint()
	}
}

func (p *disabledProbe) SetOnPaint(fn func(disabled bool)) {
	if p != nil {
		p.onPaint = fn
	}
}

// attachHoverProbe mounts an internal full-bleed background child that reports
// pointer hover while letting clicks propagate to host and keeping host.OnHover
// and host.Draw slots free.
func attachHoverProbe(host ui.Element, onHover func(bool)) ui.Element {
	if !host.Valid() || onHover == nil {
		return ui.Element{}
	}
	var probe ui.Element
	host.Children(func() {
		probe = ui.Box().
			Style(hoverProbeStyle).
			AccessHidden(true).
			DimDisabled(false).
			OnHover(onHover)
	})
	return probe
}

// pressReleaseGuard defends an internal component-owned action button against:
//   - same-turn ancestor Disabled(true) between PointerPress and PointerRelease
//     (via ObserveInput InputPointerUp confirmation, which stops at any disabled ancestor),
//   - transient ancestor disable/re-enable cycles between press and release
//     (via probe.DisabledEdges),
//   - secondary-button capture transfer onto an unpressed sibling button before
//     a primary release (via per-button primary press tickets),
//   - focus loss while pressed,
//   - owner or availability generation rotation while pressed (including A->B->A bounce),
//   - without poisoning subsequent keyboard or accessibility activations.
type pressReleaseGuard struct {
	c            *ui.Context
	btn          ui.Element
	probe        *disabledProbe
	alive        bool
	pressed      bool
	pressSeq     uint64
	activeTicket uint64
	observedUp   bool
	hadFocus     bool
	blocked      bool
	pressedGen   uint64
	pressedEdges uint64
	currentGen   func() uint64
	isDisabled   func() bool
}

func attachPressReleaseGuard(btn ui.Element, currentGen func() uint64, probe *disabledProbe, isDisabled func() bool) *pressReleaseGuard {
	c := ui.Current()
	g := &pressReleaseGuard{
		c:          c,
		btn:        btn,
		probe:      probe,
		alive:      true,
		currentGen: currentGen,
		isDisabled: isDisabled,
	}
	if !btn.Valid() {
		return g
	}
	ui.OnCleanup(func() { g.alive = false })

	// ObserveInput skips the chain whenever any ancestor has flagDisabled set,
	// giving synchronous same-turn confirmation before PointerRelease invokes OnClick.
	btn.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerUp && ev.Button == 0 && !ev.Canceled {
			g.observedUp = true
		}
	})

	btn.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				g.pressSeq++
				g.activeTicket = g.pressSeq
				g.pressed = true
				g.observedUp = false
				g.hadFocus = ui.Untrack(btn.Focused)
				g.blocked = false
				if g.currentGen != nil {
					g.pressedGen = g.currentGen()
				}
				if g.probe != nil {
					g.pressedEdges = g.probe.DisabledEdges()
				}
			} else {
				// Any non-primary press on this button retires any prior primary press ticket.
				g.pressed = false
				g.activeTicket = 0
				g.observedUp = false
				g.hadFocus = false
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			// Require a matched primary press ticket on this exact button. An
			// unmatched primary release (for example after a secondary press on
			// this button replaced SDK capture from another control) rejects the
			// immediately following OnClick without poisoning keyboard activation.
			genOK := g.currentGen == nil || g.pressedGen == g.currentGen()
			edgesOK := g.probe == nil || g.pressedEdges == g.probe.DisabledEdges()
			focusOK := !g.hadFocus || ui.Untrack(btn.Focused)
			disNow := (g.probe != nil && g.probe.Peek()) || (g.isDisabled != nil && g.isDisabled())
			if !g.pressed || g.activeTicket == 0 || !g.observedUp || !genOK || !edgesOK || !focusOK || disNow {
				g.blocked = true
				c.Post(func() {
					if g.alive {
						g.blocked = false
					}
				})
			}
			g.pressed = false
			g.activeTicket = 0
			g.observedUp = false
			g.hadFocus = false
		case ui.PointerCancel:
			g.pressed = false
			g.activeTicket = 0
			g.observedUp = false
			g.hadFocus = false
			g.blocked = false
		}
	})

	btn.OnKey(func(ev ui.KeyEvent) bool {
		g.blocked = false
		return false
	})

	return g
}

// Invalidate retires any in-flight press when ownership or availability changes.
func (g *pressReleaseGuard) Invalidate() {
	if g == nil {
		return
	}
	if g.pressed {
		g.activeTicket = 0
		g.observedUp = false
		g.pressedGen = 0
	}
}

// AllowClick reports whether the current OnClick dispatch is permitted.
func (g *pressReleaseGuard) AllowClick() bool {
	if g == nil || !g.alive {
		return false
	}
	ui.Flush()
	if g.blocked {
		// Consume the single-release rejection so subsequent keyboard or
		// accessibility activations in the same frame are never poisoned.
		g.blocked = false
		return false
	}
	if g.probe != nil && g.probe.Peek() {
		return false
	}
	if g.isDisabled != nil && g.isDisabled() {
		return false
	}
	return true
}

// evictFocusBeforeSwap synchronously evicts focus from a dying owner wrapper
// before ui.DynamicOn swaps its key, preventing focus from automatically
// transferring onto the newly mounted replacement owner.
func evictFocusBeforeSwap(wrapper ui.Element) {
	if wrapper.Valid() {
		wrapper.Disabled(true)
	}
}

// checkFocusedEnabled flushes pending reactive state and confirms that focused
// still holds native focus (which native Disabled(true) on any ancestor
// synchronously evicts, even on ReadOnly editors) and the painted disabled
// snapshot is clear. It never moves or steals focus.
func checkFocusedEnabled(focused ui.Element, probe *disabledProbe) bool {
	ui.Flush()
	if probe != nil && probe.Peek() {
		return false
	}
	return focused.Valid() && ui.Untrack(focused.Focused)
}

// bindSwappableEditor mounts one stable *ui.TextInputElement backed by a
// ui.TextBuffer synchronized to readOrigValue. Caller-attached Disabled,
// OnChange, OnSubmit, OnTextKey, LabelledBy, and Ref bindings remain attached
// to the returned element across ValueFunc owner swaps. Switching owners blurs
// the editor via ownerBox.IgnoreInput (leaving caller-owned ed.Disabled intact)
// and resets the buffer unconditionally so prior undo/redo history and IME
// composition can never leak into the new owner signal.
func bindSwappableEditor(
	fallback *ui.Signal[string],
	readOrigValue func() *ui.Signal[string],
	readValue func() *ui.Signal[string],
	ownerBox ui.Element,
	ownerGenSig *ui.Signal[uint64],
	alive *bool,
) *ui.TextInputElement {
	curOwner := ui.Untrack(readOrigValue)
	initSig := fallback
	if curOwner != nil {
		initSig = curOwner
	}
	buf := ui.NewTextBuffer(initSig.Peek())
	lastBufVer := buf.Version()
	ed := ui.TextInputBufferBase(buf)

	// Register our sync OnChange FIRST so user edits (typing, paste, cut, undo,
	// redo, ReplaceText) update the active external signal before any caller
	// OnChange attached to the returned editor runs.
	ed.Element.OnChange(func() {
		if !*alive {
			return
		}
		lastBufVer = buf.Version()
		sig := ui.Untrack(readValue)
		if sig == nil {
			return
		}
		txt := buf.String()
		if sig.Peek() != txt {
			sig.Set(txt)
		}
	})

	// Mirror TextKey.SetText writes (which mutate buf directly without OnChange)
	// back to the active external signal.
	ui.Watch(buf.Edits, func(ver, _ uint64) {
		if !*alive || ver == lastBufVer {
			return
		}
		lastBufVer = ver
		sig := ui.Untrack(readValue)
		if sig == nil {
			return
		}
		txt := buf.String()
		if sig.Peek() != txt {
			sig.Set(txt)
		}
	})

	type valSyncSnap struct {
		orig *ui.Signal[string]
		val  string
	}
	syncInit := false
	ui.Watch(func() valSyncSnap {
		orig := readOrigValue()
		sig := fallback
		if orig != nil {
			sig = orig
		}
		return valSyncSnap{orig: orig, val: sig.Get()}
	}, func(next, _ valSyncSnap) {
		if !*alive {
			return
		}
		if !syncInit {
			syncInit = true
			return
		}
		if next.orig != curOwner {
			curOwner = next.orig
			if next.orig == nil {
				fallback.Set("")
				next.val = ""
			}
			// Blur the stable editor without touching caller-owned ed.Disabled.
			if ownerBox.Valid() && ed.Valid() && ui.Untrack(ed.Element.Focused) {
				ownerBox.IgnoreInput(true)
				ownerBox.IgnoreInput(false)
			}
			// Always replace buffer content so buf.version advances and native
			// textEdit clears undo/redo history and active IME composition even
			// when the new owner happens to hold the same string as the old one.
			buf.Set(next.val)
			lastBufVer = buf.Version()
			if ownerGenSig != nil {
				ownerGenSig.Set(ownerGenSig.Peek() + 1)
			}
			return
		}
		if buf.String() != next.val {
			buf.Set(next.val)
			lastBufVer = buf.Version()
		}
	})

	return ed
}
