package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func buildToggleControl(on ui.Reader[bool], style Style) (ui.Element, func() bool, *paintutil.HostProbe) {
	sr := resolveStyleReaders(style)
	nilOn := isNilReader(on)
	readOn := readers.False
	if !nilOn {
		readOn = on.Get
	}

	if sr.busyStatic {
		b := motionButtonBase(ui.RoleToggleButton, true)
		if nilOn {
			b.Checked(false)
		} else {
			b.Checked(on.Get)
		}
		probe := observeButton(b, false, sr.disabled, nil)
		return b, readOn, probe
	}

	var probe *paintutil.HostProbe
	releaseBlocked := readers.False
	unavailable := readers.Pair[bool]{
		Read: func() bool {
			return sr.disabled() || sr.busy() || probe.Get()
		},
		Sample: func() bool {
			return ui.Untrack(sr.disabled) || ui.Untrack(sr.busy) || probe.Peek() || releaseBlocked()
		},
	}
	b := choiceinput.Toggle(on, unavailable)
	probe = observeButton(b, false, sr.disabled, nil)
	releaseBlocked = mount.GuardSelfRelease(b, probe)
	return b, readOn, probe
}

// ToggleButton is a persistent on/off button using native toggle semantics.
// Pass a writable *ui.Signal[bool] to allow user toggling, or a read-only
// ui.Reader[bool] (or nil) for a read-only display. Observe OnChange; do not
// invert the signal again in OnClick.
func ToggleButton[S ui.StringValue](on ui.Reader[bool], label S, o Options) ui.Element {
	return mountToggleButton(buttonLabel(label), on, o)
}

func mountToggleButton(label textLabel, on ui.Reader[bool], o Options) ui.Element {
	o.Style.Selected = false
	o.Style.SelectedFunc = nil
	readLabel, labelDyn, initLabel := label.read, label.live, label.initial
	b, readOn, probe := buildToggleControl(on, o.Style)

	styleButtonInternal(b, o.Style, styleInternalOpts{
		probe:            probe,
		applySize:        true,
		skipReleaseGuard: true,
		overrideFace: func(tok *theme.Tokens, variant Variant, _, busy, reduced bool) (s.Attr, bool) {
			if !readOn() {
				return s.Attr{}, false
			}
			eff := o.Style
			eff.Variant = variant
			disBg, disInk, _ := resolveActionFace(*tok, eff, true, false, false)
			disabledState := s.Disabled(
				s.Background(disBg),
				s.TextColor(disInk),
				s.BorderColor(tok.Disabled.Text),
				s.FontWeight(s.Medium),
				s.Scale(1),
			)
			if tok.Traits.StrokeElevation {
				if busy {
					return s.Of(
						s.Background(tok.Surface.Canvas),
						s.TextColor(tok.Text.Primary),
						s.FontWeight(s.Semibold),
						s.BorderWidth(theme.BorderWidthBase),
						s.BorderColor(tok.Text.Primary),
						s.Hover(s.Background(tok.Surface.Canvas), s.BorderColor(tok.Text.Primary)),
						s.Pressed(s.Background(tok.Surface.Canvas), s.BorderColor(tok.Text.Primary), s.Scale(1)),
						disabledState,
					), true
				}
				pressAttr := s.Pressed(s.Background(tok.Surface.Canvas), s.BorderColor(tok.Selection.Border))
				var animAttr s.Attr
				if !reduced {
					pressAttr = s.Pressed(s.Background(tok.Surface.Canvas), s.BorderColor(tok.Selection.Border), s.Scale(0.975))
					animAttr = ui.Animate(buttonPressTransition)
				}
				return s.Of(
					s.Background(tok.Surface.Canvas),
					s.TextColor(tok.Text.Primary),
					s.FontWeight(s.Semibold),
					s.BorderWidth(theme.BorderWidthBase),
					s.BorderColor(tok.Text.Primary),
					s.Hover(s.Background(tok.Surface.Canvas), s.BorderColor(tok.Text.Primary)),
					pressAttr,
					animAttr,
					disabledState,
				), true
			}
			if busy {
				return s.Of(
					s.Background(tok.Selection.Surface),
					s.TextColor(tok.Selection.Text),
					s.BorderWidth(theme.BorderWidthBase),
					s.BorderColor(tok.Selection.Border),
					s.Hover(s.Background(tok.Selection.Surface), s.BorderColor(tok.Selection.Border)),
					s.Pressed(s.Background(tok.Selection.Surface), s.BorderColor(tok.Selection.Border), s.Scale(1)),
					disabledState,
				), true
			}
			pressAttr := s.Pressed(s.Background(tok.Selection.SurfacePressed), s.BorderColor(tok.Selection.Border))
			var animAttr s.Attr
			if !reduced {
				pressAttr = s.Pressed(s.Background(tok.Selection.SurfacePressed), s.BorderColor(tok.Selection.Border), s.Scale(0.975))
				animAttr = ui.Animate(buttonPressTransition)
			}
			return s.Of(
				s.Background(tok.Selection.Surface),
				s.TextColor(tok.Selection.Text),
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(tok.Selection.Border),
				s.Hover(s.Background(tok.Selection.SurfaceHover), s.BorderColor(tok.Selection.Border)),
				pressAttr,
				animAttr,
				disabledState,
			), true
		},
	})

	bindTextLabel(b, readLabel, labelDyn, initLabel)
	renderContentInternal(b, readLabel, labelDyn, initLabel, o, nil)
	if o.Style.IconOnly {
		bindTextTooltip(b, readLabel, labelDyn, initLabel)
	}
	return b
}

