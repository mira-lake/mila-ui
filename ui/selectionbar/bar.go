package selectionbar

import (
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Action is one bulk action supplied by the host. ID is the stable identity
// used for layout state and should be unique among the bar's actions; Label is
// presentation and may be translated. Nil OnClick renders the action disabled.
// The host owns execution, availability and any confirmation workflow.
type Action struct {
	// ID is the stable identity for this bulk action, unique among the bar's actions.
	ID string
	// Label is the localized button label displayed for this action.
	Label string
	// Icon optionally renders a leading glyph beside Label.
	Icon *ui.SVG
	// Destructive styles the action with danger emphasis.
	Destructive bool
	// Disabled marks the action unavailable for activation.
	Disabled bool
	// Busy indicates an in-flight operation on this action and disables re-triggering.
	Busy bool
	// OnClick runs when the user activates the action; nil renders the button disabled.
	OnClick func()
}

// Options configures one selection bar from host-owned facts. Total is an
// optional live count of selectable objects used only to reserve the count
// slot so action positions stay fixed. Noun and NounPlural name the selected
// objects for the visible and announced count; empty values use localized
// "item"/"items". OnClear only reports the intent to clear and must reset the
// host's selection. Floating selects the raised bounded-container appearance;
// placement remains with the caller. ReturnFocus, when set, receives focus if
// the keyboard focus is still inside the bar when the host clears the
// selection, including after asynchronous actions. Disable a bar by chaining
// Disabled on the returned element or an ancestor, and configure reduced
// motion via theme.WithReducedMotion or motion.Adopt.
type Options struct {
	// Total optionally reads the live count of selectable objects to reserve stable count slot width.
	Total prop.Int
	// Noun names a single selected object for visible and announced counts (empty uses localized default).
	Noun prop.Text
	// NounPlural names multiple selected objects for visible and announced counts (empty uses localized default).
	NounPlural prop.Text
	// OnClear reports the user's intent to clear the current selection.
	OnClear func()
	// Floating selects the raised bounded-container appearance; placement stays with the caller.
	Floating bool
	// ReturnFocus receives keyboard focus when selection clears while focus is inside the bar.
	ReturnFocus *ui.Element
}

const (
	barMinHeight         float32 = 40
	enterDuration                = theme.DurationSlow
	reducedEnterDuration         = 160 * time.Millisecond
	exitDuration                 = 140 * time.Millisecond
	reducedExitDuration          = theme.DurationFast
	countSlotMinDigits           = 2
	nounSlotMaxWidth             = float32(160)
	actionMaxWidth               = float32(200)
)

var (
	enterSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: enterDuration, Bounce: 0.14},
	}
	reducedEnterAnim = ui.Animation{
		Duration:  reducedEnterDuration,
		Ease:      ui.EaseOut,
		NonMotion: true,
	}
	exitTravelAnim = ui.Animation{
		Duration: exitDuration,
		Ease:     ui.EaseOut,
	}
	exitFadeAnim = ui.Animation{
		Duration:  exitDuration,
		Ease:      ui.EaseOut,
		NonMotion: true,
	}
	reducedExitFadeAnim = ui.Animation{
		Duration:  reducedExitDuration,
		Ease:      ui.EaseOut,
		NonMotion: true,
	}
)

type barSnapshot struct {
	count      int
	total      int
	actions    *actionIndex
	noun       string
	nounPlural string
}

func sameBarSnapshot(a, b *barSnapshot) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

type barFacts struct {
	count      int
	total      int
	actions    *actionIndex
	noun       string
	nounPlural string
	still      bool
	hidden     bool
	active     bool
	disabled   bool
	visible    bool
}

