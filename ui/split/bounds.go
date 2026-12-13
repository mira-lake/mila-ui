package split

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/splitcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	inwardCollapseSlack float32 = 24
	seamHitWidth        float32 = 9
	seamDragHighlightW  float32 = 2
)

// widthBinding abstracts a writable width target (*ui.Signal[float32] or a
// width field inside *ui.Signal[ShellLayoutPrefs]) with stable identity for
// mid-drag binding-swap detection.
type widthBinding struct {
	id    any
	peek  func() float32
	write func(float32)
}

func (b widthBinding) valid() bool {
	return b.id != nil && b.peek != nil && b.write != nil
}

func signalWidthBinding(sig *ui.Signal[float32]) widthBinding {
	if sig == nil {
		return widthBinding{}
	}
	return widthBinding{
		id:    sig,
		peek:  sig.Peek,
		write: sig.Set,
	}
}

func prefsNavWidthBinding(sig *ui.Signal[ShellLayoutPrefs]) widthBinding {
	if sig == nil {
		return widthBinding{}
	}
	return widthBinding{
		id:   sig,
		peek: func() float32 { return sig.Peek().NavigationWidth },
		write: func(v float32) {
			p := sig.Peek()
			if p.NavigationWidth != v {
				p.NavigationWidth = v
				sig.Set(p)
			}
		},
	}
}

func prefsToolWidthBinding(sig *ui.Signal[ShellLayoutPrefs]) widthBinding {
	if sig == nil {
		return widthBinding{}
	}
	return widthBinding{
		id:   sig,
		peek: func() float32 { return sig.Peek().ToolWidth },
		write: func(v float32) {
			p := sig.Peek()
			if p.ToolWidth != v {
				p.ToolWidth = v
				sig.Set(p)
			}
		},
	}
}

func shellSeamColor(tok theme.Tokens) s.Color {
	return seamdivider.SeamColor(tok)
}

type boundedDividerSpec struct {
	label             string
	visible           bool
	hideVisual        bool
	seamX             float32
	topInset          float32
	sign              float32
	binding           widthBinding
	shown             float32
	reset             float32
	defaultWidth      float32
	dragMin           float32
	dragMax           float32
	minBound          float32
	staticMax         float32
	keyStep           float32
	dragCollapse      bool
	collapseThreshold float32
	onCollapse        func()
	onCommit          func(float32)
}

type boundedDividersFrame struct {
	showA, showC            bool
	hideNavVisual           bool
	hideToolVisual          bool
	cur                     splitcore.WorkbenchAlloc
	bAlloc                  splitcore.BoundedAlloc
	bounds                  splitcore.WorkbenchBounds
	navBinding, toolBinding widthBinding
	navReset, toolReset     float32
	navDefault, toolDefault float32
	toolTopInset            float32
	keyStep                 float32
	onNavCollapse           func()
	onToolCollapse          func()
	onNavCommit             func(float32)
	onToolCommit            func(float32)
}

type boundedSeamState struct {
	active           widthBinding
	dragging         bool
	dragChanged      bool
	wrotePreview     bool
	lastPreviewVal   float32
	dragCanceled     bool
	armed            bool
	selfPressHandled bool
	startSaved       float32
	startShown       float32
	startLocalX      float32
	lastLocalX       float32
	raw              float32
	seenInView       bool
	disabled         bool
	unmounted        bool
	focusVisible     bool
}

func sanitizePositiveF32(v float32) float32 {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v <= 0 {
		return 0
	}
	return v
}

