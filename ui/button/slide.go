package button

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	slideDefaultWidth     float32 = 336
	slideHeightSmall      float32 = 48
	slideHeightMedium     float32 = 56
	slideHeightLarge      float32 = 64
	slideTrackPad         float32 = 4
	slideDefaultThreshold float32 = 0.88
	slideMinThreshold     float32 = 0.55
	slideMaxThreshold     float32 = 0.98
	slideKeyboardStep     float32 = 0.25

	// Bespoke tactile safety-interlock timing constants:
	// - slideDetentDuration: crisp 110ms damped micro-kick when crossing the unlock detent.
	// - slideSweepDuration: 460ms one-shot directional specular sweep on fresh hover/focus entry.
	// - slideBusyFrameStep: 33ms (~30fps) paint-only tick for the docked orbital busy arc.
	slideDetentDuration = 110 * time.Millisecond
	slideSweepDuration  = 460 * time.Millisecond
	slideBusyFrameStep  = 33 * time.Millisecond
)

var (
	slideReturnSpring = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSpring, Bounce: 0.16, Precision: 0.002}}
	slideDockSpring   = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationFast, Bounce: 0.08, Precision: 0.002}}
	slideHoverSpring  = ui.Animation{Duration: theme.DurationFast, Ease: ui.EaseOut}
	slideArmedSpring  = ui.Animation{Duration: theme.DurationFast, Ease: ui.EaseOut}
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
	Size Size
	// Icon overrides the resting thumb glyph (defaults to directional double chevrons).
	Icon *ui.SVG
	// ArmedIcon overrides the thumb glyph once past the confirmation threshold
	// (defaults to icons.LockOpen()).
	ArmedIcon *ui.SVG
	// ConfirmedIcon overrides the thumb glyph in the confirmed state
	// (defaults to icons.Check()).
	ConfirmedIcon *ui.SVG
	// ArmedLabel overrides the prompt shown while held past the confirmation threshold.
	ArmedLabel string
	// ConfirmedLabel overrides the label shown while *confirmed is true.
	ConfirmedLabel string
	// BusyLabel overrides the label shown while Busy is true.
	BusyLabel string
	// Threshold overrides the normalized travel fraction in [0.55, 0.98] required
	// to arm confirmation (defaults to 0.88).
	Threshold float32
	// TargetKey identifies the business target bound to this control. Changing
	// TargetKey cancels any in-flight drag or keyboard arming immediately.
	TargetKey any
	// Disabled prevents pointer and keyboard interaction.
	Disabled bool
	// Busy reflects host-owned in-flight execution, blocks re-entry, and exposes
	// native accessibility busy semantics without claiming completion.
	Busy bool
	// ReduceMotion suppresses decorative shimmer, spring bounce, detent impulse,
	// and orbital spin while keeping pointer dragging and keyboard confirmation
	// fully functional. System ReduceMotion is always respected.
	ReduceMotion bool
	// OnConfirm runs once during the confirmation build after *confirmed becomes true.
	// Defer collection mutations to the host and never retain build-scoped elements.
	OnConfirm func()
}

type slideStateKey struct{}
type slideNaNSentinel struct{}

type slideState struct {
	initialized   bool
	lastConfirmed *bool
	lastTargetKey any

	dragging     bool
	dragProgress float32
	grabOffset   float32

	keyMode     bool
	keyProgress float32

	pendingConfirm bool
	wasArmed       bool
	wasWake        bool
	wasActive      bool
	wasDone        bool

	// Finite one-shot visual impulse timestamps (zero when idle).
	detentStart  time.Time
	confirmStart time.Time
	nudgeStart   time.Time
	sweepStart   time.Time

	// Last committed layout metrics for pointer hit-testing inside HandleInput.
	lastW   float32
	lastH   float32
	lastRTL bool
}

func (st *slideState) cancelGesture() {
	st.dragging = false
	st.dragProgress = 0
	st.grabOffset = 0
	st.keyMode = false
	st.keyProgress = 0
	st.pendingConfirm = false
	st.wasArmed = false
}

func (st *slideState) clearPulses() {
	st.detentStart = time.Time{}
	st.confirmStart = time.Time{}
	st.nudgeStart = time.Time{}
	st.sweepStart = time.Time{}
}

type slidePalette struct {
	trackTop      ui.Color
	trackMid      ui.Color
	trackBottom   ui.Color
	trackBorder   ui.Color
	trackBorderHi ui.Color
	railPattern   ui.Color
	railActive    ui.Color
	dockRing      ui.Color
	dockRingArmed ui.Color
	dockIcon      ui.Color
	wakeStart     ui.Color
	wakeMid       ui.Color
	wakeCrest     ui.Color
	wakeEdge      ui.Color
	restText      ui.Color
	activeText    ui.Color
	puckTop       ui.Color
	puckBottom    ui.Color
	puckArmedTop  ui.Color
	puckArmedBot  ui.Color
	puckBorder    ui.Color
	puckBorderArm ui.Color
	puckGlyph     ui.Color
	puckGlyphArm  ui.Color
	halo          ui.Color
	sheen         ui.Color
	shadow        ui.Color
	oled          bool
}

