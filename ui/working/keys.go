package working

import (
	"hash/fnv"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Element keys stay short, printable strings so automation and diagnostics
// never read Go struct dumps. Free-form host segments come last, or joined by
// '|', which a passed-through segment never contains.

const maxKeyPart = 40

// keyPart renders a host ID as a key segment. Short printable IDs without
// '~' or '|' pass through; anything else becomes '~' plus its byte length and
// FNV-64a digest, which a passed-through ID can never spell.
func keyPart(id string) string {
	if len(id) <= maxKeyPart && utf8.ValidString(id) {
		clean := true
		for _, r := range id {
			if r == '~' || r == '|' || !unicode.IsPrint(r) {
				clean = false
				break
			}
		}
		if clean {
			return id
		}
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(id))
	return "~" + strconv.Itoa(len(id)) + "-" + strconv.FormatUint(h.Sum64(), 36)
}

// key names the round a reference identifies.
func (r MetricsRef) key() string {
	return strings.Join([]string{keyPart(r.Session), keyPart(r.Thread), keyPart(r.Round), keyPart(r.Window)}, "|")
}
