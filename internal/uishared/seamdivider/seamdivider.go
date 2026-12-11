// Package seamdivider provides a flush-seam interactive vertical splitter for
// workbench and inspector panes.
package seamdivider

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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

type seamState struct {
	activeWidth  *ui.Signal[float32]
	dragging     bool
	dragChanged  bool
	dragCanceled bool
	armed        bool
	startSaved   float32
	startShown   float32
	startWinX    float32
	lastWinX     float32
	raw          float32
	seenInView   bool
	disabled     bool
	unmounted    bool
}

type seamWatchSnapshot struct {
	visible    bool
	hideVisual bool
	width      *ui.Signal[float32]
	hoverColor s.Color
	tok        *theme.Tokens
	hidden     bool
	inView     bool
}

func sanitizePositive(v float32) float32 {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v <= 0 {
		return 0
	}
	return v
}

func clampFloat32(v, lo, hi float32) float32 {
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

func commitResizeWidth(width *ui.Signal[float32], shown, next, dragMin, dragMax float32) bool {
	if next != shown {
		width.Set(next)
		return true
	}
	cur := width.Peek()
	// Do not overwrite an out-of-range saved preference when the pane is
	// clamped and the input produced zero visible width change.
	if cur >= dragMin && cur <= dragMax && next != cur {
		width.Set(next)
		return true
	}
	return false
}

func resetTargetWidth(reset, minBound, staticMax float32) float32 {
	r := max(minBound, reset)
	if staticMax > 0 {
		r = min(r, staticMax)
	}
	return r
}

func collapseArmedForDrag(raw, startShown, collapseThreshold float32) bool {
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
	if tok.Mode == theme.AppearanceLight {
		return tok.Border.Subtle
	}
	return tok.Border.Hairline
}

// HoverColor returns the unified splitter hover and drag highlight color:
// primary accent in Light & Dark, bright hairline in Pure Black OLED.
func HoverColor(tok theme.Tokens) s.Color {
	if tok.Traits.StrokeElevation {
		return tok.Border.Strong
	}
	return tok.Action.Primary
}

// DividerKey builds a stable, unique string element key for a splitter handle.
func DividerKey(railKey string, generation uint64) string {
	if railKey == "" {
		railKey = "split"
	}
	if generation == 0 {
		return railKey + "-divider"
	}
	return fmt.Sprintf("%s-divider-%d", railKey, generation)
}

// Render mounts a flush-seam interactive splitter centered on Spec.SeamX and
// returns a reactive reader reporting whether drag-collapse is currently armed.
// It preserves pixel-flush pane backgrounds, [DragMin, DragMax] clamping with
// overshoot deadband, Escape/CancelPress/interrupt rollback, double-click
// reset, and keyboard adjustment.
func Render(opts Options) ui.Reader[bool] {
	c := ui.Current()
	tokens := theme.TokensOf()
	hidden := c.WindowHidden()
	armedSig := ui.NewSignal(false)

	readSpec := opts.Read
	if readSpec == nil {
		readSpec = func() Spec { return Spec{} }
	}
	specMemo := ui.NewMemoFunc(readSpec, nil)

	st := &seamState{}
	var rtl bool
	var handle ui.Element
	var focusVis bool

	effectiveSign := func(sp Spec) float32 {
		sign := sp.Sign
		if !sp.Physical && rtl {
			sign = -sign
		}
		return sign
	}

	rollback := func() {
		wasDragging := st.dragging
		prevWidth := st.activeWidth
		startSaved := st.startSaved
		st.dragging = false
		st.dragChanged = false
		st.armed = false
		st.activeWidth = nil
		armedSig.Set(false)
		if wasDragging && prevWidth != nil {
			prevWidth.Set(startSaved)
		}
		if handle.Valid() {
			handle.Repaint()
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
			if sp.DefaultWidth > 0 {
				effectiveCurrent = resetTargetWidth(sp.DefaultWidth, sp.MinBound, sp.StaticMax)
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

	rail := ui.Box()
	if opts.Key != "" {
		rail.Key(opts.Key)
	}
	if opts.Ref != nil {
		rail.Ref(opts.Ref)
	}
	rail.Style(
		s.Position(s.Absolute),
		s.Bottom(0),
		s.Width(seamHitWidth),
		s.ZIndex(3),
		s.Dynamic(func() s.Attr {
			sp := specMemo.Get()
			seamOffset := sp.SeamX - (seamHitWidth-1)/2
			if sp.Physical {
				return s.Of(s.Top(sp.TopInset), s.Left(seamOffset))
			}
			return s.Of(s.Top(sp.TopInset), s.InsetStart(seamOffset))
		}),
	).Hidden(func() bool {
		sp := specMemo.Get()
		return !sp.Visible || sp.Width == nil || hidden.Get()
	})

	inView := rail.InView(ui.InViewOptions{})

	rail.Children(func() {
		handle = ui.Box().
			Key(DividerKey(opts.Key, 0)).
			Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Cursor(s.CursorResizeEW),
				s.Opacity(func() float32 {
					if specMemo.Get().HideVisual {
						return 0
					}
					return 1
				}),
			).
			Focusable().
			Role(ui.RoleSplitter).
			Label(func() string {
				if l := specMemo.Get().Label; l != "" {
					return l
				}
				return "Divider"
			}).
			FocusRing(false)

		handle.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 || st.disabled || st.unmounted || hidden.Peek() {
				return false
			}
			sp := specMemo.Peek()
			if !sp.Visible || sp.Width == nil {
				return false
			}
			if ev.Key == ui.KeyEscape && st.dragging {
				rollback()
				st.dragCanceled = true
				return true
			}
			sign := effectiveSign(sp)
			keyStep := c.Theme().Space(2.5)
			switch ev.Key {
			case ui.KeyLeft:
				next := clampFloat32(sp.Shown-sign*keyStep, sp.DragMin, sp.DragMax)
				if commitResizeWidth(sp.Width, sp.Shown, next, sp.DragMin, sp.DragMax) && sp.OnCommit != nil {
					sp.OnCommit(sp.Width.Peek())
				}
				return true
			case ui.KeyRight:
				next := clampFloat32(sp.Shown+sign*keyStep, sp.DragMin, sp.DragMax)
				if commitResizeWidth(sp.Width, sp.Shown, next, sp.DragMin, sp.DragMax) && sp.OnCommit != nil {
					sp.OnCommit(sp.Width.Peek())
				}
				return true
			case ui.KeyHome:
				if commitResizeWidth(sp.Width, sp.Shown, sp.DragMin, sp.DragMin, sp.DragMax) && sp.OnCommit != nil {
					sp.OnCommit(sp.Width.Peek())
				}
				return true
			case ui.KeyEnd:
				if commitResizeWidth(sp.Width, sp.Shown, sp.DragMax, sp.DragMin, sp.DragMax) && sp.OnCommit != nil {
					sp.OnCommit(sp.Width.Peek())
				}
				return true
			case ui.KeyEnter:
				applyReset(sp)
				return true
			}
			return false
		})

		handle.OnPointer(func(ev ui.PointerEvent) {
			if st.unmounted {
				return
			}
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 || st.disabled || hidden.Peek() {
					return
				}
				sp := specMemo.Peek()
				if !sp.Visible || sp.Width == nil {
					return
				}
				if ev.Clicks == 2 {
					rollback()
					st.dragCanceled = false
					applyReset(sp)
					return
				}
				st.dragCanceled = false
				st.dragging = true
				st.dragChanged = false
				st.armed = false
				st.activeWidth = sp.Width
				st.startSaved = sp.Width.Peek()
				st.startShown = sp.Shown
				st.startWinX = ev.Window.X
				st.lastWinX = ev.Window.X
				st.raw = sp.Shown
				armedSig.Set(false)
				handle.Repaint()
			case ui.PointerMove:
				if !st.dragging || st.dragCanceled || st.disabled || hidden.Peek() {
					return
				}
				sp := specMemo.Peek()
				if !sp.Visible || sp.Width == nil || sp.Width != st.activeWidth {
					rollback()
					st.dragCanceled = true
					return
				}
				if ev.Window.X != st.lastWinX {
					st.lastWinX = ev.Window.X
					sign := effectiveSign(sp)
					st.raw = st.startShown + sign*(ev.Window.X-st.startWinX)
					next := clampFloat32(st.raw, sp.DragMin, sp.DragMax)
					if commitResizeWidth(sp.Width, sp.Shown, next, sp.DragMin, sp.DragMax) {
						st.dragChanged = true
					}
					nextArmed := sp.DragCollapse && sp.OnCollapse != nil &&
						collapseArmedForDrag(st.raw, st.startShown, sp.CollapseThreshold)
					if st.armed != nextArmed {
						st.armed = nextArmed
						armedSig.Set(nextArmed)
						handle.Repaint()
					}
				}
			case ui.PointerRelease:
				if st.dragCanceled {
					st.dragCanceled = false
					return
				}
				if !st.dragging {
					return
				}
				sp := specMemo.Peek()
				if st.disabled || hidden.Peek() || !sp.Visible || sp.Width == nil || sp.Width != st.activeWidth {
					rollback()
					return
				}
				wasDragging := st.dragging
				dragChanged := st.dragChanged
				shouldCollapse := st.armed && sp.DragCollapse && sp.OnCollapse != nil
				restore := st.startSaved
				startShown := st.startShown
				widthSig := st.activeWidth
				st.dragging = false
				st.dragChanged = false
				st.armed = false
				st.activeWidth = nil
				armedSig.Set(false)
				handle.Repaint()
				if shouldCollapse {
					widthSig.Set(restore)
					sp.OnCollapse()
				} else if wasDragging && dragChanged {
					effectiveStart := restore
					if sanitizePositive(effectiveStart) == 0 {
						effectiveStart = startShown
					}
					if widthSig.Peek() == effectiveStart {
						widthSig.Set(restore)
					} else if sp.OnCommit != nil {
						sp.OnCommit(widthSig.Peek())
					}
				}
			case ui.PointerCancel:
				rollback()
				st.dragCanceled = false
			}
		})

		handle.Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			disabled := p.Disabled()
			if disabled {
				st.disabled = true
				if st.dragging {
					prevWidth := st.activeWidth
					startSaved := st.startSaved
					st.dragging = false
					st.dragChanged = false
					st.armed = false
					st.dragCanceled = true
					st.activeWidth = nil
					c.Post(func() {
						armedSig.Set(false)
						if prevWidth != nil {
							prevWidth.Set(startSaved)
						}
					})
				}
			} else {
				st.disabled = false
			}

			sp := specMemo.Peek()
			if sp.HideVisual {
				return
			}
			tok := tokens.Peek()
			if tok == nil {
				tok = theme.Resolve(theme.AppearanceLight, false)
			}
			cx := r.X + (r.W-1)/2
			hairlineCol := SeamColor(*tok)
			if disabled {
				p.Fill(ui.Rect{X: cx, Y: r.Y, W: 1, H: r.H}, hairlineCol, 0)
				return
			}

			accentCol := sp.HoverColor
			if accentCol.A == 0 {
				accentCol = HoverColor(*tok)
			}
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
	})

	// Subscribe to window and subtree direction changes while querying the
	// handle's effective subtree direction so explicit Direction overrides stay honored.
	ui.Watch(func() ui.Direction {
		dir := c.Direction()
		if handle.Valid() {
			handle.Children(func() {
				dir = ui.Untrack(c.Direction)
			})
		}
		return dir
	}, func(next, _ ui.Direction) {
		rtl = next == ui.RightToLeft
	})

	var watchInit bool
	ui.Watch(func() seamWatchSnapshot {
		sp := specMemo.Get()
		return seamWatchSnapshot{
			visible:    sp.Visible,
			hideVisual: sp.HideVisual,
			width:      sp.Width,
			hoverColor: sp.HoverColor,
			tok:        tokens.Get(),
			hidden:     hidden.Get(),
			inView:     inView.Get(),
		}
	}, func(next, _ seamWatchSnapshot) {
		if next.inView {
			st.seenInView = true
		}
		lostView := st.seenInView && !next.inView
		if st.dragging && (!next.visible || next.width == nil || next.width != st.activeWidth || next.hidden || lostView) {
			rollback()
			st.dragCanceled = true
		}
		if watchInit && handle.Valid() {
			handle.Repaint()
		}
		watchInit = true
	})

	ui.OnCleanup(func() {
		st.unmounted = true
		rollback()
	})

	return armedSig
}
