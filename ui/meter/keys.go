package meter

import (
	"strconv"

	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
)

// itemKeyString names a usage item as a stable key: kind and fallback first,
// the host ID last.
func itemKeyString(k metercore.ItemKey) string {
	return "usage-" + strconv.Itoa(int(k.Kind)) + "-" + strconv.Itoa(k.Fallback) + "-" + keyutil.KeyPart(k.ID)
}

// readKey names the read button for target. The reference generation moves
// with every displayed reference so input cannot reach a newer target.
func readKeyFor(refGen uint64, target ContextRead) string {
	gen := strconv.FormatUint(refGen, 10)
	if target.Category == "" {
		return "read-full-" + gen
	}
	return "read-" + gen + "-" + keyutil.KeyPart(target.Category)
}
