package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func buildToggleControl(on *ui.Signal[bool], busy prop.Bool) (ui.Element, bool) {
	if on == nil {
		return buttonface.DisabledBase(ui.RoleToggleButton).Checked(false), true
	}
	var (
		effDis     ui.Reader[bool]
		checkClick func() bool
	)
	unavailable := readers.Pair[bool]{
		Read: func() bool {
			return prop.ReadBool(busy) || (effDis != nil && effDis.Get())
		},
		Sample: func() bool {
			return readers.PeekBool(busy) || (effDis != nil && effDis.Peek()) || (checkClick != nil && !checkClick())
		},
	}
	b := choiceinput.Toggle(on, unavailable)
	effDis = buttonface.ObserveDisabled(b)
	checkClick = bindClickFocusCheck(b)
	return b, false
}

// ToggleButton is a persistent on/off button using native toggle semantics.
// Pass a writable *ui.Signal[bool] to allow user toggling; a nil signal renders
// an unavailable non-focusable display. Observe OnChange; do not invert the
// signal again in OnClick.
func ToggleButton[S ui.StringValue](on *ui.Signal[bool], label S, o Options) ui.Element {
	return mountToggleButton(buttonface.Label(label), on, o)
}

func mountToggleButton(label buttonface.TextLabel, on *ui.Signal[bool], o Options) ui.Element {
	o.Style.Selected = nil
	b, nilOn := buildToggleControl(on, o.Style.Busy)

	cfg := buttonface.StyleOpts{
		ApplySize: true,
		TabStop:   prop.True,
	}
	if nilOn {
		cfg.SkipBusyControl = true
		cfg.SkipFocusRing = true
		cfg.OverrideFace = buttonface.DisabledFaceOverride(o.Style.IconOnly)
	} else {
		cfg.OverrideFace = func(tok *theme.Tokens, variant buttonface.Variant, _, busy, reduced bool) (s.Attr, bool) {
			if !on.Get() {
				return s.Attr{}, false
			}
			return toggleCheckedFaceAttr(tok, variant, o.Style.IconOnly, busy, reduced), true
		}
	}
	buttonface.StyleButton(b, faceStyle(o.Style), cfg)

	buttonface.BindTextLabel(b, label)
	buttonface.RenderContent(b, label, faceContentOptions(o), nil, nil)
	if o.Style.IconOnly {
		buttonface.BindTextTooltip(b, label)
	}
	return b
}

func toggleCheckedFaceAttr(tok *theme.Tokens, variant buttonface.Variant, iconOnly, busy, reduced bool) s.Attr {
	dis := buttonface.ResolveActionFace(tok, variant, iconOnly, false, true, false, false)
	disabledState := s.Disabled(
		s.Background(dis.Background),
		s.TextColor(dis.Ink),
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
			)
		}
		pressAttr := s.Pressed(s.Background(tok.Surface.Canvas), s.BorderColor(tok.Selection.Border))
		var animAttr s.Attr
		if !reduced {
			pressAttr = s.Pressed(s.Background(tok.Surface.Canvas), s.BorderColor(tok.Selection.Border), s.Scale(0.975))
			animAttr = ui.Animate(buttonface.PressTransition())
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
		)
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
		)
	}
	pressAttr := s.Pressed(s.Background(tok.Selection.SurfacePressed), s.BorderColor(tok.Selection.Border))
	var animAttr s.Attr
	if !reduced {
		pressAttr = s.Pressed(s.Background(tok.Selection.SurfacePressed), s.BorderColor(tok.Selection.Border), s.Scale(0.975))
		animAttr = ui.Animate(buttonface.PressTransition())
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
	)
}

// ButtonMode describes one complete presentation of an in-place mode switch.
type ButtonMode struct {
	// Label supplies the visible text and accessible name for this mode.
	Label prop.Text
	// Icon returns an optional decorative leading icon for this mode.
	Icon func() *ui.SVG
	// Variant selects the visual emphasis applied while this mode is active.
	Variant Variant
}

// ModeButton shows exactly one of two modes at the same position. Clicking or
// pressing Space switches the caller-owned second signal. Native toggle
// semantics expose the second mode as checked; the accessible name describes
// both current and next modes. Width accommodates both modes to keep
// neighboring controls still.
func ModeButton(second *ui.Signal[bool], modes [2]ButtonMode, style Style) ui.Element {
	c := ui.Current()
	first, alternate := modes[0], modes[1]

	style.IconOnly = false
	style.Selected = nil

	b, nilSecond := buildToggleControl(second, style.Busy)
	tokens := paintutil.ObserveTheme(b)
	readSecond := func() bool {
		return second != nil && second.Get()
	}
	hasIcon := first.Icon != nil || alternate.Icon != nil

	variantRead := func() buttonface.Variant {
		if readSecond() {
			return buttonface.Variant(alternate.Variant)
		}
		return buttonface.Variant(first.Variant)
	}

	o := Options{
		Style:    style,
		Progress: hasIcon,
	}
	if hasIcon {
		o.Icon = func() *ui.SVG {
			if readSecond() {
				if alternate.Icon != nil {
					return alternate.Icon()
				}
				return nil
			}
			if first.Icon != nil {
				return first.Icon()
			}
			return nil
		}
	}

	fs := faceStyle(style)
	cfg := buttonface.StyleOpts{
		Tokens:      tokens,
		VariantRead: variantRead,
		ApplySize:   true,
		TabStop:     prop.True,
	}
	if nilSecond {
		cfg.SkipBusyControl = true
		cfg.SkipFocusRing = true
		cfg.OverrideFace = buttonface.DisabledFaceOverride(false)
	}
	buttonface.StyleButton(b, fs, cfg)

	modeText := func(key string) string {
		cur, nxt := prop.ReadText(first.Label), prop.ReadText(alternate.Label)
		if readSecond() {
			cur, nxt = nxt, cur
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
		padding, gap := buttonface.SizeSpacing(style.Size, tok)
		fontSize := buttonface.FontSize(tok, fs)
		var width float32
		for _, mode := range modes {
			w := buttonface.MeasureLabelWidth(c, tok, prop.ReadText(mode.Label), fontSize)
			if hasIcon {
				w += style.Size.IconSize() + gap
			}
			width = max(width, w+2*padding+2)
		}
		return s.MinWidth(width)
	}))

	readCurrentLabel := func() string {
		if readSecond() {
			return prop.ReadText(alternate.Label)
		}
		return prop.ReadText(first.Label)
	}
	buttonface.RenderContent(b, buttonface.LiveLabel(readCurrentLabel), faceContentOptions(o), variantRead, nil)
	return b
}
