package composer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/x/composer"
)

func TestCompletionBrowseOrder(t *testing.T) {
	for _, trigger := range []struct {
		text string
		kind composer.TriggerKind
	}{{"#", composer.TriggerEntity}, {"@", composer.TriggerMention}} {
		for _, source := range []string{"items", "query"} {
			t.Run(string(trigger.kind)+"/"+source, func(t *testing.T) {
				f, tt := setupCompletion(t, func(f *completionFixture) {
					f.categories = []composer.CompletionCategory{
						{Trigger: trigger.kind, ID: " ", Label: "Unclassified"},
						{Trigger: trigger.kind, ID: " pRoJect ", Label: "Projects"},
						{Trigger: trigger.kind, ID: "absent", Label: "Tasks"},
						{Trigger: trigger.kind, ID: "PERSON", Label: "People"},
						{Trigger: trigger.kind, ID: "project", Label: "Projects again"},
					}
					f.items = []composer.CompletionItem{
						{Label: "Draft notes", Category: "extra"},
						{Label: "Ada", Category: "person"},
						{Label: "Loose note", Category: "  "},
						{Label: "Alpha", Category: " Project "},
						{Label: "Shortcut", Category: "link", RecentRank: 20},
						{Label: "Beta", Category: "PROJECT", RecentRank: 10},
						{Label: "Bea", Category: "Person", Pinned: true},
						{Label: "More notes", Category: "EXTRA"},
						{Label: "Unsorted", Category: ""},
					}
					for i := range f.items {
						f.items[i].ID = f.items[i].Label
					}
					if source == "query" {
						f.queryFn = func(composer.TriggerKind, string) []composer.CompletionItem { return f.items }
					}
				})
				t.Cleanup(f.state.Close)
				click(t, tt, "Message composer")
				tt.Type(trigger.text)

				if _, ok := tt.AccessByRole(ui.RoleButton, "Projects"); !ok {
					t.Error("missing first project tab")
				}
				for _, label := range []string{"Unclassified", "Projects again"} {
					if _, ok := tt.AccessByRole(ui.RoleButton, label); ok {
						t.Errorf("unexpected category tab %q", label)
					}
				}
				want := []string{"Beta", "Alpha", "Bea", "Ada", "Shortcut", "Draft notes", "More notes", "Loose note", "Unsorted"}
				if source == "query" {
					want = []string{"Alpha", "Beta", "Ada", "Bea", "Draft notes", "More notes", "Loose note", "Unsorted", "Shortcut"}
				}
				for i, label := range want {
					row, ok := tt.AccessByRole(ui.RoleButton, label)
					if !ok || !row.Selected {
						t.Fatalf("row %d: expected highlighted %q, got %+v", i, label, row)
					}
					tt.Key(0, ui.KeyDown)
				}
			})
		}
	}
}

func TestCompletionSearchOrderAcrossGroups(t *testing.T) {
	for _, source := range []string{"items", "query"} {
		t.Run(source, func(t *testing.T) {
			f, tt := setupCompletion(t, func(f *completionFixture) {
				f.categories = defaultCompletionCategories()
				f.items = []composer.CompletionItem{
					{ID: "map", Category: "session", Label: "Map of Atlas"},
					{ID: "guide", Category: "model", Label: "Atlas guide"},
					{ID: "atlas", Category: "session", Label: "Atlas"},
				}
				if source == "query" {
					f.queryFn = func(composer.TriggerKind, string) []composer.CompletionItem { return f.items }
				}
			})
			t.Cleanup(f.state.Close)
			click(t, tt, "Message composer")
			tt.Type("#atlas")

			want := []string{"Atlas", "Atlas guide", "Map of Atlas"}
			if source == "query" {
				want = []string{"Map of Atlas", "Atlas guide", "Atlas"}
			}
			var bottom float32
			for _, label := range want {
				row, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok || row.Bounds.Y < bottom {
					t.Fatalf("expected %q below %v, got %+v", label, bottom, row)
				}
				bottom = row.Bounds.Y + row.Bounds.H
			}
		})
	}
}

func TestGroupedCompletionRefreshDeliversHighlightedOccurrence(t *testing.T) {
	for _, source := range []string{"items", "query"} {
		for _, input := range []string{"keyboard", "pointer"} {
			t.Run(source+"/"+input, func(t *testing.T) {
				f, tt := setupCompletion(t, func(f *completionFixture) {
					f.items = []composer.CompletionItem{
						{ID: "shared", Category: "session", Label: "Target", ShortToken: "target", Variants: []string{"base", "pro"}},
						{ID: "shared", Category: "model", Label: "Peer", ShortToken: "peer"},
					}
					if source == "query" {
						f.queryFn = func(composer.TriggerKind, string) []composer.CompletionItem { return f.items }
					}
				})
				t.Cleanup(f.state.Close)
				click(t, tt, "Message composer")
				tt.Type("#")
				tt.Key(0, ui.KeyDown)
				tt.Key(0, ui.KeyTab)

				f.categories[0], f.categories[1] = f.categories[1], f.categories[0]
				f.items[0].Variants = []string{"current"}
				f.items[0].Meta = map[string]string{"revision": "updated"}
				f.update()
				tt.Frame()
				row, ok := tt.AccessByRole(ui.RoleButton, "Target")
				peer, hasPeer := tt.AccessByRole(ui.RoleButton, "Peer")
				if !ok || !hasPeer || !row.Selected || row.Bounds.Y >= peer.Bounds.Y {
					t.Fatalf("highlight after regrouping: target %+v, peer %+v", row, peer)
				}
				if input == "keyboard" {
					tt.Key(0, ui.KeyEnter)
				} else {
					click(t, tt, "Target")
				}

				refs := f.state.References()
				if f.state.Text != "#target(current) " || len(refs) != 1 || len(f.selectedRefs) != 1 {
					t.Fatalf("selection: draft %q, references %+v, callbacks %+v", f.state.Text, refs, f.selectedRefs)
				}
				for _, ref := range []composer.Reference{refs[0], f.selectedRefs[0]} {
					if ref.ID != "shared" || ref.Label != "Target" || ref.Category != "session" ||
						ref.Variant != "current" || ref.Meta["revision"] != "updated" {
						t.Fatalf("regrouped selection delivered %+v", ref)
					}
				}
			})
		}
	}
}
