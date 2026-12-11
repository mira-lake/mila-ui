package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SlideVariant selects the visual emphasis of SlideConfirm.
// The zero value is SlideDanger for irreversible destructive actions.
type SlideVariant uint8

const (
	// SlideDanger emphasizes destructive irreversible confirmations (default).
	SlideDanger SlideVariant = iota
	// SlidePrimary emphasizes critical non-destructive commits such as deployments.
	SlidePrimary
	// SlideNeutral provides a high-contrast monochrome safety interlock.
	SlideNeutral
)

// SlideConfirmOptions configures a deliberate horizontal slide-to-confirm control.
// The host owns confirmed and the underlying business action: OnConfirm runs once
// when a slide reaches the threshold and is released, or when confirmed via keyboard
// after arming. Reset confirmed to false after undo, failure, or to permit another
// confirmation; SlideConfirm never auto-resets or simulates business completion.
// Optional *Func fields override their static counterparts reactively when non-nil.
type SlideConfirmOptions struct {
	// Variant selects SlideDanger (default), SlidePrimary, or SlideNeutral.
	Variant     SlideVariant
	VariantFunc func() SlideVariant
	// Size selects Small (48 DIP), Medium (56 DIP, default), or Large (64 DIP).
	// Compact and Mini map to Small.
	Size Size
	// Icon overrides the resting thumb glyph (defaults to directional double chevrons).
	Icon     *ui.SVG
	IconFunc func() *ui.SVG
	// ArmedIcon overrides the thumb glyph once past the confirmation threshold
	// (defaults to icons.LockOpen()).
	ArmedIcon     *ui.SVG
	ArmedIconFunc func() *ui.SVG
	// ConfirmedIcon overrides the thumb glyph in the confirmed state
	// (defaults to icons.Check()).
	ConfirmedIcon     *ui.SVG
	ConfirmedIconFunc func() *ui.SVG
	// ArmedLabel overrides the pointer-drag prompt shown while held past the
	// confirmation threshold.
	ArmedLabel     string
	ArmedLabelFunc func() string
	// KeyArmedLabel overrides the keyboard prompt shown once armed via arrow keys
	// or End (defaults to a localized Enter/Space confirmation prompt).
	KeyArmedLabel     string
	KeyArmedLabelFunc func() string
	// ConfirmedLabel overrides the label shown while confirmed is true.
	ConfirmedLabel     string
	ConfirmedLabelFunc func() string
	// BusyLabel overrides the label shown while Busy is true.
	BusyLabel     string
	BusyLabelFunc func() string
	// Threshold overrides the normalized travel fraction in [0.55, 0.98] required
	// to arm confirmation (defaults to 0.88).
	Threshold     float32
	ThresholdFunc func() float32
	// TargetKey identifies the stable business target bound to this control.
	// Changing TargetKey cancels any in-flight drag or keyboard arming immediately.
	TargetKey     string
	TargetKeyFunc func() string
	// ConfirmedFunc optionally swaps the bound *ui.Signal[bool] reactively while
	// mounted, canceling any in-flight drag or keyboard arming immediately.
	ConfirmedFunc func() *ui.Signal[bool]
	// Disabled prevents pointer and keyboard interaction.
	Disabled     bool
	DisabledFunc func() bool
	// Busy reflects host-owned in-flight execution, blocks re-entry, and exposes
	// native accessibility busy semantics without claiming completion.
	Busy     bool
	BusyFunc func() bool
	// ReduceMotion suppresses decorative shimmer, spring bounce, detent impulse,
	// and orbital spin while keeping pointer dragging and keyboard confirmation
	// fully functional. System ReduceMotion is always respected.
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	// OnConfirm runs once after confirmed becomes true while the control remains
	// mounted and enabled.
	OnConfirm func()
}

var (
	slideTrackCanvasStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.ZIndex(-1),
	)
	slideThumbCanvasStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.ZIndex(2),
	)
)

