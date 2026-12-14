package threadpanel

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CachePolicyMode selects the active session cache automation policy.
// Its zero value (CachePolicyOff) disables automatic cache actions.
type CachePolicyMode string

const (
	// CachePolicyOff disables automatic session cache actions.
	CachePolicyOff CachePolicyMode = ""
	// CachePolicyAutoCompact requests automatic context compaction before idle expiry.
	CachePolicyAutoCompact CachePolicyMode = "auto_compact"
	// CachePolicyKeepWarm requests periodic lightweight pings to keep the cache warm.
	CachePolicyKeepWarm CachePolicyMode = "keep_warm"
)

// CachePolicyState retains transient menu-open state and the user's last chosen
// active strategy for a CachePolicyControl. Its zero value is ready to use and
// defaults its bound strategy to CachePolicyAutoCompact; retain one instance
// per mounted session and window. Call DismissTransient when switching sessions
// or hiding the host canvas.
type CachePolicyState struct {
	panelUpdates
	MenuOpen bool

	preferred CachePolicyMode
}

// DismissTransient closes the cache policy selection menu without altering the
// host-owned CachePolicyMode or the remembered strategy.
func (s *CachePolicyState) DismissTransient() {
	if s == nil {
		return
	}
	if s.MenuOpen {
		s.MenuOpen = false
		s.Refresh()
	}
}

// CachePolicyLabels supplies optional caller-localized strings for
// CachePolicyControl tooltips, accessibility names, and mode menu entries.
// Empty fields fall back to concise English defaults.
type CachePolicyLabels struct {
	Control           string
	EnableAutoCompact string
	EnableKeepWarm    string
	ToggleOffTooltip  string
	MenuTooltip       string
	AutoCompact       string
	KeepWarm          string
}

func (l CachePolicyLabels) resolved() CachePolicyLabels {
	if l.Control == "" {
		l.Control = "Cache policy"
	}
	if l.EnableAutoCompact == "" {
		l.EnableAutoCompact = "Enable auto compact"
	}
	if l.EnableKeepWarm == "" {
		l.EnableKeepWarm = "Enable keep warm"
	}
	if l.ToggleOffTooltip == "" {
		l.ToggleOffTooltip = "Disable cache policy"
	}
	if l.MenuTooltip == "" {
		l.MenuTooltip = "Choose cache policy"
	}
	if l.AutoCompact == "" {
		l.AutoCompact = "Auto compact"
	}
	if l.KeepWarm == "" {
		l.KeepWarm = "Keep warm"
	}
	return l
}

// CachePolicyOptions configures a compact icon-only split toggle for session
// cache policies. Mode is host-owned; OnChange receives requested mode updates.
type CachePolicyOptions struct {
	// ModeFunc overrides Mode.
	ModeFunc func() CachePolicyMode
	// DisabledFunc overrides Disabled.
	DisabledFunc func() bool

	Mode         CachePolicyMode
	Labels       CachePolicyLabels
	Disabled     bool
	ReduceMotion bool
	OnChange     func(CachePolicyMode)
}

const (
	cachePolicyToggleWidth float32 = 24
	cachePolicyCaretWidth  float32 = 15
)

// CachePolicyControl renders a fixed-width icon-only split toggle for session
// cache policies. Clicking the leading icon toggles between CachePolicyOff and
// the currently selected strategy (defaulting to CachePolicyAutoCompact and
// remembering whichever strategy was last chosen from the menu); clicking the
// attached trailing caret opens a compact two-option mutually-exclusive menu
// that switches and activates CachePolicyAutoCompact or CachePolicyKeepWarm.
//
// Retain one CachePolicyState per mounted session and window; CachePolicyControl
// panics if state is nil. It performs no timers, I/O, or background work.
func CachePolicyControl(state *CachePolicyState, o CachePolicyOptions) ui.Element {
	if state == nil {
		panic("threadpanel: CachePolicyControl requires a non-nil *CachePolicyState")
	}
	mount.Bind(state, func(s *CachePolicyState) { s.MenuOpen = false })
	root := ui.Row()
	return root.Children(func() {
		mountSnapshot(&state.panelUpdates, nil, struct{}{}, o, func() (struct{}, CachePolicyOptions) {
			live := o
			if o.ModeFunc != nil {
				live.Mode = o.ModeFunc()
			}
			if o.DisabledFunc != nil {
				live.Disabled = o.DisabledFunc()
			}
			return struct{}{}, live
		}, func(_ struct{}, live CachePolicyOptions) { renderCachePolicyControl(state, live) })
	})
}

