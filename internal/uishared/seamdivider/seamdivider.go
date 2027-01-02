// Package seamdivider provides a flush-seam interactive vertical splitter for
// workbench and inspector panes.
package seamdivider

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	inwardCollapseSlack float32 = 24
	seamHitWidth        float32 = 9
	seamDragHighlightW  float32 = 2
)

// Spec describes the live layout, bounds, target width signal, and callbacks
// of a flush-seam vertical splitter.
type Spec struct {
	Label             string
	Visible           bool
	HideVisual        bool
	Physical          bool    // Pin SeamX, Sign, and Left/Right keys to physical left-to-right coordinates even in RTL.
	SeamX             float32 // 1-DIP seam X in parent coordinates
	TopInset          float32 // Y offset where the divider begins (0 for full height)
	Sign              float32 // +1 for left pane, -1 for right pane
	Width             *ui.Signal[float32]
	Shown             float32
	Reset             float32
	DefaultWidth      float32 // Optional fallback width when Width <= 0 (avoids no-op reset commits).
	DragMin           float32
	DragMax           float32
	MinBound          float32
	StaticMax         float32
	DragCollapse      bool
	CollapseThreshold float32
	OnCollapse        func()
	OnCommit          func(width float32) // Fires once on completed resize when width changes.
	HoverColor        s.Color             // Optional override; zero/transparent uses HoverColor(tok).
}

// Options configures a mounted flush-seam vertical splitter.
type Options struct {
	// Key optionally assigns a stable element key to the splitter rail.
	Key string
	// Read returns the current Spec and is evaluated inside reactive bindings so
	// position, bounds, visibility, and target width signals can change without
	// remounting the splitter.
	Read func() Spec
	// Ref optionally receives the mounted rail ui.Element.
	Ref *ui.Element
}

type seamDrag struct {
	width           *ui.Signal[float32]
	saved, shown    float32
	start           ui.Point
	sign, lastDelta float32
	preview         float32
	changed         bool
}

// Only a preview still owned by this drag can be committed or restored.
func (d seamDrag) ownsWidth() bool {
	want := d.saved
	if d.changed {
		want = d.preview
	}
	got := d.width.Peek()
	return got == want || math.IsNaN(float64(got)) && math.IsNaN(float64(want))
}

func (d seamDrag) collapseArmed(sp Spec) bool {
	return d.width != nil && sp.DragCollapse && sp.OnCollapse != nil &&
		collapseArmedForDrag(d.shown+d.sign*d.lastDelta, d.shown, sp.CollapseThreshold)
}

func (d seamDrag) matches(sp Spec) bool {
	return d.width == sp.Width && d.sign == sp.Sign && d.ownsWidth()
}

// The rail moves with the preview. Map both points through the same current
// transform so moving the rail does not feed back into the drag distance.
func (d seamDrag) delta(rail ui.Element, at ui.Point) (float32, bool) {
	origin, ok := paintutil.PointerLocal(rail, ui.PointerEvent{Window: d.start})
	if !ok {
		return 0, false
	}
	current, ok := paintutil.PointerLocal(rail, ui.PointerEvent{Window: at})
	return current.X - origin.X, ok
}

func sanitizePositive(v float32) float32 {
	if !kernelbase.PosFinite32(v) {
		return 0
	}
	return v
}

func clampFloat32(v, lo, hi float32) float32 {
	if !kernelbase.IsFinite32(lo) {
		lo = 0
	}
	if !kernelbase.IsFinite32(hi) {
		hi = lo
	}
	return kernelbase.Clamp32(v, lo, hi)
}

func normalizeSpec(sp Spec) Spec {
	if !kernelbase.IsFinite32(sp.SeamX) {
		sp.SeamX = 0
	}
	if !kernelbase.IsFinite32(sp.TopInset) {
		sp.TopInset = 0
	}
	if !kernelbase.IsFinite32(sp.Sign) {
		sp.Sign = 0
	}
	sp.DragMin = kernelbase.NonNegFinite32(sp.DragMin)
	if !kernelbase.IsFinite32(sp.DragMax) || sp.DragMax < sp.DragMin {
		sp.DragMax = sp.DragMin
	}
	sp.MinBound = kernelbase.NonNegFinite32(sp.MinBound)
	sp.StaticMax = sanitizePositive(sp.StaticMax)
	if sp.StaticMax > 0 && sp.StaticMax < sp.MinBound {
		sp.StaticMax = sp.MinBound
	}
	sp.Reset = sanitizePositive(sp.Reset)
	sp.DefaultWidth = sanitizePositive(sp.DefaultWidth)
	if !kernelbase.IsFinite32(sp.Shown) || sp.Shown < 0 {
		fallback := sp.DragMin
		if sp.Width != nil {
			if cur := sp.Width.Get(); kernelbase.IsFinite32(cur) && cur >= 0 {
				fallback = clampFloat32(cur, sp.DragMin, sp.DragMax)
			}
		}
		sp.Shown = fallback
	}
	return sp
}

