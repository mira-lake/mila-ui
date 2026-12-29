package link_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/link"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestLinkOwnsUnderlineInk(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceBlack, false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.LineHeight(theme.LineHeightReading), s.DecorationColor(tok.Border.FrameFocus)).Children(func() {
			link.Link("Visible", "docs", link.Options{Underline: true})
			link.Link("Hover", "docs", link.Options{})
			link.Link("Empty", "", link.Options{Underline: true})
			link.Link("Disabled", "docs", link.Options{Underline: true}).Disabled(true)
		})
	}, testkit.WithMode(theme.AppearanceBlack), testkit.WithSize(240, 180))
	h.Frame()
	check := func(name string, ink s.Color) {
		t.Helper()
		r := h.MustAccessByRole(ui.RoleLink, name).Bounds
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			if h.CountColorIn(ui.Rect{X: r.X, Y: float32(y), W: r.W, H: 1}, ink, 2) >= int(r.W)-2 {
				return
			}
		}
		t.Errorf("%q missing underline in %v", name, ink)
	}
	check("Visible", tok.Action.InlineText)
	check("Empty", tok.Disabled.Text)
	check("Disabled", tok.Disabled.Text)
	for _, name := range []string{"Visible", "Hover"} {
		h.MustHover(name)
		h.Frame()
		check(name, tok.Action.InlineHover)
	}
}

func TestLinkUnderlineGap(t *testing.T) {
	const label = "项目使用说明"
	const width = 6 * 14
	for _, tc := range []struct {
		name    string
		text    string
		reading bool
		lines   int
	}{
		{"wrapped", label + label, true, 2},
		{"compact", label, false, 1},
		{"compact-wrapped", label + label, false, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := testkit.New(t, func() {
				col := ui.Column().Style(s.Width(width), s.FontSize(14))
				if tc.reading {
					col.Style(s.LineHeight(theme.LineHeightReading), s.Overflow(s.Clip))
				}
				col.Children(func() {
					ui.RichText(func() {
						link.Link(tc.text, "docs", link.Options{Underline: true})
					})
				})
			}, testkit.WithMode(theme.AppearanceBlack), testkit.WithSize(160, 100))
			first := h.SnapshotRGBA()
			h.Frame()
			img := h.Image()
			if !testkit.ImagesEqual(first, img) {
				t.Error("underline moved after the first frame")
			}
			// Natural leading can put the underline just outside the text box.
			bottom, lines := -1, 0
			for y := 0; y < img.Bounds().Dy(); y++ {
				ink := 0
				for x := 0; x < width; x++ {
					if img.RGBAAt(x, y).R > 18 {
						ink++
					}
				}
				if ink == width {
					lines++
					gap := y - bottom - 1
					if tc.reading && gap != 2 {
						t.Errorf("row %d: reading gap = %d px, want 2", lines, gap)
					} else if gap < 1 {
						t.Errorf("row %d: compact gap = %d px, want at least 1", lines, gap)
					}
				} else if ink > 0 {
					bottom = y
				}
			}
			if lines != tc.lines {
				t.Errorf("got %d full-width underlines, want %d", lines, tc.lines)
			}
		})
	}
}
