package overlay

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// PointerMoved compares two window-space samples with a per-axis tolerance.
// Callers decide when layout permits recording a sample and who owns hover.
func PointerMoved(x, y, previousX, previousY float32, tolerance float64) bool {
	if tolerance == 0 {
		return x != previousX || y != previousY
	}
	return math.Abs(float64(x-previousX)) > tolerance || math.Abs(float64(y-previousY)) > tolerance
}

// TextKeyComposing reads IME state inside the originating editor's active OnTextKey callback.
// The official SDK uses the editor snapshot captured during the build.
func TextKeyComposing(k ui.TextKey, snapshot bool) bool {
	if live, ok := any(k).(interface{ Composing() bool }); ok {
		return live.Composing()
	}
	return snapshot
}

// Preedit holds the fallback snapshot for use inside the editor's active OnTextKey callback.
type Preedit bool

// Enter reports whether the key confirms the active composition.
func (p Preedit) Enter(k ui.TextKey) bool {
	return k.Key == ui.KeyEnter && TextKeyComposing(k, bool(p))
}

// Escape reports whether an unmodified Escape belongs to the active composition.
func (p Preedit) Escape(k ui.TextKey) bool {
	return k.Key == ui.KeyEscape && k.Mods == 0 && TextKeyComposing(k, bool(p))
}

// TakePreeditSubmit consumes the previous editor event's submit suppression.
func TakePreeditSubmit(pending *bool) bool {
	value := *pending
	*pending = false
	return value
}

// SearchRow aligns the editor and adjacent controls in a popup search header.
func SearchRow(c *ui.Context, height, gap float32) ui.Element {
	return ui.Row(c).Height(height).Gap(gap).AlignItems(ui.Center)
}
