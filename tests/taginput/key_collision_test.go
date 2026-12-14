package taginput_test

import (
	"fmt"
	"hash/fnv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/taginput"
)

func TestTagInputAdversarialSiblingKeysDoNotCollide(t *testing.T) {
	h := fnv.New64a()
	_, _ = h.Write([]byte("bad\x00tag"))
	hashLookalike := fmt.Sprintf("h-%016x", h.Sum64())

	var state taginput.State
	values := ui.NewSignalFunc([]string{"bad\x00tag", hashLookalike, "editor"}, nil)
	th := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)), s.Padding(20)).Children(func() {
			taginput.Input(&state, values, taginput.Options{
				Label: prop.Str("Tags"),
			})
		})
	}, testkit.WithSize(480, 160))
	th.SetLocale("en")
	th.Frame()

	if len(values.Peek()) != 3 {
		t.Fatalf("values = %v, want 3 distinct tags", values.Peek())
	}
	for _, want := range []string{"Remove bad\x00tag", "Remove " + hashLookalike, "Remove editor"} {
		if _, ok := th.AccessByRole(ui.RoleButton, want); !ok {
			t.Fatalf("missing distinct chip %q", want)
		}
	}
}
