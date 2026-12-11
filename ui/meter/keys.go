package meter

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
)

// Element keys stay short, printable strings so automation and diagnostics
// never read pointer addresses or Go struct dumps. A key carries at most one
// host-provided segment, always last, so fixed prefixes keep keys distinct.

// itemKeyString names a usage item as an element key: kind and fallback first,
// the host ID last.
func itemKeyString(k metercore.ItemKey) string {
	return "usage-" + strconv.Itoa(int(k.Kind)) + "-" + strconv.Itoa(k.Fallback) + "-" + keyutil.KeyPart(k.ID)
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
	gen := strconv.FormatUint(s.core.RefGen, 10)
	if target.Category == "" {
		return "read-full-" + gen
	}
	return "read-" + gen + "-" + keyutil.KeyPart(target.Category)
}
