package split_test

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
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
					navigation := ui.NewSignal(float32(220))
					tool := ui.NewSignal(float32(320))
					navClosed := ui.NewSignal(false)
					toolClosed := ui.NewSignal(false)
					pane := ui.NewSignal(split.WorkbenchAll)

					h := testkit.New(t, func() {
						if shell {
							split.ShellLayout(split.ShellLayoutOptions{
								Width:                1400,
								NavigationWidth:      navigation,
								ToolWidth:            tool,
								NavigationClosedFunc: navClosed.Get,
								ToolClosedFunc:       toolClosed.Get,
								PaneFunc:             pane.Get,
							}, split.ShellLayoutSlots{}).Key("layout").Style(s.Height(s.Fill))
						} else {
							split.WorkbenchLayout(split.WorkbenchLayoutOptions{
								Width:                1400,
								NavigationWidth:      navigation,
								ToolWidth:            tool,
								NavigationReset:      220,
								ToolReset:            320,
								NavigationClosedFunc: navClosed.Get,
								ToolClosedFunc:       toolClosed.Get,
								PaneFunc:             pane.Get,
							}, func() {}, func() {}, func() {}).Key("layout").Style(s.Height(s.Fill))
						}
					}, testkit.WithSize(1400, 600), testkit.WithMode(theme.AppearanceLight))

					x, delta := float32(220), float32(20)
					if shell {
						x += 52
					}
					if toolRail {
						x, delta = 1400-320, -20
					}
					start := [2]float32{220, 320}
					h.Press(ui.Point{X: x, Y: 300}, 0)
					h.MoveTo(ui.Point{X: x + delta, Y: 300})
					midDrag := [2]float32{240, 320}
					if toolRail {
						midDrag = [2]float32{220, 340}
					}
					if got := [2]float32{navigation.Peek(), tool.Peek()}; got != midDrag {
						t.Fatalf("visible native drag: widths=%v, want %v", got, midDrag)
					}
					closeRail := transition.pane == split.WorkbenchAll
					pane.Set(transition.pane)
					if closeRail {
						navClosed.Set(!toolRail)
						toolClosed.Set(toolRail)
					}
					h.Frame()
					rail, visible := h.AccessByRole(ui.RoleSplitter, "")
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
					h.MoveTo(ui.Point{X: x + 2*delta, Y: 300})
					if transition.name == "close-restore" || transition.name == "pane-restore" {
						pane.Set(split.WorkbenchAll)
						navClosed.Set(false)
						toolClosed.Set(false)
						h.Frame()
						h.MoveTo(ui.Point{X: x + 3*delta, Y: 300})
						h.Release(ui.Point{X: x + 4*delta, Y: 300})
					} else {
						h.Release(ui.Point{X: x + 2*delta, Y: 300})
					}
					if got := [2]float32{navigation.Peek(), tool.Peek()}; got != start {
						t.Fatalf("hiding rail mid-drag did not restore drag-start preferences: widths=%v, want %v", got, start)
					}
					// Hidden rails must not keep keyboard focus or regain it on
					// restoration without a new native focus action.
					h.Key(0, ui.KeyRight)
					pane.Set(split.WorkbenchAll)
					navClosed.Set(false)
					toolClosed.Set(false)
					h.Frame()
					h.Key(0, ui.KeyRight)
					if got := [2]float32{navigation.Peek(), tool.Peek()}; got != start {
						t.Fatalf("hidden/restored rail retained focus: widths=%v, want %v", got, start)
					}
					h.Key(0, ui.KeyTab)
					h.Key(0, ui.KeyRight)
					if navigation.Peek() != start[0]+10 || tool.Peek() != start[1] {
						t.Fatalf("restored native rail unavailable: navigation=%v tool=%v", navigation.Peek(), tool.Peek())
					}
				})
			}
		}
	}
}

