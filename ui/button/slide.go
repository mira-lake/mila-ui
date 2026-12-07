package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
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
// after arming. Reset *confirmed to false after undo, failure, or to permit another
// confirmation; SlideConfirm never auto-resets or simulates business completion.
type SlideConfirmOptions struct {
	// Variant selects SlideDanger (default), SlidePrimary, or SlideNeutral.
	Variant SlideVariant
	// Size selects Small (48 DIP), Medium (56 DIP, default), or Large (64 DIP).
	// Compact and Mini map to Small.
	Size Size
	// Icon overrides the resting thumb glyph (defaults to directional double chevrons).
	Icon *ui.SVG
	// ArmedIcon overrides the thumb glyph once past the confirmation threshold
	// (defaults to icons.LockOpen()).
	ArmedIcon *ui.SVG
	// ConfirmedIcon overrides the thumb glyph in the confirmed state
	// (defaults to icons.Check()).
	ConfirmedIcon *ui.SVG
	// ArmedLabel overrides the pointer-drag prompt shown while held past the
	// confirmation threshold.
	ArmedLabel string
	// KeyArmedLabel overrides the keyboard prompt shown once armed via arrow keys
	// or End (defaults to a localized Enter/Space confirmation prompt).
	KeyArmedLabel string
	// ConfirmedLabel overrides the label shown while *confirmed is true.
	ConfirmedLabel string
	// BusyLabel overrides the label shown while Busy is true.
	BusyLabel string
	// Threshold overrides the normalized travel fraction in [0.55, 0.98] required
	// to arm confirmation (defaults to 0.88).
	Threshold float32
	// TargetKey identifies the stable business target bound to this control.
	// Changing TargetKey cancels any in-flight drag or keyboard arming immediately.
	TargetKey string
	// Disabled prevents pointer and keyboard interaction.
	Disabled bool
	// Busy reflects host-owned in-flight execution, blocks re-entry, and exposes
	// native accessibility busy semantics without claiming completion.
	Busy bool
	// ReduceMotion suppresses decorative shimmer, spring bounce, detent impulse,
	// and orbital spin while keeping pointer dragging and keyboard confirmation
	// fully functional. System ReduceMotion is always respected.
	ReduceMotion bool
	// OnConfirm runs once in the action phase when the completed tree permits
	// confirmation, after *confirmed becomes true.
	// Defer collection mutations to the host and never retain build-scoped elements.
	OnConfirm func()
}

// SlideConfirm builds a high-weight horizontal slide-to-confirm control.
// Dragging the handle across the track past the confirmation threshold and
// releasing sets *confirmed to true and runs OnConfirm once. Releasing before
// the threshold springs smoothly back to rest. Keyboard users step forward with
// the logical forward arrow key or jump to the armed detent with End, then press
// Enter or Space to confirm; Escape, blur, hiding, disabling, Busy, pointer
// cancel, or changing the bound target cancels an active gesture.
// Keep confirmed with the original object and window; a nil pointer renders
// disabled safely. Set c.Key before construction.
func SlideConfirm(c *ui.Context, confirmed *bool, label string, o SlideConfirmOptions) ui.Element {
	tok := theme.TokensOf(c)
	h := slideHeight(o.Size)
	threshold := resolveSlideThreshold(o.Threshold)
	rtl := c.Direction() == ui.RightToLeft

	initiallyDone := confirmed != nil && *confirmed
	track := ui.Box(c).
		Width(slideDefaultWidth).MinWidth(0).MaxWidthPercent(100).
		Height(h).Shrink(0).
		Radius(h / 2).
		DimDisabled(false).
		Busy(o.Busy).
		FocusRing(false)

	disabled := o.Disabled || confirmed == nil || track.IsDisabled()
	unavailable := disabled || o.Busy || initiallyDone
	track.Disabled(o.Disabled || confirmed == nil || initiallyDone && !o.Busy)
	var availability *buttonAvailability
	if o.Busy {
		busyHitTarget(c, track)
		availability = watchButton(c, track)
	} else {
		track.Focusable()
	}

	st := ui.Local(track, slideStateKey{}, func() slideState { return slideState{} })
	now := c.Now()
	reduced := motion.Reduced(c, o.ReduceMotion)
	hidden := c.WindowHidden() || !track.InView()

	targetSwitched := reconcileSlideIdentity(track, st, confirmed, o.TargetKey, disabled, o.Busy, initiallyDone, hidden)
	handleSlideKeyboard(c, track, st, threshold, rtl, unavailable, hidden, reduced, now)
	done := commitSlideConfirm(c, track, st, confirmed, o, disabled, hidden, reduced, now)
	if done {
		unavailable = true
	}

	attachSlideInput(c, track, st, h, threshold, disabled, o.Busy, done, unavailable, rtl, reduced)
	still := reduced || disabled || !c.WindowActive() || availability != nil && availability.disabled
	frame := sampleSlideMotion(track, st, threshold, disabled, o.Busy, done, unavailable, hidden, still, targetSwitched || st.snapToRest, now)
	st.snapToRest = false

	pal := resolveSlidePalette(tok, o.Variant, disabled, done && !o.Busy)
	configureSlideAccessAndLabels(c, track, tok, pal, label, o, frame, h, rtl, done, reduced, st.keyMode)

	var pace, busyPace motion.FramePace
	if !still && !hidden && (!st.detentStart.IsZero() || !st.confirmStart.IsZero() || !st.nudgeStart.IsZero() || !st.sweepStart.IsZero()) {
		pace = motion.PaceOf(c, motion.CadenceInteractive)
	}
	if !still && !hidden && o.Busy {
		busyPace = motion.PaceOf(c, motion.CadenceAmbient)
	}
	snap := slidePaintSnapshot{
		pal:            pal,
		pace:           pace,
		busyPace:       busyPace,
		isDanger:       o.Variant == SlideDanger && !(done && !o.Busy && !disabled),
		rtl:            rtl,
		disabled:       disabled,
		busy:           o.Busy,
		done:           done,
		armed:          frame.armed,
		dragging:       st.dragging,
		reduced:        still || hidden,
		focused:        track.FocusVisible() && !disabled && !o.Busy,
		threshold:      threshold,
		visualProgress: frame.visualProgress,
		hoverBlend:     frame.hoverBlend,
		armedBlend:     frame.armedBlend,
		detentStart:    st.detentStart,
		confirmStart:   st.confirmStart,
		nudgeStart:     st.nudgeStart,
		sweepStart:     st.sweepStart,
		restIcon:       resolveSlideRestIcon(o.Icon, rtl),
		armedIcon:      resolveSlideIcon(o.ArmedIcon, icons.LockOpen()),
		confirmedIcon:  resolveSlideIcon(o.ConfirmedIcon, icons.Check()),
	}
	attachSlideTrackDraw(track, snap)
	attachSlideThumbDrawOver(c, track, tok, snap, availability)
	return track
}