type barRuntime struct {
	c           *ui.Context
	root        ui.Element
	o           Options
	yAnim       *ui.Animated
	scaleAnim   *ui.Animated
	opacityAnim *ui.Animated
	mountedSig  *ui.Signal[bool]
	exitingSig  *ui.Signal[bool]
	snapSig     *ui.Signal[*barSnapshot]
	alive       *bool
	cancelExit  func()
	actionEls   map[string]ui.Element
	clearEl     ui.Element
	guardGen    *ui.Signal[uint64]
	guardSeq    uint64
	guardTarget ui.Element
	guardEnter  bool
	guardSpace  bool
	shown       bool
	lastCount   int
	announced   bool
}

// Bar renders the selection bar for the current host facts. Mount it once
// inside the view that owns the selection, even while count is zero: the
// returned element is a zero-height placement slot that lets an exit finish
// and keeps entrance state local to this instance. A nil count signal renders
// an inert empty slot. Count, actions and callbacks remain host-owned.
func Bar[V ui.ListValue[Action]](count *ui.Signal[int], actions V, o Options) ui.Element {
	return mountBar(count, readers.ListOf[Action](actions), o)
}

func mountBar(count *ui.Signal[int], list readers.List[Action], o Options) ui.Element {
	c := ui.Current()
	ui.Untrack(c.KeysDown)
	reduced := motion.Reduced()

	readCount := func() int {
		if count == nil {
			return 0
		}
		if v := count.Get(); v > 0 {
			return v
		}
		return 0
	}
	peekCount := func() int {
		if count == nil {
			return 0
		}
		if v := count.Peek(); v > 0 {
			return v
		}
		return 0
	}
	readTotal := func() int {
		if o.Total == nil {
			return 0
		}
		if v := o.Total(); v > 0 {
			return v
		}
		return 0
	}

	staticIndex := buildActionIndex(list.Static)
	var actionsMemo *ui.Memo[*actionIndex]
	if list.Live != nil {
		actionsMemo = ui.NewMemoFunc(func() *actionIndex {
			return buildActionIndex(list.Live())
		}, nil)
	}
	readActionsIdx := func() *actionIndex {
		if actionsMemo != nil {
			return actionsMemo.Get()
		}
		return staticIndex
	}

	// The wrapper is the retained identity for this bar. It stays content-sized
	// so a floating host can center it inside its own bounded container.
	root := ui.Row().Style(
		s.NoShrink(true),
		s.MinHeight(0),
		s.MaxWidth(s.Percent(100)),
		s.MinWidth(0),
	)
	// The empty placement slot has zero height. Keep visibility and disabled
	// state measurable at layout time, before the next paint.
	anchor, _ := paintutil.PassiveCanvas(root, paintutil.ProbeStyle)
	inView := anchor.InView(ui.InViewOptions{})
	disabled := observeDisabled(anchor)
	tokens := paintutil.ObserveTheme(root)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	initCount := peekCount()
	var initSnap *barSnapshot
	if initCount > 0 {
		initSnap = &barSnapshot{
			count:      initCount,
			total:      ui.Untrack(readTotal),
			actions:    ui.Untrack(readActionsIdx),
			noun:       readers.PeekText(o.Noun),
			nounPlural: readers.PeekText(o.NounPlural),
		}
	}

	rt := &barRuntime{
		c:           c,
		root:        root,
		o:           o,
		yAnim:       ui.NewAnimated(0, enterSpring),
		scaleAnim:   ui.NewAnimated(1, enterSpring),
		opacityAnim: ui.NewAnimated(1, enterSpring),
		mountedSig:  ui.NewSignal(initCount > 0).OwnedWrite(),
		exitingSig:  ui.NewSignal(false).OwnedWrite(),
		snapSig:     ui.NewSignalFunc[*barSnapshot](initSnap, sameBarSnapshot).OwnedWrite(),
		alive:       mount.Alive(),
		actionEls:   make(map[string]ui.Element),
		guardGen:    ui.NewSignal[uint64](0).OwnedWrite(),
	}
	ui.OnCleanup(func() {
		rt.stopExitTimer()
		rt.disarmReturnRepeatGuard()
		clear(rt.actionEls)
		rt.clearEl = ui.Element{}
	})
	ui.DynamicOn(rt.guardGen.Get, func(gen uint64) {
		if gen == 0 {
			return
		}
		target := rt.guardTarget
		if !target.Valid() {
			return
		}
		overlay.RegisterKey(rt.c, target, func(k ui.KeyEvent) bool {
			if k.Mods != 0 {
				return false
			}
			switch k.Key {
			case ui.KeyEnter:
				if !rt.guardEnter {
					return false
				}
				if k.Repeat {
					return true
				}
				rt.guardEnter = false
			case ui.KeySpace:
				if !rt.guardSpace {
					return false
				}
				if k.Repeat {
					return true
				}
				rt.guardSpace = false
			default:
				return false
			}
			if !rt.guardEnter && !rt.guardSpace {
				rt.disarmReturnRepeatGuard()
			}
			return false
		})
		readers.WatchBool(func() bool {
			if !target.Valid() || !target.Focused() {
				return false
			}
			if rt.guardEnter && rt.c.KeyDown(ui.KeyEnter) {
				return true
			}
			if rt.guardSpace && rt.c.KeyDown(ui.KeySpace) {
				return true
			}
			return false
		}, func(stillHeld, _ bool) {
			if !stillHeld {
				rt.disarmReturnRepeatGuard()
			}
		})
	})

	readers.WatchAny(func() any {
		return barFacts{
			count:      readCount(),
			total:      readTotal(),
			actions:    readActionsIdx(),
			noun:       prop.ReadText(o.Noun),
			nounPlural: prop.ReadText(o.NounPlural),
			still:      reduced.Get(),
			hidden:     winHidden.Get(),
			active:     winActive.Get(),
			disabled:   disabled.Get(),
			visible:    inView.Get(),
		}
	}, func(nextRaw, prevRaw any) {
		next := nextRaw.(barFacts)
		prevStill := next.still
		if prevRaw != nil {
			prevStill = prevRaw.(barFacts).still
		}
		rt.applyFacts(next, prevStill)
	})

	// Clear shown flag when the exit timer finishes naturally.
	ui.Watch(rt.mountedSig.Get, func(mounted, _ bool) {
		if !mounted {
			rt.shown = false
			rt.announced = false
			rt.lastCount = 0
		}
	})

	root.Children(func() {
		canAnimateContent := ui.NewMemo(func() bool {
			return inView.Get() && !winHidden.Get() && winActive.Get() && !disabled.Get()
		})
		ui.Show(rt.mountedSig, func() {
			buildBar(c, tokens, rt, reduced, canAnimateContent, disabled, peekCount, list.Live)
		})
	})

	return root
}

