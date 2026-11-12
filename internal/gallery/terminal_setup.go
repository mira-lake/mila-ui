package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

// ConfigureTerminals binds both fixtures to this original window. A nil factory
// remains a truthful missing-resource display and performs no runtime lookup.
func (s *State) ConfigureTerminals(factory TerminalFactory, update func(func())) {
	if s.Terminal != nil {
		s.Terminal.Close()
	}
	s.Terminal = NewTerminalSessionDemo(factory, update)
	s.Terminal.SetAppearance(s.Appearance.Theme)
	s.CommandOutput.Update = update
}

// AdoptAppearance is the window's explicit adoption path for native consumers.
func (s *State) AdoptAppearance(a *mila.Appearance) {
	if a == nil {
		return
	}
	s.Appearance = a
	s.Dark = a.Theme.Dark
	// The live appearance example reflects shell and preference-host adoption.
	mode := mila.AppearanceLight
	if a.Theme.Dark {
		mode = mila.AppearanceDark
	}
	if a.Theme.Background == ui.Hex("#000000") {
		mode = mila.AppearanceBlack
	}
	s.RadioCards.Forms[6].Mode = mode
	if s.Terminal != nil {
		s.Terminal.SetAppearance(a.Theme)
	}
}

func (s *State) bindTerminalAppearance() {
	previous := s.SettingsAppearance.Host.Adopt
	s.SettingsAppearance.Host.Adopt = func(change mila.PreferenceChange) {
		if previous != nil {
			previous(change)
		}
		if s.SettingsAppearance.Adopted && s.SettingsAppearance.Style != nil {
			s.AdoptAppearance(s.SettingsAppearance.Style)
		}
	}
}
