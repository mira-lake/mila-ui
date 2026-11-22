package menu_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestActionMenuHoldEdgeContrast(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast})
			tok := theme.TokensForAppearance(a)
			custom := menu.MenuHighlight{
				Background: tok.Progress.Active,
				Text:       theme.ContrastInk(tok.Progress.Active, tok.Text.Primary, tok.Surface.Canvas),
			}
			for _, row := range []struct {
				name      string
				highlight *menu.MenuHighlight
				danger    bool
			}{
				{name: "default"},
				{name: "custom", highlight: &custom},
				{name: "danger", danger: true},
			} {
				t.Run(fmt.Sprintf("%s/contrast=%t/%s", mode, highContrast, row.name), func(t *testing.T) {
					var state menu.ActionMenuState
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(a.Theme)
						menu.ActionMenu(c, &state, menu.ActionMenuOptions{
							ObjectID: "original", TriggerLabel: "Actions", Appearance: a,
							Actions: []menu.ActionItem{{
								ID: "confirm", Label: "Hold to confirm", Danger: row.danger,
								Highlight: row.highlight, HoldDuration: time.Second,
								Invoke: func(string) { t.Fatal("hold confirmed early") },
							}},
						}, ui.Element{})
					}, 400, 200)
					menuClick(t, tt, "Actions")
					tt.Advance(time.Second)
					tt.Key(0, ui.KeyEnd)
					r := menuAccess(t, tt, ui.RoleMenuItem, "Hold to confirm").Bounds
					faceX, faceY := int(r.X+r.W-12), int(r.Y+r.H/2)
					face := tt.Image().RGBAAt(faceX, faceY)
					if row.highlight != nil && mode != theme.AppearanceBlack &&
						ui.RGB(face.R, face.G, face.B) != custom.Background {
						t.Fatalf("custom face = %v, want %v", face, custom.Background)
					}

					tt.KeyDown(ui.KeySpace)
					sample := func(fraction float32) ui.Color {
						p := tt.Image().RGBAAt(int(r.X+r.W*fraction), int(r.Y+r.H-5))
						return ui.RGB(p.R, p.G, p.B)
					}
					tt.Advance(250 * time.Millisecond)
					filled, unfilled := sample(.15), sample(.5)
					if ratio := theme.ContrastRatio(filled, unfilled); ratio < theme.ContrastNonText {
						t.Fatalf("rendered hold edge contrast = %.2f (%v against %v), want at least 3:1", ratio, filled, unfilled)
					}
					tt.Advance(450 * time.Millisecond)
					if mid, end := sample(.5), sample(.85); mid != filled || end != unfilled {
						t.Fatalf("moving hold edge: middle = %v, end = %v, want %v and %v", mid, end, filled, unfilled)
					}
					if got := tt.Image().RGBAAt(faceX, faceY); got != face {
						t.Fatalf("progress changed the row face from %v to %v", face, got)
					}
					tt.KeyUp(ui.KeySpace)
				})
			}
		}
	}
}

func TestActionMenuHoldProgressEachRefresh(t *testing.T) {
	state := menu.ActionMenuState{}
	builds, calls := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		menu.ActionMenu(c, &state, menu.ActionMenuOptions{
			ObjectID: "original", TriggerLabel: "Actions",
			Actions: []menu.ActionItem{{
				ID: "delete", Label: "Hold delete", Danger: true,
				HoldDuration: 600 * time.Millisecond,
				Invoke:       func(string) { calls++ },
			}},
		}, ui.Element{})
	}, 400, 200)
	menuClick(t, tt, "Actions")
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyEnd)
	tt.KeyDown(ui.KeySpace)
	before := builds
	previous := bytes.Clone(tt.Image().Pix)
	// The Tester's default refresh is 60 Hz. Essential, short hold feedback
	// must advance on each refresh, without rebuilding the menu to do so.
	for frame := range 12 {
		tt.Advance(time.Second / 60)
		current := tt.Image().Pix
		if bytes.Equal(previous, current) {
			t.Fatalf("hold progress skipped refresh %d", frame+1)
		}
		copy(previous, current)
	}
	if builds != before || calls != 0 {
		t.Fatalf("progress rebuilt the view or confirmed early: builds %d -> %d, calls %d", before, builds, calls)
	}
	tt.KeyUp(ui.KeySpace)
	tt.Advance(time.Second)
	if calls != 0 || tt.FramePending() {
		t.Fatal("released hold confirmed or kept requesting frames")
	}
}

