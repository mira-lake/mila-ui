package segmented_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSegmentedFixedWidthAndIntegratedMenu(t *testing.T) {
	selected := "chat"
	variant := "agent"
	menuOpen := false
	disabled := false
	hidden := false
	changes := 0

	variantLabel := func() string {
		switch variant {
		case "shell":
			return "Plain shell"
		case "long":
			return "Interactive remote container shell session"
		default:
			return "Agent CLI"
		}
	}

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(16).Gap(12).Hidden(hidden).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				c.Key("launch-mode")
				segmented.Segmented(c, &selected, []segmented.SegmentOption{
					{ID: "chat", Label: "Chat", Width: 60},
					{
						ID:        "terminal",
						Label:     variantLabel(),
						Width:     112,
						Disabled:  disabled,
						MenuOpen:  &menuOpen,
						MenuLabel: "Terminal mode",
						RenderMenu: func(parts ui.MenuParts) {
							parts.Popup(func(panel ui.Element) {
								panel.AttachTo(parts.Trigger, ui.AnchorBottomEnd, ui.AnchorTopEnd)
								menu.StyleMenuPanel(c, panel).Column().Gap(2).MinWidth(160).Label("Terminal mode")
								item := func(id, label string) {
									c.Key("item-" + id)
									row := parts.RadioItem(variant == id)
									menu.StyleMenuItem(c, row).Label(label).OnClick(func() {
										selected = "terminal"
										variant = id
										menuOpen = false
									}).Children(func() {
										ui.Text(c, label).SingleLine()
									})
								}
								item("agent", "Agent CLI")
								item("shell", "Plain shell")
								item("long", "Interactive remote container shell session")
							})
						},
					},
				}, segmented.Options{
					Label:        "Launch mode",
					Size:         button.Compact,
					ReduceMotion: true,
					OnChange: func(string) {
						changes++
					},
				})
				c.Key("neighbor")
				button.Button(c, "Neighbor", button.Options{
					Style: button.Style{Size: button.Compact, ReduceMotion: true},
				})
			})
		})
	}, 640, 320)

	groupInit, ok := tt.AccessByRole(ui.RoleRadioGroup, "Launch mode")
	if !ok {
		t.Fatal("missing segmented group")
	}
	neighborInit, ok := tt.AccessByRole(ui.RoleButton, "Neighbor")
	if !ok {
		t.Fatal("missing neighbor button")
	}
	chatInit, ok := tt.AccessByRole(ui.RoleRadio, "Chat")
	if !ok {
		t.Fatal("missing Chat radio")
	}
	if math.Abs(float64(chatInit.Bounds.W-60)) > 1 {
		t.Fatalf("fixed width Chat = %.1f, want 60", chatInit.Bounds.W)
	}

	// 1. Clicking chevron while unselected opens menu without selecting yet.
	if err := tt.Click("Terminal mode"); err != nil {
		t.Fatalf("click menu trigger: %v", err)
	}
	if !menuOpen {
		t.Fatal("expected menuOpen=true after clicking chevron")
	}
	if selected != "chat" {
		t.Fatalf("opening menu alone should not select segment, got %q", selected)
	}

	// 2. Selecting a very long variant from menu auto-selects segment, updates
	// label, closes menu, clips to single line, and keeps exact fixed geometry.
	if err := tt.Click("Interactive remote container shell session"); err != nil {
		t.Fatalf("click long menu item: %v", err)
	}
	if selected != "terminal" || variant != "long" || menuOpen {
		t.Fatalf("after menu pick: selected=%q variant=%q open=%v", selected, variant, menuOpen)
	}
	groupAfterLong, _ := tt.AccessByRole(ui.RoleRadioGroup, "Launch mode")
	neighborAfterLong, _ := tt.AccessByRole(ui.RoleButton, "Neighbor")
	termRadio, ok := tt.AccessByRole(ui.RoleRadio, "Interactive remote container shell session")
	if !ok {
		t.Fatal("missing renamed terminal radio")
	}
	termTrig, ok := tt.AccessByRole(ui.RoleMenuButton, "Terminal mode")
	if !ok {
		t.Fatal("missing terminal menu trigger")
	}
	if math.Abs(float64(groupAfterLong.Bounds.W-groupInit.Bounds.W)) > 0.5 {
		t.Fatalf("group width drifted on long rename: %.2f -> %.2f", groupInit.Bounds.W, groupAfterLong.Bounds.W)
	}
	if math.Abs(float64(neighborAfterLong.Bounds.X-neighborInit.Bounds.X)) > 0.5 {
		t.Fatalf("neighbor shifted X on long rename: %.2f -> %.2f", neighborInit.Bounds.X, neighborAfterLong.Bounds.X)
	}
	combinedW := (termTrig.Bounds.X + termTrig.Bounds.W) - termRadio.Bounds.X
	if math.Abs(float64(combinedW-112)) > 1 {
		t.Fatalf("integrated menu segment combined width = %.2f, want 112", combinedW)
	}
	if termRadio.Bounds.H > button.Compact.Height()+1 {
		t.Fatalf("clipped fixed-width segment wrapped onto multiple lines: H=%.1f", termRadio.Bounds.H)
	}

	// 3. Clicking the already-selected segment body opens the menu; clicking
	// it again while open closes the menu without immediately re-opening.
	if err := tt.Click("Interactive remote container shell session"); err != nil {
		t.Fatalf("click active menu segment body: %v", err)
	}
	if !menuOpen {
		t.Fatal("clicking already-selected menu segment body should open menu")
	}
	if err := tt.Click("Interactive remote container shell session"); err != nil {
		t.Fatalf("second click while open: %v", err)
	}
	if menuOpen {
		t.Fatal("clicking menu segment body while open must close without re-opening")
	}

	// 4. Switch back to Chat, then click unselected terminal body -> selects
	// segment directly WITHOUT opening the menu.
	if err := tt.Click("Chat"); err != nil {
		t.Fatalf("click Chat: %v", err)
	}
	if selected != "chat" || menuOpen {
		t.Fatalf("after Chat click: selected=%q open=%v", selected, menuOpen)
	}
	beforeChanges := changes
	if err := tt.Click("Interactive remote container shell session"); err != nil {
		t.Fatalf("click unselected terminal body: %v", err)
	}
	if selected != "terminal" || menuOpen || changes != beforeChanges+1 {
		t.Fatalf("unselected body click should select without opening menu: selected=%q open=%v changes=%d", selected, menuOpen, changes)
	}

	// 5. Open menu then switch to Plain shell; verify steady width.
	if err := tt.Click("Terminal mode"); err != nil {
		t.Fatalf("open menu again: %v", err)
	}
	if err := tt.Click("Plain shell"); err != nil {
		t.Fatalf("pick Plain shell: %v", err)
	}
	groupAfterShell, _ := tt.AccessByRole(ui.RoleRadioGroup, "Launch mode")
	if math.Abs(float64(groupAfterShell.Bounds.W-groupInit.Bounds.W)) > 0.5 {
		t.Fatalf("group width drifted on Plain shell: %.2f -> %.2f", groupInit.Bounds.W, groupAfterShell.Bounds.W)
	}

	// 6. Disabling the segment closes an open menu cleanly.
	if err := tt.Click("Terminal mode"); err != nil {
		t.Fatalf("open menu before disable: %v", err)
	}
	if !menuOpen {
		t.Fatal("expected menuOpen before disable")
	}
	disabled = true
	tt.Frame()
	if menuOpen {
		t.Fatal("disabling segment must close open menu")
	}
	disabled = false
	tt.Frame()

	// 7. Hiding the window closes an open menu cleanly.
	if err := tt.Click("Terminal mode"); err != nil {
		t.Fatalf("open menu before hide: %v", err)
	}
	if !menuOpen {
		t.Fatal("expected menuOpen before hide")
	}
	tt.SetWindowHidden(true)
	tt.Frame()
	if menuOpen {
		t.Fatal("hiding window must close open menu")
	}
	tt.SetWindowHidden(false)
	tt.Advance(time.Second)
}