func resolveSlidePalette(tok theme.Tokens, variant SlideVariant, disabled bool) slidePalette {
	oled := tok.Mode == theme.AppearanceBlack
	dark := tok.Mode == theme.AppearanceDark

	if disabled {
		trackBg := tok.Disabled.Surface
		if oled {
			trackBg = tok.Surface.Canvas
		}
		return slidePalette{
			trackTop:      trackBg,
			trackMid:      trackBg,
			trackBottom:   trackBg,
			trackBorder:   tok.Disabled.Border,
			trackBorderHi: tok.Disabled.Border,
			railPattern:   trackBg.Mix(tok.Disabled.Border, 0.28),
			railActive:    tok.Disabled.Border,
			dockRing:      tok.Disabled.Border,
			dockRingArmed: tok.Disabled.Border,
			dockIcon:      tok.Disabled.Icon,
			wakeStart:     tok.Disabled.Surface,
			wakeMid:       tok.Disabled.Surface,
			wakeCrest:     tok.Disabled.Surface,
			wakeEdge:      tok.Disabled.Border,
			restText:      tok.Disabled.Text,
			activeText:    tok.Disabled.Text,
			puckTop:       tok.Surface.Base,
			puckBottom:    tok.Surface.Base,
			puckArmedTop:  tok.Surface.Base,
			puckArmedBot:  tok.Surface.Base,
			puckBorder:    tok.Disabled.Border,
			puckBorderArm: tok.Disabled.Border,
			puckGlyph:     tok.Disabled.Icon,
			puckGlyphArm:  tok.Disabled.Icon,
			oled:          oled,
		}
	}

	var tone theme.Tone
	var crestTint ui.Color
	switch variant {
	case SlidePrimary:
		tone = theme.Tone{
			Text:           tok.Text.Primary,
			Mark:           tok.Accent.Blue.Mark,
			Surface:        tok.Accent.Blue.Surface,
			SurfaceHover:   tok.Accent.Blue.SurfaceHover,
			SurfacePressed: tok.Accent.Blue.SurfacePressed,
			Border:         tok.Accent.Blue.Border,
			Fill:           tok.Action.Primary,
			FillHover:      tok.Action.PrimaryHover,
			FillPressed:    tok.Action.PrimaryPressed,
			OnFill:         tok.Action.OnPrimary,
		}
		crestTint = tok.Accent.Teal.Mark
	case SlideNeutral:
		neutralFill := tok.Surface.Inverse
		neutralOnFill := tok.Text.OnInverse
		neutralPressed := tok.Surface.Inverse.Mix(tok.Surface.Canvas, 0.10)
		if oled {
			// OLED Pure Black keeps Surface.Inverse black for dark tooltips;
			// invert against primary ink so the monochrome wake stays high-contrast.
			neutralFill = tok.Text.Primary
			neutralOnFill = tok.Surface.Canvas
			neutralPressed = tok.Text.Secondary
		}
		tone = theme.Tone{
			Text:           tok.Text.Primary,
			Mark:           tok.Progress.Active,
			Surface:        tok.Surface.Inset,
			SurfaceHover:   tok.Surface.Hover,
			SurfacePressed: tok.Surface.Pressed,
			Border:         tok.Border.Control,
			Fill:           neutralFill,
			FillHover:      neutralFill.Mix(tok.Progress.Active, 0.14),
			FillPressed:    neutralPressed,
			OnFill:         neutralOnFill,
		}
		crestTint = tok.Progress.Active
	default: // SlideDanger
		tone = tok.Status.Danger
		crestTint = tok.Accent.Amber.Mark
	}

	p := slidePalette{
		oled: oled,
	}

	switch {
	case oled:
		p.trackTop = tok.Surface.Canvas
		p.trackMid = tok.Surface.Canvas
		p.trackBottom = tok.Surface.Canvas
		p.trackBorder = tone.Border
		p.trackBorderHi = tone.Mark
		p.railPattern = tok.Surface.Canvas.Mix(tone.Border, 0.24)
		p.railActive = tone.Fill.Mix(tone.OnFill, 0.16)
		p.dockRing = tok.Surface.Canvas.Mix(tone.Border, 0.55)
		p.dockRingArmed = tone.Mark
		p.dockIcon = tok.Surface.Canvas.Mix(tone.Mark, 0.65)
		p.wakeStart = tone.FillPressed
		p.wakeMid = tone.Fill
		p.wakeCrest = tone.Fill.Mix(crestTint, 0.28)
		p.wakeEdge = tone.Mark
		if variant == SlideDanger {
			p.restText = tok.Action.DangerText
		} else {
			p.restText = tok.Text.Primary
		}
		p.activeText = tone.OnFill
		p.puckTop = tok.Surface.Canvas
		p.puckBottom = tok.Surface.Canvas
		p.puckArmedTop = tone.Fill
		p.puckArmedBot = tone.FillHover
		p.puckBorder = tone.Mark
		p.puckBorderArm = tone.OnFill
		p.puckGlyph = tone.Mark
		p.puckGlyphArm = tone.OnFill
		p.halo = tone.Mark
		p.sheen = tone.Mark
		p.shadow = ui.Transparent
	case dark:
		baseWell := tok.Surface.Inset
		if variant == SlideDanger {
			baseWell = tok.Surface.Inset.Mix(tone.FillPressed, 0.18)
		} else if variant == SlidePrimary {
			baseWell = tok.Surface.Inset.Mix(tone.FillPressed, 0.12)
		}
		p.trackTop = baseWell.Mix(tok.Surface.Scrim, 0.26)
		p.trackMid = baseWell
		p.trackBottom = baseWell.Mix(tok.Surface.Base, 0.34)
		p.trackBorder = tone.Border
		p.trackBorderHi = tone.Mark
		p.railPattern = baseWell.Mix(tone.Border, 0.20)
		p.railActive = tone.Fill.Mix(tone.OnFill, 0.16)
		p.dockRing = baseWell.Mix(tone.Border, 0.52)
		p.dockRingArmed = tone.Mark
		p.dockIcon = baseWell.Mix(tone.Mark, 0.62)
		p.wakeStart = tone.FillPressed
		p.wakeMid = tone.Fill
		p.wakeCrest = tone.Fill.Mix(crestTint, 0.26)
		p.wakeEdge = tone.Mark.Mix(tone.OnFill, 0.35)
		if variant == SlideDanger {
			p.restText = tok.Action.DangerText
		} else {
			p.restText = tok.Text.Secondary
		}
		p.activeText = tone.OnFill
		p.puckTop = tok.Surface.Raised.Mix(tok.Text.Primary, 0.10)
		p.puckBottom = tok.Surface.Base
		p.puckArmedTop = tone.Fill.Mix(crestTint, 0.14)
		p.puckArmedBot = tone.FillPressed
		p.puckBorder = tone.Border.Mix(tok.Border.Strong, 0.35)
		p.puckBorderArm = tone.Mark.Mix(tone.OnFill, 0.40)
		p.puckGlyph = tone.Mark
		if variant == SlideDanger {
			p.puckGlyph = tok.Action.DangerText
		} else if variant == SlideNeutral {
			p.puckGlyph = tok.Text.Primary
		}
		p.puckGlyphArm = tone.OnFill
		p.halo = tone.Mark
		p.sheen = tone.Mark.Mix(tok.Text.Primary, 0.35)
		p.shadow = tok.Shadow.Floating.Color
	default: // Moon Light
		baseWell := tok.Surface.Inset
		if variant == SlideDanger {
			baseWell = tok.Surface.Inset.Mix(tone.Fill, 0.06)
		} else if variant == SlidePrimary {
			baseWell = tok.Surface.Inset.Mix(tone.Fill, 0.05)
		}
		p.trackTop = baseWell.Mix(tok.Border.Base, 0.28)
		p.trackMid = baseWell
		p.trackBottom = baseWell.Mix(tok.Surface.Overlay, 0.42)
		p.trackBorder = tone.Border.Mix(tok.Border.Control, 0.35)
		p.trackBorderHi = tone.Fill
		p.railPattern = baseWell.Mix(tone.Fill, 0.08)
		p.railActive = tone.Fill.Mix(tone.OnFill, 0.16)
		p.dockRing = baseWell.Mix(tone.Fill, 0.28)
		p.dockRingArmed = tone.Fill
		p.dockIcon = baseWell.Mix(tone.Fill, 0.48)
		p.wakeStart = tone.FillPressed
		p.wakeMid = tone.Fill
		p.wakeCrest = tone.Fill.Mix(crestTint, 0.22)
		p.wakeEdge = tone.Fill.Mix(tone.OnFill, 0.40)
		if variant == SlideDanger {
			p.restText = tok.Action.DangerText
		} else {
			p.restText = tok.Text.Secondary
		}
		p.activeText = tone.OnFill
		p.puckTop = tok.Surface.Overlay
		p.puckBottom = tok.Surface.Raised.Mix(tok.Surface.Base, 0.30)
		p.puckArmedTop = tone.Fill
		p.puckArmedBot = tone.FillPressed
		p.puckBorder = tok.Border.Control.Mix(tone.Border, 0.40)
		p.puckBorderArm = tone.FillPressed
		p.puckGlyph = tone.Fill
		if variant == SlideNeutral {
			p.puckGlyph = tok.Text.Primary
		}
		p.puckGlyphArm = tone.OnFill
		p.halo = tone.Fill
		p.sheen = tok.Surface.Overlay
		p.shadow = tok.Shadow.Card.Color
	}

	return p
}

