package mount

import (
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// OwnerGeneration invalidates pending presses when the target changes,
// even if a later update restores the original target before release.
func OwnerGeneration[T comparable](read func() T) func() uint64 {
	var generation uint64
	readers.WatchSnapshot(read, func(_, _ T) { generation++ })
	return func() uint64 { return generation }
}
