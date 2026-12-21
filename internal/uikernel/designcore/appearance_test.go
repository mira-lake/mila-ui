package designcore

import "testing"

func TestAppearanceTraits(t *testing.T) {
	flat := AppearanceTraits{
		FlatRestingSurfaces: true, StrokeElevation: true, SuppressShadows: true,
		OpaqueFloating: true, StrongBorders: true,
	}
	enhanced := AppearanceTraits{StrongBorders: true, FocusHalo: true}
	for _, tc := range []struct {
		mode     AppearanceMode
		standard AppearanceTraits
		enhanced AppearanceTraits
	}{
		{AppearanceMode("light"), AppearanceTraits{}, enhanced},
		{AppearanceMode("dark"), AppearanceTraits{}, enhanced},
		{Black, flat, flat},
		{"", AppearanceTraits{}, enhanced},
		{"unknown", AppearanceTraits{}, enhanced},
	} {
		for i, want := range [...]AppearanceTraits{tc.standard, tc.enhanced} {
			var got AppearanceTraits
			if allocs := testing.AllocsPerRun(100, func() { got = TraitsFor(tc.mode, i != 0) }); allocs != 0 || got != want {
				t.Errorf("mode %q, high contrast %t: got %+v, %g allocs, want %+v, 0 allocs", tc.mode, i != 0, got, allocs, want)
			}
		}
	}
}
