package split_test

import (
	"fmt"
	"image/color"
	"math"
	"runtime"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestResolveChromeStyle(t *testing.T) {
	for _, explicit := range []split.ChromeStyle{split.ChromeWindows, split.ChromeMac, split.ChromeWeb} {
		if got := split.ResolveChromeStyle(explicit); got != explicit {
			t.Fatalf("ResolveChromeStyle(%v) = %v, want %v", explicit, got, explicit)
		}
	}

	wantAuto := split.ChromeWindows
	switch runtime.GOOS {
	case "darwin":
		wantAuto = split.ChromeMac
	case "js", "wasip1":
		wantAuto = split.ChromeWeb
	}
	if got := split.ResolveChromeStyle(split.ChromeAuto); got != wantAuto {
		t.Fatalf("ResolveChromeStyle(ChromeAuto) on %s = %v, want %v", runtime.GOOS, got, wantAuto)
	}
	if got := split.ResolveChromeStyle(split.ChromeStyle(99)); got != wantAuto {
		t.Fatalf("ResolveChromeStyle(99) = %v, want fallback %v", got, wantAuto)
	}
}

func TestTitleBarWindowsAlignmentAndInteractions(t *testing.T) {
	var leadingEl, centerEl, trailingEl, barEl ui.Element
	var leadingClicks, centerClicks, trailingClicks int
	var minClicks, maxClicks, closeClicks, doubleClicks int
	maximized := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			bar := split.TitleBar(split.TitleBarOptions{
				Chrome: split.ChromeWindows,
				Label:  prop.Str("Window title bar"),
				Leading: func() {
					ui.ButtonBase().Style(s.Width(24), s.Height(24)).Label("Toggle sidebar").Ref(&leadingEl).
						OnClick(func() { leadingClicks++ })
				},
				Center: func() {
					ui.ButtonBase().Style(s.Width(120), s.Height(22)).Label("Command search").Ref(&centerEl).
						OnClick(func() { centerClicks++ })
				},
				Trailing: func() {
					ui.ButtonBase().Style(s.Width(24), s.Height(24)).Label("Sync status").Ref(&trailingEl).
						OnClick(func() { trailingClicks++ })
				},
				WindowControls: &split.WindowControlsOptions{
					Maximized:        maximized.Get,
					MinimizeLabel:    prop.Str("Minimize"),
					MaximizeLabel:    prop.Str("Maximize"),
					RestoreLabel:     prop.Str("Restore"),
					CloseLabel:       prop.Str("Close"),
					OnMinimize:       func() { minClicks++ },
					OnToggleMaximize: func() { maxClicks++; maximized.Set(!maximized.Peek()) },
					OnClose:          func() { closeClicks++ },
				},
			}).Key("win-titlebar").Ref(&barEl)
			bar.OnWindowDoubleClick(func() {
				doubleClicks++
			})
			ui.Box().Style(s.Grow(1))
		})
	}, testkit.WithSize(900, 400), testkit.WithMode(theme.AppearanceLight))
	h.Frame()

	barBounds := barEl.Bounds()
	leadingBounds := leadingEl.Bounds()
	centerBounds := centerEl.Bounds()
	trailingBounds := trailingEl.Bounds()

	// Default height is 34 DIP and full width is 900 DIP.
	if barBounds.W != 900 || barBounds.H != 34 {
		t.Fatalf("bar bounds = %+v, want W=900 H=34", barBounds)
	}
	// Accessible region landmark uses Label.
	if _, ok := h.AccessByRole(ui.RoleRegion, "Window title bar"); !ok {
		t.Fatal("expected RoleRegion landmark with Label")
	}
	// Leading button is centered horizontally over the default 44-DIP rail (center X = 22).
	leadingCenterX := leadingBounds.X + leadingBounds.W/2
	if math.Abs(float64(leadingCenterX-22)) > 0.5 {
		t.Fatalf("leading center X = %v (bounds=%+v), want 22", leadingCenterX, leadingBounds)
	}
	// Trailing sits to the left of WindowControls (3 * 46 = 138 DIP on right edge).
	winControlsLeft := float32(900 - 3*46)
	if trailingBounds.X+trailingBounds.W > winControlsLeft {
		t.Fatalf("trailing bounds %+v overlap WindowControls starting at x=%v", trailingBounds, winControlsLeft)
	}
	// Center sits strictly between Leading and Trailing.
	if centerBounds.X < 44 || centerBounds.X+centerBounds.W > trailingBounds.X {
		t.Fatalf("center bounds %+v out of middle slot (44..%v)", centerBounds, trailingBounds.X)
	}

	// All interactive slots and caption controls respond to clicks.
	for _, label := range []string{"Toggle sidebar", "Command search", "Sync status", "Minimize", "Maximize", "Close"} {
		h.MustClick(label)
	}
	if leadingClicks != 1 || centerClicks != 1 || trailingClicks != 1 {
		t.Fatalf("slot clicks leading=%d center=%d trailing=%d, want 1 each", leadingClicks, centerClicks, trailingClicks)
	}
	if minClicks != 1 || maxClicks != 1 || closeClicks != 1 || !maximized.Peek() {
		t.Fatalf("caption clicks min=%d max=%d close=%d maximized=%v", minClicks, maxClicks, closeClicks, maximized.Peek())
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "Restore"); !ok {
		t.Fatal("expected Restore caption button after maximizing")
	}

	// Double-clicking open bar space triggers DragWindow double-click.
	openX := float32(120)
	if openX >= centerBounds.X-4 && openX <= centerBounds.X+centerBounds.W+4 {
		openX = 60
	}
	h.ClickCount(ui.Point{X: openX, Y: 17}, 2)
	h.Frame()
	if doubleClicks != 1 {
		t.Fatalf("open title bar doubleClicks = %d, want 1", doubleClicks)
	}
}

