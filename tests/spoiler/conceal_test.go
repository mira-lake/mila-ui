package spoiler_test

import (
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/spoiler"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPixelConcealmentFrames(t *testing.T) {
	testConcealmentFrames(t, spoiler.Pixel, theme.AppearanceLight)
}

func TestGrainConcealmentFrames(t *testing.T) {
	testConcealmentFrames(t, spoiler.Grain, theme.AppearanceLight)
}

func TestVeilConcealmentFrames(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			testConcealmentFrames(t, spoiler.Veil, mode)
		})
	}
}

func testConcealmentFrames(t *testing.T, variant spoiler.Variant, mode theme.AppearanceMode) {
	t.Helper()
	// Two different sets of glyphs in the same measured box must give
	// identical synthetic bands from the first concealed frame onward.
	run := func(secret, replacement string) []*image.RGBA {
		t.Helper()
		state := spoiler.NewState()
		value := ui.NewSignal(secret)
		var c *ui.Context
		h := testkit.New(t, func() {
			c = ui.Current()
			tok := theme.TokensOf()
			ui.Column().Style(s.Size(s.Fill), s.Padding(16),
				s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
			).Children(func() {
				spoiler.Text(state, value, spoiler.Options{
					Label: prop.Str("Field"), Variant: variant, Width: 320,
				})
			})
		}, testkit.WithSize(360, 100), testkit.WithMode(mode))
		h.SetLocale("en")
		button := h.MustAccessByRole(ui.RoleButton, "Show Field").Bounds
		body := button
		body.X += 4
		body.W -= 40 // Exclude the eye and the focus outline.
		body.Y += 4
		body.H -= 8
		var frames []*image.RGBA
		sample := func(phase string) int {
			t.Helper()
			info := h.MustAccessByRole(ui.RoleButton, "Show Field")
			if info.Expanded || !info.Focused || accessContainsSecret(h, secret) || accessContainsSecret(h, replacement) {
				t.Fatalf("%s: concealed control lost focus or exposed its value: %+v", phase, info)
			}
			screen := h.Image()
			img := testkit.CropRGBA(screen, body)
			bg := screen.RGBAAt(0, 0)
			paint, ok := testkit.PaintedBounds(img, bg, 24)
			if !ok || paint.Dx() < img.Bounds().Dx()*4/5 || paint.Dy() < img.Bounds().Dy()*3/4 {
				t.Errorf("%s: missing two-line cover, painted %v of %v", phase, paint, img.Bounds())
			}
			frames = append(frames, img)
			contrast := 0
			for y := range img.Bounds().Dy() {
				for x := range img.Bounds().Dx() {
					contrast += testkit.ColorDist(img.RGBAAt(x, y), bg)
				}
			}
			return contrast
		}

		h.ClickAt(button.Center())
		h.Advance(time.Second)
		if info := h.MustAccessByRole(ui.RoleButton, "Hide Field"); info.Description != secret {
			t.Fatalf("value was not disclosed: %+v", info)
		}
		h.Key(0, ui.KeyEscape)
		first := sample("escape")
		h.AssertBudget("concealment", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
			h.Advance(112 * time.Millisecond)
		})
		if !h.Animating() {
			t.Fatal("expected a closing transition")
		}
		middle := sample("closing")
		h.Advance(160 * time.Millisecond)
		settled := sample("settled")
		// A few scattered particles can span both lines without forming a
		// visible cover. The frost should build up without a bright flash.
		if first < settled/5 || middle < settled/5 {
			t.Errorf("cover too faint during concealment: %d, %d, settled %d", first, middle, settled)
		}
		if variant == spoiler.Veil && (first >= middle || middle > settled) {
			t.Errorf("unexpected frost contrast during concealment: %d, %d, settled %d", first, middle, settled)
		}

		h.Key(0, ui.KeySpace)
		h.Advance(220 * time.Millisecond)
		h.ClickAt(button.Center())
		sample("interrupted reveal")
		h.Advance(80 * time.Millisecond)
		sample("interrupted closing")
		h.Key(0, ui.KeyEnter)
		h.Advance(120 * time.Millisecond)
		if !h.MustAccessByRole(ui.RoleButton, "Hide Field").Expanded {
			t.Fatal("failed to reopen while closing")
		}
		value.Set(replacement)
		h.Frame()
		sample("replacement")
		state.SetRevealed(true)
		h.Frame()
		h.Advance(time.Second)
		// Run the change on the paint clock itself. A normal Key or Frame
		// after the change would advance the transition by one refresh.
		var concealedAt time.Time
		c.After(0, func() {
			concealedAt = c.Now()
			state.SetRevealed(false)
		})
		h.Frame()
		if !concealedAt.Equal(h.Now()) {
			t.Fatal("did not capture the zero-time concealment frame")
		}
		sample("host concealment at start")
		h.SettleFrames(2)
		sample("host concealment at 32 ms")
		state.Reset()
		h.Frame()
		sample("reset during concealment")
		if h.Animating() {
			t.Error("old reveal wave continued after reset")
		}
		state.SetRevealed(true)
		h.Frame()
		if !h.MustAccessByRole(ui.RoleButton, "Hide Field").Expanded {
			t.Fatal("reset suppressed the next reveal")
		}
		return frames
	}
	a := run("First paragraph\nSecond line", "New record\nOther line")
	b := run("WWW\niii", "Different\nReplacement")
	for i := range a {
		if !testkit.ImagesEqual(a[i], b[i]) {
			t.Errorf("concealed frame %d depends on the original glyphs", i)
		}
	}
}

