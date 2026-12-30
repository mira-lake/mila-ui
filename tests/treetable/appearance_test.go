package treetable_test

import (
	"fmt"
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableCurrentRowAppearance(t *testing.T) {
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceLight, HighContrast: true},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceDark, HighContrast: true},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc=%v", options.Mode, options.HighContrast), func(t *testing.T) {
			app := theme.NewAppearance(options)
			tok := app.Tokens()
			st := treeState(t)
			h := testkit.New(t, func() {
				treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Width: 260}}, nil,
					treetable.Options{Label: prop.Str("Tree")}).Style(s.Size(s.Fill, s.Fill))
			}, testkit.WithSize(400, 300), testkit.WithAppearanceOptions(options), testkit.WithReduceMotion(true))
			clickTreeRow(t, h.Tester, "Platform")
			h.Key(0, ui.KeyDown)
			h.MoveTo(ui.Point{X: 390, Y: 285})
			if st.CurrentID() != "api" || st.CheckState("api") != ui.CheckOff {
				t.Fatal("moving the current row should leave the checkbox state alone")
			}
			row, ok := h.Find("API")
			if !ok {
				t.Fatal("missing current row")
			}
			want := theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)
			img := h.Image()
			const x = 220
			got := img.RGBAAt(x, int(row.Y+row.H/2))
			assertTreeSelectionPixel(t, "current row fill", got, want)
			if options.Mode == theme.AppearanceBlack {
				if want == tok.Surface.Canvas || theme.ContrastRatio(tok.Selection.Mark, want) < theme.ContrastNonText ||
					theme.ContrastRatio(tok.Selection.Text, want) < theme.ContrastNormalText {
					t.Fatalf("OLED selection fill=%v, mark=%v, text=%v", got, tok.Selection.Mark, tok.Selection.Text)
				}
			}
			current, ok := h.AccessByRole(ui.RoleRow, "API")
			if !ok {
				t.Fatal("missing native current tree row")
			}
			b := current.Bounds
			midY := int(b.Y + b.H/2)
			assertTreeSelectionPixel(t, "leading mark", img.RGBAAt(int(b.X)+1, midY), tok.Selection.Mark)
			assertTreeSelectionPixel(t, "trailing edge", img.RGBAAt(int(b.X+b.W)-2, midY), want)
			assertTreeSelectionPixel(t, "top edge", img.RGBAAt(x, int(b.Y)), want)
			assertTreeSelectionPixel(t, "bottom edge", img.RGBAAt(x, int(b.Y+b.H)-1), want)
		})
	}
}

func assertTreeSelectionPixel(t *testing.T, part string, got color.RGBA, want s.Color) {
	t.Helper()
	expected := color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}
	// Allow one level of rounding for the translucent selection wash.
	if got.A != expected.A ||
		int(max(got.R, expected.R))-int(min(got.R, expected.R)) > 1 ||
		int(max(got.G, expected.G))-int(min(got.G, expected.G)) > 1 ||
		int(max(got.B, expected.B))-int(min(got.B, expected.B)) > 1 {
		t.Errorf("%s = %v, want %v", part, got, expected)
	}
}

func TestHeaderTracksNativeDisclosureSpacing(t *testing.T) {
	st := treeState(t)
	for _, spacing := range []float32{4, 7} {
		h := testkit.New(t, func() {
			th := *theme.Theme(false)
			th.Spacing = spacing
			ui.Current().SetTheme(&th)
			treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Width: 300}}, func(id string, col int) {
				ui.Text("Cell " + id)
			}, treetable.Options{}).Style(s.Size(s.Fill, s.Fill))
		}, testkit.WithSize(430, 260), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
		header, ok := h.AccessByRole(ui.RoleColumnHeader, "Name")
		label, found := h.Find("Cell platform")
		if !ok || !found {
			t.Fatalf("spacing %v missing header=%v or label=%v", spacing, ok, found)
		}
		// Find the leftmost painted glyph pixel of the "Name" title inside the header row.
		img := h.Image()
		bg := img.RGBAAt(int(header.Bounds.X)+2, int(header.Bounds.Y+header.Bounds.H/2))
		headerTextX := -1
		for x := int(header.Bounds.X) + 4; x < int(header.Bounds.X+header.Bounds.W)-10; x++ {
			for y := int(header.Bounds.Y) + 4; y < int(header.Bounds.Y+header.Bounds.H)-4; y++ {
				if img.RGBAAt(x, y) != bg {
					headerTextX = x
					break
				}
			}
			if headerTextX >= 0 {
				break
			}
		}
		if headerTextX < 0 || math.Abs(float64(float32(headerTextX)-label.X)) > 2 {
			t.Fatalf("spacing %v headerTextX=%d label=%+v header=%+v", spacing, headerTextX, label, header.Bounds)
		}
	}
}

func TestTreeTableWithoutAdoptPreservesOverlayFallback(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			wantOverlay := theme.TokensFor(app.Theme).Surface.Overlay
			st := treeState(t)
			var cellOverlay s.Color
			var seen bool
			h := testkit.New(t, func() {
				// Intentionally set theme without theme.Adopt so TreeTable uses default tokens fallback.
				ui.Current().SetTheme(app.Theme)
				treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Width: 240}}, func(id string, col int) {
					cellOverlay = theme.TokensOf().Peek().Surface.Overlay
					seen = true
					ui.Text("Cell " + id)
				}, treetable.Options{Label: prop.Str("Tree")}).Style(s.Size(s.Fill, s.Fill))
			}, testkit.WithSize(360, 240), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
			h.Frame()
			if !seen {
				t.Fatal("treetable cell builder did not run")
			}
			if cellOverlay.A == 0 || cellOverlay != wantOverlay {
				t.Fatalf("%s cell Surface.Overlay = %+v, want non-transparent %+v", mode, cellOverlay, wantOverlay)
			}
		})
	}
}

func TestTreeTableCurrentRowFollowsAppearance(t *testing.T) {
	st := treeState(t)
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Width: 260}}, nil,
			treetable.Options{Selectable: prop.True}).Style(s.Size(s.Fill))
	}, testkit.WithSize(400, 300), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
	clickTreeRow(t, h.Tester, "Platform")
	h.Key(0, ui.KeyDown)
	h.MoveTo(ui.Point{X: 390, Y: 285})
	for _, mode := range []theme.AppearanceMode{theme.AppearanceBlack, theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		h.SetMode(mode)
		h.Frame()
		if st.CurrentID() != "api" || st.CheckState("api") != ui.CheckOff {
			t.Fatal("expected API to remain current and unchecked")
		}
		b := h.MustAccessByRole(ui.RoleRow, "API").Bounds
		tok := theme.Resolve(mode, false)
		img := h.Image()
		y := int(b.Y + b.H/2)
		mark := theme.Resolve(theme.AppearanceBlack, false).Selection.Mark
		if !tok.Native.Dark {
			mark = tok.Native.Focus
		}
		assertTreeSelectionPixel(t, "leading mark", img.RGBAAt(int(b.X)+1, y), mark)
	}
}
