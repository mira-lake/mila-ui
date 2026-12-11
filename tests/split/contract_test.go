package split_test

import (
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSplitLiveThemeSwitchAndDynamicThemedSubtree(t *testing.T) {
	navW := ui.NewSignal(float32(240))
	toolW := ui.NewSignal(float32(300))

	h := testkit.New(t, func() {
		split.ShellLayout(split.ShellLayoutOptions{
			Width:           900,
			NavigationWidth: navW,
			ToolWidth:       toolW,
			ReduceMotion:    true,
		}, split.ShellLayoutSlots{
			TitleBar: func() {
				split.TitleBar(split.TitleBarOptions{Chrome: split.ChromeWindows})
			},
		}).Style(s.Height(240))
	}, testkit.WithSize(900, 240), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight}), testkit.WithReduceMotion(true))

	sample := func(mode theme.AppearanceMode, hc bool) {
		h.SetAppearanceOptions(theme.AppearanceOptions{Mode: mode, HighContrast: hc})
		h.Frame()
		tok := theme.Resolve(mode, hc)
		expected := split.ChromeSurface(*tok)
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
	var nilPrefs *ui.Signal[split.ShellLayoutPrefs]

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			split.TitleBar(split.TitleBarOptions{
				ChromeFunc:     func() split.ChromeStyle { return split.ChromeWindows },
				HeightFunc:     func() float32 { return 34 },
				RailWidthFunc:  func() float32 { return 44 },
				BackgroundFunc: func() s.Color { return s.Color{} },
				LabelFunc:      func() string { return "Static bar" },
				WindowControls: &split.WindowControlsOptions{
					ButtonWidthFunc:      func() float32 { return 46 },
					MaximizedFunc:        func() bool { return false },
					MinimizeDisabledFunc: func() bool { return true },
				},
			})
			split.SplitLayout(split.Options{
				WidthFunc:     func() float32 { return 600 },
				SideWidthFunc: func() *ui.Signal[float32] { return nilSig },
				ResetFunc:     func() float32 { return 200 },
				ModeFunc:      func() split.SplitMode { return split.SplitBoth },
			}, nil, nil).Style(s.Height(80))
			split.WorkbenchLayout(split.WorkbenchLayoutOptions{
				WidthFunc:            func() float32 { return 600 },
				NavigationWidthFunc:  func() *ui.Signal[float32] { return nilSig },
				ToolWidthFunc:        func() *ui.Signal[float32] { return nilSig },
				NavigationClosedFunc: func() bool { return false },
				ToolClosedFunc:       func() bool { return false },
				PaneFunc:             func() split.WorkbenchPane { return split.WorkbenchAll },
				ReduceMotionFunc:     func() bool { return true },
			}, nil, nil, nil).Style(s.Height(80))
			split.ShellLayout(split.ShellLayoutOptions{
				WidthFunc:          func() float32 { return 600 },
				PrefsFunc:          func() *ui.Signal[split.ShellLayoutPrefs] { return nilPrefs },
				ShowTitleBarFunc:   func() bool { return false },
				ShowToolSwitchFunc: func() bool { return false },
				ReduceMotionFunc:   func() bool { return true },
			}, split.ShellLayoutSlots{}).Style(s.Height(80))
		})
	}, testkit.WithSize(600, 320), testkit.WithMode(theme.AppearanceLight))

	h.Frame()
	if h.FrameRequested() || h.Timers() > 0 {
		t.Fatalf("static/nil split controls scheduled idle work: pending=%v timers=%d", h.FrameRequested(), h.Timers())
	}
}

func TestSplitDividerFocusLossAndSecondaryButtonRollback(t *testing.T) {
	for _, layout := range []string{"split", "shell"} {
		t.Run(layout, func(t *testing.T) {
			w := ui.NewSignal(float32(220))
			tool := ui.NewSignal(float32(300))
			commits := 0
			var focusTarget ui.Element

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Button("Steal focus").Ref(&focusTarget).Style(s.Height(28))
					if layout == "split" {
						split.SplitLayout(split.Options{
							Width:         900,
							SideWidth:     w,
							Reset:         220,
							OnWidthCommit: func(float32) { commits++ },
						}, nil, nil).Style(s.Grow(1))
					} else {
						split.ShellLayout(split.ShellLayoutOptions{
							Width:           900,
							NavigationWidth: w,
							ToolWidth:       tool,
							OnPrefsChange:   func(split.ShellLayoutPrefs) { commits++ },
						}, split.ShellLayoutSlots{}).Style(s.Grow(1))
					}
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
		})
	}
}