func slideHeight(size Size) float32 {
	switch size {
	case Small:
		return slideHeightSmall
	case Large:
		return slideHeightLarge
	default:
		return slideHeightMedium
	}
}

func resolveSlideThreshold(v float32) float32 {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v <= 0 {
		return slideDefaultThreshold
	}
	return min(max(v, slideMinThreshold), slideMaxThreshold)
}

func normalizeTargetKey(k any) any {
	if k != k {
		return slideNaNSentinel{}
	}
	return k
}

func slideThumbMetrics(trackW, trackH float32) (pad, thumbW, thumbH, span float32) {
	pad = slideTrackPad
	if trackH < 24 {
		pad = 2
	}
	thumbH = max(0, trackH-2*pad)
	thumbW = thumbH + 10
	if trackW > 0 {
		maxW := max(thumbH, trackW*0.42)
		if thumbW > maxW {
			thumbW = maxW
		}
		if thumbW > trackW-2*pad {
			thumbW = max(0, trackW-2*pad)
		}
	}
	span = max(0, trackW-2*pad-thumbW)
	return pad, thumbW, thumbH, span
}

func slideThumbX(trackX, trackW, pad, thumbW, span, progress float32, rtl bool) float32 {
	p := min(max(progress, 0), 1)
	if rtl {
		return trackX + trackW - pad - thumbW - span*p
	}
	return trackX + pad + span*p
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
	tok := theme.TokensFor(c.Theme())
	h := slideHeight(o.Size)
	threshold := resolveSlideThreshold(o.Threshold)
	rtl := c.Direction() == ui.RightToLeft
	targetKey := normalizeTargetKey(o.TargetKey)

	initiallyDone := confirmed != nil && *confirmed
	disabled := o.Disabled || confirmed == nil
	unavailable := disabled || o.Busy || initiallyDone

	track := ui.Box(c).
		Focusable().
		Width(slideDefaultWidth).MinWidth(0).MaxWidthPercent(100).
		Height(h).Shrink(0).
		Radius(h / 2).
		Disabled(unavailable).DimDisabled(false).
		Busy(o.Busy).
		FocusRing(false)

	// Re-read inherited disabled state after construction; Busy and confirmed
	// keep high-contrast visual legibility separately from explicit Disabled.
	inheritedDisabled := !unavailable && track.IsDisabled()
	if inheritedDisabled {
		disabled = true
		unavailable = true
	}

	st := ui.Local(track, slideStateKey{}, func() slideState { return slideState{} })
	now := c.Now()
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	hidden := c.WindowHidden() || !track.InView()

	// Cancel any active drag/arming if the host swaps the bound target or resets state.
	targetSwitched := false
	if !st.initialized {
		st.initialized = true
		st.lastConfirmed = confirmed
		st.lastTargetKey = targetKey
		st.wasDone = initiallyDone
		initPos := float32(0)
		if initiallyDone {
			initPos = 1
		}
		track.Jump("mila-slide-pos", initPos)
	} else if st.lastConfirmed != confirmed || st.lastTargetKey != targetKey {
		st.lastConfirmed = confirmed
		st.lastTargetKey = targetKey
		st.cancelGesture()
		st.clearPulses()
		targetSwitched = true
	}

	// Cancel active gestures immediately when unavailable, hidden, or focus leaves.
	if disabled || o.Busy || initiallyDone || hidden {
		st.cancelGesture()
		if disabled || hidden {
			st.clearPulses()
		}
	}
	if (st.dragging || st.keyMode) && !track.Focused() {
		st.cancelGesture()
	}

	// Keyboard confirmation path: logical forward arrow steps by 25%, End jumps
	// to the armed detent (not yet confirmed), Enter/Space commits once armed,
	// backward arrow / Home / Escape retreat or cancel. Auto-repeat is blocked.
	if !unavailable && !hidden {
		forwardKey, backKey := ui.KeyRight, ui.KeyLeft
		if rtl {
			forwardKey, backKey = ui.KeyLeft, ui.KeyRight
		}
		if track.Shortcut(0, forwardKey) && !c.ShortcutRepeated() && !st.dragging {
			st.keyMode = true
			st.keyProgress = min(1, st.keyProgress+slideKeyboardStep)
		}
		if track.Shortcut(0, backKey) && !c.ShortcutRepeated() && !st.dragging {
			if st.keyProgress <= slideKeyboardStep {
				st.keyProgress = 0
				st.keyMode = false
			} else {
				st.keyProgress = max(0, st.keyProgress-slideKeyboardStep)
			}
		}
		if track.Shortcut(0, ui.KeyEnd) && !c.ShortcutRepeated() && !st.dragging {
			st.keyMode = true
			st.keyProgress = 1
		}
		if track.Shortcut(0, ui.KeyHome) && !c.ShortcutRepeated() && !st.dragging {
			st.keyProgress = 0
			st.keyMode = false
		}
		for _, commitKey := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
			if track.Shortcut(0, commitKey) && !c.ShortcutRepeated() && !st.dragging {
				if st.keyMode && st.keyProgress >= threshold {
					st.pendingConfirm = true
					st.keyMode = false
					st.keyProgress = 1
				} else if !reduced {
					st.nudgeStart = now
				}
			}
		}
	}

	// Commit pending confirmation once during the build pass with fresh host closures.
	fired := false
	if st.pendingConfirm {
		st.pendingConfirm = false
		if !disabled && !o.Busy && !hidden && confirmed != nil && !*confirmed {
			*confirmed = true
			fired = true
			st.dragging = false
			st.keyMode = false
			st.wasArmed = false
			if !reduced {
				st.confirmStart = now
			}
			if o.OnConfirm != nil {
				o.OnConfirm()
			}
		}
	}

	done := confirmed != nil && *confirmed
	if done {
		unavailable = true
		track.Disabled(true)
	}
	if !done && st.wasDone {
		// Host reset confirmed from true back to false: clear confirmation pulse
		// and let the puck smoothly spring home.
		st.confirmStart = time.Time{}
		st.cancelGesture()
	}
	st.wasDone = done

	// Capture committed layout geometry for accurate pointer hit-testing.
	lb := track.LayoutBounds()
	if lb.W > 0 && lb.H > 0 {
		st.lastW, st.lastH = lb.W, lb.H
	}
	st.lastRTL = rtl

	// Observe Escape even when a host shortcut also listens for it.
	services := c.Services()
	track.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEscape {
			if st.dragging || st.keyMode || st.keyProgress > 0 {
				st.cancelGesture()
				services.Invalidate()
			}
		}
	})

	// Native pointer capture and 1:1 horizontal thumb dragging.
	track.HandleInput(func(ev ui.InputEvent) bool {
		if disabled || o.Busy || done {
			return false
		}
		w, hh := st.lastW, st.lastH
		if w <= 0 || hh <= 0 {
			w, hh = slideDefaultWidth, h
		}
		pad, thumbW, _, span := slideThumbMetrics(w, hh)
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button != 0 || span <= 0 {
				return false
			}
			// Only start a drag when pressing on the thumb handle (with a
			// comfortable 10-DIP leading apron). Clicking the destination end
			// nudges the handle instead of teleporting or confirming.
			curP := float32(0)
			if st.keyMode {
				curP = st.keyProgress
			}
			tx := slideThumbX(0, w, pad, thumbW, span, curP, st.lastRTL)
			const apron = float32(10)
			hitLo, hitHi := tx-pad, tx+thumbW+apron
			if st.lastRTL {
				hitLo, hitHi = tx-apron, tx+thumbW+pad
			}
			if ev.X < hitLo || ev.X > hitHi {
				if !reduced {
					st.nudgeStart = ev.Time
				}
				return true
			}
			st.dragging = true
			st.keyMode = false
			st.keyProgress = 0
			st.dragProgress = curP
			st.grabOffset = ev.X - tx
			st.nudgeStart = time.Time{}
			return true

		case ui.InputPointerMove:
			if !st.dragging || span <= 0 {
				return false
			}
			targetX := ev.X - st.grabOffset
			var raw float32
			if st.lastRTL {
				homeX := w - pad - thumbW
				raw = (homeX - targetX) / span
			} else {
				raw = (targetX - pad) / span
			}
			st.dragProgress = min(max(raw, 0), 1)
			return true

		case ui.InputPointerUp:
			if !st.dragging {
				return false
			}
			if !ev.Canceled && st.dragProgress >= threshold {
				st.pendingConfirm = true
			}
			st.dragging = false
			st.dragProgress = 0
			st.grabOffset = 0
			return true
		}
		return false
	})

	// Cursor feedback reflects direct grabability.
	if !unavailable {
		if st.dragging {
			track.Cursor(ui.CursorGrabbing)
		} else {
			track.Cursor(ui.CursorGrab)
		}
	} else {
		track.Cursor(ui.CursorDefault)
	}

	// Determine logical raw progress and visual docked target.
	rawProgress := float32(0)
	switch {
	case done || o.Busy:
		rawProgress = 1
	case st.dragging:
		rawProgress = st.dragProgress
	case st.keyMode:
		rawProgress = st.keyProgress
	}
	armed := !done && !disabled && !o.Busy && rawProgress >= threshold

	// Fire the crisp threshold detent micro-impulse when crossing into armed.
	if armed && !st.wasArmed && !reduced && !hidden {
		st.detentStart = now
	}
	st.wasArmed = armed

	// Trigger a single finite light-wave sweep on fresh hover or focus entry at
	// rest, never immediately after releasing an aborted drag or keyboard step.
	activeNow := st.dragging || st.keyMode || rawProgress > 0
	wake := !unavailable && !hidden && !activeNow && (track.Hovered() || track.FocusVisible())
	if wake && !st.wasWake && !st.wasActive && !reduced {
		st.sweepStart = now
	}
	if !st.sweepStart.IsZero() && (!wake || activeNow || unavailable || hidden || reduced || now.Sub(st.sweepStart) >= slideSweepDuration) {
		st.sweepStart = time.Time{}
	}
	st.wasWake = wake
	st.wasActive = activeNow

	// Visual target applies subtle magnetic docking once past the threshold.
	visualTarget := rawProgress
	if armed || done || o.Busy {
		visualTarget = 1
	}

	var visualProgress float32
	switch {
	case targetSwitched || reduced || hidden:
		visualProgress = track.Jump("mila-slide-pos", visualTarget)
	case st.dragging && !armed:
		// 1:1 zero-lag direct tracking while dragging below the detent.
		visualProgress = track.Jump("mila-slide-pos", visualTarget)
	case st.dragging && armed:
		// Smooth magnetic pull into the destination cradle upon crossing threshold.
		visualProgress = track.AnimateTo("mila-slide-pos", visualTarget, slideDockSpring)
	case done || o.Busy || st.keyMode || fired:
		visualProgress = track.AnimateTo("mila-slide-pos", visualTarget, slideDockSpring)
	default:
		// Elastic damped spring return when released early or reset by host.
		visualProgress = track.AnimateTo("mila-slide-pos", 0, slideReturnSpring)
	}
	visualProgress = min(max(visualProgress, 0), 1)

	hoverTarget := float32(0)
	if !unavailable && (track.Hovered() || track.FocusVisible() || st.dragging) {
		hoverTarget = 1
	}
	armedTarget := float32(0)
	if armed || done || o.Busy {
		armedTarget = 1
	}
	var hoverBlend, armedBlend float32
	if reduced || hidden || targetSwitched {
		hoverBlend = track.Jump("mila-slide-hover", hoverTarget)
		armedBlend = track.Jump("mila-slide-armed", armedTarget)
	} else {
		hoverBlend = track.AnimateTo("mila-slide-hover", hoverTarget, slideHoverSpring)
		armedBlend = track.AnimateTo("mila-slide-armed", armedTarget, slideArmedSpring)
	}

	// Resolve localized labels and native accessibility semantics.
	armedLabel := o.ArmedLabel
	if armedLabel == "" {
		if st.keyMode {
			armedLabel = i18n.Text(c, "slideConfirmKeyArmed", nil)
		} else {
			armedLabel = i18n.Text(c, "slideConfirmArmed", nil)
		}
	}
	confirmedLabel := o.ConfirmedLabel
	if confirmedLabel == "" {
		confirmedLabel = i18n.Text(c, "slideConfirmConfirmed", nil)
	}
	busyLabel := o.BusyLabel
	if busyLabel == "" {
		busyLabel = i18n.Text(c, "slideConfirmBusy", nil)
	}

	accessLabel := label
	if o.Busy {
		accessLabel = busyLabel
	} else if done {
		accessLabel = confirmedLabel
	}
	pct := math.Round(float64(rawProgress) * 100)
	track.Role(ui.RoleSlider).
		Range(0, 100, pct).
		Step(float64(slideKeyboardStep * 100)).
		Label(accessLabel).
		Description(i18n.Text(c, "slideConfirmHint", nil))

	pal := resolveSlidePalette(tok, o.Variant, disabled)

	// Text corridor padding keeps resting text optically centered between the
	// home puck and destination lock receiver, and active/confirmed text cleanly
	// centered in the filled wake without colliding with the docked puck.
	_, nominalThumbW, _, _ := slideThumbMetrics(slideDefaultWidth, h)
	corridorPad := slideTrackPad + nominalThumbW + 12
	restEndPad := float32(46)
	activeStartPad := float32(18)

	restAlpha := float32(1)
	restShift := float32(0)
	if done || o.Busy {
		restAlpha = 0
	} else if reduced {
		if armed {
			restAlpha = 0
		}
	} else {
		fade := min(max((visualProgress-0.02)/0.22, 0), 1)
		restAlpha = 1 - fade*fade*(3-2*fade)
		dir := float32(1)
		if rtl {
			dir = -1
		}
		restShift = dir * fade * 8
	}

	activeText := armedLabel
	if o.Busy {
		activeText = busyLabel
	} else if done {
		activeText = confirmedLabel
	}
	activeAlpha := float32(0)
	if o.Busy || done {
		activeAlpha = 1
	} else if armed {
		if reduced {
			activeAlpha = 1
		} else {
			// Reveal armed label once the puck has cleared the active text corridor.
			clearT := min(max((visualProgress-0.78)/0.18, 0), 1)
			activeAlpha = max(armedBlend*clearT, 0.01)
		}
	}

	fontSize := theme.FontBody
	if o.Size == Small {
		fontSize = theme.FontLabel
	}

	track.Children(func() {
		ui.Grid(c).Columns(1).Fill().MinWidth(0).
			PassThrough().IgnoreInput(true).Unselectable().AccessHidden(true).
			Children(func() {
				// Resting prompt corridor (clears home puck and destination lock emblem).
				restRow := ui.Row(c).ColumnStart(1).RowStart(1).Fill().MinWidth(0).
					PaddingStart(corridorPad).PaddingEnd(restEndPad).
					AlignItems(ui.Center).Justify(ui.Center).
					Opacity(restAlpha)
				if restShift != 0 {
					restRow.Translate(restShift, 0)
				}
				restRow.Children(func() {
					ui.Text(c, label).FontSize(fontSize).FontWeight(600).
						TextColor(pal.restText).MinWidth(0).SingleLine().Ellipsis("…").
						AccessHidden(true)
				})

				// Armed / Confirmed / Busy prompt corridor (padded clear of docked puck).
				if activeAlpha > 0.005 {
					ui.Row(c).ColumnStart(1).RowStart(1).Fill().MinWidth(0).
						PaddingStart(activeStartPad).PaddingEnd(corridorPad).
						AlignItems(ui.Center).Justify(ui.Center).
						Opacity(activeAlpha).
						Children(func() {
							ui.Text(c, activeText).FontSize(fontSize).FontWeight(600).
								TextColor(pal.activeText).MinWidth(0).SingleLine().Ellipsis("…").
								AccessHidden(true)
						})
				}
			})
	})

	// Capture paint snapshots so Draw and DrawOver never mutate build state.
	isDanger := o.Variant == SlideDanger
	focused := track.FocusVisible() && !disabled
	busy := o.Busy
	dragging := st.dragging
	detentStart := st.detentStart
	confirmStart := st.confirmStart
	nudgeStart := st.nudgeStart
	sweepStart := st.sweepStart

	restIcon := o.Icon
	if restIcon == nil {
		if rtl {
			restIcon = icons.ChevronsLeft()
		} else {
			restIcon = icons.ChevronsRight()
		}
	}
	armedIcon := o.ArmedIcon
	if armedIcon == nil {
		armedIcon = icons.LockOpen()
	}
	confirmedIcon := o.ConfirmedIcon
	if confirmedIcon == nil {
		confirmedIcon = icons.Check()
	}

	// Layer 1: Machined track housing, architectural rail markings, docking cradle,
	// liquid energy wake, radial puck aura, and one-shot hover/focus shimmer sweep.
	track.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 || !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		trackR := r.H / 2
		pad, thumbW, thumbH, span := slideThumbMetrics(r.W, r.H)
		innerR := max(0, trackR-pad)
		pNow := p.Now()

		// Compute one-shot directional nudge offset when user clicks empty track.
		nudgeOffset := float32(0)
		if !reduced && !nudgeStart.IsZero() && visualProgress < 0.05 {
			elapsed := pNow.Sub(nudgeStart)
			if elapsed >= 0 && elapsed < theme.DurationSlow {
				t := float32(elapsed) / float32(theme.DurationSlow)
				dir := float32(1)
				if rtl {
					dir = -1
				}
				nudgeOffset = dir * 7.5 * float32(math.Sin(float64(t)*math.Pi)) * (1 - t*0.35)
				p.AnimationFrame()
			}
		}

		// Compute crisp threshold detent micro-impulse.
		detentKick := float32(0)
		detentRing := float32(0)
		if !reduced && !detentStart.IsZero() {
			elapsed := pNow.Sub(detentStart)
			if elapsed >= 0 && elapsed < slideDetentDuration {
				t := float32(elapsed) / float32(slideDetentDuration)
				dir := float32(1)
				if rtl {
					dir = -1
				}
				detentKick = dir * 2.5 * float32(math.Sin(float64(t)*2.5*math.Pi)*math.Exp(-3.2*float64(t)))
				detentRing = t
				p.AnimationFrame()
			}
		}

		thumbX := slideThumbX(r.X, r.W, pad, thumbW, span, visualProgress, rtl) + nudgeOffset + detentKick
		thumbCX := thumbX + thumbW/2
		thumbCY := r.Y + r.H/2

		p.Clip(r, trackR, func() {
			// Smooth concave machined channel well.
			if pal.oled {
				p.Fill(r, pal.trackTop, trackR)
			} else {
				p.FillGradient(r, ui.LinearGradient{
					Angle: 180,
					Stops: []ui.GradientStop{
						{At: 0.00, Color: pal.trackTop},
						{At: 0.24, Color: pal.trackMid},
						{At: 0.80, Color: pal.trackMid},
						{At: 1.00, Color: pal.trackBottom},
					},
				}, trackR)
			}

			// Etched floor pattern: crisp 45-degree diagonal hazard stripes for
			// Danger, precision Vernier micrometer ticks for Primary/Neutral.
			paintSlideRailFloor(p, r, pad, thumbW, span, threshold, pal.railPattern, isDanger, rtl)

			// Jewel-like destination lock receiver centered cleanly in the endcap.
			dockX := slideThumbX(r.X, r.W, pad, thumbW, span, 1, rtl)
			dockCX := dockX + thumbW/2
			dockCY := r.Y + r.H/2
			if visualProgress < 0.92 && !done && !busy {
				receiverD := min(float32(28), thumbH*0.58)
				receiverRect := ui.Rect{
					X: dockCX - receiverD/2,
					Y: dockCY - receiverD/2,
					W: receiverD,
					H: receiverD,
				}
				dockFade := min(max((0.92-visualProgress)/0.20, 0), 1)
				ringCol := pal.dockRing.Mix(pal.dockRingArmed, max(armedBlend, hoverBlend*0.45))
				p.Stroke(receiverRect, ringCol.Alpha(dockFade), receiverD/2, 1.15)
				iconSize := receiverD * 0.46
				iconRect := ui.Rect{
					X: dockCX - iconSize/2,
					Y: dockCY - iconSize/2,
					W: iconSize,
					H: iconSize,
				}
				p.Icon(icons.Lock(), iconRect, pal.dockIcon.Alpha(dockFade))
			}

			// Liquid energy wake filling seamlessly from start behind the puck.
			wakeVisible := visualProgress > 0.005 || done || busy
			if wakeVisible {
				var wakeRect ui.Rect
				if rtl {
					wakeLeft := max(r.X+pad, thumbX)
					wakeRight := r.X + r.W - pad
					wakeRect = ui.Rect{X: wakeLeft, Y: r.Y + pad, W: max(0, wakeRight-wakeLeft), H: thumbH}
				} else {
					wakeLeft := r.X + pad
					wakeRight := min(r.X+r.W-pad, thumbX+thumbW)
					wakeRect = ui.Rect{X: wakeLeft, Y: r.Y + pad, W: max(0, wakeRight-wakeLeft), H: thumbH}
				}
				if wakeRect.W > 0 {
					angle := float32(90)
					if rtl {
						angle = 270
					}
					crest := pal.wakeCrest.Mix(pal.wakeMid, armedBlend*0.45)
					p.Clip(wakeRect, innerR, func() {
						p.FillGradient(wakeRect, ui.LinearGradient{
							Angle: angle,
							Stops: []ui.GradientStop{
								{At: 0.00, Color: pal.wakeStart},
								{At: 0.62, Color: pal.wakeMid},
								{At: 1.00, Color: crest},
							},
						}, 0)
						// Illuminated etched markings inside the charged energy rail.
						paintSlideRailFloor(p, r, pad, thumbW, span, threshold, pal.railActive, isDanger, rtl)
					})
					// Crisp energy rim along the wake capsule.
					p.Stroke(wakeRect, pal.wakeEdge.Alpha(min(1, 0.35+0.65*visualProgress)), innerR, 1)
				}
			}

			// One-shot luminous confirmation surge painted BEHIND text so labels stay crisp.
			if !reduced && !confirmStart.IsZero() && done {
				elapsed := pNow.Sub(confirmStart)
				if elapsed >= 0 && elapsed < theme.DurationSpring {
					t := float32(elapsed) / float32(theme.DurationSpring)
					flash := (1 - t) * (1 - t) * 0.24
					p.Fill(r, pal.activeText.Alpha(flash), trackR)
					p.AnimationFrame()
				}
			}

			// Dynamic radial energy aura radiating around the puck while active.
			haloIntensity := max(hoverBlend*0.24, visualProgress*0.65+armedBlend*0.28)
			if !reduced && !disabled && pal.halo.A > 0 && haloIntensity > 0.02 {
				haloR := thumbH * 0.90
				haloBox := ui.Rect{
					X: thumbCX - haloR,
					Y: thumbCY - haloR,
					W: haloR * 2,
					H: haloR * 2,
				}
				p.FillRadialGradient(haloBox, ui.RadialGradient{
					Center: ui.Point{X: 0.5, Y: 0.5},
					Radius: haloR,
					Stops: []ui.GradientStop{
						{At: 0, Color: pal.halo.Alpha(haloIntensity * 0.30)},
						{At: 1, Color: ui.Transparent},
					},
				}, 0)
			}

			// One-shot hover/focus directional specular shimmer sweep guiding drag direction.
			if !reduced && !disabled && !sweepStart.IsZero() && visualProgress < 0.05 && pal.sheen.A > 0 {
				elapsed := pNow.Sub(sweepStart)
				if elapsed >= 0 && elapsed < slideSweepDuration {
					t := float32(elapsed) / float32(slideSweepDuration)
					eased := 1 - (1-t)*(1-t)*(1-t)
					bandW := max(48, r.W*0.32)
					travel := r.W + bandW
					sx := r.X - bandW + travel*eased
					if rtl {
						sx = r.X + r.W - travel*eased
					}
					env := float32(math.Sin(float64(t) * math.Pi))
					sheenRect := ui.Rect{X: sx, Y: r.Y, W: bandW, H: r.H}
					p.FillGradient(sheenRect, ui.LinearGradient{
						Angle: 90,
						Stops: []ui.GradientStop{
							{At: 0.0, Color: ui.Transparent},
							{At: 0.5, Color: pal.sheen.Alpha(env * 0.20)},
							{At: 1.0, Color: ui.Transparent},
						},
					}, 0)
					p.AnimationFrame()
				}
			}

			// Expanding detent lock ring pulse on crossing threshold.
			if detentRing > 0 && detentRing < 1 && pal.dockRingArmed.A > 0 {
				expand := detentRing * 10
				ringD := min(float32(28), thumbH*0.58) + 2*expand
				pulseRect := ui.Rect{
					X: dockCX - ringD/2,
					Y: dockCY - ringD/2,
					W: ringD,
					H: ringD,
				}
				p.Stroke(pulseRect, pal.dockRingArmed.Alpha((1-detentRing)*0.75), ringD/2, 2*(1-detentRing)+0.5)
			}
		})

		// Outer precision housing border intensifies smoothly with hover & progress.
		borderMix := max(hoverBlend*0.45, max(visualProgress*0.85, armedBlend))
		outerBorder := pal.trackBorder.Mix(pal.trackBorderHi, borderMix)
		borderW := theme.BorderWidthBase
		if pal.oled && (dragging || armed || done) {
			borderW = 1.5
		}
		p.Stroke(r, outerBorder, trackR, borderW)
	})

	// Layer 3: Sculpted machined thumb puck painted ABOVE the fading track labels,
	// plus confirmation shockwave, orbital busy arc, and keyboard focus ring.
	track.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 || !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		trackR := r.H / 2
		pad, thumbW, thumbH, span := slideThumbMetrics(r.W, r.H)
		innerR := max(0, trackR-pad)
		pNow := p.Now()

		// Recompute the same synchronized nudge and detent micro-impulse.
		nudgeOffset := float32(0)
		if !reduced && !nudgeStart.IsZero() && visualProgress < 0.05 {
			elapsed := pNow.Sub(nudgeStart)
			if elapsed >= 0 && elapsed < theme.DurationSlow {
				t := float32(elapsed) / float32(theme.DurationSlow)
				dir := float32(1)
				if rtl {
					dir = -1
				}
				nudgeOffset = dir * 7.5 * float32(math.Sin(float64(t)*math.Pi)) * (1 - t*0.35)
				p.AnimationFrame()
			}
		}
		detentKick := float32(0)
		detentPop := float32(0)
		if !reduced && !detentStart.IsZero() {
			elapsed := pNow.Sub(detentStart)
			if elapsed >= 0 && elapsed < slideDetentDuration {
				t := float32(elapsed) / float32(slideDetentDuration)
				dir := float32(1)
				if rtl {
					dir = -1
				}
				detentKick = dir * 2.5 * float32(math.Sin(float64(t)*2.5*math.Pi)*math.Exp(-3.2*float64(t)))
				detentPop = 0.055 * float32(math.Sin(float64(t)*math.Pi))
				p.AnimationFrame()
			}
		}

		thumbX := slideThumbX(r.X, r.W, pad, thumbW, span, visualProgress, rtl) + nudgeOffset + detentKick
		thumbRect := ui.Rect{X: thumbX, Y: r.Y + pad, W: thumbW, H: thumbH}
		thumbCX := thumbRect.X + thumbRect.W/2
		thumbCY := thumbRect.Y + thumbRect.H/2

		// Subtle physical compression on grab + subtle detent swell when armed.
		puckScale := float32(1) + detentPop
		if !reduced {
			if dragging && !armed {
				puckScale *= 0.965
			} else if armed {
				puckScale *= 1.03
			} else if hoverBlend > 0.01 {
				puckScale *= 1 + 0.015*hoverBlend
			}
		}

		p.Transform(ui.Scaling(puckScale, puckScale), thumbCX, thumbCY, func() {
			// Direct puck elevation shadow separates the sculpted stadium thumb
			// physically above the recessed rail in Light and Dark (omitted in OLED).
			if pal.shadow.A > 0 {
				p.Shadow(thumbRect, innerR, 0, 2, 8, 0, pal.shadow)
			}

			// Sculpted anodized thumb body transitions smoothly into armed/confirmed saturation.
			puckTop := pal.puckTop.Mix(pal.puckArmedTop, armedBlend)
			puckBot := pal.puckBottom.Mix(pal.puckArmedBot, armedBlend)
			puckEdge := pal.puckBorder.Mix(pal.puckBorderArm, armedBlend)
			if pal.oled && armedBlend < 0.05 {
				p.Fill(thumbRect, puckTop, innerR)
			} else {
				p.FillGradient(thumbRect, ui.LinearGradient{
					From:  puckTop,
					To:    puckBot,
					Angle: 180,
				}, innerR)
			}
			edgeW := theme.BorderWidthBase
			if pal.oled {
				edgeW = 1.5
			}
			p.Stroke(thumbRect, puckEdge, innerR, edgeW)

			// Subtle inner rim catch-light inside the sculpted puck (Light/Dark only).
			if !pal.oled && !disabled {
				bevelRect := ui.Rect{
					X: thumbRect.X + 1.5,
					Y: thumbRect.Y + 1.5,
					W: max(0, thumbRect.W-3),
					H: max(0, thumbRect.H-3),
				}
				bevelAlpha := float32(0.18) * (1 - 0.35*armedBlend)
				p.Stroke(bevelRect, pal.sheen.Alpha(bevelAlpha), max(0, innerR-1.5), 1)
			}

			// Puck foreground glyph: directional chevrons -> LockOpen -> Check / Busy orbital.
			glyphSize := min(float32(20), thumbH*0.44)
			glyphColor := pal.puckGlyph.Mix(pal.puckGlyphArm, armedBlend)
			glyphNudge := float32(0)
			if !reduced && !done && !busy && !armed {
				dir := float32(1)
				if rtl {
					dir = -1
				}
				glyphNudge = dir * (hoverBlend*1.6 + min(visualProgress, 0.5)*2.0)
			}
			glyphRect := ui.Rect{
				X: thumbCX - glyphSize/2 + glyphNudge,
				Y: thumbCY - glyphSize/2,
				W: glyphSize,
				H: glyphSize,
			}
			switch {
			case busy:
				// Paint-only orbital progress arc inside the docked puck; static under ReduceMotion.
				paintSlideBusyOrbital(p, thumbCX, thumbCY, glyphSize*0.52, glyphColor, pNow, reduced)
			case done:
				p.Icon(confirmedIcon, glyphRect, glyphColor)
			case armed:
				p.Icon(armedIcon, glyphRect, glyphColor)
			default:
				p.Icon(restIcon, glyphRect, glyphColor)
			}
		})

		// High-visibility keyboard focus ring around the full capsule.
		if focused {
			tok.PaintFocusRing(p, r, trackR, false)
		}
	})

	return track
}

