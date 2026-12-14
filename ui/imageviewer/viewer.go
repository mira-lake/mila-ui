package imageviewer

import (
	"math"
	"strconv"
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
	Label       prop.Text
	Actions     func()
	HideCaption bool
}

// ThumbnailOptions configures a clickable single-image Thumbnail trigger.
type ThumbnailOptions struct {
	Width  float32
	Height float32
	Radius float32
	Fit    ui.Fit
	Label  prop.Text
	OnOpen func(Request)
}

const (
	flightExitDuration = 210 * time.Millisecond
	scrimEnterDuration = 220 * time.Millisecond
	scrimExitDuration  = 190 * time.Millisecond
	openFlightDuration = 300 * time.Millisecond
)

var (
	zeroStageLayout imagecore.StageLayout
	zeroViewerItem  Item
)

type flightHandle struct {
	gen           uint64
	scrimOpacity  *ui.Animated
	flightX       *ui.Animated
	flightY       *ui.Animated
	flightScale   *ui.Animated
	flightOpacity *ui.Animated
	widthAnim     *ui.Animated
	panXAnim      *ui.Animated
	panYAnim      *ui.Animated
	fitWSig       *ui.Signal[float32]
	fitHSig       *ui.Signal[float32]
	centerXSig    *ui.Signal[float32]
	centerYSig    *ui.Signal[float32]
	imgWSig       *ui.Signal[float32]
	imgHSig       *ui.Signal[float32]
	hasImageSig   *ui.Signal[bool]
	imageSrcSig   *ui.Signal[ui.ImageSource]
	layout        imagecore.StageLayout
	item          Item
	exitStarted   bool
	openedFlight  bool
	openPosted    bool
	alive         bool
}

func (f *flightHandle) currentShown() (shownW, shownH, panX, panY float32) {
	if f == nil {
		return 0, 0, 0, 0
	}
	shownW = f.widthAnim.Peek()
	imgW := f.imgWSig.Peek()
	imgH := f.imgHSig.Peek()
	if imagecore.ValidImageSize(imgW, imgH) && shownW > 0 {
		shownH = shownW * (imgH / imgW)
	}
	return shownW, shownH, f.panXAnim.Peek(), f.panYAnim.Peek()
}

func (f *flightHandle) currentImageRect() imagecore.Rect {
	if f == nil || !f.hasImageSig.Peek() {
		return imagecore.Rect{}
	}
	w, h, px, py := f.currentShown()
	return f.layout.ImageRect(w, h, px, py)
}

func (f *flightHandle) jumpAll() {
	if f == nil || !f.alive {
		return
	}
	f.scrimOpacity.Jump(f.scrimOpacity.Target())
	f.flightX.Jump(f.flightX.Target())
	f.flightY.Jump(f.flightY.Target())
	f.flightScale.Jump(f.flightScale.Target())
	f.flightOpacity.Jump(f.flightOpacity.Target())
	f.widthAnim.Jump(f.widthAnim.Target())
	f.panXAnim.Jump(f.panXAnim.Target())
	f.panYAnim.Jump(f.panYAnim.Target())
}

func (f *flightHandle) updateOpen(layout imagecore.StageLayout, item Item, panX, panY float32, immediate, reduceMotion bool) {
	if f == nil || !f.alive {
		return
	}
	f.layout = layout
	f.item = item
	f.fitWSig.Set(layout.FitW)
	f.fitHSig.Set(layout.FitH)
	f.centerXSig.Set(layout.CenterX)
	f.centerYSig.Set(layout.CenterY)
	f.imgWSig.Set(layout.ImageW)
	f.imgHSig.Set(layout.ImageH)
	f.hasImageSig.Set(layout.HasImage)
	f.imageSrcSig.Set(item.Image)

	if reduceMotion {
		f.scrimOpacity.Jump(1)
		f.flightX.Jump(0)
		f.flightY.Jump(0)
		f.flightScale.Jump(1)
		f.flightOpacity.Jump(1)
	}
	if !layout.HasImage {
		f.widthAnim.Jump(0)
		f.panXAnim.Jump(0)
		f.panYAnim.Jump(0)
		return
	}
	if reduceMotion || immediate {
		f.widthAnim.Jump(layout.TargetW)
		f.panXAnim.Jump(panX)
		f.panYAnim.Jump(panY)
		return
	}
	zoomAnim := ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseOut}
	if f.widthAnim.Target() != layout.TargetW {
		f.widthAnim.Animate(layout.TargetW, zoomAnim)
	}
	if f.panXAnim.Target() != panX {
		f.panXAnim.Animate(panX, zoomAnim)
	}
	if f.panYAnim.Target() != panY {
		f.panYAnim.Animate(panY, zoomAnim)
	}
}