func TestTitleBarAlignsWithShellLayoutRail(t *testing.T) {
	navW := ui.NewSignal(float32(220))
	toolW := ui.NewSignal(float32(300))
	var leadingEl, railEl, barEl ui.Element

	h := testkit.New(t, func() {
		split.ShellLayout(split.ShellLayoutOptions{
			TitleBarHeight:  34,
			RailWidth:       44,
			NavigationWidth: navW,
			ToolWidth:       toolW,
		}, split.ShellLayoutSlots{
			TitleBar: func() {
				split.TitleBar(split.TitleBarOptions{
					Chrome:    split.ChromeWindows,
					RailWidth: 44,
					Leading: func() {
						ui.ButtonBase().Style(s.Width(24), s.Height(24)).Label("Sidebar").Ref(&leadingEl)
					},
					WindowControls: &split.WindowControlsOptions{
						MinimizeLabel: prop.Str("Minimize"),
						MaximizeLabel: prop.Str("Maximize"),
						CloseLabel:    prop.Str("Close"),
						OnClose:       func() {},
					},
				}).Ref(&barEl)
			},
			NavigationRail: func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(24), s.Height(24)).Ref(&railEl)
				})
			},
		}).Key("shell").Style(s.Height(s.Fill))
	}, testkit.WithSize(1000, 600), testkit.WithMode(theme.AppearanceDark))
	h.Frame()

	barBounds := barEl.Bounds()
	leadingBounds := leadingEl.Bounds()
	railBounds := railEl.Bounds()

	// Inside ShellLayout's 34-DIP bordered TitleBar slot, TitleBar fits the 33-DIP
	// content height above the 1-DIP bottom seam without overflowing.
	if barBounds.W != 1000 || barBounds.H != 33 {
		t.Fatalf("bar bounds inside ShellLayout = %+v, want W=1000 H=33", barBounds)
	}
	// Leading center aligns with the A1 rail icon center (within 1 DIP of the 1-DIP A1 right seam).
	leadCenter := leadingBounds.X + leadingBounds.W/2
	railCenter := railBounds.X + railBounds.W/2
	if math.Abs(float64(leadCenter-railCenter)) > 1 {
		t.Fatalf("leading center %v misaligned with A1 rail center %v", leadCenter, railCenter)
	}
}