func TestVeilReversalRefreshesFrost(t *testing.T) {
	const secret = "First paragraph\nSecond line"
	for _, end := range []string{"settle", "replace", "reduced", "inactive", "offscreen"} {
		t.Run(end, func(t *testing.T) {
			value := ui.NewSignal(secret)
			state := spoiler.NewState()
			reduced := ui.NewSignal(true)
			offscreen := ui.NewSignal(false)
			var c *ui.Context
			h := testkit.New(t, func() {
				c = ui.Current()
				ui.ScrollView().Style(s.Width(320), s.Height(80)).Children(func() {
					ui.Box().Style(s.Height(func() float32 {
						if offscreen.Get() {
							return 200
						}
						return 0
					}), s.NoShrink(true))
					theme.WithReducedMotion(reduced, func() {
						spoiler.Text(state, value, spoiler.Options{
							Label: prop.Str("Field"), Variant: spoiler.Veil, Width: 300,
						})
					})
				})
			}, testkit.WithSize(360, 120), testkit.WithMode(theme.AppearanceDark))
			h.SetLocale("en")
			field := h.MustAccessByRole(ui.RoleButton, "Show Field").Bounds
			still := testkit.CropRGBA(h.Image(), field)
			state.SetRevealed(true)
			h.Frame()
			reduced.Set(false)
			h.Advance(time.Second)
			hidden := func() {
				t.Helper()
				if h.MustAccessByRole(ui.RoleButton, "Show Field").Expanded ||
					accessContainsSecret(h, secret) || accessContainsSecret(h, value.Peek()) {
					t.Error("concealed veil exposed its contents")
				}
			}
			// Only the frost has a layer once the text is hidden. It must
			// repaint in the same frame as the cover, without an idle timer.
			conceal := func() {
				t.Helper()
				c.After(0, func() { state.SetRevealed(false) })
				before := h.Stats().Layers
				h.Frame()
				hidden()
				if n := h.Stats().Layers - before; n != 1 || h.Timers() != 0 {
					t.Errorf("direction change: layers=%d timers=%d", n, h.Timers())
				}
				delta := h.AssertBudget("returning frost", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
					h.SettleFrames(2)
				})
				if delta.Layers != 2 || h.Timers() != 0 {
					t.Errorf("first 32 ms: layers=%d timers=%d", delta.Layers, h.Timers())
				}
			}
			conceal()
			state.SetRevealed(true)
			h.SettleFrames(4)
			if !h.Animating() {
				t.Fatal("expected a partial reveal")
			}
			conceal()
			switch end {
			case "settle":
				h.SettleFrames(14)
			case "replace":
				value.Set("New record\nOther line")
				h.Frame()
			case "reduced":
				reduced.Set(true)
				h.Frame()
			case "inactive":
				h.SetWindowActive(false)
			case "offscreen":
				offscreen.Set(true)
				h.Frame()
			}
			hidden()
			if h.Animating() {
				t.Error("veil transition did not settle")
			}
			if end == "settle" || end == "replace" {
				before := h.Stats().Layers
				h.Advance(100 * time.Millisecond)
				if n := h.Stats().Layers - before; n == 0 || n > 3 {
					t.Errorf("unexpected ambient frost cadence after concealment: %d repaints", n)
				}
			} else {
				if h.Timers() != 0 {
					t.Error("suppressed veil retained an ambient timer")
				}
				if end == "reduced" && !testkit.ImagesEqual(still, testkit.CropRGBA(h.Image(), field)) {
					t.Error("reduced motion kept a partial frost texture")
				}
				h.AssertZeroIdleRepaints(8)
			}
		})
	}
}
