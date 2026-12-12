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