func (f *flightHandle) startOpenFlight(reduceMotion, keepScrim bool) {
	if f == nil || !f.alive || f.openedFlight {
		return
	}
	f.openedFlight = true
	if reduceMotion {
		f.scrimOpacity.Jump(1)
		f.flightX.Jump(0)
		f.flightY.Jump(0)
		f.flightScale.Jump(1)
		f.flightOpacity.Jump(1)
		return
	}
	if keepScrim {
		f.scrimOpacity.Jump(1)
	} else {
		f.scrimOpacity.Jump(0)
		f.scrimOpacity.Animate(1, ui.Animation{Duration: scrimEnterDuration, Ease: ui.EaseOut, NonMotion: true})
	}
	if !f.layout.HasImage {
		f.flightX.Jump(0)
		f.flightY.Jump(0)
		f.flightScale.Jump(1)
		f.flightOpacity.Jump(1)
		return
	}
	var trigRect imagecore.Rect
	if f.item.Trigger != nil {
		trigRect = toCoreRect(f.item.Trigger.Bounds())
	}
	shownW, shownH, shownPanX, shownPanY := f.currentShown()
	if delta := f.layout.FlightMotion(shownW, shownH, shownPanX, shownPanY, trigRect); delta.HasTrigger {
		openSpring := ui.Animation{Spring: ui.SpringOptions{Duration: openFlightDuration, Bounce: 0}}
		f.flightX.Jump(delta.EnterX)
		f.flightY.Jump(delta.EnterY)
		f.flightScale.Jump(delta.EnterScale)
		f.flightOpacity.Jump(0.92)
		f.flightX.Animate(0, openSpring)
		f.flightY.Animate(0, openSpring)
		f.flightScale.Animate(1, openSpring)
		f.flightOpacity.Animate(1, ui.Animation{Duration: openFlightDuration, Ease: ui.EaseOut, NonMotion: true})
		return
	}
	openSpring := ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSlow, Bounce: 0}}
	f.flightX.Jump(0)
	f.flightY.Jump(0)
	f.flightScale.Jump(0.94)
	f.flightOpacity.Jump(0)
	f.flightScale.Animate(1, openSpring)
	f.flightOpacity.Animate(1, ui.Animation{Duration: theme.DurationSlow, Ease: ui.EaseOut, NonMotion: true})
}

func (f *flightHandle) plannedExitDuration() time.Duration {
	if f == nil || !f.alive || !f.layout.HasImage {
		return scrimExitDuration
	}
	var trigRect imagecore.Rect
	if f.item.Trigger != nil {
		trigRect = toCoreRect(f.item.Trigger.Bounds())
	}
	shownW, shownH, shownPanX, shownPanY := f.currentShown()
	if delta := f.layout.FlightMotion(shownW, shownH, shownPanX, shownPanY, trigRect); delta.HasTrigger {
		return flightExitDuration
	}
	return max(scrimExitDuration, theme.DurationNormal)
}

