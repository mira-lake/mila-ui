package markdown_test

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestReaderLinkPaint(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceLight, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			var st markdown.State
			t.Cleanup(st.Reset)
			h := testkit.New(t, func() {
				markdown.Reader(&st, "Read [Example](guide) and note[^a].\n\n[^a]: Details.", markdown.ReaderOptions{HideHeader: true})
			}, testkit.WithMode(mode), testkit.WithSize(360, 160))
			h.Frame()
			tok := theme.Resolve(mode, false)
			ink := tok.Native.Accent
			if mode == theme.AppearanceDark {
				ink = tok.Action.InlineText
			}
			ratio := theme.ContrastRatio(ink, tok.Surface.Canvas)
			body := theme.ContrastRatio(tok.Text.Primary, tok.Surface.Canvas)
			t.Logf("link %v on %v: %.2f, body %.2f", ink, tok.Surface.Canvas, ratio, body)
			if mode == theme.AppearanceDark && (ratio < 4.5 || ratio >= body) {
				t.Fatalf("dark link contrast %.2f, body %.2f", ratio, body)
			}
			line := ink
			if mode == theme.AppearanceBlack {
				line = tok.Border.FrameFocus
				if ratio := theme.ContrastRatio(line, tok.Surface.Canvas); ratio < 2.5 || ratio > 3.5 {
					t.Fatalf("resting underline contrast = %.2f", ratio)
				}
			}
			for _, label := range []string{"Example", "[1]"} {
				r := h.MustAccessByRole(ui.RoleLink, label).Bounds
				check := func(hover bool) {
					t.Helper()
					if h.CountColorIn(r, ink, 35) < 2 {
						t.Errorf("%q hover=%v: missing ink %v in %v", label, hover, ink, r)
					}
					// An underline covers the width of the run in one scanline.
					lines := 0
					for y := r.Y; y < r.Y+r.H; y++ {
						if float32(h.CountColorIn(ui.Rect{X: r.X, Y: float32(int(y)), W: r.W, H: 1}, line, 12)) >= .85*r.W {
							lines++
						}
					}
					want := 0
					if hover || mode == theme.AppearanceBlack {
						want = 1
					}
					if lines != want {
						t.Errorf("%q hover=%v: %d underline rows, want %d", label, hover, lines, want)
					}
				}
				check(false)
				h.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
				h.Frame()
				check(true)
				h.MoveTo(ui.Point{X: 340, Y: 140})
				h.Frame()
			}
		})
	}
}

func TestReaderLinkLayout(t *testing.T) {
	const src = "## [Heading](header)\n\n[Example](guide) with [a long **bold** link and `code` wrapping across several lines of text](details) [end](end).\n\n| Name |\n| --- |\n| [Cell](cell) |"
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			var baseline nativemd.Theme
			var bounds [4]ui.Rect
			var frames [3]*image.RGBA
			for _, legacy := range []bool{false, true} {
				var st markdown.State
				t.Cleanup(st.Reset)
				opt := markdown.ReaderOptions{HideHeader: true}
				if legacy {
					opt.Theme = &baseline
				}
				h := testkit.New(t, func() { markdown.Reader(&st, src, opt) }, testkit.WithSize(215, 400), testkit.WithMode(mode))
				h.Frame()
				if !legacy {
					baseline = *st.Native.Theme
					baseline.Link, baseline.LinkUnderline = s.Palette.Accent, false
				}
				for i, label := range []string{"Heading", "Example", "end", "Cell"} {
					r := h.MustAccessByRole(ui.RoleLink, label).Bounds
					if !legacy {
						bounds[i] = r
					} else if r != bounds[i] {
						t.Errorf("%q moved from %v to %v", label, r, bounds[i])
					}
				}
				if mode == theme.AppearanceLight {
					p := ui.Point{X: bounds[1].X + 5, Y: bounds[1].Y + 8}
					for i, act := range []func(){func() {}, func() { h.MoveTo(p) }, func() { h.Press(p, 0) }} {
						act()
						h.Frame()
						if !legacy {
							frames[i] = h.SnapshotRGBA()
						} else if n := testkit.DiffPixels(frames[i], h.Image()); n != 0 {
							t.Errorf("light frame %d changed %d pixels", i, n)
						}
					}
				}
				h.Close()
			}
		})
	}
}

func TestReaderLinkStreamAccent(t *testing.T) {
	var st markdown.State
	t.Cleanup(st.Reset)
	source := ui.NewSignal("## [Heading](h)\n\n")
	opts := theme.AppearanceOptions{Mode: theme.AppearanceDark}
	h := testkit.New(t, func() {
		markdown.Reader(&st, source, markdown.ReaderOptions{HideHeader: true, Streaming: func() bool { return true }, Paused: func() bool { return true }})
	}, testkit.WithAppearanceOptions(opts), testkit.WithSize(380, 240))
	h.Frame()
	source.Set(source.Peek() + "[**Bold**](b) and [`Code`](c)\n\n| Name |\n| --- |\n| [Cell](d) |\n\n")
	h.Frame()
	for _, accent := range []s.Color{{}, s.RGB(202, 70, 95)} {
		opts.Accent = accent
		h.SetAppearanceOptions(opts)
		ink := theme.ResolveOptions(opts, false).Action.InlineText
		for _, label := range []string{"Heading", "Bold", "Code", "Cell"} {
			r := h.MustAccessByRole(ui.RoleLink, label).Bounds
			if h.CountColorIn(r, ink, 22) < 3 {
				t.Errorf("%q did not follow inline ink %v", label, ink)
			}
		}
	}
}

func TestReaderLinkDecorationSwitch(t *testing.T) {
	opts := theme.AppearanceOptions{Mode: theme.AppearanceDark}
	custom := &nativemd.Theme{Link: s.RGB(204, 127, 94), LinkUnderline: true}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			markdown.Reader(nil, "[Embedded](target) and ~~removed~~", markdown.ReaderOptions{HideHeader: true, Flow: &markdown.FlowLayout{}})
			markdown.Reader(nil, "[Custom](target)", markdown.ReaderOptions{HideHeader: true, Theme: custom})
		})
	}, testkit.WithAppearanceOptions(opts), testkit.WithSize(320, 180))
	h.Frame()
	for _, mode := range []theme.AppearanceMode{theme.AppearanceBlack, theme.AppearanceLight, theme.AppearanceBlack, theme.AppearanceDark} {
		opts.Mode = mode
		h.SetAppearanceOptions(opts)
		line := theme.Resolve(theme.AppearanceBlack, false).Border.FrameFocus
		r := h.MustAccessByRole(ui.RoleLink, "Embedded").Bounds
		got := h.CountColorIn(r, line, 2)
		if (got >= int(r.W)-2) != (mode == theme.AppearanceBlack) {
			t.Errorf("%s: embedded link has %d gray pixels for width %g", mode, got, r.W)
		}
		r = h.MustAccessByRole(ui.RoleLink, "Custom").Bounds
		if h.CountColorIn(r, custom.Link, 2) < int(r.W)-2 {
			t.Errorf("%s: custom underline did not retain host ink", mode)
		}
	}
}
