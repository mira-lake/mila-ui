package split_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestShellAndWorkbenchHiddenRailsIgnoreCapturedMotion(t *testing.T) {
	for _, shell := range []bool{false, true} {
		for _, toolRail := range []bool{false, true} {
			for _, transition := range []struct {
				name string
				pane split.WorkbenchPane
			}{
				{"close", split.WorkbenchAll},
				{"close-restore", split.WorkbenchAll},
				{"pane-restore", split.WorkbenchConversation},
				{"navigation", split.WorkbenchNavigation},
				{"conversation", split.WorkbenchConversation},
				{"tool", split.WorkbenchTool},
			} {
				t.Run(fmt.Sprintf("shell=%v/tool=%v/%s", shell, toolRail, transition.name), func(t *testing.T) {
					navigation, tool := float32(220), float32(320)
					o := split.WorkbenchLayoutOptions{
						Width: 1400, NavigationWidth: &navigation, ToolWidth: &tool,
						NavigationReset: 220, ToolReset: 320,
					}
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(false))
						c.Key("layout")
						if shell {
							split.ShellLayout(c, split.ShellLayoutOptions{
								Width: o.Width, NavigationWidth: o.NavigationWidth, ToolWidth: o.ToolWidth,
								NavigationClosed: o.NavigationClosed, ToolClosed: o.ToolClosed, Pane: o.Pane,
							}, split.ShellLayoutSlots{}).FillHeight()
						} else {
							split.WorkbenchLayout(c, o, func() {}, func() {}, func() {}).FillHeight()
						}
					}, 1400, 600)
					x, delta := float32(220), float32(20)
					if shell {
						x += 52
					}
					if toolRail {
						x, delta = 1400-320, -20
					}
					start := [2]float32{220, 320}
					tt.Press(x, 300)
					tt.Move(x+delta, 300)
					midDrag := [2]float32{240, 320}
					if toolRail {
						midDrag = [2]float32{220, 340}
					}
					if got := [2]float32{navigation, tool}; got != midDrag {
						t.Fatalf("visible native drag: widths=%v, want %v", got, midDrag)
					}
					o.Pane = transition.pane
					closeRail := transition.pane == split.WorkbenchAll
					if closeRail {
						o.NavigationClosed, o.ToolClosed = !toolRail, toolRail
					}
					tt.Frame()
					rail, visible := tt.AccessByRole(ui.RoleSplitter, "")
					if visible != closeRail {
						t.Fatalf("hidden rail accessibility: visible=%v, want %v", visible, closeRail)
					}
					if visible {
						wantX := float32(1400 - 320 - 1)
						if shell {
							wantX = 1400 - 320 - 5
						}
						if toolRail {
							wantX = 220
							if shell {
								wantX = 52 + 220 - 4
							}
						}
						if rail.Bounds.X != wantX {
							t.Fatalf("wrong rail remains accessible: %+v, want X=%v", rail, wantX)
						}
					}
					tt.Move(x+2*delta, 300)
					if transition.name == "close-restore" || transition.name == "pane-restore" {
						o.Pane, o.NavigationClosed, o.ToolClosed = split.WorkbenchAll, false, false
						tt.Frame()
						tt.Move(x+3*delta, 300)
						tt.Release(x+4*delta, 300)
					} else {
						tt.Release(x+2*delta, 300)
					}
					if got := [2]float32{navigation, tool}; got != start {
						t.Fatalf("hiding rail mid-drag did not restore drag-start preferences: widths=%v, want %v", got, start)
					}
					// Hidden rails must not keep keyboard focus or regain it on
					// restoration without a new native focus action.
					tt.Key(0, ui.KeyRight)
					o.Pane, o.NavigationClosed, o.ToolClosed = split.WorkbenchAll, false, false
					tt.Frame()
					tt.Key(0, ui.KeyRight)
					if got := [2]float32{navigation, tool}; got != start {
						t.Fatalf("hidden/restored rail retained focus: widths=%v, want %v", got, start)
					}
					tt.Key(0, ui.KeyTab)
					tt.Key(0, ui.KeyRight)
					if navigation != start[0]+10 || tool != start[1] {
						t.Fatalf("restored native rail unavailable: navigation=%v tool=%v", navigation, tool)
					}
				})
			}
		}
	}
}

