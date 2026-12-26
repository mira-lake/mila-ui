package compare

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/comparecore"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func readPaneValue[V PaneValue](active V) (func() Pane, Pane) {
	if fn, ok := any(active).(func() Pane); ok {
		if fn == nil {
			return func() Pane { return Before }, Before
		}
		return fn, readers.UntrackValue(fn)
	}
	v := any(active).(Pane)
	return func() Pane { return v }, v
}

// Wipe switches between two stationary full-size viewports with a programmatic
// horizontal curtain-wipe transition and a pure sweep hairline.
//
// At rest (Before at 1 or After at 0), the active viewport is unclipped and
// fully interactive while the inactive viewport is marked Invisible so it
// retains layout and local state without painting or taking input. Changing
// active sweeps a restrained hairline painted on a passive overlay child across
// the container without clobbering root Draw/DrawOver slots, keeping occluded
// and clipped panes out of keyboard focus and activation during the sweep;
// toggling active mid-sweep reverses smoothly from the current position.
// Initial mounts, hidden windows or routes, disabled ancestors, and reduced
// motion settle immediately without motion.
//
// Both before and after may be nil. Because both viewport layers are absolutely
// positioned, callers must size the returned root element explicitly with
// s.Height, s.Size, s.Fill, or s.Grow.
func Wipe[V PaneValue](active V, o WipeOptions, before, after func()) ui.Element {
	read, initial := readPaneValue(active)
	return mountWipe(read, initial, o, before, after)
}

