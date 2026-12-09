package list_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/list"
)

func TestReplacementAtSelectedIndexHonorsCaller(t *testing.T) {
	var state list.State
	items := []list.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}
	selected, activated := "a", ""
	tt := ui.NewTester(func(c *ui.Context) {
		list.List(c, &state, items, list.Options{
			SelectedID: selected, OnActivate: func(id string) { activated = id },
		}).Width(300)
	}, 320, 100)
	// Replace the selected object with another ID at the same numeric index.
	items[0] = list.Item{ID: "c", Title: "Gamma"}
	selected = "c"
	for range 3 {
		tt.Frame()
		row, ok := tt.AccessByRole(ui.RoleListItem, "Gamma")
		if !ok || !row.Selected {
			t.Fatalf("replacement lost host selection: %+v", row)
		}
	}
	// Removing the chosen ID without a new choice must not inspect a neighbor.
	items = items[1:]
	tt.Frame()
	row, _ := tt.AccessByRole(ui.RoleListItem, "Beta")
	if row.Selected || selected != "c" {
		t.Fatal("removal changed caller selection or selected a neighbor")
	}
	if activated != "" {
		t.Fatal("replacement activated an object")
	}
}

func TestSameFrameHostSelectionAndNativeInput(t *testing.T) {
	for _, tc := range []struct {
		name                        string
		key                         ui.Key
		oldItem                     list.Item
		wantID, wantTitle, wantOpen string
	}{
		{"Down after reorder", ui.KeyDown, list.Item{ID: "a", Title: "Alpha"}, "b", "Beta", ""},
		{"Enter after replacement", ui.KeyEnter, list.Item{ID: "e", Title: "Epsilon"}, "d", "Delta", "d"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state list.State
			items := []list.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}, {ID: "c", Title: "Gamma"}}
			selected, activated := "a", ""
			tt := ui.NewTester(func(c *ui.Context) {
				list.List(c, &state, items, list.Options{
					Label: "Records", SelectedID: selected,
					OnSelect: func(id string) { selected = id }, OnActivate: func(id string) { activated = id },
				}).Width(300)
			}, 320, 120)
			tt.Key(0, ui.KeyTab) // Focus the list itself.
			if !tt.Focused("Records") {
				t.Fatal("native list did not take focus")
			}
			items = []list.Item{{ID: "d", Title: "Delta"}, {ID: "b", Title: "Beta"}, tc.oldItem}
			selected = "d"
			tt.Key(0, tc.key) // No intervening frame after changing the source and choice.
			if selected != tc.wantID || activated != tc.wantOpen {
				t.Fatalf("native input ignored host-selected Delta: selected=%q activated=%q", selected, activated)
			}
			row, ok := tt.AccessByRole(ui.RoleListItem, tc.wantTitle)
			if !ok || !row.Selected || !row.Focused {
				t.Fatalf("active accessible row did not follow caller selection: %+v", row)
			}
		})
	}
}

func TestRevealHiddenTargetTracksIDUntilExpansion(t *testing.T) {
	var state list.State
	items := make([]list.Item, 30)
	for i := range items {
		items[i] = list.Item{ID: fmt.Sprint(i), Title: fmt.Sprintf("Record %d", i)}
	}
	expanded := false
	tt := ui.NewTester(func(c *ui.Context) {
		list.List(c, &state, items, list.Options{Limit: 2, Expanded: expanded}).Width(300).Height(84)
	}, 320, 100)
	state.Reveal(items[25].ID)
	tt.Frame()
	items[25], items[15] = items[15], items[25]
	expanded = true
	tt.Frame()
	row, ok := tt.AccessByRole(ui.RoleListItem, items[15].Title)
	if !ok || row.Bounds.Y < 0 || row.Bounds.Y+row.Bounds.H > 84 {
		t.Fatalf("hidden reveal did not follow ID: %+v", row)
	}
}

func TestRevealAcrossHiddenMountAndReplacement(t *testing.T) {
	var state list.State
	items := make([]list.Item, 30)
	for i := range items {
		items[i] = list.Item{ID: fmt.Sprint(i), Title: fmt.Sprintf("Record %d", i)}
	}
	show := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Hidden(!show).Children(func() {
			list.List(c, &state, items, list.Options{}).Width(300).Height(84)
		})
	}, 320, 100)
	show = false
	tt.Frame()
	state.Reveal(items[25].ID)
	tt.Frame()
	items[25], items[15] = items[15], items[25]
	tt.Frame()
	show = true
	tt.Frame()
	row, ok := tt.AccessByRole(ui.RoleListItem, items[15].Title)
	if !ok || row.Bounds.Y < 0 || row.Bounds.Y+row.Bounds.H > 84 {
		t.Fatalf("hidden mount reveal did not follow ID: %+v", row)
	}
}

func TestRevealMissingIDCancelsBeforeRestoration(t *testing.T) {
	var state list.State
	items := make([]list.Item, 30)
	for i := range items {
		items[i] = list.Item{ID: fmt.Sprint(i), Title: fmt.Sprintf("Record %d", i)}
	}
	expanded := false
	tt := ui.NewTester(func(c *ui.Context) {
		list.List(c, &state, items, list.Options{Limit: 2, Expanded: expanded}).Width(300).Height(84)
	}, 320, 100)
	state.Reveal("25")
	tt.Frame()
	removed := items[25]
	items[25] = list.Item{ID: "replacement", Title: "Replacement"}
	tt.Frame() // The requested ID is no longer supplied.
	items[25] = removed
	expanded = true
	tt.Frame()
	first, ok := tt.AccessByRole(ui.RoleListItem, "Record 0")
	if !ok || first.Bounds.Y != 0 {
		t.Fatalf("cancelled request scrolled when ID returned: %+v", first)
	}
}