func TestShellCapturedRailsFollowKeysAndIgnoreOtherRailClosure(t *testing.T) {
	for _, toolRail := range []bool{false, true} {
		t.Run(fmt.Sprintf("tool=%v", toolRail), func(t *testing.T) {
			navigation, tool := [2]float32{220, 260}, [2]float32{320, 380}
			reversed, closeOther := false, false
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Fill().Children(func() {
					order := [2]int{0, 1}
					if reversed {
						order = [2]int{1, 0}
					}
					for _, i := range order {
						c.Key(i)
						split.ShellLayout(c, split.ShellLayoutOptions{
							Width: 1400, NavigationWidth: &navigation[i], ToolWidth: &tool[i],
							NavigationClosed: i == 0 && closeOther && toolRail,
							ToolClosed:       i == 0 && closeOther && !toolRail,
							CardsClosed:      closeOther,
						}, split.ShellLayoutSlots{}).Height(300)
					}
				})
			}, 1400, 600)
			x, delta := float32(52+220), float32(20)
			if toolRail {
				x, delta = 1400-320, -20
			}
			tt.Press(x, 150)
			tt.Move(x+delta, 150)
			closeOther = true
			tt.Frame()
			tt.Move(x+2*delta, 150)
			reversed = true
			tt.Frame()
			// The old location now belongs to the other shell; native capture
			// must still address the original rail's keyed state.
			tt.Move(x+3*delta, 150)
			midNavigation, midTool := [2]float32{280, 260}, [2]float32{320, 380}
			if toolRail {
				midNavigation, midTool = [2]float32{220, 260}, [2]float32{380, 380}
			}
			if navigation != midNavigation || tool != midTool {
				t.Fatalf("rail ownership mid-drag: navigation=%v tool=%v, want %v %v", navigation, tool, midNavigation, midTool)
			}
			tt.CancelPress()
			tt.Move(x+4*delta, 150)
			wantNavigation, wantTool := [2]float32{220, 260}, [2]float32{320, 380}
			if navigation != wantNavigation || tool != wantTool {
				t.Fatalf("rail cancel rollback: navigation=%v tool=%v, want %v %v", navigation, tool, wantNavigation, wantTool)
			}
			closeOther = false
			tt.Frame()
			tt.Key(0, ui.KeyRight)
			if toolRail {
				wantTool[0] -= 10
			} else {
				wantNavigation[0] += 10
			}
			if navigation != wantNavigation || tool != wantTool {
				t.Fatalf("focused rail lost its key: navigation=%v tool=%v, want %v %v", navigation, tool, wantNavigation, wantTool)
			}
		})
	}
}