func TestShellCapturedRailsFollowKeysAndIgnoreOtherRailClosure(t *testing.T) {
	for _, toolRail := range []bool{false, true} {
		t.Run(fmt.Sprintf("tool=%v", toolRail), func(t *testing.T) {
			navigation := [2]*ui.Signal[float32]{ui.NewSignal(float32(220)), ui.NewSignal(float32(260))}
			tool := [2]*ui.Signal[float32]{ui.NewSignal(float32(320)), ui.NewSignal(float32(380))}
			order := ui.NewSignalFunc([]int{0, 1}, slices.Equal)
			closeOther := ui.NewSignal(false)

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.For(order, func(i int) int { return i }, func(i int) {
						split.ShellLayout(split.ShellLayoutOptions{
							Width:                1400,
							NavigationWidth:      navigation[i],
							ToolWidth:            tool[i],
							NavigationClosedFunc: func() bool { return i == 0 && closeOther.Get() && toolRail },
							ToolClosedFunc:       func() bool { return i == 0 && closeOther.Get() && !toolRail },
							CardsClosedFunc:      closeOther.Get,
						}, split.ShellLayoutSlots{}).Style(s.Height(300))
					})
				})
			}, testkit.WithSize(1400, 600), testkit.WithMode(theme.AppearanceDark))

			x, delta := float32(52+220), float32(20)
			if toolRail {
				x, delta = 1400-320, -20
			}
			h.Press(ui.Point{X: x, Y: 150}, 0)
			h.MoveTo(ui.Point{X: x + delta, Y: 150})
			closeOther.Set(true)
			h.Frame()
			h.MoveTo(ui.Point{X: x + 2*delta, Y: 150})
			order.Set([]int{1, 0})
			h.Frame()
			// The old location now belongs to the other shell; native capture
			// must still address the original rail's keyed state.
			h.MoveTo(ui.Point{X: x + 3*delta, Y: 150})
			midNavigation, midTool := [2]float32{280, 260}, [2]float32{320, 380}
			if toolRail {
				midNavigation, midTool = [2]float32{220, 260}, [2]float32{380, 380}
			}
			gotNav := [2]float32{navigation[0].Peek(), navigation[1].Peek()}
			gotTool := [2]float32{tool[0].Peek(), tool[1].Peek()}
			if gotNav != midNavigation || gotTool != midTool {
				t.Fatalf("rail ownership mid-drag: navigation=%v tool=%v, want %v %v", gotNav, gotTool, midNavigation, midTool)
			}
			h.CancelPress()
			h.MoveTo(ui.Point{X: x + 4*delta, Y: 150})
			wantNavigation, wantTool := [2]float32{220, 260}, [2]float32{320, 380}
			gotNav = [2]float32{navigation[0].Peek(), navigation[1].Peek()}
			gotTool = [2]float32{tool[0].Peek(), tool[1].Peek()}
			if gotNav != wantNavigation || gotTool != wantTool {
				t.Fatalf("rail cancel rollback: navigation=%v tool=%v, want %v %v", gotNav, gotTool, wantNavigation, wantTool)
			}
			closeOther.Set(false)
			h.Frame()
			h.Key(0, ui.KeyRight)
			if toolRail {
				wantTool[0] -= 10
			} else {
				wantNavigation[0] += 10
			}
			gotNav = [2]float32{navigation[0].Peek(), navigation[1].Peek()}
			gotTool = [2]float32{tool[0].Peek(), tool[1].Peek()}
			if gotNav != wantNavigation || gotTool != wantTool {
				t.Fatalf("focused rail lost its key: navigation=%v tool=%v, want %v %v", gotNav, gotTool, wantNavigation, wantTool)
			}
		})
	}
}