func TestSplitCallerRootSlotsNotClobbered(t *testing.T) {
	navW := ui.NewSignal(float32(220))
	toolW := ui.NewSignal(float32(280))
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

			sh := split.ShellLayout(split.ShellLayoutOptions{
				Width:           800,
				NavigationWidth: navW,
				ToolWidth:       toolW,
				ReduceMotion:    true,
			}, split.ShellLayoutSlots{}).Style(s.Grow(1))
			sh.Draw(func(*ui.Painter, ui.Rect) { drawCount++ })
			sh.DrawOver(func(*ui.Painter, ui.Rect) { drawOverCount++ })
			sh.OnHover(func(bool) { hoverCount++ })
		})
	}, testkit.WithSize(800, 300), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

	h.MoveTo(ui.Point{X: 100, Y: 16})
	h.MoveTo(ui.Point{X: 100, Y: 150})
	h.Frame()
	if drawCount < 2 || drawOverCount < 2 || hoverCount < 2 {
		t.Fatalf("caller root slots were clobbered: draw=%d drawOver=%d hover=%d", drawCount, drawOverCount, hoverCount)
	}
}

func TestSplitOffscreenAndHiddenEmitZeroIdleFrames(t *testing.T) {
	navW := ui.NewSignal(float32(220))
	toolW := ui.NewSignal(float32(280))
	toolClosed := ui.NewSignal(true)
	hidden := ui.NewSignal(true)

	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Hidden(hidden).Children(func() {
			split.WorkbenchLayout(split.WorkbenchLayoutOptions{
				Width:           900,
				NavigationWidth: navW,
				ToolWidth:       toolW,
				ToolClosedFunc:  toolClosed.Get,
			}, nil, nil, nil).Style(s.Height(s.Fill))
		})
	}, testkit.WithSize(900, 400), testkit.WithMode(theme.AppearanceDark))

	toolClosed.Set(false)
	h.Frame()
	if h.FrameRequested() || h.Timers() > 0 {
		t.Fatalf("hidden workbench scheduled animation frames/timers: pending=%v timers=%d", h.FrameRequested(), h.Timers())
	}
}

func TestSplitSecondaryPressOnSiblingCancelsDragAndKeepsKeyboardActive(t *testing.T) {
	for _, kind := range []string{"native-split", "bounded-workbench"} {
		t.Run(kind, func(t *testing.T) {
			w := ui.NewSignal(float32(220))
			toolW := ui.NewSignal(float32(260))
			commits := 0
			siblingClicks := 0

			h := testkit.New(t, func() {
				ui.Row().Style(s.Size(960, 260)).Children(func() {
					if kind == "native-split" {
						split.SplitLayout(split.Options{
							Width:         800,
							SideWidth:     w,
							Reset:         220,
							OnWidthCommit: func(float32) { commits++ },
						}, func() { ui.Text("Main") }, func() { ui.Text("Side") }).Style(s.Size(800, 260))
					} else {
						split.WorkbenchLayout(split.WorkbenchLayoutOptions{
							Width:           800,
							NavigationWidth: w,
							ToolWidth:       toolW,
							NavigationMin:   160,
							NavigationMax:   360,
							ReduceMotion:    true,
						}, func() { ui.Text("Nav") }, func() { ui.Text("Conv") }, func() { ui.Text("Tool") }).Style(s.Size(800, 260))
					}
					ui.ButtonBase().
						Style(s.Size(160, 260)).
						Label("Sibling Button").
						OnClick(func() { siblingClicks++ })
				})
			}, testkit.WithSize(960, 260), testkit.WithMode(theme.AppearanceDark))
			h.SetLocale("en")

			var dividerX, dividerY float32
			if kind == "native-split" {
				r, ok := h.Find("Divider")
				if !ok {
					t.Fatal("missing native SplitLayout divider")
				}
				dividerX, dividerY = r.X+r.W/2, r.Y+100
			} else {
				r, ok := h.Find("Navigation divider")
				if !ok {
					t.Fatal("missing bounded WorkbenchLayout navigation divider")
				}
				dividerX, dividerY = r.X+r.W/2, r.Y+100
			}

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
				t.Fatalf("%s: sibling secondary press did not roll back cleanly: w=%v commits=%d siblingClicks=%d", kind, w.Peek(), commits, siblingClicks)
			}

			// Keyboard resize must work immediately afterwards.
			if kind == "bounded-workbench" {
				// Bounded seam divider is focusable via Tab/click; focus it so we verify key activation.
				for range 6 {
					if h.Focused("Navigation divider") {
						break
					}
					h.Key(0, ui.KeyTab)
				}
			}
			beforeKey := w.Peek()
			h.Key(0, ui.KeyRight)
			if w.Peek() == beforeKey {
				t.Fatalf("%s: arrow key ignored after sibling secondary cancel (w=%v)", kind, w.Peek())
			}
		})
	}
}

