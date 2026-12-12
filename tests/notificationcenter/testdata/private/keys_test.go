package notificationcenter

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func TestRowKeyFollowsInstance(t *testing.T) {
	st := NewState()
	item := Item{ID: strings.Repeat("private\x00\n", 64)}
	adopt := func() rowKey {
		t.Helper()
		if err := st.SetItems([]Item{item}); err != nil {
			t.Fatal(err)
		}
		return rowKey{st.snapshot.Peek().order[0]}
	}
	first := adopt()
	token := fmt.Sprint(first)
	item.Read = true
	if next := adopt(); next != first || fmt.Sprint(next) != token {
		t.Fatal("updating a retained row changed its key")
	}
	if err := st.SetItems(nil); err != nil {
		t.Fatal(err)
	}
	replacement := adopt()
	if first == replacement || token == fmt.Sprint(replacement) {
		t.Fatal("replacement with the same ID reused the previous key")
	}
	valid := regexp.MustCompile(`^notification-[0-9a-f]{16}$`)
	for _, k := range []rowKey{first, replacement, {}} {
		if got := fmt.Sprint(k); !valid.MatchString(got) {
			t.Errorf("unexpected row key %q", got)
		}
	}
}