func renderCachePolicyControl(state *CachePolicyState, o CachePolicyOptions) ui.Element {
	c := ui.Current()

	tok := *theme.TokensOf().Peek()
	labels := o.Labels.resolved()
	reduced := motion.Reduced(o.ReduceMotion).Peek()
	rtl := panelRTL(c)
	flatSurface := tok.Traits.FlatRestingSurfaces
	strokeElevation := tok.Traits.StrokeElevation

	isCompact := o.Mode == CachePolicyAutoCompact
	isKeepWarm := o.Mode == CachePolicyKeepWarm
	active := isCompact || isKeepWarm
	if active {
		state.preferred = o.Mode
	}
	preferred := state.preferred
	if preferred != CachePolicyAutoCompact && preferred != CachePolicyKeepWarm {
		preferred = CachePolicyAutoCompact
	}

	h := button.Compact.Height()
	outerR := h / 2
	innerH := h - 2*theme.BorderWidthBase
	innerOuterR := theme.NestedRadius(outerR, theme.BorderWidthBase)
	innerSeamR := tok.Radius.Small

	root := ui.Row().
		Style(style.Height(h), style.Align(style.Center), style.Gap(0), style.NoShrink(true), style.Radius(outerR)).Role(ui.RoleGroup).Label(labels.Control).
		Disabled(o.Disabled).DimDisabled(false)

	disabled := o.Disabled
	if (disabled || c.WindowHidden().Peek()) && state.MenuOpen {
		state.MenuOpen = false
	}

	var tone *theme.Tone
	switch {
	case isCompact:
		t := tok.Accent.Blue
		tone = &t
	case isKeepWarm:
		t := tok.Accent.Amber
		tone = &t
	}

	switch {
	case disabled || !active:
		root.Style(style.Background(style.Transparent)).Style(style.BorderWidth(theme.BorderWidthBase), style.BorderColor(style.Transparent))
	default:
		bg := tone.Surface
		if flatSurface {
			bg = tok.Surface.Canvas
		}
		edge := style.Transparent
		if strokeElevation {
			edge = tone.Border
		}
		root.Style(style.Background(bg)).Style(style.BorderWidth(theme.BorderWidthBase), style.BorderColor(edge))
	}

	toggleIcon := icons.FoldVertical()
	if preferred == CachePolicyKeepWarm {
		toggleIcon = icons.Flame()
	}
	toggleLabel := labels.EnableAutoCompact
	toggleTooltip := labels.EnableAutoCompact
	if preferred == CachePolicyKeepWarm {
		toggleLabel = labels.EnableKeepWarm
		toggleTooltip = labels.EnableKeepWarm
	}
	if isCompact {
		toggleLabel = labels.ToggleOffTooltip
		toggleTooltip = labels.AutoCompact + " · " + labels.ToggleOffTooltip
	} else if isKeepWarm {
		toggleLabel = labels.ToggleOffTooltip
		toggleTooltip = labels.KeepWarm + " · " + labels.ToggleOffTooltip
	}

	styleSplitPart := func(el ui.Element, partOpen bool, isToggle bool) {
		el.Style(style.Height(innerH)).Style(style.Padding(0)).Style(style.BorderWidth(0))
		if isToggle {
			el.Style(style.Width(cachePolicyToggleWidth))
			if rtl {
				el.Style(style.Radius(innerSeamR, innerOuterR, innerOuterR, innerSeamR))
			} else {
				el.Style(style.Radius(innerOuterR, innerSeamR, innerSeamR, innerOuterR))
			}
		} else {
			el.Style(style.Width(cachePolicyCaretWidth))
			if rtl {
				el.Style(style.Radius(innerOuterR, innerSeamR, innerSeamR, innerOuterR))
			} else {
				el.Style(style.Radius(innerSeamR, innerOuterR, innerOuterR, innerSeamR))
			}
		}

		if disabled {
			el.Style(style.Background(style.Transparent)).Style(style.TextColor(tok.Disabled.Icon))
			return
		}
		base, hover, pressed, ink := style.Transparent, tok.Action.GhostHover, tok.Action.GhostPressed, tok.Text.Faint
		if active {
			ink = tone.Text
			hover = tone.SurfaceHover
			pressed = tone.SurfacePressed
		}
		if flatSurface {
			hover = tok.Surface.Canvas
			pressed = hover
		}
		if partOpen {
			base = pressed
		}
		hot := tok.Text.Primary
		if active {
			hot = ink
		}
		el.Style(style.Background(base), style.TextColor(ink), style.Hover(style.Background(hover), style.TextColor(hot)), style.Focused(style.TextColor(hot)), style.Pressed(style.Background(pressed), style.TextColor(hot)))
	}

	return root.Children(func() {
		toggleBtn := button.IconButton(toggleLabel, toggleIcon, button.Style{
			Variant:  button.Quiet,
			Size:     button.Compact,
			Pill:     true,
			Selected: prop.Flag(active),
		}).Disabled(disabled).Key("toggle").Tooltip(toggleTooltip)
		styleSplitPart(toggleBtn, false, true)
		onPanelClick(toggleBtn, func() {
			defer state.Refresh()
			state.MenuOpen = false
			if o.OnChange == nil {
				return
			}
			if active {
				o.OnChange(CachePolicyOff)
				return
			}
			o.OnChange(preferred)
		})

		open := fieldSignal(&state.MenuOpen)
		parts := button.MenuButton(open, labels.MenuTooltip, button.Options{
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				IconOnly: true,
			},
			Icon: icons.ChevronDown,
			IconAngle: func() float32 {
				if open.Get() {
					return 180
				}
				return 0
			},
		})
		parts.Trigger.Disabled(disabled)
		guard := panelPress(parts.Trigger)
		ui.Watch(open.Get, func(v, _ bool) {
			if v && !guard.AllowClick() {
				open.Set(false)
			}
		})
		styleSplitPart(parts.Trigger, state.MenuOpen, false)

		compactSel := preferred == CachePolicyAutoCompact
		keepWarmSel := preferred == CachePolicyKeepWarm
		withPanelOverlayReduced(reduced, func() {
			menu.BuildPopup(parts, []menu.MenuGroup{
				{
					ID: "cache-policy",
					Items: []menu.Entry{
						{
							ID:       string(CachePolicyAutoCompact),
							Label:    labels.AutoCompact,
							Icon:     icons.FoldVertical(),
							Selected: ui.NewSignal(compactSel),
						},
						{
							ID:       string(CachePolicyKeepWarm),
							Label:    labels.KeepWarm,
							Icon:     icons.Flame(),
							Selected: ui.NewSignal(keepWarmSel),
						},
					},
				},
			}, menu.Options{
				Label:     prop.Str(labels.MenuTooltip),
				Placement: menu.MenuBelowEnd,
				OnAction: func(id string) {
					if !guard.AllowClick() {
						return
					}
					defer state.Refresh()
					next := CachePolicyMode(id)
					state.MenuOpen = false
					if next == CachePolicyAutoCompact || next == CachePolicyKeepWarm {
						state.preferred = next
					}
					if o.OnChange != nil {
						o.OnChange(next)
					}
				},
			}, true)
		})
	})
}