// ButtonMode describes one complete presentation of an in-place mode switch.
type ButtonMode struct {
	Label   string
	Icon    *ui.SVG
	Variant Variant
}

// ModeButton shows exactly one of two modes at the same position. Clicking or
// pressing Space switches the caller-owned second signal. Native toggle
// semantics expose the second mode as checked; the accessible name describes
// both current and next modes. Width accommodates both modes to keep
// neighboring controls still.
func ModeButton(second ui.Reader[bool], first, alternate ButtonMode, style Style) ui.Element {
	c := ui.Current()

	style.IconOnly = false
	style.Selected = false
	style.SelectedFunc = nil

	b, readSecond, probe := buildToggleControl(second, style)
	tokens := probe.Tokens()
	hasIcon := first.Icon != nil || alternate.Icon != nil

	style.VariantFunc = func() Variant {
		if readSecond() {
			return alternate.Variant
		}
		return first.Variant
	}

	o := Options{
		Style:    style,
		Progress: hasIcon,
	}
	if hasIcon {
		o.IconFunc = func() *ui.SVG {
			if readSecond() {
				return alternate.Icon
			}
			return first.Icon
		}
	}

	styleButtonInternal(b, style, styleInternalOpts{
		probe:            probe,
		applySize:        true,
		skipReleaseGuard: true,
	})

	modeText := func(key string) string {
		cur, nxt := first.Label, alternate.Label
		if readSecond() {
			cur, nxt = alternate.Label, first.Label
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), key, map[string]any{
			"current": cur,
			"next":    nxt,
		})
	}
	b.Label(func() string { return modeText("modeSwitch") }).
		Tooltip(func() string { return modeText("modeHint") })

	b.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		padding, gap := sizeSpacing(style.Size, tok)
		fontSize := buttonFontSize(*tok, style)
		var width float32
		for _, mode := range [2]ButtonMode{first, alternate} {
			w := measureButtonLabelWidth(c, tok, mode.Label, fontSize)
			if hasIcon {
				w += style.Size.IconSize() + gap
			}
			width = max(width, w+2*padding+2)
		}
		return s.MinWidth(width)
	}))

	readCurrentLabel := func() string {
		if readSecond() {
			return alternate.Label
		}
		return first.Label
	}
	renderContentInternal(b, readCurrentLabel, true, ui.Untrack(readCurrentLabel), o, nil)
	return b
}
