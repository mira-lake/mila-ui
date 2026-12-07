package quotapool

import (
	"hash/fnv"
	"strconv"
	"unicode"
	"unicode/utf8"
)

// Element keys stay short, printable strings so automation and diagnostics
// never read Go struct dumps. A key carries at most one host-provided
// segment, always last, so fixed prefixes keep keys distinct.

const maxKeyPart = 40

// keyPart renders a host ID as the final key segment. Short printable IDs
// without '~' or '|' pass through; anything else becomes '~' plus its byte
// length and FNV-64a digest, which a passed-through ID can never spell.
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

// occurrenceKey names an explicit ID's occurrence or an anonymous position.
func occurrenceKey(prefix string, explicit bool, id string, occ int) string {
	if !explicit {
		return prefix + "-a-" + strconv.Itoa(occ)
	}
	return prefix + "-x-" + strconv.Itoa(occ) + "-" + keyPart(id)
}

// String formats the pool element key as a short printable string.
func (k poolItemKey) String() string { return occurrenceKey("pool", k.explicit, k.id, k.occ) }

// String formats the detail-card group element key as a short printable string.
func (k cardGroupKey) String() string { return occurrenceKey("group", k.explicit, k.id, k.occ) }

// String formats the detail-card window element key as a short printable string.
func (k cardWindowKey) String() string { return occurrenceKey("window", k.explicit, k.id, k.occ) }
