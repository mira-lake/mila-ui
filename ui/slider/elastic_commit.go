package slider

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
)

type elasticCommitState struct {
	core slidercore.ElasticCommit
	sig  *ui.Signal[float64]
}

func (s *elasticCommitState) clear() {
	s.core.Clear()
	s.sig = nil
}

func (s *elasticCommitState) begin(sig *ui.Signal[float64], startVal float64) {
	s.core.Begin(startVal)
	s.sig = sig
}

func (s *elasticCommitState) preview(v float64) {
	if s.sig == nil {
		return
	}
	s.core.Preview(v)
}

func (s *elasticCommitState) release(curVal float64) bool {
	if s.sig == nil {
		return false
	}
	shouldCommit := s.core.Release(curVal)
	s.sig = nil
	return shouldCommit
}

// abort discards an unfinished preview while preserving newer external host
// writes, invoking cancel when the bound signal is restored to its start value.
func (s *elasticCommitState) abort(cancel func()) (restored bool, restoredVal float64) {
	if s.sig == nil {
		s.core.Clear()
		return false, 0
	}
	sig := s.sig
	before := sig.Peek()
	restore, changed := s.core.Abort(before)
	s.sig = nil
	if changed {
		sig.Set(restore)
		actual := sig.Peek()
		if slidercore.SameFloat(before, actual) {
			return false, actual
		}
		if cancel != nil {
			cancel()
		}
		return true, actual
	}
	return false, 0
}
