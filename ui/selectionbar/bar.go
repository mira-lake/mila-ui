package selectionbar

import (
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Action is one bulk action supplied by the host. ID is the stable identity
// used for layout state and must be unique among the bar's actions; Label is
// presentation and may be translated. Nil OnClick renders the action disabled.
// The host owns execution, availability and any confirmation workflow.
type Action struct {
	ID          string
	Label       string
	Icon        *ui.SVG
	Destructive bool
	Disabled    bool
	Busy        bool
	OnClick     func()
}

// Options configures one selection bar from host-owned facts. Count must be
// the current selection size; Total is the number of selectable objects and is
// used only to reserve the count slot so action positions stay fixed. Noun and
// NounPlural name the selected objects for the visible and announced count;
// empty values use localized "item"/"items". OnClear only reports the intent to
// clear and must reset the host's selection. Floating selects the raised
// bounded-container appearance; placement remains with the caller. ReturnFocus
// or ReturnFocusFunc, when set, receives focus if the keyboard focus is still
// inside the bar when the host clears the selection, including after
// asynchronous actions. ReduceMotion removes surface travel and digit rolling
// while keeping fades. Optional *Func fields override their static counterparts
// reactively when non-nil.
type Options struct {
	Count            int
	CountFunc        func() int
	Total            int
	TotalFunc        func() int
	Actions          []Action
	ActionsFunc      func() []Action
	Noun             string
	NounFunc         func() string
	NounPlural       string
	NounPluralFunc   func() string
	OnClear          func()
	Floating         bool
	FloatingFunc     func() bool
	ReturnFocus      *ui.Element
	ReturnFocusFunc  func() ui.Element
	ReduceMotion     bool
	ReduceMotionFunc func() bool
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
	probeOverlayStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.MinWidth(1),
		s.MinHeight(1),
	)
)

type barSnapshot struct {
	count      int
	total      int
	actions    []Action
	noun       string
	nounPlural string
	floating   bool
}

