package gallery

// ConfigureTypeface applies a host-loaded interface family across appearances
// that have no explicit interface font.
// Call before showing the window. Empty restores the platform family.
// Code and terminal fonts retain their own monospace policies.
func (s *State) ConfigureTypeface(family string) {
	s.fontFamily = family
	if s.Appearance != nil && s.Appearance.Theme != nil && s.Appearance.Options.Typography.UIFont == "" {
		s.Appearance.Theme.Font = family
	}
}