func TestRevealRequestedAsMountHides(t *testing.T) {
	var state list.State
	var other ui.Handle
	items := make([]list.Item, 30)
	for i := range items {
		items[i] = list.Item{ID: fmt.Sprint(i), Title: fmt.Sprintf("Record %d", i)}
	}
	show, focusOther := true, false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Hidden(!show).Children(func() {
			list.List(c, &state, items, list.Options{}).Width(300).Height(84)
		})
		ui.Button(c, "Other").Bind(&other).Absolute()
		if focusOther {
			focusOther = false
			other.Focus(c) // Force another build pass before the hidden layout commits.
		}
	}, 320, 100)
	// The old committed viewport contains the target, but this build hides it.
	show, focusOther = false, true
	state.Reveal("0")
	tt.Frame()
	items[0], items[25] = items[25], items[0]
	tt.Frame()
	show = true
	tt.Frame()
	row, ok := tt.AccessByRole(ui.RoleListItem, "Record 0")
	if !ok || row.Bounds.Y < 0 || row.Bounds.Y+row.Bounds.H > 84 {
		t.Fatalf("request was acknowledged by the pre-hide viewport: %+v", row)
	}
}

func TestMissingRevealReplacesHiddenIndexRequest(t *testing.T) {
	for _, id := range []string{"absent", ""} {
		t.Run(fmt.Sprintf("id=%q", id), func(t *testing.T) {
			var state list.State
			items := make([]list.Item, 30)
			for i := range items {
				items[i] = list.Item{ID: fmt.Sprint(i), Title: fmt.Sprintf("Record %d", i)}
			}
			show := true
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Hidden(!show).Children(func() {
					list.List(c, &state, items, list.Options{}).Width(300).Height(84)
				})
			}, 320, 100)
			show = false
			tt.Frame()
			state.Reveal("25")
			tt.Frame()
			state.Reveal(id)
			tt.Frame()
			show = true
			tt.Frame()
			first, ok := tt.AccessByRole(ui.RoleListItem, "Record 0")
			if !ok || first.Bounds.Y != 0 {
				t.Fatalf("missing request left the previous index pending: %+v", first)
			}
		})
	}
}

func TestCollapsedRevealReplacesHiddenIndexRequest(t *testing.T) {
	var state list.State
	items := make([]list.Item, 30)
	for i := range items {
		items[i] = list.Item{ID: fmt.Sprint(i), Title: fmt.Sprintf("Record %d", i)}
	}
	show, expanded := true, true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Hidden(!show).Children(func() {
			list.List(c, &state, items, list.Options{Limit: 10, Expanded: expanded}).Width(300).Height(112)
		})
	}, 320, 120)
	show = false
	state.Reveal("7")
	tt.Frame()
	state.Reveal("25")
	show, expanded = true, false
	tt.Frame()
	first, ok := tt.AccessByRole(ui.RoleListItem, "Record 0")
	if !ok || first.Bounds.Y != 0 || first.Bounds.H != 28 {
		t.Fatalf("superseded Reveal scrolled the collapsed viewport: %+v", first)
	}
	expanded = true
	tt.Frame()
	target, ok := tt.AccessByRole(ui.RoleListItem, "Record 25")
	if !ok || target.Offscreen || target.Bounds.H != 28 {
		t.Fatalf("replacement Reveal was lost on expansion: %+v", target)
	}
}

func TestReplacementCallbacksAndDisabledSlots(t *testing.T) {
	var state list.State
	selected, activated, acted := "a", "", ""
	var ctx *ui.Context
	makeItem := func(id, title string) list.Item {
		return list.Item{ID: id, Title: title, Context: "Context " + title,
			Actions: func() {
				button.Button(ctx, "Action "+title, button.Options{}).OnClick(func() { acted = id })
			}}
	}
	items := []list.Item{makeItem("a", "Alpha"), makeItem("b", "Beta")}
	tt := ui.NewTester(func(c *ui.Context) {
		ctx = c
		list.List(c, &state, items, list.Options{
			SelectedID: selected, ActionsWidth: 100,
			OnSelect: func(id string) { selected = id }, OnActivate: func(id string) { activated = id },
		}).Width(400)
	}, 420, 100)
	if err := tt.Click("Action Alpha"); err != nil {
		t.Fatal(err)
	}
	items = []list.Item{makeItem("b", "Beta revised"), makeItem("a", "Alpha revised")}
	tt.Key(0, ui.KeySpace) // Deliver input during the same build that replaces the source.
	if !tt.Focused("Action Alpha revised") {
		t.Fatal("action focus did not follow retained ID")
	}
	if acted != "a" || selected != "a" || activated != "" {
		t.Fatalf("reordered action used another row: %q %q %q", acted, selected, activated)
	}
	items[1] = makeItem("c", "Gamma")
	acted = ""
	tt.Key(0, ui.KeySpace)
	if acted != "" || tt.Focused("Action Gamma") {
		t.Fatal("removed action passed focus or input to its replacement")
	}
	if err := tt.Click("Action Gamma"); err != nil {
		t.Fatal(err)
	}
	if acted != "c" || selected != "a" {
		t.Fatal("replacement action used stale item or changed selection")
	}
	items[1].Disabled = true
	tt.Frame()
	acted = ""
	if err := tt.Click("Action Gamma"); err != nil {
		t.Fatal(err)
	}
	row, _ := tt.AccessByRole(ui.RoleListItem, "Gamma")
	tt.ClickAt(row.Bounds.X+4, row.Bounds.Y+row.Bounds.H/2)
	tt.Key(0, ui.KeyEnter)
	if acted != "" || activated != "" || selected != "c" {
		t.Fatalf("disabled item inspection/activation: %q %q %q", acted, selected, activated)
	}
}
