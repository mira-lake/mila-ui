package meter

import (
	"slices"
	"strconv"

	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// itemKeyString names a usage item as a stable key: kind and fallback first,
// the host ID last.
func itemKeyString(k metercore.ItemKey) string {
	return "usage-" + strconv.Itoa(int(k.Kind)) + "-" + strconv.Itoa(k.Fallback) + "-" + keyutil.KeyPart(k.ID)
}

// Keep list reconciliation independent of edits to individual entries.
func forMeterRows(read func() []string, mountRow func(string)) {
	keys := readers.MemoFunc(read, slices.Equal[[]string])
	mount.ForStrings(keys.Get, mountRow)
}