func TestShellNativeResetCompressionAndRestore(t *testing.T) {
	for _, toolRail := range []bool{false, true} {
		t.Run(fmt.Sprintf("tool=%v", toolRail), func(t *testing.T) {
			navigation := ui.NewSignal(float32(500))
			tool := ui.NewSignal(float32(600))
			closeOther := ui.NewSignal(false)
			var a, b, p ui.Element

			h := testkit.New(t, func() {
				size := ui.Current().Size()
				split.ShellLayout(split.ShellLayoutOptions{
					WidthFunc:            func() float32 { return size.Get().Width },
					NavigationWidth:      navigation,
					ToolWidth:            tool,
					NavigationClosedFunc: func() bool { return closeOther.Get() && toolRail },
					ToolClosedFunc:       func() bool { return closeOther.Get() && !toolRail },
				}, split.ShellLayoutSlots{
					Navigation:   func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&a) },
					Conversation: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&b) },
					Tool:         func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&p) },
				}).Key("shell").Style(s.Height(s.Fill))
			}, testkit.WithSize(1400, 600), testkit.WithMode(theme.AppearanceLight))
			h.Frame()
			original := [3]ui.Rect{a.Bounds(), b.Bounds(), p.Bounds()}

			h.Resize(900, 600)
			h.Frame()
			if navigation.Peek() != 500 || tool.Peek() != 600 {
				t.Fatalf("compression overwrote preferences: %v %v", navigation.Peek(), tool.Peek())
			}
			h.Resize(1400, 600)
			h.Frame()
			if got := [3]ui.Rect{a.Bounds(), b.Bounds(), p.Bounds()}; got != original {
				t.Fatalf("restore changed geometry: %v, want %v", got, original)
			}
			x := float32(52 + 500)
			if toolRail {
				x = 1400 - 600
			}
			h.ClickCount(ui.Point{X: x, Y: 300}, 2)
			wantNavigation, wantTool := float32(280), float32(600)
			if toolRail {
				wantNavigation, wantTool = 500, 340
			}
			if navigation.Peek() != wantNavigation || tool.Peek() != wantTool {
				t.Fatalf("native reset affected wrong preference: %v %v, want %v %v", navigation.Peek(), tool.Peek(), wantNavigation, wantTool)
			}
			h.Advance(time.Second)
			closeOther.Set(true)
			h.Resize(240, 600)
			h.Frame()
			// Derive the compressed rail from its displayed boundary, not the saved preference.
			if toolRail {
				x = p.Bounds().X
			} else {
				ab := a.Bounds()
				x = ab.X + ab.W
			}
			h.Press(ui.Point{X: x, Y: 300}, 0)
			if navigation.Peek() != wantNavigation || tool.Peek() != wantTool {
				t.Fatalf("compressed press overwrote preferences: %v %v", navigation.Peek(), tool.Peek())
			}
			delta := float32(-20)
			if toolRail {
				delta = 20
			}
			h.MoveTo(ui.Point{X: x + delta, Y: 300})
			midNav, midTool := wantNavigation, wantTool
			if toolRail {
				midTool = 127
			} else {
				midNav = 127
			}
			if navigation.Peek() != midNav || tool.Peek() != midTool {
				t.Fatalf("compressed drag did not use displayed width: %v %v, want %v %v", navigation.Peek(), tool.Peek(), midNav, midTool)
			}
			h.CancelPress()
			h.MoveTo(ui.Point{X: x + 2*delta, Y: 300})
			if navigation.Peek() != wantNavigation || tool.Peek() != wantTool {
				t.Fatalf("compressed cancel did not restore drag-start preferences: %v %v, want %v %v", navigation.Peek(), tool.Peek(), wantNavigation, wantTool)
			}
			h.Resize(1400, 600)
			closeOther.Set(false)
			h.Frame()
			if navigation.Peek() != wantNavigation || tool.Peek() != wantTool {
				t.Fatalf("cancel/restore overwrote preferences: %v %v", navigation.Peek(), tool.Peek())
			}
		})
	}
}

