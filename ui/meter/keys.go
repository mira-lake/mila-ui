package meter

import (
	"hash/fnv"
	"strconv"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

// Element keys stay short, printable strings so automation and diagnostics
// never read pointer addresses or Go struct dumps. A key carries at most one
// host-provided segment, always last, so fixed prefixes keep keys distinct.

const maxKeyPart = 40

// keyPart renders a host ID as the final key segment. Short printable IDs
// without '~' or '|' pass through; anything else becomes '~' plus its byte length
// and FNV-64a digest, which a passed-through ID can never spell.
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

// String names a usage item as an element key: kind and fallback first, the
// host ID last.
func (k usageItemKey) String() string {
	return "usage-" + strconv.Itoa(int(k.kind)) + "-" + strconv.Itoa(k.fallback) + "-" + keyPart(k.ID)
}

type keyOwner struct {
	owner any
	gen   uint64
}

// ownerGeneration advances when host mounts a different owner, so keys
// built from it rotate native identity without naming the owner's address.
func ownerGeneration(host ui.Element, owner any) uint64 {
	track := ui.Local(host, "key-owner", func() keyOwner { return keyOwner{owner: owner, gen: 1} })
	if track.owner != owner {
		track.owner = owner
		track.gen++
	}
	return track.gen
}

// readKey names the read button for target. The reference generation moves
// with every displayed reference so input cannot reach a newer target.
func (s *ContextCapacityState) readKey(target ContextRead) string {
	gen := strconv.FormatUint(s.refGen, 10)
	if target.Category == "" {
		return "read-full-" + gen
	}
	return "read-" + gen + "-" + keyPart(target.Category)
}
