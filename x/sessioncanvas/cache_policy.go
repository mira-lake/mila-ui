package sessioncanvas

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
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
	updates panelchrome.Updates
	// MenuOpen reports whether the cache policy dropdown menu is currently open.
	MenuOpen bool

	preferred CachePolicyMode
}

// Refresh publishes direct edits to retained cache policy fields. Call Refresh
// on the UI thread.
func (s *CachePolicyState) Refresh() {
	if s == nil {
		return
	}
	s.updates.Refresh()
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
	// Control is the accessible group label for the split cache policy control.
	Control prop.Text
	// EnableAutoCompact is the toggle label and tooltip when auto compact is the bound inactive strategy.
	EnableAutoCompact prop.Text
	// EnableKeepWarm is the toggle label and tooltip when keep warm is the bound inactive strategy.
	EnableKeepWarm prop.Text
	// ToggleOffTooltip is the toggle label and tooltip when an active cache policy can be turned off.
	ToggleOffTooltip prop.Text
	// MenuTooltip is the tooltip and accessible label for the strategy selection dropdown trigger.
	MenuTooltip prop.Text
	// AutoCompact is the localized display name for CachePolicyAutoCompact.
	AutoCompact prop.Text
	// KeepWarm is the localized display name for CachePolicyKeepWarm.
	KeepWarm prop.Text
}

type cachePolicyResolvedLabels struct {
	control           string
	enableAutoCompact string
	enableKeepWarm    string
	toggleOffTooltip  string
	menuTooltip       string
	autoCompact       string
	keepWarm          string
}

func (l CachePolicyLabels) resolve() cachePolicyResolvedLabels {
	return cachePolicyResolvedLabels{
		control:           panelchrome.ResolvePropText(l.Control, "Cache policy"),
		enableAutoCompact: panelchrome.ResolvePropText(l.EnableAutoCompact, "Enable auto compact"),
		enableKeepWarm:    panelchrome.ResolvePropText(l.EnableKeepWarm, "Enable keep warm"),
		toggleOffTooltip:  panelchrome.ResolvePropText(l.ToggleOffTooltip, "Disable cache policy"),
		menuTooltip:       panelchrome.ResolvePropText(l.MenuTooltip, "Choose cache policy"),
		autoCompact:       panelchrome.ResolvePropText(l.AutoCompact, "Auto compact"),
		keepWarm:          panelchrome.ResolvePropText(l.KeepWarm, "Keep warm"),
	}
}

// CachePolicyOptions configures a compact icon-only split toggle for session
// cache policies. Mode is host-owned; OnChange receives requested mode updates.
// Disable the control using native Element.Disabled on the returned element or
// an ancestor container, and configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type CachePolicyOptions struct {
	// Mode supplies the current host-owned cache policy mode.
	Mode func() CachePolicyMode
	// Labels supplies optional caller-localized labels and tooltips.
	Labels CachePolicyLabels
	// OnChange is invoked with the next requested CachePolicyMode when toggled or selected from the menu.
	OnChange func(CachePolicyMode)
}

const (
	cachePolicyToggleWidth float32 = 24
	cachePolicyCaretWidth  float32 = 15
)

func cachePolicyModeCode(m CachePolicyMode) int {
	switch m {
	case CachePolicyAutoCompact:
		return 1
	case CachePolicyKeepWarm:
		return 2
	default:
		return 0
	}
}

