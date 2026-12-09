package quotapool

import (
	"strconv"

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

// String formats the pool element key as a short printable string.
func (k poolItemKey) String() string { return occurrenceKey("pool", k.explicit, k.id, k.occ) }

// String formats the detail-card group element key as a short printable string.
func (k cardGroupKey) String() string { return occurrenceKey("group", k.explicit, k.id, k.occ) }

// String formats the detail-card window element key as a short printable string.
func (k cardWindowKey) String() string { return occurrenceKey("window", k.explicit, k.id, k.occ) }
