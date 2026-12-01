package card_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToolCallRowPlanCacheInvarianceAndRepeatFrames(t *testing.T) {
	open := false
	cardW := float32(480)
	name := "Read File"
	status := "Running"
	compactStatus := "Run"
	elapsed := "1.2s"
	var groupState card.ToolGroupState
	groupName := "Workspace Checks"
	fontSize := float32(14)
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	tt := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		tTheme := *appearance.Theme
		tTheme.FontSize = fontSize
		c.SetTheme(&tTheme)
		ui.Column(c).Width(cardW).Gap(8).Children(func() {
			card.ToolCall(c.Key("call"), &open, card.ToolCallOptions{
				Name:          name,
				Summary:       "ui/card/tool_call_layout.go",
				Status:        status,
				CompactStatus: compactStatus,
				Elapsed:       elapsed,
				Icon:          icons.File(),
				Busy:          true,
				DiffStats:     &card.ToolCallDiffStats{Added: 12, Deleted: 4},
				Detail:        func() { ui.Text(c, "body") },
			})
			card.ToolGroup(c.Key("group"), &groupState, card.ToolGroupOptions{
				Header: card.ToolCallOptions{
					Name:    groupName,
					Summary: "2 calls",
					Status:  "Done",
					Icon:    icons.Layers(),
				},
				Rows: func() { ui.Text(c, "row") },
			})
		})
	}, 560, 260)

	tt.Frame()
	tt.Frame()

	call1, ok := tt.AccessByRole(ui.RoleDisclosure, "Read File ui/card/tool_call_layout.go Running 1.2s")
	if !ok {
		t.Fatal("expected initial tool call disclosure button")
	}
	group1, ok := tt.AccessByRole(ui.RoleDisclosure, "Workspace Checks 2 calls Done")
	if !ok {
		t.Fatal("expected initial tool group disclosure button")
	}

	// Repeat frames at identical inputs must keep bounds stable.
	for range 5 {
		tt.Advance(16 * time.Millisecond)
	}
	callRepeat, ok := tt.AccessByRole(ui.RoleDisclosure, "Read File ui/card/tool_call_layout.go Running 1.2s")
	if !ok || callRepeat.Bounds != call1.Bounds {
		t.Fatalf("repeat frame shifted tool call bounds: %+v -> %+v", call1.Bounds, callRepeat.Bounds)
	}
	groupRepeat, ok := tt.AccessByRole(ui.RoleDisclosure, "Workspace Checks 2 calls Done")
	if !ok || groupRepeat.Bounds != group1.Bounds {
		t.Fatalf("repeat frame shifted tool group bounds: %+v -> %+v", group1.Bounds, groupRepeat.Bounds)
	}

	// Narrowing width must invalidate the cached row plan and update bounds.
	cardW = 240
	tt.Frame()
	tt.Frame()
	callNarrow, ok := tt.AccessByRole(ui.RoleDisclosure, "Read File ui/card/tool_call_layout.go Running 1.2s")
	if !ok || callNarrow.Bounds.W >= call1.Bounds.W {
		t.Fatalf("expected narrower width after resize: wide=%+v narrow=%+v", call1.Bounds, callNarrow.Bounds)
	}

	// Changing text and font scale must invalidate caches cleanly.
	cardW = 480
	name = "Execute Very Long Command"
	groupName = "Extended Verification Suite"
	status = "Waiting for confirmation"
	fontSize = 18
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Execute Very Long Command ui/card/tool_call_layout.go Waiting for confirmation 1.2s"); !ok {
		t.Fatal("expected updated tool call label after text/font change")
	}
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Extended Verification Suite 2 calls Done"); !ok {
		t.Fatal("expected updated tool group label after text/font change")
	}
}
