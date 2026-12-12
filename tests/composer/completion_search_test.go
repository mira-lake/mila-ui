package composer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/composer"
)

func TestStaticSearchDeliversEditedOccurrence(t *testing.T) {
	for _, input := range []string{"keyboard", "pointer"} {
		t.Run(input, func(t *testing.T) {
			f, tt := setupCompletion(t, func(f *completionFixture) {
				f.items = []composer.CompletionItem{
					{ID: "shared", Category: "file", Label: "First", Keywords: []string{"ready"}},
					{ID: "shared", Category: "file", Label: "Second", Keywords: []string{"ready"}, Variants: []string{"base", "full"}},
					{ID: "shared", Category: "file", Label: "Third"},
				}
			})
			t.Cleanup(f.state.Close)
			click(t, tt, "Message composer")
			tt.Type("#ready")
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyTab)

			f.items[0].Keywords[0] = "retired"
			f.items[1].Label = "Edited"
			f.items[1].ShortToken = "revised"
			f.items[1].Variants[1] = "brief"
			f.items[1].Meta = map[string]string{"revision": "two"}
			f.items[2].Label = "Ready"
			f.update()
			tt.Frame()
			if _, found := tt.AccessByRole(ui.RoleButton, "First"); found {
				t.Fatal("a retired keyword still matched")
			}
			exact, foundExact := tt.AccessByRole(ui.RoleButton, "Ready")
			active, foundActive := tt.AccessByRole(ui.RoleButton, "Edited")
			if !foundExact || !foundActive || !active.Selected || exact.Bounds.Y >= active.Bounds.Y {
				t.Fatalf("expected exact match above highlighted occurrence, got %+v and %+v", exact, active)
			}
			if input == "keyboard" {
				tt.Key(0, ui.KeyEnter)
			} else {
				click(t, tt, "Edited")
			}

			refs := f.state.References()
			if len(refs) != 1 || len(f.selectedRefs) != 1 || f.state.Text != "#revised(base) " {
				t.Fatalf("selection: draft %q, refs %+v, callbacks %+v", f.state.Text, refs, f.selectedRefs)
			}
			for _, ref := range []composer.Reference{refs[0], f.selectedRefs[0]} {
				if ref.ID != "shared" || ref.Label != "Edited" || ref.Category != "file" ||
					ref.Variant != "base" || ref.Meta["revision"] != "two" {
					t.Errorf("edited occurrence delivered %+v", ref)
				}
			}
		})
	}
}