func TestActionMenuHoldPointerAndKeys(t *testing.T) {
	for _, context := range []bool{false, true} {
		for _, key := range []ui.Key{ui.KeyUnknown, ui.KeySpace, ui.KeyEnter} {
			state := menu.ActionMenuState{}
			calls := []string{}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(20).Children(func() {
					target := ui.ButtonBase(c).Size(300, 48).Label("Session")
					target.Children(func() {
						ui.Text(c, "Session").Grow(1)
						menu.ActionMenu(c, &state, menu.ActionMenuOptions{ObjectID: "original", Title: "Session", TriggerLabel: "Actions", Actions: []menu.ActionItem{
							{ID: "rename", Label: "Rename", Invoke: func(id string) { calls = append(calls, "rename "+id) }},
							{ID: "delete", Label: "Hold delete", Danger: true, Section: 2, HoldDuration: 600 * time.Millisecond, ConfirmLabel: "Must not arm", Invoke: func(id string) { calls = append(calls, id) }},
						}}, target)
					})
				})
			}, 600, 400)
			open := func() {
				if context {
					if err := tt.RightClick("Session"); err != nil {
						t.Fatal(err)
					}
				} else {
					menuClick(t, tt, "Actions")
				}
			}
			open()
			menuClick(t, tt, "Hold delete")
			if len(calls) != 0 || (!state.Open && !state.ContextOpen) {
				t.Fatal("short click fired or closed the menu")
			}
			r := menuAccess(t, tt, ui.RoleMenuItem, "Hold delete").Bounds
			if key == ui.KeyUnknown {
				tt.Press(r.X+r.W/2, r.Y+r.H/2)
			} else {
				tt.Key(0, ui.KeyEnd)
				tt.KeyDown(key)
			}
			tt.Advance(599 * time.Millisecond)
			if len(calls) != 0 {
				t.Fatal("confirmation fired early")
			}
			if key != ui.KeyUnknown {
				tt.KeyRepeat(0, key)
			}
			tt.Advance(time.Millisecond)
			tt.Frame()
			if len(calls) != 1 || calls[0] != "original" {
				t.Fatalf("context=%v key=%v calls=%v", context, key, calls)
			}
			if state.Open || state.ContextOpen {
				t.Fatal("completed hold did not close menu")
			}
			tt.Advance(time.Second)
			if len(calls) != 1 {
				t.Fatal("held input fired again")
			}
			if key == ui.KeyUnknown {
				tt.Release(r.X+r.W/2, r.Y+r.H/2)
			} else {
				tt.KeyUp(key)
			}
			open()
			menuClick(t, tt, "Rename")
			if len(calls) != 2 || calls[1] != "rename original" {
				t.Fatal("ordinary menu item behavior changed")
			}
		}
	}
}

func TestActionMenuHoldCancellationAndOwnership(t *testing.T) {
	for _, mode := range []string{"release", "leave", "escape", "tab", "up", "disabled", "close", "switch-object", "window-hidden", "key-blur", "pointer-cancel"} {
		t.Run(mode, func(t *testing.T) {
			state := menu.ActionMenuState{}
			objectID := "original"
			calls := []string{}
			disabled := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(20).Children(func() {
					menu.ActionMenu(c, &state, menu.ActionMenuOptions{ObjectID: objectID, TriggerLabel: "Actions", Actions: []menu.ActionItem{
						{ID: "rename", Label: "Rename", Invoke: func(string) {}},
						{ID: "delete", Label: "Hold delete", Danger: true, Disabled: disabled, HoldDuration: 600 * time.Millisecond, Invoke: func(id string) { calls = append(calls, id) }},
					}}, ui.Element{})
				})
			}, 600, 400)
			menuClick(t, tt, "Actions")
			r := menuAccess(t, tt, ui.RoleMenuItem, "Hold delete").Bounds
			keyboard := mode == "up" || mode == "key-blur"
			if keyboard {
				tt.Key(0, ui.KeyEnd)
				tt.KeyDown(ui.KeySpace)
			} else {
				tt.Press(r.X+r.W/2, r.Y+r.H/2)
			}
			tt.Advance(300 * time.Millisecond)
			switch mode {
			case "release":
				tt.Release(r.X+r.W/2, r.Y+r.H/2)
			case "leave":
				tt.Move(550, 350)
				tt.Move(r.X+r.W/2, r.Y+r.H/2)
			case "escape":
				tt.Key(0, ui.KeyEscape)
			case "tab":
				tt.Key(0, ui.KeyTab)
			case "up":
				tt.Key(0, ui.KeyUp)
			case "disabled":
				disabled = true
			case "close":
				state.Open = false
			case "switch-object":
				objectID = "replacement"
			case "window-hidden":
				tt.SetWindowHidden(true)
			case "key-blur":
				tt.SetFocused(false)
				tt.SetFocused(true)
				tt.KeyRepeat(0, ui.KeySpace)
			case "pointer-cancel":
				tt.CancelPress()
			}
			tt.Frame()
			tt.Advance(time.Second)
			if len(calls) != 0 {
				t.Fatalf("canceled hold invoked %v", calls)
			}
			tt.CancelPress()
			tt.KeyUp(ui.KeySpace)
			tt.Advance(time.Second)
			if tt.FramePending() {
				t.Fatal("canceled hold keeps scheduling")
			}
		})
	}
}
