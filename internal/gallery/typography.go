package gallery

// ConfigureTypeface applies a host-loaded interface family across appearances.
// Call before showing the window. Empty restores the platform family; code and
// terminal fonts retain their own monospace policies.
func (s *State) ConfigureTypeface(family string) {
	s.fontFamily = family
	if s.Appearance != nil && s.Appearance.Theme != nil {
		s.Appearance.Theme.Font = family
	}
}
