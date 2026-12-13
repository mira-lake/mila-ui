package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Variant selects an action's visual emphasis, without changing its behavior.
type Variant int

const (
	// Neutral is a normal bordered action.
	Neutral Variant = iota
	// Primary identifies the main action in an area.
	Primary
	// Quiet is a low-emphasis action. Hover and press reveal its boundary.
	Quiet
	// Danger is a destructive action, identified by text as well as color.
	Danger
)

// Size selects a fixed height, icon size and proportional content spacing.
type Size = theme.ControlSize

const (
	// Medium is the standard 36 DIP control.
	Medium Size = theme.ControlMedium
	// Small is the compact 28 DIP control for pointer driven dense interfaces.
	Small Size = theme.ControlSmall
	// Large is the 44 DIP control for touch and spacious surfaces.
	Large Size = theme.ControlLarge
	// Compact is the 24 DIP high-density control for inline chips, popovers, and row tools.
	Compact Size = theme.ControlCompact
	// Mini is the 20 DIP micro control for embedded clear buttons, pill tags, and tight utility bars.
	Mini Size = theme.ControlMini
)

var buttonPressTransition = &ui.Transition{
	Animation: ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationRelease, Bounce: 0.12}},
	Pose:      true,
}

func sizeSpacing(sz Size, tok *theme.Tokens) (padding, gap float32) {
	switch sz {
	case Mini:
		return paintutil.NativeSpace(tok, 1.25), paintutil.NativeSpace(tok, 0.75)
	case Compact:
		return paintutil.NativeSpace(tok, 1.5), paintutil.NativeSpace(tok, 1)
	case Small:
		return paintutil.NativeSpace(tok, 2), paintutil.NativeSpace(tok, 1)
	case Large:
		return paintutil.NativeSpace(tok, 4), paintutil.NativeSpace(tok, 2)
	default:
		return paintutil.NativeSpace(tok, 3), paintutil.NativeSpace(tok, 1.5)
	}
}

func buttonRadius(tok theme.Tokens, o Style) float32 {
	if o.Pill {
		return tok.Radius.Pill
	}
	if o.Size == Compact || o.Size == Mini {
		return tok.Radius.Small
	}
	return tok.Radius.Control
}

func buttonFontSize(tok theme.Tokens, o Style) float32 {
	if o.Size == Compact || o.Size == Mini {
		return tok.Typography.Caption
	}
	return tok.Typography.Body
}

