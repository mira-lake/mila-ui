package list_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/list"
)

func TestRevealedActionsKeepRowSelectionAndKeyboardAccess(t *testing.T) {
	var state list.State
	selectedSig := ui.NewSignal("")
	calls := 0
	items := []list.Item{{
		ID: "commit", Title: "Preserve review state",
		Actions: func() {
			button.Button("Copy", button.Options{}).Style(s.Width(40), s.Height(24)).OnClick(func() { calls++ })
		},
	}}
	h := testkit.New(t, func() {
		list.List(&state, items, list.Options{
			Label:          "Commits",
			RevealActions:  true,
			ActionsWidth:   40,
			SelectedIDFunc: selectedSig.Get,
			OnSelect:       func(id string) { selectedSig.Set(id) },
		}).Style(s.Width(300))
	}, testkit.WithSize(360, 160))
	action, ok := h.AccessByRole(ui.RoleButton, "Copy")
	if !ok || action.Disabled || action.Focusable {
		t.Fatalf("concealed action should remain available in the semantic tree: %+v", action)
	}
	before := action.Bounds
	h.MoveTo(ui.Point{X: before.X + before.W/2, Y: before.Y + before.H/2})
	h.MustClick("Copy")
	action, _ = h.AccessByRole(ui.RoleButton, "Copy")
	if calls != 1 || selectedSig.Peek() != "" || action.Bounds != before || !action.Focusable {
		t.Fatalf("hover action moved its slot or selected the row: calls=%d selected=%q bounds=%+v focusable=%v", calls, selectedSig.Peek(), action.Bounds, action.Focusable)
	}
	row := h.MustAccessByRole(ui.RoleListItem, "Preserve review state")
	h.ClickAt(ui.Point{X: row.Bounds.X + 12, Y: row.Bounds.Y + 14})
	if selectedSig.Peek() != "commit" {
		t.Fatal("hover tracking stole the native row selection")
	}
	h.MoveTo(ui.Point{X: 350, Y: 150})
	h.Key(0, ui.KeyTab)
	action, _ = h.AccessByRole(ui.RoleButton, "Copy")
	row, _ = h.AccessByRole(ui.RoleListItem, "Preserve review state")
	h.Key(0, ui.KeySpace)
	if calls != 2 {
		t.Fatalf("native Tab/Space could not activate the row action: calls=%d button=%+v row=%+v", calls, action, row)
	}
}

func TestRevealActionsDisabledRowDoesNotRevealOnHoverAndSnapsUnderReduceMotion(t *testing.T) {
	var state list.State
	itemDisabled := ui.NewSignal(true)
	itemsFn := func() []list.Item {
		return []list.Item{{
			ID: "commit", Title: "Disabled row", Disabled: itemDisabled.Get(),
			Actions: func() {
				button.Button("Copy", button.Options{Style: button.Style{ReduceMotion: true}}).Style(s.Width(44), s.Height(24))
			},
		}}
	}
	h := testkit.New(t, func() {
		list.List(&state, itemsFn, list.Options{
			Label:         "Commits",
			RevealActions: true,
			ActionsWidth:  44,
		}).Style(s.Width(300))
	}, testkit.WithSize(360, 140), testkit.WithReduceMotion(true))

	actionPixels := func() ([]byte, ui.Rect) {
		t.Helper()
		action := h.MustAccessByRole(ui.RoleButton, "Copy")
		b := action.Bounds
		img := h.Image()
		var pix []byte
		for y := int(b.Y); y < int(b.Y+b.H); y++ {
			pix = append(pix, img.Pix[img.PixOffset(int(b.X), y):img.PixOffset(int(b.X+b.W), y)]...)
		}
		return pix, b
	}

	disabledRest, bounds := actionPixels()
	h.MoveTo(ui.Point{X: bounds.X + bounds.W/2, Y: bounds.Y + bounds.H/2})
	h.Advance(200 * time.Millisecond)
	disabledHover, _ := actionPixels()
	if !bytes.Equal(disabledRest, disabledHover) || h.FrameRequested() || h.Animating() {
		t.Fatal("hovering a disabled list row revealed hidden actions")
	}

	// Re-enabling row under ReduceMotion snaps the hovered action visible immediately.
	itemDisabled.Set(false)
	h.Frame()
	enabledHover, afterBounds := actionPixels()
	if bytes.Equal(disabledRest, enabledHover) || afterBounds != bounds || h.FrameRequested() || h.Animating() {
		t.Fatalf("ReduceMotion hover reveal failed or shifted layout: bounds %+v -> %+v pending=%v animating=%v",
			bounds, afterBounds, h.FrameRequested(), h.Animating())
	}
}

func TestStandaloneRowRevealBlocksDirectPressAndAllowsTabAndShiftTab(t *testing.T) {
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			ui.Button("Before")
			list.Row(list.Item{
				ID: "item-1", Title: "Standalone item",
				Actions: func() {
					button.Button("Remove", button.Options{Style: button.Style{ReduceMotion: true}}).
						Style(s.Width(56), s.Height(24)).
						OnClick(func() { calls++ })
				},
			}, list.RowOptions{RevealActions: true, ActionsWidth: 56})
			ui.Button("After")
		})
	}, testkit.WithSize(360, 180), testkit.WithReduceMotion(true))

	action := h.MustAccessByRole(ui.RoleButton, "Remove")
	b := action.Bounds
	p := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}

	// Direct unhovered press on the concealed action slot must not fire OnClick.
	h.Press(p, 0)
	h.Release(p)
	if calls != 0 {
		t.Fatalf("direct unhovered press fired concealed standalone row action: calls=%d", calls)
	}
	// Moving pointer away restores resting concealed state; Tab enters forward.
	h.MoveTo(ui.Point{X: 350, Y: 170})
	h.Key(0, ui.KeyTab) // Before
	h.Key(0, ui.KeyTab) // Remove
	if !h.Focused("Remove") {
		t.Fatal("forward Tab skipped standalone row action")
	}
	h.Key(0, ui.KeyEnter)
	if calls != 1 {
		t.Fatalf("forward Tab + Enter did not activate standalone row action: calls=%d", calls)
	}

	// Tab to After, then Shift+Tab reaches Remove again.
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Fatal("Tab did not leave standalone row action")
	}
	h.Key(ui.Shift, ui.KeyTab)
	if !h.Focused("Remove") {
		t.Fatal("Shift+Tab skipped standalone row action")
	}
	h.Key(0, ui.KeySpace)
	if calls != 2 {
		t.Fatalf("Shift+Tab + Space did not activate standalone row action: calls=%d", calls)
	}

	// Hovering first reveals the action so subsequent click activates it cleanly.
	h.Key(0, ui.KeyTab) // After (clears focus within row)
	h.MoveTo(p)
	h.MustClick("Remove")
	if calls != 3 {
		t.Fatalf("hovered click did not activate standalone row action: calls=%d", calls)
	}
}
