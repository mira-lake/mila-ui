package notification

import (
	"fmt"
	"slices"
	"sync/atomic"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Tone selects an optional semantic icon. The surface stays neutral.
type Tone uint8

const (
	NotificationPlain Tone = iota
	NotificationInfo
	NotificationSuccess
	NotificationWarning
	NotificationError
)

// Options describes a transient window notification, not a task or
// delivery receipt. Reusing ID replaces that notice and restarts its countdown.
// Duration defaults to 4.5 seconds (8 with an Action); negative means persistent.
// Progress measures remaining display time, never business progress. Hovering
// the stack pauses time unless NoPauseOnHover; keyboard focus and hidden windows
// always pause it. The Action button calls OnAction and dismisses the notice.
// OnClose runs on dismissal, timeout or capacity eviction, but not on an
// in-place replacement.
type Options struct {
	ID, Title, Description string
	Tone                   Tone
	Duration               time.Duration
	ShowProgress           bool
	NoPauseOnHover         bool
	Action                 string
	OnAction, OnClose      func()
}

// State belongs to one window, alongside its single viewport.
// The zero value is ready to use. Native MyGo owns the overlay, announcements,
// action/close controls and Escape. Managed clocks add optional hover-independent
// timeouts, cancelable timers, and paint-only countdowns to that base.
// Call all methods on the UI thread; do not copy a state after first use.
// Keep rendering NotificationViewport even when the originating page is hidden.
type State struct {
	ctx               *ui.Context
	vp                *viewportController
	idPrefix          uint64
	nextID            uint64
	nextNativeID      uint64
	clocks            []*notificationClock
	keyboardFocusedID string
	focusNext         string
}

const notificationLimit = 3

var statePrefixSeq atomic.Uint64

type notificationClock struct {
	id            string
	nativeID      string
	gen           uint64
	cardSeq       uint64
	optsSig       *ui.Signal[Options]
	life, left    time.Duration
	at            time.Time
	unmountedAt   time.Time
	paused        bool
	active        bool
	cancelTimer   func()
	actionEl      ui.Element
	closeEl       ui.Element
	actionFocused bool
	closeFocused  bool
	barStop       func()
	barRepaint    func()
}

func (c *notificationClock) stopTimer() {
	if c == nil {
		return
	}
	if c.cancelTimer != nil {
		c.cancelTimer()
		c.cancelTimer = nil
	}
}

func (c *notificationClock) stopBar() {
	if c != nil && c.barStop != nil {
		c.barStop()
	}
}

func (c *notificationClock) repaintBar() {
	if c != nil && c.barRepaint != nil {
		c.barRepaint()
	}
}

func (c *notificationClock) isFocused() bool {
	if c == nil {
		return false
	}
	if c.actionEl.Valid() && c.actionEl.Focused() {
		return true
	}
	if c.closeEl.Valid() && c.closeEl.Focused() {
		return true
	}
	return c.actionFocused || c.closeFocused
}

func (c *notificationClock) isActionFocused() bool {
	if c == nil {
		return false
	}
	if c.actionEl.Valid() {
		return c.actionEl.Focused()
	}
	return c.actionFocused
}

func (st *State) context() *ui.Context {
	if st.ctx != nil {
		return st.ctx
	}
	c := ui.Current()
	st.ctx = c
	return c
}

func (st *State) ensurePrefix() {
	if st.idPrefix == 0 {
		st.idPrefix = statePrefixSeq.Add(1)
	}
}

func (st *State) clockByID(id string) *notificationClock {
	if st == nil || id == "" {
		return nil
	}
	for _, cl := range st.clocks {
		if cl.active && cl.id == id {
			return cl
		}
	}
	return nil
}

func (st *State) clockByNativeID(nativeID string) *notificationClock {
	if st == nil || nativeID == "" {
		return nil
	}
	for _, cl := range st.clocks {
		if cl.active && cl.nativeID == nativeID {
			return cl
		}
	}
	return nil
}

func (st *State) nextNativeToastID() string {
	st.ensurePrefix()
	st.nextNativeID++
	return fmt.Sprintf("\x00mila-notification:%d:%d", st.idPrefix, st.nextNativeID)
}

func (st *State) makeToastOnClose(clock *notificationClock) func() {
	return func() {
		if !clock.active {
			return
		}
		clock.stopTimer()
		clock.stopBar()
		focused := st.keyboardFocusedID == clock.id && clock.isFocused()
		curOpts := clock.optsSig.Peek()
		clock.active = false
		clock.actionFocused = false
		clock.closeFocused = false
		clock.actionEl = ui.Element{}
		clock.closeEl = ui.Element{}
		if i := slices.Index(st.clocks, clock); i >= 0 {
			st.clocks = slices.Delete(st.clocks, i, i+1)
			if st.keyboardFocusedID == clock.id {
				st.keyboardFocusedID = ""
			}
			if focused || st.focusNext == clock.id {
				st.focusNext = ""
				if len(st.clocks) > 0 {
					st.focusNext = st.clocks[min(i, len(st.clocks)-1)].id
				}
			}
		}
		oldSeq := clock.cardSeq
		clock.cardSeq = 0
		if st.vp != nil {
			st.vp.forgetSeq(clock.nativeID)
			if oldSeq != 0 {
				st.vp.unregisterCard(oldSeq)
			}
		}
		if curOpts.OnClose != nil {
			curOpts.OnClose()
		}
		if st.focusNext != "" {
			st.scheduleFocusNext()
		}
		st.syncTimers()
	}
}

func (st *State) nativeToast(clock *notificationClock, o Options) ui.Toast {
	return ui.Toast{
		ID:          clock.nativeID,
		Title:       o.Title,
		Description: o.Description,
		Timeout:     -1,
		Action:      o.Action,
		OnAction: func() {
			if fn := clock.optsSig.Peek().OnAction; fn != nil {
				fn()
			}
		},
		OnClose: st.makeToastOnClose(clock),
	}
}

func defaultDuration(o Options) time.Duration {
	if o.Duration != 0 {
		return o.Duration
	}
	if o.Action != "" {
		return 8 * time.Second
	}
	return 4500 * time.Millisecond
}

// Show opens or replaces a notice. At most three are retained; opening a fourth
// dismisses the oldest. The returned ID can be used to update or close it.
// Labels and callbacks belong to the host; this method performs no host I/O.
func (st *State) Show(o Options) string {
	if st == nil {
		return ""
	}
	c := st.context()
	life := defaultDuration(o)
	now := c.Now()

	if o.ID != "" {
		if existing := st.clockByID(o.ID); existing != nil {
			hadActionFocus := st.keyboardFocusedID == existing.id && existing.isActionFocused()
			existing.stopTimer()
			existing.gen++
			existing.life = life
			existing.left = life
			existing.at = now
			existing.unmountedAt = time.Time{}
			existing.paused = false
			existing.optsSig.Set(o)
			if hadActionFocus && o.Action == "" {
				existing.actionFocused = false
				if existing.closeEl.Valid() {
					existing.closeEl.Focus()
				} else {
					st.focusNext = existing.id
					st.scheduleFocusNext()
				}
			}
			if st.vp == nil || st.vp.unmounted {
				// Before a custom NotificationViewport binds this State, keep
				// MyGo's native toast entry synchronized so default cards show
				// the updated text and invoke the latest action/close callbacks.
				c.AddToast(st.nativeToast(existing, o))
			} else {
				say := o.Title
				if o.Description != "" {
					say += ". " + o.Description
				}
				c.Announce(say)
			}
			st.syncTimers()
			existing.repaintBar()
			return existing.id
		}
	}

	if o.ID == "" {
		st.ensurePrefix()
		st.nextID++
		o.ID = fmt.Sprintf("mila-notice-%d-%d", st.idPrefix, st.nextID)
	}

	clock := &notificationClock{
		id:       o.ID,
		nativeID: st.nextNativeToastID(),
		gen:      1,
		optsSig:  ui.NewSignalFunc(o, func(a, b Options) bool { return false }).OwnedWrite(),
		life:     life,
		left:     life,
		at:       now,
		active:   true,
	}
	st.clocks = append(st.clocks, clock)
	if st.vp != nil {
		st.vp.forgetSeq(clock.nativeID)
	}

	clock.nativeID = c.AddToast(st.nativeToast(clock, o))

	if len(st.clocks) > notificationLimit {
		oldest := st.clocks[0]
		if oldest.active {
			oldest.stopTimer()
			c.CloseToast(oldest.nativeID)
		}
	}

	st.syncTimers()
	return clock.id
}

// Dismiss closes the active notice with id. Empty and unknown IDs have no effect.
func (st *State) Dismiss(id string) {
	if st == nil || id == "" {
		return
	}
	clock := st.clockByID(id)
	if clock == nil {
		return
	}
	clock.stopTimer()
	st.context().CloseToast(clock.nativeID)
}

// DismissAll closes the original active notices. Notices opened or replaced
// by dismissal callbacks remain active.
func (st *State) DismissAll() {
	if st == nil || len(st.clocks) == 0 {
		return
	}
	type snapEntry struct {
		clock *notificationClock
		gen   uint64
	}
	snap := make([]snapEntry, len(st.clocks))
	for i, cl := range st.clocks {
		snap[i] = snapEntry{clock: cl, gen: cl.gen}
	}
	c := st.context()
	for _, entry := range snap {
		if entry.clock.active && entry.clock.gen == entry.gen {
			entry.clock.stopTimer()
			c.CloseToast(entry.clock.nativeID)
		}
	}
}

func (st *State) hasFocus() bool {
	if st == nil {
		return false
	}
	if st.focusNext != "" {
		return true
	}
	for _, cl := range st.clocks {
		if cl.active && cl.isFocused() {
			return true
		}
	}
	return false
}

func (st *State) scheduleFocusNext() {
	if st == nil || st.ctx == nil || st.focusNext == "" {
		return
	}
	if st.vp != nil {
		st.vp.bumpFocusPending()
	}
	c := st.ctx
	c.Post(func() {
		st.applyFocusNext()
	})
}

func (st *State) applyFocusNext() {
	if st == nil || st.focusNext == "" {
		return
	}
	if st.vp == nil || st.vp.unmounted {
		st.focusNext = ""
		st.keyboardFocusedID = ""
		if st.vp != nil {
			st.vp.bumpFocusPending()
		}
		return
	}
	id := st.focusNext
	target := st.clockByID(id)
	// Native toasts share the three visible slots. A handoff to a card
	// outside that window must not keep the visible stack paused.
	if target == nil || !st.vp.isCardMounted(target.nativeID) {
		st.focusNext = ""
		st.keyboardFocusedID = ""
		st.vp.bumpFocusPending()
		st.syncTimers()
		return
	}
	st.focusNext = ""
	st.keyboardFocusedID = target.id
	st.vp.bumpFocusPending()
	opts := target.optsSig.Peek()
	if opts.Action != "" && target.actionEl.Valid() {
		target.actionEl.Focus()
	} else if target.closeEl.Valid() {
		target.closeEl.Focus()
	}
	st.syncTimers()
}

func (st *State) pauseAllForUnmount() {
	if st == nil {
		return
	}
	st.keyboardFocusedID = ""
	st.focusNext = ""
	if st.ctx == nil {
		for _, cl := range st.clocks {
			cl.stopTimer()
			cl.stopBar()
		}
		return
	}
	now := st.ctx.Now()
	for _, cl := range st.clocks {
		cl.stopTimer()
		cl.stopBar()
		if !cl.active || cl.life < 0 {
			continue
		}
		if !cl.paused && !cl.at.IsZero() {
			cl.left = max(0, cl.left-max(time.Duration(0), now.Sub(cl.at)))
		}
		cl.at = now
		cl.unmountedAt = now
		cl.paused = true
	}
}

func (st *State) reconcileAfterMount() {
	if st == nil || st.ctx == nil {
		return
	}
	now := st.ctx.Now()
	var expired []*notificationClock
	for _, cl := range st.clocks {
		if !cl.active || cl.life < 0 {
			continue
		}
		if !cl.unmountedAt.IsZero() {
			elapsed := max(time.Duration(0), now.Sub(cl.unmountedAt))
			cl.left = max(0, cl.left-elapsed)
			cl.unmountedAt = time.Time{}
			cl.at = now
			cl.paused = false
			if cl.left <= 0 {
				expired = append(expired, cl)
			}
		}
	}
	for _, cl := range expired {
		if cl.active {
			cl.stopTimer()
			st.ctx.CloseToast(cl.nativeID)
		}
	}
	st.syncTimers()
}

func (st *State) retire() {
	if st == nil {
		return
	}
	st.keyboardFocusedID = ""
	st.focusNext = ""
	for _, cl := range st.clocks {
		cl.stopTimer()
		cl.stopBar()
	}
	st.DismissAll()
	st.vp = nil
}

func (st *State) syncTimers() {
	if st == nil || st.ctx == nil {
		return
	}
	vp := st.vp
	if vp == nil || vp.unmounted {
		// No mounted viewport owns timers right now.
		for _, cl := range st.clocks {
			cl.stopTimer()
		}
		return
	}

	c := st.ctx
	now := c.Now()
	hidden := c.WindowHidden().Peek()
	active := c.WindowActive().Peek()
	hover := vp.hoveredSig.Peek()
	vpFocus := vp.hasViewportFocus()
	focused := active && (vpFocus || st.hasFocus())
	if !focused && st.focusNext == "" {
		st.keyboardFocusedID = ""
	}

	var expired []*notificationClock
	for _, cl := range st.clocks {
		if !cl.active || cl.life < 0 {
			cl.stopTimer()
			continue
		}
		opts := cl.optsSig.Peek()
		wantPaused := hidden || focused || (hover && !opts.NoPauseOnHover)

		if !cl.paused {
			elapsed := max(time.Duration(0), now.Sub(cl.at))
			cl.left = max(0, cl.left-elapsed)
		}
		cl.at = now
		wasPaused := cl.paused
		cl.paused = wantPaused

		if cl.left <= 0 {
			cl.stopTimer()
			cl.stopBar()
			expired = append(expired, cl)
			continue
		}

		if wantPaused {
			cl.stopTimer()
			cl.stopBar()
			if !wasPaused {
				cl.repaintBar()
			}
			continue
		}

		// Running: ensure a single cancelable timer is scheduled.
		if cl.cancelTimer == nil {
			targetClock := cl
			targetGen := cl.gen
			cl.cancelTimer = c.After(cl.left, func() {
				targetClock.cancelTimer = nil
				if !targetClock.active || targetClock.gen != targetGen || targetClock.paused {
					return
				}
				targetClock.left = 0
				targetClock.stopBar()
				c.CloseToast(targetClock.nativeID)
			})
		}
		if wasPaused {
			cl.repaintBar()
		}
	}

	for _, cl := range expired {
		if cl.active {
			c.CloseToast(cl.nativeID)
		}
	}
}

// NotificationViewport styles the window's one native toast viewport using the
// default expanded top-end column. Call once in the window's root view, outside
// conditional pages. It does not steal focus or block the rest of the window.
// A nil state still renders native toasts without host-managed timers or focus tracking.
func NotificationViewport(st *State) ui.Element {
	return NotificationViewportWithOptions(st, NotificationViewportOptions{})
}

func notificationSymbol(status *theme.StatusTokens, tone Tone) (*ui.SVG, theme.Tone) {
	switch tone {
	case NotificationInfo:
		return icons.Info(), status.Info
	case NotificationSuccess:
		return icons.CircleCheck(), status.Success
	case NotificationWarning:
		return icons.TriangleAlert(), status.Warning
	case NotificationError:
		return icons.CircleX(), status.Danger
	default:
		return nil, status.Neutral
	}
}

type cardFace struct {
	depth       int
	tucked      bool
	collapsible bool
	compact     bool
	reduced     bool
	peekSpace   float32
	bottom      bool
}

func notificationCard(c *ui.Context, vp *viewportController, st *State, parts ui.ToastParts, clock *notificationClock, cardSeq uint64) ui.Element {
	root := parts.Root
	tokens := vp.tokens

	var lastPalette stackMaterialPalette
	hasPalette := false
	readFace := func() cardFace {
		collapsible := vp.readStack() == NotificationStackCollapsible
		bottom := vp.readPlacement() == NotificationBottomEnd
		reduced := vp.reduced.Get()
		compact := vp.compact.Get()
		depth, count := vp.cardDepthAndCount(cardSeq)
		expanded := vp.expanded.Get()
		tucked := collapsible && !expanded && depth > 0
		peekSpace := float32(0)
		if collapsible && !expanded && count > 1 {
			peekSpace = float32(count-1) * collapsiblePeekStep
		}
		return cardFace{
			depth:       depth,
			tucked:      tucked,
			collapsible: collapsible,
			compact:     compact,
			reduced:     reduced,
			peekSpace:   peekSpace,
			bottom:      bottom,
		}
	}

	readOpts := func() Options {
		if clock != nil {
			return clock.optsSig.Get()
		}
		return Options{
			ID:          parts.ID,
			Title:       parts.Title,
			Description: parts.Description,
			Action:      parts.Action,
			Tone:        NotificationPlain,
			Duration:    -1,
		}
	}

	hasProgress := func() bool {
		if clock == nil {
			return false
		}
		// A same-ID update can give a persistent notification a deadline.
		opts := clock.optsSig.Get()
		return opts.ShowProgress && clock.active && clock.life > 0 && !readFace().tucked
	}

	// Keep card hover connected to the viewport hover counter without clobbering
	// native ToastViewportBase v.OnHover.
	root.OnHover(func(in bool) {
		vp.setCardHover(cardSeq, in)
	})

	if clock != nil {
		root.Label(func() string {
			return clock.optsSig.Get().Title
		})
	}

	root.MaterialFunc(func() ui.Material {
		tok := tokens.Get()
		face := readFace()
		return notificationSurfaceMaterial(*tok, face)
	})

	root.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		face := readFace()
		prog := hasProgress()

		padBottom := float32(14)
		if prog {
			padBottom = 16
		}

		palette := stackMaterialPalette{
			mode:         tok.Mode,
			highContrast: tok.HighContrast,
			surface:      tok.Surface,
			border:       tok.Border,
		}
		interpolateMaterial := true
		if !hasPalette {
			lastPalette = palette
			hasPalette = true
		} else if lastPalette != palette {
			lastPalette = palette
			interpolateMaterial = false
		}

		surfaceAttr := notificationSurfaceStyle(*tok, face)

		base := s.Of(
			s.Direction(s.Vertical),
			s.Width(s.Fill),
			s.MinWidth(0),
			s.NoShrink(true),
			s.Padding(14, 16, padBottom, 16),
			s.Gap(0),
			s.Overflow(s.Clip),
			surfaceAttr,
		)

		if face.collapsible {
			originY := float32(1)
			enterY, exitY := float32(-12), float32(-8)
			if face.bottom {
				originY = 0
				enterY, exitY = 12, 8
			}
			scale := float32(1)
			if face.tucked {
				scale = max(float32(0.85), 1-collapsibleScaleStep*float32(face.depth))
			}

			var posAttr s.Attr
			if face.tucked {
				offset := float32(face.depth) * collapsiblePeekStep
				if face.bottom {
					posAttr = s.Of(
						s.Position(s.Absolute),
						s.Left(scrollShadowPadding),
						s.Right(scrollShadowPadding),
						s.MinHeight(0),
						s.Top(scrollShadowPadding+face.peekSpace-offset),
						s.Bottom(scrollShadowPadding+offset),
					)
				} else {
					posAttr = s.Of(
						s.Position(s.Absolute),
						s.Left(scrollShadowPadding),
						s.Right(scrollShadowPadding),
						s.MinHeight(0),
						s.Top(scrollShadowPadding+offset),
						s.Bottom(scrollShadowPadding+face.peekSpace-offset),
					)
				}
			}

			var animAttr s.Attr
			if !face.reduced {
				animAttr = s.Of(
					ui.Animate(&ui.Transition{
						Position:     true,
						Height:       true,
						Pose:         true,
						Opacity:      true,
						Colors:       interpolateMaterial,
						Shadow:       interpolateMaterial,
						Animation:    collapsibleStackSpring,
						ExitDuration: theme.DurationNormal,
						ExitEase:     ui.EaseIn,
					}),
					s.Enter(s.Y(enterY), s.Opacity(1), s.Scale(0.97)),
					s.Exit(s.Y(exitY), s.Opacity(0), s.Scale(0.95)),
				)
			}

			return s.Of(
				base,
				s.ZIndex(10-face.depth),
				s.Origin(0.5, originY),
				s.Scale(scale),
				posAttr,
				animAttr,
			)
		}

		// Expanded stack presentation.
		enterY, exitY := float32(-8), float32(-6)
		if face.bottom {
			enterY, exitY = 8, 6
		}
		var animAttr s.Attr
		if !face.reduced {
			animAttr = s.Of(
				ui.Animate(&ui.Transition{
					Position:     true,
					Pose:         true,
					Opacity:      true,
					Animation:    ui.Animation{Duration: theme.DurationNormal, Ease: overlay.EnterEase},
					ExitDuration: overlay.ExitDuration,
					ExitEase:     ui.EaseIn,
				}),
				s.Enter(s.Y(enterY), s.Scale(0.97), s.Opacity(0)),
				s.Exit(s.Y(exitY), s.Scale(0.97), s.Opacity(0)),
			)
		}
		return s.Of(base, animAttr)
	}))

	const closeSize, closeGap = float32(24), float32(8)

	var actionBtn, closeBtn ui.Element

	buildRow := func() {
		row := ui.Row().
			IgnoreInput(func() bool { return readFace().tucked }).
			AccessHidden(func() bool { return readFace().tucked }).
			Style(s.Dynamic(func() s.Attr {
				face := readFace()
				dir := s.Horizontal
				gap := float32(12)
				if face.compact {
					dir = s.Vertical
					gap = 6
				}
				opacity := float32(1)
				dur := theme.DurationFast
				if face.collapsible && face.tucked {
					opacity = 0
					dur = theme.DurationPress
				}
				var animAttr s.Attr
				if face.collapsible && !face.reduced {
					animAttr = ui.Animate(&ui.Transition{
						Opacity:   true,
						Animation: ui.Animation{Duration: dur, Ease: ui.EaseOut},
					})
				}
				return s.Of(
					s.Direction(dir),
					s.Width(s.Fill),
					s.MinWidth(0),
					s.NoShrink(true),
					s.Gap(gap),
					s.Align(s.Start),
					s.Opacity(opacity),
					animAttr,
				)
			}))

		row.Children(func() {
			// Leading semantic icon plinth (hidden for NotificationPlain).
			iconWell := ui.Box().
				AccessHidden(true).
				Hidden(func() bool {
					icon, _ := notificationSymbol(&tokens.Get().Status, readOpts().Tone)
					return icon == nil
				}).
				Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					_, toneColors := notificationSymbol(&tok.Status, readOpts().Tone)
					return s.Of(
						s.Size(26, 26),
						s.NoShrink(true),
						s.Align(s.Center),
						s.Justify(s.Center),
						tok.ToneSurfaceStyle(toneColors, false),
						s.Radius(tok.Radius.Control),
					)
				}))
			iconWell.Children(func() {
				ui.Icon(func() *ui.SVG {
					icon, _ := notificationSymbol(&tokens.Get().Status, readOpts().Tone)
					return icon
				}).Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					_, toneColors := notificationSymbol(&tok.Status, readOpts().Tone)
					return s.Of(
						s.Size(15, 15),
						s.TextColor(toneColors.Mark),
					)
				}))
			})

			// Compact spacer when plain tone is rendered in a narrow card so text
			// starts cleanly below the absolute close control.
			ui.Box().
				AccessHidden(true).
				Hidden(func() bool {
					face := readFace()
					if !face.compact {
						return true
					}
					icon, _ := notificationSymbol(&tokens.Get().Status, readOpts().Tone)
					return icon != nil
				}).
				Style(s.Height(closeSize), s.NoShrink(true))

			content := ui.Column().Style(s.Dynamic(func() s.Attr {
				if readFace().compact {
					return s.Of(s.Grow(1), s.MinWidth(0), s.Gap(3), s.Width(s.Fill))
				}
				return s.Of(s.Grow(1), s.MinWidth(0), s.Gap(3))
			}))
			content.Children(func() {
				// Reserve the close button's column for the title only. The close
				// button stays after the action in native keyboard order.
				heading := ui.Row().Style(s.Dynamic(func() s.Attr {
					face := readFace()
					icon, _ := notificationSymbol(&tokens.Get().Status, readOpts().Tone)
					titleMinH := closeSize
					if icon != nil {
						titleMinH = 26
					}
					if face.compact {
						return s.Of(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center))
					}
					return s.Of(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.Align(s.Center),
						s.MinHeight(titleMinH),
						s.MarginEnd(closeSize+closeGap),
					)
				}))
				heading.Children(func() {
					ui.Text(func() string { return readOpts().Title }).Style(s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(
							s.MinWidth(0),
							s.FontSize(tok.Typography.Body),
							s.FontWeight(s.Semibold),
							s.LineHeight(1.35),
							s.TextColor(tok.Text.Primary),
						)
					}))
				})

				ui.Text(func() string { return readOpts().Description }).
					Hidden(func() bool { return readOpts().Description == "" }).
					Style(s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.FontSize(tok.Typography.Label),
							s.LineHeight(1.5),
							s.TextColor(tok.Text.Secondary),
						)
					}))

				if clock != nil || parts.Action != "" {
					b := parts.ActionButton()
					if clock != nil {
						b.OnClick(func() {
							fn := clock.optsSig.Peek().OnAction
							parts.Dismiss()
							if fn != nil {
								fn()
							}
						})
						b.Hidden(func() bool { return clock.optsSig.Get().Action == "" })
					}
					button.StyleButton(b, button.Style{
						Size: button.Small,
					})
					b.Style(s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(
							s.AlignSelf(s.Start),
							s.Margin(6, 0, 0, 0),
							s.MaxWidth(s.Percent(100)),
							s.MinWidth(0),
							s.Height(28),
							s.Padding(0, 11),
							s.Radius(tok.Radius.Control),
							s.FontSize(tok.Typography.Label),
							s.FontWeight(s.Medium),
						)
					}))
					b.Label(func() string { return readOpts().Action })
					b.Tooltip(func() string {
						a := readOpts().Action
						if utf8.RuneCountInString(a) > 20 {
							return a
						}
						return ""
					})
					b.Children(func() {
						ui.Text(func() string { return readOpts().Action }).Style(
							s.SingleLine(true),
							s.MinWidth(0),
							s.Shrink(1),
							s.Ellipsis("\u2026"),
						)
					})
					actionBtn = b
				}
			})

			cb := parts.CloseButton()
			button.StyleButton(cb, button.Style{
				Variant:  button.Quiet,
				Size:     button.Small,
				IconOnly: true,
			})
			cb.Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				icon, _ := notificationSymbol(&tok.Status, readOpts().Tone)
				closeTop := float32(0)
				if icon != nil {
					closeTop = 1
				}
				return s.Of(
					s.Width(closeSize),
					s.Height(closeSize),
					s.Radius(tok.Radius.Control),
					s.Position(s.Absolute),
					s.Top(closeTop),
					s.InsetEnd(0),
					s.TextColor(tok.Text.Muted),
					s.Hover(s.TextColor(tok.Action.OnGhost)),
					s.Pressed(s.TextColor(tok.Action.OnGhost)),
					s.Focused(s.TextColor(tok.Action.OnGhost)),
				)
			}))
			cb.Label(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "notificationClose", nil)
			})
			button.RenderContent(cb, "", button.Options{
				Icon:  icons.X,
				Style: button.Style{IconOnly: true, Size: button.Small},
			})
			closeBtn = cb
		})
	}
	if vp.localReduced {
		theme.WithReducedMotion(vp.reduced, buildRow).Style(s.Width(s.Fill), s.MinWidth(0))
	} else {
		buildRow()
	}

	if clock != nil {
		clock.cardSeq = cardSeq
		clock.actionEl = actionBtn
		clock.closeEl = closeBtn

		readers.WatchSnapshot(func() [4]bool {
			var af, av, cf, cv bool
			if actionBtn.Valid() {
				af = actionBtn.Focused()
				av = actionBtn.FocusVisible()
			}
			if closeBtn.Valid() {
				cf = closeBtn.Focused()
				cv = closeBtn.FocusVisible()
			}
			return [4]bool{af, av, cf, cv}
		}, func(next, _ [4]bool) {
			if !clock.active {
				return
			}
			clock.actionFocused = next[0]
			clock.closeFocused = next[2]
			if st != nil && (next[1] || next[3]) {
				st.keyboardFocusedID = clock.id
			}
			if st != nil {
				st.syncTimers()
			}
		})

		bar := ui.Box().
			Hidden(func() bool { return !hasProgress() }).
			IgnoreInput(true).
			AccessHidden(true).
			Style(
				s.Position(s.Absolute),
				s.Left(0),
				s.Right(0),
				s.Bottom(0),
				s.Height(2.5),
			)
		attachNotificationCountdown(c, bar, clock, tokens, vp.reduced)
	}

	return root
}

