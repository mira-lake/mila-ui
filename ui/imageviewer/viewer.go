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

var (
	zeroStageLayout imagecore.StageLayout
	zeroViewerItem  Item
)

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

	paintSessionSig     *ui.Signal[uint64]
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
			vc.paintSessionSig.Set(0)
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
		vc.paintSessionSig.Set(0)
		vc.clearClosedSnapshot()
		return

	case imagecore.PaintExitFlight:
		vc.setModalOpen(false)
		vc.effectiveReducedSig.Set(step.ReduceMotion)
		vc.flightGenSig.Set(step.Generation)
		if vc.paintSessionSig.Peek() == 0 {
			vc.paintSessionSig.Set(step.Generation)
		}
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
	wasModalOpen := vc.modalOpenSig.Peek()
	vc.setModalOpen(true)
	if vc.paintSessionSig.Peek() == 0 || !wasModalOpen {
		vc.paintSessionSig.Set(step.Generation)
	}
	if vc.activeFlight != nil && vc.activeFlight.gen == step.Generation {
		vc.activeFlight.updateOpen(layout, item, panX, panY, immediate, step.ReduceMotion)
	}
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

	reduced := motion.Reduced()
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
		paintSessionSig:     ui.NewSignal[uint64](0).OwnedWrite(),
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
	canonF32 := func(v float32) uint32 {
		if math.IsNaN(float64(v)) {
			return math.Float32bits(float32(math.NaN()))
		}
		if v == 0 {
			return 0
		}
		return math.Float32bits(v)
	}
	type viewerEnvSnap struct {
		rev      uint64
		wBits    uint32
		hBits    uint32
		flags    uint8
		exitDone uint64
	}
	var initFlags uint8
	if initWinHidden {
		initFlags |= 1 << 0
	}
	if initWinActive {
		initFlags |= 1 << 1
	}
	if initReduced {
		initFlags |= 1 << 4
	}
	initEnv := viewerEnvSnap{
		rev:      vc.stateRev.Peek(),
		wBits:    canonF32(initWinSize.Width),
		hBits:    canonF32(initWinSize.Height),
		flags:    initFlags,
		exitDone: vc.exitDoneSig.Peek(),
	}
	envInit := false
	readers.WatchAny(func() any {
		sz := winSize.Get()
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
		return viewerEnvSnap{
			rev:      vc.stateRev.Get(),
			wBits:    canonF32(sz.Width),
			hBits:    canonF32(sz.Height),
			flags:    flags,
			exitDone: vc.exitDoneSig.Get(),
		}
	}, func(nextRaw, _ any) {
		next := nextRaw.(viewerEnvSnap)
		if !envInit {
			envInit = true
			if next == initEnv {
				return
			}
		}
		vc.sync(
			ui.Size{Width: math.Float32frombits(next.wBits), Height: math.Float32frombits(next.hBits)},
			next.flags&(1<<0) != 0,
			next.flags&(1<<1) != 0,
			next.flags&(1<<2) != 0,
			next.flags&(1<<3) != 0,
			next.flags&(1<<4) != 0,
		)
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
		vc.wantModalOpen = false
		if trigger := vc.state.item.Trigger; trigger != nil {
			trigger.focusLive()
		}
		vc.state.Dismiss()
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