func mountWipe(readActive func() Pane, initActive Pane, o WipeOptions, before, after func()) ui.Element {
	c := ui.Current()
	duration := o.Duration

	root := ui.Box().Style(compareRootBase)
	if r := kernelbase.ClampNonNeg32(o.Radius); r > 0 {
		root.Style(s.Radius(r))
	}

	winHidden := c.WindowHidden()
	inView := root.InView(ui.InViewOptions{})
	reduced := motion.Reduced()
	rtl := mount.WatchRTL(c, root)
	rootSize := root.Size()
	tokReader := paintutil.ObserveTheme(root)
	disabled := paintutil.EffectiveDisabled(root)
	disSentinel := paintutil.DisabledProbe(root)

	currentDisabled := func() bool {
		return probeDisabledNow(root, disSentinel, disabled)
	}

	var core comparecore.WipeState
	alive := true

	initPane := toCorePane(initActive)
	initPlan := core.BeginFrame(comparecore.WipeFrameInput{
		Active:        initPane,
		Visible:       !winHidden.Peek(),
		DisabledNow:   currentDisabled(),
		DisabledKnown: disSentinel.Valid(),
		Reduced:       reduced.Peek() || c.Instant(),
		Duration:      duration,
		DefaultDur:    theme.DurationRelease,
	})
	initShown := core.FinishJump(initPlan.Target)

	wipeAnim := ui.NewAnimated(initShown, wipeSpring(theme.DurationRelease, 0))
	settledSig := ui.NewSignal(true).OwnedWrite()
	targetPaneSig := ui.NewSignal(initPane).OwnedWrite()
	holdTargetSig := ui.NewSignal(initShown).OwnedWrite()
	holdingSig := ui.NewSignal(false).OwnedWrite()
	lastTarget := initPlan.Target
	animating := false

	ui.OnCleanup(func() {
		alive = false
		wipeAnim.Stop()
	})

	readShown := func() float32 {
		if holdingSig.Get() {
			return holdTargetSig.Get()
		}
		v := wipeAnim.Get()
		if v <= 0 {
			return 0
		}
		if v >= 1 {
			return 1
		}
		return v
	}

	var sweepBox ui.Element

	reconcile := func() {
		if !alive {
			return
		}
		visible := inView.Peek() && !winHidden.Peek()
		disabledNow := currentDisabled()
		nextPane := toCorePane(readers.UntrackValue(readActive))
		targetPaneSig.Set(nextPane)
		plan := core.BeginFrame(comparecore.WipeFrameInput{
			Active:        nextPane,
			Visible:       visible,
			DisabledNow:   disabledNow,
			DisabledKnown: disSentinel.Valid(),
			Reduced:       reduced.Peek() || c.Instant(),
			Duration:      duration,
			DefaultDur:    theme.DurationRelease,
		})
		switch plan.Action {
		case comparecore.WipeJump:
			animating = false
			lastTarget = plan.Target
			holdingSig.Set(false)
			if wipeAnim.Peek() != plan.Target || !ui.Untrack(wipeAnim.Settled) {
				wipeAnim.Jump(plan.Target)
				wipeAnim.Stop()
			}
			settledSig.Set(true)
			core.FinishJump(wipeAnim.Peek())
		case comparecore.WipeHoldDisabled:
			animating = false
			lastTarget = plan.Target
			if wipeAnim.Peek() != plan.Target || !ui.Untrack(wipeAnim.Settled) {
				wipeAnim.Jump(plan.Target)
				wipeAnim.Stop()
			}
			settledSig.Set(true)
			core.FinishJump(plan.Target)
			prevHold := holdTargetSig.Peek()
			wasHolding := holdingSig.Peek()
			holdTargetSig.Set(plan.Target)
			holdingSig.Set(true)
			if !wasHolding || prevHold != plan.Target {
				sweepBox.Repaint()
			}
		case comparecore.WipeAnimate:
			holdingSig.Set(false)
			if plan.PreJump {
				wipeAnim.Jump(plan.PreJumpValue)
				wipeAnim.Stop()
			}
			if wipeAnim.Peek() == plan.Target && ui.Untrack(wipeAnim.Settled) {
				animating = false
				lastTarget = plan.Target
				settledSig.Set(true)
				core.FinishAnimate(wipeAnim.Peek(), plan.Target, true)
				return
			}
			if !animating || lastTarget != plan.Target || plan.PreJump {
				lastTarget = plan.Target
				animating = true
				wipeAnim.Animate(plan.Target, wipeSpring(plan.Duration, plan.Velocity))
				settled := ui.Untrack(wipeAnim.Settled)
				if settled {
					animating = false
				}
				settledSig.Set(settled)
			}
			core.FinishAnimate(wipeAnim.Peek(), plan.Target, settledSig.Peek())
		}
	}

	root.Children(func() {
		renderDualViewport(dualViewportConfig{
			root:      root,
			rootSize:  rootSize,
			readShown: readShown,
			rtl:       rtl,
			beforeIgnore: func(layer comparecore.ViewportLayer) bool {
				return layer.Clipped || targetPaneSig.Get() != comparecore.Before
			},
			afterIgnore: func(layer comparecore.ViewportLayer) bool {
				return layer.Clipped || targetPaneSig.Get() != comparecore.After
			},
		}, before, after)

		sweepBox = ui.Box().Key("wipe-sweep").
			Style(paintutil.OverlayStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false).
			Draw(func(p *ui.Painter, r ui.Rect) {
				shown := wipeAnim.Peek()
				if holdingSig.Peek() {
					shown = holdTargetSig.Peek()
				}
				paintDis := p.Disabled()
				core.ObservePaint(shown, paintDis)
				if holdingSig.Peek() || settledSig.Peek() || shown <= 0 || shown >= 1 || paintDis || winHidden.Peek() || !paintutil.VisibleOverlap(r, p.Visible()) {
					return
				}
				tok := paintutil.PaintTokens(tokReader.Peek(), p.Theme())
				pal := resolveComparePalette(tok, false)
				paintWipeSweepLine(p, r, shown, rtl.Peek(), pal)
			})
	})

	ui.Watch(wipeAnim.Settled, func(settled, _ bool) {
		if !alive {
			return
		}
		if settled {
			animating = false
			core.FinishAnimate(wipeAnim.Peek(), lastTarget, true)
		}
		settledSig.Set(settled)
	})

	// Repaint sweep hairline on pure animation frames without structural work.
	sweepInit := false
	readers.WatchUint64(func() uint64 {
		h := fnvOffset64
		h = mixHash64(h, uint64(math.Float32bits(wipeAnim.Get())))
		h = mixBool64(h, settledSig.Get())
		h = mixBool64(h, holdingSig.Get())
		h = mixHash64(h, paintutil.TokenStamp(tokReader.Get()))
		h = mixBool64(h, rtl.Get())
		return h | 1
	}, func(_, _ uint64) {
		if !alive {
			return
		}
		if !sweepInit {
			sweepInit = true
			return
		}
		if currentDisabled() != core.PaintDisabled() {
			reconcile()
		}
		if !holdingSig.Peek() {
			core.FinishAnimate(wipeAnim.Peek(), lastTarget, settledSig.Peek())
		}
		if sweepBox.Valid() {
			sweepBox.Repaint()
		}
	})

	watchInit := false
	readers.WatchUint64(func() uint64 {
		h := fnvOffset64
		h = mixHash64(h, uint64(readActive()))
		h = mixBool64(h, inView.Get() && !winHidden.Get())
		h = mixBool64(h, disabled.Get())
		h = mixBool64(h, reduced.Get())
		h = mixBool64(h, settledSig.Get())
		return h | 1
	}, func(_, _ uint64) {
		if !watchInit {
			watchInit = true
			return
		}
		reconcile()
	})

	return root
}
