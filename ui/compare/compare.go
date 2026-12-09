package compare

import (
	"math"
	"strconv"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var nextCompareControlID atomic.Uint64

type compareEdit struct {
	pending    bool
	writeValue bool
	nextPos    float64
	fireChange bool
	fireCommit bool
	preview    bool
	immediate  bool
	motion     motionKind
	flickVel   float32
	hasFlickV  bool
}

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
	initialized bool
	boundPtr    *float64
	localPos    float64
	hasLast     bool
	lastValue   float64

	controlKey string
	wasCut     bool

	pressActive       bool
	pressOnHandle     bool
	lastClickOnHandle bool
	suppressUntilUp   bool
	dragOrigin        float64
	dragAccum         float32
	dragMoved         bool
	grabOffset        float32
	uncommitted       bool

	// Primary pointer handler avoids flagClickable so focused Enter/Space pass
	// through to host controls and AT advertises slider range actions only.
	ptrDownSeen     bool
	ptrDownX        float32
	ptrX            float32
	ptrDownClicks   int
	ptrClickPending bool
	ptrClickX       float32
	ptrClickClicks  int
	inputFn         func(ui.InputEvent) bool

	immediate   bool
	motion      motionKind
	useFlickVel bool
	flickVel    float32
	lastShown   float32

	paintDisabled bool

	// Hit-test snapshot refreshed each build so hitTestFn allocates once.
	hitMode     Interaction
	hitEdge     EdgeBehavior
	hitShown    float32
	hitRTL      bool
	hitDisabled bool
	hitSettled  bool
	hitTestFn   func(x, y float32, r ui.Rect) bool

	// Mount-scoped shortcut closures reading the current build's keySnap.
	keySnap      compareKeySnap
	keyBound     bool
	keyStepped   bool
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
		localPos:   defaultPosition,
		controlKey: "cmp-ctrl-" + strconv.FormatUint(nextCompareControlID.Add(1), 16),
		lastShown:  float32(defaultPosition),
	}
}

func (st *compareState) ensureHitTest() func(x, y float32, r ui.Rect) bool {
	if st.hitTestFn == nil {
		st.hitTestFn = func(x, y float32, r ui.Rect) bool {
			if st.hitDisabled || r.W <= 0 || r.H <= 0 {
				return false
			}
			if st.hitMode == SurfaceDrag {
				return true
			}
			// HandleOnly mode: when docked at 0 or 1 with EdgeHide, pass all
			// pointer events through to the active full-screen viewport.
			if st.hitEdge == EdgeHide && st.hitSettled && atEdge(st.hitShown) {
				return false
			}
			localX := x - r.X
			divX := dividerXFor(st.hitShown, r.W, st.hitRTL)
			if st.hitEdge == EdgePeek && atEdge(st.hitShown) {
				localY := y - r.Y
				cy := r.H * 0.5
				if uimath.Abs32(localY-cy) > min(edgeHitHalfHDIP, r.H*0.5) {
					return false
				}
				if divX <= r.W*0.5 {
					return localX >= 0 && localX <= edgeHitWidthDIP
				}
				return localX >= r.W-edgeHitWidthDIP && localX <= r.W
			}
			return uimath.Abs32(localX-divX) <= handleHitHalfDIP
		}
	}
	return st.hitTestFn
}