func (sp Spec) shouldResize(next float32) bool {
	if next != sp.Shown {
		return true
	}
	// Preserve an out-of-range preference when the pane is already clamped.
	cur := sp.Width.Peek()
	return cur >= sp.DragMin && cur <= sp.DragMax && next != cur
}

func resetTargetWidth(reset, minBound, staticMax float32) float32 {
	reset = sanitizePositive(reset)
	minBound = kernelbase.NonNegFinite32(minBound)
	staticMax = sanitizePositive(staticMax)
	r := max(minBound, reset)
	if staticMax > 0 {
		r = max(minBound, min(r, staticMax))
	}
	return r
}

func collapseArmedForDrag(raw, startShown, collapseThreshold float32) bool {
	if !kernelbase.IsFinite32(raw) || !kernelbase.IsFinite32(startShown) || !kernelbase.IsFinite32(collapseThreshold) {
		return false
	}
	// Require actual inward motion relative to the drag start so outward drags
	// on an already-compressed pane can never arm collapse.
	if !(raw < startShown) {
		return false
	}
	slack := min(inwardCollapseSlack, startShown*0.35)
	effThreshold := min(collapseThreshold, startShown-slack)
	return raw < effThreshold
}

// SeamColor returns the resting 1-DIP hairline color for flush pane seams in
// the active theme appearance.
func SeamColor(tok theme.Tokens) s.Color {
	return themerecipe.SeamInk(&tok)
}

// HoverColor returns the unified splitter hover and drag highlight color:
// primary accent in Light & Dark, bright hairline in Pure Black OLED.
func HoverColor(tok theme.Tokens) s.Color {
	return themerecipe.ActiveSeamInk(&tok)
}

// dividerKey returns a stable handle key for a given rail key.
func dividerKey(railKey string) string {
	if railKey == "" {
		railKey = "split"
	}
	return railKey + "-divider"
}

