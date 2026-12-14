package segmented_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func testMenuPanelStyle(minWidth float32) s.Attr {
	return s.Dynamic(func() s.Attr {
		tok := theme.TokensOf().Get()
		return s.Of(
			tok.FloatingStyle(),
			s.Direction(s.Vertical),
			s.Padding(4),
			s.Gap(2),
			s.MinWidth(minWidth),
		)
	})
}

func testMenuItemStyle() s.Attr {
	return s.Dynamic(func() s.Attr {
		tok := theme.TokensOf().Get()
		return s.Of(
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Padding(6, 10),
			s.Radius(tok.Radius.Small),
			s.TextColor(tok.Text.Primary),
			s.Hover(s.Background(tok.Surface.Hover)),
			s.Pressed(s.Background(tok.Surface.Pressed)),
		)
	})
}

func TestSegmentedFixedWidthAndIntegratedMenu(t *testing.T) {
	selected := ui.NewSignal("chat")
	variant := ui.NewSignal("agent")
	menuOpen := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	hidden := ui.NewSignal(false)
	changes := 0

	variantLabel := func() string {
		switch variant.Get() {
		case "shell":
			return "Plain shell"
		case "long":
			return "Interactive remote container shell session"
		default:
			return "Agent CLI"
		}
	}

	options := func() []segmented.SegmentOption {
		return []segmented.SegmentOption{
			{ID: "chat", Label: "Chat", Width: 60},
			{
				ID:        "terminal",
				Label:     variantLabel(),
				Width:     112,
				Disabled:  disabled.Get(),
				MenuOpen:  menuOpen,
				MenuLabel: "Terminal mode",
				RenderMenu: func(parts *ui.MenuParts) {
					parts.Popup(func(panel ui.Element) {
						panel.Style(testMenuPanelStyle(160)).Label("Terminal mode")
						item := func(id, label string) {
							row := parts.RadioItem(variant, id)
							row.Style(testMenuItemStyle()).Label(label).OnClick(func() {
								selected.Set("terminal")
								variant.Set(id)
								menuOpen.Set(false)
							}).Children(func() {
								ui.Text(label).Style(s.SingleLine(true))
							})
						}
						item("agent", "Agent CLI")
						item("shell", "Plain shell")
						item("long", "Interactive remote container shell session")
					}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 4})
				},
			},
		}
	}

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Hidden(hidden).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				segmented.Segmented(selected, options, segmented.Options{
					Label: prop.Str("Launch mode"),
					Size:  button.Compact,
					OnChange: func(string) {
						changes++
					},
				})
				button.Button("Neighbor", button.Options{
					Style: button.Style{Size: button.Compact},
				})
			})
		})
	}, testkit.WithSize(640, 320), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

	groupInit := tt.MustAccessByRole(ui.RoleRadioGroup, "Launch mode")
	neighborInit := tt.MustAccessByRole(ui.RoleButton, "Neighbor")
	chatInit := tt.MustAccessByRole(ui.RoleRadio, "Chat")
	if math.Abs(float64(chatInit.Bounds.W-60)) > 1 {
		t.Fatalf("fixed width Chat = %.1f, want 60", chatInit.Bounds.W)
	}

	// 1. Clicking chevron while unselected opens menu without selecting yet.
	tt.MustClick("Terminal mode")
	if !menuOpen.Peek() {
		t.Fatal("expected menuOpen=true after clicking chevron")
	}
	if selected.Peek() != "chat" {
		t.Fatalf("opening menu alone should not select segment, got %q", selected.Peek())
	}

	// 2. Selecting a very long variant from menu auto-selects segment, updates
	// label, closes menu, clips to single line, and keeps exact fixed geometry.
	tt.MustClick("Interactive remote container shell session")
	if selected.Peek() != "terminal" || variant.Peek() != "long" || menuOpen.Peek() {
		t.Fatalf("after menu pick: selected=%q variant=%q open=%v", selected.Peek(), variant.Peek(), menuOpen.Peek())
	}
	groupAfterLong := tt.MustAccessByRole(ui.RoleRadioGroup, "Launch mode")
	neighborAfterLong := tt.MustAccessByRole(ui.RoleButton, "Neighbor")
	termRadio := tt.MustAccessByRole(ui.RoleRadio, "Interactive remote container shell session")
	termTrig := tt.MustAccessByRole(ui.RoleMenuButton, "Terminal mode")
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
	tt.MustClick("Interactive remote container shell session")
	if !menuOpen.Peek() {
		t.Fatal("clicking already-selected menu segment body should open menu")
	}
	tt.MustClick("Interactive remote container shell session")
	if menuOpen.Peek() {
		t.Fatal("clicking menu segment body while open must close without re-opening")
	}

	// 4. Switch back to Chat, then click unselected terminal body -> selects
	// segment directly WITHOUT opening the menu.
	tt.MustClick("Chat")
	if selected.Peek() != "chat" || menuOpen.Peek() {
		t.Fatalf("after Chat click: selected=%q open=%v", selected.Peek(), menuOpen.Peek())
	}
	beforeChanges := changes
	tt.MustClick("Interactive remote container shell session")
	if selected.Peek() != "terminal" || menuOpen.Peek() || changes != beforeChanges+1 {
		t.Fatalf("unselected body click should select without opening menu: selected=%q open=%v changes=%d", selected.Peek(), menuOpen.Peek(), changes)
	}

	// 5. Open menu then switch to Plain shell; verify steady width.
	tt.MustClick("Terminal mode")
	tt.MustClick("Plain shell")
	groupAfterShell := tt.MustAccessByRole(ui.RoleRadioGroup, "Launch mode")
	if math.Abs(float64(groupAfterShell.Bounds.W-groupInit.Bounds.W)) > 0.5 {
		t.Fatalf("group width drifted on Plain shell: %.2f -> %.2f", groupInit.Bounds.W, groupAfterShell.Bounds.W)
	}

	// 6. Disabling the segment closes an open menu cleanly.
	tt.MustClick("Terminal mode")
	if !menuOpen.Peek() {
		t.Fatal("expected menuOpen before disable")
	}
	disabled.Set(true)
	tt.Frame()
	if menuOpen.Peek() {
		t.Fatal("disabling segment must close open menu")
	}
	disabled.Set(false)
	tt.Frame()

	// 7. Hiding the window closes an open menu cleanly.
	tt.MustClick("Terminal mode")
	if !menuOpen.Peek() {
		t.Fatal("expected menuOpen before hide")
	}
	tt.SetWindowHidden(true)
	tt.Frame()
	if menuOpen.Peek() {
		t.Fatal("hiding window must close open menu")
	}
	tt.SetWindowHidden(false)
	tt.Advance(time.Second)
}