func TestSplitDragRollbackPreservesNewerHostWritesAndKeyboardCommits(t *testing.T) {
	t.Run("native-split", func(t *testing.T) {
		w := ui.NewSignal(float32(220))
		commits := 0
		h := testkit.New(t, func() {
			split.SplitLayout(split.Options{
				Width:         800,
				SideWidth:     w,
				Reset:         220,
				OnWidthCommit: func(float32) { commits++ },
			}, func() { ui.Text("Main") }, func() { ui.Text("Side") }).Style(s.Size(800, 260))
		}, testkit.WithSize(800, 260), testkit.WithMode(theme.AppearanceDark))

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
	})

	t.Run("bounded-workbench", func(t *testing.T) {
		navW := ui.NewSignal(float32(220))
		toolW := ui.NewSignal(float32(260))
		h := testkit.New(t, func() {
			split.WorkbenchLayout(split.WorkbenchLayoutOptions{
				Width:           900,
				NavigationWidth: navW,
				ToolWidth:       toolW,
				NavigationMin:   160,
				NavigationMax:   360,
				ReduceMotion:    true,
			}, func() { ui.Text("Nav") }, func() { ui.Text("Conv") }, func() { ui.Text("Tool") }).Style(s.Size(900, 260))
		}, testkit.WithSize(900, 260), testkit.WithMode(theme.AppearanceDark))
		h.SetLocale("en")

		findNav := func() ui.Rect {
			r, ok := h.Find("Navigation divider")
			if !ok {
				t.Fatal("missing Navigation divider")
			}
			return r
		}

		// 1. Drag preview 220 -> 260, host writes 300, Escape keeps 300.
		r := findNav()
		h.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + 80}, 0)
		h.MoveTo(ui.Point{X: r.X + r.W/2 + 40, Y: r.Y + 80})
		if navW.Peek() != 260 {
			t.Fatalf("bounded preview = %v, want 260", navW.Peek())
		}
		navW.Set(300)
		h.Key(0, ui.KeyEscape)
		h.Release(ui.Point{X: r.X + r.W/2 + 40, Y: r.Y + 80})
		h.Frame()
		if navW.Peek() != 300 {
			t.Fatalf("bounded rollback overwrote host write: navW=%v, want 300", navW.Peek())
		}

		// 2. Press without moving, host writes 320, Escape keeps 320.
		r = findNav()
		h.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + 80}, 0)
		navW.Set(320)
		h.Key(0, ui.KeyEscape)
		h.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + 80})
		h.Frame()
		if navW.Peek() != 320 {
			t.Fatalf("bounded press-without-move overwrote host write: navW=%v, want 320", navW.Peek())
		}

		// 3. Keyboard edit during active drag ends the drag so Escape/release keeps keyboard edit.
		navW.Set(220)
		h.Frame()
		r = findNav()
		h.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + 80}, 0)
		h.MoveTo(ui.Point{X: r.X + r.W/2 + 40, Y: r.Y + 80})
		h.Key(0, ui.KeyRight)
		afterKey := navW.Peek()
		h.Key(0, ui.KeyEscape)
		h.Release(ui.Point{X: r.X + r.W/2 + 40, Y: r.Y + 80})
		h.Frame()
		if navW.Peek() != afterKey || afterKey <= 260 {
			t.Fatalf("bounded keyboard edit mid-drag lost: navW=%v afterKey=%v", navW.Peek(), afterKey)
		}
	})

	t.Run("shell-prefs", func(t *testing.T) {
		prefsA := ui.NewSignal(split.ShellLayoutPrefs{NavigationWidth: 220, ToolWidth: 280})
		prefsB := ui.NewSignal(split.ShellLayoutPrefs{NavigationWidth: 200, ToolWidth: 260})
		useB := ui.NewSignal(false)
		h := testkit.New(t, func() {
			split.ShellLayout(split.ShellLayoutOptions{
				Width: 960,
				PrefsFunc: func() *ui.Signal[split.ShellLayoutPrefs] {
					if useB.Get() {
						return prefsB
					}
					return prefsA
				},
				ReduceMotion: true,
			}, split.ShellLayoutSlots{
				Navigation:   func() { ui.Text("Nav") },
				Conversation: func() { ui.Text("Conv") },
				Tool:         func() { ui.Text("Tool") },
			}).Style(s.Size(960, 260))
		}, testkit.WithSize(960, 260), testkit.WithMode(theme.AppearanceDark))
		h.SetLocale("en")

		findNav := func() ui.Rect {
			r, ok := h.Find("Navigation divider")
			if !ok {
				t.Fatal("missing shell Navigation divider")
			}
			return r
		}

		// 1. Host updates SAME field mid-drag -> Escape preserves host write (300).
		r := findNav()
		h.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + 80}, 0)
		h.MoveTo(ui.Point{X: r.X + r.W/2 + 40, Y: r.Y + 80})
		if prefsA.Peek().NavigationWidth != 260 {
			t.Fatalf("shell nav preview = %v, want 260", prefsA.Peek().NavigationWidth)
		}
		p := prefsA.Peek()
		p.NavigationWidth = 300
		prefsA.Set(p)
		h.Key(0, ui.KeyEscape)
		h.Release(ui.Point{X: r.X + r.W/2 + 40, Y: r.Y + 80})
		h.Frame()
		if prefsA.Peek().NavigationWidth != 300 {
			t.Fatalf("shell rollback overwrote same-field host update: got %v, want 300", prefsA.Peek().NavigationWidth)
		}

		// 2. Host updates SIBLING field (ToolWidth) mid-drag -> Escape rolls back NavigationWidth while keeping ToolWidth!
		prefsA.Set(split.ShellLayoutPrefs{NavigationWidth: 220, ToolWidth: 280})
		h.Frame()
		r = findNav()
		h.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + 80}, 0)
		h.MoveTo(ui.Point{X: r.X + r.W/2 + 40, Y: r.Y + 80})
		p = prefsA.Peek()
		p.ToolWidth = 340
		prefsA.Set(p)
		h.Key(0, ui.KeyEscape)
		h.Release(ui.Point{X: r.X + r.W/2 + 40, Y: r.Y + 80})
		h.Frame()
		if prefsA.Peek().NavigationWidth != 220 || prefsA.Peek().ToolWidth != 340 {
			t.Fatalf("shell rollback with sibling field write: got %+v, want Nav=220 Tool=340", prefsA.Peek())
		}

		// 3. Press without moving, host writes NavigationWidth=310 -> Escape keeps 310.
		prefsA.Set(split.ShellLayoutPrefs{NavigationWidth: 220, ToolWidth: 280})
		h.Frame()
		r = findNav()
		h.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + 80}, 0)
		p = prefsA.Peek()
		p.NavigationWidth = 310
		prefsA.Set(p)
		h.Key(0, ui.KeyEscape)
		h.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + 80})
		h.Frame()
		if prefsA.Peek().NavigationWidth != 310 {
			t.Fatalf("shell press-without-move overwrote host write: got %v, want 310", prefsA.Peek().NavigationWidth)
		}

		// 4. PrefsFunc swap mid-drag: rolls back preview on prefsA, leaves prefsB untouched.
		prefsA.Set(split.ShellLayoutPrefs{NavigationWidth: 220, ToolWidth: 280})
		h.Frame()
		r = findNav()
		h.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + 80}, 0)
		h.MoveTo(ui.Point{X: r.X + r.W/2 + 40, Y: r.Y + 80})
		useB.Set(true)
		h.Frame()
		h.Release(ui.Point{X: r.X + r.W/2 + 40, Y: r.Y + 80})
		h.Frame()
		if prefsA.Peek().NavigationWidth != 220 || prefsB.Peek().NavigationWidth != 200 {
			t.Fatalf("shell PrefsFunc swap rollback failed: A=%+v B=%+v", prefsA.Peek(), prefsB.Peek())
		}

		// 5. Host updates prefsA.NavigationWidth before PrefsFunc swap: swap keeps host's 305.
		useB.Set(false)
		prefsA.Set(split.ShellLayoutPrefs{NavigationWidth: 220, ToolWidth: 280})
		h.Frame()
		r = findNav()
		h.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + 80}, 0)
		h.MoveTo(ui.Point{X: r.X + r.W/2 + 40, Y: r.Y + 80})
		p = prefsA.Peek()
		p.NavigationWidth = 305
		prefsA.Set(p)
		useB.Set(true)
		h.Frame()
		h.Release(ui.Point{X: r.X + r.W/2 + 40, Y: r.Y + 80})
		h.Frame()
		if prefsA.Peek().NavigationWidth != 305 || prefsB.Peek().NavigationWidth != 200 {
			t.Fatalf("shell PrefsFunc swap overwrote host write: A=%+v B=%+v", prefsA.Peek(), prefsB.Peek())
		}
	})
}