func TestShellNativeResetCompressionAndRestore(t *testing.T) {
	for _, toolRail := range []bool{false, true} {
		t.Run(fmt.Sprintf("tool=%v", toolRail), func(t *testing.T) {
			navigation, tool := float32(500), float32(600)
			closeOther := false
			var a, b, p ui.Handle
			var bounds [3]ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				w, _ := c.Size()
				c.Key("shell")
				split.ShellLayout(c, split.ShellLayoutOptions{
					Width: w, NavigationWidth: &navigation, ToolWidth: &tool,
					NavigationClosed: closeOther && toolRail, ToolClosed: closeOther && !toolRail,
				}, split.ShellLayoutSlots{
					Navigation:   func() { ui.Box(c).Fill().Bind(&a) },
					Conversation: func() { ui.Box(c).Fill().Bind(&b) },
					Tool:         func() { ui.Box(c).Fill().Bind(&p) },
				}).FillHeight()
				bounds = [3]ui.Rect{a.Bounds(c), b.Bounds(c), p.Bounds(c)}
			}, 1400, 600)
			tt.Frame()
			original := bounds
			tt.SetSize(900, 600)
			tt.Frame()
			if navigation != 500 || tool != 600 {
				t.Fatalf("compression overwrote preferences: %v %v", navigation, tool)
			}
			tt.SetSize(1400, 600)
			tt.Frame()
			if bounds != original {
				t.Fatalf("restore changed geometry: %v, want %v", bounds, original)
			}
			x := float32(52 + 500)
			if toolRail {
				x = 1400 - 600
			}
			tt.ClickAt(x, 300)
			tt.ClickAt(x, 300)
			wantNavigation, wantTool := float32(280), float32(600)
			if toolRail {
				wantNavigation, wantTool = 500, 340
			}
			if navigation != wantNavigation || tool != wantTool {
				t.Fatalf("native reset affected wrong preference: %v %v, want %v %v", navigation, tool, wantNavigation, wantTool)
			}
			tt.Advance(time.Second)
			closeOther = true
			tt.SetSize(240, 600)
			tt.Frame()
			// Derive the compressed rail from its displayed boundary, not
			// the saved preference. The other resizable region is closed.
			if toolRail {
				x = bounds[2].X
			} else {
				x = bounds[0].X + bounds[0].W
			}
			tt.Press(x, 300)
			if navigation != wantNavigation || tool != wantTool {
				t.Fatalf("compressed press overwrote preferences: %v %v", navigation, tool)
			}
			delta := float32(-20)
			if toolRail {
				delta = 20
			}
			tt.Move(x+delta, 300)
			midNav, midTool := wantNavigation, wantTool
			if toolRail {
				midTool = 127
			} else {
				midNav = 127
			}
			if navigation != midNav || tool != midTool {
				t.Fatalf("compressed drag did not use displayed width: %v %v, want %v %v", navigation, tool, midNav, midTool)
			}
			tt.CancelPress()
			tt.Move(x+2*delta, 300)
			if navigation != wantNavigation || tool != wantTool {
				t.Fatalf("compressed cancel did not restore drag-start preferences: %v %v, want %v %v", navigation, tool, wantNavigation, wantTool)
			}
			tt.SetSize(1400, 600)
			closeOther = false
			tt.Frame()
			if navigation != wantNavigation || tool != wantTool {
				t.Fatalf("cancel/restore overwrote preferences: %v %v", navigation, tool)
			}
		})
	}
}