func TestShellSlotsRetainNativeUndoAcrossHiddenModesAndReorder(t *testing.T) {
	type slotState struct {
		draft  *ui.Signal[string]
		clicks int
		mounts int
	}
	var states [2][6]slotState
	for i := range states {
		for j := range states[i] {
			states[i][j].draft = ui.NewSignal("")
		}
	}
	navigation := [2]*ui.Signal[float32]{ui.NewSignal(float32(220)), ui.NewSignal(float32(220))}
	tool := [2]*ui.Signal[float32]{ui.NewSignal(float32(320)), ui.NewSignal(float32(320))}
	pane := ui.NewSignal(split.WorkbenchAll)
	closed := ui.NewSignal(false)
	order := ui.NewSignalFunc([]int{0, 1}, slices.Equal)

	h := testkit.New(t, func() {
		size := ui.Current().Size()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.For(order, func(i int) int { return i }, func(i int) {
				slot := func(j int) func() {
					return func() {
						st := &states[i][j]
						st.mounts++
						ui.Column().Style(s.Width(120), s.MaxWidth(s.Percent(100)), s.MinWidth(0)).Children(func() {
							ui.TextInput(st.draft).Style(s.Height(20), s.Width(s.Fill)).Label(fmt.Sprintf("field-%d-%d", i, j))
							ui.Button(fmt.Sprintf("action-%d-%d", i, j)).Style(s.Height(18)).OnClick(func() { st.clicks++ })
						})
					}
				}
				split.ShellLayout(split.ShellLayoutOptions{
					WidthFunc:            func() float32 { return size.Get().Width },
					NavigationWidth:      navigation[i],
					ToolWidth:            tool[i],
					NavigationClosedFunc: closed.Get,
					ToolClosedFunc:       closed.Get,
					CardsClosedFunc:      closed.Get,
					PaneFunc:             pane.Get,
				}, split.ShellLayoutSlots{
					NavigationRail: slot(0), Navigation: slot(1), Conversation: slot(2),
					Cards: slot(3), Tool: slot(4), ToolSwitch: slot(5),
				}).Style(s.Height(300))
			})
		})
	}, testkit.WithSize(1400, 600), testkit.WithMode(theme.AppearanceDark))

	for i := range states {
		for j := range states[i] {
			h.MustClick(fmt.Sprintf("field-%d-%d", i, j))
			h.Type(fmt.Sprintf("draft-%d-%d", i, j))
		}
	}
	for j := range states[0] {
		label := fmt.Sprintf("field-0-%d", j)
		h.MustClick(label)
		closed.Set(true)
		pane.Set(split.WorkbenchConversation)
		h.Frame()
		staysVisible := j == 0 || j == 2 || j == 5
		if field, ok := h.AccessNamed(label); ok != staysVisible || field.Focused != staysVisible {
			t.Fatalf("slot %d in conversation mode: accessible=%v focused=%v, want %v", j, ok, field.Focused, staysVisible)
		}
		closed.Set(false)
		pane.Set(split.WorkbenchAll)
		h.Frame()
		if field, ok := h.AccessNamed(label); !ok || field.Focused != staysVisible {
			t.Fatalf("restored slot %d: accessible=%v focused=%v, want accessible with focus=%v", j, ok, field.Focused, staysVisible)
		}
	}
	closed.Set(true)
	order.Set([]int{1, 0})
	h.Resize(390, 600)
	for _, mode := range []split.WorkbenchPane{split.WorkbenchConversation, split.WorkbenchTool, split.WorkbenchNavigation, split.WorkbenchAll} {
		pane.Set(mode)
		h.Frame()
		for i := range states {
			for j := range states[i] {
				if states[i][j].mounts != 1 {
					t.Fatalf("hidden mode %v or keyed reorder remounted slot %d/%d (%d times)", mode, i, j, states[i][j].mounts)
				}
			}
		}
	}
	closed.Set(false)
	h.Resize(1400, 600)
	h.Frame()
	for i := range states {
		for j := range states[i] {
			st := &states[i][j]
			if want := fmt.Sprintf("draft-%d-%d", i, j); st.draft.Peek() != want {
				t.Fatalf("slot %d/%d draft=%q, want %q", i, j, st.draft.Peek(), want)
			}
			h.MustClick(fmt.Sprintf("field-%d-%d", i, j))
			h.Key(ui.Ctrl, ui.KeyZ)
			if st.draft.Peek() != "" {
				t.Fatalf("slot %d/%d lost native undo: %q", i, j, st.draft.Peek())
			}
			h.MustClick(fmt.Sprintf("action-%d-%d", i, j))
		}
	}
	for i := range states {
		for j := range states[i] {
			if states[i][j].clicks != 1 {
				t.Fatalf("slot %d/%d deferred action targeted wrong state: clicks=%d", i, j, states[i][j].clicks)
			}
		}
	}
}