func observeDisabled(anchor ui.Element) ui.Reader[bool] {
	if !anchor.Valid() {
		return paintutil.EffectiveDisabled(anchor)
	}
	leaf, ok := paintutil.PassiveLeaf(anchor, paintutil.WatchDisabledStyle)
	if !ok {
		return paintutil.EffectiveDisabled(anchor)
	}
	alive := mount.Alive()
	size := leaf.Size()
	return readers.Pair[bool]{
		Read: func() bool {
			sz := size.Get()
			return !*alive || !anchor.Valid() || !leaf.Valid() || sz.Width > 0
		},
		Sample: func() bool {
			return !*alive || !anchor.Valid() || !leaf.Valid() || size.Peek().Width > 0
		},
	}
}

func (rt *barRuntime) stopExitTimer() {
	if rt.cancelExit != nil {
		rt.cancelExit()
		rt.cancelExit = nil
	}
}

// walkNearestIndices visits indices in [0, n) starting at pos (clamped),
// radiating outward with right before left at equal distance.
func walkNearestIndices(n, pos int, visit func(idx int)) {
	if n <= 0 {
		return
	}
	start := min(max(pos, 0), n-1)
	visit(start)
	for d := 1; d < n; d++ {
		if start+d < n {
			visit(start + d)
		}
		if start-d >= 0 {
			visit(start - d)
		}
	}
}

