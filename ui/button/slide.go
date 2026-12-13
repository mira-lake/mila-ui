package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	// (defaults to icons.LockKeyholeOpen()).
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
	// ReduceMotion suppresses spring bounce, handle nudges, detent impulse,
	// and orbital spin while keeping pointer dragging and keyboard confirmation
	// fully functional. System ReduceMotion is always respected.
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	// OnConfirm runs once after confirmed becomes true while the control remains
	// mounted and enabled.
	OnConfirm func()
}

// SlideConfirm builds a high-weight horizontal slide-to-confirm control.
// Dragging the handle across the track past the confirmation threshold and
// releasing sets confirmed to true and runs OnConfirm once. Releasing before
// the threshold springs smoothly back to rest. Keyboard users step forward with
// the logical forward arrow key or jump to the armed detent with End, then press
// Enter or Space to confirm; Escape, blur, hiding, disabling, Busy, pointer
// cancel, or changing the bound target cancels an active gesture.
// Passing a nil confirmed signal renders disabled safely.
func SlideConfirm[S ui.StringValue](confirmed *ui.Signal[bool], label S, o SlideConfirmOptions) ui.Element {
	readLabel, _, _ := readers.String(label)
	return mountSlideConfirm(confirmed, readLabel, o)
}

func mountSlideConfirm(confirmed *ui.Signal[bool], readLabel func() string, o SlideConfirmOptions) ui.Element {
	c := ui.Current()
	reduced := mount.LiveReduced(o.ReduceMotion, o.ReduceMotionFunc)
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
	readBusy := readers.False
	if o.BusyFunc != nil {
		readBusy = o.BusyFunc
	} else if o.Busy {
		readBusy = readers.True
	}
	readDone := func() bool {
		sig := readSig()
		return sig != nil && sig.Get()
	}

	// The public element owns layout, focus, Tab order and the slider role.
	// Leave its native Disabled binding to the caller. Internal lockout takes
	// the slider out of input and accessibility actions independently.
	track := ui.Box().Role(ui.RoleSlider).Focusable().FocusRing(false).DimDisabled(false).Style(
		s.Width(slideDefaultWidth), s.MinWidth(0), s.MaxWidth(s.Percent(100)),
		s.Height(h), s.NoShrink(true), s.Radius(h/2),
	)
	tokens := paintutil.ObserveTheme(track)
	inherited := disabledAfterLayout(track)
	readDisabled := func() bool { return readExplicitDis() || inherited() }
	readUnavailable := func() bool { return readDisabled() || readBusy() || readDone() }
	locked := ui.NewMemo(readUnavailable)
	track.Busy(readBusy).AccessDisabled(locked).IgnoreInput(locked)
	rtlReader := mount.WatchRTL(c, track)
	inView := track.InView(ui.InViewOptions{})
	attachSlideShield(track, locked, inView)
	var rail ui.Element
	track.Children(func() {
		rail = ui.Box().Style(paintutil.CanvasStyle).
			PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false)
	})
	initSig := ui.Untrack(readSig)
	initPos := float32(0)
	if (initSig != nil && initSig.Peek()) || ui.Untrack(readBusy) {
		initPos = 1
	}
	st := newSlideState(initSig, ui.Untrack(readTargetKey), initPos)
	ctrl := &slideController{
		c: c, track: track, st: st, o: o, h: h,
		tokens: tokens, reduced: reduced, rtlReader: rtlReader,
		inView: inView, winHidden: winHidden, winActive: winActive,
		busyPace: busyPace,
		readSig:  readSig, readVariant: readVariant, readThreshold: readThreshold,
		readTargetKey: readTargetKey, readExplicitDis: readExplicitDis,
		readDisabled: readDisabled, readBusy: readBusy, readDone: readDone,
		readUnavailable: readUnavailable,
	}
	ctrl.palette = readers.Memo(func() slidePalette {
		tok := ctrl.tokens.Get()
		return resolveSlidePalette(tok, tok.Native, readVariant(), readDisabled(), readDone() && !readBusy())
	})
	ctrl.glyph = ui.NewMemo(ctrl.icon)
	ctrl.sched = mount.NewScheduler(track, mount.SchedulerOptions{Disabled: readers.Pair[bool]{
		Read:   readUnavailable,
		Sample: func() bool { return ui.Untrack(readUnavailable) },
	}})
	ui.OnCleanup(ctrl.stopSpin)
	ctrl.attachInput()
	ctrl.attachMotionWatch()
	paintutil.RepaintOnWindowState(rail)
	rail.Draw(ctrl.drawTrack)
	configureSlideAccessAndLabels(track, ctrl, readLabel)
	track.Children(func() {
		ctrl.thumb = ui.Box().Style(s.Position(s.Absolute), s.Insets(0), s.ZIndex(2)).
			PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false).
			Draw(ctrl.drawThumb)
		paintutil.RepaintOnWindowState(ctrl.thumb)
		if o.Busy || o.BusyFunc != nil {
			ctrl.watchSpinVisibility()
		}
	})

	// The grip repaints independently for the busy arc. Motion updates use
	// the same two retained paint layers without rebuilding the labels.
	type slidePaintSnap struct {
		tok                                 *theme.Tokens
		variant                             SlideVariant
		done, busy, disabled, reduced       bool
		rtl, focusVisible, armed, adjusting bool
		visual, hover, armedBlend, nudge    float32
		icon                                *ui.SVG
	}
	readers.WatchSnapshot(func() slidePaintSnap {
		snap := slidePaintSnap{
			tok: ctrl.tokens.Get(), variant: readVariant(), done: readDone(), busy: readBusy(),
			disabled: readDisabled(), reduced: reduced.Get(), rtl: rtlReader.Get(),
			focusVisible: track.FocusVisible(), armed: st.armedSig.Get(),
			adjusting: st.draggingSig.Get() || st.keyModeSig.Get(),
			visual:    st.visualAnim.Get(), hover: st.hoverAnim.Get(), armedBlend: st.armedAnim.Get(),
			nudge: st.nudgeAnim.Get(),
		}
		if !snap.busy {
			snap.icon = ctrl.glyph.Get()
		}
		return snap
	}, func(_, _ slidePaintSnap) {
		rail.Repaint()
		ctrl.thumb.Repaint()
	})
	return track
}