// Render mounts a flush-seam interactive splitter centered on Spec.SeamX and
// returns a reactive reader reporting whether drag-collapse is currently armed.
// It preserves pixel-flush pane backgrounds, [DragMin, DragMax] clamping with
// overshoot deadband, Escape/CancelPress/interrupt rollback, double-click
// reset, and keyboard adjustment.
func Render(opts Options) ui.Reader[bool] {
	c := ui.Current()
	tokens := theme.TokensOf()
	armedSig := ui.NewSignal(false).OwnedWrite()

	readSpec := opts.Read
	if readSpec == nil {
		readSpec = func() Spec { return Spec{} }
	}
	rail := ui.Box()
	var handle, probe ui.Element
	var curSpec Spec
	specVer := readers.VersionMemo(func() bool {
		curSpec = readSpec()
		// The rail reads its position before its handle is mounted.
		if !curSpec.Physical && mount.Direction(c, rail) == ui.RightToLeft {
			curSpec.Sign = -curSpec.Sign
		}
		curSpec = normalizeSpec(curSpec)
		return true
	})
	getSpec := func() Spec {
		specVer.Get()
		return curSpec
	}
	peekSpec := func() Spec {
		specVer.Peek()
		return curSpec
	}

	var drag seamDrag
	var focusVis, unmounted bool

	endDrag := func() {
		if drag.width == nil {
			return
		}
		drag = seamDrag{}
		armedSig.Set(false)
		if handle.Valid() {
			handle.Repaint()
		}
	}
	rollback := func() {
		d := drag
		endDrag()
		if d.changed && d.ownsWidth() {
			d.width.Set(d.saved)
		}
	}

	applyReset := func(sp Spec) {
		if sp.Width == nil {
			return
		}
		r := sanitizePositive(sp.Reset)
		if r <= 0 {
			return
		}
		target := resetTargetWidth(r, sp.MinBound, sp.StaticMax)
		effectiveCurrent := sp.Width.Peek()
		if sanitizePositive(effectiveCurrent) == 0 {
			if def := sanitizePositive(sp.DefaultWidth); def > 0 {
				effectiveCurrent = resetTargetWidth(def, sp.MinBound, sp.StaticMax)
			} else {
				effectiveCurrent = sp.Shown
			}
		}
		if effectiveCurrent != target {
			sp.Width.Set(target)
			if sp.OnCommit != nil {
				sp.OnCommit(target)
			}
		}
	}

	if opts.Key != "" {
		rail.Key(opts.Key)
	}
	if opts.Ref != nil {
		rail.Ref(opts.Ref)
	}
	gate := overlay.TrackAvailability(rail, nil, nil)
	syncAvailability := func(a overlay.Availability) overlay.Availability {
		if handle.Valid() && probe.Valid() {
			a.Disabled = paintutil.DisabledSync(handle, probe)
		}
		return a
	}
	rail.Style(
		s.Position(s.Absolute),
		s.Bottom(0),
		s.Width(seamHitWidth),
		s.ZIndex(3),
		s.Dynamic(func() s.Attr {
			sp := getSpec()
			seamOffset := sp.SeamX - (seamHitWidth-1)/2
			if sp.Physical {
				return s.Of(s.Top(sp.TopInset), s.Left(seamOffset))
			}
			return s.Of(s.Top(sp.TopInset), s.InsetStart(seamOffset))
		}),
	).Hidden(func() bool {
		sp := getSpec()
		return !sp.Visible || sp.Width == nil
	})

	rail.Children(func() {
		handle = ui.Box().
			Key(dividerKey(opts.Key)).
			Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Cursor(s.CursorResizeEW),
				s.Opacity(func() float32 {
					if getSpec().HideVisual {
						return 0
					}
					return 1
				}),
			).
			Focusable().
			Role(ui.RoleSplitter).
			Label(func() string {
				if l := getSpec().Label; l != "" {
					return l
				}
				return "Divider"
			}).
			FocusRing(false)

		// Capture can outlive an ancestor becoming disabled, even before paint.
		probe = paintutil.DisabledProbe(handle)
		available := func(sp Spec) bool {
			if !sp.Visible || sp.Width == nil {
				return false
			}
			return syncAvailability(gate.Peek()).CanAct()
		}
		handle.OnFocus(func(focused bool) {
			if !focused {
				rollback()
			}
		})
		handle.OnPressOutside(rollback)

		// Resolve the same scoped spacing for keyboard input and accessibility.
		keyStep := ui.NewMemo(func() float32 {
			var step float32
			_ = c.Theme() // Follow spacing changes before sampling the scoped theme.
			handle.Children(func() { step = ui.Untrack(c.Theme).Space(2.5) })
			return step
		})
		readers.WatchFloat32(keyStep.Get, func(step, _ float32) { handle.Step(float64(step)) })
		// Rebind the value only when the bounds change. Width previews
		// update the existing binding without allocating a new one.
		var lo, hi float32
		readers.Watch(func() bool {
			sp := getSpec()
			same := lo == sp.DragMin && hi == sp.DragMax
			lo, hi = sp.DragMin, sp.DragMax
			return same
		}, func() {
			handle.Range(float64(lo), float64(hi), func() float64 {
				sp := getSpec()
				return float64(clampFloat32(sp.Shown, sp.DragMin, sp.DragMax))
			})
		})

		handle.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 || unmounted {
				return false
			}
			sp := peekSpec()
			if !available(sp) || drag.width != nil && !drag.matches(sp) {
				rollback()
				return false
			}
			if ev.Key == ui.KeyEscape && drag.width != nil {
				rollback()
				return true
			}
			var next float32
			switch ev.Key {
			case ui.KeyLeft, ui.KeyRight:
				step := keyStep.Peek()
				if ev.Key == ui.KeyLeft {
					step = -step
				}
				next = clampFloat32(sp.Shown+sp.Sign*step, sp.DragMin, sp.DragMax)
			case ui.KeyHome:
				next = clampFloat32(sp.DragMin, sp.DragMin, sp.DragMax)
			case ui.KeyEnd:
				next = clampFloat32(sp.DragMax, sp.DragMin, sp.DragMax)
			case ui.KeyEnter:
				if sanitizePositive(sp.Reset) == 0 {
					return true
				}
			default:
				return false
			}
			// Compute from the preview, then compare against the preference
			// that preceded the drag, just as a pointer release would.
			if drag.width != nil {
				sp.Shown = drag.shown
				rollback()
			}
			if ev.Key == ui.KeyEnter {
				applyReset(sp)
			} else if sp.shouldResize(next) {
				sp.Width.Set(next)
				if sp.OnCommit != nil {
					sp.OnCommit(next)
				}
			}
			return true
		})

		handle.OnPointer(func(ev ui.PointerEvent) {
			if unmounted {
				return
			}
			switch ev.Kind {
			case ui.PointerPress:
				rollback()
				if ev.Button != 0 {
					return
				}
				sp := peekSpec()
				if !available(sp) {
					return
				}
				if ev.Clicks == 2 {
					applyReset(sp)
					return
				}
				drag = seamDrag{width: sp.Width, saved: sp.Width.Peek(), shown: sp.Shown, sign: sp.Sign, start: ev.Window}
				handle.Repaint()
			case ui.PointerCancel:
				rollback()
			case ui.PointerMove, ui.PointerRelease:
				if drag.width == nil {
					return
				}
				sp := peekSpec()
				if ev.Button != 0 || !available(sp) || !drag.matches(sp) {
					rollback()
					return
				}
				dx, ok := drag.delta(rail, ev.Window)
				if !ok || (ev.Kind == ui.PointerRelease && dx == 0) {
					rollback()
					return
				}
				if ev.Kind == ui.PointerMove {
					if dx == drag.lastDelta {
						return
					}
					drag.lastDelta = dx
					raw := drag.shown + drag.sign*dx
					next := clampFloat32(raw, sp.DragMin, sp.DragMax)
					// A sibling may have reclaimed the freed space and lowered
					// DragMax. Returning to the origin restores the preference
					// before applying any new bounds, keeping capture alive.
					if dx == 0 {
						if drag.changed {
							drag.changed = false
							drag.width.Set(drag.saved)
						}
					} else if sp.shouldResize(next) {
						drag.changed = true
						drag.preview = next
						drag.width.Set(next)
					}
					armed := drag.collapseArmed(sp)
					if armed != armedSig.Peek() {
						armedSig.Set(armed)
						handle.Repaint()
					}
					return
				}
				drag.lastDelta = dx
				if drag.collapseArmed(sp) {
					rollback()
					sp.OnCollapse()
					return
				}
				d := drag
				endDrag()
				if d.changed {
					// A resize of the host may have narrowed the range since the last move.
					final := clampFloat32(d.preview, sp.DragMin, sp.DragMax)
					if final == d.shown || final == d.saved {
						d.width.Set(d.saved)
					} else {
						d.width.Set(final)
						if sp.OnCommit != nil {
							sp.OnCommit(final)
						}
					}
				}
			}
		})

		handle.Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			disabled := p.Disabled()
			sp := peekSpec()
			if sp.HideVisual {
				return
			}
			tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
			cx := r.X + (r.W-1)/2
			hairlineCol := SeamColor(*tok)
			if disabled {
				p.Fill(ui.Rect{X: cx, Y: r.Y, W: 1, H: r.H}, hairlineCol, 0)
				return
			}

			accentCol := sp.HoverColor
			if accentCol.Themed() {
				accentCol = p.Theme().Resolve(accentCol)
			}
			if accentCol.A == 0 {
				accentCol = HoverColor(*tok)
			}
			lineW := float32(1)
			col := hairlineCol
			switch {
			case armedSig.Peek():
				col = tok.Status.Warning.Fill
				lineW = seamDragHighlightW
			case drag.width != nil:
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
			if focusVis {
				focusRing := tok.Focus.Ring
				focusHalo := tok.Focus.Halo
				focusW := tok.Focus.Width
				focusOff := tok.Focus.Offset
				ringR := ui.Rect{X: cx - focusOff, Y: r.Y, W: 1 + 2*focusOff, H: r.H}
				if focusHalo.A > 0 {
					p.Border(ringR, focusHalo, focusW+1, 0)
				}
				p.Border(ringR, focusRing, focusW, 0)
			}
		})

		ui.Effect(func() {
			focusVis = handle.FocusVisible()
			handle.Repaint()
		})

		// Intercept hits over the splitter while the window is hidden without
		// hiding the rail itself, so an existing handle focus survives and
		// presses while hidden cannot steal focus from another control.
		ui.Box().
			Style(s.Position(s.Absolute), s.Insets(0)).
			AccessHidden(true).
			KeepFocus().
			Hidden(func() bool { return !gate.Get().Hidden }).
			OnPointer(func(ui.PointerEvent) {})
	})

	themeStamp := ui.NewMemo(func() uint64 { return paintutil.TokenStamp(tokens.Get()) })
	var next, previous struct {
		hover               s.Color
		tok                 uint64
		visible, hideVisual bool
	}
	var cancel, armed bool
	readers.Watch(func() bool {
		sp := getSpec()
		// A spec can supply a fixed Shown without reading the width.
		// Observe every host change, even if the old preview later returns.
		if sp.Width != nil {
			_ = sp.Width.Get()
		}
		availability := gate.Get()
		cancel = false
		if drag.width != nil {
			cancel = !sp.Visible || !syncAvailability(availability).CanAct() || !drag.matches(sp)
		}
		armed = drag.collapseArmed(sp)
		next.visible = sp.Visible && !availability.Hidden
		next.hideVisual = sp.HideVisual
		next.hover = sp.HoverColor
		next.tok = themeStamp.Get()
		return !cancel && armed == armedSig.Peek() && next == previous
	}, func() {
		if cancel {
			rollback()
		} else if armed != armedSig.Peek() {
			armedSig.Set(armed)
			handle.Repaint()
		}
		if next != previous {
			previous = next
			handle.Repaint()
		}
	})

	ui.OnCleanup(func() {
		unmounted = true
		rollback()
	})

	return armedSig
}
