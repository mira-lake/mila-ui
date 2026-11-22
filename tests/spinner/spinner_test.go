package spinner_test

import (
	"bytes"
	"fmt"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSpinnerSizesAndIndeterminateSemantics(t *testing.T) {
	for _, variant := range []spinner.Variant{spinner.Arc, spinner.DotMatrix} {
		for _, size := range []spinner.Size{spinner.XSmall, spinner.Small, spinner.Medium, spinner.Large, spinner.XLarge, 0, 255} {
			tt := ui.NewTester(func(c *ui.Context) {
				spinner.Spinner(c, spinner.Options{Size: size, Variant: variant, Label: "Saving"})
			}, 100, 100)
			n, ok := tt.AccessByRole(ui.RoleProgress, "Saving")
			want := float32(size)
			if size == 0 || size == 255 {
				want = 20
			}
			if !ok || n.Bounds.W != want || n.Bounds.H != want {
				t.Fatalf("variant %d size %d: bounds=%v", variant, size, n.Bounds)
			}
			if n.Min != 0 || n.Max != 1 || n.Now != -1 || n.Focusable {
				t.Fatalf("variant %d size %d: expected an indeterminate, nonfocusable progress indicator, got %+v", variant, size, n)
			}
			tt.Key(0, ui.KeyTab)
			if tt.Focused("Saving") {
				t.Fatal("a loading indicator became a keyboard action")
			}
		}
	}
}

func TestSpinnerPaintMotionAndWindowRest(t *testing.T) {
	for _, mode := range []struct {
		name             string
		instance, system bool
	}{
		{"regular", false, false},
		{"instance reduced", true, false},
		{"system reduced", false, true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			builds := 0
			tt := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				c.SetTheme(theme.Theme(true))
				spinner.Spinner(c, spinner.Options{Size: spinner.XLarge, ReduceMotion: mode.instance})
			}, 100, 100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: mode.system}})
			first := bytes.Clone(tt.Image().Pix)
			before := builds
			tt.Advance(300 * time.Millisecond)
			if bytes.Equal(first, tt.Image().Pix) || builds != before {
				t.Fatal("orbit stopped or its paint frames rebuilt the view")
			}
			if want := !mode.instance && !mode.system; tt.FramePending() != want {
				t.Fatalf("immediate frame pending=%v, want %v", tt.FramePending(), want)
			}
			for _, pause := range []func(){func() { tt.SetWindowActive(false) }, func() { tt.SetWindowHidden(true) }} {
				pause()
				tt.Advance(time.Second)
				still := bytes.Clone(tt.Image().Pix)
				tt.Advance(time.Second)
				if tt.FramePending() || !bytes.Equal(still, tt.Image().Pix) {
					t.Fatal("hidden/inactive loading indicator kept repainting")
				}
				tt.SetWindowActive(true)
				tt.SetWindowHidden(false)
				still = bytes.Clone(tt.Image().Pix)
				tt.Advance(300 * time.Millisecond)
				if bytes.Equal(still, tt.Image().Pix) {
					t.Fatal("restored window did not resume the orbit")
				}
			}
		})
	}
}

func TestSpinnerDotMatrixMotionReducedStaticAndWindowRest(t *testing.T) {
	for _, mode := range []struct {
		name             string
		instance, system bool
	}{
		{"regular", false, false},
		{"instance reduced", true, false},
		{"system reduced", false, true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			builds := 0
			reduced := mode.instance || mode.system
			tt := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				c.SetTheme(theme.Theme(true))
				ui.Box(c).Fill().Center().Background(c.Theme().Background).Children(func() {
					spinner.Spinner(c, spinner.Options{
						Size:         spinner.Small,
						Variant:      spinner.DotMatrix,
						Color:        c.Theme().Accent,
						ReduceMotion: mode.instance,
					})
				})
			}, 72, 72, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: mode.system}})
			first := bytes.Clone(tt.Image().Pix)
			// Confirm the 3x3 matrix actually painted visible non-background pixels.
			bg := tt.Image().RGBAAt(2, 2)
			painted := false
			for y := 24; y < 48 && !painted; y++ {
				for x := 24; x < 48; x++ {
					if tt.Image().RGBAAt(x, y) != bg {
						painted = true
						break
					}
				}
			}
			if !painted {
				t.Fatal("dot matrix painted no visible dots")
			}

			before := builds
			tt.Advance(250 * time.Millisecond)
			if builds != before {
				t.Fatalf("dot matrix paint frames rebuilt the view: %d -> %d", before, builds)
			}
			if reduced {
				if tt.FramePending() || !bytes.Equal(first, tt.Image().Pix) {
					t.Fatalf("reduced-motion dot matrix must remain static without scheduled frames (pending=%v)", tt.FramePending())
				}
				return
			}
			if bytes.Equal(first, tt.Image().Pix) || !tt.FramePending() {
				t.Fatalf("regular dot matrix did not animate via paint scheduling (pending=%v)", tt.FramePending())
			}
			for _, pause := range []func(){func() { tt.SetWindowActive(false) }, func() { tt.SetWindowHidden(true) }} {
				pause()
				tt.Advance(500 * time.Millisecond)
				still := bytes.Clone(tt.Image().Pix)
				tt.Advance(500 * time.Millisecond)
				if tt.FramePending() || !bytes.Equal(still, tt.Image().Pix) {
					t.Fatal("hidden/inactive dot matrix kept scheduling frames")
				}
				tt.SetWindowActive(true)
				tt.SetWindowHidden(false)
				still = bytes.Clone(tt.Image().Pix)
				tt.Advance(250 * time.Millisecond)
				if bytes.Equal(still, tt.Image().Pix) || !tt.FramePending() {
					t.Fatal("restored window did not resume dot matrix motion")
				}
			}
		})
	}
}

