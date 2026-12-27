package link_test

import (
	"fmt"
	"image"
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/link"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestLinkInlineTypographyMatchesNativeAfterReplacement(t *testing.T) {
	label := strings.Repeat("the complete project guide ", 3)
	newHarness := func(native bool) (*testkit.Harness, *ui.Signal[float32]) {
		fontSize := ui.NewSignal(float32(16))
		h := testkit.New(t, func() {
			ui.RichText(func() {
				ui.Text("Read ")
				if native {
					ui.Link(label, "archive:guide")
				} else {
					link.Link(label, "archive:guide", link.Options{})
				}
				ui.Text(" before continuing.")
			}).Style(
				s.Width(250),
				s.Margin(12),
				s.LineHeight(1.7),
				s.Dynamic(func() s.Attr { return s.FontSize(fontSize.Get()) }),
			)
		}, testkit.WithSize(280, 500))
		return h, fontSize
	}

	native, nativeSize := newHarness(true)
	styled, styledSize := newHarness(false)
	var smallHeight float32
	for _, size := range []float32{16, 28, 16} {
		nativeSize.Set(size)
		styledSize.Set(size)
		native.Frame()
		styled.Frame()
		want := native.MustAccessByRole(ui.RoleLink, label)
		got := styled.MustAccessByRole(ui.RoleLink, label)
		if got.Bounds != want.Bounds {
			t.Fatalf("font=%v: native=%+v library=%+v", size, want, got)
		}
		if size == 16 {
			if smallHeight != 0 && got.Bounds.H != smallHeight {
				t.Fatal("paragraph typography did not return to its original layout")
			}
			smallHeight = got.Bounds.H
		} else if got.Bounds.H <= smallHeight {
			t.Fatal("link did not inherit the larger paragraph font")
		}
		if !styled.HasText("Read " + label + " before continuing.") {
			t.Fatal("link stopped participating in its paragraph")
		}
	}
	if len(styled.OpenedURLs()) != 0 {
		t.Fatal("typography rebuild navigated")
	}
}

func TestLinkDecorationSlotsShareNativeFocusAndActivation(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, decoration := range []struct {
			name     string
			icon     func() *ui.SVG
			external bool
		}{
			{"icon", icons.BookOpen, false},
			{"external", nil, true},
			{"both", icons.BookOpen, true},
		} {
			t.Run(fmt.Sprintf("%v/%s", direction, decoration.name), func(t *testing.T) {
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(16)).Children(func() {
						link.Link("Project guide", "archive:guide", link.Options{
							Icon: decoration.icon, External: decoration.external,
						})
						ui.Button("Continue")
					})
				}, testkit.WithSize(400, 160))
				h.SetDirection(direction)
				h.Key(0, ui.KeyTab)
				if !h.Focused("Project guide") {
					t.Fatal("native link did not receive keyboard focus")
				}
				h.Key(0, ui.KeyTab)
				if !h.Focused("Continue") {
					t.Fatal("decoration introduced an extra tab stop")
				}
				a := h.MustAccessByRole(ui.RoleLink, "Project guide")
				for i, x := range []float32{a.Bounds.X + 4, a.Bounds.X + a.Bounds.W - 4} {
					h.ClickAt(ui.Point{X: x, Y: a.Bounds.Y + a.Bounds.H/2})
					if got := h.OpenedURLs(); len(got) != i+1 || got[i] != "archive:guide" {
						t.Fatalf("slot %d did not activate exactly once: %q", i, got)
					}
				}
			})
		}
	}
}

