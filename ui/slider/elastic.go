package slider

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/sliderface"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ElasticSliderOptions configures a segmented horizontal slider. Color defaults
// to the theme's foreground when nil or returning an unset color. Step follows
// Options' scale contract. Disable the slider by chaining Disabled on the
// returned element or an ancestor; reduced motion follows
// theme.WithReducedMotion.
type ElasticSliderOptions struct {
	// Label supplies the accessible name for the segmented slider control.
	Label prop.Text
	// Step sets the discrete step interval; zero selects continuous adjustment.
	Step float64
	// Color optionally supplies a live fill color for the active ticks and
	// indicator. Nil or an unset s.Color defaults to the theme's foreground.
	Color func() s.Color
	// Slim uses finer, more closely spaced ticks without shrinking the hit area.
	Slim bool
	// Segments overrides the tick count when positive (clamped to 12..64).
	// Zero selects the default density for standard (48) or Slim (56) mode.
	// Narrow layouts reduce drawn density automatically to keep gaps distinct.
	Segments int
	// OnChange reports each user value change, including pointer previews.
	OnChange func()
	// OnCommit reports a changed value once on primary pointer release, or
	// immediately after a keyboard or accessibility edit. When supplied,
	// canceling or retiring the control discards an unfinished pointer preview.
	OnCommit func()
	// OnCancel reports when an active pointer drag preview is aborted and
	// rolled back to its drag-start value before commit (via Escape, pointer
	// cancel, press outside, disabling, hiding, window hide, or unmount/remount).
	// It applies only when OnCommit is also configured; without OnCommit, live
	// drag edits are not tracked as uncommitted previews. It never fires on a
	// normal commit, when the value did not change from drag start, or when a
	// newer external host write replaced the preview before abort.
	OnCancel func()
}

var (
	elasticWaveFollow = ui.Animation{Spring: ui.SpringOptions{Duration: 190 * time.Millisecond, Bounce: .06, Precision: .005}}
	elasticWaveRest   = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0, Precision: .005}}
	elasticPullSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: .18, Precision: .05}}
)

