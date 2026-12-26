package contextmeter

import (
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

var zeroContextSnapshot ContextSnapshot

func snapshotReader(read func() ContextSnapshot) func() *ContextSnapshot {
	if read == nil {
		return func() *ContextSnapshot { return &zeroContextSnapshot }
	}
	m := readers.MemoFunc(func() *ContextSnapshot {
		v := cloneContextSnapshot(read())
		return &v
	}, nil)
	return func() *ContextSnapshot {
		if snap := m.Get(); snap != nil {
			return snap
		}
		return &zeroContextSnapshot
	}
}
