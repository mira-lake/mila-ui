package gallery

import (
	"testing"

	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTypefaceSurvivesAppearanceAdoption(t *testing.T) {
	s := New()
	defer s.Close()
	const family = "Example Latin, Example CJK, system-ui"
	s.ConfigureTypeface(family)
	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceLight, theme.AppearanceBlack} {
		a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: true})
		s.AdoptAppearance(a)
		if s.Appearance.Theme.Font != family {
			t.Fatalf("%s lost host font: %q", mode, s.Appearance.Theme.Font)
		}
	}
	s.ConfigureTypeface("")
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
	if s.Appearance.Theme.Font != "" {
		t.Fatal("system font reset retained candidate")
	}
	other := New()
	defer other.Close()
	if other.Appearance.Theme.Font != "" {
		t.Fatal("candidate font leaked into another gallery")
	}
}