func actionEligibleForFocus(a Action) bool {
	return !a.Disabled && !a.Busy && a.OnClick != nil
}

func (rt *barRuntime) disarmReturnRepeatGuard() {
	rt.guardEnter = false
	rt.guardSpace = false
	rt.guardTarget = ui.Element{}
	if rt.guardGen != nil && rt.guardGen.Peek() != 0 {
		rt.guardGen.Set(0)
	}
}

func (rt *barRuntime) focusReturnTarget(target ui.Element) bool {
	if !target.Valid() {
		return false
	}
	var blockEnter, blockSpace bool
	if rt.c.Modifiers() == 0 {
		blockEnter = ui.Untrack(func() bool { return rt.c.KeyDown(ui.KeyEnter) })
		blockSpace = ui.Untrack(func() bool { return rt.c.KeyDown(ui.KeySpace) })
	}
	target.Focus(ui.FocusOptions{PreventScroll: true})
	if !ui.Untrack(target.Focused) {
		return false
	}
	if !blockEnter && !blockSpace {
		return true
	}
	rt.guardTarget = target
	rt.guardEnter = blockEnter
	rt.guardSpace = blockSpace
	rt.guardSeq++
	rt.guardGen.Set(rt.guardSeq)
	return true
}

func (rt *barRuntime) returnFocusIfInside() {
	if rt.o.ReturnFocus == nil || !ui.Untrack(rt.root.FocusWithin) {
		return
	}
	rt.focusReturnTarget(*rt.o.ReturnFocus)
}

func (rt *barRuntime) internalHandoffCandidates(excludeKey string, pos int, disabled ui.Reader[bool], peekCount func() int) []ui.Element {
	if !*rt.alive || rt.exitingSig.Peek() || disabled.Peek() || peekCount() <= 0 {
		return nil
	}
	var out []ui.Element
	if snap := rt.snapSig.Peek(); snap != nil && snap.actions != nil && len(snap.actions.keys) > 0 {
		keys := snap.actions.keys
		walkNearestIndices(len(keys), pos, func(idx int) {
			k := keys[idx]
			if k == excludeKey {
				return
			}
			if !actionEligibleForFocus(snap.actions.byID[k]) {
				return
			}
			if el := rt.actionEls[k]; el.Valid() {
				out = append(out, el)
			}
		})
	}
	if rt.clearEl.Valid() && rt.o.OnClear != nil {
		out = append(out, rt.clearEl)
	}
	return out
}

func (rt *barRuntime) scheduleActionHandoff(excludeKey string, pos int, disabled ui.Reader[bool], peekCount func() int) {
	active, hidden := rt.c.WindowActive(), rt.c.WindowHidden()
	occupied := func() bool {
		return !active.Peek() || hidden.Peek() || rt.c.FocusInOverlay() || ui.Untrack(rt.c.Root().FocusWithin)
	}
	rt.c.Post(func() {
		if !*rt.alive || rt.exitingSig.Peek() || disabled.Peek() || peekCount() <= 0 || occupied() {
			return
		}
		for _, target := range rt.internalHandoffCandidates(excludeKey, pos, disabled, peekCount) {
			if occupied() {
				return
			}
			target.Focus(ui.FocusOptions{PreventScroll: true})
			if occupied() {
				return
			}
		}
		if rt.o.ReturnFocus != nil && !occupied() {
			rt.focusReturnTarget(*rt.o.ReturnFocus)
		}
	})
}

func (rt *barRuntime) applyFacts(next barFacts, prevStill bool) {
	snapNow := next.hidden || !next.active || !next.visible || next.disabled
	if next.count > 0 {
		rt.applyPositive(next, prevStill, snapNow)
		return
	}
	rt.applyCleared(next.still, prevStill, snapNow)
}