func TestShellSlotsRetainNativeUndoAcrossHiddenModesAndReorder(t *testing.T) {
	type slotState struct {
		draft  string
		clicks int
	}
	var states [2][6]*slotState
	navigation, tool := [2]float32{220, 220}, [2]float32{320, 320}
	pane := split.WorkbenchAll
	closed, reversed := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		w, _ := c.Size()
		ui.Column(c).Fill().Children(func() {
			order := [2]int{0, 1}
			if reversed {
				order = [2]int{1, 0}
			}
			for _, i := range order {
				slot := func(j int) func() {
					return func() {
						box := ui.Column(c).Width(120).MaxWidthPercent(100).MinWidth(0)
						s := ui.Local(box, "slot-state", func() slotState { return slotState{} })
						states[i][j] = s
						box.Children(func() {
							ui.TextInput(c, &s.draft).Height(20).FillWidth().Label(fmt.Sprintf("field-%d-%d", i, j))
							ui.Button(c, fmt.Sprintf("action-%d-%d", i, j)).Height(18).OnClick(func() { s.clicks++ })
						})
					}
				}
				c.Key(i)
				split.ShellLayout(c, split.ShellLayoutOptions{
					Width: w, NavigationWidth: &navigation[i], ToolWidth: &tool[i],
					NavigationClosed: closed, ToolClosed: closed, CardsClosed: closed, Pane: pane,
				}, split.ShellLayoutSlots{
					NavigationRail: slot(0), Navigation: slot(1), Conversation: slot(2),
					Cards: slot(3), Tool: slot(4), ToolSwitch: slot(5),
				}).Height(300)
			}
		})
	}, 1400, 600)
	original := states
	for i := range states {
		for j := range states[i] {
			if err := tt.Click(fmt.Sprintf("field-%d-%d", i, j)); err != nil {
				t.Fatal(err)
			}
			tt.Type(fmt.Sprintf("draft-%d-%d", i, j))
		}
	}
	for j := range states[0] {
		label := fmt.Sprintf("field-0-%d", j)
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		closed, pane = true, split.WorkbenchConversation
		tt.Frame()
		staysVisible := j == 0 || j == 2 || j == 5
		if field, ok := tt.Access(label); ok != staysVisible || field.Focused != staysVisible {
			t.Fatalf("slot %d in conversation mode: accessible=%v focused=%v, want %v", j, ok, field.Focused, staysVisible)
		}
		closed, pane = false, split.WorkbenchAll
		tt.Frame()
		if field, ok := tt.Access(label); !ok || field.Focused != staysVisible {
			t.Fatalf("restored slot %d: accessible=%v focused=%v, want accessible with focus=%v", j, ok, field.Focused, staysVisible)
		}
	}
	closed, reversed = true, true
	tt.SetSize(390, 600)
	for _, mode := range []split.WorkbenchPane{split.WorkbenchConversation, split.WorkbenchTool, split.WorkbenchNavigation, split.WorkbenchAll} {
		pane = mode
		tt.Frame()
		if states != original {
			t.Fatalf("hidden mode %v or keyed reorder replaced slot-local state", mode)
		}
	}
	closed = false
	tt.SetSize(1400, 600)
	tt.Frame()
	for i := range states {
		for j, s := range states[i] {
			if want := fmt.Sprintf("draft-%d-%d", i, j); s.draft != want {
				t.Fatalf("slot %d/%d draft=%q, want %q", i, j, s.draft, want)
			}
			if err := tt.Click(fmt.Sprintf("field-%d-%d", i, j)); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Ctrl, ui.KeyZ)
			if s.draft != "" {
				t.Fatalf("slot %d/%d lost native undo: %q", i, j, s.draft)
			}
			if err := tt.Click(fmt.Sprintf("action-%d-%d", i, j)); err != nil {
				t.Fatal(err)
			}
		}
	}
	for i := range states {
		for j, s := range states[i] {
			if s.clicks != 1 {
				t.Fatalf("slot %d/%d deferred action targeted wrong state: clicks=%d", i, j, s.clicks)
			}
		}
	}
}

func TestShellSlotsBuildSynchronouslyWhileHiddenAndSettleWhenIdle(t *testing.T) {
	navigation, tool := float32(220), float32(320)
	pane := split.WorkbenchAll
	var calls [6]int
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(false))
		slot := func(i int) func() { return func() { calls[i]++ } }
		c.Key("shell")
		split.ShellLayout(c, split.ShellLayoutOptions{
			Width: 1400, NavigationWidth: &navigation, ToolWidth: &tool,
			NavigationClosed: true, ToolClosed: true, CardsClosed: true, Pane: pane,
		}, split.ShellLayoutSlots{
			NavigationRail: slot(0), Navigation: slot(1), Conversation: slot(2),
			Cards: slot(3), Tool: slot(4), ToolSwitch: slot(5),
		}).FillHeight()
		for i, n := range calls {
			if n != builds {
				t.Fatalf("slot %d did not build synchronously: calls=%d builds=%d", i, n, builds)
			}
		}
	}, 1400, 600)
	for _, mode := range []split.WorkbenchPane{split.WorkbenchAll, split.WorkbenchNavigation, split.WorkbenchConversation, split.WorkbenchTool} {
		pane = mode
		tt.Frame()
		tt.Advance(time.Second)
		before := builds
		tt.Advance(2 * time.Second)
		if builds != before || tt.FramePending() {
			t.Fatalf("pane %v keeps rebuilding while idle: %d -> %d, pending=%v", mode, before, builds, tt.FramePending())
		}
	}
}