func TestTitleBarMacClearanceAndNoWindowControls(t *testing.T) {
	var leadingEl, centerEl, trailingEl ui.Element
	showLeading := ui.NewSignal(true)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			split.TitleBar(split.TitleBarOptions{
				Chrome:      split.ChromeMac,
				HideLeading: func() bool { return !showLeading.Get() },
				Leading: func() {
					ui.ButtonBase().Style(s.Width(24), s.Height(24)).Label("Toggle sidebar").Ref(&leadingEl)
				},
				Center: func() {
					ui.Box().Style(s.Width(100), s.Height(20)).Ref(&centerEl)
				},
				Trailing: func() {
					ui.Box().Style(s.Width(24), s.Height(20)).Ref(&trailingEl)
				},
				WindowControls: &split.WindowControlsOptions{
					MinimizeLabel:    prop.Str("Minimize"),
					MaximizeLabel:    prop.Str("Maximize"),
					CloseLabel:       prop.Str("Close"),
					OnMinimize:       func() {},
					OnToggleMaximize: func() {},
					OnClose:          func() {},
				},
			})
		})
	}, testkit.WithSize(800, 200), testkit.WithMode(theme.AppearanceLight))

	h.SetTitleBar(ui.TitleBar{Height: 28, Left: 76, Right: 12})
	h.Frame()

	leadingBounds := leadingEl.Bounds()
	trailingBounds := trailingEl.Bounds()
	if leadingBounds.W <= 0 || leadingBounds.H <= 0 {
		t.Fatalf("expected mac leading slot mounted with non-zero bounds, got %+v", leadingBounds)
	}
	// Leading clears macOS traffic lights (Left=76) plus SpaceTight (8 DIP) padding.
	wantLeadingX := float32(76) + theme.SpaceTight
	if math.Abs(float64(leadingBounds.X-wantLeadingX)) > 0.5 {
		t.Fatalf("mac leading X = %v, want %v", leadingBounds.X, wantLeadingX)
	}
	if trailingBounds.W <= 0 || trailingBounds.H <= 0 {
		t.Fatalf("expected mac trailing slot mounted with non-zero bounds, got %+v", trailingBounds)
	}
	// Trailing clears Right inset (12 DIP) plus SpaceTight (8 DIP) padding.
	if trailingBounds.X+trailingBounds.W > 800-12 {
		t.Fatalf("mac trailing bounds %+v did not clear Right=12", trailingBounds)
	}

	// Windows caption buttons are omitted on macOS even when WindowControls is non-nil.
	for _, label := range []string{"Minimize", "Maximize", "Close"} {
		if _, ok := h.AccessByRole(ui.RoleButton, label); ok {
			t.Fatalf("unexpected Windows caption button %q on ChromeMac", label)
		}
	}

	// Without Leading, Center still stays strictly clear of macOS traffic lights.
	showLeading.Set(false)
	h.Frame()
	centerBounds := centerEl.Bounds()
	if centerBounds.W <= 0 || centerBounds.H <= 0 {
		t.Fatalf("expected mac center slot mounted with non-zero bounds, got %+v", centerBounds)
	}
	if centerBounds.X < 76 {
		t.Fatalf("mac center bounds %+v intrude into Left=76 traffic-light inset", centerBounds)
	}

	// When Left==0 (e.g. macOS fullscreen), Leading centers in RailWidth (44 DIP).
	showLeading.Set(true)
	h.SetTitleBar(ui.TitleBar{})
	h.Frame()
	leadingBounds = leadingEl.Bounds()
	if centerX := leadingBounds.X + leadingBounds.W/2; math.Abs(float64(centerX-22)) > 0.5 {
		t.Fatalf("mac fullscreen leading center X = %v, want 22", centerX)
	}
}

func TestTitleBarWebZeroFootprintAndSafe(t *testing.T) {
	var barEl, siblingEl ui.Element
	leadingCalls, centerCalls, trailingCalls := 0, 0, 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			split.TitleBar(split.TitleBarOptions{
				Chrome: split.ChromeWeb,
				Label:  prop.Str("Web title bar"),
				Leading: func() {
					leadingCalls++
					ui.ButtonBase().Style(s.Width(24), s.Height(24)).Label("Leading")
				},
				Center: func() {
					centerCalls++
					ui.Text("Title")
				},
				Trailing: func() {
					trailingCalls++
					ui.ButtonBase().Style(s.Width(24), s.Height(24)).Label("Trailing")
				},
				WindowControls: &split.WindowControlsOptions{
					MinimizeLabel: prop.Str("Minimize"),
					MaximizeLabel: prop.Str("Maximize"),
					CloseLabel:    prop.Str("Close"),
					OnClose:       func() {},
				},
			}).Key("web-titlebar").Ref(&barEl)
			ui.Box().Style(s.Width(s.Fill), s.Height(40)).Ref(&siblingEl)
		})
	}, testkit.WithSize(600, 200), testkit.WithMode(theme.AppearanceLight))
	h.Frame()

	barBounds := barEl.Bounds()
	siblingBounds := siblingEl.Bounds()
	if barBounds.W != 0 || barBounds.H != 0 {
		t.Fatalf("ChromeWeb bar bounds = %+v, want zero footprint", barBounds)
	}
	if siblingBounds.Y != 0 {
		t.Fatalf("sibling Y = %v after ChromeWeb TitleBar, want 0", siblingBounds.Y)
	}
	if leadingCalls != 0 || centerCalls != 0 || trailingCalls != 0 {
		t.Fatalf("ChromeWeb invoked slot callbacks: leading=%d center=%d trailing=%d", leadingCalls, centerCalls, trailingCalls)
	}
	for _, label := range []string{"Minimize", "Maximize", "Close"} {
		if _, ok := h.AccessByRole(ui.RoleButton, label); ok {
			t.Fatalf("ChromeWeb rendered Windows caption button %q", label)
		}
	}
	if _, ok := h.AccessByRole(ui.RoleRegion, "Web title bar"); ok {
		t.Fatal("ChromeWeb should not expose a title bar region landmark")
	}
}

