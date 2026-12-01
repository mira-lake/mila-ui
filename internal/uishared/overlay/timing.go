package overlay

import (
	"github.com/mira-lake/mila-ui/ui/motion"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

const (
	// defaultTooltipDelay is the native 600 ms cold dwell when TooltipDelay is unset.
	defaultTooltipDelay = 3 * time.Second / 5

	// HoverOpenFloor keeps scaled pointer-enterable overlays above half their default dwell.
	HoverOpenFloor = HoverOpenDelay / 2

	// HoverPreviewFloor allows lightweight previews to open twice as fast as pointer-enterable overlays.
	HoverPreviewFloor = HoverOpenFloor / 2

	// HoverSlowOpenFloor keeps scaled heavy intelligence hover cards above their 180ms anti-flicker dwell floor.
	HoverSlowOpenFloor = HoverOpenDelay + HoverPreviewFloor/2

	// HoverOpenDelay is the cold-hover dwell before opening a pointer-enterable
	// hover overlay (HoverCard, QuotaPool rail popover, hover-triggered Menu).
	HoverOpenDelay = 160 * time.Millisecond

	// HoverSlowOpenDelay is the deliberate cold-hover dwell before opening a
	// heavy intelligence hover card (such as dense navigation session or
	// worktree detail cards) so rapid pointer sweeps never trigger accidental
	// overlays.
	HoverSlowOpenDelay = 380 * time.Millisecond

	// HoverSlowWarmDelay is the calm warm-handoff debounce when moving across
	// sibling triggers after a heavy intelligence hover card is already open.
	HoverSlowWarmDelay = 80 * time.Millisecond

	// HoverWarmWindow is how long sibling triggers stay warm after a hover
	// overlay closes so subsequent hovers switch without repeating cold dwell.
	HoverWarmWindow = 320 * time.Millisecond

	// HoverWarmEnterDuration is the entrance fade duration when opening a
	// hover overlay inside an active warm window.
	HoverWarmEnterDuration = 110 * time.Millisecond

	// HoverSwapDuration is the rapid cross-handoff duration when switching
	// directly between two active sibling hover overlays.
	HoverSwapDuration = 85 * time.Millisecond

	// HoverPanelCloseDelay is the pointer-leave grace for hover overlays whose
	// floating panel can receive the pointer across a trigger-to-panel gap
	// (HoverCard, QuotaPool DetailCard, hover-triggered Menu).
	HoverPanelCloseDelay = 150 * time.Millisecond

	// HoverPreviewCloseDelay is the pointer-leave grace for read-only,
	// pass-through hover previews (MessageNavigation rail preview, Composer
	// orchestration preview lens, ActivityHeatmap cell readout). It bridges
	// narrow gaps between adjacent triggers and brief edge jitter while
	// dismissing crisply once the pointer leaves.
	HoverPreviewCloseDelay = 80 * time.Millisecond

	// ExitDuration is the shared dismissal transition duration for floating
	// overlays (HoverCard, QuotaPool, MessageNavigation, Composer preview,
	// FloatingPanel, Filter, ColorPicker, ActivityHeatmap readout, Notification).
	ExitDuration = 110 * time.Millisecond

	// ActionRevealDuration is the calm opacity transition for hover/focus-revealed
	// row and header actions (ExpandableCard, List Row, TaskMonitor, NotificationCenter).
	// Matches theme.DurationFast.
	ActionRevealDuration = 120 * time.Millisecond

	// HoldConfirmDuration is the standard continuous press duration for
	// destructive hold-to-confirm menu and action items (600 ms).
	HoldConfirmDuration = 600 * time.Millisecond
)

// EnterEase is the shared deceleration curve for floating overlay and toast
// entrances (HoverCard, Notification). It starts responsive on the first frame
// and settles calmly without overshoot.
var EnterEase = ui.CubicBezier(0.22, 1, 0.36, 1)

// NumericPillTransition animates the width and position of compact numeric badges.
var NumericPillTransition = ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: .14}}

type dwellConfirmKey uint64

// HoverDwell tracks a bounded cold-open pointer dwell countdown so hover
// overlays share one deadline scheduling and expiration rule while keeping
// warm-window, dismissal, and keyboard-claim policy in each caller. The zero
// value is inactive and ready to use.
type HoverDwell struct {
	since      time.Time
	confirming bool
	confirmed  bool
	suppressed bool
}

