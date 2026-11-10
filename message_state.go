package mila

import (
	"fmt"
	"github.com/egoist/mygo/ui"
)

func (p ProcessPhase) ended() bool { return p >= ProcessSucceeded && p <= ProcessCancelled }

func NewMessageFlow(ref MessageFlowRef) *MessageFlowState {
	return &MessageFlowState{Ref: ref, Mode: MessageThinking, records: map[string]*messageRecordUI{}, groups: map[string]*messageGroupUI{}}
}

func messageFlowKey(round, key string) string { return fmt.Sprintf("%d:%s%s", len(round), round, key) }

// Sync rejects other source/window lineages and preserves manual disclosure.
// The host merges partial ranges before passing an ordered replacement snapshot.
func (s *MessageFlowState) Sync(ref MessageFlowRef, rounds []MessageRound) bool {
	if ref != s.Ref {
		return false
	}
	roundIDs := map[string]bool{}
	for _, r := range rounds {
		if r.ID == "" || roundIDs[r.ID] {
			return false
		}
		roundIDs[r.ID] = true
		keys := map[string]bool{}
		for _, p := range r.Records {
			if p.Key == "" || keys[p.Key] {
				return false
			}
			keys[p.Key] = true
			if p.Activity != nil && (p.Activity.Ref.Session != ref.Session || p.Activity.Ref.Turn != r.ID || p.Activity.Ref.Window != ref.Window) {
				return false
			}
		}
	}
	for _, r := range rounds {
		for _, p := range r.Records {
			key := messageFlowKey(r.ID, p.Key)
			if s.records[key] == nil {
				reader := &messageRecordUI{markdown: ReadingMarkdown()}
				reader.markdown.ShareSelection = true
				s.records[key] = reader
				s.defaultOpen(p)
			}
		}
	}
	s.Rounds = rounds
	s.updateGroups()
	s.cancelHiddenReads()
	return true
}

func (s *MessageFlowState) defaultOpen(p MessageRecord) {
	if p.Activity == nil {
		return
	}
	open := s.Mode == MessageVerbose || (s.Mode == MessageThinking && p.ActivityOptions.PublicSummary)
	p.Activity.Open = open
	if !open && p.Activity.Loading {
		p.Activity.Close()
	}
}

// SetMode explicitly reapplies defaults. Later Sync/terminal events do not.
func (s *MessageFlowState) SetMode(mode MessageMode) {
	if s.Mode == mode {
		return
	}
	s.Mode = mode
	for _, r := range s.Rounds {
		for _, p := range r.Records {
			s.defaultOpen(p)
		}
	}
}

func (s *MessageFlowState) SetFold(fold ProcessFold) {
	s.Fold = fold
	s.updateGroups()
	s.cancelHiddenReads()
}

// Close invalidates outstanding detail reads, without stopping host execution.
func (s *MessageFlowState) Close() {
	for _, r := range s.Rounds {
		for _, p := range r.Records {
			if p.Activity != nil {
				p.Activity.Close()
			}
		}
		if r.Error != nil {
			r.Error.Close()
		}
	}
}

// Forget releases readers only for host-confirmed permanent record removal.
func (s *MessageFlowState) Forget(round, key string) { delete(s.records, messageFlowKey(round, key)) }

// Cancel pending reads on automatic collapse without erasing disclosure or
// loaded content. Reopening can explicitly continue on the original cursor.
func (s *MessageFlowState) cancelHiddenReads() {
	for _, r := range s.Rounds {
		for _, seg := range messageSegments(r) {
			g := s.groups[seg.key]
			if g == nil || g.Open {
				continue
			}
			for _, p := range r.Records[seg.start:seg.end] {
				if s.grouped(p, seg) && p.Activity != nil && p.Activity.Loading {
					open := p.Activity.Open
					p.Activity.Close()
					p.Activity.Open = open
				}
			}
		}
	}
}

// RecordHandle returns the retained original record identity for host geometry.
// It is empty until Sync accepts that exact round/key; it never searches text.
func (s *MessageFlowState) RecordHandle(round, key string) ui.Handle {
	if state := s.records[messageFlowKey(round, key)]; state != nil {
		return state.handle
	}
	return ui.Handle{}
}
