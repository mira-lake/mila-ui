package spinner_test

import (
	"bytes"
	"fmt"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func spinnerScheduled(h *testkit.Harness) bool {
	return h.Animating() || h.FrameRequested() || h.Timers() > 0
}

func assertSpinnerStopped(t *testing.T, h *testkit.Harness) {
	t.Helper()
	if h.FrameRequested() && !h.Animating() && h.Timers() == 0 {
		h.Frame()
	}
	if spinnerScheduled(h) {
		t.Fatalf("expected immediate stop: timers=%d animating=%t requested=%t", h.Timers(), h.Animating(), h.FrameRequested())
	}
}

func TestSpinnerSizesAndIndeterminateSemantics(t *testing.T) {
	for _, size := range []spinner.Size{spinner.XSmall, spinner.Small, spinner.Medium, spinner.Large, spinner.XLarge, 0, 255} {
		t.Run(fmt.Sprintf("size=%d", size), func(t *testing.T) {
			h := testkit.New(t, func() {
				spinner.Spinner(spinner.Options{Size: size, Label: prop.Str("Saving")})
			}, testkit.WithSize(100, 100))

			n := h.MustAccessByRole(ui.RoleProgress, "Saving")
			want := float32(size)
			if size == 0 || size == 255 {
				want = 20
			}
			if n.Bounds.W != want || n.Bounds.H != want {
				t.Fatalf("size %d: bounds=%v, want %vx%v", size, n.Bounds, want, want)
			}
			if n.Min != 0 || n.Max != 1 || n.Now != -1 || n.Focusable {
				t.Fatalf("size %d: expected indeterminate nonfocusable progress indicator, got %+v", size, n)
			}
			h.Key(0, ui.KeyTab)
			if h.Focused("Saving") {
				t.Fatal("a loading indicator became a keyboard focus stop")
			}
		})
	}
}

func TestSpinnerPaintMotionBudgetAndWindowRest(t *testing.T) {
	for _, mode := range []struct {
		name             string
		instance, system bool
	}{
		{"regular", false, false},
		{"scoped reduced", true, false},
		{"system reduced", false, true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			h := testkit.New(t, func() {
				if mode.instance {
					theme.WithReducedMotion(ui.NewSignal(true), func() {
						spinner.Spinner(spinner.Options{Size: spinner.XLarge})
					})
				} else {
					spinner.Spinner(spinner.Options{Size: spinner.XLarge})
				}
			}, testkit.WithSize(100, 100), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(mode.system))

			first := bytes.Clone(h.Image().Pix)
			h.AssertBudget("orbit paint-only", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
				h.Advance(300 * time.Millisecond)
			})
			if bytes.Equal(first, h.Image().Pix) {
				t.Fatal("orbit stopped advancing")
			}
			if !spinnerScheduled(h) {
				t.Fatal("active spinner did not schedule next paint")
			}

			for _, pause := range []struct {
				name  string
				apply func()
			}{
				{"inactive", func() { h.SetWindowActive(false) }},
				{"hidden", func() { h.SetWindowHidden(true) }},
			} {
				pause.apply()
				assertSpinnerStopped(t, h)
				still := bytes.Clone(h.Image().Pix)
				h.Advance(time.Second)
				if spinnerScheduled(h) || !bytes.Equal(still, h.Image().Pix) {
					t.Fatalf("%s: loading indicator kept repainting (scheduled=%t)", pause.name, spinnerScheduled(h))
				}
				h.SetWindowActive(true)
				h.SetWindowHidden(false)
				still = bytes.Clone(h.Image().Pix)
				h.Advance(300 * time.Millisecond)
				if bytes.Equal(still, h.Image().Pix) {
					t.Fatalf("%s: restored window did not resume the orbit", pause.name)
				}
			}
		})
	}
}