// Bar renders the selection bar for the current host facts. Mount it once
// inside the view that owns the selection, even while Count is zero: the
// returned element is a zero-height placement slot that lets an exit finish
// and keeps entrance state local to this instance. Count, actions and
// callbacks remain host-owned.
func Bar(o Options) ui.Element {
	c := ui.Current()
	reduced := combineReduce(o.ReduceMotion, o.ReduceMotionFunc)

	readCount := func() int {
		v := o.Count
		if o.CountFunc != nil {
			v = o.CountFunc()
		}
		if v < 0 {
			return 0
		}
		return v
	}
	readTotal := func() int {
		if o.TotalFunc != nil {
			return o.TotalFunc()
		}
		return o.Total
	}
	readActions := func() []Action {
		if o.ActionsFunc != nil {
			return o.ActionsFunc()
		}
		return o.Actions
	}
	readNoun := func() string {
		if o.NounFunc != nil {
			return o.NounFunc()
		}
		return o.Noun
	}
	readNounPlural := func() string {
		if o.NounPluralFunc != nil {
			return o.NounPluralFunc()
		}
		return o.NounPlural
	}
	readFloating := func() bool {
		if o.FloatingFunc != nil {
			return o.FloatingFunc()
		}
		return o.Floating
	}
	resolveReturnFocus := func() ui.Element {
		if o.ReturnFocusFunc != nil {
			return ui.Untrack(o.ReturnFocusFunc)
		}
		if o.ReturnFocus != nil {
			return *o.ReturnFocus
		}
		return ui.Element{}
	}

	// The wrapper is the retained identity for this bar. It stays content-sized
	// so a floating host can center it inside its own bounded container.
	root := ui.Row().Style(
		s.NoShrink(true),
		s.MinHeight(0),
		s.MaxWidth(s.Percent(100)),
		s.MinWidth(0),
	)
	probe := attachScopeProbe(c, root)
	tokens := probe.tokens()
	inView := probe.inView()
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	yAnim := ui.NewAnimated(0, enterSpring)
	scaleAnim := ui.NewAnimated(1, enterSpring)
	opacityAnim := ui.NewAnimated(1, enterSpring)

	initCount := ui.Untrack(readCount)
	initSnap := barSnapshot{}
	if initCount > 0 {
		initSnap = barSnapshot{
			count:      initCount,
			total:      ui.Untrack(readTotal),
			actions:    slices.Clone(ui.Untrack(readActions)),
			noun:       ui.Untrack(readNoun),
			nounPlural: ui.Untrack(readNounPlural),
			floating:   ui.Untrack(readFloating),
		}
	}

	mountedSig := ui.NewSignal(initCount > 0).OwnedWrite()
	exitingSig := ui.NewSignal(false).OwnedWrite()
	snapSig := ui.NewSignalFunc(initSnap, nil).OwnedWrite()

	var cancelExit func()
	stopExitTimer := func() {
		if cancelExit != nil {
			cancelExit()
			cancelExit = nil
		}
	}
	alive := true
	ui.OnCleanup(func() {
		alive = false
		stopExitTimer()
	})

	startEntrance := func(still, snapNow bool) {
		if snapNow {
			yAnim.Jump(0)
			scaleAnim.Jump(1)
			opacityAnim.Jump(1)
			return
		}
		if still {
			yAnim.Jump(0)
			scaleAnim.Jump(1)
			opacityAnim.Jump(0)
			opacityAnim.Animate(1, reducedEnterAnim)
			return
		}
		yAnim.Jump(8)
		scaleAnim.Jump(0.96)
		opacityAnim.Jump(0)
		yAnim.Animate(0, enterSpring)
		scaleAnim.Animate(1, enterSpring)
		opacityAnim.Animate(1, enterSpring)
	}

	startExit := func(still, snapNow bool) {
		stopExitTimer()
		if snapNow {
			yAnim.Jump(0)
			scaleAnim.Jump(1)
			opacityAnim.Jump(0)
			exitingSig.Set(false)
			mountedSig.Set(false)
			snapSig.Set(barSnapshot{})
			return
		}
		dur := exitDuration
		fadeA := exitFadeAnim
		if still {
			dur = reducedExitDuration
			fadeA = reducedExitFadeAnim
			yAnim.Jump(0)
			scaleAnim.Jump(1)
		} else {
			yAnim.Animate(6, exitTravelAnim)
			scaleAnim.Animate(0.985, exitTravelAnim)
		}
		opacityAnim.Animate(0, fadeA)
		exitingSig.Set(true)
		cancelExit = c.After(dur, func() {
			cancelExit = nil
			if !alive || !exitingSig.Peek() {
				return
			}
			exitingSig.Set(false)
			mountedSig.Set(false)
			snapSig.Set(barSnapshot{})
		})
	}

	shown := false
	lastCount := 0
	announced := false

	var latestActions []Action
	var actionsSeq uint64
	actionsGenMemo := ui.NewMemoFunc(func() uint64 {
		latestActions = slices.Clone(readActions())
		actionsSeq++
		return actionsSeq
	}, nil)

	type hostFacts struct {
		count      int
		total      int
		actionsGen uint64
		noun       string
		nounPlural string
		floating   bool
		still      bool
		hidden     bool
		active     bool
		disabled   bool
		visible    bool
	}

	ui.Watch(func() hostFacts {
		return hostFacts{
			count:      readCount(),
			total:      readTotal(),
			actionsGen: actionsGenMemo.Get(),
			noun:       readNoun(),
			nounPlural: readNounPlural(),
			floating:   readFloating(),
			still:      reduced.Get(),
			hidden:     winHidden.Get(),
			active:     winActive.Get(),
			disabled:   probe.getDisabled(),
			visible:    inView.Get(),
		}
	}, func(next, prev hostFacts) {
		snapNow := next.hidden || !next.active || !next.visible || next.disabled

		if next.count > 0 {
			wasShown := shown
			wasExiting := exitingSig.Peek()
			stopExitTimer()
			exitingSig.Set(false)

			snap := barSnapshot{
				count:      next.count,
				total:      next.total,
				actions:    slices.Clone(latestActions),
				noun:       next.noun,
				nounPlural: next.nounPlural,
				floating:   next.floating,
			}
			snapSig.Set(snap)
			mountedSig.Set(true)

			if !wasShown {
				shown = true
				announced = false
				lastCount = 0
				startEntrance(next.still, snapNow)
			} else if wasExiting {
				if snapNow {
					yAnim.Jump(0)
					scaleAnim.Jump(1)
					opacityAnim.Jump(1)
				} else if next.still {
					yAnim.Jump(0)
					scaleAnim.Jump(1)
					opacityAnim.Animate(1, reducedEnterAnim)
				} else {
					yAnim.Animate(0, enterSpring)
					scaleAnim.Animate(1, enterSpring)
					opacityAnim.Animate(1, enterSpring)
				}
			} else if next.still && !prev.still {
				// Live ReduceMotion settles spatial entrance travel without
				// restarting it later or disturbing focus inside the bar.
				yAnim.Jump(0)
				scaleAnim.Jump(1)
			} else if snapNow {
				yAnim.Jump(0)
				scaleAnim.Jump(1)
				opacityAnim.Jump(1)
			}

			if !announced || next.count != lastCount {
				c.Announce(countSentence(c, snap, next.count))
			}
			announced = true
			lastCount = next.count
			return
		}

		// next.count == 0
		if !shown {
			return
		}
		if !exitingSig.Peek() {
			// Read committed focus before disabling the disappearing children.
			// Handles clear button, async actions, and external count clears
			// without pulling focus back when focus moved elsewhere.
			if ui.Untrack(root.FocusWithin) {
				if target := resolveReturnFocus(); target.Valid() {
					target.Focus()
				}
			}
			announced = false
			lastCount = 0
			startExit(next.still, snapNow)
			if snapNow {
				shown = false
			}
			return
		}
		// Already exiting: settle immediately if hidden/disabled/offscreen, or
		// drop spatial travel if ReduceMotion turns on mid-exit.
		if snapNow {
			stopExitTimer()
			yAnim.Jump(0)
			scaleAnim.Jump(1)
			opacityAnim.Jump(0)
			exitingSig.Set(false)
			mountedSig.Set(false)
			snapSig.Set(barSnapshot{})
			shown = false
		} else if next.still && !prev.still {
			yAnim.Jump(0)
			scaleAnim.Jump(1)
		}
	})

	// Clear shown flag when the exit timer finishes naturally.
	ui.Watch(mountedSig.Get, func(mounted, _ bool) {
		if !mounted {
			shown = false
			announced = false
			lastCount = 0
		}
	})

	root.Children(func() {
		canAnimateContent := ui.NewMemo(func() bool {
			return inView.Get() && !winHidden.Get() && winActive.Get() && !probe.getDisabled()
		})
		ui.Show(mountedSig.Get, func() {
			buildBar(c, tokens, snapSig, exitingSig, reduced, canAnimateContent, probe, readCount, readActions, o, yAnim, scaleAnim, opacityAnim)
		})
	})

	return root
}

