package composer

import (
	"hash/fnv"
	"strconv"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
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

// itemKey names one occurrence of a host catalog entry.
func itemKey(prefix string, k composercore.ItemKey) string {
	return prefix + "-" + strconv.Itoa(k.Occurrence) + "-" + keyPart(k.ID)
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

// key names a composer control for the State mounted in this build.
func (s *State) key(name string) string {
	return "composer" + strconv.FormatUint(max(s.keyGen, 1), 10) + "-" + name
}

// key names an execution control for the ExecutionState mounted in this build.
func (s *ExecutionState) key(name string) string {
	return "exec" + strconv.FormatUint(max(s.keyGen, 1), 10) + "-" + name
}
