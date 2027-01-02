package imageviewer

import (
	"math"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/imagecore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures a single-image Viewer mount. All callbacks build
// synchronously during the active frame and must not retain Elements. A host
// action that targets one opening should capture State.Request when built and
// compare it with the current request in its activation callback.
type Options struct {
	// Label overrides the modal viewer dialog's accessible name.
	Label prop.Text
	// Actions optionally builds caller action buttons inside the viewer toolbar during the active frame.
	Actions func()
	// HideCaption suppresses the bottom caption and metadata bar when true.
	HideCaption bool
}

// ThumbnailOptions configures a clickable single-image Thumbnail trigger.
type ThumbnailOptions struct {
	// Width sets the thumbnail box width in DIPs.
	Width float32
	// Height sets the thumbnail box height in DIPs.
	Height float32
	// Radius sets the thumbnail corner radius in DIPs; non-positive or non-finite values default to the theme's panel radius.
	Radius float32
	// Fit controls how the thumbnail image scales within its bounds.
	Fit ui.Fit
	// Label overrides the accessible button name for the thumbnail trigger.
	Label prop.Text
	// OnOpen is invoked with the newly opened Request after activating the thumbnail.
	OnOpen func(Request)
}

type toolbarAvail uint8

const (
	availCanZoomOut toolbarAvail = 1 << iota
	availCanZoomIn
	availFitSelected
	availActualSelected
	availHasImage
)

func (a toolbarAvail) canZoomOut() bool     { return a&availCanZoomOut != 0 }
func (a toolbarAvail) canZoomIn() bool      { return a&availCanZoomIn != 0 }
func (a toolbarAvail) fitSelected() bool    { return a&availFitSelected != 0 }
func (a toolbarAvail) actualSelected() bool { return a&availActualSelected != 0 }
func (a toolbarAvail) hasImage() bool       { return a&availHasImage != 0 }

func packToolbarAvail(hasImg bool, a imagecore.ToolbarAvailability) toolbarAvail {
	var bits toolbarAvail
	if a.CanZoomOut {
		bits |= availCanZoomOut
	}
	if a.CanZoomIn {
		bits |= availCanZoomIn
	}
	if a.FitSelected {
		bits |= availFitSelected
	}
	if a.ActualSelected {
		bits |= availActualSelected
	}
	if hasImg {
		bits |= availHasImage
	}
	return bits
}

type viewerEscapeGuardKey uint64

type viewerController struct {
	ctxWeak  weak.Pointer[ui.Context]
	state    *State
	stateRev *ui.Signal[uint64]
	opts     Options

	owner        ui.Element
	ownerDis     ui.Element
	availability *overlay.AvailabilityGate
	tokens       ui.Reader[*theme.Tokens]
	winSize      ui.Reader[ui.Size]
	dirSig       ui.Reader[ui.Direction]

	paintSessionSig     *ui.Signal[uint64]
	flightGenSig        *ui.Signal[uint64]
	modalOpenSig        *ui.Signal[bool]
	geomRev             *ui.Signal[uint64]
	itemRev             *ui.Signal[uint64]
	toolbarAvailSig     *ui.Signal[toolbarAvail]
	toolbarScaleRev     *ui.Signal[uint64]
	canPanSig           *ui.Signal[bool]
	toolbarClearanceSig *ui.Signal[float32]
	effectiveReducedSig *ui.Signal[bool]
	exitDoneSig         *ui.Signal[uint64]

	layout            imagecore.StageLayout
	item              Item
	focus             *focusReturn
	lastToolbarScale  float32
	lastToolbarHasImg bool

	activeFlight  *flightHandle
	exitCancel    func()
	exitGen       uint64
	exitDur       time.Duration
	exitDeadline  time.Time
	scrimVisible  bool
	alive         bool
	wantModalOpen bool

	modalPanel         ui.Element
	openerEl           ui.Element
	escapeHoldTarget   ui.Element
	escapeHoldGen      *ui.Signal[uint64]
	inlineActionsSlot  handlepool.Slot
	stackedActionsSlot handlepool.Slot
	cancelStageDrag    func()
}

func (vc *viewerController) ctx() *ui.Context {
	return vc.ctxWeak.Value()
}

func (vc *viewerController) currentGeomLayout() imagecore.StageLayout {
	_ = vc.geomRev.Get()
	return vc.layout
}

func (vc *viewerController) peekLayout() imagecore.StageLayout {
	return vc.layout
}

func (vc *viewerController) currentItem() Item {
	_ = vc.itemRev.Get()
	return vc.item
}

func (vc *viewerController) peekItem() Item {
	return vc.item
}

func (vc *viewerController) cancelExitTimer() {
	if vc.exitCancel != nil {
		vc.exitCancel()
		vc.exitCancel = nil
	}
}

func (vc *viewerController) clearExitState() {
	vc.cancelExitTimer()
	vc.exitGen = 0
	vc.exitDur = 0
	vc.exitDeadline = time.Time{}
}

func (vc *viewerController) scheduleExitTimer(dur time.Duration) {
	vc.cancelExitTimer()
	if dur <= 0 {
		vc.exitDoneSig.Set(vc.exitDoneSig.Peek() + 1)
		return
	}
	c := vc.ctx()
	if c == nil {
		vc.exitDoneSig.Set(vc.exitDoneSig.Peek() + 1)
		return
	}
	vc.exitCancel = c.After(dur, func() {
		vc.exitCancel = nil
		if vc.alive {
			vc.exitDoneSig.Set(vc.exitDoneSig.Peek() + 1)
		}
	})
}

func (vc *viewerController) armExitTimer(gen uint64, dur time.Duration) {
	c := vc.ctx()
	if c == nil {
		return
	}
	now := c.Now()
	if vc.exitGen != gen || vc.exitDeadline.IsZero() {
		vc.exitGen = gen
		vc.exitDur = dur
		vc.exitDeadline = now.Add(dur)
	}
	if vc.exitCancel == nil {
		vc.scheduleExitTimer(vc.exitDeadline.Sub(now))
	}
}

// ownerAvailableNow synchronously verifies that owner is still live, enabled,
// and in a visible window without moving focus.
func (vc *viewerController) ownerAvailableNow() bool {
	a := vc.availability.Peek()
	return vc.alive && vc.owner.Valid() && !a.Disabled && !a.Hidden && !paintutil.DisabledNow(vc.owner, vc.ownerDis)
}

func (vc *viewerController) clearEscapeHold() {
	vc.escapeHoldTarget = ui.Element{}
	if vc.escapeHoldGen != nil && vc.escapeHoldGen.Peek() != 0 {
		vc.escapeHoldGen.Set(0)
	}
}

func (vc *viewerController) setModalOpen(open bool) {
	vc.wantModalOpen = open
	if vc.modalOpenSig.Peek() != open {
		vc.modalOpenSig.Set(open)
	}
}

func hasWindowFocus(c *ui.Context) bool {
	if c == nil {
		return false
	}
	return c.FocusInOverlay() || ui.Untrack(c.Root().FocusWithin)
}

func (vc *viewerController) restoreFocusIfModalFocused() {
	if vc.modalOpenSig.Peek() && vc.modalPanel.Valid() && ui.Untrack(vc.modalPanel.FocusWithin) {
		vc.focus.restoreLive()
	}
}

func (vc *viewerController) clearDisplaySnapshot() {
	vc.focus = nil
	vc.openerEl = ui.Element{}
	if vc.item != (Item{}) {
		vc.item = Item{}
		vc.itemRev.Set(vc.itemRev.Peek() + 1)
	}
	if vc.layout != (imagecore.StageLayout{}) {
		vc.layout = imagecore.StageLayout{}
		vc.geomRev.Set(vc.geomRev.Peek() + 1)
	}
	vc.toolbarAvailSig.Set(0)
	if vc.lastToolbarScale != 0 || vc.lastToolbarHasImg {
		vc.lastToolbarScale = 0
		vc.lastToolbarHasImg = false
		vc.toolbarScaleRev.Set(vc.toolbarScaleRev.Peek() + 1)
	}
	vc.canPanSig.Set(false)
	vc.toolbarClearanceSig.Set(0)
}

func (vc *viewerController) resolveExitDuration() time.Duration {
	if vc.exitDur > 0 && vc.exitGen == vc.flightGenSig.Peek() {
		return vc.exitDur
	}
	if !vc.state.IsOpen() && vc.activeFlight != nil && vc.activeFlight.alive {
		return vc.activeFlight.plannedExitDuration()
	}
	return flightExitDuration
}

func (vc *viewerController) displayScale() float32 {
	if c := vc.ctx(); c != nil {
		if sc := c.Scale().Peek(); sc > 0 {
			return sc
		}
	}
	return 1
}

func (vc *viewerController) currentImageRect() imagecore.Rect {
	dpiScale := vc.displayScale()
	if vc.activeFlight != nil && vc.activeFlight.alive {
		return vc.activeFlight.currentImageRect(dpiScale)
	}
	layout := vc.peekLayout()
	if !layout.HasImage {
		return imagecore.Rect{}
	}
	px, py := vc.state.core.Pan()
	return layout.PaintedImageRect(layout.TargetW, layout.TargetH, px, py, dpiScale)
}

func (vc *viewerController) toInnerPoint(px, py float32) (float32, float32) {
	if vc.activeFlight != nil && vc.activeFlight.alive {
		return vc.activeFlight.toInnerPoint(px, py)
	}
	return px, py
}

func (vc *viewerController) markSVGZoomGesture() {
	if vc.activeFlight != nil && vc.activeFlight.alive {
		vc.activeFlight.markSVGZoomGesture()
	}
}

func (vc *viewerController) adoptVisibleViewport(iw, ih float32, layout imagecore.StageLayout) bool {
	vc.state.reconcileLiveImageSize()
	fh := vc.activeFlight
	if fh == nil || !fh.isViewportAnimating() || fh.item.Image != vc.state.item.Image || !imagecore.ValidImageSize(iw, ih) {
		return false
	}
	shownW, _, panX, panY := fh.freezeViewport()
	if !(shownW > 0) {
		return false
	}
	return vc.state.core.AdoptVisibleViewport(shownW/iw, panX, panY, iw, ih, layout)
}

func stageGeomEqual(a, b imagecore.StageLayout) bool {
	return a.WindowW == b.WindowW &&
		a.WindowH == b.WindowH &&
		a.HasImage == b.HasImage &&
		a.HasFooter == b.HasFooter &&
		a.EmptyMaxW == b.EmptyMaxW &&
		a.FooterMaxW == b.FooterMaxW &&
		a.FooterPadY == b.FooterPadY
}

func (vc *viewerController) sync(env viewerEnvSnap) {
	if !vc.alive {
		return
	}
	c := vc.ctx()
	if c == nil {
		return
	}
	a := env.availability
	now := c.Now()
	exitDur := vc.resolveExitDuration()
	if vc.state.core.NeedsPaintLayer(now, exitDur) {
		if (!a.InView && !a.BeforeLayout) || a.Disabled {
			vc.clearExitState()
			vc.scrimVisible = false
			if vc.activeFlight != nil {
				vc.activeFlight.jumpAll()
				vc.activeFlight.stopAll()
			}
			vc.setModalOpen(false)
			vc.paintSessionSig.Set(0)
			vc.clearDisplaySnapshot()
			if vc.state.core.SuspendPaint() {
				vc.state.bumpLifted()
			}
			return
		}
	}

	effReduce := env.reduced || a.Disabled || a.Hidden || a.Inactive || (vc.state.core.PaintedOpen() && !a.InView)
	step := vc.state.core.AdvancePaint(now, effReduce, a.Hidden, exitDur)
	switch step.Action {
	case imagecore.PaintNone:
		vc.clearExitState()
		vc.scrimVisible = false
		vc.restoreFocusIfModalFocused()
		vc.setModalOpen(false)
		vc.paintSessionSig.Set(0)
		vc.clearDisplaySnapshot()
		return

	case imagecore.PaintExitFlight:
		vc.restoreFocusIfModalFocused()
		vc.setModalOpen(false)
		vc.effectiveReducedSig.Set(step.ReduceMotion)
		vc.flightGenSig.Set(step.Generation)
		if vc.paintSessionSig.Peek() == 0 {
			vc.paintSessionSig.Set(step.Generation)
		}
		if vc.activeFlight != nil && vc.activeFlight.gen == step.Generation {
			exitDur = vc.activeFlight.startExit()
		}
		vc.armExitTimer(step.Generation, exitDur)
		return
	}

	// PaintOpen
	vc.clearExitState()
	item := vc.state.item
	vc.state.reconcileLiveImageSize()
	iw, ih := ui.ImageSize(item.Image)
	in := item.stageInput(iw, ih)
	in.WindowW, in.WindowH = math.Float32frombits(env.wBits), math.Float32frombits(env.hBits)
	in.ToolbarClearance = math.Float32frombits(env.clearanceBits)
	in.HideCaption = vc.opts.HideCaption
	layout := vc.state.core.ResolveStage(in)
	panX, panY := vc.state.core.Pan()
	immediate := vc.state.core.Immediate()
	vc.state.core.ClearImmediate()

	prevLayout := vc.layout
	prevItem := vc.item
	prevFocus := vc.focus
	wasModalOpen := vc.modalOpenSig.Peek()
	if !wasModalOpen {
		ui.Untrack(func() bool { return c.KeyDown(ui.KeyEscape) })
		if vc.state.focus != nil && vc.state.focus.openerEl.Valid() {
			vc.openerEl = vc.state.focus.openerEl
		} else {
			vc.openerEl = item.Trigger.element()
		}
		vc.clearEscapeHold()
	}
	vc.layout = layout
	vc.item = item
	vc.focus = vc.state.focus
	if vc.focus != nil && !vc.focus.resolved {
		if wasModalOpen && prevFocus != nil && prevFocus.resolved {
			vc.focus.returnToTrigger = prevFocus.returnToTrigger
		} else if vc.focus.preservePriorFocus {
			vc.focus.returnToTrigger = vc.focus.triggerFocused || item.Trigger.focusedNow() || !hasWindowFocus(c)
		} else {
			vc.focus.returnToTrigger = true
		}
		vc.focus.resolved = true
	}

	vc.effectiveReducedSig.Set(step.ReduceMotion)
	if !stageGeomEqual(prevLayout, layout) {
		vc.geomRev.Set(vc.geomRev.Peek() + 1)
	}
	if item != prevItem {
		vc.itemRev.Set(vc.itemRev.Peek() + 1)
	}
	avail := packToolbarAvail(layout.HasImage, vc.state.core.ToolbarAvailability(layout.HasImage, layout.Scale))
	vc.toolbarAvailSig.Set(avail)
	if layout.HasImage != vc.lastToolbarHasImg || layout.Scale != vc.lastToolbarScale {
		vc.lastToolbarHasImg = layout.HasImage
		vc.lastToolbarScale = layout.Scale
		vc.toolbarScaleRev.Set(vc.toolbarScaleRev.Peek() + 1)
	}
	vc.canPanSig.Set(layout.CanPan)

	vc.flightGenSig.Set(step.Generation)
	vc.setModalOpen(true)
	if vc.paintSessionSig.Peek() == 0 || !wasModalOpen {
		vc.paintSessionSig.Set(step.Generation)
	}
	if vc.activeFlight != nil && vc.activeFlight.gen == step.Generation {
		vc.activeFlight.updateOpen(layout, item, vc.state.contentRev, panX, panY, immediate, step.ReduceMotion)
	}
	if step.NeedInvalidate {
		vc.state.bumpLifted()
	}
}

func canonF32Bits(v float32) uint32 {
	if math.IsNaN(float64(v)) {
		return math.Float32bits(float32(math.NaN()))
	}
	if v == 0 {
		return 0
	}
	return math.Float32bits(v)
}

type viewerEnvSnap struct {
	rev           uint64
	wBits         uint32
	hBits         uint32
	clearanceBits uint32
	exitDone      uint64
	availability  overlay.Availability
	reduced       bool
}

func makeViewerEnvSnap(rev uint64, sz ui.Size, clearance float32, exitDone uint64, a overlay.Availability, reduced bool) viewerEnvSnap {
	return viewerEnvSnap{
		rev:           rev,
		wBits:         canonF32Bits(sz.Width),
		hBits:         canonF32Bits(sz.Height),
		clearanceBits: canonF32Bits(clearance),
		exitDone:      exitDone,
		availability: overlay.Availability{
			BeforeLayout: a.BeforeLayout, InView: a.InView, Disabled: a.Disabled,
			Hidden: a.Hidden, Inactive: a.Inactive,
		},
		reduced: reduced,
	}
}

// Viewer mounts the modal single-image zoom stage while state is open. Place it
// once per window scope (or per owner container with a stable Key). Once
// closed and settled, Viewer builds no overlays and requests zero frames.
// Passing a nil state returns an empty element.
func Viewer(state *State, o Options) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	c := ui.Current()
	owner := ui.Box().
		Style(paintutil.AnchorStyle).
		PassThrough(true).
		AccessHidden(true).
		DimDisabled(false)

	tokens := paintutil.ObserveTheme(owner)
	availability := overlay.TrackAvailability(owner, nil, nil)
	ownerDis := paintutil.DisabledProbe(owner)
	dirSig := mount.WatchDirection(c, owner)

	reduced := motion.Reduced()
	winSize := c.Size()
	vc := &viewerController{
		availability: availability,
		ctxWeak:      weak.Make(c),
		state:        state,
		stateRev:     state.signal(),
		opts:         o,

		owner:               owner,
		ownerDis:            ownerDis,
		tokens:              tokens,
		winSize:             winSize,
		dirSig:              dirSig,
		paintSessionSig:     ui.NewSignal[uint64](0).OwnedWrite(),
		flightGenSig:        ui.NewSignal[uint64](0).OwnedWrite(),
		modalOpenSig:        ui.NewSignal(false).OwnedWrite(),
		geomRev:             ui.NewSignal[uint64](0).OwnedWrite(),
		itemRev:             ui.NewSignal[uint64](0).OwnedWrite(),
		toolbarAvailSig:     ui.NewSignal[toolbarAvail](0).OwnedWrite(),
		toolbarScaleRev:     ui.NewSignal[uint64](0).OwnedWrite(),
		canPanSig:           ui.NewSignal(false).OwnedWrite(),
		toolbarClearanceSig: ui.NewSignal[float32](0).OwnedWrite(),
		effectiveReducedSig: ui.NewSignal(false).OwnedWrite(),
		exitDoneSig:         ui.NewSignal[uint64](0).OwnedWrite(),
		escapeHoldGen:       ui.NewSignal[uint64](0).OwnedWrite(),
		alive:               true,
	}

	ui.Untrack(func() bool { return c.KeyDown(ui.KeyEscape) })
	readers.WatchBool(func() bool {
		return vc.escapeHoldGen.Get() > 0 && (!c.KeyDown(ui.KeyEscape) || !c.WindowActive().Get() || c.WindowHidden().Get())
	}, func(release, _ bool) {
		if release {
			vc.clearEscapeHold()
		}
	})

	ui.OnCleanup(func() {
		vc.alive = false
		vc.clearEscapeHold()
		vc.clearExitState()
		if vc.activeFlight != nil {
			vc.activeFlight.jumpAll()
			vc.activeFlight.stopAll()
			vc.activeFlight = nil
		}
		vc.item = Item{}
		vc.focus = nil
		vc.layout = imagecore.StageLayout{}
		vc.inlineActionsSlot.Release()
		vc.stackedActionsSlot.Release()
		vc.cancelStageDrag = nil
		vc.modalPanel = ui.Element{}
		vc.openerEl = ui.Element{}
		vc.ownerDis = ui.Element{}
		vc.owner = ui.Element{}
		if vc.state.core.SuspendPaint() {
			vc.state.bumpAll()
		}
	})

	mount.KeyedAny(func() any { return vc.escapeHoldGen.Get() }, func(raw any) {
		gen, _ := raw.(uint64)
		if gen == 0 {
			return
		}
		if target := vc.escapeHoldTarget; target.Valid() {
			overlay.RegisterKey(c, target, func(k ui.KeyEvent) bool {
				if k.Key == ui.KeyEscape && k.Mods == 0 {
					if k.Repeat && ui.Untrack(func() bool { return c.KeyDown(ui.KeyEscape) }) {
						return true
					}
					vc.clearEscapeHold()
				}
				return false
			})
		}
		overlay.Owner(viewerEscapeGuardKey(owner.ID()), func(layer ui.Element) {
			layer.AccessHidden(true).OverlayShortcut(0, ui.KeyEscape, func() {
				if !ui.Untrack(func() bool { return c.KeyDown(ui.KeyEscape) }) || !c.ShortcutRepeated() {
					vc.clearEscapeHold()
				}
			})
		})
	})

	// Seed initial state synchronously before mounting overlays so callers that
	// open state before mount observe resolved layout and modal chrome on
	// Frame 1 without an extra pending frame.
	initEnv := makeViewerEnvSnap(
		vc.stateRev.Peek(),
		winSize.Peek(),
		vc.toolbarClearanceSig.Peek(),
		vc.exitDoneSig.Peek(),
		availability.Peek(),
		reduced.Peek(),
	)
	vc.sync(initEnv)

	// Reactive driver for state, viewport, visibility, disabled, clearance, and motion updates.
	prevEnv := initEnv
	var nextEnv viewerEnvSnap
	envInit := false
	readers.Watch(func() bool {
		nextEnv = makeViewerEnvSnap(
			vc.stateRev.Get(),
			winSize.Get(),
			vc.toolbarClearanceSig.Get(),
			vc.exitDoneSig.Get(),
			availability.Get(),
			reduced.Get(),
		)
		return envInit && nextEnv == prevEnv
	}, func() {
		if !envInit {
			envInit = true
			if nextEnv == prevEnv {
				return
			}
		}
		prevEnv = nextEnv
		vc.sync(nextEnv)
	})

	// Mount the scrim/image flight overlay and modal dialog inside one session
	// scope so pushLayer always stacks modal chrome strictly above the scrim
	// and zoomed image on initial open, resume, and reopen (including reopens
	// during an exit flight).
	ui.DynamicOn(vc.paintSessionSig.Get, func(session uint64) {
		if session == 0 {
			return
		}
		overlay.Owner("iv-paint-"+state.core.InstanceKey(), func(_ ui.Element) {
			ui.DynamicOn(vc.flightGenSig.Get, func(gen uint64) {
				vc.mountFlightLayer(gen)
			})
		})
		ui.DialogBase(vc.modalOpenSig, func(back, panel ui.Element) {
			vc.mountModal(back, panel)
		})
	})

	// Bridge DialogBase-initiated dismissal (Escape / outside press) back to State,
	// or refuse dismissal if owner became disabled or window hid.
	readers.WatchBool(vc.modalOpenSig.Get, func(openNow, prev bool) {
		if !vc.alive || openNow || !prev || !vc.wantModalOpen || !vc.state.IsOpen() {
			return
		}
		if !vc.ownerAvailableNow() {
			vc.modalOpenSig.Set(true)
			return
		}
		vc.returnFocusAndDismiss(vc.state.core.Request().Generation, false)
	})

	return owner
}