func TestShellUsesLocalWidthAndCapsFloatingCards(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		name := "LTR"
		if dir == ui.RightToLeft {
			name = "RTL"
		}
		t.Run(name, func(t *testing.T) {
			navigation, tool := float32(220), float32(320)
			width, height := float32(900), float32(600)
			cardsClosed := false
			var conversation, cards, recovery ui.Handle
			var b1, b2, c2 ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Box(c).Width(width+40).Height(height).Padding(0, 20).Direction(dir).Children(func() {
					c.Key("shell")
					split.ShellLayout(c, split.ShellLayoutOptions{
						Width: width, NavigationWidth: &navigation, ToolWidth: &tool,
						NavigationClosed: true, ToolClosed: true, CardsClosed: cardsClosed,
					}, split.ShellLayoutSlots{
						Conversation: func() { ui.Box(c).Fill().Bind(&conversation) },
						Cards:        func() { ui.Box(c).FillWidth().Height(1000).MaxHeightPercent(100).MinHeight(0).Bind(&cards) },
						ToolSwitch:   func() { ui.Box(c).Fill().Bind(&recovery) },
					}).FillHeight()
				})
				b1, b2, c2 = conversation.Bounds(c), cards.Bounds(c), recovery.Bounds(c)
			}, 1400, 600)
			for _, size := range [][2]float32{{900, 600}, {280, 600}, {152, 600}, {280, 100}} {
				width, height = size[0], size[1]
				tt.Frame()
				tt.Frame() // Read the new committed bounds through persistent handles.
				wantB1X := float32(20 + 52)
				if dir == ui.RightToLeft {
					wantB1X = 20
				}
				if b1.X != wantB1X || b1.W != width-52 || b1.Y != 38 || b1.H != height-38 {
					t.Fatalf("shell did not use local bounded width: B1=%+v, want X=%v W=%v local width=%v", b1, wantB1X, width-52, width)
				}
				wantW, wantH := min(280, .9*b1.W, b1.W-16), min(.8*b1.H, b1.H-16)
				endInset := b1.X + b1.W - b2.X - b2.W - 16
				if dir == ui.RightToLeft {
					endInset = b2.X - b1.X - 16
				}
				for metric, delta := range map[string]float32{
					"end inset":  endInset,
					"top inset":  b2.Y - b1.Y - 16,
					"width cap":  b2.W - wantW,
					"height cap": b2.H - wantH,
				} {
					if math.Abs(float64(delta)) > .001 {
						t.Errorf("%s: delta=%v, B1=%+v B2=%+v", metric, delta, b1, b2)
					}
				}
				if c2.Y != 0 || c2.H != 37 || c2.X < wantB1X || c2.X+c2.W > wantB1X+width-52 {
					t.Fatalf("closed tool recovery escaped its 38 DIP header: %+v", c2)
				}
				before := b1
				cardsClosed = true
				tt.Frame()
				tt.Frame()
				if b1 != before {
					t.Fatalf("floating cards occupied layout width: %+v -> %+v", before, b1)
				}
				cardsClosed = false
				tt.Frame()
			}
		})
	}
}

