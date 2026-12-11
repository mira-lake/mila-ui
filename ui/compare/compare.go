package compare

import (
	"strconv"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/comparecore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var nextCompareControlID atomic.Uint64

type compareKeySnap struct {
	boundPtr *float64
	posPtr   *float64
	fine     float64
	coarse   float64
	reduced  bool
	onChange func()
	onCommit func()
}

type compareState struct {
	core          comparecore.State
	boundPtr      *float64
	controlKey    string
	paintDisabled bool

	// Mount-scoped input and hit-test closures delegating to core.
	inputFn   func(ui.InputEvent) bool
	hitTestFn func(x, y float32, r ui.Rect) bool

	// Mount-scoped shortcut closures reading the current build's keySnap.
	keySnap      compareKeySnap
	keyBound     bool
	keyFineInc   func()
	keyFineDec   func()
	keyCoarseInc func()
	keyCoarseDec func()
	keyStart     func()
	keyEnd       func()

	// Mount-scoped vector path buffer reused across handle paints.
	chevronPath ui.Path
}

func newCompareState() compareState {
	return compareState{
		core:       comparecore.NewState(),
		controlKey: "cmp-ctrl-" + strconv.FormatUint(nextCompareControlID.Add(1), 16),
	}
}

func (st *compareState) rotateControlKey() {
	st.controlKey = "cmp-ctrl-" + strconv.FormatUint(nextCompareControlID.Add(1), 16)
}

func (st *compareState) ensureHitTest() func(x, y float32, r ui.Rect) bool {
	if st.hitTestFn == nil {
		st.hitTestFn = func(x, y float32, r ui.Rect) bool {
			return st.core.HitTest(x, y, fromUIRect(r))
		}
	}
	return st.hitTestFn
}

func (st *compareState) ensureHandleInput() func(ui.InputEvent) bool {
	if st.inputFn == nil {
		st.inputFn = func(ev ui.InputEvent) bool {
			var kind comparecore.PointerEventKind
			switch ev.Kind {
			case ui.InputPointerDown:
				kind = comparecore.PointerDown
			case ui.InputPointerMove:
				kind = comparecore.PointerMove
			case ui.InputPointerUp:
				kind = comparecore.PointerUp
			default:
				return false
			}
			return st.core.HandlePointerEvent(comparecore.PointerEvent{
				Kind:     kind,
				Button:   ev.Button,
				X:        ev.X,
				Clicks:   ev.Clicks,
				Canceled: ev.Canceled,
			})
		}
	}
	return st.inputFn
}

func (st *compareState) ensureShortcuts() {
	if st.keyBound {
		return
	}
	st.keyBound = true
	st.keyFineInc = func() { st.applyKeyStep(st.keySnap.fine, false, 0) }
	st.keyFineDec = func() { st.applyKeyStep(-st.keySnap.fine, false, 0) }
	st.keyCoarseInc = func() { st.applyKeyStep(st.keySnap.coarse, false, 0) }
	st.keyCoarseDec = func() { st.applyKeyStep(-st.keySnap.coarse, false, 0) }
	st.keyStart = func() { st.applyKeyStep(0, true, 0) }
	st.keyEnd = func() { st.applyKeyStep(0, true, 1) }
}

func (st *compareState) applyKeyStep(delta float64, absolute bool, target float64) {
	snap := st.keySnap
	if snap.posPtr == nil || st.boundPtr != snap.boundPtr || st.core.Cut() || st.core.PressActive() {
		return
	}
	next, changed := st.core.ApplyKeyStep(*snap.posPtr, delta, absolute, target, snap.reduced)
	if !changed {
		return
	}
	*snap.posPtr = next
	if snap.onChange != nil {
		snap.onChange()
	}
	if snap.onCommit != nil {
		snap.onCommit()
	}
}

// Compare renders a horizontal before/after comparison container with two
// aligned full-size viewports clipped along a draggable divider.
//
// Callers retain position (*float64 in [0, 1], where 0 reveals only after and
// 1 reveals only before) and key the control before calling when siblings can
// change. Values outside [0, 1] clamp to the nearest edge and NaN renders as
// 0.5 without mutating *position until user interaction. A nil position falls
// back to local component state initialized at 0.5 and still fires OnChange and
// OnCommit on user edits. Modifying *position externally supersedes any active
// drag and glides smoothly to the new target; rebinding to a different pointer
// jumps immediately without gliding.
//
// Both before and after may be nil. Non-nil callbacks build every frame inside
// absolutely positioned full-size layers so their subtrees retain scroll and
// local state; callbacks must not start side effects while building. Because
// both layers are absolutely positioned, callers must size the returned root
// element explicitly with Height, Size, Fill, or Grow.
func Compare(c *ui.Context, position *float64, o Options, before, after func()) ui.Element {
	radius := comparecore.SanitizeRadius(o.Radius)
	root := ui.Box(c).FillWidth().MinWidth(0).MinHeight(0).Clip()
	if radius > 0 {
		root.Radius(radius)
	}

	st := ui.Local(root, "compare-slider", newCompareState)

	posPtr := position
	if position == nil {
		posPtr = &st.core.LocalPos
	}

	boundChanged := st.boundPtr != position
	if boundChanged {
		st.boundPtr = position
	}

	ancestorDisabled := root.IsDisabled()
	if ancestorDisabled {
		st.paintDisabled = true
	}
	disabledNow := o.Disabled || ancestorDisabled || st.paintDisabled

	frame := st.core.BeginFrame(comparecore.FrameInput{
		RawPos:           *posPtr,
		BoundChanged:     boundChanged,
		WindowHidden:     c.WindowHidden(),
		InView:           root.InView(),
		Disabled:         disabledNow,
		Reduced:          motion.Reduced(c, o.ReduceMotion) || c.Instant(),
		ShortcutRepeated: c.ShortcutRepeated(),
		Step:             o.Step,
	})
	if frame.RotateControl {
		st.rotateControlKey()
	}
	if frame.RestorePos {
		*posPtr = frame.RestoredPos
	}

	mode := toCoreInteraction(o.Interaction)
	edge := toCoreEdge(o.Edge)
	rtl := c.Direction() == ui.RightToLeft
	w := root.LayoutBounds().W

	label := o.Label
	if label == "" {
		label = i18n.Text(c, "compareLabel", nil)
	}

	root.Children(func() {
		c.Key(st.controlKey)
		rail := ui.Box(c).
			Absolute().Top(0).Left(0).Right(0).Bottom(0).
			ZIndex(2).
			FocusRing(false).
			Disabled(o.Disabled).
			DimDisabled(false).
			Role(ui.RoleSlider).
			Orientation(ui.Horizontal).
			Label(label)

		railWasHidden := st.core.RailHiddenBeforeInput(mode, edge, frame.Current, root.Settled("compare-pos"))

		if !frame.Cut && !railWasHidden {
			rail.HandleInput(st.ensureHandleInput())
			dx, _, heldPrimary := rail.Dragged()
			vx, _, dragEnded := rail.DragEnded()
			edit := st.core.ResolvePointer(comparecore.PointerStepInput{
				RawPos:         *posPtr,
				Current:        frame.Current,
				Width:          w,
				RTL:            rtl,
				Reduced:        frame.Reduced,
				Interaction:    mode,
				DisableFlick:   o.DisableFlick,
				SpringDuration: theme.DurationSpring,
				PressCanceled:  rail.PressCanceled(),
				DragDX:         dx,
				HeldPrimary:    heldPrimary,
				DragVX:         vx,
				DragEnded:      dragEnded,
			})
			if edit.Pending {
				// Defer host mutation and callbacks until after the full tree
				// finishes building so a late ancestor Disabled(true) vetoes them.
				rail.SetChanged().OnChange(func() {
					if st.boundPtr != position || st.core.Cut() {
						return
					}
					if edit.WriteValue {
						*posPtr = edit.NextPos
					}
					st.core.ApplyEdit(edit)
					if edit.FireChange && o.OnChange != nil {
						o.OnChange()
					}
					if edit.FireCommit && o.OnCommit != nil {
						o.OnCommit()
					}
				})
			}
			if !st.core.PressActive() {
				bindCompareShortcuts(rail, st, position, posPtr, frame.FineStep, frame.CoarseStep, rtl, frame.Reduced, o)
			} else {
				st.keySnap = compareKeySnap{}
			}
		} else {
			st.keySnap = compareKeySnap{}
		}

		// Advance visual divider position while keeping active spring physics stable.
		motionPlan := st.core.PlanMotion(frame.Current, frame.Reduced)
		var rawShown float32
		if motionPlan.Jump {
			rawShown = root.Jump("compare-pos", motionPlan.Target)
		} else {
			anim := compareGlideSpring
			switch motionPlan.Kind {
			case comparecore.MotionGlide:
				anim = compareGlideSpring
			case comparecore.MotionKey:
				anim = compareKeySpring
			case comparecore.MotionFlick:
				if motionPlan.UseFlickVel {
					anim = flickSpring(motionPlan.FlickVel)
				}
			}
			rawShown = root.AnimateTo("compare-pos", motionPlan.Target, anim)
		}
		visual := st.core.FinishVisual(comparecore.VisualFinishInput{
			Target:     motionPlan.Target,
			RawShown:   rawShown,
			PosSettled: root.Settled("compare-pos"),
			Reduced:    frame.Reduced,
			Mode:       mode,
			Edge:       edge,
			RTL:        rtl,
			Disabled:   frame.Cut || disabledNow,
		})
		shown := visual.Shown
		railHidden := visual.RailHidden

		if railHidden {
			rail.IgnoreInput(true).AccessHidden(true)
		} else {
			rail.Focusable()
		}
		rail.HitTest(st.ensureHitTest())

		// Report logical value and effective step in percentage units to AT.
		logicalPct := frame.Current * 100
		rail.Range(0, 100, logicalPct).Step(frame.FineStep * 100).Value(comparecore.FormatPercent(logicalPct))

		if !frame.Cut && !railHidden {
			if st.core.Dragging() {
				rail.Cursor(ui.CursorGrabbing)
			} else {
				rail.Cursor(ui.CursorResizeEW)
			}
		}

		hovered := !frame.Cut && !railHidden && c.WindowActive() && rail.Hovered()
		pressed := !frame.Cut && !railHidden && c.WindowActive() && st.core.PressActive()
		focused := !frame.Cut && !railHidden && c.WindowActive() && rail.FocusVisible()

		hoverTarget := float32(0)
		if hovered || pressed {
			hoverTarget = 1
		}
		pressTarget := float32(0)
		if pressed {
			pressTarget = 1
		}
		var hoverLevel, pressLevel float32
		if frame.Reduced || frame.Rebound {
			hoverLevel = rail.Jump("compare-hover", hoverTarget)
			pressLevel = rail.Jump("compare-press", pressTarget)
		} else {
			hoverLevel = rail.AnimateTo("compare-hover", hoverTarget, compareHoverAnim)
			pressLevel = rail.AnimateTo("compare-press", pressTarget, comparePressAnim)
		}

		tok := theme.TokensOf(c)
		highContrast := tok.HighContrast
		disabledPalette := resolveComparePalette(&tok, true)
		pal := resolveComparePalette(&tok, frame.Cut || disabledNow)
		watch := paintutil.BindDisabledWatch(c, root)
		rail.Draw(func(p *ui.Painter, r ui.Rect) {
			paintDisabled, _ := watch.Sample(c, &st.paintDisabled)
			if c.WindowHidden() || !paintutil.VisibleOverlap(r, p.Visible()) {
				return
			}
			drawPal := pal
			drawHover, drawPress, drawFocused := hoverLevel, pressLevel, focused
			if paintDisabled && !(frame.Cut || disabledNow) {
				drawPal = disabledPalette
				drawHover, drawPress, drawFocused = 0, 0, false
			}
			paintCompareDivider(p, r, drawPal, dividerPaintParams{
				shown:        shown,
				radius:       radius,
				rtl:          rtl,
				edge:         edge,
				hoverLevel:   drawHover,
				pressLevel:   drawPress,
				focused:      drawFocused,
				highContrast: highContrast,
				chevronPath:  &st.chevronPath,
			})
		})

		ignoreContent := mode == comparecore.SurfaceDrag
		renderDualViewport(c, shown, rtl, ignoreContent, before, after)
		renderCornerLabels(c, root, shown, radius, rtl, o.BeforeLabel, o.AfterLabel, &tok)
	})

	st.core.RecordLastValue(*posPtr)
	return root
}

func bindCompareShortcuts(
	rail ui.Element,
	st *compareState,
	position *float64,
	posPtr *float64,
	fine, coarse float64,
	rtl, reduced bool,
	o Options,
) {
	st.ensureShortcuts()
	st.keySnap = compareKeySnap{
		boundPtr: position,
		posPtr:   posPtr,
		fine:     fine,
		coarse:   coarse,
		reduced:  reduced,
		onChange: o.OnChange,
		onCommit: o.OnCommit,
	}
	incKey, decKey := ui.KeyRight, ui.KeyLeft
	if rtl {
		incKey, decKey = ui.KeyLeft, ui.KeyRight
	}
	rail.OnShortcut(0, incKey, st.keyFineInc)
	rail.OnShortcut(0, ui.KeyUp, st.keyFineInc)
	rail.OnShortcut(0, decKey, st.keyFineDec)
	rail.OnShortcut(0, ui.KeyDown, st.keyFineDec)
	rail.OnShortcut(ui.Shift, incKey, st.keyCoarseInc)
	rail.OnShortcut(ui.Shift, ui.KeyUp, st.keyCoarseInc)
	rail.OnShortcut(0, ui.KeyPageUp, st.keyCoarseInc)
	rail.OnShortcut(ui.Shift, decKey, st.keyCoarseDec)
	rail.OnShortcut(ui.Shift, ui.KeyDown, st.keyCoarseDec)
	rail.OnShortcut(0, ui.KeyPageDown, st.keyCoarseDec)
	rail.OnShortcut(0, ui.KeyHome, st.keyStart)
	rail.OnShortcut(0, ui.KeyEnd, st.keyEnd)
}
