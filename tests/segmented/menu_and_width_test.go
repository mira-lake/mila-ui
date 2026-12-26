package segmented_test

import (
	"fmt"
	"image"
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

func rectPixelsEqual(a, b *image.RGBA, r ui.Rect) bool {
	x0, y0 := int(math.Floor(float64(r.X))), int(math.Floor(float64(r.Y)))
	x1, y1 := int(math.Ceil(float64(r.X+r.W))), int(math.Ceil(float64(r.Y+r.H)))
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				return false
			}
		}
	}
	return true
}

func TestSegmentedMenuUnifiedHoverPressAndOpenFeedbackAcrossModes(t *testing.T) {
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
								{ID: "plain", Label: "Plain"},
							}
						}, segmented.Options{
							Label: prop.Str("Mode"),
							Size:  button.Medium,
						})
						outsideEl = ui.Box().Style(s.Size(24, 24))
					})
				}, testkit.WithSize(460, 240), testkit.WithMode(mode), testkit.WithReduceMotion(true))

				chat := tt.MustAccessByRole(ui.RoleRadio, "Chat").Bounds
				radio := tt.MustAccessByRole(ui.RoleRadio, "Agent CLI").Bounds
				trig := tt.MustAccessByRole(ui.RoleMenuButton, "CLI mode").Bounds
				plain := tt.MustAccessByRole(ui.RoleRadio, "Plain").Bounds
				restPt := outsideEl.LayoutBounds().Center()
				chatPt := chat.Center()
				radioPt := radio.Center()
				trigPt := trig.Center()
				plainPt := plain.Center()

				slotLeft := min(radio.X, trig.X)
				slotRight := max(radio.X+radio.W, trig.X+trig.W)
				slotRect := ui.Rect{X: slotLeft, Y: radio.Y, W: slotRight - slotLeft, H: radio.H}

				seamX := radio.X + radio.W
				radioOuterX := radio.X + 4
				trigOuterX := trig.X + trig.W - 4
				if rtl {
					seamX = trig.X + trig.W
					radioOuterX = radio.X + radio.W - 4
					trigOuterX = trig.X + 4
				}
				seamPt := ui.Point{X: seamX, Y: slotRect.Y + slotRect.H/2}

				// Background sample points covering radio, seam, and chevron across full segment height.
				bgSamples := []struct {
					name string
					pt   ui.Point
				}{
					{"radio-top", ui.Point{X: radioOuterX, Y: slotRect.Y + 2}},
					{"radio-bot", ui.Point{X: radioOuterX, Y: slotRect.Y + slotRect.H - 3}},
					{"seam-top", ui.Point{X: seamX, Y: slotRect.Y + 2}},
					{"seam-bot", ui.Point{X: seamX, Y: slotRect.Y + slotRect.H - 3}},
					{"trig-top", ui.Point{X: trigOuterX, Y: slotRect.Y + 2}},
					{"trig-bot", ui.Point{X: trigOuterX, Y: slotRect.Y + slotRect.H - 3}},
				}

				chatLinePt := ui.Point{X: chat.X + chat.W/2, Y: chat.Y + chat.H - 3}
				lineY := slotRect.Y + slotRect.H - 3
				lineSamples := []struct {
					name string
					pt   ui.Point
				}{
					{"left", ui.Point{X: slotRect.X + 9, Y: lineY}},
					{"center", ui.Point{X: slotRect.X + slotRect.W/2, Y: lineY}},
					{"right", ui.Point{X: slotRect.X + slotRect.W - 10, Y: lineY}},
				}
				lineMarginLeft := ui.Point{X: slotRect.X + 4, Y: lineY}
				lineMarginRight := ui.Point{X: slotRect.X + slotRect.W - 5, Y: lineY}

				sampleAt := func(pt ui.Point) color.RGBA {
					return tt.Image().RGBAAt(int(pt.X), int(pt.Y))
				}

				tt.MoveTo(restPt)
				tt.Frame()
				restSlotSnap := tt.SnapshotRGBA()
				restChatLine := sampleAt(chatLinePt)
				restBg := make(map[string]color.RGBA, len(bgSamples))
				for _, sp := range bgSamples {
					restBg[sp.name] = sampleAt(sp.pt)
				}
				restLine := make(map[string]color.RGBA, len(lineSamples))
				for _, sp := range lineSamples {
					restLine[sp.name] = sampleAt(sp.pt)
				}
				restMarginL := sampleAt(lineMarginLeft)
				restMarginR := sampleAt(lineMarginRight)

				assertWholeSlotUnderline := func(phase string, wantOn bool, baseLine map[string]color.RGBA, baseMarginL, baseMarginR color.RGBA) {
					t.Helper()
					for _, sp := range lineSamples {
						got := sampleAt(sp.pt)
						if wantOn && got == baseLine[sp.name] {
							t.Fatalf("OLED %s missing centered whole-slot underline at %s (%+v)", phase, sp.name, sp.pt)
						}
						if !wantOn && got != baseLine[sp.name] {
							t.Fatalf("OLED %s unexpected underline at %s (%+v): got=%v want=%v", phase, sp.name, sp.pt, got, baseLine[sp.name])
						}
					}
					if sampleAt(lineMarginLeft) != baseMarginL || sampleAt(lineMarginRight) != baseMarginR {
						t.Fatalf("OLED %s underline broke symmetric 8px inset margins", phase)
					}
				}

				assertWholeSlotFill := func(phase string, want color.RGBA) {
					t.Helper()
					for _, sp := range bgSamples {
						got := sampleAt(sp.pt)
						if absChannel(got.R, want.R) > 1 || absChannel(got.G, want.G) > 1 || absChannel(got.B, want.B) > 1 {
							t.Fatalf("%s whole-slot fill mismatch at %s (%+v): got=%v want=%v", phase, sp.name, sp.pt, got, want)
						}
					}
				}

				if mode == theme.AppearanceBlack {
					// Pressing OLED radio body, switching to light while mounted, releasing
					// outside, and returning to OLED must not leave a stuck underline.
					tt.Press(radioPt, 0)
					assertWholeSlotUnderline("radio press", true, restLine, restMarginL, restMarginR)
					tt.SetMode(theme.AppearanceLight)
					tt.Release(restPt)
					tt.SetMode(theme.AppearanceBlack)
					assertWholeSlotUnderline("mode switch release", false, restLine, restMarginL, restMarginR)

					// Secondary press on another segment stealing capture must clear the
					// OLED press underline on both menu-body and plain radios.
					tt.Press(radioPt, 0)
					tt.PressButton(chatPt, 1, 1)
					tt.Release(chatPt)
					tt.ReleaseButton(chatPt, 1)
					assertWholeSlotUnderline("menu secondary capture steal", false, restLine, restMarginL, restMarginR)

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

				// Capture reference plain-segment hover and press colors on Light/Dark.
				var wantPlainHover, wantPlainPress color.RGBA
				if mode != theme.AppearanceBlack {
					plainBgPt := ui.Point{X: plain.X + 4, Y: plain.Y + 2}
					tt.MoveTo(plainPt)
					tt.Frame()
					wantPlainHover = sampleAt(plainBgPt)
					tt.Press(plainPt, 0)
					wantPlainPress = sampleAt(plainBgPt)
					tt.Release(restPt)
					tt.MoveTo(restPt)
					tt.Frame()
				}

				// 1. Unselected menu segment: hovering chevron, seam, or radio body paints
				// one continuous whole-slot hover rect (or centered OLED underline) identically.
				var hoverSnaps [3]*image.RGBA
				hoverTargets := []struct {
					name string
					pt   ui.Point
				}{
					{"chevron", trigPt},
					{"seam", seamPt},
					{"radio", radioPt},
				}
				for i, target := range hoverTargets {
					tt.MoveTo(restPt)
					tt.Frame()
					tt.AssertBudget("unselected "+target.name+" hover", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
						tt.MoveTo(target.pt)
						tt.Frame()
					})
					hoverSnaps[i] = tt.SnapshotRGBA()
					if mode == theme.AppearanceBlack {
						assertWholeSlotUnderline("unselected "+target.name+" hover", true, restLine, restMarginL, restMarginR)
						// OLED must not stack a background fill.
						if sampleAt(bgSamples[0].pt) != restBg[bgSamples[0].name] || sampleAt(bgSamples[4].pt) != restBg[bgSamples[4].name] {
							t.Fatalf("OLED unselected %s hover painted unexpected fill", target.name)
						}
					} else {
						assertWholeSlotFill("unselected "+target.name+" hover", wantPlainHover)
					}
				}
				if !rectPixelsEqual(hoverSnaps[0], hoverSnaps[1], slotRect) || !rectPixelsEqual(hoverSnaps[0], hoverSnaps[2], slotRect) {
					t.Fatal("hovering chevron, seam, and radio body did not paint pixel-identical whole-slot feedback")
				}

				// 2. Pressing unselected menu radio paints whole-slot pressed fill (or OLED underline).
				tt.MoveTo(radioPt)
				tt.Frame()
				tt.Press(radioPt, 0)
				if mode == theme.AppearanceBlack {
					assertWholeSlotUnderline("unselected radio press", true, restLine, restMarginL, restMarginR)
				} else {
					assertWholeSlotFill("unselected radio press", wantPlainPress)
				}
				tt.Release(restPt)
				tt.MoveTo(restPt)
				tt.Frame()
				if !rectPixelsEqual(restSlotSnap, tt.Image(), slotRect) {
					t.Fatal("off-element release did not restore unselected menu slot to resting pixels")
				}

				// 3. Opening menu while unselected keeps whole-slot pressed/active feedback even
				// after pointer moves outside; closing while pointer is outside restores rest.
				tt.MoveTo(trigPt)
				tt.Frame()
				tt.Press(trigPt, 0)
				if !menuOpen.Peek() {
					t.Fatal("chevron press did not open menu immediately")
				}
				tt.Release(trigPt)
				tt.MoveTo(restPt)
				tt.Frame()
				if mode == theme.AppearanceBlack {
					assertWholeSlotUnderline("unselected menu open outside", true, restLine, restMarginL, restMarginR)
				} else {
					assertWholeSlotFill("unselected menu open outside", wantPlainPress)
				}
				tt.Key(0, ui.KeyEscape)
				tt.Frame()
				if menuOpen.Peek() {
					t.Fatal("Escape did not close menu")
				}
				if !rectPixelsEqual(restSlotSnap, tt.Image(), slotRect) {
					t.Fatal("closing menu with pointer outside did not restore resting pixels")
				}

				// 4. Closing menu while pointer remains over the segment restores hover feedback.
				tt.MoveTo(trigPt)
				tt.Frame()
				tt.ClickAt(trigPt)
				if !menuOpen.Peek() {
					t.Fatal("chevron click did not reopen menu")
				}
				tt.Key(0, ui.KeyEscape)
				tt.Frame()
				if menuOpen.Peek() {
					t.Fatal("Escape did not close reopened menu")
				}
				if mode == theme.AppearanceBlack {
					assertWholeSlotUnderline("close menu with pointer inside", true, restLine, restMarginL, restMarginR)
				} else {
					assertWholeSlotFill("close menu with pointer inside", wantPlainHover)
				}

				// 5. Clicking radio text while unselected selects terminal without opening menu.
				tt.ClickAt(radioPt)
				if selected.Peek() != "terminal" || menuOpen.Peek() {
					t.Fatalf("radio click failed direct selection: selected=%q menuOpen=%v", selected.Peek(), menuOpen.Peek())
				}

				// 6. Selected menu segment: Light/Dark keeps thumb clean without stacking hover/press/open fill;
				// OLED still paints centered whole-slot underline identically across radio, seam, and chevron.
				tt.MoveTo(restPt)
				tt.Frame()
				selRestBg := make(map[string]color.RGBA, len(bgSamples))
				for _, sp := range bgSamples {
					selRestBg[sp.name] = sampleAt(sp.pt)
				}
				selRestLine := make(map[string]color.RGBA, len(lineSamples))
				for _, sp := range lineSamples {
					selRestLine[sp.name] = sampleAt(sp.pt)
				}
				selRestMarginL := sampleAt(lineMarginLeft)
				selRestMarginR := sampleAt(lineMarginRight)

				for _, target := range hoverTargets {
					tt.MoveTo(restPt)
					tt.Frame()
					tt.AssertBudget("selected "+target.name+" hover", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
						tt.MoveTo(target.pt)
						tt.Frame()
					})
					if mode == theme.AppearanceBlack {
						assertWholeSlotUnderline("selected "+target.name+" hover", true, selRestLine, selRestMarginL, selRestMarginR)
					} else {
						for _, sp := range bgSamples {
							if got := sampleAt(sp.pt); got != selRestBg[sp.name] {
								t.Fatalf("selected %s hover overlaid fill at %s: got=%v want=%v", target.name, sp.name, got, selRestBg[sp.name])
							}
						}
					}
				}
				tt.Press(radioPt, 0)
				if mode != theme.AppearanceBlack {
					for _, sp := range bgSamples {
						if got := sampleAt(sp.pt); got != selRestBg[sp.name] {
							t.Fatalf("selected radio press overlaid fill at %s: got=%v want=%v", sp.name, got, selRestBg[sp.name])
						}
					}
				}
				tt.Release(radioPt)
				if !menuOpen.Peek() {
					t.Fatal("clicking already-selected menu radio did not open menu")
				}
				if mode != theme.AppearanceBlack {
					// Top edge stays exact (no stacked fill); bottom edge allows <=1 channel
					// delta from the floating menu panel's soft drop shadow 4 DIP below.
					for _, sp := range bgSamples {
						got := sampleAt(sp.pt)
						want := selRestBg[sp.name]
						tol := 0
						if sp.pt.Y > slotRect.Y+slotRect.H/2 {
							tol = 1
						}
						if absChannel(got.R, want.R) > tol || absChannel(got.G, want.G) > tol || absChannel(got.B, want.B) > tol {
							t.Fatalf("selected menu open overlaid fill at %s: got=%v want=%v", sp.name, got, want)
						}
					}
				}
				menuOpen.Set(false)
				tt.MoveTo(restPt)
				tt.Frame()

				// 7. Disabled menu segment suppresses hover feedback across radio, seam, and chevron, and stays idle.
				optDisabled.Set(true)
				tt.Frame()
				disRestSnap := tt.SnapshotRGBA()
				for _, target := range hoverTargets {
					tt.MoveTo(target.pt)
					tt.Frame()
					if !testkit.ImagesEqual(disRestSnap, tt.Image()) {
						t.Fatalf("disabled menu segment painted hover feedback on %s", target.name)
					}
				}
				testkit.AssertZeroIdleRepaints(t, tt, 30)
			})
		}
	}
}