func notificationSurfaceStyle(tok theme.Tokens, face cardFace) s.Attr {
	if tok.Traits.StrokeElevation {
		return tok.OLEDFrameStyle(tok.Radius.Panel, theme.OLEDFrameRest)
	}
	surface, border := tok.Surface.Overlay, tok.Border.Floating
	if face.tucked {
		surface, border = tok.Surface.Base, tok.Border.Subtle
		if face.depth > 1 {
			surface, border = tok.Surface.Inset, tok.Border.Hairline
		}
		surface = theme.WithAlpha8(surface, tok.Surface.Overlay.A)
	}
	if tok.HighContrast {
		border = tok.Border.Strong
	}
	shadowAttr := tok.FloatingElevationStyle()
	if face.tucked {
		shadowAttr = tok.Shadow.Card.Attr()
	}
	return s.Of(
		s.Background(surface),
		s.BorderWidth(theme.BorderWidthBase),
		s.BorderColor(border),
		s.Radius(tok.Radius.Panel),
		shadowAttr,
	)
}

func notificationSurfaceMaterial(tok theme.Tokens, face cardFace) ui.Material {
	if face.tucked {
		surface := tok.Surface.Base
		if face.depth > 1 {
			surface = tok.Surface.Inset
		}
		surface = theme.WithAlpha8(surface, tok.Surface.Overlay.A)
		return tok.FloatingMaterialFor(surface)
	}
	return tok.FloatingMaterial()
}