func TestShellSlotsMountOnceWhileHiddenAndSettleWhenIdle(t *testing.T) {
	navigation := ui.NewSignal(float32(220))
	tool := ui.NewSignal(float32(320))
	pane := ui.NewSignal(split.WorkbenchAll)
	var calls [6]int

	h := testkit.New(t, func() {
		slot := func(i int) func() { return func() { calls[i]++ } }
		split.ShellLayout(split.ShellLayoutOptions{
			Width:            1400,
			NavigationWidth:  navigation,
			ToolWidth:        tool,
			NavigationClosed: true,
			ToolClosed:       true,
			CardsClosed:      true,
			PaneFunc:         pane.Get,
		}, split.ShellLayoutSlots{
			NavigationRail: slot(0), Navigation: slot(1), Conversation: slot(2),
			Cards: slot(3), Tool: slot(4), ToolSwitch: slot(5),
		}).Key("shell").Style(s.Height(s.Fill))
	}, testkit.WithSize(1400, 600), testkit.WithMode(theme.AppearanceLight))

	for _, mode := range []split.WorkbenchPane{split.WorkbenchAll, split.WorkbenchNavigation, split.WorkbenchConversation, split.WorkbenchTool} {
		pane.Set(mode)
		h.Frame()
		if calls != [6]int{1, 1, 1, 1, 1, 1} {
			t.Fatalf("pane %v remounted slots: calls=%v", mode, calls)
		}
		h.Advance(2 * time.Second)
		if h.FrameRequested() || h.Timers() > 0 {
			t.Fatalf("pane %v keeps scheduling frames while idle: pending=%v timers=%d", mode, h.FrameRequested(), h.Timers())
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
			navigation := ui.NewSignal(float32(220))
			tool := ui.NewSignal(float32(320))
			width := ui.NewSignal(float32(900))
			height := ui.NewSignal(float32(600))
			cardsClosed := ui.NewSignal(false)
			var conversation, cards, recovery ui.Element

			h := testkit.New(t, func() {
				ui.Box().Direction(dir).Style(
					s.Padding(0, 20),
					s.Dynamic(func() s.Attr {
						return s.Of(s.Width(width.Get()+40), s.Height(height.Get()))
					}),
				).Children(func() {
					split.ShellLayout(split.ShellLayoutOptions{
						WidthFunc:        width.Get,
						NavigationWidth:  navigation,
						ToolWidth:        tool,
						NavigationClosed: true,
						ToolClosed:       true,
						CardsClosedFunc:  cardsClosed.Get,
					}, split.ShellLayoutSlots{
						Conversation: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&conversation) },
						Cards: func() {
							ui.Box().Style(s.Width(s.Fill), s.Height(1000), s.MaxHeight(s.Percent(100)), s.MinHeight(0)).Ref(&cards)
						},
						ToolSwitch: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&recovery) },
					}).Key("shell").Style(s.Height(s.Fill))
				})
			}, testkit.WithSize(1400, 600), testkit.WithMode(theme.AppearanceLight))

			for _, size := range [][2]float32{{900, 600}, {280, 600}, {152, 600}, {280, 100}} {
				width.Set(size[0])
				height.Set(size[1])
				h.Frame()
				b1, b2, c2 := conversation.Bounds(), cards.Bounds(), recovery.Bounds()
				wantB1X := float32(20 + 52)
				if dir == ui.RightToLeft {
					wantB1X = 20
				}
				if b1.X != wantB1X || b1.W != size[0]-52 || b1.Y != 38 || b1.H != size[1]-38 {
					t.Fatalf("shell did not use local bounded width: B1=%+v, want X=%v W=%v local width=%v", b1, wantB1X, size[0]-52, size[0])
				}
				wantW, wantH := min(280, 0.9*b1.W, b1.W-16), min(0.8*b1.H, b1.H-16)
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
					if math.Abs(float64(delta)) > 0.01 {
						t.Errorf("%s: delta=%v, B1=%+v B2=%+v", metric, delta, b1, b2)
					}
				}
				if c2.Y != 0 || c2.H != 37 || c2.X < wantB1X || c2.X+c2.W > wantB1X+size[0]-52 {
					t.Fatalf("closed tool recovery escaped its 38 DIP header: %+v", c2)
				}
				before := b1
				cardsClosed.Set(true)
				h.Frame()
				if got := conversation.Bounds(); got != before {
					t.Fatalf("floating cards occupied layout width: %+v -> %+v", before, got)
				}
				cardsClosed.Set(false)
				h.Frame()
			}
		})
	}
}

