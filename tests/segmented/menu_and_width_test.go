package segmented_test

import (
	"fmt"
	"image/color"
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

func TestSegmentedMenuChevronLocalHoverFeedbackAcrossModes(t *testing.T) {
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	for _, mode := range modes {
		for _, rtl := range []bool{false, true} {
			dirName := "ltr"
			if rtl {
				dirName = "rtl"
			}
			t.Run(fmt.Sprintf("%s/%s", mode, dirName), func(t *testing.T) {
				selected := ui.NewSignal("chat")
				menuOpen := ui.NewSignal(false)
				optDisabled := ui.NewSignal(false)
				var outsideEl ui.Element

				tt := testkit.New(t, func() {
					col := ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12))
					if rtl {
						col.Direction(ui.RightToLeft)
					}
					col.Children(func() {
						segmented.Segmented(selected, func() []segmented.SegmentOption {
							return []segmented.SegmentOption{
								{ID: "chat", Label: "Chat"},
								{
									ID:        "terminal",
									Label:     "Agent CLI",
									Width:     112,
									Disabled:  optDisabled.Get(),
									MenuOpen:  menuOpen,
									MenuLabel: "CLI mode",
									RenderMenu: func(parts *ui.MenuParts) {
										parts.Popup(func(panel ui.Element) {
											panel.Style(testMenuPanelStyle(140)).Label("CLI mode")
											parts.Item().Style(testMenuItemStyle()).Label("Plain shell").OnClick(func() {
												selected.Set("terminal")
												menuOpen.Set(false)
											}).Children(func() { ui.Text("Plain shell") })
										}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 4})
									},
								},
							}
						}, segmented.Options{
							Label: prop.Str("Mode"),
							Size:  button.Medium,
						})
						outsideEl = ui.Box().Style(s.Size(24, 24))
					})
				}, testkit.WithSize(420, 220), testkit.WithMode(mode), testkit.WithReduceMotion(true))

				chat := tt.MustAccessByRole(ui.RoleRadio, "Chat").Bounds
				radio := tt.MustAccessByRole(ui.RoleRadio, "Agent CLI").Bounds
				trig := tt.MustAccessByRole(ui.RoleMenuButton, "CLI mode").Bounds
				restPt := outsideEl.LayoutBounds().Center()
				chatPt := chat.Center()
				radioPt := radio.Center()
				trigPt := trig.Center()

				// Sample points inside radio body and inside chevron content area.
				chatLinePt := ui.Point{X: chat.X + chat.W/2, Y: chat.Y + chat.H - 3}
				radioBgPt := ui.Point{X: radio.X + 4, Y: radio.Y + 4}
				radioLinePt := ui.Point{X: radio.X + radio.W/2, Y: radio.Y + radio.H - 3}
				trigContentX := trig.X + 7
				if rtl {
					trigContentX = trig.X + trig.W - 7
				}
				trigPillPt := ui.Point{X: trigContentX, Y: trig.Y + 8}
				trigLinePt := ui.Point{X: trigContentX, Y: trig.Y + trig.H - 3}

				sampleAt := func(pt ui.Point) color.RGBA {
					return tt.Image().RGBAAt(int(pt.X), int(pt.Y))
				}

				tt.MoveTo(restPt)
				tt.Frame()
				restChatLine := sampleAt(chatLinePt)
				restRadioBg := sampleAt(radioBgPt)
				restRadioLine := sampleAt(radioLinePt)
				restTrigPill := sampleAt(trigPillPt)
				restTrigLine := sampleAt(trigLinePt)

				if mode == theme.AppearanceBlack {
					// Pressing OLED radio body, switching to light while mounted, releasing
					// outside, and returning to OLED must not leave a stuck underline.
					tt.Press(radioPt, 0)
					if sampleAt(radioLinePt) == restRadioLine {
						t.Fatal("OLED radio press missing underline")
					}
					tt.SetMode(theme.AppearanceLight)
					tt.Release(restPt)
					tt.SetMode(theme.AppearanceBlack)
					if sampleAt(radioLinePt) != restRadioLine {
						t.Fatalf("OLED radio underline stuck after mode switch release: got=%v want=%v", sampleAt(radioLinePt), restRadioLine)
					}

					// Secondary press on another segment stealing capture must clear the
					// OLED press underline on both menu-body and plain radios.
					tt.Press(radioPt, 0)
					tt.PressButton(chatPt, 1, 1)
					tt.Release(chatPt)
					tt.ReleaseButton(chatPt, 1)
					if sampleAt(radioLinePt) != restRadioLine {
						t.Fatalf("OLED menu radio underline stuck after secondary capture steal: got=%v want=%v", sampleAt(radioLinePt), restRadioLine)
					}
					tt.Press(chatPt, 0)
					tt.PressButton(radioPt, 1, 1)
					tt.Release(radioPt)
					tt.ReleaseButton(radioPt, 1)
					if sampleAt(chatLinePt) != restChatLine {
						t.Fatalf("OLED plain radio underline stuck after secondary capture steal: got=%v want=%v", sampleAt(chatLinePt), restChatLine)
					}
					tt.MoveTo(restPt)
					tt.Frame()
				}

				assertChevronOnlyHover := func(phase string, baseRadioBg, baseRadioLine, baseTrigPill, baseTrigLine color.RGBA) {
					t.Helper()
					tt.AssertBudget(phase+" chevron hover", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
						tt.MoveTo(trigPt)
						tt.Frame()
					})
					if mode == theme.AppearanceBlack {
						if sampleAt(trigLinePt) == baseTrigLine {
							t.Fatalf("OLED %s chevron hover missing local short underline", phase)
						}
						if sampleAt(radioLinePt) != baseRadioLine {
							t.Fatalf("OLED %s chevron hover leaked underline onto radio body", phase)
						}
						return
					}
					if sampleAt(trigPillPt) == baseTrigPill {
						t.Fatalf("%s chevron hover missing local feedback", phase)
					}
					if sampleAt(radioBgPt) != baseRadioBg {
						t.Fatalf("%s chevron hover leaked highlight onto radio body", phase)
					}
				}

				// 1. Hovering chevron while unselected must ONLY highlight chevron, not radio body.
				assertChevronOnlyHover("unselected", restRadioBg, restRadioLine, restTrigPill, restTrigLine)

				// 2. Hovering radio text while unselected must ONLY highlight radio body, not chevron.
				tt.MoveTo(radioPt)
				tt.Frame()
				if mode == theme.AppearanceBlack {
					if sampleAt(radioLinePt) == restRadioLine {
						t.Fatal("OLED radio hover missing local underline")
					}
					if sampleAt(trigLinePt) != restTrigLine {
						t.Fatal("OLED radio hover leaked underline onto chevron")
					}
				} else {
					if sampleAt(radioBgPt) == restRadioBg {
						t.Fatal("radio hover missing local background feedback")
					}
					if sampleAt(trigPillPt) != restTrigPill {
						t.Fatal("radio hover leaked highlight onto chevron")
					}
				}

				// 3. Clicking radio text directly selects terminal without opening menu.
				tt.ClickAt(radioPt)
				if selected.Peek() != "terminal" || menuOpen.Peek() {
					t.Fatalf("radio click failed direct selection: selected=%q menuOpen=%v", selected.Peek(), menuOpen.Peek())
				}

				// 4. Hovering chevron while selected gives local chevron feedback without altering radio body.
				tt.MoveTo(restPt)
				tt.Frame()
				assertChevronOnlyHover("selected", sampleAt(radioBgPt), sampleAt(radioLinePt), sampleAt(trigPillPt), sampleAt(trigLinePt))

				// 5. Pressing chevron immediately opens the menu on press.
				tt.Press(trigPt, 0)
				if !menuOpen.Peek() {
					t.Fatal("chevron press did not open menu immediately")
				}
				tt.Release(trigPt)
				menuOpen.Set(false)
				tt.MoveTo(restPt)
				tt.Frame()

				// 6. Disabled menu segment suppresses chevron hover feedback and stays idle.
				optDisabled.Set(true)
				tt.Frame()
				disRestSnap := tt.SnapshotRGBA()
				tt.MoveTo(trigPt)
				tt.Frame()
				if !testkit.ImagesEqual(disRestSnap, tt.Image()) {
					t.Fatal("disabled menu chevron painted hover feedback")
				}
				testkit.AssertZeroIdleRepaints(t, tt, 30)
			})
		}
	}
}