func TestShellCompressedRailsLeaveConversationAndIndependentDividers(t *testing.T) {
	const wide = 1700
	width := float32(wide)
	navigation, tool := float32(1100), float32(320)
	var conversation, toolRegion ui.Handle
	var b1, c1 ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Box(c).Width(width+40).Padding(0, 20).FillHeight().Children(func() {
			c.Key("shell")
			split.ShellLayout(c, split.ShellLayoutOptions{
				Width: width, NavigationWidth: &navigation, ToolWidth: &tool,
			}, split.ShellLayoutSlots{
				Conversation: func() { ui.Box(c).Fill().Bind(&conversation) },
				Tool:         func() { ui.Box(c).Fill().Bind(&toolRegion) },
			}).FillHeight()
		})
		b1, c1 = conversation.Bounds(c), toolRegion.Bounds(c)
	}, wide+40, 600)
	tt.Frame()
	beforeB1, beforeC1 := b1, c1
	width = 780
	tt.Frame()
	tt.Frame()
	if b1.W <= 0 || c1.X+c1.W > 20+width || c1.W <= 0 {
		t.Fatalf("compressed shell lost a region: B1=%+v C1=%+v, host width=%v", b1, c1, width)
	}
	if navigation != 1100 || tool != 320 {
		t.Fatalf("compression changed preferences: A2=%v C1=%v", navigation, tool)
	}
	width = wide
	tt.Frame()
	tt.Frame()
	if b1 != beforeB1 || c1 != beforeC1 {
		t.Fatalf("restoring host width did not restore regions: B1=%+v C1=%+v; want %+v %+v", b1, c1, beforeB1, beforeC1)
	}
	width = 780
	tt.Frame()
	rail, ok := tt.AccessByRole(ui.RoleSplitter, "")
	if !ok {
		t.Fatal("compressed navigation divider is missing")
	}
	x, y := rail.Bounds.X+rail.Bounds.W/2, rail.Bounds.Y+rail.Bounds.H/2
	tt.Press(x, y)
	tt.Move(x-30, y)
	tt.Release(x-30, y)
	if navigation != 616 || tool != 320 {
		t.Fatalf("compressed navigation drag changed wrong widths: A2=%v C1=%v", navigation, tool)
	}
	tt.Frame()
	x = c1.X
	tt.Press(x, y)
	tt.Move(x+20, y)
	tt.Release(x+20, y)
	if navigation != 616 || tool != 50 {
		t.Fatalf("compressed tool drag changed wrong widths: A2=%v C1=%v", navigation, tool)
	}
}

