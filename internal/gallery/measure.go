package gallery

// These are trial measures for the component showroom, not fixed widget widths.
// Leave spare desktop space outside the example instead of stretching its fields.
// Settings examples include the existing SettingsPage's two 20 DIP insets, so
// their actual form content stops at 800 DIP.
const (
	exampleMeasure         float32 = 960
	settingsExampleMeasure float32 = 840
)

func componentViewportWidth(page int, available, padding float32) float32 {
	available = max(0, available)
	switch {
	case page >= 65 && page <= 70, page >= 74 && page <= 82:
		return min(available, settingsExampleMeasure+2*padding)
	case page == 12, page == 14, page == 24, page == 25,
		page == 44, page == 45, page == 48, page == 51, page == 52,
		page == 57, page >= 62 && page <= 64, page >= 71 && page <= 73,
		page == 83, page == 84:
		// Split/editor surfaces, dense tables, reports and terminals need room
		// to inspect data or compare panes rather than a prose/form measure.
		return available
	default:
		return min(available, exampleMeasure+2*padding)
	}
}
