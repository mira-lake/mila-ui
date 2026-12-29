package list_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestReplacementAtSelectedIndexHonorsCaller(t *testing.T) {
	var state list.State
	itemsSig := ui.NewSignalFunc([]list.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}, nil)
	selectedSig := ui.NewSignal("a")
	activated := ""
	h := testkit.New(t, func() {
		list.List(&state, itemsSig, list.Options{
			SelectedID: selectedSig.Get,
			OnActivate: func(id string) { activated = id },
		}).Style(s.Width(300))
	}, testkit.WithSize(320, 100))
	// Replace the selected object with another ID at the same numeric index.
	itemsSig.Set([]list.Item{{ID: "c", Title: "Gamma"}, {ID: "b", Title: "Beta"}})
	selectedSig.Set("c")
	for range 3 {
		h.Frame()
		row, ok := h.AccessByRole(ui.RoleListItem, "Gamma")
		if !ok || !row.Selected {
			t.Fatalf("replacement lost host selection: %+v", row)
		}
	}
	// Removing the chosen ID without a new choice must not inspect a neighbor.
	itemsSig.Set([]list.Item{{ID: "b", Title: "Beta"}})
	h.Frame()
	row := h.MustAccessByRole(ui.RoleListItem, "Beta")
	if row.Selected || selectedSig.Peek() != "c" {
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
			itemsSig := ui.NewSignalFunc([]list.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}, {ID: "c", Title: "Gamma"}}, nil)
			selectedSig := ui.NewSignal("a")
			activated := ""
			h := testkit.New(t, func() {
				list.List(&state, itemsSig, list.Options{
					Label:      prop.Str("Records"),
					SelectedID: selectedSig.Get,
					OnSelect:   func(id string) { selectedSig.Set(id) },
					OnActivate: func(id string) { activated = id },
				}).Style(s.Width(300))
			}, testkit.WithSize(320, 120))
			h.Key(0, ui.KeyTab) // Focus the list itself.
			if !h.Focused("Records") {
				t.Fatal("native list did not take focus")
			}
			itemsSig.Set([]list.Item{{ID: "d", Title: "Delta"}, {ID: "b", Title: "Beta"}, tc.oldItem})
			selectedSig.Set("d")
			h.Key(0, tc.key) // No intervening frame after changing the source and choice.
			if selectedSig.Peek() != tc.wantID || activated != tc.wantOpen {
				t.Fatalf("native input ignored host-selected Delta: selected=%q activated=%q", selectedSig.Peek(), activated)
			}
			row, ok := h.AccessByRole(ui.RoleListItem, tc.wantTitle)
			if !ok || !row.Selected || !row.Focused {
				t.Fatalf("active accessible row did not follow caller selection: %+v", row)
			}
		})
	}
}

func TestRevealHiddenTargetTracksIDUntilExpansion(t *testing.T) {
	var state list.State
	items := numberedItems(30)
	itemsSig := ui.NewSignalFunc(items, nil)
	expanded := ui.NewSignal(false)
	h := testkit.New(t, func() {
		list.List(&state, itemsSig, list.Options{Limit: func() int { return 2 }, Expanded: expanded.Get}).
			Style(s.Width(300), s.Height(84))
	}, testkit.WithSize(320, 100))
	state.Reveal(items[25].ID)
	h.Frame()
	reordered := append([]list.Item(nil), items...)
	reordered[25], reordered[15] = reordered[15], reordered[25]
	itemsSig.Set(reordered)
	expanded.Set(true)
	h.Frame()
	row, ok := h.AccessByRole(ui.RoleListItem, reordered[15].Title)
	if !ok || row.Bounds.Y < 0 || row.Bounds.Y+row.Bounds.H > 84 {
		t.Fatalf("hidden reveal did not follow ID: %+v", row)
	}
}

func TestRevealAcrossHiddenMountAndReplacement(t *testing.T) {
	var state list.State
	items := numberedItems(30)
	itemsSig := ui.NewSignalFunc(items, nil)
	show := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Hidden(func() bool { return !show.Get() }).Children(func() {
			list.List(&state, itemsSig, list.Options{}).Style(s.Width(300), s.Height(84))
		})
	}, testkit.WithSize(320, 100))
	show.Set(false)
	h.Frame()
	state.Reveal(items[25].ID)
	h.Frame()
	reordered := append([]list.Item(nil), items...)
	reordered[25], reordered[15] = reordered[15], reordered[25]
	itemsSig.Set(reordered)
	h.Frame()
	show.Set(true)
	h.Frame()
	row, ok := h.AccessByRole(ui.RoleListItem, reordered[15].Title)
	if !ok || row.Bounds.Y < 0 || row.Bounds.Y+row.Bounds.H > 84 {
		t.Fatalf("hidden mount reveal did not follow ID: %+v", row)
	}
}

