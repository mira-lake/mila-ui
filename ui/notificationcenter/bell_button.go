package notificationcenter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
// Optional *Func fields override their static counterparts reactively.
type BellButtonOptions struct {
	CountFunc                                  func() int
	LabelFunc, TooltipFunc                     func() string
	ActiveFunc, DisabledFunc, ReduceMotionFunc func() bool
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
func BellButton(o BellButtonOptions) ui.Element {
	wrap := bellWrap(o.Size)
	wrap.Children(func() { renderBellTrigger(o, nil) })
	return wrap
}

func bellWrap(size theme.ControlSize) ui.Element {
	m := bellMetricsFor(size)
	return ui.Row().Style(s.Size(m.triggerSize), s.NoShrink(true), s.Justify(s.Center), s.Align(s.Center))
}

type trigger struct {
	anchor, probe ui.Element
	disabled      func() bool
}

func renderBellTrigger(o BellButtonOptions, open *ui.Signal[bool]) trigger {
	c := ui.Current()
	t := theme.TokensOf()
	m := bellMetricsFor(o.Size)
	label := func() string {
		if v := readers.Resolve(o.Label, o.LabelFunc); v != "" {
			return v
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "notificationCenterTitle", nil)
	}
	active := func() bool { return readers.Resolve(o.Active, o.ActiveFunc) }
	disabled := func() bool { return readers.Resolve(o.Disabled, o.DisabledFunc) }
	reduce := motion.Reduced(func() bool { return readers.Resolve(o.ReduceMotion, o.ReduceMotionFunc) })
	face := button.Style{Variant: o.Variant, Size: o.Size, IconOnly: true, DisabledFunc: disabled, ReduceMotionFunc: reduce.Get}
	if open == nil {
		face.SelectedFunc = active
	}
	anchor := button.StyleButton(ui.ButtonBase(), face).Label(label).Tooltip(func() string {
		if v := readers.Resolve(o.Tooltip, o.TooltipFunc); v != "" {
			return v
		}
		return label()
	}).Style(s.Size(m.triggerSize), paintutil.ControlRadius(t))
	if o.Variant == button.Neutral {
		anchor.Style(s.Dynamic(func() s.Attr {
			tok := t.Get()
			if open != nil && open.Get() {
				return s.Of(s.Background(tok.Action.Secondary), s.BorderColor(tok.Action.SecondaryBorderHover))
			}
			if !active() {
				return s.Of(s.BorderColor(tok.Border.Control), s.Hover(s.BorderColor(tok.Action.SecondaryBorderHover)), s.Disabled(s.BorderColor(tok.Disabled.Border)))
			}
			return s.Attr{}
		}))
	}
	var icon, probe ui.Element
	anchor.Children(func() {
		icon = ui.Box().Style(s.Size(m.iconSize), s.NoShrink(true)).AccessHidden(true)
		// The singular pose exposes inherited disablement before the next paint.
		probe = ui.Box().Style(s.Position(s.Absolute), s.Size(1), s.Disabled(s.Width(2), s.Skew(45, 45))).PassThrough(true).IgnoreInput(true).AccessHidden(true)
	})
	unavailable := func() bool {
		if !probe.Valid() || ui.Untrack(disabled) || c.WindowHidden().Peek() {
			return true
		}
		_, _, ok := probe.WindowToLocal(0, 0)
		return !ok
	}
	inView := anchor.InView(ui.InViewOptions{})
	onActivate(anchor, func() bool { return !unavailable() && inView.Peek() }, func() {
		if o.OnClick != nil {
			o.OnClick()
		}
	})
	renderMotion(icon, m, o, t, active, reduce, inView, unavailable, open != nil)
	return trigger{anchor, probe, unavailable}
}

// A release sent to the latest capture target belongs only to its own
// primary press. A keyboard activation has no pointer prerequisite.
func onActivate(el ui.Element, available func() bool, action func()) {
	var held, blocked bool
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			held = ev.Button == 0 && available()
			blocked = false
		case ui.PointerCancel:
			blocked = true
			held = false
		case ui.PointerRelease:
			blocked = ev.Button != 0 || !held
			held = false
		}
	}).OnKey(func(ui.KeyEvent) bool { blocked = false; return false }).OnClick(func() {
		held = false
		if !blocked && available() {
			action()
		}
		blocked = false
	})
}