func TestWorkbenchAndShellRTLDividersAndDragDirection(t *testing.T) {
	t.Run("WorkbenchLayout native dividers in RTL", func(t *testing.T) {
		const width = float32(1000)
		nav, tool := float32(240), float32(300)
		var navH, convH, toolH ui.Handle
		var navB, convB, toolB ui.Rect
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			split.WorkbenchLayout(c, split.WorkbenchLayoutOptions{
				Width:           width,
				NavigationWidth: &nav,
				ToolWidth:       &tool,
				ReduceMotion:    true,
			}, func() {
				ui.Box(c).Fill().Bind(&navH)
			}, func() {
				ui.Box(c).Fill().Bind(&convH)
			}, func() {
				ui.Box(c).Fill().Bind(&toolH)
			}).FillHeight()
			navB, convB, toolB = navH.Bounds(c), convH.Bounds(c), toolH.Bounds(c)
		}, 1000, 600)
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		tt.Frame()

		// RTL layout order: Tool (left) | Conversation (middle) | Navigation (right).
		if !(toolB.X < convB.X && convB.X < navB.X) {
			t.Fatalf("expected RTL pane order tool < conv < nav, got tool=%+v conv=%+v nav=%+v", toolB, convB, navB)
		}

		// Drag navigation divider left by 30 DIP -> expands right-side navigation pane.
		var nativeSplitters []ui.AccessInfo
		for _, info := range tt.AccessAll() {
			if info.Role == ui.RoleSplitter {
				nativeSplitters = append(nativeSplitters, info)
			}
		}
		if len(nativeSplitters) != 2 {
			t.Fatalf("expected 2 native splitters, got %d", len(nativeSplitters))
		}
		navDivX := nativeSplitters[0].Bounds.X + nativeSplitters[0].Bounds.W/2
		toolDivX := nativeSplitters[1].Bounds.X + nativeSplitters[1].Bounds.W/2
		navGapCenter := (convB.X + convB.W + navB.X) / 2
		toolGapCenter := (toolB.X + toolB.W + convB.X) / 2
		if math.Abs(float64(navDivX-navGapCenter)) > 1 {
			t.Fatalf("RTL native nav divider X=%.1f does not align with seam center %.1f (nav=%+v conv=%+v)", navDivX, navGapCenter, navB, convB)
		}
		if math.Abs(float64(toolDivX-toolGapCenter)) > 1 {
			t.Fatalf("RTL native tool divider X=%.1f does not align with seam center %.1f (tool=%+v conv=%+v)", toolDivX, toolGapCenter, toolB, convB)
		}
		tt.Press(navDivX, 300)
		tt.Move(navDivX-30, 300)
		tt.Release(navDivX-30, 300)
		tt.Frame()
		if nav != 270 {
			t.Fatalf("RTL native nav drag left: nav=%v, want 270 (divX=%.1f nav=%+v tool=%+v)", nav, navDivX, navB, toolB)
		}

		// Drag tool divider right by 25 DIP -> expands left-side tool pane.
		tt.Press(toolDivX, 300)
		tt.Move(toolDivX+25, 300)
		tt.Release(toolDivX+25, 300)
		tt.Frame()
		if tool != 325 {
			t.Fatalf("RTL native tool drag right: tool=%v, want 325 (divX=%.1f)", tool, toolDivX)
		}
	})

	t.Run("WorkbenchLayout bounded seamdividers in RTL", func(t *testing.T) {
		const width = float32(1000)
		nav, tool := float32(240), float32(300)
		var navH, convH, toolH ui.Handle
		var navB, convB, toolB ui.Rect
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			split.WorkbenchLayout(c, split.WorkbenchLayoutOptions{
				Width:           width,
				NavigationWidth: &nav,
				ToolWidth:       &tool,
				NavigationMin:   160,
				NavigationMax:   360,
				ToolMin:         200,
				ToolMax:         420,
				ConversationMin: 200,
				ReduceMotion:    true,
			}, func() {
				ui.Box(c).Fill().Bind(&navH)
			}, func() {
				ui.Box(c).Fill().Bind(&convH)
			}, func() {
				ui.Box(c).Fill().Bind(&toolH)
			}).FillHeight()
			navB, convB, toolB = navH.Bounds(c), convH.Bounds(c), toolH.Bounds(c)
		}, 1000, 600)
		tt.SetDirection(ui.RightToLeft)
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		if !(toolB.X < convB.X && convB.X < navB.X) {
			t.Fatalf("expected RTL bounded pane order tool < conv < nav, got tool=%+v conv=%+v nav=%+v", toolB, convB, navB)
		}

		// Verify divider hit targets sit on the RTL seams (nav divider near navB.X, tool divider near toolB.X+toolB.W).
		var splitters []ui.AccessInfo
		for _, info := range tt.AccessAll() {
			if info.Role == ui.RoleSplitter {
				splitters = append(splitters, info)
			}
		}
		if len(splitters) != 2 {
			t.Fatalf("expected 2 bounded splitters, got %d", len(splitters))
		}
		navDivCenter := splitters[0].Bounds.X + splitters[0].Bounds.W/2
		toolDivCenter := splitters[1].Bounds.X + splitters[1].Bounds.W/2
		if math.Abs(float64(navDivCenter-navB.X)) > 2 {
			t.Fatalf("RTL nav seamdivider center=%.1f does not align with nav left edge=%.1f", navDivCenter, navB.X)
		}
		if math.Abs(float64(toolDivCenter-(toolB.X+toolB.W))) > 2 {
			t.Fatalf("RTL tool seamdivider center=%.1f does not align with tool right edge=%.1f", toolDivCenter, toolB.X+toolB.W)
		}

		// Drag nav seamdivider left by 30 DIP -> expands nav from 240 to 270.
		tt.Press(navDivCenter, 300)
		tt.Move(navDivCenter-30, 300)
		tt.Release(navDivCenter-30, 300)
		tt.Frame()
		if nav != 270 {
			t.Fatalf("RTL bounded nav drag left: nav=%v, want 270", nav)
		}

		// Drag tool seamdivider right by 20 DIP -> expands tool from 300 to 320.
		tt.Press(toolDivCenter, 300)
		tt.Move(toolDivCenter+20, 300)
		tt.Release(toolDivCenter+20, 300)
		tt.Frame()
		if tool != 320 {
			t.Fatalf("RTL bounded tool drag right: tool=%v, want 320", tool)
		}
	})

	t.Run("ShellLayout panes and seamdividers in RTL", func(t *testing.T) {
		const width = float32(1200)
		nav, tool := float32(220), float32(320)
		var railH, navH, convH, toolH, headerH ui.Handle
		var railB, navB, convB, toolB, headerB ui.Rect
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			split.ShellLayout(c, split.ShellLayoutOptions{
				Width:           width,
				NavigationWidth: &nav,
				ToolWidth:       &tool,
				ReduceMotion:    true,
			}, split.ShellLayoutSlots{
				NavigationRail: func() { ui.Box(c).Fill().Bind(&railH) },
				Navigation:     func() { ui.Box(c).Fill().Bind(&navH) },
				Conversation:   func() { ui.Box(c).Fill().Bind(&convH) },
				Tool:           func() { ui.Box(c).Fill().Bind(&toolH) },
				ToolSwitch:     func() { ui.Box(c).Fill().Bind(&headerH) },
			}).FillHeight()
			railB, navB, convB, toolB, headerB = railH.Bounds(c), navH.Bounds(c), convH.Bounds(c), toolH.Bounds(c), headerH.Bounds(c)
		}, 1200, 640)
		tt.SetDirection(ui.RightToLeft)
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// RTL Shell order: C1 (left) < B1 (middle) < A2 (nav) < A1 (rail on far right).
		if !(toolB.X < convB.X && convB.X < navB.X && navB.X < railB.X) {
			t.Fatalf("expected RTL shell order tool < conv < nav < rail, got tool=%+v conv=%+v nav=%+v rail=%+v", toolB, convB, navB, railB)
		}
		// C2 header aligns over B1|C1 (from toolB.X to convB.X+convB.W).
		if math.Abs(float64(headerB.X-toolB.X)) > 1 || math.Abs(float64((headerB.X+headerB.W)-(convB.X+convB.W))) > 2 {
			t.Fatalf("RTL C2 header=%+v does not span B1|C1 [%v..%v]", headerB, toolB.X, convB.X+convB.W)
		}

		// Drag A2|B1 seamdivider left by 40 DIP -> increases nav from 220 to 260.
		navSeamX := navB.X - 0.5
		tt.Press(navSeamX, 320)
		tt.Move(navSeamX-40, 320)
		tt.Release(navSeamX-40, 320)
		tt.Frame()
		if nav != 260 {
			t.Fatalf("RTL shell nav drag left: nav=%v, want 260", nav)
		}

		// Drag B1|C1 seamdivider right by 35 DIP -> increases tool from 320 to 355.
		toolSeamX := toolB.X + toolB.W + 0.5
		tt.Press(toolSeamX, 320)
		tt.Move(toolSeamX+35, 320)
		tt.Release(toolSeamX+35, 320)
		tt.Frame()
		if tool != 355 {
			t.Fatalf("RTL shell tool drag right: tool=%v, want 355", tool)
		}
	})
}
