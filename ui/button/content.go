package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options selects content for an ordinary action, independently of its face.
// Icon and EndIcon return decorative, caller-supplied, read-only SVG resources.
type Options struct {
	// Style configures the button's visual variant, size, selection, and busy face.
	Style Style
	// Icon returns an optional decorative leading SVG glyph.
	Icon func() *ui.SVG
	// EndIcon returns an optional decorative trailing SVG glyph.
	EndIcon func() *ui.SVG
	// Progress paints a traveling line on the outline while Busy, without changing content.
	// Reduced motion uses a static outline. It never starts work.
	Progress bool
	// IconAngle returns a target rotation in degrees, animated through native MyGo.
	// Non-finite angles keep the last valid target, initially zero.
	// Reduced motion applies the target immediately.
	IconAngle prop.Float32
	// Content replaces the default icon and label children inside the styled
	// button when non-nil while preserving Label(label), focus ring,
	// hover/press surface, OLED borders, and motion. Callers must still supply
	// a meaningful label for accessibility.
	Content func()
}

func faceContentOptions(o Options) buttonface.ContentOptions {
	return buttonface.ContentOptions{
		Style:     faceStyle(o.Style),
		Icon:      o.Icon,
		EndIcon:   o.EndIcon,
		Progress:  o.Progress,
		IconAngle: o.IconAngle,
		TrackIcon: trackIcon,
		Content:   o.Content,
	}
}

func trackIcon(slot ui.Element) prop.Bool {
	gate := overlay.TrackAvailability(slot, nil, nil)
	return func() bool { return gate.Get().CanAnimate() }
}

// Button builds a native action with shared appearance and explicit content.
// OnClick runs the caller's action; the library never changes Busy or claims
// completion. If a release handler can set Busy during activation, recheck
// Busy in OnClick before performing the action.
func Button[S ui.StringValue](label S, o Options) ui.Element {
	return buildButton(buttonface.Label(label), o, buttonface.StyleOpts{ApplySize: true, TabStop: prop.True}, nil)
}

func buildButton(label buttonface.TextLabel, o Options, cfg buttonface.StyleOpts, radiiFn func(*theme.Tokens) [4]float32) ui.Element {
	b := ui.ButtonBase()
	buttonface.StyleButton(b, faceStyle(o.Style), cfg)
	buttonface.BindTextLabel(b, label)
	buttonface.RenderContent(b, label, faceContentOptions(o), cfg.VariantRead, radiiFn)
	if o.Style.IconOnly {
		buttonface.BindTextTooltip(b, label)
	}
	return b
}

// IconButton builds a square action with a required meaningful label and tooltip.
// Busy keeps the glyph and paints progress around the outline.
func IconButton[S ui.StringValue](label S, icon *ui.SVG, style Style) ui.Element {
	style.IconOnly = true
	return Button(label, Options{Style: style, Icon: staticSVG(icon), Progress: true})
}

// LoadingButton paints progress on the outline without inserting content. It shares
// Button's native action semantics; the host owns Busy and the actual outcome.
func LoadingButton[S ui.StringValue](label S, o Options) ui.Element {
	o.Progress = true
	return Button(label, o)
}

// RenderContent adds label and decorative icons to b, plus outline progress
// when requested and busy. A disabled target shows a static outline. It sets no
// action or accessible label.
func RenderContent[S ui.StringValue](b ui.Element, label S, o Options) {
	buttonface.RenderContent(b, buttonface.Label(label), faceContentOptions(o), nil, nil)
}

func staticSVG(icon *ui.SVG) func() *ui.SVG {
	if icon == nil {
		return nil
	}
	return func() *ui.SVG { return icon }
}
