package gallery

// ConfigureHost binds asynchronous UI callbacks to the owning window once.
func (s *State) ConfigureHost(update func(func())) {
	if s.closed || s.update != nil {
		return
	}
	s.update = update
}

// publish checks closure on the owning UI thread after the queued boundary.
func (s *State) publish(fn func()) {
	if s.update != nil {
		s.update(func() {
			if !s.closed {
				fn()
			}
		})
	}
}

// Close permanently disposes this gallery's constructed consumers.
func (s *State) Close() {
	if s.closed {
		return
	}
	s.closed = true
	s.Switches.close()
	s.TreeTables.close()
	s.Browser.Images = nil
	s.Browser.History = nil
	s.Browser.navNodes = nil
}
