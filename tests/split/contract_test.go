package split_test

import (
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func absChannel(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }

func TestSplitLiveThemeSwitchAndDynamicThemedSubtree(t *testing.T) {
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			split.TitleBar(split.TitleBarOptions{Chrome: split.ChromeWindows})
		})
	}, testkit.WithSize(900, 240), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight}), testkit.WithReduceMotion(true))

	sample := func(mode theme.AppearanceMode, hc bool) {
		h.SetAppearanceOptions(theme.AppearanceOptions{Mode: mode, HighContrast: hc})
		h.Frame()
		tok := theme.Resolve(mode, hc)
		expected := split.ChromeSurface(tok)
		comp := theme.Composite(expected, tok.Surface.Canvas)
		want := color.RGBA{R: comp.R, G: comp.G, B: comp.B, A: 255}
		got := h.Image().RGBAAt(200, 16)
		if max(absChannel(got.R, want.R), absChannel(got.G, want.G), absChannel(got.B, want.B)) > 2 {
			t.Fatalf("live mode=%s hc=%v titlebar pixel=%v want=%v", mode, hc, got, want)
		}
	}
	sample(theme.AppearanceLight, false)
	sample(theme.AppearanceDark, false)
	sample(theme.AppearanceBlack, false)
	sample(theme.AppearanceBlack, true)
	if got, want := split.ChromeSurface(nil), split.ChromeSurface(theme.TokensPtrFor(nil)); got != want {
		t.Fatalf("ChromeSurface(nil) outside window = %v, want %v", got, want)
	}

	// Dynamic ui.Themed(signal) subtree switch updates TitleBar surface live.
	subTheme := ui.NewSignal(theme.Resolve(theme.AppearanceLight, false).Native)
	hSub := testkit.New(t, func() {
		ui.Themed(subTheme).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			split.TitleBar(split.TitleBarOptions{Chrome: split.ChromeWindows})
		})
	}, testkit.WithSize(400, 80), testkit.WithMode(theme.AppearanceLight))

	lightPx := hSub.Image().RGBAAt(200, 16)
	subTheme.Set(theme.Resolve(theme.AppearanceDark, false).Native)
	hSub.Frame()
	hSub.Frame()
	darkPx := hSub.Image().RGBAAt(200, 16)
	if lightPx == darkPx {
		t.Fatalf("dynamic ui.Themed(signal) did not repaint TitleBar: light=%v dark=%v", lightPx, darkPx)
	}
}

func TestSplitStaticNilAndConstantClosuresHaveZeroStaticEffects(t *testing.T) {
	var nilSig *ui.Signal[float32]

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			split.TitleBar(split.TitleBarOptions{
				Chrome:    split.ChromeWindows,
				Height:    34,
				RailWidth: 44,
				Label:     prop.Str("Static bar"),
				WindowControls: &split.WindowControlsOptions{
					ButtonWidth:      46,
					Maximized:        prop.False,
					MinimizeDisabled: prop.True,
				},
			})
			split.Layout(split.Options{
				Width:     600,
				SideWidth: nilSig,
				Reset:     200,
				Mode:      func() split.SplitMode { return split.Both },
			}, nil, nil).Style(s.Height(80))
		})
	}, testkit.WithSize(600, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	h.Frame()
	if h.FrameRequested() || h.Timers() > 0 {
		t.Fatalf("static/nil split controls scheduled idle work: pending=%v timers=%d", h.FrameRequested(), h.Timers())
	}
}

func TestSplitDividerFocusLossAndSecondaryButtonRollback(t *testing.T) {
	w := ui.NewSignal(float32(220))
	commits := 0
	var focusTarget ui.Element

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Button("Steal focus").Ref(&focusTarget).Style(s.Height(28))
			split.Layout(split.Options{
				Width:         900,
				SideWidth:     w,
				Reset:         220,
				OnWidthCommit: func(float32) { commits++ },
			}, nil, nil).Style(s.Grow(1))
		})
	}, testkit.WithSize(900, 360), testkit.WithMode(theme.AppearanceDark))

	// 1. Focus loss mid-drag rolls back uncommitted drag with zero commit.
	div, ok := h.AccessByRole(ui.RoleSplitter, "")
	if !ok {
		t.Fatal("missing splitter")
	}
	x, y := div.Bounds.X+div.Bounds.W/2, div.Bounds.Y+div.Bounds.H/2
	h.Press(ui.Point{X: x, Y: y}, 0)
	h.MoveTo(ui.Point{X: x + 25, Y: y})
	if w.Peek() == 220 {
		t.Fatal("drag did not start")
	}
	focusTarget.Focus(ui.FocusOptions{PreventScroll: true})
	h.Frame()
	h.MoveTo(ui.Point{X: x + 45, Y: y})
	h.Release(ui.Point{X: x + 45, Y: y})
	h.Frame()
	if w.Peek() != 220 || commits != 0 {
		t.Fatalf("focus loss did not roll back drag: w=%v commits=%d", w.Peek(), commits)
	}

	// 2. Secondary-button capture break rolls back uncommitted drag with zero commit.
	h.Advance(time.Second)
	div, _ = h.AccessByRole(ui.RoleSplitter, "")
	x, y = div.Bounds.X+div.Bounds.W/2, div.Bounds.Y+div.Bounds.H/2
	h.Press(ui.Point{X: x, Y: y}, 0)
	h.MoveTo(ui.Point{X: x + 25, Y: y})
	if w.Peek() == 220 {
		t.Fatal("second drag did not start")
	}
	h.PressButton(ui.Point{X: x + 25, Y: y}, 1, 1)
	h.ReleaseButton(ui.Point{X: x + 25, Y: y}, 1)
	h.Release(ui.Point{X: x + 25, Y: y})
	h.Frame()
	if w.Peek() != 220 || commits != 0 {
		t.Fatalf("secondary-button break did not roll back drag: w=%v commits=%d", w.Peek(), commits)
	}
}