func TestSpinnerReducedMotionAlongsideRegularMotion(t *testing.T) {
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			spinner.Spinner(spinner.Options{Size: spinner.XLarge, Label: prop.Str("Regular")})
			theme.WithReducedMotion(ui.NewSignal(true), func() {
				spinner.Spinner(spinner.Options{Size: spinner.XLarge, Label: prop.Str("Reduced")})
			})
		})
	}, testkit.WithSize(100, 100))

	regular := h.MustAccessByRole(ui.RoleProgress, "Regular")
	reduced := h.MustAccessByRole(ui.RoleProgress, "Reduced")
	if regular.Bounds.H != 32 || reduced.Bounds.H != 32 || regular.Bounds.Y+32 > reduced.Bounds.Y {
		t.Fatalf("expected separate paint regions, got %v and %v", regular.Bounds, reduced.Bounds)
	}
	pixels := func(r ui.Rect) []byte {
		img := h.Image()
		return img.Pix[int(r.Y)*img.Stride : int(r.Y+r.H)*img.Stride]
	}

	// Align just after a shared 100 ms step boundary so 50 ms advances regular
	// frames while the reduced spinner stays on the same discrete step.
	rem := time.Duration(h.Now().UnixNano() % int64(100*time.Millisecond))
	h.Advance(101*time.Millisecond - rem)
	fast, slow := bytes.Clone(pixels(regular.Bounds)), bytes.Clone(pixels(reduced.Bounds))
	h.AssertBudget("mixed orbit paint-only", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(34 * time.Millisecond)
	})
	if bytes.Equal(fast, pixels(regular.Bounds)) {
		t.Fatal("the reduced instance affected the regular instance's motion")
	}
	if !bytes.Equal(slow, pixels(reduced.Bounds)) {
		t.Fatal("the reduced instance changed phase inside one step")
	}
	h.Advance(100 * time.Millisecond)
	if bytes.Equal(slow, pixels(reduced.Bounds)) {
		t.Fatal("the reduced instance failed to advance through paint alone")
	}
}

func TestSpinnerClippingHidingAndRemount(t *testing.T) {
	mounted := ui.NewSignal(true)
	hidden := ui.NewSignal(false)
	left := ui.NewSignal(float32(0))

	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(40), s.Height(40), s.Overflow(s.Clip)).Hidden(hidden).Children(func() {
			ui.Show(mounted, func() {
				spinner.Spinner(spinner.Options{Size: spinner.XLarge}).Key("loading").Style(
					s.Position(s.Absolute),
					s.Left(left),
					s.Top(0),
				)
			})
		})
	}, testkit.WithSize(100, 100))
	h.SetLocale("en")

	for _, phase := range []struct {
		name            string
		mounted, hidden bool
		left            float32
	}{
		{"visible", true, false, 0},
		{"partly clipped", true, false, 24},
		{"fully clipped", true, false, 41},
		{"visible again", true, false, 0},
		{"hidden by parent", true, true, 0},
		{"shown by parent", true, false, 0},
		{"unmounted", false, false, 0},
		{"remounted", true, false, 0},
	} {
		t.Run(phase.name, func(t *testing.T) {
			mounted.Set(phase.mounted)
			hidden.Set(phase.hidden)
			left.Set(phase.left)
			h.Frame()
			wantMotion := phase.mounted && !phase.hidden && phase.left < 40
			if !wantMotion {
				assertSpinnerStopped(t, h)
			}
			still := bytes.Clone(h.Image().Pix)
			h.AssertBudget("phase advance", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
				h.Advance(300 * time.Millisecond)
			})
			if moved := !bytes.Equal(still, h.Image().Pix); moved != wantMotion || spinnerScheduled(h) != wantMotion {
				t.Fatalf("want paint-only motion=%v, pixels moved=%v, scheduled=%v", wantMotion, moved, spinnerScheduled(h))
			}
			n, ok := h.AccessByRole(ui.RoleProgress, "Loading")
			if phase.mounted && !phase.hidden && phase.left == 0 && (!ok || n.Now != -1) {
				t.Fatalf("visible spinner lost localized indeterminate semantics: %+v", n)
			}
			if (!phase.mounted || phase.hidden) && ok {
				t.Fatal("hidden or unmounted spinner remained accessible")
			}
		})
	}
}