func buildBar(
	c *ui.Context,
	tokens ui.Reader[*theme.Tokens],
	snapSig *ui.Signal[barSnapshot],
	exitingSig *ui.Signal[bool],
	reduced ui.Reader[bool],
	canAnimateContent ui.Reader[bool],
	probe *scopeProbe,
	readCount func() int,
	readActions func() []Action,
	o Options,
	yAnim, scaleAnim, opacityAnim *ui.Animated,
) {
	wrap := ui.Row().Style(
		s.NoShrink(true),
		s.MinHeight(0),
		s.MaxWidth(s.Percent(100)),
		s.MinWidth(0),
		ui.LivePose(ui.AnimatedPose{Y: yAnim, Scale: scaleAnim}),
	)

	wrap.Children(func() {
		bar := ui.Row().
			Role(ui.RoleToolbar).
			Label(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectionBarLabel", nil)
			}).
			Description(func() string {
				snap := snapSig.Get()
				return countSentence(c, snap, snap.count)
			}).
			Disabled(exitingSig.Get).
			DimDisabled(false).
			AccessHidden(exitingSig.Get).
			MaterialFunc(func() ui.Material {
				if !snapSig.Get().floating {
					return nil
				}
				return tokens.Get().FloatingMaterial()
			}).
			Style(
				s.MinHeight(barMinHeight),
				s.NoShrink(true),
				s.MaxWidth(s.Percent(100)),
				s.MinWidth(0),
				s.Padding(6, 8),
				s.Gap(theme.SpaceInline),
				s.Align(s.Center),
				s.Wrap(true),
				ui.LiveOpacity(opacityAnim),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					if snapSig.Get().floating {
						return tok.FloatingStyle()
					}
					return s.Of(
						s.Background(tok.Surface.Base),
						s.Radius(tok.Radius.Control),
						s.BorderWidth(theme.BorderWidthBase),
						s.BorderColor(tok.Border.Base),
					)
				}),
			)

		// A secondary button can transfer capture between toolbar actions.
		var secondaryPress bool
		bar.ObserveInput(func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputPointerDown:
				secondaryPress = ev.Button != 0
				probe.rejectRelease = false
			case ui.InputPointerUp:
				probe.rejectRelease = secondaryPress && ev.Button == 0
				secondaryPress = false
				if probe.rejectRelease {
					c.Post(func() { probe.rejectRelease = false })
				}
			case ui.InputKeyDown:
				probe.rejectRelease = false
			}
		})
		bar.Children(func() {
			countBlock(c, tokens, snapSig, reduced, canAnimateContent, o)
			actionButtons(c, snapSig, exitingSig, reduced, probe, readCount, readActions, o)
			clearButton(c, exitingSig, reduced, probe, readCount, o)
		})
	})
}