// Style configures a native button's face and availability.
// Busy preserves the label and geometry, blocks activation, and exposes the
// accessibility busy state without dimming an otherwise enabled button.
// Optional *Func fields override their static counterparts reactively when non-nil.
type Style struct {
	Variant     Variant
	VariantFunc func() Variant
	Size        Size
	IconOnly    bool
	// Pill rounds the button corners to a full capsule (or circle when IconOnly).
	Pill bool
	// Selected marks a persistent destination or active-filter action.
	// It sets native checked semantics and applies selection styling for
	// Neutral and Quiet variants while leaving Primary and Danger intact.
	Selected     bool
	SelectedFunc func() bool
	Disabled     bool
	DisabledFunc func() bool
	Busy         bool
	BusyFunc     func() bool
	// ReduceMotion also disables press movement when the application requests it.
	// System reduced motion is always respected.
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

type styleReaders struct {
	variant    func() Variant
	selected   func() bool
	selStatic  bool
	selDyn     bool
	disabled   func() bool
	disStatic  bool
	disDyn     bool
	busy       func() bool
	busyStatic bool
	busyDyn    bool
	reduced    ui.Reader[bool]
}

func resolveStyleReaders(o Style) styleReaders {
	r := styleReaders{
		variant:  func() Variant { return o.Variant },
		selected: readers.False,
		disabled: readers.False,
		busy:     readers.False,
		reduced:  mount.LiveReduced(o.ReduceMotion, o.ReduceMotionFunc),
	}
	if o.VariantFunc != nil {
		r.variant = o.VariantFunc
	}
	if o.SelectedFunc != nil {
		r.selDyn = true
		r.selected = o.SelectedFunc
	} else if o.Selected {
		r.selStatic = true
		r.selected = readers.True
	}
	if o.DisabledFunc != nil {
		r.disDyn = true
		r.disabled = o.DisabledFunc
	} else if o.Disabled {
		r.disStatic = true
		r.disabled = readers.True
	}
	if o.BusyFunc != nil {
		r.busyDyn = true
		r.busy = o.BusyFunc
	} else if o.Busy {
		r.busyStatic = true
		r.busy = readers.True
	}
	return r
}

type styleInternalOpts struct {
	probe            *paintutil.HostProbe
	applySize        bool
	noPressScale     bool
	skipDisabled     bool
	skipBusyControl  bool
	skipReleaseGuard bool
	skipFocusRing    bool
	externalElement  bool
	extraBusyKeys    []ui.Key
	forcePressed     ui.Reader[bool]
	overrideFace     func(tok *theme.Tokens, v Variant, selected, busy, reduced bool) (s.Attr, bool)
	radiusAttr       func(tok *theme.Tokens) s.Attr
	borderWidthAttr  func(tok *theme.Tokens) s.Attr
}

// StyleButton styles an existing ui.Button or ui.ButtonBase and returns it.
// Existing native disabled state is preserved when Style.Disabled and
// Style.DisabledFunc are unset. IconOnly requires a meaningful Label and
// Tooltip supplied by the caller.
func StyleButton(b ui.Element, o Style) ui.Element {
	return styleButtonInternal(b, o, styleInternalOpts{applySize: true, externalElement: true})
}

// StyleFace applies button appearance and disabled/busy feedback to b without
// imposing a fixed height. Existing native disabled state is preserved when
// Style.Disabled and Style.DisabledFunc are unset.
func StyleFace(b ui.Element, o Style) ui.Element {
	return styleButtonInternal(b, o, styleInternalOpts{externalElement: true})
}

func styleButtonInternal(b ui.Element, o Style, cfg styleInternalOpts) ui.Element {
	if !b.Valid() {
		return b
	}
	sr := resolveStyleReaders(o)

	var suppressSig *ui.Signal[bool]
	disOwned := !cfg.skipDisabled && (sr.disStatic || sr.disDyn)
	if !cfg.skipDisabled {
		if sr.disStatic {
			b.Disabled(true)
		} else if sr.disDyn {
			if !cfg.skipReleaseGuard && sr.busyDyn {
				suppressSig = ui.NewSignal(false).OwnedWrite()
				disFn := sr.disabled
				b.Disabled(func() bool { return disFn() || suppressSig.Get() })
			} else {
				b.Disabled(sr.disabled)
			}
		}
	}

	b.DimDisabled(false)

	if !cfg.skipBusyControl {
		attachBusyControl(b, sr.busy, sr.busyDyn, sr.busyStatic, cfg.externalElement, cfg.extraBusyKeys...)
	}

	if sr.selStatic {
		b.Checked(true)
	} else if sr.selDyn {
		b.Checked(sr.selected)
	}

	probe := cfg.probe
	if probe == nil {
		probe = observeButton(b, false, func() bool { return sr.disabled() || suppressSig != nil && suppressSig.Peek() }, nil)
	}
	tokens := probe.Tokens()

	if !cfg.skipFocusRing {
		initTok := tokens.Peek()
		initTok.ConfigureFocusRing(b, false)
		ui.Watch(tokens.Get, func(next, _ *theme.Tokens) {
			if b.Valid() && next != nil {
				next.ConfigureFocusRing(b, false)
			}
		})
	}

	if !cfg.skipReleaseGuard && !sr.disStatic && sr.busyDyn {
		attachBusyReleaseGuard(b, disOwned, suppressSig, sr.busy, probe)
	}

	forcePressed := cfg.forcePressed
	hasForcePressed := !isNilReader(forcePressed)

	b.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		variant := sr.variant()
		selected := sr.selected()
		busy := sr.busy()
		reduced := sr.reduced.Get()
		forcedPress := hasForcePressed && forcePressed.Get() && !busy

		var sizeAttr s.Attr
		if cfg.applySize {
			if o.IconOnly {
				sizeAttr = s.Of(s.Width(o.Size.Height()), s.Height(o.Size.Height()), s.Padding(0), s.Gap(0))
			} else {
				pad, gap := sizeSpacing(o.Size, tok)
				sizeAttr = s.Of(s.Height(o.Size.Height()), s.Padding(0, pad), s.Gap(gap))
			}
		}

		radiusAttr := s.Radius(buttonRadius(*tok, o))
		if cfg.radiusAttr != nil {
			radiusAttr = cfg.radiusAttr(tok)
		}

		var faceAttr s.Attr
		if cfg.overrideFace != nil {
			if ov, ok := cfg.overrideFace(tok, variant, selected, busy, reduced); ok {
				faceAttr = ov
			}
		}
		if faceAttr == (s.Attr{}) {
			faceAttr = buildButtonFaceAttr(*tok, o, variant, selected, busy, reduced, cfg.noPressScale, forcedPress)
		}

		var borderWAttr s.Attr
		if cfg.borderWidthAttr != nil {
			borderWAttr = cfg.borderWidthAttr(tok)
		}

		return s.Of(
			sizeAttr,
			s.FontSize(buttonFontSize(*tok, o)),
			s.FontWeight(s.Medium),
			faceAttr,
			radiusAttr,
			borderWAttr,
		)
	}))

	return b
}

