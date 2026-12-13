package paintutil

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Reuse immutable geometry for layers that don't take part in flow.
var (
	CanvasStyle   = s.Of(s.Position(s.Absolute), s.Insets(0))
	UnderlayStyle = s.Of(CanvasStyle, s.ZIndex(-1))
	OverlayStyle  = s.Of(CanvasStyle, s.ZIndex(1))
	ProbeStyle    = s.Of(CanvasStyle, s.MinWidth(1), s.MinHeight(1))
	AnchorStyle   = s.Of(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Size(1))

	// Both probes make WindowToLocal fail synchronously when disabled.
	// A watched probe also publishes the transition through its width.
	DisabledStyle      = s.Of(s.Position(s.Absolute), s.Size(1), s.Disabled(s.Skew(45, 45)))
	WatchDisabledStyle = s.Of(s.Position(s.Absolute), s.Size(0), s.Disabled(s.Width(1), s.Skew(45, 45)))
)

// InertOwner creates a passive, zero-interaction anchor box for owning
// overlays or modal surfaces without participating in focus or input.
func InertOwner() ui.Element {
	return ui.Box().
		Style(AnchorStyle).
		PassThrough(true).
		IgnoreInput(true).
		AccessHidden(true).
		DimDisabled(false)
}

// HoverLayer mounts a non-clickable, accessibility-hidden underlay child on
// host that reports hover and optional pointer motion without occupying host's
// own OnHover, OnPointerMove, or Draw slots. Pass a negative inset (for example
// -1) to extend the sensor across a 1-DIP border.
func HoverLayer(host ui.Element, inset float32, hover func(bool), move func(float32, float32)) ui.Element {
	if !host.Valid() {
		return ui.Element{}
	}
	layerStyle := UnderlayStyle
	if inset != 0 {
		layerStyle = s.Of(s.Position(s.Absolute), s.Insets(inset), s.ZIndex(-1))
	}
	var layer ui.Element
	host.Children(func() {
		layer = ui.Box().
			Style(layerStyle).
			AccessHidden(true).
			DimDisabled(false)
		if hover != nil {
			layer.OnHover(hover)
		}
		if move != nil {
			layer.OnPointerMove(move)
		}
	})
	return layer
}

// BindFocusRing configures MyGo's native keyboard focus ring on el from tokens
// and optional invalid state, updating reactively when tokens or invalid change.
func BindFocusRing(el ui.Element, tokens ui.Reader[*theme.Tokens], invalid prop.Bool) {
	if !el.Valid() || readers.IsNil(tokens) {
		return
	}
	lastTok := tokens.Peek()
	lastInv := readers.PeekBool(invalid)
	if lastTok != nil {
		lastTok.ConfigureFocusRing(el, lastInv)
	}
	var rev uint64
	readers.WatchUint64(func() uint64 {
		tok := tokens.Get()
		inv := prop.ReadBool(invalid)
		if tok != lastTok || inv != lastInv {
			lastTok, lastInv = tok, inv
			rev++
		}
		return rev
	}, func(_, _ uint64) {
		if el.Valid() && lastTok != nil {
			lastTok.ConfigureFocusRing(el, lastInv)
		}
	})
}
