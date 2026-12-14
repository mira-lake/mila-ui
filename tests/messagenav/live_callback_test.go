package messagenav_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/messagenav"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestDirectoryAndRailClickResolveImmutableIDAcrossInPlaceReorder(t *testing.T) {
	t.Run("directory", func(t *testing.T) {
		var state messagenav.State
		entries := []messagenav.Entry{
			{ID: "first", Label: "First prompt", Round: 1},
			{ID: "second", Label: "Second prompt", Round: 2},
		}
		entriesSig := ui.NewSignalFunc(entries, nil)
		var jumps []string
		h := testkit.New(t, func() {
			messagenav.Directory(&state, entriesSig, messagenav.DirectoryOptions{
				Options: messagenav.Options{
					OnNavigate: func(id string) { jumps = append(jumps, id) },
				},
				Numbered: true,
			})
		}, testkit.WithSize(400, 320), testkit.WithReduceMotion(true))

		row, ok := h.AccessByRole(ui.RoleButton, "Second prompt")
		if !ok {
			t.Fatal("target directory row missing")
		}
		pt := ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2}
		h.Press(pt, 0)
		entries[0], entries[1] = entries[1], entries[0]
		h.Release(pt)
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
		entriesSig := ui.NewSignalFunc(entries, nil)
		var jumps []string
		h := testkit.New(t, func() {
			messagenav.Rail(&state, entriesSig, messagenav.Options{
				OnNavigate: func(id string) { jumps = append(jumps, id) },
			})
		}, testkit.WithSize(320, 240), testkit.WithReduceMotion(true))

		row, ok := h.Find("Second turn")
		if !ok {
			t.Fatal("target rail tick missing")
		}
		pt := ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2}
		h.Press(pt, 0)
		entries[0], entries[1] = entries[1], entries[0]
		h.Release(pt)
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
			var state messagenav.State
			state.SetQuery("alpha")
			entries := []messagenav.Entry{
				{ID: "alpha", Label: "Alpha match", Round: 1},
				{ID: "beta", Label: "Beta unrelated", Round: 2},
			}
			entriesSig := ui.NewSignalFunc(entries, nil)
			var jumps []string
			h := testkit.New(t, func() {
				messagenav.Directory(&state, entriesSig, messagenav.DirectoryOptions{
					Options: messagenav.Options{
						Label:      prop.Str("Contents"),
						OnNavigate: func(id string) { jumps = append(jumps, id) },
					},
					Search:   true,
					Numbered: true,
				})
			}, testkit.WithSize(400, 320), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			mutateNow := func() {
				switch tc.mutation {
				case "swap":
					entries[0], entries[1] = entries[1], entries[0]
				case "delete":
					entries[0] = entries[1]
				case "unmatch":
					entries[0].Label = "Changed away"
				}
			}

			if tc.action == "enter" {
				if err := h.Click("Search conversation"); err != nil {
					t.Fatal(err)
				}
				mutateNow()
				h.Key(0, ui.KeyEnter)
			} else {
				row, ok := h.AccessByRole(ui.RoleButton, "Alpha match")
				if !ok {
					t.Fatal("filtered row missing")
				}
				pt := ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2}
				h.Press(pt, 0)
				mutateNow()
				h.Release(pt)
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
		h := testkit.New(t, func() {
			messagenav.Directory(&state, entries, messagenav.DirectoryOptions{
				Options: messagenav.Options{
					Label:      prop.Str("Contents"),
					OnNavigate: func(id string) { jumps = append(jumps, id) },
				},
				Search:   true,
				Numbered: true,
			})
		}, testkit.WithSize(400, 320), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		if err := h.Click("Root entry"); err != nil {
			t.Fatal(err)
		}
		h.Key(0, ui.KeyEnter)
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
		h := testkit.New(t, func() {
			messagenav.Rail(&state, entries, messagenav.Options{
				Label:      prop.Str("Turns"),
				OnNavigate: func(id string) { jumps = append(jumps, id) },
			})
		}, testkit.WithSize(320, 240), testkit.WithReduceMotion(true))

		if err := h.Click("Root turn"); err != nil {
			t.Fatal(err)
		}
		h.Key(0, ui.KeyEnter)
		if !slices.Equal(jumps, []string{"", ""}) {
			t.Fatalf("rail empty-ID click+keyboard jumps = %#v, want [\"\" \"\"]", jumps)
		}
	})
}