func TestSegmentedMenuThumbCoversUnifiedCapsule(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := ui.NewSignal("terminal")
			menuOpen := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
					segmented.Segmented(selected, []segmented.SegmentOption{
						{ID: "chat", Label: "Chat"},
						{
							ID:        "terminal",
							Label:     "Agent CLI",
							Width:     108,
							MenuOpen:  menuOpen,
							MenuLabel: "CLI mode",
							RenderMenu: func(parts *ui.MenuParts) {
								parts.Popup(func(panel ui.Element) {
									panel.Style(testMenuPanelStyle(140))
									row := parts.Item()
									row.Style(testMenuItemStyle()).Label("Agent CLI").Children(func() {
										ui.Text("Agent CLI")
									})
								})
							},
						},
					}, segmented.Options{
						Label: prop.Str("Mode"),
						Size:  button.Medium,
					})
				})
			}, testkit.WithSize(480, 160), testkit.WithMode(tc.mode), testkit.WithReduceMotion(true))

			radio := tt.MustAccessByRole(ui.RoleRadio, "Agent CLI")
			trig := tt.MustAccessByRole(ui.RoleMenuButton, "CLI mode")
			// Both halves must share the same vertical band and meet with zero gap.
			if math.Abs(float64(radio.Bounds.Y-trig.Bounds.Y)) > 0.5 || math.Abs(float64(radio.Bounds.H-trig.Bounds.H)) > 0.5 {
				t.Fatalf("radio and menu trigger misaligned: radio=%+v trig=%+v", radio.Bounds, trig.Bounds)
			}
			if math.Abs(float64((radio.Bounds.X+radio.Bounds.W)-trig.Bounds.X)) > 0.5 {
				t.Fatalf("unexpected gap between radio and chevron: radio=%+v trig=%+v", radio.Bounds, trig.Bounds)
			}

			// Verify selected thumb fill appears under BOTH the radio left side and
			// the chevron right side as one unified capsule.
			tok := theme.Resolve(tc.mode, false)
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
	selected := ui.NewSignal("terminal")
	menuOpen := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Direction(ui.RightToLeft).Children(func() {
			segmented.Segmented(selected, []segmented.SegmentOption{
				{ID: "chat", Label: "Chat"},
				{
					ID:        "terminal",
					Label:     "CLI",
					Width:     96,
					MenuOpen:  menuOpen,
					MenuLabel: "CLI mode",
					RenderMenu: func(parts *ui.MenuParts) {
						parts.Popup(func(panel ui.Element) {
							panel.Style(testMenuPanelStyle(120))
						})
					},
				},
			}, segmented.Options{Label: prop.Str("Mode"), Size: button.Medium})
		})
	}, testkit.WithSize(480, 160), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

	radio := tt.MustAccessByRole(ui.RoleRadio, "CLI")
	trig := tt.MustAccessByRole(ui.RoleMenuButton, "CLI mode")
	if trig.Bounds.X >= radio.Bounds.X {
		t.Fatalf("expected RTL chevron trigger to sit left of radio body: trig=%+v radio=%+v", trig.Bounds, radio.Bounds)
	}
	if math.Abs(float64((trig.Bounds.X+trig.Bounds.W)-radio.Bounds.X)) > 0.5 {
		t.Fatalf("unexpected RTL gap between chevron and radio: trig=%+v radio=%+v", trig.Bounds, radio.Bounds)
	}
}