func (rt *barRuntime) applyPositive(next barFacts, prevStill, snapNow bool) {
	wasShown := rt.shown
	wasExiting := rt.exitingSig.Peek()
	rt.stopExitTimer()
	rt.exitingSig.Set(false)

	snap := &barSnapshot{
		count:      next.count,
		total:      next.total,
		actions:    next.actions,
		noun:       next.noun,
		nounPlural: next.nounPlural,
	}
	rt.snapSig.Set(snap)
	rt.mountedSig.Set(true)

	switch {
	case !wasShown:
		rt.shown = true
		rt.announced = false
		rt.lastCount = 0
		rt.startEntrance(next.still, snapNow)
	case wasExiting:
		rt.reverseExit(next.still, snapNow)
	case next.still && !prevStill:
		// Live reduced motion settles spatial entrance travel without
		// restarting it later or disturbing focus inside the bar.
		rt.yAnim.Jump(0)
		rt.scaleAnim.Jump(1)
	case snapNow:
		rt.yAnim.Jump(0)
		rt.scaleAnim.Jump(1)
		rt.opacityAnim.Jump(1)
	}

	if !rt.announced || next.count != rt.lastCount {
		rt.c.Announce(countSentence(rt.c, snap, next.count))
	}
	rt.announced = true
	rt.lastCount = next.count
}

func (rt *barRuntime) applyCleared(still, prevStill, snapNow bool) {
	if !rt.shown {
		return
	}
	if !rt.exitingSig.Peek() {
		// Read committed focus before disabling the disappearing children.
		rt.returnFocusIfInside()
		rt.announced = false
		rt.lastCount = 0
		rt.startExit(still, snapNow)
		if snapNow {
			rt.shown = false
		}
		return
	}
	// Already exiting: settle immediately if hidden/disabled/offscreen, or
	// drop spatial travel if reduced motion turns on mid-exit.
	if snapNow {
		rt.stopExitTimer()
		rt.yAnim.Jump(0)
		rt.scaleAnim.Jump(1)
		rt.opacityAnim.Jump(0)
		rt.exitingSig.Set(false)
		rt.mountedSig.Set(false)
		rt.snapSig.Set(nil)
		rt.shown = false
	} else if still && !prevStill {
		rt.yAnim.Jump(0)
		rt.scaleAnim.Jump(1)
	}
}

func (rt *barRuntime) startEntrance(still, snapNow bool) {
	if snapNow {
		rt.yAnim.Jump(0)
		rt.scaleAnim.Jump(1)
		rt.opacityAnim.Jump(1)
		return
	}
	if still {
		rt.yAnim.Jump(0)
		rt.scaleAnim.Jump(1)
		rt.opacityAnim.Jump(0)
		rt.opacityAnim.Animate(1, reducedEnterAnim)
		return
	}
	rt.yAnim.Jump(8)
	rt.scaleAnim.Jump(0.96)
	rt.opacityAnim.Jump(0)
	rt.yAnim.Animate(0, enterSpring)
	rt.scaleAnim.Animate(1, enterSpring)
	rt.opacityAnim.Animate(1, enterSpring)
}

func (rt *barRuntime) reverseExit(still, snapNow bool) {
	if snapNow {
		rt.yAnim.Jump(0)
		rt.scaleAnim.Jump(1)
		rt.opacityAnim.Jump(1)
		return
	}
	if still {
		rt.yAnim.Jump(0)
		rt.scaleAnim.Jump(1)
		rt.opacityAnim.Animate(1, reducedEnterAnim)
		return
	}
	rt.yAnim.Animate(0, enterSpring)
	rt.scaleAnim.Animate(1, enterSpring)
	rt.opacityAnim.Animate(1, enterSpring)
}

