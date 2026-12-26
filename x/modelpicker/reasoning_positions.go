package modelpicker

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

// Keep row positions stable while the number of items stays the same.
// The row owns the bindings to its current snapshot.
func forPositions(count func() int, build func(int)) {
	n := ui.NewMemo(count)
	var keys []string
	mount.ForStrings(func() []string {
		want := n.Get()
		for len(keys) < want {
			keys = append(keys, strconv.Itoa(len(keys)))
		}
		return keys[:want]
	}, func(key string) {
		idx, _ := strconv.Atoi(key)
		build(idx)
	})
}
