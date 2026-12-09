package notificationcenter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type bellTriggerHandleKey struct{}

type bellMetrics struct {
	triggerSize    float32
	iconSize       float32
	badgeHeight    float32
	badgeMinWidth  float32
	badgePadX      float32
	badgeOffsetTop float32
	badgeOffsetEnd float32
}

func bellMetricsFor(size theme.ControlSize) bellMetrics {
	switch size {
	case theme.ControlSmall:
		return bellMetrics{
			triggerSize:    theme.ControlHeightSmall,
			iconSize:       theme.IconSmall,
			badgeHeight:    16,
			badgeMinWidth:  16,
			badgePadX:      5,
			badgeOffsetTop: -3,
			badgeOffsetEnd: -4,
		}
	case theme.ControlLarge:
		return bellMetrics{
			triggerSize:    theme.ControlHeightLarge,
			iconSize:       theme.IconLarge,
			badgeHeight:    18,
			badgeMinWidth:  18,
			badgePadX:      6,
			badgeOffsetTop: -4,
			badgeOffsetEnd: -4,
		}
	default:
		return bellMetrics{
			triggerSize:    40,
			iconSize:       theme.IconDefault,
			badgeHeight:    18,
			badgeMinWidth:  18,
			badgePadX:      6,
			badgeOffsetTop: -5,
			badgeOffsetEnd: -5,
		}
	}
}

// BellButtonOptions configures a standalone animated bell button with a rolling
// numeric count badge and no attached inbox popover.
// Key each instance with c.Key before calling BellButton.
type BellButtonOptions struct {
	// Count is the host-owned unread or attention count. Values <= 0 hide the
	// numeric badge; positive increases ring the vector bell and pop the badge.
	Count int
	// Active reports whether the bell's associated view or filter is active.
	// It tilts the bell and applies active button styling.
	Active bool
	// Label is the accessible name for the trigger. Empty falls back to the
	// localized notifications title.
	Label string
	// Tooltip overrides the hover tooltip. Empty uses Label.
	Tooltip string
	// Size selects trigger and badge density. Zero (theme.ControlMedium) renders the
	// standard 40-DIP trigger; theme.ControlSmall renders a compact 28-DIP header
	// trigger; theme.ControlLarge renders a 44-DIP trigger.
	Size theme.ControlSize
	// Variant selects button emphasis (button.Neutral bordered by default, or
	// button.Quiet for compact headers and toolbars).
	Variant button.Variant
	// Disabled disables activation and suppresses bell/badge motion.
	Disabled bool
	// ReduceMotion disables bell and badge motion in addition to system
	// preferences.
	ReduceMotion bool
	// OnClick runs when the user activates the visible bell trigger.
	OnClick func()
}

// BellButton renders the animated vector bell and rolling numeric count badge
// as a reusable standalone trigger without mounting a notification inbox panel.
// Pass Label, Tooltip, and OnClick via BellButtonOptions so they bind directly
// to the inner button element rather than the outer badge wrapper.
func BellButton(c *ui.Context, o BellButtonOptions) ui.Element {
	label := o.Label
	if label == "" {
		label = i18n.Text(c, "notificationCenterTitle", nil)
	}
	tooltip := o.Tooltip
	if tooltip == "" {
		tooltip = label
	}
	wrap, _, _ := renderBellTrigger(c, bellTriggerSpec{
		count:        o.Count,
		active:       o.Active,
		label:        label,
		tooltip:      tooltip,
		size:         o.Size,
		variant:      o.Variant,
		disabled:     o.Disabled,
		reduceMotion: o.ReduceMotion,
		onClick:      o.OnClick,
	})
	return wrap
}

type bellTriggerSpec struct {
	owner         any
	triggerHandle *ui.Handle
	onWrap        func(ui.Element)
	count         int
	active        bool
	popoverOpen   *bool
	onReset       func()
	label         string
	tooltip       string
	size          theme.ControlSize
	variant       button.Variant
	disabled      bool
	reduceMotion  bool
	onClick       func()
}

