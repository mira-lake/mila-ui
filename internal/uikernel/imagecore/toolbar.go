package imagecore

import "strconv"

const (
	narrowToolbarWidth       = float32(420)
	toolbarRecoverHysteresis = float32(24)
	panStepNormal            = float32(48)
	panStepFast              = float32(144)
)

// ToolbarMetrics holds responsive padding, spacing, and width budget for the
// floating viewer toolbar.
type ToolbarMetrics struct {
	PadX          float32
	PadY          float32
	BarPadX       float32
	BarGap        float32
	PercentMinW   float32
	DividerMargin float32
	MaxBarW       float32
}

// ComputeToolbarMetrics resolves responsive toolbar padding, spacing, and width
// limits for the given window width in DIPs.
func ComputeToolbarMetrics(windowW float32) ToolbarMetrics {
	w := finitePositiveOr(windowW, 1)
	padX, padY := chromePadding(w)
	m := ToolbarMetrics{
		PadX:          padX,
		PadY:          padY,
		BarPadX:       6,
		BarGap:        2,
		PercentMinW:   46,
		DividerMargin: 3,
		MaxBarW:       max(float32(120), w-2*padX),
	}
	if w <= narrowToolbarWidth {
		m.BarPadX = 4
		m.BarGap = 1
		m.PercentMinW = 40
		m.DividerMargin = 1
	}
	return m
}

// ToolbarOverflow tracks single-row overflow stacking with width hysteresis so
// caller actions stack onto a second row on overflow and recover when widened.
type ToolbarOverflow struct {
	stacked    bool
	stackedAtW float32
}

// ResolveStacked updates stacking recovery hysteresis for windowW and reports
// whether caller actions should render on a stacked second row.
func (o *ToolbarOverflow) ResolveStacked(windowW float32, hasActions bool) bool {
	w := finitePositiveOr(windowW, 1)
	if !hasActions || w > o.stackedAtW+toolbarRecoverHysteresis {
		o.stacked = false
	}
	return hasActions && (w <= narrowToolbarWidth || o.stacked)
}

// RecordOverflow checks committed single-row toolbar geometry for LTR or RTL
// overflow and transitions into stacked mode if needed. It reports whether the
// stacking state changed so the caller can request a redraw.
func (o *ToolbarOverflow) RecordOverflow(windowW float32, barRect, closeRect, actionsRect Rect, maxBarW float32, rtl bool) bool {
	if !toolbarOverflows(barRect, closeRect, actionsRect, maxBarW, rtl) {
		return false
	}
	if o.stacked {
		return false
	}
	o.stacked = true
	o.stackedAtW = finitePositiveOr(windowW, 1)
	return true
}

func toolbarOverflows(barRect, closeRect, actionsRect Rect, maxBarW float32, rtl bool) bool {
	if !isFinite(barRect.X) || !isFinite(barRect.W) ||
		!isFinite(closeRect.X) || !isFinite(closeRect.W) ||
		!isFinite(actionsRect.X) || !isFinite(actionsRect.W) ||
		!finitePositive(maxBarW) {
		return false
	}
	if rtl {
		return closeRect.X < barRect.X-0.5 ||
			actionsRect.X < closeRect.X+closeRect.W+1 ||
			barRect.W > maxBarW+0.5
	}
	return closeRect.X+closeRect.W > barRect.X+barRect.W+0.5 ||
		actionsRect.X+actionsRect.W > closeRect.X-1 ||
		barRect.W > maxBarW+0.5
}

// ToolbarAvailability reports the live enabled and selected states for the
// viewer toolbar's zoom and fit controls.
type ToolbarAvailability struct {
	CanZoomOut     bool
	CanZoomIn      bool
	FitSelected    bool
	ActualSelected bool
}

// ToolbarAvailability resolves toolbar zoom and mode button availability for
// the current viewport state and resolved scale.
func (s *State) ToolbarAvailability(hasImage bool, scale float32) ToolbarAvailability {
	if !hasImage || !finitePositive(scale) {
		return ToolbarAvailability{}
	}
	zoomOutScale := clampZoom(scale/zoomStepFactor, scale)
	zoomInScale := clampZoom(scale*zoomStepFactor, scale)
	atFit := s.mode == zoomFit && abs32(s.panX) < 0.5 && abs32(s.panY) < 0.5
	// Fit can also display 100%. Choosing 1:1 keeps that scale when the window resizes.
	atActual := s.mode == zoomCustom && scale == 1
	return ToolbarAvailability{
		CanZoomOut:     zoomOutScale < scale,
		CanZoomIn:      zoomInScale > scale,
		FitSelected:    atFit,
		ActualSelected: atActual,
	}
}