func TestWorkbenchLayoutDynamicDragCollapseSwitchPreservesPaneIdentity(t *testing.T) {
	navW := ui.NewSignal(float32(220))
	toolW := ui.NewSignal(float32(260))
	dragCollapse := ui.NewSignal(false)
	navDraft := ui.NewSignal("")
	convDraft := ui.NewSignal("")
	collapseCalls := 0

	h := testkit.New(t, func() {
		split.WorkbenchLayout(split.WorkbenchLayoutOptions{
			Width:                960,
			NavigationWidth:      navW,
			ToolWidth:            toolW,
			DragCollapseFunc:     dragCollapse.Get,
			OnNavigationCollapse: func() { collapseCalls++ },
			ReduceMotion:         true,
		},
			func() { ui.TextInput(navDraft).Label("Nav Draft").Style(s.Width(s.Fill)) },
			func() { ui.TextInput(convDraft).Label("Conv Draft").Style(s.Width(s.Fill)) },
			func() { ui.Text("Tool Body") },
		).Style(s.Size(960, 260))
	}, testkit.WithSize(960, 260), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("en")

	// Type drafts into native editors so undo stacks prove pane identity survives divider swaps.
	h.MustClick("Nav Draft")
	h.Type("nav-edit")
	h.MustClick("Conv Draft")
	h.Type("conv-edit")

	// Phase 1: DragCollapse == false -> native Divider works for mouse drag & keyboard.
	r, ok := h.Find("Divider")
	if !ok {
		t.Fatal("expected native Divider when DragCollapse is false")
	}
	h.Press(ui.Point{X: r.X, Y: r.Y + 80}, 0)
	h.MoveTo(ui.Point{X: r.X + 30, Y: r.Y + 80})
	h.Release(ui.Point{X: r.X + 30, Y: r.Y + 80})
	if navW.Peek() != 250 {
		t.Fatalf("phase 1 native drag navW = %v, want 250", navW.Peek())
	}
	h.Key(0, ui.KeyRight)
	if navW.Peek() <= 250 {
		t.Fatalf("phase 1 native keyboard navW = %v, want > 250", navW.Peek())
	}

	// Phase 2: Toggle DragCollapse false -> true -> switches to bounded Navigation divider
	// with working drag, keyboard resize, and drag-to-collapse callback.
	dragCollapse.Set(true)
	h.Frame()
	br, ok := h.Find("Navigation divider")
	if !ok {
		t.Fatal("expected bounded Navigation divider after DragCollapse toggled true")
	}
	startW := navW.Peek()
	h.Press(ui.Point{X: br.X + br.W/2, Y: br.Y + 80}, 0)
	h.MoveTo(ui.Point{X: br.X + br.W/2 + 20, Y: br.Y + 80})
	h.Release(ui.Point{X: br.X + br.W/2 + 20, Y: br.Y + 80})
	if navW.Peek() != startW+20 {
		t.Fatalf("phase 2 bounded drag navW = %v, want %v", navW.Peek(), startW+20)
	}
	h.Key(0, ui.KeyRight)
	if navW.Peek() <= startW+20 {
		t.Fatalf("phase 2 bounded keyboard navW = %v, want > %v", navW.Peek(), startW+20)
	}

	// Drag past inward collapse threshold -> restores width and fires OnNavigationCollapse.
	beforeCollapse := navW.Peek()
	br, _ = h.Find("Navigation divider")
	h.Press(ui.Point{X: br.X + br.W/2, Y: br.Y + 80}, 0)
	h.MoveTo(ui.Point{X: 10, Y: br.Y + 80})
	h.Release(ui.Point{X: 10, Y: br.Y + 80})
	h.Frame()
	if collapseCalls != 1 || navW.Peek() != beforeCollapse {
		t.Fatalf("phase 2 drag collapse failed: calls=%d navW=%v want=%v", collapseCalls, navW.Peek(), beforeCollapse)
	}

	// Phase 3: Toggle DragCollapse true -> false -> switches cleanly back to native Divider.
	dragCollapse.Set(false)
	h.Frame()
	r, ok = h.Find("Divider")
	if !ok {
		t.Fatal("expected native Divider after DragCollapse toggled back to false")
	}
	beforeBack := navW.Peek()
	h.Press(ui.Point{X: r.X, Y: r.Y + 80}, 0)
	h.MoveTo(ui.Point{X: r.X + 20, Y: r.Y + 80})
	h.Release(ui.Point{X: r.X + 20, Y: r.Y + 80})
	if navW.Peek() != beforeBack+20 {
		t.Fatalf("phase 3 native drag after return: navW=%v, want %v", navW.Peek(), beforeBack+20)
	}

	// Verify pane text-editor identities and native undo stacks survived both switches!
	h.MustClick("Nav Draft")
	h.Key(ui.Ctrl, ui.KeyZ)
	h.MustClick("Conv Draft")
	h.Key(ui.Ctrl, ui.KeyZ)
	if navDraft.Peek() != "" || convDraft.Peek() != "" {
		t.Fatalf("pane native editor undo lost across DragCollapse toggle: nav=%q conv=%q", navDraft.Peek(), convDraft.Peek())
	}
}

func TestFocusedDividerKeepsSuppressingOtherPaneRevealUntilBlur(t *testing.T) {
	for _, kind := range []string{"workbench", "shell"} {
		t.Run(kind, func(t *testing.T) {
			navW := ui.NewSignal(float32(220))
			toolW := ui.NewSignal(float32(260))
			toolClosed := ui.NewSignal(true)
			var toolBody ui.Element

			h := testkit.New(t, func() {
				conv := func() {
					ui.ButtonBase().Style(s.Size(120, 32)).Label("Conv Focus Target")
				}
				tool := func() {
					ui.Box().Ref(&toolBody).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
						ui.Text("Tool Content")
					})
				}
				if kind == "workbench" {
					split.WorkbenchLayout(split.WorkbenchLayoutOptions{
						Width:           960,
						NavigationWidth: navW,
						ToolWidth:       toolW,
						NavigationMin:   160,
						ToolMin:         180,
						ToolClosedFunc:  toolClosed.Get,
					}, func() { ui.Text("Nav") }, conv, tool).Style(s.Size(960, 260))
				} else {
					split.ShellLayout(split.ShellLayoutOptions{
						Width:           960,
						NavigationWidth: navW,
						ToolWidth:       toolW,
						ToolClosedFunc:  toolClosed.Get,
					}, split.ShellLayoutSlots{
						Navigation:   func() { ui.Text("Nav") },
						Conversation: conv,
						Tool:         tool,
					}).Style(s.Size(960, 260))
				}
			}, testkit.WithSize(960, 260), testkit.WithMode(theme.AppearanceDark))
			h.SetLocale("en")

			// Tab focus onto Navigation divider rail.
			focusedNav := false
			for range 6 {
				if h.Focused("Navigation divider") {
					focusedNav = true
					break
				}
				h.Key(0, ui.KeyTab)
			}
			if !focusedNav {
				t.Fatalf("%s: could not focus Navigation divider", kind)
			}

			// While Navigation divider holds keyboard focus, toggle Tool pane open:
			// Frame 1 must settle directly at full target width with zero in-flight frames!
			toolClosed.Set(false)
			h.Frame()
			if h.Animating() || h.FrameRequested() {
				t.Fatalf("%s: focused nav divider did not suppress tool reveal: anim=%t req=%t", kind, h.Animating(), h.FrameRequested())
			}
			if w := toolBody.Bounds().W; w < 250 || w > 270 {
				t.Fatalf("%s: tool pane width on Frame 1 = %v, want ~260", kind, w)
			}

			// Blur divider by clicking Conv Focus Target, then toggle Tool pane closed:
			// normal animated reveal must resume!
			h.MustClick("Conv Focus Target")
			h.Frame()
			toolClosed.Set(true)
			h.Frame()
			if !h.Animating() && !h.FrameRequested() {
				t.Fatalf("%s: tool reveal did not resume normal animation after blurring divider", kind)
			}
			h.SettleMotion(2 * time.Second)
		})
	}
}