func (f *flightHandle) startExit() time.Duration {
	if f == nil || !f.alive {
		return scrimExitDuration
	}
	if f.exitStarted {
		return f.plannedExitDuration()
	}
	f.exitStarted = true
	f.scrimOpacity.Animate(0, ui.Animation{Duration: scrimExitDuration, Ease: ui.EaseOut, NonMotion: true})
	if !f.layout.HasImage {
		f.flightOpacity.Jump(0)
		return scrimExitDuration
	}
	var trigRect imagecore.Rect
	if f.item.Trigger != nil {
		trigRect = toCoreRect(f.item.Trigger.Bounds())
	}
	shownW, shownH, shownPanX, shownPanY := f.currentShown()
	if delta := f.layout.FlightMotion(shownW, shownH, shownPanX, shownPanY, trigRect); delta.HasTrigger {
		exitAnim := ui.Animation{Duration: flightExitDuration, Ease: ui.EaseOut}
		exitFade := ui.Animation{Duration: flightExitDuration, Ease: ui.EaseOut, NonMotion: true}
		f.flightX.Animate(delta.ExitX, exitAnim)
		f.flightY.Animate(delta.ExitY, exitAnim)
		f.flightScale.Animate(delta.ExitScale, exitAnim)
		f.flightOpacity.Animate(0, exitFade)
		return flightExitDuration
	}
	exitAnim := ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseOut}
	exitFade := ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseOut, NonMotion: true}
	f.flightScale.Animate(0.95, exitAnim)
	f.flightOpacity.Animate(0, exitFade)
	return max(scrimExitDuration, theme.DurationNormal)
}

type viewerController struct {
	ctxWeak  weak.Pointer[ui.Context]
	state    *State
	stateRev *ui.Signal[uint64]
	opts     Options

	owner        ui.Element
	ownerDis     ui.Element
	ownerPainted bool
	tokens       ui.Reader[*theme.Tokens]
	effDis       ui.Reader[bool]
	winSize      ui.Reader[ui.Size]
	winHidden    ui.Reader[bool]
	winActive    ui.Reader[bool]
	inView       ui.Reader[bool]
	reduced      ui.Reader[bool]
	dirSig       ui.Reader[ui.Direction]

	paintActionSig      *ui.Signal[int]
	flightGenSig        *ui.Signal[uint64]
	modalOpenSig        *ui.Signal[bool]
	layoutSig           *ui.Signal[*imagecore.StageLayout]
	itemSig             *ui.Signal[*Item]
	effectiveReducedSig *ui.Signal[bool]
	exitDoneSig         *ui.Signal[uint64]

	activeFlight  *flightHandle
	exitCancel    func()
	exitGen       uint64
	exitDur       time.Duration
	exitDeadline  time.Time
	seenInView    bool
	scrimVisible  bool
	alive         bool
	wantModalOpen bool

	modalPanel         ui.Element
	inlineActionsSlot  handlepool.Slot
	stackedActionsSlot handlepool.Slot
	cancelStageDrag    func()
}

func (vc *viewerController) ctx() *ui.Context {
	return vc.ctxWeak.Value()
}

func (vc *viewerController) currentLayout() imagecore.StageLayout {
	if l := vc.layoutSig.Get(); l != nil {
		return *l
	}
	return zeroStageLayout
}

func (vc *viewerController) peekLayout() imagecore.StageLayout {
	if l := vc.layoutSig.Peek(); l != nil {
		return *l
	}
	return zeroStageLayout
}

func (vc *viewerController) currentItem() Item {
	if it := vc.itemSig.Get(); it != nil {
		return *it
	}
	return zeroViewerItem
}

