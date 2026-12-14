package card_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToolCallRowPlanCacheInvarianceAndRepeatFrames(t *testing.T) {
	open := ui.NewSignal(false)
	cardW := ui.NewSignal[float32](480)
	name := ui.NewSignal("Read File")
	status := ui.NewSignal("Running")
	compactStatus := "Run"
	elapsed := "1.2s"
	groupState := card.NewToolGroupState()
	groupName := ui.NewSignal("Workspace Checks")
	fontSize := ui.NewSignal[float32](14)
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	themeSig := ui.NewSignal(func() *ui.Theme {
		th := *appearance.Theme
		th.FontSize = 14
		return &th
	}())

	h := testkit.New(t, func() {
		ui.Current().DisableAnimations()
		ui.Themed(themeSig).Children(func() {
			ui.Column().Style(s.Width(cardW.Get), s.Gap(8)).Children(func() {
				card.ToolCall(open, card.ToolCallOptions{
					Name:          name.Get,
					Summary:       prop.Str("ui/card/tool_call_layout.go"),
					Status:        status.Get,
					CompactStatus: prop.Str(compactStatus),
					Elapsed:       prop.Str(elapsed),
					Icon:          icons.File(),
					Busy:          prop.True,
					DiffStats:     func() *card.ToolCallDiffStats { return &card.ToolCallDiffStats{Added: 12, Deleted: 4} },
					Detail:        func() { ui.Text("body") },
				})
				card.ToolGroup(groupState, card.ToolGroupOptions{
					Header: card.ToolCallOptions{
						Name:    groupName.Get,
						Summary: prop.Str("2 calls"),
						Status:  prop.Str("Done"),
						Icon:    icons.Layers(),
					},
					Rows: func() { ui.Text("row") },
				})
			})
		})
	}, testkit.WithSize(560, 260), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester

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

	cardW.Set(240)
	tt.Frame()
	tt.Frame()
	callNarrow, ok := tt.AccessByRole(ui.RoleDisclosure, "Read File ui/card/tool_call_layout.go Running 1.2s")
	if !ok || callNarrow.Bounds.W >= call1.Bounds.W {
		t.Fatalf("expected narrower width after resize: wide=%+v narrow=%+v", call1.Bounds, callNarrow.Bounds)
	}

	cardW.Set(480)
	name.Set("Execute Very Long Command")
	groupName.Set("Extended Verification Suite")
	status.Set("Waiting for confirmation")
	fontSize.Set(18)
	th := *appearance.Theme
	th.FontSize = fontSize.Peek()
	themeSig.Set(&th)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Execute Very Long Command ui/card/tool_call_layout.go Waiting for confirmation 1.2s"); !ok {
		t.Fatal("expected updated tool call label after text/font change")
	}
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Extended Verification Suite 2 calls Done"); !ok {
		t.Fatal("expected updated tool group label after text/font change")
	}
}