func paintSlideRailFloor(
	p *ui.Painter,
	r ui.Rect,
	pad, thumbW, span, threshold float32,
	ink ui.Color,
	hazard, rtl bool,
) {
	if r.W <= 0 || r.H <= 0 || ink.A == 0 {
		return
	}
	if hazard {
		// True 45-degree diagonal hazard ribbons painted via anti-aliased paths
		// (Painter.Line is axis-aligned).
		const pitch = float32(18)
		const stripeW = float32(5.5)
		yTop := r.Y
		yBot := r.Y + r.H
		slant := r.H * 0.62
		var path ui.Path
		for x := r.X - slant - pitch; x < r.X+r.W+slant+pitch; x += pitch {
			if rtl {
				path.MoveTo(x, yTop)
				path.LineTo(x+stripeW, yTop)
				path.LineTo(x+stripeW-slant, yBot)
				path.LineTo(x-slant, yBot)
				path.Close()
			} else {
				path.MoveTo(x, yTop)
				path.LineTo(x+stripeW, yTop)
				path.LineTo(x+stripeW+slant, yBot)
				path.LineTo(x+slant, yBot)
				path.Close()
			}
		}
		p.FillPath(&path, ink)
		return
	}

	// Precision Vernier micrometer ticks with a distinct threshold detent notch.
	const tickPitch = float32(8)
	startX := r.X + pad + thumbW*0.5
	endX := r.X + r.W - pad - thumbW*0.5
	if endX <= startX {
		return
	}
	detentX := startX + span*threshold
	if rtl {
		detentX = endX - span*threshold
	}
	bottomY := r.Y + r.H - pad - 2
	for idx, x := 0, startX; x <= endX+0.5; idx, x = idx+1, x+tickPitch {
		tickH := float32(4)
		w := float32(1)
		if idx%4 == 0 {
			tickH = 7
			w = 1.25
		}
		p.Line(x, bottomY-tickH, x, bottomY, w, ink)
	}
	// Precision threshold gate tick on both top and bottom walls.
	topY := r.Y + pad + 2
	p.Line(detentX, topY, detentX, topY+6, 1.5, ink)
	p.Line(detentX, bottomY-8, detentX, bottomY, 1.5, ink)
}

func paintSlideBusyOrbital(p *ui.Painter, cx, cy, radius float32, color ui.Color, now time.Time, reduced bool) {
	if radius <= 1 {
		return
	}
	ringRect := ui.Rect{X: cx - radius, Y: cy - radius, W: radius * 2, H: radius * 2}
	if reduced {
		p.StrokeDashed(ringRect, color, radius, 2)
		return
	}
	// Paint-driven rotation advances at ~30fps only while visible, with zero view rebuilds.
	const turnMs = 960
	ms := int(now.UnixMilli() % turnMs)
	if ms < 0 {
		ms += turnMs
	}
	startAngle := float64(ms) / float64(turnMs) * 2 * math.Pi
	const sweep = 1.45 * math.Pi
	const segs = 18
	var path ui.Path
	for i := 0; i <= segs; i++ {
		ang := startAngle + sweep*float64(i)/float64(segs)
		px := cx + radius*float32(math.Cos(ang))
		py := cy + radius*float32(math.Sin(ang))
		if i == 0 {
			path.MoveTo(px, py)
		} else {
			path.LineTo(px, py)
		}
	}
	p.StrokePath(&path, 2.2, color)
	p.After(slideBusyFrameStep)
}
