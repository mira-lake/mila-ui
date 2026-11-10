//go:build mila_enhanced

package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

// Geometry belongs to one original history incarnation. No alternate reader.
type integratedReader struct {
	lastPage  uint64
	anchorRef mila.MessageFlowRef
}

func (d *WorkbenchScenesDemo) integratedHistory(c *ui.Context, original *workbenchSession) {
	h := original.History
	s, f := h.State, h.Flow.Flows[0]
	r := &h.reader
	if r.anchorRef == (mila.MessageFlowRef{}) {
		r.anchorRef = f.Ref
	}
	request := func(q mila.HistoryRequest) {
		h.request(q)
		if d.HistoryLoad != nil {
			d.HistoryLoad(q)
		}
	}
	capture := func(delta float32) mila.HistoryAnchor {
		viewport := s.Scroll.Bounds(c)
		for _, round := range f.Rounds {
			for _, p := range round.Records {
				b := f.RecordHandle(round.ID, p.Key).Bounds(c)
				b.Y -= delta
				if b.H > 0 && b.Y+b.H > viewport.Y && b.Y < viewport.Y+viewport.H {
					r.anchorRef = f.Ref
					return mila.HistoryAnchor{ID: round.ID + "/" + p.Key, Offset: b.Y - viewport.Y}
				}
			}
		}
		return mila.HistoryAnchor{}
	}
	pin := func() {
		s.Scroll.ReadAnchor = nil
		if s.Following || r.anchorRef != f.Ref {
			return
		}
		for _, round := range f.Rounds {
			for _, p := range round.Records {
				if round.ID+"/"+p.Key == s.Anchor.ID {
					s.Scroll.ReadAnchor = &ui.ScrollReadAnchor{Target: f.RecordHandle(round.ID, p.Key), Offset: s.Anchor.Offset}
					return
				}
			}
		}
	}
	s.Scroll.UserScroll = func(e ui.ConsumedScroll) {
		if e.ToY == e.FromY {
			return
		}
		direction := 1
		if e.ToY < e.FromY {
			direction = -1
		}
		a := capture(e.Y - e.FromY)
		boundary := direction < 0 && e.Y <= 0 || direction > 0 && e.Y >= e.MaxY
		q, ok := s.Read(direction, boundary && e.Sequence > r.lastPage, e.Y >= e.MaxY, a)
		pin()
		if ok {
			r.lastPage = e.Sequence
			request(q)
		}
	}
	// Following clears old anchor before native layout. Pin after the new Bind.
	if s.Following {
		s.Scroll.ReadAnchor = nil
	}
	options := d.Reading
	options.BodyRenderer = mila.RevealMessageBody
	options.ViewportHeight = s.Scroll.Bounds(c).H
	mila.MessageHistoryPane(c, s, func() { mila.MessageFlow(c, f, options) })
	pin()
}

func (h *messageHistoryDemo) closeReader() {
	h.State.Scroll.UserScroll = nil
	h.State.Scroll.ReadAnchor = nil
}
