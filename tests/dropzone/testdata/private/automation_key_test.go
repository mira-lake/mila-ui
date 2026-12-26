package dropzone

import (
	"regexp"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRowAutomationKey(t *testing.T) {
	ui.TakeTurn(t)
	ids := []string{
		"file",
		"other",
		"\x00\r\n" + strings.Repeat("file", 1024),
	}
	var st State
	items := make([]Item, len(ids))
	for i, id := range ids {
		items[i] = Item{ID: id, Name: "item.txt", Size: 16}
	}
	st.Replace(items)
	var snap *listSnap
	tt := ui.NewTester(func() {
		v := &dropzoneView{state: &st}
		v.initListSnap()
		snap = v.listSnapMemo.Peek()
	}, 200, 100)
	defer tt.Close()

	if len(snap.keys) != len(ids) {
		t.Fatalf("listSnap keys = %d, want %d", len(snap.keys), len(ids))
	}
	valid := regexp.MustCompile(`^dropzone-row-h-[0-9a-f]{16}$`)
	seen := make(map[string]bool, len(snap.keys))
	for i, key := range snap.keys {
		if !valid.MatchString(key) || seen[key] {
			t.Errorf("row %d has an unsafe or repeated automation key %q", i, key)
		}
		seen[key] = true
		if gotID := snap.keyID[key]; gotID != ids[i] {
			t.Errorf("row %d keyID[%q] = %q, want %q", i, key, gotID, ids[i])
		}
		if row, ok := snap.byID[ids[i]]; !ok || row != i || st.core.LiveItems()[row].ID != ids[i] {
			t.Errorf("row %d missing from listSnap.byID", i)
		}
	}
}
