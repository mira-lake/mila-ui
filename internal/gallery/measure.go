package gallery

// These are trial measures for the component showroom, not fixed widget widths.
// Leave spare desktop space outside the example instead of stretching its fields.
// Settings examples include the existing SettingsPage's two 20 DIP insets, so
// their actual form content stops at 800 DIP.
const (
	exampleMeasure         float32 = 960
	settingsExampleMeasure float32 = 840
)

// MeasureKind records the responsibility of the example's viewport.
type MeasureKind uint8

const (
	MeasureReading MeasureKind = iota
	MeasureForm
	MeasureWide
)

func componentViewportWidth(code string, available, padding float32) float32 {
	available = max(0, available)
	switch catalogEntry(code).Measure {
	case MeasureForm:
		return min(available, settingsExampleMeasure+2*padding)
	case MeasureWide:
		return available
	default:
		return min(available, exampleMeasure+2*padding)
	}
}
