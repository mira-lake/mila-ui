package slider

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ElasticSliderOptions configures a segmented horizontal slider. Color defaults
// to the theme's foreground. Step follows Options' scale contract. Reactive
// *Func fields take precedence over their static counterparts.
type ElasticSliderOptions struct {
	Label     string
	LabelFunc func() string
	Step      float64
	StepFunc  func() float64
	Color     s.Color
	ColorFunc func() s.Color
	// Slim uses finer, more closely spaced ticks without shrinking the hit area.
	Slim     bool
	SlimFunc func() bool
	// Segments overrides the tick count when positive (clamped to 12..64).
	// Zero selects the default density for standard (48) or Slim (56) mode.
	// Narrow layouts reduce drawn density automatically to keep gaps distinct.
	Segments         int
	SegmentsFunc     func() int
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	// OnChange reports each user value change, including pointer previews.
	OnChange func()
	// OnCommit reports a changed value once on primary pointer release, or
	// immediately after a keyboard or accessibility edit. When supplied,
	// canceling or retiring the control discards an unfinished pointer preview.
	OnCommit     func()
	OnCommitFunc func() func()
	// OnCancel reports when an active pointer drag preview is aborted before
	// commit (via pointer cancel, disabling, hiding, bound-signal replacement,
	// or unmount). It never fires on normal commit or when the value did not
	// change from drag start.
	OnCancel     func()
	OnCancelFunc func() func()
	// ValueFunc optionally returns the live value signal across owner swaps.
	ValueFunc func() *ui.Signal[float64]
	// MinFunc and MaxFunc optionally supply reactive scale bounds.
	MinFunc func() float64
	MaxFunc func() float64
}

var (
	elasticWaveFollow = ui.Animation{Spring: ui.SpringOptions{Duration: 190 * time.Millisecond, Bounce: .06, Precision: .005}}
	elasticWaveRest   = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0, Precision: .005}}
	elasticPullSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: .18, Precision: .05}}
)

func elasticQuietColor(tok *theme.Tokens, native *ui.Theme) s.Color {
	ctrl := paintutil.Color(native, tok.Border.Control)
	if tok.HighContrast {
		return ctrl
	}
	if tok.Traits.StrokeElevation {
		return paintutil.Color(native, tok.Border.Subtle).Mix(ctrl, .50)
	}
	return ctrl
}

type elasticPalette struct {
	quietInk      s.Color
	neighborInk   s.Color
	filledBase    s.Color
	active        s.Color
	waveHighlight s.Color
}

func resolveElasticPalette(tok *theme.Tokens, native *ui.Theme, custom s.Color, disabled bool) elasticPalette {
	if tok == nil {
		tok = theme.TokensPtrFor(native)
	}
	primary := paintutil.Color(native, tok.Text.Primary)
	canvas := paintutil.Color(native, tok.Surface.Canvas)
	disIcon := paintutil.Color(native, tok.Disabled.Icon)
	quietInk := elasticQuietColor(tok, native)
	neighborInk := quietInk.Mix(primary, .30)

	customColor := custom.IsSet()
	active := paintutil.Color(native, custom)
	if !customColor {
		active = primary
	}
	// Keep filled ticks unmistakably distinct from quiet unfilled ticks while
	// leaving luminous headroom for the value indicator and hover wave crest.
	filledBase := quietInk.Mix(active, .82)
	if customColor {
		filledBase = quietInk.Mix(active, .86)
	}
	// Unfilled ticks catch a neutral specular highlight under the pointer so
	// the wave stays lively without leaking custom accent hue past the marker.
	waveHighlight := primary
	if disabled {
		active = disIcon
		// Derive the disabled ramp monotonically from canvas toward Disabled.Icon
		// so empty neighbors never appear brighter than filled ticks on any theme.
		quietInk = canvas.Mix(active, .38)
		neighborInk = quietInk.Mix(active, .28)
		filledBase = quietInk.Mix(active, .72)
		waveHighlight = active
	}
	return elasticPalette{
		quietInk:      quietInk,
		neighborInk:   neighborInk,
		filledBase:    filledBase,
		active:        active,
		waveHighlight: waveHighlight,
	}
}