func (st *compareState) ensureHandleInput() func(ui.InputEvent) bool {
	if st.inputFn == nil {
		st.inputFn = func(ev ui.InputEvent) bool {
			switch ev.Kind {
			case ui.InputPointerDown:
				if ev.Button != 0 {
					return false
				}
				st.ptrDownSeen = true
				st.ptrDownX = ev.X
				st.ptrX = ev.X
				st.ptrDownClicks = ev.Clicks
				return true
			case ui.InputPointerMove:
				if ev.Button != 0 || !st.ptrDownSeen {
					return false
				}
				st.ptrX = ev.X
				return true
			case ui.InputPointerUp:
				if ev.Button != 0 {
					return false
				}
				if ev.Canceled {
					st.ptrDownSeen = false
					st.ptrDownClicks = 0
					st.ptrClickPending = false
					st.ptrClickClicks = 0
				} else if st.ptrDownSeen {
					st.ptrX = ev.X
					st.ptrClickPending = true
					st.ptrClickX = ev.X
					st.ptrClickClicks = ev.Clicks
					st.ptrDownSeen = false
				}
				return false
			default:
				return false
			}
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
	if snap.posPtr == nil || st.boundPtr != snap.boundPtr {
		return
	}
	cur := clampPosition(*snap.posPtr)
	next := target
	if !absolute {
		next = stepPosition(cur, delta)
	}
	if sameFloat(next, cur) && sameFloat(*snap.posPtr, next) {
		return
	}
	*snap.posPtr = next
	st.lastValue = next
	st.hasLast = true
	st.uncommitted = false
	st.useFlickVel = false
	st.flickVel = 0
	st.immediate = snap.reduced
	st.keyStepped = true
	st.motion = motionKey
	if snap.onChange != nil {
		snap.onChange()
	}
	if snap.onCommit != nil {
		snap.onCommit()
	}
}

func (st *compareState) clearGesture() {
	st.pressActive = false
	st.pressOnHandle = false
	st.suppressUntilUp = false
	st.ptrDownSeen = false
	st.ptrDownClicks = 0
	st.ptrClickPending = false
	st.ptrClickClicks = 0
	st.dragAccum = 0
	st.dragMoved = false
	st.grabOffset = 0
	st.useFlickVel = false
	st.flickVel = 0
}

func (st *compareState) rotateControl() {
	st.controlKey = "cmp-ctrl-" + strconv.FormatUint(nextCompareControlID.Add(1), 16)
	st.clearGesture()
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
	radius := sanitizeRadius(o.Radius)
	root := ui.Box(c).FillWidth().MinWidth(0).MinHeight(0).Clip()
	if radius > 0 {
		root.Radius(radius)
	}

	st := ui.Local(root, "compare-slider", newCompareState)

	posPtr := position
	if position == nil {
		posPtr = &st.localPos
	}

	// Rebinding to a different caller pointer retires native pointer capture
	// and jumps directly to the new source without an artificial glide.
	rebound := !st.initialized || st.boundPtr != position
	if rebound {
		st.boundPtr = position
		st.hasLast = false
		st.lastClickOnHandle = false
		st.uncommitted = false
		st.motion = motionGlide
		st.rotateControl()
		st.immediate = true
	}

	// After the initial build pass, !InView() covers routes that started hidden
	// as well as routes hidden later, preventing invisible animation frames.
	visible := root.InView() && !c.WindowHidden()
	hidden := c.WindowHidden() || (st.initialized && !visible)
	ancestorDisabled := root.IsDisabled()
	if ancestorDisabled {
		st.paintDisabled = true
	}
	disabledNow := o.Disabled || ancestorDisabled || st.paintDisabled
	cut := hidden || disabledNow
	reduced := motion.Reduced(c, o.ReduceMotion) || c.Instant() || cut

	if cut && !st.wasCut {
		if st.uncommitted && sameFloat(*posPtr, st.lastValue) {
			*posPtr = st.dragOrigin
			st.lastValue = *posPtr
		}
		st.uncommitted = false
		st.rotateControl()
		st.motion = motionGlide
		st.immediate = true
	}
	st.wasCut = cut

	if st.keyStepped {
		st.keyStepped = false
		if c.ShortcutRepeated() {
			st.immediate = true
		}
	}

	// An external host write supersedes any active pointer drag and glides
	// smoothly to the new target (or jumps under ReduceMotion/cut).
	externalWrite := !rebound && st.hasLast && !sameFloat(*posPtr, st.lastValue)
	if externalWrite {
		if st.pressActive {
			st.rotateControl()
		}
		st.uncommitted = false
		st.motion = motionGlide
		st.useFlickVel = false
		st.flickVel = 0
		st.immediate = reduced
	}

	current := clampPosition(*posPtr)
	fine, coarse := resolveKeyStep(o.Step)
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

		railWasHidden := o.Interaction == HandleOnly && o.Edge == EdgeHide && !st.pressActive &&
			atEdge(float32(current)) && atEdge(st.lastShown) && root.Settled("compare-pos")

		if !cut && !railWasHidden {
			rail.HandleInput(st.ensureHandleInput())
			edit := resolvePointerInput(rail, st, posPtr, current, w, rtl, reduced, o)
			if edit.pending {
				// Defer host mutation and callbacks until after the full tree
				// finishes building so a late ancestor Disabled(true) vetoes them.
				rail.SetChanged().OnChange(func() {
					if st.boundPtr != position {
						return
					}
					if edit.writeValue {
						*posPtr = edit.nextPos
						st.lastValue = *posPtr
						st.hasLast = true
					}
					st.uncommitted = edit.preview
					st.immediate = edit.immediate
					st.motion = edit.motion
					st.flickVel = edit.flickVel
					st.useFlickVel = edit.hasFlickV
					if edit.fireChange && o.OnChange != nil {
						o.OnChange()
					}
					if edit.fireCommit && o.OnCommit != nil {
						o.OnCommit()
					}
				})
			}
			if !st.pressActive {
				bindCompareShortcuts(rail, st, position, posPtr, fine, coarse, rtl, reduced, o)
			} else {
				st.keySnap = compareKeySnap{}
			}
		} else {
			st.keySnap = compareKeySnap{}
		}

		// Advance visual divider position while keeping active spring physics stable.
		target := float32(current)
		var shown float32
		if !st.initialized || st.immediate || reduced || st.pressActive && st.dragMoved {
			shown = root.Jump("compare-pos", target)
			st.immediate = false
			st.useFlickVel = false
			st.flickVel = 0
			st.motion = motionGlide
		} else {
			anim := compareGlideSpring
			switch st.motion {
			case motionKey:
				anim = compareKeySpring
			case motionFlick:
				if st.useFlickVel {
					anim = flickSpring(st.flickVel)
					st.useFlickVel = false
					st.flickVel = 0
				}
			}
			shown = uimath.Clamp01Finite(root.AnimateTo("compare-pos", target, anim))
		}
		settled := root.Settled("compare-pos") || st.pressActive && st.dragMoved || reduced
		if settled && !st.pressActive {
			shown = target
			st.motion = motionGlide
		}
		st.lastShown = shown
		st.initialized = true

		railHidden := o.Interaction == HandleOnly && o.Edge == EdgeHide && !st.pressActive && settled && atEdge(shown)
		if railHidden {
			rail.IgnoreInput(true).AccessHidden(true)
		} else {
			rail.Focusable()
		}

		// Refresh hit-test snapshot for the next pointer event.
		st.hitMode = o.Interaction
		st.hitEdge = o.Edge
		st.hitShown = shown
		st.hitRTL = rtl
		st.hitDisabled = cut || disabledNow
		st.hitSettled = settled
		rail.HitTest(st.ensureHitTest())

		// Report logical value and effective step in percentage units to AT.
		logicalPct := current * 100
		rail.Range(0, 100, logicalPct).Step(fine * 100).Value(formatPercent(logicalPct))

		if !cut && !railHidden {
			if st.pressActive && st.dragMoved {
				rail.Cursor(ui.CursorGrabbing)
			} else {
				rail.Cursor(ui.CursorResizeEW)
			}
		}

		hovered := !cut && !railHidden && c.WindowActive() && rail.Hovered()
		pressed := !cut && !railHidden && c.WindowActive() && st.pressActive
		focused := !cut && !railHidden && c.WindowActive() && rail.FocusVisible()

		hoverTarget := float32(0)
		if hovered || pressed {
			hoverTarget = 1
		}
		pressTarget := float32(0)
		if pressed {
			pressTarget = 1
		}
		var hoverLevel, pressLevel float32
		if reduced || rebound {
			hoverLevel = rail.Jump("compare-hover", hoverTarget)
			pressLevel = rail.Jump("compare-press", pressTarget)
		} else {
			hoverLevel = rail.AnimateTo("compare-hover", hoverTarget, compareHoverAnim)
			pressLevel = rail.AnimateTo("compare-press", pressTarget, comparePressAnim)
		}

		tok := theme.TokensOf(c)
		highContrast := tok.HighContrast
		disabledPalette := resolveComparePalette(&tok, true)
		pal := resolveComparePalette(&tok, cut || disabledNow)
		watch := paintutil.BindDisabledWatch(c, root)
		rail.Draw(func(p *ui.Painter, r ui.Rect) {
			paintDisabled, _ := watch.Sample(c, &st.paintDisabled)
			if c.WindowHidden() || !paintutil.VisibleOverlap(r, p.Visible()) {
				return
			}
			drawPal := pal
			drawHover, drawPress, drawFocused := hoverLevel, pressLevel, focused
			if paintDisabled && !(cut || disabledNow) {
				drawPal = disabledPalette
				drawHover, drawPress, drawFocused = 0, 0, false
			}
			paintCompareDivider(p, r, drawPal, dividerPaintParams{
				shown:        shown,
				radius:       radius,
				rtl:          rtl,
				edge:         o.Edge,
				hoverLevel:   drawHover,
				pressLevel:   drawPress,
				focused:      drawFocused,
				highContrast: highContrast,
				chevronPath:  &st.chevronPath,
			})
		})

		ignoreContent := o.Interaction == SurfaceDrag
		renderDualViewport(c, shown, rtl, ignoreContent, before, after)
		renderCornerLabels(c, root, shown, radius, rtl, o.BeforeLabel, o.AfterLabel, &tok)
	})

	st.hasLast = true
	st.lastValue = *posPtr
	return root
}

