package working

import (
	"strings"

	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
)

// Element keys stay short, printable strings so automation and diagnostics
// never read Go struct dumps. Free-form host segments come last, or joined by
// '|', which a passed-through segment never contains.

// key names the round a reference identifies.
func (r MetricsRef) key() string {
	return strings.Join([]string{keyutil.KeyPart(r.Session), keyutil.KeyPart(r.Thread), keyutil.KeyPart(r.Round), keyutil.KeyPart(r.Window)}, "|")
}
