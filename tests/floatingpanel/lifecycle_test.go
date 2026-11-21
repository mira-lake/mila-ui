package floatingpanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
)

func TestFreshOpenDraftWaitsForCurrentSource(t *testing.T) {
	for _, previouslyBound := range []bool{false, true} {
		name := "first binding"
		if previouslyBound {
			name = "new source after previous binding"
		}
		t.Run(name, func(t *testing.T) {
			var state floatingpanel.State
			source := floatingpanel.Source{ID: "next", Revision: 1, Value: "Host value"}
			if previouslyBound {
				state.OpenDraft(nil, floatingpanel.Source{ID: "previous", Revision: 1, Value: "Previous value"})
				state.Close()
			}
			state.Open(nil)
			if token := state.DraftToken(); token.Valid() {
				t.Error("Open exposed a token for a source that has not been bound to this session")
			}
			if state.ReplaceDraft("previous", "Stale helper") {
				t.Error("fresh Open accepted a replacement for the previous source")
			}
			state.SetDraft("Pre-filled draft")
			tt := ui.NewTester(func(c *ui.Context) {
				floatingpanel.TextPanel(c, &state, source, floatingpanel.TextPanelOptions{
					PanelOptions: floatingpanel.PanelOptions{Title: "Edit", ReduceMotion: true}, Label: "Name",
				})
			}, 480, 320)
			if !state.IsOpen() || state.Draft() != "Pre-filled draft" || state.Source() != source {
				t.Fatalf("fresh TextPanel should bind the new source and keep SetDraft: open=%v draft=%q source=%+v", state.IsOpen(), state.Draft(), state.Source())
			}
			token := state.DraftToken()
			if !token.Valid() || !state.ReplaceDraftForToken(token, "Fresh helper") {
				t.Fatal("bound session did not issue a usable draft token")
			}
			tt.Frame()
			if state.Draft() != "Fresh helper" {
				t.Fatalf("matching token update was lost: %q", state.Draft())
			}
		})
	}
}

func TestPanelCloseNotificationSurvivesReopenBetweenBuilds(t *testing.T) {
	var state floatingpanel.State
	closed := 0
	tt := ui.NewTester(func(c *ui.Context) {
		floatingpanel.Panel(c, &state, floatingpanel.PanelOptions{
			Title: "Editor", ReduceMotion: true, OnClose: func() { closed++ },
		}, func() { ui.Button(c, "Inside").AutoFocus() }, nil)
	}, 480, 320)
	state.Open(nil)
	tt.Frame()
	state.Close()
	state.Open(nil)
	tt.Frame()
	if closed != 1 || !state.IsOpen() || !tt.Focused("Inside") {
		t.Fatalf("close followed by reopen: close callbacks=%d open=%v focus inside=%v", closed, state.IsOpen(), tt.Focused("Inside"))
	}
	tt.Key(0, ui.KeyEscape)
	if closed != 2 || state.IsOpen() {
		t.Fatalf("second session: close callbacks=%d open=%v", closed, state.IsOpen())
	}
}

func TestPanelReturnsFocusWhenAnchorIsDisabled(t *testing.T) {
	var state floatingpanel.State
	var anchor, fallback ui.Handle
	disabled := false
	tt := ui.NewTester(func(c *ui.Context) {
		floatingpanel.Trigger(c.Key("anchor"), &state, "Open", floatingpanel.TriggerOptions{Anchor: &anchor}).Disabled(disabled)
		ui.Button(c.Key("fallback"), "Fallback").Bind(&fallback)
		floatingpanel.Panel(c.Key("editor"), &state, floatingpanel.PanelOptions{
			Title: "Editor", ReduceMotion: true, FallbackFocus: &fallback,
		}, func() { ui.Button(c, "Inside").AutoFocus() }, nil)
	}, 480, 320)
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	disabled = true
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if state.IsOpen() || !tt.Focused("Fallback") {
		t.Fatalf("disabled anchor blocked fallback focus: open=%v fallback focus=%v", state.IsOpen(), tt.Focused("Fallback"))
	}
	disabled = false
	tt.Frame()
	if !tt.Focused("Fallback") {
		t.Fatal("re-enabled anchor stole focus")
	}
}

func TestPanelAnchorsToInlineStartAndEndInRTL(t *testing.T) {
	var state floatingpanel.State
	var anchor ui.Handle
	placement := floatingpanel.PlacementBelow
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Children(func() {
			ui.Button(c, "Open").Absolute().Left(360).Top(28).Size(100, 34).Bind(&anchor)
			floatingpanel.Panel(c, &state, floatingpanel.PanelOptions{
				Title: "Editor", Width: 220, Placement: placement, ReduceMotion: true,
			}, func() { ui.Text(c, "Contents") }, nil)
		})
	}, 860, 400)
	tt.SetDirection(ui.RightToLeft)
	a, ok := tt.Access("Open")
	if !ok {
		t.Fatal("missing opener before mounting the modal")
	}
	state.Open(&anchor)
	tt.Frame()
	p, ok := tt.AccessByRole(ui.RoleDialog, "Editor")
	if !ok || p.Bounds.X+p.Bounds.W != a.Bounds.X+a.Bounds.W {
		t.Errorf("below placement should align inline-start edges in RTL: panel=%+v anchor=%+v", p.Bounds, a.Bounds)
	}
	placement = floatingpanel.PlacementRight
	tt.Frame()
	p, ok = tt.AccessByRole(ui.RoleDialog, "Editor")
	if !ok || p.Bounds.X+p.Bounds.W > a.Bounds.X-7 {
		t.Errorf("trailing placement should use the left side in RTL: panel=%+v anchor=%+v", p.Bounds, a.Bounds)
	}
}