// ElasticSlider sets a caller-owned value with a segmented horizontal track,
// RoleSlider accessibility, keyboard stepping, and pointer rubber-band drag.
// A tall value indicator divides filled ticks from quiet unfilled ticks while
// swept ticks gently lift and settle one by one, pointer hover adds a specular
// wave, and dragging past either end stretches smoothly without extending the
// numeric range. The returned element is the focusable slider control.
func ElasticSlider(value *ui.Signal[float64], lo, hi float64, o ElasticSliderOptions) ui.Element {
	c := ui.Current()
	readMin, minDyn := optFloat64(lo, o.MinFunc)
	readMax, maxDyn := optFloat64(hi, o.MaxFunc)
	readStep, stepDyn := optFloat64(o.Step, o.StepFunc)
	readColor, _ := readers.Option(o.Color, o.ColorFunc)
	readSlim, _ := readers.Option(o.Slim, o.SlimFunc)
	readSegments, _ := readers.Option(o.Segments, o.SegmentsFunc)
	readDis, _ := readers.Option(o.Disabled, o.DisabledFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)
	pace := motion.PaceOf(motion.CadenceInteractive)

	initMin, initMax, initStep := ui.Untrack(readMin), ui.Untrack(readMax), ui.Untrack(readStep)
	checkSliderBoundsValues(initMin, initMax, initStep, nil)

	readValSig, valSigDyn, valFallback := resolveFloatSignal(value, o.ValueFunc, initMin)

	var readCommit func() func()
	if o.OnCommitFunc != nil {
		m := ui.NewMemoFunc(o.OnCommitFunc, nil)
		readCommit = m.Get
	} else {
		readCommit = func() func() { return o.OnCommit }
	}
	var readCancel func() func()
	if o.OnCancelFunc != nil {
		m := ui.NewMemoFunc(o.OnCancelFunc, nil)
		readCancel = m.Get
	} else {
		readCancel = func() func() { return o.OnCancel }
	}

	// Keep component-managed Disabled on an enclosing wrapper so dynamic
	// DisabledFunc updates never clear caller-chained el.Disabled(true).
	host := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0)).DimDisabled(false)
	applyConditionalDisabled(host, o.Disabled, o.DisabledFunc)

	var el ui.Element
	escapeScopeSig := ui.NewSignal(false).OwnedWrite()
	var retireDrag func(abortCommit, isRebound bool)
	var activeDrag bool
	host.Children(func() {
		el = ui.Box().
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
		ui.Show(escapeScopeSig, func() {
			ui.Shortcut(0, ui.KeyEscape, func() {
				if activeDrag && !c.FocusTakesText() {
					retireDrag(true, false)
				}
			})
		})
	})

	bindLabel(el, o.Label, o.LabelFunc)
	if o.OnChange != nil {
		el.OnChange(o.OnChange)
	}

	probe := attachPaintStateProbe(c, el, readDis, nil)
	pacer := newAmbientPacer(c, el)
	var prepareWake func(rebound, userEdited, canceled bool)
	rtlReader := mount.WatchRTL(c, el, func(bool) {
		if prepareWake != nil {
			prepareWake(false, false, false)
		}
		el.Repaint()
	})
	inView := el.InView(ui.InViewOptions{})
	winActive := c.WindowActive()
	winHidden := c.WindowHidden()
	paintutil.RepaintOnWindowState(el)

	bloomAnim := ui.NewAnimated(0, elasticWaveFollow)
	holdAnim := ui.NewAnimated(0, elasticWaveFollow)
	pullAnim := ui.NewAnimated(0, elasticPullSpring)

	var (
		wake                 slidercore.ElasticWake
		commitState          elasticCommitState
		dragKeepFocusVisible bool
		dragOwner            *ui.Signal[float64]
		dragMin              float64
		dragMax              float64
		dragStep             float64
		hasLastOwnWrite      bool
		lastOwnWrite         float64
		lastOwner            = ui.Untrack(readValSig)
		seenInView           bool
		lastPointer          = slidercore.VisualFraction(ui.Untrack(readValSig).Peek(), initMin, initMax, rtlReader.Peek())
		rawPull              float32
	)

	pressedSig := ui.NewSignal(false).OwnedWrite()
	hoveredSig := ui.NewSignal(false).OwnedWrite()

	isDisabled := func() bool {
		return ui.Untrack(readDis) || probe.PeekPaintDisabled()
	}

	isOffscreen := func() bool {
		return seenInView && !inView.Peek()
	}

	isStill := func() bool {
		return reduced.Peek() || isDisabled() || winHidden.Peek() || !winActive.Peek() || isOffscreen()
	}

	curScale := func() (float64, float64, float64) {
		return ui.Untrack(readMin), ui.Untrack(readMax), ui.Untrack(readStep)
	}

	curSegments := func() int {
		return slidercore.ElasticResolveSegments(ui.Untrack(readSlim), ui.Untrack(readSegments))
	}

	curAt := func() float32 {
		minV, maxV, _ := curScale()
		return slidercore.VisualFraction(ui.Untrack(readValSig).Peek(), minV, maxV, rtlReader.Peek())
	}

	syncAnims := func() {
		still := isStill()
		dis := isDisabled()
		wa := winActive.Peek()
		pressed := activeDrag && !dis && wa && !winHidden.Peek()
		over := hoveredSig.Peek() && !dis && wa && !winHidden.Peek()
		follow := over || pressed

		if still {
			rawPull = 0
			pacer.stop()
			if bloomAnim.Peek() != 0 || !ui.Untrack(bloomAnim.Settled) {
				bloomAnim.Jump(0)
			}
			if holdAnim.Peek() != 0 || !ui.Untrack(holdAnim.Settled) {
				holdAnim.Jump(0)
			}
			if pullAnim.Peek() != 0 || !ui.Untrack(pullAnim.Settled) {
				pullAnim.Jump(0)
			}
			lastPointer = curAt()
			if !winHidden.Peek() && !isOffscreen() {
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
	ui.Watch(func() [3]float32 {
		return [3]float32{bloomAnim.Get(), holdAnim.Get(), pullAnim.Get()}
	}, func(v, _ [3]float32) {
		if v[0] <= 0.001 && !hoveredSig.Peek() && !activeDrag {
			lastPointer = curAt()
		}
		el.Repaint()
	})

	prepareWake = func(rebound, userEdited, canceled bool) {
		pressed := activeDrag && !isDisabled() && winActive.Peek() && !winHidden.Peek()
		still := isStill()
		if still {
			pacer.stop()
		}
		wake.Prepare(c.Now(), rebound, curSegments(), rtlReader.Peek(), userEdited, pressed, canceled, still, curAt())
	}

	retireDrag = func(abortCommit, isRebound bool) {
		wasDragging := activeDrag
		activeDrag = false
		dragKeepFocusVisible = false
		dragOwner = nil
		rawPull = 0
		if escapeScopeSig.Peek() {
			escapeScopeSig.Set(false)
		}
		if pressedSig.Peek() {
			pressedSig.Set(false)
		}
		if abortCommit {
			var restored bool
			var restoredVal float64
			if isRebound {
				restored, restoredVal = commitState.abortStored()
			} else {
				restored, restoredVal = commitState.abortWith(ui.Untrack(readCancel))
			}
			if restored {
				lastOwnWrite = restoredVal
				hasLastOwnWrite = true
			}
		}
		if wasDragging {
			prepareWake(false, false, abortCommit)
		}
		syncAnims()
	}

	applyUserValue := func(sig *ui.Signal[float64], next float64, isPointer bool) bool {
		if sig == nil {
			return false
		}
		cur := sig.Peek()
		if slidercore.SameFloat(cur, next) {
			return false
		}
		lastOwnWrite = next
		hasLastOwnWrite = true
		sig.Set(next)
		if isPointer {
			commitState.preview(next, ui.Untrack(readCancel))
		}
		el.SetChanged()
		return true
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

	el.OnHover(func(in bool) {
		hoveredSig.Set(in)
		syncAnims()
	})

	el.OnPointerMove(func(x, _ float32) {
		if isDisabled() || !winActive.Peek() || winHidden.Peek() {
			return
		}
		if hoveredSig.Peek() || activeDrag {
			updatePointerCoords(x, activeDrag)
			syncAnims()
		}
	})

	// Observe pointer-down before native setFocus clears FocusVisible so a
	// keyboard-focused elastic slider preserves its focus ring across pulls.
	el.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerDown && ev.Button == 0 && !isDisabled() {
			dragKeepFocusVisible = ui.Untrack(el.FocusVisible)
		}
	})

	el.OnFocus(func(in bool) {
		if !in {
			dragKeepFocusVisible = false
			if activeDrag {
				// Losing focus mid-drag (e.g. SurfaceBlur) cancels the press and
				// discards any uncommitted preview.
				retireDrag(true, false)
			}
		}
		el.Repaint()
	})

	el.OnPressOutside(func() {
		if activeDrag {
			retireDrag(true, false)
		}
	})

	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				if activeDrag {
					retireDrag(true, false)
				}
				return
			}
			if isDisabled() {
				return
			}
			sig := ui.Untrack(readValSig)
			minV, maxV, st := curScale()
			activeDrag = true
			dragOwner = sig
			dragMin, dragMax, dragStep = minV, maxV, st
			pressedSig.Set(true)
			escapeScopeSig.Set(!c.FocusTakesText())
			if ui.Untrack(readCommit) != nil {
				commitState.begin(sig, sig.Peek(), ui.Untrack(readCancel))
			} else {
				commitState.clear()
			}
			lx, _, _ := pointerLocalPos(el, ev)
			next := valueAtTrackX(lx, el.LayoutBounds().W, 0, rtlReader.Peek(), minV, maxV, st)
			applyUserValue(sig, next, true)
			updatePointerCoords(lx, true)
			prepareWake(false, true, false)
			syncAnims()
		case ui.PointerMove:
			if ev.Button != 0 {
				// Non-primary drags must not edit or pull, and moving outside
				// the bounds while holding a secondary button clears hover.
				r := el.LayoutBounds()
				lx, ly, ok := pointerLocalPos(el, ev)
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
			if isDisabled() {
				retireDrag(true, false)
				return
			}
			sig := ui.Untrack(readValSig)
			minV, maxV, st := curScale()
			if sig != dragOwner {
				retireDrag(true, true)
				return
			}
			if !sameScale(minV, maxV, st, dragMin, dragMax, dragStep) {
				retireDrag(true, false)
				return
			}
			lx, _, _ := pointerLocalPos(el, ev)
			next := valueAtTrackX(lx, el.LayoutBounds().W, 0, rtlReader.Peek(), minV, maxV, st)
			applyUserValue(sig, next, true)
			updatePointerCoords(lx, true)
			prepareWake(false, true, false)
			syncAnims()
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			if !activeDrag {
				return
			}
			sig := ui.Untrack(readValSig)
			minV, maxV, st := curScale()
			sameOwner := sig == dragOwner
			validOwner := !isDisabled() && sameOwner && sameScale(minV, maxV, st, dragMin, dragMax, dragStep)
			if validOwner {
				lx, _, _ := pointerLocalPos(el, ev)
				next := valueAtTrackX(lx, el.LayoutBounds().W, 0, rtlReader.Peek(), minV, maxV, st)
				applyUserValue(sig, next, true)
				updatePointerCoords(lx, false)
			}
			activeDrag = false
			dragKeepFocusVisible = false
			dragOwner = nil
			rawPull = 0
			if escapeScopeSig.Peek() {
				escapeScopeSig.Set(false)
			}
			pressedSig.Set(false)
			if validOwner && commitState.release(sig.Peek()) {
				if cb := ui.Untrack(readCommit); cb != nil {
					cb()
				}
			} else if !validOwner {
				if sameOwner {
					if restored, restoredVal := commitState.abortWith(ui.Untrack(readCancel)); restored {
						lastOwnWrite = restoredVal
						hasLastOwnWrite = true
					}
				} else {
					if restored, restoredVal := commitState.abortStored(); restored {
						lastOwnWrite = restoredVal
						hasLastOwnWrite = true
					}
				}
			}
			prepareWake(false, false, !validOwner)
			syncAnims()
		case ui.PointerCancel:
			retireDrag(true, false)
		}
	})

	el.OnKey(func(ev ui.KeyEvent) bool {
		if isDisabled() {
			return false
		}
		if ev.Key == ui.KeyEscape && ev.Mods == 0 && activeDrag {
			retireDrag(true, false)
			return true
		}
		if ev.Mods != 0 {
			return false
		}
		action, ok := sliderKeyAction(ev.Key, rtlReader.Peek())
		if !ok {
			return false
		}
		if activeDrag {
			retireDrag(false, false)
			commitState.clear()
		}
		sig := ui.Untrack(readValSig)
		minV, maxV, st := curScale()
		if next, changed := singleApplyKey(sig.Peek(), minV, maxV, st, action); changed {
			applyUserValue(sig, next, false)
			prepareWake(false, true, false)
			if cb := ui.Untrack(readCommit); cb != nil {
				cb()
			}
			syncAnims()
		}
		return true
	})

	// Watch scale, value, owner swaps, and external host writes.
	type elasticAccessSnap struct {
		sig    *ui.Signal[float64]
		val    float64
		minVal float64
		maxVal float64
		step   float64
	}
	ui.WatchFunc(func() elasticAccessSnap {
		sig := readValSig()
		minV, maxV, st := readMin(), readMax(), readStep()
		if minDyn || maxDyn || stepDyn {
			checkSliderBoundsValues(minV, maxV, st, nil)
		}
		return elasticAccessSnap{
			sig:    sig,
			val:    sig.Get(),
			minVal: minV,
			maxVal: maxV,
			step:   st,
		}
	}, func(next, _ elasticAccessSnap) {
		rebound := valSigDyn && next.sig != lastOwner
		if rebound {
			lastOwner = next.sig
			hasLastOwnWrite = false
			if next.sig == valFallback {
				valFallback.Set(next.minVal)
				next.val = next.minVal
			}
			retireDrag(true, true)
			prepareWake(true, false, true)
		} else if activeDrag && !sameScale(next.minVal, next.maxVal, next.step, dragMin, dragMax, dragStep) {
			retireDrag(true, false)
			prepareWake(false, false, true)
		} else if activeDrag && hasLastOwnWrite && !slidercore.SameFloat(next.val, lastOwnWrite) {
			// External host assignment supersedes held drag without rolling
			// back the host's newer value or firing OnCancel/OnCommit.
			retireDrag(true, false)
			prepareWake(false, false, false)
		} else if !activeDrag && (!hasLastOwnWrite || !slidercore.SameFloat(next.val, lastOwnWrite)) {
			// Quiet external sync: update indicator without launching wake frames.
			prepareWake(false, false, false)
		}
		lastOwnWrite = next.val
		hasLastOwnWrite = true
		el.Range(next.minVal, next.maxVal, next.val)
		el.Step(accessStepFor(next.minVal, next.maxVal, next.step))
		el.Repaint()
	}, func(a, b elasticAccessSnap) bool {
		return a.sig == b.sig &&
			slidercore.SameFloat(a.val, b.val) &&
			slidercore.SameFloat(a.minVal, b.minVal) &&
			slidercore.SameFloat(a.maxVal, b.maxVal) &&
			slidercore.SameFloat(a.step, b.step)
	})

	// Watch reactive commit/cancel callbacks so withdrawing OnCommit retires any
	// pending commit immediately and replacing OnCancel updates the active owner's
	// stored cancel callback even across non-nil -> non-nil closure swaps.
	if o.OnCommitFunc != nil || o.OnCancelFunc != nil {
		ui.WatchFunc(func() [2]func() {
			_ = pressedSig.Get()
			return [2]func(){readCommit(), readCancel()}
		}, func(next, _ [2]func()) {
			if next[0] == nil {
				commitState.clear()
			} else {
				commitState.updateCancel(ui.Untrack(readValSig), next[1])
			}
		}, func(_, _ [2]func()) bool { return false })
	}

	// Watch interruptions, reduced motion, window activity, slim/segments, color,
	// and theme changes.
	type elasticEnvSnap struct {
		disabled     bool
		inView       bool
		windowHidden bool
		windowActive bool
		reduced      bool
		rtl          bool
		slim         bool
		segments     int
		color        s.Color
		focusVis     bool
		tok          *theme.Tokens
	}
	envInit := false
	readers.WatchSnapshot(func() elasticEnvSnap {
		return elasticEnvSnap{
			disabled:     readDis() || probe.PaintDisabled(),
			inView:       inView.Get(),
			windowHidden: winHidden.Get(),
			windowActive: winActive.Get(),
			reduced:      reduced.Get(),
			rtl:          rtlReader.Get(),
			slim:         readSlim(),
			segments:     readSegments(),
			color:        readColor(),
			focusVis:     el.FocusVisible(),
			tok:          probe.Tokens(),
		}
	}, func(next, prev elasticEnvSnap) {
		firstInView := envInit && !prev.inView && next.inView && !seenInView
		if next.inView {
			seenInView = true
		}
		cut := next.disabled || next.windowHidden || (seenInView && !next.inView)
		if cut && activeDrag {
			envInit = true
			retireDrag(true, false)
			return
		}
		if cut || next.reduced || !next.windowActive {
			pacer.stop()
			prepareWake(false, false, false)
		}
		onlyInitialInView := firstInView &&
			next.disabled == prev.disabled &&
			next.windowHidden == prev.windowHidden &&
			next.windowActive == prev.windowActive &&
			next.reduced == prev.reduced &&
			next.rtl == prev.rtl &&
			next.slim == prev.slim &&
			next.segments == prev.segments &&
			next.color == prev.color &&
			next.focusVis == prev.focusVis &&
			next.tok == prev.tok &&
			!activeDrag && !hoveredSig.Peek()
		wasInit := envInit
		envInit = true
		if !wasInit || onlyInitialInView {
			return
		}
		syncAnims()
	})

	ui.OnCleanup(func() {
		if activeDrag || commitState.sig != nil {
			activeDrag = false
			dragKeepFocusVisible = false
			dragOwner = nil
			if commitState.sig == ui.Untrack(readValSig) {
				commitState.abortWith(ui.Untrack(readCancel))
			} else {
				commitState.abortStored()
			}
		}
	})

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 || winHidden.Peek() || !paintutil.VisibleOverlap(r, p.Visible()) {
			pacer.stop()
			return
		}
		drawDis := ui.Untrack(readDis) || p.Disabled()
		tok := probe.ForPainter(p)
		pal := resolveElasticPalette(tok, p.Theme(), ui.Untrack(readColor), drawDis)
		focus := tok.Focus
		focus.Ring = paintutil.Color(p.Theme(), focus.Ring)
		focus.Halo = paintutil.Color(p.Theme(), focus.Halo)

		minV, maxV, _ := curScale()
		rtl := rtlReader.Peek()
		at := slidercore.VisualFraction(ui.Untrack(readValSig).Peek(), minV, maxV, rtl)
		slim := ui.Untrack(readSlim)
		segments := slidercore.ElasticResolveSegments(slim, ui.Untrack(readSegments))
		metrics := slidercore.ElasticPresetMetrics(slim)

		wa := winActive.Peek()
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
			Rect:     toCoreRect(r),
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
			pacer.request(p, pace.Peek())
		} else {
			pacer.stop()
		}

		for _, bar := range bars {
			unfilledInk := pal.quietInk.Mix(pal.neighborInk, .30*bar.RestCrest)
			if bar.UnfilledGlow > 0 && !drawDis {
				unfilledInk = unfilledInk.Mix(pal.waveHighlight, min(1, bar.UnfilledGlow)*.70)
			}
			filledInk := pal.filledBase.Mix(pal.active, min(1, bar.RestCrest*.65+bar.FilledGlow))
			ink := unfilledInk.Mix(filledInk, bar.LitFrac)
			if bar.Alpha < 1 {
				ink = ink.Alpha(bar.Alpha)
			}
			p.Fill(fromCoreRect(bar.Rect), ink, bar.Rounding)
		}
		p.Fill(fromCoreRect(frame.MarkerRect), pal.active, frame.MarkerRadius)
		if drawFocused {
			paintSliderFocus(p, fromCoreRect(frame.FocusRect), 0, focus)
		}
	})

	return el
}