func TestSpinnerReducedMotionAlongsideRegularMotion(t *testing.T) {
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Children(func() {
			spinner.Spinner(c, spinner.Options{Size: spinner.XLarge, Label: "Regular"})
			spinner.Spinner(c, spinner.Options{Size: spinner.XLarge, Label: "Reduced", ReduceMotion: true})
		})
	}, 100, 100)
	regular, _ := tt.AccessByRole(ui.RoleProgress, "Regular")
	reduced, _ := tt.AccessByRole(ui.RoleProgress, "Reduced")
	if regular.Bounds.H != 32 || reduced.Bounds.H != 32 || regular.Bounds.Y+32 > reduced.Bounds.Y {
		t.Fatalf("expected separate paint regions, got %v and %v", regular.Bounds, reduced.Bounds)
	}
	pixels := func(r ui.Rect) []byte {
		img := tt.Image()
		return img.Pix[int(r.Y)*img.Stride : int(r.Y+r.H)*img.Stride]
	}

	// Start just after a shared 100 ms boundary so the first advance
	// gives the regular instance several frames within one reduced step.
	tt.Advance(101*time.Millisecond - time.Duration(tt.Now().UnixNano()%int64(100*time.Millisecond)))
	tt.Frame()
	before := builds
	fast, slow := bytes.Clone(pixels(regular.Bounds)), bytes.Clone(pixels(reduced.Bounds))
	tt.Advance(50 * time.Millisecond)
	if bytes.Equal(fast, pixels(regular.Bounds)) {
		t.Fatal("the reduced instance affected the regular instance's motion")
	}
	if !bytes.Equal(slow, pixels(reduced.Bounds)) {
		t.Fatal("the reduced instance changed phase inside one step")
	}
	tt.Advance(100 * time.Millisecond)
	if bytes.Equal(slow, pixels(reduced.Bounds)) || builds != before {
		t.Fatal("the reduced instance failed to advance through paint alone")
	}
}

func TestSpinnerClippingHidingAndRemount(t *testing.T) {
	for _, variant := range []spinner.Variant{spinner.Arc, spinner.DotMatrix} {
		t.Run(fmt.Sprintf("variant=%d", variant), func(t *testing.T) {
			mounted, hidden, left := true, false, float32(0)
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				ui.Box(c).Size(40, 40).Clip().Hidden(hidden).Children(func() {
					if mounted {
						c.Key("loading")
						spinner.Spinner(c, spinner.Options{Size: spinner.XLarge, Variant: variant}).Absolute().Left(left).Top(0)
					}
				})
			}, 100, 100)
			tt.SetLocale("en")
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
					mounted, hidden, left = phase.mounted, phase.hidden, phase.left
					tt.Frame()
					still, before := bytes.Clone(tt.Image().Pix), builds
					tt.Advance(300 * time.Millisecond)
					wantMotion := mounted && !hidden && left < 40
					if moved := !bytes.Equal(still, tt.Image().Pix); moved != wantMotion || tt.FramePending() != wantMotion || builds != before {
						t.Fatalf("want paint-only motion=%v, pixels moved=%v, pending=%v, builds %d -> %d", wantMotion, moved, tt.FramePending(), before, builds)
					}
					n, ok := tt.AccessByRole(ui.RoleProgress, "Loading")
					if mounted && !hidden && left == 0 && (!ok || n.Now != -1) {
						t.Fatalf("visible spinner lost localized indeterminate semantics: %+v", n)
					}
					if (!mounted || hidden) && ok {
						t.Fatal("hidden or unmounted spinner remained accessible")
					}
				})
			}
		})
	}
}