func clampF32(v, lo, hi float32) float32 {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func commitBoundedWidth(b widthBinding, shown, next, dragMin, dragMax float32) bool {
	if next != shown {
		b.write(next)
		return true
	}
	cur := b.peek()
	if cur >= dragMin && cur <= dragMax && next != cur {
		b.write(next)
		return true
	}
	return false
}

func boundedResetTarget(reset, minBound, staticMax float32) float32 {
	r := max(minBound, reset)
	if staticMax > 0 {
		r = min(r, staticMax)
	}
	return r
}

func boundedCollapseArmed(raw, startShown, collapseThreshold float32) bool {
	if !(raw < startShown) {
		return false
	}
	slack := min(inwardCollapseSlack, startShown*0.35)
	effThreshold := min(collapseThreshold, startShown-slack)
	return raw < effThreshold
}

func renderBoundedDividers(
	host ui.Element,
	readFrame func() boundedDividersFrame,
	navRailRef, toolRailRef *ui.Element,
) (navArmed, toolArmed *ui.Signal[bool]) {
	c := ui.Current()
	navArmed = renderBoundedSeamDivider(host, "navigation-rail", navRailRef, func() boundedDividerSpec {
		in := readFrame()
		navSeamX, _ := in.cur.SeamPositions()
		return boundedDividerSpec{
			label:             i18n.TextFor(i18n.ResolveLocaleIn(c), "splitNavigationDivider", nil),
			visible:           in.showA && in.bAlloc.Alloc.Draggable,
			hideVisual:        in.hideNavVisual,
			seamX:             navSeamX,
			topInset:          0,
			sign:              1,
			binding:           in.navBinding,
			shown:             in.bAlloc.AShown,
			reset:             in.navReset,
			defaultWidth:      in.navDefault,
			dragMin:           in.bAlloc.ADragMin,
			dragMax:           in.bAlloc.ADragMax,
			minBound:          in.bAlloc.NavMin,
			staticMax:         in.bAlloc.NavStaticMax,
			keyStep:           in.keyStep,
			dragCollapse:      in.bounds.DragCollapse,
			collapseThreshold: in.bounds.NavCollapseAt,
			onCollapse:        in.onNavCollapse,
			onCommit:          in.onNavCommit,
		}
	})
	toolArmed = renderBoundedSeamDivider(host, "tool-rail", toolRailRef, func() boundedDividerSpec {
		in := readFrame()
		_, toolSeamX := in.cur.SeamPositions()
		return boundedDividerSpec{
			label:             i18n.TextFor(i18n.ResolveLocaleIn(c), "splitToolDivider", nil),
			visible:           in.showC && in.bAlloc.Alloc.Draggable,
			hideVisual:        in.hideToolVisual,
			seamX:             toolSeamX,
			topInset:          in.toolTopInset,
			sign:              -1,
			binding:           in.toolBinding,
			shown:             in.bAlloc.CShown,
			reset:             in.toolReset,
			defaultWidth:      in.toolDefault,
			dragMin:           in.bAlloc.CDragMin,
			dragMax:           in.bAlloc.CDragMax,
			minBound:          in.bAlloc.ToolMin,
			staticMax:         in.bAlloc.ToolStaticMax,
			keyStep:           in.keyStep,
			dragCollapse:      in.bounds.DragCollapse,
			collapseThreshold: in.bounds.ToolCollapseAt,
			onCollapse:        in.onToolCollapse,
			onCommit:          in.onToolCommit,
		}
	})
	return navArmed, toolArmed
}

func renderBoundedSeamDivider(
	host ui.Element,
	key string,
	railRef *ui.Element,
	readSpec func() boundedDividerSpec,
) *ui.Signal[bool] {
	c := ui.Current()
	winHidden := c.WindowHidden()
	armedSig := ui.NewSignal(false).OwnedWrite()
	specMemo := ui.NewMemoFunc(func() *boundedDividerSpec {
		v := readSpec()
		return &v
	}, nil)

	st := &boundedSeamState{}
	var handle ui.Element
	var rtlSig *ui.Signal[bool]

	effectiveSign := func(sp *boundedDividerSpec) float32 {
		sign := sp.sign
		if rtlSig != nil && rtlSig.Peek() {
			sign = -sign
		}
		return sign
	}

	rollback := func(markCanceled, postWrite bool) {
		wasDragging := st.dragging
		hadPreview := st.wrotePreview
		lastPreview := st.lastPreviewVal
		prev := st.active
		startSaved := st.startSaved
		st.dragging = false
		st.dragChanged = false
		st.wrotePreview = false
		st.lastPreviewVal = 0
		st.armed = false
		st.selfPressHandled = false
		st.active = widthBinding{}
		if markCanceled {
			st.dragCanceled = true
		}
		if postWrite {
			c.Post(func() {
				if st.unmounted {
					return
				}
				armedSig.Set(false)
				if wasDragging && hadPreview && prev.valid() && sameF32(prev.peek(), lastPreview) {
					prev.write(startSaved)
				}
			})
		} else {
			armedSig.Set(false)
			if wasDragging && hadPreview && prev.valid() && sameF32(prev.peek(), lastPreview) {
				prev.write(startSaved)
			}
		}
		if handle.Valid() {
			handle.Repaint()
		}
	}

	applyReset := func(sp *boundedDividerSpec) {
		if !sp.binding.valid() {
			return
		}
		r := sanitizePositiveF32(sp.reset)
		if r <= 0 {
			return
		}
		target := boundedResetTarget(r, sp.minBound, sp.staticMax)
		effectiveCurrent := sp.binding.peek()
		if sanitizePositiveF32(effectiveCurrent) == 0 {
			if sp.defaultWidth > 0 {
				effectiveCurrent = boundedResetTarget(sp.defaultWidth, sp.minBound, sp.staticMax)
			} else {
				effectiveCurrent = sp.shown
			}
		}
		if effectiveCurrent != target {
			sp.binding.write(target)
			if sp.onCommit != nil {
				sp.onCommit(target)
			}
		}
	}

	rail := ui.Box().Key(key)
	if railRef != nil {
		rail.Ref(railRef)
	}
	rail.Style(
		s.Position(s.Absolute),
		s.Bottom(0),
		s.Width(seamHitWidth),
		s.ZIndex(3),
		s.Dynamic(func() s.Attr {
			sp := specMemo.Get()
			seamOffset := sp.seamX - (seamHitWidth-1)/2
			return s.Of(s.Top(sp.topInset), s.InsetStart(seamOffset))
		}),
	).Hidden(func() bool {
		sp := specMemo.Get()
		return !sp.visible || !sp.binding.valid() || winHidden.Get()
	})

	probe := paintutil.NewHostProbe(true, nil, func(disabled bool) {
		st.disabled = disabled
		if disabled && st.dragging {
			rollback(true, true)
		}
		if handle.Valid() {
			handle.Repaint()
		}
	})
	probe.Attach(rail)
	tokens := probe.Tokens()
	inView := rail.InView(ui.InViewOptions{})

	activeMemo := ui.NewMemo(func() bool {
		sp := specMemo.Get()
		return sp.visible && sp.binding.valid() && !winHidden.Get() && !probe.Get()
	})

	rail.Children(func() {
		disabledLine := ui.Box().
			Key(key + "-disabled-seam").
			Style(paintutil.CanvasStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			Hidden(func() bool {
				sp := specMemo.Get()
				return !sp.visible || !sp.binding.valid() || winHidden.Get() || activeMemo.Get() || sp.hideVisual
			})
		disabledLine.Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
			cx := r.X + (r.W-1)/2
			p.Fill(ui.Rect{X: cx, Y: r.Y, W: 1, H: r.H}, seamdivider.SeamColor(*tok), 0)
		})

		handle = ui.Box().
			Key(seamdivider.DividerKey(key, 0)).
			Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Cursor(s.CursorResizeEW),
				s.Opacity(func() float32 {
					if specMemo.Get().hideVisual {
						return 0
					}
					return 1
				}),
			).
			Hidden(func() bool {
				return !activeMemo.Get()
			}).
			Focusable().
			Role(ui.RoleSplitter).
			Label(func() string {
				if l := specMemo.Get().label; l != "" {
					return l
				}
				return "Divider"
			}).
			FocusRing(false)

		handle.OnFocus(func(focused bool) {
			if !focused && st.dragging {
				rollback(true, false)
			}
		})

		endDragForKey := func() {
			if !st.dragging {
				return
			}
			st.dragging = false
			st.dragChanged = false
			st.wrotePreview = false
			st.lastPreviewVal = 0
			st.armed = false
			st.dragCanceled = true
			st.selfPressHandled = false
			st.active = widthBinding{}
			armedSig.Set(false)
			if handle.Valid() {
				handle.Repaint()
			}
		}

		handle.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 || st.disabled || st.unmounted || winHidden.Peek() {
				return false
			}
			sp := specMemo.Peek()
			if !sp.visible || !sp.binding.valid() {
				return false
			}
			if ev.Key == ui.KeyEscape && st.dragging {
				rollback(true, false)
				return true
			}
			sign := effectiveSign(sp)
			keyStep := sp.keyStep
			if keyStep <= 0 {
				keyStep = 10
			}
			switch ev.Key {
			case ui.KeyLeft:
				endDragForKey()
				next := clampF32(sp.shown-sign*keyStep, sp.dragMin, sp.dragMax)
				if commitBoundedWidth(sp.binding, sp.shown, next, sp.dragMin, sp.dragMax) && sp.onCommit != nil {
					sp.onCommit(sp.binding.peek())
				}
				return true
			case ui.KeyRight:
				endDragForKey()
				next := clampF32(sp.shown+sign*keyStep, sp.dragMin, sp.dragMax)
				if commitBoundedWidth(sp.binding, sp.shown, next, sp.dragMin, sp.dragMax) && sp.onCommit != nil {
					sp.onCommit(sp.binding.peek())
				}
				return true
			case ui.KeyHome:
				endDragForKey()
				if commitBoundedWidth(sp.binding, sp.shown, sp.dragMin, sp.dragMin, sp.dragMax) && sp.onCommit != nil {
					sp.onCommit(sp.binding.peek())
				}
				return true
			case ui.KeyEnd:
				endDragForKey()
				if commitBoundedWidth(sp.binding, sp.shown, sp.dragMax, sp.dragMin, sp.dragMax) && sp.onCommit != nil {
					sp.onCommit(sp.binding.peek())
				}
				return true
			case ui.KeyEnter:
				endDragForKey()
				applyReset(sp)
				return true
			}
			return false
		})

		handle.OnPressOutside(func() {
			st.selfPressHandled = false
			if st.dragging {
				rollback(false, false)
			}
		})
		handle.OnPressInside(func() {
			if st.selfPressHandled {
				st.selfPressHandled = false
				return
			}
			if st.dragging {
				rollback(false, false)
			}
		})

		handle.OnPointer(func(ev ui.PointerEvent) {
			if st.unmounted {
				return
			}
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					if st.dragging {
						rollback(true, false)
					}
					return
				}
				if st.disabled || winHidden.Peek() {
					return
				}
				sp := specMemo.Peek()
				if !sp.visible || !sp.binding.valid() {
					return
				}
				if ev.Clicks == 2 {
					rollback(false, false)
					st.dragCanceled = false
					st.selfPressHandled = true
					applyReset(sp)
					return
				}
				lx := localXOf(host, ev.Window.X, ev.Window.Y)
				st.dragCanceled = false
				st.dragging = true
				st.dragChanged = false
				st.wrotePreview = false
				st.lastPreviewVal = 0
				st.armed = false
				st.selfPressHandled = true
				st.active = sp.binding
				st.startSaved = sp.binding.peek()
				st.startShown = sp.shown
				st.startLocalX = lx
				st.lastLocalX = lx
				st.raw = sp.shown
				armedSig.Set(false)
				handle.Repaint()

			case ui.PointerMove:
				if !st.dragging || st.dragCanceled || st.disabled || winHidden.Peek() {
					return
				}
				sp := specMemo.Peek()
				if !sp.visible || !sp.binding.valid() || sp.binding.id != st.active.id {
					rollback(true, false)
					return
				}
				lx := localXOf(host, ev.Window.X, ev.Window.Y)
				if lx != st.lastLocalX {
					st.lastLocalX = lx
					sign := effectiveSign(sp)
					st.raw = st.startShown + sign*(lx-st.startLocalX)
					next := clampF32(st.raw, sp.dragMin, sp.dragMax)
					if commitBoundedWidth(sp.binding, sp.shown, next, sp.dragMin, sp.dragMax) {
						st.dragChanged = true
						st.wrotePreview = true
						st.lastPreviewVal = sp.binding.peek()
					}
					nextArmed := sp.dragCollapse && sp.onCollapse != nil &&
						boundedCollapseArmed(st.raw, st.startShown, sp.collapseThreshold)
					if st.armed != nextArmed {
						st.armed = nextArmed
						armedSig.Set(nextArmed)
						handle.Repaint()
					}
				}

			case ui.PointerRelease:
				if ev.Button != 0 {
					if st.dragging {
						rollback(true, false)
					}
					return
				}
				if st.dragCanceled {
					st.dragCanceled = false
					return
				}
				if !st.dragging {
					return
				}
				sp := specMemo.Peek()
				if st.disabled || winHidden.Peek() || !sp.visible || !sp.binding.valid() || sp.binding.id != st.active.id {
					rollback(false, false)
					return
				}
				wasDragging := st.dragging
				dragChanged := st.dragChanged
				hadPreview := st.wrotePreview
				lastPreview := st.lastPreviewVal
				shouldCollapse := st.armed && sp.dragCollapse && sp.onCollapse != nil
				restore := st.startSaved
				startShown := st.startShown
				binding := st.active
				st.dragging = false
				st.dragChanged = false
				st.wrotePreview = false
				st.lastPreviewVal = 0
				st.armed = false
				st.selfPressHandled = false
				st.active = widthBinding{}
				armedSig.Set(false)
				handle.Repaint()
				hostOverwrote := hadPreview && !sameF32(binding.peek(), lastPreview)
				if shouldCollapse {
					if hadPreview && !hostOverwrote {
						binding.write(restore)
					}
					sp.onCollapse()
				} else if wasDragging && dragChanged && !hostOverwrote {
					effectiveStart := restore
					if sanitizePositiveF32(effectiveStart) == 0 {
						effectiveStart = startShown
					}
					if binding.peek() == effectiveStart {
						binding.write(restore)
					} else if sp.onCommit != nil {
						sp.onCommit(binding.peek())
					}
				}

			case ui.PointerCancel:
				rollback(false, false)
				st.dragCanceled = false
			}
		})

		handle.Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			if specMemo.Peek().hideVisual {
				return
			}
			tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
			cx := r.X + (r.W-1)/2
			hairlineCol := seamdivider.SeamColor(*tok)
			if p.Disabled() {
				p.Fill(ui.Rect{X: cx, Y: r.Y, W: 1, H: r.H}, hairlineCol, 0)
				return
			}
			accentCol := seamdivider.HoverColor(*tok)
			lineW := float32(1)
			col := hairlineCol
			switch {
			case st.armed:
				col = tok.Status.Warning.Fill
				lineW = seamDragHighlightW
			case st.dragging:
				col = accentCol
				lineW = seamDragHighlightW
			case p.Hovered():
				col = accentCol
			}
			lineX := cx
			if lineW > 1 {
				lineX = cx - (lineW-1)/2
			}
			p.Fill(ui.Rect{X: lineX, Y: r.Y, W: lineW, H: r.H}, col, 0)
			if st.focusVisible {
				focusW := tok.Focus.Width
				focusOff := tok.Focus.Offset
				ringR := ui.Rect{X: cx - focusOff, Y: r.Y, W: 1 + 2*focusOff, H: r.H}
				halo := paintutil.Color(p.Theme(), tok.Focus.Halo)
				if halo.A > 0 {
					p.Border(ringR, halo, focusW+1, 0)
				}
				p.Border(ringR, tok.Focus.Ring, focusW, 0)
			}
		})

		focusInit := false
		ui.Effect(func() {
			vis := handle.FocusVisible()
			changed := vis != st.focusVisible
			st.focusVisible = vis
			if focusInit && changed && handle.Valid() {
				handle.Repaint()
			}
			focusInit = true
		})
	})

	rtlSig = mount.WatchRTL(c, handle)

	type boundedWatchSnap struct {
		active     bool
		hideVisual bool
		bindingID  any
		tok        *theme.Tokens
		hidden     bool
		inView     bool
	}
	watchInit := false
	readers.WatchSnapshot(func() boundedWatchSnap {
		sp := specMemo.Get()
		return boundedWatchSnap{
			active:     activeMemo.Get(),
			hideVisual: sp.hideVisual,
			bindingID:  sp.binding.id,
			tok:        tokens.Get(),
			hidden:     winHidden.Get(),
			inView:     inView.Get(),
		}
	}, func(next, prev boundedWatchSnap) {
		if next.inView {
			st.seenInView = true
		}
		lostView := st.seenInView && !next.inView
		if st.dragging && (!next.active || next.bindingID == nil || next.bindingID != st.active.id || next.hidden || lostView) {
			rollback(true, false)
		}
		if watchInit && handle.Valid() && (next.tok != prev.tok || next.hideVisual != prev.hideVisual || next.active != prev.active) {
			handle.Repaint()
		}
		watchInit = true
	})

	ui.OnCleanup(func() {
		st.unmounted = true
		rollback(false, false)
	})

	return armedSig
}