func countBlock(
	c *ui.Context,
	tokens ui.Reader[*theme.Tokens],
	snapSig *ui.Signal[barSnapshot],
	reduced ui.Reader[bool],
	canAnimateContent ui.Reader[bool],
	o Options,
) {
	countStrMemo := ui.NewMemo(func() string {
		return strconv.Itoa(snapSig.Get().count)
	})
	nounStrMemo := ui.NewMemo(func() string {
		snap := snapSig.Get()
		return nounFor(c, snap, snap.count)
	})
	countWidthMemo := ui.NewMemo(func() float32 {
		tok := tokens.Get()
		_ = c.Locale()
		_ = c.Zoom()
		snap := snapSig.Get()
		return countSlotWidth(c, tok, snap)
	})
	nounWidthMemo := ui.NewMemo(func() float32 {
		tok := tokens.Get()
		_ = c.Locale()
		_ = c.Zoom()
		snap := snapSig.Get()
		return nounSlotWidth(c, tok, snap)
	})

	block := ui.Row().Style(
		s.Shrink(1),
		s.MinWidth(0),
		s.MaxWidth(s.Percent(100)),
		s.Align(s.Center),
		s.Gap(theme.SpaceMicro),
		s.PaddingEnd(10),
		s.BorderWidth(s.Pad(0, 1, 0, 0).Logical()),
		s.Dynamic(func() s.Attr {
			return s.BorderColor(tokens.Get().Border.Base)
		}),
	)

	block.Children(func() {
		ui.DynamicOn(canAnimateContent.Get, func(animated bool) {
			countEl := ui.Text(countStrMemo.Get).Style(
				s.NoShrink(true),
				s.TextAlign(s.End),
				s.FontWeight(s.Semibold),
				s.FontFeatures("tnum"),
				s.SingleLine(true),
				s.Dynamic(func() s.Attr {
					return s.Of(
						s.Width(countWidthMemo.Get()),
						s.FontSize(tokens.Get().Typography.Body),
					)
				}),
			)
			// Match instance ReduceMotion with system ReduceMotion on numeric rolling:
			// update ContentTransition whenever reduced changes so reduced motion
			// fades digits in place without vertical travel. When not paint-visible
			// (offscreen, hidden, inactive, or disabled), mount plain text so native
			// ContentTransition never starts or continues animating out of view.
			if animated {
				if o.ReduceMotion && o.ReduceMotionFunc == nil {
					countEl.ContentTransition(ui.ContentTransition{Numeric: false})
				} else {
					ui.Watch(func() bool {
						_ = c.Preferences()
						return reduced.Get()
					}, func(still, _ bool) {
						if countEl.Valid() {
							countEl.ContentTransition(ui.ContentTransition{Numeric: !still})
						}
					})
				}
			}

			nounEl := ui.Text(nounStrMemo.Get).Style(
				s.MinWidth(0),
				s.Shrink(1),
				s.FontWeight(s.Medium),
				s.SingleLine(true),
				s.Ellipsis("…"),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.Width(nounWidthMemo.Get()),
						s.FontSize(tok.Typography.Body),
						s.TextColor(tok.Text.Muted),
					)
				}),
			)
			if animated {
				nounEl.ContentTransition(ui.ContentTransition{})
			}
		})
	})
}

