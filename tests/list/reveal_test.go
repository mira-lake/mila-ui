package list_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/list"
)

func TestRevealedActionsKeepRowSelectionAndKeyboardAccess(t *testing.T) {
	var state list.State
	selected, calls := "", 0
	tt := ui.NewTester(func(c *ui.Context) {
		list.List(c, &state, []list.Item{{
			ID: "commit", Title: "Preserve review state",
			Actions: func(c *ui.Context) {
				button.Button(c, "Copy", button.Options{}).Size(40, 24).OnClick(func() { calls++ })
			},
		}}, list.Options{
			Label: "Commits", RevealActions: true, ActionsWidth: 40,
			SelectedID: selected, OnSelect: func(id string) { selected = id },
		}).Width(300)
	}, 360, 160)
	action, ok := tt.AccessByRole(ui.RoleButton, "Copy")
	if !ok || action.Disabled || action.Focusable {
		t.Fatalf("concealed action should remain available in the semantic tree: %+v", action)
	}
	before := action.Bounds
	tt.Move(before.X+before.W/2, before.Y+before.H/2)
	if err := tt.Click("Copy"); err != nil {
		t.Fatal(err)
	}
	action, _ = tt.AccessByRole(ui.RoleButton, "Copy")
	if calls != 1 || selected != "" || action.Bounds != before || !action.Focusable {
		t.Fatal("hover action moved its slot or selected the row")
	}
	row, _ := tt.AccessByRole(ui.RoleListItem, "Preserve review state")
	tt.ClickAt(row.Bounds.X+12, row.Bounds.Y+14)
	if selected != "commit" {
		t.Fatal("hover tracking stole the native row selection")
	}
	tt.Move(350, 150)
	tt.Key(0, ui.KeyTab)
	action, _ = tt.AccessByRole(ui.RoleButton, "Copy")
	row, _ = tt.AccessByRole(ui.RoleListItem, "Preserve review state")
	tt.Key(0, ui.KeySpace)
	if calls != 2 {
		t.Fatalf("native Tab/Space could not activate the row action: calls=%d button=%+v row=%+v", calls, action, row)
	}
}

func TestRevealActionsDisabledRowDoesNotRevealOnHoverAndSnapsUnderReduceMotion(t *testing.T) {
	var state list.State
	itemDisabled := true
	tt := ui.NewTesterWith(func(c *ui.Context) {
		list.List(c, &state, []list.Item{{
			ID: "commit", Title: "Disabled row", Disabled: itemDisabled,
			Actions: func(c *ui.Context) {
				button.Button(c, "Copy", button.Options{Style: button.Style{ReduceMotion: true}}).Size(44, 24)
			},
		}}, list.Options{
			Label: "Commits", RevealActions: true, ActionsWidth: 44,
		}).Width(300)
	}, 360, 140, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	actionPixels := func() ([]byte, ui.Rect) {
		t.Helper()
		action, ok := tt.AccessByRole(ui.RoleButton, "Copy")
		if !ok {
			t.Fatal("missing Copy action")
		}
		b := action.Bounds
		img := tt.Image()
		var pix []byte
		for y := int(b.Y); y < int(b.Y+b.H); y++ {
			pix = append(pix, img.Pix[img.PixOffset(int(b.X), y):img.PixOffset(int(b.X+b.W), y)]...)
		}
		return pix, b
	}

	disabledRest, bounds := actionPixels()
	tt.Move(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	tt.Advance(200 * time.Millisecond)
	disabledHover, _ := actionPixels()
	if !bytes.Equal(disabledRest, disabledHover) || tt.FramePending() {
		t.Fatal("hovering a disabled list row revealed hidden actions")
	}

	// Re-enabling row under ReduceMotion snaps the hovered action visible immediately.
	itemDisabled = false
	tt.Frame()
	enabledHover, afterBounds := actionPixels()
	if bytes.Equal(disabledRest, enabledHover) || afterBounds != bounds || tt.FramePending() {
		t.Fatalf("ReduceMotion hover reveal failed or shifted layout: bounds %+v -> %+v pending=%v",
			bounds, afterBounds, tt.FramePending())
	}
}

func TestStandaloneRowRevealBlocksDirectPressAndAllowsTabAndShiftTab(t *testing.T) {
	calls := 0
	tt := ui.NewTesterWith(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(12).Children(func() {
			ui.Button(c, "Before")
			c.Key("standalone")
			list.Row(c, list.Item{
				ID: "item-1", Title: "Standalone item",
				Actions: func(c *ui.Context) {
					button.Button(c, "Remove", button.Options{Style: button.Style{ReduceMotion: true}}).Size(56, 24).OnClick(func() { calls++ })
				},
			}, list.RowOptions{RevealActions: true, ActionsWidth: 56})
			ui.Button(c, "After")
		})
	}, 360, 180, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	action, ok := tt.AccessByRole(ui.RoleButton, "Remove")
	if !ok {
		t.Fatal("missing standalone row action")
	}
	b := action.Bounds
	cx, cy := b.X+b.W/2, b.Y+b.H/2

	// Direct unhovered press on the concealed action slot must not fire OnClick.
	tt.Press(cx, cy)
	tt.Release(cx, cy)
	if calls != 0 {
		t.Fatalf("direct unhovered press fired concealed standalone row action: calls=%d", calls)
	}
	// Moving pointer away restores resting concealed state; Tab enters forward.
	tt.Move(350, 170)
	tt.Key(0, ui.KeyTab) // Before
	tt.Key(0, ui.KeyTab) // Remove
	if !tt.Focused("Remove") {
		t.Fatal("forward Tab skipped standalone row action")
	}
	tt.Key(0, ui.KeyEnter)
	if calls != 1 {
		t.Fatalf("forward Tab + Enter did not activate standalone row action: calls=%d", calls)
	}

	// Tab to After, then Shift+Tab reaches Remove again.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("Tab did not leave standalone row action")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Remove") {
		t.Fatal("Shift+Tab skipped standalone row action")
	}
	tt.Key(0, ui.KeySpace)
	if calls != 2 {
		t.Fatalf("Shift+Tab + Space did not activate standalone row action: calls=%d", calls)
	}

	// Hovering first reveals the action so subsequent click activates it cleanly.
	tt.Key(0, ui.KeyTab) // After (clears focus within row)
	tt.Move(cx, cy)
	if err := tt.Click("Remove"); err != nil {
		t.Fatal(err)
	}
	if calls != 3 {
		t.Fatalf("hovered click did not activate standalone row action: calls=%d", calls)
	}
}