func TestSegmentedMenuThumbCoversUnifiedCapsule(t *testing.T) {
	selected := "terminal"
	menuOpen := false
	for _, tc := range []struct {
		name string
		tok  theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.tok})
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				ui.Column(c).Fill().Padding(16).Children(func() {
					c.Key("mode")
					segmented.Segmented(c, &selected, []segmented.SegmentOption{
						{ID: "chat", Label: "Chat"},
						{
							ID:        "terminal",
							Label:     "Agent CLI",
							Width:     108,
							MenuOpen:  &menuOpen,
							MenuLabel: "CLI mode",
							RenderMenu: func(parts ui.MenuParts) {
								parts.Popup(func(panel ui.Element) {
									menu.StyleMenuPanel(c, panel).Column().MinWidth(140)
									row := parts.Item()
									menu.StyleMenuItem(c, row).Label("Agent CLI").Children(func() {
										ui.Text(c, "Agent CLI")
									})
								})
							},
						},
					}, segmented.Options{
						Label:        "Mode",
						Size:         button.Medium,
						ReduceMotion: true,
					})
				})
			}, 480, 160)

			radio, ok := tt.AccessByRole(ui.RoleRadio, "Agent CLI")
			if !ok {
				t.Fatal("missing Agent CLI radio")
			}
			trig, ok := tt.AccessByRole(ui.RoleMenuButton, "CLI mode")
			if !ok {
				t.Fatal("missing CLI mode menu trigger")
			}
			// Both halves must share the same vertical band and meet with zero gap.
			if math.Abs(float64(radio.Bounds.Y-trig.Bounds.Y)) > 0.5 || math.Abs(float64(radio.Bounds.H-trig.Bounds.H)) > 0.5 {
				t.Fatalf("radio and menu trigger misaligned: radio=%+v trig=%+v", radio.Bounds, trig.Bounds)
			}
			if math.Abs(float64((radio.Bounds.X+radio.Bounds.W)-trig.Bounds.X)) > 0.5 {
				t.Fatalf("unexpected gap between radio and chevron: radio=%+v trig=%+v", radio.Bounds, trig.Bounds)
			}

			// Verify selected thumb fill appears under BOTH the radio left side and
			// the chevron right side as one unified capsule.
			tok := app.Tokens()
			face := theme.Composite(tok.Selection.Surface, tok.Surface.Base)
			img := tt.Image()
			sampleY := int(radio.Bounds.Y) + 4
			leftPx := img.RGBAAt(int(radio.Bounds.X)+4, sampleY)
			rightPx := img.RGBAAt(int(trig.Bounds.X+trig.Bounds.W)-4, sampleY)
			for _, pair := range []struct {
				side string
				got  struct{ R, G, B uint8 }
			}{
				{"left", struct{ R, G, B uint8 }{leftPx.R, leftPx.G, leftPx.B}},
				{"right", struct{ R, G, B uint8 }{rightPx.R, rightPx.G, rightPx.B}},
			} {
				if absChannel(pair.got.R, face.R) > 3 || absChannel(pair.got.G, face.G) > 3 || absChannel(pair.got.B, face.B) > 3 {
					t.Fatalf("%s side of unified capsule missing selected thumb fill: got=%+v want=%+v", pair.side, pair.got, face)
				}
			}
		})
	}
}

