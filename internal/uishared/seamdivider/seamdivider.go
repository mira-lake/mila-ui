// Package seamdivider provides a flush-seam interactive vertical splitter for
// workbench and inspector panes.
package seamdivider

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	width        *ui.Signal[float32]
	saved, shown float32
	start        ui.Point
	lastDelta    float32
	preview      float32
	changed      bool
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

// The rail moves with the preview. Map both points through the same current
// transform so moving the rail does not feed back into the drag distance.
func (d seamDrag) delta(rail ui.Element, at ui.Point) (float32, bool) {
	x0, _, ok := rail.WindowToLocal(d.start.X, d.start.Y)
	if !ok {
		return 0, false
	}
	x, _, ok := rail.WindowToLocal(at.X, at.Y)
	return x - x0, ok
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
	armedSig := ui.NewSignal(false).OwnedWrite()

	readSpec := opts.Read
	if readSpec == nil {
		readSpec = func() Spec { return Spec{} }
	}
	specMemo := ui.NewMemoFunc(readSpec, nil)

	var drag seamDrag
	var rtl, focusVis, seenInView, unmounted bool
	var handle ui.Element

	effectiveSign := func(sp Spec) float32 {
		sign := sp.Sign
		if !sp.Physical && rtl {
			sign = -sign
		}
		return sign
	}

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

		// Capture can outlive an ancestor becoming disabled, even before paint.
		sentinel := ui.Box().Style(s.Position(s.Absolute), s.Size(0, 0),
			s.Disabled(s.Skew(45, 45))).PassThrough(true).IgnoreInput(true).AccessHidden(true)
		available := func(sp Spec) bool {
			if unmounted || hidden.Peek() || !sp.Visible || sp.Width == nil {
				return false
			}
			_, _, ok := sentinel.WindowToLocal(0, 0)
			return ok
		}
		handle.OnFocus(func(focused bool) {
			if !focused {
				rollback()
			}
		})
		handle.OnPressOutside(rollback)

		handle.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 || unmounted {
				return false
			}
			sp := specMemo.Peek()
			if !available(sp) {
				rollback()
				return false
			}
			if drag.width != nil && sp.Width != drag.width {
				rollback()
			}
			if ev.Key == ui.KeyEscape && drag.width != nil {
				rollback()
				return true
			}
			var next float32
			switch ev.Key {
			case ui.KeyLeft, ui.KeyRight:
				var step float32
				handle.Children(func() { step = ui.Untrack(c.Theme).Space(2.5) })
				if ev.Key == ui.KeyLeft {
					step = -step
				}
				next = clampFloat32(sp.Shown+effectiveSign(sp)*step, sp.DragMin, sp.DragMax)
			case ui.KeyHome:
				next = sp.DragMin
			case ui.KeyEnd:
				next = sp.DragMax
			case ui.KeyEnter:
				endDrag()
				applyReset(sp)
				return true
			default:
				return false
			}
			endDrag()
			if commitResizeWidth(sp.Width, sp.Shown, next, sp.DragMin, sp.DragMax) && sp.OnCommit != nil {
				sp.OnCommit(sp.Width.Peek())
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
				sp := specMemo.Peek()
				if !available(sp) {
					return
				}
				if ev.Clicks == 2 {
					applyReset(sp)
					return
				}
				drag = seamDrag{width: sp.Width, saved: sp.Width.Peek(), shown: sp.Shown, start: ev.Window}
				handle.Repaint()
			case ui.PointerCancel:
				rollback()
			case ui.PointerMove, ui.PointerRelease:
				if drag.width == nil {
					return
				}
				sp := specMemo.Peek()
				if ev.Button != 0 || !available(sp) || sp.Width != drag.width || !drag.ownsWidth() {
					rollback()
					return
				}
				if ev.Kind == ui.PointerMove {
					dx, ok := drag.delta(rail, ev.Window)
					if !ok {
						rollback()
						return
					}
					if dx == drag.lastDelta {
						return
					}
					drag.lastDelta = dx
					raw := drag.shown + effectiveSign(sp)*dx
					next := clampFloat32(raw, sp.DragMin, sp.DragMax)
					if commitResizeWidth(sp.Width, sp.Shown, next, sp.DragMin, sp.DragMax) {
						drag.changed = true
						drag.preview = next
					}
					armed := sp.DragCollapse && sp.OnCollapse != nil &&
						collapseArmedForDrag(raw, drag.shown, sp.CollapseThreshold)
					if armed != armedSig.Peek() {
						armedSig.Set(armed)
						handle.Repaint()
					}
					return
				}
				if armedSig.Peek() && sp.DragCollapse && sp.OnCollapse != nil {
					rollback()
					sp.OnCollapse()
					return
				}
				d := drag
				endDrag()
				if d.changed {
					effectiveStart := d.saved
					if sanitizePositive(effectiveStart) == 0 {
						effectiveStart = d.shown
					}
					if d.preview == effectiveStart {
						d.width.Set(d.saved)
					} else if sp.OnCommit != nil {
						sp.OnCommit(d.preview)
					}
				}
			}
		})

		var cancelPending bool
		handle.Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			disabled := p.Disabled()
			if disabled && drag.width != nil && !cancelPending {
				cancelPending = true
				c.Post(func() {
					cancelPending = false
					if !unmounted && drag.width != nil && !available(specMemo.Peek()) {
						rollback()
					}
				})
			}

			sp := specMemo.Peek()
			if sp.HideVisual {
				return
			}
			tok := tokens.Peek()
			if native := p.Theme(); tok == nil || tok.Native == nil || native != nil && *native != *tok.Native {
				tok = theme.TokensPtrFor(native)
			}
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

	var (
		seeded      bool
		lastVis     bool
		lastHideVis bool
		lastWidth   *ui.Signal[float32]
		lastHover   s.Color
		lastTok     uint64
		lastHidden  bool
		lastInView  bool
		needRepaint bool
		watchVer    uint64
	)
	readers.WatchUint64(func() uint64 {
		sp := specMemo.Get()
		tokStamp := paintutil.TokenStamp(tokens.Get())
		hid := hidden.Get()
		iv := inView.Get()
		if !seeded {
			seeded = true
			lastVis = sp.Visible
			lastHideVis = sp.HideVisual
			lastWidth = sp.Width
			lastHover = sp.HoverColor
			lastTok = tokStamp
			lastHidden = hid
			lastInView = iv
			return 0
		}
		visChanged := sp.Visible != lastVis ||
			sp.HideVisual != lastHideVis ||
			sp.HoverColor != lastHover ||
			tokStamp != lastTok ||
			hid != lastHidden
		if visChanged || sp.Width != lastWidth || iv != lastInView {
			lastVis = sp.Visible
			lastHideVis = sp.HideVisual
			lastWidth = sp.Width
			lastHover = sp.HoverColor
			lastTok = tokStamp
			lastHidden = hid
			lastInView = iv
			if visChanged {
				needRepaint = true
			}
			watchVer++
		}
		return watchVer
	}, func(next, _ uint64) {
		if lastInView {
			seenInView = true
		}
		lostView := seenInView && !lastInView
		if drag.width != nil && (!lastVis || lastWidth != drag.width || lastHidden || lostView) {
			rollback()
		}
		if next > 0 && needRepaint && handle.Valid() {
			needRepaint = false
			handle.Repaint()
		}
	})

	ui.OnCleanup(func() {
		unmounted = true
		rollback()
	})

	return armedSig
}