func (rt *barRuntime) startExit(still, snapNow bool) {
	rt.stopExitTimer()
	if snapNow {
		rt.yAnim.Jump(0)
		rt.scaleAnim.Jump(1)
		rt.opacityAnim.Jump(0)
		rt.exitingSig.Set(false)
		rt.mountedSig.Set(false)
		rt.snapSig.Set(nil)
		return
	}
	dur := exitDuration
	fadeA := exitFadeAnim
	if still {
		dur = reducedExitDuration
		fadeA = reducedExitFadeAnim
		rt.yAnim.Jump(0)
		rt.scaleAnim.Jump(1)
	} else {
		rt.yAnim.Animate(6, exitTravelAnim)
		rt.scaleAnim.Animate(0.985, exitTravelAnim)
	}
	rt.opacityAnim.Animate(0, fadeA)
	rt.exitingSig.Set(true)
	rt.cancelExit = rt.c.After(dur, func() {
		rt.cancelExit = nil
		if !*rt.alive || !rt.exitingSig.Peek() {
			return
		}
		rt.exitingSig.Set(false)
		rt.mountedSig.Set(false)
		rt.snapSig.Set(nil)
	})
}

func buildBar(
	c *ui.Context,
	tokens ui.Reader[*theme.Tokens],
	rt *barRuntime,
	reduced ui.Reader[bool],
	canAnimateContent ui.Reader[bool],
	disabled ui.Reader[bool],
	peekCount func() int,
	liveActions func() []Action,
) {
	wrap := ui.Row().Style(
		s.NoShrink(true),
		s.MinHeight(0),
		s.MaxWidth(s.Percent(100)),
		s.MinWidth(0),
		ui.LivePose(ui.AnimatedPose{Y: rt.yAnim, Scale: rt.scaleAnim}),
	)

	wrap.Children(func() {
		bar := ui.Row().
			Role(ui.RoleToolbar).
			Label(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectionBarLabel", nil)
			}).
			Description(func() string {
				snap := rt.snapSig.Get()
				if snap == nil {
					return ""
				}
				return countSentence(c, snap, snap.count)
			}).
			Disabled(rt.exitingSig.Get).
			DimDisabled(false).
			AccessHidden(rt.exitingSig.Get).
			Style(
				s.MinHeight(barMinHeight),
				s.NoShrink(true),
				s.MaxWidth(s.Percent(100)),
				s.MinWidth(0),
				s.Padding(6, 8),
				s.Gap(theme.SpaceInline),
				s.Align(s.Center),
				s.Wrap(true),
				ui.LiveOpacity(rt.opacityAnim),
			)
		if rt.o.Floating {
			paintutil.FloatingSurface(bar, tokens)
		} else {
			bar.Style(
				paintutil.SurfaceBase(tokens),
				paintutil.ControlRadius(tokens),
				paintutil.HairlineBorder(tokens),
			)
		}

		bar.Children(func() {
			countBlock(c, tokens, rt.snapSig, reduced, canAnimateContent)
			actionButtons(rt, disabled, peekCount, liveActions)
			clearButton(c, rt, disabled, peekCount)
		})
	})
}