func TestRevealMissingIDCancelsBeforeRestoration(t *testing.T) {
	var state list.State
	items := numberedItems(30)
	itemsSig := ui.NewSignalFunc(items, nil)
	expanded := ui.NewSignal(false)
	h := testkit.New(t, func() {
		list.List(&state, itemsSig, list.Options{Limit: func() int { return 2 }, Expanded: expanded.Get}).
			Style(s.Width(300), s.Height(84))
	}, testkit.WithSize(320, 100))
	state.Reveal("25")
	h.Frame()
	replaced := append([]list.Item(nil), items...)
	replaced[25] = list.Item{ID: "replacement", Title: "Replacement"}
	itemsSig.Set(replaced)
	h.Frame() // The requested ID is no longer supplied.
	itemsSig.Set(items)
	expanded.Set(true)
	h.Frame()
	first, ok := h.AccessByRole(ui.RoleListItem, "Record 0")
	if !ok || first.Bounds.Y != 0 {
		t.Fatalf("cancelled request scrolled when ID returned: %+v", first)
	}
}

func TestRevealRequestedAsMountHides(t *testing.T) {
	var state list.State
	var other ui.Element
	items := numberedItems(30)
	itemsSig := ui.NewSignalFunc(items, nil)
	show := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Hidden(func() bool { return !show.Get() }).Children(func() {
			list.List(&state, itemsSig, list.Options{}).Style(s.Width(300), s.Height(84))
		})
		other = ui.Button("Other").Style(s.Position(s.Absolute))
	}, testkit.WithSize(320, 100))
	// The old committed viewport contains the target, but this frame hides it.
	show.Set(false)
	other.Focus()
	state.Reveal("0")
	h.Frame()
	reordered := append([]list.Item(nil), items...)
	reordered[0], reordered[25] = reordered[25], reordered[0]
	itemsSig.Set(reordered)
	h.Frame()
	show.Set(true)
	h.Frame()
	row, ok := h.AccessByRole(ui.RoleListItem, "Record 0")
	if !ok || row.Bounds.Y < 0 || row.Bounds.Y+row.Bounds.H > 84 {
		t.Fatalf("request was acknowledged by the pre-hide viewport: %+v", row)
	}
}

func TestMissingRevealReplacesHiddenIndexRequest(t *testing.T) {
	for _, id := range []string{"absent", ""} {
		t.Run(fmt.Sprintf("id=%q", id), func(t *testing.T) {
			var state list.State
			items := numberedItems(30)
			show := ui.NewSignal(true)
			h := testkit.New(t, func() {
				ui.Column().Hidden(func() bool { return !show.Get() }).Children(func() {
					list.List(&state, items, list.Options{}).Style(s.Width(300), s.Height(84))
				})
			}, testkit.WithSize(320, 100))
			show.Set(false)
			h.Frame()
			state.Reveal("25")
			h.Frame()
			state.Reveal(id)
			h.Frame()
			show.Set(true)
			h.Frame()
			first, ok := h.AccessByRole(ui.RoleListItem, "Record 0")
			if !ok || first.Bounds.Y != 0 {
				t.Fatalf("missing request left the previous index pending: %+v", first)
			}
		})
	}
}

func TestCollapsedRevealReplacesHiddenIndexRequest(t *testing.T) {
	var state list.State
	items := numberedItems(30)
	show := ui.NewSignal(true)
	expanded := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Hidden(func() bool { return !show.Get() }).Children(func() {
			list.List(&state, items, list.Options{Limit: func() int { return 10 }, Expanded: expanded.Get}).
				Style(s.Width(300), s.Height(112))
		})
	}, testkit.WithSize(320, 120))
	show.Set(false)
	state.Reveal("7")
	h.Frame()
	state.Reveal("25")
	show.Set(true)
	expanded.Set(false)
	h.Frame()
	first, ok := h.AccessByRole(ui.RoleListItem, "Record 0")
	if !ok || first.Bounds.Y != 0 || first.Bounds.H != 28 {
		t.Fatalf("superseded Reveal scrolled the collapsed viewport: %+v", first)
	}
	expanded.Set(true)
	h.Frame()
	target, ok := h.AccessByRole(ui.RoleListItem, "Record 25")
	if !ok || target.Offscreen || target.Bounds.H != 28 {
		t.Fatalf("replacement Reveal was lost on expansion: %+v", target)
	}
}

