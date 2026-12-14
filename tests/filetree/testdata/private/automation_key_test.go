package filetree

import (
	"regexp"
	"strings"
	"testing"
)

func TestHoverAutomationKey(t *testing.T) {
	item := Item{ID: "file", Ref: FileRef{Path: "\x00\n" + strings.Repeat("dir/", 1024)}}
	other := item
	other.Ref.Session = "other"
	var tbl itemKeyTable
	tbl.init(FileRef{})
	kItem := tbl.intern(item)
	kOther := tbl.intern(other)
	kIDOnly := tbl.intern(Item{ID: item.ID})
	kRefOnly := tbl.intern(Item{ID: "ref-only", Ref: item.Ref})

	valid := regexp.MustCompile(`^filetree-hover-h-[0-9a-f]{16}$`)
	seen := make(map[string]bool)
	for i, tc := range []struct {
		modelID uint64
		rowKey  string
	}{
		{0, ""},
		{0, kItem},
		{0, kOther},
		{0, kIDOnly},
		{0, kRefOnly},
		{1, kItem},
		{^uint64(0), kItem},
	} {
		got := hoverOverlayKey(tc.modelID, tc.rowKey)
		if !valid.MatchString(got) || seen[got] || got != hoverOverlayKey(tc.modelID, tc.rowKey) {
			t.Errorf("candidate %d has an unsafe, repeated or unstable automation key: %q", i, got)
		}
		seen[got] = true
	}
}