func TestTitleBarAppearancesAndCustomBackground(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{
		theme.AppearanceLight,
		theme.AppearanceDark,
		theme.AppearanceBlack,
	} {
		t.Run(fmt.Sprintf("default/%s", mode), func(t *testing.T) {
			tok := theme.Resolve(mode, false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					split.TitleBar(split.TitleBarOptions{Chrome: split.ChromeWindows})
				})
			}, testkit.WithSize(400, 80), testkit.WithMode(mode))

			var expected s.Color
			switch mode {
			case theme.AppearanceBlack:
				expected = tok.Surface.Canvas
			case theme.AppearanceDark:
				expected = tok.Surface.Inset
			default:
				expected = tok.Surface.Subtle
			}
			composited := theme.Composite(expected, tok.Surface.Canvas)
			want := color.RGBA{R: composited.R, G: composited.G, B: composited.B, A: 255}
			got := h.Image().RGBAAt(200, 17)
			if max(absChannel(got.R, want.R), absChannel(got.G, want.G), absChannel(got.B, want.B)) > 1 || got.A != want.A {
				t.Fatalf("mode %s title bar pixel = %v, want %v", mode, got, want)
			}
		})
	}

	// Non-zero-alpha Background overrides default theme fill.
	tok := theme.Resolve(theme.AppearanceDark, false)
	custom := tok.Surface.Raised
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			split.TitleBar(split.TitleBarOptions{
				Chrome:     split.ChromeWindows,
				Background: custom,
			})
		})
	}, testkit.WithSize(400, 80), testkit.WithMode(theme.AppearanceDark))
	composited := theme.Composite(custom, tok.Surface.Canvas)
	want := color.RGBA{R: composited.R, G: composited.G, B: composited.B, A: 255}
	got := h.Image().RGBAAt(200, 17)
	if max(absChannel(got.R, want.R), absChannel(got.G, want.G), absChannel(got.B, want.B)) > 1 || got.A != want.A {
		t.Fatalf("custom background pixel = %v, want %v", got, want)
	}
}

func TestTitleBarZeroValueAndNonFiniteInputs(t *testing.T) {
	var barEl, leadEl ui.Element

	// Zero-value TitleBarOptions renders cleanly without panicking across frames.
	hZero := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			split.TitleBar(split.TitleBarOptions{}).Ref(&barEl)
		})
	}, testkit.WithSize(640, 120), testkit.WithMode(theme.AppearanceLight))
	for range 3 {
		hZero.Frame()
	}
	if split.ResolveChromeStyle(split.ChromeAuto) != split.ChromeWeb {
		barBounds := barEl.Bounds()
		if barBounds.W != 640 || barBounds.H != 34 {
			t.Fatalf("zero-value bar bounds = %+v, want W=640 H=34", barBounds)
		}
	}

	// Non-finite and negative dimensions fall back to safe defaults (34 DIP height, 44 DIP rail).
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	for _, tc := range []struct {
		name      string
		height    float32
		railWidth float32
	}{
		{"nan", nan, nan},
		{"inf", inf, inf},
		{"negative", -20, -10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					split.TitleBar(split.TitleBarOptions{
						Chrome:    split.ChromeWindows,
						Height:    tc.height,
						RailWidth: tc.railWidth,
						Leading: func() {
							ui.Box().Style(s.Width(20), s.Height(20)).Ref(&leadEl)
						},
					}).Ref(&barEl)
				})
			}, testkit.WithSize(500, 100), testkit.WithMode(theme.AppearanceDark))
			h.Frame()
			barBounds := barEl.Bounds()
			leadBounds := leadEl.Bounds()
			if barBounds.H != 34 {
				t.Fatalf("%s height = %v, want 34", tc.name, barBounds.H)
			}
			if centerX := leadBounds.X + leadBounds.W/2; math.Abs(float64(centerX-22)) > 0.5 {
				t.Fatalf("%s leading center X = %v, want 22", tc.name, centerX)
			}
		})
	}
}