func TestReplacementCallbacksAndDisabledSlots(t *testing.T) {
	var state list.State
	selectedSig := ui.NewSignal("a")
	activated, acted := "", ""
	alphaTitle := ui.NewSignal("Alpha")
	betaTitle := ui.NewSignal("Beta")
	gammaTitle := ui.NewSignal("Gamma")
	makeItem := func(id string, titleSig *ui.Signal[string]) list.Item {
		return list.Item{
			ID:      id,
			Title:   titleSig.Peek(),
			Context: "Context " + titleSig.Peek(),
			Actions: func() {
				button.Button(func() string { return "Action " + titleSig.Get() }, button.Options{}).
					OnClick(func() { acted = id })
			},
		}
	}
	itemsSig := ui.NewSignalFunc([]list.Item{makeItem("a", alphaTitle), makeItem("b", betaTitle)}, nil)
	h := testkit.New(t, func() {
		list.List(&state, itemsSig, list.Options{
			SelectedID:   selectedSig.Get,
			ActionsWidth: 100,
			OnSelect:     func(id string) { selectedSig.Set(id) },
			OnActivate:   func(id string) { activated = id },
		}).Style(s.Width(400))
	}, testkit.WithSize(420, 100))
	h.MustClick("Action Alpha")
	alphaTitle.Set("Alpha revised")
	betaTitle.Set("Beta revised")
	itemsSig.Set([]list.Item{makeItem("b", betaTitle), makeItem("a", alphaTitle)})
	h.Key(0, ui.KeySpace) // Deliver input during the same turn that replaces the source.
	if !h.Focused("Action Alpha revised") {
		t.Fatal("action focus did not follow retained ID")
	}
	if acted != "a" || selectedSig.Peek() != "a" || activated != "" {
		t.Fatalf("reordered action used another row: %q %q %q", acted, selectedSig.Peek(), activated)
	}
	next := append([]list.Item(nil), itemsSig.Peek()...)
	next[1] = makeItem("c", gammaTitle)
	itemsSig.Set(next)
	acted = ""
	h.Key(0, ui.KeySpace)
	if acted != "" || h.Focused("Action Gamma") {
		t.Fatal("removed action passed focus or input to its replacement")
	}
	h.MustClick("Action Gamma")
	if acted != "c" || selectedSig.Peek() != "a" {
		t.Fatal("replacement action used stale item or changed selection")
	}
	disNext := append([]list.Item(nil), itemsSig.Peek()...)
	disNext[1].Disabled = true
	itemsSig.Set(disNext)
	h.Frame()
	acted = ""
	h.MustClick("Action Gamma")
	row := h.MustAccessByRole(ui.RoleListItem, "Gamma")
	h.ClickAt(ui.Point{X: row.Bounds.X + 4, Y: row.Bounds.Y + row.Bounds.H/2})
	h.Key(0, ui.KeyEnter)
	if acted != "" || activated != "" || selectedSig.Peek() != "c" {
		t.Fatalf("disabled item inspection/activation: %q %q %q", acted, selectedSig.Peek(), activated)
	}
}

func TestDisabledRowAfterHostRecovery(t *testing.T) {
	off := ui.NewSignal(true)
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Disabled(off).Children(func() {
			list.Row(list.Item{ID: "a", Title: "Alpha", Disabled: true, Actions: func() { ui.Button("Run").OnClick(func() { calls++ }) }}, list.RowOptions{ActionsWidth: 100}).Style(s.Width(400))
		})
	}, testkit.WithSize(420, 100))
	h.SettleFrames(3)
	p := h.MustAccessByRole(ui.RoleButton, "Run").Bounds.Center()
	off.Set(false)
	ui.Flush()
	h.ClickAt(p)
	if calls != 0 {
		t.Fatal("disabled action ran during host recovery")
	}
}