func TestNavigationUsesCurrentThemeAndScopedTokens(t *testing.T) {
	for _, muted := range []bool{false, true} {
		t.Run(fmt.Sprintf("muted=%t", muted), func(t *testing.T) {
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
					link.Navigation("Project guide", "archive:guide", link.Options{
						Icon: icons.BookOpen, External: true, Underline: true,
					}, muted).Style(s.FontSize(28), s.FontWeight(s.Bold))
					ui.Button("Continue")
				})
			}, testkit.WithSize(400, 180), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight}))

			h.Key(0, ui.KeyTab)
			for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack, theme.AppearanceLight} {
				for _, highContrast := range []bool{false, true} {
					h.SetAppearanceOptions(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast})
					tok := theme.Resolve(mode, highContrast)
					want := tok.Action.InlineText
					if muted {
						want = tok.Text.Muted
					}
					a := h.MustAccessByRole(ui.RoleLink, "Project guide")
					if !a.Focused {
						t.Fatalf("theme switch lost native focus: %+v", a)
					}
					if !containsLinkInk(h.Image(), a.Bounds, want) {
						t.Fatalf("%s highContrast=%t muted=%t: missing foreground %v", mode, highContrast, muted, want)
					}
					ringArea := ui.Rect{X: a.Bounds.X, Y: a.Bounds.Y - 8, W: a.Bounds.W, H: 8}
					if !containsLinkInk(h.Image(), ringArea, tok.Focus.Ring) {
						t.Fatalf("%s highContrast=%t: missing native focus ring %v", mode, highContrast, tok.Focus.Ring)
					}
				}
			}

			r := h.MustFind("Project guide")
			h.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			tok := theme.Resolve(theme.AppearanceLight, true)
			want := tok.Action.InlineHover
			if muted {
				want = tok.Text.Primary
			}
			if !containsLinkInk(h.Image(), r, want) {
				t.Fatalf("muted=%t: missing hover foreground %v", muted, want)
			}
			if len(h.OpenedURLs()) != 0 {
				t.Fatal("theme/focus switch navigated")
			}
		})
	}

	// Dynamic native ui.Themed(signal) Light -> Dark updates link text & icon ink live.
	subTheme := ui.NewSignal(ui.LightTheme())
	hThemed := testkit.New(t, func() {
		ui.Themed(subTheme).Style(s.Padding(20)).Children(func() {
			link.Link("Project guide", "archive:guide", link.Options{
				Icon: icons.BookOpen, External: true, Underline: true,
			}).Style(s.FontSize(24), s.FontWeight(s.Bold))
		})
	}, testkit.WithSize(360, 120), testkit.WithMode(theme.AppearanceLight))

	lightTok := theme.TokensFor(ui.LightTheme())
	a := hThemed.MustAccessByRole(ui.RoleLink, "Project guide")
	if !containsLinkInk(hThemed.Image(), a.Bounds, lightTok.Action.InlineText) {
		t.Fatalf("dynamic ui.Themed light ink %v missing", lightTok.Action.InlineText)
	}
	subTheme.Set(ui.DarkTheme())
	hThemed.Frame()
	hThemed.Frame()
	darkTok := theme.TokensFor(ui.DarkTheme())
	a = hThemed.MustAccessByRole(ui.RoleLink, "Project guide")
	if !containsLinkInk(hThemed.Image(), a.Bounds, darkTok.Action.InlineText) {
		t.Fatalf("dynamic ui.Themed Light -> Dark ink %v missing", darkTok.Action.InlineText)
	}
}

func TestDecoratedStandaloneLinkFocusRingUsesSmallRadiusAndInlineStaysUntouched(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := app.Tokens()
	h := testkit.New(t, func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(24), s.Background(tok.Surface.Canvas)).Children(func() {
			link.Link("Decorated guide", "archive:guide", link.Options{Icon: icons.BookOpen})
			link.Link("External docs", "archive:external", link.Options{External: true})
			link.Link("Plain link", "archive:plain", link.Options{})
		})
	}, testkit.WithoutTheme(), testkit.WithSize(360, 220))

	isFocusInk := func(img *image.RGBA, x, y int) bool {
		p := img.RGBAAt(x, y)
		ring := tok.Focus.Ring
		dr := absDiffU8Link(p.R, ring.R)
		dg := absDiffU8Link(p.G, ring.G)
		db := absDiffU8Link(p.B, ring.B)
		return dr+dg+db <= 30
	}

	outset := int(tok.Focus.Offset + tok.Focus.Width)
	checkLink := func(name string, wantRounded bool) {
		t.Helper()
		h.Key(0, ui.KeyTab)
		a := h.MustAccessByRole(ui.RoleLink, name)
		if !a.Focused {
			t.Fatalf("%q did not receive focus", name)
		}
		img := h.Image()
		// Top straight edge of focus ring must be painted with focus ring ink.
		midX := int(a.Bounds.X + a.Bounds.W/2)
		topRingY := int(a.Bounds.Y) - outset
		if !isFocusInk(img, midX, topRingY) && !isFocusInk(img, midX, topRingY+1) {
			t.Fatalf("%q missing top focus ring stroke around (%d,%d)", name, midX, topRingY)
		}
		// Outer sharp corner vertex of the focus ring box (r.X-outset, r.Y-outset):
		// rounded corners leave this vertex unpainted while sharp radius=0 rings paint into it.
		cornerX := int(a.Bounds.X) - outset
		cornerY := int(math.Round(float64(a.Bounds.Y))) - outset
		cornerPainted := isFocusInk(img, cornerX, cornerY)
		if wantRounded && cornerPainted {
			t.Fatalf("%q focus ring painted sharp corner at (%d,%d) instead of using small radius", name, cornerX, cornerY)
		}
		if !wantRounded && !cornerPainted {
			t.Fatalf("%q plain link unexpectedly lost sharp corner focus ring at (%d,%d)", name, cornerX, cornerY)
		}
		if wantRounded && !isFocusInk(img, cornerX+2, cornerY+2) {
			t.Fatalf("%q rounded focus ring missing corner arc pixel at (%d,%d)", name, cornerX+2, cornerY+2)
		}
	}

	checkLink("Decorated guide", true)
	checkLink("External docs", true)
	checkLink("Plain link", false)
}