func countSlotWidth(c *ui.Context, tok *theme.Tokens, snap barSnapshot) float32 {
	n := max(snap.total, snap.count)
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

func nounSlotWidth(c *ui.Context, tok *theme.Tokens, snap barSnapshot) float32 {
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

func nounFor(c *ui.Context, snap barSnapshot, count int) string {
	loc := i18n.ResolveLocaleIn(c)
	if count == 1 {
		if snap.noun != "" {
			return snap.noun
		}
		return i18n.TextFor(loc, "selectionBarItem", nil)
	}
	if snap.nounPlural != "" {
		return snap.nounPlural
	}
	if snap.noun != "" {
		return snap.noun
	}
	return i18n.TextFor(loc, "selectionBarItems", nil)
}

func countSentence(c *ui.Context, snap barSnapshot, count int) string {
	loc := i18n.ResolveLocaleIn(c)
	return i18n.TextFor(loc, "selectionBarAnnounce", map[string]any{
		"count": count,
		"noun":  nounFor(c, snap, count),
	})
}

func combineReduce(local bool, fn func() bool) ui.Reader[bool] {
	if fn != nil {
		return motion.Reduced(fn)
	}
	return motion.Reduced(local)
}

type scopeProbe struct {
	box           ui.Element
	sentinel      ui.Element
	disabledSize  ui.Reader[ui.Size]
	rejectRelease bool
	baseTokens    ui.Reader[*theme.Tokens]
	overrideTheme *ui.Signal[*ui.Theme]
	alive         bool
}

type scopedTokensReader struct {
	base     ui.Reader[*theme.Tokens]
	override *ui.Signal[*ui.Theme]
}

// Get reads the nearest theme tokens and tracks dependencies.
func (r scopedTokensReader) Get() *theme.Tokens {
	if r.override != nil {
		if nt := r.override.Get(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
	}
	return r.base.Get()
}

// Peek reads the nearest theme tokens without subscribing.
func (r scopedTokensReader) Peek() *theme.Tokens {
	if r.override != nil {
		if nt := r.override.Peek(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
	}
	return r.base.Peek()
}

func attachScopeProbe(c *ui.Context, host ui.Element) *scopeProbe {
	p := &scopeProbe{
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		alive:         true,
	}
	if !host.Valid() {
		return p
	}
	ui.OnCleanup(func() { p.alive = false })
	var probeBox ui.Element
	host.Children(func() {
		probeBox = ui.Box().
			Style(probeOverlayStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	p.box = probeBox
	// Size publishes inherited availability after layout. The singular
	// pose also answers input that arrives before the next layout.
	probeBox.Children(func() {
		p.sentinel = ui.Box().Style(s.Position(s.Absolute), s.Size(0),
			s.Disabled(s.Width(1), s.Pose(s.Transform{SkewX: 45, SkewY: 45}))).
			PassThrough(true).IgnoreInput(true).AccessHidden(true)
	})
	p.disabledSize = p.sentinel.Size()

	// Recheck the live scope at delivery so a theme change and reversal
	// between paints cannot publish an obsolete override.
	readOverride := func() *ui.Theme {
		var nt *ui.Theme
		if probeBox.Valid() {
			probeBox.Children(func() { nt = ui.Untrack(c.Theme) })
		}
		base := p.baseTokens.Peek()
		if nt == nil || (base != nil && base.Native != nil && *nt == *base.Native) {
			return nil
		}
		if prev := p.overrideTheme.Peek(); prev != nil && *prev == *nt {
			return prev
		}
		return nt
	}
	var queued bool
	probeBox.Draw(func(*ui.Painter, ui.Rect) {
		if !p.alive || queued || readOverride() == p.overrideTheme.Peek() {
			return
		}
		queued = true
		c.Post(func() {
			queued = false
			if p.alive && probeBox.Valid() {
				if nt := readOverride(); nt != p.overrideTheme.Peek() {
					if nt != nil {
						cp := *nt
						nt = &cp
					}
					p.overrideTheme.Set(nt)
				}
			}
		})
	})
	return p
}

func (p *scopeProbe) tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return scopedTokensReader{base: p.baseTokens, override: p.overrideTheme}
}

func (p *scopeProbe) getDisabled() bool {
	if p == nil {
		return false
	}
	return p.disabledSize.Get().Width > 0
}

func (p *scopeProbe) peekDisabled() bool {
	if p == nil {
		return false
	}
	if !p.alive || !p.sentinel.Valid() {
		return true
	}
	_, _, ok := p.sentinel.WindowToLocal(0, 0)
	return !ok || p.rejectRelease
}

func (p *scopeProbe) inView() ui.Reader[bool] {
	if p == nil || !p.box.Valid() {
		return ui.NewSignal(false)
	}
	return p.box.InView(ui.InViewOptions{})
}