func TestSpinnerReactiveTrackColorLabelAndRedundantSemantics(t *testing.T) {
	col := ui.NewSignal(s.Hex("#b34b40"))
	hideTrack := ui.NewSignal(false)
	label := ui.NewSignal("Saving")

	h := testkit.New(t, func() {
		ui.DynamicOn(hideTrack.Get, func(ht bool) {
			spinner.Spinner(spinner.Options{
				Size:      spinner.XLarge,
				Color:     col.Get,
				HideTrack: ht,
				Label:     label.Get,
			}).AccessHidden(true)
		})
	}, testkit.WithSize(100, 100))

	if _, ok := h.AccessByRole(ui.RoleProgress, "Saving"); ok {
		t.Fatal("decorative status still announced a second loading indicator")
	}
	h.SetWindowActive(false)
	assertSpinnerStopped(t, h)

	first := bytes.Clone(h.Image().Pix)
	hideTrack.Set(true)
	h.Frame()
	if bytes.Equal(first, h.Image().Pix) {
		t.Fatal("HideTrack did not remove the track")
	}
	col.Set(s.Hex("#4477cc"))
	first = bytes.Clone(h.Image().Pix)
	h.Frame()
	if bytes.Equal(first, h.Image().Pix) {
		t.Fatal("host color update did not reach the light")
	}
	// Symbolic palette colors resolve cleanly without turning black.
	col.Set(s.Palette.Accent)
	first = bytes.Clone(h.Image().Pix)
	h.Frame()
	if bytes.Equal(first, h.Image().Pix) {
		t.Fatal("symbolic palette color did not resolve")
	}
}

func TestSpinnerTrackUsesAppearanceBorderAndLiveSwitch(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/high-contrast=%t", mode, hc), func(t *testing.T) {
				hideTrack := ui.NewSignal(false)
				tok := theme.Resolve(mode, hc)
				h := testkit.New(t, func() {
					tks := theme.TokensOf()
					ui.Box().Style(
						s.Width(s.Fill),
						s.Height(s.Fill),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Background(func() s.Color { return tks.Get().Surface.Canvas }),
					).Children(func() {
						ui.DynamicOn(hideTrack.Get, func(ht bool) {
							spinner.Spinner(spinner.Options{
								Size:      spinner.XLarge,
								Label:     prop.Str("Loading"),
								Color:     func() s.Color { return s.Hex("#bb3577") },
								HideTrack: ht,
							})
						})
					})
				}, testkit.WithSize(72, 72), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: mode, HighContrast: hc}))

				h.SetWindowActive(false)
				assertSpinnerStopped(t, h)

				node := h.MustAccessByRole(ui.RoleProgress, "Loading")
				b := node.Bounds
				x, y := int(b.X+b.W)-5, int(b.Y+b.H/2)
				want := theme.Composite(tok.Border.Hairline, tok.Surface.Canvas)
				if got := h.Image().RGBAAt(x, y); got != (color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}) {
					t.Errorf("track = %v, want %v", got, want)
				}
				hideTrack.Set(true)
				h.Frame()
				canvas := tok.Surface.Canvas
				if got := h.Image().RGBAAt(x, y); got != (color.RGBA{R: canvas.R, G: canvas.G, B: canvas.B, A: 255}) {
					t.Errorf("hidden track = %v, want canvas %v", got, canvas)
				}
			})
		}
	}

	// Live theme switch + scoped WithTokens subtree.
	h := testkit.New(t, func() {
		tks := theme.TokensOf()
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Box().Style(
				s.Width(64), s.Height(64), s.Align(s.Center), s.Justify(s.Center),
				s.Background(func() s.Color { return tks.Get().Surface.Canvas }),
			).Children(func() {
				spinner.Spinner(spinner.Options{Size: spinner.XLarge, Label: prop.Str("Root")})
			})
			oled := ui.NewSignal(theme.Resolve(theme.AppearanceBlack, false))
			theme.WithTokens(oled, func() {
				st := theme.TokensOf()
				ui.Box().Style(
					s.Width(64), s.Height(64), s.Align(s.Center), s.Justify(s.Center),
					s.Background(func() s.Color { return st.Get().Surface.Canvas }),
				).Children(func() {
					spinner.Spinner(spinner.Options{Size: spinner.XLarge, Label: prop.Str("Scoped")})
				})
			})
		})
	}, testkit.WithSize(140, 72), testkit.WithMode(theme.AppearanceLight))

	h.SetWindowActive(false)
	assertSpinnerStopped(t, h)
	rootNode := h.MustAccessByRole(ui.RoleProgress, "Root")
	scopedNode := h.MustAccessByRole(ui.RoleProgress, "Scoped")
	rx, ry := int(rootNode.Bounds.X+rootNode.Bounds.W)-5, int(rootNode.Bounds.Y+rootNode.Bounds.H/2)
	sx, sy := int(scopedNode.Bounds.X+scopedNode.Bounds.W)-5, int(scopedNode.Bounds.Y+scopedNode.Bounds.H/2)

	lightTok := theme.Resolve(theme.AppearanceLight, false)
	oledTok := theme.Resolve(theme.AppearanceBlack, false)
	wantLight := theme.Composite(lightTok.Border.Hairline, lightTok.Surface.Canvas)
	wantOLED := theme.Composite(oledTok.Border.Hairline, oledTok.Surface.Canvas)
	if got := h.Image().RGBAAt(rx, ry); got != (color.RGBA{R: wantLight.R, G: wantLight.G, B: wantLight.B, A: 255}) {
		t.Fatalf("root light track = %v, want %v", got, wantLight)
	}
	if got := h.Image().RGBAAt(sx, sy); got != (color.RGBA{R: wantOLED.R, G: wantOLED.G, B: wantOLED.B, A: 255}) {
		t.Fatalf("scoped OLED track = %v, want %v", got, wantOLED)
	}

	h.SetMode(theme.AppearanceDark)
	darkTok := theme.Resolve(theme.AppearanceDark, false)
	wantDark := theme.Composite(darkTok.Border.Hairline, darkTok.Surface.Canvas)
	if got := h.Image().RGBAAt(rx, ry); got != (color.RGBA{R: wantDark.R, G: wantDark.G, B: wantDark.B, A: 255}) {
		t.Fatalf("root dark track after switch = %v, want %v", got, wantDark)
	}
	if got := h.Image().RGBAAt(sx, sy); got != (color.RGBA{R: wantOLED.R, G: wantOLED.G, B: wantOLED.B, A: 255}) {
		t.Fatalf("scoped OLED track changed on root switch: got %v, want %v", got, wantOLED)
	}
}