func absDiffU8Link(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

func containsLinkInk(img *image.RGBA, bounds ui.Rect, ink s.Color) bool {
	for y := int(bounds.Y); y < int(bounds.Y+bounds.H); y++ {
		for x := int(bounds.X); x < int(bounds.X+bounds.W); x++ {
			p := img.RGBAAt(x, y)
			if p.R == ink.R && p.G == ink.G && p.B == ink.B && p.A == ink.A {
				return true
			}
		}
	}
	return false
}

func BenchmarkLinkPaint(b *testing.B) {
	for _, kind := range []string{"native", "plain", "decorated", "muted"} {
		b.Run(kind, func(b *testing.B) {
			tt := ui.NewTester(func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
					switch kind {
					case "native":
						ui.Link("Project guide", "archive:guide")
					case "plain":
						link.Link("Project guide", "archive:guide", link.Options{})
					default:
						link.Navigation("Project guide", "archive:guide", link.Options{
							Icon: icons.BookOpen, External: true,
						}, kind == "muted")
					}
				})
			}, 400, 180)
			defer tt.Close()
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}

func TestNativeScopePreferences(t *testing.T) {
	native := ui.DarkTheme()
	native.FocusRingWidth = 1
	h := testkit.New(t, func() {
		ui.Themed(native).Style(s.Padding(20)).Children(func() {
			link.Link("Guide", "archive:guide", link.Options{Icon: icons.BookOpen, External: true}).Style(s.FontSize(24))
		})
	}, testkit.WithSize(300, 100), testkit.WithMode(theme.AppearanceLight))
	h.Key(0, ui.KeyTab)
	for _, hc := range []bool{true, false, true} {
		h.SetPreferences(ui.Preferences{HighContrast: hc, ReduceTransparency: hc})
		h.SettleFrames(3)
		a := h.MustAccessByRole(ui.RoleLink, "Guide")
		want := *native
		if hc {
			want.FocusRingWidth = theme.Resolve(theme.AppearanceDark, true).Focus.Width
			want.Scrollbar = want.TextMuted
		}
		tok := theme.TokensFor(&want)
		img := h.Image()
		x := int(a.Bounds.X + a.Bounds.W/2)
		y := int(a.Bounds.Y - tok.Focus.Offset)
		// Native themes may use translucent focus ink. Count painted
		// pixels across the straight edge against the adjacent backdrop.
		bg := img.RGBAAt(x, y-6)
		width := 0
		for width < 5 && img.RGBAAt(x, y-1-width) != bg {
			width++
		}
		if !a.Focused || width != int(tok.Focus.Width) || !containsLinkInk(img, a.Bounds, tok.Action.InlineText) {
			t.Fatalf("contrast=%t focus=%t ring width=%d want %v, ink=%t", hc, a.Focused, width, tok.Focus.Width, containsLinkInk(img, a.Bounds, tok.Action.InlineText))
		}
	}
}

func TestLinkIconSampling(t *testing.T) {
	calls := 0
	on := ui.NewSignal(true)
	h := testkit.New(t, func() {
		link.Link("Guide", "archive:guide", link.Options{Icon: func() *ui.SVG {
			calls++
			if on.Get() {
				return icons.BookOpen()
			}
			return nil
		}})
	})
	before := h.MustFind("Guide")
	calls = 0
	on.Set(false)
	h.Frame()
	if calls != 1 || h.MustFind("Guide").W >= before.W {
		t.Fatalf("icon change calls=%d", calls)
	}
}

func BenchmarkDecoratedTheme(b *testing.B) {
	mode := ui.NewSignal(theme.AppearanceLight)
	tt := ui.NewTester(func() {
		theme.Adopt(mode)
		for range 20 {
			link.Link("Guide", "archive:guide", link.Options{Icon: icons.BookOpen, External: true})
		}
	}, 320, 500)
	defer tt.Close()
	b.ReportAllocs()
	for b.Loop() {
		if mode.Peek() == theme.AppearanceLight {
			mode.Set(theme.AppearanceDark)
		} else {
			mode.Set(theme.AppearanceLight)
		}
		ui.Flush()
	}
}

func TestLinkNativeRingEdges(t *testing.T) {
	for _, nativeWidth := range []float32{0, 2} {
		t.Run(fmt.Sprint(nativeWidth), func(t *testing.T) {
			native := ui.DarkTheme()
			native.FocusRingWidth = nativeWidth
			icon := ui.NewSignal(icons.BookOpen())
			h := testkit.New(t, func() {
				ui.Themed(native).Style(s.Padding(20)).Children(func() {
					link.Link("Guide", "archive:guide", link.Options{Icon: icon.Get})
				})
			}, testkit.WithSize(300, 100), testkit.WithMode(theme.AppearanceLight))
			h.Key(0, ui.KeyTab)
			h.SetPreferences(ui.Preferences{HighContrast: true})
			h.SettleFrames(2)
			edge := func(rounded bool) {
				t.Helper()
				a := h.MustAccessByRole(ui.RoleLink, "Guide")
				img := h.Image()
				x, y := int(a.Bounds.X), int(a.Bounds.Y-native.FocusRingOffset)
				mid := x + int(a.Bounds.W/2)
				outer, inner := img.RGBAAt(mid, y-3), img.RGBAAt(mid, y-1)
				if !a.Focused || outer == img.RGBAAt(mid, y-5) || outer != inner {
					t.Errorf("focus=%t outer=%v inner=%v", a.Focused, outer, inner)
				}
				corner := img.RGBAAt(x-int(native.FocusRingOffset)-3, y-3)
				if (corner == outer) == rounded {
					t.Errorf("rounded=%t corner=%v edge=%v", rounded, corner, outer)
				}
			}
			edge(true)
			icon.Set(nil)
			h.SettleFrames(2)
			edge(false)
		})
	}
}

func TestLinkRingTokenChanges(t *testing.T) {
	base := theme.TokensFor(ui.DarkTheme())
	source := ui.NewSignal(&base)
	h := testkit.New(t, func() {
		theme.WithTokens(source, func() {
			link.Link("Guide", "archive:guide", link.Options{External: true})
		}).Style(s.Padding(20))
	}, testkit.WithSize(300, 100), testkit.WithPreferences(ui.Preferences{HighContrast: true}))
	h.Key(0, ui.KeyTab)
	h.SettleFrames(2)
	change := func(update func(*theme.Tokens)) {
		next := *source.Peek()
		update(&next)
		source.Set(&next)
		h.SettleFrames(2)
	}
	change(func(tok *theme.Tokens) { tok.Focus.Ring = tok.Text.Primary })
	check := func(rounded bool, width int) {
		t.Helper()
		a := h.MustAccessByRole(ui.RoleLink, "Guide")
		tok := source.Peek()
		d := int(tok.Focus.Offset) + width
		y := int(a.Bounds.Y) - d
		x := int(a.Bounds.X) - d
		img := h.Image()
		ink := tok.Focus.Ring
		edge := img.RGBAAt(int(a.Bounds.Center().X), y)
		if !a.Focused || edge.R != ink.R || edge.G != ink.G || edge.B != ink.B || (img.RGBAAt(x, y) == edge) == rounded {
			t.Errorf("focus=%t rounded=%t ring=%v edge=%v corner=%v", a.Focused, rounded, ink, edge, img.RGBAAt(x, y))
		}
	}
	check(true, 3)
	change(func(tok *theme.Tokens) { tok.Focus.Offset++ })
	check(true, 3)
	change(func(tok *theme.Tokens) { tok.Radius.Small = 0 })
	check(false, 3)
	change(func(tok *theme.Tokens) { tok.Focus.Width = 4 })
	check(false, 4)
	change(func(tok *theme.Tokens) { tok.Native = nil })
	check(false, 4)
}

func BenchmarkFocusedLinkTheme(b *testing.B) {
	for _, tc := range []struct {
		name            string
		contrast, focus bool
	}{
		{"unfocused", false, false},
		{"focused", false, true},
		{"contrast", true, true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			mode := ui.NewSignal(theme.AppearanceLight)
			tt := ui.NewTester(func() {
				theme.Adopt(mode)
				link.Link("Guide", "archive:guide", link.Options{External: true})
			}, 320, 100)
			defer tt.Close()
			tt.SetPreferences(ui.Preferences{HighContrast: tc.contrast, ReduceTransparency: true})
			if tc.focus {
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Guide") {
					b.Fatal("link did not receive focus")
				}
			}
			tt.Frame()
			b.ReportAllocs()
			for b.Loop() {
				if mode.Peek() == theme.AppearanceLight {
					mode.Set(theme.AppearanceDark)
				} else {
					mode.Set(theme.AppearanceLight)
				}
				ui.Flush()
			}
		})
	}
}