func TestTextPanelFooterRemainsReachableDuringNarrowResize(t *testing.T) {
	f, tt := newRenameFixture(false)
	if err := tt.Click("Rename session"); err != nil {
		t.Fatal(err)
	}
	tt.SetSize(118, 290)
	dialog, ok := tt.AccessByRole(ui.RoleDialog, "Rename session")
	if !ok || dialog.Bounds.X < 11.5 || dialog.Bounds.X+dialog.Bounds.W > 106.5 {
		t.Fatalf("dialog did not fit the resized window: %+v", dialog)
	}
	for _, label := range []string{"Save", "Cancel"} {
		btn, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok || btn.Offscreen || btn.Bounds.X < dialog.Bounds.X || btn.Bounds.X+btn.Bounds.W > dialog.Bounds.X+dialog.Bounds.W {
			t.Errorf("%s clipped by resized dialog: button=%+v dialog=%+v", label, btn.Bounds, dialog.Bounds)
		}
	}
	if err := tt.Click("Cancel"); err != nil || f.state.IsOpen() {
		t.Fatalf("resized Cancel did not close panel: click error=%v open=%v", err, f.state.IsOpen())
	}
}

func TestReopenedPanelDoesNotReuseUnmountedAnchorBounds(t *testing.T) {
	var state floatingpanel.State
	var anchor ui.Handle
	mounted := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Children(func() {
			if mounted {
				ui.Button(c, "Open").Absolute().Left(28).Top(36).Size(100, 34).Bind(&anchor)
			}
			floatingpanel.Panel(c.Key("panel"), &state, floatingpanel.PanelOptions{
				Title: "Editor", Width: 220, ReduceMotion: true,
			}, func() { ui.Text(c, "Contents") }, nil)
		})
	}, 600, 400)
	state.Open(&anchor)
	tt.Frame()
	first, ok := tt.AccessByRole(ui.RoleDialog, "Editor")
	if !ok || first.Bounds.X != 28 {
		t.Fatalf("setup: panel is not aligned to anchor: %+v", first)
	}
	state.Close()
	mounted = false
	tt.Frame()
	state.Open(&anchor)
	tt.Frame()
	reopened, ok := tt.AccessByRole(ui.RoleDialog, "Editor")
	if !ok || reopened.Bounds.X != 190 {
		t.Fatalf("fresh session reused a vanished anchor's geometry: %+v", reopened)
	}
}

func TestPanelStaysWithinTinyViewport(t *testing.T) {
	var state floatingpanel.State
	state.Open(nil)
	tt := ui.NewTester(func(c *ui.Context) {
		floatingpanel.Panel(c, &state, floatingpanel.PanelOptions{Title: "Editor", ReduceMotion: true}, nil, nil)
	}, 480, 320)
	tt.SetSize(20, 200)
	panel, ok := tt.AccessByRole(ui.RoleDialog, "Editor")
	if !ok || panel.Bounds.W <= 0 || panel.Bounds.X < 0 || panel.Bounds.X+panel.Bounds.W > 20 {
		t.Fatalf("panel overflowed tiny viewport: %+v", panel)
	}
}

func TestPanelDropsExitWhileHiddenAndRetainsOpenDraft(t *testing.T) {
	f, tt := newRenameFixture(false)
	f.reduceMotion = false
	if err := tt.Click("Rename session"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Unsaved edit")
	tt.SetWindowHidden(true)
	if !f.state.IsOpen() || f.state.Draft() != "Unsaved edit" {
		t.Fatalf("hiding changed the open draft: open=%v draft=%q", f.state.IsOpen(), f.state.Draft())
	}
	f.state.Close()
	tt.Frame()
	tt.SetWindowHidden(false)
	if tt.HasText("Atlas Workspace") || f.closedCount != 1 {
		t.Fatalf("showing the window resumed the already hidden exit: closes=%d texts=%v", f.closedCount, tt.Texts())
	}
}

func TestPanelPlacementRechecksHeightWithoutFurtherInput(t *testing.T) {
	var state floatingpanel.State
	var anchor ui.Handle
	bodyHeight := float32(130)
	anchorX := float32(28)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Children(func() {
			ui.Button(c, "Open").Absolute().Left(anchorX).Top(230).Size(100, 34).Bind(&anchor)
			floatingpanel.Panel(c.Key("panel"), &state, floatingpanel.PanelOptions{
				Title: "Editor", ReduceMotion: true, Placement: floatingpanel.PlacementBelow,
			}, func() { ui.Box(c).Height(bodyHeight) }, nil)
		})
	}, 640, 450)
	state.Open(&anchor)
	tt.Frame()
	top, ok := tt.AccessByRole(ui.RoleDialog, "Editor")
	if !ok || top.Bounds.Y+top.Bounds.H >= 230 {
		t.Fatalf("setup: tall panel should be above the trigger: %+v", top)
	}
	bodyHeight = 24
	tt.Frame()
	below, ok := tt.AccessByRole(ui.RoleDialog, "Editor")
	if !ok || below.Bounds.Y < 264 {
		t.Errorf("shortened panel did not return to preferred position below anchor: %+v", below)
	}
	anchorX = 180
	tt.Frame()
	moved, ok := tt.AccessByRole(ui.RoleDialog, "Editor")
	if !ok || moved.Bounds.X != anchorX {
		t.Errorf("panel did not follow the moved anchor: %+v", moved)
	}
}