func buildButtonFaceAttr(tok theme.Tokens, o Style, variant Variant, selected, busy, reduced, noPressScale, forcePressed bool) s.Attr {
	eff := o
	eff.Variant = variant
	eff.Selected = selected

	restBg, restInk, restEdge := resolveActionFace(tok, eff, false, false, forcePressed)
	hoverBg, _, hoverEdge := resolveActionFace(tok, eff, false, true, forcePressed)
	pressBg, _, pressEdge := resolveActionFace(tok, eff, false, false, true)
	disBg, disInk, disEdge := resolveActionFace(tok, eff, true, false, false)

	disabledState := s.Disabled(
		s.Background(disBg),
		s.BorderColor(disEdge),
		s.TextColor(disInk),
		s.Scale(1),
	)

	if busy {
		return s.Of(
			s.Background(restBg),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(restEdge),
			s.TextColor(restInk),
			s.Hover(s.Background(restBg), s.BorderColor(restEdge)),
			s.Pressed(s.Background(restBg), s.BorderColor(restEdge), s.Scale(1)),
			disabledState,
		)
	}

	pressAttr := s.Pressed(s.Background(pressBg), s.BorderColor(pressEdge))
	var animAttr s.Attr
	if !reduced && !noPressScale {
		pressAttr = s.Pressed(s.Background(pressBg), s.BorderColor(pressEdge), s.Scale(0.975))
		animAttr = ui.Animate(buttonPressTransition)
	}

	return s.Of(
		s.Background(restBg),
		s.BorderWidth(theme.BorderWidthBase),
		s.BorderColor(restEdge),
		s.TextColor(restInk),
		s.Hover(s.Background(hoverBg), s.BorderColor(hoverEdge)),
		pressAttr,
		animAttr,
		disabledState,
	)
}

// resolveActionFace computes the semantic background, ink, and border tokens
// for an action button state so StyleFace and hold-retract rendering share a
// single source of truth across variants, OLED Black, and High Contrast.
func resolveActionFace(tok theme.Tokens, o Style, unavailable, hovered, pressed bool) (bg, ink, edge s.Color) {
	a := tok.Action
	bg, ink, edge = a.Secondary, a.OnSecondary, tok.Border.Control
	hover, press := a.SecondaryHover, a.SecondaryPressed
	hoverEdge, pressEdge := a.SecondaryBorderHover, a.SecondaryBorderPressed
	switch o.Variant {
	case Primary:
		bg, ink, edge = a.Primary, a.OnPrimary, a.PrimaryBorder
		hover, press = a.PrimaryHover, a.PrimaryPressed
		hoverEdge, pressEdge = a.PrimaryBorderHover, a.PrimaryBorderPressed
	case Quiet:
		bg, ink, edge = s.Transparent, a.OnGhost, s.Transparent
		hover, press = a.GhostHover, a.GhostPressed
		hoverEdge, pressEdge = s.Transparent, s.Transparent
		if tok.Traits.StrongBorders {
			hoverEdge, pressEdge = a.GhostBorderHover, a.GhostBorderPressed
		}
	case Danger:
		bg, ink, edge = a.DangerSurface, a.DangerText, a.DangerBorder
		hover, press = a.DangerSurfaceHover, a.DangerSurfacePressed
		hoverEdge, pressEdge = edge, edge
	}
	selectedFace := o.Selected && !unavailable && o.Variant != Primary && o.Variant != Danger
	if selectedFace {
		bg, ink = tok.Selection.Surface, tok.Selection.Text
		hover, press = tok.Selection.SurfaceHover, tok.Selection.SurfacePressed
		if o.Variant == Neutral || tok.Traits.StrongBorders {
			edge, hoverEdge, pressEdge = tok.Selection.Border, tok.Selection.Border, tok.Selection.Border
		} else {
			edge, hoverEdge, pressEdge = s.Transparent, s.Transparent, s.Transparent
		}
	} else {
		if tok.Traits.FlatRestingSurfaces && o.Variant != Primary && o.Variant != Danger {
			hover, press = tok.Surface.Canvas, tok.Surface.Canvas
		}
		if o.IconOnly && o.Variant != Primary {
			bg, edge = s.Transparent, s.Transparent
		}
	}
	switch {
	case unavailable:
		bg, ink, edge = tok.Disabled.Surface, tok.Disabled.Text, tok.Disabled.Border
		if o.Variant == Quiet || o.IconOnly && o.Variant != Primary {
			bg, edge = s.Transparent, s.Transparent
		}
		if o.IconOnly {
			ink = tok.Disabled.Icon
		}
	case pressed:
		bg, edge = press, pressEdge
	case hovered:
		bg, edge = hover, hoverEdge
	}
	return bg, ink, edge
}

// ActionGroup aligns separate actions, wrapping them onto another row when
// needed. Each button remains an ordinary Tab stop; this is not a roving toolbar.
func ActionGroup() ui.Element {
	return ui.Row().Style(
		s.Wrap(true),
		s.Align(s.Center),
		s.Gap(theme.SpaceInline),
	)
}
