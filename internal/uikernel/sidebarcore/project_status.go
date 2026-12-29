package sidebarcore

// ProjectStatus keeps the folder's unread flag independent of the leading status.
type ProjectStatus struct {
	Tone   SessionTone
	Unread bool
}

// Add folds a session into the collapsed project. Normalize before ranking
// because interruption still indicates execution and workers can outlive it.
func (p *ProjectStatus) Add(s SessionMeta) {
	if s.Exiting {
		return
	}
	unread := s.Tone.HasUnread(s.Unread)
	p.Unread = p.Unread || unread
	var tone SessionTone
	switch {
	case s.Tone == ToneError || s.Tone == ToneWaiting:
		tone = ToneWaiting
	case s.Tone == ToneRunning || s.Tone == ToneInterrupting || s.Tone == ToneAgents || s.ActiveWorkers > 0:
		tone = ToneRunning
	case unread:
		tone = ToneUnread
	default:
		return
	}
	if p.Tone == "" || tone.Rank(false) < p.Tone.Rank(false) {
		p.Tone = tone
	}
}