func renderBellTrigger(c *ui.Context, spec bellTriggerSpec) (wrap, anchor ui.Element, available func() bool) {
	tok := theme.TokensOf(c)
	count := max(0, spec.count)
	metrics := bellMetricsFor(spec.size)

	wrap = ui.Row(c).Size(metrics.triggerSize, metrics.triggerSize).Shrink(0).Center()
	lateDisabled := ui.Local(wrap, triggerLateStateKey{}, func() bool { return false })
	triggerHandle := spec.triggerHandle
	if triggerHandle == nil {
		triggerHandle = ui.Local(wrap, bellTriggerHandleKey{}, func() ui.Handle { return ui.Handle{} })
	}
	if spec.onWrap != nil {
		spec.onWrap(wrap)
	}
	wrap.Children(func() {
		style := button.Style{
			Variant:      spec.variant,
			Size:         spec.size,
			IconOnly:     true,
			Selected:     spec.popoverOpen == nil && spec.active,
			Disabled:     spec.disabled,
			ReduceMotion: spec.reduceMotion,
		}
		anchor = button.StyleButton(c, ui.ButtonBase(c), style).
			Label(spec.label).Bind(triggerHandle).
			Size(metrics.triggerSize, metrics.triggerSize).Radius(tok.Radius.Control)
		active := spec.active
		if spec.popoverOpen != nil {
			available = overlay.WatchAnchor(c, anchor, spec.popoverOpen, spec.onReset)
			active = *spec.popoverOpen
			anchor.Expanded(active)
		}
		anchor.Tooltip(spec.tooltip)

		disabledNow := anchor.IsDisabled()
		if disabledNow {
			*lateDisabled = true
		}
		deferLate := *lateDisabled && !disabledNow

		iconInk := tok.Action.OnSecondary
		switch {
		case disabledNow:
			iconInk = tok.Disabled.Icon
		case spec.variant == button.Primary:
			iconInk = tok.Action.OnPrimary
		case spec.variant == button.Danger:
			iconInk = tok.Action.DangerText
		case spec.variant == button.Quiet && active:
			iconInk = tok.Selection.Text
		case spec.variant == button.Quiet:
			iconInk = tok.Action.OnGhost
		case spec.popoverOpen == nil && active:
			iconInk = tok.Selection.Text
		}

		var bellActive bool
		var bellSync func() bool
		anchor.Children(func() {
			bellActive, bellSync = renderBellIcon(
				c, spec.owner, triggerHandle, anchor,
				metrics.iconSize, count, active, iconInk,
				disabledNow, deferLate, spec.reduceMotion,
			)
		})
		if spec.variant == button.Neutral {
			switch {
			case disabledNow:
				anchor.BorderColor(tok.Disabled.Border)
			case spec.popoverOpen != nil && active:
				anchor.Background(tok.Action.Secondary).BorderColor(tok.Action.SecondaryBorderHover)
			case !active && !anchor.Hovered() && !anchor.Pressed():
				anchor.BorderColor(tok.Border.Control)
			}
		}
		tok.ConfigureFocusRing(anchor, false)
		anchor.OnClick(func() {
			if !c.WindowHidden() && anchor.InView() && spec.onClick != nil {
				spec.onClick()
			}
		})
		badgeActive, badgeSync := unreadBadge(
			c, spec.owner, triggerHandle, &tok, metrics, count,
			anchor.InView(), disabledNow, deferLate, spec.reduceMotion,
		)
		if deferLate || bellActive || badgeActive {
			watch := paintutil.WatchDisabledHandle(c, triggerHandle)
			services := c.Services()
			wrap.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
				disabled, _ := watch.Sample(c, lateDisabled)
				if disabled {
					changed := false
					if bellSync != nil {
						changed = bellSync() || changed
					}
					if badgeSync != nil {
						changed = badgeSync() || changed
					}
					if changed {
						services.Invalidate()
					}
				}
			})
		}
	})
	return wrap, anchor, available
}
