package messagenav_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/messagenav"
)

func TestDirectoryAndRailClickResolveImmutableIDAcrossInPlaceReorder(t *testing.T) {
	t.Run("directory", func(t *testing.T) {
		var state messagenav.State
		entries := []messagenav.Entry{
			{ID: "first", Label: "First prompt", Round: 1},
			{ID: "second", Label: "Second prompt", Round: 2},
		}
		var jumps []string
		reorder := false
		tt := ui.NewTester(func(c *ui.Context) {
			messagenav.Directory(c, &state, entries, messagenav.DirectoryOptions{
				Options: messagenav.Options{
					ReduceMotion: true,
					OnNavigate:   func(id string) { jumps = append(jumps, id) },
				},
				Numbered: true,
			})
			if reorder {
				reorder = false
				entries[0], entries[1] = entries[1], entries[0]
			}
		}, 400, 320)

		row, ok := tt.AccessByRole(ui.RoleButton, "Second prompt")
		if !ok {
			t.Fatal("target directory row missing")
		}
		x, y := row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2
		tt.Press(x, y)
		reorder = true
		tt.Release(x, y)
		if !slices.Equal(jumps, []string{"second"}) {
			t.Fatalf("directory click after in-place reorder navigated to %v, want [second]", jumps)
		}
	})

	t.Run("rail", func(t *testing.T) {
		var state messagenav.State
		entries := []messagenav.Entry{
			{ID: "first", Label: "First turn"},
			{ID: "second", Label: "Second turn"},
		}
		var jumps []string
		reorder := false
		tt := ui.NewTester(func(c *ui.Context) {
			messagenav.Rail(c, &state, entries, messagenav.Options{
				ReduceMotion: true,
				OnNavigate:   func(id string) { jumps = append(jumps, id) },
			})
			if reorder {
				reorder = false
				entries[0], entries[1] = entries[1], entries[0]
			}
		}, 320, 240)

		row, ok := tt.Find("Second turn")
		if !ok {
			t.Fatal("target rail tick missing")
		}
		x, y := row.X+row.W/2, row.Y+row.H/2
		tt.Press(x, y)
		reorder = true
		tt.Release(x, y)
		if !slices.Equal(jumps, []string{"second"}) {
			t.Fatalf("rail click after in-place reorder navigated to %v, want [second]", jumps)
		}
	})
}

func TestFilteredDirectorySwapAndDeleteRevalidateLiveSource(t *testing.T) {
	for _, tc := range []struct {
		name      string
		action    string // "enter", "click"
		mutation  string // "swap", "delete", "unmatch"
		wantJumps []string
	}{
		{"enter-after-swap", "enter", "swap", []string{"alpha"}},
		{"click-after-swap", "click", "swap", []string{"alpha"}},
		{"enter-after-delete", "enter", "delete", nil},
		{"click-after-delete", "click", "delete", nil},
		{"enter-after-unmatch", "enter", "unmatch", nil},
		{"click-after-unmatch", "click", "unmatch", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := messagenav.State{Query: "alpha"}
			entries := []messagenav.Entry{
				{ID: "alpha", Label: "Alpha match", Round: 1},
				{ID: "beta", Label: "Beta unrelated", Round: 2},
			}
			var jumps []string
			mutate := false
			tt := ui.NewTester(func(c *ui.Context) {
				messagenav.Directory(c, &state, entries, messagenav.DirectoryOptions{
					Options: messagenav.Options{
						Label:        "Contents",
						ReduceMotion: true,
						OnNavigate:   func(id string) { jumps = append(jumps, id) },
					},
					Search:   true,
					Numbered: true,
				})
				if mutate {
					mutate = false
					switch tc.mutation {
					case "swap":
						entries[0], entries[1] = entries[1], entries[0]
					case "delete":
						entries[0] = entries[1]
					case "unmatch":
						entries[0].Label = "Changed away"
					}
				}
			}, 400, 320)
			tt.SetLocale("en")

			if tc.action == "enter" {
				if err := tt.Click("Search conversation"); err != nil {
					t.Fatal(err)
				}
				mutate = true
				tt.Key(0, ui.KeyEnter)
			} else {
				row, ok := tt.AccessByRole(ui.RoleButton, "Alpha match")
				if !ok {
					t.Fatal("filtered row missing")
				}
				x, y := row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2
				tt.Press(x, y)
				mutate = true
				tt.Release(x, y)
			}

			if !slices.Equal(jumps, tc.wantJumps) {
				t.Fatalf("%s: jumps = %v, want %v", tc.name, jumps, tc.wantJumps)
			}
		})
	}
}

func TestUniqueEmptyIDClickAndKeyboardParity(t *testing.T) {
	t.Run("directory", func(t *testing.T) {
		var state messagenav.State
		entries := []messagenav.Entry{
			{ID: "", Label: "Root entry", Round: 1},
			{ID: "second", Label: "Second entry", Round: 2},
		}
		var jumps []string
		tt := ui.NewTester(func(c *ui.Context) {
			messagenav.Directory(c, &state, entries, messagenav.DirectoryOptions{
				Options: messagenav.Options{
					Label:        "Contents",
					ReduceMotion: true,
					OnNavigate:   func(id string) { jumps = append(jumps, id) },
				},
				Search:   true,
				Numbered: true,
			})
		}, 400, 320)
		tt.SetLocale("en")

		if err := tt.Click("Root entry"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEnter)
		if !slices.Equal(jumps, []string{"", ""}) {
			t.Fatalf("directory empty-ID click+keyboard jumps = %#v, want [\"\" \"\"]", jumps)
		}
	})

	t.Run("rail", func(t *testing.T) {
		var state messagenav.State
		entries := []messagenav.Entry{
			{ID: "", Label: "Root turn"},
			{ID: "second", Label: "Second turn"},
		}
		var jumps []string
		tt := ui.NewTester(func(c *ui.Context) {
			messagenav.Rail(c, &state, entries, messagenav.Options{
				Label:        "Turns",
				ReduceMotion: true,
				OnNavigate:   func(id string) { jumps = append(jumps, id) },
			})
		}, 320, 240)

		if err := tt.Click("Root turn"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEnter)
		if !slices.Equal(jumps, []string{"", ""}) {
			t.Fatalf("rail empty-ID click+keyboard jumps = %#v, want [\"\" \"\"]", jumps)
		}
	})
}