func cachePolicyPreferredOrDefault(m CachePolicyMode) CachePolicyMode {
	if m == CachePolicyAutoCompact || m == CachePolicyKeepWarm {
		return m
	}
	return CachePolicyAutoCompact
}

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
		panic("sessioncanvas: CachePolicyControl requires a non-nil *CachePolicyState")
	}
	c := ui.Current()
	mount.Bind(state, func(s *CachePolicyState) { s.MenuOpen = false })

	h := button.Compact.Height()
	outerR := h / 2
	innerH := h - 2*theme.BorderWidthBase
	innerOuterR := theme.NestedRadius(outerR, theme.BorderWidthBase)

	root := ui.Row().
		Style(style.Height(h), style.Align(style.Center), style.Gap(0), style.NoShrink(true), style.Radius(outerR)).
		Role(ui.RoleGroup).
		Label(panelchrome.PropTextOr(o.Labels.Control, "Cache policy")).
		DimDisabled(false)

	tokens := paintutil.ObserveTheme(root)
	gate := overlay.TrackAvailability(root, nil, nil)
	disabled := ui.NewMemo(func() bool { return gate.Get().Disabled })
	disProbe := paintutil.DisabledProbe(root)

	readMode := func() CachePolicyMode {
		state.updates.Changes()
		if o.Mode != nil {
			return o.Mode()
		}
		return CachePolicyOff
	}
	initMode := CachePolicyOff
	if o.Mode != nil {
		initMode = ui.Untrack(o.Mode)
	}
	if initMode == CachePolicyAutoCompact || initMode == CachePolicyKeepWarm {
		state.preferred = initMode
	}
	preferredSig := ui.NewSignal(cachePolicyPreferredOrDefault(state.preferred)).OwnedWrite()
	open := state.updates.BindBool(&state.MenuOpen)

	readers.WatchInt(func() int {
		return cachePolicyModeCode(readMode())
	}, func(next, _ int) {
		switch next {
		case 1:
			state.preferred = CachePolicyAutoCompact
			preferredSig.Set(CachePolicyAutoCompact)
		case 2:
			state.preferred = CachePolicyKeepWarm
			preferredSig.Set(CachePolicyKeepWarm)
		}
	})

	readers.WatchUint64(func() uint64 { return state.updates.Changes() }, func(_, _ uint64) {
		if pref := cachePolicyPreferredOrDefault(state.preferred); preferredSig.Peek() != pref {
			preferredSig.Set(pref)
		}
	})

	readers.WatchBool(func() bool {
		a := gate.Get()
		return a.Disabled || a.Hidden
	}, func(unavailable, _ bool) {
		if unavailable && (open.Peek() || state.MenuOpen) {
			state.MenuOpen = false
			open.Set(false)
		}
	})

	isActive := func(m CachePolicyMode) bool {
		return m == CachePolicyAutoCompact || m == CachePolicyKeepWarm
	}
	toneFor := func(tok *theme.Tokens, m CachePolicyMode) (theme.Tone, bool) {
		switch m {
		case CachePolicyAutoCompact:
			return tok.Accent.Blue, true
		case CachePolicyKeepWarm:
			return tok.Accent.Amber, true
		default:
			return theme.Tone{}, false
		}
	}

	root.Style(style.Dynamic(func() style.Attr {
		tok := tokens.Get()
		m := readMode()
		dis := disabled.Get()
		tone, active := toneFor(tok, m)
		if dis || !active {
			return style.Of(
				style.Background(style.Transparent),
				style.BorderWidth(theme.BorderWidthBase),
				style.BorderColor(style.Transparent),
			)
		}
		bg := tok.RestingSurface(tone.Surface)
		edge := style.Transparent
		if tok.Traits.StrokeElevation {
			edge = tone.Border
		}
		return style.Of(
			style.Background(bg),
			style.BorderWidth(theme.BorderWidthBase),
			style.BorderColor(edge),
		)
	}))

	styleSplitPart := func(el ui.Element, isToggle bool) {
		w := cachePolicyCaretWidth
		if isToggle {
			w = cachePolicyToggleWidth
		}
		el.Style(style.Height(innerH), style.Width(w), style.Padding(0), style.BorderWidth(0))
		el.Style(style.Dynamic(func() style.Attr {
			tok := tokens.Get()
			rtl := c.Direction() == ui.RightToLeft
			m := readMode()
			dis := disabled.Get()
			partOpen := !isToggle && open.Get()
			innerSeamR := tok.Radius.Small

			var radiusAttr style.Attr
			if isToggle != rtl {
				radiusAttr = style.Radius(innerOuterR, innerSeamR, innerSeamR, innerOuterR)
			} else {
				radiusAttr = style.Radius(innerSeamR, innerOuterR, innerOuterR, innerSeamR)
			}

			if dis {
				return style.Of(
					radiusAttr,
					style.Background(style.Transparent),
					style.TextColor(tok.Disabled.Icon),
				)
			}
			tone, active := toneFor(tok, m)
			base, hover, pressed, ink := style.Transparent, tok.Action.GhostHover, tok.Action.GhostPressed, tok.Text.Faint
			if active {
				ink = tone.Text
				hover = tone.SurfaceHover
				pressed = tone.SurfacePressed
			}
			hover = tok.RestingSurface(hover)
			pressed = tok.RestingSurface(pressed)
			if partOpen {
				base = pressed
			}
			hot := tok.Text.Primary
			if active {
				hot = ink
			}
			return style.Of(
				radiusAttr,
				style.Background(base),
				style.TextColor(ink),
				style.Hover(style.Background(hover), style.TextColor(hot)),
				style.Focused(style.TextColor(hot)),
				style.Pressed(style.Background(pressed), style.TextColor(hot)),
			)
		}))
	}

	toggleLabel := func() string {
		labels := o.Labels.resolve()
		m := readMode()
		if isActive(m) {
			return labels.toggleOffTooltip
		}
		if preferredSig.Get() == CachePolicyKeepWarm {
			return labels.enableKeepWarm
		}
		return labels.enableAutoCompact
	}
	toggleTooltip := func() string {
		labels := o.Labels.resolve()
		switch readMode() {
		case CachePolicyAutoCompact:
			return labels.autoCompact + " · " + labels.toggleOffTooltip
		case CachePolicyKeepWarm:
			return labels.keepWarm + " · " + labels.toggleOffTooltip
		}
		if preferredSig.Get() == CachePolicyKeepWarm {
			return labels.enableKeepWarm
		}
		return labels.enableAutoCompact
	}
	menuTooltip := panelchrome.PropTextOr(o.Labels.MenuTooltip, "Choose cache policy")

	return root.Children(func() {
		toggleBtn := button.Button(toggleLabel, button.Options{
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				IconOnly: true,
				Pill:     true,
				Selected: func() bool { return isActive(readMode()) },
			},
			Icon: func() *ui.SVG {
				if preferredSig.Get() == CachePolicyKeepWarm {
					return icons.Flame()
				}
				return icons.FoldVertical()
			},
		}).Key("toggle").Tooltip(toggleTooltip)
		styleSplitPart(toggleBtn, true)
		panelchrome.BindClick(toggleBtn, func() {
			state.MenuOpen = false
			open.Set(false)
			if o.OnChange == nil {
				return
			}
			cur := CachePolicyOff
			if o.Mode != nil {
				cur = ui.Untrack(o.Mode)
			}
			if isActive(cur) {
				o.OnChange(CachePolicyOff)
				return
			}
			o.OnChange(cachePolicyPreferredOrDefault(preferredSig.Peek()))
		})

		parts := button.MenuButton(open, menuTooltip, button.Options{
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
		trigProbe := paintutil.DisabledProbe(parts.Trigger)
		ui.OnCleanup(func() {
			if trigProbe.Valid() {
				trigProbe.Remove()
			}
			trigProbe = ui.Element{}
		})
		blocked := mount.GuardSelfRelease(parts.Trigger)
		readers.WatchBool(open.Get, func(v, _ bool) {
			if v && (gate.Peek().Hidden || mount.DisabledSync(root, disProbe) || mount.DisabledSync(parts.Trigger, trigProbe) || blocked()) {
				state.MenuOpen = false
				open.Set(false)
			}
		})
		styleSplitPart(parts.Trigger, false)

		menu.BuildPopup(parts, func() []menu.MenuGroup {
			labels := o.Labels.resolve()
			pref := preferredSig.Get()
			return []menu.MenuGroup{
				{
					ID: "cache-policy",
					Items: []menu.Entry{
						{
							ID:       string(CachePolicyAutoCompact),
							Label:    labels.autoCompact,
							Icon:     icons.FoldVertical(),
							Selected: ui.NewSignal(pref == CachePolicyAutoCompact),
						},
						{
							ID:       string(CachePolicyKeepWarm),
							Label:    labels.keepWarm,
							Icon:     icons.Flame(),
							Selected: ui.NewSignal(pref == CachePolicyKeepWarm),
						},
					},
				},
			}
		}, menu.Options{
			Label:     menuTooltip,
			Placement: menu.BelowEnd,
			OnAction: func(id string) {
				if gate.Peek().Hidden || mount.DisabledSync(root, disProbe) || mount.DisabledSync(parts.Trigger, trigProbe) {
					return
				}
				next := CachePolicyMode(id)
				state.MenuOpen = false
				open.Set(false)
				if next == CachePolicyAutoCompact || next == CachePolicyKeepWarm {
					state.preferred = next
					preferredSig.Set(next)
				}
				if o.OnChange != nil {
					o.OnChange(next)
				}
			},
		}, true)
	})
}