// ScalePercent formats a resolved DIP scale factor as a rounded integer
// percentage string (or "<1%" below 1%, or "—" when no valid image scale is
// active). It caches the last formatted string on s so steady-state toolbar
// builds at arbitrary scales perform zero heap allocations; the cache is
// cleared on Open and Close.
func (s *State) ScalePercent(hasImage bool, scale float32) string {
	if !hasImage || !finitePositive(scale) {
		return "—"
	}
	if scale == 1 {
		return "100%"
	}
	if scale < 0.01 {
		return "<1%"
	}
	if s.cachedPctValid && s.cachedPctScale == scale {
		return s.cachedPctText
	}
	var buf [32]byte
	pct32 := scale * 100
	var out []byte
	if isFinite(pct32) {
		out = strconv.AppendFloat(buf[:0], float64(pct32), 'f', 0, 32)
	} else {
		pct64 := float64(scale) * 100
		if !isFinite64(pct64) {
			return "—"
		}
		out = strconv.AppendFloat(buf[:0], pct64, 'f', 0, 64)
	}
	out = append(out, '%')
	formatted := string(out)
	s.cachedPctScale = scale
	s.cachedPctText = formatted
	s.cachedPctValid = true
	return formatted
}

// Command identifies a semantic viewer zoom or fit command.
type Command uint8

const (
	// CommandNone represents an unrecognized or suppressed command.
	CommandNone Command = iota
	// CommandZoomIn steps magnification up.
	CommandZoomIn
	// CommandZoomOut steps magnification down.
	CommandZoomOut
	// CommandFit restores the fitted stage view.
	CommandFit
	// CommandActualSize sets zoom to 1:1.
	CommandActualSize
)

// ApplyCommand executes cmd on the open viewer state and reports whether a
// recognized command ran.
func (s *State) ApplyCommand(cmd Command) bool {
	if !s.open {
		return false
	}
	switch cmd {
	case CommandZoomIn:
		s.ZoomIn()
	case CommandZoomOut:
		s.ZoomOut()
	case CommandFit:
		s.Fit()
	case CommandActualSize:
		s.ActualSize()
	default:
		return false
	}
	return true
}

// NumpadKey identifies a physical keypad code handled by the image viewer.
type NumpadKey uint8

const (
	// NumpadNone represents any key outside the viewer's keypad commands.
	NumpadNone NumpadKey = iota
	// NumpadAdd maps to zoom-in.
	NumpadAdd
	// NumpadSubtract maps to zoom-out.
	NumpadSubtract
	// Numpad0 maps to fit-to-stage.
	Numpad0
	// Numpad1 maps to 1:1 actual size.
	Numpad1
)

// ResolveNumpadCommand maps an unmodified physical keypad press to a viewer
// Command while deduplicating platforms that also deliver the logical shortcut.
func ResolveNumpadCommand(key NumpadKey, hasMods, duplicatesLogicalKey bool) Command {
	if hasMods || duplicatesLogicalKey {
		return CommandNone
	}
	switch key {
	case NumpadAdd:
		return CommandZoomIn
	case NumpadSubtract:
		return CommandZoomOut
	case Numpad0:
		return CommandFit
	case Numpad1:
		return CommandActualSize
	default:
		return CommandNone
	}
}

// PanDirection identifies an arrow-key pan direction.
type PanDirection uint8

const (
	// PanLeft shifts the image right so the viewport reveals content to the left.
	PanLeft PanDirection = iota
	// PanRight shifts the image left so the viewport reveals content to the right.
	PanRight
	// PanUp shifts the image down so the viewport reveals content above.
	PanUp
	// PanDown shifts the image up so the viewport reveals content below.
	PanDown
)

// PanStepDelta returns the stage pan delta (dx, dy) in DIPs for one keyboard
// arrow step, using an accelerated stride when fast (Shift) is held.
func PanStepDelta(dir PanDirection, fast bool) (dx, dy float32) {
	step := panStepNormal
	if fast {
		step = panStepFast
	}
	switch dir {
	case PanLeft:
		return step, 0
	case PanRight:
		return -step, 0
	case PanUp:
		return 0, step
	case PanDown:
		return 0, -step
	default:
		return 0, 0
	}
}