func (vc *viewerController) peekItem() Item {
	if it := vc.itemSig.Peek(); it != nil {
		return *it
	}
	return zeroViewerItem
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

// ownerAvailableNow synchronously verifies that owner is still live, enabled,
// and in a visible window without moving focus.
func (vc *viewerController) ownerAvailableNow() bool {
	if !vc.alive || !vc.owner.Valid() || vc.effDis.Peek() || paintutil.DisabledNow(vc.owner, vc.ownerDis) || vc.winHidden.Peek() {
		return false
	}
	return true
}

func (vc *viewerController) setModalOpen(open bool) {
	vc.wantModalOpen = open
	if vc.modalOpenSig.Peek() != open {
		vc.modalOpenSig.Set(open)
	}
}

func (vc *viewerController) clearClosedSnapshot() {
	if !vc.state.IsOpen() {
		vc.itemSig.Set(&zeroViewerItem)
		vc.layoutSig.Set(&zeroStageLayout)
	}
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

func (vc *viewerController) currentImageRect() imagecore.Rect {
	if vc.activeFlight != nil && vc.activeFlight.alive {
		return vc.activeFlight.currentImageRect()
	}
	layout := vc.peekLayout()
	if !layout.HasImage {
		return imagecore.Rect{}
	}
	px, py := vc.state.core.Pan()
	return layout.ImageRect(layout.TargetW, layout.TargetH, px, py)
}

func (vc *viewerController) sync(winSize ui.Size, hidden, winActive, inView, ownerDisabled, reduced bool) {
	if !vc.alive {
		return
	}
	c := vc.ctx()
	if c == nil {
		return
	}
	if inView {
		vc.seenInView = true
	}
	hasLayout := inView || !vc.seenInView && !vc.ownerPainted

	now := c.Now()
	exitDur := vc.resolveExitDuration()
	if vc.state.core.NeedsPaintLayer(now, exitDur) {
		if !hasLayout || ownerDisabled {
			vc.clearExitState()
			vc.scrimVisible = false
			if vc.activeFlight != nil {
				vc.activeFlight.jumpAll()
			}
			vc.setModalOpen(false)
			vc.paintActionSig.Set(int(imagecore.PaintNone))
			vc.clearClosedSnapshot()
			if vc.state.core.SuspendPaint() {
				vc.state.bumpLifted()
			}
			return
		}
	}

	effReduce := reduced || ownerDisabled || hidden || !winActive || ((vc.state.core.PaintedOpen() || vc.seenInView) && !inView)
	step := vc.state.core.AdvancePaint(now, effReduce, hidden, exitDur)
	switch step.Action {
	case imagecore.PaintNone:
		vc.clearExitState()
		vc.scrimVisible = false
		vc.setModalOpen(false)
		vc.paintActionSig.Set(int(imagecore.PaintNone))
		vc.clearClosedSnapshot()
		return

	case imagecore.PaintExitFlight:
		vc.setModalOpen(false)
		vc.effectiveReducedSig.Set(step.ReduceMotion)
		vc.paintActionSig.Set(int(imagecore.PaintExitFlight))
		vc.flightGenSig.Set(step.Generation)
		if vc.activeFlight != nil && vc.activeFlight.gen == step.Generation {
			exitDur = vc.activeFlight.startExit()
		}
		if vc.exitGen != step.Generation || vc.exitDeadline.IsZero() {
			vc.exitGen = step.Generation
			vc.exitDur = exitDur
			vc.exitDeadline = now.Add(exitDur)
		}
		if vc.exitCancel == nil {
			vc.scheduleExitTimer(vc.exitDeadline.Sub(now))
		}
		return
	}

	// PaintOpen
	vc.clearExitState()
	item := vc.state.item
	iw, ih := ui.ImageSize(item.Image)
	layout := vc.state.core.ResolveStage(imagecore.StageInput{
		WindowW:     winSize.Width,
		WindowH:     winSize.Height,
		ImageW:      iw,
		ImageH:      ih,
		HasImage:    item.Image != nil,
		HasTitle:    item.Title != "",
		HasCaption:  item.Caption != "",
		HasMetadata: item.Metadata != "",
		Loading:     item.Loading,
		HasError:    item.Error != "",
		HideCaption: vc.opts.HideCaption,
	})
	panX, panY := vc.state.core.Pan()
	immediate := vc.state.core.Immediate()
	vc.state.core.ClearImmediate()

	vc.effectiveReducedSig.Set(step.ReduceMotion)
	vc.layoutSig.Set(new(layout))
	vc.itemSig.Set(new(item))
	vc.flightGenSig.Set(step.Generation)
	vc.paintActionSig.Set(int(imagecore.PaintOpen))
	if vc.activeFlight != nil && vc.activeFlight.gen == step.Generation {
		vc.activeFlight.updateOpen(layout, item, panX, panY, immediate, step.ReduceMotion)
	}
	vc.setModalOpen(true)
	if step.NeedInvalidate {
		vc.state.bumpLifted()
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

	var vc *viewerController
	tokens := paintutil.ObserveTheme(owner)
	effDis := paintutil.EffectiveDisabled(owner)
	ownerDis := paintutil.DisabledProbe(owner)
	if paintObs, ok := paintutil.PassiveCanvas(owner, paintutil.ProbeStyle); ok {
		paintObs.Draw(func(p *ui.Painter, _ ui.Rect) {
			if vc == nil {
				return
			}
			vc.ownerPainted = true
			if vc.alive && p.Disabled() {
				vc.cancelExitTimer()
			}
		})
	}
	dirSig := mount.WatchDirection(c, owner)

	reduced := motion.Reduced(false)
	winSize := c.Size()
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	inView := owner.InView(ui.InViewOptions{})

	vc = &viewerController{
		ctxWeak:  weak.Make(c),
		state:    state,
		stateRev: state.signal(),
		opts:     o,

		owner:               owner,
		ownerDis:            ownerDis,
		tokens:              tokens,
		effDis:              effDis,
		winSize:             winSize,
		winHidden:           winHidden,
		winActive:           winActive,
		inView:              inView,
		reduced:             reduced,
		dirSig:              dirSig,
		paintActionSig:      ui.NewSignal(int(imagecore.PaintNone)).OwnedWrite(),
		flightGenSig:        ui.NewSignal[uint64](0).OwnedWrite(),
		modalOpenSig:        ui.NewSignal(false).OwnedWrite(),
		layoutSig:           ui.NewSignal(&zeroStageLayout).OwnedWrite(),
		itemSig:             ui.NewSignal(&zeroViewerItem).OwnedWrite(),
		effectiveReducedSig: ui.NewSignal(false).OwnedWrite(),
		exitDoneSig:         ui.NewSignal[uint64](0).OwnedWrite(),
		alive:               true,
	}

	ui.OnCleanup(func() {
		vc.alive = false
		vc.clearExitState()
		if vc.activeFlight != nil {
			vc.activeFlight.jumpAll()
			vc.activeFlight = nil
		}
		vc.inlineActionsSlot.Release()
		vc.stackedActionsSlot.Release()
		vc.cancelStageDrag = nil
		vc.modalPanel = ui.Element{}
		vc.ownerDis = ui.Element{}
		vc.owner = ui.Element{}
		if vc.state.core.SuspendPaint() {
			vc.state.bump()
		}
	})

	// Seed initial state synchronously before mounting overlays so callers that
	// open state before mount observe resolved layout and modal chrome on
	// Frame 1 without an extra pending frame.
	initWinSize := winSize.Peek()
	initWinHidden := winHidden.Peek()
	initWinActive := winActive.Peek()
	initReduced := reduced.Peek()
	vc.sync(initWinSize, initWinHidden, initWinActive, false, false, initReduced)

	// Reactive driver for state, viewport, visibility, disabled, and motion updates.
	var (
		envGen    uint64
		lastRev   = vc.stateRev.Peek()
		lastW     = math.Float32bits(initWinSize.Width)
		lastH     = math.Float32bits(initWinSize.Height)
		lastFlags uint8
		lastExit  = vc.exitDoneSig.Peek()
	)
	if initWinHidden {
		lastFlags |= 1 << 0
	}
	if initWinActive {
		lastFlags |= 1 << 1
	}
	if initReduced {
		lastFlags |= 1 << 4
	}
	readers.WatchUint64(func() uint64 {
		rev := vc.stateRev.Get()
		sz := winSize.Get()
		wBits, hBits := math.Float32bits(sz.Width), math.Float32bits(sz.Height)
		var flags uint8
		if winHidden.Get() {
			flags |= 1 << 0
		}
		if winActive.Get() {
			flags |= 1 << 1
		}
		if inView.Get() {
			flags |= 1 << 2
		}
		if effDis.Get() {
			flags |= 1 << 3
		}
		if reduced.Get() {
			flags |= 1 << 4
		}
		exitDone := vc.exitDoneSig.Get()
		if rev != lastRev || wBits != lastW || hBits != lastH || flags != lastFlags || exitDone != lastExit {
			lastRev, lastW, lastH, lastFlags, lastExit = rev, wBits, hBits, flags, exitDone
			envGen++
		}
		return envGen
	}, func(_, _ uint64) {
		vc.sync(
			ui.Size{Width: math.Float32frombits(lastW), Height: math.Float32frombits(lastH)},
			lastFlags&(1<<0) != 0,
			lastFlags&(1<<1) != 0,
			lastFlags&(1<<2) != 0,
			lastFlags&(1<<3) != 0,
			lastFlags&(1<<4) != 0,
		)
	})

	// Layer 1 & 2 (bottom): Scrim + Image Flight inside a single pass-through
	// overlay.Owner mounted strictly while open or playing an exit flight.
	showPaint := ui.NewMemo(func() bool {
		return vc.paintActionSig.Get() != int(imagecore.PaintNone)
	})
	ui.Show(showPaint, func() {
		overlay.Owner("iv-paint-"+state.core.InstanceKey(), func(_ ui.Element) {
			ui.DynamicOn(vc.flightGenSig.Get, func(gen uint64) {
				vc.mountFlightLayer(gen)
			})
		})
	})

	// Layer 3 (top): Modal dialog shell for focus trap, Escape dismissal, stage
	// gestures, and floating Mila-themed controls.
	ui.DialogBase(vc.modalOpenSig, func(back, panel ui.Element) {
		vc.mountModal(back, panel)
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
		vc.wantModalOpen = false
		if trigger := vc.state.item.Trigger; trigger != nil {
			trigger.focusLive()
		}
		vc.state.Close()
	})

	return owner
}

func (vc *viewerController) mountFlightLayer(gen uint64) {
	layout := vc.peekLayout()
	item := vc.peekItem()
	panX, panY := vc.state.core.Pan()
	reduceMotion := vc.effectiveReducedSig.Peek()
	mountingExit := imagecore.PaintAction(vc.paintActionSig.Peek()) == imagecore.PaintExitFlight
	keepScrim := vc.scrimVisible && !mountingExit

	initScrim := float32(1)
	initFX, initFY, initFScale, initFOpacity := float32(0), float32(0), float32(1), float32(1)
	if !reduceMotion && !mountingExit {
		if !keepScrim {
			initScrim = 0
		}
		if layout.HasImage {
			var trigRect imagecore.Rect
			if item.Trigger != nil {
				trigRect = toCoreRect(item.Trigger.Bounds())
			}
			if delta := layout.FlightMotion(layout.TargetW, layout.TargetH, panX, panY, trigRect); delta.HasTrigger {
				initFX, initFY, initFScale, initFOpacity = delta.EnterX, delta.EnterY, delta.EnterScale, 0.92
			} else {
				initFScale, initFOpacity = 0.94, 0
			}
		}
	}
	if !mountingExit {
		vc.scrimVisible = true
	}

	zoomAnim := ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseOut}
	fh := &flightHandle{
		gen:           gen,
		scrimOpacity:  ui.NewAnimated(initScrim, ui.Animation{Duration: scrimEnterDuration, Ease: ui.EaseOut, NonMotion: true}),
		flightX:       ui.NewAnimated(initFX, ui.Animation{Spring: ui.SpringOptions{Duration: openFlightDuration, Bounce: 0}}),
		flightY:       ui.NewAnimated(initFY, ui.Animation{Spring: ui.SpringOptions{Duration: openFlightDuration, Bounce: 0}}),
		flightScale:   ui.NewAnimated(initFScale, ui.Animation{Spring: ui.SpringOptions{Duration: openFlightDuration, Bounce: 0}}),
		flightOpacity: ui.NewAnimated(initFOpacity, ui.Animation{Duration: openFlightDuration, Ease: ui.EaseOut, NonMotion: true}),
		widthAnim:     ui.NewAnimated(layout.TargetW, zoomAnim),
		panXAnim:      ui.NewAnimated(panX, zoomAnim),
		panYAnim:      ui.NewAnimated(panY, zoomAnim),
		fitWSig:       ui.NewSignal(layout.FitW).OwnedWrite(),
		fitHSig:       ui.NewSignal(layout.FitH).OwnedWrite(),
		centerXSig:    ui.NewSignal(layout.CenterX).OwnedWrite(),
		centerYSig:    ui.NewSignal(layout.CenterY).OwnedWrite(),
		imgWSig:       ui.NewSignal(layout.ImageW).OwnedWrite(),
		imgHSig:       ui.NewSignal(layout.ImageH).OwnedWrite(),
		hasImageSig:   ui.NewSignal(layout.HasImage).OwnedWrite(),
		imageSrcSig:   ui.NewSignal(item.Image).OwnedWrite(),
		layout:        layout,
		item:          item,
		alive:         true,
	}
	vc.activeFlight = fh
	ui.OnCleanup(func() {
		fh.alive = false
		fh.item = Item{}
		fh.imageSrcSig.Set(nil)
		if vc.activeFlight == fh {
			vc.activeFlight = nil
		}
	})

	// Scrim layer (fades independently of image flight).
	ui.Box().Key("viewer-scrim").
		Style(
			paintutil.CanvasStyle,
			s.Background(func() s.Color { return mediaTokens(vc.tokens.Get()).Surface.Scrim }),
			ui.LiveOpacity(fh.scrimOpacity),
		).
		IgnoreInput(true).
		AccessHidden(true)

	// Image flight container (keyed per generation so replacements drop prior pixels immediately).
	flightContainer := ui.Box().Key("iv-flight-" + strconv.FormatUint(gen, 16)).
		Style(paintutil.CanvasStyle).
		PassThrough(true).
		IgnoreInput(true).
		AccessHidden(true)

	// Start open flight only once the layer actually paints (so a layer muted by
	// an initially-hidden ancestor never spawns idle animations), posting the
	// actual Animated writes outside Draw.
	if reduceMotion {
		fh.startOpenFlight(true, keepScrim)
	} else if !mountingExit {
		flightContainer.Draw(func(_ *ui.Painter, _ ui.Rect) {
			if fh.alive && !fh.openedFlight && !fh.openPosted && !fh.exitStarted {
				fh.openPosted = true
				if cx := vc.ctx(); cx != nil {
					cx.Post(func() {
						if !vc.alive || !fh.alive || vc.activeFlight != fh || fh.openedFlight || fh.exitStarted {
							return
						}
						fh.startOpenFlight(vc.effectiveReducedSig.Peek() || !vc.ownerAvailableNow(), keepScrim)
					})
				}
			}
		})
	}

	overflows := ui.NewMemo(func() bool {
		if !fh.hasImageSig.Get() {
			return false
		}
		w := fh.widthAnim.Get()
		iw := fh.imgWSig.Get()
		ih := fh.imgHSig.Get()
		h := float32(0)
		if imagecore.ValidImageSize(iw, ih) && w > 0 {
			h = w * (ih / iw)
		}
		return vc.currentLayout().ImageOverflows(w, h)
	})

	flightContainer.Children(func() {
		ui.Show(fh.hasImageSig, func() {
			outer := ui.Box().Key("image-flight").
				Style(
					s.Position(s.Absolute),
					s.Dynamic(func() s.Attr {
						fw := fh.fitWSig.Get()
						fhH := fh.fitHSig.Get()
						cx := fh.centerXSig.Get()
						cy := fh.centerYSig.Get()
						return s.Of(
							s.Left(cx-fw*0.5),
							s.Top(cy-fhH*0.5),
							s.Width(fw),
							s.Height(fhH),
						)
					}),
					ui.LivePose(ui.AnimatedPose{
						X:     fh.flightX,
						Y:     fh.flightY,
						Scale: fh.flightScale,
					}),
					ui.LiveOpacity(fh.flightOpacity),
				).
				IgnoreInput(true).
				AccessHidden(true)

			outer.Children(func() {
				matte := ui.Box().Key("image").
					Style(
						s.Size(s.Fill),
						s.Dynamic(func() s.Attr {
							tok := vc.tokens.Get()
							media := mediaTokens(tok)
							matteBorder := media.Border.Subtle
							if media.HighContrast {
								matteBorder = media.Border.Control
							}
							radius := theme.OuterRadius(tok.Radius.Panel, 2)
							if overflows.Get() {
								radius = tok.Radius.Small
							}
							return s.Of(
								s.Radius(radius),
								s.Background(media.Surface.Base),
								s.BorderWidth(theme.BorderWidthBase),
								s.BorderColor(matteBorder),
								media.Shadow.Modal.Attr(),
							)
						}),
						ui.LivePose(func() s.Transform {
							w := fh.widthAnim.Get()
							fw := fh.fitWSig.Get()
							sc := float32(1)
							if fw > 0 {
								sc = w / fw
							}
							return s.Transform{
								X:     fh.panXAnim.Get(),
								Y:     fh.panYAnim.Get(),
								Scale: sc,
							}
						}),
					).
					IgnoreInput(true).
					AccessHidden(true)

				matte.Children(func() {
					// Round the image primitive itself so zoom frames never
					// allocate a viewport-sized ancestor coverage mask.
					ui.Image(fh.imageSrcSig).Fit(ui.Contain).Style(
						s.Size(s.Fill),
						s.Radius(func() float32 {
							tok := vc.tokens.Get()
							radius := theme.OuterRadius(tok.Radius.Panel, 2)
							if overflows.Get() {
								radius = tok.Radius.Small
							}
							return theme.NestedRadius(radius, theme.BorderWidthBase)
						}),
					)
				})
			})
		})
	})

	if mountingExit {
		dur := fh.startExit()
		if cx := vc.ctx(); cx != nil {
			now := cx.Now()
			if vc.exitGen != gen || vc.exitDeadline.IsZero() {
				vc.exitGen = gen
				vc.exitDur = dur
				vc.exitDeadline = now.Add(dur)
			}
			if vc.exitCancel == nil {
				vc.scheduleExitTimer(vc.exitDeadline.Sub(now))
			}
		}
	}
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
			l := vc.currentLayout()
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
		return !vc.currentLayout().HasImage
	})
	ui.Show(hasEmpty, func() {
		vc.mountEmptyCard()
	})

	// Floating top-end toolbar, keyed per opening generation so native press
	// and focus state strictly belong to one opening.
	ui.DynamicOn(vc.flightGenSig.Get, func(gen uint64) {
		vc.mountToolbar(gen)
	})

	// Quiet bottom caption / metadata / status pill.
	hasFooter := ui.NewMemo(func() bool {
		return vc.currentLayout().HasFooter
	})
	ui.Show(hasFooter, func() {
		vc.mountViewerFooter()
	})
}

func (vc *viewerController) mountEmptyCard() {
	card := ui.Column().Key("viewer-empty").Style(
		s.Position(s.Absolute),
		s.Dynamic(func() s.Attr {
			l := vc.currentLayout()
			return s.Of(
				s.Left(l.WindowW*0.5),
				s.Top(l.WindowH*0.5),
				s.MaxWidth(l.EmptyMaxW),
			)
		}),
		s.Pose(s.Transform{XPercent: -50, YPercent: -50}),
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
