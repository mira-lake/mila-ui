package mila

import "testing"

func TestTerminalSessionIdentityAndGate(t *testing.T) {
	ref := TerminalRef{Server: "s", Session: "same", Window: "w", CoreOrShell: "core", Source: "one", Version: "1"}
	s := TerminalSession{Ref: ref}
	sz := TerminalSize{Sequence: 1, Cols: 80, Rows: 24}
	f := TerminalFacts{Connected: true, ScreenSynced: true, InputKnown: true, Requested: sz, Confirmed: sz}
	q := s.BeginUpdate()
	old := q
	q = s.BeginUpdate()
	if s.Apply(old, f) {
		t.Fatal("old update")
	}
	for _, change := range []func(*TerminalRef){func(r *TerminalRef) { r.Source = "two" }, func(r *TerminalRef) { r.Window = "w2" }, func(r *TerminalRef) { r.CoreOrShell = "shell" }} {
		wrong := q
		change(&wrong.Ref)
		if s.Apply(wrong, f) {
			t.Fatal("wrong identity")
		}
	}
	if !s.Apply(q, f) || !s.InputReady() {
		t.Fatal("confirmed gate")
	}
	for _, change := range []func(*TerminalFacts){func(f *TerminalFacts) { f.Connected = false }, func(f *TerminalFacts) { f.ScreenSynced = false }, func(f *TerminalFacts) { f.InputKnown = false }, func(f *TerminalFacts) { f.Requested.Sequence++ }, func(f *TerminalFacts) { f.ProcessExited = true }} {
		v := f
		change(&v)
		s.Facts = v
		if s.InputReady() {
			t.Fatal("unsafe gate")
		}
	}
	s.Facts = f
	s.Hidden = true
	if s.InputReady() {
		t.Fatal("hidden input")
	}
	s.Hidden = false
	q = s.BeginUpdate()
	s.Close()
	if s.Apply(q, f) || s.InputReady() {
		t.Fatal("closed revived")
	}
}
