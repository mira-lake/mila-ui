// Package designcore resolves appearance traits and fits colors to contrast
// targets independently of the rendering backend.
package designcore

// AppearanceMode is the resolved polarity and surface treatment of a palette.
type AppearanceMode string

const (
	lightMode AppearanceMode = "light"
	darkMode  AppearanceMode = "dark"
	Black     AppearanceMode = "black"
)

// AppearanceTraits describes the surface, edge and focus treatments of a mode.
type AppearanceTraits struct {
	FlatRestingSurfaces bool
	StrokeElevation     bool
	SuppressShadows     bool
	OpaqueFloating      bool
	StrongBorders       bool
	FocusHalo           bool
}

// TraitsFor resolves a mode and contrast preference. An unset or unknown
// mode follows the light treatment.
func TraitsFor(mode AppearanceMode, highContrast bool) AppearanceTraits {
	flat := mode == Black
	return AppearanceTraits{
		FlatRestingSurfaces: flat,
		StrokeElevation:     flat,
		SuppressShadows:     flat,
		OpaqueFloating:      flat,
		StrongBorders:       flat || highContrast,
		FocusHalo:           highContrast && !flat,
	}
}