func TestSegmentedMenuSpacePressCancelAndDisableFeedback(t *testing.T) {
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark}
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
				var otherBtn ui.Element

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
								{ID: "plain", Label: "Plain"},
							}
						}, segmented.Options{
							Label: prop.Str("Mode"),
							Size:  button.Medium,
						})
						otherBtn = ui.Button("Other")
					})
				}, testkit.WithSize(460, 220), testkit.WithMode(mode), testkit.WithReduceMotion(true))

				radio := tt.MustAccessByRole(ui.RoleRadio, "Agent CLI").Bounds
				trig := tt.MustAccessByRole(ui.RoleMenuButton, "CLI mode").Bounds
				plain := tt.MustAccessByRole(ui.RoleRadio, "Plain").Bounds
				restPt := otherBtn.LayoutBounds().Center()

				slotLeft := min(radio.X, trig.X)
				slotRight := max(radio.X+radio.W, trig.X+trig.W)
				slotRect := ui.Rect{X: slotLeft, Y: radio.Y, W: slotRight - slotLeft, H: radio.H}

				seamX := radio.X + radio.W
				radioOuterX := radio.X + 6
				trigOuterX := trig.X + trig.W - 4
				if rtl {
					seamX = trig.X + trig.W
					radioOuterX = radio.X + radio.W - 6
					trigOuterX = trig.X + 4
				}
				bgSamples := []struct {
					name string
					pt   ui.Point
				}{
					{"radio-top", ui.Point{X: radioOuterX, Y: slotRect.Y + 6}},
					{"seam-mid", ui.Point{X: seamX, Y: slotRect.Y + slotRect.H/2}},
					{"trig-top", ui.Point{X: trigOuterX, Y: slotRect.Y + 6}},
				}

				sampleAt := func(pt ui.Point) color.RGBA {
					return tt.Image().RGBAAt(int(pt.X), int(pt.Y))
				}

				// Capture reference plain-segment pressed fill color.
				tt.MoveTo(plain.Center())
				tt.Frame()
				tt.Press(plain.Center(), 0)
				wantPressBg := sampleAt(ui.Point{X: plain.X + 4, Y: plain.Y + plain.H/2})
				tt.Release(restPt)
				tt.MoveTo(restPt)
				tt.Frame()

				// Establish unfocused resting baseline colors across the whole menu slot.
				restBg := make(map[string]color.RGBA, len(bgSamples))
				for _, sp := range bgSamples {
					restBg[sp.name] = sampleAt(sp.pt)
				}

				assertFill := func(phase string, want map[string]color.RGBA, uniform *color.RGBA) {
					t.Helper()
					for _, sp := range bgSamples {
						got := sampleAt(sp.pt)
						target := want[sp.name]
						if uniform != nil {
							target = *uniform
						}
						if absChannel(got.R, target.R) > 1 || absChannel(got.G, target.G) > 1 || absChannel(got.B, target.B) > 1 {
							t.Fatalf("%s at %s (%+v): got=%v want=%v", phase, sp.name, sp.pt, got, target)
						}
					}
				}

				// 1. Focusing unselected menu radio and holding Space paints whole-slot pressed fill.
				tt.MustFocus("Agent CLI")
				tt.Frame()
				tt.KeyPress(0, ui.KeySpace)
				tt.Frame()
				assertFill("Space press down", restBg, &wantPressBg)
				if selected.Peek() != "chat" {
					t.Fatalf("Space KeyPress activated before release: selected=%q", selected.Peek())
				}

				// 2. Canceling via focus blur while Space is held clears pressed fill and blocks activation.
				otherBtn.Focus()
				tt.Frame()
				assertFill("Space canceled by blur", restBg, nil)
				tt.KeyRelease(0, ui.KeySpace)
				tt.Frame()
				if selected.Peek() != "chat" {
					t.Fatalf("blurred Space release unexpectedly selected %q", selected.Peek())
				}

				// 3. Disabling the menu segment while Space is held clears pressed fill and never sticks.
				tt.MustFocus("Agent CLI")
				tt.Frame()
				tt.KeyPress(0, ui.KeySpace)
				tt.Frame()
				assertFill("Space press before disable", restBg, &wantPressBg)
				optDisabled.Set(true)
				tt.Frame()
				assertFill("Space cleared on disable", restBg, nil)
				tt.KeyRelease(0, ui.KeySpace)
				tt.Frame()
				optDisabled.Set(false)
				tt.Frame()
				assertFill("Space remains clear after re-enable", restBg, nil)
				if selected.Peek() != "chat" {
					t.Fatalf("disabled Space release unexpectedly selected %q", selected.Peek())
				}

				// 4. Holding Space then releasing on focused unselected menu radio shows whole-slot
				// pressed fill while held and selects the segment cleanly on release.
				tt.MustFocus("Agent CLI")
				tt.Frame()
				tt.KeyPress(0, ui.KeySpace)
				tt.Frame()
				assertFill("Space press before release", restBg, &wantPressBg)
				tt.KeyRelease(0, ui.KeySpace)
				tt.Frame()
				if selected.Peek() != "terminal" || menuOpen.Peek() {
					t.Fatalf("Space release did not select menu segment cleanly: selected=%q menuOpen=%v", selected.Peek(), menuOpen.Peek())
				}
				// Verify selected thumb fill appears cleanly across the whole slot without stacked press fill.
				tok := theme.Resolve(mode, false)
				wantThumb := theme.Composite(tok.Selection.Surface, tok.Surface.Base)
				wantThumbRGBA := color.RGBA{R: wantThumb.R, G: wantThumb.G, B: wantThumb.B, A: 255}
				assertFill("selected thumb after Space release", restBg, &wantThumbRGBA)
			})
		}
	}
}
