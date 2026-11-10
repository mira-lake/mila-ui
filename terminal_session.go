package mila

// TerminalRef binds a VT to one core or unique shell and window incarnation.
// Source/Version change on reconnect; never rebind an existing terminal.
type TerminalRef struct{ Server, Session, Window, CoreOrShell, Source, Version string }
type TerminalRequest struct {
	Ref      TerminalRef
	Sequence uint64
}
type TerminalSize struct {
	Sequence                          uint64
	Cols, Rows, CellWidth, CellHeight int
}

// TerminalFacts are authoritative host observations, not inferred from Conn EOF.
// InputKnown means there are no unresolved original input sends. ScreenSynced
// requires an uninterrupted ordered stream or a completed source resync.
type TerminalFacts struct {
	Cwd, Connection, Screen, Error      string
	Connected, ScreenSynced, InputKnown bool
	Requested, Confirmed                TerminalSize
	ProcessExited                       bool
	ExitKnown                           bool
	ExitCode                            int
}

// TerminalSession is UI-thread state. Host must gate its transport separately:
// disabling a View cannot retract the official terminal's asynchronous queue.
type TerminalSession struct {
	Ref             TerminalRef
	Facts           TerminalFacts
	Hidden          bool
	sequence        uint64
	pending, closed bool
}

func (s *TerminalSession) BeginUpdate() TerminalRequest {
	if s.closed {
		return TerminalRequest{}
	}
	s.sequence++
	s.pending = true
	return TerminalRequest{s.Ref, s.sequence}
}
func (s *TerminalSession) Apply(q TerminalRequest, f TerminalFacts) bool {
	if s.closed || !s.pending || q.Ref != s.Ref || q.Sequence != s.sequence {
		return false
	}
	s.pending = false
	s.Facts = f
	return true
}
func (s *TerminalSession) InputReady() bool {
	f := s.Facts
	return !s.closed && !s.Hidden && f.Connected && f.ScreenSynced && f.InputKnown && !f.ProcessExited && f.Requested.Sequence != 0 && f.Requested.Cols > 0 && f.Requested.Rows > 0 && f.Requested == f.Confirmed
}
func (s *TerminalSession) Close() { s.closed = true; s.pending = false; s.sequence++ }
