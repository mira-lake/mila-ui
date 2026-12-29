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

func TestUpdateTypefaceLeavesPriorThemeAndUnrelatedUIFontUntouched(t *testing.T) {
	const lazyHost = "Mila UI Geist, Mila UI Noto Sans SC, system-ui"
	const fullHost = "Mila UI Geist, Mila UI Noto Sans SC, system-ui, sans-serif"

	s := New()
	defer s.Close()
	s.ConfigureTypeface(lazyHost)
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
	priorTheme := s.Appearance.Theme

	if !s.UpdateTypeface(fullHost) {
		t.Fatal("expected UpdateTypeface to apply changed host stack")
	}
	if priorTheme.Font != lazyHost {
		t.Fatalf("UpdateTypeface mutated prior theme in place: %q", priorTheme.Font)
	}
	if s.Appearance.Theme == priorTheme || s.Appearance.Theme.Font != fullHost {
		t.Fatalf("new theme font = %q (same=%v), want %q", s.Appearance.Theme.Font, s.Appearance.Theme == priorTheme, fullHost)
	}
	if s.UpdateTypeface(fullHost) {
		t.Fatal("duplicate UpdateTypeface must return false")
	}

	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{
		Mode:       theme.AppearanceLight,
		Typography: theme.TypographyOptions{UIFont: "Custom Sans, sans-serif"},
	}))
	if s.UpdateTypeface("Other Host, Other CJK, system-ui") {
		t.Fatal("unrelated custom UIFont must not be overwritten")
	}
	if got := s.Appearance.Options.Typography.UIFont; got != "Custom Sans, sans-serif" {
		t.Fatalf("unrelated custom UIFont changed to %q", got)
	}
}
