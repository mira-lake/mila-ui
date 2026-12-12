package inlineedit_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/inlineedit"
)

func TestLiveAccessibleDescription(t *testing.T) {
	for _, state := range []*inlineedit.State{nil, {}} {
		name := "selectable"
		if state != nil {
			name = "editable"
		}
		t.Run(name, func(t *testing.T) {
			description := ui.NewSignal("First description")
			mounts := 0
			tt := testkit.New(t, func() {
				mounts++
				inlineedit.View(state, inlineedit.Options{
					Text: "Paragraph", Description: "static fallback", DescriptionFunc: description.Get,
				})
			}).Tester
			for _, want := range []string{"First description", "Second description", "", "Restored"} {
				description.Set(want)
				tt.Frame()
				info, ok := tt.AccessNamed("Paragraph")
				if !ok || info.Description != want || mounts != 1 {
					t.Fatalf("description %q: found %v, got %q on mount %d", want, ok, info.Description, mounts)
				}
			}
		})
	}
}