func TestShellCompressedRailsLeaveConversationAndIndependentDividers(t *testing.T) {
	const wide = 1700
	width := ui.NewSignal(float32(wide))
	navigation := ui.NewSignal(float32(1100))
	tool := ui.NewSignal(float32(320))
	var conversation, toolRegion ui.Element

	h := testkit.New(t, func() {
		ui.Box().Style(
			s.Padding(0, 20),
			s.Height(s.Fill),
			s.Dynamic(func() s.Attr { return s.Width(width.Get() + 40) }),
		).Children(func() {
			split.ShellLayout(split.ShellLayoutOptions{
				WidthFunc:       width.Get,
				NavigationWidth: navigation,
				ToolWidth:       tool,
			}, split.ShellLayoutSlots{
				Conversation: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&conversation) },
				Tool:         func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&toolRegion) },
			}).Key("shell").Style(s.Height(s.Fill))
		})
	}, testkit.WithSize(wide+40, 600), testkit.WithMode(theme.AppearanceLight))

	h.Frame()
	beforeB1, beforeC1 := conversation.Bounds(), toolRegion.Bounds()
	width.Set(780)
	h.Frame()
	b1, c1 := conversation.Bounds(), toolRegion.Bounds()
	if b1.W <= 0 || c1.X+c1.W > 20+780 || c1.W <= 0 {
		t.Fatalf("compressed shell lost a region: B1=%+v C1=%+v, host width=780", b1, c1)
	}
	if navigation.Peek() != 1100 || tool.Peek() != 320 {
		t.Fatalf("compression changed preferences: A2=%v C1=%v", navigation.Peek(), tool.Peek())
	}
	width.Set(wide)
	h.Frame()
	if conversation.Bounds() != beforeB1 || toolRegion.Bounds() != beforeC1 {
		t.Fatalf("restoring host width did not restore regions: B1=%+v C1=%+v; want %+v %+v", conversation.Bounds(), toolRegion.Bounds(), beforeB1, beforeC1)
	}
	width.Set(780)
	h.Frame()
	rail, ok := h.AccessByRole(ui.RoleSplitter, "")
	if !ok {
		t.Fatal("compressed navigation divider is missing")
	}
	x, y := rail.Bounds.X+rail.Bounds.W/2, rail.Bounds.Y+rail.Bounds.H/2
	h.Press(ui.Point{X: x, Y: y}, 0)
	h.MoveTo(ui.Point{X: x - 30, Y: y})
	h.Release(ui.Point{X: x - 30, Y: y})
	if navigation.Peek() != 616 || tool.Peek() != 320 {
		t.Fatalf("compressed navigation drag changed wrong widths: A2=%v C1=%v", navigation.Peek(), tool.Peek())
	}
	h.Frame()
	x = toolRegion.Bounds().X
	h.Press(ui.Point{X: x, Y: y}, 0)
	h.MoveTo(ui.Point{X: x + 20, Y: y})
	h.Release(ui.Point{X: x + 20, Y: y})
	if navigation.Peek() != 616 || tool.Peek() != 50 {
		t.Fatalf("compressed tool drag changed wrong widths: A2=%v C1=%v", navigation.Peek(), tool.Peek())
	}
}