func TestSpinnerTrackColorAndRedundantSemantics(t *testing.T) {
	o := spinner.Options{Size: spinner.XLarge, Color: ui.Hex("#b34b40"), Label: "Saving"}
	tt := ui.NewTester(func(c *ui.Context) { spinner.Spinner(c, o).AccessHidden(true) }, 100, 100)
	if _, ok := tt.AccessByRole(ui.RoleProgress, "Saving"); ok {
		t.Fatal("decorative status still announced a second loading indicator")
	}
	first := bytes.Clone(tt.Image().Pix)
	o.HideTrack = true
	tt.Frame()
	if bytes.Equal(first, tt.Image().Pix) {
		t.Fatal("HideTrack did not remove the track")
	}
	o.Color = ui.Hex("#4477cc")
	first = bytes.Clone(tt.Image().Pix)
	tt.Frame()
	if bytes.Equal(first, tt.Image().Pix) {
		t.Fatal("host color update did not reach the light")
	}
}

func TestSpinnerTrackUsesAppearanceBorder(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/high-contrast=%t", mode, hc), func(t *testing.T) {
				appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc})
				tok := theme.TokensForAppearance(appearance)
				o := spinner.Options{Size: spinner.XLarge, Label: "Loading", Color: ui.Hex("#bb3577")}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(appearance.Theme)
					ui.Box(c).Fill().Center().Background(tok.Surface.Canvas).Children(func() {
						spinner.Spinner(c, o)
					})
				}, 72, 72)
				tt.SetWindowActive(false)
				node, ok := tt.AccessByRole(ui.RoleProgress, "Loading")
				if !ok {
					t.Fatal("missing spinner")
				}
				// Sample the track to the right of the resting arc.
				b := node.Bounds
				x, y := int(b.X+b.W)-5, int(b.Y+b.H/2)
				want := theme.Composite(tok.Border.Hairline, tok.Surface.Canvas)
				if got := tt.Image().RGBAAt(x, y); got != (color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}) {
					t.Errorf("track = %v, want %v", got, want)
				}
				o.HideTrack = true
				tt.Frame()
				canvas := tok.Surface.Canvas
				if got := tt.Image().RGBAAt(x, y); got != (color.RGBA{R: canvas.R, G: canvas.G, B: canvas.B, A: 255}) {
					t.Errorf("hidden track = %v, want canvas %v", got, canvas)
				}
			})
		}
	}
}

func TestSpinnerDotMatrixRendersNineSeparatedDots(t *testing.T) {
	for _, sz := range []spinner.Size{spinner.XSmall, spinner.Small} {
		t.Run(fmt.Sprintf("size=%d", sz), func(t *testing.T) {
			hc := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, HighContrast: true})
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(hc.Theme)
				ui.Box(c).Fill().Center().Background(ui.Hex("#000000")).Children(func() {
					spinner.Spinner(c, spinner.Options{
						Size:         sz,
						Variant:      spinner.DotMatrix,
						Color:        ui.Hex("#ffffff"),
						ReduceMotion: true,
					})
				})
			}, 72, 72)

			im := tt.Image()
			diameter := float64(sz)
			origin := 36.0 - diameter/2
			grid := diameter * 0.75
			dot := grid * 0.235
			gap := (grid - 3*dot) / 2
			pitch := dot + gap
			start := origin + (diameter-grid)/2

			luma := func(x, y float64) int {
				px := im.RGBAAt(int(x), int(y))
				return int(px.R) + int(px.G) + int(px.B)
			}

			var centers [3][3]int
			for row := range 3 {
				for col := range 3 {
					cx := start + float64(col)*pitch + dot/2
					cy := start + float64(row)*pitch + dot/2
					centers[row][col] = luma(cx, cy)
					if centers[row][col] < 80 {
						t.Fatalf("dot (%d,%d) center at (%.1f,%.1f) not visibly lit: luma=%d", row, col, cx, cy, centers[row][col])
					}
				}
			}
			for row := range 3 {
				for col := range 2 {
					gx := start + float64(col)*pitch + dot + gap/2
					gy := start + float64(row)*pitch + dot/2
					gl := luma(gx, gy)
					if gl >= min(centers[row][col], centers[row][col+1]) {
						t.Fatalf("horizontal gap (%d,%d-%d) at (%.1f,%.1f) not darker than adjacent dots: gap=%d dots=(%d,%d)",
							row, col, col+1, gx, gy, gl, centers[row][col], centers[row][col+1])
					}
				}
			}
			for row := range 2 {
				for col := range 3 {
					gx := start + float64(col)*pitch + dot/2
					gy := start + float64(row)*pitch + dot + gap/2
					gl := luma(gx, gy)
					if gl >= min(centers[row][col], centers[row+1][col]) {
						t.Fatalf("vertical gap (%d-%d,%d) at (%.1f,%.1f) not darker than adjacent dots: gap=%d dots=(%d,%d)",
							row, row+1, col, gx, gy, gl, centers[row][col], centers[row+1][col])
					}
				}
			}
		})
	}
}
