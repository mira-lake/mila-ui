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
	custom := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{UIFont: "Example Sans"}})
	explicit := custom.Theme.Font
	s.AdoptAppearance(custom)
	s.ConfigureTypeface("Alternate Sans")
	if explicit == "" || s.Appearance.Theme.Font != explicit {
		t.Fatalf("host replaced explicit interface font %q with %q", explicit, s.Appearance.Theme.Font)
	}
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
	if s.Appearance.Theme.Font != "Alternate Sans" {
		t.Fatalf("host font did not resume after explicit appearance: %q", s.Appearance.Theme.Font)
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