func TestSegmentedMenuUnifiedCapsuleRTL(t *testing.T) {
	selected := "terminal"
	menuOpen := false
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		ui.Column(c).Fill().Direction(ui.RightToLeft).Padding(16).Children(func() {
			c.Key("mode")
			segmented.Segmented(c, &selected, []segmented.SegmentOption{
				{ID: "chat", Label: "Chat"},
				{
					ID:        "terminal",
					Label:     "CLI",
					Width:     96,
					MenuOpen:  &menuOpen,
					MenuLabel: "CLI mode",
					RenderMenu: func(parts ui.MenuParts) {
						parts.Popup(func(panel ui.Element) {
							menu.StyleMenuPanel(c, panel).Column().MinWidth(120)
						})
					},
				},
			}, segmented.Options{Label: "Mode", Size: button.Medium, ReduceMotion: true})
		})
	}, 480, 160)

	radio, okR := tt.AccessByRole(ui.RoleRadio, "CLI")
	trig, okT := tt.AccessByRole(ui.RoleMenuButton, "CLI mode")
	if !okR || !okT {
		t.Fatalf("missing RTL segmented menu parts: radio=%v trig=%v", okR, okT)
	}
	if trig.Bounds.X >= radio.Bounds.X {
		t.Fatalf("expected RTL chevron trigger to sit left of radio body: trig=%+v radio=%+v", trig.Bounds, radio.Bounds)
	}
	if math.Abs(float64((trig.Bounds.X+trig.Bounds.W)-radio.Bounds.X)) > 0.5 {
		t.Fatalf("unexpected RTL gap between chevron and radio: trig=%+v radio=%+v", trig.Bounds, radio.Bounds)
	}
}