func TestSpinnerDynamicNativeThemedSubtreeAndCallerDraw(t *testing.T) {
	subTheme := ui.NewSignal(ui.LightTheme())
	callerDraws := 0
	h := testkit.New(t, func() {
		ui.Themed(subTheme).Style(s.Width(64), s.Height(64), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			spinner.Spinner(spinner.Options{Size: spinner.XLarge, Label: prop.Str("Themed")}).Draw(func(*ui.Painter, ui.Rect) {
				callerDraws++
			})
		})
	}, testkit.WithSize(72, 72), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	h.SetWindowActive(false)
	if callerDraws == 0 {
		t.Fatal("caller Draw did not run")
	}
	node := h.MustAccessByRole(ui.RoleProgress, "Themed")
	// Verify spinner still painted its track even with caller Draw chained on root.
	lightImg := bytes.Clone(h.Image().Pix)
	tx, ty := int(node.Bounds.X+node.Bounds.W)-5, int(node.Bounds.Y+node.Bounds.H/2)
	bgLight := h.Image().RGBAAt(0, 0)
	if h.Image().RGBAAt(tx, ty) == bgLight {
		t.Fatal("chaining Draw on Spinner erased the spinner graphic")
	}

	subTheme.Set(ui.DarkTheme())
	h.Frame()
	if bytes.Equal(lightImg, h.Image().Pix) {
		t.Fatal("dynamic ui.Themed Light -> Dark toggle did not update spinner paint")
	}
	darkTok := theme.TokensFor(ui.DarkTheme())
	wantDark := theme.Composite(darkTok.Border.Hairline, ui.DarkTheme().Background)
	got := h.Image().RGBAAt(tx, ty)
	if got != (color.RGBA{R: wantDark.R, G: wantDark.G, B: wantDark.B, A: 255}) {
		t.Fatalf("dynamic ui.Themed dark track = %v, want %v", got, wantDark)
	}
}

func TestAsyncSpinnerColor(t *testing.T) {
	var src *ui.AsyncSource[s.Color]
	h := testkit.New(t, func() {
		input, supply := ui.NewAsyncSource[s.Color]()
		src = supply
		spinner.Spinner(spinner.Options{Color: input.Get})
	}, testkit.WithReduceMotion(true))
	h.Frame()
	before := bytes.Clone(h.Image().Pix)
	src.Resolve(s.RGB(222, 20, 40))
	h.Frame()
	if bytes.Equal(before, h.Image().Pix) {
		t.Fatal("first resolved input did not repaint")
	}
}
