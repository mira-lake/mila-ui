package threadpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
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
	MenuOpen bool

	preferred CachePolicyMode
}

// DismissTransient closes the cache policy selection menu without altering the
// host-owned CachePolicyMode or the remembered strategy.
func (s *CachePolicyState) DismissTransient() {
	if s == nil {
		return
	}
	s.MenuOpen = false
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
func CachePolicyControl(c *ui.Context, state *CachePolicyState, o CachePolicyOptions) ui.Element {
	if state == nil {
		panic("threadpanel: CachePolicyControl requires a non-nil *CachePolicyState")
	}

	tok := theme.TokensOf(c)
	labels := o.Labels.resolved()
	reduced := motion.Reduced(c, o.ReduceMotion)
	rtl := c.Direction() == ui.RightToLeft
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

	root := ui.Row(c).
		Height(h).AlignItems(ui.Center).Gap(0).Shrink(0).
		Radius(outerR).Role(ui.RoleGroup).Label(labels.Control).
		Disabled(o.Disabled).DimDisabled(false)
	mount.Bind(c, root, "cache-policy-mount", state, (*CachePolicyState).DismissTransient)

	disabled := o.Disabled || root.IsDisabled()
	if (disabled || c.WindowHidden()) && state.MenuOpen {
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
		root.Background(ui.Transparent).Border(theme.BorderWidthBase, ui.Transparent)
	default:
		bg := tone.Surface
		if flatSurface {
			bg = tok.Surface.Canvas
		}
		edge := ui.Transparent
		if strokeElevation {
			edge = tone.Border
		}
		root.Background(bg).Border(theme.BorderWidthBase, edge)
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
		el.Height(innerH).Padding(0).BorderWidth(0)
		if isToggle {
			el.Width(cachePolicyToggleWidth)
			if rtl {
				el.Radius(innerSeamR, innerOuterR, innerOuterR, innerSeamR)
			} else {
				el.Radius(innerOuterR, innerSeamR, innerSeamR, innerOuterR)
			}
		} else {
			el.Width(cachePolicyCaretWidth)
			if rtl {
				el.Radius(innerOuterR, innerSeamR, innerSeamR, innerOuterR)
			} else {
				el.Radius(innerSeamR, innerOuterR, innerOuterR, innerSeamR)
			}
		}

		if disabled {
			el.Background(ui.Transparent).TextColor(tok.Disabled.Icon)
			return
		}
		hovered := el.Hovered()
		pressed := el.Pressed() || partOpen
		focused := el.Focused() || el.FocusVisible()

		if active && tone != nil {
			el.TextColor(tone.Text)
			switch {
			case flatSurface:
				bg := tok.Surface.Canvas
				if hovered || pressed {
					el.Background(bg).Gradient(bg, bg, 0)
				} else {
					el.Background(ui.Transparent).LinearGradient(ui.LinearGradient{})
				}
			case pressed:
				el.Background(tone.SurfacePressed)
			case hovered:
				el.Background(tone.SurfaceHover)
			default:
				el.Background(ui.Transparent)
			}
			return
		}

		switch {
		case pressed:
			if flatSurface {
				bg := tok.Surface.Canvas
				el.Background(bg).Gradient(bg, bg, 0).TextColor(tok.Text.Primary)
			} else {
				el.Background(tok.Action.GhostPressed).TextColor(tok.Text.Primary)
			}
		case hovered || focused:
			if flatSurface {
				bg := tok.Surface.Canvas
				el.Background(bg).Gradient(bg, bg, 0).TextColor(tok.Text.Primary)
			} else {
				el.Background(tok.Action.GhostHover).TextColor(tok.Text.Primary)
			}
		case root.Hovered():
			el.Background(ui.Transparent).TextColor(tok.Text.Muted)
		default:
			el.Background(ui.Transparent).TextColor(tok.Text.Faint)
		}
	}

	return root.Children(func() {
		c.Key("toggle")
		toggleBtn := button.IconButton(c, toggleLabel, toggleIcon, button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			Pill:         true,
			Selected:     active,
			Disabled:     disabled,
			ReduceMotion: reduced,
		}).Tooltip(toggleTooltip)
		styleSplitPart(toggleBtn, false, true)
		toggleBtn.OnClick(func() {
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

		c.Key("menu")
		angle := float32(0)
		if state.MenuOpen {
			angle = 180
		}
		parts := button.MenuButton(c, &state.MenuOpen, labels.MenuTooltip, button.Options{
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				IconOnly:     true,
				Disabled:     disabled,
				ReduceMotion: reduced,
			},
			Icon:      icons.ChevronDown(),
			IconAngle: angle,
		})
		if state.MenuOpen && (disabled || c.WindowHidden()) {
			state.MenuOpen = false
			parts.Trigger.Expanded(false)
		}
		styleSplitPart(parts.Trigger, state.MenuOpen, false)

		compactSel := preferred == CachePolicyAutoCompact
		keepWarmSel := preferred == CachePolicyKeepWarm
		menu.BuildPopup(c, parts, []menu.MenuGroup{
			{
				ID: "cache-policy",
				Items: []menu.Entry{
					{
						ID:       string(CachePolicyAutoCompact),
						Label:    labels.AutoCompact,
						Icon:     icons.FoldVertical(),
						Selected: &compactSel,
					},
					{
						ID:       string(CachePolicyKeepWarm),
						Label:    labels.KeepWarm,
						Icon:     icons.Flame(),
						Selected: &keepWarmSel,
					},
				},
			},
		}, menu.Options{
			Label:        labels.MenuTooltip,
			Placement:    menu.MenuBelowEnd,
			ReduceMotion: reduced,
			OnAction: func(id string) {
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
}
