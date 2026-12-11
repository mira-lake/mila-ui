package slider

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
)

type elasticCommitState struct {
	core     slidercore.ElasticCommit
	sig      *ui.Signal[float64]
	onCancel func()
}

func (s *elasticCommitState) clear() {
	s.core.Clear()
	s.sig = nil
	s.onCancel = nil
}

func (s *elasticCommitState) begin(sig *ui.Signal[float64], startVal float64, onCancel func()) {
	s.core.Begin(startVal)
	s.sig = sig
	s.onCancel = onCancel
}

func (s *elasticCommitState) preview(v float64, onCancel func()) {
	if s.sig == nil {
		return
	}
	s.core.Preview(v)
	s.onCancel = onCancel
}

func (s *elasticCommitState) updateCancel(sig *ui.Signal[float64], onCancel func()) {
	if s.sig != nil && s.sig == sig {
		s.onCancel = onCancel
	}
}

func (s *elasticCommitState) release(curVal float64) bool {
	if s.sig == nil {
		return false
	}
	shouldCommit := s.core.Release(curVal)
	s.sig = nil
	s.onCancel = nil
	return shouldCommit
}

// abortStored discards an unfinished preview using the cancel callback that
// belonged to the dragged owner (used when the host swaps owners mid-drag).
func (s *elasticCommitState) abortStored() (restored bool, restoredVal float64) {
	return s.abortWith(s.onCancel)
}

// abortWith discards an unfinished preview while preserving newer external host
// writes, invoking cancel when the bound signal is restored to its start value.
func (s *elasticCommitState) abortWith(cancel func()) (restored bool, restoredVal float64) {
	if s.sig == nil {
		s.core.Clear()
		s.onCancel = nil
		return false, 0
	}
	sig := s.sig
	restore, changed := s.core.Abort(sig.Peek())
	s.sig = nil
	s.onCancel = nil
	if changed {
		sig.Set(restore)
		if cancel != nil {
			cancel()
		}
		return true, restore
	}
	return false, 0
}