// Active reports whether a hover-open dwell countdown or committed-anchor
// confirmation is currently running.
func (d *HoverDwell) Active() bool {
	return d != nil && (!d.since.IsZero() || d.confirming || d.confirmed)
}

// Reset cancels any pending hover-open dwell countdown and confirmation.
func (d *HoverDwell) Reset() {
	if d != nil {
		d.since = time.Time{}
		d.confirming = false
		d.confirmed = false
		d.suppressed = false
	}
}

// Ready starts or advances a dwell countdown of duration delay at now.
// It returns true once delay has elapsed (or delay <= 0), resetting the
// countdown so the caller can open cleanly. While waiting, it schedules a
// wakeup via c.After for the remaining duration and returns false.
func (d *HoverDwell) Ready(c *ui.Context, now time.Time, delay time.Duration) bool {
	if d == nil {
		return true
	}
	if d.suppressed {
		return false
	}
	if d.confirmed || d.confirming {
		return true
	}
	if delay <= 0 {
		d.since = time.Time{}
		return true
	}
	if d.since.IsZero() {
		d.since = now
	}
	if wait := delay - now.Sub(d.since); wait > 0 {
		if c != nil {
			c.After(wait)
		}
		return false
	}
	d.since = time.Time{}
	return true
}

// ReadyOn reports whether the dwell has elapsed and layout confirmed the anchor.
func (d *HoverDwell) ReadyOn(c *ui.Context, anchor ui.Element, delay time.Duration) bool {
	return d.Ready(c, c.Now(), delay) && d.ConfirmAnchor(c, anchor)
}

// ConfirmAnchor verifies that anchor remains mounted, enabled, and visible
// after the current build's layout commits before allowing a matured pointer
// claim to open an overlay. On the first build where a dwell matures, it arms
// a paint-time probe in a window overlay and returns false so same-build
// Hidden(true) route hides or late ancestor disables never emit open state.
// Once committed layout confirms availability, the probe triggers a follow-up
// build on which ConfirmAnchor returns true; if the anchor vanished, it
// suppresses further openings until Reset with zero ongoing pending frames.
func (d *HoverDwell) ConfirmAnchor(c *ui.Context, anchor ui.Element) bool {
	if d == nil || c == nil || !anchor.Valid() || anchor.IsDisabled() || c.WindowHidden() {
		d.Reset()
		return false
	}
	if d.suppressed {
		return false
	}
	if d.confirmed {
		d.confirmed = false
		d.confirming = false
		return true
	}
	d.confirming = true
	// Schedule a 1ms build timer independent of Painter.After so concurrent
	// animations or repaints elsewhere in the window cannot defer confirmation
	// past the next display refresh.
	c.After(time.Millisecond)
	ref := handlepool.Local(c, anchor, dwellConfirmKey(0))
	anchor.Bind(ref)
	probe := Owner(c, dwellConfirmKey(anchor.ID())).AccessHidden(true)
	services := c.Services()
	probe.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		if !d.confirming {
			return
		}
		target := c.Resolve(*ref)
		if target.Valid() && !target.IsDisabled() && target.InView() && !c.WindowHidden() {
			d.confirmed = true
			services.Invalidate()
			return
		}
		d.confirming = false
		d.confirmed = false
		d.suppressed = true
	})
	return false
}

type (
	actionRevealKey       struct{}
	actionRevealShieldKey struct{}
)

// ActionRevealOptions configures calm opacity-based reveal of a retained action
// slot on host hover or keyboard focus without shifting layout geometry.
type ActionRevealOptions struct {
	// Revealed forces the action slot visible (for example, when a roving
	// parent list highlights the row for keyboard access).
	Revealed bool
	// IgnoreInputWhenHidden makes concealed actions inert to pointer and Tab
	// input until revealed (used when an enclosing roving list owns keyboard
	// entry and reveals only the active row's actions). Leave false when the
	// actions themselves must remain directly reachable via Tab/Shift+Tab;
	// concealed slots still block direct unhovered pointer presses via a
	// non-focusable pointer shield.
	IgnoreInputWhenHidden bool
	// ReduceMotion disables the opacity fade in addition to the system
	// ReduceMotion preference.
	ReduceMotion bool
}

