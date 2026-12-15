package quotapool

import (
	"strconv"

	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
)

// Element keys stay short, printable strings so automation and diagnostics
// never read Go struct dumps. A key carries at most one host-provided
// segment, always last, so fixed prefixes keep keys distinct.

// occurrenceKey names an explicit ID's occurrence or an anonymous position.
func occurrenceKey(prefix string, explicit bool, id string, occ int) string {
	if !explicit {
		return prefix + "-a-" + strconv.Itoa(occ)
	}
	return prefix + "-x-" + strconv.Itoa(occ) + "-" + keyutil.KeyPart(id)
}

func poolItemKeyString(k metercore.PoolItemKey) string {
	return occurrenceKey("pool", k.Explicit, k.ID, k.Occ)
}

func cardOccurrenceKeyString(prefix string, k metercore.OccurrenceKey) string {
	return occurrenceKey(prefix, k.Explicit, k.ID, k.Occ)
}