// ElasticSlider sets a caller-owned value with a segmented horizontal track,
// RoleSlider accessibility, keyboard stepping, and pointer rubber-band drag.
// A tall value indicator divides filled ticks from quiet unfilled ticks while
// swept ticks gently lift and settle one by one, pointer hover adds a specular
// wave, and dragging past either end stretches smoothly without extending the
// numeric range. The returned element is the focusable slider control.
func ElasticSlider(value *ui.Signal[float64], lo, hi float64, o ElasticSliderOptions) ui.Element {
	c := ui.Current()
	checkSliderBoundsValues(lo, hi, o.Step, nil)

	valSig := value
	if valSig == nil {
		valSig = ui.NewSignal(lo).OwnedWrite()
	}
	reduced := motion.Reduced()
	pace := motion.PaceOf(motion.CadenceInteractive)
	segments := slidercore.ElasticResolveSegments(o.Slim, o.Segments)
	metrics := slidercore.ElasticPresetMetrics(o.Slim)
	accStep := accessStepFor(lo, hi, o.Step)

	escapeScopeSig := ui.NewSignal(false).OwnedWrite()
	var retireDrag func(abortCommit bool)
	var activeDrag bool

	el := ui.Box().
		Focusable().
		Role(ui.RoleSlider).
		Orientation(ui.Horizontal).
		FocusRing(false).
		DimDisabled(false).
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Height(48),
		)

	// Conditional window Escape shortcut active only while dragging with
	// non-text focus (such as a KeepFocus drag when a button holds focus).
	el.Children(func() {
		ui.Show(func() bool {
			if !escapeScopeSig.Get() {
				return false
			}
			// Recheck the current editor before shortcut matching.
			_ = c.KeysDown()
			return !c.FocusTakesText()
		}, func() {
			ui.Shortcut(0, ui.KeyEscape, func() {
				if activeDrag && !c.FocusTakesText() {
					retireDrag(true)
				}
			})
		})
	})

	sliderface.BindPropLabel(el, o.Label)
	if o.OnChange != nil {
		el.OnChange(o.OnChange)
	}

	baseTokens := theme.TokensOf()
	tokens := paintutil.ObserveTheme(el)
	disReader, isDisabled := sliderface.ObserveControlDisabled(el)
	pacer := mount.NewFramePacer(c, el)
	var prepareWake func(userEdited, canceled bool)
	rtlReader := mount.WatchRTL(c, el, func(bool) {
		if prepareWake != nil {
			prepareWake(false, false)
		}
		el.Repaint()
	})
	gate := overlay.TrackAvailability(el, disReader, nil)
	canAct := func() bool { return gate.Peek().CanAct() && !isDisabled() }
	paintutil.RepaintOnWindowState(el)

	bloomAnim := ui.NewAnimated(0, elasticWaveFollow)
	holdAnim := ui.NewAnimated(0, elasticWaveFollow)
	pullAnim := ui.NewAnimated(0, elasticPullSpring)

	var (
		wake                 slidercore.ElasticWake
		commitState          elasticCommitState
		dragKeepFocusVisible bool
		hasLastOwnWrite      bool
		lastOwnWrite         float64

		lastPointer = slidercore.VisualFraction(valSig.Peek(), lo, hi, rtlReader.Peek())
		rawPull     float32
	)

	hoveredSig := ui.NewSignal(false).OwnedWrite()

	isStill := func() bool { return reduced.Peek() || isDisabled() || !gate.Peek().CanAnimate() }

	curAt := func() float32 {
		return slidercore.VisualFraction(valSig.Peek(), lo, hi, rtlReader.Peek())
	}

	syncAnims := func() {
		still := isStill()
		allowed := canAct()
		pressed := activeDrag && allowed
		over := hoveredSig.Peek() && allowed
		follow := over || pressed

		if still {
			rawPull = 0
			pacer.Cancel()
			paintutil.Snap(bloomAnim, 0)
			paintutil.Snap(holdAnim, 0)
			paintutil.Snap(pullAnim, 0)
			lastPointer = curAt()
			if a := gate.Peek(); !a.Hidden && a.InView {
				el.Repaint()
			}
			return
		}

		waveAnim := elasticWaveRest
		if follow {
			waveAnim = elasticWaveFollow
		}
		bloomTarget := float32(0)
		if follow {
			bloomTarget = 1
		}
		holdTarget := float32(0)
		if pressed {
			holdTarget = 1
		}
		if bloomAnim.Target() != bloomTarget {
			bloomAnim.Animate(bloomTarget, waveAnim)
		}
		if holdAnim.Target() != holdTarget {
			holdAnim.Animate(holdTarget, waveAnim)
		}
		if pressed {
			if pullAnim.Peek() != rawPull || !ui.Untrack(pullAnim.Settled) {
				pullAnim.Jump(rawPull)
			}
		} else {
			rawPull = 0
			if pullAnim.Target() != 0 {
				pullAnim.Animate(0, elasticPullSpring)
			}
		}
		el.Repaint()
	}

	// Pure-paint repaint trigger for spring channels.
	springInit := false
	readers.WatchFunc(func() uint64 {
		_ = bloomAnim.Get()
		_ = holdAnim.Get()
		_ = pullAnim.Get()
		return 0
	}, func(_, _ uint64) {
		if bloomAnim.Peek() <= 0.001 && !hoveredSig.Peek() && !activeDrag {
			lastPointer = curAt()
		}
		if springInit {
			el.Repaint()
		}
		springInit = true
	}, nil)

	prepareWake = func(userEdited, canceled bool) {
		pressed := activeDrag && canAct()
		still := isStill()
		if still {
			pacer.Cancel()
		}
		wake.Prepare(c.Now(), segments, rtlReader.Peek(), userEdited, pressed, canceled, still, curAt())
	}

	retireDrag = func(abortCommit bool) {
		wasDragging := activeDrag
		activeDrag = false
		dragKeepFocusVisible = false
		rawPull = 0
		if escapeScopeSig.Peek() {
			escapeScopeSig.Set(false)
		}
		if abortCommit {
			if restored, restoredVal := commitState.abort(o.OnCancel); restored {
				lastOwnWrite = restoredVal
				hasLastOwnWrite = true
			}
		}
		if wasDragging {
			prepareWake(false, abortCommit)
		}
		syncAnims()
	}

	applyUserValue := func(next float64, isPointer bool) bool {
		cur := valSig.Peek()
		if slidercore.SameFloat(cur, next) {
			return false
		}
		lastOwnWrite = next
		hasLastOwnWrite = true
		valSig.Set(next)
		if isPointer {
			commitState.preview(next)
		}
		el.SetChanged()
		return slidercore.SameFloat(valSig.Peek(), next)
	}

	updatePointerCoords := func(lx float32, pressed bool) {
		w := el.LayoutBounds().W
		if w > 0 {
			lastPointer = max(float32(0), min(float32(1), lx/w))
			if pressed && !isStill() {
				rawPull = slidercore.ElasticRubberBandPull(lx, w)
			} else {
				rawPull = 0
			}
		} else {
			rawPull = 0
		}
	}

	hoverProbe := paintutil.HoverLayer(el, 0, func(in bool) {
		hoveredSig.Set(in)
		syncAnims()
	}, nil)

	// Keep OnPointerMove on el so callers chaining OnPointerMove continue to
	// receive events instead of an inner layer terminating move tracking.
	el.OnPointerMove(func(x, _ float32) {
		if !canAct() {
			return
		}
		if hoveredSig.Peek() || activeDrag {
			updatePointerCoords(x, activeDrag)
			syncAnims()
		}
	})

	// Observe pointer-down on the internal hover layer before native setFocus
	// clears FocusVisible so a keyboard-focused elastic slider preserves its
	// focus ring across pulls without occupying el's own ObserveInput slot.
	if hoverProbe.Valid() {
		mount.ObserveInput(hoverProbe, func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerDown && ev.Button == 0 && !isDisabled() {
				dragKeepFocusVisible = ui.Untrack(el.FocusVisible)
			}
		})
	}

	el.OnFocus(func(in bool) {
		if !in {
			dragKeepFocusVisible = false
			if activeDrag {
				// Losing focus mid-drag (e.g. SurfaceBlur) cancels the press and
				// discards any uncommitted preview.
				retireDrag(true)
			}
		}
		el.Repaint()
	})

	markSelfPress := watchOtherPress(el, func() {
		if activeDrag {
			retireDrag(true)
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		if activeDrag && hasLastOwnWrite && !slidercore.SameFloat(valSig.Peek(), lastOwnWrite) {
			retireDrag(true)
		}
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				if activeDrag {
					retireDrag(true)
				}
				return
			}
			if !canAct() {
				return
			}
			markSelfPress()
			activeDrag = true
			escapeScopeSig.Set(true)
			if o.OnCommit != nil {
				commitState.begin(valSig, valSig.Peek())
			} else {
				commitState.clear()
			}
			lx, _, _ := sliderface.PointerLocal(el, ev)
			next := valueAtTrackX(lx, el.LayoutBounds().W, 0, rtlReader.Peek(), lo, hi, o.Step)
			applyUserValue(next, true)
			updatePointerCoords(lx, true)
			prepareWake(true, false)
			syncAnims()
		case ui.PointerMove:
			if ev.Button != 0 {
				// Non-primary drags must not edit or pull, and moving outside
				// the bounds while holding a secondary button clears hover.
				r := el.LayoutBounds()
				lx, ly, ok := sliderface.PointerLocal(el, ev)
				inside := ok && lx >= 0 && lx <= r.W && ly >= 0 && ly <= r.H
				if hoveredSig.Peek() != inside {
					hoveredSig.Set(inside)
					syncAnims()
				}
				return
			}
			if !activeDrag {
				return
			}
			a := gate.Peek()
			if isDisabled() || a.Disabled || a.Hidden || !a.InView || a.Unpainted {
				retireDrag(true)
				return
			}
			// A window switch pauses the preview. Only its owner can end it.
			if a.Inactive {
				return
			}
			lx, _, _ := sliderface.PointerLocal(el, ev)
			next := valueAtTrackX(lx, el.LayoutBounds().W, 0, rtlReader.Peek(), lo, hi, o.Step)
			applyUserValue(next, true)
			updatePointerCoords(lx, true)
			prepareWake(true, false)
			syncAnims()
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			if !activeDrag {
				return
			}
			valid := canAct()
			if valid {
				lx, _, _ := sliderface.PointerLocal(el, ev)
				next := valueAtTrackX(lx, el.LayoutBounds().W, 0, rtlReader.Peek(), lo, hi, o.Step)
				applyUserValue(next, true)
				updatePointerCoords(lx, false)
			}
			activeDrag = false
			dragKeepFocusVisible = false
			rawPull = 0
			if escapeScopeSig.Peek() {
				escapeScopeSig.Set(false)
			}
			if valid && commitState.release(valSig.Peek()) {
				if o.OnCommit != nil {
					o.OnCommit()
				}
			} else if !valid {
				if restored, restoredVal := commitState.abort(o.OnCancel); restored {
					lastOwnWrite = restoredVal
					hasLastOwnWrite = true
				}
			}
			prepareWake(false, !valid)
			syncAnims()
		case ui.PointerCancel:
			retireDrag(true)
		}
	})

	el.OnKey(func(ev ui.KeyEvent) bool {
		if !canAct() {
			return false
		}
		if ev.Key == ui.KeyEscape && ev.Mods == 0 && activeDrag {
			retireDrag(true)
			return true
		}
		if ev.Mods != 0 {
			return false
		}
		action, ok := sliderface.KeyAction(ev.Key, rtlReader.Peek())
		if !ok {
			return false
		}
		if next, changed := singleApplyKey(valSig.Peek(), lo, hi, o.Step, action); changed {
			// A key at the limit leaves the pointer responsible for release.
			if activeDrag {
				retireDrag(false)
				commitState.clear()
			}
			accepted := applyUserValue(next, false)
			prepareWake(accepted, false)
			if accepted && o.OnCommit != nil {
				o.OnCommit()
			}
			syncAnims()
		}
		return true
	})

	// Watch external host writes (nil equality handles same-batch rejection).
	readers.WatchFunc(valSig.Get, func(val, _ float64) {
		if activeDrag && hasLastOwnWrite && !slidercore.SameFloat(val, lastOwnWrite) {
			// External host assignment supersedes held drag without rolling
			// back the host's newer value or firing OnCancel/OnCommit.
			retireDrag(true)
			prepareWake(false, false)
		} else if !activeDrag && (!hasLastOwnWrite || !slidercore.SameFloat(val, lastOwnWrite)) {
			// Quiet external sync: update indicator without launching wake frames.
			prepareWake(false, false)
		}
		lastOwnWrite = val
		hasLastOwnWrite = true
		el.Range(lo, hi, finiteRangeNow(val, lo, hi))
		el.Step(accStep)
		el.Repaint()
	}, nil)

	// A pending color must not suspend drag cancellation or motion updates.
	// Draw the last successful sample, initially the theme fallback.
	var fill s.Color
	if o.Color != nil {
		var next s.Color
		mounting := true
		readers.Watch(func() bool {
			_ = tokens.Get() // Also track the theme for constant getters.
			next = o.Color()
			return next == fill
		}, func() {
			if next == fill {
				return
			}
			fill = next
			if !mounting {
				if a := gate.Peek(); a.InView && !a.Hidden {
					el.Repaint()
				}
			}
		})
		mounting = false
	}

	// Watch interruptions, reduced motion, window activity, and theme changes.
	type appearance struct {
		stamp                                                uint64
		disabled, hidden, active, reduced, rtl, focusVisible bool
	}
	type environment struct {
		appearance
		inView, beforeLayout bool
	}
	var cur, prev environment
	initialized := false
	readers.Watch(func() bool {
		a := gate.Get()
		cur = environment{
			appearance: appearance{
				stamp:    paintutil.TokenStamp(tokens.Get()),
				disabled: a.Disabled, hidden: a.Hidden, active: !a.Inactive,
				reduced: reduced.Get(), rtl: rtlReader.Get(), focusVisible: el.FocusVisible(),
			},
			inView: a.InView, beforeLayout: a.BeforeLayout,
		}
		return cur == prev
	}, func() {
		first := !initialized
		onlyInitialInView := prev.beforeLayout && cur.inView && cur.appearance == prev.appearance && !activeDrag && !hoveredSig.Peek()
		prev, initialized = cur, true
		// Losing active appearance alone preserves the unfinished preview.
		cut := cur.disabled || cur.hidden || (!cur.inView && !cur.beforeLayout)
		if cut && activeDrag {
			retireDrag(true)
			return
		}
		if cut || cur.reduced || !cur.active {
			pacer.Cancel()
			prepareWake(false, false)
		}
		if !first && !onlyInitialInView {
			syncAnims()
		}
	})

	ui.OnCleanup(func() {
		if activeDrag || commitState.sig != nil {
			activeDrag = false
			dragKeepFocusVisible = false
			commitState.abort(o.OnCancel)
		}
	})

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 || gate.Peek().Hidden || !paintutil.VisibleOverlap(r, p.Visible()) {
			pacer.Cancel()
			return
		}
		drawDis := p.Disabled()
		tok := paintutil.PaintTokens(baseTokens.Peek(), p.Theme())
		pal := themerecipe.ElasticSliderPalette(tok, p.Theme(), fill, drawDis)
		focus := tok.Focus
		focus.Ring = paintutil.Color(p.Theme(), focus.Ring)
		focus.Halo = paintutil.Color(p.Theme(), focus.Halo)

		rtl := rtlReader.Peek()
		at := slidercore.VisualFraction(valSig.Peek(), lo, hi, rtl)

		wa := !gate.Peek().Inactive
		paintActive := paintutil.PaintActive(c, r, p.Visible())
		drawStill := reduced.Peek() || drawDis || !paintActive

		drawBloom, drawHold, drawPull := bloomAnim.Peek(), holdAnim.Peek(), pullAnim.Peek()
		drawFocused := (ui.Untrack(el.FocusVisible) || (activeDrag && dragKeepFocusVisible)) && !drawDis && wa
		if drawDis || reduced.Peek() || !wa {
			drawBloom, drawHold, drawPull = 0, 0, 0
			if drawDis || !wa {
				drawFocused = false
			}
		}

		var barBuf [slidercore.ElasticMaxSegments]slidercore.ElasticBar
		frame, bars := slidercore.ComputeElasticFrame(slidercore.ElasticFrameInput{
			Now:      p.Now(),
			Rect:     sliderface.ToCoreRect(r),
			Segments: segments,
			Metrics:  metrics,
			At:       at,
			Pointer:  lastPointer,
			Bloom:    drawBloom,
			Hold:     drawHold,
			Pull:     drawPull,
			RTL:      rtl,
			Disabled: drawDis,
			Still:    drawStill,
		}, &wake, barBuf[:0])
		if !frame.Valid {
			return
		}
		if frame.Animating {
			pacer.Request(p, pace.Peek())
		} else {
			pacer.Cancel()
		}

		for _, bar := range bars {
			unfilledInk := pal.QuietInk.Mix(pal.NeighborInk, .30*bar.RestCrest)
			if bar.UnfilledGlow > 0 && !drawDis {
				unfilledInk = unfilledInk.Mix(pal.WaveHighlight, min(1, bar.UnfilledGlow)*.70)
			}
			filledInk := pal.FilledBase.Mix(pal.Active, min(1, bar.RestCrest*.65+bar.FilledGlow))
			ink := unfilledInk.Mix(filledInk, bar.LitFrac)
			if bar.Alpha < 1 {
				ink = ink.Alpha(bar.Alpha)
			}
			p.Fill(sliderface.FromCoreRect(bar.Rect), ink, bar.Rounding)
		}
		p.Fill(sliderface.FromCoreRect(frame.MarkerRect), pal.Active, frame.MarkerRadius)
		if drawFocused {
			sliderface.PaintFocus(p, sliderface.FromCoreRect(frame.FocusRect), 0, focus)
		}
	})

	return el
}