func TestWorkbenchAndShellRTLDividersAndDragDirection(t *testing.T) {
	t.Run("WorkbenchLayout native dividers in RTL", func(t *testing.T) {
		const width = float32(1000)
		nav := ui.NewSignal(float32(240))
		tool := ui.NewSignal(float32(300))
		var navEl, convEl, toolEl ui.Element

		h := testkit.New(t, func() {
			split.WorkbenchLayout(split.WorkbenchLayoutOptions{
				Width:           width,
				NavigationWidth: nav,
				ToolWidth:       tool,
				ReduceMotion:    true,
			},
				func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&navEl) },
				func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&convEl) },
				func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&toolEl) },
			).Style(s.Height(s.Fill))
		}, testkit.WithSize(1000, 600), testkit.WithMode(theme.AppearanceLight))

		h.SetDirection(ui.RightToLeft)
		h.Frame()
		h.Frame()

		navB, convB, toolB := navEl.Bounds(), convEl.Bounds(), toolEl.Bounds()
		if !(toolB.X < convB.X && convB.X < navB.X) {
			t.Fatalf("expected RTL pane order tool < conv < nav, got tool=%+v conv=%+v nav=%+v", toolB, convB, navB)
		}

		var nativeSplitters []ui.AccessInfo
		for _, info := range h.AccessAll() {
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
		h.Press(ui.Point{X: navDivX, Y: 300}, 0)
		h.MoveTo(ui.Point{X: navDivX - 30, Y: 300})
		h.Release(ui.Point{X: navDivX - 30, Y: 300})
		h.Frame()
		if nav.Peek() != 270 {
			t.Fatalf("RTL native nav drag left: nav=%v, want 270 (divX=%.1f nav=%+v tool=%+v)", nav.Peek(), navDivX, navB, toolB)
		}

		h.Press(ui.Point{X: toolDivX, Y: 300}, 0)
		h.MoveTo(ui.Point{X: toolDivX + 25, Y: 300})
		h.Release(ui.Point{X: toolDivX + 25, Y: 300})
		h.Frame()
		if tool.Peek() != 325 {
			t.Fatalf("RTL native tool drag right: tool=%v, want 325 (divX=%.1f)", tool.Peek(), toolDivX)
		}
	})

	t.Run("WorkbenchLayout bounded seamdividers in RTL", func(t *testing.T) {
		const width = float32(1000)
		nav := ui.NewSignal(float32(240))
		tool := ui.NewSignal(float32(300))
		var navEl, convEl, toolEl ui.Element

		h := testkit.New(t, func() {
			split.WorkbenchLayout(split.WorkbenchLayoutOptions{
				Width:           width,
				NavigationWidth: nav,
				ToolWidth:       tool,
				NavigationMin:   160,
				NavigationMax:   360,
				ToolMin:         200,
				ToolMax:         420,
				ConversationMin: 200,
				ReduceMotion:    true,
			},
				func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&navEl) },
				func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&convEl) },
				func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&toolEl) },
			).Style(s.Height(s.Fill))
		}, testkit.WithSize(1000, 600), testkit.WithMode(theme.AppearanceLight))

		h.SetDirection(ui.RightToLeft)
		h.SetLocale("en")
		h.Frame()
		h.Frame()

		navB, convB, toolB := navEl.Bounds(), convEl.Bounds(), toolEl.Bounds()
		if !(toolB.X < convB.X && convB.X < navB.X) {
			t.Fatalf("expected RTL bounded pane order tool < conv < nav, got tool=%+v conv=%+v nav=%+v", toolB, convB, navB)
		}

		var splitters []ui.AccessInfo
		for _, info := range h.AccessAll() {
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

		h.Press(ui.Point{X: navDivCenter, Y: 300}, 0)
		h.MoveTo(ui.Point{X: navDivCenter - 30, Y: 300})
		h.Release(ui.Point{X: navDivCenter - 30, Y: 300})
		h.Frame()
		if nav.Peek() != 270 {
			t.Fatalf("RTL bounded nav drag left: nav=%v, want 270", nav.Peek())
		}

		h.Press(ui.Point{X: toolDivCenter, Y: 300}, 0)
		h.MoveTo(ui.Point{X: toolDivCenter + 20, Y: 300})
		h.Release(ui.Point{X: toolDivCenter + 20, Y: 300})
		h.Frame()
		if tool.Peek() != 320 {
			t.Fatalf("RTL bounded tool drag right: tool=%v, want 320", tool.Peek())
		}
	})

	t.Run("ShellLayout panes and seamdividers in RTL", func(t *testing.T) {
		const width = float32(1200)
		nav := ui.NewSignal(float32(220))
		tool := ui.NewSignal(float32(320))
		var railEl, navEl, convEl, toolEl, headerEl ui.Element

		h := testkit.New(t, func() {
			split.ShellLayout(split.ShellLayoutOptions{
				Width:           width,
				NavigationWidth: nav,
				ToolWidth:       tool,
				ReduceMotion:    true,
			}, split.ShellLayoutSlots{
				NavigationRail: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&railEl) },
				Navigation:     func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&navEl) },
				Conversation:   func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&convEl) },
				Tool:           func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&toolEl) },
				ToolSwitch:     func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&headerEl) },
			}).Style(s.Height(s.Fill))
		}, testkit.WithSize(1200, 640), testkit.WithMode(theme.AppearanceLight))

		h.SetDirection(ui.RightToLeft)
		h.SetLocale("en")
		h.Frame()
		h.Frame()

		railB, navB, convB, toolB, headerB := railEl.Bounds(), navEl.Bounds(), convEl.Bounds(), toolEl.Bounds(), headerEl.Bounds()
		if !(toolB.X < convB.X && convB.X < navB.X && navB.X < railB.X) {
			t.Fatalf("expected RTL shell order tool < conv < nav < rail, got tool=%+v conv=%+v nav=%+v rail=%+v", toolB, convB, navB, railB)
		}
		if math.Abs(float64(headerB.X-toolB.X)) > 1 || math.Abs(float64((headerB.X+headerB.W)-(convB.X+convB.W))) > 2 {
			t.Fatalf("RTL C2 header=%+v does not span B1|C1 [%v..%v]", headerB, toolB.X, convB.X+convB.W)
		}

		navSeamX := navB.X - 0.5
		h.Press(ui.Point{X: navSeamX, Y: 320}, 0)
		h.MoveTo(ui.Point{X: navSeamX - 40, Y: 320})
		h.Release(ui.Point{X: navSeamX - 40, Y: 320})
		h.Frame()
		if nav.Peek() != 260 {
			t.Fatalf("RTL shell nav drag left: nav=%v, want 260", nav.Peek())
		}

		toolSeamX := toolB.X + toolB.W + 0.5
		h.Press(ui.Point{X: toolSeamX, Y: 320}, 0)
		h.MoveTo(ui.Point{X: toolSeamX + 35, Y: 320})
		h.Release(ui.Point{X: toolSeamX + 35, Y: 320})
		h.Frame()
		if tool.Peek() != 355 {
			t.Fatalf("RTL shell tool drag right: tool=%v, want 355", tool.Peek())
		}
	})
}
