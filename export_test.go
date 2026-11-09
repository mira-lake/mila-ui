package mila

import "testing"

func TestExportSnapshotsAndEndEvidence(t *testing.T) {
	p := ExportParameters{Scope: [6]bool{true}, Filename: "records.ndjson"}
	var s ExportState
	s.Sync("a", "window1", p)
	sent, ok := s.Begin()
	if !ok {
		t.Fatal("valid draft rejected")
	}
	r := ExportResult{Status: "complete without evidence", Deliverable: true}
	if !s.Accept(sent, r) || s.CanDownload() {
		t.Fatal("missing end enabled download")
	}
	r.CompleteEnd = true
	s.Accept(sent, r)
	if !s.CanDownload() {
		t.Fatal("verified complete result unavailable")
	}
	for _, edit := range []func(*ExportParameters){func(p *ExportParameters) { p.Filename += "x" }, func(p *ExportParameters) { p.Directory = "opaque\\server" }, func(p *ExportParameters) { p.Scope[5] = true }, func(p *ExportParameters) { p.Attachments = 2 }, func(p *ExportParameters) { p.Destination = 1; p.Directory = "server" }} {
		q := p
		edit(&q)
		s.Sync("a", "window1", q)
		s.Sync("a", "window1", p)
		if s.CanDownload() || s.Accept(sent, r) {
			t.Fatal("returned parameters revived old evidence")
		}
		sent, _ = s.Begin()
		s.Accept(sent, r)
	}
	for _, identity := range [][2]string{{"b", "window1"}, {"a", "window2"}} {
		s.Sync(identity[0], identity[1], p)
		if s.Accept(sent, r) {
			t.Fatal("wrong identity accepted")
		}
	}
	if sent.Parameters != p {
		t.Fatal("snapshot mutated")
	}
}
