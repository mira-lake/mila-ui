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

// Scalar controls must not retain caller-owned collections between reads.
func scalarReader(read func() ContextSnapshot) func() *ContextSnapshot {
	if read == nil {
		return snapshotReader(nil)
	}
	var current ContextSnapshot
	rev := readers.VersionMemo(func() bool {
		v := read()
		if sameContextAmount(current.Used, v.Used) && sameContextAmount(current.Window, v.Window) && current.Percent == v.Percent {
			return false
		}
		current.Used, current.Window, current.Percent = v.Used, v.Window, v.Percent
		return true
	})
	return func() *ContextSnapshot { rev.Get(); return &current }
}