func countBlock(
	c *ui.Context,
	tokens ui.Reader[*theme.Tokens],
	snapSig *ui.Signal[*barSnapshot],
	reduced ui.Reader[bool],
	canAnimateContent ui.Reader[bool],
) {
	countStrMemo := ui.NewMemo(func() string {
		snap := snapSig.Get()
		if snap == nil {
			return "0"
		}
		return strconv.Itoa(snap.count)
	})
	nounStrMemo := ui.NewMemo(func() string {
		snap := snapSig.Get()
		if snap == nil {
			return ""
		}
		return nounFor(c, snap, snap.count)
	})
	countWidthMemo := ui.NewMemo(func() float32 {
		tok := tokens.Get()
		_ = c.Locale()
		_ = c.Zoom()
		return countSlotWidth(c, tok, snapSig.Get())
	})
	nounWidthMemo := ui.NewMemo(func() float32 {
		tok := tokens.Get()
		_ = c.Locale()
		_ = c.Zoom()
		return nounSlotWidth(c, tok, snapSig.Get())
	})

	block := ui.Row().Style(
		s.Shrink(1),
		s.MinWidth(0),
		s.MaxWidth(s.Percent(100)),
		s.Align(s.Center),
		s.Gap(theme.SpaceMicro),
		s.PaddingEnd(10),
		s.BorderWidth(s.Pad(0, 1, 0, 0).Logical()),
		paintutil.BorderBase(tokens),
	)

	block.Children(func() {
		ui.DynamicOn(canAnimateContent.Get, func(animated bool) {
			countEl := ui.Text(countStrMemo.Get).Style(
				s.NoShrink(true),
				s.TextAlign(s.End),
				s.FontWeight(s.Semibold),
				s.FontFeatures("tnum"),
				s.SingleLine(true),
				s.Width(countWidthMemo.Get),
				paintutil.BodySize(tokens),
			)
			// Match scoped reduced motion on numeric rolling: fade digits in
			// place without vertical travel when reduced, and mount plain text
			// when not paint-visible so native ContentTransition never animates
			// out of view.
			if animated {
				ui.Watch(reduced.Get, func(still, _ bool) {
					if countEl.Valid() {
						countEl.ContentTransition(ui.ContentTransition{Numeric: !still})
					}
				})
			}

			nounEl := ui.Text(nounStrMemo.Get).Style(
				s.MinWidth(0),
				s.Shrink(1),
				s.FontWeight(s.Medium),
				s.SingleLine(true),
				s.Ellipsis("…"),
				s.Width(nounWidthMemo.Get),
				paintutil.BodySize(tokens),
				paintutil.MutedText(tokens),
			)
			if animated {
				nounEl.ContentTransition(ui.ContentTransition{})
			}
		})
	})
}

func countSlotWidth(c *ui.Context, tok *theme.Tokens, snap *barSnapshot) float32 {
	var n int
	if snap != nil {
		n = max(snap.total, snap.count)
	}
	digits := len(strconv.Itoa(n))
	if digits < countSlotMinDigits {
		digits = countSlotMinDigits
	}
	sample := strings.Repeat("0", digits)
	attr := s.Of(s.FontSize(tok.Typography.Body), s.FontWeight(s.Semibold), s.FontFeatures("tnum"))
	if tok.Typography.UIFont != "" {
		attr = s.Of(s.Font(tok.Typography.UIFont), attr)
	}
	return c.ShapeText(sample, attr, 0).Width + 2
}

func nounSlotWidth(c *ui.Context, tok *theme.Tokens, snap *barSnapshot) float32 {
	attr := s.Of(s.FontSize(tok.Typography.Body), s.FontWeight(s.Medium))
	if tok.Typography.UIFont != "" {
		attr = s.Of(s.Font(tok.Typography.UIFont), attr)
	}
	w := max(
		c.ShapeText(nounFor(c, snap, 1), attr, 0).Width,
		c.ShapeText(nounFor(c, snap, 2), attr, 0).Width,
	)
	return min(w+1, nounSlotMaxWidth)
}

func nounFor(c *ui.Context, snap *barSnapshot, count int) string {
	loc := i18n.ResolveLocaleIn(c)
	if count == 1 {
		if snap != nil && snap.noun != "" {
			return snap.noun
		}
		return i18n.TextFor(loc, "selectionBarItem", nil)
	}
	if snap != nil && snap.nounPlural != "" {
		return snap.nounPlural
	}
	if snap != nil && snap.noun != "" {
		return snap.noun
	}
	return i18n.TextFor(loc, "selectionBarItems", nil)
}

func countSentence(c *ui.Context, snap *barSnapshot, count int) string {
	loc := i18n.ResolveLocaleIn(c)
	return i18n.TextFor(loc, "selectionBarAnnounce", map[string]any{
		"count": count,
		"noun":  nounFor(c, snap, count),
	})
}
