package notificationcenter

import (
	"regexp"
	"strings"
	"testing"
)

func TestRowKeyFollowsInstance(t *testing.T) {
	st := NewState()
	item := Item{ID: strings.Repeat("private\x00\n", 64)}
	adopt := func() *rowState {
		t.Helper()
		if err := st.SetItems([]Item{item}); err != nil {
			t.Fatal(err)
		}
		return st.snapshot.Peek().order[0]
	}
	first := adopt()
	token := first.key
	item.Read = true
	if next := adopt(); next != first || next.key != token {
		t.Fatal("updating a retained row changed its key")
	}
	if err := st.SetItems(nil); err != nil {
		t.Fatal(err)
	}
	replacement := adopt()
	if first == replacement || token == replacement.key {
		t.Fatal("replacement with the same ID reused the previous key")
	}
	valid := regexp.MustCompile(`^notification-[0-9a-f]{16}$`)
	for _, k := range []*rowState{first, replacement} {
		if got := k.key; !valid.MatchString(got) {
			t.Errorf("unexpected row key %q", got)
		}
	}
}
