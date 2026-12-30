package notificationcenter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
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
type BellButtonOptions struct {
	// Active reports whether the bell's associated view or filter is active.
	// It tilts the bell and applies active button styling.
	Active prop.Bool
	// Label is the accessible name for the trigger. Nil or empty falls back to
	// the localized notifications title.
	Label prop.Text
	// Tooltip overrides the hover tooltip. Nil or empty uses Label.
	Tooltip prop.Text
	// Size selects trigger and badge density. Zero (theme.ControlMedium) renders the
	// standard 40-DIP trigger; theme.ControlSmall renders a compact 28-DIP header
	// trigger; theme.ControlLarge renders a 44-DIP trigger.
	Size theme.ControlSize
	// Variant selects button emphasis (button.Neutral bordered by default, or
	// button.Quiet for compact headers and toolbars).
	Variant button.Variant
	// OnClick runs when the user activates the visible bell trigger.
	OnClick func()
}

// BellButton renders the animated vector bell and rolling numeric count badge
// as a reusable standalone trigger without mounting a notification inbox panel.
// The count parameter accepts either a static int or a live func() int reader;
// values <= 0 hide the numeric badge and positive increases ring the bell.
func BellButton[N prop.IntValue](count N, o BellButtonOptions) ui.Element {
	var readCount func() int
	switch v := any(count).(type) {
	case int:
		readCount = func() int { return v }
	case func() int:
		readCount = v
	}
	return renderBellTrigger(readCount, o, nil).anchor
}

type trigger struct {
	anchor   ui.Element
	probe    ui.Element
	disabled func() bool
	reduced  ui.Reader[bool]
}

func renderBellTrigger(readCount func() int, o BellButtonOptions, open *ui.Signal[bool]) trigger {
	c := ui.Current()
	t := theme.TokensOf()
	m := bellMetricsFor(o.Size)
	count := ui.NewMemo(func() int {
		if readCount == nil {
			return 0
		}
		return max(0, readCount())
	})
	label := func() string {
		if v := prop.ReadText(o.Label); v != "" {
			return v
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "notificationCenterTitle", nil)
	}
	active := func() bool { return prop.ReadBool(o.Active) }
	reduce := motion.Reduced()
	face := button.Style{Variant: o.Variant, Size: o.Size, IconOnly: true}
	if open == nil {
		face.Selected = active
	}
	anchor := button.StyleButton(ui.ButtonBase(), face).Label(label).Tooltip(func() string {
		if v := prop.ReadText(o.Tooltip); v != "" {
			return v
		}
		return label()
	}).Style(s.Size(m.triggerSize), s.NoShrink(true), paintutil.ControlRadius(t))
	if open == nil {
		anchor.Description(func() string {
			if prop.ReadText(o.Label) != "" || prop.ReadText(o.Tooltip) != "" {
				return ""
			}
			n := count.Get()
			if n <= 0 {
				return ""
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "notificationCenterSummary", map[string]any{"count": n})
		})
	}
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
	var icon ui.Element
	// Panel retirement must see inherited changes in the layout pass.
	probe, _ := paintutil.PassiveCanvas(anchor, paintutil.WatchDisabledStyle)
	ui.OnCleanup(func() {
		probe = ui.Element{}
		icon = ui.Element{}
	})
	unavailable := func() bool {
		return !anchor.Valid() || c.WindowHidden().Peek() || paintutil.DisabledNow(anchor, probe)
	}
	inView := anchor.InView(ui.InViewOptions{})
	anchor.Children(func() {
		icon = ui.Box().Style(s.Size(m.iconSize), s.NoShrink(true)).AccessHidden(true)
		renderMotion(icon, m, count.Get, o.Variant, t, active, reduce, inView, unavailable, open != nil)
	})
	openVersion := func() uint64 {
		if open != nil && open.Peek() {
			return 1
		}
		return 0
	}
	cancel := bindActivate(anchor, false, openVersion, func() bool { return !unavailable() && !anchor.Shown().Empty() }, func() {
		if o.OnClick != nil {
			o.OnClick()
		}
	})
	readers.WatchBool(func() bool {
		return c.WindowHidden().Get() || !inView.Get() || probe.Size().Get().Width > 0
	}, func(off, _ bool) {
		if off {
			cancel()
		}
	})
	return trigger{anchor: anchor, probe: probe, disabled: unavailable, reduced: reduce}
}

// Each button owns a generation shared by concurrent pointer and Space
// presses. Retire both before invoking a callback that may replace the data.
// A directional action also tracks changes to the fact it was based on.
func bindActivate(el ui.Element, inScroll bool, revision func() uint64, available func() bool, action func()) func() {
	var generation uint64
	cancel := func() { generation++ }
	// Focus may move into the anchored panel without leaving its scope.
	inView := el.InView(ui.InViewOptions{})
	readers.WatchBool(func() bool { return el.Focused() && inView.Get() }, func(now, before bool) {
		if before && !now {
			cancel()
		}
	})
	el.OnKey(mount.RepeatActivation)
	capture := func() func() bool {
		pressed := generation
		var version uint64
		if revision != nil {
			version = revision()
		}
		return func() bool { return generation == pressed && (revision == nil || version == revision()) }
	}
	var blocked func() bool
	if inScroll {
		blocked = mount.GuardPassiveRelease(el, capture)
	} else {
		blocked = mount.GuardTargetRelease(el, capture)
	}
	el.OnClick(func() {
		if !blocked() && available() {
			cancel()
			action()
		}
	})
	return cancel
}