// ApplyActionReveal reveals actions with a calm opacity fade while host is
// hovered (and enabled), has keyboard focus within, or opts.Revealed is true.
// It preserves the action slot's layout geometry across hidden and revealed
// states, suppresses hover reveal under disabled ancestors, blocks direct
// unhovered pointer presses on concealed actions while retaining native
// Tab/Shift+Tab keyboard entry (unless opts.IgnoreInputWhenHidden is set for a
// roving list host), and snaps immediately when ReduceMotion or WindowHidden
// is active.
func ApplyActionReveal(c *ui.Context, host, actions ui.Element, opts ActionRevealOptions) bool {
	if !actions.Valid() {
		return false
	}
	disabled := (host.Valid() && host.IsDisabled()) || actions.IsDisabled()
	hovered := !disabled && host.Valid() && host.Hovered()
	focused := !disabled && ((host.Valid() && host.FocusWithin()) || actions.FocusWithin())
	visible := !disabled && (opts.Revealed || hovered || focused)

	target := float32(0)
	if visible {
		target = 1
	}
	reduced := motion.Reduced(c, opts.ReduceMotion) || disabled || c != nil && c.WindowHidden()
	opacity := target
	if reduced {
		actions.Jump(actionRevealKey{}, target)
	} else {
		opacity = actions.AnimateTo(actionRevealKey{}, target, ui.Animation{
			Duration: ActionRevealDuration,
			Ease:     ui.EaseOut,
		})
	}
	actions.Opacity(opacity)
	if opts.IgnoreInputWhenHidden {
		actions.IgnoreInput(!visible)
	} else if !visible && c != nil {
		actions.Children(func() {
			// Block direct unhovered pointer presses on the concealed slot
			// without excluding action controls from native Tab/Shift+Tab
			// focus traversal or interrupting hover propagation to host.
			ui.Box(c.Key(actionRevealShieldKey{})).
				Absolute().Top(0).Right(0).Bottom(0).Left(0).ZIndex(1).
				AccessHidden(true)
		})
	}
	return visible
}

// LeaveGrace tracks a bounded pointer-leave grace period so floating hover
// overlays share one deadline scheduling and expiration rule. The zero value
// is inactive and ready to use.
type LeaveGrace struct {
	since time.Time
}

// Active reports whether a leave-grace countdown is currently running.
func (g *LeaveGrace) Active() bool {
	return g != nil && !g.since.IsZero()
}

// Reset cancels any pending leave-grace countdown.
func (g *LeaveGrace) Reset() {
	if g != nil {
		g.since = time.Time{}
	}
}

// Hold starts or advances a leave-grace countdown of duration delay at now.
// It returns true while the overlay should remain open and schedules a wakeup
// via c.After for the remaining time. Once delay has elapsed (or delay <= 0),
// it resets the timer and returns false so the caller can dismiss cleanly.
func (g *LeaveGrace) Hold(c *ui.Context, now time.Time, delay time.Duration) bool {
	if g == nil || delay <= 0 {
		g.Reset()
		return false
	}
	if g.since.IsZero() {
		g.since = now
	}
	if wait := delay - now.Sub(g.since); wait > 0 {
		if c != nil {
			c.After(wait)
		}
		return true
	}
	g.since = time.Time{}
	return false
}

// Expired reports whether an already-started grace countdown has reached or
// passed delay at now, without starting a new countdown or scheduling a frame.
func (g *LeaveGrace) Expired(now time.Time, delay time.Duration) bool {
	if g == nil || g.since.IsZero() {
		return false
	}
	if delay <= 0 {
		return true
	}
	return now.Sub(g.since) >= delay
}

// HoverDelay scales a default pointer dwell against the native tooltip wait.
func HoverDelay(c *ui.Context, base, floor time.Duration) time.Duration {
	if c == nil || c.Theme().TooltipDelay == 0 {
		return base
	}
	d := c.Theme().TooltipDelay
	if d < 0 {
		return floor
	}
	scale := min(2, max(.4, float64(d)/float64(defaultTooltipDelay)))
	return max(floor, time.Duration(float64(base)*scale))
}
