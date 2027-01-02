package slideconfirm

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Variant selects the visual emphasis of Confirm.
// The zero value is Danger for irreversible destructive actions.
type Variant uint8

const (
	// Danger emphasizes destructive irreversible confirmations (default).
	Danger Variant = iota
	// Primary emphasizes critical non-destructive commits such as deployments.
	Primary
	// Neutral provides a high-contrast monochrome safety interlock.
	Neutral
)

// Options configures a deliberate horizontal slide-to-confirm control.
// The host owns confirmed and the underlying business action: OnConfirm runs once
// when a slide reaches the threshold and is released, or when confirmed via
// keyboard after arming. Moving more than one track height above or below the
// track cancels the drag. Reset confirmed to false after undo, failure, or to
// permit another confirmation. Confirm never auto-resets or simulates business
// completion.
// Disable via native Element.Disabled on the returned element or an ancestor
// container, and configure reduced motion via theme.WithReducedMotion.
type Options struct {
	// Variant selects Danger (default), Primary, or Neutral.
	Variant Variant
	// Size selects ControlSmall (48 DIP), ControlMedium (56 DIP, default), or ControlLarge (64 DIP).
	// ControlCompact and ControlMini map to ControlSmall.
	Size theme.ControlSize
	// Icon overrides the resting thumb glyph (defaults to directional double chevrons).
	Icon func() *ui.SVG
	// ArmedIcon overrides the thumb glyph once past the confirmation threshold
	// (defaults to icons.LockKeyholeOpen()).
	ArmedIcon func() *ui.SVG
	// ConfirmedIcon overrides the thumb glyph in the confirmed state
	// (defaults to icons.Check()).
	ConfirmedIcon func() *ui.SVG
	// ArmedLabel overrides the pointer-drag prompt shown while held past the
	// confirmation threshold.
	ArmedLabel prop.Text
	// KeyArmedLabel overrides the keyboard prompt shown once armed via arrow keys
	// or End (defaults to a localized Enter/Space confirmation prompt).
	KeyArmedLabel prop.Text
	// ConfirmedLabel overrides the label shown while confirmed is true.
	ConfirmedLabel prop.Text
	// BusyLabel overrides the label shown while Busy is true.
	BusyLabel prop.Text
	// Threshold overrides the normalized travel fraction in [0.55, 0.98] required
	// to arm confirmation (defaults to 0.88).
	Threshold float32
	// Busy reflects host-owned in-flight execution, blocks re-entry, and exposes
	// native accessibility busy semantics without claiming completion.
	Busy prop.Bool
	// OnConfirm runs once after confirmed becomes true while the control remains
	// mounted and enabled.
	OnConfirm func()
}

// Confirm builds a high-weight horizontal slide-to-confirm control.
// Dragging the handle across the track past the confirmation threshold and
// releasing sets confirmed to true and runs OnConfirm once. Releasing before
// the threshold springs smoothly back to rest. Keyboard users step forward with
// the logical forward arrow key or jump to the armed detent with End, then press
// Enter or Space to confirm. Moving more than one track height above or below
// the track cancels the drag. Escape, blur, hiding, disabling, Busy, or pointer
// cancellation ends an active gesture. A nil confirmed signal disables the control.
func Confirm[S ui.StringValue](confirmed *ui.Signal[bool], label S, o Options) ui.Element {
	readLabel, _, _ := readers.String(label)
	return mountSlideConfirm(confirmed, readLabel, o)
}

func mountSlideConfirm(confirmed *ui.Signal[bool], readLabel func() string, o Options) ui.Element {
	c := ui.Current()
	ui.Untrack(c.KeysDown)
	reduced := motion.Reduced()
	busyPace := motion.PaceOf(motion.CadenceAmbient)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	h := slideHeight(o.Size)
	threshold := resolveSlideThreshold(o.Threshold)

	readBusy := func() bool { return prop.ReadBool(o.Busy) }
	readDone := func() bool { return confirmed != nil && confirmed.Get() }

	// The public element owns layout, focus, Tab order and the slider role.
	// Leave its native Disabled binding to the caller. Internal lockout takes
	// the slider out of input and accessibility actions independently.
	track := ui.Box().Role(ui.RoleSlider).Focusable().FocusRing(false).DimDisabled(false).Style(
		s.Width(slideDefaultWidth), s.MinWidth(0), s.MaxWidth(s.Percent(100)),
		s.Height(h), s.NoShrink(true), s.Radius(h/2),
	)
	tokens := paintutil.ObserveTheme(track)
	effDis := buttonface.ObserveDisabled(track)
	readDisabled := func() bool { return confirmed == nil || effDis.Get() }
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
	initPos := float32(0)
	if (confirmed != nil && confirmed.Peek()) || readers.PeekBool(o.Busy) {
		initPos = 1
	}
	st := newSlideState(initPos)
	ctrl := &slideController{
		c: c, alive: true, track: track, st: st, o: o, h: h,
		confirmed: confirmed, threshold: threshold,
		pendingConfirm: ui.NewSignal(false).OwnedWrite(),
		tokens:         tokens, reduced: reduced, rtlReader: rtlReader,
		inView: inView, winHidden: winHidden, winActive: winActive,
		busyPace:     busyPace,
		readDisabled: readDisabled, readBusy: readBusy, readDone: readDone,
		readUnavailable: readUnavailable,
	}
	ctrl.palette = readers.MemoFunc(func() *slidePalette {
		tok := ctrl.tokens.Get()
		pal := resolveSlidePalette(tok, tok.Native, o.Variant, readDisabled(), readDone() && !readBusy())
		return &pal
	}, sameSlidePalette)
	ctrl.glyph = ui.NewMemo(func() *ui.SVG { return ctrl.icon() })
	ctrl.sched = mount.NewScheduler(track, mount.SchedulerOptions{Disabled: readers.Pair[bool]{
		Read:   readUnavailable,
		Sample: func() bool { return ui.Untrack(readUnavailable) },
	}})
	ui.OnCleanup(func() {
		ctrl.alive = false
		ctrl.confirmGen++
		ctrl.stopSpin()
		ctrl.pctLayout = nil
		ctrl.pctKey = slidePctShapeKey{}
	})
	ctrl.attachInput()
	ctrl.attachMotionWatch()
	paintutil.RepaintOnWindowState(rail)
	rail.Draw(func(p *ui.Painter, r ui.Rect) { ctrl.drawTrack(p, r) })
	configureSlideAccessAndLabels(track, ctrl, readLabel)
	track.Children(func() {
		ctrl.thumb = ui.Box().Style(s.Position(s.Absolute), s.Insets(0), s.ZIndex(2)).
			PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false).
			Draw(func(p *ui.Painter, r ui.Rect) { ctrl.drawThumb(p, r) })
		paintutil.RepaintOnWindowState(ctrl.thumb)
		if o.Busy != nil {
			ctrl.watchSpinVisibility()
		}
	})

	// The grip repaints independently for the busy arc. Motion updates use
	// the same two retained paint layers without rebuilding the labels.
	type slidePaintState struct {
		tokStamp                            uint64
		done, busy, disabled, reduced       bool
		rtl, focusVisible, armed, adjusting bool
		visual, hover, armedBlend, nudge    float32
		icon                                *ui.SVG
	}
	paintutil.RepaintOn(func() any {
		snap := slidePaintState{
			tokStamp: paintutil.TokenStamp(ctrl.tokens.Get()), done: readDone(), busy: readBusy(),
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
	}, rail, ctrl.thumb)
	return track
}