func TestActionsRecoverAfterMove(t *testing.T) {
	for _, gesture := range []string{"pointer", "space", "held space", "outside", "modified"} {
		t.Run(gesture, func(t *testing.T) {
			var state list.State
			var acted int
			modified := false
			alpha := func(version int) list.Item {
				return list.Item{ID: "a", Title: "Alpha", Actions: func() { ui.Button("Run").OnClick(func() { acted = version }) }}
			}
			beta := list.Item{ID: "b", Title: "Beta"}
			items := ui.NewSignalFunc([]list.Item{alpha(1), beta}, nil)
			h := testkit.New(t, func() {
				ui.Column().OnKey(func(k ui.KeyEvent) bool {
					if k.Key == ui.KeyEnter && k.Mods == ui.Cmd {
						modified = true
						return true
					}
					return false
				}).Children(func() {
					list.List(&state, items, list.Options{ActionsWidth: 100, RevealActions: gesture == "pointer" || gesture == "space"}).Style(s.Width(400))
				})
			}, testkit.WithSize(420, 140))
			p := h.MustAccessByRole(ui.RoleButton, "Run").Bounds.Center()
			h.MoveTo(p)
			h.SettleFrames(10)
			h.MustClick("Run")
			if acted != 1 {
				t.Fatal("initial action failed")
			}
			switch gesture {
			case "pointer":
				h.Press(p, 0)
			case "space", "held space":
				h.KeyPress(0, ui.KeySpace)
			case "outside":
				h.Press(p, 0)
				outside := ui.Point{X: 40, Y: p.Y}
				h.MoveTo(outside)
				h.Release(outside)
			}
			items.Set([]list.Item{beta, alpha(2)})
			ui.Flush()
			switch gesture {
			case "pointer":
				h.Release(p)
			case "space", "held space":
				h.KeyRelease(0, ui.KeySpace)
			case "modified":
				h.Key(ui.Cmd, ui.KeyEnter)
				if !modified {
					t.Fatal("modified Enter did not reach the host")
				}
			}
			h.MoveTo(ui.Point{X: 410, Y: 130})
			h.SettleFrames(10)
			acted = 0
			if gesture == "pointer" {
				h.MoveTo(h.MustAccessByRole(ui.RoleButton, "Run").Bounds.Center())
				h.SettleFrames(10)
				h.MustClick("Run")
			} else {
				h.Key(0, ui.KeySpace)
			}
			if acted != 2 {
				t.Fatalf("action after move = %d, focused=%v disabled=%v", acted, h.Focused("Run"), h.MustAccessByRole(ui.RoleButton, "Run").Disabled)
			}
		})
	}
}

func TestConsecutiveMoveUp(t *testing.T) {
	var state list.State
	items := ui.NewSignalFunc([]list.Item(nil), nil)
	moves := 0
	move := func() {
		next := append([]list.Item(nil), items.Peek()...)
		for i, item := range next {
			if item.ID == "c" && i > 0 {
				next[i-1], next[i] = next[i], next[i-1]
				items.Set(next)
				moves++
				return
			}
		}
	}
	items.Set([]list.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}, {ID: "c", Title: "Gamma", Actions: func() { ui.Button("Up").OnClick(move) }}})
	h := testkit.New(t, func() { list.List(&state, items, list.Options{ActionsWidth: 100}).Style(s.Width(400)) }, testkit.WithSize(420, 210))
	h.MustFocus("Up")
	for want := 1; want <= 2; want++ {
		h.Key(0, ui.KeyEnter)
		if moves != want {
			t.Fatalf("Enter %d: moved %d times", want, moves)
		}
	}
}

func TestActionRefreshWithoutPaint(t *testing.T) {
	var state list.State
	alpha := func(label string) list.Item {
		return list.Item{ID: "a", Title: "Alpha", Actions: func() { ui.Button(label) }}
	}
	beta := list.Item{ID: "b", Title: "Beta"}
	opacity := ui.NewSignal(float32(1))
	items := ui.NewSignalFunc([]list.Item{alpha("Original"), beta}, nil)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Opacity(opacity.Get)).Children(func() {
			list.List(&state, items, list.Options{ActionsWidth: 100}).Style(s.Width(400))
		})
	}, testkit.WithSize(420, 140))
	h.MustFocus("Original")
	opacity.Set(0)
	items.Set([]list.Item{beta, alpha("Updated")})
	h.SettleFrames(4)
	h.MustAccessByRole(ui.RoleButton, "Updated")
}
