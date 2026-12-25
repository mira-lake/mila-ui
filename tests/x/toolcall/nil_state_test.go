package toolcall_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestNilStateOmitsView(t *testing.T) {
	h := testkit.New(t, func() {
		if toolcall.Recap(nil, toolcall.Options{}).Valid() {
			t.Fatal("Recap rendered without state")
		}
		if toolcall.Group(nil, toolcall.GroupOptions{}).Valid() {
			t.Fatal("Group rendered without state")
		}
	}, testkit.WithSize(320, 240))
	h.Frame()
}