func (vc *viewerController) mountModal(back, panel ui.Element) {
	vc.modalPanel = panel
	ui.OnCleanup(func() {
		if vc.modalPanel == panel {
			vc.modalPanel = ui.Element{}
		}
	})

	// Mirror caller subtree direction onto the modal dialog layer.
	panel.Direction(vc.dirSig.Peek())
	readers.WatchInt(func() int {
		return int(vc.dirSig.Get())
	}, func(next, _ int) {
		if panel.Valid() {
			panel.Direction(ui.Direction(next))
		}
	})

	back.Style(s.Background(s.Transparent))
	panel.Style(
		s.MinWidth(0),
		s.Dynamic(func() s.Attr {
			l := vc.currentGeomLayout()
			return s.Of(s.Width(l.WindowW), s.Height(l.WindowH))
		}),
	).Label(func() string {
		if lbl := prop.ReadText(vc.opts.Label); lbl != "" {
			return lbl
		}
		if item := vc.currentItem(); item.Title != "" {
			return item.Title
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(vc.ctx()), "imageViewerLabel", nil)
	}).Description(func() string {
		return vc.currentItem().Caption
	})

	// Bind modal keyboard commands (Escape, arrows, zoom keys, numpad) on panel.
	vc.bindModalKeys(panel)

	// Stage pointer, scroll, and pinch gestures.
	vc.mountStageGestures()

	// Empty / loading / error center card when no valid image is present.
	hasEmpty := ui.NewMemo(func() bool {
		return !vc.currentGeomLayout().HasImage
	})
	ui.Show(hasEmpty, func() {
		// Center in layout so the material border is rasterized at its final position.
		ui.Box().PassThrough(true).Style(
			s.Position(s.Absolute), s.Left(0), s.Top(0), s.Size(s.Fill),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() { vc.mountEmptyCard() })
	})

	// Floating top-end toolbar, keyed per opening generation so native press
	// and focus state strictly belong to one opening.
	ui.DynamicOn(vc.flightGenSig.Get, func(gen uint64) {
		vc.mountToolbar(gen)
	})

	// Quiet bottom caption / metadata / status pill.
	hasFooter := ui.NewMemo(func() bool {
		return vc.currentGeomLayout().HasFooter
	})
	ui.Show(hasFooter, func() {
		vc.mountViewerFooter()
	})
}

func (vc *viewerController) mountEmptyCard() {
	card := ui.Column().Key("viewer-empty").Style(
		s.MaxWidth(func() float32 { return vc.currentGeomLayout().EmptyMaxW }),
		s.Padding(16, 20),
		s.Align(s.Center),
		s.Gap(6),
	)
	paintutil.FloatingSurface(card, vc.tokens)
	card.Children(func() {
		ui.Icon(icons.Image()).Style(
			s.Size(20),
			paintutil.MutedText(vc.tokens),
		)
		ui.Text(func() string {
			item := vc.currentItem()
			if item.Error != "" {
				return item.Error
			}
			if item.Loading {
				return i18n.TextFor(i18n.ResolveLocaleIn(vc.ctx()), "imageViewerLoading", nil)
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(vc.ctx()), "imageViewerUnavailable", nil)
		}).Style(
			paintutil.BodySize(vc.tokens),
			paintutil.PrimaryText(vc.tokens),
			s.LineHeight(1.5),
		)
	})
}