func resolvePointerInput(
	rail ui.Element,
	st *compareState,
	posPtr *float64,
	current float64,
	width float32,
	rtl, reduced bool,
	o Options,
) compareEdit {
	if rail.PressCanceled() {
		var edit compareEdit
		if st.uncommitted || (st.pressActive && st.dragMoved) {
			if !sameFloat(*posPtr, st.dragOrigin) {
				edit = compareEdit{
					pending:    true,
					writeValue: true,
					nextPos:    st.dragOrigin,
					fireChange: true,
					immediate:  true,
					motion:     motionGlide,
				}
			} else {
				st.uncommitted = false
			}
		}
		st.clearGesture()
		return edit
	}

	dx, _, heldPrimary := rail.Dragged()
	vx, _, dragEnded := rail.DragEnded()

	if heldPrimary {
		if st.suppressUntilUp {
			return compareEdit{}
		}
		if !st.pressActive {
			st.pressActive = true
			st.dragOrigin = current
			st.dragAccum = 0
			st.dragMoved = false
			pressX := st.ptrDownX
			if !st.ptrDownSeen {
				pressX = st.ptrX - dx
			}
			divX := dividerXFor(st.lastShown, width, rtl)
			st.pressOnHandle = o.Interaction == HandleOnly || (width > 0 && uimath.Abs32(pressX-divX) <= handleHitHalfDIP+6)
			if st.pressOnHandle {
				st.grabOffset = pressX - divX
			} else {
				st.grabOffset = 0
			}
			doubleClickDown := st.ptrDownClicks >= 2
			st.ptrDownClicks = 0
			if doubleClickDown && (o.Interaction == HandleOnly || (st.pressOnHandle && st.lastClickOnHandle)) {
				st.lastClickOnHandle = st.pressOnHandle
				st.suppressUntilUp = true
				st.pressActive = false
				if !sameFloat(*posPtr, defaultPosition) {
					return compareEdit{
						pending:    true,
						writeValue: true,
						nextPos:    defaultPosition,
						fireChange: true,
						fireCommit: true,
						immediate:  reduced,
						motion:     motionGlide,
					}
				}
				return compareEdit{}
			}
		}
		if dx != 0 {
			st.dragAccum += uimath.Abs32(dx)
			if !st.dragMoved && st.dragAccum > dragThresholdDIP {
				st.dragMoved = true
			}
		}
		if st.dragMoved && width > 0 {
			targetX := st.ptrX
			if st.pressOnHandle {
				targetX = st.ptrX - st.grabOffset
			}
			next := posFromX(targetX, width, rtl)
			if !sameFloat(next, current) || !sameFloat(*posPtr, next) {
				return compareEdit{
					pending:    true,
					writeValue: true,
					nextPos:    next,
					fireChange: true,
					preview:    true,
					immediate:  true,
					motion:     motionGlide,
				}
			}
		}
		return compareEdit{}
	}

	// Only consume pending pointer release once the drag frame has ended.
	ptrClick := st.ptrClickPending
	ptrClickX := st.ptrClickX
	ptrClickClicks := st.ptrClickClicks
	st.ptrClickPending = false
	st.ptrClickClicks = 0

	if st.suppressUntilUp {
		st.suppressUntilUp = false
		st.ptrDownSeen = false
		st.ptrDownClicks = 0
		return compareEdit{}
	}

	if st.pressActive {
		wasMoved := st.dragMoved
		wasOnHandle := st.pressOnHandle
		origin := st.dragOrigin
		st.pressActive = false
		st.dragMoved = false
		st.grabOffset = 0
		st.ptrDownSeen = false
		st.ptrDownClicks = 0

		if wasMoved {
			if dragEnded && !o.DisableFlick && !reduced && width > 0 && uimath.Abs32(vx) >= flickMinSpeedDIP {
				vPos := vx / width
				if rtl {
					vPos = -vPos
				}
				target := 1.0
				if vPos < 0 {
					target = 0.0
				}
				dist := float32(math.Abs(target - current))
				vel := clampFlickVelocity(vPos, dist)
				changed := !sameFloat(*posPtr, target)
				committed := !sameFloat(target, origin)
				if changed || committed {
					return compareEdit{
						pending:    true,
						writeValue: changed,
						nextPos:    target,
						fireChange: changed,
						fireCommit: committed,
						immediate:  false,
						motion:     motionFlick,
						flickVel:   vel,
						hasFlickV:  dist > settledEpsilon,
					}
				}
				st.uncommitted = false
				return compareEdit{}
			}
			if !sameFloat(current, origin) {
				return compareEdit{
					pending:    true,
					fireCommit: true,
					motion:     motionGlide,
				}
			}
			st.uncommitted = false
			return compareEdit{}
		}

		if !ptrClick {
			return compareEdit{}
		}
		return resolvePointerClick(st, posPtr, current, width, ptrClickX, rtl, reduced, wasOnHandle, ptrClickClicks, o)
	}

	// Sub-frame real pointer click or double-click (press and release in one tick).
	if ptrClick {
		st.ptrDownClicks = 0
		divX := dividerXFor(st.lastShown, width, rtl)
		onHandle := o.Interaction == HandleOnly || (width > 0 && uimath.Abs32(ptrClickX-divX) <= handleHitHalfDIP+6)
		return resolvePointerClick(st, posPtr, current, width, ptrClickX, rtl, reduced, onHandle, ptrClickClicks, o)
	}

	return compareEdit{}
}

func resolvePointerClick(
	st *compareState,
	posPtr *float64,
	current float64,
	width, px float32,
	rtl, reduced, onHandle bool,
	clicks int,
	o Options,
) compareEdit {
	if clicks >= 2 && (o.Interaction == HandleOnly || (onHandle && st.lastClickOnHandle)) {
		st.lastClickOnHandle = onHandle
		if !sameFloat(*posPtr, defaultPosition) {
			return compareEdit{
				pending:    true,
				writeValue: true,
				nextPos:    defaultPosition,
				fireChange: true,
				fireCommit: true,
				immediate:  reduced,
				motion:     motionGlide,
			}
		}
		return compareEdit{}
	}
	st.lastClickOnHandle = onHandle
	if o.Interaction == SurfaceDrag && width > 0 {
		next := posFromX(px, width, rtl)
		if !sameFloat(next, current) || !sameFloat(*posPtr, next) {
			return compareEdit{
				pending:    true,
				writeValue: true,
				nextPos:    next,
				fireChange: true,
				fireCommit: true,
				immediate:  reduced,
				motion:     motionGlide,
			}
		}
	}
	return compareEdit{}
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
