package theme

import "github.com/mira-lake/mila-ui/internal/uikernel/designcore"

// AppearanceTraits describes how components express surfaces and boundaries.
type AppearanceTraits struct {
	// FlatRestingSurfaces keeps resting faces on the canvas color.
	FlatRestingSurfaces bool
	// StrokeElevation separates raised containers with a perimeter stroke.
	StrokeElevation bool
	// SuppressShadows clears shadows on floating surfaces.
	SuppressShadows bool
	// OpaqueFloating requires an opaque floating face in this appearance.
	OpaqueFloating bool
	// StrongBorders promotes quiet boundaries and outlines selected items.
	StrongBorders bool
	// FocusHalo adds an outer halo to the default keyboard focus treatment.
	FocusHalo bool
}

// TraitsFor returns the visual treatments for a mode and contrast preference.
func TraitsFor(mode AppearanceMode, highContrast bool) AppearanceTraits {
	return AppearanceTraits(designcore.TraitsFor(designcore.AppearanceMode(mode), highContrast))
}

// A caller can construct Tokens by hand or change Mode or HighContrast on a
// value copy. Keep those recipes live while sharing traits on resolved reads.
func (t *Tokens) appearanceTraits() AppearanceTraits {
	if t.Mode == t.traitsMode && t.HighContrast == t.traitsHighContrast {
		return t.Traits
	}
	if t.traitsMode == "" && t.Traits != (AppearanceTraits{}) {
		return t.Traits
	}
	return TraitsFor(t.Mode, t.HighContrast)
}
