package mila

import (
	"strings"
)

// Segments are derived from original boundaries; the first process key remains
// stable when a later page extends the same segment.
type messageSegment struct {
	start, end int
	key        string
	bodyAfter  bool
}

func messageSegments(r MessageRound) []messageSegment {
	var out []messageSegment
	start := -1
	flush := func(end int, body bool) {
		if start >= 0 {
			out = append(out, messageSegment{start, end, messageFlowKey(r.ID, r.Records[start].Key), body})
			start = -1
		}
	}
	for i, p := range r.Records {
		if p.Kind == MessageProcess {
			if start < 0 {
				start = i
			}
			continue
		}
		if p.Kind == MessageManagement || ((p.Kind == MessageAssistant || p.Kind == MessageUser) && strings.TrimSpace(p.Text) == "") {
			continue
		}
		flush(i, p.Kind == MessageAssistant && strings.TrimSpace(p.Text) != "")
	}
	flush(len(r.Records), false)
	lastBody := -1
	for i, p := range r.Records {
		if p.Kind == MessageAssistant && strings.TrimSpace(p.Text) != "" {
			lastBody = i
		}
	}
	for i := range out {
		out[i].bodyAfter = out[i].bodyAfter || out[i].end <= lastBody || (r.Terminal && !r.Live)
	}
	return out
}

func (s *MessageFlowState) updateGroups() {
	for _, g := range s.groups {
		g.Animate = false
	}
	for _, r := range s.Rounds {
		for _, seg := range messageSegments(r) {
			g := s.groups[seg.key]
			if g == nil {
				g = &messageGroupUI{}
				s.groups[seg.key] = g
			}
			active := 0
			for _, p := range r.Records[seg.start:seg.end] {
				if p.Kind == MessageProcess && !p.Phase.ended() {
					active++
				}
			}
			if r.Live && !r.Terminal && seg.end == len(r.Records) {
				g.Peak = max(g.Peak, active, 1)
			} else {
				g.Peak = 0
			}
		}
	}
}

func (s *MessageFlowState) grouped(p MessageRecord, seg messageSegment) bool {
	return p.Kind == MessageProcess && p.Phase.ended() && (s.Fold == ProcessOnFinish || (s.Fold == ProcessOnBody && seg.bodyAfter))
}
