package markdown_test

import (
	"image"
	"strings"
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
			ink, line := tok.ReadingLink()
			ratio := theme.ContrastRatio(ink, tok.Surface.Canvas)
			body := theme.ContrastRatio(tok.Text.Primary, tok.Surface.Canvas)
			t.Logf("link %v on %v: %.2f, body %.2f", ink, tok.Surface.Canvas, ratio, body)
			if mode == theme.AppearanceDark && (ratio < 4.5 || ratio >= body) {
				t.Fatalf("dark link contrast %.2f, body %.2f", ratio, body)
			}
			if !line.IsSet() {
				line = ink
			} else {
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
					lines := decorationRows(h, r, line)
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

// A decoration covers the run in one scanline.
func decorationRows(h *testkit.Harness, r ui.Rect, ink s.Color) int {
	rows := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		if float32(h.CountColorIn(ui.Rect{X: r.X, Y: float32(y), W: r.W, H: 1}, ink, 8)) >= .85*r.W {
			rows++
		}
	}
	return rows
}

func TestReaderLinkDecorationSwitch(t *testing.T) {
	opts := theme.AppearanceOptions{Mode: theme.AppearanceDark}
	custom := &nativemd.Theme{Link: s.RGB(204, 127, 94), LinkUnderline: true}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			markdown.Reader(nil, "[Embedded](target)\n\n~~removed~~", markdown.ReaderOptions{HideHeader: true, Flow: &markdown.FlowLayout{}})
			markdown.Reader(nil, "[Custom](target)", markdown.ReaderOptions{HideHeader: true, Theme: custom})
		})
	}, testkit.WithAppearanceOptions(opts), testkit.WithSize(320, 180))
	h.Frame()
	for _, o := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceLight, Accent: s.RGB(202, 70, 95)},
		{Mode: theme.AppearanceBlack, Accent: s.RGB(40, 103, 168)},
		{Mode: theme.AppearanceBlack, HighContrast: true},
		{Mode: theme.AppearanceDark},
	} {
		h.MoveTo(ui.Point{X: 300, Y: 160})
		h.SetAppearanceOptions(o)
		tok := theme.ResolveOptions(o, false)
		ink := tok.Native.Accent
		if o.Mode == theme.AppearanceDark || o.Accent.IsSet() {
			ink = tok.Action.InlineText
		}
		hover, strike := ink, tok.Text.Primary
		r := h.MustAccessByRole(ui.RoleLink, "Embedded").Bounds
		if h.CountColorIn(r, ink, 8) < 3 {
			t.Errorf("%s missing ink %v", o.Mode, ink)
		}
		if o.Mode == theme.AppearanceBlack {
			hover = tok.Border.FrameFocus
			if o.HighContrast {
				hover = tok.Border.Hairline
			}
			strike = hover
			if decorationRows(h, r, hover) != 1 {
				t.Errorf("missing resting line %v", hover)
			}
		}
		h.MoveTo(ui.Point{X: r.X + 5, Y: r.Y + r.H/2})
		h.Frame()
		if decorationRows(h, r, hover) != 1 {
			t.Errorf("%s missing hover line %v", o.Mode, hover)
		}
		removed := h.MustFind("removed")
		removed.W = min(removed.W, 40)
		if decorationRows(h, removed, strike) != 1 {
			t.Errorf("%s missing strike %v in %v", o.Mode, strike, removed)
		}
		if decorationRows(h, h.MustAccessByRole(ui.RoleLink, "Custom").Bounds, custom.Link) != 1 {
			t.Errorf("%s: custom underline did not retain host ink", o.Mode)
		}
	}
}

func BenchmarkReaderOLEDScroll(b *testing.B) {
	var st markdown.State
	b.Cleanup(st.Reset)
	src := strings.Repeat("Paragraph with **emphasis**.\n\n~~~go\nfunc value() int { return 42 }\n~~~\n\n", 30)
	h := testkit.New(b, func() {
		markdown.Reader(&st, src, markdown.ReaderOptions{Height: 400, HideHeader: true})
	}, testkit.WithMode(theme.AppearanceBlack), testkit.WithSize(620, 420))
	h.Frame()
	scroll := st.Scroll()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		scroll.ScrollTo(0, float32(i%100)*10)
		h.Frame()
	}
}