func attachNotificationCountdown(c *ui.Context, bar ui.Element, clock *notificationClock, tokens ui.Reader[*theme.Tokens], reduced ui.Reader[bool]) {
	pace := motion.PaceOf(motion.CadenceAmbient)
	var cancelRepaint func()
	var dueAt time.Time
	alive := true

	stop := func() {
		if cancelRepaint != nil {
			cancelRepaint()
			cancelRepaint = nil
			dueAt = time.Time{}
		}
	}
	repaint := func() {
		if alive && bar.Valid() {
			bar.Repaint()
		}
	}
	clock.barStop = stop
	clock.barRepaint = repaint

	ui.OnCleanup(func() {
		alive = false
		stop()
		if clock.barStop != nil {
			clock.barStop = nil
		}
		if clock.barRepaint != nil {
			clock.barRepaint = nil
		}
	})

	// Stop repainting immediately while window is hidden or inactive, and
	// wake cleanly when window state, direction, or reduced motion changes.
	activeSig := c.WindowActive()
	hiddenSig := c.WindowHidden()
	initialized := false
	readers.WatchSnapshot(func() [4]bool {
		return [4]bool{
			activeSig.Get(),
			hiddenSig.Get(),
			c.Direction() == ui.RightToLeft,
			reduced.Get(),
		}
	}, func(next, _ [4]bool) {
		if !initialized {
			initialized = true
			return
		}
		if !next[0] || next[1] {
			stop()
			return
		}
		repaint()
	})

	bar.DrawOver(func(p *ui.Painter, r ui.Rect) {
		clip := p.Visible()
		if !paintutil.VisibleOverlap(r, clip) {
			stop()
			return
		}
		if !clock.active || clock.life <= 0 {
			stop()
			return
		}

		now := p.Now()
		remaining := clock.left
		if !clock.paused {
			remaining = max(0, remaining-max(time.Duration(0), now.Sub(clock.at)))
		}

		tok := tokens.Peek()
		opts := clock.optsSig.Peek()
		_, toneColors := notificationSymbol(&tok.Status, opts.Tone)
		trackColor := p.Theme().Resolve(tok.Border.Hairline)
		fillColor := p.Theme().Resolve(toneColors.Mark)

		track := ui.Rect{X: r.X, Y: r.Y, W: max(0, r.W), H: r.H}
		p.Fill(track, trackColor, 0)
		fill := track
		fill.W *= max(0, min(1, float32(remaining)/float32(clock.life)))
		if ui.Untrack(func() bool { return c.Direction() == ui.RightToLeft }) {
			fill.X += track.W - fill.W
		}
		p.Fill(fill, fillColor, 0)

		if !alive || clock.paused || remaining <= 0 || !paintutil.PaintActive(c, r, clip) {
			stop()
			return
		}

		interval := time.Second / 30
		if reduced.Peek() {
			interval = time.Second
		}
		delay := min(interval, remaining)
		if fps := pace.Peek().EffectiveFPS(p.Accelerated()); fps > 0 && float64(fps) < 1/interval.Seconds() {
			if raw := float64(time.Second) / float64(fps); raw < float64(1<<62) {
				delay = min(time.Duration(raw), remaining)
			}
		}
		if delay <= 0 {
			stop()
			return
		}
		targetAt := now.Add(delay)
		if cancelRepaint == nil || targetAt.Before(dueAt) {
			stop()
			dueAt = targetAt
			cancelRepaint = c.After(delay, func() {
				cancelRepaint = nil
				dueAt = time.Time{}
				if alive && bar.Valid() {
					bar.Repaint()
				}
			})
		}
	})
}
