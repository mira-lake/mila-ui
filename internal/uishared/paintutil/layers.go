package paintutil

import s "github.com/egoist/mygo/style"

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