// SlideConfirm builds a high-weight horizontal slide-to-confirm control.
// Dragging the handle across the track past the confirmation threshold and
// releasing sets confirmed to true and runs OnConfirm once. Releasing before
// the threshold springs smoothly back to rest. Keyboard users step forward with
// the logical forward arrow key or jump to the armed detent with End, then press
// Enter or Space to confirm; Escape, blur, hiding, disabling, Busy, pointer
// cancel, or changing the bound target cancels an active gesture.
// Passing a nil confirmed signal renders disabled safely.
func SlideConfirm[S ui.StringValue](confirmed *ui.Signal[bool], label S, o SlideConfirmOptions) ui.Element {
	c := ui.Current()
	tokens := theme.TokensOf()
	readLabel, _, _ := stringSource(label)
	reduced := combineReduce(o.ReduceMotion, o.ReduceMotionFunc)
	pace := motion.PaceOf(motion.CadenceInteractive)
	busyPace := motion.PaceOf(motion.CadenceAmbient)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	h := slideHeight(o.Size)

	readSig := func() *ui.Signal[bool] {
		if o.ConfirmedFunc != nil {
			return o.ConfirmedFunc()
		}
		return confirmed
	}
	peekSig := func() *ui.Signal[bool] { return ui.Untrack(readSig) }

	readVariant := func() SlideVariant {
		if o.VariantFunc != nil {
			return o.VariantFunc()
		}
		return o.Variant
	}
	readThreshold := func() float32 {
		if o.ThresholdFunc != nil {
			return resolveSlideThreshold(o.ThresholdFunc())
		}
		return resolveSlideThreshold(o.Threshold)
	}
	readTargetKey := func() string {
		if o.TargetKeyFunc != nil {
			return o.TargetKeyFunc()
		}
		return o.TargetKey
	}
	readExplicitDis := func() bool {
		dis := o.Disabled
		if o.DisabledFunc != nil {
			dis = o.DisabledFunc()
		}
		return dis || readSig() == nil
	}
	readBusy := constFalse
	busyDyn := o.BusyFunc != nil
	busyStatic := !busyDyn && o.Busy
	if busyDyn {
		readBusy = o.BusyFunc
	} else if busyStatic {
		readBusy = constTrue
	}
	readDone := func() bool {
		sig := readSig()
		return sig != nil && sig.Get()
	}

	track := ui.Box().
		Role(ui.RoleSlider).
		DimDisabled(false).
		FocusRing(false)
	if !busyStatic {
		track.Focusable()
	}

	alive := true
	ui.OnCleanup(func() { alive = false })

	var trackCanvas, thumbCanvas ui.Element
	repaintAll := func() {
		if trackCanvas.Valid() {
			trackCanvas.Repaint()
		}
		if thumbCanvas.Valid() {
			thumbCanvas.Repaint()
		}
	}

	ownDis := func() bool {
		return readExplicitDis() || (readDone() && !readBusy())
	}
	probe := attachDisabledProbe(track, true, ownDis, func(dis bool) {
		if dis {
			repaintAll()
		}
	})
	tokens = probe.Tokens()

	readDisabled := func() bool {
		return readExplicitDis() || probe.Get()
	}
	peekDisabled := func() bool {
		return ui.Untrack(readExplicitDis) || probe.Peek()
	}
	readUnavailable := func() bool {
		return readDisabled() || readBusy() || readDone()
	}

	// Set native Disabled for explicit Disabled, nil confirmed, or confirmed-done
	// (when not Busy, matching busyHitTarget separation so Busy keeps ancestor
	// Disabled detection via p.Disabled()).
	track.Disabled(func() bool {
		return readExplicitDis() || (readDone() && !readBusy())
	})

	attachBusyControl(track, readBusy, busyDyn, busyStatic, false, ui.KeyLeft, ui.KeyRight, ui.KeyHome, ui.KeyEnd)

	rtlReader := watchElementRTL(c, track, func(bool) { repaintAll() })
	inView := track.InView(ui.InViewOptions{})
	seenInView := inView.Peek()

	hoveredSig := ui.NewSignal(false).OwnedWrite()
	hoverProbe := attachHoverProbe(track, hoveredSig.Set, nil)

	initSig := peekSig()
	initDone := initSig != nil && initSig.Peek()
	initPos := float32(0)
	if initDone || ui.Untrack(readBusy) {
		initPos = 1
	}

	st := newSlideState(initSig, ui.Untrack(readTargetKey), initDone, initPos)

	schedDis := boolReaderFunc{
		get:  func() bool { return readExplicitDis() || readBusy() },
		peek: func() bool { return ui.Untrack(readExplicitDis) || ui.Untrack(readBusy) },
	}
	sched := mount.NewScheduler(track, mount.SchedulerOptions{Disabled: schedDis})
	ui.OnCleanup(sched.Close)

	track.Style(s.Dynamic(func() s.Attr {
		cur := s.CursorDefault
		if !readUnavailable() {
			if st.draggingSig.Get() {
				cur = s.CursorGrabbing
			} else {
				cur = s.CursorGrab
			}
		}
		return s.Of(
			s.Width(slideDefaultWidth),
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			s.Height(h),
			s.NoShrink(true),
			s.Radius(h/2),
			s.Cursor(cur),
		)
	}))

	ctrl := &slideController{
		c:               c,
		track:           track,
		hoverProbe:      hoverProbe,
		st:              st,
		sched:           sched,
		o:               o,
		h:               h,
		tokens:          tokens,
		reduced:         reduced,
		rtlReader:       rtlReader,
		inView:          inView,
		seenInView:      &seenInView,
		winHidden:       winHidden,
		winActive:       winActive,
		hoveredSig:      hoveredSig,
		probe:           probe,
		readSig:         readSig,
		readVariant:     readVariant,
		readThreshold:   readThreshold,
		readTargetKey:   readTargetKey,
		readExplicitDis: readExplicitDis,
		readDisabled:    readDisabled,
		peekDisabled:    peekDisabled,
		readBusy:        readBusy,
		readDone:        readDone,
		readUnavailable: readUnavailable,
		repaint:         repaintAll,
		alive:           &alive,
	}

	ctrl.attachInput()
	ctrl.attachMotionWatch()

	track.Children(func() {
		trackCanvas = ui.Box().
			Style(slideTrackCanvasStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
		paintutil.RepaintOnWindowState(trackCanvas)
		attachSlideTrackDraw(c, trackCanvas, ctrl, pace)
	})

	configureSlideAccessAndLabels(ctrl, readLabel)

	track.Children(func() {
		thumbCanvas = ui.Box().
			Style(slideThumbCanvasStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
		paintutil.RepaintOnWindowState(thumbCanvas)
		attachSlideThumbDrawOver(c, thumbCanvas, ctrl, pace, busyPace)
	})

	// Repaint track and thumb layers whenever live animated floats, icons, or
	// theme/focus/hover state update, keeping steady frames paint-only.
	type slidePaintSnap struct {
		tok           *theme.Tokens
		variant       SlideVariant
		done          bool
		busy          bool
		disabled      bool
		reduced       bool
		rtl           bool
		focusVisible  bool
		armed         bool
		visual        float32
		hover         float32
		armedBlend    float32
		icon          *ui.SVG
		armedIcon     *ui.SVG
		confirmedIcon *ui.SVG
	}
	paintWatchInit := false
	ui.Watch(func() slidePaintSnap {
		icon := o.Icon
		if o.IconFunc != nil {
			icon = o.IconFunc()
		}
		armedIcon := o.ArmedIcon
		if o.ArmedIconFunc != nil {
			armedIcon = o.ArmedIconFunc()
		}
		confirmedIcon := o.ConfirmedIcon
		if o.ConfirmedIconFunc != nil {
			confirmedIcon = o.ConfirmedIconFunc()
		}
		return slidePaintSnap{
			tok:           tokens.Get(),
			variant:       readVariant(),
			done:          readDone(),
			busy:          readBusy(),
			disabled:      readDisabled(),
			reduced:       reduced.Get(),
			rtl:           rtlReader.Get(),
			focusVisible:  track.FocusVisible(),
			armed:         st.armedSig.Get(),
			visual:        st.visualAnim.Get(),
			hover:         st.hoverAnim.Get(),
			armedBlend:    st.armedAnim.Get(),
			icon:          icon,
			armedIcon:     armedIcon,
			confirmedIcon: confirmedIcon,
		}
	}, func(_, _ slidePaintSnap) {
		if paintWatchInit {
			repaintAll()
		}
		paintWatchInit = true
	})

	return track
}
