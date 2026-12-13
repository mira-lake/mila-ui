package compare

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/comparecore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Wipe switches between two stationary full-size viewports with a programmatic
// horizontal curtain-wipe transition and a pure sweep hairline.
//
// At rest (Before at 1 or After at 0), the active viewport is unclipped and
// fully interactive while the inactive viewport is marked Invisible so it
// retains layout and local state without painting or taking input. Changing
// active sweeps a restrained hairline painted on a passive overlay child across
// the container without blocking input or clobbering root Draw/DrawOver slots,
// keeping each pane's exposed clipped region interactive mid-sweep; toggling
// active mid-sweep reverses smoothly from the current position. Initial mounts,
// hidden windows or routes, disabled ancestors, and ReduceMotion settle
// immediately without motion.
//
// Both before and after may be nil. Because both viewport layers are absolutely
// positioned, callers must size the returned root element explicitly with
// s.Height, s.Size, s.Fill, or s.Grow.
func Wipe[V PaneSource](active V, o WipeOptions, before, after func()) ui.Element {
	read, _, initial := readers.LiveSource[Pane](active)
	return mountWipe(read, initial, o, before, after)
}

func mountWipe(readActive func() Pane, initActive Pane, o WipeOptions, before, after func()) ui.Element {
	c := ui.Current()
	readDuration := readers.Live(o.Duration, o.DurationFunc)

	root := ui.Box().Style(compareRootBase)
	if o.RadiusFunc != nil {
		root.Style(s.Radius(func() float32 {
			return comparecore.SanitizeRadius(o.RadiusFunc())
		}))
	} else if r := comparecore.SanitizeRadius(o.Radius); r > 0 {
		root.Style(s.Radius(r))
	}

	winHidden := c.WindowHidden()
	inView := root.InView(ui.InViewOptions{})
	reduced := mount.LiveReduced(o.ReduceMotion, o.ReduceMotionFunc)
	rtl := mount.WatchRTL(c, root)

	var core comparecore.WipeState
	alive := true

	initPlan := core.BeginFrame(comparecore.WipeFrameInput{
		Active:      toCorePane(initActive),
		Visible:     !winHidden.Peek(),
		DisabledNow: false,
		Reduced:     reduced.Peek() || c.Instant(),
		Duration:    readers.UntrackValue(readDuration),
		DefaultDur:  theme.DurationRelease,
	})
	initShown := core.FinishJump(initPlan.Target)

	wipeAnim := ui.NewAnimated(initShown, wipeSpring(theme.DurationRelease, 0))
	settledSig := ui.NewSignal(true).OwnedWrite()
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
	probe := paintutil.ObserveHost(root)
	tokReader := probe.Tokens()

	reconcile := func() {
		if !alive {
			return
		}
		visible := inView.Peek() && !winHidden.Peek()
		plan := core.BeginFrame(comparecore.WipeFrameInput{
			Active:      toCorePane(readers.UntrackValue(readActive)),
			Visible:     visible,
			DisabledNow: false,
			Reduced:     reduced.Peek() || c.Instant(),
			Duration:    readers.UntrackValue(readDuration),
			DefaultDur:  theme.DurationRelease,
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
			if !ui.Untrack(wipeAnim.Settled) {
				wipeAnim.Stop()
			}
			settledSig.Set(true)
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
		renderDualViewport(readShown, rtl, nil, false, before, after)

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
				disabled := p.Disabled()
				core.ObservePaint(shown, disabled, disabled != core.PaintDisabled)
				core.PaintDisabled = disabled
				if holdingSig.Peek() || settledSig.Peek() || shown <= 0 || shown >= 1 || p.Disabled() || winHidden.Peek() || !paintutil.VisibleOverlap(r, p.Visible()) {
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
	type sweepPaintSnap struct {
		shown   float32
		settled bool
		holding bool
		tok     *theme.Tokens
		rtl     bool
	}
	sweepInit := false
	readers.WatchSnapshot(func() sweepPaintSnap {
		return sweepPaintSnap{
			shown:   wipeAnim.Get(),
			settled: settledSig.Get(),
			holding: holdingSig.Get(),
			tok:     tokReader.Get(),
			rtl:     rtl.Get(),
		}
	}, func(snap, _ sweepPaintSnap) {
		if !alive {
			return
		}
		if !sweepInit {
			sweepInit = true
			return
		}
		if !snap.holding {
			core.FinishAnimate(snap.shown, lastTarget, snap.settled)
		}
		if sweepBox.Valid() {
			sweepBox.Repaint()
		}
	})

	type wipeSnap struct {
		pane     Pane
		visible  bool
		probeDis bool
		reduced  bool
		duration time.Duration
		settled  bool
	}
	watchInit := false
	readers.WatchSnapshot(func() wipeSnap {
		return wipeSnap{
			pane:     readActive(),
			visible:  inView.Get() && !winHidden.Get(),
			probeDis: probe.Get(),
			reduced:  reduced.Get(),
			duration: readDuration(),
			settled:  settledSig.Get(),
		}
	}, func(_, _ wipeSnap) {
		if !watchInit {
			watchInit = true
			return
		}
		reconcile()
	})

	return root
}