func TestSplitCallerRootSlotsNotClobbered(t *testing.T) {
	drawCount, drawOverCount, hoverCount := 0, 0, 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			tb := split.TitleBar(split.TitleBarOptions{
				Chrome: split.ChromeWindows,
				WindowControls: &split.WindowControlsOptions{
					OnClose: func() {},
				},
			})
			tb.Draw(func(*ui.Painter, ui.Rect) { drawCount++ })
			tb.DrawOver(func(*ui.Painter, ui.Rect) { drawOverCount++ })
			tb.OnHover(func(bool) { hoverCount++ })
		})
	}, testkit.WithSize(800, 300), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

	h.MoveTo(ui.Point{X: 100, Y: 16})
	h.Frame()
	if drawCount < 1 || drawOverCount < 1 || hoverCount < 1 {
		t.Fatalf("caller root slots were clobbered: draw=%d drawOver=%d hover=%d", drawCount, drawOverCount, hoverCount)
	}
}

func TestSplitSecondaryPressOnSiblingCancelsDragAndKeepsKeyboardActive(t *testing.T) {
	w := ui.NewSignal(float32(220))
	commits := 0
	siblingClicks := 0

	h := testkit.New(t, func() {
		ui.Row().Style(s.Size(960, 260)).Children(func() {
			split.Layout(split.Options{
				Width:         800,
				SideWidth:     w,
				Reset:         220,
				OnWidthCommit: func(float32) { commits++ },
			}, func() { ui.Text("Main") }, func() { ui.Text("Side") }).Style(s.Size(800, 260))
			ui.ButtonBase().
				Style(s.Size(160, 260)).
				Label("Sibling Button").
				OnClick(func() { siblingClicks++ })
		})
	}, testkit.WithSize(960, 260), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	r, ok := h.Find("Divider")
	if !ok {
		t.Fatal("missing native SplitLayout divider")
	}
	dividerX, dividerY := r.X+r.W/2, r.Y+100

	// Drag primary button on rail to produce preview width, move onto
	// sibling button, press & release secondary button (button=2) on
	// sibling, then release primary button.
	h.Press(ui.Point{X: dividerX, Y: dividerY}, 0)
	h.MoveTo(ui.Point{X: dividerX + 40, Y: dividerY})
	if w.Peek() == 220 {
		t.Fatal("drag did not write preview width")
	}
	sib := ui.Point{X: 880, Y: 130}
	h.MoveTo(sib)
	h.PressButton(sib, 2, 1)
	h.ReleaseButton(sib, 2)
	h.Release(sib)
	h.Frame()

	if w.Peek() != 220 || commits != 0 || siblingClicks != 0 {
		t.Fatalf("sibling secondary press did not roll back cleanly: w=%v commits=%d siblingClicks=%d", w.Peek(), commits, siblingClicks)
	}

	// Keyboard resize must work immediately afterwards.
	for range 6 {
		if h.Focused("Divider") {
			break
		}
		h.Key(0, ui.KeyTab)
	}
	beforeKey := w.Peek()
	h.Key(0, ui.KeyRight)
	if w.Peek() == beforeKey {
		t.Fatalf("arrow key ignored after sibling secondary cancel (w=%v)", w.Peek())
	}
}

func TestSplitDragRollbackPreservesNewerHostWritesAndKeyboardCommits(t *testing.T) {
	w := ui.NewSignal(float32(220))
	commits := 0
	h := testkit.New(t, func() {
		split.Layout(split.Options{
			Width:         800,
			SideWidth:     w,
			Reset:         220,
			OnWidthCommit: func(float32) { commits++ },
		}, func() { ui.Text("Main") }, func() { ui.Text("Side") }).Style(s.Size(800, 260))
	}, testkit.WithSize(800, 260), testkit.WithMode(theme.AppearanceDark))

	h.SetLocale("en")
	divRect := func() ui.Rect {
		r, ok := h.Find("Divider")
		if !ok {
			t.Fatal("missing Divider")
		}
		return r
	}

	// 1. Drag preview 220 -> ~260, host writes 300, Escape must keep 300.
	r := divRect()
	h.Press(ui.Point{X: r.X, Y: r.Y + 80}, 0)
	h.MoveTo(ui.Point{X: r.X - 40, Y: r.Y + 80})
	if w.Peek() == 220 {
		t.Fatal("drag did not preview")
	}
	w.Set(300)
	h.Key(0, ui.KeyEscape)
	h.Release(ui.Point{X: r.X - 40, Y: r.Y + 80})
	h.Frame()
	if w.Peek() != 300 || commits != 0 {
		t.Fatalf("native rollback overwrote host write: w=%v commits=%d", w.Peek(), commits)
	}

	// 2. Press without moving, host writes 340, Escape must keep 340.
	r = divRect()
	h.Press(ui.Point{X: r.X, Y: r.Y + 80}, 0)
	w.Set(340)
	h.Key(0, ui.KeyEscape)
	h.Release(ui.Point{X: r.X, Y: r.Y + 80})
	h.Frame()
	if w.Peek() != 340 || commits != 0 {
		t.Fatalf("press-without-move rollback overwrote host write: w=%v commits=%d", w.Peek(), commits)
	}

	// 3. Keyboard step during active drag ends the drag so later Escape/release keeps keyboard commit.
	w.Set(220)
	h.Frame()
	r = divRect()
	h.Press(ui.Point{X: r.X, Y: r.Y + 80}, 0)
	h.MoveTo(ui.Point{X: r.X - 40, Y: r.Y + 80})
	h.Key(0, ui.KeyLeft) // side width increases when moving divider left
	committedByKey := w.Peek()
	h.Key(0, ui.KeyEscape)
	h.Release(ui.Point{X: r.X - 40, Y: r.Y + 80})
	h.Frame()
	if w.Peek() != committedByKey || commits != 1 {
		t.Fatalf("keyboard edit mid-drag rolled back or miscounted commits: w=%v want=%v commits=%d", w.Peek(), committedByKey, commits)
	}
}

func TestSplitDisabledContract(t *testing.T) {
	t.Run("WindowControls", func(t *testing.T) {
		var calls int
		maximized := ui.NewSignal(false)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return split.WindowControls(split.WindowControlsOptions{
					MinimizeLabel:    prop.Str("Minimize"),
					MaximizeLabel:    prop.Str("Maximize"),
					RestoreLabel:     prop.Str("Restore"),
					CloseLabel:       prop.Str("Close"),
					Maximized:        maximized.Get,
					OnMinimize:       func() { calls++ },
					OnToggleMaximize: func() { calls++ },
					OnClose:          func() { calls++ },
				}).Style(s.Height(36))
			},
			ChurnInternal: func(h *testkit.Harness) {
				maximized.Set(true)
				h.Frame()
				maximized.Set(false)
			},
			Trigger: func(h *testkit.Harness) {
				if info, ok := h.AccessByRole(ui.RoleButton, "Close"); ok && !info.Disabled {
					h.ClickAt(info.Bounds.Center())
				}
			},
			Fires: func() int { return calls },
		})
	})

	t.Run("SplitLayout", func(t *testing.T) {
		sideW := ui.NewSignal(float32(200))
		mode := ui.NewSignal(split.Both)
		var commits int
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return split.Layout(split.Options{
					Width:         320, // Keep the divider visible in the 360-DIP test window so it can accept input.
					SideWidth:     sideW,
					Reset:         200,
					Mode:          mode.Get,
					OnWidthCommit: func(float32) { commits++ },
				}, func() { ui.Text("Main") }, func() { ui.Text("Side") }).Style(s.Height(240))
			},
			ChurnInternal: func(*testkit.Harness) {
				if mode.Peek() == split.Both {
					mode.Set(split.Main)
				} else {
					mode.Set(split.Both)
				}
			},
			Trigger: func(h *testkit.Harness) {
				if mode.Peek() != split.Both {
					mode.Set(split.Both)
					h.Frame()
				}
				if info, ok := h.AccessByRole(ui.RoleSplitter, ""); ok {
					c := info.Bounds.Center()
					h.Press(c, 0)
					h.MoveTo(ui.Point{X: c.X - 20, Y: c.Y})
					h.Release(ui.Point{X: c.X - 20, Y: c.Y})
				}
			},
			Fires: func() int { return commits },
		})
	})
}
